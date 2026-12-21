package acceptance

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/gamethis/gleipnet/spec"
)

type catalog struct {
	CurrentPhase int      `yaml:"current_phase"`
	Features     []string `yaml:"features"`
	Cases        []acase  `yaml:"cases"`
}

type acase struct {
	ID       string   `yaml:"id"`
	Title    string   `yaml:"title"`
	Given    string   `yaml:"given"`
	When     string   `yaml:"when"`
	Then     string   `yaml:"then"`
	Phase    int      `yaml:"phase"`
	Level    string   `yaml:"level"`
	Status   string   `yaml:"status"`
	Notes    string   `yaml:"notes"`
	Features []string `yaml:"features"`
	Types    []string `yaml:"types"`
}

func loadCatalog(t *testing.T) catalog {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoRoot(), "test", "acceptance", "catalog.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	var c catalog
	if err := dec.Decode(&c); err != nil {
		t.Fatalf("catalog.yaml: %v", err)
	}
	return c
}

// specTypes lists every struct type reachable from spec.ConfigSet.
func specTypes() map[string]reflect.Type {
	seen := map[string]reflect.Type{}
	var walk func(reflect.Type)
	walk = func(t reflect.Type) {
		for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice || t.Kind() == reflect.Map {
			t = t.Elem()
		}
		if t.Kind() != reflect.Struct {
			return
		}
		if f, ok := t.FieldByName("Items"); ok && strings.HasPrefix(t.Name(), "Managed[") {
			walk(f.Type)
			return
		}
		if _, ok := seen[t.Name()]; ok {
			return
		}
		seen[t.Name()] = t
		for _, f := range spec.FieldsOf(t) {
			walk(f.Type)
		}
	}
	walk(reflect.TypeOf(spec.ConfigSet{}))
	return seen
}

var accFunc = regexp.MustCompile(`(?m)^func (TestACC[A-Z]+[0-9]+)\(`)

func TestCatalogComplete(t *testing.T) {
	c := loadCatalog(t)
	ids := map[string]bool{}
	featureCovered := map[string]bool{}
	typeCovered := map[string]bool{}
	known := map[string]bool{}
	for _, f := range c.Features {
		known[f] = true
	}
	idRE := regexp.MustCompile(`^ACC-[A-Z]+-[0-9]{3}$`)
	for _, k := range c.Cases {
		switch {
		case !idRE.MatchString(k.ID):
			t.Errorf("%s: id must look like ACC-AREA-NNN", k.ID)
		case ids[k.ID]:
			t.Errorf("%s: duplicate id", k.ID)
		}
		ids[k.ID] = true
		if k.Title == "" || k.Phase < 1 {
			t.Errorf("%s: needs a title and a phase", k.ID)
		}
		if k.Level != "fake" && k.Level != "lab" && k.Level != "container" {
			t.Errorf("%s: level %q, want fake, lab or container", k.ID, k.Level)
		}
		if k.Status != "implemented" && k.Status != "planned" {
			t.Errorf("%s: status %q, want implemented or planned", k.ID, k.Status)
		}
		if k.Status == "planned" && k.Phase <= c.CurrentPhase {
			t.Errorf("%s: phase %d is at or below current_phase %d but still planned", k.ID, k.Phase, c.CurrentPhase)
		}
		for _, f := range k.Features {
			if !known[f] {
				t.Errorf("%s: feature %q is not in the features list", k.ID, f)
			}
			featureCovered[f] = true
		}
		for _, ty := range k.Types {
			typeCovered[ty] = true
		}
	}
	for _, f := range c.Features {
		if !featureCovered[f] {
			t.Errorf("feature %s has no acceptance case", f)
		}
	}
	types := specTypes()
	var missing []string
	for name := range types {
		if !typeCovered[name] {
			missing = append(missing, name)
		}
	}
	sort.Strings(missing)
	for _, m := range missing {
		t.Errorf("spec type %s has no acceptance case", m)
	}
	for ty := range typeCovered {
		if _, ok := types[ty]; !ok {
			t.Errorf("catalog names spec type %s, which does not exist", ty)
		}
	}

	// Test functions and implemented cases must match one to one. A case's
	// level says where its test lives: container cases in test/container
	// (ADR-0055), the others in test/acceptance.
	funcs := map[string]string{} // test function -> directory it was found in
	for _, dir := range []string{"acceptance", "container"} {
		files, _ := filepath.Glob(filepath.Join(repoRoot(), "test", dir, "*_test.go"))
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			for _, m := range accFunc.FindAllStringSubmatch(string(b), -1) {
				funcs[m[1]] = dir
			}
		}
	}
	impl := 0
	for _, k := range c.Cases {
		fn := "Test" + strings.ReplaceAll(k.ID, "-", "")
		dir, found := funcs[fn]
		if k.Status == "implemented" {
			impl++
			want := "acceptance"
			if k.Level == "container" {
				want = "container"
			}
			switch {
			case !found:
				t.Errorf("%s is implemented but %s does not exist", k.ID, fn)
			case dir != want:
				t.Errorf("%s is level %s, so %s belongs in test/%s, not test/%s", k.ID, k.Level, fn, want, dir)
			}
		} else if found {
			t.Errorf("%s exists but %s is marked planned", fn, k.ID)
		}
		delete(funcs, fn)
	}
	for fn := range funcs {
		t.Errorf("%s has no case in catalog.yaml", fn)
	}
	t.Logf("acceptance: %d cases, %d implemented, %d planned; %d features; %d spec types covered",
		len(c.Cases), impl, len(c.Cases)-impl, len(c.Features), len(types))
}
