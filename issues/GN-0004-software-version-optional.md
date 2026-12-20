---
id: GN-4
title: Make target.software_version optional and drop it from fixtures
type: feat
status: in-progress
phase: 1
adrs:
  - ADR-0053
created: 2026-12-19
---

## Problem

ADR-0053 makes the declared software version optional, but the schema still requires it and every fixture sets it.

## Done when

- The proto field is optional and `task generate` output is committed.
- The validator rules for an undeclared version from ADR-0053 exist, with acceptance cases.
- `software_version` is dropped from fixtures, demos and all-fields files; goldens and docs are regenerated.
