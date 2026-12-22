---
title: Read a report
---

# Read a report

Every validation run returns one report. The CLI, the HTTP API and the gRPC
API all return the same report. Only the format differs.

## Table output

```text
DEVICE     REGION       PLATFORM  MODEL      PROFILE                         ERRORS  WARNINGS
sw-lab-02  us-central1  iosxe     C9300-48P  catalyst-9300-48p (unverified)  2       0

SEVERITY  CODE    DEVICE     PATH                                                 MESSAGE
error     CV2002  sw-lab-02  devices[0].intent.layer2.vlans[1].id                 VLAN 4095 out of range 1-4094
error     CV2004  sw-lab-02  devices[0].intent.routing.bgp.neighbors[0].password  secret must be a reference (env://, file://, vault://, gsm://), never a literal value

INVALID: 1 device(s), 2 error(s), 0 warning(s)
```

The table has three parts.

**1. Devices.** One row per device in the file.

- `DEVICE` is `target.device`. `(other region)` after the name means
  `--region` excluded it from per-device checks.
- `PROFILE` is the model profile that matched. `(unverified)` means its
  findings are warnings. Empty means no profile matched (CV5107).
- `ERRORS` and `WARNINGS` count findings for that device.

**2. Findings.** One row per finding. Only shown when there is at least one.

- `SEVERITY` is `error` or `warning`.
- `CODE` is the rule code. Look it up in the [rule catalog](../reference/rules.md).
- `DEVICE` is `-` for findings that belong to no single device, such as
  schema errors.
- `PATH` points at the field. `devices[0]` is the first device in the file,
  counting from 0. Schema errors add `(line N)`.
- `MESSAGE` says what is wrong.

**3. Verdict.** `VALID` or `INVALID`, with totals.

## JSON output

`--output json` gives the full report:

```json
{
  "valid": false,
  "strict": false,
  "schema_version": "v1",
  "validator_version": "vX.Y.Z",
  "errors": 2,
  "warnings": 0,
  "devices": [
    {
      "device": "sw-lab-02",
      "region": "us-central1",
      "platform": "iosxe",
      "model": "C9300-48P",
      "model_profile": "catalyst-9300-48p",
      "profile_verified": false,
      "in_scope": true,
      "resolved_sha256": "5fa6cb3b65cfd65c01d0a94db0f5f441c6ef9b5f7d44059bc07fa26ad15dc9d6",
      "errors": 2,
      "warnings": 0
    }
  ],
  "issues": [
    {
      "code": "CV2002",
      "severity": "error",
      "device": "sw-lab-02",
      "path": "devices[0].intent.layer2.vlans[1].id",
      "message": "VLAN 4095 out of range 1-4094"
    },
    {
      "code": "CV2004",
      "severity": "error",
      "device": "sw-lab-02",
      "path": "devices[0].intent.routing.bgp.neighbors[0].password",
      "message": "secret must be a reference (env://, file://, vault://, gsm://), never a literal value"
    }
  ]
}
```

| Field | Meaning |
| --- | --- |
| `valid` | `true` when there are no errors, and no warnings under strict. |
| `strict` | Whether warnings counted as failures. |
| `region` | The region filter. Left out when there is none. |
| `schema_version`, `validator_version` | Which schema and validator made the report. Examples on this site show the validator version as `vX.Y.Z`. |
| `errors`, `warnings` | Totals. |
| `devices[].in_scope` | `false` when `--region` excluded the device. |
| `devices[].model_profile`, `profile_verified` | The profile used, and whether its limits are cited. |
| `devices[].resolved_sha256` | Hash of the device after group merge. Same input, same hash. |
| `issues[].line`, `issues[].column` | Source position, when known (schema errors). |

`resolved_sha256` changes only when that device's resolved intent changes.
Compare it between two versions of a file to see which devices an edit
touches.

## Using the report in CI

- Check the exit code: 0 valid, 1 invalid, 3 usage or syntax error. See
  [Exit codes](../concepts/exit-codes.md).
- Add `--strict` to fail on warnings.
- Use `--results-file results.json` to keep the JSON while printing a table.
- Use `--output sarif` for tools that show static-analysis results inline.
