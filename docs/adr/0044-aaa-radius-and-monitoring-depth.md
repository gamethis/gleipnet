# 0044. RADIUS detail and monitoring sessions

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 5/7/8
- Goals served (ADR-0012): safety
- Source: review of Cisco configuration guides and hardening guides, 2026-12-19. Partly checked against cisco.com search results on 2026-12-19 (pages not opened in full); see Verification.

## Context

Catalyst security and network management guides cover RADIUS behaviour and RSPAN/ERSPAN, which today's `radius` servers and `span` sessions do not express.

## Decision

- RADIUS: change of authorization (dynamic-author clients, keys by secret ref), dead-criteria and deadtime, load balancing, attribute options (6, 8, 25, 31), accounting update interval; same for TACACS+ where applicable (single-connection, timeout).
- SPAN: RSPAN VLAN and remote destinations; ERSPAN source and destination (destination IP, origin IP, ERSPAN ID, VRF, MTU), filters.

## Verification (2026-12-19)

Source: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-17/configuration_guide/sec/b_1717_sec_9300_cg/configuring_radius.html

Verified: `aaa server radius dynamic-author` (CoA); `radius-server dead-criteria [time 1-120] [tries 1-100]`, effective only when `radius-server deadtime` is set; ERSPAN `monitor session N type erspan-source` with destination `erspan-id`, `ip address`, `origin ip address`, `mtu` — sessions start shut, max 8 source sessions, type cannot change after creation (https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-17/configuration_guide/nmgmt/b_1717_nmgmt_9300_cg/configuring_erspan.html).

Still unverified: ERSPAN destination VRF, radius-server load-balance, radius-server attribute 6/8/25/31, aaa accounting update periodic, TACACS single-connection, RSPAN VLAN.

Second pass (https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-12/command_reference/b_1712_9300_cr/network_management_commands.html): verified ERSPAN destination `vrf <vrf-id>` in `config-mon-erspan-src-dst` mode. RSPAN uses `remote` in `monitor session source|destination`; `remote-span` VLAN command still unverified.

NX-OS 10.6(x): verified `radius-server deadtime <min>` (default 0, max 1440) and per-group `deadtime` overriding it. NX-OS has no RADIUS load-balance command (servers tried in configured order); model load-balance as IOS XE only. NX-OS ERSPAN verified: `monitor session <n> type erspan-source`, `erspan-id <1-1023>`, `vrf`, `destination ip` (one per session), `source interface ... [tx|rx|both]`, global `monitor erspan origin ip-address <ip> global`.

IOS XE third pass: verified `radius-server load-balance method least-outstanding [batch-size <n>] [ignore-preferred-server]`, `radius-server attribute 6|8|25|31 ...`, `aaa accounting update [newinfo] [periodic <n> [jitter maximum <s>]]`, `tacacs server <n>` → `single-connection` (XE 3.2S), RSPAN `remote-span` VLAN and `monitor session <n> {source|destination} remote vlan <v>` (9300 17.12).
