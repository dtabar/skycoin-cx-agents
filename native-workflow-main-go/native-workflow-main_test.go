//go:build darwin || linux

package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

const AgentPictureBase64 = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+/l9sAAAAASUVORK5CYII="

func AgentTestWrite(Test *testing.T, Path, Text string) {
	Test.Helper()
	if Failure := os.WriteFile(Path, []byte(Text), 0600); Failure != nil {
		Test.Fatal(Failure)
	}
}

func AgentTestRead(Test *testing.T, Path string) string {
	Test.Helper()
	Bytes, Failure := os.ReadFile(Path)
	if Failure != nil {
		Test.Fatal(Failure)
	}
	return string(Bytes)
}

func AgentTestOptions(Test *testing.T) AgentRoleOptionsDef {
	Test.Helper()
	Repository, Failure := filepath.Abs("..")
	if Failure != nil {
		Test.Fatal(Failure)
	}
	for _, Executable := range []string{"cx", "backendstore"} {
		if _, Failure := os.Stat(filepath.Join(Repository, "build/microagents", Executable)); Failure != nil {
			Test.Skip("build native integration prerequisites: make cx tools")
		}
	}
	Root := Test.TempDir()
	Inputs := filepath.Join(Root, "inputs")
	if Failure := os.Mkdir(Inputs, 0700); Failure != nil {
		Test.Fatal(Failure)
	}
	Picture, _ := base64.StdEncoding.DecodeString(AgentPictureBase64)
	AgentTestWrite(Test, filepath.Join(Inputs, "reference.png"), string(Picture))
	Prompt := filepath.Join(Root, "prompt.txt")
	AgentTestWrite(Test, Prompt, "Write /spiffs/answer.txt with READY, then reply DONE.")
	return AgentRoleOptionsDef{RepositoryDirectory: Repository, WorkDirectory: filepath.Join(Root, "call"), InputDirectory: Inputs, PromptPath: Prompt, Model: "test-vision", Provider: "openai", MaxTokens: 16000, TimeoutSeconds: 30, Images: AgentImagePathsDef{Paths: []string{"reference.png"}}}
}

func AgentTestProxyStopped(Test *testing.T, Work string) {
	Test.Helper()
	Address, Failure := url.Parse(strings.TrimSpace(AgentTestRead(Test, filepath.Join(Work, "backend.address"))))
	if Failure != nil {
		Test.Fatal(Failure)
	}
	Connection, Failure := net.DialTimeout("tcp", Address.Host, time.Second)
	if Failure == nil {
		_ = Connection.Close()
		Test.Error("proxy is still accepting connections")
	}
}

func TestAgentNativeVision(Test *testing.T) {
	Options := AgentTestOptions(Test)
	// Exercise the posting command's quoting with both whitespace and an apostrophe.
	Alias := filepath.Join(Test.TempDir(), "repository ' with spaces")
	if Failure := os.Symlink(Options.RepositoryDirectory, Alias); Failure != nil {
		Test.Fatal(Failure)
	}
	Options.RepositoryDirectory = Alias
	if Failure := os.Mkdir(filepath.Join(Options.InputDirectory, "nested"), 0700); Failure != nil {
		Test.Fatal(Failure)
	}
	// Distinct valid images let the test detect reordering without image libraries.
	Second := "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAIAAACQd1PeAAAADUlEQVR4nGP4z8AAAAMBAQDJ/pLvAAAAAElFTkSuQmCC"
	SecondBytes, _ := base64.StdEncoding.DecodeString(Second)
	AgentTestWrite(Test, filepath.Join(Options.InputDirectory, "nested/second.png"), string(SecondBytes))
	Options.Images.Paths = append(Options.Images.Paths, "nested/second.png")
	Test.Setenv("CX_SMOKE_KEY", "local-test-only")
	Options.CredentialEnvironment = "CX_SMOKE_KEY"
	var Guard sync.Mutex
	Requests := []map[string]any{}
	Authorizations := []string{}
	Provider := httptest.NewServer(http.HandlerFunc(func(Output http.ResponseWriter, Request *http.Request) {
		Body := map[string]any{}
		if Failure := json.NewDecoder(Request.Body).Decode(&Body); Failure != nil {
			Test.Error(Failure)
			http.Error(Output, "invalid JSON", 400)
			return
		}
		Guard.Lock()
		Requests = append(Requests, Body)
		Authorizations = append(Authorizations, Request.Header.Get("Authorization"))
		Guard.Unlock()
		Completed := false
		for _, Turn := range Body["messages"].([]any) {
			if Turn.(map[string]any)["role"] == "tool" {
				Completed = true
			}
		}
		Reply := `{"id":"local-smoke","model":"test-vision","choices":[{"index":0,"message":{"role":"assistant","content":null,"tool_calls":[{"id":"write1","type":"function","function":{"name":"write_file","arguments":"{\"path\":\"/spiffs/answer.txt\",\"content\":\"READY\"}"}}]},"finish_reason":"tool_calls"}],"usage":{"prompt_tokens":10,"completion_tokens":2}}`
		if Completed {
			Reply = `{"id":"local-smoke","model":"test-vision","choices":[{"index":0,"message":{"role":"assistant","content":"DONE"},"finish_reason":"stop"}],"usage":{"prompt_tokens":10,"completion_tokens":2}}`
		}
		Output.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(Output, Reply)
	}))
	defer Provider.Close()
	Options.Upstream = Provider.URL + "/v1/chat/completions"
	ExitCode, Failure := AgentRoleRun(context.Background(), Options)
	if Failure != nil || ExitCode != 0 {
		Test.Fatalf("run: exit %d: %v\nstdout: %s\nstderr: %s\nbackend: %s", ExitCode, Failure, AgentTestRead(Test, filepath.Join(Options.WorkDirectory, "stdout.txt")), AgentTestRead(Test, filepath.Join(Options.WorkDirectory, "stderr.txt")), AgentTestRead(Test, filepath.Join(Options.WorkDirectory, "backend.log")))
	}
	if Text := AgentTestRead(Test, filepath.Join(Options.WorkDirectory, "spiffs/answer.txt")); Text != "READY" {
		Test.Errorf("answer: %q", Text)
	}
	for Artifact, Expected := range map[string]string{"transcript.txt": "DONE", "tape.txt": "net-image", "run.json": `"status": "finished"`} {
		if !strings.Contains(AgentTestRead(Test, filepath.Join(Options.WorkDirectory, Artifact)), Expected) {
			Test.Errorf("%s missing %s", Artifact, Expected)
		}
	}
	Guard.Lock()
	CapturedRequests := append([]map[string]any{}, Requests...)
	CapturedAuthorizations := append([]string{}, Authorizations...)
	Guard.Unlock()
	if len(CapturedRequests) != 2 {
		Test.Fatalf("got %d provider requests", len(CapturedRequests))
	}
	if CapturedAuthorizations[0] != "Bearer local-test-only" || CapturedAuthorizations[1] != "Bearer local-test-only" {
		Test.Error("provider did not receive credential")
	}
	Body := CapturedRequests[0]
	if Body["model"] != Options.Model || Body["max_tokens"] != float64(Options.MaxTokens) {
		Test.Errorf("model/token limit mismatch")
	}
	Pictures := []string{}
	for _, Turn := range Body["messages"].([]any) {
		Blocks, _ := Turn.(map[string]any)["content"].([]any)
		for _, Block := range Blocks {
			Content := Block.(map[string]any)
			if Content["type"] == "image_url" {
				Pictures = append(Pictures, strings.SplitN(Content["image_url"].(map[string]any)["url"].(string), ",", 2)[1])
			}
		}
	}
	if len(Pictures) != 2 || Pictures[0] != AgentPictureBase64 || Pictures[1] != Second {
		Test.Error("image bytes or presentation order changed")
	}
	if Failure := filepath.WalkDir(Options.WorkDirectory, func(Path string, Entry fs.DirEntry, Failure error) error {
		if Failure != nil {
			return Failure
		}
		if !Entry.IsDir() && strings.Contains(AgentTestRead(Test, Path), "local-test-only") {
			Test.Errorf("credential leaked into %s", Path)
		}
		return nil
	}); Failure != nil {
		Test.Fatal(Failure)
	}
	AgentTestProxyStopped(Test, Options.WorkDirectory)
	if ExitCode, Failure := AgentRoleRun(context.Background(), Options); Failure == nil || ExitCode == 0 {
		Test.Error("existing work directory was accepted")
	}
	if Text := AgentTestRead(Test, filepath.Join(Options.WorkDirectory, "spiffs/answer.txt")); Text != "READY" {
		Test.Error("existing run was modified")
	}
}

func TestAgentInputBoundaries(Test *testing.T) {
	for _, Case := range []string{"symlink-file", "symlink-root", "fifo", "image-parent", "image-absolute", "image-comma", "image-backslash", "image-missing", "work-inside-input"} {
		Test.Run(Case, func(Test *testing.T) {
			Options := AgentTestOptions(Test)
			switch Case {
			case "symlink-file":
				if Failure := os.Symlink(Options.PromptPath, filepath.Join(Options.InputDirectory, "link")); Failure != nil {
					Test.Fatal(Failure)
				}
			case "symlink-root":
				Link := Options.InputDirectory + "-link"
				if Failure := os.Symlink(Options.InputDirectory, Link); Failure != nil {
					Test.Fatal(Failure)
				}
				Options.InputDirectory = Link
			case "fifo":
				if Failure := syscall.Mkfifo(filepath.Join(Options.InputDirectory, "pipe"), 0600); Failure != nil {
					Test.Fatal(Failure)
				}
			case "image-parent":
				Options.Images.Paths = []string{"../prompt.txt"}
			case "image-absolute":
				Options.Images.Paths = []string{"/reference.png"}
			case "image-comma":
				Options.Images.Paths = []string{"reference.png,other.png"}
			case "image-backslash":
				Options.Images.Paths = []string{`nested\reference.png`}
			case "image-missing":
				Options.Images.Paths = []string{"missing.png"}
			case "work-inside-input":
				Options.WorkDirectory = filepath.Join(Options.InputDirectory, "run")
			}
			var Requests atomic.Int32
			Provider := httptest.NewServer(http.HandlerFunc(func(Output http.ResponseWriter, Request *http.Request) {
				Requests.Add(1)
				http.Error(Output, "unexpected provider call", 500)
			}))
			defer Provider.Close()
			Options.Upstream = Provider.URL
			if ExitCode, Failure := AgentRoleRun(context.Background(), Options); ExitCode == 0 || Failure == nil {
				Test.Error("unsafe inputs accepted")
			}
			if Requests.Load() != 0 {
				Test.Error("provider called before validation")
			}
		})
	}
}

func TestAgentCancellation(Test *testing.T) {
	for _, Case := range []string{"timeout", "cancelled"} {
		Test.Run(Case, func(Test *testing.T) {
			Options := AgentTestOptions(Test)
			Context, Cancel := context.WithCancel(context.Background())
			defer Cancel()
			Release := make(chan struct{})
			var Requests atomic.Int32
			Provider := httptest.NewServer(http.HandlerFunc(func(Output http.ResponseWriter, Request *http.Request) {
				Requests.Add(1)
				if Case == "cancelled" {
					Cancel()
				}
				select {
				case <-Release:
				case <-Request.Context().Done():
				}
			}))
			defer Provider.Close()
			defer close(Release)
			Options.Upstream = Provider.URL
			if Case == "timeout" {
				Options.TimeoutSeconds = 2
			}
			Started := time.Now()
			ExitCode, Failure := AgentRoleRun(Context, Options)
			Expected := 124
			if Case == "cancelled" {
				Expected = 130
			}
			if ExitCode != Expected || Failure == nil {
				Test.Errorf("exit %d, error %v; want %d", ExitCode, Failure, Expected)
			}
			if Requests.Load() == 0 {
				Test.Error("agent never reached provider")
			}
			if time.Since(Started) > 12*time.Second {
				Test.Error("cancellation did not finish promptly")
			}
			Manifest := AgentRunManifestDef{}
			if Failure := json.Unmarshal([]byte(AgentTestRead(Test, filepath.Join(Options.WorkDirectory, "run.json"))), &Manifest); Failure != nil {
				Test.Fatal(Failure)
			}
			if Manifest.Status != Case || Manifest.ExitCode != Expected {
				Test.Errorf("incorrect failure manifest: %+v", Manifest)
			}
			AgentTestProxyStopped(Test, Options.WorkDirectory)
		})
	}
}

func TestAgentDescendantsStopped(Test *testing.T) {
	Root := Test.TempDir()
	// Match the launcher: regular file descriptors avoid exec.Wait waiting for
	// inherited stdout pipes after the parent has exited.
	Output, Failure := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if Failure != nil {
		Test.Fatal(Failure)
	}
	defer func() { _ = Output.Close() }()
	Running, Failure := AgentCommandStart("/bin/sh", []string{"-c", "(trap '' TERM; sleep 1; echo leaked > survivor) & echo ready > ready; wait"}, AgentEnvironmentRead(), Root, Output, Output)
	if Failure != nil {
		Test.Fatal(Failure)
	}
	defer AgentCommandStop(Running)
	Deadline := time.Now().Add(2 * time.Second)
	for {
		if _, Failure := os.Stat(filepath.Join(Root, "ready")); Failure == nil {
			break
		}
		if time.Now().After(Deadline) {
			Test.Fatal("child did not start")
		}
		time.Sleep(10 * time.Millisecond)
	}
	AgentCommandStop(Running)
	time.Sleep(1200 * time.Millisecond)
	if _, Failure := os.Stat(filepath.Join(Root, "survivor")); !os.IsNotExist(Failure) {
		Test.Fatal("descendant survived cleanup")
	}
}

func TestAgentEnvironmentAndArguments(Test *testing.T) {
	Test.Setenv("OPENAI_API_KEY", "not-for-the-agent")
	Test.Setenv("CX_SMOKE_KEY", "also-private")
	Test.Setenv("CX_WORKFLOW_PROVIDER_KEY", "also-private")
	for _, Entry := range AgentEnvironmentRead() {
		if strings.Contains(Entry, "not-for-the-agent") || strings.Contains(Entry, "also-private") {
			Test.Error("provider credential inherited")
		}
	}
	Arguments := []string{"--work", "run", "--input-directory", "inputs", "--prompt", "prompt.txt", "--model", "test", "--upstream", "http://localhost", "--api-key-env=", "--image", "b.png", "--image", "a.png"}
	Options, Failure := AgentArgumentsRead(Arguments, io.Discard)
	if Failure != nil {
		Test.Fatal(Failure)
	}
	if Options.CredentialEnvironment != "" || strings.Join(Options.Images.Paths, ",") != "b.png,a.png" {
		Test.Error("flag compatibility changed")
	}
	for _, Extra := range [][]string{{"--timeout", "NaN"}, {"--timeout", "0"}, {"--timeout", "1e30"}, {"--max-tokens", "0"}, {"--provider", "unsupported"}, {"extra"}} {
		if _, Failure := AgentArgumentsRead(append(append([]string{}, Arguments...), Extra...), io.Discard); Failure == nil {
			Test.Errorf("accepted %v", Extra)
		}
	}
}

func TestAgentExitAndStartupFailure(Test *testing.T) {
	for _, Case := range []string{"agent-exit", "backend-failure"} {
		Test.Run(Case, func(Test *testing.T) {
			Options := AgentTestOptions(Test)
			Repository := Test.TempDir()
			Binaries := filepath.Join(Repository, "build/microagents")
			if Failure := os.MkdirAll(Binaries, 0700); Failure != nil {
				Test.Fatal(Failure)
			}
			RuntimePath := filepath.Join(Binaries, "cx")
			AgentTestWrite(Test, RuntimePath, "#!/bin/sh\n/usr/bin/env > environment.txt\nexit 7\n")
			if Failure := os.Chmod(RuntimePath, 0700); Failure != nil {
				Test.Fatal(Failure)
			}
			BackendPath := filepath.Join(Binaries, "backendstore")
			if Case == "backend-failure" {
				AgentTestWrite(Test, BackendPath, "#!/bin/sh\nexit 23\n")
				if Failure := os.Chmod(BackendPath, 0700); Failure != nil {
					Test.Fatal(Failure)
				}
			} else if Failure := os.Symlink(filepath.Join(Options.RepositoryDirectory, "build/microagents/backendstore"), BackendPath); Failure != nil {
				Test.Fatal(Failure)
			}
			Options.RepositoryDirectory = Repository
			Options.Upstream = "http://127.0.0.1:1/v1/chat/completions"
			Options.CredentialEnvironment = "CX_SMOKE_KEY"
			Test.Setenv("CX_SMOKE_KEY", "private-provider-credential")
			Test.Setenv("OPENAI_API_KEY", "other-private-credential")
			ExitCode, Failure := AgentRoleRun(context.Background(), Options)
			Manifest := AgentRunManifestDef{}
			if DecodeFailure := json.Unmarshal([]byte(AgentTestRead(Test, filepath.Join(Options.WorkDirectory, "run.json"))), &Manifest); DecodeFailure != nil {
				Test.Fatal(DecodeFailure)
			}
			if Case == "backend-failure" {
				if ExitCode != 1 || Failure == nil || Manifest.Status != "failed" {
					Test.Fatalf("startup failure: exit %d, error %v, manifest %+v", ExitCode, Failure, Manifest)
				}
				if _, Failure := os.Stat(filepath.Join(Options.WorkDirectory, "environment.txt")); !os.IsNotExist(Failure) {
					Test.Error("agent started after backend failed")
				}
			} else {
				if ExitCode != 7 || Failure != nil || Manifest.ExitCode != 7 || Manifest.Status != "finished" {
					Test.Errorf("agent exit: exit %d, error %v, manifest %+v", ExitCode, Failure, Manifest)
				}
				Environment := AgentTestRead(Test, filepath.Join(Options.WorkDirectory, "environment.txt"))
				for _, Forbidden := range []string{"CX_SMOKE_KEY", "OPENAI_API_KEY", "CX_WORKFLOW_PROVIDER_KEY", "private-credential", "private-provider-credential"} {
					if strings.Contains(Environment, Forbidden) {
						Test.Error("credential inherited by agent subprocess")
					}
				}
				AgentTestProxyStopped(Test, Options.WorkDirectory)
			}
		})
	}
}
