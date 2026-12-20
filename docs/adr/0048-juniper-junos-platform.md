# 0048. Juniper Junos and Junos Evolved are a supported platform

- Status: Proposed (2026-12-19)
- Date: 2026-12-19
- Phase: later phase (validator first, then executor and poller)
- Goals served (ADR-0012): simplicity (one intent format across vendors),
  scale (Junos is common in WAN and service-provider estates), safety
  (native commit confirmed and rollback).
  Cost: a sixth platform in every rule table, a NETCONF transport, and a
  second capture parser.

## Context

ADR-0019 ranks Junos third. Juniper (now part of HPE) ships Junos OS on MX,
EX, SRX and QFX, and Junos OS Evolved on PTX and newer ACX. Both use one
hierarchical config tree. Changes go to a candidate config. `commit` makes it
active. `commit confirmed <minutes>` rolls back by itself unless a second
commit confirms it. The device keeps numbered rollback files (`rollback 0` to
`rollback 49`; count to verify per release).

APIs: NETCONF over SSH (port 830) with Junos XML and OpenConfig models, the
CLI over SSH, gNMI (needs ADR-0010), and a REST API (to verify on Evolved).
NETCONF gives `lock`, `load-configuration`, `commit` with confirm, and
`get-configuration` in XML, set, or text form.

Free virtual images for CI: vJunos-router and vJunos-switch (free download,
to verify license terms), vJunosEvolved, and cRPD (routing-only container,
trial license to verify). Mist-managed and Apstra-managed devices are
controller-managed and out of scope (ADR-0011).

## Decision

- New platform `junos` (`TARGET_PLATFORM_JUNOS`) with its own bit in the
  platform registry (`validate/platform.go`). Junos and Junos Evolved share
  it. The model profile, not the platform, says which OS a model runs.
- **Supported** intent areas: `system` (hostname, domain, DNS, NTP, syslog,
  banner), `management` (SSH, NETCONF, management VRF as
  `mgmt_junos`, to verify), `aaa` (local users with secret refs, RADIUS,
  TACACS+), `interfaces` (description, MTU, units, IPv4/IPv6, LAG),
  `routing` (static, routing instances as VRFs, BGP, OSPFv2/v3, IS-IS, BFD,
  policy statements from route maps, prefix lists, communities, MPLS/LDP,
  RSVP, segment routing), `visibility` (SNMP, syslog, sFlow).
- **Partial**: `layer2` (VLANs, access/trunk on EX/QFX via ELS syntax; not
  on MX without bridge domains, not on PTX), `security` (firewall filters as
  ACLs; SRX zones and policies only on SRX profiles), `vpn` (IPsec on SRX
  only; no DMVPN/FlexVPN), `nat` (SRX and MX with services cards only),
  `services` (DHCP server/relay; VRRP in place of HSRP), `qos` (class of
  service mapped from intent classes; schedulers partial).
- **Rejected on `junos`** (CV3002): HSRP, IP SLA, EIGRP, stacking intent
  (Virtual Chassis differs), NX-API, RESTCONF, StackWise, Cisco-only
  `native.yang` / `native.nxapi`.
- **Interfaces**: Junos names. Patterns: `ge-`, `xe-`, `et-`, `mge-`
  followed by `fpc/pic/port` (e.g. `xe-0/0/1`), optional `:channel`,
  logical unit `.N`; `ae<N>`, `lo0`, `irb`, `fxp0`, `em0`, `re0:mgmt-0`
  (Evolved, to verify). Intent sub-interfaces map to units.
- **Transport preference**: 1. `netconf` (lock, load, `commit confirmed`,
  commit-check, structured diff; native to the OS). 2. `gnmi` once ADR-0010
  is accepted. 3. `ssh-cli` with `load set terminal`, fallback only for
  devices with NETCONF off. NETCONF wins because it gives atomic candidate
  edits and a validation step before commit.
- **Apply** (ADR-0016 order holds): open session, `lock` candidate, read the
  running config, check drift guard (ADR-0005: hash the normalized
  `show configuration` text, minus timestamp lines), `load replace` only the
  managed hierarchies, `commit check`, `commit confirmed <N>`, verify
  reachability, then a plain `commit` to confirm. On any fail: `rollback 0`
  on the candidate, unlock, and let the confirmed timer revert. Commit
  comment carries the Gleipnet run ID. Idempotent: an empty `show | compare`
  means no commit.
- **Native escape hatch**: `native.junos` holds raw `set` lines. Always
  warns (CV2011). Loaded last, before commit check.
- **Model profile seeds** (all values unverified, for the
  `model-profile-curator`): `mx204`, `mx304`, `ex4400-48t`, `qfx5120-48y`,
  `srx345`, `srx4600`, `ptx10001-36mr` (Evolved), `acx7100-48l` (Evolved),
  and `vjunos-router`, `vjunos-switch` for labs. Each carries OS family,
  `software.supported`, port list, and `feature_min_version`.
- **Poller capture**: NETCONF `get-configuration` in set format (to verify
  `format="set"` on all releases), mapped to intent; unmapped lines are
  CP1001 and copied to `native.junos`.
- **Validator rules** (proposed, numbers assigned at implementation; never
  reuse existing codes): interface name must match a Junos pattern for the
  model; logical unit number in range; `layer2` on a model without switching
  is an error; SRX-only features on a non-SRX profile are CV3002; VRRP
  group number range; commit-confirmed timeout in range (1 to 65535 minutes,
  to verify).

## Tests

- Driver conformance on a fake NETCONF server: lock, load, commit check,
  commit confirmed, confirm, rollback, unlock, and lock held by another user.
- Idempotency: second apply of the same intent makes no commit.
- Drift guard: out-of-band change blocks apply by default.
- Acceptance group `ACC-JUNOS-*` in `test/acceptance/catalog.yaml`: accept
  and reject cases per intent area, apply order (`ACC-ORD-*` still pass).
- Optional lab on vJunos-router or cRPD, gated, not part of `task ci`.

## Consequences

- Every feature in the registry gets an explicit `junos` yes, partial or no.
- Junos split by model family (EX/QFX vs MX vs SRX vs PTX) means more
  profile-driven rules than any Cisco platform.
- NETCONF client becomes a new dependency: needs its own Proposed ADR and
  owner approval before it is added.
- Commit confirmed gives a stronger safety net than Cisco classic IOS.

## Rejected

- Treat Junos as two platforms (`junos`, `junos-evo`): config syntax is the
  same; profiles carry the difference.
- CLI-only transport: no structured diff or commit check; kept as fallback.
- Manage through Mist or Apstra: controller-managed, out of scope (ADR-0011).
- OpenConfig-only models over NETCONF: coverage gaps on Junos (to verify),
  so Junos native XML/set stays primary.

## Checked against code (2026-12-19)

Checked against `proto/gleipnet/config/v1` and `validate/` at commit `bf97df7`.
The enum name, the intent section names, CV3002, CV2011 and CP1001 (planned poller code) match. These gaps must be closed before this ADR is accepted:

- **`intent.nxos` block.** Reject it on this platform (CV3002), as on every non-NX-OS platform. VXLAN/EVPN, vPC/MLAG-style features live under `intent.nxos` today (`validate/features.go`: `nxos.vxlan_evpn`, `nxos.vpc`); supporting them here first needs the platform-neutral generalisation that ADR-0019 requires, through its own schema ADR (see ADR-0023).
- **Transports.** Each transport named here needs an entry in the `transports` registry in `validate/platform.go`, so CV3005 rejects a `transport_preference` the platform cannot use. Transports that need a new library (NETCONF, gNMI) wait for their dependency ADRs (ADR-0010 for gNMI).
- **Escape hatch.** `native.junos` would be a new field in the `Native` message (`services.proto`), a schema change, and CV2011 would have to cover it (today CV2011 covers `native.cli` only). ADR-0046 (FRR) instead reuses `native.cli` for raw config lines. Choose one pattern for all platforms before implementing; until then prefer the ADR-0046 pattern.
- **Enum number.** Assigned at implementation as the next free value after `TARGET_PLATFORM_FRR = 5`; numbers are never reused.
