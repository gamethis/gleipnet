---
id: GN-5
title: Match classic IOS rebuild versions to their release train
type: fix
status: open
phase: 1
created: 2026-12-19
---

## Problem

The version matcher in `validate/models.go` does not match classic IOS rebuilds such as `15.2(7)E9` to the supported train `15.2(7)E`.

## Done when

- A detected or declared rebuild version matches its train.
- Tests cover rebuild suffixes and a non-matching train.
