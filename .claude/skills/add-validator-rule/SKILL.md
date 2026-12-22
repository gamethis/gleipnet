---
name: add-validator-rule
description: Add or change a gleip validator rule (CV codes) — choose the code and layer, implement the check, register it in the catalog, write the passing and failing cases, add an invalid fixture and regenerate goldens. Use when the validator must catch a new kind of config mistake.
---

# Adding a validator rule

## 1. Pick the layer and code

| Layer | Codes | File | Checks |
| --- | --- | --- | --- |
| 1 Schema | CV1xxx | `spec/load.go` | structure, types, required, unknown keys |
| 2 Semantic | CV2001+ | `validate/fields.go`, `semantic.go`, `refs.go` | values and references inside one device |
| 3 Platform | CV3xxx | `validate/platform.go`, `features.go`; per-platform data in `plugins/` | what the OS family supports |
| 4 Cross-device | CV4xxx | `validate/crossdevice.go` | consistency between devices |
| 5 Model | CV51xx | `validate/modelcheck.go` | model profile limits (ADR-0007) |

Take the next unused number in the layer. Never reuse or renumber a code;
codes are public API (ADR-0003). Changing what an existing code means needs an ADR.

## 2. Implement

- Add the constant with a one-line comment to the block in `validate/rules.go`.
- Add a `RuleInfo` entry to `Rules()` (code, layer, severity, summary). `gleip rules` prints this list.
- Emit the issue with the exact path of the offending node, e.g.
  `devices[0].intent.layer2.vlans[0].id`.
- Imports: stdlib, `yaml.v3`, `spec`, `validate`, `platform` and their sub-packages only. depguard and `deps_test.go` fail otherwise.
- Per-platform data (which platform can do what) goes in the platform's `Descriptor` in `plugins/`, never in `validate`.

## 3. Test

- Add `ruleCase`s with the helpers `dev(...)`, `onXE(...)`,
  `runCases(t, ...)`: one that fires, one near-miss that must not. A case
  whose result depends on a real platform (semantic, reference, platform and
  model rules) goes in `cmd/gleip/vendortests/validate/rules_test.go`. A
  platform-independent field rule goes in `validate/rules_test.go`, where
  `runCases` registers a fake iosxe. Core tests import no plugin
  (`TestCoreTestsImportNoPlugin`); they register `platform/fakeplatform`
  descriptors with `withPlatforms`.
- If users can hit it, add `testdata/configs/invalid/<name>.yaml` whose first
  line is `# expect: CODE @ path`. The fixture test reads that header.
- Confirm the mock estate (`testdata/configs/mock-estate.yaml`) result is
  unchanged. If it changes, stop and say why.
- Regenerate output goldens only if expected: `task fixtures:update`, then read the diff.

## 3b. Acceptance

A new user-visible rule needs a case in `test/acceptance/catalog.yaml` or an
extra fixture that an existing case (`ACC-VAL-002` reads every
`invalid/*.yaml`) already runs. A new schema field must appear in
`test/acceptance/testdata/all-fields/` and its type in a catalog case, or
`TestCatalogComplete` and `TestACCCFG000` fail (ADR-0016).

## 4. Gate

Run `task test` then `task cover:check` through `wsl-go`. Coverage stays >= 95%.
