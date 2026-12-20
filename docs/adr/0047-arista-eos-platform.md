# 0047. Arista EOS is a supported platform

- Status: Proposed (2026-12-19)
- Date: 2026-12-19
- Phase: validator first; executor and poller in a later phase
- Goals served (ADR-0012): simplicity (one intent format for the largest
  non-Cisco data-centre and campus vendor), scale, repeatability (EOS config
  sessions give a real commit and rollback). Cost: a sixth platform in every
  rule table, a new transport (eAPI), and new model profiles.

## Context

ADR-0019 ranks Arista EOS second in the multi-vendor roadmap. EOS runs on
Arista switches and routers. Its CLI is close to Cisco IOS in style, but its
feature set, interface names and defaults differ.

- **Config model**: one running config, edited by CLI. A YANG model set
  (OpenConfig plus Arista native paths) is exposed over gNMI and NETCONF.
- **APIs**: eAPI (JSON-RPC over HTTPS, runs CLI commands and returns JSON),
  gNMI (OpenConfig and EOS native paths), NETCONF, and SSH CLI.
- **Commit and rollback**: config sessions (`configure session <name>`) stage
  changes, show a diff (`show session-config diffs`), and apply with
  `commit` or `commit timer <hh:mm:ss>` (commit-confirm). `abort` drops a
  session. Checkpoints (`configure checkpoint`) and `rollback` restore a saved
  config. Exact syntax and timer limits: to verify.
- **Free virtual image**: cEOS-lab (container) and vEOS-lab (VM), free after
  an Arista account sign-up. Licence terms for CI use: to verify.
- EOS is not controller-managed by default. CloudVision-managed estates stay
  out of scope (ADR-0011) when CloudVision owns the config.

## Decision

- New platform `eos` (`TARGET_PLATFORM_EOS`, enum value assigned at
  implementation as the next free number in `proto/`). It gets its own bit in
  the platform registry (`validate/platform.go`), and an explicit yes or no
  for every feature in `validate/features.go`.
- **Intent areas**:
  - `system`: supported (hostname, domain, DNS, NTP, clock, logging, banners).
  - `management`: supported (SSH, eAPI enablement, management VRF, SNMP).
    `RESTCONF` and `NX-API` rejected (CV3002); eAPI replaces them.
  - `aaa`: supported (local users by secret reference, TACACS+, RADIUS).
  - `layer2`: supported (VLANs, trunks, access ports, STP/MSTP/RPVST, LACP,
    MLAG, 802.1X). Stacking and PoE: partial, per model profile. VTP rejected.
  - `interfaces`: supported (Ethernet, Port-Channel, Vlan SVIs, Loopback,
    Management, subinterfaces, VXLAN `Vxlan1`).
  - `routing`: supported (static, VRF, BGP incl. EVPN, OSPFv2/v3, IS-IS, BFD,
    VRRP, PIM, prefix lists, route maps, community lists, MPLS and segment
    routing on capable models). EIGRP and HSRP rejected (CV3002). VARP
    (`ip virtual-router`) is the EOS gateway redundancy: partial, mapped only
    when intent asks for anycast gateway.
  - `security`: partial (ACLs, control-plane ACLs, port security, storm
    control). Zone firewall rejected.
  - `vpn`: partial (VXLAN/EVPN overlay). IPsec, DMVPN, FlexVPN rejected;
    EOS IPsec support on some platforms: to verify.
  - `nat`: partial, model-gated (hardware NAT on some platforms only).
  - `services`: partial (DHCP relay supported; DHCP server: to verify).
  - `qos`: partial (trust, DSCP/CoS maps, shaping). Policy syntax differs
    from IOS MQC; full class-map coverage: to verify.
  - `visibility`: supported (sFlow, SPAN/monitor sessions, streaming
    telemetry via gNMI). NetFlow rejected; IPFIX via `flow tracking`: to verify.
  - `native`: `native.eos` allowed, raw EOS CLI lines, always warned (CV2011).
    `native.yang` deferred until gNMI (ADR-0010) is accepted. `native.nxapi`
    rejected.
- **Interface names**: `Ethernet1`, `Ethernet1/1`, `Ethernet1/1/1`,
  `Port-Channel10`, `Vlan100`, `Loopback0`, `Management1`, `Vxlan1`,
  `Ethernet1.100`. Short forms (`Et1`, `Po10`) are normalized to long form
  on capture and rejected in intent, as for Cisco.
- **Transport** (executor and poller phase), in preference order:
  1. `eapi`: HTTPS with TLS verify on, one JSON-RPC call per step, structured
     JSON output, no new heavy dependency (stdlib `net/http`). Supports config
     sessions directly.
  2. `ssh` CLI: fallback when eAPI is disabled; same session commands.
  3. `gnmi`: only after ADR-0010 is accepted. Gives OpenConfig paths but
     loses config sessions semantics for native CLI.
  NETCONF is not planned: eAPI covers the same ground with less code.
- **Apply, commit, rollback**:
  - Render the full EOS intent, open `configure session gleip-<run-id>`,
    load the lines, read `show session-config diffs` for the preview.
  - Commit with `commit timer` (commit-confirm); confirm after the
    post-apply health check, else EOS rolls back by itself.
  - Before commit, save a checkpoint for manual rollback.
  - Apply order follows ADR-0016 (`ACC-ORD-*`): VRFs and VLANs before
    interfaces, interfaces before routing, AAA last-safe for the session.
  - Idempotent: an empty session diff means no change and no commit.
- **Drift guard** (ADR-0005): hash the normalized `show running-config`
  (eAPI text output) before the session opens; recheck right before commit.
  Mismatch blocks by default.
- **Model profile seeds** (all values unverified, for `model-profile-curator`):
  `DCS-7050SX3-48YC8`, `DCS-7280SR3-48YC8`, `DCS-720XP-48ZC2` (campus, PoE),
  `DCS-7010TX-48`, `CCS-720DP-48S`, and `ceos-lab` / `veos-lab` virtual
  profiles with no PoE and no hardware NAT. Each carries ports, PoE budget,
  `software.supported` (EOS 4.30F and later, to verify) and
  `feature_min_version`.
- **Poller capture**: eAPI `show running-config` (text) as the source of
  truth; `show running-config | json` is not complete enough (to verify).
  Unmapped lines are CP1001 and copied to `native.eos`.
- **Validator rules**: reuse CV3002 (feature not on platform) and CV2011
  (native warning). New rules, proposed, number assigned at implementation:
  - EOS interface name pattern check.
  - MLAG needs peer link, peer address and domain on both peers.
  - VXLAN VNI to VLAN/VRF mapping unique per device.
  - Feature gated by model profile (hardware NAT, MPLS, PoE).
  Never reuse an existing code.

## Tests

- Driver conformance suite on a fake eAPI server: session open, diff,
  commit timer, confirm, abort, checkpoint, TLS verify on, secret scan of
  every request, response and log.
- Idempotency: apply twice; second run has an empty diff and no commit.
- Drift guard: change running config between plan and commit; apply blocks.
- Acceptance group `ACC-EOS-*` (ADR-0016): accept each supported area,
  reject each CV3002 area, interface names, native warning, apply order.
  New fields also go in `test/acceptance/testdata/all-fields/`.
- Optional lab: cEOS-lab container in CI, gated behind a lab tag, so CI stays
  green without the image.

## Consequences

- Every feature in the registry gets an explicit `eos` entry; the existing
  missing-entry test enforces it.
- A second free real device for integration tests after FRR (ADR-0046).
- Users with IOS habits get clear rejections (HSRP, EIGRP) instead of
  silent mistranslation.
- eAPI is a new transport to maintain and audit (`safety-auditor`).

## Rejected

- Treat EOS as `ios`: interface names, HSRP/EIGRP, QoS syntax and VARP differ;
  IOS rules would pass invalid configs.
- gNMI-only transport: blocked on ADR-0010, and OpenConfig coverage of EOS
  features is incomplete.
- Manage EOS through CloudVision: controller-managed, out of scope (ADR-0011).
- Plain `configure terminal` apply: no atomic commit and no auto rollback.

## Checked against code (2026-12-19)

Checked against `proto/gleipnet/config/v1` and `validate/` at commit `bf97df7`.
The enum name, the intent section names, CV3002, CV2011 and CP1001 (planned poller code) match. These gaps must be closed before this ADR is accepted:

- **`intent.nxos` block.** Reject it on this platform (CV3002), as on every non-NX-OS platform. VXLAN/EVPN, vPC/MLAG-style features live under `intent.nxos` today (`validate/features.go`: `nxos.vxlan_evpn`, `nxos.vpc`); supporting them here first needs the platform-neutral generalisation that ADR-0019 requires, through its own schema ADR (see ADR-0023).
- **Transports.** Each transport named here needs an entry in the `transports` registry in `validate/platform.go`, so CV3005 rejects a `transport_preference` the platform cannot use. Transports that need a new library (NETCONF, gNMI) wait for their dependency ADRs (ADR-0010 for gNMI).
- **Escape hatch.** `native.eos` would be a new field in the `Native` message (`services.proto`), a schema change, and CV2011 would have to cover it (today CV2011 covers `native.cli` only). ADR-0046 (FRR) instead reuses `native.cli` for raw config lines. Choose one pattern for all platforms before implementing; until then prefer the ADR-0046 pattern.
- **Enum number.** Assigned at implementation as the next free value after `TARGET_PLATFORM_FRR = 5`; numbers are never reused.
