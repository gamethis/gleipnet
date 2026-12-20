# 0050. Nokia SR Linux is a supported platform, driven over gNMI

- Status: Proposed (2026-12-19)
- Date: 2026-12-19
- Phase: 1 (validator), gNMI executor and poller phase for the rest
- Goals served (ADR-0012): simplicity (one intent format across vendors),
  infrastructure as code (a model-driven device captures cleanly back to
  YAML), repeatability (candidate commit and rollback on the device).
  Cost: a sixth platform in every rule table, and a hard dependency on the
  gNMI transport of ADR-0010, which is still Proposed.

## Context

ADR-0019 ranks Nokia SR Linux fifth (`srlinux`), as the gNMI-native
platform that reuses the phase-6 gNMI path. SR Linux is Nokia's data centre
switch and router OS. It runs on Linux, and every app (BGP, interfaces, ACL,
LLDP) is a process with a YANG model. The whole configuration is one YANG
tree. There is no text config underneath it.

- **Config model**: Nokia native YANG models, with some OpenConfig support
  (to verify: how much, and whether it is on by default in current releases).
- **APIs**: gNMI (Get, Set, Subscribe), JSON-RPC over HTTP(S), and the
  `sr_cli` CLI. gNOI exists for operations (to verify: which services).
- **Commit and rollback**: candidate datastores, `commit now`, `commit
  confirmed` with a timeout, and named checkpoints that can be restored
  (to verify: exact command and gNMI/JSON-RPC equivalents for checkpoints).
  A gNMI Set is one transaction: it applies whole or not at all.
- **Free image for CI**: the `ghcr.io/nokia/srlinux` container runs in
  containerlab with no licence for lab use (to verify: current licence
  terms and feature limits of the free image).

SR Linux is a standalone NOS, not controller-managed, so ADR-0011 does not
exclude it. Nokia Event-Driven Automation (EDA) is controller-managed and
stays out of scope.

## Decision

- New platform `srlinux` (`TARGET_PLATFORM_SRLINUX`), the next free enum
  number in `configset.proto` (ADR-0013), with its own bit in the platform
  registry (`validate/platform.go`).
- **Intent areas on `srlinux`:**

| Area | Support | Notes |
| --- | --- | --- |
| system | supported | hostname, DNS, NTP, banner, clock |
| management | supported | management network-instance, SSH, gNMI/JSON-RPC servers |
| aaa | partial | local users, RADIUS/TACACS+ servers; no Cisco-style method lists |
| layer2 | partial | MAC-VRF, VLAN sub-interfaces, LAG/LACP; no STP, VTP or classic SVI-on-VLAN-database |
| interfaces | supported | ethernet, LAG, loopback, IRB, sub-interfaces |
| routing | supported | static, BGP (incl. EVPN), OSPF, IS-IS, BFD, policies, network-instances as VRFs |
| security | partial | ACLs and control-plane filters; no zone firewall, no 802.1X (to verify) |
| vpn | rejected | no IPsec, DMVPN, FlexVPN |
| nat | rejected | no NAT on SR Linux |
| services | partial | DHCP relay, sFlow; no DHCP server |
| qos | partial | classifiers, queues, rewrite; Cisco MQC shapes map only partly |
| visibility | supported | syslog, LLDP, telemetry via gNMI Subscribe, sFlow |
| native | supported | `native.srlinux` only |

  Rejected items fail with CV3002 (feature not on this platform). HSRP,
  IP SLA, stacking, PoE and NX-API are rejected too.
- **Interfaces**: `ethernet-1/1`, `ethernet-1/1.10` (sub-interface),
  `lag1`, `lo0`, `irb0`, `mgmt0`, `system0`. The validator checks these
  patterns and rejects Cisco names (`GigabitEthernet1/0/1`).
- **Transport order**: `gnmi` first, then `jsonrpc`. gNMI is native, typed,
  transactional, and shared with IOS XR and NX-OS through ADR-0010. JSON-RPC
  is a fallback for sites that block gRPC; it is a new transport value and
  needs its own driver. SSH/CLI screen scraping is rejected.
- **Apply**: render intent to one gNMI Set (replace on the paths Gleipnet
  owns, update elsewhere), ordered per ADR-0016 apply-order rules. Before
  Set, create a named checkpoint. Use commit-confirmed semantics where the
  API allows it (to verify: whether gNMI Set can carry a confirm timeout,
  or only JSON-RPC and CLI can). Rollback restores the checkpoint.
- **Drift guard (ADR-0005)**: gNMI Get of the owned paths, normalised JSON,
  hashed and compared with the last applied hash. Default stays `block`.
- **Native escape hatch**: `native.srlinux` holds raw YANG path/value pairs
  (JSON IETF). It is applied last and always warns (CV2011).
- **Model profiles** (`validate/models/`), seed list, all values
  unverified until the `model-profile-curator` cites datasheets:
  `7220-ixr-d2l`, `7220-ixr-d3l`, `7250-ixr-6e`, `7730-sxr` (to verify:
  that SR Linux runs on the 7730), plus `srlinux-container` for the lab
  image. Each carries port names, `software.supported` and
  `feature_min_version`.
- **Poller capture**: gNMI Get (JSON IETF) of the full running tree; mapped
  paths become intent, unmapped paths are CP1001 and copied to
  `native.srlinux`. The poller never calls Set (ADR-0006).
- **Validator rules**: reuse CV3002 and CV2011. Proposed, number assigned at
  implementation: (a) interface name not valid for `srlinux`; (b) VRF
  intent must map to a network-instance of type `ip-vrf`, and a layer 2
  domain to `mac-vrf`; (c) sub-interface needed for any L3 address on
  `ethernet-*`. Never reuse an existing code.

## Tests

- Driver conformance suite against a fake gNMI server that records Set
  requests and serves Get, including checkpoint and rollback paths.
- Idempotency: a second apply of the same intent sends no Set (empty diff).
- Drift guard: out-of-band change on the fake blocks apply.
- Acceptance group `ACC-SRLINUX-*` in `test/acceptance/catalog.yaml`: one
  case per supported area, one per rejected area (CV3002), interface name
  cases, `native.srlinux` warning, and the `ACC-ORD-*` order cases.
- Optional lab: containerlab topology with the free SR Linux image, run
  outside `task ci`.

## Consequences

- Every feature in the registry gets an explicit `srlinux` yes or no.
- The executor and poller wait on ADR-0010 (gNMI) acceptance.
- SR Linux becomes the cheapest real gNMI target for lab tests, which also
  helps IOS XR and NX-OS gNMI work.
- Model-driven capture should round-trip better than CLI parsing.
- Nokia SR OS stays out of scope until its own ADR (ADR-0019).

## Rejected

- Drive SR Linux through CLI over SSH: loses typed, transactional apply.
- OpenConfig-only paths: coverage too thin for EVPN and QoS (to verify).
- Manage SR Linux through EDA: controller-managed, out of scope (ADR-0011).
- Treat `srlinux` as `nxos`-like: wrong interface names and network-instance
  model; Cisco rules would pass silently.

## Checked against code (2026-12-19)

Checked against `proto/gleipnet/config/v1` and `validate/` at commit `bf97df7`.
The enum name, the intent section names, CV3002, CV2011 and CP1001 (planned poller code) match. These gaps must be closed before this ADR is accepted:

- **`intent.nxos` block.** Rejected (CV3002); EVPN support waits for the platform-neutral generalisation in ADR-0019 / ADR-0023.
- **Transports.** Each transport named here needs an entry in the `transports` registry in `validate/platform.go`, so CV3005 rejects a `transport_preference` the platform cannot use. Transports that need a new library (NETCONF, gNMI) wait for their dependency ADRs (ADR-0010 for gNMI).
- **Escape hatch.** `native.srlinux` would be a new field in the `Native` message (`services.proto`), a schema change, and CV2011 would have to cover it (today CV2011 covers `native.cli` only). ADR-0046 (FRR) instead reuses `native.cli` for raw config lines. Choose one pattern for all platforms before implementing; until then prefer the ADR-0046 pattern.
- **Enum number.** Assigned at implementation as the next free value after `TARGET_PLATFORM_FRR = 5`; numbers are never reused.
