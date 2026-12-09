//go:build js && wasm

package main

import (
	"fmt"
	"syscall/js"
	"time"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// engineRefreshSeconds is how often the Engine page reads the server again.
const engineRefreshSeconds = 5

// enginePage shows where the agents run and what they use: the server, its
// memory and disk, every sandbox, and the runs that are not over.
func enginePage(p *page) {
	errorLine := elementCreate("div", attrs{"class": "error"})
	where := elementCreate("div", attrs{"class": "stats", "data-test": "engine-where"})
	usage := elementCreate("div", attrs{"class": "stats", "data-test": "engine-usage"})
	sandboxes := elementCreate("div", attrs{"class": "scroll-x", "data-test": "engine-sandboxes"})
	runs := elementCreate("div", attrs{"class": "scroll-x", "data-test": "engine-runs"})
	mainSet(elementCreate("div", attrs{"class": "page"},
		elementCreate("div", attrs{"class": "card"}, elementCreate("h2", nil, "Where the agents run"), where, errorLine),
		elementCreate("div", attrs{"class": "card"}, elementCreate("h2", nil, "Memory and disk"), usage),
		elementCreate("div", attrs{"class": "card"}, elementCreate("h2", nil, "Sandboxes"), sandboxes),
		elementCreate("div", attrs{"class": "card"}, elementCreate("h2", nil, "Running agents"), runs)))
	refresh := func() {
		server, err := client.ServerShow()
		if err != nil {
			errorShow(errorLine, err)
			return
		}
		sandboxList, err := client.SandboxList()
		if err != nil {
			errorShow(errorLine, err)
			return
		}
		runList, err := client.RunList(api.RunListFilter{Limit: 200})
		errorShow(errorLine, err)
		engineWhereShow(where, server)
		engineUsageShow(usage, server, sandboxList)
		engineSandboxesShow(sandboxes, sandboxList)
		engineRunsShow(runs, runList)
	}
	refresh()
	go func() {
		ticker := time.NewTicker(engineRefreshSeconds * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-p.ctx.Done():
				return
			case <-ticker.C:
				refresh()
			}
		}
	}()
}

func engineStat(statValue, label string) js.Value {
	return elementCreate("div", nil, elementCreate("b", nil, statValue), label)
}

func engineWhereShow(element js.Value, server api.Server) {
	runner := "a cx process for each turn"
	if server.TurnRunner == "in-process" {
		runner = "inside the server, no cx process"
	}
	clear(element)
	childrenAdd(element,
		engineStat(server.ExecutionMode, "mode, Go and cx on this computer"),
		engineStat(server.Hostname, server.Platform),
		engineStat(server.TurnRunner, runner),
		engineStat(fmt.Sprintf("%d of %d", server.RunsActive, server.RunsMost), "runs in a turn now"),
		engineStat(server.CXVersion, "cx"),
		engineStat(server.StateFolder, "data folder"))
}

func engineUsageShow(element js.Value, server api.Server, sandboxList []api.Sandbox) {
	var sandboxBytes, historyBytes int64
	for _, s := range sandboxList {
		sandboxBytes += s.Bytes
		historyBytes += s.HistoryBytesUsed
	}
	diskFree := "unknown"
	if server.DiskFreeBytes >= 0 {
		diskFree = bytesText(server.DiskFreeBytes)
	}
	clear(element)
	childrenAdd(element,
		engineStat(bytesText(server.MemoryBytes), "server memory"),
		engineStat(bytesText(server.HeapBytes), "in live objects"),
		engineStat(bytesText(sandboxBytes), "sandbox files"),
		engineStat(bytesText(historyBytes), "file history"),
		engineStat(bytesText(server.CacheBytes), "saved model answers"),
		engineStat(diskFree, "disk free"))
}

func engineSandboxesShow(element js.Value, sandboxList []api.Sandbox) {
	busy := 0
	table := elementCreate("table", nil, elementCreate("tr", nil,
		elementCreate("th", nil, "Name"), elementCreate("th", nil, "State"), elementCreate("th", nil, "Files"),
		elementCreate("th", nil, "Size"), elementCreate("th", attrs{"class": "hide-narrow"}, "History"), elementCreate("th", nil, "Runs")))
	for _, s := range sandboxList {
		if s.State == api.SandboxStateBusy {
			busy++
		}
		history := s.History
		if s.History != api.HistoryOff {
			history = bytesText(s.HistoryBytesUsed) + " of " + bytesText(s.HistoryBytes)
		}
		row := elementCreate("tr", attrs{"data-test": "engine-sandbox-row"},
			elementCreate("td", nil, elementCreate("a", attrs{"href": "#/sandboxes/" + s.SandboxName}, elementCreate("b", nil, s.SandboxName))), elementCreate("td", nil, badge(s.State)),
			elementCreate("td", nil, fmt.Sprint(s.Files)), elementCreate("td", nil, bytesText(s.Bytes)),
			elementCreate("td", attrs{"class": "hide-narrow"}, history), elementCreate("td", nil, fmt.Sprint(len(s.Runs))))
		childrenAdd(table, row)
	}
	clear(element)
	childrenAdd(element, elementCreate("p", attrs{"class": "muted"}, fmt.Sprintf("%d sandboxes, %d busy, %d idle.", len(sandboxList), busy, len(sandboxList)-busy)))
	if len(sandboxList) > 0 {
		childrenAdd(element, table)
	}
}

// engineRunOver reports whether a run is over and so not a running agent.
func engineRunOver(state string) bool {
	switch state {
	case api.RunStateStopped, api.RunStateFinished, api.RunStateFailed:
		return true
	}
	return false
}

func engineRunsShow(element js.Value, runList []api.RunSummary) {
	table := elementCreate("table", nil, elementCreate("tr", nil,
		elementCreate("th", nil, "Run"), elementCreate("th", nil, "Sandbox"), elementCreate("th", nil, "Agent"),
		elementCreate("th", nil, "State"), elementCreate("th", nil, "Turns"), elementCreate("th", nil, "Tokens in"),
		elementCreate("th", nil, "Tokens out"), elementCreate("th", attrs{"class": "hide-narrow"}, "Cost")))
	running := 0
	for _, r := range runList {
		if engineRunOver(r.State) {
			continue
		}
		running++
		row := elementCreate("tr", attrs{"data-test": "engine-run-row"},
			elementCreate("td", nil, elementCreate("a", attrs{"href": "#/runs/" + r.Identifier}, r.Identifier)), elementCreate("td", nil, r.Sandbox), elementCreate("td", nil, r.Agent),
			elementCreate("td", nil, badge(r.State)), elementCreate("td", nil, fmt.Sprint(r.Turns)),
			elementCreate("td", nil, fmt.Sprint(r.TokensIn)), elementCreate("td", nil, fmt.Sprint(r.TokensOut)),
			elementCreate("td", attrs{"class": "hide-narrow"}, money(r.CostUSD)))
		childrenAdd(table, row)
	}
	clear(element)
	if running == 0 {
		childrenAdd(element, elementCreate("p", attrs{"class": "muted"}, "No agent is running. A run that is idle or paused still counts here until it is stopped."))
		return
	}
	childrenAdd(element, table)
}
