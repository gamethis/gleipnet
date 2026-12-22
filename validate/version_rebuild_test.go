package validate

import (
	"strings"
	"testing"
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

// firmwareIssues returns the CV5102 issues reported at path.
// TestClassicIOSRebuildEndToEnd runs checkFirmware through ValidateBytes with
// an in-memory classic IOS profile whose supported list holds the bare train.
// TestClassicIOSRecommendedRebuild covers the recommended branch: a rebuild of
// the recommended train is the recommended train, so it must not warn.
