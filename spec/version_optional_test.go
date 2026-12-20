package spec

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestSoftwareVersionIsOptional (ADR-0053): dropping the field is valid, and
// only that field lost "required": every other target field still is.
func TestSoftwareVersionIsOptional(t *testing.T) {
	t.Run("absent loads clean", func(t *testing.T) {
		cs := mustParse(t, header+"devices:\n  - target: {device: r1, region: r, platform: iosxe, model: M, mgmt_address: 10.0.0.1}\n")
		if v := cs.Devices[0].Target.SoftwareVersion; v != "" {
			t.Fatalf("version = %q", v)
		}
	})
	t.Run("explicit empty and null load clean", func(t *testing.T) {
		for _, v := range []string{`""`, "null"} {
			doc := header + "devices:\n  - target: {device: r1, region: r, platform: iosxe, model: M, mgmt_address: 10.0.0.1, software_version: " + v + "}\n"
			if _, errs := Parse([]byte(doc)); len(errs) > 0 {
				t.Errorf("software_version: %s: %v", v, errs)
			}
		}
	})
	t.Run("a wrong type is still rejected", func(t *testing.T) {
		doc := header + "devices:\n  - target: {device: r1, region: r, platform: iosxe, model: M, mgmt_address: 10.0.0.1, software_version: [1]}\n"
		if got := parseCodes([]byte(doc)); got != "CV1003@devices[0].target.software_version" {
			t.Fatalf("got %s", got)
		}
	})
	t.Run("the other required target fields still are", func(t *testing.T) {
		got := parseCodes([]byte(header + "devices:\n  - target: {device: r1}\n"))
		for _, want := range []string{"region", "platform", "model", "mgmt_address"} {
			if !strings.Contains(got, "CV1005@devices[0].target."+want) {
				t.Errorf("%s no longer required: %s", want, got)
			}
		}
		if strings.Contains(got, "software_version") {
			t.Errorf("software_version still required: %s", got)
		}
	})
	t.Run("schema does not list it as required", func(t *testing.T) {
		var doc struct {
			Defs map[string]struct {
				Required   []string                  `json:"required"`
				Properties map[string]map[string]any `json:"properties"`
			} `json:"$defs"`
		}
		if err := json.Unmarshal(JSONSchema(), &doc); err != nil {
			t.Fatal(err)
		}
		tg := doc.Defs["Target"]
		if _, ok := tg.Properties["software_version"]; !ok {
			t.Fatal("software_version missing from the schema")
		}
		for _, r := range tg.Required {
			if r == "software_version" {
				t.Fatal("software_version is required in the schema")
			}
		}
		if len(tg.Required) != 5 {
			t.Errorf("required = %v, want device, region, platform, model and mgmt_address", tg.Required)
		}
	})
}

// TestResolveLeavesVersionAlone: a device's version comes only from its own
// target. Groups merge intent, so a group cannot supply or hide it.
func TestResolveLeavesVersionAlone(t *testing.T) {
	cs := mustParse(t, header+`groups:
  g: {system: {hostname: from-group}}
devices:
  - target: {device: r1, region: r, platform: iosxe, model: M, mgmt_address: 10.0.0.1}
    use: [g]
  - target: {device: r2, region: r, platform: iosxe, model: M, software_version: "17.12.4", mgmt_address: 10.0.0.2}
    use: [g]
`)
	rd, errs := Resolve(cs)
	if len(errs) > 0 || len(rd) != 2 {
		t.Fatalf("%v %d", errs, len(rd))
	}
	if rd[0].Target.SoftwareVersion != "" || rd[1].Target.SoftwareVersion != "17.12.4" {
		t.Errorf("versions %q %q", rd[0].Target.SoftwareVersion, rd[1].Target.SoftwareVersion)
	}
	if Hash(rd[0]) == Hash(rd[1]) {
		t.Error("a declared version must change the device hash")
	}
	b, _ := CanonicalJSON(rd[0].Target)
	if strings.Contains(string(b), "software_version") {
		t.Errorf("unset version is serialised: %s", b)
	}
	b, _ = CanonicalJSON(rd[1].Target)
	if !strings.Contains(string(b), `"software_version":"17.12.4"`) {
		t.Errorf("declared version lost: %s", b)
	}
}

func TestGroupCannotCarryTarget(t *testing.T) {
	doc := header + `groups:
  g: {target: {software_version: "17.12.4"}}
devices:
  - target: {device: r1, region: r, platform: iosxe, model: M, mgmt_address: 10.0.0.1}
    use: [g]
`
	if got := parseCodes([]byte(doc)); !strings.Contains(got, "CV1002@groups.g.target") {
		t.Fatalf("a group must not carry a target: %s", got)
	}
}

func parseCodes(b []byte) string {
	_, errs := Parse(b)
	return codes(errs)
}
