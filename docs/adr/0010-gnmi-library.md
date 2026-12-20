# 0010. gNMI client library

- Status: Proposed (needs owner approval before phase 6)
- Date: 2026-12-19
- Phase: 6

## Context

IOS XE and IOS XR read paths use gNMI. Any gNMI client brings gRPC and protobuf.

## Decision (proposed)

Use `github.com/openconfig/gnmi` (reference protos and generated Go types) with
`google.golang.org/grpc`, wrapped in a small client in `internal/driver/gnmi`.

## Consequences

- About +8 MB binary, still static.
- Never imported by `spec` or `validate` (ADR-0003 enforces this).

## Rejected

- `openconfig/gnmic/pkg/api`: large transitive dependency tree.
- `ygot` code generation: heavy, not needed for path-based reads.
