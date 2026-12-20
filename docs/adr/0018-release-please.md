# 0018. Releases are cut by Release Please from conventional commits

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 1
- Goals served (ADR-0012): repeatability, simplicity. Cost: one CI action
  dependency and a commit-message rule.

## Context

The owner asked for Release Please support. The repo already uses
conventional commits, tags drive `apidiff` and `buf breaking`, and the plan
asks for a changelog and versioned static binaries. There is no git remote
yet, so nothing runs until the repo is on GitHub.

## Decision

- `googleapis/release-please-action@v4` runs on every push to the default
  branch (`.github/workflows/release-please.yml`), with
  `release-please-config.json` and `.release-please-manifest.json` (starts at
  `0.0.0`; first release is `v0.1.0`).
- Release type `go`, tags `vX.Y.Z`, `CHANGELOG.md` at the root. Before 1.0,
  `feat` bumps the minor version (`bump-minor-pre-major`).
- One version source: `validate.Version` in `validate/validate.go`, annotated
  `x-release-please-version`, so the release PR bumps it. Builds also stamp
  it from `git describe` with `-ldflags -X` (`task build`).
- When a release is created, a job runs `task ci`, builds the static binaries
  with `task build`, writes `SHA256SUMS`, and attaches them to the release.
- A `commit-msg` hook in `.githooks/` rejects non-conventional subjects.

## Consequences

- Every commit subject must be `type(scope)!: summary`; the hook enforces it
  locally. Squash-merge titles on GitHub must follow it too.
- Tags now come only from merged release PRs; do not tag by hand.
- After the first tag, `apidiff` and `buf breaking` start comparing against it.
- The workflow cannot be tested locally; it first runs after a remote exists.
  Creating the remote and enabling Actions is the owner's call.
- Release binaries are not signed yet; add signing (e.g. cosign or GitHub
  artifact attestations) in its own ADR before calling releases production.

## Rejected

- GoReleaser: more features (packaging, signing) but a second release config
  and no changelog-PR flow; can be added under Release Please later.
- Hand-written tags and changelog: not repeatable.
