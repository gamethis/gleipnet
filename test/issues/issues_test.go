// Package issues keeps the in-repo issue files and the commit-msg hook
// honest (ADR-0052). Issue files live in issues/, one per issue, named
// GN-NNNN-<slug>.md; issues/README.md is generated from them.
package issues

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/gamethis/gleipnet/internal/testutil"
)

type issue struct {
	ID         string   `yaml:"id"`
	Title      string   `yaml:"title"`
	Type       string   `yaml:"type"`
	Status     string   `yaml:"status"`
	Phase      *int     `yaml:"phase"`
	ADRs       []string `yaml:"adrs"`
	Acceptance []string `yaml:"acceptance"`
	Created    string   `yaml:"created"`

	file string
	num  int
}

var (
	fileRe   = regexp.MustCompile(`^GN-(\d{4})-[a-z0-9]+(-[a-z0-9]+)*\.md$`)
	adrRe    = regexp.MustCompile(`^ADR-\d{4}$`)
	accRe    = regexp.MustCompile(`^ACC-[A-Z]+-\d{3}$`)
	types    = set("feat", "fix", "perf", "refactor", "docs", "test", "build", "ci", "chore", "revert")
	statuses = set("open", "in-progress", "done", "wontfix")
)

func set(v ...string) map[string]bool {
	m := map[string]bool{}
	for _, s := range v {
		m[s] = true
	}
	return m
}

// readIssues parses every issue file in dir. problems lists the files it
// had to reject; err is a failure to read the directory at all.
func readIssues(dir string) ([]issue, []string, error) {
	var out []issue
	var problems []string
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, err
	}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || name == "README.md" {
			continue
		}
		m := fileRe.FindStringSubmatch(name)
		if m == nil {
			problems = append(problems, name+": name must be GN-NNNN-<lowercase-slug>.md")
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, nil, err
		}
		is, err := parse(raw)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", name, err))
			continue
		}
		is.file = name
		is.num, _ = strconv.Atoi(m[1])
		out = append(out, is)
	}
	return out, problems, nil
}

func loadIssues(t *testing.T, dir string) []issue {
	t.Helper()
	out, problems, err := readIssues(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		t.Error(p)
	}
	return out
}

func parse(raw []byte) (issue, error) {
	var is issue
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	if !strings.HasPrefix(text, "---\n") {
		return is, fmt.Errorf("missing front matter")
	}
	end := strings.Index(text[4:], "\n---\n")
	if end < 0 {
		return is, fmt.Errorf("front matter not closed")
	}
	dec := yaml.NewDecoder(strings.NewReader(text[4 : 4+end]))
	dec.KnownFields(true)
	if err := dec.Decode(&is); err != nil {
		return is, fmt.Errorf("front matter: %w", err)
	}
	if strings.TrimSpace(text[4+end+5:]) == "" {
		return is, fmt.Errorf("body is empty: say what is wrong and what done looks like")
	}
	return is, nil
}

// check returns every rule the issue set breaks.
func check(all []issue) []string {
	var errs []string
	for i, is := range all {
		if want := i + 1; is.num != want {
			errs = append(errs, fmt.Sprintf("%s: number %d, want %d (numbers are gap-free and unique)", is.file, is.num, want))
		}
		if want := fmt.Sprintf("GN-%d", is.num); is.ID != want {
			errs = append(errs, fmt.Sprintf("%s: id %q, want %q", is.file, is.ID, want))
		}
		if strings.TrimSpace(is.Title) == "" {
			errs = append(errs, is.file+": title is empty")
		}
		if strings.ContainsAny(is.Title, "\r\n") {
			errs = append(errs, is.file+": title must be one line")
		}
		if !types[is.Type] {
			errs = append(errs, fmt.Sprintf("%s: type %q is not a conventional-commit type", is.file, is.Type))
		}
		if !statuses[is.Status] {
			errs = append(errs, fmt.Sprintf("%s: status %q, want open, in-progress, done or wontfix", is.file, is.Status))
		}
		if is.Phase == nil || *is.Phase < 0 {
			errs = append(errs, is.file+": phase is missing")
		}
		if _, err := time.Parse("2006-01-02", is.Created); err != nil {
			errs = append(errs, fmt.Sprintf("%s: created %q is not YYYY-MM-DD", is.file, is.Created))
		}
		for _, a := range is.ADRs {
			if !adrRe.MatchString(a) {
				errs = append(errs, fmt.Sprintf("%s: adrs entry %q, want ADR-NNNN", is.file, a))
			}
		}
		for _, a := range is.Acceptance {
			if !accRe.MatchString(a) {
				errs = append(errs, fmt.Sprintf("%s: acceptance entry %q, want ACC-AREA-NNN", is.file, a))
			}
		}
	}
	return errs
}

func render(all []issue) []byte {
	var b bytes.Buffer
	b.WriteString("# Issues\n\n")
	b.WriteString("Generated from the files in this folder by `task issues:index`; do not edit.\n")
	b.WriteString("How issues work: [docs/CONTRIBUTING.md](../docs/CONTRIBUTING.md) (ADR-0052).\n\n")
	count := map[string]int{}
	for _, is := range all {
		count[is.Status]++
	}
	fmt.Fprintf(&b, "%d issue(s): %d open, %d in progress, %d done, %d won't fix.\n\n",
		len(all), count["open"], count["in-progress"], count["done"], count["wontfix"])
	b.WriteString("| Issue | Title | Type | Status | Phase |\n| --- | --- | --- | --- | --- |\n")
	for _, is := range all {
		phase := ""
		if is.Phase != nil {
			phase = strconv.Itoa(*is.Phase)
		}
		title := strings.ReplaceAll(is.Title, "|", `\|`)
		fmt.Fprintf(&b, "| [%s](./%s) | %s | %s | %s | %s |\n", is.ID, is.file, title, is.Type, is.Status, phase)
	}
	return b.Bytes()
}

// TestIssues checks every issue file and keeps issues/README.md current.
// Regenerate with: task issues:index
func TestIssues(t *testing.T) {
	dir := filepath.Join(testutil.RepoRoot(t), "issues")
	all := loadIssues(t, dir)
	for _, e := range check(all) {
		t.Error(e)
	}
	got := render(all)
	path := filepath.Join(dir, "README.md")
	if *testutil.Update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run task issues:index)", err)
	}
	if !bytes.Equal(bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n")), got) {
		t.Error("issues/README.md is stale; run task issues:index")
	}
}

func TestCheckCatchesBadIssues(t *testing.T) {
	one := 1
	good := issue{ID: "GN-1", Title: "t", Type: "feat", Status: "open", Phase: &one, Created: "2026-12-19", file: "GN-0001-a.md", num: 1}
	cases := map[string]func(*issue){
		"gap":         func(is *issue) { is.num = 2; is.ID = "GN-2" },
		"id":          func(is *issue) { is.ID = "GN-0001" },
		"title":       func(is *issue) { is.Title = " " },
		"title lines": func(is *issue) { is.Title = "a\nb" },
		"type":        func(is *issue) { is.Type = "feature" },
		"status":      func(is *issue) { is.Status = "closed" },
		"phase":       func(is *issue) { is.Phase = nil },
		"created":     func(is *issue) { is.Created = "19/12/2026" },
		"adrs":        func(is *issue) { is.ADRs = []string{"0052"} },
		"acceptance":  func(is *issue) { is.Acceptance = []string{"ACC-1"} },
	}
	if errs := check([]issue{good}); len(errs) != 0 {
		t.Fatalf("good issue rejected: %v", errs)
	}
	for name, mutate := range cases {
		is := good
		mutate(&is)
		if errs := check([]issue{is}); len(errs) == 0 {
			t.Errorf("%s: bad issue accepted", name)
		}
	}
}

func TestParse(t *testing.T) {
	for name, raw := range map[string]string{
		"no front matter": "# x\n",
		"not closed":      "---\nid: GN-1\n",
		"unknown field":   "---\nid: GN-1\nowner: me\n---\nbody\n",
		"empty body":      "---\nid: GN-1\n---\n\n",
	} {
		if _, err := parse([]byte(raw)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := parse([]byte("---\r\nid: GN-1\r\n---\r\nbody\r\n")); err != nil {
		t.Errorf("CRLF file rejected: %v", err)
	}
}

// issueFile returns a valid issue file body for id.
func issueFile(id string) string {
	return "---\nid: " + id + "\ntitle: t\ntype: feat\nstatus: open\nphase: 1\ncreated: 2026-12-19\n---\nbody\n"
}

func TestParseEdges(t *testing.T) {
	good := "---\nid: GN-12\ntitle: FRR SRv6 static SIDs\ntype: feat              # the type\nstatus: open\nphase: 0\nadrs: [ADR-0046]\nacceptance: [ACC-VAL-020]\ncreated: 2026-12-19\n---\nWhat is missing.\n\n---\n\nA rule in the body is not a second front matter.\n"
	is, err := parse([]byte(good))
	if err != nil {
		t.Fatalf("documented front matter rejected: %v", err)
	}
	if is.ID != "GN-12" || is.Created != "2026-12-19" || is.Phase == nil || *is.Phase != 0 ||
		len(is.ADRs) != 1 || is.ADRs[0] != "ADR-0046" || len(is.Acceptance) != 1 || is.Acceptance[0] != "ACC-VAL-020" {
		t.Errorf("fields not read as documented: %+v", is)
	}
	is.num, is.file = 1, "f"
	is.ID = "GN-1"
	if errs := check([]issue{is}); len(errs) != 0 {
		t.Errorf("phase 0 must be valid: %v", errs)
	}

	for name, raw := range map[string]string{
		"duplicate key":        "---\nid: GN-1\nid: GN-2\n---\nbody\n",
		"phase is a string":    "---\nid: GN-1\nphase: \"1\"\n---\nbody\n",
		"phase is text":        "---\nid: GN-1\nphase: one\n---\nbody\n",
		"adrs is a scalar":     "---\nid: GN-1\nadrs: ADR-0052\n---\nbody\n",
		"comment only":         "---\n# nothing\n---\nbody\n",
		"empty front matter":   "---\n---\nbody\n",
		"closing at eof":       "---\nid: GN-1\n---",
		"leading blank line":   "\n---\nid: GN-1\n---\nbody\n",
		"leading space":        " ---\nid: GN-1\n---\nbody\n",
		"whitespace body":      "---\nid: GN-1\n---\n \t\n\n",
		"capitalised key":      "---\nID: GN-1\n---\nbody\n",
		"closing is indented":  "---\nid: GN-1\n ---\nbody\n",
		"closing has trailing": "---\nid: GN-1\n--- \nbody\n",
	} {
		if _, err := parse([]byte(raw)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}

	// A null phase parses, and check must then refuse it.
	is, err = parse([]byte("---\nid: GN-1\nphase:\n---\nbody\n"))
	if err != nil {
		t.Fatalf("null phase: %v", err)
	}
	if is.Phase != nil {
		t.Fatalf("null phase read as %d", *is.Phase)
	}
	nophase := issue{ID: "GN-1", Title: "t", Type: "feat", Status: "open", Created: "2026-12-19", num: 1, file: "f"}
	if errs := check([]issue{nophase}); len(errs) == 0 {
		t.Error("issue without a phase accepted")
	}
}

func TestCheckBoundaries(t *testing.T) {
	zero, neg := 0, -1
	base := issue{ID: "GN-1", Title: "t", Type: "feat", Status: "open", Phase: &zero, Created: "2026-12-19", file: "GN-0001-a.md", num: 1}
	mutate := func(f func(*issue)) []string {
		is := base
		f(&is)
		return check([]issue{is})
	}
	if errs := check([]issue{base}); len(errs) != 0 {
		t.Fatalf("boundary-good issue rejected: %v", errs)
	}
	for _, s := range []string{"open", "in-progress", "done", "wontfix"} {
		if errs := mutate(func(is *issue) { is.Status = s }); len(errs) != 0 {
			t.Errorf("status %q rejected: %v", s, errs)
		}
	}
	for _, s := range []string{"", "Open", "in_progress", "closed", "in-progress "} {
		if errs := mutate(func(is *issue) { is.Status = s }); len(errs) == 0 {
			t.Errorf("status %q accepted", s)
		}
	}
	for _, s := range []string{"", "Feat", "feat ", "release", "feature"} {
		if errs := mutate(func(is *issue) { is.Type = s }); len(errs) == 0 {
			t.Errorf("type %q accepted", s)
		}
	}
	if errs := mutate(func(is *issue) { is.Phase = &neg }); len(errs) == 0 {
		t.Error("negative phase accepted")
	}
	for _, d := range []string{"", "2026-02-30", "2026-1-5", "2026-12-19T00:00:00Z", " 2026-12-19", "2026/12/19"} {
		if errs := mutate(func(is *issue) { is.Created = d }); len(errs) == 0 {
			t.Errorf("created %q accepted", d)
		}
	}
	for _, a := range []string{"ADR-052", "ADR-00520", "adr-0052", "ADR-0052 ", "ADR-005x", "ADR-0052,ADR-0046"} {
		if errs := mutate(func(is *issue) { is.ADRs = []string{"ADR-0052", a} }); len(errs) == 0 {
			t.Errorf("adrs entry %q accepted", a)
		}
	}
	for _, a := range []string{"ACC-VAL-20", "ACC-VAL-0200", "ACC-val-020", "ACC-V2-020", "ACC--020", "ACC-VAL-020 ", "VAL-020"} {
		if errs := mutate(func(is *issue) { is.Acceptance = []string{"ACC-VAL-020", a} }); len(errs) == 0 {
			t.Errorf("acceptance entry %q accepted", a)
		}
	}
	// Every issue is checked, so one bad issue among good ones is found.
	second := base
	second.num, second.ID, second.file = 2, "GN-2", "GN-0002-b.md"
	second.Status = "bogus"
	if errs := check([]issue{base, second}); len(errs) != 1 || !strings.Contains(errs[0], "GN-0002-b.md") {
		t.Errorf("want exactly the second issue flagged, got %v", errs)
	}
}

func TestReadIssuesRules(t *testing.T) {
	dir := func(files map[string]string) string {
		d := t.TempDir()
		for name, body := range files {
			if err := os.WriteFile(filepath.Join(d, name), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return d
	}

	// File names that are not GN-NNNN-<lowercase-slug>.md are reported, not skipped.
	for _, name := range []string{
		"GN-1-a.md", "GN-00001-a.md", "GN-0001-A.md", "GN-0001-a_b.md", "GN-0001-a.markdown",
		"gn-0001-a.md", "GN-0001-.md", "GN-0001.md", "GN-0001-a--b.md", "GN-0001--a.md",
		"GN-0001-a-.md", "GN-0001-a.md.bak", ".gitkeep", "notes.txt", "readme.md",
	} {
		d := dir(map[string]string{name: issueFile("GN-1")})
		if _, problems, err := readIssues(d); err != nil || len(problems) == 0 {
			t.Errorf("%s: problems=%v err=%v, want the name rejected", name, problems, err)
		}
	}

	// README.md and directories are ignored; digits in the slug are fine.
	d := dir(map[string]string{"README.md": "generated", "GN-0001-a-b2.md": issueFile("GN-1")})
	if err := os.Mkdir(filepath.Join(d, "GN-0002-dir"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, problems, err := readIssues(d)
	if err != nil || len(problems) != 0 || len(got) != 1 || got[0].num != 1 {
		t.Fatalf("got=%v problems=%v err=%v", got, problems, err)
	}

	// An unreadable front matter is reported with the file name.
	d = dir(map[string]string{"GN-0001-a.md": "no front matter\n"})
	if _, problems, _ := readIssues(d); len(problems) != 1 || !strings.HasPrefix(problems[0], "GN-0001-a.md:") {
		t.Errorf("problems = %v", problems)
	}
	if _, _, err := readIssues(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("missing directory not reported")
	}

	// Numbers are gap-free and unique across the whole set.
	sets := map[string]struct {
		files map[string]string
		ok    bool
	}{
		"1,2":                  {map[string]string{"GN-0001-a.md": issueFile("GN-1"), "GN-0002-b.md": issueFile("GN-2")}, true},
		"duplicate number":     {map[string]string{"GN-0001-a.md": issueFile("GN-1"), "GN-0001-b.md": issueFile("GN-1")}, false},
		"gap":                  {map[string]string{"GN-0001-a.md": issueFile("GN-1"), "GN-0003-b.md": issueFile("GN-3")}, false},
		"starts at 2":          {map[string]string{"GN-0002-a.md": issueFile("GN-2")}, false},
		"starts at 0":          {map[string]string{"GN-0000-a.md": issueFile("GN-0")}, false},
		"id does not match":    {map[string]string{"GN-0001-a.md": issueFile("GN-2")}, false},
		"id is zero padded":    {map[string]string{"GN-0001-a.md": issueFile("GN-0001")}, false},
		"dup number, both ids": {map[string]string{"GN-0002-a.md": issueFile("GN-2"), "GN-0002-b.md": issueFile("GN-2"), "GN-0001-c.md": issueFile("GN-1")}, false},
	}
	for name, c := range sets {
		all, problems, err := readIssues(dir(c.files))
		if err != nil || len(problems) != 0 {
			t.Errorf("%s: problems=%v err=%v", name, problems, err)
			continue
		}
		if errs := check(all); (len(errs) == 0) != c.ok {
			t.Errorf("%s: ok=%v, errs=%v", name, c.ok, errs)
		}
	}
}

func TestRender(t *testing.T) {
	zero, two := 0, 2
	all := []issue{
		{ID: "GN-1", Title: "plain", Type: "feat", Status: "open", Phase: &zero, file: "GN-0001-a.md"},
		{ID: "GN-2", Title: "a | b", Type: "fix", Status: "in-progress", Phase: &two, file: "GN-0002-b.md"},
		{ID: "GN-3", Title: "c", Type: "docs", Status: "done", Phase: &two, file: "GN-0003-c.md"},
		{ID: "GN-4", Title: "d", Type: "chore", Status: "wontfix", Phase: &two, file: "GN-0004-d.md"},
		{ID: "GN-5", Title: "e", Type: "chore", Status: "open", Phase: &two, file: "GN-0005-e.md"},
	}
	want := "# Issues\n\n" +
		"Generated from the files in this folder by `task issues:index`; do not edit.\n" +
		"How issues work: [docs/CONTRIBUTING.md](../docs/CONTRIBUTING.md) (ADR-0052).\n\n" +
		"5 issue(s): 2 open, 1 in progress, 1 done, 1 won't fix.\n\n" +
		"| Issue | Title | Type | Status | Phase |\n| --- | --- | --- | --- | --- |\n" +
		"| [GN-1](./GN-0001-a.md) | plain | feat | open | 0 |\n" +
		"| [GN-2](./GN-0002-b.md) | a \\| b | fix | in-progress | 2 |\n" +
		"| [GN-3](./GN-0003-c.md) | c | docs | done | 2 |\n" +
		"| [GN-4](./GN-0004-d.md) | d | chore | wontfix | 2 |\n" +
		"| [GN-5](./GN-0005-e.md) | e | chore | open | 2 |\n"
	before := string(render(all))
	if before != want {
		t.Errorf("render:\n%s\nwant:\n%s", before, want)
	}

	// The stale-index check only works if any front-matter change shows up.
	for name, f := range map[string]func(*issue){
		"status": func(is *issue) { is.Status = "done" },
		"title":  func(is *issue) { is.Title = "other" },
		"type":   func(is *issue) { is.Type = "test" },
		"phase":  func(is *issue) { is.Phase = &two },
	} {
		cp := append([]issue(nil), all...)
		f(&cp[0])
		if string(render(cp)) == before {
			t.Errorf("changing %s does not change the generated index", name)
		}
	}
	if got := string(render(nil)); !strings.Contains(got, "0 issue(s): 0 open, 0 in progress, 0 done, 0 won't fix.") {
		t.Errorf("empty index:\n%s", got)
	}
}

// isolatedEnv is the process environment without GIT_* variables. A git hook
// (pre-commit runs these tests) exports GIT_DIR, GIT_INDEX_FILE and others;
// inherited, they point the scratch repo's git commands at the real repo.
func isolatedEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GIT_") {
			env = append(env, kv)
		}
	}
	return env
}

// hookRepo is a scratch git repository holding a copy of the commit-msg hook
// and risky-paths list, with one committed base state.
type hookRepo struct {
	t   *testing.T
	dir string
}

func newHookRepo(t *testing.T, branch string) *hookRepo {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	r := &hookRepo{t: t, dir: t.TempDir()}
	r.git("-c", "init.defaultBranch="+branch, "init", "-q")
	root := testutil.RepoRoot(t)
	for _, f := range []string{"commit-msg", "risky-paths"} {
		raw, err := os.ReadFile(filepath.Join(root, ".githooks", f))
		if err != nil {
			t.Fatal(err)
		}
		r.write(".githooks/"+f, string(raw))
	}
	// git runs a hook only when it is executable.
	if err := os.Chmod(filepath.Join(r.dir, ".githooks", "commit-msg"), 0o755); err != nil {
		t.Fatal(err)
	}
	r.write("issues/GN-0001-x.md", "---\nid: GN-1\n---\nbody\n")
	r.write("issues/GN-0008-h.md", "---\nid: GN-8\n---\nbody\n")
	r.write("internal/secrets/old.go", "package secrets\n")
	r.git("add", ".")
	r.git("-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "--no-verify", "-m", "base")
	return r
}

func (r *hookRepo) git(args ...string) {
	r.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = r.dir
	cmd.Env = isolatedEnv()
	if out, err := cmd.CombinedOutput(); err != nil {
		r.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func (r *hookRepo) write(path, body string) {
	r.t.Helper()
	full := filepath.Join(r.dir, path)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

// stage resets to the committed base, then writes and stages new files.
func (r *hookRepo) stage(files ...string) {
	r.t.Helper()
	r.git("reset", "-q")
	r.git("checkout", "-q", "--", ".")
	r.git("clean", "-fdq")
	if err := os.Remove(filepath.Join(r.dir, ".git", "MERGE_HEAD")); err != nil && !os.IsNotExist(err) {
		r.t.Fatal(err)
	}
	for _, f := range files {
		r.write(f, "x\n")
	}
	if len(files) > 0 {
		r.git(append([]string{"add", "--"}, files...)...)
	}
}

// hook runs the commit-msg hook on msg against whatever is staged now.
func (r *hookRepo) hook(msg string) error {
	r.t.Helper()
	r.write(".msg", msg)
	cmd := exec.Command("sh", ".githooks/commit-msg", ".msg")
	cmd.Dir = r.dir
	cmd.Env = isolatedEnv()
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%w: %s", err, out)
	}
	return nil
}

// check stages files on a clean base and runs the hook.
func (r *hookRepo) check(msg string, files ...string) error {
	r.t.Helper()
	r.stage(files...)
	return r.hook(msg)
}

// hookCase is one commit-msg scenario: msg against staged files, then setup
// (if set) for staging that is not a plain new file. ok is what the hook
// should do.
type hookCase struct {
	msg   string
	files []string
	setup func(*hookRepo)
	ok    bool
}

func runHookCases(t *testing.T, r *hookRepo, cases map[string]hookCase) {
	t.Helper()
	defer func() { r.t = t }()
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r.t = t
			r.stage(c.files...)
			if c.setup != nil {
				c.setup(r)
			}
			if err := r.hook(c.msg); (err == nil) != c.ok {
				t.Errorf("ok=%v, got err=%v", c.ok, err)
			}
		})
	}
}

// TestCommitMsgHook runs .githooks/commit-msg in a scratch repository.
func TestCommitMsgHook(t *testing.T) {
	r := newHookRepo(t, "master")
	runHookCases(t, r, map[string]hookCase{
		"docs with refs":     {msg: "docs(x): y\n\nRefs: GN-1\n", files: []string{"docs/a.md"}, ok: true},
		"go with review":     {msg: "feat(x): y\n\nRefs: GN-1\nReviewed-by: reviewer\n", files: []string{"validate/a.go"}, ok: true},
		"proto with review":  {msg: "feat(x): y\n\nRefs: GN-1\nReviewed-by: tester\n", files: []string{"proto/a.proto"}, ok: true},
		"risky with audit":   {msg: "fix(x): y\n\nRefs: GN-1\nReviewed-by: reviewer\nSafety-audit: pass\n", files: []string{"internal/redact/a.go"}, ok: true},
		"open issue":         {msg: "chore(issues): open GN-2\n", files: []string{"issues/GN-0002-y.md"}, ok: true},
		"release not exempt": {msg: "chore(main): release 0.1.0\n", files: []string{"CHANGELOG.md"}},
		"merge subject only": {msg: "Merge branch 'x'\n", files: []string{"docs/a.md"}},
		"real merge refused": {msg: "feat(x): y\n\nRefs: GN-1\nReviewed-by: r\n", files: []string{"validate/a.go"},
			setup: func(r *hookRepo) { r.write(".git/MERGE_HEAD", "0000000000000000000000000000000000000000\n") }},
		"hook change needs review": {msg: "ci(x): y\n\nRefs: GN-1\nSafety-audit: pass\n", files: []string{".githooks/pre-push"}},
		"hook change needs audit":  {msg: "ci(x): y\n\nRefs: GN-1\nReviewed-by: r\n", files: []string{".githooks/pre-push"}},
		"hook change with both":    {msg: "ci(x): y\n\nRefs: GN-1\nReviewed-by: r\nSafety-audit: pass\n", files: []string{".githooks/pre-push"}, ok: true},
		"several refs":             {msg: "docs(x): y\n\nRefs: GN-1\nRefs: GN-1\n", files: []string{"docs/a.md"}, ok: true},
		"not conventional":         {msg: "update stuff\n\nRefs: GN-1\n", files: []string{"docs/a.md"}},
		"no refs":                  {msg: "docs(x): y\n", files: []string{"docs/a.md"}},
		"refs missing issue":       {msg: "docs(x): y\n\nRefs: GN-9\n", files: []string{"docs/a.md"}},
		"go without review":        {msg: "feat(x): y\n\nRefs: GN-1\n", files: []string{"validate/a.go"}},
		"risky without audit":      {msg: "fix(x): y\n\nRefs: GN-1\nReviewed-by: reviewer\n", files: []string{"internal/secrets/a.go"}},
		"risky file path":          {msg: "fix(x): y\n\nRefs: GN-1\nReviewed-by: reviewer\n", files: []string{"internal/validatorsvc/server.go"}},
		"audit not pass":           {msg: "fix(x): y\n\nRefs: GN-1\nReviewed-by: reviewer\nSafety-audit: skipped\n", files: []string{"internal/secrets/a.go"}},
		"open issue with code":     {msg: "chore(issues): open GN-2\n", files: []string{"issues/GN-0002-y.md", "validate/a.go"}},
	})

	// Branch commits are free-form: no subject format, no trailers. Only the
	// exact names main and master are checked.
	for _, b := range []string{"feat/GN-1-x", "mainline", "master-2", "release/master", "feat/main", "Main"} {
		r.stage()
		r.git("checkout", "-q", "-B", b)
		if err := r.check("wip\n", "internal/secrets/a.go"); err != nil {
			t.Errorf("free-form commit on branch %s rejected: %v", b, err)
		}
	}
}

// TestCommitMsgHookMain proves a repository whose trunk is called main gets
// the same checks as master.
func TestCommitMsgHookMain(t *testing.T) {
	r := newHookRepo(t, "main")
	runHookCases(t, r, map[string]hookCase{
		"docs with refs":    {msg: "docs(x): y\n\nRefs: GN-1\n", files: []string{"docs/a.md"}, ok: true},
		"not conventional":  {msg: "wip\n\nRefs: GN-1\n", files: []string{"docs/a.md"}},
		"no refs":           {msg: "docs(x): y\n", files: []string{"docs/a.md"}},
		"go without review": {msg: "feat(x): y\n\nRefs: GN-1\n", files: []string{"a.go"}},
		"risky no audit":    {msg: "fix(x): y\n\nRefs: GN-1\nReviewed-by: r\n", files: []string{"internal/executor/a.go"}},
	})
}

// TestCommitMsgHookSubjects covers the conventional-subject gate and the
// open-issue exemption at its edges.
func TestCommitMsgHookSubjects(t *testing.T) {
	r := newHookRepo(t, "master")
	docs := []string{"docs/a.md"}
	trailers := "\n\nRefs: GN-1\n"
	cases := map[string]hookCase{
		"breaking scoped":         {msg: "feat(a/b.c-d)!: y" + trailers, files: docs, ok: true},
		"breaking unscoped":       {msg: "fix!: y" + trailers, files: docs, ok: true},
		"revert":                  {msg: "revert: y" + trailers, files: docs, ok: true},
		"only first line counts":  {msg: "wip\n\nfeat: y\nRefs: GN-1\n", files: docs},
		"open lookalike subject":  {msg: "chore(issues): open issue 2\n", files: []string{"issues/GN-0002-y.md"}},
		"open wrong type":         {msg: "feat(issues): open GN-2\n", files: []string{"issues/GN-0002-y.md"}},
		"open wrong scope":        {msg: "chore(issue): open GN-2\n", files: []string{"issues/GN-0002-y.md"}},
		"open nothing staged":     {msg: "chore(issues): open GN-2\n"},
		"open touches lookalike":  {msg: "chore(issues): open GN-2\n", files: []string{"issues/GN-0002-y.md", "issues-x/a.md"}},
		"open touches docs":       {msg: "chore(issues): open GN-2\n", files: []string{"issues/GN-0002-y.md", "docs/a.md"}},
		"open with index":         {msg: "chore(issues): open GN-2\n", files: []string{"issues/GN-0002-y.md", "issues/README.md"}, ok: true},
		"release needs a version": {msg: "chore(main): release\n", files: []string{"CHANGELOG.md"}},
		"release wrong scope":     {msg: "chore(release): release 1.0.0\n", files: []string{"CHANGELOG.md"}},
		"merge keyword lowercase": {msg: "merge branch 'x'\n", files: docs},
		"squash subject":          {msg: "Squashed commit of the following:\n", files: docs},
	}
	for name, subj := range map[string]string{
		"capitalised type":   "Feat: y",
		"no space":           "feat:y",
		"no colon":           "feat(x) y",
		"empty scope":        "feat(): y",
		"upper scope":        "feat(X): y",
		"unknown type":       "feature: y",
		"no summary":         "feat: ",
		"leading space":      " feat: y",
		"space before colon": "feat (x): y",
	} {
		cases["bad subject: "+name] = hookCase{msg: subj + trailers, files: docs}
	}
	runHookCases(t, r, cases)
}

// TestCommitMsgHookTrailers covers Refs, Reviewed-by and Safety-audit parsing.
func TestCommitMsgHookTrailers(t *testing.T) {
	r := newHookRepo(t, "master")
	docs := []string{"docs/a.md"}
	goFile := []string{"validate/a.go"}
	risky := []string{"internal/secrets/a.go"}
	cases := map[string]hookCase{
		"two distinct refs":        {msg: "docs(x): y\n\nRefs: GN-1\nRefs: GN-8\n", files: docs, ok: true},
		"one good one missing":     {msg: "docs(x): y\n\nRefs: GN-1\nRefs: GN-9\n", files: docs},
		"missing then good":        {msg: "docs(x): y\n\nRefs: GN-9\nRefs: GN-1\n", files: docs},
		"ref is zero":              {msg: "docs(x): y\n\nRefs: GN-0\n", files: docs},
		"ref 08 is not a number":   {msg: "docs(x): y\n\nRefs: GN-08\n", files: docs},
		"ref 09 is not a number":   {msg: "docs(x): y\n\nRefs: GN-09\n", files: docs},
		"ref has two numbers":      {msg: "docs(x): y\n\nRefs: GN-1, GN-8\n", files: docs},
		"ref trailing space":       {msg: "docs(x): y\n\nRefs: GN-1 \n", files: docs},
		"ref leading space":        {msg: "docs(x): y\n\n Refs: GN-1\n", files: docs},
		"ref tab before value":     {msg: "docs(x): y\n\nRefs:\tGN-1\n", files: docs},
		"ref no space":             {msg: "docs(x): y\n\nRefs:GN-1\n", files: docs},
		"ref lowercase key":        {msg: "docs(x): y\n\nrefs: GN-1\n", files: docs},
		"ref lowercase id":         {msg: "docs(x): y\n\nRefs: gn-1\n", files: docs},
		"ref hash form":            {msg: "docs(x): y\n\nRefs: #1\n", files: docs},
		"ref no number":            {msg: "docs(x): y\n\nRefs: GN-\n", files: docs},
		"ref trailing text":        {msg: "docs(x): y\n\nRefs: GN-1x\n", files: docs},
		"ref minus sign":           {msg: "docs(x): y\n\nRefs: GN--1\n", files: docs},
		"ref in subject only":      {msg: "docs(x): y Refs: GN-1\n", files: docs},
		"crlf message":             {msg: "docs(x): y\r\n\r\nRefs: GN-1\r\n", files: docs, ok: true},
		"crlf refs only":           {msg: "docs(x): y\n\nRefs: GN-1\r\n", files: docs, ok: true},
		"reviewed-by empty":        {msg: "feat(x): y\n\nRefs: GN-1\nReviewed-by:\n", files: goFile},
		"reviewed-by indented":     {msg: "feat(x): y\n\nRefs: GN-1\n Reviewed-by: r\n", files: goFile},
		"reviewed-by lowercase":    {msg: "feat(x): y\n\nRefs: GN-1\nreviewed-by: r\n", files: goFile},
		"reviewed-by no space":     {msg: "feat(x): y\n\nRefs: GN-1\nReviewed-by:r\n", files: goFile},
		"audit passed":             {msg: "fix(x): y\n\nRefs: GN-1\nReviewed-by: r\nSafety-audit: passed\n", files: risky},
		"audit trailing space":     {msg: "fix(x): y\n\nRefs: GN-1\nReviewed-by: r\nSafety-audit: pass \n", files: risky},
		"audit lowercase":          {msg: "fix(x): y\n\nRefs: GN-1\nReviewed-by: r\nsafety-audit: pass\n", files: risky},
		"audit indented":           {msg: "fix(x): y\n\nRefs: GN-1\nReviewed-by: r\n Safety-audit: pass\n", files: risky},
		"audit crlf":               {msg: "fix(x): y\n\nRefs: GN-1\nReviewed-by: r\nSafety-audit: pass\r\n", files: risky, ok: true},
		"audit uppercase value":    {msg: "fix(x): y\n\nRefs: GN-1\nReviewed-by: r\nSafety-audit: PASS\n", files: risky},
		"audit without review":     {msg: "fix(x): y\n\nRefs: GN-1\nSafety-audit: pass\n", files: risky},
		"risky non-go needs audit": {msg: "fix(x): y\n\nRefs: GN-1\n", files: []string{"internal/secrets/README.md"}},
		"risky non-go with audit":  {msg: "fix(x): y\n\nRefs: GN-1\nSafety-audit: pass\n", files: []string{"internal/secrets/README.md"}, ok: true},
		"audit on safe change":     {msg: "docs(x): y\n\nRefs: GN-1\nSafety-audit: pass\n", files: docs, ok: true},
		"review on docs change":    {msg: "docs(x): y\n\nRefs: GN-1\nReviewed-by: r\n", files: docs, ok: true},
		"proto without review":     {msg: "feat(x): y\n\nRefs: GN-1\n", files: []string{"proto/gleipnet/config/v1/a.proto"}},
		"nested go without review": {msg: "test(x): y\n\nRefs: GN-1\n", files: []string{"testdata/deep/dir/x.go"}},
		"go with spaces in name":   {msg: "feat(x): y\n\nRefs: GN-1\n", files: []string{"validate/a b.go"}},
		"go.mod needs no review":   {msg: "build(x): y\n\nRefs: GN-1\n", files: []string{"go.mod"}, ok: true},
		"go in name only":          {msg: "docs(x): y\n\nRefs: GN-1\n", files: []string{"docs/notes.go.md", "docs/go", "docs/ago"}, ok: true},
		"gold file":                {msg: "test(x): y\n\nRefs: GN-1\n", files: []string{"testdata/golden/a.gold"}, ok: true},
		"go and docs mixed":        {msg: "feat(x): y\n\nRefs: GN-1\n", files: []string{"docs/a.md", "validate/a.go"}},

		// The issue file a Refs names must be in the index.
		"issue added in same commit": {msg: "docs(x): y\n\nRefs: GN-2\n", files: []string{"docs/a.md", "issues/GN-0002-y.md"}, ok: true},
		"issue only in work tree": {msg: "docs(x): y\n\nRefs: GN-3\n", files: docs,
			setup: func(r *hookRepo) { r.write("issues/GN-0003-z.md", "---\nid: GN-3\n---\nbody\n") }},
		"issue staged for removal": {msg: "docs(x): y\n\nRefs: GN-8\n", files: docs,
			setup: func(r *hookRepo) { r.git("rm", "-q", "issues/GN-0008-h.md") }},
		"issue staged for rename": {msg: "docs(x): y\n\nRefs: GN-8\n", files: docs, ok: true,
			setup: func(r *hookRepo) { r.git("mv", "issues/GN-0008-h.md", "issues/GN-0008-renamed.md") }},
		"issue file of a wrong number": {msg: "docs(x): y\n\nRefs: GN-2\n", files: []string{"docs/a.md", "issues/GN-0020-y.md"}},
		"issue file without number":    {msg: "docs(x): y\n\nRefs: GN-2\n", files: []string{"docs/a.md", "issues/GN-2-y.md"}},

		// Zero-padded refs are refused, not read as octal (GN-010 is not GN-8).
		"zero-padded ref":         {msg: "docs(x): y\n\nRefs: GN-010\n", files: docs},
		"ref names a non-md file": {msg: "docs(x): y\n\nRefs: GN-5\n", files: []string{"docs/a.md", "issues/GN-0005-y.txt"}},
	}
	runHookCases(t, r, cases)
}

// TestCommitMsgHookRiskyPaths covers how .githooks/risky-paths is read and
// matched. Entries are path prefixes anchored at the repository root, and a
// dot in an entry is literal.
func TestCommitMsgHookRiskyPaths(t *testing.T) {
	r := newHookRepo(t, "master")
	msg := "fix(x): y\n\nRefs: GN-1\nReviewed-by: r\n"
	withList := func(list string) func(*hookRepo) {
		return func(r *hookRepo) { r.write(".githooks/risky-paths", list) }
	}
	cases := map[string]hookCase{
		// The real list.
		"dir prefix deep":            {msg: msg, files: []string{"internal/config/a/b/c.go"}},
		"dir prefix needs slash":     {msg: msg, files: []string{"internal/secretsx/a.go"}, ok: true},
		"dir prefix sibling":         {msg: msg, files: []string{"internal/executor-extra/a.go"}, ok: true},
		"anchored at root":           {msg: msg, files: []string{"docs/internal/secrets/a.go"}, ok: true},
		"anchored at root, a prefix": {msg: msg, files: []string{"xinternal/secrets/a.go"}, ok: true},
		"file entry exact":           {msg: msg, files: []string{"internal/validatorsvc/server.go"}},
		"file entry as prefix":       {msg: msg, files: []string{"internal/validatorsvc/server.go.bak"}},
		"file entry other file":      {msg: msg, files: []string{"internal/validatorsvc/other.go"}, ok: true},
		"file entry grpc":            {msg: msg, files: []string{"internal/validatorsvc/grpc.go"}},
		"file entry longer name":     {msg: msg, files: []string{"internal/validatorsvc/serverx.go"}, ok: true},
		"file entry dot is literal":  {msg: msg, files: []string{"internal/validatorsvc/serverXgo"}, ok: true},
		"one risky among safe":       {msg: msg, files: []string{"docs/a.md", "README.md", "internal/gcs/a.yaml"}},
		"path with spaces":           {msg: msg, files: []string{"internal/secrets/a b.go"}},
		"deleted risky file": {msg: msg,
			setup: func(r *hookRepo) { r.git("rm", "-q", "internal/secrets/old.go") }},
		"modified risky file": {msg: msg,
			setup: func(r *hookRepo) {
				r.write("internal/secrets/old.go", "package secrets // changed\n")
				r.git("add", "internal/secrets/old.go")
			}},

		// Custom lists, to isolate how the file is parsed.
		"dot escaped, literal dot hits": {msg: msg, files: []string{"a/b.c"}, setup: withList("a/b.c\n")},
		"dot escaped, other char":       {msg: msg, files: []string{"a/bXc"}, setup: withList("a/b.c\n"), ok: true},
		"dot escaped, in dir name":      {msg: msg, files: []string{"v1x2/a.go"}, setup: withList("v1.2/\n"), ok: true},
		"second entry is used":          {msg: msg, files: []string{"y/a.md"}, setup: withList("x/\ny/\nz/\n")},
		"last entry is used":            {msg: msg, files: []string{"z/a.md"}, setup: withList("x/\ny/\nz/\n")},
		"no trailing newline":           {msg: msg, files: []string{"y/a.md"}, setup: withList("x/\ny/")},
		"comments and blanks skipped":   {msg: msg, files: []string{"docs/a.md"}, setup: withList("# c\n\n   # indented comment\n \t\nx/\n"), ok: true},
		// The work tree's list adds to the committed one; it cannot remove.
		"emptied list keeps committed":  {msg: msg, files: []string{"internal/secrets/a.go"}, setup: withList("")},
		"only comments keeps committed": {msg: msg, files: []string{"internal/secrets/a.go"}, setup: withList("# nothing risky\n\n")},
		"emptied list staged needs audit": {msg: msg, setup: func(r *hookRepo) {
			r.write(".githooks/risky-paths", "")
			r.git("add", ".githooks/risky-paths")
		}},
		"metacharacters are literal":   {msg: msg, files: []string{"a(b/c.md"}, setup: withList("a(b/\n[x/\n")},
		"metacharacter not a pattern":  {msg: msg, files: []string{"ab/c.md"}, setup: withList("a+b/\nx.*/\n"), ok: true},
		"padded entry still matches":   {msg: msg, files: []string{"y/a.md"}, setup: withList("  y/ \t\n")},
		"blank line is not a wildcard": {msg: msg, files: []string{"docs/a.md"}, setup: withList("x/\n\ny/\n"), ok: true},

		// The list fails closed, and renames and non-ASCII names still match.
		"list missing fails closed": {msg: msg, files: []string{"internal/secrets/a.go"},
			setup: func(r *hookRepo) {
				if err := os.Remove(filepath.Join(r.dir, ".githooks", "risky-paths")); err != nil {
					r.t.Fatal(err)
				}
			},
		},
		"CRLF list still matches": {msg: msg, files: []string{"internal/secrets/a.go"},
			setup: withList("internal/secrets/\r\ninternal/redact/\r\n")},
		"rename out of a risky dir": {msg: "fix(x): y\n\nRefs: GN-1\n",
			setup: func(r *hookRepo) {
				r.write("docs/placeholder", "x\n")
				r.git("mv", "internal/secrets/old.go", "docs/moved.txt")
			},
		},
		"non-ASCII name matches":  {msg: "fix(x): y\n\nRefs: GN-1\n", files: []string{"internal/secrets/caf\u00e9.go"}},
		"quote in name matches":   {msg: "fix(x): y\n\nRefs: GN-1\n", files: []string{"internal/secrets/a\"b.go"}},
		"tab in name matches":     {msg: "fix(x): y\n\nRefs: GN-1\n", files: []string{"internal/secrets/a\tb.go"}},
		"newline in name matches": {msg: "fix(x): y\n\nRefs: GN-1\n", files: []string{"internal/secrets/a\nb.go"}},
	}
	runHookCases(t, r, cases)
}

// TestCommitMsgHookAmend runs the hook through a real git commit --amend, so
// the hook sees git as its parent: an amend is checked against HEAD's parent,
// and dropping the trailers of a risky commit is refused.
func TestCommitMsgHookAmend(t *testing.T) {
	r := newHookRepo(t, "master")
	commit := func(args ...string) error {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "core.hooksPath=.githooks",
			"-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q"}, args...)...)
		cmd.Dir = r.dir
		cmd.Env = isolatedEnv()
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("%w: %s", err, out)
		}
		return nil
	}
	r.write("internal/secrets/new.go", "package secrets\n")
	r.git("add", "internal/secrets/new.go")
	if err := commit("-m", "fix(x): y\n\nRefs: GN-1\nReviewed-by: r\nSafety-audit: pass"); err != nil {
		t.Fatalf("reviewed risky commit rejected: %v", err)
	}
	if err := commit("--amend", "-m", "fix(x): y\n\nRefs: GN-1"); err == nil {
		t.Error("amend that drops Reviewed-by and Safety-audit from a risky commit was accepted")
	}
	// git accepts unique abbreviations of --amend.
	for _, flag := range []string{"--am", "--ame", "--amen"} {
		if err := commit(flag, "-m", "fix(x): y\n\nRefs: GN-1"); err == nil {
			t.Errorf("%s that drops the trailers of a risky commit was accepted", flag)
		}
	}
	if err := commit("--amend", "-m", "fix(x): reworded\n\nRefs: GN-1\nReviewed-by: r\nSafety-audit: pass"); err != nil {
		t.Errorf("amend that keeps the trailers rejected: %v", err)
	}
}

// TestHookReposIgnoreInheritedGitEnv runs the hook tests with GIT_DIR,
// GIT_WORK_TREE and GIT_INDEX_FILE pointing at a decoy repository, as a git
// hook running these tests would (GN-12). The decoy must come out unchanged.
func TestHookReposIgnoreInheritedGitEnv(t *testing.T) {
	decoy := newHookRepo(t, "master")
	state := func() string {
		t.Helper()
		var b strings.Builder
		for _, args := range [][]string{
			{"symbolic-ref", "HEAD"},
			{"for-each-ref", "--format=%(refname) %(objectname)"},
			{"config", "--local", "--list"},
			{"ls-files", "--stage"},
		} {
			cmd := exec.Command("git", args...)
			cmd.Dir = decoy.dir
			cmd.Env = isolatedEnv()
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("git %v: %v\n%s", args, err, out)
			}
			b.Write(out)
		}
		return b.String()
	}
	before := state()
	gitDir := filepath.Join(decoy.dir, ".git")
	t.Setenv("GIT_DIR", gitDir)
	t.Setenv("GIT_WORK_TREE", decoy.dir)
	t.Setenv("GIT_INDEX_FILE", filepath.Join(gitDir, "index"))

	// Control: a git that keeps the environment does find the decoy.
	out, err := exec.Command("git", "rev-parse", "--absolute-git-dir").Output()
	if err != nil {
		t.Fatal(err)
	}
	want, err := filepath.EvalSymlinks(gitDir)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := filepath.EvalSymlinks(strings.TrimSpace(string(out))); err != nil || got != want {
		t.Fatalf("control git found %q (%v), want the decoy %q", got, err, want)
	}

	t.Run("hook", TestCommitMsgHookMain)
	t.Run("amend", TestCommitMsgHookAmend)
	if after := state(); after != before {
		t.Errorf("decoy repository changed:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}
