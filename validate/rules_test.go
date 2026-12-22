package validate

import (
	"bytes"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/gamethis/gleipnet/platform"
	"github.com/gamethis/gleipnet/platform/fakeplatform"
	"github.com/gamethis/gleipnet/spec"
)

// dev builds a one-device document. target overrides go in extra.
func dev(platform, model, version, intent string, extra ...string) string {
	t := fmt.Sprintf(`{device: r1, region: r, platform: %s, model: %s, software_version: "%s", mgmt_address: 10.0.0.1%s}`,
		platform, model, version, strings.Join(extra, ""))
	doc := "apiVersion: gleipnet/v1\nkind: ConfigSet\ndevices:\n  - target: " + t + "\n"
	if intent != "" {
		doc += "    intent:\n" + indent(intent, 6)
	}
	return doc
}

func indent(s string, n int) string {
	pad := strings.Repeat(" ", n)
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	for i, l := range lines {
		lines[i] = pad + l
	}
	return strings.Join(lines, "\n") + "\n"
}

func onXE(intent string, extra ...string) string {
	return dev("iosxe", "C9300-48P", "17.12.4", intent, extra...)
}

type ruleCase struct {
	name string
	doc  string
	code string // expected code ("" = must have no issue with notCode)
	not  string // code that must NOT appear
}

// runCases validates each case with a fake iosxe registered, so the cases
// run past the platform check as they would in a build with the vendor.
func runCases(t *testing.T, cases []ruleCase) {
	t.Helper()
	withPlatforms(t, fakeplatform.New("iosxe"))
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := ValidateBytes(ctx, []byte(tc.doc))
			if tc.code != "" && !r.HasCode(tc.code) {
				t.Fatalf("want %s, got %v", tc.code, summary(r))
			}
			if tc.not != "" && r.HasCode(tc.not) {
				t.Fatalf("must not raise %s, got %v", tc.not, summary(r))
			}
		})
	}
}

func TestFieldRules(t *testing.T) {
	runCases(t, []ruleCase{
		{"bad ip", onXE("system: {name_servers: [10.0.0.300]}"), CodeAddress, ""},
		{"good ip", onXE("system: {name_servers: [10.0.0.3]}"), "", CodeAddress},
		{"ipv4 given v6", onXE("routing: {bgp: {asn: 1, router_id: \"2001:db8::1\"}}"), CodeAddress, ""},
		{"bad cidr", onXE("interfaces: [{name: Vlan5, ipv4: {address: 10.0.0.1}}]"), CodeAddress, ""},
		{"prefix host bits", onXE("routing: {static_routes: [{prefix: 10.0.0.1/8, next_hop: 10.0.0.2}]}"), CodeAddress, ""},
		{"prefix not prefix", onXE("routing: {static_routes: [{prefix: banana, next_hop: 10.0.0.2}]}"), CodeAddress, ""},
		{"nexthop interface ok", onXE("routing: {static_routes: [{prefix: 10.0.0.0/8, next_hop: Null0}]}"), "", CodeAddress},
		{"nexthop junk", onXE("routing: {static_routes: [{prefix: 10.0.0.0/8, next_hop: \"??\"}]}"), CodeAddress, ""},
		{"bad hostname", onXE("system: {hostname: \"bad_name!\"}"), CodeFormat, ""},
		{"bad version", dev("iosxe", "C9300-48P", "v17", ""), CodeFormat, ""},
		{"bad mac", onXE("layer2: {mac_address_table: {static: [{mac: \"zz\", vlan: 10, interface: Gi1}]}}"), CodeFormat, ""},
		{"colon mac ok", onXE("layer2: {mac_address_table: {static: [{mac: \"00:11:22:33:44:55\", vlan: 10, interface: GigabitEthernet1/0/1}]}}"), "", CodeFormat},
		{"vlan range", onXE("interfaces: [{name: GigabitEthernet1/0/1, mode: access, access_vlan: 5000}]"), CodeVLAN, ""},
		{"vlan list bad", onXE("layer2: {dhcp_snooping: {vlans: \"10,abc\"}}"), CodeVLAN, ""},
		{"vlan list range reversed", onXE("layer2: {dhcp_snooping: {vlans: \"30-10\"}}"), CodeVLAN, ""},
		{"vlan list out of range", onXE("layer2: {dhcp_snooping: {vlans: \"4000-4095\"}}"), CodeVLAN, ""},
		{"vlan list ok", onXE("layer2: {dhcp_snooping: {vlans: \"10, 20-22\"}}"), "", CodeVLAN},
		{"duplicate vlan", onXE("layer2: {vlans: [{id: 10}, {id: 10}]}"), CodeDuplicate, ""},
		{"secret literal", onXE("aaa: {users: [{name: u, secret: hunter2}]}"), CodeSecretLiteral, ""},
		{"secret unresolved", onXE("aaa: {users: [{name: u, secret: \"capture://unresolved/aaa.users.u\"}]}"), CodeSecretUnresolved, ""},
		{"secret ref ok", onXE("aaa: {users: [{name: u, secret: \"env://U_SECRET\"}]}"), "", CodeSecretLiteral},
		{"firmware checked", onXE("", "") + "    firmware: {target_version: \"bad version\", image: x}\n", CodeFormat, ""},
	})
}

// TestAvailableOn lists the registered platforms that answer a feature.
// The per-platform rule cases need real vendors and run in
// cmd/gleip/vendortests/validate.
func TestAvailableOn(t *testing.T) {
	xe, nx, xr := fakeplatform.New("xe"), fakeplatform.New("nx"), fakeplatform.New("xr")
	delete(nx.Features, "native.cli")
	withPlatforms(t, xe, nx, xr)
	if ValidInterfaceName("junos", "ge-0/0/0") {
		t.Fatal("unknown platform must not match")
	}
	if got := availableOn("native.cli"); got != "xe, xr" {
		t.Fatal(got)
	}
	if got := availableOn("no.such.feature"); got != "none" {
		t.Fatal(got)
	}
}

// TestEveryEmittedFeatureIsCore reads every feature name Features can emit,
// literal or built from the tunnel type enum, and checks it is a core
// feature. TestFeaturesCoverage, in cmd/gleip/vendortests/validate, sees
// only the names its document reaches.
func TestEveryEmittedFeatureIsCore(t *testing.T) {
	src, err := os.ReadFile("features.go")
	if err != nil {
		t.Fatal(err)
	}
	lits := regexp.MustCompile(`use\("([^"]+)",`).FindAllSubmatch(src, -1)
	if len(lits) < 50 {
		t.Fatalf("found %d use(...) calls; the pattern no longer matches features.go", len(lits))
	}
	names := []string{}
	for _, m := range lits {
		names = append(names, string(m[1]))
	}
	f, ok := reflect.TypeFor[spec.Tunnel]().FieldByName("Type")
	if !ok || !bytes.Contains(src, []byte(`use("tunnel."+ifc.Tunnel.Type`)) {
		t.Fatal("tunnel features are no longer built from spec.Tunnel.Type: update this test")
	}
	for _, typ := range strings.Split(f.Tag.Get("enum"), "|") {
		names = append(names, "tunnel."+typ)
	}
	for _, n := range names {
		if !platform.IsFeature(n) {
			t.Errorf("Features can emit %s, which is not a core feature: CV3002 would block it on every platform", n)
		}
	}
}
