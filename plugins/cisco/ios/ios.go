// Package ios registers the Cisco IOS platform ("ios"). Import it for its side
// effect: import _ "github.com/gamethis/gleipnet/plugins/cisco/ios".
package ios

import (
	"embed"

	"github.com/gamethis/gleipnet/platform"
	"github.com/gamethis/gleipnet/plugins/cisco/internal/ciscoplat"
)

// Name is the platform value.
const Name = "ios"

//go:embed models/*.yaml
var models embed.FS

// Descriptor is what the validator knows about Cisco IOS.
func Descriptor() platform.Descriptor {
	d := ciscoplat.Descriptor(Name, "Cisco IOS", ciscoplat.IOS, ciscoplat.IfXE, ciscoplat.Sub(models))
	d.BuiltinVRFs = []string{"default"}
	// VLANs 1002-1005 are the legacy FDDI and Token Ring defaults.
	d.ReservedVLANs = []platform.VLANRange{{Low: 1002, High: 1005}}
	d.GoodInterfaceNames = []string{"GigabitEthernet0/1", "FastEthernet0/1", "Vlan1", "Port-channel1"}
	d.BadInterfaceNames = []string{"eth0", "ge-0/0/0", "Gi0/1"}
	return d
}

func init() { platform.Register(Descriptor()) }
