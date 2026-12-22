// Package platform is the registry of vendor platforms (ADR-0056). A vendor
// plugin describes each platform it provides in a Descriptor and calls
// Register from an init function. The validator reads only this registry:
// it holds no per-platform data of its own.
//
// A program selects platforms by importing their packages, for example
// github.com/gamethis/gleipnet/plugins/defaults. A config that names a
// known platform no package registered fails with CV3007.
//
// It depends only on the standard library and spec/ext.
package platform

import (
	"fmt"
	"io/fs"
	"maps"
	"regexp"
	"slices"
	"sort"
	"sync"

	"github.com/gamethis/gleipnet/spec/ext"
)

// Descriptor is what the validator knows about one platform. It is data
// only. New fields are optional; their zero value keeps today's meaning.
type Descriptor struct {
	// Name is the value of target.platform, such as "iosxe".
	Name string
	// DisplayName is the human name, such as "Cisco IOS XE".
	DisplayName string
	// Features answers, for every core feature (FeatureNames), whether the
	// platform can run it. A feature with no answer is an error (CV3002).
	Features map[string]bool
	// InterfaceName matches every valid interface name (CV3003).
	InterfaceName *regexp.Regexp
	// GoodInterfaceNames and BadInterfaceNames are samples the conformance
	// suite checks InterfaceName against.
	GoodInterfaceNames, BadInterfaceNames []string
	// VirtualInterface matches logical interfaces (VLAN, loopback, tunnel,
	// bundle), which are never ports of a model profile. Nil means every
	// interface is a port.
	VirtualInterface *regexp.Regexp
	// Transports lists the transport_preference values the platform offers
	// (CV3005).
	Transports []string
	// BuiltinVRFs are VRFs that exist without being configured.
	BuiltinVRFs []string
	// ReservedVLANs are VLAN IDs the platform keeps for itself (CV2002).
	ReservedVLANs []VLANRange
	// HostOwnsAccess says management access (SSH, users, the management
	// address) lives outside the config the executor replaces, as on FRR.
	// False, the zero value, keeps the safe default: scope full must hold
	// management.ssh, aaa.users and an interface with the management
	// address, or the executor could lock itself out (CV2010).
	HostOwnsAccess bool
	// Models holds the platform's model profiles: *.yaml at its root, each
	// a validate.ModelProfile with this platform. Nil means none.
	Models fs.FS
}

// VLANRange is an inclusive range of VLAN IDs.
type VLANRange struct{ Low, High int }

// Contains reports whether id is in the range.
func (r VLANRange) Contains(id int) bool { return id >= r.Low && id <= r.High }

var namePattern = regexp.MustCompile(`^[a-z][a-z0-9]*$`)

var (
	mu       sync.RWMutex
	registry = map[string]Descriptor{}
)

// Register adds a platform. It panics on an invalid descriptor or a name
// registered twice: both are build mistakes, found before any config is read.
func Register(d Descriptor) {
	if err := d.Check(); err != nil {
		panic("platform.Register: " + err.Error())
	}
	mu.Lock()
	defer mu.Unlock()
	if _, dup := registry[d.Name]; dup {
		panic(fmt.Sprintf("platform.Register: %s registered twice", d.Name))
	}
	registry[d.Name] = d.clone()
}

// clone copies the maps and slices, so neither the caller of Register nor
// the caller of Lookup can change what later validations see.
func (d Descriptor) clone() Descriptor {
	d.Features = maps.Clone(d.Features)
	d.InterfaceName = cloneRegexp(d.InterfaceName)
	d.VirtualInterface = cloneRegexp(d.VirtualInterface)
	d.GoodInterfaceNames = slices.Clone(d.GoodInterfaceNames)
	d.BadInterfaceNames = slices.Clone(d.BadInterfaceNames)
	d.Transports = slices.Clone(d.Transports)
	d.BuiltinVRFs = slices.Clone(d.BuiltinVRFs)
	d.ReservedVLANs = slices.Clone(d.ReservedVLANs)
	return d
}

func cloneRegexp(re *regexp.Regexp) *regexp.Regexp {
	if re == nil {
		return nil
	}
	return regexp.MustCompile(re.String())
}

// Check reports the first thing wrong with d, or nil.
func (d Descriptor) Check() error {
	if !namePattern.MatchString(d.Name) {
		return fmt.Errorf("name %q must be lowercase letters and digits", d.Name)
	}
	if d.InterfaceName == nil {
		return fmt.Errorf("%s has no interface name pattern", d.Name)
	}
	for _, f := range slices.Sorted(maps.Keys(d.Features)) {
		if !IsFeature(f) {
			return fmt.Errorf("%s answers unknown feature %q", d.Name, f)
		}
	}
	for _, r := range d.ReservedVLANs {
		if r.Low < 1 || r.High > 4094 || r.Low > r.High {
			return fmt.Errorf("%s reserved VLAN range %d-%d is not within 1-4094", d.Name, r.Low, r.High)
		}
	}
	return nil
}

// Lookup returns a copy of the registered descriptor of a platform.
func Lookup(name string) (Descriptor, bool) {
	mu.RLock()
	defer mu.RUnlock()
	d, ok := registry[name]
	return d.clone(), ok
}

// Names returns the registered platforms: known platforms in index order
// (spec/ext), then any others sorted by name.
func Names() []string {
	mu.RLock()
	defer mu.RUnlock()
	var out []string
	seen := map[string]bool{}
	for _, p := range ext.Platforms() {
		if _, ok := registry[p]; ok && !seen[p] {
			out = append(out, p)
			seen[p] = true
		}
	}
	var rest []string
	for p := range registry {
		if !seen[p] {
			rest = append(rest, p)
		}
	}
	sort.Strings(rest)
	return append(out, rest...)
}
