package validate

import (
	"context"
	"fmt"

	"github.com/gamethis/gleipnet/validate/rule"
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
	CodeNotInBuild      = "CV3007" // known platform no plugin registered in this build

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
type RuleInfo = rule.Info

// Rules returns the catalog of built-in issue codes.
func Rules() []RuleInfo {
	e, w := SeverityError, SeverityWarning
	return []RuleInfo{
		{Code: "CV1001", Layer: 1, Severity: e, Summary: "YAML or JSON syntax error"},
		{Code: "CV1002", Layer: 1, Severity: e, Summary: "unknown field"},
		{Code: "CV1003", Layer: 1, Severity: e, Summary: "wrong value type"},
		{Code: "CV1004", Layer: 1, Severity: e, Summary: "value not in allowed set"},
		{Code: "CV1005", Layer: 1, Severity: e, Summary: "required field missing"},
		{Code: "CV1006", Layer: 1, Severity: e, Summary: "unsupported apiVersion or kind"},
		{Code: "CV1007", Layer: 1, Severity: e, Summary: "duplicate key in mapping"},
		{Code: CodeAddress, Layer: 2, Severity: e, Summary: "invalid IP address, CIDR or prefix"},
		{Code: CodeVLAN, Layer: 2, Severity: e, Summary: "VLAN out of range 1-4094 or reserved"},
		{Code: CodeDuplicate, Layer: 2, Severity: e, Summary: "duplicate entry in a list"},
		{Code: CodeSecretLiteral, Layer: 2, Severity: e, Summary: "secret must be a reference (env://, file://, vault://, gsm://)"},
		{Code: CodeSecretUnresolved, Layer: 2, Severity: e, Summary: "captured secret placeholder not replaced by a reference"},
		{Code: CodeUndefinedGroup, Layer: 2, Severity: e, Summary: "device uses an undefined group"},
		{Code: CodeSwitchportRouted, Layer: 2, Severity: e, Summary: "switchport and routed settings on one interface"},
		{Code: CodeUndefinedRef, Layer: 2, Severity: e, Summary: "reference to an undefined object"},
		{Code: CodeBGP, Layer: 2, Severity: e, Summary: "invalid BGP setting"},
		{Code: CodeLockout, Layer: 2, Severity: w, Summary: "scope full without management access config"},
		{Code: CodeNativeCLI, Layer: 2, Severity: w, Summary: "raw CLI has best-effort idempotency"},
		{Code: CodeFormat, Layer: 2, Severity: e, Summary: "invalid hostname, MAC, VLAN list or version"},
		{Code: CodeFHRPSubnet, Layer: 2, Severity: e, Summary: "HSRP/VRRP virtual IP outside interface subnet"},
		{Code: CodeTunnel, Layer: 2, Severity: e, Summary: "tunnel settings incomplete"},
		{Code: CodeFirmware, Layer: 2, Severity: w, Summary: "firmware target same as or older than running version"},
		{Code: CodeOverlap, Layer: 2, Severity: e, Summary: "two interfaces in the same subnet and VRF"},
		{Code: CodeSRv6, Layer: 2, Severity: e, Summary: "SRv6 locator or static SID invalid"},
		{Code: CodeControllerMode, Layer: 3, Severity: e, Summary: "controller-mode device; configure it through SD-WAN Manager"},
		{Code: CodePlatformFeature, Layer: 3, Severity: e, Summary: "feature not available on this platform, or not answered by its plugin"},
		{Code: CodeInterfaceName, Layer: 3, Severity: e, Summary: "interface name invalid for this platform"},
		{Code: CodeTransport, Layer: 3, Severity: e, Summary: "transport not available on this platform"},
		{Code: CodeNotInBuild, Layer: 3, Severity: e, Summary: "platform not in this build; import its plugin or build with its vendor"},
		{Code: CodeDupDevice, Layer: 4, Severity: e, Summary: "device name used more than once"},
		{Code: CodeDupMgmt, Layer: 4, Severity: e, Summary: "management address used more than once"},
		{Code: CodeDupHostname, Layer: 4, Severity: e, Summary: "hostname used more than once"},
		{Code: CodeDupRouterID, Layer: 4, Severity: e, Summary: "router ID used more than once"},
		{Code: CodeDupAddress, Layer: 4, Severity: e, Summary: "interface address used on more than one device"},
		{Code: CodeLinkMismatch, Layer: 4, Severity: e, Summary: "link ends disagree on prefix length"},
		{Code: CodeBGPNotReciprocal, Layer: 4, Severity: w, Summary: "iBGP peer has no session back"},
		{Code: CodeBGPRemoteAS, Layer: 4, Severity: e, Summary: "eBGP remote-as differs from the peer's ASN"},
		{Code: CodeTunnelPeer, Layer: 4, Severity: w, Summary: "tunnel destination device has no tunnel back"},
		{Code: CodeModelFeature, Layer: 5, Severity: e, Summary: "model cannot run this feature (warning if profile unverified)"},
		{Code: CodeModelFirmware, Layer: 5, Severity: e, Summary: "firmware not supported, not recommended, or below a feature's minimum; with no software version declared, a feature on only some supported trains (warning if profile unverified)"},
		{Code: CodeModelPort, Layer: 5, Severity: e, Summary: "port does not exist on this model (warning if profile unverified)"},
		{Code: CodeModelScale, Layer: 5, Severity: e, Summary: "scale limit exceeded; warning at 80% or if profile unverified"},
		{Code: CodeModelLicense, Layer: 5, Severity: e, Summary: "license tier disallows feature (warning if profile unverified)"},
		{Code: CodeModelPoE, Layer: 5, Severity: e, Summary: "PoE budget exceeded (warning if profile unverified)"},
		{Code: CodeModelUnknown, Layer: 5, Severity: w, Summary: "no model profile; only platform checks applied"},
		{Code: CodeModelCatalog, Layer: 5, Severity: e, Summary: "model catalog file invalid"},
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

type emitter = rule.Emitter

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
