package validate

import (
	"fmt"
	"net/netip"

	"github.com/gamethis/gleipnet/spec"
)

type ifAddr struct {
	dev  int // index into Context.Devices
	name string
	pfx  netip.Prefix
	path string
	vrf  string
}

// checkCrossDevice compares devices with each other.
func checkCrossDevice(c *Context) []Issue {
	var out []Issue
	emit := func(dev int, code string, sev Severity, path, format string, args ...any) {
		if !c.InScope(dev) {
			return // other regions are reported by their own validators
		}
		d := c.Devices[dev]
		out = append(out, Issue{Code: code, Severity: sev, Device: d.Target.Device,
			Path: devPath(d.Index, path), Message: fmt.Sprintf(format, args...)})
	}
	type firstSeen struct {
		dev  int
		name string
	}
	unique := func(code, what, path string, key func(d spec.ResolvedDevice) string) {
		seen := map[string]firstSeen{}
		for i, d := range c.Devices {
			k := key(d)
			if k == "" {
				continue
			}
			if f, ok := seen[k]; ok {
				emit(i, code, SeverityError, path, "%s %q is also used by %s", what, k, f.name)
				continue
			}
			seen[k] = firstSeen{i, d.Target.Device}
		}
	}
	unique(CodeDupDevice, "device name", "target.device", func(d spec.ResolvedDevice) string { return d.Target.Device })
	unique(CodeDupMgmt, "management address", "target.mgmt_address", func(d spec.ResolvedDevice) string { return d.Target.MgmtAddress })
	unique(CodeDupHostname, "hostname", "intent.system.hostname", func(d spec.ResolvedDevice) string {
		if d.Intent.System == nil {
			return ""
		}
		return d.Intent.System.Hostname
	})
	unique(CodeDupRouterID, "BGP router ID", "intent.routing.bgp.router_id", func(d spec.ResolvedDevice) string {
		if d.Intent.Routing == nil || d.Intent.Routing.BGP == nil {
			return ""
		}
		return d.Intent.Routing.BGP.RouterID
	})

	// Interface addresses across devices.
	var addrs []ifAddr
	owner := map[netip.Addr]int{}
	for i, d := range c.Devices {
		for j, ifc := range d.Intent.Interfaces.Items {
			if ifc.IPv4 == nil {
				continue
			}
			p, err := netip.ParsePrefix(ifc.IPv4.Address)
			if err != nil {
				continue
			}
			a := ifAddr{i, ifc.Name, p, fmt.Sprintf("intent.interfaces[%d].ipv4.address", j), ifc.VRF}
			addrs = append(addrs, a)
			if prev, ok := owner[p.Addr()]; ok && prev != i {
				emit(i, CodeDupAddress, SeverityError, a.path, "address %s is also configured on %s",
					p.Addr(), c.Devices[prev].Target.Device)
				continue
			}
			owner[p.Addr()] = i
		}
	}
	// Point-to-point links: both ends in the same subnet must agree on its length.
	for x := 0; x < len(addrs); x++ {
		for y := x + 1; y < len(addrs); y++ {
			a, b := addrs[x], addrs[y]
			if a.dev == b.dev || a.vrf != b.vrf || a.pfx.Bits() == b.pfx.Bits() {
				continue
			}
			if a.pfx.Bits() < 30 && b.pfx.Bits() < 30 {
				continue
			}
			if a.pfx.Masked().Contains(b.pfx.Addr()) || b.pfx.Masked().Contains(a.pfx.Addr()) {
				emit(b.dev, CodeLinkMismatch, SeverityError, b.path, "%s %s and %s %s %s look like two ends of one link but use different prefix lengths",
					c.Devices[b.dev].Target.Device, b.pfx, c.Devices[a.dev].Target.Device, a.name, a.pfx)
			}
		}
	}

	// BGP sessions between devices in the set.
	asn := map[int]int64{}
	for i, d := range c.Devices {
		if d.Intent.Routing != nil && d.Intent.Routing.BGP != nil {
			asn[i] = d.Intent.Routing.BGP.ASN
		}
	}
	addrsOf := func(dev int) []netip.Addr {
		var as []netip.Addr
		for _, a := range addrs {
			if a.dev == dev {
				as = append(as, a.pfx.Addr())
			}
		}
		return as
	}
	for i, d := range c.Devices {
		myASN, ok := asn[i]
		if !ok {
			continue
		}
		b := d.Intent.Routing.BGP
		pg := map[string]int64{}
		for _, g := range b.PeerGroups {
			pg[g.Name] = g.RemoteAS
		}
		for j, n := range b.Neighbors.Items {
			na, err := netip.ParseAddr(n.Address)
			if err != nil {
				continue
			}
			peer, found := owner[na]
			if !found || peer == i {
				continue
			}
			remoteAS := n.RemoteAS
			if remoteAS == 0 {
				remoteAS = pg[n.PeerGroup]
			}
			path := fmt.Sprintf("intent.routing.bgp.neighbors[%d]", j)
			peerASN, peerHasBGP := asn[peer]
			peerName := c.Devices[peer].Target.Device
			if !peerHasBGP {
				emit(i, CodeBGPNotReciprocal, SeverityWarning, path, "neighbor %s is on %s, which has no BGP configured", n.Address, peerName)
				continue
			}
			if remoteAS != 0 && remoteAS != peerASN {
				emit(i, CodeBGPRemoteAS, SeverityError, path+".remote_as", "remote_as %d but %s runs ASN %d", remoteAS, peerName, peerASN)
				continue
			}
			back := false
			for _, pn := range c.Devices[peer].Intent.Routing.BGP.Neighbors.Items {
				pa, err := netip.ParseAddr(pn.Address)
				if err != nil {
					continue
				}
				for _, mine := range addrsOf(i) {
					if pa == mine {
						back = true
					}
				}
			}
			if !back {
				emit(i, CodeBGPNotReciprocal, SeverityWarning, path, "%s has no BGP neighbor pointing back at %s (ASN %d)", peerName, d.Target.Device, myASN)
			}
		}
	}

	// Point-to-point tunnels between devices in the set.
	for i, d := range c.Devices {
		for j, ifc := range d.Intent.Interfaces.Items {
			t := ifc.Tunnel
			if t == nil || t.Destination == "" {
				continue
			}
			da, err := netip.ParseAddr(t.Destination)
			if err != nil {
				continue
			}
			peer, found := owner[da]
			if !found || peer == i {
				continue
			}
			mine := addrsOf(i)
			back := false
			for _, pifc := range c.Devices[peer].Intent.Interfaces.Items {
				if pifc.Tunnel == nil {
					continue
				}
				pd, err := netip.ParseAddr(pifc.Tunnel.Destination)
				if err != nil {
					continue
				}
				for _, m := range mine {
					if m == pd {
						back = true
					}
				}
			}
			if !back {
				emit(i, CodeTunnelPeer, SeverityWarning, fmt.Sprintf("intent.interfaces[%d].tunnel.destination", j),
					"%s points at %s, which has no tunnel back to this device", ifc.Name, c.Devices[peer].Target.Device)
			}
		}
	}
	return out
}
