---
title: Build plan
nav_order: 80
---

# Build plan

This is the original build plan, from when the project was named `ciscoctl`.
It is kept for history and because it defines what each build phase covers.
The owner approved it before work started. Later decisions are recorded
as [ADRs](adr/README.md). Where an ADR and this plan differ, the ADR wins.

Only phase 1, the validator, is built. Phase 0 set up the repo. The
publisher, executor and poller are planned, not available
([status](index.md#status)).

The names in this page are the current ones: Gleipnet, the CLI `gleip`, the
module `github.com/gamethis/gleipnet`, environment variables `GLEIP_*` and
`apiVersion: gleipnet/v1` ([ADR-0017](adr/0017-product-name-gleipnet.md)).

A note at the start of a section names each ADR that changed it:

- "Changed by" means an accepted ADR replaced or extended the plan. The text
  below the note is corrected where the ADR plainly replaces it.
- "Proposed in" means an ADR is still Proposed. The plan text stands until the
  owner accepts it.

## Context

> - Changed by [ADR-0017](adr/0017-product-name-gleipnet.md): the product is
>   Gleipnet, not `ciscoctl`.
> - Changed by [ADR-0046](adr/0046-frr-platform.md): FRR is a fifth platform,
>   for routing configuration only. The validator supports it today.
> - Proposed in [ADR-0019](adr/0019-multi-vendor-platform-roadmap.md) and
>   ADRs 0047 to 0051: Arista EOS, Juniper Junos, SONiC, Nokia SR Linux and
>   HPE Aruba AOS-CX, in that order.
> - Proposed in [ADR-0015](adr/0015-tester-part.md): a tester as a fifth part.
> - Decided in [ADR-0056](adr/0056-vendor-plugins-and-standalone-schema-sections.md):
>   vendors are build-time plugins in their own Go modules, and each schema
>   section is its own package.
> - Changed by [ADR-0008](adr/0008-tests-run-in-wsl.md): Go runs in WSL
>   Debian, not on Windows.

Gleipnet is a Go system that configures network devices over their APIs, with
SSH CLI as a fallback. The plan started with Cisco IOS XE, NX-OS, IOS XR and
classic IOS. Its scope is the **config layer only**
([ADR-0001](adr/0001-config-layer-only.md)). Authorization, change tickets,
approvals, change windows and rollout orchestration live in a separate
upstream app. That app restricts what can call Gleipnet. Gleipnet does not
implement them.

Four parts, one repo, one binary. The core Go module is
`github.com/gamethis/gleipnet`; `cmd/gleip` and each vendor are modules of
their own
([ADR-0002](adr/0002-four-parts-one-binary.md),
[ADR-0056](adr/0056-vendor-plugins-and-standalone-schema-sections.md)).

1. **Validator.** A public Go library, a standalone CLI and a standalone
   server. It checks a multi-device config file: schema, semantics, platform
   fit and cross-device consistency. Other applications import it directly.
2. **Publisher.** A server. It takes a config by API, validates it with the
   validator library, resolves groups, renders native previews, and publishes
   a **bundle** to storage or pushes it to an executor.
3. **Executor.** Many copies, each bound to one region. It takes bundles from
   storage or a direct API push, validates them again, and **applies only to
   devices in its region, only when that device's config changed**.
4. **Poller.** Many copies, each bound to one region, read-only. It captures
   each device's current config, generates the device YAML for it, and
   reports as errors any config the YAML cannot express.

The tester (ADR-0015, proposed) would be a fifth part. It would run in one
region, read-only, and check that devices behave as their intent says.

Kept from the original brief:

- the Driver interface and transport fallback;
- backup, diff, apply, post-check and automatic rollback per device;
- idempotency tests;
- secrets as references, with redaction;
- JSON logs, results files and exit codes;
- TLS verify by default;
- a static binary;
- a phased build with a tested and not-tested report per phase.

Dropped, because they are the upstream app's job: a ticket ID regex, an
apply approval or dry-run gate, bundle signing, and canary or wave
orchestration.

Environment facts when the plan was written:

- Go was not installed. Docker and WSL were present.
- No lab devices or GCS bucket were reachable. Tests use in-process fakes
  (httptest RESTCONF, NX-API and GCS, a scrapligo fake transport). Runs on
  real devices and real buckets stay "could not test".

## Part 1: Validator (public library)

> - Changed by [ADR-0013](adr/0013-proto-is-the-schema-source.md): the config
>   model is defined in protobuf under `proto/`, and a local plugin generates
>   the Go types in `spec`. The JSON Schema is generated from those types, not
>   embedded. [ADR-0003](adr/0003-validator-is-a-public-library.md) had already dropped the `santhosh-tekuri/jsonschema`
>   dependency.
> - Changed by [ADR-0007](adr/0007-model-profiles-unverified-warn.md): an
>   unverified model profile turns its CV5xxx findings into warnings.
> - Changed by [ADR-0053](adr/0053-software-version-detected-not-declared.md):
>   `target.software_version` is optional. The executor detects the version.
> - Changed by [ADR-0036](adr/0036-yang-paths-and-version-tags-in-proto.md):
>   platform lists and minimum versions move onto proto field options. Not
>   built yet.
> - Changed by [ADR-0039](adr/0039-hardening-baseline-rules.md): a sixth rule
>   range, CV6xxx hardening warnings. Not built yet.
> - Changed by [ADR-0054](adr/0054-config-storage-and-metrics-for-every-server.md):
>   `validate -f` and the model catalog can read storage URLs.
>   `POST /v1/validate` returns 200 with `valid: false` for an invalid config,
>   and errors use `application/problem+json`. None of this is built yet. The
>   server returns 422 for an invalid config today.
> - Decided in [ADR-0056](adr/0056-vendor-plugins-and-standalone-schema-sections.md):
>   the platform table, model profiles and the ADR-0036 per-platform options
>   move into vendor plugins. `platform` and `spec/<section>` become public
>   packages.

Public packages. Everything else stays in `internal/`. The API as built:

```text
github.com/gamethis/gleipnet/
  spec/      Types generated from proto/: ConfigSet, Group, Device, Target,
             Intent and every resource.
             Load(io.Reader) (*ConfigSet, error)     YAML or JSON, strict
             SchemaVersion; JSONSchema()             generated from the types
             Resolve(*ConfigSet) ([]ResolvedDevice, []*UndefinedGroupError)
                                                     group merge, device override
             Hash(ResolvedDevice) string             canonical-JSON sha256
  validate/  Validate(ctx, *spec.ConfigSet, ...Option) *Report
             ValidateBytes(ctx, []byte, ...Option) *Report
             Rules()                                 rule catalog
             Options: WithRegion(r), WithStrict(), WithRules(extra ...Rule),
                      WithModelCatalog(fs.FS)
             Report{Valid, Errors, Warnings, Devices, Issues, ...}
             Issue{Code "CV1203", Severity, Device,
                   Path "devices[2].intent.vlans[0].id", Line, Column, Message}
```

The plan put `Resolve` and `Hash` in `validate`, and the report types in a
`validate/report` package. They landed in `spec` and `validate`, as shown.
The plan's `Registry()` and `WithPlatforms(...)` were not built.

**Check layers.** Each layer is a set of rules with stable codes, listed in
the generated [rule catalog](reference/rules.md).

1. Schema (CV1xxx): structure, types, required fields, unknown keys rejected.
2. Semantic (CV2xxx): CIDR and IP validity, VLAN 1 to 4094 (1002 to 1005
   reserved on IOS), duplicate names and IDs, trunk VLANs only on
   switchports, IP only on routed ports and SVIs, secrets must be references,
   BGP ASN range, `use:` groups exist.
3. Platform capability (CV3xxx): a feature table per platform. For example,
   `nxapi` only on NX-OS, no `vlans` on IOS XR routers, and interface-name
   patterns per platform (`TenGigE0/0/0/0` on XR, `Ethernet1/1` on NX-OS).
4. Cross-device (CV4xxx): duplicate hostnames, management addresses and
   router IDs; point-to-point links (/30, /31) consistent on both ends; iBGP
   neighbor pairs reciprocal with matching ASN; tunnel endpoints and IPsec
   peers reciprocal; vPC, HSRP and VRRP peers consistent.
5. Model and firmware limits (CV5xxx): each device names `target.model`, and
   may name `target.license` and `target.software_version`. The validator
   looks up a **model profile** (Appendix D). It flags config the hardware,
   license or firmware cannot handle: unsupported features, scale limits,
   ports that do not exist on that model, PoE budget, and features that need
   newer firmware. An unknown model gives a warning (CV5107) and only
   platform checks.

Not every check above is built. Layer 4 does not check IPsec peers, or vPC,
HSRP and VRRP peers, yet. The rule catalog lists what is built.

**Software version.** The plan made `target.software_version` required: the
version the caller says is running. ADR-0053 made it optional. When it is
set, the validator checks it as before, and the executor refuses the device
if the real version differs. When it is unset, the validator checks each
version-gated feature against the profile's supported release trains, and
the executor precheck decides on the detected version.

**Full resource catalog.** Appendix B lists every resource area. Appendix C
shows one device with every option. The validator covers the whole catalog
from phase 1. Executor drivers gain resources phase by phase. A resource the
chosen driver does not implement yet makes that device fail with
`not_implemented` before any device contact.

**SD-WAN.** Catalyst SD-WAN devices in controller mode are configured only
through SD-WAN Manager. The validator rejects `target.mode: controller`
(CV3001, [ADR-0011](adr/0011-controller-platforms-out-of-scope.md)).
Autonomous-mode WAN overlays are first-class resources: GRE, IPsec (VTI and
crypto map), IKEv2, DMVPN, FlexVPN, NHRP, IP SLA with tracking, and PBR.

**Firmware.** The optional `firmware:` intent block asks for an upgrade:
target version, image, install mode and reload policy. The validator checks
the target version against the model profile. Executor support for upgrades
comes in its own phase, because an upgrade reloads the device.

**Extensible.** Importers add their own rules with `WithRules`. The `Rule`
interface is `Code() string` and `Check(ctx, *Context) []Issue`.

**Dependency rule.** `spec` and `validate` import only the standard library,
`gopkg.in/yaml.v3` and each other. They never import protobuf or gRPC
([ADR-0003](adr/0003-validator-is-a-public-library.md), ADR-0013). golangci
`depguard` and `validate/deps_test.go` enforce this. Importers never pull
device transports, gRPC or cloud SDKs.

**API stability.** Every exported symbol has godoc. `Example*` tests double
as docs. `apidiff` in `task ci` flags breaking changes once `v0.1.0` is
tagged.

**Standalone use:**

- CLI: `gleip validate -f mock-estate.yaml [--output table|json|yaml|sarif]
  [--region us-central1] [--strict]`. Exit 0 when valid, 1 on errors (or
  warnings with `--strict`), 3 on a usage or parse error
  ([exit codes](concepts/exit-codes.md)).
- Server: `gleip validator serve` serves `POST /v1/validate` (YAML or JSON
  body, returns a Report), `GET /v1/schema`, `GET /v1/rules`,
  `GET /v1/models`, `/healthz`, `/readyz`, `/version` and `/metrics`. A gRPC
  `ValidatorService` serves the same calls (ADR-0013).

The publisher and executor call the same library in process, with no network
hop. Bundles record `validator_version` and `schema_version`. An executor
rejects a bundle whose schema version it does not know.

## Part 2: Publisher

> - Changed by [ADR-0054](adr/0054-config-storage-and-metrics-for-every-server.md):
>   every source and sink is a storage URL: `file://`, `gs://`, `s3://` or
>   `azblob://`.
> - Changed by [ADR-0013](adr/0013-proto-is-the-schema-source.md): the publisher also gets a gRPC service in its phase.

- `gleip publisher serve`. API:
  - `POST /v1/bundles`, with a ConfigSet as the body. It validates and
    rejects with the Report on errors, then resolves, renders previews,
    writes the bundle, updates the per-device index and pushes to the sinks.
  - `GET /v1/bundles/{id}`.
  - `POST /v1/validate`, a proxy to the library.
  - `GET /v1/schema`.
- Sinks: storage (any ADR-0054 backend), and HTTP push to executors through a
  region-to-executor URL map in its settings.
- It renders previews only (RESTCONF JSON, NX-API DME, CLI text), for review
  and audit. Executors work from the resolved intent, not the previews.

## Part 3: Executor

> - Changed by [ADR-0054](adr/0054-config-storage-and-metrics-for-every-server.md): sources are storage URLs on any backend. Per-device
>   locks use each backend's conditional write.
> - Changed by [ADR-0034](adr/0034-apply-actions.md): save, NETCONF
>   confirmed-commit, NX-OS checkpoint and maintenance drain are explicit apply
>   steps, each with a policy in the bundle's `apply_options`.
> - Changed by [ADR-0016](adr/0016-acceptance-tests.md): changes on one device
>   apply in dependency order, management access last.
> - Changed by [ADR-0053](adr/0053-software-version-detected-not-declared.md): precheck reads the running version, and refuses an
>   unsupported release.

- `gleip executor serve --region us-central1`. The region is required at
  startup, by flag, environment variable or settings file.
- Sources: a storage poller (local folder or bucket), and HTTP push
  (`POST /v1/bundles` returns 202 and a job ID). Also `POST /v1/plan`,
  `GET /v1/jobs/{id}`, `GET /v1/devices/{name}`, `/healthz`, `/readyz` and
  `/metrics`.
- On each bundle:
  1. Validate again with the library, `WithRegion(own)`.
  2. Keep only devices whose `target.region` is its own. Others are reported
     `out_of_region` and never contacted
     ([ADR-0004](adr/0004-region-bound-apply-on-change.md)).
  3. Apply a device when its `resolved_sha256` differs from the last applied
     and the live plan is not empty.
- Drift with an unchanged bundle is reported. It is applied again only if
  `reconcile_drift: true` (default false).
- Several executors may share a region. A per-device lock stops a double
  apply. It is a conditional write on the storage backend (a GCS
  generation match in the plan).
- One-shot mode for AWX or Semaphore jobs: `gleip apply --bundle f --region r`
  and `gleip plan ...`.

### Pre-apply drift guard ("no drift from last known config")

> - Changed by the amendment to
>   [ADR-0005](adr/0005-drift-guard-blocks-by-default.md): the fast drift check
>   runs before the backup. When the bundle hash is unchanged and the fast check
>   proves live config equals the baseline, the run ends `no_change` with no
>   backup.
> - Changed by [ADR-0054](adr/0054-config-storage-and-metrics-for-every-server.md): baselines live in any storage backend, not only
>   local folders or GCS. Its amendment 1 makes
>   `POST /v1/devices/{name}/baseline/accept` take `If-Match`: a stale ETag
>   gets 412, and a missing one gets 428.

- **Baseline is the last known config.** After every successful apply (the
  post-check passed), the executor stores the device's full running config,
  normalized, as its baseline:
  `baselines/<region>/<device>/current.json` holds `sha256`, `bundle_id`,
  `applied_at`, `transport` and `config_ref`, plus the normalized config. A
  redacted copy is for people; the full copy is encrypted at rest or kept
  local. Older baselines are kept as history.
- **Normalization** strips volatile text, so only real config changes count:
  timestamps and "Last configuration change" headers, `ntp clock-period`,
  uptime and counters, certificate chain formatting, and the order of
  unordered lists. Rules are per platform (and per model profile), each with
  a test.
- **Check before every apply:**
  1. A fast check where the platform offers one: IOS XR last commit ID, NX-OS
     config checksum, IOS XE config-change counter or archive log.
  2. The authoritative check: read the full running config, normalize it,
     hash it, and compare with the baseline hash.
  3. On a match, continue to plan and apply. On a mismatch the device has
     **drifted**. It is not touched, its status is `blocked_drift`, and a
     redacted diff (baseline against live) goes to the results and the job
     response.
- **Policy** (executor setting, which a bundle may override per device):
  `on_drift: block` (default), `warn` (log and continue) or `overwrite` (apply
  anyway; intent wins). The upstream app decides who may set `overwrite`.
  Gleipnet only obeys the field.
- **Optimistic concurrency from the publisher.** Each bundle device may carry
  `expected_base_sha256`, taken from the latest baseline or poller capture
  when the config was written. The executor refuses the device if the live
  config hash differs, like an HTTP `If-Match`. This also catches config
  written against stale state.
- **No baseline yet** (first touch of a device):
  `on_missing_baseline: block` (default) needs a poller capture first, which
  becomes the baseline. `adopt` takes the current live config as the baseline
  and continues.
- **Accepting drift.** `POST /v1/devices/{name}/baseline/accept` on the
  executor, or the poller's latest capture, adopts the live config as the new
  baseline. The drift report is kept for audit.
- **Race window.** Someone could still change the device between the check
  and the apply.
  - NETCONF locks running or candidate for check and apply, so there is no
    window.
  - On IOS XR, the commit fails if the commit ID moved.
  - NX-OS NX-API, RESTCONF and SSH CLI have no lock. The post-check reads
    the config again and compares it with the baseline plus our change. A
    mismatch triggers rollback and `blocked_drift`. The README states this.
- **Poller link.** The poller compares each capture with the baseline and
  publishes drift reports all the time, so drift is usually known before an
  apply.

## Part 4: Poller (capture device to YAML)

> - Changed by [ADR-0053](adr/0053-software-version-detected-not-declared.md): the poller records the detected version in
>   `facts.software_version` on every capture.
> - Changed by [ADR-0021](adr/0021-list-ownership-modes.md): the poller writes
>   lists as `merge` and never writes `absent` tombstones.
> - Changed by [ADR-0022](adr/0022-offline-render-and-parse.md): `gleip parse`
>   reads a saved config with no device, using the same tables as the poller.
> - Changed by [ADR-0054](adr/0054-config-storage-and-metrics-for-every-server.md): captures and reports go to any storage backend.

The poller is read-only
([ADR-0006](adr/0006-poller-is-read-only.md)). It captures each device's
config, generates the device YAML for it, and reports every piece of config
the YAML cannot express.

- `gleip poller serve --region us-central1`. It is region-bound like the
  executor, because only in-region runners reach the devices. One-shot:
  `gleip capture --device ... --mgmt-address ... --platform ... --region ...`.
- **Device list:** the devices in its region from the published per-device
  index (`devices/<region>/...`), plus an optional seed inventory file or
  `POST /v1/devices` for devices not yet managed (brownfield onboarding).
- **Schedule:** `poll_interval` (default 1 h), jitter, a per-site rate limit
  and a worker pool. On demand: `POST /v1/capture {device}`.
- **Never writes to a device.** It uses read-only transport calls only,
  through a read-only driver wrapper. Tests assert that no write method is
  ever called.
- **Output per poll:** `captures/<region>/<device>/<ts>.yaml`,
  `captures/<region>/<device>/latest.yaml` and
  `captures/<region>/<device>/<ts>.report.json`. API:
  `GET /v1/devices/{name}/capture`, `GET /v1/devices/{name}/report`,
  `/healthz` and `/metrics`.
- **What it generates:** `target` (model, license and serial read from the
  device), `facts` (including the detected software version), and `intent`.
  Every config element the mapping layer understands goes into typed fields
  (Appendix B). The generated YAML goes through the validator library before
  it is written. Validator findings go into the same report.
- **Config the YAML cannot express is an error.** Report codes CP1xxx, each
  with the device, the CLI line or YANG path or DN, and the reason:
  - CP1001 unmapped: an element with no YAML field (for example an EEM
    applet, or a feature not in the catalog).
  - CP1002 partially mapped: a resource captured, but some attributes have no
    field.
  - CP1003 unparseable: a CLI line the parser cannot read (classic IOS).
  - CP1004 unknown model, YANG module or DME class.
  - CP1005 secret in config: a password, key or community. It is never
    written to the YAML. The field is set to `capture://unresolved/<field-id>`,
    and the error asks for a secret reference.
  - CP1006 ambiguous: an element maps to more than one YAML field.
  - CP1007 model or firmware mismatch: the device reports a model, license
    or version different from the target, or no profile exists.
- **Unmapped config is kept but flagged.** By default the raw element is also
  copied into `native` (YANG subtree, DME object or CLI lines). The YAML then
  still reproduces the device exactly, and the CP1001 or CP1002 error stays
  in the report. `poller.include_native: false` leaves it out. Either way,
  the error count per device is the coverage gap to close with new typed
  resources.
- **Round-trip guarantee** (core test, every platform): capture, validate,
  then an executor plan against the same device gives an **empty diff**.
  Edit one field, apply, capture again: only that field changed.
- **Drift report:** for a managed device, the poller compares the capture
  with that device's current published `resolved` intent and reports drift.
  This feeds the executor's `reconcile_drift`.
- **Update scope for applies:** `intent.scope: merge` (default) changes only
  what the YAML lists. `intent.scope: full` makes the device equal the YAML
  exactly (NETCONF `replace`, RESTCONF `PUT` on the native root, NX-OS
  checkpoint rollback, IOS `configure replace`). Full scope needs a capture
  as its base. The validator warns when `scope: full` lacks management access
  config (SSH, AAA, management IP), because the executor would lock itself
  out (CV2010).

## CLI and server modes (every part has both)

> - Changed by [ADR-0054](adr/0054-config-storage-and-metrics-for-every-server.md): every setting has five sources, adds an env file and
>   a `/v1/config` API, and every part has the same metrics and five log
>   levels. Not built yet: the validator reads only flags, `GLEIP_*`
>   variables and the `--config` file today.
> - Changed by [ADR-0013](adr/0013-proto-is-the-schema-source.md): every part gets a gRPC service in its phase, and the
>   parity test covers gRPC too.
> - Changed by [ADR-0022](adr/0022-offline-render-and-parse.md): `gleip render` and `gleip parse` work offline, with
>   no device.

One binary. Each part runs as a one-shot CLI command (scripts, AWX or
Semaphore jobs, laptops) or as a long-running server. Both modes call the
same internal service function, so behaviour is identical.

| Part | CLI mode (one-shot, exits) | Server mode | Server endpoints |
| --- | --- | --- | --- |
| Validator | `gleip validate -f cfg.yaml [--region r] [--strict] [--model-catalog dir]` | `gleip validator serve` | `POST /v1/validate`, `GET /v1/schema`, `GET /v1/rules`, `GET /v1/models` |
| Publisher | `gleip publish -f cfg.yaml --sink <storage URL or https://executor> [--label k=v]` | `gleip publisher serve` | `POST /v1/bundles`, `GET /v1/bundles/{id}`, `POST /v1/validate` |
| Executor | `gleip plan --bundle f` or `--source src`, `--region r`; `gleip apply ...`; `gleip drift check --device d --region r`; `gleip baseline accept --device d --region r` | `gleip executor serve --region r` | `POST /v1/bundles`, `POST /v1/plan`, `GET /v1/jobs/{id}`, `GET /v1/devices/{name}`, `POST /v1/devices/{name}/drift-check`, `POST /v1/devices/{name}/baseline/accept` |
| Poller | `gleip capture --device d --mgmt-address a --platform p --region r [-o out.yaml]`; `gleip poll --once --region r` | `gleip poller serve --region r` | `POST /v1/capture`, `POST /v1/devices`, `GET /v1/devices/{name}/capture`, `GET /v1/devices/{name}/report` |
| Utility | `gleip version`, `gleip schema`, `gleip rules`, `gleip config check` | none | none |

Built today: `validate`, `validator serve`, `schema`, `rules` and `version`.
`config check` is not built.

Shared behaviour:

- **Settings precedence.** The plan had flags, then `GLEIP_*` variables,
  then a `--config` file, then defaults. ADR-0054 makes it five forms, from
  highest to lowest: `PUT /v1/config` (reloadable keys only), flag, `GLEIP_*`
  variable, an `--env-file`, then the `--config` file and defaults. The same
  keys work in both modes.
- **CLI output.** `--output table|json|yaml|sarif`; the validator defaults to
  `table`. JSON logs go to stderr. `--results-file` writes the run's results
  JSON. A CLI run writes its metrics to `--metrics-file` (ADR-0054).
- **Exit codes** ([ADR-0002](adr/0002-four-parts-one-binary.md)): 0 success
  or no change, 1 partial failure (some devices failed, or an invalid config
  for `validate`), 2 total failure, 3 usage error or input that does not
  parse, 4 precondition failed (drift blocked, missing baseline, unreachable
  source, unsupported version), 5 internal error.
- **Server.** `--listen :8443`. TLS is on by default (`--tls-cert`,
  `--tls-key`, optional `--client-ca` for mTLS). `/healthz`, `/readyz`,
  `/metrics` and `/version`. Graceful shutdown on SIGTERM: running device jobs
  finish up to `--shutdown-timeout`, and no device is left mid-apply without
  rollback. Every log line carries a request ID. Anything that touches
  devices runs as an async job (202 and a job ID).
- **Region and status codes** (ADR-0054, amendment 1): every part has a
  restart-only `region` key, required for the executor and poller and
  optional for the validator and publisher. Every API uses only standard
  HTTP status codes and canonical gRPC codes, one per case.
- **Logs** (ADR-0054): `trace`, `debug`, `info`, `warn` and `error`, set by
  `log_level` and per component by `log_levels`. Redaction runs at every
  level.
- **Parity test.** For each part, the CLI command, the HTTP endpoint and the
  gRPC call run on the same input and must give byte-identical result JSON.

## Decisions (recommended defaults)

- One binary with CLI and server subcommands. The Taskfile builds it once per
  target OS and architecture. Separate binaries stay possible later, with
  thin `cmd/` mains and no code change.
- **Pass-through metadata.** `metadata.labels` is free-form, not validated,
  and echoed into results and logs for upstream correlation.
- **API transport security only.** TLS (verify by default) and optional
  mTLS. No authorization logic. ADR-0054 adds authentication for the
  settings update API only, by mTLS, OIDC or a static token. Who may call it
  is still decided upstream. None of it is built yet.

## Bundle format (publisher output)

> - Changed by [ADR-0021](adr/0021-list-ownership-modes.md): lists can be `managed: merge`, `replace` or `full`,
>   items can carry `absent: true`, and sections can carry `own: leaves|all`.
>   `replace`, `absent` and `own` are not built yet.
> - Changed by [ADR-0034](adr/0034-apply-actions.md): a bundle carries `apply_options` for the apply steps.
> - Changed by [ADR-0054](adr/0054-config-storage-and-metrics-for-every-server.md): the same layout is used on every storage backend.

A bundle has `apiVersion: gleipnet/v1` and `kind: Bundle`. It is the
ConfigSet (Appendix A) plus what the publisher adds:

| Field | Holds |
| --- | --- |
| `metadata.id` | the bundle's UUID |
| `metadata.created` | creation time |
| `metadata.validator_version`, `metadata.schema_version` | the versions that checked it, for example `v0.1.0` and `v1` |
| `metadata.labels` | pass-through labels from the ConfigSet |
| `devices[].target` | the device target, as written |
| `devices[].resolved` | the intent after group merge |
| `devices[].resolved_sha256` | the hash of `resolved` |
| `devices[].render` | previews, such as RESTCONF JSON and CLI text |
| `devices[].report` | warnings only; a config with errors never publishes |

- **Native blocks.** `yang` and `nxapi` are diffed by reading the same path
  or DN back, so they are idempotent. `cli` is diffed against the matching
  `show running-config` section. The validator warns that it is best-effort
  (CV2011).
- **Lists** say how they are owned, so removals are explicit. The plan had
  only `managed: full|merge`. ADR-0021 adds `replace`, per-item `absent`, and
  `own` for sections. They are not built yet.
- **Secrets** only as references (`env://`, `file://`, `vault://`, `gsm://`).
  Never inline, never in previews.

Storage layout, the same on every backend:

- `bundles/<bundle-id>.json`;
- the index `devices/<region>/<device>/current`, which holds the bundle ID;
- results `results/<region>/<device>/<bundle-id>.json`;
- backups `backups/<region>/<device>/<ts>.cfg` (local to the executor by
  default, optional upload).

## Package layout

> - Changed by [ADR-0013](adr/0013-proto-is-the-schema-source.md): `proto/` holds the model, `tools/protoc-gen-gleipnet`
>   generates `spec`, and gRPC stubs live in `internal/gen/`.
> - Changed by [ADR-0054](adr/0054-config-storage-and-metrics-for-every-server.md): `internal/storage/` carries every backend.
> - Changed by [ADR-0009](adr/0009-tools-pinned-in-separate-module.md): tools
>   are pinned in `tools/go.mod`.
> - Changed by [ADR-0016](adr/0016-acceptance-tests.md) and [ADR-0055](adr/0055-container-network-acceptance-level.md):
>   `test/acceptance/` and `test/container/` hold the acceptance levels.
> - Proposed in [ADR-0015](adr/0015-tester-part.md): the Driver interface splits into `Reader` and
>   `Driver`.
> - Decided in [ADR-0056](adr/0056-vendor-plugins-and-standalone-schema-sections.md):
>   `cmd/gleip` and each vendor under `plugins/` get their own `go.mod`, and
>   each schema section gets its own package under `spec/`.

The planned layout, with current names. Packages for later phases do not
exist yet. The layout of what is built is in `CLAUDE.md` at the repo root.

```text
gleipnet/
  proto/                      config model and gRPC APIs (ADR-0013)
  spec/  validate/            PUBLIC: validator library (stdlib + yaml.v3 only)
  cmd/gleip/main.go           short main, calls gleip.Main (ADR-0056)
  internal/cli/               flag-based subcommands (no cobra)
  internal/config/            settings: flags, GLEIP_* env, env file, YAML file, API
  internal/secrets/           Provider{Get}: env, file; vault and gsm stubs
  internal/redact/            slog handler and diff redactor
  internal/validatorsvc/      validator HTTP and gRPC servers
  internal/gen/               generated gRPC stubs
  internal/output/            table, json, yaml and sarif writers
  internal/bundle/            bundle build, canonical JSON
  internal/render/            resolved intent to RESTCONF JSON, NX-API DME, CLI text
  internal/publisher/         HTTP handlers, sinks
  internal/model/             transport-neutral device state and diff (shared plan logic)
  internal/source/            storage poller, HTTP push
  internal/storage/           file, gs, s3 and azblob backends (ADR-0054)
  internal/gcs/               minimal GCS JSON API client, behind internal/storage
  internal/driver/            Driver{Connect, Capabilities, GetConfig, Plan, Apply, Rollback, Close}
  internal/driver/{restconf,netconf,nxapi,gnmi,sshcli,vtysh}/  and drivertest/ (conformance)
  internal/selector/          per-platform transport preference, probe and fallback
  internal/workflow/          lock, precheck, drift guard, backup, plan, apply, post-check, rollback
  internal/baseline/          baseline store, normalization per platform, fast checks
  internal/executor/          region filter, per-device lock, worker pool, rate limit, state
  internal/poller/            schedule, read-only wrapper, typed lift, native remainder, CP report
  internal/report/            results JSON, summary table, exit codes
  testdata/  test/acceptance/  test/container/  test/importer/  tools/
  Taskfile.yml  .golangci.yml  .githooks/  README.md
```

## Per-device workflow (executor)

> - Changed by the [ADR-0005](adr/0005-drift-guard-blocks-by-default.md) amendment: lock, precheck, fast drift check,
>   backup, full drift guard, then plan.
> - Changed by [ADR-0034](adr/0034-apply-actions.md): save after post-check, NETCONF candidate with
>   confirmed-commit, NX-OS named checkpoint, optional maintenance drain.
> - Changed by [ADR-0016](adr/0016-acceptance-tests.md): ordered steps on one device, management access last,
>   firmware alone.
> - Changed by [ADR-0053](adr/0053-software-version-detected-not-declared.md): precheck reads the version and can end in
>   `blocked_unsupported_version` or `blocked_feature_version`.

The order, as amended:

1. Take the per-device lock.
2. Precheck: reachability, auth, platform, model and software version, and
   transport capability. A release outside the profile's supported list is
   refused before any write.
3. Fast drift check. If the bundle hash is unchanged and live config equals
   the baseline, end `no_change`.
4. Back up the running config, with its hash.
5. Full **drift guard**: normalized live config against the baseline and
   `expected_base_sha256`. Block on drift.
6. Plan (diff). Stop if the diff is empty.
7. Apply under a per-device timeout, in dependency order (ADR-0016).
8. Post-check: read again; the plan must be empty, live config must equal
   baseline plus our change, and the device must be reachable.
9. Save running to startup (ADR-0034, default on), and store the new
   baseline.
10. Roll back automatically on any failure.

- **Commit-confirm.** NETCONF confirmed-commit on IOS XE and XR; XR native
  commit-confirmed. NX-OS: checkpoint and rollback, with no confirm timer
  (logged). RESTCONF has no candidate, so rollback is `configure replace` of
  the backup (logged). Classic IOS: `configure replace` if archive is
  configured, else best-effort reverse commands (logged).
- **Transport preference.** XE `[restconf, netconf, sshcli]`; NX-OS
  `[nxapi-rest, nxapi-cli, sshcli]`; XR `[netconf, gnmi, sshcli]`; IOS
  `[sshcli]`; FRR `[vtysh]` (ADR-0046). The chosen transport and the reason
  are logged.
- **Device protection, not authorization:** worker pool size, per-site rate
  limit, and one job per device at a time.

## Dependencies

> - Changed by [ADR-0003](adr/0003-validator-is-a-public-library.md) and [ADR-0013](adr/0013-proto-is-the-schema-source.md): no JSON Schema library. The library
>   imports only the standard library and `gopkg.in/yaml.v3`. Servers use
>   `google.golang.org/grpc` and `google.golang.org/protobuf`.
> - Changed by [ADR-0054](adr/0054-config-storage-and-metrics-for-every-server.md): the owner approved the AWS SDK for Go v2 and the
>   Azure SDK for Go, only under `internal/storage/`. OIDC for the settings
>   API needs a JWT and JWKS library, which needs its own ADR first.
> - Changed by the [ADR-0009](adr/0009-tools-pinned-in-separate-module.md)
>   amendment: the root module needs Go 1.26, because safe gRPC releases need
>   it.

Pinned in `go.mod` and `go.sum`:

- Library (`spec`, `validate`): `gopkg.in/yaml.v3`.
- Servers: `google.golang.org/grpc`, `google.golang.org/protobuf`.
- Later phases, as planned: `github.com/scrapli/scrapligo` (SSH CLI and
  NETCONF), `golang.org/x/time/rate`, `golang.org/x/oauth2/google` (GCS ADC
  token), the AWS and Azure SDKs (ADR-0054).
- The standard library for HTTP, slog, crypto and tabwriter.

A new dependency needs an ADR and owner approval before it is added
([contributing](CONTRIBUTING.md)).

## gNMI library proposal (needs approval before phase 6)

> - Proposed in [ADR-0010](adr/0010-gnmi-library.md). Still not approved.

Use `github.com/openconfig/gnmi` (reference proto and generated Go types)
with `google.golang.org/grpc`, wrapped in a small client in
`internal/driver/gnmi`. It is the reference implementation that XE and XR
follow, with the smallest dependency graph: grpc and protobuf are needed by
any gNMI client. Rejected: `openconfig/gnmic/pkg/api` (large transitive
tree) and `ygot` code generation (heavy, not needed for path-based reads).
Cost is about 8 MB more binary, still static. The validator packages never
import it.

## Phases

> - Changed by [ADR-0008](adr/0008-tests-run-in-wsl.md) and [ADR-0009](adr/0009-tools-pinned-in-separate-module.md): Go runs in WSL Debian, and tools are
>   pinned in `tools/go.mod`, not in `tool` directives of the root module.
> - Changed by [ADR-0013](adr/0013-proto-is-the-schema-source.md): phase 1 was reworked onto protobuf before phase 2.
> - Changed by [ADR-0046](adr/0046-frr-platform.md): FRR is in the phase 1 validator. Its executor and
>   poller come in a later phase.
> - Changed by [ADR-0020](adr/0020-parity-with-terraform-and-ansible.md): each
>   resource area from ADRs 0021 to 0037 lands in the platform phase that
>   renders it: IOS XE in 3 or 5, NX-OS in 7, IOS XR in 8, classic IOS in 10.
>   ADRs 0038 to 0045 name their phases the same way.
> - Changed by ADR-0020, [ADR-0021](adr/0021-list-ownership-modes.md),
>   [ADR-0036](adr/0036-yang-paths-and-version-tags-in-proto.md) and
>   [ADR-0039](adr/0039-hardening-baseline-rules.md): they add phase 1 work
>   that is not built yet. That work is the parity matrix, the `replace`,
>   `absent` and `own` list modes, version options on proto fields, and the
>   CV6xxx rules that need no new field.
> - Changed by [ADR-0038](adr/0038-hardening-features.md) and
>   [ADR-0045](adr/0045-platform-programmability-and-licensing.md): phase 9
>   needs an image hash for every firmware apply and verifies the image on the
>   device. License boot-level changes follow the same reload rules.
> - Proposed in [ADR-0015](adr/0015-tester-part.md): a phase 3c for the tester.
> - Proposed in [ADR-0019](adr/0019-multi-vendor-platform-roadmap.md): each new vendor gets its own phase after phase 10.

Each phase: build, then `task ci` green, including at least 95% coverage,
then a tested and not-tested report, then stop for the owner's go-ahead (the
`phase-gate` skill).

### Phase 0: Toolchain and repo skeleton

Install Go (in WSL, ADR-0008), create
the repo and module, pin tools (task, golangci-lint, govulncheck,
gremlins, apidiff) in `tools/go.mod`, and add `Taskfile.yml`,
`.golangci.yml` with depguard, `.githooks/` and the coverage check. The
skeleton passes `task ci`. Done.

### Phase 1: Validator

`spec`, `validate`, rule layers 1 to 5, the platform tables, `Resolve` and
`Hash`, CLI `validate`, `validator serve` and the rule catalog page. Done, as
the plan scoped it. Later ADRs add phase 1 work, listed in the notes above.

Tests:

- Appendix A passes with exactly the expected warning.
- Every `invalid/` variant fails with its expected code and path.
- Every rule has a passing and a failing case.
- `Resolve` merge and override.
- `Hash` is stable across key order, and across YAML and JSON.
- `Example*` tests, and fuzz tests of `Load` and `Validate`.
- A dependency-boundary test.
- An external-importer test: a small module in `test/importer/` imports
  the library through `replace` and builds.

### Phase 2: Publisher

Bundle build, IOS XE renderers, sinks (local and HTTP
push), API.

Tests: an invalid config never publishes; a bundle golden; secret
references never appear in previews; push targets are chosen by region;
handler tests.

### Phase 3: Executor core and IOS XE RESTCONF

Local and push sources, validation
again, the region filter, the state store, the workflow, the RESTCONF
driver, the selector, results and exit codes.

Tests, on a fake XE RESTCONF server:

- **Idempotency: the same bundle twice gives 0 changes, and the second
  plan is empty.**
- A 3-device bundle with one changed hash applies only that device.
- Other-region devices get zero requests.
- Native `yang` is idempotent.
- `/v1/plan` never writes.
- A post-check failure rolls back.
- **Drift guard:**
  - a device changed out of band gives `blocked_drift` and zero write
    calls;
  - volatile-only changes (timestamps, `ntp clock-period`) pass;
  - an `expected_base_sha256` mismatch is refused;
  - the `on_drift: warn` and `overwrite` paths;
  - a missing baseline, block and adopt;
  - the baseline accept API;
  - a change injected between check and apply is caught by the
    post-check and rolled back.
- An unknown schema version is rejected.
- Redaction, and `-race`.

### Phase 3b: Poller for IOS XE

Schedule, read-only wrapper, facts, typed lift,
native remainder, the CP1xxx report, the drift report, `scope: full`.

Tests:

- Round trip (capture, then plan is empty) on a fake XE seeded from
  real-format `show running-config` and RESTCONF native JSON fixtures.
- Edit one field, round trip.
- Every fixture line is either typed or reported as CP1001 to CP1003.
  None is dropped silently.
- Secrets are never written (CP1005).
- The poller makes zero write calls.
- The lock-out warning for `scope: full`.

### Phase 4: Bucket source and sink

The plan named GCS only. ADR-0054 adds S3 and Azure Blob behind one storage
interface, with one conformance suite and a fake for each backend. The phase
builds the poll, the index pointer and the results write-back.

Tests: two executors in one region apply each device once.

### Phase 5: IOS XE NETCONF

NETCONF with confirmed-commit, and selector fallback.

### Phase 6: gNMI read path

The gNMI read path, after the library is approved (ADR-0010).

### Phase 7: NX-OS

NX-API REST and CLI, checkpoint rollback, poller capture and
round trip.

### Phase 8: IOS XR

NETCONF and gNMI, commit-confirmed, poller capture and round
trip.

### Phase 9: Firmware upgrade

Firmware upgrades in the executor: install workflow, pre-staging, reload wait,
post-version check, and rollback to the previous image.

### Phase 10: Classic IOS SSH CLI

The poller uses a `show running-config` parser
with a round trip. Then hardening: README (out of scope: ACI, Meraki,
Catalyst Center, SD-WAN, NDFC; authorization and tickets upstream), a
library usage guide, deployment examples (systemd, container) and a
release build.

## Testing strategy: 95% coverage gate

> - Changed by [ADR-0016](adr/0016-acceptance-tests.md): a black-box **acceptance** test type with a catalog.
>   Every feature and config item needs a case, and apply order is tested.
> - Changed by [ADR-0037](adr/0037-testing-lessons-from-terraform-and-ansible.md):
>   test tiers T0 to T6, stateful fakes, and recorded device fixtures.
> - Changed by [ADR-0055](adr/0055-container-network-acceptance-level.md): a third acceptance level, `container`, runs every
>   config on a generated Docker network. It runs in its own CI job, outside
>   `task ci`.

**Gate.** Total statement coverage of at least 95% across all packages,
measured with `go test -covermode=atomic -coverpkg=github.com/gamethis/gleipnet/... ./...`
in each Go module, the profiles merged (ADR-0056 section 9).
`task cover:check` fails below 95.0%. The plan also merged binary coverage
from end-to-end runs (`go build -cover`, `GOCOVERDIR`, `go tool covdata`).
That merge is not built yet; `task cover` uses the `go test` profile only.
`.coverignore` leaves out only generated code, test helpers and
`cmd/gleip/main.go`, a one-line main that calls `gleip.Main`. What
`gleip.Main` runs is tested. The gate applies from phase 1, every phase.

Test types, each in its own place and Task target:

| Type | What it proves | Where and how |
| --- | --- | --- |
| Unit, table-driven | every function's branches | `*_test.go` beside the code |
| CLI and server parity | each CLI command and its endpoint give identical results; settings precedence; exit codes 0 to 5; graceful shutdown mid-job | `internal/cli`, acceptance tests |
| Golden | renders, diffs, summary table and results JSON are stable | `testdata/golden/`; `task fixtures:update` regenerates |
| Validator rules | every rule code has a passing and a failing case; Appendix A and `invalid/` variants; the external importer builds | `validate/`, `cmd/gleip/vendortests/validate/` (cases that need a real vendor), `test/importer/` |
| Fuzz (native Go) | YAML and JSON parser, redactor, diff and CLI parsers never panic; the redactor never leaks | `Fuzz*` functions; `task test:fuzz` runs each for a short time in CI |
| Property | idempotency on generated intents (apply, then plan is empty; apply twice, 0 changes); merge order laws | seeded generator, no extra dependency |
| Driver conformance | every driver passes one shared suite (connect, get, plan, apply, rollback, close, timeouts) | `internal/driver/drivertest`, against each fake |
| Integration | drivers against httptest fakes (RESTCONF, NX-API, GCS) and a scrapligo fake channel (NETCONF, SSH) | `//go:build integration` |
| Fault injection | 500s, auth failure, timeout mid-apply, dropped connection, post-check failure and rollback, partial multi-device failure gives exit 1 | fakes with scripted faults |
| Concurrency | `-race`; per-device lock; two executors in one region apply once | `task test:race` |
| Acceptance | every feature and config item, used as an operator would; apply order | `test/acceptance/`, catalog in `catalog.yaml` (ADR-0016) |
| End to end | real binaries: every server per region and fake devices; Appendix A end to end, then a poller capture of the applied fakes matches Appendix A | acceptance and container levels |
| Container | each config on a generated Docker network, invalid and harmful configs, chaos faults | `test/container/`, `task test:container` (ADR-0055) |
| Security | secrets never in logs, diffs or results (scan all outputs for registered secret values); TLS verify on by default; the insecure opt-out warns | dedicated tests and `govulncheck` |
| Benchmark | diff and render on a 1 000-device ConfigSet; executor throughput | `Benchmark*`, `task bench` |
| Mutation (advisory) | the tests catch changes | `gremlins`, `task test:mutation`, report only |
| Lab (not in `task ci`; a release gate per ADR-0016 and ADR-0037) | real virtual devices: Cat8000v, XRd, Nexus 9000v, and FRR | `//go:build lab`; Cisco images are licensed and supplied by the owner; the owner's Linux hosts only (ADR-0055) |

The plan had a separate `test/e2e` folder with a `//go:build e2e` tag. It
was not created. Acceptance and container tests do that job.

## Repo and Task

> - Changed by [ADR-0052](adr/0052-contribution-workflow.md): every change goes
>   through an issue, a worktree branch, reviews, the gate and a squash merge.
>   The rules are in [contributing](CONTRIBUTING.md).
> - Changed by [ADR-0018](adr/0018-release-please.md): Release Please cuts
>   releases and writes the changelog from conventional commits. There is no
>   `release:tag` or `changelog` task, and no tag is made by hand.
> - Changed by [ADR-0009](adr/0009-tools-pinned-in-separate-module.md): tools are pinned in `tools/go.mod` and run as
>   `go tool -modfile=tools/go.mod <tool>`.
> - Changed by [ADR-0014](adr/0014-docs-site-on-github-pages.md): `docs/` is
>   a GitHub Pages site.
> - Decided in [ADR-0056](adr/0056-vendor-plugins-and-standalone-schema-sections.md):
>   `task build VENDORS=<list>`, `task build:full` and `task vendors:main`
>   select the vendors in a build.

- The plan said: a local git repo with no remote, and conventional commits.
  The repo is now on GitHub at `gamethis/gleipnet`. GitHub Actions runs
  `task ci` and the container job on every pull request to `main`.
- **Task** (go-task v3) runs everything through `Taskfile.yml`. The repo
  needs only Go; the `task` alias is documented.
- Taskfile targets, as planned:
  - `setup` (modules, git hooks), `fmt`, `fmt:check`, `vet`, `lint`
    (golangci-lint, pinned config), `vuln`;
  - `test` (unit), `test:integration`, `test:e2e`, `test:fuzz` (`FUZZTIME`),
    `test:race`, `test:mutation`, `test:lab`, `test:all`;
  - `cover` (merged profile), `cover:check` (the 95% gate), `cover:html`;
  - `bench`, `build` (static matrix linux/amd64, linux/arm64, windows/amd64,
    `CGO_ENABLED=0 -trimpath`, version from `git describe`),
    `build:check-static` (`file` and `ldd` in WSL);
  - `run:validator`, `run:publisher`, `run:executor REGION=us-central1`,
    `run:poller REGION=us-central1`, `validate FILE=...`, `fixtures:update`;
  - `ci`: the single command each phase must pass;
  - `clean`.
- Targets added since: `generate`, `generate:check`, `proto:lint`,
  `proto:breaking` (ADR-0013), `test:acceptance`, `docs:acceptance`
  (ADR-0016), `test:container` (ADR-0055), `test:docs`, `docs:update`
  (ADR-0014), `test:importer`, `apidiff`, `issues:index`, `test:version`
  (#95), `build:full` (ADR-0056), `modules:check` and `mod:tidy:check`
  (#93). Targets for later phases (`run:publisher`, `test:integration` and
  others) come with their phase.
- `task ci` today runs: fmt check, the module list and `go mod tidy`
  checks, proto lint, generated-file check, proto breaking changes, vet,
  lint, vuln, apidiff, `test:all` (unit, acceptance, docs, importer, fuzz),
  `test:version` (the unit, acceptance and docs tests again with a
  non-default `validate.Version`), race, the coverage gate, a build of
  every in-tree vendor (`build:full`) and the static build check. Vet,
  lint, unit, race and coverage run in every module listed in `MODULES`
  (ADR-0056).
- Git hooks, installed by `task setup`, live in `.githooks/`. The plan had a
  pre-commit hook for `fmt:check vet lint test` and a pre-push hook for
  `task ci`. ADR-0018 and ADR-0052 add a `commit-msg` hook for conventional
  subjects and merge trailers.

## Verification (each phase)

- `task ci`: fmt, vet, lint, vuln, unit, acceptance, fuzz, race, at least
  95% coverage, static build.
- `task test:container` on a Docker host (ADR-0055).
- End to end on fakes: `gleip validator serve`, `gleip publisher serve`,
  `gleip executor serve --source file://./out` and a fake XE. POST Appendix A
  to the publisher; the bundle appears; the executor applies only its
  region's devices; a second identical POST gives `no_change`.
- Static: `CGO_ENABLED=0 go build -trimpath` for linux/amd64, linux/arm64
  and windows/amd64. `task build:check-static` checks each binary's build
  info for `CGO_ENABLED=0`, then runs the Linux binary. The plan used `file`
  and `ldd` in WSL.
- Report: tested and not tested (real devices, real buckets and credentials,
  Vault and GSM, the AWX runtime).

## Appendix A: mock device configuration (validator and publisher input)

> - Changed by [ADR-0053](adr/0053-software-version-detected-not-declared.md): the fixture no longer states `software_version`.
> - Changed by [ADR-0046](adr/0046-frr-platform.md): FRR has its own fixture,
>   [`testdata/configs/frr-router.yaml`](https://github.com/gamethis/gleipnet/blob/main/testdata/configs/frr-router.yaml).

The fixture is
[`testdata/configs/mock-estate.yaml`](https://github.com/gamethis/gleipnet/blob/main/testdata/configs/mock-estate.yaml),
the main golden fixture since phase 1. The plan's copy of it is not repeated
here: the tested file is the source. It is what a caller sends to the
validator, or POSTs to the publisher's `POST /v1/bundles`. The publisher adds
`metadata.id`, `created` and the versions, and per device `resolved`,
`resolved_sha256`, `render` and `report`, to make the bundle. Addresses use
RFC 1918 and RFC 5737 ranges and private ASNs.

It holds five devices on four platforms in three regions:

| Device | Platform | Model | Region | Shows |
| --- | --- | --- | --- | --- |
| `c9300-dc1-acc01` | iosxe | C9300-48P | us-central1 | access switch: VLANs, access and trunk ports, SVI, native `yang` |
| `c8300-dc1-wan01` | iosxe | C8300-1N1S-6T | us-central1 | WAN router: routed ports, eBGP and iBGP, secret reference |
| `n9k-eqx-ch2-leaf01` | nxos | N9K-C93180YC-FX3 | us-central1 | data-center leaf: VLANs, management VRF, native `nxapi` |
| `asr9k-eqx-dc2-core01` | iosxr | ASR-9901 | us-east4 | core router: a device value merged into a group section |
| `c2960x-st0417-01` | ios | WS-C2960X-24PS-L | us-west1 | store switch over SSH: native `cli` |

Groups: `global-baseline` (NTP, syslog, SNMP v3 user, AAA user) and three
site groups that set the SNMP location. The `eqx-dc2` site has no group. The
schema has changed shape
since the plan: NTP, syslog and SNMP now sit under `services`.

Lint expectations for this fixture (phase 1 tests, all still true):

- It passes with 1 warning: CV2011 for the `native.cli` block on
  `c2960x-st0417-01`.
- The merged SNMP settings for `asr9k-eqx-dc2-core01` hold the device's own
  location and the SNMP v3 user from `global-baseline`, which sets no
  location.
- Negative variants in `testdata/configs/invalid/`, each with an
  `# expect:` header: `nxapi` on an IOS XE device; `vlans` on the IOS XR
  device; a missing `target.region`; VLAN 4095; a duplicate interface name;
  `trunk_vlans` on a routed interface; an inline plaintext password. Later
  additions: a controller-mode device and three FRR cases.
- An executor started with `--region us-central1` acts on 3 devices;
  `us-east4` on 1; `us-west1` on 1.

## Appendix B: resource catalog (what the device YAML can configure)

> - Changed by [ADR-0013](adr/0013-proto-is-the-schema-source.md): the proto files in `proto/gleipnet/config/v1/` are the
>   authoritative catalog. The [glossary](reference/glossary.md) is generated
>   from them and lists every field.
> - Changed by [ADR-0020](adr/0020-parity-with-terraform-and-ansible.md): typed coverage is at least what Cisco's Terraform
>   providers and Ansible collections configure. ADRs 0021 to 0045 add depth
>   area by area.
> - Changed by [ADR-0035](adr/0035-scope-voice-wireless-san-platform.md):
>   voice, embedded wireless and SAN are out of scope, `native` only.
> - Changed by [ADR-0023](adr/0023-evpn-vxlan-and-l2vpn.md): EVPN, VXLAN and
>   L2VPN move to a shared `overlay` section, so IOS XE and IOS XR get them
>   too. Not built yet: the schema still has `intent.nxos.vxlan_evpn` (the
>   plan called the block `nxos_only`).
> - Changed by [ADR-0046](adr/0046-frr-platform.md): FRR supports the routing areas only; other areas give
>   CV3002 on `frr`.

The plan's table, kept as an overview. Platform columns: XE is IOS XE, NX is
NX-OS, XR is IOS XR, IOS is classic IOS. "model" means the model profile
limits it further.

| Area | Resources | XE | NX | XR | IOS |
| --- | --- | --- | --- | --- | --- |
| Device identity | `target.model`, `license`, `software_version`, `mode`, `role`, `serial` | ✓ | ✓ | ✓ | ✓ |
| Firmware | `firmware` (target version, image, install mode, reload policy) | ✓ | ✓ | ✓ | ✓ |
| System | hostname, domain, name servers, domain lookup, banners, clock and timezone, service options, archive, boot and config-register | ✓ | ✓ | ✓ | ✓ |
| Management plane | management interface and VRF, SSH (version, ciphers, timeouts), HTTP and HTTPS server, RESTCONF, NETCONF, NX-API, gNMI server, lines (console, vty, ACLs, timeouts) | ✓ | ✓ | ✓ | ✓ (no API) |
| AAA | local users, enable secret, TACACS+ and RADIUS servers and groups, authentication, authorization and accounting method lists | ✓ | ✓ | ✓ | ✓ |
| Interfaces | physical, management, loopback, SVI, subinterface (dot1q), port-channel, tunnel | ✓ | ✓ | ✓ | ✓ |
| Interface options | description, enabled, MTU, speed, duplex, access, trunk or routed, voice VLAN, IPv4 primary and secondary, IPv6, DHCP client, unnumbered, helper addresses, VRF, ACL in and out, NAT inside and outside, QoS policy, PoE, port security, storm control, STP edge and BPDU guard, 802.1X and MAB, UDLD, BFD, OSPF and EIGRP per interface, HSRP and VRRP | ✓ | ✓ | ✓ (no L2) | ✓ |
| Layer 2 | VLANs, VTP mode, spanning tree (mode, priorities, guards), LACP, port-channels, LLDP, CDP, MAC table static and aging, DHCP snooping, dynamic ARP inspection, IP source guard, private VLANs | ✓ model | ✓ | none | ✓ model |
| Data-center L2 and L3 | vPC, VXLAN EVPN (NVE, VNIs, anycast gateway) | none | ✓ | none | none |
| Stacking and HA | StackWise member priority, StackWise Virtual, redundancy | ✓ model | none | ✓ | ✓ model |
| Routing | IP and IPv6 routing, VRFs (RD, RTs, address families), static routes (v4 and v6, VRF, AD, track, name), OSPFv2 and v3, EIGRP (named), BGP (neighbors, peer groups, address families, networks, aggregates, redistribution, timers, BFD, password references), IS-IS | ✓ model | ✓ | ✓ | ✓ model |
| Policy | prefix lists, route maps, community lists, AS-path lists, PBR | ✓ | ✓ | ✓ (RPL) | ✓ |
| FHRP and tracking | HSRP, VRRP, IP SLA operations, track objects, BFD | ✓ | ✓ | ✓ | ✓ |
| MPLS and SR | LDP, MPLS on interfaces, segment routing (MPLS) | ✓ model | ✓ model | ✓ | none |
| Multicast | PIM sparse mode, RP config, IGMP and IGMP snooping | ✓ | ✓ | ✓ | ✓ |
| Security | ACLs (standard and extended, v4 and v6, object groups), zone-based firewall, CoPP policy, PKI trustpoints (references), uRPF | ✓ model | ✓ | ✓ | ✓ |
| WAN overlay and VPN | GRE tunnels, IPsec VTI, crypto maps, IKEv2 (proposals, policies, keyrings by reference, profiles), DMVPN (mGRE and NHRP, hub and spoke), FlexVPN | ✓ model (routers) | none | ✓ model | ✓ model |
| SD-WAN | controller-mode devices rejected (SD-WAN Manager owns them) | ✗ | ✗ | ✗ | ✗ |
| NAT | inside and outside, static, pools, overload (PAT), ACL or route-map based, VRF-aware | ✓ model | ✓ model | ✓ model | ✓ model |
| Services | NTP (servers, auth key references, source, VRF), syslog, SNMP v2c (community references) and v3 users, groups, views and traps, DHCP server pools, DHCP relay, DNS | ✓ | ✓ | ✓ | ✓ |
| QoS | class maps, policy maps, service policies, trust | ✓ model | ✓ | ✓ | ✓ model |
| Visibility | Flexible NetFlow (records, exporters, monitors), sFlow (NX-OS), SPAN, RSPAN and ERSPAN sessions, model-driven telemetry subscriptions | ✓ model | ✓ | ✓ | ✓ model |
| Escape hatch | `native.yang`, `native.nxapi`, `native.cli` | ✓ | ✓ | ✓ | `cli` only |

## Appendix C: single device, every option

> - Changed by [ADR-0007](adr/0007-model-profiles-unverified-warn.md): unverified profiles give warnings, so the expected
>   CV5101 errors below are warnings today.
> - Changed by [ADR-0016](adr/0016-acceptance-tests.md): `TestACCCFG000` fails if any schema field is never
>   set in this file, so it grows with the schema.

The reference file is
[`testdata/configs/device-all-options.yaml`](https://github.com/gamethis/gleipnet/blob/main/testdata/configs/device-all-options.yaml).
It sets every key the schema allows, for one device. The plan's copy of it is
not repeated here: the tested file is the source. No real model supports all
of it. With the Catalyst 9300 profile, the validator accepts most of it and
flags the router-only parts. Secrets are references only.

Expected validator result with the C9300-48P profile (phase 1 golden,
`testdata/golden/oracle/device-all-options.json`):

- CV5101 for `vpn.ikev2`, `vpn.ipsec`, the IPsec VTI tunnel and the DMVPN
  tunnel: the model cannot run them.
- CV5101 for `security.zone_firewall`: the model cannot run it.
- All five are warnings, and the file is valid, because the C9300-48P
  profile is unverified (ADR-0007). They become errors when the profile is
  verified.
- Everything else passes.

The plan also expected a CV5101 for `nat`, and a CV5102 warning on
`firmware.target_version`. Neither is in the profile or the golden today.

**The smart-limits pair.** The same file with `model: C8300-1N1S-6T` flags
`layer2`, `stacking`, the PoE and 802.1X settings, and switch ports that do
not exist on the router (CV5103), and passes the VPN sections.
`TestDeviceAllOptionsOnRouter` in
`cmd/gleip/vendortests/validate/validate_test.go` and an acceptance case
check this. The findings are warnings while the profile is
unverified.

## Appendix D: model profiles (smart limits)

> - Changed by [ADR-0007](adr/0007-model-profiles-unverified-warn.md): a profile is `verified: true` only with a cited
>   source URL and check date. Unverified profiles give warnings, never errors.
> - Changed by [ADR-0053](adr/0053-software-version-detected-not-declared.md) and the version matrix in [ADR-0016](adr/0016-acceptance-tests.md): a profile's
>   `software.supported` lists release trains, each from a cited vendor page
>   and only until the vendor's last date of support. The executor accepts only
>   those trains.
> - Changed by [ADR-0036](adr/0036-yang-paths-and-version-tags-in-proto.md): minimum versions per field move onto the proto
>   options, in time.

Profiles live with each platform's plugin, such as
[`plugins/cisco/iosxe/models/`](https://github.com/gamethis/gleipnet/tree/main/plugins/cisco/iosxe/models)
(ADR-0056), not in `spec/models/` as the plan said. They are embedded in the binary.
Importers can replace or extend them with `validate.WithModelCatalog(fs.FS)`;
the CLI takes `--model-catalog`. One file per model family. A file names the
SKUs it covers, its platform and its source, and can list real port names,
stack limits, license tiers, supported software, unsupported features and
scale limits. See
[model profiles](concepts/model-profiles.md) for the format, and
[`plugins/cisco/iosxe/models/c9300.yaml`](https://github.com/gamethis/gleipnet/blob/main/plugins/cisco/iosxe/models/c9300.yaml)
for an example.

The plan's example numbers were placeholders, not checked facts. They are
not repeated here. A value goes into a profile only from a cited vendor
source; the `model-profile-curator` agent reviews profile changes.

Rules:

- CV5101: feature not supported on this model.
- CV5102: firmware not supported, not recommended, or below a feature's
  minimum.
- CV5103: port does not exist on this model.
- CV5104: scale limit exceeded (warning at 80% or more).
- CV5105: license tier does not allow the feature.
- CV5106: PoE budget exceeded.
- CV5107: unknown model (warning).
- CV5108: model catalog file invalid (added since the plan).

Phase 1 ships profiles for the models in Appendix A and C: C9300-48P,
C8300-1N1S-6T, N9K-C93180YC-FX3, ASR-9901 and WS-C2960X-24PS-L, plus
`frr-10` (ADR-0046). More models are data-only additions.

## Changes after approval

Every change to this plan since it was approved is an ADR. See the
[ADR index](adr/README.md) for the full list and each one's status.
