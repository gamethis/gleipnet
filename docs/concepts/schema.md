---
title: Schema source
---

# Schema source

The ConfigSet schema is defined in protobuf files under
`proto/gleipnet/config/v1/` in the repo
([ADR-0013](../adr/0013-proto-is-the-schema-source.md)). Everything else is
generated from them.

## What is generated

- **Go types** in `spec/*.gen.go`. A local plugin,
  `tools/protoc-gen-gleipnet`, writes plain tagged Go structs. So the public
  `spec` and `validate` packages import no protobuf at all. They depend only
  on the Go standard library and `gopkg.in/yaml.v3`.
- **The glossary** at [reference/glossary.md](../reference/glossary.md).
  Every message, field, enum and value in the proto files has a leading
  comment. That comment is its glossary entry. `buf lint` fails if one is
  missing.
- **gRPC stubs** for the validator API, from
  `proto/gleipnet/validator/v1/validator.proto`, into `internal/gen/`.

`task generate` regenerates all of it. CI fails if the committed files differ
from a fresh run. Never edit generated files by hand.

## You still write YAML

Protobuf is the schema, not the file format. You write YAML or JSON. Field
names are `snake_case`. The loader reads field rules (required, allowed
values, formats, keys, secrets) from the proto options. It reports errors
with the exact path and line.

## Why protobuf

- One schema for every language that reads protobuf.
- The same file defines the gRPC API between parts.
- The glossary cannot fall behind the schema, because it is built from it.
- `buf breaking` catches incompatible schema changes.

## The validator gRPC API

`gleipnet.validator.v1.ValidatorService` has two calls:

- `Validate(ValidateRequest) returns (ValidateResponse)`. The request holds
  the document bytes, an optional `region` and a `strict` flag. An invalid
  document is a normal response with `report.valid` false, not an RPC error.
- `ListRules(ListRulesRequest) returns (ListRulesResponse)`.

The report has the same content as the CLI's JSON output. A parity test
checks CLI, HTTP and gRPC against each other.
