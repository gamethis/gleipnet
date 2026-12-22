package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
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

// TestVendorFilesIndexed: every vendor_<name>.go here names an indexed
// vendor. The Taskfile's VENDORS precondition only checks that the file
// exists, so a file left behind after a vendor is renamed or removed would
// let task build VENDORS=<old name> pass it.
func TestVendorFilesIndexed(t *testing.T) {
	files, err := filepath.Glob("vendor_*.go")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no vendor_*.go files: the test runs from the wrong directory")
	}
	for _, f := range files {
		name := strings.TrimSuffix(strings.TrimPrefix(f, "vendor_"), ".go")
		if strings.HasSuffix(name, "_test") {
			continue
		}
		if !slices.ContainsFunc(ext.Vendors(), func(v ext.Vendor) bool { return v.Name == name }) {
			t.Errorf("%s names vendor %q, which is not in the index", f, name)
		}
	}
}

// TestBuildTagsLinkVendors: the tags decide which vendor packages the gleip
// command links (ADR-0056 section 4), checked against what go list resolves,
// not the file text. It catches a vendor import in main.go, gleip or
// internal/cli (every build would carry that vendor), a vendor file that
// imports another vendor, a commented-out import and a misspelt build line.
func TestBuildTagsLinkVendors(t *testing.T) {
	all := ext.Vendors()
	defaults := slices.DeleteFunc(ext.Vendors(), func(v ext.Vendor) bool { return !v.Default })
	every := "gleip_custom"
	for _, v := range all {
		every += ",gleip_" + v.Name
	}
	cases := []struct {
		tags string
		want []ext.Vendor
	}{
		{"", defaults},
		{"gleip_full", all},
		{"gleip_custom", nil},
		{every, all},
	}
	for _, v := range all {
		cases = append(cases, struct {
			tags string
			want []ext.Vendor
		}{"gleip_custom,gleip_" + v.Name, []ext.Vendor{v}})
	}
	for _, c := range cases {
		name := c.tags
		if name == "" {
			name = "no tags"
		}
		t.Run(name, func(t *testing.T) { checkLinked(t, c.tags, c.want) })
	}
}

// TestTaskBuildVendors: task build VENDORS=<list> turns the list into the
// build tags of the set it names (README, ADR-0056 section 4), and refuses a
// vendor with no file here. The tags are read from task build --dry, then
// resolved by go list, so the test covers the Taskfile and the build lines
// together.
func TestTaskBuildVendors(t *testing.T) {
	all := ext.Vendors()
	defaults := slices.DeleteFunc(ext.Vendors(), func(v ext.Vendor) bool { return !v.Default })
	var names []string
	for _, v := range all {
		names = append(names, v.Name)
	}
	type tc struct {
		name    string
		vendors *string // nil leaves VENDORS unset, as build:check-static and the release do
		want    []ext.Vendor
	}
	str := func(s string) *string { return &s }
	cases := []tc{
		{"unset", nil, defaults},
		{"empty", str(""), defaults},
		{"full", str("full"), all},
		{"list", str(strings.Join(names, ",")), all},
	}
	for _, v := range all {
		cases = append(cases, tc{v.Name, str(v.Name), []ext.Vendor{v}})
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, err := taskBuildDry(t, c.vendors)
			if err != nil {
				t.Fatalf("task build --dry: %v\n%s", err, out)
			}
			m := tagsFlag.FindAllStringSubmatch(out, -1)
			if len(m) != 1 {
				t.Fatalf("want one go build -tags line, got %d:\n%s", len(m), out)
			}
			checkLinked(t, m[0][1], c.want)
		})
	}
	// Each would build another set than asked: go build splits -tags on
	// spaces, and gleip_custom turns gleip_full's default vendors off.
	for _, bad := range []string{"nosuch", " cisco", "cisco, frr", "frr cisco", "full,cisco", "cisco,", ",frr", "cisco,,frr"} {
		t.Run("rejects "+bad, func(t *testing.T) {
			out, err := taskBuildDry(t, str(bad))
			if err == nil || !strings.Contains(out, "names a vendor with no cmd/gleip/vendor_<name>.go") {
				t.Fatalf("task build VENDORS=%q: err %v, want the precondition to fail\n%s", bad, err, out)
			}
		})
	}
}

var tagsFlag = regexp.MustCompile(`go -C cmd/gleip build .*-tags "([^"]*)"`)

// taskBuildDry prints the commands of task build for linux/amd64 without
// running them. vendors nil leaves VENDORS unset, also in the environment.
func taskBuildDry(t *testing.T, vendors *string) (string, error) {
	t.Helper()
	args := []string{"tool", "-modfile=tools/go.mod", "task", "build", "--dry", "PLATFORMS=linux/amd64"}
	if vendors != nil {
		args = append(args, "VENDORS="+*vendors)
	}
	cmd := exec.Command("go", args...)
	cmd.Dir = filepath.Join("..", "..")
	cmd.Env = slices.DeleteFunc(os.Environ(), func(e string) bool { return strings.HasPrefix(e, "VENDORS=") })
	out, err := cmd.CombinedOutput()
	if errors.Is(err, exec.ErrNotFound) {
		t.Skipf("go tool unavailable: %v", err)
	}
	return string(out), err
}

// checkLinked fails unless the gleip command, built with tags, links every
// platform package of the vendors in want and nothing of any other vendor.
func checkLinked(t *testing.T, tags string, want []ext.Vendor) {
	t.Helper()
	cmd := exec.Command("go", "list", "-deps", "-tags", tags, "-f", "{{.ImportPath}}", ".")
	out, err := cmd.Output()
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			t.Skipf("go tool unavailable: %v", err)
		}
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			t.Fatalf("go list -tags %q: %v\n%s", tags, err, ee.Stderr)
		}
		t.Fatalf("go list -tags %q: %v", tags, err)
	}
	deps := map[string]bool{}
	for _, p := range strings.Fields(string(out)) {
		deps[p] = true
	}
	// Guard against a vacuous pass: go list must have walked the command.
	if !deps["github.com/gamethis/gleipnet/gleip"] {
		t.Fatalf("go list -tags %q did not reach package gleip:\n%s", tags, out)
	}
	if deps["github.com/gamethis/gleipnet/plugins/defaults"] {
		t.Errorf("tags %q link plugins/defaults, which carries the default set into every build", tags)
	}
	for _, v := range ext.Vendors() {
		in := slices.ContainsFunc(want, func(w ext.Vendor) bool { return w.Name == v.Name })
		for _, p := range v.Platforms {
			if deps[v.Package(p)] != in {
				t.Errorf("tags %q: %s linked %v, want %v", tags, v.Package(p), !in, in)
			}
		}
		if in {
			continue
		}
		for p := range deps {
			if p == v.Module || strings.HasPrefix(p, v.Module+"/") {
				t.Errorf("tags %q link %s of vendor %s, which the build leaves out", tags, p, v.Name)
			}
		}
	}
}

// TestCoreTestsImportNoPlugin: the tests of the core packages import no
// vendor plugin; a test that needs a platform registers one from
// platform/fakeplatform. A test that needs a real vendor lives in
// cmd/gleip/vendortests, so the core module never requires a plugin module
// (ADR-0056 section 3). go list applies only the default build tags, so
// test/container, behind the container tag, is not checked here.
func TestCoreTestsImportNoPlugin(t *testing.T) {
	const mod = "github.com/gamethis/gleipnet/"
	out, err := exec.Command("go", "list", "-test", "-f", "{{.ImportPath}} {{join .Deps \" \"}}", mod+"...").Output()
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			t.Skipf("go tool unavailable: %v", err)
		}
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			t.Fatalf("go list failed: %v\n%s", err, ee.Stderr)
		}
		t.Fatalf("go list failed: %v", err)
	}
	var core int
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		rel := strings.TrimPrefix(strings.TrimSuffix(fields[0], ".test"), mod)
		if strings.HasPrefix(rel, "plugins/") || strings.HasPrefix(rel, "cmd/gleip") {
			continue
		}
		core++
		for _, d := range fields[1:] {
			if strings.HasPrefix(d, mod+"plugins/") {
				t.Errorf("%s reaches %s; move the test to cmd/gleip/vendortests or use fakeplatform", fields[0], d)
			}
		}
	}
	// Guard against a vacuous pass: go list must have walked the core.
	if core < 10 {
		t.Fatalf("go list saw %d core packages:\n%s", core, out)
	}
}
