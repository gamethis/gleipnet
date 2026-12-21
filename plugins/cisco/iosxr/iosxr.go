// Package iosxr registers the Cisco IOS XR platform ("iosxr"). Import it for its side
// effect: import _ "github.com/gamethis/gleipnet/plugins/cisco/iosxr".
package iosxr

import (
	"embed"

	"github.com/gamethis/gleipnet/platform"
	"github.com/gamethis/gleipnet/plugins/cisco/internal/ciscoplat"
)

// Name is the platform value.
const Name = "iosxr"

//go:embed models/*.yaml
var models embed.FS

// Descriptor is what the validator knows about Cisco IOS XR.
func Descriptor() platform.Descriptor {
	d := ciscoplat.Descriptor(Name, "Cisco IOS XR", ciscoplat.XR, ciscoplat.IfXR, ciscoplat.Sub(models))
	d.BuiltinVRFs = []string{"Mgmt-intf", "default"}
	d.GoodInterfaceNames = []string{"GigabitEthernet0/0/0/0", "TenGigE0/0/0/1", "MgmtEth0/RSP0/CPU0/0", "Bundle-Ether10.100", "Loopback0", "tunnel-ip1"}
	d.BadInterfaceNames = []string{"GigabitEthernet1/0/1", "eth0", "Ethernet1/1"}
	return d
}

func init() { platform.Register(Descriptor()) }
