package validatetest

import (
	"context"
	"github.com/gamethis/gleipnet/internal/testutil"
	"github.com/gamethis/gleipnet/validate"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// frrDoc builds a one-device FRR document with the given intent YAML.
func frrDoc(intent string, target ...string) string {
	t := strings.Join(target, "")
	return `apiVersion: gleipnet/v1
kind: ConfigSet
devices:
  - target: {device: frr-1, region: r1, platform: frr, model: frr, software_version: "10.2.1", mgmt_address: 10.9.0.1` + t + `}
    intent:
` + indent(intentOr(intent), 6)
}

func intentOr(s string) string {
	if s == "" {
		return "system: {hostname: frr-1}"
	}
	return s
}

// TestFRRPlatform covers ADR-0046: routing is accepted, host settings and
// Cisco-only features are rejected, names and transports follow FRR.
func TestFRRPlatform(t *testing.T) {
	ctx := context.Background()
	b, err := os.ReadFile(filepath.Join(testutil.RepoRoot(t), "testdata", "configs", "frr-router.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if r := validate.ValidateBytes(ctx, b); !r.Valid || r.Errors+r.Warnings != 0 {
		t.Fatalf("frr-router.yaml: %v", summary(r))
	}

	reject := map[string]string{
		"layer2 vlans":  "layer2: {vlans: [{id: 10}]}",
		"aaa":           "aaa: {users: [{name: u, secret: \"env://X\"}]}",
		"ssh":           "management: {ssh: {version: 2}}",
		"ntp":           "services: {ntp: {servers: [{address: 10.0.0.1}]}}",
		"snmp":          "services: {snmp: {location: x}}",
		"acls":          "security: {acls: [{name: A, type: ipv4-standard, entries: [{seq: 10, action: permit, source: any}]}]}",
		"nat":           "nat: {static: [{inside_local: 10.0.0.1, inside_global: 192.0.2.1}]}",
		"hsrp":          "interfaces: [{name: eth1, hsrp: [{group: 1, vip: 10.0.0.1}]}]",
		"gre":           "interfaces: [{name: gre1, tunnel: {type: gre, source: lo, destination: 192.0.2.9}}]",
		"link settings": "interfaces: [{name: eth1, mtu: 9000}]",
		"helper":        "interfaces: [{name: eth1, helper_addresses: [10.0.0.9]}]",
		"restconf":      "management: {restconf: true}",
		"native yang":   "native: {yang: [{path: /a, op: merge}]}",
	}
	for name, in := range reject {
		if r := validate.ValidateBytes(ctx, []byte(frrDoc(in))); !r.HasCode(validate.CodePlatformFeature) {
			t.Errorf("%s must be rejected on frr: %v", name, summary(r))
		}
	}

	accept := map[string]string{
		"bgp evpn":    "routing: {bgp: {asn: 65001, address_families: [{afi: l2vpn-evpn}]}}",
		"isis":        `routing: {isis: [{tag: I, net: "49.0001.0000.0000.0001.00"}]}`,
		"vrrp":        "interfaces: [{name: eth1, ipv4: {address: 10.0.0.2/24}, vrrp: [{group: 1, vip: 10.0.0.1}]}]",
		"subif":       "interfaces: [{name: eth1.20, encapsulation_dot1q: 20, ipv4: {address: 10.2.0.1/24}}]",
		"native cli":  `native: {cli: ["ip forwarding"]}`,
		"scope full":  "scope: full\nsystem: {hostname: frr-1}",
		"vrf default": "routing: {static_routes: [{prefix: 0.0.0.0/0, next_hop: 10.0.0.1, vrf: default}]}",
	}
	for name, in := range accept {
		r := validate.ValidateBytes(ctx, []byte(frrDoc(in)))
		if r.HasCode(validate.CodePlatformFeature) || r.HasCode(validate.CodeLockout) || r.HasCode(validate.CodeInterfaceName) {
			t.Errorf("%s must be accepted on frr: %v", name, summary(r))
		}
	}

	for _, n := range []string{"eth0", "swp1", "bond0.100", "lo", "vrf-blue", "enp3s0f1"} {
		if !validate.ValidInterfaceName("frr", n) {
			t.Errorf("%s should be a valid FRR interface name", n)
		}
	}
	for _, n := range []string{"GigabitEthernet0/0/1", "averyverylongname0", "1eth", "eth 0"} {
		if validate.ValidInterfaceName("frr", n) {
			t.Errorf("%s should not be a valid FRR interface name", n)
		}
	}

	if r := validate.ValidateBytes(ctx, []byte(frrDoc("", ", transport_preference: [sshcli]"))); !r.HasCode(validate.CodeTransport) {
		t.Error("sshcli must be rejected on frr")
	}
	if r := validate.ValidateBytes(ctx, []byte(frrDoc("", ", transport_preference: [vtysh]"))); r.HasCode(validate.CodeTransport) {
		t.Error("vtysh must be accepted on frr")
	}
	if r := validate.ValidateBytes(ctx, []byte(onXE("", ", transport_preference: [vtysh]"))); !r.HasCode(validate.CodeTransport) {
		t.Error("vtysh must be rejected on iosxe")
	}
}

// TestFRRSRv6 covers SRv6 locators and static SIDs (CV2017, CV2008, minimum versions).
func TestFRRSRv6(t *testing.T) {
	ctx := context.Background()
	good := `routing:
  vrfs: [{name: BLUE}]
  segment_routing:
    srv6:
      encapsulation_source: "2001:db8:ff::1"
      locators:
        - {name: MAIN, prefix: "2001:db8:1:1::/64", block_len: 32, node_len: 16, func_bits: 16, usid: true}
      static_sids:
        - {sid: "2001:db8:1:1:1::/80", locator: MAIN, behavior: un}
        - {sid: "2001:db8:1:1:2::/80", locator: MAIN, behavior: udt4, vrf: BLUE}
        - {sid: "2001:db8:1:1:3::/80", locator: MAIN, behavior: ua, interface: eth1, next_hop: "fe80::2"}`

	cases := []struct{ name, intent, code string }{
		{"ipv4 locator", `routing: {segment_routing: {srv6: {locators: [{name: L, prefix: 10.0.0.0/24}]}}}`, validate.CodeSRv6},
		{"ipv4 encap source", `routing: {segment_routing: {srv6: {encapsulation_source: 10.0.0.1}}}`, validate.CodeSRv6},
		{"block+node too long", `routing: {segment_routing: {srv6: {locators: [{name: L, prefix: "2001:db8::/48", block_len: 40, node_len: 16}]}}}`, validate.CodeSRv6},
		{"func bits too long", `routing: {segment_routing: {srv6: {locators: [{name: L, prefix: "2001:db8::/120", func_bits: 16}]}}}`, validate.CodeSRv6},
		{"sid outside locator", `routing: {segment_routing: {srv6: {locators: [{name: L, prefix: "2001:db8:1::/48"}], static_sids: [{sid: "2001:db8:2::/64", locator: L, behavior: un}]}}}`, validate.CodeSRv6},
		{"sid shorter than locator", `routing: {segment_routing: {srv6: {locators: [{name: L, prefix: "2001:db8:1::/48"}], static_sids: [{sid: "2001:db8::/32", locator: L, behavior: un}]}}}`, validate.CodeSRv6},
		{"udt4 without vrf", `routing: {segment_routing: {srv6: {locators: [{name: L, prefix: "2001:db8:1::/48"}], static_sids: [{sid: "2001:db8:1:0:1::/80", locator: L, behavior: udt4}]}}}`, validate.CodeSRv6},
		{"ua without next hop", `routing: {segment_routing: {srv6: {locators: [{name: L, prefix: "2001:db8:1::/48"}], static_sids: [{sid: "2001:db8:1:0:1::/80", locator: L, behavior: ua, interface: eth1}]}}}`, validate.CodeSRv6},
		{"unknown locator", `routing: {segment_routing: {srv6: {static_sids: [{sid: "2001:db8:1:0:1::/80", locator: NOPE, behavior: un}]}}}`, validate.CodeUndefinedRef},
		{"unknown vrf", `routing: {segment_routing: {srv6: {locators: [{name: L, prefix: "2001:db8:1::/48"}], static_sids: [{sid: "2001:db8:1:0:1::/80", locator: L, behavior: udt6, vrf: NOPE}]}}}`, validate.CodeUndefinedRef},
	}
	for _, c := range cases {
		if r := validate.ValidateBytes(ctx, []byte(frrDoc(c.intent))); !r.HasCode(c.code) {
			t.Errorf("%s: want %s, got %v", c.name, c.code, summary(r))
		}
	}

	// Static SIDs need FRR 10.3, uA needs 10.4 (frr-10 profile).
	sid := func(b string) string {
		return `routing: {segment_routing: {srv6: {locators: [{name: L, prefix: "2001:db8:1::/48"}], static_sids: [{sid: "2001:db8:1:0:1::/80", locator: L, behavior: ` + b + `, interface: eth1, next_hop: "fe80::2"}]}}}`
	}
	old := func(intent, ver string) *validate.Report {
		return validate.ValidateBytes(ctx, []byte(strings.Replace(frrDoc(intent), `software_version: "10.2.1"`, `software_version: "`+ver+`"`, 1)))
	}
	if r := old(good, "10.7.1"); r.Errors+r.Warnings != 0 {
		t.Fatalf("valid SRv6 on frr 10.7.1: %v", summary(r))
	}

	if r := old(sid("un"), "10.2.1"); !r.HasCode(validate.CodeModelFirmware) {
		t.Errorf("static SIDs on 10.2.1 must be flagged: %v", summary(r))
	}
	if r := old(sid("ua"), "10.3.4"); !r.HasCode(validate.CodeModelFirmware) {
		t.Errorf("uA on 10.3.4 must be flagged: %v", summary(r))
	}
	if r := old(sid("ua"), "10.4.5"); r.HasCode(validate.CodeModelFirmware) {
		t.Errorf("uA on 10.4.5 must pass: %v", summary(r))
	}

	// Locators are fine on IOS XR, static SIDs are not; IOS XE has no SRv6.
	xr := dev("iosxr", "ASR-9901", "7.11.2", `routing: {segment_routing: {srv6: {locators: [{name: L, prefix: "2001:db8:1::/48"}]}}}`)
	if r := validate.ValidateBytes(ctx, []byte(xr)); r.HasCode(validate.CodePlatformFeature) {
		t.Errorf("SRv6 locators must be accepted on iosxr: %v", summary(r))
	}
	if r := validate.ValidateBytes(ctx, []byte(dev("iosxr", "ASR-9901", "7.11.2", sid("un")))); !r.HasCode(validate.CodePlatformFeature) {
		t.Error("static SIDs must be rejected on iosxr")
	}
	if r := validate.ValidateBytes(ctx, []byte(onXE(`routing: {segment_routing: {srv6: {locators: [{name: L, prefix: "2001:db8:1::/48"}]}}}`))); !r.HasCode(validate.CodePlatformFeature) {
		t.Error("SRv6 must be rejected on iosxe")
	}
}
