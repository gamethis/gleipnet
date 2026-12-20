# 0014. Documentation site on GitHub Pages from docs/

- Status: Accepted
- Date: 2026-12-19
- Phase: 1
- Goals served (ADR-0012): simplicity, repeatability.

## Context

The owner requires a documentation site in the repo, hosted on GitHub Pages,
with a glossary for every schema item, configuration guides, explanations of
how it works, and demos.

## Decision

`docs/` is the site source, built by GitHub Pages' built-in Jekyll with the
default theme, published by the `.github/workflows/pages.yml` workflow. No
local site toolchain. Sections:

- `docs/concepts/` — how it works.
- `docs/guides/` — how to configure things.
- `docs/demos/` — runnable walk-throughs; each demo's config lives in `demo/`
  and a test runs it so the documented output stays true.
- `docs/reference/` — generated pages (glossary, rule catalog). Never edited by hand; a test fails if they differ from the generator.
- `docs/adr/` — decisions.

## Consequences

- The repo has no remote yet. Creating one and enabling Pages publishes the
  docs; that is the owner's step.
- Site rendering cannot be checked locally; markdown is checked by tests and links by a link test.

## Rejected

- MkDocs or Hugo: another toolchain to download, pin and run in WSL for a docs site the built-in Jekyll covers.
