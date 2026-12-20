package validate

import (
	"fmt"
	"net/netip"
	"strings"

	"gleipnet.local/gleipnet/spec"
)

// checkSemantic applies cross-field rules within one device.
func checkSemantic(c *Context, i int, emit emitter) {
	d := c.Devices[i]
	in := d.Intent
	plat := d.Target.Platform

	if in.Layer2 != nil && (plat == "iosxe" || plat == "ios") {
		for j, v := range in.Layer2.VLANs.Items {
			if v.ID >= 1002 && v.ID <= 1005 {
				emit(CodeVLAN, SeverityError, fmt.Sprintf("intent.layer2.vlans[%d].id", j),
					"VLAN %d is reserved on %s", v.ID, plat)
			}
		}
	}

	type addr struct {
		pfx  netip.Prefix
		vrf  string
		path string
		name string
	}
	var addrs []addr
	for j, ifc := range in.Interfaces.Items {
		p := fmt.Sprintf("intent.interfaces[%d]", j)
		switchport := ifc.Mode == "access" || ifc.Mode == "trunk" || ifc.AccessVLAN != 0 ||
			len(ifc.TrunkVLANs) > 0 || ifc.VoiceVLAN != 0 || ifc.NativeVLAN != 0
		routed := ifc.Mode == "routed" || ifc.IPv4 != nil || ifc.IPv6 != nil || ifc.DHCPClient
		if switchport && routed {
			emit(CodeSwitchportRouted, SeverityError, p,
				"interface %s mixes switchport settings (mode/VLANs) with routed settings (IP address or mode routed)", ifc.Name)
		}
		if ifc.Mode == "access" && len(ifc.TrunkVLANs) > 0 {
			emit(CodeSwitchportRouted, SeverityError, p+".trunk_vlans", "trunk_vlans set on access-mode interface %s", ifc.Name)
		}
		if ifc.Mode == "trunk" && ifc.AccessVLAN != 0 {
			emit(CodeSwitchportRouted, SeverityError, p+".access_vlan", "access_vlan set on trunk-mode interface %s", ifc.Name)
		}

		var primary netip.Prefix
		if ifc.IPv4 != nil {
			for k, s := range append([]string{ifc.IPv4.Address}, ifc.IPv4.Secondary...) {
				pf, err := netip.ParsePrefix(s)
				if err != nil {
					continue // reported by checkFields
				}
				if k == 0 {
					primary = pf
				}
				addrs = append(addrs, addr{pf, ifc.VRF, p + ".ipv4", ifc.Name})
			}
		}
		for k, g := range append(append([]spec.FHRPGroup{}, ifc.HSRP...), ifc.VRRP...) {
			vip, err := netip.ParseAddr(g.VIP)
			if err != nil || !primary.IsValid() || !vip.Is4() {
				continue
			}
			if !primary.Masked().Contains(vip) {
				emit(CodeFHRPSubnet, SeverityError, fmt.Sprintf("%s.fhrp[%d].vip", p, k),
					"virtual IP %s is outside %s on %s", g.VIP, primary, ifc.Name)
			}
		}
		if t := ifc.Tunnel; t != nil {
			checkTunnel(t, p+".tunnel", ifc.Name, emit)
		}
	}

	for a := 0; a < len(addrs); a++ {
		for b := a + 1; b < len(addrs); b++ {
			x, y := addrs[a], addrs[b]
			if x.vrf != y.vrf || x.name == y.name {
				continue
			}
			if x.pfx.Masked().Overlaps(y.pfx.Masked()) && x.pfx.Bits() != 32 && y.pfx.Bits() != 32 {
				emit(CodeOverlap, SeverityError, y.path, "%s (%s) overlaps %s (%s) in VRF %q",
					y.name, y.pfx, x.name, x.pfx, vrfName(x.vrf))
			}
			if x.pfx.Addr() == y.pfx.Addr() {
				emit(CodeOverlap, SeverityError, y.path, "%s reuses address %s of %s", y.name, y.pfx.Addr(), x.name)
			}
		}
	}

	if r := in.Routing; r != nil && r.BGP != nil {
		checkBGP(r.BGP, emit)
	}

	// On FRR, scope full owns only frr.conf; SSH and users live on the host.
	if in.Scope == "full" && d.Target.Platform != PlatformFRR {
		var missing []string
		if in.Management == nil || in.Management.SSH == nil {
			missing = append(missing, "management.ssh")
		}
		if in.AAA == nil || in.AAA.Users.Len() == 0 {
			missing = append(missing, "aaa.users")
		}
		if !hasAddress(in, d.Target.MgmtAddress) {
			missing = append(missing, "an interface with mgmt_address "+d.Target.MgmtAddress)
		}
		if len(missing) > 0 {
			emit(CodeLockout, SeverityWarning, "intent.scope",
				"scope full removes everything not in this file, but it lacks %s; the executor could lock itself out",
				strings.Join(missing, ", "))
		}
	}

	if in.Native != nil && len(in.Native.CLI) > 0 {
		emit(CodeNativeCLI, SeverityWarning, "intent.native.cli",
			"raw CLI lines are compared against running-config text; idempotency is best-effort")
	}

	if fw := d.Firmware; fw != nil && d.Target.SoftwareVersion != "" {
		switch cmp := CompareVersions(fw.TargetVersion, d.Target.SoftwareVersion); {
		case cmp == 0:
			emit(CodeFirmware, SeverityWarning, "firmware.target_version",
				"target version %s is already running", fw.TargetVersion)
		case cmp < 0:
			emit(CodeFirmware, SeverityWarning, "firmware.target_version",
				"target version %s is older than running %s (downgrade)", fw.TargetVersion, d.Target.SoftwareVersion)
		}
	}
}

func vrfName(v string) string {
	if v == "" {
		return "default"
	}
	return v
}

func hasAddress(in spec.Intent, mgmt string) bool {
	a, err := netip.ParseAddr(mgmt)
	if err != nil {
		return false
	}
	for _, ifc := range in.Interfaces.Items {
		if ifc.IPv4 == nil {
			continue
		}
		if p, err := netip.ParsePrefix(ifc.IPv4.Address); err == nil && p.Addr() == a {
			return true
		}
	}
	return false
}

func checkTunnel(t *spec.Tunnel, path, name string, emit emitter) {
	switch t.Type {
	case "gre":
		if t.Destination == "" {
			emit(CodeTunnel, SeverityError, path+".destination", "GRE tunnel %s needs a destination", name)
		}
	case "ipsec-vti":
		if t.Destination == "" {
			emit(CodeTunnel, SeverityError, path+".destination", "IPsec VTI %s needs a destination", name)
		}
		if t.IPsecProfile == "" {
			emit(CodeTunnel, SeverityError, path+".ipsec_profile", "IPsec VTI %s needs an ipsec_profile", name)
		}
	case "dmvpn":
		if t.NHRP == nil {
			emit(CodeTunnel, SeverityError, path+".nhrp", "DMVPN tunnel %s needs nhrp settings", name)
		} else if t.NHRP.Role == "spoke" && len(t.NHRP.NHS) == 0 {
			emit(CodeTunnel, SeverityError, path+".nhrp.nhs", "DMVPN spoke %s needs at least one NHS", name)
		}
		if t.Destination != "" {
			emit(CodeTunnel, SeverityError, path+".destination", "DMVPN (mGRE) tunnel %s must not set a destination", name)
		}
	}
}

func checkBGP(b *spec.BGP, emit emitter) {
	if b.ASN < 1 || b.ASN > 4294967295 {
		emit(CodeBGP, SeverityError, "intent.routing.bgp.asn", "ASN %d out of range 1-4294967295", b.ASN)
	}
	pg := map[string]spec.PeerGroup{}
	for _, g := range b.PeerGroups {
		pg[g.Name] = g
	}
	for j, n := range b.Neighbors.Items {
		p := fmt.Sprintf("intent.routing.bgp.neighbors[%d]", j)
		if n.RemoteAS == 0 && (n.PeerGroup == "" || pg[n.PeerGroup].RemoteAS == 0) {
			emit(CodeBGP, SeverityError, p, "neighbor %s needs remote_as (directly or from its peer group)", n.Address)
		}
		if n.RemoteAS < 0 || n.RemoteAS > 4294967295 {
			emit(CodeBGP, SeverityError, p+".remote_as", "remote_as %d out of range", n.RemoteAS)
		}
	}
	if b.Timers != nil && b.Timers.HoldS != 0 && b.Timers.HoldS < 3*b.Timers.KeepaliveS {
		emit(CodeBGP, SeverityError, "intent.routing.bgp.timers", "hold time %ds must be at least 3x keepalive %ds",
			b.Timers.HoldS, b.Timers.KeepaliveS)
	}
}
