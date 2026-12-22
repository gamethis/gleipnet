package defaults_test

import (
	"errors"
	"os/exec"
	"strings"
	"testing"
)

// TestPluginDependencyBoundary: a vendor plugin imports only the public
// packages and its own (ADR-0056 section 1), never internal/, gRPC,
// protobuf or validate. depguard's vendor-boundary rule denies only
// internal/. Each vendor module has its own TestDependencyBoundary; this one
// checks the default set as plugins/defaults builds it, indirect imports too.
func TestPluginDependencyBoundary(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "-f", "{{if not .Standard}}{{.ImportPath}}{{end}}",
		"github.com/gamethis/gleipnet/plugins/...").Output()
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			t.Skipf("go tool unavailable: %v", err)
		}
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			t.Fatalf("go list failed: %v\n%s", err, ee.Stderr)
		}
		t.Fatalf("go list failed: %v", err)
	}
	allowed := map[string]bool{
		"github.com/gamethis/gleipnet/platform":      true,
		"github.com/gamethis/gleipnet/spec":          true,
		"github.com/gamethis/gleipnet/spec/ext":      true,
		"github.com/gamethis/gleipnet/validate/rule": true,
		"gopkg.in/yaml.v3":                           true,
	}
	const own = "github.com/gamethis/gleipnet/plugins/"
	var plugins int
	seen := map[string]bool{}
	for _, p := range strings.Fields(string(out)) {
		seen[p] = true
		switch {
		case strings.HasPrefix(p, own):
			plugins++
		case !allowed[p]:
			t.Errorf("a vendor plugin imports %s", p)
		}
	}
	// Guard against a vacuous pass: go list must have walked the plugins.
	if plugins < 7 || !seen["github.com/gamethis/gleipnet/platform"] {
		t.Fatalf("go list saw %d plugin packages and platform=%v: %s", plugins, seen["github.com/gamethis/gleipnet/platform"], out)
	}
}
