// Package gleip runs the gleip command. Every main calls Main: the one in
// cmd/gleip and any custom main that imports its own set of vendor plugins
// (ADR-0056). Main holds no vendor: import the plugins the binary should
// carry, for example github.com/gamethis/gleipnet/plugins/defaults.
//
// Unlike spec, validate and platform, this package imports internal/cli and
// gRPC; it is the entry point, not a library.
package gleip

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/gamethis/gleipnet/internal/cli"
)

// Main runs the command line in os.Args and exits with its exit code.
// SIGINT and SIGTERM cancel the running command.
func Main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return cli.Run(ctx, args, cli.OSEnv())
}
