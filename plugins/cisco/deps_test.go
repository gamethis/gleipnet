package cisco

import (
	"errors"
	"os/exec"
	"strings"
	"testing"
)

// TestDependencyBoundary: this vendor module imports only the public
// packages and its own (ADR-0056 section 1), never internal/, gRPC,
// protobuf or validate. depguard's vendor-boundary rule denies only
// internal/, and the same test in plugins/defaults sees only the plugins
// that module requires; this one holds for the module on its own.
func TestDependencyBoundary(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "-f", "{{if not .Standard}}{{.ImportPath}}{{end}}", "./...").Output()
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
	const own = "github.com/gamethis/gleipnet/plugins/cisco"
	var packages int
	seen := map[string]bool{}
	for _, p := range strings.Fields(string(out)) {
		seen[p] = true
		switch {
		case p == own || strings.HasPrefix(p, own+"/"):
			packages++
		case !allowed[p]:
			t.Errorf("the cisco plugin imports %s", p)
		}
	}
	// Guard against a vacuous pass: go list must have walked the plugin.
	if packages < 4 || !seen["github.com/gamethis/gleipnet/platform"] {
		t.Fatalf("go list saw %d plugin packages and platform=%v: %s", packages, seen["github.com/gamethis/gleipnet/platform"], out)
	}
}
