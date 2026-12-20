package validate

import (
	"strings"
	"testing"
	"testing/fstest"
)

// TestVersionMatchesEdges pins the corners of versionMatches for classic IOS
// trains (GN-5): what a rebuild suffix may and may not contain.
func TestVersionMatchesEdges(t *testing.T) {
	longDigits := strings.Repeat("9", 5000)
	for _, tc := range []struct {
		name, v, pattern string
		want             bool
	}{
		{"empty version, train", "", "15.2(7)E", false},
		{"empty version, digit pattern", "", "1.2.3", false},
		{"both empty is exact", "", "", true},
		{"lowercase pattern, lowercase rebuild", "15.2(7)e9", "15.2(7)e", true},
		{"lowercase pattern, uppercase version", "15.2(7)E9", "15.2(7)e", false},
		{"uppercase pattern, lowercase version", "15.2(7)e9", "15.2(7)E", false},
		{"multi-letter train takes its rebuild", "15.2(7)EA3", "15.2(7)EA", true},
		{"multi-letter train exact", "15.2(7)EA", "15.2(7)EA", true},
		{"short train does not take a longer train", "15.2(7)EA3", "15.2(7)E", false},
		{"long train does not take a shorter one", "15.2(7)E3", "15.2(7)EA", false},
		{"plus sign", "15.2(7)E+9", "15.2(7)E", false},
		{"minus sign", "15.2(7)E-9", "15.2(7)E", false},
		{"leading plus on version", "+15.2(7)E9", "15.2(7)E", false},
		{"space before rebuild", "15.2(7)E 9", "15.2(7)E", false},
		{"trailing newline", "15.2(7)E9\n", "15.2(7)E", false},
		{"dot inside rebuild", "15.2(7)E9.1", "15.2(7)E", false},
		{"very long numeric suffix", "15.2(7)E" + longDigits, "15.2(7)E", true},
		{"very long suffix, lowercase letter", "15.2(7)E" + longDigits + "a", "15.2(7)E", true},
		{"very long suffix, uppercase letter", "15.2(7)E" + longDigits + "A", "15.2(7)E", false},
		{"arabic-indic digit", "15.2(7)E\u0663", "15.2(7)E", false},
		{"fullwidth digit", "15.2(7)E\uff19", "15.2(7)E", false},
		{"non-ASCII letter in suffix", "15.2(7)E\u00e9", "15.2(7)E", false},
		{"non-ASCII pattern end is exact only", "15.2(7)\u00c9", "15.2(7)\u00c9", true},
		{"non-ASCII pattern end takes no suffix", "15.2(7)\u00c99", "15.2(7)\u00c9", false},
		{"digit pattern takes no suffix", "15.2(7)9", "15.2(7)", false},
		{"paren pattern takes no suffix", "15.2(7)E9", "15.2(7)", false},
		{".x pattern still matches a classic train", "15.2(7)E9", "15.2.x", true},
		{".x pattern with dot rebuild", "17.12.4", "17.12.x", true},
		{".x pattern is not a prefix of a longer number", "17.120.1", "17.12.x", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := versionMatches(tc.v, tc.pattern); got != tc.want {
				t.Errorf("versionMatches(%q, %q) = %v, want %v", trunc(tc.v), tc.pattern, got, tc.want)
			}
		})
	}
}

func trunc(s string) string {
	if len(s) > 40 {
		return s[:40] + "..."
	}
	return s
}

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

func withIOSProfile(doc string) *Report {
	return ValidateBytes(ctx, []byte(doc), WithModelCatalog(fstest.MapFS{"t.yaml": {Data: []byte(classicIOSProfile)}}))
}

// firmwareIssues returns the CV5102 issues reported at path.
func firmwareIssues(r *Report, path string) []Issue {
	var out []Issue
	for _, is := range r.Issues {
		if is.Code == CodeModelFirmware && strings.HasSuffix(is.Path, "."+path) {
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
			if r.HasCode(CodeModelFirmware) {
				t.Fatalf("rebuild of a supported train flagged: %v", summary(r))
			}
		})
	}
	for _, v := range []string{"15.2(8)E1", "15.2(7)EA3", "15.2(7)E9A", "15.2(7)", "15.2(7)1", "15.0(2)E9"} {
		t.Run("running "+v+" is unsupported", func(t *testing.T) {
			r := withIOSProfile(iosDoc(v))
			got := firmwareIssues(r, "target.software_version")
			if len(got) != 1 || got[0].Severity != SeverityError {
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
		if len(got) != 1 || got[0].Severity != SeverityError {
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
	run := func(target string) *Report {
		doc := iosDoc("15.2(4)E1") + "    firmware: {target_version: \"" + target + "\", image: x}\n"
		return ValidateBytes(ctx, []byte(doc), WithModelCatalog(fstest.MapFS{"t.yaml": {Data: []byte(prof)}}))
	}
	if got := firmwareIssues(run("15.2(7)E10"), "firmware.target_version"); len(got) != 0 {
		t.Errorf("rebuild of the recommended train warned: %v", got)
	}
	got := firmwareIssues(run("15.2(4)E7"), "firmware.target_version")
	if len(got) != 1 || got[0].Severity != SeverityWarning {
		t.Errorf("supported but not recommended must warn once, got %v", got)
	}
}
