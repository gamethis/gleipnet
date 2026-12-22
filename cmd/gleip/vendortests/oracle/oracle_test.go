// Package oracle pins the externally visible results of the validator —
// JSON Schema, report JSON and per-device hashes for every fixture — so a
// rework of the schema source (ADR-0013) can prove it changed nothing.
// Regenerate only on purpose: go test ./cmd/gleip/vendortests/oracle -update.
package oracle

import (
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gamethis/gleipnet/internal/testutil"
	"github.com/gamethis/gleipnet/spec"
	"github.com/gamethis/gleipnet/validate"
)

func TestSchemaOracle(t *testing.T) {
	testutil.Golden(t, "oracle/schema.json", append(spec.JSONSchema(), '\n'))
}

type deviceHash struct {
	Device string `json:"device"`
	Hash   string `json:"hash"`
}

type result struct {
	Report *validate.Report `json:"report"`
	Hashes []deviceHash     `json:"hashes,omitempty"`
}

func TestFixtureOracle(t *testing.T) {
	root := filepath.Join(testutil.RepoRoot(t), "testdata", "configs")
	var files []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".yaml") {
			files = append(files, p)
		}
		return err
	})
	if err != nil || len(files) == 0 {
		t.Fatalf("no fixtures: %v", err)
	}
	for _, f := range files {
		rel, _ := filepath.Rel(root, f)
		name := strings.TrimSuffix(filepath.ToSlash(rel), ".yaml")
		t.Run(name, func(t *testing.T) {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			res := result{Report: validate.ValidateBytes(context.Background(), b)}
			if cs, errs := spec.Parse(b); len(errs) == 0 {
				devs, _ := spec.Resolve(cs)
				for _, d := range devs {
					res.Hashes = append(res.Hashes, deviceHash{d.Target.Device, spec.Hash(d)})
				}
			}
			var buf bytes.Buffer
			enc := json.NewEncoder(&buf)
			enc.SetIndent("", "  ")
			if err := enc.Encode(res); err != nil {
				t.Fatal(err)
			}
			testutil.Golden(t, "oracle/"+name+".json", buf.Bytes())
		})
	}
}
