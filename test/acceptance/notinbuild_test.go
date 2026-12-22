package acceptance

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/gamethis/gleipnet/spec/ext"
	"github.com/gamethis/gleipnet/validate"
)

func pkgOf(t *testing.T, platform string) string {
	t.Helper()
	v, ok := ext.VendorOf(platform)
	if !ok {
		t.Fatalf("%s is not in the vendor index", platform)
	}
	return v.Package(platform)
}

// TestACCVAL018 runs in this package because it imports no vendor plugin:
// the validator's registry is empty here, as in a library that forgot one.
func TestACCVAL018(t *testing.T) {
	doc, err := os.ReadFile(fixture("mock-estate.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	rep := validate.ValidateBytes(context.Background(), doc)
	if rep.Valid || len(rep.Devices) == 0 {
		t.Fatalf("valid=%v devices=%d: a build with no vendor must never pass", rep.Valid, len(rep.Devices))
	}
	for i, d := range rep.Devices {
		want := fmt.Sprintf("devices[%d].target.platform", i)
		var found bool
		for _, is := range rep.IssuesFor(d.Device) {
			found = found || is.Code == validate.CodeNotInBuild && is.Path == want &&
				strings.Contains(is.Message, pkgOf(t, d.Platform))
		}
		if !found {
			t.Errorf("%s: no CV3007 at %s naming its plugin: %v", d.Device, want, rep.IssuesFor(d.Device))
		}
	}
}
