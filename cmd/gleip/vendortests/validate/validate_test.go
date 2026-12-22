package validatetest

import (
	"context"
	"github.com/gamethis/gleipnet/internal/testutil"
	"github.com/gamethis/gleipnet/validate"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gamethis/gleipnet/spec"
)

var ctx = context.Background()

func fixture(t *testing.T, parts ...string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(append([]string{testutil.RepoRoot(t), "testdata", "configs"}, parts...)...))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func summary(r *validate.Report) []string {
	var out []string
	for _, is := range r.Issues {
		out = append(out, string(is.Severity)+" "+is.Code+" "+is.Device+" "+is.Path)
	}
	return out
}

func TestMockEstate(t *testing.T) {
	r := validate.ValidateBytes(ctx, fixture(t, "mock-estate.yaml"))
	if !r.Valid || r.Errors != 0 {
		t.Fatalf("mock estate should be valid:\n%s", strings.Join(summary(r), "\n"))
	}
	if r.Warnings != 1 || !r.HasCode(validate.CodeNativeCLI) {
		t.Fatalf("want exactly the CV2011 warning, got:\n%s", strings.Join(summary(r), "\n"))
	}
	if is := r.IssuesFor("c2960x-st0417-01"); len(is) != 1 || is[0].Path != "devices[4].intent.native.cli" {
		t.Fatalf("warning on wrong device/path: %+v", is)
	}
	if len(r.Devices) != 5 {
		t.Fatalf("devices = %d", len(r.Devices))
	}
	// Only the Nexus profile is verified against cited Cisco sources (ADR-0007).
	verified := map[string]bool{"N9K-C93180YC-FX3": true}
	for _, d := range r.Devices {
		if d.ModelProfile == "" || d.ProfileVerified != verified[d.Model] || len(d.ResolvedSHA256) != 64 || !d.InScope {
			t.Errorf("device result %+v", d)
		}
	}
	strict := validate.ValidateBytes(ctx, fixture(t, "mock-estate.yaml"), validate.WithStrict())
	if strict.Valid || !strict.Strict {
		t.Fatal("strict mode must fail on the warning")
	}
}

func TestMockEstateRegions(t *testing.T) {
	for region, want := range map[string]int{"us-central1": 3, "us-east4": 1, "us-west1": 1} {
		r := validate.ValidateBytes(ctx, fixture(t, "mock-estate.yaml"), validate.WithRegion(region))
		n := 0
		for _, d := range r.Devices {
			if d.InScope {
				n++
			}
		}
		if n != want || r.Region != region {
			t.Errorf("%s: %d devices in scope, want %d", region, n, want)
		}
	}
	r := validate.ValidateBytes(ctx, fixture(t, "mock-estate.yaml"), validate.WithRegion("us-central1"))
	if r.Warnings != 0 {
		t.Fatalf("us-central1 has no CLI device, warnings = %v", summary(r))
	}
}

// expectedAllOptions lists the model findings the C9300 profile must raise.
var expectedAllOptions = []string{
	"warning CV5101 c9300-dc1-core01 devices[0].intent.interfaces[9].tunnel",
	"warning CV5101 c9300-dc1-core01 devices[0].intent.interfaces[10].tunnel",
	"warning CV5101 c9300-dc1-core01 devices[0].intent.security.zone_firewall",
	"warning CV5101 c9300-dc1-core01 devices[0].intent.vpn.ikev2",
	"warning CV5101 c9300-dc1-core01 devices[0].intent.vpn.ipsec",
}

func TestDeviceAllOptions(t *testing.T) {
	r := validate.ValidateBytes(ctx, fixture(t, "device-all-options.yaml"))
	got := summary(r)
	want := append([]string{}, expectedAllOptions...)
	sort.Strings(got)
	sort.Strings(want)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if !r.Valid {
		t.Fatal("unverified profile findings must be warnings, not errors")
	}
}

func TestDeviceAllOptionsOnRouter(t *testing.T) {
	doc := strings.Replace(string(fixture(t, "device-all-options.yaml")), "model: C9300-48P", "model: C8300-1N1S-6T", 1)
	r := validate.ValidateBytes(ctx, []byte(doc))
	if r.Errors != 0 {
		t.Fatalf("errors: %v", summary(r))
	}
	for _, want := range []string{"intent.layer2.vlans", "intent.stacking.members", "intent.interfaces[0].poe", "intent.interfaces[0].dot1x"} {
		found := false
		for _, is := range r.Issues {
			if is.Code == validate.CodeModelFeature && strings.HasSuffix(is.Path, want) {
				found = true
			}
		}
		if !found {
			t.Errorf("router profile should flag %s; got %v", want, summary(r))
		}
	}
	if !r.HasCode(validate.CodeModelPort) {
		t.Error("switch ports must not exist on the router")
	}
	for _, is := range r.Issues {
		if strings.Contains(is.Path, "vpn") {
			t.Errorf("router can run VPN, got %v", is)
		}
	}
}

func TestInvalidFixtures(t *testing.T) {
	dir := filepath.Join(testutil.RepoRoot(t), "testdata", "configs", "invalid")
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) == 0 {
		t.Fatalf("no invalid fixtures: %v", err)
	}
	for _, e := range entries {
		t.Run(e.Name(), func(t *testing.T) {
			b := fixture(t, "invalid", e.Name())
			first, _, _ := strings.Cut(string(b), "\n")
			// header: "# expect: CODE @ path"
			code, path, _ := strings.Cut(strings.TrimPrefix(first, "# expect:"), "@")
			code, path = strings.TrimSpace(code), strings.TrimSpace(path)
			r := validate.ValidateBytes(ctx, b)
			found := false
			for _, is := range r.Issues {
				found = found || (is.Code == code && is.Path == path && is.Severity == validate.SeverityError)
			}
			if r.Valid || path == "" || !found {
				t.Fatalf("want error %s at %s, got %v", code, path, summary(r))
			}
		})
	}
}

type customRule struct{}

func (customRule) Code() string { return "XX9001" }
func (customRule) Check(_ context.Context, c *validate.Context) []validate.Issue {
	var out []validate.Issue
	for i, d := range c.Devices {
		if c.InScope(i) && d.Target.Site == "" {
			out = append(out, validate.Issue{Code: "XX9001", Severity: validate.SeverityError, Device: d.Target.Device, Message: "site required"})
		}
		_ = c.Profile(i)
	}
	return out
}

func TestWithRules(t *testing.T) {
	r := validate.ValidateBytes(ctx, fixture(t, "mock-estate.yaml"), validate.WithRules(customRule{}))
	if !r.Valid {
		t.Fatalf("all fixture devices have a site: %v", summary(r))
	}
	doc := strings.Replace(string(fixture(t, "mock-estate.yaml")), "      site: dc1\n", "", 1)
	r = validate.ValidateBytes(ctx, []byte(doc), validate.WithRules(customRule{}))
	if r.Valid || !r.HasCode("XX9001") {
		t.Fatal("custom rule not applied")
	}
}

func TestWithModelCatalog(t *testing.T) {
	fsys := fstest.MapFS{"p.yaml": {Data: []byte(`apiVersion: gleipnet/v1
kind: ModelProfile
name: strict-c9300
models: [C9300-48P]
platform: iosxe
verified: true
source: {url: "https://example.invalid/ds", checked: "2026-12-19"}
ports: [{pattern: "GigabitEthernet1/0/{1-48}"}, {pattern: "TenGigabitEthernet1/1/{1-8}"}]
scale: {vlans: 2}
`)}}
	r := validate.ValidateBytes(ctx, fixture(t, "mock-estate.yaml"), validate.WithModelCatalog(fsys))
	if r.Valid {
		t.Fatal("verified profile scale limit must be an error")
	}
	var scale, unknown bool
	for _, is := range r.Issues {
		if is.Code == validate.CodeModelScale && is.Severity == validate.SeverityError && is.Device == "c9300-dc1-acc01" {
			scale = true
		}
		if is.Code == validate.CodeModelUnknown {
			unknown = true
		}
	}
	if !scale || !unknown {
		t.Fatalf("scale=%v unknown=%v: %v", scale, unknown, summary(r))
	}
	bad := fstest.MapFS{"bad.yaml": {Data: []byte("kind: Nope\n")}}
	r = validate.ValidateBytes(ctx, fixture(t, "mock-estate.yaml"), validate.WithModelCatalog(bad))
	if !r.HasCode(validate.CodeModelCatalog) || r.Valid {
		t.Fatal("bad catalog must be reported")
	}
}

func TestValidateParsed(t *testing.T) {
	cs, errs := spec.Parse(fixture(t, "mock-estate.yaml"))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if r := validate.Validate(ctx, cs); !r.Valid {
		t.Fatal(summary(r))
	}
}
