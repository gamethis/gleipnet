// Package frr registers the FRR platform ("frr", ADR-0046): routing
// configuration only, on a Linux host. Import it for its side effect:
// import _ "github.com/gamethis/gleipnet/plugins/frr".
package frr

import (
	"embed"
	"io/fs"
	"regexp"

	"github.com/gamethis/gleipnet/platform"
)

// Name is the platform value.
const Name = "frr"

//go:embed models/*.yaml
var models embed.FS

// supported lists the core features FRR runs. Every other core feature is
// answered "not supported": the host owns it, or FRR has no equivalent.
var supported = map[string]bool{
	"interface.subinterface":       true,
	"fhrp.vrrp":                    true,
	"routing.vrf":                  true,
	"routing.ospf":                 true,
	"routing.ospfv3":               true,
	"routing.eigrp":                true,
	"routing.isis":                 true,
	"routing.bgp":                  true,
	"routing.bgp.evpn":             true,
	"routing.pbr":                  true,
	"routing.mpls":                 true,
	"routing.segment_routing":      true,
	"routing.segment_routing.srv6": true,
	"routing.segment_routing.srv6.static_sids": true, // static-sids, 10.3+ (ADR-0027)
	"routing.segment_routing.srv6.ua":          true, // uA, 10.4+
	"routing.multicast":                        true,
	"native.cli":                               true,
}

// ifName is a Linux interface name: at most 15 characters, no "/" or spaces.
var ifName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_.:-]{0,14}$`)

// virtual matches Linux logical interfaces: loopback, VLAN, bond, bridge,
// VRF, tunnels and VXLAN. They are never ports of a model profile.
// Each prefix is followed by a digit, "-" or ".", so "local1" or "greth0"
// stay ports.
var virtual = regexp.MustCompile(`(?i)^(lo$|(lo|loopback|vlan|bond|br|vrf|dummy|tun|tunnel|gre|vxlan|veth)[0-9.-])`)

// Descriptor is what the validator knows about FRR.
func Descriptor() platform.Descriptor {
	for f := range supported {
		if !platform.IsFeature(f) {
			panic("frr answers unknown feature " + f)
		}
	}
	features := map[string]bool{}
	for _, f := range platform.FeatureNames() {
		features[f] = supported[f]
	}
	sub, err := fs.Sub(models, "models")
	if err != nil {
		panic(err) // fs.Sub fails only on an invalid path name
	}
	return platform.Descriptor{
		Name:               Name,
		DisplayName:        "FRR",
		Features:           features,
		InterfaceName:      ifName,
		VirtualInterface:   virtual,
		GoodInterfaceNames: []string{"eth0", "swp1", "bond0.100", "lo", "vrf-blue", "enp3s0f1"},
		BadInterfaceNames:  []string{"GigabitEthernet0/0/1", "averyverylongname0", "1eth", "eth 0"},
		Transports:         []string{"vtysh"},
		BuiltinVRFs:        []string{"default"},
		// Scope full owns only frr.conf; SSH and users live on the host.
		HostOwnsAccess: true,
		Models:         sub,
	}
}

func init() { platform.Register(Descriptor()) }
