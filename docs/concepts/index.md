---
title: Concepts
nav_order: 2
---

# Concepts

These pages explain how Gleipnet works and why. Each page names the decision
record (ADR) behind it.

| Page | What it covers |
| --- | --- |
| [The ConfigSet](configset.md) | The file format: groups, devices, target and intent |
| [Groups and merge order](groups.md) | How shared settings combine with a device's own intent |
| [Regions](regions.md) | Why each device names a region, and what `--region` does |
| [Managed lists](managed-lists.md) | `merge` and `full`: which items Gleipnet may remove |
| [Drift guard](drift-guard.md) | How the planned executor avoids erasing manual changes |
| [Model profiles and limits](model-profiles.md) | Per-model port, feature, scale and firmware checks |
| [Secrets and TLS](secrets-and-tls.md) | Secret references and the TLS default |
| [Rules, codes and layers](rules-and-layers.md) | The five check layers and the CV codes |
| [Exit codes](exit-codes.md) | What each exit code means |
| [Schema source](schema.md) | Why the schema lives in protobuf files |

See also the [guides](../guides/index.md), the [demos](../demos/index.md),
the [reference](../reference/index.md) and the
[acceptance tests](../acceptance/index.md).
