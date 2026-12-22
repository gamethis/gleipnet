package validate

import (
	"fmt"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gamethis/gleipnet/spec"
)

func parseResolve(t *testing.T, doc string) (spec.ResolvedDevice, *spec.ConfigSet) {
	t.Helper()
	cs, errs := spec.Parse([]byte(doc))
	if len(errs) > 0 {
		t.Fatalf("parse: %v", errs)
	}
	rd, rerrs := spec.Resolve(cs)
	if len(rerrs) > 0 {
		t.Fatal(rerrs)
	}
	return rd[0], cs
}

// pair builds a two-device document.
func pair(a, b string) string {
	return "apiVersion: gleipnet/v1\nkind: ConfigSet\ndevices:\n" + a + b
}

func node(name, mgmt, region, intent string) string {
	s := "  - target: {device: " + name + ", region: " + region + `, platform: iosxe, model: C8300-1N1S-6T, software_version: "17.12.4", mgmt_address: ` + mgmt + "}\n"
	if intent != "" {
		s += "    intent:\n" + indent(intent, 6)
	}
	return s
}

func TestCrossDeviceRules(t *testing.T) {
	r1 := func(intent string) string { return node("r1", "10.0.0.1", "r", intent) }
	r2 := func(intent string) string { return node("r2", "10.0.0.2", "r", intent) }
	runCases(t, []ruleCase{
		{"dup device", pair(r1(""), node("r1", "10.0.0.2", "r", "")), CodeDupDevice, ""},
		{"dup mgmt", pair(r1(""), node("r2", "10.0.0.1", "r", "")), CodeDupMgmt, ""},
		{"dup hostname", pair(r1("system: {hostname: x}"), r2("system: {hostname: x}")), CodeDupHostname, ""},
		{"dup router id", pair(r1("routing: {bgp: {asn: 1, router_id: 1.1.1.1}}"), r2("routing: {bgp: {asn: 1, router_id: 1.1.1.1}}")), CodeDupRouterID, ""},
		{"dup address", pair(r1("interfaces: [{name: Loopback0, ipv4: {address: 9.9.9.9/32}}]"), r2("interfaces: [{name: Loopback0, ipv4: {address: 9.9.9.9/32}}]")), CodeDupAddress, ""},
		{"link mismatch", pair(r1("interfaces: [{name: GigabitEthernet0/0/0, ipv4: {address: 10.9.0.1/30}}]"), r2("interfaces: [{name: GigabitEthernet0/0/0, ipv4: {address: 10.9.0.2/31}}]")), CodeLinkMismatch, ""},
		{"link ok", pair(r1("interfaces: [{name: GigabitEthernet0/0/0, ipv4: {address: 10.9.0.1/30}}]"), r2("interfaces: [{name: GigabitEthernet0/0/0, ipv4: {address: 10.9.0.2/30}}]")), "", CodeLinkMismatch},
		{"lan not link", pair(r1("interfaces: [{name: GigabitEthernet0/0/0, ipv4: {address: 10.9.0.1/24}}]"), r2("interfaces: [{name: GigabitEthernet0/0/0, ipv4: {address: 10.9.0.2/25}}]")), "", CodeLinkMismatch},
		{"ibgp not reciprocal", pair(
			r1("interfaces: [{name: Loopback0, ipv4: {address: 9.9.9.1/32}}]\nrouting: {bgp: {asn: 1, neighbors: [{address: 9.9.9.2, remote_as: 1}]}}"),
			r2("interfaces: [{name: Loopback0, ipv4: {address: 9.9.9.2/32}}]\nrouting: {bgp: {asn: 1}}")), CodeBGPNotReciprocal, ""},
		{"ibgp reciprocal", pair(
			r1("interfaces: [{name: Loopback0, ipv4: {address: 9.9.9.1/32}}]\nrouting: {bgp: {asn: 1, peer_groups: [{name: I, remote_as: 1}], neighbors: [{address: 9.9.9.2, peer_group: I}]}}"),
			r2("interfaces: [{name: Loopback0, ipv4: {address: 9.9.9.2/32}}]\nrouting: {bgp: {asn: 1, neighbors: [{address: 9.9.9.1, remote_as: 1}, {address: 7.7.7.7, remote_as: 3}]}}")), "", CodeBGPNotReciprocal},
		{"peer without bgp", pair(
			r1("routing: {bgp: {asn: 1, neighbors: [{address: 9.9.9.2, remote_as: 1}]}}"),
			r2("interfaces: [{name: Loopback0, ipv4: {address: 9.9.9.2/32}}]")), CodeBGPNotReciprocal, ""},
		{"ebgp wrong as", pair(
			r1("routing: {bgp: {asn: 1, neighbors: [{address: 9.9.9.2, remote_as: 3}]}}"),
			r2("interfaces: [{name: Loopback0, ipv4: {address: 9.9.9.2/32}}]\nrouting: {bgp: {asn: 2}}")), CodeBGPRemoteAS, ""},
		{"tunnel no return", pair(
			r1("interfaces: [{name: Loopback0, ipv4: {address: 9.9.9.1/32}}, {name: Tunnel1, tunnel: {type: gre, source: Loopback0, destination: 9.9.9.2}}]"),
			r2("interfaces: [{name: Loopback0, ipv4: {address: 9.9.9.2/32}}, {name: Tunnel1, tunnel: {type: gre, source: Loopback0, destination: 8.8.8.8}}]")), CodeTunnelPeer, ""},
		{"tunnel return", pair(
			r1("interfaces: [{name: Loopback0, ipv4: {address: 9.9.9.1/32}}, {name: Tunnel1, tunnel: {type: gre, source: Loopback0, destination: 9.9.9.2}}]"),
			r2("interfaces: [{name: Loopback0, ipv4: {address: 9.9.9.2/32}}, {name: Tunnel2, tunnel: {type: dmvpn, source: Loopback0, nhrp: {network_id: 1, role: hub}}}, {name: Tunnel1, tunnel: {type: gre, source: Loopback0, destination: 9.9.9.1}}]")), "", CodeTunnelPeer},
	})
	// Other-region devices are not reported by this region's validator.
	doc := pair(node("r1", "10.0.0.1", "east", ""), node("r1", "10.0.0.2", "west", ""))
	if r := ValidateBytes(ctx, []byte(doc), WithRegion("east")); r.HasCode(CodeDupDevice) {
		t.Fatal("duplicate is on the west device; east validator must not report it")
	}
	if r := ValidateBytes(ctx, []byte(doc), WithRegion("west")); !r.HasCode(CodeDupDevice) {
		t.Fatal("west validator must report its duplicate")
	}
}

func TestUndefinedGroupIssue(t *testing.T) {
	doc := onXE("") + "    use: [missing]\n"
	r := ValidateBytes(ctx, []byte(doc))
	if !r.HasCode(CodeUndefinedGroup) || r.Valid {
		t.Fatal(summary(r))
	}
}

const verifiedProfile = `apiVersion: gleipnet/v1
kind: ModelProfile
name: test-switch
models: [TEST-SW]
platform: iosxe
verified: true
source: {url: "https://example.invalid", checked: "2026-12-19"}
ports:
  - {pattern: "GigabitEthernet1/0/{1-4}", poe: true}
  - {pattern: "GigabitEthernet1/0/{5-6}"}
poe_budget_watts: 40
stack: {max_members: 2}
licenses:
  basic: {disallow: [routing.bgp, vpn]}
software:
  supported: ["17.9.x", "17.12.x"]
  recommended: "17.12.x"
  feature_min_version: {management.gnmi: "17.12.1"}
features:
  unsupported: [security.zone_firewall]
scale: {vlans: 5, acl_entries: 0}
`

func sw(intent string, extra ...string) string {
	return dev("iosxe", "TEST-SW", "17.12.4", intent, extra...)
}

func withProfile(t *testing.T, doc string) *Report {
	t.Helper()
	return ValidateBytes(ctx, []byte(doc), WithModelCatalog(fstest.MapFS{"t.yaml": {Data: []byte(verifiedProfile)}}))
}

func TestModelRules(t *testing.T) {
	cases := []struct {
		name, doc, code string
		sev             Severity
	}{
		{"unsupported feature", sw("security: {zone_firewall: {}}"), CodeModelFeature, SeverityError},
		{"license", sw("routing: {bgp: {asn: 1}}", ", license: basic"), CodeModelLicense, SeverityError},
		{"license prefix", sw("vpn: {ipsec: {}}", ", license: basic"), CodeModelLicense, SeverityError},
		{"unsupported running version", dev("iosxe", "TEST-SW", "16.9.1", ""), CodeModelFirmware, SeverityError},
		{"unsupported target version", sw("") + "    firmware: {target_version: \"18.1.1\", image: x}\n", CodeModelFirmware, SeverityError},
		{"not recommended", dev("iosxe", "TEST-SW", "17.9.1", "") + "    firmware: {target_version: \"17.9.5\", image: x}\n", CodeModelFirmware, SeverityWarning},
		{"feature min version", dev("iosxe", "TEST-SW", "17.9.1", "management: {gnmi: {enabled: true}}"), CodeModelFirmware, SeverityError},
		{"no such port", sw("interfaces: [{name: GigabitEthernet1/0/9}]"), CodeModelPort, SeverityError},
		{"port not poe", sw("interfaces: [{name: GigabitEthernet1/0/5, poe: {enabled: true}}]"), CodeModelPoE, SeverityError},
		{"poe budget", sw("interfaces: [{name: GigabitEthernet1/0/1, poe: {enabled: true, max_watts: 30}}, {name: GigabitEthernet1/0/2, poe: {enabled: true, max_watts: 30}}]"), CodeModelPoE, SeverityError},
		{"scale over", sw("layer2: {vlans: [{id: 1}, {id: 2}, {id: 3}, {id: 4}, {id: 5}, {id: 6}]}"), CodeModelScale, SeverityError},
		{"scale near", sw("layer2: {vlans: [{id: 1}, {id: 2}, {id: 3}, {id: 4}]}"), CodeModelScale, SeverityWarning},
		{"stack over", sw("stacking: {members: [{number: 1}, {number: 2}, {number: 3}]}"), CodeModelScale, SeverityError},
		{"svl", sw("stacking: {stackwise_virtual: {domain: 1}}"), CodeModelFeature, SeverityError},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := withProfile(t, tc.doc)
			for _, is := range r.Issues {
				if is.Code == tc.code && is.Severity == tc.sev {
					return
				}
			}
			t.Fatalf("want %s %s, got %v", tc.sev, tc.code, summary(r))
		})
	}
	// Positive: everything within limits.
	r := withProfile(t, sw(`interfaces:
  - {name: GigabitEthernet1/0/1, poe: {enabled: true, max_watts: 30}}
  - {name: GigabitEthernet1/0/2.10, encapsulation_dot1q: 10, ipv4: {address: 10.1.1.1/24}}
  - {name: Vlan10}
stacking: {members: [{number: 1}]}
management: {gnmi: {enabled: true}}`))
	if r.Errors != 0 || r.Warnings != 0 {
		t.Fatalf("within limits but got %v", summary(r))
	}
}

func TestCatalogLoading(t *testing.T) {
	cat, err := LoadCatalog(nil)
	if err != nil || len(cat.Profiles()) != 6 {
		t.Fatalf("embedded catalog: %v", err)
	}
	if cat.Lookup("iosxe", "c9300-48p") == nil {
		t.Error("lookup must be case-insensitive")
	}
	if cat.Lookup("nxos", "C9300-48P") != nil {
		t.Error("platform must match")
	}
	for _, p := range cat.Profiles() {
		// ADR-0007: verified only with a cited source and a check date.
		if p.Verified && (p.Source.URL == "" || p.Source.Checked == "") {
			t.Errorf("%s claims verified but has no cited source", p.Name)
		}
	}
	bad := map[string]string{
		"syntax":     "kind: [",
		"unknown":    "kind: ModelProfile\nbogus: 1\n",
		"incomplete": "kind: ModelProfile\nname: x\n",
		"reversed":   "kind: ModelProfile\nname: x\nmodels: [A]\nplatform: ios\nports: [{pattern: \"Gi{5-1}\"}]\n",
		"braces":     "kind: ModelProfile\nname: x\nmodels: [A]\nplatform: ios\nports: [{pattern: \"Gi{a}\"}]\n",
	}
	for name, body := range bad {
		if _, err := LoadCatalog(fstest.MapFS{"x.yaml": {Data: []byte(body)}}); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
	dup := fstest.MapFS{
		"a.yaml":  {Data: []byte("kind: ModelProfile\nname: a\nmodels: [M]\nplatform: ios\n")},
		"b.yaml":  {Data: []byte("kind: ModelProfile\nname: b\nmodels: [m]\nplatform: ios\n")},
		"sub":     {Mode: fs.ModeDir | 0o755},
		"note.md": {Data: []byte("ignored")},
	}
	if _, err := LoadCatalog(dup); err == nil || !strings.Contains(err.Error(), "already defined") {
		t.Errorf("duplicate model: %v", err)
	}
	if _, err := LoadCatalog(fstest.MapFS{}); err != nil {
		t.Errorf("empty dir is fine: %v", err)
	}
	if _, err := LoadCatalog(missingDir{}); err == nil {
		t.Error("unreadable catalog must fail")
	}
	if _, err := LoadCatalog(unreadableFile{}); err == nil {
		t.Error("unreadable file must fail")
	}
}

func TestPortMatching(t *testing.T) {
	m, err := compilePort(PortRule{Pattern: "Te{1-2}/1/{1-8}"})
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]bool{"Te1/1/1": true, "Te2/1/8": true, "Te3/1/1": false, "Te1/1/9": false, "Te1/2/1": false} {
		if m.match(name) != want {
			t.Errorf("%s: want %v", name, want)
		}
	}
	if !IsVirtualInterface("iosxe", "Port-channel5") || IsVirtualInterface("iosxe", "GigabitEthernet1/0/1") || IsVirtualInterface("junos", "ae0") {
		t.Fatal("virtual detection")
	}
}

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"17.12.4", "17.12.4", 0},
		{"17.12.4", "17.12.5", -1},
		{"17.12", "17.12.1", -1},
		{"17.12.1", "17.12", 1},
		{"15.2(7)E9", "15.2(7)E10", -1},
		{"15.2(7)E9", "15.2(7)", 1},
		{"15.2(7)E", "15.2(7)9", -1},
		{"15.2(7)9", "15.2(7)E", 1},
		{"10.4(3)", "10.4.3", 0},
		{"7.11.2", "7.9.9", 1},
		{"1.a", "1.B", -1},
		{"10.3", "10.3.0", 0},
		{"10.3.0.0", "10.3", 0},
		{"10.3", "10.3.0.1", -1},
		{"17.3.1", "17.3.1a", -1},
		{"17.3.1a", "17.3.1.0", 1},
		{"15.2(7)E", "15.2(7)0", 1},
	}
	for _, tc := range cases {
		if got := CompareVersions(tc.a, tc.b); got != tc.want {
			t.Errorf("CompareVersions(%q,%q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
	for v, want := range map[string]bool{"17.12.4": true, "17.12": true, "17.12(1)": true, "17.120.1": false} {
		if versionMatches(v, "17.12.x") != want {
			t.Errorf("versionMatches(%q) != %v", v, want)
		}
	}
	for _, tc := range []struct {
		v, pattern string
		want       bool
	}{
		{"1.2.3", "1.2.3", true},
		{"1.2.4", "1.2.3", false},
		{"15.2(7)E", "15.2(7)E", true},
		{"15.2(7)E9", "15.2(7)E", true},
		{"15.2(7)E10", "15.2(7)E", true},
		{"15.2(7)EA", "15.2(7)E", false},
		{"15.2(7)E9a", "15.2(7)E", true},
		{"15.2(7)E0s", "15.2(7)E", true},
		{"15.1(4)M12a", "15.1(4)M", true},
		{"15.2(7)E9A", "15.2(7)E", false},
		{"15.2(7)Ea", "15.2(7)E", false},
		{"15.2(7)E9a1", "15.2(7)E", false},
		{"15.2(8)E9", "15.2(7)E", false},
		{"15.2(7)", "15.2(7)E", false},
		{"1.2.34", "1.2.3", false},
		{"10.4(3)1", "10.4(3)", false},
		{"9", "", false},
	} {
		if got := versionMatches(tc.v, tc.pattern); got != tc.want {
			t.Errorf("versionMatches(%q, %q) = %v, want %v", tc.v, tc.pattern, got, tc.want)
		}
	}
}

func TestScaleCounts(t *testing.T) {
	d, _ := parseResolve(t, onXE(`interfaces: [{name: Vlan1}, {name: Port-channel1}, {name: Port-channel1.10}, {name: Tunnel1, tunnel: {type: gre, source: Lo0, destination: 1.1.1.1}}, {name: GigabitEthernet1/0/1}]
routing: {vrfs: [{name: A}], static_routes: [{prefix: 0.0.0.0/0, next_hop: Null0}, {prefix: "2001:db8::/32", next_hop: Null0}, {prefix: 10.0.0.0/8, next_hop: Null0}], ospf: [{process: 1}], bgp: {asn: 1, neighbors: [{address: 1.1.1.2, remote_as: 2}]}}
security: {acls: [{name: A, type: ipv4-standard, entries: [{seq: 1, action: permit}, {seq: 2, action: deny}]}]}
aaa: {users: [{name: a}]}
stacking: {members: [{number: 1}]}`))
	got := ScaleCounts(d.Intent)
	want := map[string]int{"interfaces": 5, "svis": 1, "port_channels": 1, "tunnels": 1, "vrfs": 1, "static_routes": 3,
		"static_routes_ipv4": 2, "static_routes_ipv6": 1,
		"ospf_processes": 1, "bgp_neighbors": 1, "acl_entries": 2, "acls": 1, "local_users": 1, "stack_members": 1}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %d, want %d", k, got[k], v)
		}
	}
	if sortedKeys(map[string]int{"b": 1, "a": 2, "c": 3})[0] != "a" {
		t.Fatal("sortedKeys")
	}
}

func TestMatchFeature(t *testing.T) {
	set := toSet([]string{"vpn", "layer2.vlans"})
	if f, ok := matchFeature("vpn.ipsec", set); !ok || f != "vpn" {
		t.Fatal("prefix")
	}
	if _, ok := matchFeature("layer2.vtp", set); ok {
		t.Fatal("sibling must not match")
	}
	if _, ok := matchFeature("nat", set); ok {
		t.Fatal("no match")
	}
}

// nexus builds a one-device document on the shipped, verified Nexus profile.
func nexus(version, intent string, extra ...string) string {
	return dev("nxos", "N9K-C93180YC-FX3", version, intent, extra...)
}

// seq renders n flow-style items built by item(i), for scale tests.
func seq(n int, item func(i int) string) string {
	parts := make([]string, n)
	for i := range parts {
		parts[i] = item(i + 1)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// issueOn reports whether r has an issue with code and severity on a path
// that ends in suffix ("" matches any path).
func issueOn(r *Report, code string, sev Severity, suffix string) bool {
	for _, is := range r.Issues {
		if is.Code == code && is.Severity == sev && strings.HasSuffix(is.Path, suffix) {
			return true
		}
	}
	return false
}

// TestNexusBreakoutPorts pins the sourced breakout names of the verified
// Nexus 93180YC-FX3 profile: the six QSFP28 ports 49-54 split into four
// lanes; the 48 SFP28 ports and the mgmt port do not.
func TestNexusBreakoutPorts(t *testing.T) {
	cat, err := LoadCatalog(nil)
	if err != nil {
		t.Fatal(err)
	}
	p := cat.Lookup("nxos", "N9K-C93180YC-FX3")
	if p == nil || !p.Verified {
		t.Fatalf("shipped nexus profile must exist and be verified: %+v", p)
	}
	for name, want := range map[string]bool{
		"Ethernet1/1": true, "Ethernet1/48": true, "Ethernet1/49": true, "Ethernet1/54": true, "mgmt0": true,
		"Ethernet1/49/1": true, "Ethernet1/49/4": true, "Ethernet1/54/1": true, "Ethernet1/54/4": true,
		"Ethernet1/1/1": false, "Ethernet1/48/1": false, // SFP28 ports do not break out
		"Ethernet1/55/1": false, "Ethernet1/49/0": false, "Ethernet1/49/5": false,
		"Ethernet1/0": false, "Ethernet1/55": false, "Ethernet2/49/1": false, "Ethernet1/49/1/1": false,
	} {
		if got := p.MatchPort(name) != nil; got != want {
			t.Errorf("MatchPort(%q) = %v, want %v", name, got, want)
		}
	}
	// End to end, on a verified profile a bad port is an error, not a warning.
	r := ValidateBytes(ctx, []byte(nexus("10.4.3", "interfaces: [{name: Ethernet1/49/1}, {name: Ethernet1/54/4}, {name: Ethernet1/1/1}]")))
	if !issueOn(r, CodeModelPort, SeverityError, "intent.interfaces[2].name") {
		t.Errorf("Ethernet1/1/1 must be a CV5103 error: %v", summary(r))
	}
	for _, is := range r.Issues {
		if is.Code == CodeModelPort && !strings.HasSuffix(is.Path, "interfaces[2].name") {
			t.Errorf("breakout port wrongly rejected: %v", is)
		}
	}
}

// TestNexusVerifiedFindingsAreErrors runs the shipped, verified Nexus
// profile through each CV5xxx check. Every finding must be an error, since
// ADR-0007 only downgrades findings of unverified profiles.
func TestNexusVerifiedFindingsAreErrors(t *testing.T) {
	over := map[string]string{
		"vlans":         "layer2: {vlans: " + seq(3968, func(i int) string { return fmt.Sprintf("{id: %d}", i+1) }) + "}",
		"vrfs":          "routing: {vrfs: " + seq(1001, func(i int) string { return fmt.Sprintf("{name: V%d}", i) }) + "}",
		"bgp_neighbors": "routing: {bgp: {asn: 65000, neighbors: " + seq(1025, func(i int) string { return fmt.Sprintf("{address: 10.%d.%d.1, remote_as: 65001}", i/250, i%250) }) + "}}",
		"svis":          "interfaces: " + seq(511, func(i int) string { return fmt.Sprintf("{name: Vlan%d}", i+9) }),
		"port_channels": "interfaces: " + seq(512, func(i int) string { return fmt.Sprintf("{name: port-channel%d}", i+1) }),
		"static_routes_ipv4": "routing: {static_routes: " + seq(8001, func(i int) string {
			return fmt.Sprintf("{prefix: 10.%d.%d.0/24, next_hop: Null0}", i/250, i%250)
		}) + "}",
		"static_routes_ipv6": "routing: {static_routes: " + seq(8001, func(i int) string {
			return fmt.Sprintf("{prefix: \"2001:db8:%x::/48\", next_hop: Null0}", i)
		}) + "}",
	}
	for key, intent := range over {
		t.Run("scale/"+key, func(t *testing.T) {
			r := ValidateBytes(ctx, []byte(nexus("10.4.3", intent)))
			found := false
			for _, is := range r.Issues {
				if is.Code == CodeModelScale && strings.HasPrefix(is.Message, key+":") {
					found = true
					if is.Severity != SeverityError {
						t.Errorf("%s over limit must be an error on a verified profile: %v", key, is)
					}
				}
			}
			if !found || r.Valid {
				t.Errorf("want CV5104 for %s and an invalid report: %v", key, summary(r))
			}
		})
	}
	t.Run("scale/8000 IPv4 plus 8000 IPv6 is at the limit, not over it", func(t *testing.T) {
		routes := seq(8000, func(i int) string { return fmt.Sprintf("{prefix: 10.%d.%d.0/24, next_hop: Null0}", i/250, i%250) }) +
			seq(8000, func(i int) string { return fmt.Sprintf("{prefix: \"2001:db8:%x::/48\", next_hop: Null0}", i) })
		r := ValidateBytes(ctx, []byte(nexus("10.4.3", "routing: {static_routes: "+strings.Replace(routes, "][", ", ", 1)+"}")))
		if issueOn(r, CodeModelScale, SeverityError, "") || !r.Valid {
			t.Errorf("8000 routes per family is the limit: %v", summary(r))
		}
	})
	t.Run("scale/port-channel subinterfaces are not port-channels", func(t *testing.T) {
		ifs := "[{name: port-channel1}, " + strings.TrimPrefix(seq(512, func(i int) string { return fmt.Sprintf("{name: port-channel1.%d}", i+1) }), "[")
		r := ValidateBytes(ctx, []byte(nexus("10.4.3", "interfaces: "+ifs)))
		if issueOn(r, CodeModelScale, SeverityError, "") {
			t.Errorf("one port-channel with 512 subinterfaces is under the limit: %v", summary(r))
		}
	})
	t.Run("scale/at limit is not an error", func(t *testing.T) {
		r := ValidateBytes(ctx, []byte(nexus("10.4.3", "routing: {vrfs: "+seq(1000, func(i int) string { return fmt.Sprintf("{name: V%d}", i) })+"}")))
		if issueOn(r, CodeModelScale, SeverityError, "") {
			t.Errorf("1000 VRFs is the limit, not over it: %v", summary(r))
		}
	})
	t.Run("license essentials disallows segment routing and mpls", func(t *testing.T) {
		for path, intent := range map[string]string{
			"intent.routing.segment_routing": "routing: {segment_routing: {global_block: \"16000-23999\"}}",
			"intent.routing.mpls":            "routing: {mpls: {}}",
		} {
			r := ValidateBytes(ctx, []byte(nexus("10.4.3", intent, ", license: essentials")))
			if !issueOn(r, CodeModelLicense, SeverityError, path) {
				t.Errorf("%s: want CV5105 error: %v", path, summary(r))
			}
			r = ValidateBytes(ctx, []byte(nexus("10.4.3", intent, ", license: advantage")))
			if r.HasCode(CodeModelLicense) {
				t.Errorf("%s: advantage includes it: %v", path, summary(r))
			}
		}
	})
	t.Run("unsupported feature poe", func(t *testing.T) {
		r := ValidateBytes(ctx, []byte(nexus("10.4.3", "interfaces: [{name: Ethernet1/1, poe: {enabled: true, max_watts: 15}}]")))
		// CV5106 (port has no PoE) also fires; only the profile's unsupported
		// list raises CV5101.
		if !issueOn(r, CodeModelFeature, SeverityError, ".poe") {
			t.Errorf("want a CV5101 error on the poe path: %v", summary(r))
		}
	})
	t.Run("stacking", func(t *testing.T) {
		// The profile no longer lists stacking as unsupported; the platform
		// rule must still reject it on NX-OS.
		r := ValidateBytes(ctx, []byte(nexus("10.4.3", "stacking: {members: [{number: 1}]}")))
		if r.Valid || !r.HasCode(CodePlatformFeature) {
			t.Errorf("stacking on nxos must be rejected: %v", summary(r))
		}
	})
}

// TestNexusSupportedTrains pins the sourced release trains of the verified
// Nexus profile, edges included: an exact 9.3(16) does not take 9.3(15) or
// 9.3(160), a train does not take its numeric neighbour, and a release the
// lifecycle page gives no date (10.3, 10.7) is rejected as an error.
func TestNexusSupportedTrains(t *testing.T) {
	for v, ok := range map[string]bool{
		"9.3(16)": true, "10.4(3)": true, "10.4.3": true, "10.5(6)": true, "10.6(4)": true, "10.6.1": true,
		"9.3(15)": false, "9.3(160)": false, "9.3(1)": false, "10.3(5)": false, "10.7(1)": false,
		"10.40.1": false, "10.60.1": false, "9.2(4)": false, "": true, // unset: nothing to check here
	} {
		r := ValidateBytes(ctx, []byte(dev("nxos", "N9K-C93180YC-FX3", v, "")))
		got := !issueOn(r, CodeModelFirmware, SeverityError, "target.software_version")
		if got != ok {
			t.Errorf("software_version %q: accepted=%v, want %v: %v", v, got, ok, summary(r))
		}
	}
}
