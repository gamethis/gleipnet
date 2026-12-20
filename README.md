# ciscoctl

The configuration layer for Cisco IOS XE, NX-OS, IOS XR and classic IOS
devices. It is one Go binary with four parts:

| Part | What it does | Status |
|---|---|---|
| Validator | Checks a multi-device config file. Public Go library, CLI and HTTP server. | Phase 1 (this) |
| Publisher | Takes a config by API, validates it, and publishes a bundle. | Phase 2 |
| Executor | Regional. Applies bundles to its own region's devices, with a drift guard. | Phase 3 |
| Poller | Regional and read-only. Captures device config into YAML and reports gaps. | Phase 3b |

**Goal.** A simpler way to build and manage enterprise-grade network hardware
as code, at any scale: from one device to thousands across thousands of sites
in many regions. In priority order: safety, static stability, infrastructure as
code, repeatability, simplicity, scale ([ADR-0012](docs/adr/0012-project-goals.md)).
Design decisions are recorded in [docs/adr](docs/adr/README.md).

**Scope.** ciscoctl is the config layer only. Authorization, change tickets,
approvals, change windows and rollout order belong to the upstream application
that decides what may call ciscoctl.

**Out of scope.** Controller-managed platforms are not attempted:

- Cisco ACI
- Meraki
- Catalyst Center
- Catalyst SD-WAN (controller mode)
- Nexus Dashboard Fabric Controller (NDFC)

The validator rejects `target.mode: controller` (CV3001).

## Validate a config

```sh
ciscoctl validate -f testdata/configs/mock-estate.yaml
ciscoctl validate -f cfg.yaml --region us-central1 --strict --output sarif
```

| Exit code | Meaning |
|---|---|
| 0 | Valid |
| 1 | Invalid (or warnings with `--strict`) |
| 3 | Usage error or unparseable input |

`ciscoctl rules` lists every check code. `ciscoctl schema` prints the JSON
Schema.

## Run the validator server

```sh
ciscoctl validator serve --tls-cert server.pem --tls-key server-key.pem [--client-ca ca.pem]
```

TLS is on by default. Adding `--client-ca` turns on mutual TLS.
`--insecure-http` serves plain HTTP and logs a warning; use it only for local
development.

| Endpoint | Purpose |
|---|---|
| `POST /v1/validate` | Validate a config. Query parameters: `region`, `strict`, `format=json\|yaml\|table\|sarif`. Returns 200 if valid, 422 if not. |
| `GET /v1/schema` | JSON Schema |
| `GET /v1/rules` | Check codes |
| `GET /v1/models` | Model profiles |
| `/healthz`, `/readyz`, `/version`, `/metrics` | Health, readiness, version and metrics |

Settings precedence: flags, then `CISCOCTL_*` environment variables (for
example `CISCOCTL_VALIDATOR_REGION`), then the `--config` file, then
defaults.

## Use the validator as a library

```go
rep := validate.ValidateBytes(ctx, yamlBytes, validate.WithRegion("us-central1"))
if !rep.Valid { for _, is := range rep.Issues { fmt.Println(is.Code, is.Path, is.Message) } }
```

`spec` and `validate` import only the standard library and `gopkg.in/yaml.v3`.
A test and the depguard lint rule enforce this. Add your own checks with
`validate.WithRules`. Supply your own model profiles with
`validate.WithModelCatalog`.

**Model profiles are unverified.** The shipped profiles in
`validate/models/` are `verified: false` and have no datasheet citation yet.
Their findings are therefore warnings, not errors. Set `verified: true` only
after checking every value against the cited Cisco datasheet.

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
