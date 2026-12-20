---
title: Exit codes
---

# Exit codes

Every Gleipnet command uses the same exit codes
([ADR-0002](../adr/0002-four-parts-one-binary.md)). They are public API and
never renumbered.

| Code | Name | Meaning |
| --- | --- | --- |
| 0 | OK | Success. For `validate`: the file is valid. |
| 1 | Partial | Some devices failed. For `validate`: the file is invalid, or has warnings under `--strict`. |
| 2 | Total | Every device failed. Used by later parts. |
| 3 | Usage | Bad flags, an unreadable file, or input that does not parse. |
| 4 | Precondition | A precondition failed, such as drift or a missing baseline. Used by later parts. |
| 5 | Internal | An internal error, such as failing to write `--results-file`. |

## `gleip validate`

| Result | Exit code |
| --- | --- |
| Valid | 0 |
| Invalid, including schema errors such as CV1002 or CV1005 | 1 |
| Warnings only, with `--strict` | 1 |
| YAML or JSON syntax error (CV1001) | 3 |
| Missing `-f`, unknown flag, unreadable file, bad `--output` | 3 |

## `gleip validator serve`

| Result | Exit code |
| --- | --- |
| Stopped cleanly | 0 |
| No TLS certificate or key, and no `--insecure-http` | 3 |
| Cannot open the listen address | 4 |
| A server stopped with an error | 5 |

The HTTP API uses status codes instead: `200` for a valid file, `422` for an
invalid one. See [Run the validator server](../guides/validator-server.md).
