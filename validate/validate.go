// Package validate checks a Gleipnet ConfigSet in five layers: schema,
// semantics, platform capability, cross-device consistency, and model and
// firmware limits. It is the shared validator used by the publisher and the
// executor, and it can be imported by any other Go application.
//
// Vendor platforms are plugins (ADR-0056). Import their packages, for
// example github.com/gamethis/gleipnet/plugins/defaults for Cisco and FRR.
// A device whose platform no imported plugin registers fails with CV3007.
//
// It depends only on the standard library, gopkg.in/yaml.v3 and the
// spec and platform packages.
package validate

import (
	"context"
	"io/fs"

	"github.com/gamethis/gleipnet/spec"
)

// Version of the validator. Bundles record it.
var Version = "v0.1.0-dev" // x-release-please-version

// Rule is a validation rule. Importers can add their own with WithRules.
type Rule interface {
	// Code is the stable issue code, e.g. "XX9001".
	Code() string
	// Check returns the rule's findings.
	Check(ctx context.Context, c *Context) []Issue
}

// Context is what a Rule sees.
type Context struct {
	Set     *spec.ConfigSet
	Devices []spec.ResolvedDevice
	// InScope reports whether per-device rules apply to Devices[i]
	// (false when WithRegion selects another region).
	InScope func(i int) bool
	// Profile returns the model profile matched for Devices[i], or nil.
	Profile func(i int) *ModelProfile
}

type options struct {
	region  string
	strict  bool
	rules   []Rule
	catalog fs.FS
}

// Option configures Validate.
type Option func(*options)

// WithRegion limits per-device rules to devices in region r. Cross-device
// rules still see every device.
func WithRegion(r string) Option { return func(o *options) { o.region = r } }

// WithStrict makes warnings fail validation too.
func WithStrict() Option { return func(o *options) { o.strict = true } }

// WithRules adds extra rules.
func WithRules(rules ...Rule) Option { return func(o *options) { o.rules = append(o.rules, rules...) } }

// WithModelCatalog replaces the registered plugins' model profiles with the *.yaml files
// at the root of fsys.
func WithModelCatalog(fsys fs.FS) Option { return func(o *options) { o.catalog = fsys } }

// ValidateBytes parses a YAML or JSON document and validates it.
func ValidateBytes(ctx context.Context, b []byte, opts ...Option) *Report {
	cs, errs := spec.Parse(b)
	if len(errs) > 0 {
		o := buildOptions(opts)
		r := newReport(o)
		spec.SortFieldErrors(errs)
		for _, fe := range errs {
			r.Issues = append(r.Issues, Issue{
				Code: fe.Code, Severity: SeverityError, Path: fe.Path,
				Line: fe.Line, Column: fe.Column, Message: fe.Message,
			})
		}
		r.finish()
		return r
	}
	return Validate(ctx, cs, opts...)
}

// Validate checks a parsed ConfigSet.
func Validate(ctx context.Context, cs *spec.ConfigSet, opts ...Option) *Report {
	o := buildOptions(opts)
	r := newReport(o)

	catalog, catIssues := loadCatalog(o.catalog)
	r.Issues = append(r.Issues, catIssues...)

	resolved, rerrs := spec.Resolve(cs)
	for _, e := range rerrs {
		ug := e
		r.Issues = append(r.Issues, Issue{
			Code: CodeUndefinedGroup, Severity: SeverityError, Device: ug.Device,
			Path: devPath(ug.Index, "use"), Message: ug.Error(),
		})
	}

	profiles := make([]*ModelProfile, len(resolved))
	for i, d := range resolved {
		profiles[i] = catalog.Lookup(d.Target.Platform, d.Target.Model)
	}
	inScope := func(i int) bool { return o.region == "" || resolved[i].Target.Region == o.region }

	for i, d := range resolved {
		dr := DeviceResult{
			Device: d.Target.Device, Region: d.Target.Region, Platform: d.Target.Platform,
			Model: d.Target.Model, SoftwareVersion: d.Target.SoftwareVersion,
			InScope: inScope(i), ResolvedSHA256: spec.Hash(d),
		}
		if p := profiles[i]; p != nil {
			dr.ModelProfile, dr.ProfileVerified = p.Name, p.Verified
		}
		r.Devices = append(r.Devices, dr)
	}

	c := &Context{
		Set: cs, Devices: resolved, InScope: inScope,
		Profile: func(i int) *ModelProfile { return profiles[i] },
	}
	for _, rule := range append(builtinRules(), o.rules...) {
		if ctx.Err() != nil {
			r.Issues = append(r.Issues, Issue{Code: CodeCancelled, Severity: SeverityError, Message: ctx.Err().Error()})
			break
		}
		r.Issues = append(r.Issues, rule.Check(ctx, c)...)
	}
	r.finish()
	return r
}

func buildOptions(opts []Option) *options {
	o := &options{}
	for _, opt := range opts {
		opt(o)
	}
	return o
}

func newReport(o *options) *Report {
	return &Report{
		Strict: o.strict, Region: o.region,
		SchemaVersion: spec.SchemaVersion, ValidatorVersion: Version,
	}
}
