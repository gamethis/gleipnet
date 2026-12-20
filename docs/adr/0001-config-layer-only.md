# 0001. Gleipnet is the config layer only

- Status: Accepted
- Date: 2026-12-19
- Phase: 0

## Context

Gleipnet will be called by a separate upstream application that decides who may
change what, when, and under which ticket. Building those checks twice means
two sources of truth that drift.

## Decision

Gleipnet validates, publishes, applies and captures device configuration. It
does not implement authorization, ticket IDs, approvals, change windows, bundle
signing or rollout waves. It reads `metadata.labels` as pass-through only and
echoes them into results and logs for correlation.

## Consequences

- Fields like `on_drift: overwrite` are obeyed, not gated; upstream decides who may set them.
- Servers offer TLS and optional mTLS for transport security only.
- A feature request that needs "is this caller allowed" belongs upstream.

## Rejected

- Ticket regex and an apply gate (original brief): duplicates upstream policy.
