---
id: GN-14
title: Container acceptance suite, topology generator and chaos cases
type: test
status: in-progress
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
- A `container` job in `.github/workflows/ci.yml` runs `task test:container`
  on every pull request to `main` and every push to it, and is a required
  check (ADR-0055 Amendment 1).
- The CI section of `docs/CONTRIBUTING.md` names the `container` job as a
  required check beside the `task ci` job.
- `task test:container` runs locally on any host where `docker info` shows an
  engine, and fails with setup instructions when there is none.
- Before the first local run on the owner's machine, the owner turns on
  Docker Desktop WSL integration and approves the image pulls.
