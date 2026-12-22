package validate

import (
	"fmt"
	"slices"
	"strings"

	"github.com/gamethis/gleipnet/platform"
	"github.com/gamethis/gleipnet/spec"
	"github.com/gamethis/gleipnet/spec/ext"
)

// lookupPlatform reads the platform registry. Tests replace it to model a
// build that leaves a vendor out.
var lookupPlatform = platform.Lookup

// registeredPlatforms lists the registered platforms in index order.
var registeredPlatforms = platform.Names

// ValidInterfaceName reports whether name is a valid interface name on a
// registered platform.
func ValidInterfaceName(plat, name string) bool {
	d, ok := lookupPlatform(plat)
	return ok && d.InterfaceName.MatchString(name)
}

// checkPlatform applies the platform registry: platform in the build,
// features, interface naming and transports.
func checkPlatform(c *Context, i int, emit emitter) {
	d := c.Devices[i]
	plat := d.Target.Platform

	if d.Target.Mode == "controller" {
		emit(CodeControllerMode, SeverityError, "target.mode",
			"controller-mode devices are configured only through SD-WAN Manager; Gleipnet manages autonomous mode only")
	}
	desc, ok := lookupPlatform(plat)
	if !ok {
		if v, known := ext.VendorOf(plat); known {
			emit(CodeNotInBuild, SeverityError, "target.platform",
				"platform %s is not in this build; import %s or build with the %s vendor", plat, v.Package(plat), v.Name)
		} else {
			// Only a ConfigSet built in Go gets here: the loader's enum
			// rejects the value first (ADR-0056 section 5).
			emit(spec.CodeEnum, SeverityError, "target.platform",
				"platform %q is not one of: %s", plat, listOrNone(registeredPlatforms()))
		}
		return
	}
	reported := map[string]bool{}
	for _, u := range Features(d) {
		if reported[u.Feature] {
			continue
		}
		switch can, answered := desc.Features[u.Feature]; {
		case !platform.IsFeature(u.Feature):
			reported[u.Feature] = true
			emit(CodePlatformFeature, SeverityError, u.Path, "%s is not a feature Gleipnet defines", u.Feature)
		case !answered:
			reported[u.Feature] = true
			emit(CodePlatformFeature, SeverityError, u.Path,
				"the %s plugin does not say whether %s can run %s; blocked until it does", plat, plat, u.Feature)
		case !can:
			reported[u.Feature] = true
			emit(CodePlatformFeature, SeverityError, u.Path, "%s is not available on %s (available on: %s)",
				u.Feature, plat, availableOn(u.Feature))
		}
	}
	for j, ifc := range d.Intent.Interfaces.Items {
		if !desc.InterfaceName.MatchString(ifc.Name) {
			emit(CodeInterfaceName, SeverityError, fmt.Sprintf("intent.interfaces[%d].name", j),
				"%q is not a valid %s interface name", ifc.Name, plat)
		}
	}
	for j, t := range d.Target.TransportPreference {
		if !slices.Contains(desc.Transports, t) {
			emit(CodeTransport, SeverityError, fmt.Sprintf("target.transport_preference[%d]", j),
				"transport %s is not available on %s", t, plat)
		}
	}
}

// availableOn lists the registered platforms that can run feature.
func availableOn(feature string) string {
	var out []string
	for _, p := range registeredPlatforms() {
		if d, ok := lookupPlatform(p); ok && d.Features[feature] {
			out = append(out, p)
		}
	}
	return listOrNone(out)
}

func listOrNone(list []string) string {
	if len(list) == 0 {
		return "none"
	}
	return strings.Join(list, ", ")
}
