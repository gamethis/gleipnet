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

## Amendment (2026-12-19, ADR-0013 follow-up)

The root module now declares `go 1.26.0`. The validator gRPC API needs
`google.golang.org/grpc`; every grpc release without a known vulnerability
pulls `golang.org/x/net` v0.64.0 or later, which requires Go 1.26. The last
grpc that kept Go 1.24 (v1.75.1) failed `govulncheck` with nine findings.
Safety outranks importer convenience (ADR-0012), so the directive rose.
Library importers need a Go 1.26 toolchain (Go fetches it automatically
with `GOTOOLCHAIN=auto`); the library still imports only stdlib and yaml.v3.
Splitting servers into their own module would restore 1.24 for importers;
not done, as it doubles module upkeep.
