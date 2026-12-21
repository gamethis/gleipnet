package acceptance

import (
	"bufio"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/gamethis/gleipnet/spec"
)

type report struct {
	Valid    bool `json:"valid"`
	Errors   int  `json:"errors"`
	Warnings int  `json:"warnings"`
	Devices  []struct {
		Device  string `json:"device"`
		InScope bool   `json:"in_scope"`
		Hash    string `json:"resolved_sha256"`
	} `json:"devices"`
	Issues []struct {
		Code     string `json:"code"`
		Severity string `json:"severity"`
		Device   string `json:"device"`
		Path     string `json:"path"`
		Message  string `json:"message"`
	} `json:"issues"`
}

func validateJSON(t *testing.T, file string, extra ...string) (report, result) {
	t.Helper()
	r := run(t, nil, append([]string{"validate", "-f", file, "--output", "json"}, extra...)...)
	var rep report
	if err := json.Unmarshal([]byte(r.stdout), &rep); err != nil {
		t.Fatalf("%s: report is not JSON (exit %d): %v\n%s%s", file, r.code, err, r.stdout, r.stderr)
	}
	return rep, r
}

func hasIssue(rep report, code, path string) bool {
	for _, i := range rep.Issues {
		if i.Code == code && (path == "" || i.Path == path) {
			return true
		}
	}
	return false
}

func TestACCVAL001(t *testing.T) {
	rep, r := validateJSON(t, fixture("mock-estate.yaml"))
	if r.code != 0 || !rep.Valid || rep.Errors != 0 || rep.Warnings != 1 {
		t.Fatalf("exit %d valid %v errors %d warnings %d, want 0 true 0 1", r.code, rep.Valid, rep.Errors, rep.Warnings)
	}
	if i := rep.Issues[0]; i.Code != "CV2011" || i.Device != "c2960x-st0417-01" {
		t.Errorf("warning %s on %s, want CV2011 on c2960x-st0417-01", i.Code, i.Device)
	}
}

func TestACCVAL002(t *testing.T) {
	files, _ := filepath.Glob(fixture("invalid", "*.yaml"))
	if len(files) == 0 {
		t.Fatal("no invalid fixtures")
	}
	for _, f := range files {
		code, path := expectHeader(t, f)
		rep, r := validateJSON(t, f)
		if r.code != 1 || rep.Valid {
			t.Errorf("%s: exit %d valid %v, want 1 false", filepath.Base(f), r.code, rep.Valid)
		}
		if !hasIssue(rep, code, path) {
			t.Errorf("%s: no %s at %s in %+v", filepath.Base(f), code, path, rep.Issues)
		}
	}
}

func expectHeader(t *testing.T, file string) (code, path string) {
	t.Helper()
	f, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	line, _ := bufio.NewReader(f).ReadString('\n')
	rest, ok := strings.CutPrefix(strings.TrimSpace(line), "# expect:")
	code, path, ok2 := strings.Cut(rest, "@")
	if !ok || !ok2 {
		t.Fatalf("%s: first line must be '# expect: CODE @ path'", file)
	}
	return strings.TrimSpace(code), strings.TrimSpace(path)
}

func TestACCVAL003(t *testing.T) {
	for region, want := range map[string]int{"us-central1": 3, "us-east4": 1, "us-west1": 1} {
		rep, _ := validateJSON(t, fixture("mock-estate.yaml"), "--region", region)
		n := 0
		for _, d := range rep.Devices {
			if d.InScope {
				n++
			}
		}
		if n != want {
			t.Errorf("--region %s: %d devices in scope, want %d", region, n, want)
		}
	}
}

func TestACCVAL004(t *testing.T) {
	stdin, _ := os.ReadFile(fixture("mock-estate.yaml"))
	cases := []struct {
		name  string
		stdin string
		args  []string
		want  int
	}{
		{"missing file", "", []string{"validate", "-f", "does-not-exist.yaml"}, 3},
		{"syntax error", "a: [", []string{"validate", "-f", "-"}, 3},
		{"unknown command", "", []string{"no-such-command"}, 3},
		{"warning with --strict", "", []string{"validate", "-f", fixture("mock-estate.yaml"), "--strict"}, 1},
		{"valid on stdin", string(stdin), []string{"validate", "-f", "-"}, 0},
	}
	for _, c := range cases {
		if r := run(t, strings.NewReader(c.stdin), c.args...); r.code != c.want {
			t.Errorf("%s: exit %d, want %d\n%s", c.name, r.code, c.want, r.stderr)
		}
	}
}

func TestACCVAL005(t *testing.T) {
	out := filepath.Join(t.TempDir(), "results.json")
	r := run(t, nil, "validate", "-f", fixture("mock-estate.yaml"), "--output", "json", "--results-file", out)
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if r.code != 0 || string(b) != r.stdout {
		t.Errorf("exit %d; results file differs from stdout", r.code)
	}
}

func TestACCVAL006(t *testing.T) {
	base := serve(t, "--insecure-http")
	for _, path := range []string{"/healthz", "/v1/schema", "/v1/rules"} {
		resp, err := http.Get(base + path)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != 200 {
			t.Errorf("GET %s: %d", path, resp.StatusCode)
		}
	}
	inputs := []string{fixture("mock-estate.yaml"), fixture("device-all-options.yaml")}
	invalid, _ := filepath.Glob(fixture("invalid", "*.yaml"))
	for _, f := range append(inputs, invalid...) {
		cli := run(t, nil, "validate", "-f", f, "--output", "json")
		body, _ := os.ReadFile(f)
		resp, err := http.Post(base+"/v1/validate", "application/yaml", strings.NewReader(string(body)))
		if err != nil {
			t.Fatal(err)
		}
		srv, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if string(srv) != cli.stdout {
			t.Errorf("%s: server body differs from CLI output", filepath.Base(f))
		}
	}
}

func TestACCVAL007(t *testing.T) {
	r := run(t, nil, "validator", "serve", "--listen", "127.0.0.1:0")
	if r.code != 3 || !strings.Contains(r.stderr, "--insecure-http") {
		t.Errorf("exit %d stderr %q, want 3 naming --insecure-http", r.code, r.stderr)
	}
}

func TestACCVAL008(t *testing.T) {
	src := fixture("device-all-options.yaml")
	rep, _ := validateJSON(t, src)
	if !hasIssue(rep, "CV5101", "") {
		t.Errorf("C9300: no CV5101 (unsupported feature) in %+v", rep.Issues)
	}
	b, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	swapped := strings.Replace(string(b), "model: C9300-48P", "model: C8300-1N1S-6T", 1)
	if swapped == string(b) {
		t.Fatal("fixture no longer names model C9300-48P")
	}
	dst := filepath.Join(t.TempDir(), "c8300.yaml")
	if err := os.WriteFile(dst, []byte(swapped), 0o600); err != nil {
		t.Fatal(err)
	}
	rep, _ = validateJSON(t, dst)
	if !hasIssue(rep, "CV5103", "") {
		t.Errorf("C8300: no CV5103 (port does not exist) in %+v", rep.Issues)
	}
	l2 := false
	for _, i := range rep.Issues {
		if strings.Contains(i.Path, "layer2") || strings.Contains(i.Path, "stacking") {
			l2 = true
		}
	}
	if !l2 {
		t.Errorf("C8300: no layer2 or stacking finding")
	}
}

// TestACCCFG000 proves every field in the schema is accepted: each file in
// the all-fields set validates with no schema-layer issue, and together they
// write every field reachable from ConfigSet at least once.
func TestACCCFG000(t *testing.T) {
	files := []string{fixture("device-all-options.yaml")}
	extra, _ := filepath.Glob(filepath.Join(repoRoot(), "test", "acceptance", "testdata", "all-fields", "*.yaml"))
	files = append(files, extra...)
	set := map[string]bool{}
	for _, f := range files {
		rep, _ := validateJSON(t, f)
		for _, i := range rep.Issues {
			if strings.HasPrefix(i.Code, "CV1") || i.Code == "CV3002" {
				t.Errorf("%s: %s at %s", filepath.Base(f), i.Code, i.Path)
			}
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var doc yaml.Node
		if err := yaml.Unmarshal(b, &doc); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		markPresent(doc.Content[0], reflect.TypeOf(spec.ConfigSet{}), set)
	}
	var missing []string
	for name, typ := range specTypes() {
		for _, f := range spec.FieldsOf(typ) {
			if !set[name+"."+f.Name] {
				missing = append(missing, name+"."+f.Name)
			}
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("%d schema fields never written in the all-fields set:\n  %s", len(missing), strings.Join(missing, "\n  "))
	}
}

// markPresent records "Type.field" for every key written in the document.
func markPresent(n *yaml.Node, t reflect.Type, set map[string]bool) {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if n.Kind == yaml.AliasNode {
		n = n.Alias
	}
	switch {
	case t.Kind() == reflect.Struct && strings.HasPrefix(t.Name(), "Managed["):
		items, _ := t.FieldByName("Items")
		if n.Kind == yaml.SequenceNode {
			markPresent(n, items.Type, set)
			return
		}
		for i := 0; i+1 < len(n.Content); i += 2 {
			if n.Content[i].Value == "items" {
				markPresent(n.Content[i+1], items.Type, set)
			}
		}
	case t.Kind() == reflect.Struct && n.Kind == yaml.MappingNode:
		byName := map[string]spec.FieldInfo{}
		for _, f := range spec.FieldsOf(t) {
			byName[f.Name] = f
		}
		for i := 0; i+1 < len(n.Content); i += 2 {
			if f, ok := byName[n.Content[i].Value]; ok {
				set[t.Name()+"."+f.Name] = true
				markPresent(n.Content[i+1], f.Type, set)
			}
		}
	case t.Kind() == reflect.Slice && n.Kind == yaml.SequenceNode:
		for _, c := range n.Content {
			markPresent(c, t.Elem(), set)
		}
	case t.Kind() == reflect.Map && n.Kind == yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			markPresent(n.Content[i+1], t.Elem(), set)
		}
	}
}

// TestACCVAL016: FRR is a platform for routing only (ADR-0046).
func TestACCVAL016(t *testing.T) {
	src := fixture("frr-router.yaml")
	rep, _ := validateJSON(t, src)
	if !rep.Valid || len(rep.Issues) != 0 {
		t.Fatalf("frr-router.yaml: %+v", rep.Issues)
	}
	b, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	for name, add := range map[string]string{
		"ntp":   "      services: {ntp: {servers: [{address: 10.255.0.10}]}}\n",
		"vlans": "      layer2: {vlans: [{id: 10, name: USERS}]}\n",
	} {
		dst := filepath.Join(t.TempDir(), name+".yaml")
		doc := strings.Replace(string(b), "    intent:\n", "    intent:\n"+add, 1)
		if err := os.WriteFile(dst, []byte(doc), 0o600); err != nil {
			t.Fatal(err)
		}
		rep, _ = validateJSON(t, dst)
		if !hasIssue(rep, "CV3002", "") {
			t.Errorf("%s on frr: no CV3002 in %+v", name, rep.Issues)
		}
	}
}

// TestACCVAL017: SRv6 checks and FRR minimum versions (ADR-0027, ADR-0046).
func TestACCVAL017(t *testing.T) {
	src := filepath.Join(repoRoot(), "test", "acceptance", "testdata", "all-fields", "frr-srv6.yaml")
	rep, _ := validateJSON(t, src)
	if !rep.Valid || len(rep.Issues) != 0 {
		t.Fatalf("frr-srv6.yaml on 10.7.1: %+v", rep.Issues)
	}
	b, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct{ from, to, code string }{
		"old":   {`software_version: "10.7.1"`, `software_version: "10.2.1"`, "CV5102"},
		"stray": {`sid: "2001:db8:1:1:1::/80"`, `sid: "2001:db8:9:9:1::/80"`, "CV2017"},
	} {
		doc := strings.Replace(string(b), c.from, c.to, 1)
		if doc == string(b) {
			t.Fatalf("%s: fixture no longer contains %s", name, c.from)
		}
		dst := filepath.Join(t.TempDir(), name+".yaml")
		if err := os.WriteFile(dst, []byte(doc), 0o600); err != nil {
			t.Fatal(err)
		}
		rep, _ = validateJSON(t, dst)
		if !hasIssue(rep, c.code, "") {
			t.Errorf("%s: no %s in %+v", name, c.code, rep.Issues)
		}
	}
}
