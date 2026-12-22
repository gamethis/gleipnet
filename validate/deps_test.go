package validate

import (
	"errors"
	"os/exec"
	"strings"
	"testing"
)

// TestDependencyBoundary keeps the public library light: spec, validate and
// the platform registry may import only the standard library, yaml.v3 and
// each other (ADR-0056 section 1). Importers
// must never pull in device drivers, gRPC or cloud SDKs.
func TestDependencyBoundary(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "-f", "{{if not .Standard}}{{.ImportPath}}{{end}}",
		"github.com/gamethis/gleipnet/spec", "github.com/gamethis/gleipnet/validate",
		"github.com/gamethis/gleipnet/platform/...").Output()
	if err != nil {
		// Skip only when the go tool is missing. A failing go list (a wrong
		// module path after a rename, for one) must fail, not pass vacuously.
		if errors.Is(err, exec.ErrNotFound) {
			t.Skipf("go tool unavailable: %v", err)
		}
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			t.Fatalf("go list failed: %v\n%s", err, ee.Stderr)
		}
		t.Fatalf("go list failed: %v", err)
	}
	seen := map[string]bool{}
	allowed := map[string]bool{
		"github.com/gamethis/gleipnet/spec":                  true,
		"github.com/gamethis/gleipnet/spec/ext":              true,
		"github.com/gamethis/gleipnet/validate":              true,
		"github.com/gamethis/gleipnet/validate/rule":         true,
		"github.com/gamethis/gleipnet/platform":              true,
		"github.com/gamethis/gleipnet/platform/fakeplatform": true,
		"github.com/gamethis/gleipnet/platform/platformtest": true,
		"gopkg.in/yaml.v3":                                   true,
	}
	for _, p := range strings.Fields(string(out)) {
		seen[p] = true
		if !allowed[p] {
			t.Errorf("public library imports %s", p)
		}
	}
	// The allow-list must match what go list reports, or the loop checks nothing.
	for p := range allowed {
		if !seen[p] {
			t.Errorf("go list did not report %s: allow-list is stale", p)
		}
	}
}
