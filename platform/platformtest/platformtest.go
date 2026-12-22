// Package platformtest is the conformance suite every vendor platform
// passes (ADR-0056 section 8). A plugin's test calls Run with each
// descriptor it registers.
package platformtest

import (
	"io/fs"
	"testing"

	"github.com/gamethis/gleipnet/platform"
	"github.com/gamethis/gleipnet/validate"
)

// Run checks the descriptor registered under name, as the plugin's own
// init registers it: that is the one validation uses.
func Run(t *testing.T, name string) {
	t.Helper()
	d, ok := platform.Lookup(name)
	if !ok {
		t.Fatalf("%s is not registered; import its package", name)
	}
	if err := d.Check(); err != nil {
		t.Fatal(err)
	}
	t.Run("features", func(t *testing.T) {
		for _, f := range platform.FeatureNames() {
			if _, ok := d.Features[f]; !ok {
				t.Errorf("%s does not answer core feature %s", d.Name, f)
			}
		}
	})
	t.Run("interface names", func(t *testing.T) {
		if len(d.GoodInterfaceNames) == 0 || len(d.BadInterfaceNames) == 0 {
			t.Errorf("%s needs sample good and bad interface names", d.Name)
		}
		for _, n := range d.GoodInterfaceNames {
			if !d.InterfaceName.MatchString(n) {
				t.Errorf("%s rejects good interface name %q", d.Name, n)
			}
		}
		for _, n := range d.BadInterfaceNames {
			if d.InterfaceName.MatchString(n) {
				t.Errorf("%s accepts bad interface name %q", d.Name, n)
			}
		}
	})
	t.Run("transports", func(t *testing.T) {
		if len(d.Transports) == 0 {
			t.Errorf("%s offers no transport", d.Name)
		}
	})
	t.Run("model profiles", func(t *testing.T) {
		if d.Models == nil {
			return
		}
		cat, err := validate.LoadCatalog(d.Models)
		if err != nil {
			t.Fatal(err)
		}
		// A profile for another platform is skipped by a catalog read in a
		// build without that platform, so count files against profiles.
		files, err := fs.Glob(d.Models, "*.yaml")
		if err != nil {
			t.Fatal(err)
		}
		if len(files) != len(cat.Profiles()) {
			t.Errorf("%s ships %d profile files but %d load as %s profiles", d.Name, len(files), len(cat.Profiles()), d.Name)
		}
		for _, p := range cat.Profiles() {
			if p.Platform != d.Name {
				t.Errorf("profile %s is for %s, not %s", p.Name, p.Platform, d.Name)
			}
			// ADR-0007: a verified profile cites its source and check date.
			if p.Verified && (p.Source.URL == "" || p.Source.Checked == "") {
				t.Errorf("profile %s is verified but cites no source URL and check date", p.Name)
			}
		}
	})
}
