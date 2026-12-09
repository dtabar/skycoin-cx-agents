package main

import (
	"flag"
	"fmt"
	"io"
	"strings"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// diffShow prints the unified diff of a run, a turn, or one file op.
func diffShow(c *cli, args []string) error {
	flags := flag.NewFlagSet("diff", flag.ContinueOnError)
	op := flags.Int("op", 0, "the diff of this file op")
	turn := flags.Int("turn", 0, "the diff of this turn")
	path := flags.String("path", "", "only this path or folder")
	positional, err := flagsParse(flags, args)
	if err != nil {
		return err
	}
	if err := positionalWant(positional, "RUN"); err != nil {
		return err
	}
	var diff string
	if *op > 0 {
		diff, err = c.client.RunOperationDiff(positional[0], *op)
	} else {
		diff, err = c.client.RunDiff(positional[0], *turn, *path)
	}
	if err != nil {
		return err
	}
	_, err = io.WriteString(c.out, diff)
	return err
}

// pathList is a flag given more than once.
type pathList []string

func (p *pathList) String() string     { return strings.Join(*p, ",") }
func (p *pathList) Set(v string) error { *p = append(*p, v); return nil }

// revert puts the sandbox of a run back to before the run, a turn or an op.
func revert(c *cli, args []string) error {
	flags := flag.NewFlagSet("revert", flag.ContinueOnError)
	var request api.RevertRequest
	flags.StringVar(&request.Before, "before", "", "run, turn:N, op:SEQ or snapshot:ID")
	var paths pathList
	flags.Var(&paths, "path", "only this path or folder (more than once for several)")
	flags.BoolVar(&request.DryRun, "dry-run", false, "list the changes and write nothing")
	flags.BoolVar(&request.Force, "force", false, "revert paths a later run changed too")
	positional, err := flagsParse(flags, args)
	if err != nil {
		return err
	}
	if err := positionalWant(positional, "RUN"); err != nil {
		return err
	}
	request.Paths = paths
	answer, err := c.client.RunRevert(positional[0], request)
	if err != nil {
		return err
	}
	return c.answerPrint(answer, func(w io.Writer) {
		for _, change := range answer.Changes {
			fmt.Fprintf(w, "%s\t%s\t%s -> %s\n", change.Action, change.Path, shortHash(change.Before), shortHash(change.After))
		}
		word := "reverted"
		if answer.DryRun {
			word = "would revert"
		}
		fmt.Fprintf(w, "%s\t%d files, tree %s\nundo\trevert -before snapshot:%s\n", word, len(answer.Changes), answer.TreeHash, answer.HistoryEntry)
	})
}

// shortHash keeps the start of a content hash for a table; the full hash
// is in the -json answer.
func shortHash(hash string) string {
	if len(hash) > 12 {
		return hash[:12]
	}
	return hash
}
