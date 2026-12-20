---
title: Reference
---

# Reference

Generated pages. Do not edit them by hand: each one is rebuilt from its
source, and a test fails when a page no longer matches.

| Page | Built from | Rebuild with |
| --- | --- | --- |
| [Glossary](glossary.md) | The comments in `proto/gleipnet/config/v1/*.proto` | `task generate` |
| [Rule catalog](rules.md) | `validate.Rules()` | `task docs:update` |
| [Acceptance catalog](../acceptance/catalog.md) | `test/acceptance/catalog.yaml` | `task docs:acceptance` |

Other references:

- [Architecture decisions](../adr/README.md): every decision and why.
- [Exit codes](../concepts/exit-codes.md).
- [Validator server API](../guides/validator-server.md#http-api).
