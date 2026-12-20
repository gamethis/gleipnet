---
id: GN-10
title: Settings, storage, metrics and logging for every server (ADR-0054)
type: docs
status: open
phase: 1
adrs:
  - ADR-0054
created: 2026-12-19
---

## Problem

Each server would take settings, read and write storage, count work and log
in its own way. No decision covers S3 or Azure Blob storage.

## Done when

- ADR-0054 is committed with its row in `docs/adr/README.md`.
