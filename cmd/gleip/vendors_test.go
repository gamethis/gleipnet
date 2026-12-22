package main

import (
	"os"
	"strings"
	"testing"

	"github.com/gamethis/gleipnet/spec/ext"
)

// TestVendorFiles: every indexed vendor has its file here, with the build
// line of its set (ADR-0056 section 4), importing every one of its platform
// packages.
func TestVendorFiles(t *testing.T) {
	for _, v := range ext.Vendors() {
		b, err := os.ReadFile("vendor_" + v.Name + ".go")
		if err != nil {
			t.Errorf("%s: %v", v.Name, err)
			continue
		}
		src := string(b)
		want := "//go:build gleip_full || gleip_" + v.Name + "\n"
		if v.Default {
			want = "//go:build !gleip_custom || gleip_" + v.Name + "\n"
		}
		if !strings.HasPrefix(src, want) {
			t.Errorf("vendor_%s.go must start with %q", v.Name, want)
		}
		for _, p := range v.Platforms {
			if !strings.Contains(src, `"`+v.Package(p)+`"`) {
				t.Errorf("vendor_%s.go does not import %s", v.Name, v.Package(p))
			}
		}
	}
}
