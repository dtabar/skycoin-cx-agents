#!/bin/sh
# build-reference.sh BUILD_DIR builds the host harness of the reference
# zclaw agent into BUILD_DIR/zclaw-before, on its upstream host test mocks.
# The upstream tree is rebuilt in BUILD_DIR/zclaw-src from the flat names of
# zclaw-c/ and of the shim-* files here, in which a - stands for a / after
# the n0001- prefix of import order.
#
# memory_list (it needs the NVS iterator), get_diagnostics and the GPIO
# handlers are renamed away, and the harness answers them as not available.
set -eu
agent=zclaw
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

zclaw=$src/reference
cjson=$(pkg-config --cflags --libs libcjson 2>/dev/null || echo -lcjson)
cjson_flags=$(pkg-config --cflags libcjson 2>/dev/null || true)
flags="-std=gnu11 -O1 -Wall -DTEST_BUILD -include $src/before/shim/host_shim.h -I$src/before/shim -I$zclaw/main -I$zclaw/test/host"
${CC:-cc} $flags -Dtools_memory_list_handler=tools_memory_list_handler_not_built \
	$cjson_flags -c "$zclaw/main/tools_memory.c" -o "$build/zclaw-tools-memory.o"
${CC:-cc} $flags -Dtools_get_diagnostics_handler=tools_get_diagnostics_handler_not_built \
	$cjson_flags -c "$zclaw/main/tools_system.c" -o "$build/zclaw-tools-system.o"
${CC:-cc} $flags -Dtools_gpio_write_handler=tools_gpio_write_handler_not_built \
	-Dtools_gpio_read_handler=tools_gpio_read_handler_not_built -Dtools_gpio_read_all_handler=tools_gpio_read_all_handler_not_built \
	$cjson_flags -c "$zclaw/main/tools_gpio.c" -o "$build/zclaw-tools-gpio.o"
${CC:-cc} $flags -o "$build/zclaw-before" "$src/before/harness.c" "$build/zclaw-tools-memory.o" "$build/zclaw-tools-system.o" "$build/zclaw-tools-gpio.o" \
	"$zclaw/main/agent.c" "$zclaw/main/agent_commands.c" "$zclaw/main/agent_prompt.c" \
	"$zclaw/main/json_util.c" "$zclaw/main/local_admin.c" "$zclaw/main/boot_guard.c" \
	"$zclaw/main/tools.c" "$zclaw/main/tools_common.c" "$zclaw/main/gpio_policy.c" \
	"$zclaw/main/tools_persona.c" "$zclaw/main/memory_keys.c" "$zclaw/main/ratelimit.c" \
	"$zclaw/test/host/mock_memory.c" "$zclaw/test/host/mock_freertos.c" \
	"$zclaw/test/host/mock_esp.c" "$zclaw/test/host/mock_user_tools.c" "$zclaw/test/host/mock_system_diag_deps.c" \
	$cjson
