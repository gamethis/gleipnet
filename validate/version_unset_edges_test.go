package validate

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"testing/fstest"
)

// TestTrainFloorAndHas pins trainFloor and trainHas on every pattern form a
// profile may list (ADR-0053): ".x" trains, exact releases (IOS XE, NX-OS),
// and classic IOS trains with rebuilds.
func TestTrainFloorAndHas(t *testing.T) {
	for _, tc := range []struct {
		name, pattern, min string
		floor              string
		all, some          bool
	}{
		// ".x" trains
		{"train: min equals floor", "10.3.x", "10.3", "10.3", true, true},
		{"train: min below floor", "10.3.x", "10.2", "10.3", true, true},
		{"train: min far below floor", "10.3.x", "9.1", "10.3", true, true},
		{"train: min inside train", "10.3.x", "10.3.2", "10.3", false, true},
		{"train: min above train", "10.3.x", "10.4", "10.3", false, false},
		{"train: min in a later patch of a later train", "10.3.x", "10.4.1", "10.3", false, false},
		{"train: min is a longer number, not a prefix", "10.3.x", "10.30", "10.3", false, false},
		{"train: floor above min with a patch", "17.13.x", "17.12.4", "17.13", true, true},
		// IOS XE exact releases
		{"exact: min equals release", "17.12.4", "17.12.4", "17.12.4", true, true},
		{"exact: min below release", "17.12.4", "17.12.3", "17.12.4", true, true},
		{"exact: min above release", "17.12.4", "17.12.5", "17.12.4", false, false},
		{"exact: min is the bare train", "17.12.4", "17.12", "17.12.4", true, true},
		{"exact: patch 10 is above patch 9", "17.12.9", "17.12.10", "17.12.9", false, false},
		// NX-OS exact releases
		{"nxos: min equals release", "10.4(3)", "10.4(3)", "10.4(3)", true, true},
		{"nxos: min below release", "10.4(3)", "10.4(2)", "10.4(3)", true, true},
		{"nxos: min above release", "10.4(3)", "10.4(4)", "10.4(3)", false, false},
		{"nxos: min on the next train", "10.4(3)", "10.5(1)", "10.4(3)", false, false},
		{"nxos: min is the bare train", "10.4(3)", "10.4", "10.4(3)", true, true},
		{"nxos: two-digit maintenance above one-digit", "10.4(3)", "10.4(10)", "10.4(3)", false, false},
		// classic IOS trains
		{"ios: min equals train", "15.2(7)E", "15.2(7)E", "15.2(7)E", true, true},
		{"ios: min is a rebuild of the train", "15.2(7)E", "15.2(7)E9", "15.2(7)E", false, true},
		{"ios: min is a lettered rebuild", "15.2(7)E", "15.2(7)E0s", "15.2(7)E", false, true},
		{"ios: min is a two-digit rebuild", "15.2(7)E", "15.2(7)E10", "15.2(7)E", false, true},
		{"ios: min on an older maintenance train", "15.2(7)E", "15.2(4)E", "15.2(7)E", true, true},
		{"ios: min on a newer maintenance train", "15.2(7)E", "15.2(8)E", "15.2(7)E", false, false},
		{"ios: min on another release family", "15.2(7)E", "15.2(7)S", "15.2(7)E", false, false},
		{"ios: min on a longer train name", "15.2(7)E", "15.2(7)EA3", "15.2(7)E", false, false},
		{"ios: dotted train covers classic releases", "15.2.x", "15.2(7)E9", "15.2", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := trainFloor(tc.pattern); got != tc.floor {
				t.Errorf("trainFloor(%q) = %q, want %q", tc.pattern, got, tc.floor)
			}
			all, some := trainHas(tc.pattern, tc.min)
			if all != tc.all || some != tc.some {
				t.Errorf("trainHas(%q, %q) = (%v, %v), want (%v, %v)", tc.pattern, tc.min, all, some, tc.all, tc.some)
			}
			if all && !some {
				t.Errorf("trainHas(%q, %q): all without some", tc.pattern, tc.min)
			}
		})
	}
}

// across runs checkFeatureAcrossTrains and returns what it emitted.
type finding struct {
	sev  Severity
	path string
	msg  string
}

func across(min string, supported []string, sev Severity, note string) []finding {
	var out []finding
	emit := func(code string, s Severity, path, format string, args ...any) {
		if code != CodeModelFirmware {
			panic("unexpected code " + code)
		}
		out = append(out, finding{s, path, fmt.Sprintf(format, args...)})
	}
	checkFeatureAcrossTrains(FeatureUse{Feature: "x", Path: "intent.x"}, min, supported, sev, note, emit)
	return out
}

// TestAcrossTrainsMixedForms: one supported list may mix ".x" trains, exact
// releases and classic IOS trains. The verdict and the named train must not
// depend on list order.
func TestAcrossTrainsMixedForms(t *testing.T) {
	for _, tc := range []struct {
		name      string
		min       string
		supported []string
		want      Severity // "" = no finding
		from      string   // train named in a warning
	}{
		{"exact and train, min inside the train", "17.12.4", []string{"17.9.x", "17.12.3", "17.12.x"}, SeverityWarning, "17.12.x"},
		{"exact above min and a train that reaches it", "17.12.4", []string{"17.12.5", "17.12.x"}, SeverityWarning, "17.12.x"},
		{"exact release newer than min only", "17.12.4", []string{"17.9.x", "17.12.5"}, SeverityWarning, "17.12.5"},
		{"every form already has it", "17.9", []string{"17.9.x", "17.12.3", "17.13.x"}, "", ""},
		{"no form has it", "17.14", []string{"17.9.x", "17.12.3", "17.13.x"}, SeverityError, ""},
		{"nxos exact releases, some reach min", "10.4(3)", []string{"10.3(5)", "10.4(2)", "10.4(3)", "10.5(1)"}, SeverityWarning, "10.4(3)"},
		{"nxos exact releases, all reach min", "10.3(1)", []string{"10.3(5)", "10.4(2)"}, "", ""},
		{"nxos exact releases, none reach min", "10.6(1)", []string{"10.3(5)", "10.4(2)"}, SeverityError, ""},
		{"classic IOS train beside dotted train", "15.2(7)E3", []string{"15.0.x", "15.2(7)E", "15.2.x"}, SeverityWarning, "15.2.x"},
		{"duplicate patterns", "10.4", []string{"10.3.x", "10.4.x", "10.4.x"}, SeverityWarning, "10.4.x"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Every rotation of the list gives the same answer.
			for r := 0; r < len(tc.supported); r++ {
				list := append(append([]string{}, tc.supported[r:]...), tc.supported[:r]...)
				got := across(tc.min, list, SeverityError, "")
				if tc.want == "" {
					if len(got) != 0 {
						t.Fatalf("order %v: want no finding, got %+v", list, got)
					}
					continue
				}
				if len(got) != 1 || got[0].sev != tc.want {
					t.Fatalf("order %v: want one %s, got %+v", list, tc.want, got)
				}
				if tc.from != "" && !strings.Contains(got[0].msg, "supported from "+tc.from+" on") {
					t.Errorf("order %v: message %q does not name %s", list, got[0].msg, tc.from)
				}
				if tc.from == "" && !strings.Contains(got[0].msg, "no supported release has it") {
					t.Errorf("order %v: error message %q does not say no release has it", list, got[0].msg)
				}
			}
		})
	}
}

// TestAcrossTrainsMessagesAndSeverity: the severity argument only softens the
// "no train has it" error; the "some trains" warning is always a warning; the
// unverified-profile note rides on both.
func TestAcrossTrainsMessagesAndSeverity(t *testing.T) {
	const note = " (model profile p not yet verified against its datasheet)"
	trains := []string{"10.2.x", "10.3.x", "10.4.x"}

	t.Run("no train, verified profile", func(t *testing.T) {
		got := across("10.9", trains, SeverityError, "")
		if len(got) != 1 || got[0].sev != SeverityError || got[0].path != "intent.x" {
			t.Fatalf("%+v", got)
		}
		want := "x needs software 10.9 or later; no supported release has it (supported: 10.2.x, 10.3.x, 10.4.x)"
		if got[0].msg != want {
			t.Errorf("message %q, want %q", got[0].msg, want)
		}
	})
	t.Run("no train, unverified profile", func(t *testing.T) {
		got := across("10.9", trains, SeverityWarning, note)
		if len(got) != 1 || got[0].sev != SeverityWarning || !strings.HasSuffix(got[0].msg, note) {
			t.Fatalf("%+v", got)
		}
	})
	t.Run("some trains, verified profile", func(t *testing.T) {
		got := across("10.4", trains, SeverityError, "")
		if len(got) != 1 || got[0].sev != SeverityWarning || got[0].path != "intent.x" {
			t.Fatalf("%+v", got)
		}
		want := "x needs software 10.4 or later; supported from 10.4.x on, not on every supported release; checked again at precheck"
		if got[0].msg != want {
			t.Errorf("message %q, want %q", got[0].msg, want)
		}
	})
	t.Run("some trains, unverified profile", func(t *testing.T) {
		got := across("10.4", trains, SeverityWarning, note)
		if len(got) != 1 || got[0].sev != SeverityWarning || !strings.HasSuffix(got[0].msg, note) {
			t.Fatalf("%+v", got)
		}
	})
	t.Run("every train has it says nothing, with or without a note", func(t *testing.T) {
		if got := across("10.1", trains, SeverityWarning, note); len(got) != 0 {
			t.Fatalf("%+v", got)
		}
	})
	t.Run("empty supported list says nothing", func(t *testing.T) {
		for _, list := range [][]string{nil, {}} {
			if got := across("10.9", list, SeverityError, ""); len(got) != 0 {
				t.Fatalf("%+v", got)
			}
		}
	})
}

// frrFeatureProfile is an in-memory FRR profile with two gated features.
func frrFeatureProfile(verified bool, supported ...string) string {
	var sb strings.Builder
	sb.WriteString("apiVersion: gleipnet/v1\nkind: ModelProfile\nname: test-frr\nmodels: [TEST-FRR]\nplatform: frr\n")
	fmt.Fprintf(&sb, "verified: %v\n", verified)
	sb.WriteString("source: {url: \"https://example.invalid\", checked: \"2026-12-19\"}\nsoftware:\n")
	if len(supported) > 0 {
		sb.WriteString("  supported: [" + strings.Join(quote(supported), ", ") + "]\n")
	}
	sb.WriteString("  feature_min_version:\n    routing.segment_routing.srv6.static_sids: \"10.3\"\n    routing.segment_routing.srv6.ua: \"10.4\"\n")
	return sb.String()
}

func quote(in []string) []string {
	out := make([]string, len(in))
	for i, s := range in {
		out[i] = `"` + s + `"`
	}
	return out
}

// frrUnset is a one-device FRR document with the given target tail, and no
// software_version unless the tail adds one.
func frrUnset(intent, tail string) string {
	return "apiVersion: gleipnet/v1\nkind: ConfigSet\ndevices:\n  - target: {device: f1, region: r, platform: frr, model: TEST-FRR, mgmt_address: 10.0.0.1" + tail + "}\n" +
		"    intent:\n" + indent(intent, 6)
}

func withFRRProfile(doc, profile string) *Report {
	return ValidateBytes(ctx, []byte(doc), WithModelCatalog(fstest.MapFS{"t.yaml": {Data: []byte(profile)}}))
}

// TestUnsetVersionEndToEnd runs the unset path through Validate: severity,
// path and message per feature, the unverified-profile note, and the verdict.
// TestSetVersionKeepsOldPath: with a version set, Validate still compares
// that one version against feature minimums and the supported list, and
// never takes the across-trains path.
// TestFirmwareIntentWithVersionUnset: firmware.target_version keeps its
// support check with no version declared, and the downgrade/already-running
// warning (CV2015) is skipped because there is nothing to compare with.
// TestDeviceResultVersionOmitted: the report leaves software_version out
// when the document did not declare one, and keeps it when it did.
func TestDeviceResultVersionOmitted(t *testing.T) {
	prof := frrFeatureProfile(true, "10.4.x")
	unset := withFRRProfile(frrUnset("system: {hostname: f1}", ""), prof)
	set := withFRRProfile(frrUnset("system: {hostname: f1}", `, software_version: "10.4.1"`), prof)
	if unset.Devices[0].SoftwareVersion != "" || set.Devices[0].SoftwareVersion != "10.4.1" {
		t.Fatalf("unset %q set %q", unset.Devices[0].SoftwareVersion, set.Devices[0].SoftwareVersion)
	}
	for name, tc := range map[string]struct {
		rep  *Report
		want bool
	}{"unset": {unset, false}, "set": {set, true}} {
		b, err := json.Marshal(tc.rep)
		if err != nil {
			t.Fatal(err)
		}
		var doc struct {
			Devices []map[string]any `json:"devices"`
		}
		if err := json.Unmarshal(b, &doc); err != nil || len(doc.Devices) != 1 {
			t.Fatalf("%s: %v %s", name, err, b)
		}
		_, has := doc.Devices[0]["software_version"]
		if has != tc.want {
			t.Errorf("%s: software_version present = %v, want %v: %s", name, has, tc.want, b)
		}
		// The fields the version used to sit between are untouched.
		for _, k := range []string{"device", "region", "platform", "model", "in_scope", "resolved_sha256", "profile_verified"} {
			if _, ok := doc.Devices[0][k]; !ok {
				t.Errorf("%s: %s missing: %s", name, k, b)
			}
		}
	}
	// A report with no profile and no version still lists the device.
	r := ValidateBytes(ctx, []byte(frrUnset("system: {hostname: f1}", "")))
	if len(r.Devices) != 1 || r.Devices[0].SoftwareVersion != "" {
		t.Fatalf("%+v", r.Devices)
	}
}

// TestUnsetVersionDeviceHash: the resolved hash covers a declared version, so
// a version asserted later (or changed) shows up as a changed device, while a
// document with no version hashes the same however the empty value is written.
func TestUnsetVersionDeviceHash(t *testing.T) {
	prof := frrFeatureProfile(true, "10.4.x")
	hash := func(tail string) string {
		return withFRRProfile(frrUnset("system: {hostname: f1}", tail), prof).Devices[0].ResolvedSHA256
	}
	unset, empty := hash(""), hash(`, software_version: ""`)
	if unset != empty {
		t.Errorf("unset and empty differ: %s %s", unset, empty)
	}
	a, b := hash(`, software_version: "10.4.1"`), hash(`, software_version: "10.4.2"`)
	if a == unset || a == b || len(a) != 64 {
		t.Errorf("declared versions must change the hash: unset %s a %s b %s", unset, a, b)
	}
}
