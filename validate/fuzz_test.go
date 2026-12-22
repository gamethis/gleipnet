package validate

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gamethis/gleipnet/platform"
	"github.com/gamethis/gleipnet/platform/fakeplatform"
	"github.com/gamethis/gleipnet/spec"
	"github.com/gamethis/gleipnet/spec/ext"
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
// a report is always consistent with its issues. The core imports no vendor,
// so a fake platform under every known name lets inputs reach the platform
// and semantic checks instead of stopping at CV3007.
func FuzzValidateBytes(f *testing.F) {
	var fakes []platform.Descriptor
	for _, p := range ext.Platforms() {
		fakes = append(fakes, fakeplatform.New(p))
	}
	withPlatforms(f, fakes...)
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
