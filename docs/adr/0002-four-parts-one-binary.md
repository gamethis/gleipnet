# 0002. Four parts, one module, one binary

- Status: Accepted
- Date: 2026-12-19
- Phase: 0

## Context

The system has a validator, a publisher, region-bound executors and
region-bound pollers. Each must run both as a one-shot CLI (scripts, AWX jobs)
and as a long-running server.

## Decision

One Go module (`ciscoctl.local/ciscoctl`, placeholder path) builds one static
binary with a subcommand per part and per mode. Each CLI command and its server
endpoint call the same internal service function.

## Consequences

- A parity test per part runs the CLI and the endpoint on the same input and requires byte-identical result JSON.
- Settings precedence is the same everywhere: flags, `CISCOCTL_*` env, `--config` file, defaults.
- Exit codes are shared: 0 ok, 1 partial, 2 total failure, 3 usage or invalid input, 4 precondition, 5 internal.
- Separate binaries stay possible later with thin `cmd/` mains and no code change.

## Rejected

- One module per part: cross-module version skew for no gain while one team owns all four.
