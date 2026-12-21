package validate

import (
	"fmt"
	"strconv"

	"github.com/gamethis/gleipnet/spec"
)

// builtinVRFs are VRFs that exist on a platform without being configured.
var builtinVRFs = map[string][]string{
	"iosxe": {"Mgmt-vrf", "Mgmt-intf", "default"},
	"nxos":  {"management", "default"},
	"iosxr": {"Mgmt-intf", "default"},
	"ios":   {"default"},
	"frr":   {"default"},
}

type names map[string]bool

func (n names) add(vs ...string) {
	for _, v := range vs {
		n[v] = true
	}
}

// checkReferences reports names used but never defined in the device's intent.
func checkReferences(c *Context, i int, emit emitter) {
	d := c.Devices[i]
	in := d.Intent
	def := map[string]names{}
	get := func(kind string) names {
		if def[kind] == nil {
			def[kind] = names{}
		}
		return def[kind]
	}
	ref := func(kind, name, path string) {
		if name == "" || get(kind)[name] {
			return
		}
		emit(CodeUndefinedRef, SeverityError, path, "%s %q is not defined in this device's intent", kind, name)
	}

	get("vrf").add(builtinVRFs[d.Target.Platform]...)
	get("class").add("class-default")
	if r := in.Routing; r != nil {
		for _, v := range r.VRFs.Items {
			get("vrf").add(v.Name)
		}
		if b := r.BGP; b != nil {
			for _, g := range b.PeerGroups {
				get("peer group").add(g.Name)
			}
			for _, n := range b.Neighbors.Items {
				get("BGP neighbor").add(n.Address)
			}
		}
		if p := r.Policy; p != nil {
			for _, x := range p.PrefixLists {
				get("prefix list").add(x.Name)
			}
			for _, x := range p.CommunityLists {
				get("community list").add(x.Name)
			}
			for _, x := range p.ASPathLists {
				get("AS-path list").add(x.Name)
			}
			for _, x := range p.RouteMaps {
				get("route map").add(x.Name)
			}
		}
		if t := r.FHRPTracking; t != nil {
			for _, s := range t.IPSLA {
				get("IP SLA").add(strconv.Itoa(s.ID))
			}
			for _, o := range t.Track {
				get("track object").add(strconv.Itoa(o.ID))
			}
		}
	}
	if s := in.Security; s != nil {
		for _, a := range s.ACLs {
			get("ACL").add(a.Name)
		}
		for _, t := range s.PKITrustpoints {
			get("trustpoint").add(t.Name)
		}
		if z := s.ZoneFirewall; z != nil {
			get("zone").add(z.Zones...)
			for _, p := range z.Policies {
				get("zone policy").add(p.Name)
			}
		}
	}
	if v := in.VPN; v != nil {
		if k := v.IKEv2; k != nil {
			for _, x := range k.Proposals {
				get("IKEv2 proposal").add(x.Name)
			}
			for _, x := range k.Keyrings {
				get("IKEv2 keyring").add(x.Name)
			}
			for _, x := range k.Profiles {
				get("IKEv2 profile").add(x.Name)
			}
		}
		if ip := v.IPsec; ip != nil {
			for _, x := range ip.TransformSets {
				get("transform set").add(x.Name)
			}
			for _, x := range ip.Profiles {
				get("IPsec profile").add(x.Name)
			}
		}
	}
	if n := in.NAT; n != nil {
		for _, p := range n.Pools {
			get("NAT pool").add(p.Name)
		}
	}
	if q := in.QoS; q != nil {
		for _, x := range q.ClassMaps {
			get("class").add(x.Name)
		}
		for _, x := range q.PolicyMaps {
			get("policy map").add(x.Name)
		}
	}
	if s := in.Services; s != nil {
		if s.NTP != nil {
			for _, k := range s.NTP.Keys {
				get("NTP key").add(strconv.Itoa(k.ID))
			}
		}
		if s.SNMP != nil {
			for _, v := range s.SNMP.Views {
				get("SNMP view").add(v.Name)
			}
			for _, g := range s.SNMP.V3Groups {
				get("SNMP group").add(g.Name)
			}
		}
	}
	if a := in.AAA; a != nil {
		for _, set := range []*spec.ServerSet{a.TACACS, a.RADIUS} {
			if set != nil {
				for _, sv := range set.Servers.Items {
					get("AAA server").add(sv.Name)
				}
			}
		}
	}
	if v := in.Visibility; v != nil && v.NetFlow != nil {
		for _, x := range v.NetFlow.Records {
			get("flow record").add(x.Name)
		}
		for _, x := range v.NetFlow.Exporters {
			get("flow exporter").add(x.Name)
		}
	}

	var srv6 *spec.SRv6
	if r := in.Routing; r != nil && r.SegmentRouting != nil {
		srv6 = r.SegmentRouting.SRv6
	}
	if srv6 != nil {
		for _, l := range srv6.Locators {
			get("SRv6 locator").add(l.Name)
		}
	}

	// ---- uses ----
	if srv6 != nil {
		for j, x := range srv6.StaticSIDs {
			p := fmt.Sprintf("intent.routing.segment_routing.srv6.static_sids[%d]", j)
			ref("SRv6 locator", x.Locator, p+".locator")
			ref("vrf", x.VRF, p+".vrf")
		}
	}
	for j, ifc := range in.Interfaces.Items {
		p := fmt.Sprintf("intent.interfaces[%d]", j)
		ref("vrf", ifc.VRF, p+".vrf")
		ref("ACL", ifc.ACLIn, p+".acl_in")
		ref("ACL", ifc.ACLOut, p+".acl_out")
		if ifc.QoS != nil {
			ref("policy map", ifc.QoS.ServicePolicyIn, p+".qos.service_policy_in")
			ref("policy map", ifc.QoS.ServicePolicyOut, p+".qos.service_policy_out")
		}
		if t := ifc.Tunnel; t != nil {
			ref("IPsec profile", t.IPsecProfile, p+".tunnel.ipsec_profile")
			ref("vrf", t.VRF, p+".tunnel.vrf")
		}
		for k, g := range append(append([]spec.FHRPGroup{}, ifc.HSRP...), ifc.VRRP...) {
			for _, tr := range g.Track {
				ref("track object", strconv.Itoa(tr.Object), fmt.Sprintf("%s.fhrp[%d].track", p, k))
			}
		}
	}
	if m := in.Management; m != nil {
		if m.Lines != nil {
			for j, l := range m.Lines.VTY {
				ref("ACL", l.AccessClassIn, fmt.Sprintf("intent.management.lines.vty[%d].access_class_in", j))
			}
		}
		if m.GNMI != nil {
			ref("trustpoint", m.GNMI.Trustpoint, "intent.management.gnmi.trustpoint")
		}
	}
	if a := in.AAA; a != nil {
		for name, set := range map[string]*spec.ServerSet{"tacacs": a.TACACS, "radius": a.RADIUS} {
			if set == nil {
				continue
			}
			for j, g := range set.Groups {
				for _, s := range g.Servers {
					ref("AAA server", s, fmt.Sprintf("intent.aaa.%s.groups[%d].servers", name, j))
				}
				ref("vrf", g.VRF, fmt.Sprintf("intent.aaa.%s.groups[%d].vrf", name, j))
			}
		}
	}
	if r := in.Routing; r != nil {
		for j, sr := range r.StaticRoutes.Items {
			p := fmt.Sprintf("intent.routing.static_routes[%d]", j)
			ref("vrf", sr.VRF, p+".vrf")
			if sr.Track != 0 {
				ref("track object", strconv.Itoa(sr.Track), p+".track")
			}
		}
		for _, list := range []struct {
			name  string
			procs []spec.OSPF
		}{{"ospf", r.OSPF}, {"ospfv3", r.OSPFv3}} {
			for j, o := range list.procs {
				p := fmt.Sprintf("intent.routing.%s[%d]", list.name, j)
				ref("vrf", o.VRF, p+".vrf")
				for k, rd := range o.Redistribute {
					ref("route map", rd.RouteMap, fmt.Sprintf("%s.redistribute[%d].route_map", p, k))
				}
			}
		}
		if b := r.BGP; b != nil {
			for j, n := range b.Neighbors.Items {
				p := fmt.Sprintf("intent.routing.bgp.neighbors[%d]", j)
				ref("peer group", n.PeerGroup, p+".peer_group")
				ref("vrf", n.VRF, p+".vrf")
			}
			for j, af := range b.AddressFamilies {
				p := fmt.Sprintf("intent.routing.bgp.address_families[%d]", j)
				ref("vrf", af.VRF, p+".vrf")
				for k, rd := range af.Redistribute {
					ref("route map", rd.RouteMap, fmt.Sprintf("%s.redistribute[%d].route_map", p, k))
				}
				for k, n := range af.Neighbors {
					np := fmt.Sprintf("%s.neighbors[%d]", p, k)
					ref("BGP neighbor", n.Address, np+".address")
					ref("route map", n.RouteMapIn, np+".route_map_in")
					ref("route map", n.RouteMapOut, np+".route_map_out")
					ref("prefix list", n.PrefixListIn, np+".prefix_list_in")
					ref("prefix list", n.PrefixListOut, np+".prefix_list_out")
				}
			}
		}
		if pol := r.Policy; pol != nil {
			check := func(p string, m *spec.RouteMapMatch) {
				if m == nil {
					return
				}
				ref("prefix list", m.PrefixList, p+".match.prefix_list")
				ref("community list", m.CommunityList, p+".match.community_list")
				ref("AS-path list", m.ASPathList, p+".match.as_path_list")
				ref("ACL", m.ACL, p+".match.acl")
			}
			for j, rm := range pol.RouteMaps {
				for k, e := range rm.Entries {
					check(fmt.Sprintf("intent.routing.policy.route_maps[%d].entries[%d]", j, k), e.Match)
				}
			}
			for j, pb := range pol.PBR {
				for k, e := range pb.Entries {
					check(fmt.Sprintf("intent.routing.policy.pbr[%d].entries[%d]", j, k), e.Match)
				}
			}
		}
		if t := r.FHRPTracking; t != nil {
			for j, o := range t.Track {
				if o.Type == "ip-sla" {
					ref("IP SLA", strconv.Itoa(o.SLA), fmt.Sprintf("intent.routing.fhrp_tracking.track[%d].sla", j))
				}
			}
		}
	}
	if s := in.Security; s != nil && s.ZoneFirewall != nil {
		z := s.ZoneFirewall
		for j, m := range z.ZoneMembers {
			ref("zone", m.Zone, fmt.Sprintf("intent.security.zone_firewall.zone_members[%d].zone", j))
		}
		for j, zp := range z.ZonePairs {
			p := fmt.Sprintf("intent.security.zone_firewall.zone_pairs[%d]", j)
			ref("zone", zp.Source, p+".source")
			ref("zone", zp.Destination, p+".destination")
			ref("zone policy", zp.Policy, p+".policy")
		}
	}
	if v := in.VPN; v != nil {
		if k := v.IKEv2; k != nil {
			for j, pol := range k.Policies {
				for _, pr := range pol.Proposals {
					ref("IKEv2 proposal", pr, fmt.Sprintf("intent.vpn.ikev2.policies[%d].proposals", j))
				}
			}
			for j, pr := range k.Profiles {
				p := fmt.Sprintf("intent.vpn.ikev2.profiles[%d]", j)
				ref("IKEv2 keyring", pr.Keyring, p+".keyring")
				ref("trustpoint", pr.Trustpoint, p+".trustpoint")
			}
		}
		if ip := v.IPsec; ip != nil {
			for j, pr := range ip.Profiles {
				p := fmt.Sprintf("intent.vpn.ipsec.profiles[%d]", j)
				for _, ts := range pr.TransformSets {
					ref("transform set", ts, p+".transform_sets")
				}
				ref("IKEv2 profile", pr.IKEv2Profile, p+".ikev2_profile")
			}
			for j, cm := range ip.CryptoMaps {
				p := fmt.Sprintf("intent.vpn.ipsec.crypto_maps[%d]", j)
				ref("ACL", cm.ACL, p+".acl")
				for _, ts := range cm.TransformSets {
					ref("transform set", ts, p+".transform_sets")
				}
				ref("IKEv2 profile", cm.IKEv2Profile, p+".ikev2_profile")
			}
		}
		if fv := v.FlexVPN; fv != nil {
			ref("IKEv2 profile", fv.IKEv2Profile, "intent.vpn.flexvpn.ikev2_profile")
		}
	}
	if n := in.NAT; n != nil {
		for j, dn := range n.Dynamic {
			p := fmt.Sprintf("intent.nat.dynamic[%d]", j)
			ref("ACL", dn.ACL, p+".acl")
			ref("NAT pool", dn.Pool, p+".pool")
			ref("route map", dn.RouteMap, p+".route_map")
			ref("vrf", dn.VRF, p+".vrf")
		}
		for j, sn := range n.Static {
			ref("vrf", sn.VRF, fmt.Sprintf("intent.nat.static[%d].vrf", j))
		}
	}
	if q := in.QoS; q != nil {
		for j, pm := range q.PolicyMaps {
			for k, cl := range pm.Classes {
				ref("class", cl.Class, fmt.Sprintf("intent.qos.policy_maps[%d].classes[%d].class", j, k))
			}
		}
		for j, cm := range q.ClassMaps {
			for k, m := range append(append([]spec.ClassMatch{}, cm.MatchAny...), cm.MatchAll...) {
				ref("ACL", m.ACL, fmt.Sprintf("intent.qos.class_maps[%d].match[%d].acl", j, k))
			}
		}
	}
	if s := in.Services; s != nil {
		if s.NTP != nil {
			ref("vrf", s.NTP.VRF, "intent.services.ntp.vrf")
			for j, sv := range s.NTP.Servers.Items {
				if sv.Key != 0 {
					ref("NTP key", strconv.Itoa(sv.Key), fmt.Sprintf("intent.services.ntp.servers[%d].key", j))
				}
				ref("vrf", sv.VRF, fmt.Sprintf("intent.services.ntp.servers[%d].vrf", j))
			}
		}
		if s.Syslog != nil {
			for j, h := range s.Syslog.Hosts.Items {
				ref("vrf", h.VRF, fmt.Sprintf("intent.services.syslog.hosts[%d].vrf", j))
			}
		}
		if sn := s.SNMP; sn != nil {
			for j, cm := range sn.Communities {
				ref("ACL", cm.ACL, fmt.Sprintf("intent.services.snmp.communities[%d].acl", j))
			}
			for j, g := range sn.V3Groups {
				ref("SNMP view", g.ReadView, fmt.Sprintf("intent.services.snmp.v3_groups[%d].read_view", j))
				ref("SNMP view", g.WriteView, fmt.Sprintf("intent.services.snmp.v3_groups[%d].write_view", j))
			}
			for j, u := range sn.V3Users.Items {
				ref("SNMP group", u.Group, fmt.Sprintf("intent.services.snmp.v3_users[%d].group", j))
			}
		}
	}
	if v := in.Visibility; v != nil && v.NetFlow != nil {
		for j, m := range v.NetFlow.Monitors {
			p := fmt.Sprintf("intent.visibility.netflow.monitors[%d]", j)
			ref("flow record", m.Record, p+".record")
			for _, e := range m.Exporters {
				ref("flow exporter", e, p+".exporters")
			}
		}
		for j, e := range v.NetFlow.Exporters {
			ref("vrf", e.VRF, fmt.Sprintf("intent.visibility.netflow.exporters[%d].vrf", j))
		}
	}
	if nx := in.NXOS; nx != nil && nx.VPC != nil {
		ref("vrf", nx.VPC.KeepaliveVRF, "intent.nxos.vpc.keepalive_vrf")
	}
}
