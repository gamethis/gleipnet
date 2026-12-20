# 0003. Validator is a public library with a hard dependency boundary

- Status: Superseded by 0013 (dependency list only; the boundary itself stands)
- Date: 2026-12-19
- Phase: 1

## Context

Other applications must validate configs without pulling in device transports,
gRPC or cloud SDKs. The publisher and executor must apply exactly the same
checks.

## Decision

`spec` and `validate` are the only public packages. They import the standard
library, `gopkg.in/yaml.v3`, and each other, nothing else. Everything else is
under `internal/`. The JSON Schema is generated from the Go types by reflection.

## Consequences

- Enforced twice: golangci `depguard` (`public-library` rule) and `validate/deps_test.go` (`go list -deps`).
- `test/importer` is an external module that must keep building against the library.
- Rule codes (CV1xxx-CV5xxx) are public API; changing a code's meaning needs a new ADR.
- `apidiff` gates breaking changes once `v0.1.0` is tagged.

## Rejected

- `santhosh-tekuri/jsonschema` (in the plan): a reflection generator over the same types does the job with one less dependency.
