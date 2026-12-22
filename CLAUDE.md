# Gleipnet — agent guide

Config layer for network devices from many vendors: validator, publisher,
region-bound executors, region-bound read-only pollers. A core Go module plus
one module per vendor plugin (`plugins/cisco`, `plugins/frr`) and `cmd/gleip`
(ADR-0056); one static binary, CLI and server mode for every part. Platforms: Cisco IOS XE,
NX-OS, IOS XR, classic IOS and FRR (routing only, ADR-0046); more proposed in
ADR-0019.

## Rules and workflow

Every rule and the change workflow (issue, worktree branch, reviews, gate,
squash merge with trailers) live in `docs/CONTRIBUTING.md` (ADR-0052). It is
imported here, so it is always loaded:

@docs/CONTRIBUTING.md

Response style for every agent (Claude, Cline, Cursor, Windsurf, Copilot,
opencode) lives in `AGENTS.md`:

@AGENTS.md

## Agent-only notes

- Read `docs/adr/` before changing anything a decision covers, and the
  [build plan](docs/plan.md)'s phase before starting work in it. `README.md`
  describes user-facing behaviour.
- Run Go through `scripts/wsl.sh` (skill `wsl-go`). Inline `$?` or `$var` in
  the `wsl` command line is expanded by Git Bash first: put such commands in a
  temporary `scripts/.<name>.tmp.sh`, run it, then delete it.
- WSL has no python3; use Windows `python` from Git Bash.
- Commit from WSL git, so the hooks find Go.
- Other sessions may work in the same repo. Stage only your own files, check
  `git diff --cached` before committing, and never commit another session's
  work under your subject.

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
| `validate/` | Public rule engine and CV codes; `validate/rule` is the rule API plugins use |
| `platform/` | Public platform registry (ADR-0056), `fakeplatform` for core tests, `platformtest` conformance suite |
| `spec/ext` | Index of known vendors, their platforms and rule code blocks |
| `plugins/` | Vendor plugins, each its own Go module: `cisco/{iosxe,nxos,iosxr,ios}`, `frr`, each with its `models/`; `defaults` (a module too) imports the default set |
| `gleip/`, `cmd/gleip` | `gleip.Main`; the binary, its own Go module (build with `go -C cmd/gleip build .`), one `vendor_<name>.go` per vendor with its build tags |
| `cmd/gleip/vendortests/` | Tests of core packages that need real vendors; core tests import no plugin and register `fakeplatform` descriptors where they need one |
| `internal/cli` | Subcommands, flags, env, exit codes |
| `internal/validatorsvc` | Validator HTTP and gRPC servers |
| `proto/` | Schema source and gRPC APIs; `tools/protoc-gen-gleipnet` generates `spec` and the glossary |
| `internal/gen/` | Generated gRPC stubs |
| `internal/output` | table / json / yaml / sarif writers |
| `issues/` | Issue files `GN-NNNN-*.md` and their generated index (ADR-0052) |
| `testdata/configs/` | `mock-estate.yaml`, `device-all-options.yaml`, `invalid/*` with `# expect:` headers |
| `testdata/golden/` | Golden outputs; regenerate with `task fixtures:update` |
| `test/acceptance/` | Black-box acceptance cases and catalog (ADR-0016) |
| `test/importer/` | External module proving the library imports cleanly |
| `tools/` | Pinned dev tools (ADR-0009) and `covercheck` |
| `scripts/wsl.sh` | Runs a command in this repo under WSL Go |
