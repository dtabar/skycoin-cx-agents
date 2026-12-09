package main

import (
	"bufio"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// A headless browser driven over the DevTools protocol, with a small
// websocket client so the tests need no dependency. It starts Brave (or
// AGENT_SERVER_BROWSER) with a fresh temporary profile.

type browser struct {
	t       *testing.T
	command *exec.Cmd
	conn    net.Conn
	reader  *bufio.Reader
	id      int
	profile string
}

func browserPath(t *testing.T) string {
	t.Helper()
	path := os.Getenv("AGENT_SERVER_BROWSER")
	if path == "" {
		path = "/opt/brave.com/brave-nightly/brave"
	}
	if _, err := os.Stat(path); err != nil {
		t.Skipf("no headless browser at %s, set AGENT_SERVER_BROWSER", path)
	}
	return path
}

func browserStart(t *testing.T) *browser {
	t.Helper()
	path := browserPath(t)
	profile, err := os.MkdirTemp("", "agent-server-browser-")
	if err != nil {
		t.Fatal(err)
	}
	b := &browser{t: t, profile: profile}
	b.command = exec.Command(path, "--headless", "--disable-gpu", "--no-first-run", "--no-default-browser-check", "--disable-extensions",
		"--user-data-dir="+profile, "--remote-debugging-port=0", "--window-size=1280,900", "about:blank")
	b.command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := b.command.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.stop)
	var port string
	deadline := time.Now().Add(30 * time.Second)
	for port == "" {
		if content, err := os.ReadFile(filepath.Join(profile, "DevToolsActivePort")); err == nil {
			port, _, _ = strings.Cut(string(content), "\n")
		}
		if time.Now().After(deadline) {
			t.Fatal("the browser did not open its DevTools port")
		}
		time.Sleep(50 * time.Millisecond)
	}
	var targets []struct {
		Type string `json:"type"`
		URL  string `json:"webSocketDebuggerUrl"`
	}
	for len(targets) == 0 || targets[0].Type != "page" {
		response, err := http.Get("http://127.0.0.1:" + port + "/json/list")
		if err == nil {
			json.NewDecoder(response.Body).Decode(&targets)
			response.Body.Close()
			var pages = targets[:0]
			for _, target := range targets {
				if target.Type == "page" {
					pages = append(pages, target)
				}
			}
			targets = pages
		}
		if time.Now().After(deadline) {
			t.Fatal("the browser has no page")
		}
		time.Sleep(50 * time.Millisecond)
	}
	b.connect(targets[0].URL)
	return b
}

func (b *browser) stop() {
	if b.conn != nil {
		b.conn.Close()
	}
	if b.command != nil && b.command.Process != nil {
		syscall.Kill(-b.command.Process.Pid, syscall.SIGKILL)
		b.command.Wait()
	}
	for i := 0; i < 50; i++ {
		if os.RemoveAll(b.profile) == nil {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// connect opens the websocket of a target.
func (b *browser) connect(wsURL string) {
	target, err := url.Parse(wsURL)
	if err != nil {
		b.t.Fatal(err)
	}
	conn, err := net.Dial("tcp", target.Host)
	if err != nil {
		b.t.Fatal(err)
	}
	key := make([]byte, 16)
	rand.Read(key)
	fmt.Fprintf(conn, "GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n",
		target.RequestURI(), target.Host, base64.StdEncoding.EncodeToString(key))
	reader := bufio.NewReader(conn)
	status, err := reader.ReadString('\n')
	if err != nil || !strings.Contains(status, " 101 ") {
		b.t.Fatalf("websocket upgrade: %q %v", status, err)
	}
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			b.t.Fatal(err)
		}
		if line == "\r\n" {
			break
		}
	}
	b.conn, b.reader = conn, reader
}

func (b *browser) frameWrite(payload []byte) {
	header := []byte{0x81}
	switch n := len(payload); {
	case n < 126:
		header = append(header, byte(0x80|n))
	case n < 1<<16:
		header = append(header, 0x80|126, byte(n>>8), byte(n))
	default:
		header = append(header, 0x80|127)
		header = binary.BigEndian.AppendUint64(header, uint64(n))
	}
	mask := make([]byte, 4)
	rand.Read(mask)
	header = append(header, mask...)
	masked := make([]byte, len(payload))
	for i, c := range payload {
		masked[i] = c ^ mask[i%4]
	}
	b.conn.Write(append(header, masked...))
}

func (b *browser) frameRead() []byte {
	var message []byte
	for {
		head := make([]byte, 2)
		if _, err := io.ReadFull(b.reader, head); err != nil {
			b.t.Fatal(err)
		}
		length := uint64(head[1] & 0x7f)
		switch length {
		case 126:
			extended := make([]byte, 2)
			io.ReadFull(b.reader, extended)
			length = uint64(binary.BigEndian.Uint16(extended))
		case 127:
			extended := make([]byte, 8)
			io.ReadFull(b.reader, extended)
			length = binary.BigEndian.Uint64(extended)
		}
		payload := make([]byte, length)
		if _, err := io.ReadFull(b.reader, payload); err != nil {
			b.t.Fatal(err)
		}
		message = append(message, payload...)
		if head[0]&0x80 != 0 {
			return message
		}
	}
}

// call sends one DevTools command and returns its result.
func (b *browser) call(method string, params any) json.RawMessage {
	b.t.Helper()
	b.id++
	request, _ := json.Marshal(map[string]any{"id": b.id, "method": method, "params": params})
	b.conn.SetDeadline(time.Now().Add(60 * time.Second))
	b.frameWrite(request)
	for {
		var answer struct {
			ID     int             `json:"id"`
			Result json.RawMessage `json:"result"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal(b.frameRead(), &answer); err != nil || answer.ID != b.id {
			continue
		}
		if answer.Error != nil {
			b.t.Fatalf("%s: %s", method, answer.Error.Message)
		}
		return answer.Result
	}
}

// eval runs JavaScript in the page and returns its value as JSON.
func (b *browser) eval(expression string) json.RawMessage {
	b.t.Helper()
	var result struct {
		Result struct {
			Value json.RawMessage `json:"value"`
		} `json:"result"`
		Exception *struct {
			Text string `json:"text"`
		} `json:"exceptionDetails"`
	}
	json.Unmarshal(b.call("Runtime.evaluate", map[string]any{"expression": expression, "awaitPromise": true, "returnByValue": true}), &result)
	if result.Exception != nil {
		b.t.Fatalf("%s: %s", expression, result.Exception.Text)
	}
	return result.Result.Value
}

// waitFor evaluates a JavaScript condition until it is true.
func (b *browser) waitFor(what, condition string) {
	b.t.Helper()
	deadline := time.Now().Add(90 * time.Second)
	for {
		if string(b.eval("Boolean("+condition+")")) == "true" {
			return
		}
		if time.Now().After(deadline) {
			body := b.eval("document.getElementById('main').innerText.slice(0, 2000)")
			b.t.Fatalf("waiting for %s: %s\npage: %s", what, condition, body)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func (b *browser) navigate(target string) {
	b.t.Helper()
	b.call("Page.navigate", map[string]any{"url": target})
}

// click clicks the first element matching a CSS selector.
func (b *browser) click(selector string) {
	b.t.Helper()
	b.waitFor("element "+selector, fmt.Sprintf("document.querySelector(%q)", selector))
	b.eval(fmt.Sprintf("document.querySelector(%q).click()", selector))
}

// fill sets the value of a field and tells the page.
func (b *browser) fill(selector, text string) {
	b.t.Helper()
	encoded, _ := json.Marshal(text)
	b.waitFor("field "+selector, fmt.Sprintf("document.querySelector(%q)", selector))
	b.eval(fmt.Sprintf("(e => { e.value = %s; e.dispatchEvent(new Event('input')); e.dispatchEvent(new Event('change')); })(document.querySelector(%q))", encoded, selector))
}

// screenshot saves the page at a width as PNG into dir.
func (b *browser) screenshot(dir, name string, width int) string {
	b.t.Helper()
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": width, "height": 900, "deviceScaleFactor": 1, "mobile": width < 600})
	time.Sleep(300 * time.Millisecond)
	var shot struct {
		Data string `json:"data"`
	}
	json.Unmarshal(b.call("Page.captureScreenshot", map[string]any{"format": "png"}), &shot)
	content, err := base64.StdEncoding.DecodeString(shot.Data)
	if err != nil {
		b.t.Fatal(err)
	}
	path := filepath.Join(dir, fmt.Sprintf("%s-%d.png", name, width))
	if err := os.WriteFile(path, content, 0o644); err != nil {
		b.t.Fatal(err)
	}
	b.call("Emulation.clearDeviceMetricsOverride", map[string]any{})
	return path
}
