package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// The end to end tests build agent-server and agent-server-cli, start the
// server on a free loopback port with a temp data folder, and drive it
// with the CLI only.

var (
	binariesOnce sync.Once
	binariesDir  string
	binariesErr  error
)

// binariesBuild builds both programs once per test binary.
func binariesBuild(t *testing.T) (string, string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the end to end tests use unix signals")
	}
	binariesOnce.Do(func() {
		binariesDir, binariesErr = os.MkdirTemp("", "agent-server-e2e-")
		if binariesErr != nil {
			return
		}
		for _, program := range []string{"agent-server-main-go", "agent-server-cli-main-go"} {
			name := strings.TrimSuffix(strings.Replace(program, "-main-go", "", 1), "-go")
			command := exec.Command("go", "build", "-o", filepath.Join(binariesDir, name), "./"+program)
			command.Dir = ".."
			command.Env = append(os.Environ(), "GOWORK=off")
			if output, err := command.CombinedOutput(); err != nil {
				binariesErr = &buildError{program: program, output: string(output), err: err}
				return
			}
		}
	})
	if binariesErr != nil {
		t.Fatal(binariesErr)
	}
	return filepath.Join(binariesDir, "agent-server"), filepath.Join(binariesDir, "agent-server-cli")
}

type buildError struct {
	program, output string
	err             error
}

func (e *buildError) Error() string {
	return "go build " + e.program + ": " + e.err.Error() + "\n" + e.output
}

func TestMain(m *testing.M) {
	code := m.Run()
	if binariesDir != "" {
		os.RemoveAll(binariesDir)
	}
	os.Exit(code)
}

// cxPath is the cx the tests that run an agent use: build/microagents/cx
// or AGENT_SERVER_CX. Without one those tests skip.
func cxPath(t *testing.T) string {
	t.Helper()
	path := os.Getenv("AGENT_SERVER_CX")
	if path == "" {
		path = filepath.Join("..", "build", "microagents", "cx")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(abs); err != nil {
		t.Skipf("no cx at %s, run make cx or set AGENT_SERVER_CX", abs)
	}
	return abs
}

// cxFake answers --version only, for tests that start no agent.
func cxFake(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "cx")
	if err := os.WriteFile(path, []byte("#!/bin/sh\necho cx fake\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// e2e is a running server and the CLI that talks to it.
type e2e struct {
	t       *testing.T
	server  *exec.Cmd
	cli     string
	data    string
	address string
	token   string
	stderr  *bytes.Buffer
	args    []string
	done    chan error
}

// e2eStart starts the server with a temp data folder and the extra flags.
func e2eStart(t *testing.T, cx string, flags ...string) *e2e {
	t.Helper()
	serverBinary, cli := binariesBuild(t)
	e := &e2e{t: t, cli: cli, data: filepath.Join(t.TempDir(), "data"), stderr: &bytes.Buffer{}}
	e.args = append([]string{"-data", e.data, "-listen", "127.0.0.1:0", "-agents", "..", "-cx", cx}, flags...)
	e.start(serverBinary)
	t.Cleanup(e.stop)
	return e
}

func (e *e2e) start(serverBinary string) {
	e.t.Helper()
	addressFile := filepath.Join(e.t.TempDir(), "address")
	e.server = exec.Command(serverBinary, append(e.args, "-address-file", addressFile)...)
	e.server.Stderr = e.stderr
	if err := e.server.Start(); err != nil {
		e.t.Fatal(err)
	}
	e.done = make(chan error, 1)
	go func() { e.done <- e.server.Wait() }()
	deadline := time.Now().Add(30 * time.Second)
	for {
		if content, err := os.ReadFile(addressFile); err == nil && len(content) > 0 {
			e.address = string(content)
			break
		}
		select {
		case err := <-e.done:
			e.t.Fatalf("server ended: %v\n%s", err, e.stderr)
		default:
		}
		if time.Now().After(deadline) {
			e.t.Fatalf("server did not listen\n%s", e.stderr)
		}
		time.Sleep(20 * time.Millisecond)
	}
	token, err := os.ReadFile(filepath.Join(e.data, "api.token"))
	if err != nil {
		e.t.Fatal(err)
	}
	e.token = strings.TrimSpace(string(token))
}

// stop ends the server with SIGTERM and waits for it.
func (e *e2e) stop() {
	if e.server == nil || e.server.Process == nil {
		return
	}
	e.server.Process.Signal(syscall.SIGTERM)
	select {
	case <-e.done:
	case <-time.After(20 * time.Second):
		e.server.Process.Kill()
		<-e.done
	}
	e.server = nil
}

// restart stops the server and starts it again on the same data folder.
func (e *e2e) restart() {
	e.t.Helper()
	e.stop()
	serverBinary, _ := binariesBuild(e.t)
	e.start(serverBinary)
}

// run runs the CLI and returns its stdout, failing the test on an error.
func (e *e2e) run(args ...string) string {
	e.t.Helper()
	out, err := e.runErr(args...)
	if err != nil {
		e.t.Fatalf("agent-server-cli %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return out
}

// runErr runs the CLI and returns stdout and stderr joined on an error.
func (e *e2e) runErr(args ...string) (string, error) {
	return e.runInput(nil, args...)
}

func (e *e2e) runInput(stdin []byte, args ...string) (string, error) {
	e.t.Helper()
	command := exec.Command(e.cli, append([]string{"-server", e.address, "-token-file", filepath.Join(e.data, "api.token")}, args...)...)
	if stdin != nil {
		command.Stdin = bytes.NewReader(stdin)
	}
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	if err != nil {
		return stdout.String() + stderr.String(), err
	}
	return stdout.String(), nil
}

// json runs the CLI with -json and decodes its answer into out.
func (e *e2e) json(out any, args ...string) {
	e.t.Helper()
	text := e.run(append([]string{"-json"}, args...)...)
	if err := json.Unmarshal([]byte(text), out); err != nil {
		e.t.Fatalf("agent-server-cli -json %s: %v\n%s", strings.Join(args, " "), err, text)
	}
}
