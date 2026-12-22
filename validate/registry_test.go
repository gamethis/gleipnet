package validate

import (
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gamethis/gleipnet/platform"
	"github.com/gamethis/gleipnet/platform/fakeplatform"
	"github.com/gamethis/gleipnet/spec/ext"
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

	withPlatforms(t, fakeplatform.New("ios"))
	_, set := parseResolve(t, dev("frr", "frr", "10.4.1", ""))
	set.Devices[0].Target.Platform = "junos" // only Go code can build this
	r = Validate(ctx, set)
	if is := issueWith(r, "CV1004"); is == nil || is.Message != `platform "junos" is not one of: ios` {
		t.Fatalf("an unindexed platform is CV1004: %v", summary(r))
	}
	r = ValidateBytes(ctx, []byte(dev("frr", "frr", "10.4.1", "")))
	if is := issueWith(r, CodeNotInBuild); is == nil || !strings.Contains(is.Message, "import github.com/gamethis/gleipnet/plugins/frr or") {
		t.Fatalf("got %v", summary(r))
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
	withPlatforms(t, d)
	r := ValidateBytes(ctx, []byte(onXE("scope: full\nlayer2: {vlans: [{id: 7}, {id: 8}]}\ninterfaces: [{name: x1}]", ", transport_preference: [sshcli]")))
	if !r.HasCode(CodeVLAN) || !r.HasCode(CodeLockout) || r.HasCode(CodeInterfaceName) || r.HasCode(CodeTransport) {
		t.Fatalf("got %v", summary(r))
	}
	if is := issueWith(r, CodeLockout); !strings.Contains(is.Message, "lacks management.ssh, aaa.users, an interface with mgmt_address") {
		t.Fatalf("a platform that says nothing about access gets the full lockout check: %s", is.Message)
	}
	d.HostOwnsAccess = true
	withPlatforms(t, d)
	if r := ValidateBytes(ctx, []byte(onXE("scope: full"))); r.HasCode(CodeLockout) {
		t.Fatalf("host-owned access needs no lockout check: %v", summary(r))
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

// TestUserCatalogOtherVendors: a shared catalog may hold profiles of vendors
// the build leaves out; only an unknown platform is an error.
func TestUserCatalogOtherVendors(t *testing.T) {
	withPlatforms(t, fakeplatform.New("iosxe"), fakeplatform.New("frr"))
	body := func(name, model, plat string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte("kind: ModelProfile\nname: " + name + "\nmodels: [" + model + "]\nplatform: " + plat + "\n")}
	}
	shared := fstest.MapFS{
		"xe.yaml":  body("xe", "BOX-1", "iosxe"),
		"frr.yaml": body("f", "BOX-1", "frr"), // same SKU, other platform
		"nx.yaml":  body("nx", "N9K", "nxos"), // known vendor, not in this build
	}
	cat, err := LoadCatalog(shared)
	if err != nil {
		t.Fatal(err)
	}
	if len(cat.Profiles()) != 2 || cat.Lookup("iosxe", "box-1").Name != "xe" || cat.Lookup("frr", "BOX-1").Name != "f" || cat.Lookup("nxos", "N9K") != nil {
		t.Fatalf("profiles = %v", cat.Profiles())
	}
	shared["junos.yaml"] = body("j", "MX", "junos")
	if _, err := LoadCatalog(shared); err == nil || !strings.Contains(err.Error(), `platform "junos", which is not in this build`) {
		t.Fatalf("an unknown platform must fail: %v", err)
	}
	if _, err := LoadCatalog(fstest.MapFS{"a.yaml": body("a", "M", "iosxe"), "b.yaml": body("b", "m", "iosxe")}); err == nil ||
		!strings.Contains(err.Error(), "model m on iosxe already defined by profile a") {
		t.Fatalf("a duplicate on one platform must fail: %v", err)
	}
	empty, _ := LoadCatalog(fstest.MapFS{})
	if empty.Profiles() == nil {
		t.Fatal("Profiles must be [] not null in JSON")
	}
}

// TestPluginProfileForUnbuiltVendor: a plugin that ships a profile for
// another known platform is a catalog error even when that platform is not
// in the build. Only a user catalog may skip such profiles.
func TestPluginProfileForUnbuiltVendor(t *testing.T) {
	xe := fakeplatform.New("iosxe")
	xe.Models = fstest.MapFS{"c.yaml": &fstest.MapFile{Data: []byte(
		"apiVersion: gleipnet/v1\nkind: ModelProfile\nname: misfiled\nmodels: [R1]\nplatform: frr\nverified: false\nsource: {url: u, checked: c}\n")}}
	withPlatforms(t, xe)
	cat, issues := loadCatalog(nil)
	if len(cat.Profiles()) != 0 || len(issues) != 1 || issues[0].Path != "iosxe:c.yaml" ||
		!strings.Contains(issues[0].Message, `platform "frr", which is not in this build`) {
		t.Fatalf("profiles %v, issues %v", cat.Profiles(), issues)
	}
	if r := ValidateBytes(ctx, []byte(onXE(""))); r.Valid || !r.HasCode(CodeModelCatalog) {
		t.Fatalf("a broken plugin catalog must fail validation: %v", summary(r))
	}
}

// TestMixedBuild: in one config set, a device whose platform is not in the
// build fails with CV3007 alone, while a device on a registered platform
// still gets every platform check, and cross-device checks still run.
func TestMixedBuild(t *testing.T) {
	frr := fakeplatform.New("frr")
	frr.InterfaceName = regexp.MustCompile(`^eth\d+$`)
	withPlatforms(t, frr)
	doc := `apiVersion: gleipnet/v1
kind: ConfigSet
devices:
  - target: {device: a, region: r, platform: iosxe, model: C9300-48P, software_version: "17.12.4", mgmt_address: 10.0.0.1}
    intent:
      scope: full
      interfaces: [{name: Gi1}]
  - target: {device: b, region: r, platform: frr, model: frr, software_version: "10.4.1", mgmt_address: 10.0.0.1}
    intent:
      scope: full
      interfaces: [{name: Gi1}]
`
	r := ValidateBytes(ctx, []byte(doc))
	at := func(code, path string) bool {
		for _, is := range r.Issues {
			if is.Code == code && is.Path == path {
				return true
			}
		}
		return false
	}
	for _, want := range []struct {
		code, path string
		fire       bool
	}{
		{CodeNotInBuild, "devices[0].target.platform", true},
		{CodeNotInBuild, "devices[1].target.platform", false},
		{CodeInterfaceName, "devices[0].intent.interfaces[0].name", false},
		{CodeInterfaceName, "devices[1].intent.interfaces[0].name", true},
		{CodeLockout, "devices[0].intent.scope", false},
		{CodeLockout, "devices[1].intent.scope", true},
	} {
		if at(want.code, want.path) != want.fire {
			t.Errorf("%s at %s: want fired=%v, got %v", want.code, want.path, want.fire, summary(r))
		}
	}
	if !r.HasCode(CodeDupMgmt) || r.Valid {
		t.Fatalf("cross-device checks must still run: %v", summary(r))
	}
}

// TestCoreCodesOutsideVendorBlocks: vendor rule codes come from their own
// blocks (ADR-0056 section 7); no built-in code may sit in one.
func TestCoreCodesOutsideVendorBlocks(t *testing.T) {
	for _, v := range ext.Vendors() {
		for _, r := range Rules() {
			if v.InBlock(r.Code) {
				t.Errorf("core code %s is in the %s vendor block", r.Code, v.Name)
			}
		}
	}
}

// TestFeatureReportedOnce: a feature used in many places gets one CV3002 per
// device, at its first use, whether the plugin says no or says nothing.
func TestFeatureReportedOnce(t *testing.T) {
	d := fakeplatform.New("iosxe")
	d.Features["fhrp.hsrp"] = false
	delete(d.Features, "fhrp.vrrp")
	withPlatforms(t, d)
	r := ValidateBytes(ctx, []byte(onXE(`interfaces:
  - {name: Vlan10, ipv4: {address: 10.0.10.2/24}, hsrp: [{group: 1, vip: 10.0.10.1}], vrrp: [{group: 1, vip: 10.0.10.1}]}
  - {name: Vlan20, ipv4: {address: 10.0.20.2/24}, hsrp: [{group: 2, vip: 10.0.20.1}], vrrp: [{group: 2, vip: 10.0.20.1}]}`)))
	var paths []string
	for _, is := range r.Issues {
		if is.Code == CodePlatformFeature {
			paths = append(paths, is.Path)
		}
	}
	if len(paths) != 2 || !strings.HasPrefix(paths[0], "devices[0].intent.interfaces[0].") || !strings.HasPrefix(paths[1], "devices[0].intent.interfaces[0].") {
		t.Fatalf("want one CV3002 for hsrp and one for vrrp, both at the first interface; got %v", summary(r))
	}
}
