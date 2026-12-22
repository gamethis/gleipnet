package defaults_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/gamethis/gleipnet/platform"
	_ "github.com/gamethis/gleipnet/plugins/defaults"
	"github.com/gamethis/gleipnet/spec/ext"
)

// The tables below are the validator's platform data before ADR-0056 moved
// it into plugins (origin/main validate/platform.go, refs.go, models.go and
// semantic.go), expanded from bitmasks into platform names by script, not
// retyped. They pin the move: the default plugin set must answer exactly as
// the old table did. A deliberate change to a platform's answers updates the
// table here in the same change.

var oldFeatures = map[string][]string{
	"management.restconf":          {"iosxe"},
	"management.netconf":           {"iosxe", "nxos", "iosxr"},
	"management.nxapi":             {"nxos"},
	"management.gnmi":              {"iosxe", "nxos", "iosxr"},
	"layer2.vlans":                 {"iosxe", "nxos", "ios"},
	"layer2.vtp":                   {"iosxe", "nxos", "ios"},
	"layer2.spanning_tree":         {"iosxe", "nxos", "ios"},
	"layer2.dhcp_snooping":         {"iosxe", "nxos", "ios"},
	"layer2.arp_inspection":        {"iosxe", "nxos", "ios"},
	"layer2.ip_source_guard":       {"iosxe", "nxos", "ios"},
	"layer2.private_vlan":          {"iosxe", "nxos", "ios"},
	"stacking":                     {"iosxe", "ios"},
	"stacking.stackwise_virtual":   {"iosxe"},
	"interface.switchport":         {"iosxe", "nxos", "ios"},
	"interface.poe":                {"iosxe", "nxos", "ios"},
	"interface.dot1x":              {"iosxe", "nxos", "ios"},
	"interface.port_security":      {"iosxe", "nxos", "ios"},
	"interface.subinterface":       {"iosxe", "nxos", "iosxr", "ios", "frr"},
	"fhrp.hsrp":                    {"iosxe", "nxos", "iosxr", "ios"},
	"fhrp.vrrp":                    {"iosxe", "nxos", "iosxr", "ios", "frr"},
	"tunnel.gre":                   {"iosxe", "nxos", "iosxr", "ios"},
	"tunnel.ipsec-vti":             {"iosxe", "iosxr", "ios"},
	"tunnel.dmvpn":                 {"iosxe", "ios"},
	"routing.vrf":                  {"iosxe", "nxos", "iosxr", "ios", "frr"},
	"routing.ospf":                 {"iosxe", "nxos", "iosxr", "ios", "frr"},
	"routing.ospfv3":               {"iosxe", "nxos", "iosxr", "ios", "frr"},
	"routing.eigrp":                {"iosxe", "nxos", "iosxr", "ios", "frr"},
	"routing.isis":                 {"iosxe", "nxos", "iosxr", "ios", "frr"},
	"routing.bgp":                  {"iosxe", "nxos", "iosxr", "ios", "frr"},
	"routing.bgp.evpn":             {"iosxe", "nxos", "iosxr", "frr"},
	"routing.pbr":                  {"iosxe", "nxos", "iosxr", "ios", "frr"},
	"routing.ip_sla":               {"iosxe", "nxos", "iosxr", "ios"},
	"routing.mpls":                 {"iosxe", "nxos", "iosxr", "ios", "frr"},
	"routing.segment_routing":      {"iosxe", "nxos", "iosxr", "frr"},
	"routing.segment_routing.srv6": {"iosxr", "frr"},
	"routing.segment_routing.srv6.static_sids": {"frr"},
	"routing.segment_routing.srv6.ua":          {"frr"},
	"routing.multicast":                        {"iosxe", "nxos", "iosxr", "ios", "frr"},
	"security.zone_firewall":                   {"iosxe", "ios"},
	"security.urpf":                            {"iosxe", "nxos", "iosxr", "ios"},
	"vpn.ikev2":                                {"iosxe", "iosxr", "ios"},
	"vpn.ipsec":                                {"iosxe", "iosxr", "ios"},
	"vpn.flexvpn":                              {"iosxe", "ios"},
	"nat":                                      {"iosxe", "nxos", "iosxr", "ios"},
	"services.dhcp_server":                     {"iosxe", "nxos", "ios"},
	"qos":                                      {"iosxe", "nxos", "iosxr", "ios"},
	"visibility.netflow":                       {"iosxe", "nxos", "iosxr", "ios"},
	"visibility.sflow":                         {"nxos"},
	"visibility.span":                          {"iosxe", "nxos", "iosxr", "ios"},
	"visibility.telemetry":                     {"iosxe", "nxos", "iosxr"},
	"nxos.features":                            {"nxos"},
	"nxos.vpc":                                 {"nxos"},
	"nxos.vxlan_evpn":                          {"nxos"},
	"native.yang":                              {"iosxe", "nxos", "iosxr"},
	"native.nxapi":                             {"nxos"},
	"native.cli":                               {"iosxe", "nxos", "iosxr", "ios", "frr"},
	"host.aaa":                                 {"iosxe", "nxos", "iosxr", "ios"},
	"host.ssh":                                 {"iosxe", "nxos", "iosxr", "ios"},
	"host.http":                                {"iosxe", "nxos", "iosxr", "ios"},
	"host.lines":                               {"iosxe", "nxos", "iosxr", "ios"},
	"host.dns":                                 {"iosxe", "nxos", "iosxr", "ios"},
	"host.clock":                               {"iosxe", "nxos", "iosxr", "ios"},
	"host.archive":                             {"iosxe", "nxos", "iosxr", "ios"},
	"host.lacp":                                {"iosxe", "nxos", "iosxr", "ios"},
	"host.lldp":                                {"iosxe", "nxos", "iosxr", "ios"},
	"host.cdp":                                 {"iosxe", "nxos", "iosxr", "ios"},
	"host.mac_table":                           {"iosxe", "nxos", "iosxr", "ios"},
	"host.link":                                {"iosxe", "nxos", "iosxr", "ios"},
	"host.dhcp_client":                         {"iosxe", "nxos", "iosxr", "ios"},
	"host.channel_group":                       {"iosxe", "nxos", "iosxr", "ios"},
	"host.interface_acl":                       {"iosxe", "nxos", "iosxr", "ios"},
	"host.interface_qos":                       {"iosxe", "nxos", "iosxr", "ios"},
	"host.storm_control":                       {"iosxe", "nxos", "iosxr", "ios"},
	"host.udld":                                {"iosxe", "nxos", "iosxr", "ios"},
	"host.port_stp":                            {"iosxe", "nxos", "iosxr", "ios"},
	"host.dhcp_relay":                          {"iosxe", "nxos", "iosxr", "ios"},
	"host.ntp":                                 {"iosxe", "nxos", "iosxr", "ios"},
	"host.syslog":                              {"iosxe", "nxos", "iosxr", "ios"},
	"host.snmp":                                {"iosxe", "nxos", "iosxr", "ios"},
	"host.acls":                                {"iosxe", "nxos", "iosxr", "ios"},
	"host.object_groups":                       {"iosxe", "nxos", "iosxr", "ios"},
	"host.copp":                                {"iosxe", "nxos", "iosxr", "ios"},
	"host.pki":                                 {"iosxe", "nxos", "iosxr", "ios"},
}

var oldTransports = map[string][]string{
	"restconf":   {"iosxe"},
	"netconf":    {"iosxe", "nxos", "iosxr"},
	"gnmi":       {"iosxe", "nxos", "iosxr"},
	"nxapi-rest": {"nxos"},
	"nxapi-cli":  {"nxos"},
	"sshcli":     {"iosxe", "nxos", "iosxr", "ios"},
	"vtysh":      {"frr"},
}

const oldXE = `^((GigabitEthernet|TenGigabitEthernet|TwentyFiveGigE|FortyGigabitEthernet|HundredGigE|FourHundredGigE|TwoGigabitEthernet|FiveGigabitEthernet|AppGigabitEthernet|FastEthernet|Ethernet)\d+(/\d+)*|(Vlan|Loopback|Tunnel|Port-channel|BDI|Dialer|Virtual-Template|Cellular|Null)\d+(/\d+)*)(\.\d+)?$`
const oldNX = `(?i)^(ethernet\d+(/\d+){1,2}|mgmt\d+|loopback\d+|vlan\d+|port-channel\d+|nve\d+|tunnel\d+)(\.\d+)?$`
const oldFRR = `^[A-Za-z][A-Za-z0-9_.:-]{0,14}$`
const oldXR = `^((GigabitEthernet|TenGigE|TwentyFiveGigE|FortyGigE|FiftyGigE|HundredGigE|TwoHundredGigE|FourHundredGigE)\d+(/\d+){3}|MgmtEth\d+/(RS?P|RP)?\d+/CPU\d+/\d+|(Loopback|Bundle-Ether|BVI|tunnel-ip|tunnel-te|Null)\d+)(\.\d+)?$`

const oldVirtual = `(?i)^(vlan|loopback|tunnel|port-channel|bdi|dialer|virtual-template|null|nve|bundle-ether|bvi|tunnel-ip|tunnel-te)\d`

var oldBuiltinVRFs = map[string][]string{
	"iosxe": {"Mgmt-vrf", "Mgmt-intf", "default"},
	"nxos":  {"management", "default"},
	"iosxr": {"Mgmt-intf", "default"},
	"ios":   {"default"},
	"frr":   {"default"},
}

var oldInterfaceNames = map[string]string{"iosxe": oldXE, "ios": oldXE, "nxos": oldNX, "iosxr": oldXR, "frr": oldFRR}

// oldPlatforms are the platforms the old table served, in its order.
var oldPlatforms = []string{"iosxe", "nxos", "iosxr", "ios", "frr"}

// TestDefaultsAreIndexed: the default set registers only platforms in the
// known-vendor index; the parity test below checks none of the old ones is
// missing. A vendor may join the index before it joins defaults.
func TestDefaultsAreIndexed(t *testing.T) {
	for _, p := range platform.Names() {
		if v, ok := ext.VendorOf(p); !ok || !v.Default {
			t.Errorf("defaults registers %s, which is not a default vendor's platform", p)
		}
	}
	for _, v := range ext.Vendors() {
		for _, p := range v.Platforms {
			if _, ok := platform.Lookup(p); v.Default && !ok {
				t.Errorf("defaults leaves out %s of default vendor %s", p, v.Name)
			}
		}
	}
}

// TestParityWithPreRegistryTable: each default plugin answers features,
// transports, built-in VRFs, interface names, reserved VLANs, virtual
// interfaces and the lockout check exactly as the old in-core table did.
func TestParityWithPreRegistryTable(t *testing.T) {
	// New core features may be added; none of the old ones may go.
	for _, f := range slices.Sorted(maps.Keys(oldFeatures)) {
		if !platform.IsFeature(f) {
			t.Errorf("old feature %s is no longer a core feature", f)
		}
	}
	for _, p := range oldPlatforms {
		d, ok := platform.Lookup(p)
		if !ok {
			t.Errorf("%s not registered: every config for it would fail with CV3007 in gleip", p)
			continue
		}
		for f, plats := range oldFeatures {
			want := slices.Contains(plats, p)
			if got, answered := d.Features[f]; !answered || got != want {
				t.Errorf("%s %s = %v (answered %v), old table %v", p, f, got, answered, want)
			}
		}
		var wantT []string
		for tr, plats := range oldTransports {
			if slices.Contains(plats, p) {
				wantT = append(wantT, tr)
			}
		}
		slices.Sort(wantT)
		if got := slices.Sorted(slices.Values(d.Transports)); !slices.Equal(got, wantT) {
			t.Errorf("%s transports %v, old %v", p, got, wantT)
		}
		if got, want := slices.Sorted(slices.Values(d.BuiltinVRFs)), slices.Sorted(slices.Values(oldBuiltinVRFs[p])); !slices.Equal(got, want) {
			t.Errorf("%s built-in VRFs %v, old %v", p, got, want)
		}
		if got := d.InterfaceName.String(); got != oldInterfaceNames[p] {
			t.Errorf("%s interface pattern %s, old %s", p, got, oldInterfaceNames[p])
		}
		// Old rule: VLANs 1002-1005 reserved on iosxe and ios only.
		for id := 1; id <= 4094; id++ {
			want := (p == "iosxe" || p == "ios") && id >= 1002 && id <= 1005
			got := slices.ContainsFunc(d.ReservedVLANs, func(r platform.VLANRange) bool { return r.Contains(id) })
			if got != want {
				t.Errorf("%s VLAN %d reserved = %v, old %v", p, id, got, want)
			}
		}
		// Old rule: the scope full lockout check (CV2010) skipped only FRR.
		// A Cisco plugin that claimed host-owned access would let scope full
		// remove the executor's own SSH and users.
		if got := d.HostOwnsAccess; got != (p == "frr") {
			t.Errorf("%s HostOwnsAccess = %v; old lockout check skipped only frr", p, got)
		}
		// The old virtual pattern applied to every platform; Cisco keeps it.
		// FRR has its own Linux pattern (ADR-0046), used only by a profile
		// with ports, which no shipped FRR profile has.
		if p != "frr" && (d.VirtualInterface == nil || d.VirtualInterface.String() != oldVirtual) {
			t.Errorf("%s virtual pattern %v, old %s", p, d.VirtualInterface, oldVirtual)
		}
	}
}
