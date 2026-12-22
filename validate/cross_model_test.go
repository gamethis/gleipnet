package validate

import (
	"testing"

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
// seq renders n flow-style items built by item(i), for scale tests.
// issueOn reports whether r has an issue with code and severity on a path
// that ends in suffix ("" matches any path).
// TestNexusBreakoutPorts pins the sourced breakout names of the verified
// Nexus 93180YC-FX3 profile: the six QSFP28 ports 49-54 split into four
// lanes; the 48 SFP28 ports and the mgmt port do not.
// TestNexusVerifiedFindingsAreErrors runs the shipped, verified Nexus
// profile through each CV5xxx check. Every finding must be an error, since
// ADR-0007 only downgrades findings of unverified profiles.
// TestNexusSupportedTrains pins the sourced release trains of the verified
// Nexus profile, edges included: an exact 9.3(16) does not take 9.3(15) or
// 9.3(160), a train does not take its numeric neighbour, and a release the
// lifecycle page gives no date (10.3, 10.7) is rejected as an error.
