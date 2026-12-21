package validatorsvc

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"google.golang.org/grpc/credentials/insecure"

	"github.com/gamethis/gleipnet/internal/config"
	"github.com/gamethis/gleipnet/internal/gen/validatorv1"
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
func deviceKeys(t *testing.T, body []byte) map[string]any {
	t.Helper()
	var rep struct {
		Devices []map[string]any `json:"devices"`
	}
	if err := json.Unmarshal(body, &rep); err != nil || len(rep.Devices) != 1 {
		t.Fatalf("%v: %s", err, body)
	}
	return rep.Devices[0]
}

// TestHTTPVersionOmitted: the JSON the HTTP API returns leaves software_version
// out when the document did not declare one, and keeps it when it did.
func TestHTTPVersionOmitted(t *testing.T) {
	s, _ := newSvc(t, nil)
	h := s.Handler()
	for name, tc := range map[string]struct {
		tail string
		want bool
	}{"unset": {"", false}, "declared": {declared, true}} {
		rec := do(t, h, "POST", "/v1/validate", versionDoc(tc.tail))
		if rec.Code != 200 {
			t.Fatalf("%s: %d %s", name, rec.Code, rec.Body)
		}
		dev := deviceKeys(t, rec.Body.Bytes())
		v, has := dev["software_version"]
		if has != tc.want || (tc.want && v != "17.12.4") {
			t.Errorf("%s: software_version = %v (present %v): %s", name, v, has, rec.Body)
		}
		if dev["device"] != "r1" || dev["platform"] != "iosxe" {
			t.Errorf("%s: %v", name, dev)
		}
	}
	// The YAML form follows the JSON names, so it omits the key too.
	rec := do(t, h, "POST", "/v1/validate?format=yaml", versionDoc(""))
	if rec.Code != 200 || strings.Contains(rec.Body.String(), "software_version") {
		t.Errorf("yaml: %d %s", rec.Code, rec.Body)
	}
	rec = do(t, h, "POST", "/v1/validate?format=yaml", versionDoc(declared))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "software_version: 17.12.4") {
		t.Errorf("yaml declared: %d %s", rec.Code, rec.Body)
	}
}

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
func TestGRPCVersionUnset(t *testing.T) {
	c, _, stop := startGRPC(t, func(v *config.Validator) { v.Server.InsecureHTTP = true }, insecure.NewCredentials())
	defer func() {
		if err := stop(); err != nil {
			t.Error(err)
		}
	}()
	for name, tc := range map[string]struct {
		tail, want string
	}{"unset": {"", ""}, "declared": {declared, "17.12.4"}} {
		resp, err := c.Validate(context.Background(), &validatorv1.ValidateRequest{Document: versionDoc(tc.tail)})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		devs := resp.GetReport().GetDevices()
		if len(devs) != 1 || devs[0].GetSoftwareVersion() != tc.want || !resp.GetReport().GetValid() {
			t.Errorf("%s: %v", name, resp)
		}
	}
}
