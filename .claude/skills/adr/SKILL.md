---
name: adr
description: Write, supersede or check ciscoctl architecture decision records in docs/adr. Use when a change adds a dependency, changes public API, bundle or schema format, a rule code, an exit code, a safety default, or the scope line with the upstream app — or when the plan is deviated from.
---

# ciscoctl ADRs

## When one is required

The trigger list is in `docs/adr/README.md`. In short: dependencies, public API,
formats and codes, safety defaults, scope, and any deviation from the approved
plan. If unsure, write it; a short ADR costs less than an unrecorded decision.

## Writing one

1. Next number: highest `NNNN-*.md` in `docs/adr/` plus one. Never renumber.
2. Copy `docs/adr/template.md` to `NNNN-<kebab-title>.md`. Title states what is
   now true ("Executors are region-bound"), not the question.
3. Fill Context with facts and evidence, Decision in one imperative paragraph,
   Consequences with what enforces it (a test, a lint rule), Rejected with one
   reason per alternative.
4. Status `Proposed` when the owner has not approved yet (e.g. a new
   dependency); `Accepted` only after approval or for decisions already in the
   approved plan.
5. Add a row to the index table in `docs/adr/README.md`.

## Superseding

Never edit an accepted decision's substance. Write a new ADR, then add
`- Status: Superseded by NNNN` to the old one and update both index rows.

## Checking

At a phase gate, list the phase's decisions and confirm each has an ADR. A
Consequences line that names a test must point at a test that exists.
