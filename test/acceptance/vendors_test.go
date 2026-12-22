package acceptance

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/gamethis/gleipnet/spec/ext"
)

var platformLine = regexp.MustCompile(`(?m)^\s*platform:\s*(\w+)`)

// TestACCVAL019 builds one binary per vendor: the build tags, not the
// config, decide which vendors validate (ADR-0056 section 4). Each binary
// accepts the fixtures of its own platforms and rejects every other one with
// CV3007 naming the missing plugin.
func TestACCVAL019(t *testing.T) {
	fixtures := map[string][]string{} // fixture: its platforms
	for _, f := range []string{"mock-estate.yaml", "frr-router.yaml"} {
		b, err := os.ReadFile(fixture(f))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range platformLine.FindAllStringSubmatch(string(b), -1) {
			fixtures[f] = append(fixtures[f], m[1])
		}
	}
	dir := t.TempDir()
	for _, v := range ext.Vendors() {
		t.Run(v.Name, func(t *testing.T) {
			path, err := buildGleip(dir, "gleip_custom,gleip_"+v.Name)
			if err != nil {
				t.Fatal(err)
			}
			for f, plats := range fixtures {
				r := runBin(t, path, nil, "validate", "-f", fixture(f), "--output", "json")
				i := slices.IndexFunc(plats, func(p string) bool { return !slices.Contains(v.Platforms, p) })
				if i < 0 {
					if r.code != 0 {
						t.Errorf("%s: exit %d, want 0\n%s%s", f, r.code, r.stdout, r.stderr)
					}
					continue
				}
				if r.code != 1 || !strings.Contains(r.stdout, "CV3007") || !strings.Contains(r.stdout, pkgOf(t, plats[i])) {
					t.Errorf("%s: exit %d, want 1 with CV3007 naming %s\n%s%s", f, r.code, pkgOf(t, plats[i]), r.stdout, r.stderr)
				}
			}
		})
	}
}
