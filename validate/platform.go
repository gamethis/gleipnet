package validate

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Platforms.
const (
	PlatformIOSXE = "iosxe"
	PlatformNXOS  = "nxos"
	PlatformIOSXR = "iosxr"
	PlatformIOS   = "ios"
	PlatformFRR   = "frr"
)

const (
	xe = 1 << iota
	nx
	xr
	ios
	frr
	cisco = xe | nx | xr | ios
	all   = cisco | frr
)

var platformBit = map[string]int{PlatformIOSXE: xe, PlatformNXOS: nx, PlatformIOSXR: xr, PlatformIOS: ios, PlatformFRR: frr}

// featurePlatforms is the platform registry: which platforms can run each
// feature at all. Model profiles narrow it further per SKU.
var featurePlatforms = map[string]int{
	"management.restconf":        xe,
	"management.netconf":         xe | nx | xr,
	"management.nxapi":           nx,
	"management.gnmi":            xe | nx | xr,
	"layer2.vlans":               xe | nx | ios,
	"layer2.vtp":                 xe | nx | ios,
	"layer2.spanning_tree":       xe | nx | ios,
	"layer2.dhcp_snooping":       xe | nx | ios,
	"layer2.arp_inspection":      xe | nx | ios,
	"layer2.ip_source_guard":     xe | nx | ios,
	"layer2.private_vlan":        xe | nx | ios,
	"stacking":                   xe | ios,
	"stacking.stackwise_virtual": xe,
	"interface.switchport":       xe | nx | ios,
	"interface.poe":              xe | nx | ios,
	"interface.dot1x":            xe | nx | ios,
	"interface.port_security":    xe | nx | ios,
	"interface.subinterface":     all,
	"fhrp.hsrp":                  xe | nx | xr | ios,
	"fhrp.vrrp":                  all,
	"tunnel.gre":                 cisco,
	"tunnel.ipsec-vti":           xe | xr | ios,
	"tunnel.dmvpn":               xe | ios,
	"routing.vrf":                all,
	"routing.ospf":               all,
	"routing.ospfv3":             all,
	"routing.eigrp":              all,
	"routing.isis":               all,
	"routing.bgp":                all,
	"routing.bgp.evpn":           xe | nx | xr | frr,
	"routing.pbr":                all,
	"routing.ip_sla":             xe | nx | xr | ios,
	"routing.mpls":               all,
	"routing.segment_routing":    xe | nx | xr | frr,
	// SRv6 locators and encapsulation: FRR and IOS XR. Static SIDs are FRR's
	// static-sids (10.3+, uA 10.4+); IOS XR has no equivalent (ADR-0027).
	"routing.segment_routing.srv6":             xr | frr,
	"routing.segment_routing.srv6.static_sids": frr,
	"routing.segment_routing.srv6.ua":          frr,
	"routing.multicast":                        all,
	"security.zone_firewall":                   xe | ios,
	"security.urpf":                            cisco,
	"vpn.ikev2":                                xe | xr | ios,
	"vpn.ipsec":                                xe | xr | ios,
	"vpn.flexvpn":                              xe | ios,
	"nat":                                      cisco,
	"services.dhcp_server":                     xe | nx | ios,
	"qos":                                      cisco,
	"visibility.netflow":                       cisco,
	"visibility.sflow":                         nx,
	"visibility.span":                          cisco,
	"visibility.telemetry":                     xe | nx | xr,
	"nxos.features":                            nx,
	"nxos.vpc":                                 nx,
	"nxos.vxlan_evpn":                          nx,
	"native.yang":                              xe | nx | xr,
	"native.nxapi":                             nx,
	"native.cli":                               all,

	// host.* are settings Cisco keeps in its own config but a Linux host owns
	// outside FRR (ADR-0046). Model profiles never list them.
	"host.aaa":           cisco,
	"host.ssh":           cisco,
	"host.http":          cisco,
	"host.lines":         cisco,
	"host.dns":           cisco,
	"host.clock":         cisco,
	"host.archive":       cisco,
	"host.lacp":          cisco,
	"host.lldp":          cisco,
	"host.cdp":           cisco,
	"host.mac_table":     cisco,
	"host.link":          cisco,
	"host.dhcp_client":   cisco,
	"host.channel_group": cisco,
	"host.interface_acl": cisco,
	"host.interface_qos": cisco,
	"host.storm_control": cisco,
	"host.udld":          cisco,
	"host.port_stp":      cisco,
	"host.dhcp_relay":    cisco,
	"host.ntp":           cisco,
	"host.syslog":        cisco,
	"host.snmp":          cisco,
	"host.acls":          cisco,
	"host.object_groups": cisco,
	"host.copp":          cisco,
	"host.pki":           cisco,
}

// FeatureNames lists every feature name the registry knows, sorted.
func FeatureNames() []string {
	out := make([]string, 0, len(featurePlatforms))
	for f := range featurePlatforms {
		out = append(out, f)
	}
	sort.Strings(out)
	return out
}

var transports = map[string]int{
	"restconf":   xe,
	"netconf":    xe | nx | xr,
	"gnmi":       xe | nx | xr,
	"nxapi-rest": nx,
	"nxapi-cli":  nx,
	"sshcli":     cisco,
	"vtysh":      frr,
}

var (
	ifXE = regexp.MustCompile(`^((GigabitEthernet|TenGigabitEthernet|TwentyFiveGigE|FortyGigabitEthernet|HundredGigE|FourHundredGigE|TwoGigabitEthernet|FiveGigabitEthernet|AppGigabitEthernet|FastEthernet|Ethernet)\d+(/\d+)*|(Vlan|Loopback|Tunnel|Port-channel|BDI|Dialer|Virtual-Template|Cellular|Null)\d+(/\d+)*)(\.\d+)?$`)
	ifNX = regexp.MustCompile(`(?i)^(ethernet\d+(/\d+){1,2}|mgmt\d+|loopback\d+|vlan\d+|port-channel\d+|nve\d+|tunnel\d+)(\.\d+)?$`)
	// ifFRR is a Linux interface name: at most 15 characters, no "/" or spaces.
	ifFRR = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_.:-]{0,14}$`)
	ifXR  = regexp.MustCompile(`^((GigabitEthernet|TenGigE|TwentyFiveGigE|FortyGigE|FiftyGigE|HundredGigE|TwoHundredGigE|FourHundredGigE)\d+(/\d+){3}|MgmtEth\d+/(RS?P|RP)?\d+/CPU\d+/\d+|(Loopback|Bundle-Ether|BVI|tunnel-ip|tunnel-te|Null)\d+)(\.\d+)?$`)
)

var ifPatterns = map[string]*regexp.Regexp{PlatformIOSXE: ifXE, PlatformIOS: ifXE, PlatformNXOS: ifNX, PlatformIOSXR: ifXR, PlatformFRR: ifFRR}

// ValidInterfaceName reports whether name is a valid interface name on platform.
func ValidInterfaceName(platform, name string) bool {
	re, ok := ifPatterns[platform]
	return ok && re.MatchString(name)
}

// checkPlatform applies the platform registry, interface naming and transports.
func checkPlatform(c *Context, i int, emit emitter) {
	d := c.Devices[i]
	plat := d.Target.Platform
	bit := platformBit[plat]

	if d.Target.Mode == "controller" {
		emit(CodeControllerMode, SeverityError, "target.mode",
			"controller-mode devices are configured only through SD-WAN Manager; Gleipnet manages autonomous mode only")
	}
	reported := map[string]bool{}
	for _, u := range Features(d) {
		allowed, known := featurePlatforms[u.Feature]
		if !known || allowed&bit != 0 || reported[u.Feature] {
			continue
		}
		reported[u.Feature] = true
		emit(CodePlatformFeature, SeverityError, u.Path, "%s is not available on %s (available on: %s)",
			u.Feature, plat, platformList(allowed))
	}
	for j, ifc := range d.Intent.Interfaces.Items {
		if !ValidInterfaceName(plat, ifc.Name) {
			emit(CodeInterfaceName, SeverityError, fmt.Sprintf("intent.interfaces[%d].name", j),
				"%q is not a valid %s interface name", ifc.Name, plat)
		}
	}
	for j, t := range d.Target.TransportPreference {
		if transports[t]&bit == 0 {
			emit(CodeTransport, SeverityError, fmt.Sprintf("target.transport_preference[%d]", j),
				"transport %s is not available on %s", t, plat)
		}
	}
}

func platformList(mask int) string {
	var out []string
	for _, p := range []string{PlatformIOSXE, PlatformNXOS, PlatformIOSXR, PlatformIOS, PlatformFRR} {
		if mask&platformBit[p] != 0 {
			out = append(out, p)
		}
	}
	return strings.Join(out, ", ")
}
