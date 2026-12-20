---
id: GN-15
title: CONTRIBUTING merge step for a shared, dirty main checkout
type: docs
status: open
phase: 1
adrs:
  - ADR-0052
created: 2026-12-20
---

## Problem

`docs/CONTRIBUTING.md` step 6 says to merge "from the main checkout, with no
uncommitted changes in it" and to use `git merge --squash`. Several sessions
share one main checkout, and it is almost never clean: GN-5 (`d7ee549`) and
GN-13 (`5560ab4`) were merged another way, by writing the branch's blobs into
the index with `git update-index --cacheinfo` and leaving the working tree
alone. GN-6 was blocked by the documented rule. The guide and practice
disagree.

The other way has its own risks the guide does not cover:

- The pre-commit hook tests the working tree, not the index, so the commit
  is gated on other sessions' uncommitted edits rather than on the merged
  tree.
- A file the branch deletes needs `--force-remove`, and an executable needs
  mode `100755`.
- After the commit, files the branch changed differ from the new `HEAD` in
  the working tree until their owners restore or rebase their edits.

## Done when

- Step 6 either describes the index-staging merge, with its checks (nothing
  staged before, `git diff --cached` equals the branch diff after, deletes
  and modes), or states one rule that keeps the main checkout clean, such as
  every session keeping uncommitted work in its own worktree.
- The guide says which tree the pre-commit hook gates in that case, and how
  to gate the exact merged tree.
- ADR-0052 is amended if the decision changes.
