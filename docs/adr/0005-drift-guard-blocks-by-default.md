# 0005. Drift guard blocks by default

- Status: Accepted
- Date: 2026-12-19
- Phase: 0 (built in phase 3)

## Context

Applying intent over a device someone changed by hand silently erases that
change. The executor must know the device still matches the last known config.

## Decision

After each successful apply the executor stores the normalized running config
as the device baseline. Before each apply it compares live config to the
baseline (fast platform check first, full hash second). On mismatch:
`on_drift: block` (default), `warn`, or `overwrite`. A bundle may also carry
`expected_base_sha256`, refused on mismatch. With no baseline,
`on_missing_baseline: block` (default) or `adopt`.

## Consequences

- Normalization rules (timestamps, `ntp clock-period`, counters) are per platform, each with a test.
- Transports without a lock (RESTCONF, NX-API, SSH CLI) rely on post-check re-read and rollback; the README says so.
- A baseline-accept API exists so drift can be adopted on purpose.

## Rejected

- Always overwrite (intent wins): loses out-of-band emergency fixes without a trace.

## Amendment (2026-12-19, workflow order)

The executor's per-device workflow order is now:

1. lock (per device);
2. precheck (reachability, identity, platform, model, software version);
3. **fast drift check** (platform signal: IOS XR last commit ID, NX-OS config
   checksum, IOS XE change counter or archive log);
4. backup of the full running config;
5. **full drift guard** (normalized live config vs baseline and
   `expected_base_sha256`);
6. plan, apply, post-check, store baseline.

When the bundle's `resolved_sha256` equals the last applied one and the fast
check proves live config = baseline, the run ends `no_change` before any
backup (ACC-EXE-069, ACC-EXE-091). The bundle hash alone never skips a
device: an out-of-band change is still caught (ACC-EXE-061). Plan and drift
check never take a backup (ACC-EXE-092).

The original plan put the backup before the whole drift guard. That cost a
full config read and a stored file on every no-op run; the fast check is
read-only, so moving it ahead of the backup keeps safety (goal 1) and serves
scale (goal 6).
