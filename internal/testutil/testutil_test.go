package testutil

import (
	"os"
	"testing"

	"github.com/gamethis/gleipnet/validate"
)

// withVersion sets validate.Version for one test.
func withVersion(t *testing.T, v string) {
	t.Helper()
	old := validate.Version
	validate.Version = v
	t.Cleanup(func() { validate.Version = old })
}

// TestUnversion: every occurrence goes, other text stays, and an empty
// version is a no-op (ReplaceAll with "" would insert the placeholder
// between every byte).
func TestUnversion(t *testing.T) {
	cases := []struct{ name, version, in, want string }{
		{"all occurrences", "v9.9.9", "a v9.9.9 b v9.9.9", "a vX.Y.Z b vX.Y.Z"},
		{"other versions kept", "v9.9.9", "v1.2.3 v9.9.9", "v1.2.3 vX.Y.Z"},
		{"no version present", "v9.9.9", "plain", "plain"},
		{"empty version", "", "abc", "abc"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			withVersion(t, c.version)
			if got := string(Unversion([]byte(c.in))); got != c.want {
				t.Errorf("Unversion(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

// TestVersionStamp keeps task test:version honest. That task sets
// GLEIP_TEST_VERSION and links the test binaries with that version. If the
// stamp is dropped or misspelled, the linker ignores it silently and every
// test would pass against the default version.
func TestVersionStamp(t *testing.T) {
	want := os.Getenv("GLEIP_TEST_VERSION")
	if want == "" {
		t.Skip("GLEIP_TEST_VERSION not set (task test:version sets it)")
	}
	if validate.Version != want {
		t.Fatalf("validate.Version = %q, want %q: -ldflags -X not applied", validate.Version, want)
	}
}
