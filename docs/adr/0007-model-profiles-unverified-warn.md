# 0007. Unverified model profiles warn, never error

- Status: Accepted
- Date: 2026-12-19
- Phase: 1

## Context

Model profiles (`validate/models/*.yaml`) limit features, ports, scale and
firmware per hardware model. The phase 1 values are placeholders with no checked
datasheet source.

## Decision

A profile with `verified: false` turns its CV5xxx findings into warnings. A
profile becomes `verified: true` only with a `source.url` and a `source.checked`
date for its numbers.

## Consequences

- Phase 1 golden results show warnings where Appendix C of the plan expected errors; that is correct until profiles are verified.
- Verifying a profile changes validator output; regenerate goldens in the same change.

## Rejected

- Shipping placeholder numbers as errors: would reject valid configs on made-up limits.
