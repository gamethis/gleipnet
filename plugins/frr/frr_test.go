package frr

import (
	"testing"

	"github.com/gamethis/gleipnet/platform/platformtest"
)

func TestConformance(t *testing.T) { platformtest.Run(t, Name) }

func TestVirtualInterfaces(t *testing.T) {
	d := Descriptor()
	for _, n := range []string{"lo", "lo1", "bond0", "br0", "vrf-blue", "vlan100", "tun0", "gre1", "vxlan10", "veth0", "dummy0", "vlan.10"} {
		if !d.VirtualInterface.MatchString(n) {
			t.Errorf("%s must be virtual", n)
		}
	}
	for _, n := range []string{"eth0", "enp3s0f1", "ens1", "eno1", "swp1", "local1", "greth0", "bridge"} {
		if d.VirtualInterface.MatchString(n) {
			t.Errorf("%s must be a port", n)
		}
	}
}
