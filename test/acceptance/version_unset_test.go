package acceptance

import (
	"path/filepath"
	"strings"
	"testing"
)

// versionData is a file under test/acceptance/testdata/version. The profiles
// there are pinned copies, so a curator's change to the real FRR profile
// never changes what these cases prove.
func versionData(parts ...string) string {
	return filepath.Join(append([]string{repoRoot(), "test", "acceptance", "testdata", "version"}, parts...)...)
}

// TestACCVER006: with no version declared, a feature no supported release
// has is an error (ADR-0053 decision 3).
func TestACCVER006(t *testing.T) {
	rep, r := validateJSON(t, versionData("frr-srv6-unset.yaml"), "--model-catalog", versionData("catalog-old"))
	if r.code != 1 || rep.Valid {
		t.Fatalf("exit %d valid %v, want 1 false: %+v", r.code, rep.Valid, rep.Issues)
	}
	for _, i := range rep.Issues {
		if i.Code == "CV5102" && i.Severity == "error" && strings.Contains(i.Message, "no supported release has it") {
			return
		}
	}
	t.Errorf("no CV5102 error for SRv6 on 10.0.x-10.2.x: %+v", rep.Issues)
}

// TestACCVER007: with no version declared, a feature only some supported
// releases have is a warning naming the oldest train that has it.
func TestACCVER007(t *testing.T) {
	rep, r := validateJSON(t, versionData("frr-srv6-unset.yaml"), "--model-catalog", versionData("catalog-mixed"))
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
