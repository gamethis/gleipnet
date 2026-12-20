# 0057. Docs are generated from their source and published once per release

- Status: Proposed (2026-12-20)
- Date: 2026-12-20
- Phase: 1 (decision); the implementation lands in its own changes
- Issue: [#85](https://github.com/gamethis/gleipnet/issues/85)
- Amends on acceptance: ADR-0014 (what is generated, how the site is
  published, and a site layout that overrides the theme's), ADR-0018 (the
  release workflow also publishes the docs)
- Depends on: ADR-0056 (vendor modules and schema sections, issue
  [#84](https://github.com/gamethis/gleipnet/issues/84), Accepted). Only its
  contract is used here: a vendor is a module under `plugins/<vendor>` that
  registers one descriptor per platform, and a section is a proto and Go
  package with a registered glossary source. Sections 3 and 6 apply in full
  when that ADR lands; until then the one module and its one build are the
  default build.
- Goals served (ADR-0012): repeatability (every reference page is built
  from the code it describes, and every release keeps its own docs). Goal
  it costs: simplicity (an assembly step, a `gh-pages` branch, a theme
  layout override and one more publish job).

## Context

- **Generated pages today.** `docs/reference/glossary.md` comes from proto
  comments (`tools/protoc-gen-gleipnet`, mode `glossary`, ADR-0013).
  `task generate` writes it, and `task generate:check` fails when it is
  stale. `docs/reference/rules.md` comes from `validate.Rules()`.
  `docs/acceptance/catalog.md` comes from `test/acceptance/catalog.yaml`.
  Demo pages carry `demo-run` and `demo-file` markers, and `test/docs`
  re-runs each one against the real binary. These three generators are Go
  tests with an `-update` mode, and each test fails when a committed page
  is stale.
- **Planned, not built.** ADR-0054 asks for `docs/reference/settings.md`,
  generated from one Go list of setting keys. Nothing generates the CLI
  reference, the exit codes, or the HTTP and gRPC API reference.
  `docs/concepts/exit-codes.md`, `docs/guides/validate-cli.md` and
  `docs/guides/validator-server.md` are hand-written, and no test compares
  their tables with the binary. `internal/cli` declares each flag by hand
  with the standard `flag` package. A `config.Binding` list maps each
  setting flag to its environment variable and config field. Other flags,
  such as `-f` and `--output`, have no binding. `validator.proto` has no
  HTTP annotations: `internal/validatorsvc` registers its HTTP routes by
  hand.
- **Parts.** Only the validator is built. The publisher, executor and poller
  are planned (phases 2 to 3b). The tester is Proposed (ADR-0015).
- **Build variants.** ADR-0056 lets a build choose its vendors: the default
  set (Cisco and FRR), a subset (`VENDORS=cisco`), the full in-tree set, or
  a custom `main` module that imports vendors from other repositories. Each
  build holds different platforms, rule codes and model profiles. Schema
  sections can be replaced. One reference cannot describe every variant.
  Under ADR-0056 the core module's tests register only a fake platform, so
  a page that lists Cisco or FRR data can only be written from the
  `cmd/gleip` module, which imports the vendors.
- **One version online.** `.github/workflows/pages.yml` builds `docs/` with
  `actions/jekyll-build-pages` on every push to `main` that changes `docs/`
  or the workflow, and deploys it with `actions/deploy-pages`. Each deploy
  replaces the whole site. A user of a release reads the docs of unreleased
  `main`.
- **Releases.** Release Please tags `vX.Y.Z` and creates the release
  (ADR-0018). The `binaries` job runs inside `release-please.yml`, because a
  tag pushed with `GITHUB_TOKEN` does not start other workflows. Release PR
  #8 would tag 1.0.0. `validate.Version` carries the version, and the
  release PR rewrites it. ADR-0056 tags each module on its own
  (`plugins/cisco/v1.2.0`), the core first.
- **Version strings in committed files.** The current version string
  `v0.1.0-dev` appears in goldens under `testdata/golden/` and in demo
  output in `docs/`. A release PR changes `validate.Version`, so every
  committed file that holds it goes stale at the release.
- **Links.** `test/docs/links_test.go` checks every relative link and anchor
  in every Markdown file of the repository. It already rejects a
  root-absolute link (`/guides/x.md`) and a site page that links outside
  `docs/`. So every site link is relative to its page.
- **Rendered links are absolute.** The `jekyll-relative-links` plugin (on
  in `docs/_config.yml`) and the Primer theme's layout build link, stylesheet
  and title URLs from `baseurl`. So rendered HTML holds the site's base path
  (`/gleipnet/...`). A byte copy of a rendered folder still points into the
  folder it was built for.
- **ADR-0014** chose GitHub's built-in Jekyll and no local site toolchain.
  It rejected MkDocs and Hugo as "another toolchain to download, pin and
  run in WSL". At that time there was no CI. CI now runs on GitHub-hosted
  Linux runners.

## Decision

### 1. Every reference page is generated from the code it describes

`gleip docs` (section 3) is the one writer of every page whose content
depends on what a build holds. The other generators write pages that are
the same in every build.

| Page | Source of truth | Writer |
| --- | --- | --- |
| Glossary: one page per schema section (`docs/reference/schema/<section>.md`) and an index (`docs/reference/glossary.md`) | Proto comments (ADR-0013) | `protoc-gen-gleipnet`, mode `glossary` (ADR-0056 section 7); `gleip docs` only for a replacement section in a custom build (section 6) |
| Rule catalog (`docs/reference/rules.md`) | The registered rules: core, sections, every in-tree vendor | `gleip docs` from the full in-tree build (ADR-0056 section 7); until the migration, `test/docs` from `validate.Rules()`, as today |
| Settings (`docs/reference/settings.md`) | The Go list of setting keys (ADR-0054) | `gleip docs` |
| Usage page per part (`docs/reference/parts/<part>.md`, section 2) | The command table, the route table and the settings list | `gleip docs` |
| CLI commands and flags (`docs/reference/cli.md`) | The command table the CLI parses with (below) | `gleip docs` |
| Exit codes (`docs/reference/exit-codes.md`) | The Go list of exit codes the CLI returns | `gleip docs` |
| HTTP API (`docs/reference/http-api.md`) | The route table each server registers its handlers from | `gleip docs` |
| Platform pages (`plugins/<vendor>/docs/reference/`, section 6) | Each platform's registered descriptor | `gleip docs` |
| gRPC API (`docs/reference/grpc-api.md`) | Service and message comments in `proto/gleipnet/<part>/v1/*.proto` | `protoc-gen-gleipnet`, new mode `api` |
| Acceptance catalog (`docs/acceptance/catalog.md`) | `test/acceptance/catalog.yaml` | `task docs:acceptance` (exists) |
| Demos and examples | `demo/` files and the binary's real output | `test/docs` markers (exist) |

- **One definition, two uses.** The CLI moves to one declarative command
  table: each command and flag has its name, type, setting key and help
  text. A flag that sets a setting takes its default from the ADR-0054
  settings list, so a default is written once. The parser and the docs
  read the same table. Each server registers its HTTP handlers from a route
  table that also holds the method, path, auth and one-line purpose. A
  flag, route or exit code that has no help text fails a test.
- **Generated pages are committed.** Each starts with a comment naming its
  source and its writer, and is never edited by hand (ADR-0014). Reviewers
  see their diff in the pull request.
- **Committed pages carry no version string.** A release PR changes only
  `validate.Version`. A page that held the version would go stale at every
  release, and the release gate would fail. The version reaches the
  rendered site only through the assembly step (sections 4 and 7). `gleip docs`
  prints the version only when called with `--stamp`, which the custom
  builds of section 3 use and the committed pages never do.
- **Stale is a failure.** Each writer has a check that fails when a
  committed page differs from its output, as the existing ones do:
  `task generate:check` for the `protoc-gen-gleipnet` modes, and a Go test
  with an `-update` mode for the rest. The test that compares `gleip docs`
  output lives in the `cmd/gleip` module, which builds the full in-tree
  set.
  `task docs:generate` runs every writer in order. `task ci` runs every
  check. `generate:check` compares a fixed list of files, so each new
  `protoc-gen-gleipnet` page is added to that list.
- **Hand-written pages stay beside them.** `docs/concepts/` explains how it
  works and why. `docs/guides/` explains how to do a task. Guides link to the
  reference for every flag and key. They do not copy tables from it. Where a
  guide shows a command and its output, it uses a `demo-run` marker, so a
  test keeps it true.

### 2. A usage page for each part, in CLI and server mode

Each part gets one generated page, `docs/reference/parts/<part>.md`, when
the part is built. Today that is the validator only. The publisher,
executor, poller and tester get theirs in the phase that builds them, and
their concept pages keep saying "planned" until then.

A part's page holds, in this order:

1. CLI mode: each command, its flags, the environment variable and YAML key
   of each flag, defaults, and exit codes.
2. Server mode: the listen settings, every HTTP route and gRPC method, auth,
   the settings API of ADR-0054, which keys are reloadable, and the metrics
   it exports.
3. Every setting of the part, from the ADR-0054 list.

A hand-written guide per part (`docs/guides/run-<part>.md`) says how to get
the binary (the release assets and the `SHA256SUMS` check), walks through a
first run with `demo-run` markers, and links to the generated page.

### 3. `gleip docs` writes the reference of the binary that runs it

A new command, `gleip docs --out <dir>`, writes the generated reference
pages of exactly what that binary holds: its parts, commands, flags,
settings, routes, exit codes, compiled-in platforms, model profiles and rule
codes, and the registered schema sections. Each page names the vendors and
sections in the build. It reads registries and tables only. It reads no
config, contacts no device and resolves no secret.

- The repository's committed reference is the output of the **full
  in-tree build** (ADR-0056 section 7). Each vendor-specific entry, such as
  a rule code or a model profile, names its vendor.
- A **subset build** is described by the same site: the core pages, plus the
  pages of the vendors it holds. Each vendor page says which `VENDORS`
  value includes it. No page is built per combination of vendors.
- A **custom build** (a `main` module that imports other vendors) runs
  `gleip docs --stamp` itself. Its owner gets the exact reference of that
  binary, with its version, offline, with no access to this repository's
  site.

### 4. One site copy per release, plus `latest` and `main`

**Rendering stays on GitHub's Jekyll** (ADR-0014). No local site toolchain is
added. **Versions are stored on a `gh-pages` branch** of rendered HTML, one
folder per version. Copies never sit on `main`, so `TestLinks` and every
other repository walk see one copy of the docs.

**A site version is a release of the `gleip` binary.** Its folder is named
by the binary's release tag: `vX.Y.Z` today, the `cmd/gleip` module's
version once ADR-0056 splits the modules. A vendor or section module
released on its own publishes no site version. Its docs reach the site with
the next binary release that requires it. A vendor in another repository
publishes its own docs from its own repository.

URL scheme, under the Pages site root (`/gleipnet/`):

| Path | Holds | Updated by |
| --- | --- | --- |
| `vX.Y.Z/` | The docs of release `vX.Y.Z`, one folder per release tag | The release workflow, on a new tag |
| `latest/` | The newest release, rendered a second time with `latest/` as its base path | The release workflow |
| `main/` | The docs of `main`, with a banner: "unreleased" | Every push to `main` that changes the docs |
| `versions.json` | Every published release tag, newest first, plus `latest` and `main` | Both publish jobs |
| `<version>/pages.json` | Every page path of that version | The assembly step, per version |
| `index.html` | A redirect page to `latest/`, or to `main/` while no release exists | Both publish jobs |
| `404.html` | A page that sends an unknown path to the same path under `latest/` | Both publish jobs |

- **One folder per release tag.** The owner requires that a reader can pick
  any release. Folders are never deleted or rewritten after their tag is
  published.
- **`latest` is rendered, not copied.** Rendered URLs hold their base path
  (see Context). So the release job renders the newest release twice: once
  with `baseurl` `/gleipnet/vX.Y.Z` and once with `/gleipnet/latest`. Deep
  links into `latest/` stay inside `latest/`.
- **Stamping.** The version is the binary's release tag from Release Please
  (ADR-0018). The assembly step (section 7) writes it into the build copy's
  `_config.yml`, with the site's base path plus the version folder as
  `baseurl` (`/gleipnet/v1.2.3`). The layout shows it on every page. The
  step fails when the tag differs from `validate.Version` at that tag. For
  `main`, the stamp is `main` and the short commit hash.
- **Links keep working.** Source links are relative to their page, and
  `TestLinks` already enforces that. Each folder is rendered with its own
  `baseurl`, so its links stay inside it. The version selector,
  `index.html` and `404.html` are the only things that cross a version
  folder.
- **Old root URLs.** Today's site serves pages at the root
  (`/gleipnet/reference/rules.html`). After the move, `404.html` sends
  such a path to `latest/` with the same path, and to `latest/` itself when
  that page does not exist.
- **Base path risk.** Rendered folders hold `/gleipnet/` in their URLs. A
  repository rename or a custom domain breaks every stored folder. Then the
  owner reruns the reusable workflow (section 7) on each old tag, in its
  `rebuild` mode, through a new ADR.

### 5. Every page has a version selector

This is a requirement of the owner, not an option.

- **Where.** An include in a copy of the theme's default layout
  (`docs/_layouts/default.html`; `docs/` has no layout of its own today)
  puts the selector in the header of every page, in every version folder,
  `latest/` and `main/`.
- **What it lists.** It reads `versions.json` from the site root at page
  load. It lists every release tag, then `latest` and `main`. Old versions
  read the same file, so their selector lists releases made after them
  without a rebuild. The current version is selected.
- **What it does.** Choosing a version opens the same page in that version
  when that version's `pages.json` lists the page. Otherwise it opens that
  version's home page.

Acceptance criteria. One acceptance case in `test/acceptance/catalog.yaml`
(ADR-0016), with its ID taken when it is written, holds all four, and tests
over the assembled tree and the `gh-pages` tree check them:

1. Every HTML page in every published folder holds the selector.
2. `versions.json` holds exactly the release tags that have a folder on
   `gh-pages`, newest first, plus `latest` and `main`.
3. For each page of each version, and each other version, the selector's
   target is that page when the other version's `pages.json` lists it,
   and that version's home page when it does not. The selector's
   target logic is one function, tested with a table of these cases.
4. Each version's `pages.json` lists exactly the HTML pages in its folder.

### 6. Vendors and schema sections carry their own docs

- **A vendor module** holds `plugins/<vendor>/docs/`: hand-written pages
  (setup, transports, known limits) and the pages `gleip docs` writes from
  its descriptors, one per platform (supported features, interface names,
  model profiles, rule codes). Its own tests keep the generated pages fresh.
- **A schema section** holds no Markdown of its own. Its glossary page is
  generated from its registered glossary source, as in section 1. A
  replacement (ADR-0056, `section.Replace`) keeps the section's messages
  and registers its own glossary source. So `gleip docs`, run from a build
  that holds the replacement, writes the replacement's glossary page.
- **Merge at build time.** The assembly step copies each vendor's
  `docs/` folder to `platforms/<vendor>/` of the build tree. For an in-tree
  vendor it reads the folder in the repository. For a vendor in another
  repository it reads the module at the version `cmd/gleip/go.mod`
  requires, checked against `cmd/gleip/go.sum` (`go mod download`), so the
  docs match the code in the binary.
- **Links in vendor docs** may target pages in the same vendor folder, or
  core site pages through the folder they are mounted under
  (`../../reference/glossary.md` from `platforms/<vendor>/index.md`).
  `TestLinks` gets a mount table and checks vendor pages at their mounted
  path, so it checks the merged site, not the source layout.

### 7. One assembly step and one publish path

- **Assembly** is a Go program in this repository, run by `task docs:site`.
  It copies `docs/`, mounts the vendor folders, writes the stamped
  `_config.yml` and `pages.json`, and writes the tree to `_site-src/`
  (git-ignored). `TestLinks` and `test/style` walk every folder except a
  short skip list. Both add `_site-src/` to it, so a local run adds no
  second copy to their walks. The same code serves the link test and the
  publish, so the test checks what is published.
- **One reusable workflow** (`workflow_call`) assembles, renders with
  `actions/jekyll-build-pages`, commits the rendered folders to `gh-pages`,
  rewrites `versions.json`, `index.html` and `404.html`, and deploys the
  `gh-pages` tree with `actions/upload-pages-artifact` and
  `actions/deploy-pages`. Only this workflow writes `gh-pages`. Its inputs
  are the channel (`main` or `release`), the ref, and a `rebuild` mode for
  an old tag.
- **Two callers.** `pages.yml` calls it on a push to `main`, with channel
  `main`. Its path filter grows to `plugins/*/docs/**` once vendor docs
  exist. A new `docs` job in `release-please.yml` calls it after the
  release is created, with the tag, as the `binaries` job does today.
- **No two publishes at once.** Each calling job sets the existing `pages`
  concurrency group with `cancel-in-progress: false` and `queue: max`. The
  called workflow sets no group of its own, so caller and callee never wait
  on each other. By default GitHub keeps one pending run per group and
  cancels the older one, so without `queue: max` a `main` push could drop a
  queued release publish.
- **Permissions.** GitHub grants token permissions per job, not per step.
  Only the job that commits to `gh-pages` gets `contents: write`. Only the
  deploy job gets `pages: write` and `id-token: write`, as today. A called
  workflow gets no more than its caller grants, so each calling job grants
  all three.

## Consequences

- Once the writers land, a flag, setting, route, exit code, rule or
  schema field cannot ship without its reference entry. The staleness
  checks fail first.
- A release's users read the docs of their release, and every page lets
  them switch to any other release, `latest` or `main`.
- `gh-pages` grows by one rendered copy per release, plus `latest`. GitHub
  Pages limits the size of a site. When the branch nears that limit, the
  owner decides what to drop, in a new ADR.
- Rendering still cannot be checked locally, as under ADR-0014. The
  assembled Markdown tree can be: links, anchors, stamps, mounts and
  `pages.json` are tested in Go. The selector's target logic is tested as
  one function.
- The CLI rewrite to a command table is the largest piece of work. It
  lands before the publisher's CLI, so later parts start on it.
- `gleip docs` is a new public command. Its output format is not public
  API. Its exit codes are the existing ones.
- The version string in today's goldens and demo output breaks the gate
  when a release PR changes `validate.Version`. That is fixed in its own
  change, before the first release, and not by this ADR.
- Tests to add with the implementation: the staleness test of each new
  writer, a test that every flag, route and exit code has help text, an
  assembly test that checks stamps, vendor mounts and `pages.json`, the
  version selector's acceptance case (section 5), the mount table in
  `TestLinks`, `_site-src/` in the skip lists of `TestLinks` and
  `test/style`, and an acceptance case for `gleip docs` (ADR-0016). The
  existing link, anchor and demo checks stay as they are.
- On acceptance, ADR-0014 and ADR-0018 get an amendment line pointing here,
  and `docs/reference/index.md` lists the new pages as each lands. Step 3
  of `docs/CONTRIBUTING.md` names `task docs:generate`, and the CLI table
  in `docs/plan.md` gains `gleip docs`.

## Rejected

- **Rebuild every tag on every deploy, from the Actions artifact only.**
  Keeps no state on a branch, but every publish rebuilds all old versions
  with today's workflow. An old tag's docs may no longer build, and
  publishes get slower with each release.
- **MkDocs with a versioning plugin (for example `mike`).** It does what
  section 4 does, with a nicer theme. It adds a Python toolchain and its
  packages to pin in CI, a new dependency for owner approval, and a second
  markup dialect to move the existing pages into. Its gain over the Jekyll
  plus `gh-pages` design is the theme and search.
- **Hugo.** A Go program, so it could be pinned in `tools/go.mod` like the
  other tools (ADR-0009). It brings a large dependency tree into the tools
  module, its own template language and content layout, and its own
  versioning work: it gives no per-version folders by itself.
- **Docs copies per version on `main` (`docs/v1.2/`).** Every repository
  walk, link check and search would scan each copy, and each release would
  add a large commit to `main`.
- **One folder per minor, overwritten by each patch.** A smaller branch, but
  a reader could not pick a patch release, and the owner requires every
  release tag in the selector.
- **`latest` as a byte copy.** Rendered URLs hold the base path, so the
  copy's links, stylesheet and title would point into the release's own
  folder.
- **`latest` as a redirect.** Pages has no server-side redirects. A
  meta-refresh page per path would be needed to keep deep links working.
- **The selector probes the target page with a request.** It works only
  online, and a network error would look like a missing page.
  `pages.json` gives the same answer from a file the tests check.
- **The version string in committed pages.** Every release PR would make
  them stale and fail the release gate.
- **One site per build variant.** The number of vendor and section
  combinations grows with every vendor. Per-vendor pages plus `gleip docs`
  for custom builds cover every variant with one site.
- **Hand-written usage pages per part.** Nothing keeps them true:
  `docs/guides/validate-cli.md` has no `demo-run` marker, and no test
  compares its tables with the parser. Only a page built from the parser's
  own table stays true.
