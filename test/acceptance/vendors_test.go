package acceptance

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestACCVAL019 builds a Cisco-only binary: the build tags, not the config,
// decide which vendors validate (ADR-0056 section 4).
func TestACCVAL019(t *testing.T) {
	cisco := filepath.Join(t.TempDir(), "gleip-cisco")
	if runtime.GOOS == "windows" {
		cisco += ".exe"
	}
	build := exec.Command("go", "build", "-tags", "gleip_custom,gleip_cisco", "-o", cisco, "./cmd/gleip")
	build.Dir = repoRoot()
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	defaultBin := bin
	bin = cisco // run() starts bin; no test runs in parallel
	t.Cleanup(func() { bin = defaultBin })
	if r := run(t, nil, "validate", "-f", fixture("mock-estate.yaml"), "--output", "json"); r.code != 0 {
		t.Fatalf("Cisco estate: exit %d\n%s%s", r.code, r.stdout, r.stderr)
	}
	r := run(t, nil, "validate", "-f", fixture("frr-router.yaml"), "--output", "json")
	if r.code != 1 || !strings.Contains(r.stdout, "CV3007") || !strings.Contains(r.stdout, "github.com/gamethis/gleipnet/plugins/frr") {
		t.Fatalf("FRR router on a Cisco-only build: exit %d, want 1 with CV3007\n%s%s", r.code, r.stdout, r.stderr)
	}
}
