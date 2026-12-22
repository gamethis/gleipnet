// The validator examples live here: they need real vendors, and the core
// module imports none (ADR-0056 section 3).
package defaults_test

import (
	"context"
	"fmt"

	_ "github.com/gamethis/gleipnet/plugins/defaults" // Cisco and FRR platforms
	"github.com/gamethis/gleipnet/spec"
	"github.com/gamethis/gleipnet/validate"
)

const doc = `apiVersion: gleipnet/v1
kind: ConfigSet
devices:
  - target: {device: sw1, region: us-central1, platform: iosxe, model: C9300-48P,
             software_version: "17.12.4", mgmt_address: 10.0.0.1}
    intent:
      layer2:
        vlans: [{id: 10, name: USERS}, {id: 4095, name: BAD}]
`

// Import the default vendors, then validate a document held in memory and
// list its issues.
func Example() {
	rep := validate.ValidateBytes(context.Background(), []byte(doc))
	fmt.Println("valid:", rep.Valid)
	for _, is := range rep.Issues {
		fmt.Println(is.Code, is.Path)
	}
	// Output:
	// valid: false
	// CV2002 devices[0].intent.layer2.vlans[1].id
}

// Validate only the devices one regional executor owns.
func Example_withRegion() {
	rep := validate.ValidateBytes(context.Background(), []byte(doc), validate.WithRegion("us-east4"))
	fmt.Println("valid:", rep.Valid, "in scope:", rep.Devices[0].InScope)
	// Output:
	// valid: true in scope: false
}

// siteRequired is a rule supplied by an importing application.
type siteRequired struct{}

func (siteRequired) Code() string { return "ACME001" }

func (siteRequired) Check(_ context.Context, c *validate.Context) []validate.Issue {
	var out []validate.Issue
	for i, d := range c.Devices {
		if c.InScope(i) && d.Target.Site == "" {
			out = append(out, validate.Issue{Code: "ACME001", Severity: validate.SeverityError,
				Device: d.Target.Device, Path: fmt.Sprintf("devices[%d].target.site", d.Index), Message: "site is required"})
		}
	}
	return out
}

// Add a rule of your own next to the built-in ones.
func Example_withRules() {
	cs, errs := spec.Parse([]byte(doc))
	if len(errs) > 0 {
		panic(errs)
	}
	cs.Devices[0].Intent.Layer2.VLANs.Items = cs.Devices[0].Intent.Layer2.VLANs.Items[:1]
	rep := validate.Validate(context.Background(), cs, validate.WithRules(siteRequired{}))
	for _, is := range rep.Issues {
		fmt.Println(is.Code, is.Message)
	}
	// Output:
	// ACME001 site is required
}
