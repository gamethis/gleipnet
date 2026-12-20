---
id: GN-1
title: Contribution guide and issue, review and merge workflow
type: docs
status: done
phase: 1
adrs:
  - ADR-0052
created: 2026-12-19
---

## Problem

Sessions shared one working tree and committed straight to `master`. In one
day that put cases under the wrong commit subject twice and left `master`
failing a test. No contribution guide existed, and there was no issue tracker.

## Done when

- `docs/CONTRIBUTING.md` holds every contributor rule; `CLAUDE.md` imports it.
- ADR-0052 records the workflow.
- `issues/` holds issue files with a generated index, checked by `test/issues`.
- The commit-msg hook enforces `Refs:`, `Reviewed-by:` and `Safety-audit:` on
  `master`, with risky paths listed in `.githooks/risky-paths`.

This is the bootstrap change: it is made in the shared tree, before the flow
it describes exists.
