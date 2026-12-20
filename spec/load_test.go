package spec

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
)

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "testdata", "configs", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestParseFixtures(t *testing.T) {
	for _, name := range []string{"mock-estate.yaml", "device-all-options.yaml"} {
		t.Run(name, func(t *testing.T) {
			cs, errs := Parse(readFixture(t, name))
			if len(errs) > 0 {
				t.Fatalf("unexpected schema errors: %v", errs)
			}
			if cs.APIVersion != APIVersion || cs.Kind != KindConfigSet || len(cs.Devices) == 0 {
				t.Fatalf("bad header or no devices: %+v", cs)
			}
		})
	}
}

func TestParseMockEstateShape(t *testing.T) {
	cs, errs := Parse(readFixture(t, "mock-estate.yaml"))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if got := len(cs.Devices); got != 5 {
		t.Fatalf("devices = %d, want 5", got)
	}
	d := cs.Devices[0]
	if d.Intent.Layer2.VLANs.Mode() != ManagedFull || d.Intent.Layer2.VLANs.Len() != 3 {
		t.Errorf("vlans = %+v", d.Intent.Layer2.VLANs)
	}
	if d.Intent.Interfaces.Mode() != ManagedMerge {
		t.Errorf("interfaces mode = %s", d.Intent.Interfaces.Mode())
	}
	if cs.Metadata.Labels["change_ref"] != "upstream-1234" {
		t.Errorf("labels = %v", cs.Metadata.Labels)
	}
}

func TestParseJSONEqualsYAML(t *testing.T) {
	y := readFixture(t, "mock-estate.yaml")
	cs, errs := Parse(y)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	js, err := json.Marshal(cs)
	if err != nil {
		t.Fatal(err)
	}
	cs2, errs := Parse(js)
	if len(errs) > 0 {
		t.Fatalf("JSON re-parse: %v", errs)
	}
	a, _ := CanonicalJSON(cs)
	b, _ := CanonicalJSON(cs2)
	if !bytes.Equal(a, b) {
		t.Fatal("YAML and JSON forms decode differently")
	}
}

func codes(errs []FieldError) string {
	var c []string
	for _, e := range errs {
		c = append(c, e.Code+"@"+e.Path)
	}
	return strings.Join(c, ",")
}

const header = "apiVersion: gleipnet/v1\nkind: ConfigSet\n"

const minimalDevice = `devices:
  - target: {device: r1, region: r, platform: iosxe, model: M, software_version: "17.1.1", mgmt_address: 10.0.0.1}
`

func TestParseErrors(t *testing.T) {
	cases := []struct {
		name, doc, want string
	}{
		{"syntax", "a: [", "CV1001@$"},
		{"empty", "", "CV1001@$"},
		{"root not mapping", "- 1\n", "CV1003@$"},
		{"unknown top field", header + minimalDevice + "extra: 1\n", "CV1002@extra"},
		{"unknown nested field with hint", header + `devices:
  - target: {device: r1, region: r, platform: iosxe, model: M, software_version: "1", mgmt_address: 10.0.0.1, mgmt_adress: x}
`, "CV1002@devices[0].target.mgmt_adress"},
		{"wrong type list", header + "devices: 5\n", "CV1003@devices"},
		{"wrong type mapping", header + "devices:\n  - target: 5\n", "CV1003@devices[0].target"},
		{"string given number", header + `devices:
  - target: {device: r1, region: r, platform: iosxe, model: M, software_version: 17.1, mgmt_address: 10.0.0.1}
`, "CV1003@devices[0].target.software_version"},
		{"int given string", header + minimalDevice + "    intent: {layer2: {vlans: [{id: ten}]}}\n", "CV1003@devices[0].intent.layer2.vlans[0].id"},
		{"bool given string", header + minimalDevice + "    intent: {interfaces: [{name: Gi1, enabled: yes-please}]}\n", "CV1003@devices[0].intent.interfaces[0].enabled"},
		{"float given string", header + minimalDevice + "    intent: {interfaces: [{name: Gi1, storm_control: {broadcast_pct: lots}}]}\n", "CV1003@devices[0].intent.interfaces[0].storm_control.broadcast_pct"},
		{"scalar given list", header + minimalDevice + "    intent: {system: {hostname: [a]}}\n", "CV1003@devices[0].intent.system.hostname"},
		{"enum", header + `devices:
  - target: {device: r1, region: r, platform: junos, model: M, software_version: "1", mgmt_address: 10.0.0.1}
`, "CV1004@devices[0].target.platform"},
		{"enum in list", header + `devices:
  - target: {device: r1, region: r, platform: iosxe, model: M, software_version: "1", mgmt_address: 10.0.0.1, transport_preference: [telnet]}
`, "CV1004@devices[0].target.transport_preference[0]"},
		{"required", header + "devices:\n  - target: {device: r1}\n", "CV1005@devices[0].target.region"},
		{"required empty string", header + `devices:
  - target: {device: "", region: r, platform: iosxe, model: M, software_version: "1", mgmt_address: 10.0.0.1}
`, "CV1005@devices[0].target.device"},
		{"bad apiVersion", "apiVersion: gleipnet/v9\nkind: ConfigSet\n" + minimalDevice, "CV1006@apiVersion"},
		{"duplicate key", header + minimalDevice + "kind: ConfigSet\n", "CV1007@kind"},
		{"duplicate map key", header + minimalDevice + "groups:\n  a: {}\n  a: {}\n", "CV1007@groups.a"},
		{"map wrong type", header + minimalDevice + "groups: 3\n", "CV1003@groups"},
		{"managed bad mode", header + minimalDevice + "    intent: {interfaces: {managed: some, items: []}}\n", "CV1004@devices[0].intent.interfaces.managed"},
		{"managed unknown key", header + minimalDevice + "    intent: {interfaces: {managed: full, itms: []}}\n", "CV1002@devices[0].intent.interfaces.itms"},
		{"managed scalar", header + minimalDevice + "    intent: {interfaces: 4}\n", "CV1003@devices[0].intent.interfaces"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cs, errs := Parse([]byte(tc.doc))
			if cs != nil {
				t.Fatal("expected nil ConfigSet on error")
			}
			if got := codes(errs); !strings.Contains(got, tc.want) {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
		})
	}
}

func TestParseHintAndLine(t *testing.T) {
	_, errs := Parse([]byte(header + `devices:
  - target: {device: r1, region: r, platform: iosxe, model: M, software_version: "1", mgmt_addres: 10.0.0.1}
`))
	var found bool
	for _, e := range errs {
		if e.Code == CodeUnknownField {
			found = true
			if !strings.Contains(e.Message, `did you mean "mgmt_address"`) || e.Line != 4 {
				t.Fatalf("hint/line wrong: %+v", e)
			}
			if !strings.Contains(e.Error(), "line 4") {
				t.Fatalf("Error() = %s", e.Error())
			}
		}
	}
	if !found {
		t.Fatal("no unknown-field error")
	}
}

func TestParseAnchorsAndNulls(t *testing.T) {
	doc := header + `defaults: &d {region: r, platform: iosxe, model: M, software_version: "1"}
devices:
  - target: {device: r1, region: r, platform: iosxe, model: M, software_version: "1", mgmt_address: 10.0.0.1}
    intent: {system: null, native: {yang: [{path: /a, op: merge, value: {any: [1, 2]}}]}}
`
	_, errs := Parse([]byte(doc))
	if got := codes(errs); got != "CV1002@defaults" {
		t.Fatalf("got %s", got)
	}
	doc = header + `x: &n {device: r1, region: r, platform: iosxe, model: M, software_version: "1", mgmt_address: 10.0.0.1}
`
	_, errs = Parse([]byte(doc))
	if !strings.Contains(codes(errs), "CV1002@x") {
		t.Fatal(codes(errs))
	}
	doc = header + "devices:\n  - target: &t {device: r1, region: r, platform: iosxe, model: M, software_version: \"1\", mgmt_address: 10.0.0.1}\n  - target: *t\n"
	cs, errs := Parse([]byte(doc))
	if len(errs) > 0 || len(cs.Devices) != 2 {
		t.Fatalf("alias: %v", errs)
	}
}

func TestParseTooLarge(t *testing.T) {
	_, errs := Parse(make([]byte, MaxDocumentBytes+1))
	if codes(errs) != "CV1001@" {
		// path is empty for document-level errors created without a node
		if len(errs) != 1 || errs[0].Code != CodeSyntax {
			t.Fatal(codes(errs))
		}
	}
}

func TestLoad(t *testing.T) {
	cs, err := Load(bytes.NewReader(readFixture(t, "mock-estate.yaml")))
	if err != nil || len(cs.Devices) != 5 {
		t.Fatalf("Load: %v", err)
	}
	_, err = Load(strings.NewReader("kind: Nope\n"))
	var le *LoadError
	if !errors.As(err, &le) || len(le.Errors) == 0 || !strings.Contains(le.Error(), "CV1005") {
		t.Fatalf("want LoadError, got %v", err)
	}
	_, err = Load(iotest.ErrReader(errors.New("boom")))
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("read error not returned: %v", err)
	}
}

func TestFieldErrorStringWithoutLine(t *testing.T) {
	e := FieldError{Code: "CV1001", Path: "$", Message: "m"}
	if e.Error() != "CV1001 $: m" {
		t.Fatal(e.Error())
	}
}

func TestSortFieldErrors(t *testing.T) {
	errs := []FieldError{{Line: 3, Path: "b"}, {Line: 1, Path: "z"}, {Line: 3, Path: "a"}}
	SortFieldErrors(errs)
	if errs[0].Line != 1 || errs[1].Path != "a" || errs[2].Path != "b" {
		t.Fatal(errs)
	}
}

func TestManagedJSON(t *testing.T) {
	var m Managed[VLAN]
	if err := json.Unmarshal([]byte(`[{"id":1}]`), &m); err != nil || m.Len() != 1 || m.Mode() != ManagedMerge {
		t.Fatalf("list form: %v %+v", err, m)
	}
	if err := json.Unmarshal([]byte(`{"managed":"full","items":[{"id":2}]}`), &m); err != nil || m.Mode() != ManagedFull {
		t.Fatalf("object form: %v %+v", err, m)
	}
	if err := json.Unmarshal([]byte(`{"managed":"full","bogus":1}`), &m); err == nil {
		t.Fatal("unknown key accepted")
	}
	m.managedMarker()
}

func TestNormalizeMapAnyAny(t *testing.T) {
	got := normalize(map[any]any{1: []any{map[any]any{"a": 2}}})
	b, err := json.Marshal(got)
	if err != nil || string(b) != `{"1":[{"a":2}]}` {
		t.Fatalf("%s %v", b, err)
	}
}

func TestDistance(t *testing.T) {
	if distance("kitten", "sitting") != 3 || distance("", "ab") != 2 {
		t.Fatal("levenshtein")
	}
	if suggest("zzzzzz", FieldsOf(typeOf[Target]())) != "" {
		t.Fatal("no suggestion expected")
	}
}
