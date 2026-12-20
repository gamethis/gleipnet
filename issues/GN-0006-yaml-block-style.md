---
id: GN-6
title: YAML files are block style across the repo
type: chore
status: done
phase: 1
created: 2026-12-19
---

## Problem

YAML in the repo mixed flow (`{a: 1}`, `[a, b]`) and block style, which made
diffs and reviews harder. Nothing checked it.

## Done when

- Every `.yaml`, `.yml`, Markdown `yaml` block and Markdown front matter is
  block style, with comments kept and each file loading to the same data.
- `test/style` (`TestYAMLIsBlockStyle`) enforces it, and CONTRIBUTING states the rule.
