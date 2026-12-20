package validate

import (
	"context"
	"os"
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
	b, err := os.ReadFile("../testdata/configs/frr-router.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if r := ValidateBytes(ctx, b); !r.Valid || r.Errors+r.Warnings != 0 {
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
		if r := ValidateBytes(ctx, []byte(frrDoc(in))); !r.HasCode(CodePlatformFeature) {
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
		r := ValidateBytes(ctx, []byte(frrDoc(in)))
		if r.HasCode(CodePlatformFeature) || r.HasCode(CodeLockout) || r.HasCode(CodeInterfaceName) {
			t.Errorf("%s must be accepted on frr: %v", name, summary(r))
		}
	}

	for _, n := range []string{"eth0", "swp1", "bond0.100", "lo", "vrf-blue", "enp3s0f1"} {
		if !ValidInterfaceName(PlatformFRR, n) {
			t.Errorf("%s should be a valid FRR interface name", n)
		}
	}
	for _, n := range []string{"GigabitEthernet0/0/1", "averyverylongname0", "1eth", "eth 0"} {
		if ValidInterfaceName(PlatformFRR, n) {
			t.Errorf("%s should not be a valid FRR interface name", n)
		}
	}

	if r := ValidateBytes(ctx, []byte(frrDoc("", ", transport_preference: [sshcli]"))); !r.HasCode(CodeTransport) {
		t.Error("sshcli must be rejected on frr")
	}
	if r := ValidateBytes(ctx, []byte(frrDoc("", ", transport_preference: [vtysh]"))); r.HasCode(CodeTransport) {
		t.Error("vtysh must be accepted on frr")
	}
	if r := ValidateBytes(ctx, []byte(onXE("", ", transport_preference: [vtysh]"))); !r.HasCode(CodeTransport) {
		t.Error("vtysh must be rejected on iosxe")
	}
}
