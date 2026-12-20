---
id: GN-12
title: test/issues git commands escape their scratch repo inside a hook
type: fix
status: done
phase: 1
created: 2026-12-19
---

## Problem

The pre-commit hook runs `task test`, which runs `test/issues`. Its scratch
repos ran git with the hook's inherited `GIT_DIR`, `GIT_INDEX_FILE` and
`GIT_WORK_TREE`, so in a worktree commit the test's `git init`, add and
commit acted on the real repository: a branch moved to a test commit and
`core.bare` was set to true.

## Done when

- Every git and hook command in `test/issues` runs with no `GIT_*` variables.
- Run with `GIT_DIR` pointing at a decoy repo, the tests leave it unchanged.
