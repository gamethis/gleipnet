# 0052. Changes reach main through issue, branch, reviews and a squash merge

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 1
- Goals served (ADR-0012): safety (reviews and a clean gate before merge),
  repeatability (each change is one checked commit). Cost: more steps per
  change; a typo fix still needs an issue.

## Context

Until now every Claude session edited one shared working tree and committed
straight to `master` when the owner asked. On 2026-12-19 that caused three
faults in one day:

- `3365228` carried executor cases under a poller subject.
- `29d5bed` (platform ADRs) swept in another session's backup cases.
- `ea445ac` left `master` failing `TestCatalogPage`, because the pre-commit
  hook tests the working tree, not what is staged.

No contribution guide existed. The rules lived in `CLAUDE.md`, the ADRs, the
Taskfile and the hooks. The repo has no git remote and no issue tracker.

## Decision

`docs/CONTRIBUTING.md` holds every rule a contributor follows. `CLAUDE.md`
imports it and keeps only agent-only material. Each change:

1. **Issue.** Opened as `issues/GN-NNNN-<slug>.md` by its own
   `chore(issues): open GN-N` commit on `master`, before branching, so two
   worktrees never take the same number. Issue files move to GitHub Issues
   when the repo goes public.
2. **Branch** `<type>/GN-N-<desc>` in its own worktree under `../gleipnet-wt/`.
3. **One complete change.** Code, tests, acceptance case, proto comments,
   every regenerated file and docs land together. An ADR the change depends on
   lands earlier as Proposed and must be Accepted before the change merges.
4. **Reviews**, by what the change touches:
   - Go or proto: `/simplify`, `tester`, `/code-review` (`high`; `max` on
     risky paths), `reviewer`, then `safety-auditor` on risky paths.
   - Tests or acceptance catalog only: `tester`, `reviewer`.
   - Docs, ADRs or model data only: `reviewer`; model data also
     `model-profile-curator`.
5. **Gate.** Rebase on `master`, then `task ci` on the result.
6. **Merge.** On the owner's go-ahead in the session, the agent that did the
   work squash-merges one conventional commit with trailers `Refs: GN-N`,
   `Reviewed-by: <reviews>` and, on risky paths, `Safety-audit: pass`. The
   same commit sets the issue's `status: done`. The agent then deletes the
   branch and removes the worktree.

The commit-msg hook enforces the trailers on `master`. Risky paths are listed
once, in `.githooks/risky-paths`.

## Consequences

- `.githooks/commit-msg` rejects a commit on `master` without `Refs: GN-N`
  naming an existing issue file; one that changes Go, proto or a hook without
  `Reviewed-by:`; and one that changes a risky path without `Safety-audit:`.
  `chore(issues): open` commits (which may touch only `issues/`) are exempt.
  A real merge (`MERGE_HEAD` present) is refused, since only squash merges
  land; an amend is checked against the parent of the commit it replaces.
  Release Please commits are made on GitHub and never run this hook. The hook
  reads both names of a rename, reads names with odd characters unquoted,
  takes risky-path entries as literal prefixes, and fails closed if the
  risky-paths list is missing. The list is the union of the work tree's copy
  and the base commit's, so a change that shrinks it is itself audited.
  The hook checks that the trailers exist, not that the reviews ran. It runs
  only on `git commit`: `--no-verify`, another `core.hooksPath`, a
  fast-forward merge, cherry-pick, revert, rebase or a direct ref update skip
  it.
- `test/issues` fails on a duplicate or skipped number, a bad front-matter
  field, or a stale `issues/README.md` (regenerate with `task issues:index`).
- Branch commits are free-form; only the squash subject must be conventional.
- `CLAUDE.md` imports `docs/CONTRIBUTING.md`, so agents load the rules.
- Sections for outside contributors (license, DCO or CLA, code of conduct,
  security reporting, issue and PR templates) are added when the repo goes
  public. That is a separate owner decision.
- This ADR's own change is the bootstrap: it is made in the shared tree,
  before the flow it describes exists.

## Rejected

- Keep direct commits in one shared tree: the three faults above.
- Rebase and fast-forward: every branch commit would need a clean
  conventional subject, and the changelog gets one line per commit.
- Jira project `GN`: the owner chose to keep issues in git.
- Issue numbers taken on the branch: parallel worktrees collide.
- Trailers without a hook check: a skipped review would look like an oversight.
