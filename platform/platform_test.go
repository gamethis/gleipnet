package platform_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/gamethis/gleipnet/platform"
	"github.com/gamethis/gleipnet/platform/fakeplatform"
)

func TestCheck(t *testing.T) {
	bad := map[string]func(d *platform.Descriptor){
		"must be lowercase": func(d *platform.Descriptor) { d.Name = "IOS-XE" },
		"no interface name": func(d *platform.Descriptor) { d.InterfaceName = nil },
		"unknown feature":   func(d *platform.Descriptor) { d.Features["no.such"] = true },
		"not within 1-4094": func(d *platform.Descriptor) { d.ReservedVLANs = []platform.VLANRange{{Low: 5, High: 4}} },
	}
	for want, mutate := range bad {
		d := fakeplatform.New("p")
		mutate(&d)
		if err := d.Check(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v", want, err)
		}
	}
	d := fakeplatform.New("p")
	d.ReservedVLANs = []platform.VLANRange{{Low: 1, High: 4094}}
	if err := d.Check(); err != nil {
		t.Fatal(err)
	}
	if !d.ReservedVLANs[0].Contains(1) || d.ReservedVLANs[0].Contains(0) {
		t.Fatal("Contains")
	}
}

func mustPanic(t *testing.T, want string, f func()) {
	t.Helper()
	defer func() {
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), want) {
			t.Fatalf("want panic %q, got %v", want, r)
		}
	}()
	f()
}

func TestRegister(t *testing.T) {
	t.Cleanup(platform.ResetForTest())
	platform.Register(fakeplatform.New("zzfake"))
	platform.Register(fakeplatform.New("frr")) // known in the index
	platform.Register(fakeplatform.New("aafake"))
	mustPanic(t, "zzfake registered twice", func() { platform.Register(fakeplatform.New("zzfake")) })
	bad := fakeplatform.New("broken")
	bad.InterfaceName = nil
	mustPanic(t, "no interface name pattern", func() { platform.Register(bad) })

	if d, ok := platform.Lookup("zzfake"); !ok || d.DisplayName != "Fake zzfake" {
		t.Fatal("Lookup")
	}
	if _, ok := platform.Lookup("broken"); ok {
		t.Fatal("an invalid descriptor must not register")
	}
	// Neither the caller of Register nor of Lookup can change the registry.
	d := fakeplatform.New("copied")
	platform.Register(d)
	d.Features["routing.bgp"] = false
	got, _ := platform.Lookup("copied")
	got.Features["routing.ospf"] = false
	got.Transports[0] = "x"
	if again, _ := platform.Lookup("copied"); !again.Features["routing.bgp"] || !again.Features["routing.ospf"] || again.Transports[0] != "sshcli" {
		t.Fatal("registry shares state with its callers")
	}
	// Known platforms come first, in index order, then the rest sorted.
	if got := platform.Names(); !slices.Equal(got, []string{"frr", "aafake", "copied", "zzfake"}) {
		t.Fatal(got)
	}
}

func TestFeatureNames(t *testing.T) {
	names := platform.FeatureNames()
	if len(names) < 40 || !slices.IsSorted(names) || !platform.IsFeature("routing.bgp") || platform.IsFeature("routing") {
		t.Fatalf("FeatureNames = %v", names)
	}
	names[0] = "changed"
	if platform.FeatureNames()[0] == "changed" {
		t.Fatal("FeatureNames must return a copy")
	}
}
