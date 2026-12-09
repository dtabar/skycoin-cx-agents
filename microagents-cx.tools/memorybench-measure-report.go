package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
)

// memorybench measures the memory of the agents (skycoin-cx-agents #35).
// memorybench-run.sh replays the scripted codingbench runs with
// memorybench-cx.sh as their cx, which runs the real cx through
// "memorybench measure". That appends one line per run to a log: the agent,
// the executor, the turns and hash of the tape, the peak resident set and
// the peak Go heap. "memorybench report" turns the log into a table of
// medians.
func memorybenchMain() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: memorybench measure -log FILE -- CX ARGUMENTS... | memorybench report -log FILE")
		os.Exit(2)
	}
	mode := os.Args[1]
	os.Args = os.Args[1:]
	switch mode {
	case "measure":
		os.Exit(memorybenchMeasure())
	case "report":
		if err := memorybenchReport(); err != nil {
			fmt.Fprintln(os.Stderr, "memorybench:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "memorybench: no mode", mode)
		os.Exit(2)
	}
}

// memorybenchGcTraceLine matches a line of GODEBUG=gctrace=1: the heap at
// the start of the collection, after it, and live, in MB.
var memorybenchGcTraceLine = regexp.MustCompile(`^gc \d+ @.* (\d+)->(\d+)->(\d+) MB`)

// memorybenchMeasure runs the program after "--" with the Go collector
// tracing, passes its output through without the trace, and appends the
// line of the run to the log. It returns the exit status of the program.
func memorybenchMeasure() int {
	flags := flag.NewFlagSet("memorybench measure", flag.ExitOnError)
	logPath := flags.String("log", "", "the file to append the line of the run to")
	_ = flags.Parse(os.Args[1:])
	args := flags.Args()
	if *logPath == "" || len(args) == 0 {
		fmt.Fprintln(os.Stderr, "memorybench measure: -log and a program are required")
		return 2
	}
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Env = append(os.Environ(), "GODEBUG=gctrace=1")
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	stderr, err := cmd.StderrPipe()
	if err != nil {
		fmt.Fprintln(os.Stderr, "memorybench measure:", err)
		return 2
	}
	if err := cmd.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "memorybench measure:", err)
		return 2
	}
	heapPeakMB := -1
	scanner := bufio.NewScanner(stderr)
	scanner.Buffer(make([]byte, 1<<20), 1<<24)
	for scanner.Scan() {
		line := scanner.Text()
		if m := memorybenchGcTraceLine.FindStringSubmatch(line); m != nil {
			for _, field := range m[1:3] {
				if mb, _ := strconv.Atoi(field); mb > heapPeakMB {
					heapPeakMB = mb
				}
			}
			continue
		}
		fmt.Fprintln(os.Stderr, line)
	}
	_, _ = io.Copy(io.Discard, stderr)
	runErr := cmd.Wait()
	exit := 0
	var exitErr *exec.ExitError
	if errors.As(runErr, &exitErr) {
		exit = exitErr.ExitCode()
	} else if runErr != nil {
		fmt.Fprintln(os.Stderr, "memorybench measure:", runErr)
		return 2
	}
	residentPeakKB := int64(-1)
	if usage, ok := cmd.ProcessState.SysUsage().(*syscall.Rusage); ok {
		residentPeakKB = usage.Maxrss
	}
	agent, executor := memorybenchRunAgentExecutor(args)
	if label := os.Getenv("MEMORYBENCH_LABEL"); label != "" {
		executor = label
	}
	tapePath := "tape.txt"
	for _, a := range args[1:] {
		if strings.HasSuffix(a, "tape.txt") && !strings.HasPrefix(a, "+") {
			tapePath = a
		}
	}
	turns, tapeHash := memorybenchTapeTurnsHash(tapePath)
	line := fmt.Sprintf("%s\t%s\t%d\t%s\t%d\t%d\t%d\n", agent, executor, turns, tapeHash, residentPeakKB, heapPeakMB, exit)
	f, err := os.OpenFile(*logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err == nil {
		_, err = f.WriteString(line)
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "memorybench measure:", err)
		return 2
	}
	return exit
}

// memorybenchRunAgentExecutor reads the agent and the executor of a run: a C
// reference AGENT-before is the agent on the executor c, and a cx run names
// its agent folder and maybe --executor=X, else the executor is auto. It reads
// the agent folder and the executor from
// the arguments of a cx run: the first argument naming a folder, and
// --executor=X, else auto.
func memorybenchRunAgentExecutor(args []string) (agent, executor string) {
	agent, executor = "unknown", "auto"
	if program := filepath.Base(args[0]); strings.HasSuffix(program, "-before") {
		return strings.TrimSuffix(program, "-before"), "c"
	}
	for _, a := range args[1:] {
		switch {
		case strings.HasPrefix(a, "--executor="):
			executor = strings.TrimPrefix(a, "--executor=")
		case agent == "unknown" && !strings.HasPrefix(a, "-") && !strings.HasPrefix(a, "+"):
			if stat, err := os.Stat(a); err == nil && stat.IsDir() {
				agent = strings.TrimSuffix(strings.TrimPrefix(filepath.Base(a), "t0-"), "-cx")
			}
		}
	}
	return agent, executor
}

// memorybenchTapeTurnsHash counts the model requests of a tape, its turns,
// and returns the start of its sha256, which names the task across runs.
func memorybenchTapeTurnsHash(path string) (int, string) {
	tape, err := os.ReadFile(path)
	if err != nil {
		return 0, "none"
	}
	turns := bytes.Count(tape, []byte("\nnet-request\t"))
	if bytes.HasPrefix(tape, []byte("net-request\t")) {
		turns++
	}
	sum := sha256.Sum256(tape)
	return turns, hex.EncodeToString(sum[:6])
}

// memorybenchRun is one line of the log.
type memorybenchRun struct {
	agent, executor, tape string
	turns                 int
	residentPeakKB        int64
	heapPeakMB            int
	exit                  int
}

// memorybenchReport prints, per agent and executor, the peak resident set
// and the peak Go heap of the replay of a one-turn tape and of the tape
// with the most turns, and the median and largest over every tape. Each
// tape's value is the median of its runs.
func memorybenchReport() error {
	flags := flag.NewFlagSet("memorybench report", flag.ExitOnError)
	logPath := flags.String("log", "", "the log of memorybench measure")
	_ = flags.Parse(os.Args[1:])
	text, err := os.ReadFile(*logPath)
	if err != nil {
		return err
	}
	type key struct{ agent, executor, tape string }
	runs := map[key][]memorybenchRun{}
	for _, line := range strings.Split(strings.TrimSpace(string(text)), "\n") {
		f := strings.Split(line, "\t")
		if len(f) != 7 || f[0] == "unknown" {
			continue
		}
		r := memorybenchRun{agent: f[0], executor: f[1], tape: f[3]}
		r.turns, _ = strconv.Atoi(f[2])
		r.residentPeakKB, _ = strconv.ParseInt(f[4], 10, 64)
		r.heapPeakMB, _ = strconv.Atoi(f[5])
		r.exit, _ = strconv.Atoi(f[6])
		k := key{r.agent, r.executor, r.tape}
		runs[k] = append(runs[k], r)
	}
	type tapeResult struct {
		turns, runs int
		residentKB  int64
		heapMB      int
	}
	type group struct{ agent, executor string }
	groups := map[group][]tapeResult{}
	for k, rs := range runs {
		var resident []int64
		var heap []int64
		for _, r := range rs {
			resident = append(resident, r.residentPeakKB)
			heap = append(heap, int64(r.heapPeakMB))
		}
		g := group{k.agent, k.executor}
		groups[g] = append(groups[g], tapeResult{turns: rs[0].turns, runs: len(rs), residentKB: memorybenchMedian(resident), heapMB: int(memorybenchMedian(heap))})
	}
	var names []group
	for g := range groups {
		names = append(names, g)
	}
	sort.Slice(names, func(i, j int) bool {
		if names[i].agent != names[j].agent {
			return names[i].agent < names[j].agent
		}
		return names[i].executor < names[j].executor
	})
	fmt.Println("Each cell is the peak resident set (RSS) in MB, then the peak Go heap in MB as the")
	fmt.Println("collector traces it. The Go heap counts memory allocated, such as the CX heap reserved at")
	fmt.Println("start, whether or not it was touched, so it can be larger than the RSS. The C references")
	fmt.Println("have no Go heap. Each value is the median of the runs of one tape.")
	fmt.Println()
	fmt.Println("| agent | executor | tapes | runs per tape | fewest turns (n): RSS, heap | most turns (n): RSS, heap | median of all tapes: RSS, heap | largest of all tapes: RSS, heap |")
	fmt.Println("|---|---|---|---|---|---|---|---|")
	for _, g := range names {
		results := groups[g]
		sort.Slice(results, func(i, j int) bool {
			if results[i].turns != results[j].turns {
				return results[i].turns < results[j].turns
			}
			return results[i].residentKB < results[j].residentKB
		})
		var resident, heap []int64
		largest := results[0]
		minRuns := results[0].runs
		for _, r := range results {
			resident = append(resident, r.residentKB)
			heap = append(heap, int64(r.heapMB))
			if r.residentKB > largest.residentKB {
				largest = r
			}
			if r.runs < minRuns {
				minRuns = r.runs
			}
		}
		one, most := results[0], results[len(results)-1]
		fmt.Printf("| %s | %s | %d | %d | (%d) %s | (%d) %s | %s | %s |\n", g.agent, g.executor, len(results), minRuns,
			one.turns, memorybenchPair(one.residentKB, one.heapMB), most.turns, memorybenchPair(most.residentKB, most.heapMB),
			memorybenchPair(memorybenchMedian(resident), int(memorybenchMedian(heap))), memorybenchPair(largest.residentKB, largest.heapMB))
	}
	return nil
}

func memorybenchPair(residentKB int64, heapMB int) string {
	heap := "n/a"
	if heapMB >= 0 {
		heap = strconv.Itoa(heapMB)
	}
	return fmt.Sprintf("%.1f, %s", float64(residentKB)/1024, heap)
}

func memorybenchMedian(values []int64) int64 {
	sorted := append([]int64(nil), values...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	return sorted[len(sorted)/2]
}
