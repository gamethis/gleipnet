# 0049. SONiC is a supported platform, through CONFIG_DB and its FRR routing

- Status: Proposed (2026-12-19)
- Date: 2026-12-19
- Phase: validator first; executor and poller in a later phase
- Goals served (ADR-0012): simplicity (one intent format for whitebox data
  centre switches), scale (large leaf-spine fabrics), infrastructure as code
  (CONFIG_DB is already structured data).
  Cost: a sixth platform in every rule table, a second FRR-based platform to
  keep apart from `frr`, and a transport that may need gNMI (ADR-0010, still
  Proposed).

## Context

SONiC is a Linux-based network OS for whitebox and branded data centre
switches. ADR-0019 ranks it fourth. Three builds matter: community SONiC
(Linux Foundation), Dell Enterprise SONiC, and Nvidia SONiC. Each build is
a set of containers (swss, syncd, bgp, teamd, lldp, snmp and others) around
a Redis database.

- **Config model.** Intent lives in CONFIG_DB, a Redis database of tables
  such as `PORT`, `VLAN`, `VLAN_MEMBER`, `PORTCHANNEL`, `INTERFACE`,
  `LOOPBACK_INTERFACE`, `VRF`, `ACL_TABLE`, `ACL_RULE`, `NTP_SERVER`,
  `SYSLOG_SERVER` and `BGP_NEIGHBOR`. `/etc/sonic/config_db.json` is the
  saved copy, loaded at boot.
- **Routing.** The `bgp` container runs FRR. Routing config is either
  rendered from CONFIG_DB (`frrcfgd` / "unified" mode) or managed directly
  in `frr.conf` ("split" mode). The mode is set by
  `DEVICE_METADATA|localhost.docker_routing_config_mode` (to verify: exact
  key and values per build).
- **APIs.** The `sonic-cfggen` and `config` CLIs (Click), `config
  apply-patch` (JSON Patch against CONFIG_DB, with YANG checks), a gNMI
  server in the `telemetry`/`gnmi` container, and on Dell and Nvidia a
  management framework with RESTCONF and OpenConfig/SONiC YANG (to verify:
  coverage and which builds ship it).
- **Commit and rollback.** CONFIG_DB changes apply at once; there is no
  candidate datastore. `config checkpoint` and `config rollback` exist in
  the Generic Config Updater (to verify: minimum release, believed 202111
  or later). `config save` persists to `config_db.json`. `config reload`
  is disruptive and must never be used for a normal apply.
- **Free virtual image.** `sonic-vs` (virtual switch, KVM image and docker
  image) is built from the community tree and runs without hardware. It
  models no ASIC limits, so model profile values cannot be proven on it.
- Controller-managed SONiC fabrics (for example a vendor fabric manager or
  Azure-style central config push) are out of scope under ADR-0011.

## Decision

- New platform `sonic` (`TARGET_PLATFORM_SONIC`), with its own bit in the
  platform registry (`validate/platform.go`, `validate/features.go`). One
  platform value covers all three builds; build differences live in the
  model profile (`software.build: community | dell | nvidia`, proposed).
- **Intent areas**, mapped to existing intent sections:

  | Section | `sonic` | Notes |
  | --- | --- | --- |
  | system | supported | hostname, DNS, NTP, syslog, banner (to verify) |
  | management | partial | mgmt VRF, mgmt interface address, SSH; no NX-API or RESTCONF enablement |
  | aaa | partial | TACACS+ and RADIUS servers, local users; no command authorization levels as in IOS |
  | layer2 | supported | VLANs, access/trunk membership, port channels, LLDP; MLAG/MCLAG partial (build-specific); no VTP, no stacking, no PoE, no HSRP |
  | interfaces | supported | admin state, MTU, speed, FEC, description, addresses, breakout (partial) |
  | routing | supported | static, VRF, BGP and EVPN; OSPF partial (unified mode coverage to verify); EIGRP, IS-IS, PIM, LDP partial or rejected per build |
  | security | partial | ACL tables and rules (L3, L3V6, MIRROR); no zone firewall, no 802.1X, no port security |
  | vpn | partial | VXLAN EVPN only; IPsec, DMVPN, FlexVPN rejected |
  | nat | partial | NAT table exists on some ASICs (to verify); default rejected |
  | services | partial | DHCP relay supported; DHCP server rejected |
  | qos | partial | buffer and scheduler profiles are ASIC-specific; accepted only through `native.sonic` at first |
  | visibility | partial | sFlow, mirror sessions (SPAN/ERSPAN), gNMI telemetry; no NetFlow, no IP SLA |
  | native | supported | `native.sonic` only |

  Every unsupported feature fails with CV3002 (feature not on this
  platform). The registry test that fails when a feature has no entry for
  a platform covers `sonic` too.
- **Interfaces.** Pattern `Ethernet<N>` (and `Ethernet<N>/<M>` on Dell
  standard naming, to verify), `PortChannel<N>`, `Vlan<N>`, `Loopback<N>`,
  `eth0` (management), `Vrf<name>`, `Ethernet<N>.<sub>` subinterfaces (to
  verify). Gleipnet configures existing ports; it never creates physical
  ports. Breakout changes are rejected without an explicit flag, because
  they reset ports.
- **Transport preference.** (1) `config apply-patch` over SSH: JSON Patch
  with YANG validation, small diffs, and checkpoint support. (2) gNMI Set
  on the SONiC YANG paths, only after ADR-0010 is accepted. (3) RESTCONF on
  builds with the management framework, as a later option. Raw `redis-cli`
  writes are never used: they skip validation.
- **Apply, commit, rollback.** Order: render the full CONFIG_DB intent,
  read the running CONFIG_DB, compute a JSON Patch, `config checkpoint`
  with a Gleipnet name, `config apply-patch`, verify by reading back,
  `config save` on success. On failure, `config rollback <checkpoint>`.
  The apply order follows ADR-0016 (VRF before interface binding, VLAN
  before member, port channel before member, routing last).
- **FRR relation.** On `sonic`, routing intent renders into CONFIG_DB
  routing tables (unified mode). Devices in split mode are rejected
  (proposed new rule), because FRR there is outside CONFIG_DB and two
  writers would fight. Routing rules shared with `frr` (ADR-0046) reuse the
  same feature names; the registry gives each platform its own yes or no.
  The `frr` platform still serves plain FRR hosts; `sonic` never uses the
  `vtysh` transport.
- **Drift guard (ADR-0005).** Hash the normalized running CONFIG_DB
  (sorted keys, volatile tables removed). Default stays `block`.
- **Native escape hatch.** `native.sonic` holds raw CONFIG_DB table
  entries (JSON objects keyed by `TABLE|key`). It always warns (CV2011).
  `native.cli`, `native.yang` and `native.nxapi` are rejected on `sonic`.
- **Model profile seed list** (all values unverified, for
  `model-profile-curator`): `dell-s5248f-on`, `dell-z9332f-on`,
  `nvidia-sn2700`, `nvidia-sn4600c`, `edgecore-as7726-32x`, and
  `sonic-vs` for lab use. Fields: port count and speeds, breakout modes,
  max VLANs, max VRFs, ACL limits, supported SONiC releases (for example
  `202305`, `202311`, `202405`), build.
- **Poller capture.** Read CONFIG_DB with `show runningconfiguration all`
  (to verify: command name; fallback `sonic-cfggen -d --print-data`).
  Map known tables to intent; unmapped tables are CP1001 and copied to
  `native.sonic`.
- **Validator rules needed** (proposed, number assigned at
  implementation; existing codes are never reused):
  - `sonic` routing mode must be unified, not split.
  - Interface names must match the `sonic` patterns.
  - Breakout change requires an explicit acknowledgement.
  - `native.sonic` entries must name a known CONFIG_DB table, or warn.
  - Software release must be at least the checkpoint/rollback minimum.

## Tests

- Driver conformance suite on a fake SONiC (in-memory CONFIG_DB with
  apply-patch, checkpoint and rollback semantics).
- Idempotency: apply twice, second patch is empty.
- Drift guard: change a fake CONFIG_DB entry between plan and apply;
  apply blocks.
- Rollback: inject a failure mid-patch; state equals the checkpoint.
- Acceptance group `ACC-SONIC-*` in `test/acceptance/catalog.yaml`: one
  accepted and one rejected case per intent area, split-mode rejection,
  interface name cases, and `native.sonic` warning. `ACC-ORD-*` cases cover
  the `sonic` apply order.
- Optional lab on `sonic-vs`: apply, re-apply, capture and compare.

## Consequences

- Every feature in the registry gets an explicit `sonic` entry.
- `sonic` and `frr` share routing features but not transports, so the
  registry, not the feature name, decides availability.
- The build differences (Dell, Nvidia, community) live in profiles, not in
  three platform values. If they diverge too far, a later ADR can split
  them.
- QoS stays native-only until buffer profiles have a vendor-neutral form.
- `sonic-vs` gives a free lab, but ASIC limits remain unverified there.

## Rejected

- Treat SONiC as `frr` with extra tables: misses CONFIG_DB, VLANs and
  ports, and would edit `frr.conf` under a CONFIG_DB owner.
- Three platform values (`sonic`, `dell-sonic`, `nvidia-sonic`): triples
  rule tables for mostly shared behaviour.
- Write Redis directly: no validation, no checkpoint, unsafe (goal 1).
- Use `config reload` with a full `config_db.json`: disruptive on every
  apply.
- Require gNMI first: ADR-0010 is not accepted, and apply-patch over SSH
  works on all three builds (to verify on Nvidia).

## Checked against code (2026-12-19)

Checked against `proto/gleipnet/config/v1` and `validate/` at commit `bf97df7`.
The enum name, the intent section names, CV3002, CV2011 and CP1001 (planned poller code) match. These gaps must be closed before this ADR is accepted:

- **`intent.nxos` block.** Reject it on this platform (CV3002), as on every non-NX-OS platform. VXLAN/EVPN, vPC/MLAG-style features live under `intent.nxos` today (`validate/features.go`: `nxos.vxlan_evpn`, `nxos.vpc`); supporting them here first needs the platform-neutral generalisation that ADR-0019 requires, through its own schema ADR (see ADR-0023).
- **Transports.** Each transport named here needs an entry in the `transports` registry in `validate/platform.go`, so CV3005 rejects a `transport_preference` the platform cannot use. Transports that need a new library (NETCONF, gNMI) wait for their dependency ADRs (ADR-0010 for gNMI).
- **Escape hatch.** `native.sonic` would be a new field in the `Native` message (`services.proto`), a schema change, and CV2011 would have to cover it (today CV2011 covers `native.cli` only). ADR-0046 (FRR) instead reuses `native.cli` for raw config lines. Choose one pattern for all platforms before implementing; until then prefer the ADR-0046 pattern.
- **Enum number.** Assigned at implementation as the next free value after `TARGET_PLATFORM_FRR = 5`; numbers are never reused.
