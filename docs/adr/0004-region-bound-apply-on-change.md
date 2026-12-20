# 0004. Executors are region-bound and apply only changed devices

- Status: Accepted
- Date: 2026-12-19
- Phase: 0 (built in phase 3)

## Context

Many executor copies run in several regions and only in-region copies can reach
their devices. One bundle carries the whole estate.

## Decision

An executor knows its region at startup. It acts only on devices whose
`target.region` matches; others are reported `out_of_region` and never
contacted. A device is applied only when its `resolved_sha256` differs from the
last applied and the live plan is non-empty. Executors sharing a region take a
per-device lock.

## Consequences

- Tests must prove zero requests reach other-region devices, and that the same bundle twice gives zero changes.
- Idempotency is a hard requirement on every driver.

## Rejected

- A central executor with network reach to every region: one blast radius, one firewall exception per region.
