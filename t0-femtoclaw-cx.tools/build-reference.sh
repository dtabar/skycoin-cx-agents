#!/bin/sh
# build-reference.sh BUILD_DIR builds the host harness of the reference
# femtoclaw core into BUILD_DIR/femtoclaw-before. The upstream tree is
# rebuilt in BUILD_DIR/femtoclaw-src from the flat names of femtoclaw-c/
# and of the shim-* files here, in which a - stands for a / after the
# n0001- prefix of import order.
set -eu
agent=femtoclaw
root=$(cd "$(dirname "$0")/.." && pwd)
tools=$(cd "$(dirname "$0")" && pwd)
build=$(mkdir -p "$1" && cd "$1" && pwd)
src=$build/$agent-src
rm -rf "$src"
unflatten() {
	for f in "$1"/"$3"*; do
		rel=$(basename "$f")
		rel=${rel#n[0-9][0-9][0-9][0-9]-}
		case $rel in README.txt|FILES.txt) continue ;; esac
		target=$2/$(echo "${rel#"$3"}" | tr - /)
		mkdir -p "$(dirname "$target")"
		cp "$f" "$target"
	done
}
unflatten "$root/$agent-c" "$src/reference" ""
unflatten "$tools" "$src/before/shim" shim-
cp "$tools/harness.c" "$src/before/harness.c"

reference=$src/reference/main
cjson=$(pkg-config --cflags --libs libcjson 2>/dev/null || echo -lcjson)
${CC:-cc} -std=gnu11 -O1 -Wall -Wno-unused-function -Wno-format-truncation -Wno-unused-but-set-variable \
	-include "$src/before/shim/host_shim.h" -I"$src/before/shim" -I"$reference" \
	-o "$build/$agent-before" "$src/before/harness.c" \
	"$reference/agent/context_builder.c" "$reference/llm/llm_proxy.c" \
	"$reference/memory/session_mgr.c" "$reference/memory/memory_store.c" \
	"$reference/tools/tool_registry.c" "$reference/tools/tool_get_time.c" \
	"$reference/tools/tool_files.c" "$reference/skills/skill_loader.c" \
	"$reference/tools/tool_send_message.c" \
	$cjson
