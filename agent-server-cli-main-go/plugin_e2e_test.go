package main

import (
	"strings"
	"testing"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// pluginCounterV1 is the plugin cx-agent writes first. It loads its count
// from counter.state, adds one, and prints the result and the state to
// save. A run_cx program runs in a copy of /spiffs, so the agent saves the
// printed state itself.
const pluginCounterV1 = `package main

import "sys/string"
import "sys/os"

func main() {
	var count i32 = 0
	text, found := os.ReadAllText("counter.state")
	if found {
		count = string.ParseDecimalI32(string.TrimSurroundingWhitespace(text))
	}
	count = count + 1
	string.PrintLine(string.Concatenation("plugin v1 count ", i32.str(count)))
	string.PrintLine(string.Concatenation("STATE ", i32.str(count)))
}
`

// TestIntegrationCxAgentPluginLoop has cx-agent, a CX program, write a CX
// plugin in its sandbox, run it with run_cx, save the state the plugin
// printed, change the plugin, and run it again on that state (#68).
func TestIntegrationCxAgentPluginLoop(t *testing.T) {
	e := e2eStart(t, cxPath(t))
	e.run("sandbox", "create", "plugin")
	runCounter := toolDirective("run_cx", map[string]any{"files": []string{"/spiffs/counter.cx"}})

	turn1 := toolDirective("write_file", map[string]any{"path": "/spiffs/counter.cx", "content": pluginCounterV1}) +
		"[[then]]" + runCounter
	r := e.runStartWait("-sandbox", "plugin", "-agent", "cx-agent", "-message", turn1, "-code-tools", "run_cx")
	if r.State != api.RunStateIdle || len(r.Turns) != 1 || r.Turns[0].ExitCode != 0 {
		t.Fatalf("turn 1: %s %+v", r.State, r.Turns)
	}
	if answer := r.Turns[0].Answer; !strings.Contains(answer, "exit code 0") || !strings.Contains(answer, "plugin v1 count 1") || !strings.Contains(answer, "STATE 1") {
		t.Fatalf("turn 1 answer %q", answer)
	}
	if got := e.fileOr("plugin", "counter.state"); got != "absent" {
		t.Fatalf("run_cx wrote counter.state into the sandbox: %q", got)
	}

	turn2 := toolDirective("write_file", map[string]any{"path": "/spiffs/counter.state", "content": "1\n"}) +
		toolDirective("edit_file", map[string]any{"path": "/spiffs/counter.cx", "old_string": "plugin v1 count ", "new_string": "plugin v2 count "}) +
		"[[then]]" + toolDirective("edit_file", map[string]any{"path": "/spiffs/counter.cx", "old_string": "count = count + 1", "new_string": "count = count + 10"}) +
		"[[then]]" + runCounter
	r = e.sendWait(r.Identifier, turn2)
	if r.State != api.RunStateIdle || len(r.Turns) != 2 || r.Turns[1].ExitCode != 0 {
		t.Fatalf("turn 2: %s %+v", r.State, r.Turns)
	}
	if answer := r.Turns[1].Answer; !strings.Contains(answer, "plugin v2 count 11") || !strings.Contains(answer, "STATE 11") {
		t.Fatalf("turn 2 answer %q", answer)
	}
	plugin := e.fileOr("plugin", "counter.cx")
	if !strings.Contains(plugin, "plugin v2 count ") || !strings.Contains(plugin, "count = count + 10") || strings.Contains(plugin, "plugin v1") {
		t.Fatalf("counter.cx after the change:\n%s", plugin)
	}
	if got := e.fileOr("plugin", "counter.state"); got != "1\n" {
		t.Fatalf("counter.state %q", got)
	}

	var started api.Run
	e.json(&started, "replay", r.Identifier)
	replayed := e.runWaitState(started.Identifier, api.RunStateFinished)
	if replayed.Replay == nil || !replayed.Replay.Same || len(replayed.Turns) != 2 {
		t.Fatalf("replay %+v", replayed.Replay)
	}
	for i, turn := range replayed.Turns {
		if turn.Answer != r.Turns[i].Answer {
			t.Errorf("turn %d: replay answer %q, original %q", turn.TurnIndex, turn.Answer, r.Turns[i].Answer)
		}
	}
}
