package validatetest

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/gamethis/gleipnet/internal/testutil"
	"github.com/gamethis/gleipnet/validate"
)

// FuzzValidateBytesVendors is FuzzValidateBytes with the real vendors and
// their model profiles registered, so inputs reach the model, firmware,
// port and scale checks that the core's fake platforms cannot.
func FuzzValidateBytesVendors(f *testing.F) {
	root := filepath.Join(testutil.RepoRoot(f), "testdata", "configs")
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if b, err := os.ReadFile(p); err == nil {
				f.Add(b)
			}
		}
		return nil
	})
	f.Fuzz(func(t *testing.T, b []byte) {
		r := validate.ValidateBytes(context.Background(), b)
		if r.Valid != (r.Errors == 0) || r.Errors+r.Warnings != len(r.Issues) {
			t.Fatalf("inconsistent report: %+v", r)
		}
	})
}
