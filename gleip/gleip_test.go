package gleip

import (
	"testing"

	"github.com/gamethis/gleipnet/internal/cli"
	"github.com/gamethis/gleipnet/platform"
)

func TestRun(t *testing.T) {
	if code := run([]string{"version"}); code != cli.ExitOK {
		t.Fatalf("gleip version exited %d, want %d", code, cli.ExitOK)
	}
	// Exit codes are public API: an unknown command is a usage error.
	if code := run([]string{"no-such-command"}); code != cli.ExitUsage {
		t.Fatalf("an unknown command exited %d, want %d", code, cli.ExitUsage)
	}
	if code := run(nil); code != cli.ExitUsage {
		t.Fatalf("no command exited %d, want %d", code, cli.ExitUsage)
	}
}

// TestNoVendor: Main holds no vendor (ADR-0056 section 4). A custom main
// picks its vendors by import; if this package or internal/cli imported a
// plugin, every build would carry that vendor and VENDORS could not leave it
// out. This test binary links only gleip and its imports, so no platform may
// be registered.
func TestNoVendor(t *testing.T) {
	if names := platform.Names(); len(names) != 0 {
		t.Fatalf("package gleip registers platforms %v; it must import no vendor plugin", names)
	}
}
