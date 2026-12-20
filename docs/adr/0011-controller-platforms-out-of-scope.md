# 0011. Controller-managed platforms are out of scope

- Status: Accepted
- Date: 2026-12-19
- Phase: 0

## Context

ACI, Meraki, Catalyst Center, Catalyst SD-WAN (controller mode) and NDFC own
their devices' configuration. Configuring those devices directly fights the
controller.

## Decision

Gleipnet does not attempt them. The validator rejects `target.mode: controller`
(CV3001). Autonomous-mode WAN overlays (GRE, IPsec, IKEv2, DMVPN, FlexVPN) are in
scope as normal resources.

## Consequences

- The README lists these platforms as out of scope.
- A request to add one needs a new ADR that supersedes this one.
