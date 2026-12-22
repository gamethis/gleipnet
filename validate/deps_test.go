package validate

import (
	"encoding/json"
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

// TestCoreModuleRequiresNoNestedModule: the core go.mod requires no module of
// this repository (vendor plugins, cmd/gleip), only third-party ones
// (ADR-0056 section 3). The compiler enforces "core tests import no plugin"
// only while that holds: add the require and a replace line, and a core test
// may import a plugin with go vet and go mod tidy both clean. go list -deps
// does not see test imports, so TestDependencyBoundary does not either.
func TestCoreModuleRequiresNoNestedModule(t *testing.T) {
	out, err := exec.Command("go", "mod", "edit", "-json", "../go.mod").Output()
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			t.Skipf("go tool unavailable: %v", err)
		}
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			t.Fatalf("go mod edit failed: %v\n%s", err, ee.Stderr)
		}
		t.Fatalf("go mod edit failed: %v", err)
	}
	var mod struct {
		Module  struct{ Path string }
		Require []struct{ Path string }
	}
	if err := json.Unmarshal(out, &mod); err != nil {
		t.Fatalf("go mod edit -json: %v\n%s", err, out)
	}
	// Guard against a vacuous pass: this must be the core's go.mod.
	const core = "github.com/gamethis/gleipnet"
	if mod.Module.Path != core || len(mod.Require) == 0 {
		t.Fatalf("read module %q with %d requires, want %s with its dependencies", mod.Module.Path, len(mod.Require), core)
	}
	for _, r := range mod.Require {
		if r.Path == core || strings.HasPrefix(r.Path, core+"/") {
			t.Errorf("the core go.mod requires %s; core tests must not reach a plugin or the binary", r.Path)
		}
	}
}
