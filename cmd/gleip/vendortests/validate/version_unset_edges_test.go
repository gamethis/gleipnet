package validatetest

import (
	"fmt"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gamethis/gleipnet/validate"
)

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

const srv6Intent = `routing: {segment_routing: {srv6: {locators: [{name: L, prefix: "2001:db8:1::/48"}], static_sids: [{sid: "2001:db8:1:0:1::/80", locator: L, behavior: un}, {sid: "2001:db8:1:0:2::/80", locator: L, behavior: ua, interface: eth1, next_hop: "fe80::2"}]}}}`

// frrUnset is a one-device FRR document with the given target tail, and no
// software_version unless the tail adds one.
func frrUnset(intent, tail string) string {
	return "apiVersion: gleipnet/v1\nkind: ConfigSet\ndevices:\n  - target: {device: f1, region: r, platform: frr, model: TEST-FRR, mgmt_address: 10.0.0.1" + tail + "}\n" +
		"    intent:\n" + indent(intent, 6)
}

func withFRRProfile(doc, profile string) *validate.Report {
	return validate.ValidateBytes(ctx, []byte(doc), validate.WithModelCatalog(fstest.MapFS{"t.yaml": {Data: []byte(profile)}}))
}

func firmwareFindings(r *validate.Report) []validate.Issue {
	var out []validate.Issue
	for _, is := range r.Issues {
		if is.Code == validate.CodeModelFirmware {
			out = append(out, is)
		}
	}
	return out
}

// TestUnsetVersionEndToEnd runs the unset path through Validate: severity,
// path and message per feature, the unverified-profile note, and the verdict.
func TestUnsetVersionEndToEnd(t *testing.T) {
	t.Run("verified, some trains: warnings per feature, still valid", func(t *testing.T) {
		r := withFRRProfile(frrUnset(srv6Intent, ""), frrFeatureProfile(true, "10.2.x", "10.3.x", "10.4.x"))
		got := firmwareFindings(r)
		if len(got) != 2 {
			t.Fatalf("want two CV5102, got %v", summary(r))
		}
		for _, is := range got {
			if is.Severity != validate.SeverityWarning || is.Device != "f1" {
				t.Errorf("%+v", is)
			}
		}
		if !strings.Contains(got[0].Message, "routing.segment_routing.srv6.static_sids needs software 10.3") ||
			!strings.Contains(got[0].Message, "supported from 10.3.x on") {
			t.Errorf("static_sids: %q", got[0].Message)
		}
		if !strings.Contains(got[1].Message, "routing.segment_routing.srv6.ua needs software 10.4") ||
			!strings.Contains(got[1].Message, "supported from 10.4.x on") {
			t.Errorf("ua: %q", got[1].Message)
		}
		if got[0].Path == got[1].Path || !strings.HasPrefix(got[1].Path, "devices[0].intent.routing.segment_routing.srv6.static_sids[1]") {
			t.Errorf("paths %q %q", got[0].Path, got[1].Path)
		}
		if !r.Valid || r.Errors != 0 || r.Warnings != 2 {
			t.Errorf("valid %v errors %d warnings %d", r.Valid, r.Errors, r.Warnings)
		}
		if s := validate.ValidateBytes(ctx, []byte(frrUnset(srv6Intent, "")), validate.WithStrict(), validate.WithModelCatalog(fstest.MapFS{"t.yaml": {Data: []byte(frrFeatureProfile(true, "10.2.x", "10.4.x"))}})); s.Valid {
			t.Error("strict mode must fail on the precheck warning")
		}
	})
	t.Run("verified, no train: errors, invalid", func(t *testing.T) {
		r := withFRRProfile(frrUnset(srv6Intent, ""), frrFeatureProfile(true, "10.0.x", "10.1.x", "10.2.x"))
		got := firmwareFindings(r)
		if len(got) != 2 || r.Valid || r.Errors != 2 {
			t.Fatalf("want two errors, got %v (errors %d)", summary(r), r.Errors)
		}
		for _, is := range got {
			if is.Severity != validate.SeverityError || strings.Contains(is.Message, "not yet verified") {
				t.Errorf("%+v", is)
			}
		}
	})
	t.Run("unverified, no train: warning with the note, still valid", func(t *testing.T) {
		r := withFRRProfile(frrUnset(srv6Intent, ""), frrFeatureProfile(false, "10.0.x", "10.1.x", "10.2.x"))
		got := firmwareFindings(r)
		if len(got) != 2 || !r.Valid || r.Errors != 0 {
			t.Fatalf("want two warnings and a valid report, got %v", summary(r))
		}
		for _, is := range got {
			if is.Severity != validate.SeverityWarning || !strings.Contains(is.Message, "no supported release has it") ||
				!strings.HasSuffix(is.Message, "(model profile test-frr not yet verified against its datasheet)") {
				t.Errorf("%+v", is)
			}
		}
	})
	t.Run("unverified, some trains: warning with the note", func(t *testing.T) {
		r := withFRRProfile(frrUnset(srv6Intent, ""), frrFeatureProfile(false, "10.2.x", "10.4.x"))
		got := firmwareFindings(r)
		if len(got) != 2 {
			t.Fatalf("%v", summary(r))
		}
		for _, is := range got {
			if is.Severity != validate.SeverityWarning || !strings.HasSuffix(is.Message, "not yet verified against its datasheet)") {
				t.Errorf("%+v", is)
			}
		}
	})
	t.Run("every supported train has it: nothing", func(t *testing.T) {
		r := withFRRProfile(frrUnset(srv6Intent, ""), frrFeatureProfile(true, "10.4.x", "10.5.x"))
		if got := firmwareFindings(r); len(got) != 0 {
			t.Fatalf("%v", summary(r))
		}
	})
	t.Run("profile with no supported list: skipped, not an error", func(t *testing.T) {
		r := withFRRProfile(frrUnset(srv6Intent, ""), frrFeatureProfile(true))
		if got := firmwareFindings(r); len(got) != 0 || !r.Valid {
			t.Fatalf("%v", summary(r))
		}
	})
	t.Run("feature not used: nothing", func(t *testing.T) {
		r := withFRRProfile(frrUnset("system: {hostname: f1}", ""), frrFeatureProfile(true, "10.0.x"))
		if got := firmwareFindings(r); len(got) != 0 {
			t.Fatalf("%v", summary(r))
		}
	})
	t.Run("no model profile: only the unknown-model warning", func(t *testing.T) {
		doc := strings.Replace(frrUnset(srv6Intent, ""), "TEST-FRR", "OTHER", 1)
		r := withFRRProfile(doc, frrFeatureProfile(true, "10.0.x"))
		if got := firmwareFindings(r); len(got) != 0 || !r.HasCode(validate.CodeModelUnknown) {
			t.Fatalf("%v", summary(r))
		}
	})
	t.Run("explicit empty version is the same as unset", func(t *testing.T) {
		prof := frrFeatureProfile(true, "10.2.x", "10.4.x")
		a := firmwareFindings(withFRRProfile(frrUnset(srv6Intent, ""), prof))
		b := firmwareFindings(withFRRProfile(frrUnset(srv6Intent, `, software_version: ""`), prof))
		if len(a) != 2 || fmt.Sprint(a) != fmt.Sprint(b) {
			t.Fatalf("unset %v\nempty %v", a, b)
		}
	})
}

// TestSetVersionKeepsOldPath: with a version set, Validate still compares
// that one version against feature minimums and the supported list, and
// never takes the across-trains path.
func TestSetVersionKeepsOldPath(t *testing.T) {
	prof := frrFeatureProfile(true, "10.2.x", "10.3.x", "10.4.x")
	run := func(ver string) []validate.Issue {
		return firmwareFindings(withFRRProfile(frrUnset(srv6Intent, `, software_version: "`+ver+`"`), prof))
	}
	t.Run("version below both minimums", func(t *testing.T) {
		got := run("10.2.1")
		if len(got) != 2 {
			t.Fatalf("%+v", got)
		}
		for _, is := range got {
			if is.Severity != validate.SeverityError || !strings.Contains(is.Message, "device runs 10.2.1") ||
				strings.Contains(is.Message, "supported release") {
				t.Errorf("%+v", is)
			}
		}
	})
	t.Run("version between the minimums", func(t *testing.T) {
		got := run("10.3.9")
		if len(got) != 1 || !strings.Contains(got[0].Message, "srv6.ua needs software 10.4 or later; device runs 10.3.9") {
			t.Fatalf("%+v", got)
		}
	})
	t.Run("version at both minimums", func(t *testing.T) {
		if got := run("10.4.0"); len(got) != 0 {
			t.Fatalf("%+v", got)
		}
	})
	t.Run("version outside the supported list is reported at its own path", func(t *testing.T) {
		got := run("10.9.1")
		if len(got) != 1 || got[0].Path != "devices[0].target.software_version" || !strings.Contains(got[0].Message, "not a supported release") {
			t.Fatalf("%+v", got)
		}
	})
	t.Run("unset version never reports target.software_version", func(t *testing.T) {
		for _, is := range firmwareFindings(withFRRProfile(frrUnset(srv6Intent, ""), prof)) {
			if strings.Contains(is.Path, "target.software_version") {
				t.Errorf("%+v", is)
			}
		}
	})
}

// TestFirmwareIntentWithVersionUnset: firmware.target_version keeps its
// support check with no version declared, and the downgrade/already-running
// warning (CV2015) is skipped because there is nothing to compare with.
func TestFirmwareIntentWithVersionUnset(t *testing.T) {
	prof := frrFeatureProfile(true, "10.2.x", "10.4.x")
	fw := func(target, tail string) *validate.Report {
		doc := frrUnset("system: {hostname: f1}", tail) + "    firmware: {target_version: \"" + target + "\", image: x}\n"
		return withFRRProfile(doc, prof)
	}
	t.Run("no CV2015 whatever the target", func(t *testing.T) {
		for _, tv := range []string{"10.2.1", "10.4.0", "9.0.1"} {
			if r := fw(tv, ""); r.HasCode(validate.CodeFirmware) {
				t.Errorf("target %s: CV2015 with no running version: %v", tv, summary(r))
			}
		}
	})
	t.Run("same target with a set version still warns", func(t *testing.T) {
		if r := fw("10.2.1", `, software_version: "10.2.1"`); !r.HasCode(validate.CodeFirmware) {
			t.Errorf("already running must warn: %v", summary(r))
		}
		if r := fw("10.2.1", `, software_version: "10.4.0"`); !r.HasCode(validate.CodeFirmware) {
			t.Errorf("downgrade must warn: %v", summary(r))
		}
		if r := fw("10.4.0", `, software_version: "10.2.1"`); r.HasCode(validate.CodeFirmware) {
			t.Errorf("upgrade must not warn: %v", summary(r))
		}
	})
	t.Run("unsupported target still errors", func(t *testing.T) {
		r := fw("10.9.0", "")
		got := firmwareFindings(r)
		if len(got) != 1 || got[0].Severity != validate.SeverityError || !strings.HasSuffix(got[0].Path, "firmware.target_version") {
			t.Fatalf("%v", summary(r))
		}
	})
	t.Run("supported target, not recommended, no version", func(t *testing.T) {
		if r := fw("10.4.0", ""); r.Errors != 0 {
			t.Fatalf("%v", summary(r))
		}
	})
}
