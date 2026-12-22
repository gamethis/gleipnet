package validatetest

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gamethis/gleipnet/validate"
)

const classicIOSProfile = `apiVersion: gleipnet/v1
kind: ModelProfile
name: test-classic-ios
models: [TEST-IOS]
platform: ios
verified: true
source: {url: "https://example.invalid", checked: "2026-12-19"}
software:
  supported: ["15.2(7)E"]
  recommended: "15.2(7)E"
`

func iosDoc(version string, extra ...string) string {
	return dev("ios", "TEST-IOS", version, "", extra...)
}

func withIOSProfile(doc string) *validate.Report {
	return validate.ValidateBytes(ctx, []byte(doc), validate.WithModelCatalog(fstest.MapFS{"t.yaml": {Data: []byte(classicIOSProfile)}}))
}

// firmwareIssues returns the CV5102 issues reported at path.
func firmwareIssues(r *validate.Report, path string) []validate.Issue {
	var out []validate.Issue
	for _, is := range r.Issues {
		if is.Code == validate.CodeModelFirmware && strings.HasSuffix(is.Path, "."+path) {
			out = append(out, is)
		}
	}
	return out
}

// TestClassicIOSRebuildEndToEnd runs checkFirmware through ValidateBytes with
// an in-memory classic IOS profile whose supported list holds the bare train.
func TestClassicIOSRebuildEndToEnd(t *testing.T) {
	for _, v := range []string{"15.2(7)E", "15.2(7)E9", "15.2(7)E10", "15.2(7)E123", "15.2(7)E0s"} {
		t.Run("running "+v+" is supported", func(t *testing.T) {
			r := withIOSProfile(iosDoc(v))
			if r.HasCode(validate.CodeModelFirmware) {
				t.Fatalf("rebuild of a supported train flagged: %v", summary(r))
			}
		})
	}
	for _, v := range []string{"15.2(8)E1", "15.2(7)EA3", "15.2(7)E9A", "15.2(7)", "15.2(7)1", "15.0(2)E9"} {
		t.Run("running "+v+" is unsupported", func(t *testing.T) {
			r := withIOSProfile(iosDoc(v))
			got := firmwareIssues(r, "target.software_version")
			if len(got) != 1 || got[0].Severity != validate.SeverityError {
				t.Fatalf("want one CV5102 error at target.software_version, got %v", summary(r))
			}
			if !strings.Contains(got[0].Message, "15.2(7)E") {
				t.Errorf("message should list the supported train: %q", got[0].Message)
			}
		})
	}

	t.Run("firmware target that is a rebuild of the train", func(t *testing.T) {
		for _, tv := range []string{"15.2(7)E9", "15.2(7)E10", "15.2(7)E"} {
			doc := iosDoc("15.2(7)E1") + "    firmware: {target_version: \"" + tv + "\", image: x}\n"
			r := withIOSProfile(doc)
			if got := firmwareIssues(r, "firmware.target_version"); len(got) != 0 {
				t.Errorf("target %s: unexpected CV5102 %v", tv, summary(r))
			}
		}
	})
	t.Run("firmware target on another train", func(t *testing.T) {
		doc := iosDoc("15.2(7)E1") + "    firmware: {target_version: \"15.2(8)E1\", image: x}\n"
		got := firmwareIssues(withIOSProfile(doc), "firmware.target_version")
		if len(got) != 1 || got[0].Severity != validate.SeverityError {
			t.Fatalf("want one CV5102 error, got %v", got)
		}
	})
}

// TestClassicIOSRecommendedRebuild covers the recommended branch: a rebuild of
// the recommended train is the recommended train, so it must not warn.
func TestClassicIOSRecommendedRebuild(t *testing.T) {
	const prof = `apiVersion: gleipnet/v1
kind: ModelProfile
name: test-classic-ios-two
models: [TEST-IOS]
platform: ios
verified: true
source: {url: "https://example.invalid", checked: "2026-12-19"}
software:
  supported: ["15.2(7)E", "15.2(4)E"]
  recommended: "15.2(7)E"
`
	run := func(target string) *validate.Report {
		doc := iosDoc("15.2(4)E1") + "    firmware: {target_version: \"" + target + "\", image: x}\n"
		return validate.ValidateBytes(ctx, []byte(doc), validate.WithModelCatalog(fstest.MapFS{"t.yaml": {Data: []byte(prof)}}))
	}
	if got := firmwareIssues(run("15.2(7)E10"), "firmware.target_version"); len(got) != 0 {
		t.Errorf("rebuild of the recommended train warned: %v", got)
	}
	got := firmwareIssues(run("15.2(4)E7"), "firmware.target_version")
	if len(got) != 1 || got[0].Severity != validate.SeverityWarning {
		t.Errorf("supported but not recommended must warn once, got %v", got)
	}
}
