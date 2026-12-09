package main

import (
	"errors"
	"flag"
	"io"
	"os"
	"strings"
	"time"

	agenttrace "github.com/skycoin/skycoin-cx-agents/agenttrace-go"
)

// serveTrace writes the llm and tool events of the requests serve and stub
// answer to a trace file, the model side of the trace of a run. A nil
// serveTrace writes nothing.
type serveTrace struct {
	file   *os.File
	writer *agenttrace.StreamWriter
	tracer *agenttrace.ExchangeTracer
}

func serveTraceStart(path string) (*serveTrace, error) {
	if path == "" {
		return nil, nil
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return nil, err
	}
	return &serveTrace{file: file, writer: agenttrace.StreamWriterMake(file), tracer: agenttrace.ExchangeTracerMake(agenttrace.SourceModel)}, nil
}

func (t *serveTrace) exchangeWrite(url string, request []byte, status int, reply []byte, arrival time.Time) error {
	if t == nil {
		return nil
	}
	return t.writer.StreamEventsWrite(t.tracer.ExchangeEvents(agenttrace.Exchange{URL: url, Request: request, Status: status, Reply: reply, StartNano: arrival.UnixNano(), EndNano: time.Now().UnixNano()})...)
}

// finish writes the tool calls of the last reply, which no request
// answered, and closes the file.
func (t *serveTrace) finish() error {
	if t == nil {
		return nil
	}
	err := t.writer.StreamEventsWrite(t.tracer.ExchangeFinish()...)
	return errors.Join(err, t.file.Close())
}

// runTrace joins the traces of one run, the NDJSON of serve -trace and the
// text trace of cx --trace, into one NDJSON trace ordered by time. A file
// named *.tape.txt or *.tape is read as the tape of a run.
func runTrace(args []string) error {
	flags := flag.NewFlagSet("trace", flag.ExitOnError)
	output := flags.String("o", "", "file that receives the joined trace, standard output when empty")
	flags.Parse(args)
	if flags.NArg() == 0 {
		return errors.New("usage: backendstore trace [-o FILE] TRACE...")
	}
	var traces [][]agenttrace.Event
	for _, path := range flags.Args() {
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		read := agenttrace.EventsRead
		if strings.HasSuffix(path, ".tape.txt") || strings.HasSuffix(path, ".tape") {
			read = func(r io.Reader) ([]agenttrace.Event, error) { return agenttrace.TapeEventsRead(r, "") }
		}
		events, err := read(file)
		file.Close()
		if err != nil {
			return errors.Join(errors.New(path), err)
		}
		traces = append(traces, events)
	}
	out := os.Stdout
	if *output != "" {
		file, err := os.Create(*output)
		if err != nil {
			return err
		}
		defer file.Close()
		out = file
	}
	return agenttrace.EventsWrite(out, agenttrace.EventsMerge(traces...))
}
