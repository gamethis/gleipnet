package main

import "strings"

// initialisms are spelled in capitals (or their usual mixed case) in Go names.
var initialisms = map[string]string{
	"aaa": "AAA", "acl": "ACL", "afi": "AFI", "asn": "ASN", "bfd": "BFD",
	"bgp": "BGP", "bps": "BPS", "cdp": "CDP", "cli": "CLI", "dhcp": "DHCP",
	"dn": "DN", "dns": "DNS", "dpd": "DPD", "eigrp": "EIGRP", "esp": "ESP",
	"gnmi": "GNMI", "http": "HTTP", "id": "ID", "igmp": "IGMP", "ikev2": "IKEv2",
	"ip": "IP", "ipv4": "IPv4", "ipv6": "IPv6", "isis": "ISIS", "lacp": "LACP",
	"lldp": "LLDP", "mac": "MAC", "med": "MED", "mpls": "MPLS", "ms": "MS",
	"mtu": "MTU", "nat": "NAT", "nbma": "NBMA", "nhrp": "NHRP", "nhs": "NHS",
	"ntp": "NTP", "nxapi": "NXAPI", "oid": "OID", "ospf": "OSPF", "pfs": "PFS",
	"pim": "PIM", "poe": "PoE", "pps": "PPS", "qos": "QoS", "rd": "RD",
	"rp": "RP", "sid": "SID", "sla": "SLA", "snmp": "SNMP", "ssh": "SSH",
	"stp": "STP", "tls": "TLS", "udld": "UDLD", "url": "URL", "vip": "VIP",
	"vlan": "VLAN", "vlans": "VLANs", "vpn": "VPN", "vrf": "VRF", "vrfs": "VRFs",
	"vtp": "VTP", "yang": "YANG",
}

// GoFieldName derives the Go field name from a snake_case proto field name.
func GoFieldName(proto string) string {
	var b strings.Builder
	for _, part := range strings.Split(proto, "_") {
		if part == "" {
			continue
		}
		if s, ok := initialisms[part]; ok {
			b.WriteString(s)
			continue
		}
		b.WriteString(strings.ToUpper(part[:1]) + part[1:])
	}
	return b.String()
}
