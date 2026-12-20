package validate

import (
	"context"
	"fmt"
)

// Issue codes. Layer 1 (CV1xxx) codes are defined in package spec.
const (
	CodeCancelled = "CV0001"

	CodeAddress          = "CV2001" // invalid IP, CIDR or prefix
	CodeVLAN             = "CV2002" // VLAN out of range or reserved
	CodeDuplicate        = "CV2003" // duplicate key in a list
	CodeSecretLiteral    = "CV2004" // secret given as literal
	CodeSecretUnresolved = "CV2005" // captured secret not yet replaced by a reference
	CodeUndefinedGroup   = "CV2006" // "use" names a group that does not exist
	CodeSwitchportRouted = "CV2007" // switchport and routed settings on one interface
	CodeUndefinedRef     = "CV2008" // reference to an object not defined
	CodeBGP              = "CV2009" // BGP setting invalid
	CodeLockout          = "CV2010" // scope full without management access
	CodeNativeCLI        = "CV2011" // raw CLI is best-effort idempotency
	CodeFormat           = "CV2012" // hostname, MAC or version format
	CodeFHRPSubnet       = "CV2013" // FHRP VIP outside interface subnet
	CodeTunnel           = "CV2014" // tunnel settings incomplete
	CodeFirmware         = "CV2015" // firmware request same as or older than running
	CodeOverlap          = "CV2016" // two interfaces in the same subnet and VRF
	CodeSRv6             = "CV2017" // SRv6 locator or SID invalid

	CodeControllerMode  = "CV3001" // controller-mode device (SD-WAN Manager owns it)
	CodePlatformFeature = "CV3002" // feature not available on platform
	CodeInterfaceName   = "CV3003" // interface name invalid for platform
	CodeTransport       = "CV3005" // transport not available on platform

	CodeDupDevice        = "CV4001" // device name used twice
	CodeDupMgmt          = "CV4002" // management address used twice
	CodeDupHostname      = "CV4003" // hostname used twice
	CodeDupRouterID      = "CV4004" // router ID used twice
	CodeDupAddress       = "CV4005" // interface address used on two devices
	CodeLinkMismatch     = "CV4006" // two ends of a link disagree on prefix length
	CodeBGPNotReciprocal = "CV4007" // iBGP peer lacks the reverse session
	CodeBGPRemoteAS      = "CV4008" // eBGP remote-as does not match peer's ASN
	CodeTunnelPeer       = "CV4009" // tunnel destination device lacks the return tunnel

	CodeModelFeature  = "CV5101" // model cannot do this feature
	CodeModelFirmware = "CV5102" // firmware not supported or too old for a feature
	CodeModelPort     = "CV5103" // port does not exist on this model
	CodeModelScale    = "CV5104" // scale limit exceeded or near
	CodeModelLicense  = "CV5105" // license tier disallows feature
	CodeModelPoE      = "CV5106" // PoE budget exceeded
	CodeModelUnknown  = "CV5107" // no model profile
	CodeModelCatalog  = "CV5108" // model catalog file invalid
)

// RuleInfo documents one issue code.
type RuleInfo struct {
	Code     string   `json:"code"`
	Layer    int      `json:"layer"`
	Severity Severity `json:"severity"`
	Summary  string   `json:"summary"`
}

// Rules returns the catalog of built-in issue codes.
func Rules() []RuleInfo {
	e, w := SeverityError, SeverityWarning
	return []RuleInfo{
		{"CV1001", 1, e, "YAML or JSON syntax error"},
		{"CV1002", 1, e, "unknown field"},
		{"CV1003", 1, e, "wrong value type"},
		{"CV1004", 1, e, "value not in allowed set"},
		{"CV1005", 1, e, "required field missing"},
		{"CV1006", 1, e, "unsupported apiVersion or kind"},
		{"CV1007", 1, e, "duplicate key in mapping"},
		{CodeAddress, 2, e, "invalid IP address, CIDR or prefix"},
		{CodeVLAN, 2, e, "VLAN out of range 1-4094 or reserved"},
		{CodeDuplicate, 2, e, "duplicate entry in a list"},
		{CodeSecretLiteral, 2, e, "secret must be a reference (env://, file://, vault://, gsm://)"},
		{CodeSecretUnresolved, 2, e, "captured secret placeholder not replaced by a reference"},
		{CodeUndefinedGroup, 2, e, "device uses an undefined group"},
		{CodeSwitchportRouted, 2, e, "switchport and routed settings on one interface"},
		{CodeUndefinedRef, 2, e, "reference to an undefined object"},
		{CodeBGP, 2, e, "invalid BGP setting"},
		{CodeLockout, 2, w, "scope full without management access config"},
		{CodeNativeCLI, 2, w, "raw CLI has best-effort idempotency"},
		{CodeFormat, 2, e, "invalid hostname, MAC, VLAN list or version"},
		{CodeFHRPSubnet, 2, e, "HSRP/VRRP virtual IP outside interface subnet"},
		{CodeTunnel, 2, e, "tunnel settings incomplete"},
		{CodeFirmware, 2, w, "firmware target same as or older than running version"},
		{CodeOverlap, 2, e, "two interfaces in the same subnet and VRF"},
		{CodeSRv6, 2, e, "SRv6 locator or static SID invalid"},
		{CodeControllerMode, 3, e, "controller-mode device; configure it through SD-WAN Manager"},
		{CodePlatformFeature, 3, e, "feature not available on this platform"},
		{CodeInterfaceName, 3, e, "interface name invalid for this platform"},
		{CodeTransport, 3, e, "transport not available on this platform"},
		{CodeDupDevice, 4, e, "device name used more than once"},
		{CodeDupMgmt, 4, e, "management address used more than once"},
		{CodeDupHostname, 4, e, "hostname used more than once"},
		{CodeDupRouterID, 4, e, "router ID used more than once"},
		{CodeDupAddress, 4, e, "interface address used on more than one device"},
		{CodeLinkMismatch, 4, e, "link ends disagree on prefix length"},
		{CodeBGPNotReciprocal, 4, w, "iBGP peer has no session back"},
		{CodeBGPRemoteAS, 4, e, "eBGP remote-as differs from the peer's ASN"},
		{CodeTunnelPeer, 4, w, "tunnel destination device has no tunnel back"},
		{CodeModelFeature, 5, e, "model cannot run this feature (warning if profile unverified)"},
		{CodeModelFirmware, 5, e, "firmware not supported, not recommended, or below a feature's minimum; with no software version declared, a feature on only some supported trains (warning if profile unverified)"},
		{CodeModelPort, 5, e, "port does not exist on this model (warning if profile unverified)"},
		{CodeModelScale, 5, e, "scale limit exceeded; warning at 80% or if profile unverified"},
		{CodeModelLicense, 5, e, "license tier disallows feature (warning if profile unverified)"},
		{CodeModelPoE, 5, e, "PoE budget exceeded (warning if profile unverified)"},
		{CodeModelUnknown, 5, w, "no model profile; only platform checks applied"},
		{CodeModelCatalog, 5, e, "model catalog file invalid"},
	}
}

// perDevice adapts a function over one in-scope device into a Rule.
type perDevice struct {
	code string
	fn   func(c *Context, i int, emit emitter)
}

func (p perDevice) Code() string { return p.code }

func (p perDevice) Check(_ context.Context, c *Context) []Issue {
	var out []Issue
	for i := range c.Devices {
		if !c.InScope(i) {
			continue
		}
		d := c.Devices[i]
		emit := func(code string, sev Severity, path, format string, args ...any) {
			out = append(out, Issue{
				Code: code, Severity: sev, Device: d.Target.Device,
				Path: devPath(d.Index, path), Message: fmt.Sprintf(format, args...),
			})
		}
		p.fn(c, i, emit)
	}
	return out
}

// allDevices adapts a function over the whole set into a Rule.
type allDevices struct {
	code string
	fn   func(c *Context) []Issue
}

func (a allDevices) Code() string                                { return a.code }
func (a allDevices) Check(_ context.Context, c *Context) []Issue { return a.fn(c) }

type emitter func(code string, sev Severity, path, format string, args ...any)

func devPath(i int, rest string) string {
	if rest == "" {
		return fmt.Sprintf("devices[%d]", i)
	}
	return fmt.Sprintf("devices[%d].%s", i, rest)
}

func builtinRules() []Rule {
	return []Rule{
		perDevice{"CV2xxx-fields", checkFields},
		perDevice{"CV2xxx-semantic", checkSemantic},
		perDevice{"CV2xxx-refs", checkReferences},
		perDevice{"CV3xxx", checkPlatform},
		allDevices{"CV4xxx", checkCrossDevice},
		perDevice{"CV5xxx", checkModel},
	}
}
