# ciscoctl — agent guide

Config layer for Cisco IOS XE, NX-OS, IOS XR and classic IOS: validator,
publisher, region-bound executors, region-bound read-only pollers. One Go
module, one static binary, CLI and server mode for every part.

## Goal (ADR-0012)

A simpler way to build and manage enterprise-grade network hardware as code,
from one device to thousands across thousands of sites in many regions. When
goals conflict, this order wins:

1. **Safety** — never harm a running network or leak a credential; block on doubt.
2. **Static stability** — a regional executor or poller keeps working when everything outside its region is down.
3. **Infrastructure as code** — YAML is the source of truth; device state can be captured back to YAML.
4. **Repeatability** — same input, same result; idempotent apply; pinned tools.
5. **Simplicity** — one format, one binary, one schema; intent, not vendor commands.
6. **Scale** — 1 to thousands of devices with the same model.

Name the goal a change serves, and the one it costs, in its ADR or report.

## Read first

- `docs/adr/` — every decision. Write an ADR for anything on the trigger list in `docs/adr/README.md` (skill `adr`).
- The approved build plan: phases 0-10. Each phase ends at the `phase-gate`
  skill and **stops for the owner's go-ahead**. Never start the next phase unasked.
- `README.md` for user-facing behaviour.

## Running anything

Go runs only in WSL Debian (ADR-0008, skill `wsl-go`). Windows Smart App
Control blocks Go test binaries; never weaken it.

```sh
MSYS_NO_PATHCONV=1 wsl -d Debian --cd "$(pwd -W)" -- bash scripts/wsl.sh 'go tool -modfile=tools/go.mod task ci'
```

`task ci` is the gate: fmt, vet, lint, vuln, apidiff, unit/fuzz/importer tests,
race, coverage >= 95%, static build. Green means that one command passed.

## Hard rules

- `spec` and `validate` import only stdlib, `gopkg.in/yaml.v3`, `google.golang.org/protobuf`, and each other (ADR-0003, ADR-0013). Never gRPC. Everything else is `internal/`.
- The config model is defined in `proto/` (ADR-0013). Every message, field, enum and value needs a leading comment: it is the glossary.
- New dependency → ADR with status Proposed, owner approval before adding. gNMI is ADR-0010, still Proposed.
- Secrets only as references (`env://`, `file://`, `vault://`, `gsm://`). Never in logs, errors, diffs, previews, results, bundles or captures. Test with a registered secret and an output scan.
- TLS verifies by default. Per-device `tls_insecure` is lab-only and logs a warning per connection.
- Drift guard defaults stay `block` (ADR-0005). Poller never writes (ADR-0006). Executors never contact other-region devices (ADR-0004).
- Rule codes and exit codes are public API. Never reuse or renumber.
- Controller-managed platforms (ACI, Meraki, Catalyst Center, SD-WAN controller mode, NDFC) are out of scope (ADR-0011).
- Authorization, tickets, approvals, change windows belong upstream (ADR-0001).
- No git remote. Never commit or push unless the owner asks in the session.

## Agents and skills

Repo agents (`.claude/agents/`, index in `docs/agents.md`):
`driver-engineer`, `rule-author`, `model-profile-curator`, `safety-auditor`.
Generic test, review and release work uses the org-level `tester`, `reviewer`,
`release-engineer`.

Repo skills (`.claude/skills/`): `wsl-go`, `phase-gate`, `add-validator-rule`, `adr`.

## Layout

| Path | Holds |
| --- | --- |
| `spec/` | Public types, strict YAML/JSON loader, schema, group resolve |
| `validate/` | Public rule engine, CV codes, model profiles in `validate/models/` |
| `internal/cli` | Subcommands, flags, env, exit codes |
| `internal/validatorsvc` | Validator HTTP server |
| `internal/output` | table / json / yaml / sarif writers |
| `testdata/configs/` | `mock-estate.yaml`, `device-all-options.yaml`, `invalid/*` with `# expect:` headers |
| `testdata/golden/` | Golden outputs; regenerate with `task fixtures:update` |
| `test/importer/` | External module proving the library imports cleanly |
| `tools/` | Pinned dev tools (ADR-0009) and `covercheck` |
| `scripts/wsl.sh` | Runs a command in this repo under WSL Go |
