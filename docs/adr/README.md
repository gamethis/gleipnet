# Architecture decision records

One file per decision, numbered, never renumbered. A decision that changes is
**superseded** by a new ADR, not edited: the old file gets a `Superseded by`
line and keeps its text.

Write an ADR when a change:

- adds a runtime dependency, or lets a public package (`spec`, `validate`) import something new;
- changes a public API, the bundle format, the YAML schema version, a rule code's meaning, or an exit code;
- moves the line between what Gleipnet does and what the upstream app does;
- changes a safety default (drift guard, TLS verify, secret handling, rollback);
- picks a transport, library or test strategy a later phase depends on.

Template: [template.md](./template.md). Use the `adr` skill to write one.

| # | Decision | Status |
| --- | --- | --- |
| [0001](./0001-config-layer-only.md) | Config layer only; authorization and change control live upstream | Accepted |
| [0002](./0002-four-parts-one-binary.md) | Four parts, one module, one binary, CLI and server for each | Accepted |
| [0003](./0003-validator-is-a-public-library.md) | Validator is a public library with a hard dependency boundary | Superseded by 0013 |
| [0004](./0004-region-bound-apply-on-change.md) | Executors are region-bound and apply only changed devices | Accepted |
| [0005](./0005-drift-guard-blocks-by-default.md) | Drift guard compares live config to a baseline and blocks by default | Accepted |
| [0006](./0006-poller-is-read-only.md) | Poller is read-only, keeps unmapped config and reports it | Accepted |
| [0007](./0007-model-profiles-unverified-warn.md) | Unverified model profiles warn, never error | Accepted |
| [0008](./0008-tests-run-in-wsl.md) | Tests and tools run in WSL Debian | Accepted |
| [0009](./0009-tools-pinned-in-separate-module.md) | Dev tools pinned in `tools/go.mod`, not the root module | Accepted |
| [0010](./0010-gnmi-library.md) | gNMI client library | Proposed |
| [0011](./0011-controller-platforms-out-of-scope.md) | Controller-managed platforms are out of scope | Accepted |
| [0012](./0012-project-goals.md) | Project goals decide trade-offs (safety first) | Accepted |
| [0013](./0013-proto-is-the-schema-source.md) | Protobuf is the schema source and the API contract | Accepted (spike done) |
| [0014](./0014-docs-site-on-github-pages.md) | Documentation site on GitHub Pages from docs/ | Accepted |
| [0015](./0015-tester-part.md) | Tester: fifth part, read-only operational-state checks | Proposed |
| [0016](./0016-acceptance-tests.md) | Every feature and config item has an acceptance test; apply order is tested | Accepted |
| [0017](./0017-product-name-gleipnet.md) | The product is named Gleipnet, with the CLI `gleip` | Accepted |
| [0018](./0018-release-please.md) | Releases are cut by Release Please from conventional commits | Accepted |
