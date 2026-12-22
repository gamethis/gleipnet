package validatorsvc

import (
	"context"
	"strings"
	"testing"

	"github.com/gamethis/gleipnet/internal/output"
	"github.com/gamethis/gleipnet/validate"
)

// versionDoc is a one-device document; ver is the target tail that declares
// (or leaves out) software_version.
func versionDoc(ver string) []byte {
	return []byte("apiVersion: gleipnet/v1\nkind: ConfigSet\ndevices:\n" +
		"  - target: {device: r1, region: r, platform: iosxe, model: C9300-48P, mgmt_address: 10.0.0.1" + ver + "}\n")
}

const declared = `, software_version: "17.12.4"`

// deviceKeys returns the JSON keys of the first device in a report body.
// TestHTTPVersionOmitted: the JSON the HTTP API returns leaves software_version
// out when the document did not declare one, and keeps it when it did.
// TestVersionRoundTripThroughProto: an unset version stays unset through the
// gRPC form, and a declared one survives; the JSON of the round-tripped report
// equals the original in both cases.
func TestVersionRoundTripThroughProto(t *testing.T) {
	for name, tail := range map[string]string{"unset": "", "declared": declared} {
		rep := validate.ValidateBytes(context.Background(), versionDoc(tail))
		pb := ReportToProto(rep)
		if got := pb.GetDevices()[0].GetSoftwareVersion(); got != rep.Devices[0].SoftwareVersion {
			t.Errorf("%s: proto version %q, report %q", name, got, rep.Devices[0].SoftwareVersion)
		}
		back := ReportFromProto(pb)
		var a, b strings.Builder
		if err := output.JSON(&a, rep); err != nil {
			t.Fatal(err)
		}
		if err := output.JSON(&b, back); err != nil {
			t.Fatal(err)
		}
		if a.String() != b.String() {
			t.Errorf("%s: changed through proto\n%s\n%s", name, a.String(), b.String())
		}
		if has := strings.Contains(b.String(), "software_version"); has != (tail != "") {
			t.Errorf("%s: software_version present = %v: %s", name, has, b.String())
		}
	}
}

// TestGRPCVersionUnset: a document with no version goes through the gRPC
// server and comes back with an empty version, not an error.
