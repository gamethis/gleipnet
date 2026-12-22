package validate

import (
	"fmt"
	"sort"
	"strings"

	"github.com/gamethis/gleipnet/spec"
)

// checkModel applies model, license and firmware limits.
func checkModel(c *Context, i int, emit emitter) {
	d := c.Devices[i]
	p := c.Profile(i)
	if p == nil {
		emit(CodeModelUnknown, SeverityWarning, "target.model",
			"no model profile for %s on %s; only platform checks applied", d.Target.Model, d.Target.Platform)
		return
	}
	sev, note := SeverityError, ""
	if !p.Verified {
		sev, note = SeverityWarning, " (model profile "+p.Name+" not yet verified against its datasheet)"
	}

	features := Features(d)
	unsupported := toSet(p.Features.Unsupported)
	reported := map[string]bool{}
	for _, u := range features {
		if f, ok := matchFeature(u.Feature, unsupported); ok && !reported[u.Feature] {
			reported[u.Feature] = true
			emit(CodeModelFeature, sev, u.Path, "%s cannot run %s (profile lists %s as unsupported)%s",
				d.Target.Model, u.Feature, f, note)
		}
	}

	if lic, ok := p.Licenses[d.Target.License]; ok {
		disallow := toSet(lic.Disallow)
		for _, u := range features {
			if f, ok := matchFeature(u.Feature, disallow); ok && !reported["lic:"+u.Feature] {
				reported["lic:"+u.Feature] = true
				emit(CodeModelLicense, sev, u.Path, "license %s does not include %s (%s)%s",
					d.Target.License, u.Feature, f, note)
			}
		}
	}

	checkFirmware(d, p, features, sev, note, emit)
	checkPorts(d, p, sev, note, emit)
	checkScale(d, p, sev, note, emit)
}

// matchFeature reports whether feature equals a listed name or sits under a
// listed prefix ("vpn" covers "vpn.ipsec").
func matchFeature(feature string, set map[string]bool) (string, bool) {
	for f := feature; f != ""; {
		if set[f] {
			return f, true
		}
		dot := strings.LastIndex(f, ".")
		if dot < 0 {
			break
		}
		f = f[:dot]
	}
	return "", false
}

func toSet(list []string) map[string]bool {
	s := make(map[string]bool, len(list))
	for _, v := range list {
		s[v] = true
	}
	return s
}

func checkFirmware(d spec.ResolvedDevice, p *ModelProfile, features []FeatureUse, sev Severity, note string, emit emitter) {
	sw := p.Software
	supported := func(v string) bool {
		if len(sw.Supported) == 0 {
			return true
		}
		for _, pat := range sw.Supported {
			if versionMatches(v, pat) {
				return true
			}
		}
		return false
	}
	if v := d.Target.SoftwareVersion; v != "" && !supported(v) {
		emit(CodeModelFirmware, sev, "target.software_version", "%s is not a supported release for %s (supported: %s)%s",
			v, d.Target.Model, strings.Join(sw.Supported, ", "), note)
	}
	if fw := d.Firmware; fw != nil {
		if !supported(fw.TargetVersion) {
			emit(CodeModelFirmware, sev, "firmware.target_version", "%s is not a supported release for %s (supported: %s)%s",
				fw.TargetVersion, d.Target.Model, strings.Join(sw.Supported, ", "), note)
		} else if sw.Recommended != "" && !versionMatches(fw.TargetVersion, sw.Recommended) {
			emit(CodeModelFirmware, SeverityWarning, "firmware.target_version", "%s is supported but not the recommended %s",
				fw.TargetVersion, sw.Recommended)
		}
	}
	v := d.Target.SoftwareVersion
	for _, u := range features {
		min, ok := sw.FeatureMinVersion[u.Feature]
		if !ok {
			continue
		}
		if v == "" {
			checkFeatureAcrossTrains(u, min, sw.Supported, sev, note, emit)
		} else if CompareVersions(v, min) < 0 {
			emit(CodeModelFirmware, sev, u.Path, "%s needs software %s or later; device runs %s%s",
				u.Feature, min, v, note)
		}
	}
}

// checkFeatureAcrossTrains applies ADR-0053 decision 3 when no software
// version is declared: a feature no supported train has is an error; one
// only some trains have is a warning, decided on fact at executor precheck.
// A profile with no supported list is skipped: precheck refuses its devices.
func checkFeatureAcrossTrains(u FeatureUse, min string, supported []string, sev Severity, note string, emit emitter) {
	if len(supported) == 0 {
		return
	}
	oldest, oldestFloor, everyTrain := "", "", true
	for _, pat := range supported {
		all, some := trainHas(pat, min)
		everyTrain = everyTrain && all
		if some && (oldest == "" || CompareVersions(trainFloor(pat), oldestFloor) < 0) {
			oldest, oldestFloor = pat, trainFloor(pat)
		}
	}
	if oldest == "" {
		emit(CodeModelFirmware, sev, u.Path, "%s needs software %s or later; no supported release has it (supported: %s)%s",
			u.Feature, min, strings.Join(supported, ", "), note)
	} else if !everyTrain {
		emit(CodeModelFirmware, SeverityWarning, u.Path,
			"%s needs software %s or later; supported from %s on, not on every supported release; checked again at precheck%s",
			u.Feature, min, oldest, note)
	}
}

func checkPorts(d spec.ResolvedDevice, p *ModelProfile, sev Severity, note string, emit emitter) {
	if len(p.ports) == 0 {
		return
	}
	desc, _ := lookupPlatform(d.Target.Platform)
	watts := 0
	for j, ifc := range d.Intent.Interfaces.Items {
		name, _, _ := strings.Cut(ifc.Name, ".")
		if desc.VirtualInterface != nil && desc.VirtualInterface.MatchString(name) {
			continue
		}
		path := fmt.Sprintf("intent.interfaces[%d]", j)
		rule := p.MatchPort(name)
		if rule == nil {
			emit(CodeModelPort, sev, path+".name", "%s has no port %s%s", d.Target.Model, name, note)
			continue
		}
		if ifc.PoE != nil && ifc.PoE.Enabled {
			if !rule.PoE {
				emit(CodeModelPoE, sev, path+".poe", "port %s on %s does not supply PoE%s", name, d.Target.Model, note)
			}
			watts += ifc.PoE.MaxWatts
		}
	}
	members := 1
	if d.Intent.Stacking != nil && len(d.Intent.Stacking.Members) > 0 {
		members = len(d.Intent.Stacking.Members)
	}
	if budget := p.PoEBudgetWatts * members; budget > 0 && watts > budget {
		emit(CodeModelPoE, sev, "intent.interfaces", "requested PoE %d W exceeds the %d W budget%s", watts, budget, note)
	}
}

// ScaleCounts counts the scale-limited objects in an intent.
func ScaleCounts(in spec.Intent) map[string]int {
	n := map[string]int{}
	if in.Layer2 != nil {
		n["vlans"] = in.Layer2.VLANs.Len()
	}
	for _, ifc := range in.Interfaces.Items {
		n["interfaces"]++
		low := strings.ToLower(ifc.Name)
		switch {
		case strings.Contains(low, "."):
			// A subinterface such as Port-channel1.100 counts only as an interface.
		case strings.HasPrefix(low, "vlan"):
			n["svis"]++
		case strings.HasPrefix(low, "port-channel"), strings.HasPrefix(low, "bundle-ether"):
			n["port_channels"]++
		case strings.HasPrefix(low, "tunnel"):
			n["tunnels"]++
		}
	}
	if r := in.Routing; r != nil {
		n["vrfs"] = r.VRFs.Len()
		n["static_routes"] = r.StaticRoutes.Len()
		// Vendors often publish one static-route limit per address family.
		for _, sr := range r.StaticRoutes.Items {
			if strings.Contains(sr.Prefix, ":") {
				n["static_routes_ipv6"]++
			} else {
				n["static_routes_ipv4"]++
			}
		}
		n["ospf_processes"] = len(r.OSPF) + len(r.OSPFv3)
		if r.BGP != nil {
			n["bgp_neighbors"] = r.BGP.Neighbors.Len()
		}
	}
	if s := in.Security; s != nil {
		for _, a := range s.ACLs {
			n["acl_entries"] += len(a.Entries)
		}
		n["acls"] = len(s.ACLs)
	}
	if in.AAA != nil {
		n["local_users"] = in.AAA.Users.Len()
	}
	if in.Stacking != nil {
		n["stack_members"] = len(in.Stacking.Members)
	}
	return n
}

func checkScale(d spec.ResolvedDevice, p *ModelProfile, sev Severity, note string, emit emitter) {
	limits := map[string]int{}
	for k, v := range p.Scale {
		limits[k] = v
	}
	if p.Stack.MaxMembers > 0 {
		limits["stack_members"] = p.Stack.MaxMembers
	}
	counts := ScaleCounts(d.Intent)
	for _, k := range sortedKeys(limits) {
		limit, used := limits[k], counts[k]
		if limit <= 0 {
			continue
		}
		switch {
		case used > limit:
			emit(CodeModelScale, sev, "intent", "%s: %d configured, %s supports %d%s", k, used, d.Target.Model, limit, note)
		case used*5 >= limit*4 && used > 0:
			emit(CodeModelScale, SeverityWarning, "intent", "%s: %d of %d (at least 80%% of the %s limit)", k, used, limit, d.Target.Model)
		}
	}
	if d.Intent.Stacking != nil && d.Intent.Stacking.StackwiseVirtual != nil && !p.Stack.StackwiseVirtual {
		emit(CodeModelFeature, sev, "intent.stacking.stackwise_virtual", "%s does not support StackWise Virtual%s", d.Target.Model, note)
	}
}

func sortedKeys(m map[string]int) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
