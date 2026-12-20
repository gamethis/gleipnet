# 0053. The device's software version is detected, not declared

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 1 (schema and validator); executor and poller parts in their phases
- Goals served (ADR-0012): simplicity (one less field to keep true by hand),
  infrastructure as code (the YAML states intent, not facts the device
  already knows), safety (version checked on the real device, before any
  write). Cost: with no version set, the validator cannot give a final answer
  on version-gated features before device contact.

## Context

The build plan makes `target.software_version` required. The caller states
the running version. The validator checks feature minimums against it
(CV5102). The executor precheck refuses a device whose real version differs
(ACC-EXE-101). The owner does not want operators to keep that field
true by hand. A stated version goes stale with every upgrade, and the device
already knows its version.

A model profile's `software.supported` lists release trains from cited vendor
pages, each until the vendor's last date of support (ADR-0016, vendor version
matrix). So far only the FRR profile has such a list. That list can be the statement of what Gleipnet works with.

## Decision

1. **Optional field.** `target.software_version` becomes optional. When set,
   it is an assertion: precheck refuses the device if the real version
   differs. When unset, nothing about the version is declared.
2. **Profiles state compatibility.** A model profile's `software.supported`
   is the list of compatible releases. Feature minimums stay in
   `feature_min_version` (and, later, the ADR-0036 proto options).
3. **Validator, offline.** With no version set, the validator checks each
   version-gated feature against the profile's supported trains:
   - needs a release newer than every supported train: error (CV5102);
   - needs a release newer than some supported trains: warning (CV5102),
     naming the oldest train that has it; the final check happens at
     precheck.

   With a version set, behaviour is as today.
4. **Executor precheck.** Reads the running version from the device. A
   release outside the profile's `software.supported` is refused before any
   write, with status `blocked_unsupported_version`, exit 4. A supported
   release re-validates the device's intent with that version, so
   version-gated features are decided on fact. A mismatch with a set
   `software_version` is refused, as already planned (ACC-EXE-101).
5. **Poller.** Records the detected version in `facts.software_version` on
   every capture, and reports a version outside the supported list.
6. **Firmware intent unchanged.** `firmware.target_version` still names the
   release to upgrade to, and must be in the profile's supported list.

## Consequences

- Schema change: the field loses `required`. Existing files stay valid.
  Fixtures and demos drop the field where they only stated it.
- New executor status `blocked_unsupported_version`; exit 4 as a precondition
  failure. Exit codes are public API, and this reuses an existing one.
- Acceptance (ADR-0016):
  - ACC-VER-101 runs each supported train with no `software_version` in the
    spec. The fake device reports the train. The case checks that the device
    is accepted and that version-gated features are allowed or refused
    correctly.
  - New cases:
    - an unsupported or unparseable version is refused at precheck, with
      zero writes;
    - a set `software_version` that differs is refused;
    - the poller records the detected version;
    - the validator gives the error and the warning in decision 3.
- A profile with no `software.supported` list can't accept any device at
  precheck. Unverified profiles still warn at validate time (ADR-0007), but
  precheck needs a list to compare against.
- Version parsing is per platform (IOS XE `17.12.4`, NX-OS `10.4(3)`,
  IOS `15.2(7)E9`, Junos `23.4R2-S3`); the matcher handles each format.

## Rejected

- Keep the field required: operators restate a fact the device holds, and it
  goes stale.
- Detect only, with no supported list: Gleipnet would push config to releases
  nobody tested.
- Let the validator contact devices to read versions: it is offline by design
  and runs where devices are unreachable.

## Clarification (2026-12-19)

- The spec-time per-train check stays. With `software_version` set, the
  validator checks it against `software.supported` and feature minimums
  (CV5102) as before. The ACC-VER validator cases keep that path. The unset
  path adds ACC-VER-006 (no supported train has the feature: error) and
  ACC-VER-007 (only some trains have it: warning).
- Per-train acceptance with no version in the spec runs at executor
  precheck (ACC-VER-101).
- A set `software_version` that differs from the device fails precheck with
  status `failed`, phase `precheck` (ACC-EXE-101). It does not get
  `blocked_unsupported_version`. That status is only for a release outside
  the list.
- A profile with no `software.supported` list skips decision 3: it has no
  trains to check against, and precheck refuses the device (see
  Consequences).
- Upgrading off an unlisted release: when the bundle's only change for a
  device is `firmware` with a supported `target_version`, precheck allows the
  firmware step. The rest of the intent is applied only after the reload,
  once the detected version is in the list (firmware, build phase 9).
- A supported release that is too old for a version-gated feature in the
  intent is refused before any write, with the new status
  `blocked_feature_version`, exit 4.
