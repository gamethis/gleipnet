// Package iosxe registers the Cisco IOS XE platform ("iosxe"). Import it for its side
// effect: import _ "github.com/gamethis/gleipnet/plugins/cisco/iosxe".
package iosxe

import (
	"embed"

	"github.com/gamethis/gleipnet/platform"
	"github.com/gamethis/gleipnet/plugins/cisco/internal/ciscoplat"
)

// Name is the platform value.
const Name = "iosxe"

//go:embed models/*.yaml
var models embed.FS

// Descriptor is what the validator knows about Cisco IOS XE.
func Descriptor() platform.Descriptor {
	d := ciscoplat.Descriptor(Name, "Cisco IOS XE", ciscoplat.XE, ciscoplat.IfXE, ciscoplat.Sub(models))
	d.BuiltinVRFs = []string{"Mgmt-vrf", "Mgmt-intf", "default"}
	// VLANs 1002-1005 are the legacy FDDI and Token Ring defaults.
	d.ReservedVLANs = []platform.VLANRange{{Low: 1002, High: 1005}}
	d.GoodInterfaceNames = []string{"GigabitEthernet1/0/1", "TenGigabitEthernet1/1/1", "Vlan10", "Port-channel1", "GigabitEthernet0/0/1.100", "Loopback0"}
	d.BadInterfaceNames = []string{"Ethernet1/1/1/1/x", "eth0", "ge-0/0/0", "Gi1/0/1"}
	return d
}

func init() { platform.Register(Descriptor()) }
