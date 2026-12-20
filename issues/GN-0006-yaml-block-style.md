---
id: GN-6
title: YAML files are block style across the repo
type: chore
status: open
phase: 1
created: 2026-12-19
---

## Problem

YAML in the repo mixes flow and block style, which makes diffs and reviews harder.

## Done when

- Every `.yaml`, `.yml` and Markdown `yaml` block is block style.
- `test/style` (`TestYAMLIsBlockStyle`) enforces it, and CONTRIBUTING states the rule.
