package validate

import (
	"fmt"
	"strings"
	"testing"
)

// TestFeatureAcrossTrains covers ADR-0053 decision 3: with no declared
// software version, a version-gated feature is checked against every
// supported train.
func TestFeatureAcrossTrains(t *testing.T) {
	for _, tc := range []struct {
		name      string
		min       string
		supported []string
		want      Severity // "" means no finding
		wantFrom  string   // oldest train named in a warning
	}{
		{"every train has it", "10.3", []string{"10.3.x", "10.4.x"}, "", ""},
		{"older than every train", "9.1", []string{"10.3.x", "10.4.x"}, "", ""},
		{"some trains have it", "10.4", []string{"10.2.x", "10.4.x", "10.3.x"}, SeverityWarning, "10.4.x"},
		{"inside a train", "10.3.2", []string{"10.2.x", "10.3.x"}, SeverityWarning, "10.3.x"},
		{"inside the only train", "17.12.4", []string{"17.12.x"}, SeverityWarning, "17.12.x"},
		{"no train has it", "10.6", []string{"10.3.x", "10.4.x"}, SeverityError, ""},
		{"exact releases", "17.12.4", []string{"17.12.3", "17.12.5"}, SeverityWarning, "17.12.5"},
		{"exact release too old", "17.12.4", []string{"17.12.3"}, SeverityError, ""},
		{"classic IOS rebuild", "15.2(7)E3", []string{"15.2(4)E", "15.2(7)E"}, SeverityWarning, "15.2(7)E"},
		{"classic IOS older train", "15.2(4)E", []string{"15.2(7)E"}, "", ""},
		{"no supported list", "10.3", nil, "", ""},
		{"minimum with trailing zero", "10.3.0", []string{"10.3.x", "10.4.x"}, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got []string
			var sev Severity
			emit := func(code string, s Severity, path, format string, args ...any) {
				if code != CodeModelFirmware || path != "intent.x" {
					t.Errorf("code %s path %s", code, path)
				}
				sev = s
				got = append(got, fmt.Sprintf(format, args...))
			}
			checkFeatureAcrossTrains(FeatureUse{Feature: "x", Path: "intent.x"}, tc.min, tc.supported, SeverityError, "", emit)
			if tc.want == "" {
				if len(got) != 0 {
					t.Fatalf("want no finding, got %q", got)
				}
				return
			}
			if len(got) != 1 || sev != tc.want {
				t.Fatalf("want one %s, got %s %q", tc.want, sev, got)
			}
			if tc.wantFrom != "" && !strings.Contains(got[0], "supported from "+tc.wantFrom+" on") {
				t.Errorf("message %q does not name %s", got[0], tc.wantFrom)
			}
		})
	}
}
