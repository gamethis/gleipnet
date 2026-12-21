package validate

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gamethis/gleipnet/spec"
)

func seedCorpus(f *testing.F) {
	root := filepath.Join("..", "testdata", "configs")
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if b, err := os.ReadFile(p); err == nil {
				f.Add(b)
			}
		}
		return nil
	})
	f.Add([]byte(""))
	f.Add([]byte("{}"))
	f.Add([]byte("apiVersion: gleipnet/v1\nkind: ConfigSet\ndevices: [{target: *x}]\n"))
}

// FuzzValidateBytes checks that no input makes the validator panic, and that
// a report is always consistent with its issues.
func FuzzValidateBytes(f *testing.F) {
	seedCorpus(f)
	f.Fuzz(func(t *testing.T, b []byte) {
		r := ValidateBytes(ctx, b)
		if r.Valid != (r.Errors == 0) || r.Errors+r.Warnings != len(r.Issues) {
			t.Fatalf("inconsistent report: %+v", r)
		}
	})
}

// FuzzParseResolve checks that anything the loader accepts also resolves and
// hashes without panicking, and that hashing is deterministic.
func FuzzParseResolve(f *testing.F) {
	seedCorpus(f)
	f.Fuzz(func(t *testing.T, b []byte) {
		cs, errs := spec.Parse(b)
		if len(errs) > 0 {
			return
		}
		rd, _ := spec.Resolve(cs)
		for _, d := range rd {
			if h1, h2 := spec.Hash(d), spec.Hash(d); h1 != h2 {
				t.Fatal("hash not deterministic")
			}
		}
	})
}
