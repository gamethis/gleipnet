# 0040. Layer 2 depth: MST, STP defaults, Q-in-Q, port-channel tuning, REP, trunk hardening

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 3/5/7/10
- Goals served (ADR-0012): safety, infrastructure as code
- Source: review of Cisco configuration guides and hardening guides, 2026-12-19. Partly checked against cisco.com search results on 2026-12-19 (pages not opened in full); see Verification.

## Context

Catalyst, Nexus and Catalyst 2960-X Layer 2 configuration guides cover features beyond today's `spanning_tree` (mode, priorities, defaults) and `channel_group`.

## Decision

Add:
- MST: region name, revision, instance-to-VLAN map, per-instance priority; pathcost method; BPDU filter default; per-port guard root/loop, cost and port priority.
- Q-in-Q (`dot1q-tunnel` port mode), Layer 2 protocol tunnelling (CDP/STP/LLDP/VTP), tunnel ethertype.
- Port-channels: min-links, max-bundle, load-balance hash, LACP fast-switchover, suspend-individual.
- REP segments (Catalyst 9300/9500 17.x and IE; max 26 segments per switch; not on the same segment as STP).
- Trunk hardening: `nonegotiate`, `vlan dot1q tag native`.
- Global system MTU (jumbo; command per platform unverified).
- Flex Links: out of scope. Classic Flex Links is not in IOS XE 16.x+ on Catalyst 9000; its successor Flexlink+ (16.12.1+, L2 trunks and port-channels only) is also out of scope.

## Verification (2026-12-19)

Source: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-15/configuration_guide/lyr2/b_1715_lyr2_9300_cg/configuring_resilient_ethernet_protocol.html

Verified: REP on Catalyst 9300 17.x (`rep segment`, `rep admin vlan`, `rep preempt delay`, `rep block port`, `rep stcn`); Flexlink+ on Catalyst 9300/9500 17.x (https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-16/configuration_guide/lyr2/b_1716_lyr2_9300_cg/configuring_flexlink_.html).

Still unverified: MST commands, pathcost method, bpdufilter default, dot1q-tunnel, l2protocol-tunnel, min-links, max-bundle, load-balance, lacp fast-switchover, suspend-individual, nonegotiate, vlan dot1q tag native, system mtu; all Catalyst 2960-X and NX-OS commands.

Second pass (Catalyst 9300 17.12 command reference, https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-12/command_reference/b_1712_9300_cr/layer_2_3_commands.html): verified MST `name`, `revision <0-65535>`, `instance <id> vlans <range>`; `l2protocol-tunnel [drop-threshold|shutdown-threshold] [cdp|stp|vtp] [lldp] [point-to-point [pagp|lacp|udld]]`; `port-channel min-links <2-8>` (2-4 above Po128); `lacp max-bundle <n>`; `port-channel load-balance` and `port-channel load-balance extended {dst-ip|dst-mac|dst-port|ipv6-label|l3-proto|src-ip|src-mac|src-port}`; `lacp fast-switchover [dampening <s>]`.

NX-OS 10.6(x): verified MST (`spanning-tree mode mst`, `spanning-tree mst configuration`, `name`, `revision`, `instance <id> vlan <range>`; `exit` commits, `abort` discards), `port-channel load-balance [method] {...} [rotate <n>]`, `lacp suspend-individual` on by default (https://www.cisco.com/c/en/us/td/docs/dcn/nx-os/nexus9000/106x/configuration/layer-2-switching/ and https://www.cisco.com/c/en/us/td/docs/dcn/nx-os/nexus9000/106x/configuration/interfaces/). `system jumbomtu <1500-9216, even>` verified (default 9216).

IOS XE third pass (Catalyst 9300 17.12 guides): verified `spanning-tree mst configuration`, `spanning-tree mst <0-4094> priority <0-61440 step 4096>`, `spanning-tree portfast bpdufilter default`, `switchport mode dot1q-tunnel`, `vlan dot1q tag native`, `port-channel standalone-disable`, `switchport nonegotiate` (not on port-channels), `system mtu <1500-9198>` (default 1500). Catalyst 2960-X 15.2(2)E: `system mtu {<1500-1998>|jumbo <1500-9000>}`, reload required. `spanning-tree pathcost method` keywords not seen (default short).
