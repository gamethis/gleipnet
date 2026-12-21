# 0056. Vendor platforms are build-time plugins, and schema sections are standalone packages

- Status: Accepted (owner, 2026-12-20)
- Date: 2026-12-20
- Phase: 1 (decision); the migration runs before 1.0.0 is tagged, see Migration
- Issue: [#84](https://github.com/gamethis/gleipnet/issues/84)
- Amends on acceptance: ADR-0002 (one module), ADR-0003 and ADR-0013 (the
  list of public packages), ADR-0007 (where model profiles live), ADR-0016
  (where vendor acceptance cases live), ADR-0018 (one version and tag per
  module, not one per repository), ADR-0019 (what a new platform adds, and
  which `native` blocks warn), ADR-0046 (the platform bit table),
  and the hard rules and recipes in `docs/CONTRIBUTING.md` that name
  `validate/models/` and one acceptance catalog
- Supersedes in part on acceptance: ADR-0036 (per-platform YANG paths, CLI
  templates, `min_version` and platform lists move from the proto fields to
  the plugins)
- Goals served (ADR-0012): scale (vendors are added, built and released
  apart), safety (a build holds only the vendors it runs, every plugin
  passes one conformance suite, and a config for a missing vendor is an
  error), repeatability (plugin versions are pinned in `go.sum`). Goal it
  costs: simplicity (more Go modules, registries between the core and the
  vendors, a one-time public API move).

## Context

The owner set these priorities on 2026-12-20 (issue #84 and its comments):

- Cisco and FRR first, then the platforms of ADR-0047 to ADR-0051.
- Each vendor is a build-time plugin. A build selects which vendors it holds.
- Each vendor can move to its own repository later without breaking builds.
- Each schema section is standalone. A section can be moved to its own
  repository, or replaced by another implementation, alone.

The code today does not allow any of this:

- **One module, one bit table.** `validate/platform.go` holds a hand-written
  bitmask per feature (`xe | nx | xr | ios | frr`), the interface-name
  patterns per platform and the transports per platform. Other checks also
  branch on the platform: built-in VRFs in `validate/refs.go`, reserved VLAN
  IDs and the full-scope lockout check in `validate/semantic.go`, the known
  platforms in `validate/models.go`. Every new platform edits these files.
  All model profiles live in `validate/models/`. `checkPlatform` skips a
  feature that has no row in the table.
- **Closed lists.** `Target.platform` is the proto enum `TargetPlatform` in
  `configset.proto`. The generator turns it into the tag
  `enum:"iosxe|nxos|iosxr|ios|frr"` on `spec.Target.Platform`. A vendor in
  another repository cannot add a value to it. `transport_preference` is the
  closed enum `TargetTransportPreference` in the same way.
- **One package for every section.** `interfaces.proto`, `routing.proto`,
  `security.proto` and `services.proto` import only `options.proto` and
  `google/protobuf/struct.proto`. But they all share the proto package
  `gleipnet.config.v1` and the Go package `spec`. Files are not the real
  sections either: `intent.proto` itself defines `System`, `Management`,
  `AAA`, `Layer2` and `Stacking`; `security.proto` also holds `VPN` and
  `NAT`; `services.proto` also holds `QoS`, `Visibility`, `NXOS` and
  `Native`. No message or enum is used by two of these groups.
- **Vendor types in the shared schema.** `Intent` has the typed field
  `nxos = 15`. `Native` mixes the generic `cli` and `yang` with the NX-OS
  only `nxapi`.
- **Cross-section checks.** `validate/refs.go` and `validate/crossdevice.go`
  check references that span sections, such as an interface naming a VRF
  defined under routing.
- **A placeholder module path.** Until migration step 1 the module had a
  placeholder path (ADR-0002) that `go` could not fetch. A plugin in another
  repository must `require` the core by a path that `go` can fetch.
- **No release tag yet.** `task apidiff` and `task proto:breaking` compare
  against the last tag and pass when there is none. Release PR #8 would tag
  1.0.0. From then on, semantic versioning forbids breaking the public API
  without a new major module path.
- **Go's `internal/` rule is by import path, not by module.** A nested
  module such as `github.com/gamethis/gleipnet/plugins/cisco` may import
  `github.com/gamethis/gleipnet/internal/...` and compile. It stops
  compiling only after it moves to another path.
- **Build tags select files, not requirements.** `go mod tidy` ignores
  build tags. A tag can leave a vendor out of the binary, but the vendor's
  module stays in `go.mod`.
- **A root `go.work` breaks the tools.** Tested in WSL with Go 1.27.5: with
  a `go.work` at the root, `go tool -modfile=tools/go.mod task` fails with
  `go: -modfile cannot be used in workspace mode`, and `go -C tools` fails
  because `tools` is not a workspace module (ADR-0009).
- **Only the validator exists.** Drivers and pollers are planned (phases 2
  to 10). Their plugin contracts cannot be designed from code that does not
  exist yet.

## Decision

### 1. Public packages and how they depend on each other

The core module gets these public packages. No arrow points back, so there
is no import cycle:

| Package | Holds | Imports (beyond stdlib and yaml.v3) |
| --- | --- | --- |
| `spec/ext` | the index of known platform, transport and vendor block names; the registry of vendor blocks at extension points (section 6); the merge and resolve hooks of sections (section 7) | none |
| `spec/core` | types shared by sections | none |
| `spec/<section>` | one section's generated types | `spec/core` |
| `spec` | `ConfigSet`, `Intent`, the loader, `Resolve`, `Hash`, `Managed` | `spec/ext`, `spec/core`, `spec/<section>` |
| `validate/rule` | the rule API: codes, issues, the emitter, the read-only view of a device | `spec` |
| `platform` | the `Descriptor` type, `Register` and the core feature names | `spec/ext`, `validate/rule` |
| `validate/section` | the section registry (section 7) | `validate/rule` |
| `validate/sections/<section>` | the default rules and hooks of one section | `validate/rule`, `validate/section`, `spec/<section>` |
| `validate` | the engine, cross-section and cross-device checks | all of the above |
| `platform/platformtest`, `spec/sectiontest` | conformance suites (section 8) | the packages they test, and `testing` |
| `platform/fakeplatform` | a test platform for core tests (section 8) | `platform` |
| `gleip` | `Main()`, the program entry point | `internal/...` |

The package is named `platform`, not `plugin`, so it does not shadow the
standard library's `plugin`.

A vendor imports only `platform`, `validate/rule`, `spec` and its
sub-packages, never `internal/`. depguard and a `go list -deps` test in
every vendor module enforce this, because the compiler does not (see
Context).

### 2. The platform descriptor

`platform.Descriptor` is a struct of data, plus optional rule functions.
A vendor package calls `platform.Register` from `init`. The first form
covers what the validator needs:

- the platform value (`iosxe`, `frr`) and a display name;
- for **every** feature the core defines (`platform.FeatureNames()`; the
  list moves from `validate` to `platform`): supported or not supported;
- the interface-name pattern, with sample good and bad names;
- the transports it offers, by name. `transport_preference` becomes a
  `string` checked against the registered transports, as `platform` is;
- built-in VRFs, reserved VLAN ranges, and what the full-scope lockout
  check must find (CV2010);
- its model profiles, as an `embed.FS` of `ModelProfile` files;
- its vendor blocks: name, extension point, Go type, and the feature name
  that gates it (for example `nxos.vpc`);
- its rule functions and the rule codes it may emit;
- per-field device mappings: YANG path, NX-API DN, CLI template,
  `min_version`. These are the options of ADR-0036. They live in a
  block-style YAML file per platform, keyed by full proto field name. A
  shared section field never carries one vendor's path.

A feature with no answer from the device's platform is an error (CV3002),
not a skip as today: block on doubt. A vendor block used on a platform
that does not declare its feature is CV3002 too, so `nxos:` on an `frr`
device fails.

Driver and poller contracts come in their own phases, each through its own
ADR. Each registers separately (`platform.RegisterDriver`), from its own
package (`plugins/cisco/iosxe/driver`). The validator package of a
platform never imports its driver. A library that only validates never
links transport code (ADR-0003). The `Descriptor` only gains new optional
fields; a zero value keeps today's meaning.

### 3. One Go module per vendor; the binary is its own module

```text
go.mod                    core: every package in section 1
cmd/gleip/go.mod          the binary: requires the core and the in-tree vendor modules
plugins/cisco/go.mod      packages iosxe, nxos, iosxr, ios, and later their drivers
plugins/frr/go.mod        package frr, and later its driver
plugins/defaults/go.mod   imports the validator packages of the default vendor set
```

- One module per **vendor**, one package per platform. Cisco's four
  platforms share interface naming, NX-API and release rules, so they ship
  and version together.
- `main` lives in `cmd/gleip`, not in the core module. Vendors require the
  core, and the binary requires both, so there is no module cycle.
- Every `main` calls `gleip.Main()`: the one in this repository and any
  custom one elsewhere.
- **No `go.work`.** It breaks the tool commands (see Context). Each nested
  module has a `replace` line to the code beside it (`../..`). Go ignores
  `replace` lines in a module that is a dependency, so importers are not
  affected. For the same reason a nested module's `require` always names a
  published version, never a `v0.0.0-…` placeholder: an importer fetches
  exactly that version. `go install …/cmd/gleip@version` refuses a module
  with `replace` lines; release binaries come from the release build
  (ADR-0018) instead.

### 4. A build selects vendors three ways

1. **Default set.** `go build` in `cmd/gleip`, or `task build`. One file per
   in-tree vendor in `cmd/gleip` imports it. A default vendor's file has
   `//go:build !gleip_custom || gleip_<vendor>`. Any other in-tree vendor's
   file has `//go:build gleip_full || gleip_<vendor>`.
2. **A subset of in-tree vendors.** `task build VENDORS=cisco` runs
   `go build -tags gleip_custom,gleip_cisco`. The binary leaves the other
   vendors out. Their modules stay in `cmd/gleip/go.mod`.
3. **Vendors from other repositories.** A small `main` module that calls
   `gleip.Main` and imports the chosen vendor modules. `task vendors:main`
   generates it from a block-style vendor list, as the OpenTelemetry
   Collector builder and `xcaddy` do. Its `go.mod` and `go.sum` pin each
   vendor's version: the ADR-0009 pattern, applied to vendors. It also
   generates a test that runs `platformtest` for every vendor against the
   core version that Go selected, because that may be newer than the one
   the vendor's own CI tested.

The default set is every in-tree vendor whose platform ADR is Accepted.
Today that is Cisco and FRR. The full set is every in-tree vendor.

### 5. A config naming a vendor not in the build is an error, never a pass

The core keeps a short index of known platform names, transports and
vendor block names, in `spec/ext`: each one with an ADR, and the module
that provides it. `Target.platform` and `transport_preference` become
`string` in proto. The loader checks only that they are strings. Layer 3
checks them against the registry and the index:

- A registered platform passes.
- A known platform that is not registered is **CV3007**, error, "platform
  not in this build". The message names the module to import, or the
  `VENDORS` value to build with. CV3007 is reserved by this ADR. It is not
  CV3004 (an unexplained gap) and not CV3006 (claimed by the tester proposal,
  `docs/proposals/tester.md`).
- Any other value is CV1004, as today, listing the registered platforms.
  The code constant stays in `spec`; layer 3 in `validate` emits it.
- At an extension point, the loader reports a key that is neither
  registered nor in the index as CV1002, as today. It keeps a known key
  whose vendor is not registered aside, undecoded, and layer 3 reports it
  as CV3007.

A library that imports `validate` with no vendor gets CV3007 for every
device. It never gets a silent pass (ADR-0012: block on doubt).
`test/importer` imports `plugins/defaults` and validates one Cisco and one
FRR config. A second test proves CV3007 with no vendor registered.

### 6. Each schema section is its own proto and Go package

One section per top-level `Intent` field, with three exceptions: `scope` and
`native` stay in the composer, and `nxos` moves to the Cisco plugin. The
`Stacking` message moves into the `layer2` package; `stacking:` stays a
top-level key.

| Section | Proto package | Go package | Holds today |
| --- | --- | --- | --- |
| core | `gleipnet.config.core.v1` | `spec/core` | nothing yet; a type moves here when a second section needs it |
| system | `gleipnet.config.system.v1` | `spec/system` | `System` |
| management | `gleipnet.config.management.v1` | `spec/management` | `Management` |
| aaa | `gleipnet.config.aaa.v1` | `spec/aaa` | `AAA` |
| layer2 | `gleipnet.config.layer2.v1` | `spec/layer2` | `Layer2`, `Stacking` |
| interfaces | `gleipnet.config.interfaces.v1` | `spec/interfaces` | `Interface` |
| routing | `gleipnet.config.routing.v1` | `spec/routing` | `Routing` |
| security | `gleipnet.config.security.v1` | `spec/security` | `Security` |
| vpn | `gleipnet.config.vpn.v1` | `spec/vpn` | `VPN` |
| nat | `gleipnet.config.nat.v1` | `spec/nat` | `NAT` |
| services | `gleipnet.config.services.v1` | `spec/services` | `Services` |
| qos | `gleipnet.config.qos.v1` | `spec/qos` | `QoS` |
| visibility | `gleipnet.config.visibility.v1` | `spec/visibility` | `Visibility` |

- A section imports `options`, `core` and well-known types only, never
  another section. A test reads the proto imports and the Go imports and
  fails on a cross-section import.
- `intent.proto` and `configset.proto` stay in `gleipnet.config.v1` and Go
  package `spec`. They are the only place that composes sections.
- **Vendor blocks** leave the shared schema. `nxos` and `native.nxapi` move
  to the Cisco plugin, as the proto package `gleipnet.vendor.cisco.v1`.
  `native.cli` and `native.yang` stay in `Native`, in the composer: every
  CLI or YANG platform uses them. Every vendor block under `Native` warns
  with CV2011, as ADR-0019 says for `native.<platform>`. This is a change:
  `native.nxapi` does not warn today. `native.cli` still warns;
  `native.yang` still does not. CV2011 now means any raw vendor block, not
  only raw CLI. This ADR records that change of meaning, and its catalog
  summary changes with it.
- **Extension points.** The composer has two: the top level of `Intent` and
  `Native`. In proto, each is a `map<string, google.protobuf.Value>` field
  with a new option, `extension_point: true`, so its keys sit inline beside
  the typed fields. The existing `embed` option does not do this: it only
  makes a message field a value instead of a pointer. The generator already
  maps `google.protobuf.Value` to `any`; the inline map is new in the
  generator and the loader. The generated Go field holds the decoded vendor
  values. The loader decodes each key through `spec/ext` into the Go type
  the vendor registered, with the same strict paths and lines as today.
  The vendor package gives typed access (`nxos.From(intent)`). `Intent`
  and `Native` get JSON methods that encode and decode the inline keys
  through `spec/ext`, so `Resolve` and `Hash`, which round-trip through
  JSON, keep the vendor types. A config's JSON form, and so its
  `resolved_sha256`, does not change. The YAML
  shape does not change: `nxos:` stays at the top of an intent, and
  `apiVersion` stays `gleipnet/v1`.
- No API carries the config protos in wire form: the validator API takes
  the document as YAML or JSON bytes. `buf breaking` still reports the enum
  and field changes. This ADR allows them once, before 1.0.0.

### 7. Sections register, so a replacement plugs in

`validate/section` keeps a registry keyed by name and version
(`routing/v1`). A registration carries the section's rules, the names it
provides and references, and its glossary source. Its merge and resolve
hooks register in `spec/ext` under the same key, because `spec.Resolve`
calls them and `spec` cannot import `validate`. The types stay in
`spec/<section>`, which registers nothing.

- `validate` imports the default implementations
  (`validate/sections/<section>`), and each registers itself with
  `section.Register`. Every build and every library importer has all
  sections, with no extra import.
- A replacement calls `section.Replace` with the same name and version,
  from a package of its own that a build imports, as in section 4. Go runs
  the `init` of packages that do not import each other in import-path
  order, so whether the replacement or the default runs first depends on
  their names. `Replace` therefore only records the request. The registry
  resolves on first use: two `Replace` calls for one key, or a `Replace` of
  a key no default registered, stop the program then, before any config is
  read.
- The contract is the proto package and version. A replacement keeps the
  messages and passes `sectiontest`. An incompatible schema is a new version
  (`routing/v2`), through its own ADR.
- **Rules.** A section's rules check only that section's fields. Checks that
  span sections stay in `validate`: VRF and object references, cross-device
  checks. They read what each section reports it provides and references,
  not the section's types.
- **Rule codes** stay one public namespace in the core's catalog. Core
  sections allocate there, as today. Each vendor gets code blocks in the
  core's index, once, when it is added: one block of 50 in layer 2
  (semantic) and one in layer 3 (platform). Vendor blocks start at CV2500
  and CV3500 and are handed out in the order vendors are added. Hardening
  rules (CV6xxx) stay core rules. A vendor allocates inside its blocks in
  its own repository, never reusing a code. The rule catalog page is
  generated in `cmd/gleip` with the full set, so it lists every in-tree
  vendor's codes.
- **Per section:** a glossary page (the generator's glossary mode writes
  one page per section; the docs pipeline of issue #85 decides where it is
  published), acceptance cases tagged with their section, its file in
  `test/acceptance/testdata/all-fields/`, and `buf breaking` run per proto
  package.
- **Moving a section** to its own repository first moves `spec/core` into a
  small leaf module that the core and the section both require. The
  section's proto build also needs `options.proto`; its Go code does not
  import the options. Then the section's type directory (`spec/<section>`)
  gets its own `go.mod`, and the core requires it. Its default rules in
  `validate/sections/<section>` stay in the core: they import
  `validate/rule`, which imports `spec`. With that, there is no module
  cycle. Sections stay packages of the core module until the owner moves
  one.

### 8. Each vendor and section proves its contract

- `platform/platformtest`: `Run(t, descriptor)` checks that:
  - every core feature is answered;
  - each model profile parses and, when `verified: true`, cites a source and
    a checked date (ADR-0007);
  - every mapping key names a real field, read from the field list that
    `spec` generates (no protobuf import, ADR-0013);
  - the interface pattern accepts the sample good names and rejects the bad
    ones;
  - the vendor emits only codes inside its blocks;
  - its pass and fail fixtures give the expected codes.
- `spec/sectiontest`: `Run(t, section)` checks that the generated field list
  equals the contract version's, that the section's golden fixtures load,
  resolve and hash to the same bytes, and that its rule fixtures give the
  expected codes. A replacement changes rules, so the rule fixtures are the
  main proof.
- **Core tests** register a test platform from `platform/fakeplatform`,
  which imports only `platform`, so tests inside `validate` can use it
  without an import cycle (`platformtest` imports `validate`). Tests that
  need a real vendor (Cisco and FRR acceptance, goldens built from real
  configs) live in that vendor's module or in `cmd/gleip`.

What a vendor owns travels with its module: model profiles
(`plugins/<vendor>/models/`), fixtures (`plugins/<vendor>/testdata/`), and
its acceptance cases (its per-platform `ACC-VER` cases, such as
`ACC-VER-005` for FRR, and its other cases, in
`plugins/<vendor>/acceptance/catalog.yaml`). While the vendor is in this
repository, `TestCatalogComplete` reads the core catalog and every in-tree
vendor catalog together. The vendor's black-box acceptance builds a binary
from the core and that vendor alone.

### 9. Task targets and CI

- `task build` builds the default set. `task build VENDORS=<list>` builds a
  subset. `task build:full` builds every in-tree vendor (`-tags gleip_full`).
- `task vendors:main` generates a custom `main` module from a vendor list.
- `task ci` runs test, vet, lint, vuln, apidiff and coverage in each module
  in turn (`./...` does not cross into nested modules). It builds the
  default set, the full set, and each in-tree vendor alone. Each module
  keeps the 95% coverage floor. The core's coverage also counts the tests
  that moved to `cmd/gleip` and the vendor modules: they run with
  `-coverpkg` set to the core's packages, and the profiles are merged.
- `.github/workflows/ci.yml` runs the same `task ci`, as today.

### 10. Releases and moving a vendor to its own repository

The amendment at the end changes the module path and vendor move bullets
below: the path is `github.com/gamethis/gleipnet`, not a vanity path.

- **Module path.** Migration step 1 picks a vanity import path, served by
  a `go-import` meta page the owner controls. Moving a vendor to another
  repository then changes only that page, not the module path. Builds and
  custom `main` modules keep their imports.
- **Release order.** Release Please keeps one version per module (Go tags
  need `tag-separator: /`, as `plugins/cisco/v1.2.0`). It does not bump
  `require` lines between modules, and merging one release PR creates all
  its tags at once. So a release that changes the core takes two release
  PRs: the first tags the core alone; then `task modules:bump` sets each
  vendor's, `plugins/defaults`' and `cmd/gleip`'s `require` to that tag,
  and the second release PR tags them. A nested module's `require` always
  names a published version, never a placeholder: consumers ignore its
  `replace` line and must fetch that version. After tagging, a CI job
  builds a generated `main` from the published tags, with no `replace`
  lines, and fails the release if it does not build.
  `.github/workflows/release-please.yml` moves to the per-module outputs and
  builds the binary from `cmd/gleip`, in migration step 2.
- **Moving a vendor**, when the owner decides (for example when it gets its
  own maintainers or release cadence): tag it, move the directory to the new
  repository with its history, and re-tag each released version there as
  `vX.Y.Z` with the module at the root. The module's files do not change,
  so `go.sum` hashes stay valid. This needs a `LICENSE` file in each vendor
  module from the start: Go adds the repository root's `LICENSE` to the zip
  of a subdirectory module that has none, and a re-tagged copy without it
  would hash differently. Then point the vanity page at it and drop its
  `replace` lines in `cmd/gleip` and `plugins/defaults`. A build pinned to
  an old version keeps working, because the new repository has that
  version; the Go module proxy also keeps every version it has served. The
  vendor's own CI runs `platformtest`, its acceptance cases and its build
  against the core version it requires.

## Migration

Cisco and FRR go first. Each step is its own change with its own issue.

1. **Module path.** The owner picks a fetchable path in place of the
   placeholder path (see the amendment). Every module, import and doc
   changes once.
2. **Platform registry.** Add `platform`, `validate/rule`, `platformtest`,
   `gleip.Main` and the `cmd/gleip` module. Move the Cisco and FRR rows of
   `validate/platform.go`, the interface patterns, transports, built-in
   VRFs, reserved VLANs and `validate/models/` into `plugins/cisco` and
   `plugins/frr`. Add the known-platform index and CV3007. `validate` keeps
   no per-platform data.
3. **Section split.** Split the proto files into the section packages
   above. Add `spec/ext`, the extension points, `validate/section` and
   `sectiontest`. Move `nxos` and `native.nxapi` to the Cisco plugin.
4. **Later platforms.** EOS, Junos, SONiC, SR Linux and AOS-CX
   (ADR-0047 to ADR-0051) start as vendor modules.
5. **Driver and poller contracts.** Each in its phase, through its own ADR.
   The ADR-0036 mapping files drive generated driver code then.

### Public API and release 1.0.0

Steps 1, 2 and 3 break the public API:

- The module path changes.
- Generated types move from `spec` to `spec/<section>`.
- The fields `spec.Intent.NXOS` and `spec.Native.NXAPI` leave `spec` for the
  Cisco plugin.
- The exported platform constants (`validate.PlatformIOSXE` and the others)
  move to the vendors.
- A program that imports `validate` and no vendor now gets CV3007 for every
  device.
- The generated JSON Schema no longer lists the platform values.

`task apidiff` and `task proto:breaking` pass today, because no tag exists.
Once 1.0.0 is tagged, both compare against it and fail on these changes.
Semantic versioning then makes the migration 2.0.0, with a `/v2` module
path.

Type aliases in `spec` (`type Routing = routing.Routing`) would keep old code
compiling after the type move. But every alias becomes public API for all
of 1.x, and aliases do not help the module path change at all.

So steps 1, 2 and 3 must land before 1.0.0 is tagged. Release PR #8 waits
until they are merged, or the owner releases 0.x versions until then. If
the owner tags 1.0.0 first, this migration becomes 2.0.0.

## Consequences

- Adding a platform no longer edits the core's tables or checks. It adds a
  module that passes `platformtest`. The core still gets a row in the
  known-platform index and a code block for the vendor.
- A deployment can run a binary with only the vendors it manages.
- A config for a vendor that the build leaves out fails with CV3007, never
  passes. A feature a platform does not answer fails with CV3002.
- The validator gRPC and HTTP APIs do not change. They take the document as
  YAML or JSON bytes, and the report already carries the platform as a
  string.
- Version skew between the core and a vendor is now possible. The pinned
  `go.sum` in each `main` module, `platformtest` in the vendor's CI, and the
  generated `platformtest` run in each custom `main` contain it.
- The `public-library` depguard rule grows to cover `platform`,
  `validate/...` and `spec/...`. `gleip` stays outside it: `gleip.Main`
  imports `internal/cli` and gRPC. A new `vendor-boundary` rule covers
  `plugins/**`. `task apidiff` covers every public package, `gleip`
  included.
- ADR-0019's rule "a new platform adds a `platform` value, rules in the
  capability table, model profiles" now reads "a new platform adds a vendor
  module". Its other rules stand.
- On acceptance, mark the amended ADRs with an amendment line pointing
  here, ADR-0036 as superseded in part, and update `docs/CONTRIBUTING.md`'s
  hard rules and recipes.

## Rejected

- **Go's `plugin` package (`.so` loaded at run time).** It needs cgo, so the
  binary is no longer static (ADR-0002, `task build:check-static`). It
  does not run on Windows. The host and each plugin must be built with the
  same Go release and the same version of every shared dependency, or loading
  fails at run time. Loading at run time is its only gain over build-time
  selection.
- **Out-of-process plugins (a subprocess over gRPC, as HashiCorp's
  go-plugin).** Its real strengths: install a vendor without a rebuild, and
  write a vendor in another language. It lost because a regional executor
  would supervise extra processes (static stability), and secrets would
  cross a process boundary (safety). It needs a new dependency. Version
  skew would move from build time to run time.
- **WebAssembly plugins.** They load at run time, are sandboxed and keep the
  binary static. They need a new runtime dependency and give no access to
  the Go types and test helpers that keep a vendor correct.
- **Build tags only, one module.** A vendor would share the core's `go.mod`
  and version. Its own dependency list and the core version it needs would
  first exist at the move, untested until then.
- **Separate modules only, no tags.** Each subset of in-tree vendors would
  need its own `main` module. Tags cover the in-tree case. Generated
  `main` modules cover the rest.
- **A committed `go.work`.** It breaks every `go tool -modfile` and
  `go -C tools` command (see Context). Relative `replace` lines give the same
  in-repository builds without it.
- **A module per section now.** Twelve sections and the core would mean
  thirteen modules to version, with no outside owner for any of them yet.
  The import rule keeps a later split mechanical.
- **Keep one `spec` package and split only the files.** A section could not
  be moved or replaced alone.
- **Default sections register from their type packages.** `spec.Intent`
  imports every `spec/<section>` for its field types, so a replacement would
  always collide with the default. Types and behaviour live apart.
- **A `oneof` or typed field per vendor block in `Intent`.** Every vendor
  would edit the core schema. **Proto extensions** on `Intent` are not
  allowed in proto3 outside options, and the generator does not read them.
- **Rule codes chosen freely by each vendor.** Rule codes are public API
  (CONTRIBUTING). Two vendors could take the same code. A block per vendor
  keeps one namespace without a core release per new rule.
- **Keep the closed platform enum and add vendors through the core.** A
  vendor in another repository could never add its own platform value.
- **Keep the module path and move vendors to new paths.** Each move would
  change every importer's imports, against "without breaking builds".

## Amendment (2026-12-20, migration step 1, issue #92)

The owner chose the module path `github.com/gamethis/gleipnet`, not a
vanity path. Step 1 replaced the placeholder path with it everywhere. The
JSON Schema `$id` became a URL on the docs site,
`https://gamethis.github.io/gleipnet/schema/<version>/configset.json`. The
`$id` only names the schema: nothing publishes the file at that URL yet.

This changes section 10 and accepts, for vendor moves, the cost of the
rejected option "Keep the module path and move vendors to new paths". With
no `go-import` page to repoint, a vendor moved to its own repository gets a
new module path, `github.com/gamethis/<repo>`, and its importers, custom
`main` modules and `plugins/defaults` change their imports once, at the
move. The Context goal "move to its own repository later without breaking
builds" now holds only for builds pinned to versions tagged before the
move: those stay under the old path in the core repository. The re-tag
step, the vanity page and the reason given for a `LICENSE` file in each
vendor module (an identical re-tagged zip) fall away; the moved module
starts its own version line under its new path.
