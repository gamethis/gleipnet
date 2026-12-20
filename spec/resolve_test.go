package spec

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func mustParse(t *testing.T, doc string) *ConfigSet {
	t.Helper()
	cs, errs := Parse([]byte(doc))
	if len(errs) > 0 {
		t.Fatalf("parse: %v", errs)
	}
	return cs
}

func TestResolveMergeOrderAndOverride(t *testing.T) {
	cs, errs := Parse(readFixture(t, "mock-estate.yaml"))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	rd, rerrs := Resolve(cs)
	if len(rerrs) > 0 || len(rd) != 5 {
		t.Fatalf("resolve: %v (%d devices)", rerrs, len(rd))
	}
	byName := map[string]ResolvedDevice{}
	for _, d := range rd {
		byName[d.Target.Device] = d
	}
	if loc := byName["c9300-dc1-acc01"].Intent.Services.SNMP.Location; loc != "DC1, Row 4" {
		t.Errorf("site group location = %q", loc)
	}
	if c := byName["c9300-dc1-acc01"].Intent.Services.SNMP.Contact; c != "netops@example.com" {
		t.Errorf("baseline contact lost: %q", c)
	}
	asr := byName["asr9k-eqx-dc2-core01"].Intent.Services.SNMP
	if asr.Location != "Equinix DC2 Cage 118" || asr.V3Users.Len() != 1 {
		t.Errorf("device override or group merge wrong: %+v", asr)
	}
	n9k := byName["n9k-eqx-ch2-leaf01"].Intent.Services
	if n9k.NTP.SourceInterface != "loopback0" || n9k.NTP.Servers.Len() != 2 {
		t.Errorf("device scalar should override, group list should stay: %+v", n9k.NTP)
	}
	if byName["c9300-dc1-acc01"].Index != 0 || byName["c2960x-st0417-01"].Index != 4 {
		t.Error("index not kept")
	}
}

func TestResolveListsReplace(t *testing.T) {
	cs := mustParse(t, header+`groups:
  g: {services: {ntp: {servers: [{address: 10.0.0.1}, {address: 10.0.0.2}]}}}
devices:
  - target: {device: r1, region: r, platform: iosxe, model: M, software_version: "1", mgmt_address: 10.0.0.9}
    use: [g]
    intent: {services: {ntp: {servers: [{address: 10.0.0.3}]}}}
`)
	rd, _ := Resolve(cs)
	s := rd[0].Intent.Services.NTP.Servers
	if s.Len() != 1 || s.Items[0].Address != "10.0.0.3" {
		t.Fatalf("list should be replaced, got %+v", s)
	}
}

func TestResolveUndefinedGroup(t *testing.T) {
	cs := mustParse(t, header+`devices:
  - target: {device: r1, region: r, platform: iosxe, model: M, software_version: "1", mgmt_address: 10.0.0.9}
    use: [nope]
  - target: {device: r2, region: r, platform: iosxe, model: M, software_version: "1", mgmt_address: 10.0.0.8}
`)
	rd, errs := Resolve(cs)
	if len(rd) != 1 || rd[0].Target.Device != "r2" {
		t.Fatalf("bad device kept: %+v", rd)
	}
	var ug *UndefinedGroupError
	if len(errs) != 1 || !errors.As(errs[0], &ug) || ug.Group != "nope" || !strings.Contains(ug.Error(), "undefined group") {
		t.Fatalf("errs = %v", errs)
	}
}

func TestHashStable(t *testing.T) {
	a := mustParse(t, header+`devices:
  - target: {device: r1, region: r, platform: iosxe, model: M, software_version: "1", mgmt_address: 10.0.0.9}
    intent: {system: {hostname: r1, domain_name: x}}
`)
	b := mustParse(t, `{"kind":"ConfigSet","apiVersion":"ciscoctl/v1","devices":[{"intent":{"system":{"domain_name":"x","hostname":"r1"}},
"target":{"mgmt_address":"10.0.0.9","software_version":"1","model":"M","platform":"iosxe","region":"r","device":"r1"}}]}`)
	ra, _ := Resolve(a)
	rb, _ := Resolve(b)
	if Hash(ra[0]) != Hash(rb[0]) || len(Hash(ra[0])) != 64 {
		t.Fatal("hash depends on key order or format")
	}
	ra[0].Facts = &Facts{Serial: "X"}
	if Hash(ra[0]) != Hash(rb[0]) {
		t.Fatal("facts must not change the hash")
	}
	ra[0].Intent.System.Hostname = "r2"
	if Hash(ra[0]) == Hash(rb[0]) {
		t.Fatal("intent change must change the hash")
	}
}

func TestCanonicalJSONError(t *testing.T) {
	if _, err := CanonicalJSON(make(chan int)); err == nil {
		t.Fatal("expected error")
	}
	b, err := CanonicalJSON(map[string]int{"b": 1, "a": 2})
	if err != nil || string(b) != `{"a":2,"b":1}` {
		t.Fatalf("%s %v", b, err)
	}
}

func TestJSONSchema(t *testing.T) {
	var s map[string]any
	if err := json.Unmarshal(JSONSchema(), &s); err != nil {
		t.Fatal(err)
	}
	defs := s["$defs"].(map[string]any)
	for _, name := range []string{"Device", "Target", "Intent", "Interface", "BGP", "VPN", "Native"} {
		if _, ok := defs[name]; !ok {
			t.Errorf("$defs missing %s", name)
		}
	}
	target := defs["Target"].(map[string]any)
	if target["additionalProperties"] != false {
		t.Error("objects must be closed")
	}
	plat := target["properties"].(map[string]any)["platform"].(map[string]any)
	if len(plat["enum"].([]any)) != 4 {
		t.Errorf("platform enum = %v", plat["enum"])
	}
	intent := defs["Intent"].(map[string]any)["properties"].(map[string]any)
	if _, ok := intent["interfaces"].(map[string]any)["oneOf"]; !ok {
		t.Error("managed list should be oneOf list|object")
	}
	ssh := defs["SSH"].(map[string]any)["properties"].(map[string]any)["version"].(map[string]any)
	if ssh["enum"].([]any)[0] != float64(2) {
		t.Errorf("numeric enum = %v", ssh["enum"])
	}
	user := defs["User"].(map[string]any)["properties"].(map[string]any)["secret"].(map[string]any)
	if user["x-ciscoctl-secret"] != true {
		t.Error("secret marker missing")
	}
	if !strings.Contains(string(JSONSchema()), `"x-ciscoctl-format": "ip"`) {
		t.Error("format marker missing")
	}
}

func TestFieldsOfSkipsUntagged(t *testing.T) {
	type x struct {
		A string `json:"a"`
		B string
		c string
		D string `json:"-"`
	}
	f := FieldsOf(typeOf[*x]())
	if len(f) != 1 || f[0].Name != "a" {
		t.Fatalf("%+v", f)
	}
	_ = x{c: ""}
}
