<p align="center">
  <img src="docs/brand/logo-concept.svg" alt="Gleipnet logo: a ribbon through six network nodes binding a wolf paw" width="480">
</p>

<p align="center">
  <a href="https://github.com/gamethis/gleipnet/actions/workflows/ci.yml"><img src="https://github.com/gamethis/gleipnet/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="https://gamethis.github.io/gleipnet/"><img src="https://github.com/gamethis/gleipnet/actions/workflows/pages.yml/badge.svg?branch=main" alt="Docs"></a>
  <a href="https://github.com/gamethis/gleipnet/releases"><img src="https://img.shields.io/github/v/release/gamethis/gleipnet?include_prereleases&sort=semver" alt="Release"></a>
  <a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/gamethis/gleipnet" alt="Go version"></a>
</p>

# Gleipnet

A configuration layer for network devices from many vendors. You describe what
each device should look like in one YAML file of vendor-neutral intent, such
as "VLAN 10 is called USERS". Gleipnet checks it. Later phases will publish it
and apply it to each device through that device's own API. You do not write
vendor commands or templates.

The CLI is `gleip`. It is one Go binary with four parts:

| Part | What it does | Status |
|---|---|---|
| Validator | Checks a multi-device config file. Public Go library, CLI, HTTP and gRPC server. | Built (phase 1) |
| Publisher | Takes a config by API, validates it, and publishes a bundle. | Planned (phase 2) |
| Executor | Regional. Applies bundles to its own region's devices, with a drift guard. | Planned (phase 3) |
| Poller | Regional and read-only. Captures device config into YAML and reports gaps. | Planned (phase 3b) |

Nothing in Gleipnet can change a device yet: only the validator is built.

**Goal.** A simpler way to build and manage enterprise-grade network hardware
as code, at any scale: from one device to thousands across thousands of sites
in many regions. In priority order: safety, static stability, infrastructure as
code, repeatability, simplicity, scale ([ADR-0012](docs/adr/0012-project-goals.md)).
Design decisions are recorded in [docs/adr](docs/adr/README.md).

## Platforms

One intent format covers every platform. A platform adds a `platform` value,
capability rules, model profiles, a driver and a poller mapping; it does not
add vendor-shaped intent fields ([ADR-0019](docs/adr/0019-multi-vendor-platform-roadmap.md)).

| `platform` | Vendor / OS | Validator | Decision |
|---|---|---|---|
| `iosxe` | Cisco IOS XE | Built | Original scope |
| `nxos` | Cisco NX-OS | Built | Original scope |
| `iosxr` | Cisco IOS XR | Built | Original scope |
| `ios` | Cisco classic IOS | Built | Original scope |
| `frr` | FRRouting (routing config only) | Built | [ADR-0046](docs/adr/0046-frr-platform.md), accepted |
| `eos` | Arista EOS | Planned | [ADR-0047](docs/adr/0047-arista-eos-platform.md), proposed |
| `junos` | Juniper Junos and Junos Evolved | Planned | [ADR-0048](docs/adr/0048-juniper-junos-platform.md), proposed |
| `sonic` | SONiC | Planned | [ADR-0049](docs/adr/0049-sonic-platform.md), proposed |
| `srlinux` | Nokia SR Linux | Planned | [ADR-0050](docs/adr/0050-nokia-srlinux-platform.md), proposed |
| `aoscx` | HPE Aruba AOS-CX | Planned | [ADR-0051](docs/adr/0051-aruba-aoscx-platform.md), proposed |

Each platform lands in its own phase with the same gates: driver conformance,
idempotency, drift guard, rollback, and acceptance tests.

Vendors are build-time plugins ([ADR-0056](docs/adr/0056-vendor-plugins-and-standalone-schema-sections.md)).
A binary carries only the vendors it was built with; a config for any other
vendor fails with CV3007. The default build carries the original-scope
vendor and every vendor whose platform ADR is accepted (Cisco and FRR today):

```sh
task build                  # default set
task build VENDORS=cisco    # only Cisco: go build -tags gleip_custom,gleip_cisco ./cmd/gleip
task build VENDORS=full     # every in-tree vendor: -tags gleip_full
```

A custom `main` calls `gleip.Main()` and imports the vendor packages it wants.

## Scope

Gleipnet is the config layer only. Authorization, change tickets, approvals,
change windows and rollout order belong to the upstream application that
decides what may call Gleipnet.

**Out of scope.** Controller-managed platforms are not attempted, because the
controller owns the device's configuration
([ADR-0011](docs/adr/0011-controller-platforms-out-of-scope.md)):

- Cisco ACI, Meraki, Catalyst Center, Catalyst SD-WAN (controller mode) and
  Nexus Dashboard Fabric Controller (NDFC)
- Juniper Mist, Aruba Central, Ubiquiti UniFi, and any vendor's SD-WAN in
  controller mode ([ADR-0019](docs/adr/0019-multi-vendor-platform-roadmap.md),
  proposed)

The validator rejects `target.mode: controller` (CV3001). ADR-0019 also puts
cloud provider networking (AWS VPC, GCP VPC, Azure VNet) out of scope; virtual
routers running in a cloud are ordinary devices.

## Validate a config

```sh
gleip validate -f testdata/configs/mock-estate.yaml
gleip validate -f cfg.yaml --region us-central1 --strict --output sarif
```

| Exit code | Meaning |
|---|---|
| 0 | Valid |
| 1 | Invalid (or warnings with `--strict`) |
| 3 | Usage error or unparseable input |

`gleip rules` lists every check code. `gleip schema` prints the JSON
Schema.

## Run the validator server

```sh
gleip validator serve --tls-cert server.pem --tls-key server-key.pem [--client-ca ca.pem] [--grpc-listen :9443]
```

TLS is on by default. Adding `--client-ca` turns on mutual TLS.
`--insecure-http` serves plain HTTP and logs a warning; use it only for local
development. `--grpc-listen` also serves the gRPC `ValidatorService` with the
same TLS settings.

| Endpoint | Purpose |
|---|---|
| `POST /v1/validate` | Validate a config. Query parameters: `region`, `strict`, `format=json\|yaml\|table\|sarif`. Returns 200 if valid, 422 if not. |
| `GET /v1/schema` | JSON Schema |
| `GET /v1/rules` | Check codes |
| `GET /v1/models` | Model profiles |
| `/healthz`, `/readyz`, `/version`, `/metrics` | Health, readiness, version and metrics |

Settings precedence: flags, then `GLEIP_*` environment variables (for
example `GLEIP_VALIDATOR_REGION`), then the `--config` file, then
defaults.

## Use the validator as a library

```go
import _ "github.com/gamethis/gleipnet/plugins/defaults" // Cisco and FRR

rep := validate.ValidateBytes(ctx, yamlBytes, validate.WithRegion("us-central1"))
if !rep.Valid { for _, is := range rep.Issues { fmt.Println(is.Code, is.Path, is.Message) } }
```

Vendor platforms are plugins (ADR-0056). Import `plugins/defaults` for
Cisco and FRR, or a single platform package such as `plugins/cisco/iosxe`.
A device whose platform no imported plugin registers fails with CV3007,
"platform not in this build"; it never passes.

`spec`, `validate` and `platform` import only the standard library and
`gopkg.in/yaml.v3`. A test and the depguard lint rule enforce this. Add your
own checks with `validate.WithRules`. Supply your own model profiles with
`validate.WithModelCatalog`.

**Model profiles.** Each platform plugin ships its profiles, in
`plugins/<vendor>/<platform>/models/` (`plugins/frr/models/` for FRR). Each
profile says whether it is
verified. A verified profile cites its source and check date; its findings are
errors. An unverified profile's findings are warnings. Today `frr-10` and
`nexus-93180yc-fx3` are verified. The other Cisco profiles cite their sources
but stay unverified; each says in its file what is still unsourced or
disputed.

## Develop

All tooling is pinned in `tools/go.mod`. You only need Go installed.

```sh
alias task='go tool -modfile=tools/go.mod task'
task setup     # modules + git hooks
task ci        # the gate: fmt, vet, lint, vuln, apidiff, tests, fuzz, race, coverage >= 95%, static build
task --list
```

On Windows with Smart App Control on, unsigned test binaries are blocked.
Run the tasks in WSL. `test:race` needs a C compiler (`gcc`).

To change Gleipnet, follow [docs/CONTRIBUTING.md](docs/CONTRIBUTING.md): issue,
worktree branch, reviews, `task ci`, squash merge ([ADR-0052](docs/adr/0052-contribution-workflow.md)).

Commit subjects follow Conventional Commits; Release Please builds versions and
the changelog from them ([ADR-0018](docs/adr/0018-release-please.md)).
