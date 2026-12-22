//go:build !gleip_custom || gleip_cisco

package main

// Cisco is in the default set (ADR-0019, ADR-0056).
import (
	_ "github.com/gamethis/gleipnet/plugins/cisco/ios"
	_ "github.com/gamethis/gleipnet/plugins/cisco/iosxe"
	_ "github.com/gamethis/gleipnet/plugins/cisco/iosxr"
	_ "github.com/gamethis/gleipnet/plugins/cisco/nxos"
)
