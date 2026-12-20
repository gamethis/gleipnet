---
id: GN-16
title: Run the task ci gate on Linux in GitHub Actions
type: ci
status: in-progress
phase: 1
adrs:
  - ADR-0008
  - ADR-0018
created: 2026-12-20
---

## Problem

The repo now lives on GitHub (`gamethis/gleipnet`), and changes arrive as
pull requests. The gate, `task ci`, runs only on the owner's machine under
WSL Debian (ADR-0008). Nothing on GitHub checks a pull request before it
merges, and nothing proves the gate runs on plain Linux, outside WSL.

## Done when

- A workflow runs `go tool -modfile=tools/go.mod task ci` on
  `ubuntu-latest` for every pull request to `main` and every push to `main`.
- It passes on `main` as pushed.
- `docs/CONTRIBUTING.md` says the Linux CI job is the gate for a pull
  request.
