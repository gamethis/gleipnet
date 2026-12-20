# 0009. Dev tools are pinned in tools/go.mod

- Status: Accepted
- Date: 2026-12-19
- Phase: 0

## Context

Task, golangci-lint, govulncheck, gremlins and apidiff should be pinned so the
repo needs only Go. Their `tool` directives raised the `go` directive to 1.27,
and the library promises importers Go 1.24.

## Decision

Tools live in `tools/go.mod` and run as `go tool -modfile=tools/go.mod <tool>`.
The root module stays at `go 1.24` with only library dependencies.

## Consequences

- Importers never inherit tool dependencies.
- Document the `task` alias in the README.

## Rejected

- `tool` directives in the root `go.mod` (the plan): forces Go 1.27 and tool deps on every importer.
