package acceptance

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// withVersion writes the unset-version fixture to a temp file with
// target.software_version set, and returns its path.
func withVersion(t *testing.T, version string) string {
	t.Helper()
	b, err := os.ReadFile(versionData("frr-srv6-unset.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	doc := strings.Replace(string(b), "      model: frr\n", "      model: frr\n      software_version: \""+version+"\"\n", 1)
	if doc == string(b) {
		t.Fatal("fixture has no model line to anchor on")
	}
	p := filepath.Join(t.TempDir(), "frr-srv6-set.yaml")
	if err := os.WriteFile(p, []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// cv5102 returns the CV5102 issues of a report.
func cv5102(rep report) []string {
	var out []string
	for _, i := range rep.Issues {
		if i.Code == "CV5102" {
			out = append(out, i.Severity+" "+i.Path+": "+i.Message)
		}
	}
	return out
}

// TestVersionSetKeepsPerReleaseCheck (ADR-0053 clarification): a declared
// version is checked against the one version, as before, whatever the trains.
func TestVersionSetKeepsPerReleaseCheck(t *testing.T) {
	cat := versionData("catalog-mixed")
	t.Run("too old for static SIDs and uA", func(t *testing.T) {
		rep, r := validateJSON(t, withVersion(t, "10.2.1"), "--model-catalog", cat)
		got := cv5102(rep)
		if r.code != 1 || len(got) != 2 {
			t.Fatalf("exit %d, want 1 with two CV5102: %v", r.code, got)
		}
		for _, g := range got {
			if !strings.HasPrefix(g, "error ") || !strings.Contains(g, "device runs 10.2.1") || strings.Contains(g, "supported release") {
				t.Errorf("%s", g)
			}
		}
	})
	t.Run("new enough for static SIDs, too old for uA", func(t *testing.T) {
		rep, r := validateJSON(t, withVersion(t, "10.3.2"), "--model-catalog", cat)
		got := cv5102(rep)
		if r.code != 1 || len(got) != 1 || !strings.Contains(got[0], "srv6.ua needs software 10.4 or later; device runs 10.3.2") {
			t.Fatalf("exit %d: %v", r.code, got)
		}
	})
	t.Run("new enough for both", func(t *testing.T) {
		rep, r := validateJSON(t, withVersion(t, "10.4.1"), "--model-catalog", cat)
		if r.code != 0 || len(cv5102(rep)) != 0 || rep.Warnings != 0 {
			t.Fatalf("exit %d: %v %+v", r.code, cv5102(rep), rep.Issues)
		}
	})
	t.Run("a release outside the supported list is an error at its own path", func(t *testing.T) {
		rep, r := validateJSON(t, withVersion(t, "10.9.0"), "--model-catalog", cat)
		if r.code != 1 || !hasIssue(rep, "CV5102", "devices[0].target.software_version") {
			t.Fatalf("exit %d: %v", r.code, cv5102(rep))
		}
	})
}

// TestVersionUnsetReportShape: the JSON report leaves software_version out
// when it was not declared, and has it when it was.
func TestVersionUnsetReportShape(t *testing.T) {
	cat := versionData("catalog-mixed")
	device := func(file string) map[string]any {
		r := run(t, nil, "validate", "-f", file, "--model-catalog", cat, "--output", "json")
		var rep struct {
			Devices []map[string]any `json:"devices"`
		}
		if err := json.Unmarshal([]byte(r.stdout), &rep); err != nil || len(rep.Devices) != 1 {
			t.Fatalf("%v: %s%s", err, r.stdout, r.stderr)
		}
		return rep.Devices[0]
	}
	if d := device(versionData("frr-srv6-unset.yaml")); d["software_version"] != nil || d["model_profile"] != "frr-10" {
		t.Errorf("unset: %v", d)
	} else if _, has := d["software_version"]; has {
		t.Errorf("unset: key present: %v", d)
	}
	if d := device(withVersion(t, "10.4.1")); d["software_version"] != "10.4.1" {
		t.Errorf("declared: %v", d)
	}
}

// TestVersionUnsetFindings: each gated feature gets its own finding at its
// own path, the table output shows them, and --strict turns the warnings into
// a failing exit while the plain run passes.
func TestVersionUnsetFindings(t *testing.T) {
	file, cat := versionData("frr-srv6-unset.yaml"), versionData("catalog-mixed")
	rep, r := validateJSON(t, file, "--model-catalog", cat)
	got := cv5102(rep)
	if r.code != 0 || len(got) != 2 || rep.Warnings != 2 || rep.Errors != 0 {
		t.Fatalf("exit %d warnings %d: %v", r.code, rep.Warnings, got)
	}
	if !strings.Contains(got[0], "static_sids needs software 10.3") || !strings.Contains(got[0], "supported from 10.3.x on") ||
		!strings.Contains(got[1], "srv6.ua needs software 10.4") || !strings.Contains(got[1], "supported from 10.4.x on") {
		t.Errorf("%v", got)
	}
	if !strings.Contains(got[1], ".static_sids[2].behavior") {
		t.Errorf("uA finding should sit at the behavior: %s", got[1])
	}

	if s := run(t, nil, "validate", "-f", file, "--model-catalog", cat, "--strict"); s.code != 1 {
		t.Errorf("--strict exit %d, want 1: %s", s.code, s.stdout)
	}
	tbl := run(t, nil, "validate", "-f", file, "--model-catalog", cat, "--output", "table")
	if tbl.code != 0 || !strings.Contains(tbl.stdout, "CV5102") || !strings.Contains(tbl.stdout, "VALID: 1 device(s), 0 error(s), 2 warning(s)") {
		t.Errorf("table exit %d:\n%s", tbl.code, tbl.stdout)
	}

	// The same document against the old-train catalog lists the supported trains.
	rep, r = validateJSON(t, file, "--model-catalog", versionData("catalog-old"))
	errs := cv5102(rep)
	if r.code != 1 || len(errs) != 2 || !strings.Contains(errs[0], "(supported: 10.0.x, 10.1.x, 10.2.x)") {
		t.Errorf("exit %d: %v", r.code, errs)
	}
}
