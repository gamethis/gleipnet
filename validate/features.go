package validate

import (
	"fmt"

	"github.com/gamethis/gleipnet/spec"
)

// FeatureUse is one feature an intent uses, with where it is used.
type FeatureUse struct {
	Feature string
	Path    string
}

// Features lists the features a device's intent uses. Feature names are the
// vocabulary of the platform registry and of model profiles.
func Features(d spec.ResolvedDevice) []FeatureUse {
	var out []FeatureUse
	use := func(f, p string) { out = append(out, FeatureUse{f, p}) }
	in := d.Intent

	if sys := in.System; sys != nil {
		if sys.DomainName != "" || sys.DomainLookup != nil || len(sys.NameServers) > 0 {
			use("host.dns", "intent.system")
		}
		if sys.Timezone != nil {
			use("host.clock", "intent.system.timezone")
		}
		if sys.Archive != nil {
			use("host.archive", "intent.system.archive")
		}
	}
	if in.AAA != nil {
		use("host.aaa", "intent.aaa")
	}
	if m := in.Management; m != nil {
		if m.SSH != nil {
			use("host.ssh", "intent.management.ssh")
		}
		if m.HTTP != nil {
			use("host.http", "intent.management.http")
		}
		if m.Lines != nil {
			use("host.lines", "intent.management.lines")
		}
		if m.RESTCONF != nil && *m.RESTCONF {
			use("management.restconf", "intent.management.restconf")
		}
		if m.NETCONF != nil && *m.NETCONF {
			use("management.netconf", "intent.management.netconf")
		}
		if m.NXAPI != nil && *m.NXAPI {
			use("management.nxapi", "intent.management.nxapi")
		}
		if m.GNMI != nil && m.GNMI.Enabled {
			use("management.gnmi", "intent.management.gnmi")
		}
	}
	if l := in.Layer2; l != nil {
		if l.VLANs.Len() > 0 {
			use("layer2.vlans", "intent.layer2.vlans")
		}
		if l.VTPMode != "" {
			use("layer2.vtp", "intent.layer2.vtp_mode")
		}
		if l.SpanningTree != nil {
			use("layer2.spanning_tree", "intent.layer2.spanning_tree")
		}
		if l.DHCPSnooping != nil {
			use("layer2.dhcp_snooping", "intent.layer2.dhcp_snooping")
		}
		if l.ARPInspection != nil {
			use("layer2.arp_inspection", "intent.layer2.arp_inspection")
		}
		if l.IPSourceGuard != nil {
			use("layer2.ip_source_guard", "intent.layer2.ip_source_guard")
		}
		if l.LACP != nil {
			use("host.lacp", "intent.layer2.lacp")
		}
		if l.LLDP != nil {
			use("host.lldp", "intent.layer2.lldp")
		}
		if l.CDP != nil {
			use("host.cdp", "intent.layer2.cdp")
		}
		if l.MACAddressTable != nil {
			use("host.mac_table", "intent.layer2.mac_address_table")
		}
		for _, v := range l.VLANs.Items {
			if v.PrivateVLAN != nil {
				use("layer2.private_vlan", "intent.layer2.vlans")
				break
			}
		}
	}
	if s := in.Stacking; s != nil {
		if len(s.Members) > 0 {
			use("stacking", "intent.stacking.members")
		}
		if s.StackwiseVirtual != nil {
			use("stacking.stackwise_virtual", "intent.stacking.stackwise_virtual")
		}
	}
	for j, ifc := range in.Interfaces.Items {
		p := fmt.Sprintf("intent.interfaces[%d]", j)
		if ifc.Mode == "access" || ifc.Mode == "trunk" {
			use("interface.switchport", p+".mode")
		}
		if ifc.PoE != nil && ifc.PoE.Enabled {
			use("interface.poe", p+".poe")
		}
		if ifc.Dot1X != nil && ifc.Dot1X.Enabled {
			use("interface.dot1x", p+".dot1x")
		}
		if ifc.PortSecurity != nil && ifc.PortSecurity.Enabled {
			use("interface.port_security", p+".port_security")
		}
		if ifc.EncapsulationDot1Q != 0 {
			use("interface.subinterface", p+".encapsulation_dot1q")
		}
		if len(ifc.HSRP) > 0 {
			use("fhrp.hsrp", p+".hsrp")
		}
		if len(ifc.VRRP) > 0 {
			use("fhrp.vrrp", p+".vrrp")
		}
		if ifc.NAT != "" {
			use("nat", p+".nat")
		}
		if ifc.Tunnel != nil {
			use("tunnel."+ifc.Tunnel.Type, p+".tunnel")
		}
		if ifc.Speed != "" || ifc.Duplex != "" || ifc.MTU != 0 {
			use("host.link", p)
		}
		if ifc.DHCPClient {
			use("host.dhcp_client", p+".dhcp_client")
		}
		if ifc.ChannelGroup != nil {
			use("host.channel_group", p+".channel_group")
		}
		if ifc.ACLIn != "" || ifc.ACLOut != "" {
			use("host.interface_acl", p)
		}
		if ifc.QoS != nil {
			use("host.interface_qos", p+".qos")
		}
		if ifc.StormControl != nil {
			use("host.storm_control", p+".storm_control")
		}
		if ifc.UDLD != "" {
			use("host.udld", p+".udld")
		}
		if ifc.SpanningTree != nil {
			use("host.port_stp", p+".spanning_tree")
		}
		if len(ifc.HelperAddresses) > 0 {
			use("host.dhcp_relay", p+".helper_addresses")
		}
	}
	if r := in.Routing; r != nil {
		if r.VRFs.Len() > 0 {
			use("routing.vrf", "intent.routing.vrfs")
		}
		if len(r.OSPF) > 0 {
			use("routing.ospf", "intent.routing.ospf")
		}
		if len(r.OSPFv3) > 0 {
			use("routing.ospfv3", "intent.routing.ospfv3")
		}
		if len(r.EIGRP) > 0 {
			use("routing.eigrp", "intent.routing.eigrp")
		}
		if len(r.ISIS) > 0 {
			use("routing.isis", "intent.routing.isis")
		}
		if r.BGP != nil {
			use("routing.bgp", "intent.routing.bgp")
			for j, af := range r.BGP.AddressFamilies {
				if af.AFI == "l2vpn-evpn" {
					use("routing.bgp.evpn", fmt.Sprintf("intent.routing.bgp.address_families[%d]", j))
				}
			}
		}
		if r.Policy != nil && len(r.Policy.PBR) > 0 {
			use("routing.pbr", "intent.routing.policy.pbr")
		}
		if r.FHRPTracking != nil && len(r.FHRPTracking.IPSLA) > 0 {
			use("routing.ip_sla", "intent.routing.fhrp_tracking.ip_sla")
		}
		if r.MPLS != nil {
			use("routing.mpls", "intent.routing.mpls")
		}
		if r.SegmentRouting != nil {
			use("routing.segment_routing", "intent.routing.segment_routing")
			if v6 := r.SegmentRouting.SRv6; v6 != nil {
				use("routing.segment_routing.srv6", "intent.routing.segment_routing.srv6")
				if len(v6.StaticSIDs) > 0 {
					use("routing.segment_routing.srv6.static_sids", "intent.routing.segment_routing.srv6.static_sids")
				}
				for j, x := range v6.StaticSIDs {
					if x.Behavior == "ua" {
						use("routing.segment_routing.srv6.ua", fmt.Sprintf("intent.routing.segment_routing.srv6.static_sids[%d].behavior", j))
					}
				}
			}
		}
		if r.Multicast != nil && (r.Multicast.Routing || r.Multicast.PIM != nil) {
			use("routing.multicast", "intent.routing.multicast")
		}
	}
	if s := in.Security; s != nil {
		if len(s.ACLs) > 0 {
			use("host.acls", "intent.security.acls")
		}
		if len(s.ObjectGroups) > 0 {
			use("host.object_groups", "intent.security.object_groups")
		}
		if s.CoPP != nil {
			use("host.copp", "intent.security.copp")
		}
		if len(s.PKITrustpoints) > 0 {
			use("host.pki", "intent.security.pki_trustpoints")
		}
		if s.ZoneFirewall != nil {
			use("security.zone_firewall", "intent.security.zone_firewall")
		}
		if len(s.URPF) > 0 {
			use("security.urpf", "intent.security.urpf")
		}
	}
	if v := in.VPN; v != nil {
		if v.IKEv2 != nil {
			use("vpn.ikev2", "intent.vpn.ikev2")
		}
		if v.IPsec != nil {
			use("vpn.ipsec", "intent.vpn.ipsec")
		}
		if v.FlexVPN != nil {
			use("vpn.flexvpn", "intent.vpn.flexvpn")
		}
	}
	if n := in.NAT; n != nil && (len(n.Pools)+len(n.Dynamic)+len(n.Static) > 0) {
		use("nat", "intent.nat")
	}
	if s := in.Services; s != nil {
		if s.DHCPServer != nil {
			use("services.dhcp_server", "intent.services.dhcp_server")
		}
		if s.DHCPRelay != nil {
			use("host.dhcp_relay", "intent.services.dhcp_relay")
		}
		if s.NTP != nil {
			use("host.ntp", "intent.services.ntp")
		}
		if s.Syslog != nil {
			use("host.syslog", "intent.services.syslog")
		}
		if s.SNMP != nil {
			use("host.snmp", "intent.services.snmp")
		}
	}
	if q := in.QoS; q != nil && len(q.PolicyMaps) > 0 {
		use("qos", "intent.qos")
	}
	if v := in.Visibility; v != nil {
		if v.NetFlow != nil {
			use("visibility.netflow", "intent.visibility.netflow")
		}
		if v.SFlow != nil {
			use("visibility.sflow", "intent.visibility.sflow")
		}
		if len(v.SPAN) > 0 {
			use("visibility.span", "intent.visibility.span")
		}
		if v.Telemetry != nil && len(v.Telemetry.Subscriptions) > 0 {
			use("visibility.telemetry", "intent.visibility.telemetry")
		}
	}
	if nx := in.NXOS; nx != nil {
		if len(nx.Features) > 0 {
			use("nxos.features", "intent.nxos.features")
		}
		if nx.VPC != nil {
			use("nxos.vpc", "intent.nxos.vpc")
		}
		if nx.VXLANEVPN != nil {
			use("nxos.vxlan_evpn", "intent.nxos.vxlan_evpn")
		}
	}
	if n := in.Native; n != nil {
		if len(n.YANG) > 0 {
			use("native.yang", "intent.native.yang")
		}
		if len(n.NXAPI) > 0 {
			use("native.nxapi", "intent.native.nxapi")
		}
		if len(n.CLI) > 0 {
			use("native.cli", "intent.native.cli")
		}
	}
	return out
}
