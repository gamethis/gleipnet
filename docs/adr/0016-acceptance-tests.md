# 0016. Every feature and config item has an acceptance test

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 1
- Goals served (ADR-0012): safety, repeatability. Cost: test upkeep for every new field.

## Context

Unit, golden and fuzz tests prove code paths. They do not prove that Gleipnet,
used the way an operator uses it, does what the docs promise. The owner requires
an acceptance test type that confirms everything works as expected: every
feature, every config item, and that a config is applied in the proper order.

## Decision

Add an **acceptance** test type.

1. **Black box.** Tests live in `test/acceptance/`, build the real `gleip`
   binary once, and drive it only through its CLI, HTTP and gRPC interfaces and
   files, as an operator would. No calls into internal packages.
2. **Catalog.** `test/acceptance/catalog.yaml` lists every acceptance case:
   `id` (`ACC-<AREA>-NNN`), title, given/when/then, phase, level, status, and
   what it covers (`features` and spec `types`). A case is `implemented` only
   when `func Test<ID>` (dashes removed) exists.
3. **Completeness is enforced by a test** (`TestCatalogComplete`), which fails when:
   - a spec type reachable from `ConfigSet` is covered by no case;
   - a feature in the catalog's `features` list is covered by no case;
   - a case whose phase is at or below `current_phase` is still `planned`;
   - a case marked `implemented` has no test function, or a test function has no case.
   So adding a config field or a feature without an acceptance case breaks `task ci`.
4. **Every config field accepted.** `TestACCCFG000` loads
   `testdata/configs/device-all-options.yaml` and fails if any field reachable
   from `ConfigSet` is never set in it. Per-area apply cases (`ACC-CFG-*`)
   arrive with the executor phases.
5. **Two levels.** `fake`: runs in `task ci` against in-process fake devices.
   `lab`: the same IDs against containerlab devices (`//go:build lab`), run
   before a release, reported in the phase report.
6. **Apply order.** The executor builds a dependency graph from the resolved
   intent and applies changes in topological order; removals run in reverse.
   Acceptance cases `ACC-ORD-*` record the exact write sequence the fake device
   receives and assert it. The order rules:
   - Referenced objects before the things that reference them: VRF before an
     interface or route in it; ACL, prefix list, community and AS-path lists
     before route maps; route maps before BGP/OSPF uses; class maps before
     policy maps before service policies; VLANs before access/trunk/SVI use;
     port-channel before member `channel_group`; track objects and IP SLA
     before FHRP or static routes that track them; IKEv2 proposal, policy,
     keyring, profile, then IPsec transform set and profile, then tunnel;
     AAA servers and groups before method lists; NTP keys before servers;
     PKI trustpoints before gNMI/HTTPS use.
   - Removals in reverse: references cleared before the object is deleted.
   - Management access last: changes to the management interface, VRF, SSH,
     AAA and vty access lines apply after everything else, and new access is in
     place before old access is removed, so the executor never locks itself out.
   - Firmware changes run alone, never mixed with config changes.
   - Ordering is deterministic: same input, same sequence (repeatability).
   - A change to an object in use never leaves a reference dangling: edit in
     place in sequence order, or build new, re-point, then remove old.
   - Moving an interface to another VRF re-applies its addresses after the move.
   - Native blocks apply after typed config, in file order.
   - Before removing old management access, the executor logs in through the
     new access; if that fails, nothing old is removed and the change rolls back.
   - A change with no safe order is refused before any write.
   - A failure mid-sequence rolls back in reverse order of what was applied.
   - The plan lists steps in the same order apply uses.
   - Order is per device. Rollout order across devices belongs upstream (ADR-0001).
7. `task test:acceptance` runs the fake level and prints a coverage report by
   area; `task ci` runs it.

### Vendor version matrix (amended 2026-12-19)

Every platform has acceptance cases per supported software release train.

- Trains come from each model profile's `software.supported`, read from
  `GET /v1/models` at run time. One case per platform (`ACC-VER-001`..`005`);
  each train is a subtest, so a new train or model needs no test edit.
- The validator half runs at fake level. For each train it checks that a valid
  fixture of that model:
  - gets no CV5102 on `target.software_version`;
  - has no other issue changed, except feature-minimum CV5102 for features
    whose minimum is above the train;
  - gets CV5102 at an unsupported release (0.0.1);
  - gets CV3002 for a config type the platform cannot run.
- A profile with no trains, or with no valid fixture of its model, fails its case.
- A platform with profiles but no `ACC-VER` case fails `TestVersionMatrixCoverage`.
  New vendors (ADR-0047..0051) are covered when their platform lands.
- Apply and round trip per train (`ACC-VER-101`) runs in each platform's
  executor phase. Lab runs per train are `ACC-VER-103`.
- Gating every config type by `min_version` (`ACC-VER-102`) waits for the
  ADR-0036 proto options.
- Trains enter `software.supported` only with a cited vendor page and check
  date (ADR-0007), never from fixtures or memory.
- "Supported" means before the vendor's Last Date of Support, not End of SW
  Maintenance (decided 2026-12-19). A train counts only when a cited vendor page
  shows that date; a train with no sourced Last Date of Support is left out.
- The Cisco cases (`ACC-VER-001`..`004`) stay planned until the Cisco profiles
  carry sourced lists and the fixtures are moved to sourced trains. The
  classic IOS matcher already accepts rebuild suffixes (GN-5).

## Consequences

- A new field or feature needs an acceptance case in the same change.
- Phase reports list acceptance cases by status; planned cases for later
  phases are visible, never silent.
- The catalog is published in the docs site (ADR-0014).

## Rejected

- Treating E2E as acceptance: E2E proves the pipeline runs, not that each
  promise and each config item holds.
- A spreadsheet of manual checks: not repeatable, not enforced.

## Amendment (2026-12-19, ADR-0055)

A third level, `container`, runs acceptance cases against a generated Docker
network per config, with every server in its own container. Its tests live in
`test/container/` behind `//go:build container`, run by
`task test:container`, outside `task ci`. Cases `ACC-CTR-*` and
`ACC-CHAOS-*` use it. The `lab` level may run on the owner's Linux hosts
(ADR-0055 section 9).

## Amendment (2026-12-20, #49)

The condition for the Cisco cases is met: the Cisco profiles carry sourced
`software.supported` lists, and `ACC-VER-001`..`004` are implemented on the
version-matrix harness (PR #90). A profile may list trains while it stays
`verified: false`; its findings stay warnings (ADR-0007).
