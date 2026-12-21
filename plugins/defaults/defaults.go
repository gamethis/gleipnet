// Package defaults registers the default vendor set: every in-tree vendor
// whose platform ADR is Accepted (ADR-0056 section 4), today Cisco and FRR.
// Import it for its side effect:
//
//	import _ "github.com/gamethis/gleipnet/plugins/defaults"
package defaults

import (
	// Cisco (ADR-0019).
	_ "github.com/gamethis/gleipnet/plugins/cisco/ios"
	_ "github.com/gamethis/gleipnet/plugins/cisco/iosxe"
	_ "github.com/gamethis/gleipnet/plugins/cisco/iosxr"
	_ "github.com/gamethis/gleipnet/plugins/cisco/nxos"
	// FRR (ADR-0046).
	_ "github.com/gamethis/gleipnet/plugins/frr"
)
