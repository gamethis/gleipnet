# 0013. Protobuf is the schema source and the API contract

- Status: Accepted (owner, 2026-12-19); spike done 2026-12-19, see Outcome
- Date: 2026-12-19
- Phase: 1 (rework)
- Supersedes: 0003 (dependency list)
- Goals served (ADR-0012): repeatability, simplicity, scale. Cost: one more public dependency.

## Context

The owner chose protobuf as part of how Gleipnet works: the config model is
defined in `.proto` files and the parts talk over gRPC. Phase 1 defined the
model as hand-written Go structs with tags. The owner also requires a glossary
entry for every schema item.

## Decision

- The ConfigSet model lives in `proto/gleipnet/config/v1/*.proto`. Go types
  are generated into `spec` (or a `spec/configpb` subpackage). Services live in
  separate files and a separate `go_package`, so the library never imports gRPC.
- People still write YAML or JSON. The strict loader keeps its yaml.v3 node
  walker for exact path and line errors, but reads field rules from protobuf
  descriptors: custom field options replace the `req`, `enum`, `fmt`, `key`
  and `secret` struct tags.
- Every message, field, enum and enum value carries a leading comment. That
  comment is the glossary entry. `buf lint` comment rules enforce it, and the
  docs site glossary is generated from a descriptor set with source info.
- `buf breaking` guards schema compatibility; `apidiff` keeps guarding the Go API.
- Each part gets a gRPC service in its own phase, alongside its HTTP/JSON
  endpoints. Phase 1 adds the validator service. The CLI/server parity test
  covers gRPC too.
- Public library dependencies become: stdlib, `gopkg.in/yaml.v3`,
  `google.golang.org/protobuf`. Never `google.golang.org/grpc`. depguard and
  `validate/deps_test.go` enforce the exact list.
- Tooling: `buf`, `protoc-gen-go`, `protoc-gen-go-grpc` pinned in
  `tools/go.mod`, local plugins only (no remote plugins, no BSR upload).
  Generated code is committed, excluded from coverage and lint, and `task ci`
  fails if regenerating changes it.

## Outcome of the spike (2026-12-19)

The spike passed its bar: every test, golden, oracle report and per-device
hash is byte-identical to the hand-written model. It settled the open
questions with a simpler design than the one above:

- A local plugin, `tools/protoc-gen-gleipnet`, generates the **same tagged Go
  structs** into `spec/*.gen.go` from the `.proto` files and their custom
  options (`proto/gleipnet/options/v1`). The loader, `Resolve`, `Hash` and
  the rules are unchanged. So the public library imports **no** protobuf:
  its dependency list stays stdlib + `gopkg.in/yaml.v3`.
- Managed lists are `repeated T` with the field option `managed: true`; the
  generated type is `Managed[T]`, which keeps the plain-list or
  `{managed, items}` YAML form.
- Presence: `optional` scalars become pointers; `keep_zero` keeps an explicit
  false. Our own merge and canonical encoder stay, as planned.
- `apiVersion` uses the `name` option, not `json_name` (protoc fills
  `json_name` on every field, so it cannot mark an override).
- The same plugin, mode `glossary`, writes `docs/reference/glossary.md` from
  the comments. `buf lint` COMMENTS enforces them; `task proto:lint` also
  fails on a leftover `TODO(glossary)`.
- gRPC stubs (`buf.gen.api.yaml`) use stock `protoc-gen-go` and
  `protoc-gen-go-grpc` into `internal/gen/`, never imported by the library.
- `google.golang.org/grpc` v1.86.0. Older grpc that kept `go 1.24` failed
  govulncheck, so the root `go` directive is now 1.26.0 (ADR-0009 amendment).
- `buf` needs protobuf v1.37.0-rc.1 in `tools/go.mod`; the root module keeps
  v1.36.12. Tools and runtime are separate modules, so they do not clash.

## Open questions (as written before the spike; see Outcome)

- **Managed lists** accept a plain list or `{managed, items}`; protojson cannot.
  Needs wrapper messages plus a normalizing step in the loader.
- **Presence.** Group merge and `enabled: false` need unset to differ from zero:
  `optional` scalars. `proto.Merge` appends repeated fields, which is not our
  merge; keep our own `Resolve`.
- **Stable bytes.** protojson output is deliberately not byte-stable. `Hash`,
  goldens and parity keep a canonical encoder of our own.
- **Field names** stay snake_case (`UseProtoNames`), `apiVersion` via
  `json_name`, integers stay JSON numbers (32-bit types).

Acceptance for the spike: every existing test, golden and `# expect:` fixture
passes unchanged.

## Consequences

- Phase 1 is reworked before phase 2 starts.
- The model can be consumed from any language that reads protobuf.
- The root `go` directive may rise with the protobuf module; surface it if so.

## Rejected

- gRPC APIs only, Go structs stay the schema: two schema sources to keep in step.
- Protobuf as bundle wire format only: misses the schema and glossary benefits.
