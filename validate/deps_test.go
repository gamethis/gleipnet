package validate

import (
	"os/exec"
	"strings"
	"testing"
)

// TestDependencyBoundary keeps the public library light: spec and validate
// may import only the standard library, yaml.v3 and each other. Importers
// must never pull in device drivers, gRPC or cloud SDKs.
func TestDependencyBoundary(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "-f", "{{if not .Standard}}{{.ImportPath}}{{end}}",
		"ciscoctl.local/ciscoctl/spec", "ciscoctl.local/ciscoctl/validate").Output()
	if err != nil {
		t.Skipf("go list unavailable: %v", err)
	}
	allowed := map[string]bool{
		"ciscoctl.local/ciscoctl/spec":     true,
		"ciscoctl.local/ciscoctl/validate": true,
		"gopkg.in/yaml.v3":                 true,
	}
	for _, p := range strings.Fields(string(out)) {
		if !allowed[p] {
			t.Errorf("public library imports %s", p)
		}
	}
}
