// Command ciscoctl is the Cisco configuration layer: validator, publisher,
// executor and poller, each as a one-shot command or a server.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"ciscoctl.local/ciscoctl/internal/cli"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := cli.Run(ctx, os.Args[1:], cli.OSEnv())
	stop()
	os.Exit(code)
}
