---
title: Validate from the CLI
---

# Validate from the CLI

`gleip validate` checks one ConfigSet file and prints a report.

```text
gleip validate -f FILE [--region R] [--strict] [--output table|json|yaml|sarif]
```

## Flags

| Flag | Default | What it does |
| --- | --- | --- |
| `-f FILE` | none, required | The file to check. `-` reads standard input. |
| `--output FORMAT` | `table` | One of `table`, `json`, `yaml` or `sarif`. |
| `--region R` | all regions | Run per-device checks only on devices in region `R`. |
| `--strict` | off | Treat warnings as failures. |
| `--model-catalog DIR` | built-in | Use the model profiles in `DIR`. |
| `--results-file FILE` | none | Also write the JSON report to `FILE`. |
| `--config FILE` | none | Read settings from a YAML file. |

`--region`, `--strict` and `--model-catalog` can also come from the
environment or the `--config` file. See [Settings](#settings).

## Examples

Check a file and print a table:

```sh
gleip validate -f demo/01-single-switch.yaml --output table
```

Check only one region's devices:

```sh
gleip validate -f demo/03-multi-region.yaml --region us-east4 --output table
```

Fail on warnings, for a CI gate:

```sh
gleip validate -f demo/05-warnings-strict.yaml --strict --output table
```

Read from a pipe:

```sh
cat demo/01-single-switch.yaml | gleip validate -f -
```

Print SARIF for code-scanning tools, and keep a JSON copy:

```sh
gleip validate -f cfg.yaml --output sarif --results-file results.json
```

## Output formats

- `table`: a device summary, then one line per finding, then a
  `VALID` or `INVALID` line. Best for people.
- `json`: the full report. Best for scripts. See
  [Read a report](read-a-report.md).
- `yaml`: the same report as YAML.
- `sarif`: SARIF for tools that read static-analysis results.

## Exit codes

| Code | When |
| --- | --- |
| 0 | Valid |
| 1 | Invalid, or warnings with `--strict` |
| 3 | Missing `-f`, bad flag, unreadable file, or YAML/JSON syntax error |
| 5 | The `--results-file` could not be written |

See [Exit codes](../concepts/exit-codes.md).

## Settings

Settings come from four places. Earlier wins:

1. Command-line flags.
2. `GLEIP_*` environment variables.
3. The `--config` file.
4. Built-in defaults.

| Flag | Environment variable | Config file key |
| --- | --- | --- |
| `--region` | `GLEIP_VALIDATOR_REGION` | `validator.region` |
| `--strict` | `GLEIP_VALIDATOR_STRICT` | `validator.strict` |
| `--model-catalog` | `GLEIP_VALIDATOR_MODEL_CATALOG` | `validator.model_catalog` |

These apply to plain `gleip validate`, not only the server. If a CI
runner has `GLEIP_VALIDATOR_REGION` set, every `validate` run on it is
region-filtered.

A config file:

```yaml
validator:
  region: us-central1
```

Unknown keys in the config file are errors. The full server layout is in
[Run the validator server](validator-server.md#config-file).

### Precedence, shown

These three runs use the file above as `cfg.yaml` and
`demo/03-multi-region.yaml`. Watch which device is marked `(other region)`.

File only, so the region is `us-central1`:

```sh
gleip validate -f demo/03-multi-region.yaml --config cfg.yaml --output table
```

```text
DEVICE                      REGION       PLATFORM  MODEL          PROFILE                             ERRORS  WARNINGS
wan-chi-01                  us-central1  iosxe     C8300-1N1S-6T  catalyst-8300-1n1s-6t (unverified)  0       0
core-ash-01 (other region)  us-east4     iosxr     ASR-9901       asr-9901 (unverified)               0       0

VALID: 2 device(s), 0 error(s), 0 warning(s)
```

The environment beats the file, so the region is `us-east4`:

```sh
GLEIP_VALIDATOR_REGION=us-east4 gleip validate -f demo/03-multi-region.yaml --config cfg.yaml --output table
```

```text
DEVICE                     REGION       PLATFORM  MODEL          PROFILE                             ERRORS  WARNINGS
wan-chi-01 (other region)  us-central1  iosxe     C8300-1N1S-6T  catalyst-8300-1n1s-6t (unverified)  0       0
core-ash-01                us-east4     iosxr     ASR-9901       asr-9901 (unverified)               0       0

VALID: 2 device(s), 0 error(s), 0 warning(s)
```

The flag beats the environment, so the region is `us-central1` again:

```sh
GLEIP_VALIDATOR_REGION=us-east4 gleip validate -f demo/03-multi-region.yaml --config cfg.yaml --region us-central1 --output table
```

```text
DEVICE                      REGION       PLATFORM  MODEL          PROFILE                             ERRORS  WARNINGS
wan-chi-01                  us-central1  iosxe     C8300-1N1S-6T  catalyst-8300-1n1s-6t (unverified)  0       0
core-ash-01 (other region)  us-east4     iosxr     ASR-9901       asr-9901 (unverified)               0       0

VALID: 2 device(s), 0 error(s), 0 warning(s)
```

## Other commands

| Command | Prints |
| --- | --- |
| `gleip rules` | Every check code, its layer, severity and meaning. Add `--output json` for JSON. |
| `gleip schema` | The JSON Schema of a ConfigSet. |
| `gleip version` | The validator and schema versions. |
