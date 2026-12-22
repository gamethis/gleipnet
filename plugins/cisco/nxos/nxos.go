// Package nxos registers the Cisco NX-OS platform ("nxos"). Import it for its side
// effect: import _ "github.com/gamethis/gleipnet/plugins/cisco/nxos".
package nxos

import (
	"embed"

	"github.com/gamethis/gleipnet/platform"
	"github.com/gamethis/gleipnet/plugins/cisco/internal/ciscoplat"
)

// Name is the platform value.
const Name = "nxos"

//go:embed models/*.yaml
var models embed.FS

// Descriptor is what the validator knows about Cisco NX-OS.
func Descriptor() platform.Descriptor {
	d := ciscoplat.Descriptor(Name, "Cisco NX-OS", ciscoplat.NX, ciscoplat.IfNX, ciscoplat.Sub(models))
	d.BuiltinVRFs = []string{"management", "default"}
	d.GoodInterfaceNames = []string{"Ethernet1/1", "ethernet1/1/1", "mgmt0", "loopback0", "Vlan10", "port-channel1", "nve1", "Ethernet1/1.10"}
	d.BadInterfaceNames = []string{"GigabitEthernet1/0/1", "eth0", "Ethernet1"}
	return d
}

func init() { platform.Register(Descriptor()) }
