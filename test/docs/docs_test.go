// Package docs keeps the documentation site true (ADR-0014). It builds the
// real gleip binary, re-runs every command a page shows, and fails when the
// page's output, exit code or quoted file differs from what the binary does
// now. It also generates the rule catalog page from validate.Rules(), and
// checks every relative link and anchor in the repo's Markdown (links_test.go).
//
// Markers, each an HTML comment on its own line, invisible on the site:
//
//	<!-- demo-file: demo/01-single-switch.yaml -->
//	  the next fenced block must equal that file.
//	<!-- demo-run: validate -f demo/01-single-switch.yaml --output table | exit 0 -->
//	  the next fenced block must equal stdout then stderr of that command,
//	  run from the repo root with no GLEIP_* variables; leading KEY=VALUE
//	  words set environment variables. The binary carries the test's own
//	  validate.Version, and output shows it as vX.Y.Z,
//	  so pages never hold a version string (ADR-0057).
//
// Regenerate after an intended change: task docs:update
package docs

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/gamethis/gleipnet/internal/testutil"
	"github.com/gamethis/gleipnet/validate"
)

var bin string

func TestMain(m *testing.M) {
	flag.Parse()
	dir, err := os.MkdirTemp("", "gleip-docs-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	bin = filepath.Join(dir, "gleip")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	stamp := "-X " + reflect.TypeFor[validate.Context]().PkgPath() + ".Version=" + validate.Version
	// The full vendor set, so the rules page lists every in-tree vendor
	// (ADR-0056 section 7).
	build := exec.Command("go", "build", "-tags", "gleip_full", "-ldflags", stamp, "-o", bin, ".")
	build.Dir = filepath.Join(root(), "cmd", "gleip") // its own module (ADR-0056)
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "build gleip: %v\n%s", err, out)
		os.Exit(2)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func root() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..")
}

var (
	markerRe = regexp.MustCompile(`^<!-- demo-(file|run): (.+?) -->$`)
	runRe    = regexp.MustCompile(`^(.*?) \| exit (\d+)$`)
)

// TestDemoPages re-runs every marked command and file on every page.
func TestDemoPages(t *testing.T) {
	var pages []string
	err := filepath.WalkDir(filepath.Join(root(), "docs"), func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".md") {
			pages = append(pages, p)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	marked := 0
	for _, p := range pages {
		n := checkPage(t, p)
		marked += n
	}
	if marked < 10 {
		t.Fatalf("only %d marked blocks found; markers missing?", marked)
	}
}

func checkPage(t *testing.T, path string) int {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	crlf := bytes.Contains(raw, []byte("\r\n"))
	lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
	rel, _ := filepath.Rel(root(), path)
	count, changed := 0, false
	for i := 0; i < len(lines); i++ {
		m := markerRe.FindStringSubmatch(strings.TrimSpace(lines[i]))
		if m == nil {
			continue
		}
		count++
		start, end, ok := nextBlock(lines, i+1)
		if !ok {
			t.Errorf("%s:%d: marker has no fenced block after it", rel, i+1)
			continue
		}
		var want string
		switch m[1] {
		case "file":
			b, err := os.ReadFile(filepath.Join(root(), filepath.FromSlash(m[2])))
			if err != nil {
				t.Errorf("%s:%d: %v", rel, i+1, err)
				continue
			}
			want = strings.TrimRight(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")
		case "run":
			r := runRe.FindStringSubmatch(m[2])
			if r == nil {
				t.Errorf("%s:%d: demo-run needs '<args> | exit N'", rel, i+1)
				continue
			}
			wantCode, _ := strconv.Atoi(r[2])
			out, code := run(t, r[1])
			if code != wantCode {
				t.Errorf("%s:%d: %q exit %d, page says %d", rel, i+1, r[1], code, wantCode)
			}
			want = strings.TrimRight(out, "\n")
		}
		got := strings.Join(lines[start:end], "\n")
		if got == want {
			continue
		}
		if *testutil.Update {
			repl := strings.Split(want, "\n")
			lines = append(lines[:start], append(repl, lines[end:]...)...)
			changed = true
			continue
		}
		t.Errorf("%s:%d: block differs from %s %s (run task docs:update)\n--- page\n%s\n--- now\n%s", rel, i+1, m[1], m[2], got, want)
	}
	if changed {
		out := strings.Join(lines, "\n")
		if crlf {
			out = strings.ReplaceAll(out, "\n", "\r\n")
		}
		if err := os.WriteFile(path, []byte(out), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return count
}

// nextBlock returns the content line range of the first fenced block at or
// after line i, allowing only blank lines before it.
func nextBlock(lines []string, i int) (int, int, bool) {
	for ; i < len(lines) && strings.TrimSpace(lines[i]) == ""; i++ {
	}
	if i >= len(lines) || !strings.HasPrefix(lines[i], "```") {
		return 0, 0, false
	}
	for j := i + 1; j < len(lines); j++ {
		if strings.HasPrefix(lines[j], "```") {
			return i + 1, j, true
		}
	}
	return 0, 0, false
}

func run(t *testing.T, cmdline string) (string, int) {
	t.Helper()
	var env, args []string
	for _, w := range strings.Fields(cmdline) {
		if len(args) == 0 && strings.Contains(w, "=") && !strings.HasPrefix(w, "-") {
			env = append(env, w)
			continue
		}
		args = append(args, w)
	}
	cmd := exec.Command(bin, args...)
	cmd.Dir = root()
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "GLEIP_") {
			cmd.Env = append(cmd.Env, e)
		}
	}
	cmd.Env = append(cmd.Env, env...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	code := 0
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("run %q: %v", cmdline, err)
	}
	return string(testutil.Unversion([]byte(out.String() + errb.String()))), code
}

// TestBinaryCarriesTestVersion: the gleip built in TestMain reports the
// test's validate.Version. The linker ignores -X on a misspelled package path,
// so without this a dropped stamp leaves the demo pages passing on the default
// version and failing, unreadably, on any other.
func TestBinaryCarriesTestVersion(t *testing.T) {
	out, code := run(t, "version")
	if code != 0 || !strings.Contains(out, "validator vX.Y.Z ") {
		t.Fatalf("gleip version exit %d, output %q: want it to carry validate.Version %q (as vX.Y.Z)", code, out, validate.Version)
	}
}

// TestRulesPage keeps docs/reference/rules.md equal to validate.Rules().
func TestRulesPage(t *testing.T) {
	got := renderRules()
	path := filepath.Join(root(), "docs", "reference", "rules.md")
	if *testutil.Update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run task docs:update)", err)
	}
	if !bytes.Equal(got, bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n"))) {
		t.Error("docs/reference/rules.md is stale; run task docs:update")
	}
}

var layerNames = map[int]string{
	1: "Layer 1: schema",
	2: "Layer 2: semantic",
	3: "Layer 3: platform",
	4: "Layer 4: cross-device",
	5: "Layer 5: model and firmware",
}

func renderRules() []byte {
	var b bytes.Buffer
	b.WriteString("---\ntitle: Rule catalog\n---\n\n")
	b.WriteString("<!-- Generated by test/docs from validate.Rules(). Do not edit; run task docs:update. -->\n\n")
	b.WriteString("# Rule catalog\n\n")
	b.WriteString("Every issue code the validator can report. Codes are public API: they are never\n")
	b.WriteString("reused or renumbered. See [rules and layers](../concepts/rules-and-layers.md).\n")
	layer := 0
	for _, r := range validate.Rules() {
		if r.Layer != layer {
			layer = r.Layer
			name := layerNames[layer]
			if name == "" {
				name = fmt.Sprintf("Layer %d", layer)
			}
			fmt.Fprintf(&b, "\n## %s\n\n| Code | Severity | Meaning |\n| --- | --- | --- |\n", name)
		}
		fmt.Fprintf(&b, "| `%s` | %s | %s |\n", r.Code, r.Severity, strings.ReplaceAll(r.Summary, "|", `\|`))
	}
	return b.Bytes()
}
