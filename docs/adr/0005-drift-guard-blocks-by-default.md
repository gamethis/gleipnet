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
