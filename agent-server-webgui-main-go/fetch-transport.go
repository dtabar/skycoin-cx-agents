//go:build js && wasm

package main

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"syscall/js"
)

// fetchTransport sends HTTP requests with the browser's fetch. TinyGo's own
// net/http only uses fetch in some builds and otherwise fails with "Netdev
// not set", so the GUI does not depend on which TinyGo built it.
type fetchTransport struct{}

func (fetchTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	options := js.Global().Get("Object").New()
	options.Set("method", request.Method)
	headers := js.Global().Get("Headers").New()
	for headerName, headerValues := range request.Header {
		for _, headerValue := range headerValues {
			headers.Call("append", headerName, headerValue)
		}
	}
	options.Set("headers", headers)
	if request.Body != nil {
		bodyBytes, err := io.ReadAll(request.Body)
		request.Body.Close()
		if err != nil {
			return nil, err
		}
		if len(bodyBytes) > 0 {
			bodyArray := js.Global().Get("Uint8Array").New(len(bodyBytes))
			js.CopyBytesToJS(bodyArray, bodyBytes)
			options.Set("body", bodyArray)
		}
	}
	abort := js.Global().Get("AbortController").New()
	options.Set("signal", abort.Get("signal"))

	type fetchResult struct {
		response js.Value
		err      error
	}
	done := make(chan fetchResult, 1)
	resolved := js.FuncOf(func(this js.Value, args []js.Value) any {
		done <- fetchResult{response: args[0]}
		return nil
	})
	rejected := js.FuncOf(func(this js.Value, args []js.Value) any {
		done <- fetchResult{err: errors.New("fetch " + request.URL.String() + ": " + args[0].Call("toString").String())}
		return nil
	})
	js.Global().Call("fetch", request.URL.String(), options).Call("then", resolved, rejected)
	var fetched fetchResult
	select {
	case fetched = <-done:
	case <-request.Context().Done():
		abort.Call("abort")
		fetched = <-done
	}
	resolved.Release()
	rejected.Release()
	if fetched.err != nil {
		return nil, fetched.err
	}

	response := &http.Response{
		Status:     fetched.response.Get("status").String() + " " + fetched.response.Get("statusText").String(),
		StatusCode: fetched.response.Get("status").Int(),
		Header:     http.Header{},
		Request:    request,
		Body:       &fetchBody{reader: fetched.response.Get("body").Call("getReader"), abort: abort, contextDone: request.Context().Done()},
	}
	headerAdd := js.FuncOf(func(this js.Value, args []js.Value) any {
		response.Header.Add(args[1].String(), args[0].String())
		return nil
	})
	fetched.response.Get("headers").Call("forEach", headerAdd)
	headerAdd.Release()
	response.ContentLength = -1
	if lengthText := response.Header.Get("Content-Length"); lengthText != "" && !strings.Contains(lengthText, ",") {
		response.ContentLength = int64(js.Global().Call("parseInt", lengthText).Int())
	}
	return response, nil
}

// fetchBody reads a fetch response body stream chunk by chunk, so a
// followed event log arrives as the server writes it.
type fetchBody struct {
	reader      js.Value
	abort       js.Value
	contextDone <-chan struct{}
	pending     []byte
	finished    bool
}

func (b *fetchBody) Read(into []byte) (int, error) {
	if len(b.pending) == 0 {
		if b.finished {
			return 0, io.EOF
		}
		type chunkResult struct {
			chunk    []byte
			finished bool
			err      error
		}
		done := make(chan chunkResult, 1)
		resolved := js.FuncOf(func(this js.Value, args []js.Value) any {
			if args[0].Get("done").Bool() {
				done <- chunkResult{finished: true}
				return nil
			}
			chunkArray := args[0].Get("value")
			chunk := make([]byte, chunkArray.Get("byteLength").Int())
			js.CopyBytesToGo(chunk, chunkArray)
			done <- chunkResult{chunk: chunk}
			return nil
		})
		rejected := js.FuncOf(func(this js.Value, args []js.Value) any {
			done <- chunkResult{err: errors.New("fetch body: " + args[0].Call("toString").String())}
			return nil
		})
		b.reader.Call("read").Call("then", resolved, rejected)
		var read chunkResult
		select {
		case read = <-done:
		case <-b.contextDone:
			b.abort.Call("abort")
			read = <-done
		}
		resolved.Release()
		rejected.Release()
		if read.err != nil {
			return 0, read.err
		}
		if read.finished {
			b.finished = true
			return 0, io.EOF
		}
		b.pending = read.chunk
	}
	n := copy(into, b.pending)
	b.pending = b.pending[n:]
	return n, nil
}

func (b *fetchBody) Close() error {
	b.reader.Call("cancel")
	b.finished = true
	return nil
}
