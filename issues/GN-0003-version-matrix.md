---
id: GN-3
title: Vendor version matrix and ADR-0053 acceptance cases
type: test
status: done
phase: 1
adrs:
  - ADR-0016
  - ADR-0053
created: 2026-12-19
---

## Problem

No test checks that every platform has an `ACC-VER-*` case covering each supported release, and ADR-0053 (version detected, not declared) has no cases.

## Done when

- The ADR-0016 version-matrix amendment and `TestVersionMatrixCoverage` land.
- The ADR-0053 cases are in the catalog and the page is regenerated.
