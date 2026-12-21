package validate

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gamethis/gleipnet/platform"
	"github.com/gamethis/gleipnet/platform/fakeplatform"
)

// withPlatforms makes the validator see only the given descriptors, as a
// build that registers just those would.
func withPlatforms(t *testing.T, ds ...platform.Descriptor) {
	t.Helper()
	reg := map[string]platform.Descriptor{}
	var names []string
	for _, d := range ds {
		reg[d.Name] = d
		names = append(names, d.Name)
	}
	oldLookup, oldNames := lookupPlatform, registeredPlatforms
	lookupPlatform = func(n string) (platform.Descriptor, bool) { d, ok := reg[n]; return d, ok }
	registeredPlatforms = func() []string { return names }
	t.Cleanup(func() { lookupPlatform, registeredPlatforms = oldLookup, oldNames })
}

func issueWith(r *Report, code string) *Issue {
	for i := range r.Issues {
		if r.Issues[i].Code == code {
			return &r.Issues[i]
		}
	}
	return nil
}

// TestNotInBuild: a known platform no plugin registered fails with CV3007
// and nothing else that depends on the platform's data (ADR-0056 section 5).
func TestNotInBuild(t *testing.T) {
	withPlatforms(t)
	doc := onXE(`routing: {static_routes: [{prefix: 0.0.0.0/0, next_hop: 10.0.0.9, vrf: Mgmt-vrf}]}
scope: full
layer2: {vlans: [{id: 1002}]}
interfaces: [{name: GigabitEthernet1/0/1}]`)
	r := ValidateBytes(ctx, []byte(doc))
	is := issueWith(r, CodeNotInBuild)
	if is == nil || r.Valid {
		t.Fatalf("want CV3007, got %v", summary(r))
	}
	want := "import github.com/gamethis/gleipnet/plugins/cisco/iosxe or build with the cisco vendor"
	if is.Path != "devices[0].target.platform" || !strings.Contains(is.Message, want) {
		t.Fatalf("CV3007 = %+v", is)
	}
	for _, c := range []string{CodeUndefinedRef, CodeVLAN, CodeLockout, CodeInterfaceName, CodePlatformFeature} {
		if r.HasCode(c) {
			t.Errorf("%s needs the platform's data and must not fire: %v", c, summary(r))
		}
	}
	if !r.HasCode(CodeModelUnknown) {
		t.Errorf("no profile can load without the plugin: %v", summary(r))
	}

	if got := notInBuild("junos"); got != "platform junos is not in this build (registered: none)" {
		t.Error(got)
	}
	if got := notInBuild("frr"); !strings.Contains(got, "import github.com/gamethis/gleipnet/plugins/frr or") {
		t.Error(got)
	}
}

// TestUnansweredFeature: a feature the platform's plugin does not answer is
// CV3002, never a skip (ADR-0056 section 2).
func TestUnansweredFeature(t *testing.T) {
	d := fakeplatform.New("iosxe")
	delete(d.Features, "routing.bgp")
	d.Features["routing.ospf"] = false
	withPlatforms(t, d)
	r := ValidateBytes(ctx, []byte(onXE("routing: {bgp: {asn: 1}, ospf: [{process: 1}]}")))
	var unanswered, unavailable bool
	for _, is := range r.Issues {
		if is.Code != CodePlatformFeature {
			continue
		}
		unanswered = unanswered || strings.Contains(is.Message, "does not say whether iosxe can run routing.bgp")
		unavailable = unavailable || strings.Contains(is.Message, "routing.ospf is not available on iosxe (available on: none)")
	}
	if !unanswered || !unavailable {
		t.Fatalf("want both CV3002 forms, got %v", summary(r))
	}
}

// TestFakePlatform: the core rules run on any registered descriptor.
func TestFakePlatform(t *testing.T) {
	d := fakeplatform.New("iosxe")
	d.ReservedVLANs = []platform.VLANRange{{Low: 7, High: 7}}
	d.Lockout = []string{platform.LockoutUsers}
	withPlatforms(t, d)
	r := ValidateBytes(ctx, []byte(onXE("scope: full\nlayer2: {vlans: [{id: 7}, {id: 8}]}\ninterfaces: [{name: x1}]", ", transport_preference: [sshcli]")))
	if !r.HasCode(CodeVLAN) || !r.HasCode(CodeLockout) || r.HasCode(CodeInterfaceName) || r.HasCode(CodeTransport) {
		t.Fatalf("got %v", summary(r))
	}
	if is := issueWith(r, CodeLockout); !strings.Contains(is.Message, "lacks aaa.users;") {
		t.Fatalf("lockout must list only what the platform asks for: %s", is.Message)
	}
	if IsVirtualInterface("iosxe", "Vlan1") {
		t.Fatal("a platform with no virtual pattern has only ports")
	}
}

// TestPluginModels: each plugin's profiles load for its own platform only.
func TestPluginModels(t *testing.T) {
	profile := func(plat string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte("apiVersion: gleipnet/v1\nkind: ModelProfile\nname: p-" + plat +
			"\nmodels: [M-" + plat + "]\nplatform: " + plat + "\nverified: false\nsource: {url: u, checked: c}\n")}
	}
	xe, nx, bare := fakeplatform.New("iosxe"), fakeplatform.New("nxos"), fakeplatform.New("ios")
	xe.Models = fstest.MapFS{"a.yaml": profile("iosxe"), "b.yaml": profile("nxos")}
	nx.Models = fstest.MapFS{}
	withPlatforms(t, xe, nx, bare)
	cat, issues := loadCatalog(nil)
	if len(cat.Profiles()) != 1 || cat.Lookup("iosxe", "M-iosxe") == nil {
		t.Fatalf("profiles = %v", cat.Profiles())
	}
	if len(issues) != 1 || issues[0].Path != "iosxe:b.yaml" || !strings.Contains(issues[0].Message, "for nxos but ships with the iosxe plugin") {
		t.Fatalf("issues = %v", issues)
	}
}
