---
title: Acceptance tests
---

# Acceptance tests

Acceptance tests confirm that ciscoctl does what this documentation promises,
used the way an operator uses it. Decision: [ADR-0016](../adr/0016-acceptance-tests.md).
Every case is listed in the [acceptance catalog](./catalog.md).

## What makes a test an acceptance test

- **Black box.** The test builds the real `ciscoctl` binary and drives it only
  through its command line, HTTP (and later gRPC) endpoints and files. It never
  calls ciscoctl's internal code.
- **Written down first.** Each case has an ID (`ACC-AREA-NNN`), a title, and
  *given / when / then*. The catalog file is
  `test/acceptance/catalog.yaml`; the test for case `ACC-VAL-001` is
  `func TestACCVAL001`.
- **Two levels.** `fake` cases run on every build against in-process fake
  devices. `lab` cases run the same IDs against virtual Cisco devices before a
  release.

## What must have a case

The build fails (`task ci`) when any of these is missing:

| Rule | Checked by |
| --- | --- |
| Every config object in the schema is covered by a case | `TestCatalogComplete` |
| Every listed feature is covered by a case | `TestCatalogComplete` |
| Every case for the current or an earlier phase is implemented | `TestCatalogComplete` |
| Every implemented case has its test, and every test has a case | `TestCatalogComplete` |
| Every config field is accepted, and written at least once in the all-fields files | `TestACCCFG000` |
| This catalog page matches the catalog file | `TestCatalogPage` |

So a new config field or feature cannot ship without an acceptance case.

## Apply order

When the executor applies a change, the order of writes matters: a device
rejects a reference to something that does not exist yet, and removing access
in the wrong order can cut the executor off. The executor applies changes in
dependency order, and the `ACC-ORD` cases record the exact write sequence a
fake device receives and check it.

1. **Things that are referenced are created first.** Examples:
   - a VRF before an interface or route in it;
   - access lists, prefix lists, community and AS-path lists before route maps,
     and route maps before the BGP or OSPF settings that use them;
   - class maps, then policy maps, then service policies on interfaces;
   - VLANs before ports and SVIs that use them;
   - a port-channel before its member ports;
   - track objects and IP SLA probes before the HSRP/VRRP groups and routes
     that track them;
   - IKEv2 proposal, policy, keyring and profile, then the IPsec transform set
     and profile, then the tunnel;
   - AAA servers and groups before the login and command lists that use them;
   - NTP keys before the NTP servers that use them;
   - certificates (trustpoints) before the services that use them.
2. **Removals run in reverse.** References are cleared before the object they
   point to is deleted.
3. **Management access comes last.** Changes to the management interface and
   VRF, SSH, AAA and vty access apply after everything else, and new access is
   in place before old access is removed.
4. **Firmware upgrades run alone,** never mixed with config changes.
5. **The order is always the same** for the same input.

## The tester part

The tester (ADR-0015, still proposed) checks operational state: interfaces
up, BGP established, routes present, tunnels and IPsec up, NTP synchronized.
Its acceptance cases are `ACC-TST-001` to `ACC-TST-016` in the catalog. They
cover the offline test plan, explicit checks, read-only and region-bound
behaviour, "unknown is never a pass", waiting for convergence, runs after an
apply and on a schedule, opt-in probes, CLI, HTTP and gRPC parity, and a lab
run. They are planned for phase 3c and follow the owner's answers to the
open tester questions.

## Running them

```sh
task test:acceptance     # all fake-level cases, with a summary line
task docs:acceptance     # regenerate the catalog page after editing catalog.yaml
```

The summary line reads, for example:
`acceptance: 53 cases, 9 implemented, 44 planned; 55 features; 178 spec types covered`.

## Adding a case

1. Add the case to `test/acceptance/catalog.yaml` with its phase, level,
   given / when / then, and the features and config objects it covers.
2. Write `func Test<ID>` in `test/acceptance/` (once its phase is built), and
   set `status: implemented`.
3. A new config field also goes in `test/acceptance/testdata/all-fields/`.
4. Run `task docs:acceptance`, then `task test:acceptance`.
