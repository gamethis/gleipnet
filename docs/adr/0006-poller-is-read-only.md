# 0006. Poller is read-only and reports what it cannot express

- Status: Accepted
- Date: 2026-12-19
- Phase: 0 (built in phase 3b)

## Context

Brownfield devices need their current config as YAML, and the YAML schema will
never cover every Cisco feature.

## Decision

The poller only reads, through a read-only driver wrapper. It lifts what the
schema understands into typed fields, copies the rest into `native`, and reports
each gap as CP1001-CP1007. Secrets found on the device are never written; the
field becomes `capture://unresolved/<id>` (CP1005).

## Consequences

- Tests assert the poller never calls a write method.
- Round-trip test per platform: capture, then plan against the same device, must give an empty diff.
- The CP error count per device is the measure of schema coverage.

## Rejected

- Dropping unmapped config: the YAML would no longer reproduce the device, and `scope: full` would delete it.
