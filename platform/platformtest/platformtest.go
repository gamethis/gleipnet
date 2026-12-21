// Package platformtest is the conformance suite every vendor platform
// passes (ADR-0056 section 8). A plugin's test calls Run with each
// descriptor it registers.
package platformtest

import (
	"testing"

	"github.com/gamethis/gleipnet/platform"
	"github.com/gamethis/gleipnet/validate"
)

// Run checks one descriptor. The platform must be registered, as a
// plugin's own init does, so its model profiles load.
func Run(t *testing.T, d platform.Descriptor) {
	t.Helper()
	if err := d.Check(); err != nil {
		t.Fatal(err)
	}
	if reg, ok := platform.Lookup(d.Name); !ok {
		t.Fatalf("%s is not registered", d.Name)
	} else if reg.DisplayName != d.DisplayName {
		t.Errorf("registered %s descriptor differs from the one under test", d.Name)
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
