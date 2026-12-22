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

func runCases(t *testing.T, cases []ruleCase) {
	t.Helper()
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

func TestSemanticRules(t *testing.T) {
	runCases(t, []ruleCase{
		{"reserved vlan iosxe", onXE("layer2: {vlans: [{id: 1002}]}"), CodeVLAN, ""},
		{"reserved vlan ok on nxos", dev("nxos", "N9K-C93180YC-FX3", "10.4.3", "layer2: {vlans: [{id: 1002}]}"), "", CodeVLAN},
		{"switchport plus ip", onXE("interfaces: [{name: GigabitEthernet1/0/1, mode: access, ipv4: {address: 10.1.1.1/24}}]"), CodeSwitchportRouted, ""},
		{"trunk vlans on access", onXE("interfaces: [{name: GigabitEthernet1/0/1, mode: access, trunk_vlans: [5]}]"), CodeSwitchportRouted, ""},
		{"access vlan on trunk", onXE("interfaces: [{name: GigabitEthernet1/0/1, mode: trunk, access_vlan: 5}]"), CodeSwitchportRouted, ""},
		{"hsrp outside", onXE("interfaces: [{name: Vlan10, ipv4: {address: 10.1.1.2/24}, hsrp: [{group: 1, vip: 10.2.2.1}]}]"), CodeFHRPSubnet, ""},
		{"vrrp inside", onXE("interfaces: [{name: Vlan10, ipv4: {address: 10.1.1.2/24}, vrrp: [{group: 1, vip: 10.1.1.1}]}]"), "", CodeFHRPSubnet},
		{"gre no dest", onXE("interfaces: [{name: Tunnel1, tunnel: {type: gre, source: Loopback0}}]"), CodeTunnel, ""},
		{"vti incomplete", onXE("interfaces: [{name: Tunnel1, tunnel: {type: ipsec-vti, source: Loopback0}}]"), CodeTunnel, ""},
		{"dmvpn no nhrp", onXE("interfaces: [{name: Tunnel1, tunnel: {type: dmvpn, source: Loopback0, destination: 10.9.9.9}}]"), CodeTunnel, ""},
		{"dmvpn spoke no nhs", onXE("interfaces: [{name: Tunnel1, tunnel: {type: dmvpn, source: Loopback0, nhrp: {network_id: 1, role: spoke}}}]"), CodeTunnel, ""},
		{"overlap", onXE("interfaces: [{name: Vlan10, ipv4: {address: 10.1.1.1/24}}, {name: Vlan11, ipv4: {address: 10.1.1.9/25}}]"), CodeOverlap, ""},
		{"same addr", onXE("interfaces: [{name: Loopback1, ipv4: {address: 10.9.9.9/32}}, {name: Loopback2, ipv4: {address: 10.9.9.9/32}}]"), CodeOverlap, ""},
		{"overlap other vrf ok", onXE("routing: {vrfs: [{name: A}]}\ninterfaces: [{name: Vlan10, ipv4: {address: 10.1.1.1/24}}, {name: Vlan11, vrf: A, ipv4: {address: 10.1.1.9/24}}]"), "", CodeOverlap},
		{"bgp asn", onXE("routing: {bgp: {asn: 0}}"), CodeBGP, ""},
		{"bgp no remote as", onXE("routing: {bgp: {asn: 1, neighbors: [{address: 10.0.0.2}]}}"), CodeBGP, ""},
		{"bgp remote as range", onXE("routing: {bgp: {asn: 1, neighbors: [{address: 10.0.0.2, remote_as: 5000000000}]}}"), CodeBGP, ""},
		{"bgp peer group as ok", onXE("routing: {bgp: {asn: 1, peer_groups: [{name: G, remote_as: 2}], neighbors: [{address: 10.0.0.2, peer_group: G}]}}"), "", CodeBGP},
		{"bgp timers", onXE("routing: {bgp: {asn: 1, timers: {keepalive_s: 30, hold_s: 60}}}"), CodeBGP, ""},
		{"lockout", onXE("scope: full"), CodeLockout, ""},
		{"lockout satisfied", onXE("scope: full\nmanagement: {ssh: {version: 2}}\naaa: {users: [{name: a, secret: \"env://A\"}]}\ninterfaces: [{name: Vlan99, ipv4: {address: 10.0.0.1/24}}]"), "", CodeLockout},
		{"lockout bad mgmt", strings.Replace(onXE("scope: full"), "10.0.0.1}", "nope}", 1), CodeLockout, ""},
		{"firmware same", onXE("") + "    firmware: {target_version: \"17.12.4\", image: x}\n", CodeFirmware, ""},
		{"firmware older", onXE("") + "    firmware: {target_version: \"17.9.1\", image: x}\n", CodeFirmware, ""},
		{"firmware newer", onXE("") + "    firmware: {target_version: \"17.15.1\", image: x}\n", "", CodeFirmware},
	})
}

func TestReferenceRules(t *testing.T) {
	ok := func(name, intent string) ruleCase { return ruleCase{name, onXE(intent), "", CodeUndefinedRef} }
	bad := func(name, intent string) ruleCase { return ruleCase{name, onXE(intent), CodeUndefinedRef, ""} }
	runCases(t, []ruleCase{
		bad("vrf", "interfaces: [{name: Vlan1, vrf: NOPE}]"),
		ok("builtin vrf", "interfaces: [{name: Vlan1, vrf: Mgmt-vrf}]"),
		bad("acl in", "interfaces: [{name: Vlan1, acl_in: NOPE}]"),
		bad("acl out", "interfaces: [{name: Vlan1, acl_out: NOPE}]"),
		bad("service policy", "interfaces: [{name: Vlan1, qos: {service_policy_in: P, service_policy_out: P}}]"),
		bad("ipsec profile", "interfaces: [{name: Tunnel1, tunnel: {type: ipsec-vti, source: Loopback0, destination: 10.1.1.1, ipsec_profile: NOPE, vrf: NOPE}}]"),
		bad("hsrp track", "interfaces: [{name: Vlan1, hsrp: [{group: 1, vip: 10.0.0.1, track: [{object: 7}]}]}]"),
		bad("vty acl", "management: {lines: {vty: [{range: \"0 4\", access_class_in: NOPE}]}}"),
		bad("gnmi tp", "management: {gnmi: {enabled: true, trustpoint: NOPE}}"),
		bad("aaa server", "aaa: {tacacs: {servers: [{name: A, address: 10.0.0.9}], groups: [{name: G, servers: [B], vrf: NOPE}]}}"),
		ok("aaa server ok", "aaa: {radius: {servers: [{name: A, address: 10.0.0.9}], groups: [{name: G, servers: [A]}]}}"),
		bad("static vrf", "routing: {static_routes: [{prefix: 10.0.0.0/8, next_hop: Null0, vrf: NOPE}]}"),
		bad("static track", "routing: {static_routes: [{prefix: 10.0.0.0/8, next_hop: Null0, track: 9}]}"),
		bad("ospf rm", "routing: {ospf: [{process: 1, vrf: NOPE, redistribute: [{protocol: static, route_map: NOPE}]}]}"),
		bad("ospfv3 rm", "routing: {ospfv3: [{process: 1, redistribute: [{protocol: static, route_map: NOPE}]}]}"),
		bad("bgp peer group", "routing: {bgp: {asn: 1, neighbors: [{address: 10.0.0.2, peer_group: NOPE, vrf: NOPE}]}}"),
		bad("bgp af", "routing: {bgp: {asn: 1, address_families: [{afi: ipv4-unicast, vrf: NOPE, redistribute: [{protocol: connected, route_map: NOPE}], neighbors: [{address: 10.0.0.2, route_map_in: A, route_map_out: B, prefix_list_in: C, prefix_list_out: D}]}]}}"),
		bad("route map match", "routing: {policy: {route_maps: [{name: R, entries: [{seq: 1, action: permit, match: {prefix_list: A, community_list: B, as_path_list: C, acl: D}}]}]}}"),
		ok("route map no match", "routing: {policy: {route_maps: [{name: R, entries: [{seq: 1, action: permit}]}]}}"),
		bad("pbr acl", "routing: {policy: {pbr: [{name: P, entries: [{seq: 1, action: permit, match: {acl: NOPE}}]}]}}"),
		bad("track sla", "routing: {fhrp_tracking: {track: [{id: 1, type: ip-sla, sla: 4}]}}"),
		ok("track sla ok", "routing: {fhrp_tracking: {ip_sla: [{id: 4, type: icmp-echo, destination: 10.0.0.9}], track: [{id: 1, type: ip-sla, sla: 4}, {id: 2, type: interface, interface: Vlan1}]}}"),
		bad("zones", "security: {zone_firewall: {zones: [A], zone_members: [{interface: Vlan1, zone: B}], zone_pairs: [{source: A, destination: C, policy: P}]}}"),
		bad("ikev2", "vpn: {ikev2: {policies: [{name: P, proposals: [X]}], profiles: [{name: F, match_identity_remote: 1.1.1.1, keyring: K, trustpoint: T}]}}"),
		bad("ipsec", "vpn: {ipsec: {profiles: [{name: P, transform_sets: [X], ikev2_profile: Y}], crypto_maps: [{name: M, seq: 1, peer: 10.1.1.1, acl: A, transform_sets: [X], ikev2_profile: Y, interface: Vlan1}]}}"),
		bad("flexvpn", "vpn: {flexvpn: {role: client, ikev2_profile: NOPE}}"),
		bad("nat", "nat: {dynamic: [{acl: A, pool: P, route_map: R, vrf: V}], static: [{inside_local: 10.0.0.1, inside_global: 1.1.1.1, vrf: V}]}"),
		bad("qos", "qos: {class_maps: [{name: C, match_any: [{acl: NOPE}]}], policy_maps: [{name: P, classes: [{class: NOPE}]}]}"),
		ok("class-default", "qos: {policy_maps: [{name: P, classes: [{class: class-default}]}]}"),
		bad("ntp", "services: {ntp: {vrf: NOPE, servers: [{address: 10.0.0.9, key: 3, vrf: NOPE}]}}"),
		ok("ntp key ok", "services: {ntp: {keys: [{id: 3, algorithm: md5, key: \"env://K\"}], servers: [{address: 10.0.0.9, key: 3}]}}"),
		bad("syslog vrf", "services: {syslog: {hosts: [{address: 10.0.0.9, vrf: NOPE}]}}"),
		bad("snmp", "services: {snmp: {communities: [{name: \"env://C\", access: ro, acl: NOPE}], v3_groups: [{name: G, security: priv, read_view: V, write_view: W}], v3_users: [{name: u, group: NOPE}]}}"),
		bad("netflow", "visibility: {netflow: {exporters: [{name: E, destination: 10.0.0.9, transport_udp: 2055, vrf: NOPE}], monitors: [{name: M, record: NOPE, exporters: [NOPE]}]}}"),
		bad("vpc vrf", "nxos: {vpc: {domain: 1, peer_keepalive: 10.0.0.9, keepalive_vrf: NOPE, peer_link: port-channel1}}"),
	})
}

func TestPlatformRules(t *testing.T) {
	runCases(t, []ruleCase{
		{"controller", onXE("", ", mode: controller"), CodeControllerMode, ""},
		{"autonomous", onXE("", ", mode: autonomous"), "", CodeControllerMode},
		{"nxapi on xe", onXE("management: {nxapi: true}"), CodePlatformFeature, ""},
		{"restconf on nxos", dev("nxos", "N9K-C93180YC-FX3", "10.4.3", "management: {restconf: true, netconf: true}"), CodePlatformFeature, ""},
		{"dmvpn on xr", dev("iosxr", "ASR-9901", "7.11.2", "interfaces: [{name: tunnel-ip1, tunnel: {type: dmvpn, source: Loopback0, nhrp: {network_id: 1, role: hub}}}]"), CodePlatformFeature, ""},
		{"sflow on xe", onXE("visibility: {sflow: {collector: 10.0.0.9}}"), CodePlatformFeature, ""},
		{"vpc on xe", onXE("nxos: {features: [bgp]}"), CodePlatformFeature, ""},
		{"bad if name xe", onXE("interfaces: [{name: Ethernet1/1/1/1/x}]"), CodeInterfaceName, ""},
		{"bad if name nxos", dev("nxos", "N9K-C93180YC-FX3", "10.4.3", "interfaces: [{name: GigabitEthernet1/0/1}]"), CodeInterfaceName, ""},
		{"good if name xr", dev("iosxr", "ASR-9901", "7.11.2", "interfaces: [{name: MgmtEth0/RSP0/CPU0/0}, {name: Bundle-Ether10.100}]"), "", CodeInterfaceName},
		{"unknown platform names", onXE("interfaces: [{name: Vlan10}]"), "", CodeInterfaceName},
		{"transport", dev("ios", "WS-C2960X-24PS-L", "15.2(7)E9", "", ", transport_preference: [restconf]"), CodeTransport, ""},
		{"transport ok", onXE("", ", transport_preference: [restconf, netconf, gnmi, sshcli]"), "", CodeTransport},
	})
	if ValidInterfaceName("junos", "ge-0/0/0") {
		t.Fatal("unknown platform must not match")
	}
	if got := availableOn("native.cli"); got != "iosxe, nxos, iosxr, ios, frr" {
		t.Fatal(got)
	}
	if got := availableOn("no.such.feature"); got != "none" {
		t.Fatal(got)
	}
}

func TestFeaturesCoverage(t *testing.T) {
	doc := onXE(`management: {restconf: true, netconf: true, nxapi: true, gnmi: {enabled: true}, ssh: {}, http: {}, lines: {}}
system: {domain_name: x.example, timezone: {name: UTC}, archive: {path: "flash:a"}}
aaa: {}
layer2: {vlans: [{id: 5, private_vlan: {type: primary}}], vtp_mode: off, spanning_tree: {mode: mst}, dhcp_snooping: {}, arp_inspection: {}, ip_source_guard: {}, lacp: {}, lldp: {}, cdp: {}, mac_address_table: {}}
stacking: {members: [{number: 1}], stackwise_virtual: {domain: 1}}
interfaces:
  - {name: GigabitEthernet1/0/1, mode: access, poe: {enabled: true}, dot1x: {enabled: true}, port_security: {enabled: true}}
  - {name: GigabitEthernet1/0/3, mtu: 9000, dhcp_client: true, channel_group: {id: 1}, acl_in: A, qos: {}, storm_control: {}, udld: normal, spanning_tree: {}, helper_addresses: [10.0.0.9]}
  - {name: GigabitEthernet1/0/2.5, encapsulation_dot1q: 5, hsrp: [{group: 1, vip: 10.0.0.1}], vrrp: [{group: 2, vip: 10.0.0.2}], nat: inside}
routing:
  vrfs: [{name: V}]
  ospf: [{process: 1}]
  ospfv3: [{process: 2}]
  eigrp: [{name: E, asn: 1}]
  isis: [{tag: I, net: "49.0001.0000.0000.0001.00"}]
  bgp: {asn: 1, address_families: [{afi: l2vpn-evpn}]}
  policy: {pbr: [{name: P, entries: [{seq: 1, action: permit}]}]}
  fhrp_tracking: {ip_sla: [{id: 1, type: icmp-echo, destination: 10.0.0.9}]}
  mpls: {}
  segment_routing: {srv6: {locators: [{name: L, prefix: "2001:db8:1::/48"}], static_sids: [{sid: "2001:db8:1:0:1::/80", locator: L, behavior: ua, interface: eth0, next_hop: "fe80::1"}]}}
  multicast: {routing: true}
security: {acls: [{name: A, type: ipv4-standard, entries: [{seq: 10, action: permit, source: any}]}], object_groups: [{name: O, type: network, members: [10.0.0.1]}], copp: {}, pki_trustpoints: [{name: T}], zone_firewall: {}, urpf: [{interface: Vlan1, mode: loose}]}
vpn: {ikev2: {}, ipsec: {}, flexvpn: {role: client, ikev2_profile: X}}
nat: {static: [{inside_local: 10.0.0.1, inside_global: 1.1.1.1}]}
services: {dhcp_server: {}, dhcp_relay: {}, ntp: {}, syslog: {}, snmp: {}}
qos: {policy_maps: [{name: P, classes: [{class: class-default}]}]}
visibility: {netflow: {}, sflow: {collector: 10.0.0.9}, span: [{session: 1, type: local, source: [{interface: Vlan1}], destination: Gi1}], telemetry: {subscriptions: [{id: 1, xpath: /x, period_cs: 1, receiver: {address: 10.0.0.9, port: 1, protocol: grpc-tcp}}]}}
nxos: {features: [x], vpc: {domain: 1, peer_keepalive: 10.0.0.9, peer_link: Po1}, vxlan_evpn: {source_interface: nve1}}
native: {yang: [{path: /a, op: merge}], nxapi: [{dn: sys}], cli: [x]}`)
	r := ValidateBytes(ctx, []byte(doc))
	cs, _ := parseResolve(t, doc)
	got := map[string]bool{}
	for _, u := range Features(cs) {
		got[u.Feature] = true
	}
	for _, f := range platform.FeatureNames() {
		if !got[f] && f != "tunnel.gre" && f != "tunnel.ipsec-vti" && f != "tunnel.dmvpn" {
			t.Errorf("feature %s never detected", f)
		}
	}
	if !r.HasCode(CodePlatformFeature) {
		t.Error("NX-OS features on iosxe must be flagged")
	}
	// The reverse: every name Features emits is a core feature. checkPlatform
	// blocks an undefined name with CV3002 (the old table skipped it), so a
	// typo here would reject every config that uses the feature.
	for f := range got {
		if !platform.IsFeature(f) {
			t.Errorf("Features emits %s, which is not a core feature", f)
		}
	}
	for _, is := range r.Issues {
		if strings.Contains(is.Message, "is not a feature Gleipnet defines") {
			t.Errorf("%s: %s", is.Path, is.Message)
		}
	}
}

// TestEveryEmittedFeatureIsCore reads every feature name Features can emit,
// literal or built from the tunnel type enum, and checks it is a core
// feature. TestFeaturesCoverage sees only the names its document reaches.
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
