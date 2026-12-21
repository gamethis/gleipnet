// Package fakeplatform builds test platforms for the core's own tests, so
// they need no real vendor plugin (ADR-0056 section 8). It imports only
// platform.
package fakeplatform

import (
	"regexp"

	"github.com/gamethis/gleipnet/platform"
)

// New returns a descriptor named name that can run every core feature,
// accepts any interface name without spaces and offers the transport
// sshcli. Change its fields to model a narrower platform.
func New(name string) platform.Descriptor {
	features := map[string]bool{}
	for _, f := range platform.FeatureNames() {
		features[f] = true
	}
	return platform.Descriptor{
		Name:               name,
		DisplayName:        "Fake " + name,
		Features:           features,
		InterfaceName:      regexp.MustCompile(`^\S+$`),
		GoodInterfaceNames: []string{"if0", "Port1/0/1"},
		BadInterfaceNames:  []string{"if 0", ""},
		Transports:         []string{"sshcli"},
		BuiltinVRFs:        []string{"default"},
	}
}
