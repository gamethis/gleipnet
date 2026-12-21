package ext_test

import (
	"slices"
	"testing"

	"github.com/gamethis/gleipnet/spec/ext"
)

func TestIndex(t *testing.T) {
	if got := ext.Platforms(); !slices.Equal(got, []string{"iosxe", "nxos", "iosxr", "ios", "frr"}) {
		t.Fatal(got)
	}
	vs := ext.Vendors()
	vs[0].Name = "changed"
	if ext.Vendors()[0].Name != "cisco" {
		t.Fatal("Vendors must return a copy")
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
