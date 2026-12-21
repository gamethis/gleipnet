package platform

import "sort"

// coreFeatures is every feature name the core defines. It is the vocabulary
// of validate.Features, of model profiles and of Descriptor.Features. Every
// platform answers every name (ADR-0056 section 2).
var coreFeatures = []string{
	"management.restconf",
	"management.netconf",
	"management.nxapi",
	"management.gnmi",
	"layer2.vlans",
	"layer2.vtp",
	"layer2.spanning_tree",
	"layer2.dhcp_snooping",
	"layer2.arp_inspection",
	"layer2.ip_source_guard",
	"layer2.private_vlan",
	"stacking",
	"stacking.stackwise_virtual",
	"interface.switchport",
	"interface.poe",
	"interface.dot1x",
	"interface.port_security",
	"interface.subinterface",
	"fhrp.hsrp",
	"fhrp.vrrp",
	"tunnel.gre",
	"tunnel.ipsec-vti",
	"tunnel.dmvpn",
	"routing.vrf",
	"routing.ospf",
	"routing.ospfv3",
	"routing.eigrp",
	"routing.isis",
	"routing.bgp",
	"routing.bgp.evpn",
	"routing.pbr",
	"routing.ip_sla",
	"routing.mpls",
	"routing.segment_routing",
	"routing.segment_routing.srv6",
	"routing.segment_routing.srv6.static_sids",
	"routing.segment_routing.srv6.ua",
	"routing.multicast",
	"security.zone_firewall",
	"security.urpf",
	"vpn.ikev2",
	"vpn.ipsec",
	"vpn.flexvpn",
	"nat",
	"services.dhcp_server",
	"qos",
	"visibility.netflow",
	"visibility.sflow",
	"visibility.span",
	"visibility.telemetry",
	"nxos.features",
	"nxos.vpc",
	"nxos.vxlan_evpn",
	"native.yang",
	"native.nxapi",
	"native.cli",

	// host.* are settings Cisco keeps in its own config but a Linux host owns
	// outside FRR (ADR-0046). Model profiles never list them.
	"host.aaa",
	"host.ssh",
	"host.http",
	"host.lines",
	"host.dns",
	"host.clock",
	"host.archive",
	"host.lacp",
	"host.lldp",
	"host.cdp",
	"host.mac_table",
	"host.link",
	"host.dhcp_client",
	"host.channel_group",
	"host.interface_acl",
	"host.interface_qos",
	"host.storm_control",
	"host.udld",
	"host.port_stp",
	"host.dhcp_relay",
	"host.ntp",
	"host.syslog",
	"host.snmp",
	"host.acls",
	"host.object_groups",
	"host.copp",
	"host.pki",
}

var coreFeatureSet = func() map[string]bool {
	m := make(map[string]bool, len(coreFeatures))
	for _, f := range coreFeatures {
		m[f] = true
	}
	return m
}()

// FeatureNames lists every feature name the core defines, sorted.
func FeatureNames() []string {
	out := append([]string(nil), coreFeatures...)
	sort.Strings(out)
	return out
}

// IsFeature reports whether name is a feature the core defines.
func IsFeature(name string) bool { return coreFeatureSet[name] }
