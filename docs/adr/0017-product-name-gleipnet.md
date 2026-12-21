# 0017. The product is named Gleipnet, with the CLI `gleip`

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 1
- Goals served (ADR-0012): simplicity. Cost: one repo-wide rename.

## Context

The working name `ciscoctl` ties the product to one vendor. The plan adds
other network operating systems (FRR and more) after Cisco. Candidate names
were compared for vendor neutrality and availability: `keel` was dropped
because keel-hq/keel is an established infrastructure tool. The GitHub
user/org `gleipnet` and a repo of that name were free when checked. Nothing
has been published, there is no git remote and no importer yet, so the rename
is cheap now and expensive later.

## Decision

Rename in one change:

- Product and repo: Gleipnet. Binary and CLI: `gleip` (`cmd/gleip`).
- Go module path: a placeholder (ADR-0002), since replaced by
  `github.com/gamethis/gleipnet` (ADR-0056, step 1).
- Environment variables: `CISCOCTL_*` become `GLEIP_*`.
- Proto packages: `ciscoctl.*.v1` become `gleipnet.*.v1`; the plugin
  `protoc-gen-ciscoctl` becomes `protoc-gen-gleipnet`.
- Docs, agents, skills, README, CLAUDE.md and ADR text use the new names.
  Past ADRs keep their numbers and decisions; only the names change.
- Rule codes (CV, CP, CT) and exit codes do not change: they are public API.
- The repo folder is renamed to `gleipnet` once no session is working in it.

## Consequences

- Old `CISCOCTL_*` variables stop working. Nothing reads both: there are no
  users yet, so no alias is kept.
- `buf breaking` has no release tag to compare, so the package rename is not
  flagged; after the first tag, a package rename would be a breaking change.
- Trademark and name availability must be checked again before anything is
  published (a remote, GitHub Pages, a release).
- Cisco, IOS XE, NX-OS and IOS XR stay named where they describe supported
  platforms.

## Rejected

- Keep `ciscoctl`: implies Cisco only, and the roadmap is multi-vendor.
- `keel`: collides with keel-hq/keel.
- Rename later: every importer, env file and docs link would break then.
