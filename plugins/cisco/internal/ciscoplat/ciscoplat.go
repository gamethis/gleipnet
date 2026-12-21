// Package ciscoplat holds what Cisco's four platforms share: the feature
// table, interface naming, transports and the scope full lockout check.
// Each platform package builds its Descriptor from it.
package ciscoplat

import (
	"io/fs"
	"regexp"

	"github.com/gamethis/gleipnet/platform"
)

// Platform bits.
const (
	XE = 1 << iota
	NX
	XR
	IOS
	all = XE | NX | XR | IOS
)

// features answers every core feature for every Cisco platform.
var features = map[string]int{
	"management.restconf":          XE,
	"management.netconf":           XE | NX | XR,
	"management.nxapi":             NX,
	"management.gnmi":              XE | NX | XR,
	"layer2.vlans":                 XE | NX | IOS,
	"layer2.vtp":                   XE | NX | IOS,
	"layer2.spanning_tree":         XE | NX | IOS,
	"layer2.dhcp_snooping":         XE | NX | IOS,
	"layer2.arp_inspection":        XE | NX | IOS,
	"layer2.ip_source_guard":       XE | NX | IOS,
	"layer2.private_vlan":          XE | NX | IOS,
	"stacking":                     XE | IOS,
	"stacking.stackwise_virtual":   XE,
	"interface.switchport":         XE | NX | IOS,
	"interface.poe":                XE | NX | IOS,
	"interface.dot1x":              XE | NX | IOS,
	"interface.port_security":      XE | NX | IOS,
	"interface.subinterface":       all,
	"fhrp.hsrp":                    all,
	"fhrp.vrrp":                    all,
	"tunnel.gre":                   all,
	"tunnel.ipsec-vti":             XE | XR | IOS,
	"tunnel.dmvpn":                 XE | IOS,
	"routing.vrf":                  all,
	"routing.ospf":                 all,
	"routing.ospfv3":               all,
	"routing.eigrp":                all,
	"routing.isis":                 all,
	"routing.bgp":                  all,
	"routing.bgp.evpn":             XE | NX | XR,
	"routing.pbr":                  all,
	"routing.ip_sla":               all,
	"routing.mpls":                 all,
	"routing.segment_routing":      XE | NX | XR,
	"routing.segment_routing.srv6": XR,
	"routing.segment_routing.srv6.static_sids": 0, // FRR only (ADR-0027)
	"routing.segment_routing.srv6.ua":          0,
	"routing.multicast":                        all,
	"security.zone_firewall":                   XE | IOS,
	"security.urpf":                            all,
	"vpn.ikev2":                                XE | XR | IOS,
	"vpn.ipsec":                                XE | XR | IOS,
	"vpn.flexvpn":                              XE | IOS,
	"nat":                                      all,
	"services.dhcp_server":                     XE | NX | IOS,
	"qos":                                      all,
	"visibility.netflow":                       all,
	"visibility.sflow":                         NX,
	"visibility.span":                          all,
	"visibility.telemetry":                     XE | NX | XR,
	"nxos.features":                            NX,
	"nxos.vpc":                                 NX,
	"nxos.vxlan_evpn":                          NX,
	"native.yang":                              XE | NX | XR,
	"native.nxapi":                             NX,
	"native.cli":                               all,

	// Cisco keeps these in its own config (ADR-0046).
	"host.aaa":           all,
	"host.ssh":           all,
	"host.http":          all,
	"host.lines":         all,
	"host.dns":           all,
	"host.clock":         all,
	"host.archive":       all,
	"host.lacp":          all,
	"host.lldp":          all,
	"host.cdp":           all,
	"host.mac_table":     all,
	"host.link":          all,
	"host.dhcp_client":   all,
	"host.channel_group": all,
	"host.interface_acl": all,
	"host.interface_qos": all,
	"host.storm_control": all,
	"host.udld":          all,
	"host.port_stp":      all,
	"host.dhcp_relay":    all,
	"host.ntp":           all,
	"host.syslog":        all,
	"host.snmp":          all,
	"host.acls":          all,
	"host.object_groups": all,
	"host.copp":          all,
	"host.pki":           all,
}

// Features answers every feature in the table for the platform bit.
func Features(bit int) map[string]bool {
	out := make(map[string]bool, len(features))
	for f, mask := range features {
		out[f] = mask&bit != 0
	}
	return out
}

var transports = map[string]int{
	"restconf":   XE,
	"netconf":    XE | NX | XR,
	"gnmi":       XE | NX | XR,
	"nxapi-rest": NX,
	"nxapi-cli":  NX,
	"sshcli":     all,
}

// Transports lists the transports of the platform bit, sorted.
func Transports(bit int) []string {
	var out []string
	for _, t := range []string{"gnmi", "netconf", "nxapi-cli", "nxapi-rest", "restconf", "sshcli"} {
		if transports[t]&bit != 0 {
			out = append(out, t)
		}
	}
	return out
}

// Interface name patterns.
var (
	IfXE = regexp.MustCompile(`^((GigabitEthernet|TenGigabitEthernet|TwentyFiveGigE|FortyGigabitEthernet|HundredGigE|FourHundredGigE|TwoGigabitEthernet|FiveGigabitEthernet|AppGigabitEthernet|FastEthernet|Ethernet)\d+(/\d+)*|(Vlan|Loopback|Tunnel|Port-channel|BDI|Dialer|Virtual-Template|Cellular|Null)\d+(/\d+)*)(\.\d+)?$`)
	IfNX = regexp.MustCompile(`(?i)^(ethernet\d+(/\d+){1,2}|mgmt\d+|loopback\d+|vlan\d+|port-channel\d+|nve\d+|tunnel\d+)(\.\d+)?$`)
	IfXR = regexp.MustCompile(`^((GigabitEthernet|TenGigE|TwentyFiveGigE|FortyGigE|FiftyGigE|HundredGigE|TwoHundredGigE|FourHundredGigE)\d+(/\d+){3}|MgmtEth\d+/(RS?P|RP)?\d+/CPU\d+/\d+|(Loopback|Bundle-Ether|BVI|tunnel-ip|tunnel-te|Null)\d+)(\.\d+)?$`)

	// Virtual matches logical interfaces on every Cisco platform: they are
	// never ports of a model profile.
	Virtual = regexp.MustCompile(`(?i)^(vlan|loopback|tunnel|port-channel|bdi|dialer|virtual-template|null|nve|bundle-ether|bvi|tunnel-ip|tunnel-te)\d`)
)

// Descriptor builds the shared part of a Cisco platform's descriptor.
func Descriptor(name, display string, bit int, ifName *regexp.Regexp, models fs.FS) platform.Descriptor {
	return platform.Descriptor{
		Name:             name,
		DisplayName:      display,
		Features:         Features(bit),
		InterfaceName:    ifName,
		VirtualInterface: Virtual,
		Transports:       Transports(bit),
		BuiltinVRFs:      []string{"default"},
		Lockout:          []string{platform.LockoutSSH, platform.LockoutUsers, platform.LockoutMgmtInterface},
		Models:           models,
	}
}

// Sub returns the models directory of an embedded file system.
func Sub(fsys fs.FS) fs.FS {
	sub, err := fs.Sub(fsys, "models")
	if err != nil {
		panic(err) // fs.Sub fails only on an invalid path name
	}
	return sub
}
