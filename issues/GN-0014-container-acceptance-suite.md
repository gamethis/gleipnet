---
id: GN-14
title: Container acceptance suite, topology generator and chaos cases
type: test
status: open
phase: 1
adrs:
  - ADR-0055
created: 2026-12-19
---

## Problem

ADR-0055 decides a container acceptance level, but nothing implements it.

## Done when

- `test/container` and the topology generator exist; `catalog_test` knows level `container`.
- The ACC-CTR and ACC-CHAOS cases are in the catalog.
- Docker Desktop WSL integration and the image pulls are approved by the owner before anything runs.
