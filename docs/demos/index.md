---
title: Demos
nav_order: 4
---

# Demos

Each demo is a small config file in the `demo/` folder at the repo root,
with the exact command to run and the output it gives. Every marked output on
these pages is re-run against the current binary by `test/docs`, so it
cannot go stale.

| Demo | Shows |
| --- | --- |
| [01: Single switch](01-single-switch.md) | The smallest useful file and a clean run |
| [02: Groups](02-groups.md) | Shared settings merged into two devices |
| [03: Multi-region](03-multi-region.md) | One file, two regions, and `--region` |
| [04: Invalid VLAN and secret](04-invalid-vlan.md) | Errors, paths, exit code 1, JSON output |
| [05: Warnings and strict](05-warnings-strict.md) | Warnings pass by default and fail under `--strict` |
| [06: Schema errors](06-schema-errors.md) | A typo and a missing field, with line numbers |
| [07: Validator server](07-validator-server.md) | The HTTP API with `curl` |
| [08: FRR router](08-frr-router.md) | An FRR routing host, and the Cisco habits it rejects |

See also the [guides](../guides/index.md), the [concepts](../concepts/index.md),
the [reference](../reference/index.md) and the
[acceptance tests](../acceptance/index.md).

## Running the demos

Run from the repo root. With a built binary:

```sh
gleip validate -f demo/01-single-switch.yaml --output table
```

Or with Go in WSL, from Git Bash on Windows:

```sh
MSYS_NO_PATHCONV=1 wsl -d Debian --cd "$(pwd -W)" -- bash scripts/wsl.sh 'go -C cmd/gleip run . validate -f ../../demo/01-single-switch.yaml --output table'
```

`go run` prints the same report. It does not pass the program's exit code
through unchanged: Go reports a non-zero exit as `exit status N` on standard
error and exits with 1. Use a built binary to check exit codes.
