package acceptance

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// srv6NoVersion is the SRv6 all-fields file with target.software_version
// removed, so the validator takes the ADR-0053 unset path.
func srv6NoVersion(t *testing.T) string {
	t.Helper()
	src := filepath.Join(repoRoot(), "test", "acceptance", "testdata", "all-fields", "frr-srv6.yaml")
	b, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	const line = "      software_version: \"10.7.1\"\n"
	doc := strings.Replace(string(b), line, "", 1)
	if doc == string(b) {
		t.Fatalf("frr-srv6.yaml no longer contains %q", line)
	}
	dst := filepath.Join(t.TempDir(), "frr-srv6-unset.yaml")
	if err := os.WriteFile(dst, []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	return dst
}

// TestACCVER006: with no version declared, a feature no supported release
// has is an error (ADR-0053 decision 3).
func TestACCVER006(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(repoRoot(), "validate", "models", "frr-10.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	const later = "    - \"10.3.x\"\n    - \"10.4.x\"\n    - \"10.5.x\"\n    - \"10.6.x\"\n    - \"10.7.x\"\n"
	prof := strings.Replace(string(b), later, "", 1)
	prof = strings.Replace(prof, "  recommended: \"10.7.x\"\n", "", 1)
	if prof == string(b) {
		t.Fatal("frr-10.yaml supported list changed; update this test")
	}
	cat := t.TempDir()
	if err := os.WriteFile(filepath.Join(cat, "frr-10.yaml"), []byte(prof), 0o600); err != nil {
		t.Fatal(err)
	}
	rep, r := validateJSON(t, srv6NoVersion(t), "--model-catalog", cat)
	if r.code != 1 || rep.Valid {
		t.Fatalf("exit %d valid %v, want 1 false: %+v", r.code, rep.Valid, rep.Issues)
	}
	found := false
	for _, i := range rep.Issues {
		if i.Code == "CV5102" && i.Severity == "error" && strings.Contains(i.Message, "no supported release has it") {
			found = true
		}
	}
	if !found {
		t.Errorf("no CV5102 error for SRv6 on 10.0.x-10.2.x: %+v", rep.Issues)
	}
}

// TestACCVER007: with no version declared, a feature only some supported
// releases have is a warning naming the oldest train that has it.
func TestACCVER007(t *testing.T) {
	rep, r := validateJSON(t, srv6NoVersion(t))
	if r.code != 0 || !rep.Valid || rep.Errors != 0 {
		t.Fatalf("exit %d valid %v errors %d, want 0 true 0: %+v", r.code, rep.Valid, rep.Errors, rep.Issues)
	}
	want := map[string]bool{"10.3.x": false, "10.4.x": false}
	for _, i := range rep.Issues {
		if i.Code != "CV5102" || i.Severity != "warning" {
			t.Errorf("unexpected finding %+v", i)
			continue
		}
		for train := range want {
			if strings.Contains(i.Message, "supported from "+train+" on") {
				want[train] = true
			}
		}
	}
	for train, ok := range want {
		if !ok {
			t.Errorf("no CV5102 warning naming %s: %+v", train, rep.Issues)
		}
	}
}
