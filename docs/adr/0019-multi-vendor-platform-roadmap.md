# 0019. Multi-vendor platform roadmap: which platforms come after Cisco, in what order

- Status: Proposed (2026-12-19)
- Date: 2026-12-19
- Phase: 1 (planning only; each platform lands in its own phase after phase 10)
- Goals served (ADR-0012): simplicity (one intent format across vendors),
  scale. Cost: a wider rule table, more drivers, more model profiles.

## Context

Gleipnet is vendor-neutral by name (ADR-0017), but every platform today is
Cisco: iosxe, nxos, iosxr, ios. ADR-0046 proposes FRR as the first
non-Cisco platform. Owners need one ranked list, so that each new platform
is chosen on purpose and not by whoever asks first. These criteria decide
the rank, in order:

1. **Self-managed.** The device takes config directly. Controller-managed
   products stay out of scope (ADR-0011).
2. **A real config API.** The platform offers NETCONF, gNMI, a REST or
   JSON-RPC API, or at least a declarative config file. Screen-scraping CLI
   is a last resort, as for classic IOS.
3. **A free virtual image** for CI, the oracle and the acceptance tests.
   Without one the platform cannot meet the 95% gate or ADR-0016.
4. **Enterprise reach.** Market share in campus, DC, WAN or service provider.
5. **Atomic apply.** Candidate config, commit and rollback, which the drift
   guard and the rollback path need (ADR-0005).

Market positions below come from general knowledge and were not checked
against current data. Re-check each one before its phase starts.

## Decision

Add platforms in this order. Each one gets its own ADR before work starts,
like ADR-0046, and its own phase that ends at the phase gate.

| Rank | Platform value | Vendor / OS | Transport | Virtual image | Why |
| --- | --- | --- | --- | --- | --- |
| 1 | `frr` | FRRouting | vtysh / `frr.conf`, northbound gRPC | container | Free, already proposed (ADR-0046); the base of SONiC, VyOS and Cumulus |
| 2 | `eos` | Arista EOS | eAPI, gNMI, NETCONF | cEOS, vEOS | Largest non-Cisco DC and campus vendor; clean APIs; config sessions with commit |
| 3 | `junos` | Juniper (HPE) Junos / Evolved | NETCONF, gNMI | vJunos, cRPD | Native candidate, commit-confirmed and rollback; strong in WAN and service providers |
| 4 | `sonic` | SONiC (community, Dell, Nvidia) | gNMI, config_db | sonic-vs | Large-DC whitebox standard |
| 5 | `srlinux` | Nokia SR Linux | gNMI, JSON-RPC | container | gNMI-native; reuses the phase-6 gNMI path |
| 6 | `aoscx` | HPE Aruba AOS-CX | REST, NETCONF | AOS-CX OVA | Large enterprise campus share |

Later, each needing a demand signal first: Nokia SR OS, Nvidia Cumulus
(NVUE), Dell OS10, VyOS, MikroTik RouterOS, Extreme EXOS/VOSS, Fortinet
FortiOS (self-managed firewall config only).

Out of scope:
- Controller-managed products: Meraki, UniFi, Mist, Aruba Central, and
  Fortinet or other SD-WAN in controller mode (ADR-0011).
- Cloud provider networking such as AWS VPC, GCP VPC and Azure VNet. That is
  Terraform's job. Virtual routers running in a cloud are in scope as
  ordinary devices.
- Huawei VRP, until sanctions and export rules are checked for the owner's
  regions.

Rules every new platform follows:

- **Intent stays vendor-neutral.** A new platform adds a `platform` value,
  rules in the platform capability table (layer 3), model profiles, a driver
  and a poller lift. It does not add vendor-shaped intent fields.
- **Vendor-only features** go behind a typed field only when two or more
  platforms share the meaning. Otherwise they use a per-platform escape
  hatch, `native.<platform>`, which always warns like `native.cli` (CV2011).
- **Cisco-named blocks generalise when the second vendor needs them.**
  `nxos_only` and the Cisco `native.yang` paths change then, through a
  schema ADR with buf breaking checks.
- **Same gates.** Each platform needs:
  - a driver conformance suite and the idempotency, drift-guard and rollback
    tests on a fake;
  - acceptance cases, with an `ACC-<PLATFORM>-*` group;
  - verified model profiles;
  - a poller round trip;
  - an optional lab run on the free virtual image.

## Consequences

- The validator's rule table gains a column per platform. Rules must state
  their platforms explicitly, not assume Cisco.
- gNMI (ADR-0010) becomes more valuable: four of the six platforms speak it.
  Approving ADR-0010 before rank 2 cuts driver work.
- Docs name each platform's support level: validator only, executor, poller.
- The ranking is a plan, not a promise. An owner request or a customer can
  reorder it through an ADR that supersedes this one.

## Rejected

- Add vendors on request with no ranking: platforms would land out of
  order, and some without a free image for testing.
- Fortinet or Palo Alto firewalls early: firewall policy is a different
  intent model from routing and switching, so it would dilute the schema.
- One generic OpenConfig-only driver for every vendor: OpenConfig coverage
  varies widely by vendor and release. Gleipnet uses it where a platform
  supports it fully, not as the only path.
