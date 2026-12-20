# Proposal: the tester, a fifth part

Status: proposal for [ADR-0015](../adr/0015-tester-part.md). Planned 2026-12-19
from the phase 1 code, before the proto rework. Cisco operational YANG model
names are from memory and must be verified per release.

## Boundary

| Part | Question | Reads | Writes to device |
| --- | --- | --- | --- |
| Poller | What is configured? | running config | never |
| Executor post-check | Did my change land? | running config | yes (apply) |
| **Tester** | **Does the network behave as the intent implies?** | **operational state** | **never** |

The tester does not capture config, judge config drift, gate or roll back.

## Derived checks (no YAML needed)

| Intent | Check | Code |
| --- | --- | --- |
| `enabled: true` routed, trunk, port-channel, SVI, loopback, tunnel or mgmt interface | oper up | CT1001 |
| `enabled: true` access port | none by default; opt in with `expect: up` | - |
| `enabled: false` | oper down | CT1002 |
| `layer2.vlans` item | VLAN active | CT1003 |
| `channel_group` member | bundled | CT1004 |
| BGP neighbor, not shut | Established | CT2001 |
| OSPF on a point-to-point interface | one neighbor Full | CT2002 |
| Static route | in the RIB of its VRF | CT2003 |
| HSRP / VRRP group | active or standby | CT3001 |
| Tunnel interface | up | CT3002 |
| Tunnel with `ipsec_profile` | IKE and IPsec SA up | CT3003 |
| DMVPN spoke NHS | NHRP registered | CT3004 |
| NTP servers set | clock synchronized | CT4001 |
| `target.software_version` | device reports it | CT4002 |

Explicit checks: CT2004 expected prefix, CT2005 minimum prefixes received,
CT5001 reachability probe (only with `--allow-probes`), CT6001 config compliance
(optional, off by default). Could-not-check codes, never a pass: CT9001
unreachable/auth, CT9002 state not available on this transport or firmware,
CT9003 unparseable, CT9004 not implemented for platform, CT9005 device busy.

## Explicit `checks` block

Sits beside `intent`, outside `spec.Hash`, so editing a check never triggers an
apply. No raw show commands, no regex.

```yaml
checks:
  defaults:
    derive: true
    disable:
      - CT4002
devices:
  - target:
      device: c8300-dc1-wan01
      # ...
    checks:
      bgp:
        - neighbor: 198.51.100.1
          min_prefixes_received: 1
      routes:
        - prefix: 0.0.0.0/0
          protocol: bgp
      reachability:
        - destination: 10.254.1.1
          source_interface: Loopback0
  - target:
      device: c9300-dc1-acc01
      # ...
    checks:
      interfaces:
        - name: GigabitEthernet1/0/1
          expect: any
      skip:
        - CT4001
```

New validator rules: CV2017 check names an object not in the intent; CV3006
check kind not available on the platform; CV4010 reachability destination
matches no device address.

## Read-only enforcement

1. Compile time: tester depends on a `Reader` interface with no write methods; depguard and a dependency test.
2. Transport guard: RESTCONF GET, NETCONF get/get-config, NX-API `cli_show` from a fixed table, gNMI Get, SSH `show` allowlist. Commands are code constants, never from YAML.
3. Tests: recording fakes assert zero write calls; the guard refuses a bad reader; the SSH allowlist is fuzzed.

## Interfaces

- CLI: `gleip test plan` (offline, lists checks), `gleip test run --region r [--settle 30s --wait 3m] [--allow-probes] [--strict]`.
- Server: `Gleipnet tester serve --region r`; `POST /v1/tests/plan`, `POST /v1/tests`, `GET /v1/tests/{id}`, `GET /v1/devices/{name}/test`, `GET /v1/checks`.
- gRPC: `Gleipnet.tester.v1.TesterService`.
- Exit codes unchanged (ADR-0002); unknown counts as failure.
- Triggers: on demand, after apply (in process, report only), periodic.

## Phase placement

New phase 3c after 3b. Phase 3 should design the `Reader`/`Driver` split from
the start. Smallest slice 3c.1 needs no driver: `checks.proto`, CV2017/CV3006/
CV4010, `Derive`, CT catalog, `gleip test plan` with parity and goldens.
3c.2 adds `test run` on IOS XE RESTCONF.

## Open questions for the owner

1. Keep the name "tester" and verb `gleip test`, or call it `verify` (the org already has a `tester` agent and `task test`)?
2. May it run device-sourced ping when `--allow-probes` is set?
3. After an apply, should a failed test stay report-only, mark the apply failed, or trigger rollback?
4. Should the optional config-compliance check CT6001 exist in the tester at all?
5. Periodic default: every 15 minutes, or off?
6. Leave enabled access ports unchecked by default?
7. Shareable `check_groups` in v1, or later?
8. May the tester run as a separate process from the executor in a region, or always alongside it?
9. Later: allow an explicit check on a raw YANG operational path (GET only)?
10. Pull slice 3c.1 forward to right after the phase 1 rework?
