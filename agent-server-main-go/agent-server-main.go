// Command agent-server runs the CX micro agents in sandboxes, see the
// agentserver package. agent-server-cli and the web GUI call its HTTP API.
//
//	agent-server [-data DIR] [-listen 127.0.0.1:18090] [-agents DIR] [-cx CX]
//	agent-server client -server URL -run RUN -token-file F post|head|listdir|tool ...
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	agentserver "github.com/skycoin/skycoin-cx-agents/agentserver-go"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "client" {
		if err := agentserver.ClientRun(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "agent-server client:", err)
			os.Exit(1)
		}
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := agentserver.ServerRun(ctx, os.Args[1:], os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "agent-server:", err)
		stop()
		os.Exit(1)
	}
}
