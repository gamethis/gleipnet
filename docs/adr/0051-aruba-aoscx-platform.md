# 0051. HPE Aruba AOS-CX is a supported platform, for self-managed switches

- Status: Proposed (2026-12-19)
- Date: 2026-12-19
- Phase: validator first, executor and poller in a later phase
- Goals served (ADR-0012): simplicity (one intent format for a common
  campus and data-centre switch family), scale.
  Cost: a sixth platform in every rule table, a new REST transport, and
  a second checkpoint model to keep safe.

## Context

AOS-CX is the switch OS of HPE Aruba CX switches (for example the 6000,
6100, 6200, 6300, 6400, 8100, 8320, 8325, 8360 and 9300 series). It is a
Linux-based OS with a central configuration and state database. The CLI
looks like IOS but differs in names, defaults and syntax.

It offers three ways in:

- A REST API on the switch, versioned by path (for example `/rest/v10.xx/`).
  It can read and write the running config as JSON. Exact version
  strings and the full-config write endpoint are to verify.
- SSH CLI, with `show running-config` and `show running-config json`
  (the JSON form is to verify per release).
- gNMI on recent releases (to verify which release and which models).

AOS-CX has named checkpoints. An operator can save one, compare two, and
restore one onto the running config. It also has an auto-rollback
checkpoint that reverts unless confirmed within a timer (command names
`checkpoint auto` and `checkpoint auto confirm` are to verify).

A switch can run self-managed or under Aruba Central. Central-managed
mode is controller-managed and out of scope (ADR-0011). Gleipnet manages
only self-managed switches. A switch Gleipnet finds under Central is
refused, never written.

HPE publishes the AOS-CX Switch Simulator, a free virtual image (OVA and
a GNS3/EVE-NG form). Whether its licence allows use in automated CI is
to verify.

## Decision

- New platform `aoscx` (`TARGET_PLATFORM_AOSCX` in `proto/`, ADR-0013),
  with its own bit in the platform registry (`validate/platform.go`,
  `PlatformAOSCX = "aoscx"`).
- **Supported** intent areas on `aoscx`:
  - `system`: hostname, banner, clock, DNS, domain.
  - `management`: SSH, NTP, syslog, SNMP, management VRF, HTTPS server.
  - `aaa`: local users by secret reference, RADIUS, TACACS+, server groups.
  - `layer2`: VLANs, trunk and access ports, LAG and LACP, MSTP and
    RPVST, LLDP, VSX pairs, 802.1X and MAC auth, port security, PoE.
  - `interfaces`: physical, LAG, VLAN (SVI) and loopback interfaces.
  - `routing`: static routes, VRFs, OSPFv2, OSPFv3, BGP, VRRP, BFD,
    prefix lists, route maps, PIM.
  - `security`: ACLs (IPv4, IPv6, MAC) and their bindings.
  - `services`: DHCP relay, DHCP server (to verify on smaller models).
  - `visibility`: sFlow, port mirroring.
- **Partial** on `aoscx`: `qos` (classifier and policy only, no
  Cisco-style shaping options; mapping to verify), `visibility`
  telemetry (gNMI only, waits on ADR-0010), EVPN/VXLAN (8xxx and 9300
  only, gated by model profile).
- **Rejected** on `aoscx` (CV3002 feature not on this platform): `vpn`
  (IKEv2, IPsec, DMVPN, FlexVPN), `nat`, zone firewall, HSRP, EIGRP,
  IS-IS, NetFlow, IP SLA, stacking by StackWise (AOS-CX uses VSF; VSF
  is a later addition), NX-API, RESTCONF, and `native.yang` /
  `native.nxapi`.
- **Interfaces**: `1/1/1` (member/slot/port), `lag1`, `vlan10`,
  `loopback0`, `mgmt`. Breakout sub-ports as `1/1/1:1` (to verify).
  A Cisco-style name such as `GigabitEthernet1/0/1` is rejected.
- **Native escape hatch**: `native.aoscx` holds raw AOS-CX CLI lines.
  It always warns (CV2011), as every `native.*` does.
- **Transport** (executor and poller phase), in this order:
  1. `rest`: the AOS-CX REST API over TLS, verifying by default. It
     gives structured JSON, so diff and capture need no CLI parsing.
  2. `ssh`: CLI fallback for releases or features REST does not cover.
  3. `gnmi`: only once ADR-0010 is accepted.
- **Apply** follows ADR-0016 apply order. The executor:
  1. reads the running config and checks the drift guard hash (ADR-0005);
  2. saves a named checkpoint as the backup;
  3. applies the change, under the auto-rollback timer where available;
  4. re-reads and verifies, then confirms the timer;
  5. writes the running config to startup only after verify passes.
  On any failure it restores the saved checkpoint. A second apply of
  the same intent makes no change.
- **Drift guard**: hash the normalized JSON running config (ordering
  and volatile fields stripped). Default stays `block`.
- **Model profile** seeds (all values unverified until the
  `model-profile-curator` cites datasheets): `aruba-6100-48g-4sfp`,
  `aruba-6200f-48g-4sfp`, `aruba-6300m-48g-4sfp56`,
  `aruba-8325-48y8c`, `aruba-8360-48y6c`, `aruba-9300-32d`. Each carries
  ports, PoE budget, VSX and EVPN support, and `software.supported`.
- **Capture** (poller): read the JSON running config over REST, map
  known parts to intent, and copy unmapped CLI lines into
  `native.aoscx` with CP1001.
- **Validator rules** (proposed, numbers assigned at implementation;
  existing codes are never reused):
  - interface name does not match an AOS-CX pattern;
  - VSX feature on a model without VSX;
  - EVPN/VXLAN on a model profile that lacks it;
  - device marked Central-managed (refused, ADR-0011);
  - LAG number above the model's limit.

## Tests

- Driver conformance suite against a fake AOS-CX REST server: read,
  checkpoint, apply, verify, rollback, and refusal on bad TLS.
- Idempotency: apply the same intent twice; the second run is a no-op.
- Drift guard: change the fake's running config between plan and
  apply; the apply blocks.
- Acceptance group `ACC-AOSCX-*` in `test/acceptance/catalog.yaml`: one
  case per supported, partial and rejected area, interface names, the
  `native.aoscx` warning, and the Central-managed refusal.
- Optional lab job on the AOS-CX Switch Simulator, if its licence
  allows CI use (to verify).

## Consequences

- Every feature in the registry gets an explicit `aoscx` yes or no; the
  existing test fails if one is missing.
- A REST transport joins the drivers. Its TLS and secret handling go
  through `safety-auditor` before merge.
- Glossary text names AOS-CX where a field applies.
- VSF stacking and Central-managed mode remain open for their own ADRs.

## Rejected

- Treat AOS-CX as `ios`-like CLI: interface names, defaults and
  rollback differ; IOS rules would pass wrong configs silently.
- SSH CLI as the first transport: screen-scraping where structured JSON
  exists costs repeatability and safety.
- Manage Central-managed switches through the Central API: a controller
  model, out of scope by ADR-0011.

## Checked against code (2026-12-19)

Checked against `proto/gleipnet/config/v1` and `validate/` at commit `bf97df7`.
The enum name, the intent section names, CV3002, CV2011 and CP1001 (planned poller code) match. These gaps must be closed before this ADR is accepted:

- **`intent.nxos` block.** Reject it on this platform (CV3002), as on every non-NX-OS platform. VXLAN/EVPN, vPC/MLAG-style features live under `intent.nxos` today (`validate/features.go`: `nxos.vxlan_evpn`, `nxos.vpc`); supporting them here first needs the platform-neutral generalisation that ADR-0019 requires, through its own schema ADR (see ADR-0023).
- **Transports.** Each transport named here needs an entry in the `transports` registry in `validate/platform.go`, so CV3005 rejects a `transport_preference` the platform cannot use. Transports that need a new library (NETCONF, gNMI) wait for their dependency ADRs (ADR-0010 for gNMI).
- **Escape hatch.** `native.aoscx` would be a new field in the `Native` message (`services.proto`), a schema change, and CV2011 would have to cover it (today CV2011 covers `native.cli` only). ADR-0046 (FRR) instead reuses `native.cli` for raw config lines. Choose one pattern for all platforms before implementing; until then prefer the ADR-0046 pattern.
- **Enum number.** Assigned at implementation as the next free value after `TARGET_PLATFORM_FRR = 5`; numbers are never reused.
