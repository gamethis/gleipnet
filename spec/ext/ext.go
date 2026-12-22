// Package ext is the core's index of known vendors and their platform names
// (ADR-0056 section 5). A platform in this index that no plugin registered
// in the running build is reported as CV3007, "platform not in this build",
// never passed.
//
// Each vendor also owns two blocks of 50 rule codes, handed out once, in the
// order vendors are added: one in layer 2 from CV2500 and one in layer 3
// from CV3500 (ADR-0056 section 7).
//
// It depends only on the standard library.
package ext

import (
	"slices"
	"strconv"
	"strings"
)

// At most ten vendors fit: block 10 would reach CV3000 and CV4000, where
// core codes start. Move the bases by ADR before an 11th vendor is added.

// Vendor is one entry of the index.
type Vendor struct {
	// Name is the vendor's short name, as in `task build VENDORS=<name>`.
	Name string
	// Module is the Go module path of the vendor's plugin.
	Module string
	// ADR is the decision that added the vendor's platforms.
	ADR string
	// Platforms lists the platform values the vendor provides, one Go
	// package each under Module.
	Platforms []string
	// Block is the vendor's index in the code blocks: layer 2 codes
	// CV2500+50*Block to CV2549+50*Block, layer 3 codes CV3500+50*Block to
	// CV3549+50*Block.
	Block int
	// Default says the vendor is in the default build (ADR-0056 section 4):
	// an original-scope vendor such as Cisco, or one whose platform ADR is
	// Accepted. Other in-tree vendors build only with gleip_full or their
	// own tag.
	Default bool
}

// vendors is the index. Append only: Block numbers are public API.
var vendors = []Vendor{
	{
		Name:      "cisco",
		Module:    "github.com/gamethis/gleipnet/plugins/cisco",
		ADR:       "ADR-0019",
		Platforms: []string{"iosxe", "nxos", "iosxr", "ios"},
		Block:     0,
		Default:   true,
	},
	{
		Name:      "frr",
		Module:    "github.com/gamethis/gleipnet/plugins/frr",
		ADR:       "ADR-0046",
		Platforms: []string{"frr"},
		Block:     1,
		Default:   true,
	},
}

// Vendors returns the index, in the order vendors were added.
func Vendors() []Vendor {
	out := make([]Vendor, len(vendors))
	for i, v := range vendors {
		out[i] = v.clone()
	}
	return out
}

// Platforms returns every known platform value, in index order.
func Platforms() []string {
	var out []string
	for _, v := range vendors {
		out = append(out, v.Platforms...)
	}
	return out
}

// VendorOf returns the vendor that provides platform.
func VendorOf(platform string) (Vendor, bool) {
	for _, v := range vendors {
		for _, p := range v.Platforms {
			if p == platform {
				return v.clone(), true
			}
		}
	}
	return Vendor{}, false
}

func (v Vendor) clone() Vendor {
	v.Platforms = slices.Clone(v.Platforms)
	return v
}

// Package returns the import path of the Go package that registers
// platform.
func (v Vendor) Package(platform string) string {
	if len(v.Platforms) == 1 && v.Platforms[0] == platform {
		return v.Module
	}
	return v.Module + "/" + platform
}

// InBlock reports whether code is one of the vendor's rule codes.
func (v Vendor) InBlock(code string) bool {
	digits, ok := strings.CutPrefix(code, "CV")
	n, err := strconv.Atoi(digits)
	if !ok || err != nil || len(digits) != 4 {
		return false
	}
	for _, base := range []int{2500, 3500} {
		lo := base + 50*v.Block
		if n >= lo && n < lo+50 {
			return true
		}
	}
	return false
}
