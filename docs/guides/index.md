---
title: Guides
nav_order: 3
---

# Guides

Step-by-step guides for writing and checking a configuration. Only the
validator is built today, so every guide ends at a validated file.

| Guide | What you do |
| --- | --- |
| [Write your first ConfigSet](first-configset.md) | Describe one switch and validate it |
| [Use groups](use-groups.md) | Share settings across many devices |
| [Validate from the CLI](validate-cli.md) | Every `gleip validate` flag, with examples |
| [Run the validator server](validator-server.md) | HTTP and gRPC, TLS and mTLS, settings precedence |
| [Read a report](read-a-report.md) | What each column and field in the output means |
| [Fix common errors](fix-common-errors.md) | Real error messages and how to fix them |

See also the [concepts](../concepts/index.md), the [demos](../demos/index.md),
the [reference](../reference/index.md) and the
[acceptance tests](../acceptance/index.md).

## Getting the binary

There is no release yet. Build it from the repo root with Go. The binary is
its own Go module in `cmd/gleip`:

```sh
go -C cmd/gleip build -o ../../Gleipnet .
```

On Windows with Smart App Control on, run Go in WSL instead. From the repo
root in Git Bash:

```sh
MSYS_NO_PATHCONV=1 wsl -d Debian --cd "$(pwd -W)" -- bash scripts/wsl.sh 'go -C cmd/gleip run . validate -f ../../demo/01-single-switch.yaml --output table'
```
