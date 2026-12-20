# 0008. Tests and tools run in WSL Debian

- Status: Accepted
- Date: 2026-12-19
- Phase: 0

## Context

The development machine runs Windows Smart App Control, which blocks unsigned
executables, including every `*.test.exe` Go builds and `covdata.exe`. Turning
it off weakens a security control.

## Decision

All Go commands, tests, lint and builds run in WSL Debian with Go in
`~/sdk/go`, through `scripts/wsl.sh`. Smart App Control stays on. `gcc` is
installed in WSL for `-race`.

## Consequences

- The git hooks (`.githooks/`) only pass when commits are made from WSL.
- The Windows binary is built but cannot be run on this machine.
- A remote CI runner on Linux needs no change.

## Rejected

- Disabling Smart App Control: weakens a security setting for a convenience.
- Signing test binaries: needs a code-signing certificate for every test build.
