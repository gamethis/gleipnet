package output

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/gamethis/gleipnet/internal/testutil"
	"github.com/gamethis/gleipnet/validate"
)

func reports(t *testing.T) map[string]*validate.Report {
	return map[string]*validate.Report{
		"mock-estate": validate.ValidateBytes(context.Background(), testutil.Fixture(t, "configs", "mock-estate.yaml"), validate.WithRegion("us-west1")),
		"syntax":      validate.ValidateBytes(context.Background(), []byte("apiVersion: gleipnet/v1\nkind: [\n")),
		"invalid":     validate.ValidateBytes(context.Background(), testutil.Fixture(t, "configs", "invalid", "nxapi-on-iosxe.yaml")),
	}
}

func TestGolden(t *testing.T) {
	for name, rep := range reports(t) {
		for _, f := range Formats {
			t.Run(name+"."+f, func(t *testing.T) {
				var buf bytes.Buffer
				if err := Render(&buf, rep, f); err != nil {
					t.Fatal(err)
				}
				testutil.Golden(t, "output/"+name+"."+f, buf.Bytes())
			})
		}
	}
}

func TestSARIFShape(t *testing.T) {
	var buf bytes.Buffer
	if err := Render(&buf, reports(t)["syntax"], "sarif"); err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Version string `json:"version"`
		Runs    []struct {
			Results []struct {
				RuleID    string `json:"ruleId"`
				RuleIndex *int   `json:"ruleIndex"`
				Locations []struct {
					Physical *struct {
						Region struct{ StartLine int } `json:"region"`
					} `json:"physicalLocation"`
				} `json:"locations"`
			} `json:"results"`
		} `json:"runs"`
	}
	if err := json.Unmarshal(buf.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	r := doc.Runs[0].Results[0]
	if doc.Version != "2.1.0" || r.RuleID != "CV1001" || r.RuleIndex == nil || r.Locations[0].Physical == nil {
		t.Fatalf("%s", buf.Bytes())
	}
}

func TestSARIFUnknownRule(t *testing.T) {
	rep := &validate.Report{Issues: []validate.Issue{{Code: "XX1", Severity: validate.SeverityWarning, Message: "m"}}}
	m := sarif(rep)
	res := m["runs"].([]any)[0].(map[string]any)["results"].([]any)[0].(map[string]any)
	if _, ok := res["ruleIndex"]; ok || res["level"] != "warning" {
		t.Fatalf("%v", res)
	}
}

func TestRenderErrors(t *testing.T) {
	rep := reports(t)["invalid"]
	if err := Render(&bytes.Buffer{}, rep, "xml"); err == nil || !strings.Contains(err.Error(), "table, json, yaml, sarif") {
		t.Fatalf("unknown format: %v", err)
	}
	for _, f := range Formats {
		for _, n := range []int{0, 100, 400} {
			if err := Render(&testutil.FailWriter{N: n}, rep, f); err == nil {
				t.Errorf("%s with writer failing at %d: no error", f, n)
			}
		}
	}
}

func TestTableOtherRegionAndNoProfile(t *testing.T) {
	rep := &validate.Report{Valid: true, Devices: []validate.DeviceResult{{Device: "a"}, {Device: "b", ModelProfile: "p", ProfileVerified: true, InScope: true}}}
	var buf bytes.Buffer
	if err := Render(&buf, rep, "table"); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "a (other region)") || !strings.Contains(out, " -  ") || strings.Contains(out, "p (unverified)") || !strings.Contains(out, "VALID:") {
		t.Fatal(out)
	}
}

// TestVersionUnsetRendering: a device with no declared version renders in
// every format, and the data formats leave the key out.
func TestVersionUnsetRendering(t *testing.T) {
	doc := "apiVersion: gleipnet/v1\nkind: ConfigSet\ndevices:\n" +
		"  - target: {device: r1, region: r, platform: iosxe, model: C9300-48P, mgmt_address: 10.0.0.1}\n"
	rep := validate.ValidateBytes(context.Background(), []byte(doc))
	for _, f := range Formats {
		var buf bytes.Buffer
		if err := Render(&buf, rep, f); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		out := buf.String()
		if !strings.Contains(out, "r1") && f != "sarif" {
			t.Errorf("%s: device missing: %s", f, out)
		}
		if strings.Contains(out, "software_version") {
			t.Errorf("%s: unset version is written out: %s", f, out)
		}
	}
}
