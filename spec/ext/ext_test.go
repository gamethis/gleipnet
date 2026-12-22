package ext_test

import (
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/gamethis/gleipnet/spec"
	"github.com/gamethis/gleipnet/spec/ext"
)

func TestIndex(t *testing.T) {
	if got := ext.Platforms(); !slices.Equal(got, []string{"iosxe", "nxos", "iosxr", "ios", "frr"}) {
		t.Fatal(got)
	}
	vs := ext.Vendors()
	vs[0].Name = "changed"
	vs[0].Platforms[0] = "changed"
	v, _ := ext.VendorOf("frr")
	v.Platforms[0] = "changed"
	if ext.Vendors()[0].Name != "cisco" || ext.Platforms()[0] != "iosxe" || ext.Platforms()[4] != "frr" {
		t.Fatal("Vendors and VendorOf must return copies")
	}
	// Ten blocks fit below CV3000 and CV4000, where core codes start.
	if len(vs) > 10 {
		t.Fatal("an 11th vendor block would overlap core codes: move the block bases first")
	}
	seen := map[string]bool{}
	for _, p := range ext.Platforms() {
		if seen[p] {
			t.Errorf("platform %s is in the index twice", p)
		}
		seen[p] = true
	}
	for i, v := range ext.Vendors() {
		if v.Block != i {
			t.Errorf("%s has block %d; blocks are handed out in order", v.Name, v.Block)
		}
	}
	cisco, ok := ext.VendorOf("nxos")
	if !ok || cisco.Name != "cisco" || cisco.Package("nxos") != "github.com/gamethis/gleipnet/plugins/cisco/nxos" {
		t.Fatalf("%+v", cisco)
	}
	frr, _ := ext.VendorOf("frr")
	if frr.Package("frr") != "github.com/gamethis/gleipnet/plugins/frr" {
		t.Fatal(frr.Package("frr"))
	}
	if _, ok := ext.VendorOf("junos"); ok {
		t.Fatal("junos is not in the index")
	}
}

func TestInBlock(t *testing.T) {
	cisco, _ := ext.VendorOf("iosxe")
	frr, _ := ext.VendorOf("frr")
	for code, want := range map[string][2]bool{
		"CV2500": {true, false}, "CV2549": {true, false}, "CV2550": {false, true}, "CV2599": {false, true},
		"CV3500": {true, false}, "CV3550": {false, true}, "CV2600": {false, false}, "CV2002": {false, false},
		"CV2500x": {false, false}, "XX2500": {false, false}, "CV02500": {false, false},
	} {
		if cisco.InBlock(code) != want[0] || frr.InBlock(code) != want[1] {
			t.Errorf("%s: cisco %v frr %v, want %v", code, cisco.InBlock(code), frr.InBlock(code), want)
		}
	}
}

// TestIndexMatchesSchema: the loader's platform enum and the index must
// name the same platforms. A schema value missing from the index passes the
// loader, then fails as CV1004 instead of CV3007 with no plugin to name; an
// index entry missing from the schema can never be loaded at all.
func TestIndexMatchesSchema(t *testing.T) {
	f, ok := reflect.TypeFor[spec.Target]().FieldByName("Platform")
	if !ok {
		t.Fatal("spec.Target has no Platform field")
	}
	enum := strings.Split(f.Tag.Get("enum"), "|")
	if !slices.Equal(slices.Sorted(slices.Values(enum)), slices.Sorted(slices.Values(ext.Platforms()))) {
		t.Fatalf("schema enum %v, index %v", enum, ext.Platforms())
	}
}

// TestPackagesExist: CV3007 tells the user to import Vendor.Package(p). Each
// such path must be a package in this repository while the vendor is
// in-tree, or the hint sends users to an import that does not compile.
func TestPackagesExist(t *testing.T) {
	const root = "github.com/gamethis/gleipnet/"
	for _, v := range ext.Vendors() {
		if !strings.HasPrefix(v.Module, root+"plugins/") {
			t.Errorf("%s module %s is not under plugins/", v.Name, v.Module)
			continue
		}
		for _, p := range v.Platforms {
			dir := filepath.Join("..", "..", filepath.FromSlash(strings.TrimPrefix(v.Package(p), root)))
			gofiles, _ := filepath.Glob(filepath.Join(dir, "*.go"))
			if len(gofiles) == 0 {
				t.Errorf("%s: %s has no Go package at %s", p, v.Package(p), dir)
			}
		}
	}
}
