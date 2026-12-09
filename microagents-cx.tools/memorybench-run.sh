#!/bin/sh
# memorybench-run.sh measures the memory of the agents (skycoin-cx-agents
# #35). It replays the scripted codingbench runs RUNS times on each executor
# in EXECUTORS, so every agent gets the same inputs: scripted-stub
# (femtoclaw), scripted-stub-cx-agent (cx-agent) and scripted-stub-images
# (femtoclaw, zclaw and cx-agent, and the only one with zclaw). The cx it
# hands codingbench is memorybench-cx.sh, and the C references are wrapped
# the same way, so "memorybench measure" logs the peak resident set and the
# peak Go heap of every run. It prints the table of "memorybench report".
# EXECUTORS holds old, vm and wasm (cx.wasm under Node, with CX_WASM set).
# The C references come from BEFORE_DIR, default build/microagents, where
# make test builds them. cx is $CX, else built from SKYCOIN_CX_DIR, else the
# version go.mod pins.
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
build=$root/build/microagents
mkdir -p "$build"
export GOWORK=off
before=${BEFORE_DIR:-$build}
for agent in femtoclaw zclaw; do
	[ -x "$before/$agent-before" ] || { echo "memorybench: no $before/$agent-before, run make test first, it builds the C references" >&2; exit 1; }
done
(cd "$root" && go build -o "$build/backendstore" ./microagents-cx.tools)
cp "$build/backendstore" "$build/codingbench"
cp "$build/backendstore" "$build/memorybench"
if [ -n "${CX:-}" ]; then
	cx=$CX
elif [ -n "${SKYCOIN_CX_DIR:-}" ]; then
	(cd "$SKYCOIN_CX_DIR" && go build -o "$build/cx" .)
	cx=$build/cx
else
	(cd "$root" && go build -o "$build/cx" github.com/skycoin/skycoin-cx)
	cx=$build/cx
fi
case $cx in /*) ;; *) cx=$(pwd)/$cx ;; esac
runs=${RUNS:-3}
executors=${EXECUTORS:-old vm}
log=$build/memorybench-log.tsv
: > "$log"
export MEMORYBENCH_TOOL="$build/memorybench" MEMORYBENCH_LOG="$log"

# The C references, each wrapped so its runs are measured as executor c.
wrapped=$build/memorybench-before
mkdir -p "$wrapped"
for agent in femtoclaw zclaw; do
	printf '#!/bin/sh\nMEMORYBENCH_LABEL=c exec "$MEMORYBENCH_TOOL" measure -log "$MEMORYBENCH_LOG" -- "%s" "$@"\n' "$before/$agent-before" > "$wrapped/$agent-before"
	chmod +x "$wrapped/$agent-before"
done

for executor in $executors; do
	export MEMORYBENCH_EXECUTOR="$executor" MEMORYBENCH_CX="$cx" MEMORYBENCH_LABEL="$executor"
	if [ "$executor" = wasm ]; then
		export MEMORYBENCH_EXECUTOR=vm MEMORYBENCH_CX="$root/microagents-cx.tools/cx-wasm.sh"
	fi
	run=1
	while [ "$run" -le "$runs" ]; do
		for name in scripted-stub scripted-stub-cx-agent scripted-stub-images; do
			agents=$(awk '$1 == "agents" { n = split($2, a, ","); for (i = 1; i <= n; i++) if (a[i] != "pi") printf "%s%s", (found++ ? "," : ""), a[i] }' "$root/codingbench-cx.test/$name.run.txt")
			tasks=""
			if [ -n "${TASKS:-}" ]; then
				tasks=$(awk -v want="$TASKS" '$1 == "tasks" { n = split(want, w, ","); for (i = 1; i <= n; i++) if (index("," $2 ",", "," w[i] ",")) printf "%s%s", (found++ ? "," : ""), w[i] }' "$root/codingbench-cx.test/$name.run.txt")
				[ -n "$tasks" ] || continue
			fi
			(cd "$root" && "$build/codingbench" -mode replay -run "$name" -agents "$agents" \
				-status "$build/memorybench-status.txt" -cx "$root/microagents-cx.tools/memorybench-cx.sh" \
				-backendstore "$build/backendstore" -before-dir "$wrapped" ${tasks:+-tasks "$tasks"} > "$build/memorybench-replay-$name.txt" 2>&1) ||
				{ echo "memorybench: the replay of $name failed, see $build/memorybench-replay-$name.txt" >&2; exit 1; }
		done
		run=$((run + 1))
	done
done
echo "cx $("$cx" version 2>/dev/null | head -n 1), $(uname -sm), $runs runs per task"
"$build/memorybench" report -log "$log"
