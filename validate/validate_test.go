package validate

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

var ctx = context.Background()

func fixture(t *testing.T, parts ...string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(append([]string{"..", "testdata", "configs"}, parts...)...))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func summary(r *Report) []string {
	var out []string
	for _, is := range r.Issues {
		out = append(out, string(is.Severity)+" "+is.Code+" "+is.Device+" "+is.Path)
	}
	return out
}

// expectedAllOptions lists the model findings the C9300 profile must raise.
func TestCancelledContext(t *testing.T) {
	c, cancel := context.WithCancel(ctx)
	cancel()
	r := ValidateBytes(c, fixture(t, "mock-estate.yaml"))
	if r.Valid || !r.HasCode(CodeCancelled) {
		t.Fatalf("cancelled run must fail: %v", summary(r))
	}
}

func TestReportHelpers(t *testing.T) {
	r := &Report{Devices: []DeviceResult{{Device: "a"}}, Issues: []Issue{
		{Code: "X", Severity: SeverityWarning, Device: "a", Path: "p2"},
		{Code: "Y", Severity: SeverityError, Device: "a", Path: "p1"},
		{Code: "Z", Severity: SeverityError, Device: "", Path: "p0"},
		{Code: "W", Severity: SeverityWarning, Device: "zz", Path: "p0"},
	}}
	r.finish()
	if r.Errors != 2 || r.Warnings != 2 || r.Devices[0].Errors != 1 || r.Devices[0].Warnings != 1 || r.Valid {
		t.Fatalf("%+v", r)
	}
	if r.Issues[0].Code != "Z" || r.Issues[1].Code != "Y" {
		t.Fatalf("sort order: %+v", r.Issues)
	}
	empty := &Report{}
	empty.finish()
	if empty.Devices == nil || empty.Issues == nil || !empty.Valid {
		t.Fatal("empty report must have non-nil slices and be valid")
	}
	same := &Report{Issues: []Issue{{Device: "a", Path: "p", Code: "B"}, {Device: "a", Path: "p", Code: "A"}}}
	same.finish()
	if same.Issues[0].Code != "A" {
		t.Fatal("tie broken by code")
	}
}

func TestRulesCatalog(t *testing.T) {
	seen := map[string]bool{}
	for _, r := range Rules() {
		if seen[r.Code] || r.Summary == "" || r.Layer < 1 || r.Layer > 5 {
			t.Errorf("bad rule %+v", r)
		}
		seen[r.Code] = true
	}
	for _, rule := range builtinRules() {
		if rule.Code() == "" {
			t.Error("rule without code")
		}
	}
}
