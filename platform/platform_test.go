package platform_test

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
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

// TestCheckBounds pins each edge of Check: a range touching VLAN 0 or 4095,
// and a name that is empty or starts with a digit.
func TestCheckBounds(t *testing.T) {
	for _, tc := range []struct {
		name string
		vlan platform.VLANRange
		want string
	}{
		{"p", platform.VLANRange{Low: 0, High: 10}, "not within 1-4094"},
		{"p", platform.VLANRange{Low: 4000, High: 4095}, "not within 1-4094"},
		{"p", platform.VLANRange{Low: 4094, High: 4094}, ""},
		{"p", platform.VLANRange{Low: 1, High: 1}, ""},
		{"", platform.VLANRange{Low: 1, High: 1}, "must be lowercase"},
		{"1ios", platform.VLANRange{Low: 1, High: 1}, "must be lowercase"},
		{"ios xe", platform.VLANRange{Low: 1, High: 1}, "must be lowercase"},
		{"ios2", platform.VLANRange{Low: 1, High: 1}, ""},
	} {
		d := fakeplatform.New("p")
		d.Name = tc.name
		d.ReservedVLANs = []platform.VLANRange{tc.vlan}
		err := d.Check()
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("%q %v: got %v, want %q", tc.name, tc.vlan, err, tc.want)
		}
	}
}

// TestRegistryCopiesEverySlice: validation reads ReservedVLANs, BuiltinVRFs
// and the interface samples from the registry. No caller of Register or
// Lookup may change them afterwards.
func TestRegistryCopiesEverySlice(t *testing.T) {
	t.Cleanup(platform.ResetForTest())
	d := fakeplatform.New("p")
	d.ReservedVLANs = []platform.VLANRange{{Low: 7, High: 7}}
	platform.Register(d)
	d.ReservedVLANs[0].Low = 1
	d.BuiltinVRFs[0] = "x"
	d.GoodInterfaceNames[0] = "x"
	d.BadInterfaceNames[0] = "x"
	got, _ := platform.Lookup("p")
	got.ReservedVLANs[0].High = 4094
	got.BuiltinVRFs[0] = "y"
	got.GoodInterfaceNames[0] = "y"
	got.BadInterfaceNames[0] = "y"
	again, _ := platform.Lookup("p")
	if again.ReservedVLANs[0] != (platform.VLANRange{Low: 7, High: 7}) || again.BuiltinVRFs[0] != "default" ||
		again.GoodInterfaceNames[0] != "if0" || again.BadInterfaceNames[0] != "if 0" {
		t.Fatalf("registry shares a slice with its callers: %v %v %v %v",
			again.ReservedVLANs, again.BuiltinVRFs, again.GoodInterfaceNames, again.BadInterfaceNames)
	}
}

// TestResetForTest: the restore function brings back exactly the registry
// it saved, so one test's platforms never leak into the next.
func TestResetForTest(t *testing.T) {
	t.Cleanup(platform.ResetForTest())
	platform.Register(fakeplatform.New("kept"))
	restore := platform.ResetForTest()
	if got := platform.Names(); len(got) != 0 {
		t.Fatalf("reset registry holds %v", got)
	}
	if d, ok := platform.Lookup("kept"); ok || d.Name != "" || d.Features != nil {
		t.Fatalf("Lookup of a missing platform = %+v, %v", d, ok)
	}
	platform.Register(fakeplatform.New("temp"))
	restore()
	if got := platform.Names(); !slices.Equal(got, []string{"kept"}) {
		t.Fatalf("after restore: %v", got)
	}
}

// TestRegistryConcurrent: plugins register from init, but a library may
// look platforms up from many goroutines. Run with -race.
func TestRegistryConcurrent(t *testing.T) {
	t.Cleanup(platform.ResetForTest())
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(2)
		go func() {
			defer wg.Done()
			platform.Register(fakeplatform.New(fmt.Sprintf("p%d", i)))
		}()
		go func() {
			defer wg.Done()
			for _, n := range platform.Names() {
				platform.Lookup(n)
			}
		}()
	}
	wg.Wait()
	if got := platform.Names(); len(got) != 8 {
		t.Fatalf("got %v", got)
	}
}

func TestRegistryCopiesRegexps(t *testing.T) {
	t.Cleanup(platform.ResetForTest())
	d := fakeplatform.New("re")
	d.InterfaceName = regexp.MustCompile(`^Gi\d+$`)
	platform.Register(d)
	*d.InterfaceName = *regexp.MustCompile(`.*`)
	got, _ := platform.Lookup("re")
	*got.InterfaceName = *regexp.MustCompile(`.*`)
	if again, _ := platform.Lookup("re"); again.InterfaceName.MatchString("bad name") {
		t.Fatal("registry shares its interface pattern with callers")
	}
}
