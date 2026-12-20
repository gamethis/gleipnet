---
title: "Demo 06: Schema errors"
---

# Demo 06: Schema errors

Layer 1 checks the file against the schema before anything else. Unknown
keys and missing required fields are errors, with the line they are on.

## The file

`demo/06-schema-errors.yaml`:

<!-- demo-file: demo/06-schema-errors.yaml -->
```yaml
# Demo 06: schema (layer 1) errors: a typo and a missing required field.
# Run: gleip validate -f demo/06-schema-errors.yaml --output table
apiVersion: gleipnet/v1
kind: ConfigSet
devices:
  - target:
      device: sw-lab-04
      region: us-central1
      platform: iosxe
      model: C9300-48P
      software_version: "17.12.4"
      # mgmt_address is missing: CV1005
    intent:
      system:
        hostnme: sw-lab-04                # CV1002: unknown field (typo of hostname)
```

## Run it

```sh
gleip validate -f demo/06-schema-errors.yaml --output table
```

<!-- demo-run: validate -f demo/06-schema-errors.yaml --output table | exit 1 -->
```text
DEVICE  REGION  PLATFORM  MODEL  PROFILE  ERRORS  WARNINGS

SEVERITY  CODE    DEVICE  PATH                                        MESSAGE
error     CV1002  -       devices[0].intent.system.hostnme (line 15)  unknown field "hostnme"; did you mean "hostname"?
error     CV1005  -       devices[0].target.mgmt_address (line 7)     required field "mgmt_address" is missing

INVALID: 0 device(s), 2 error(s), 0 warning(s)
```

Exit code: `1`.

## What happened

- `CV1002`: `hostnme` is not a field. The validator suggests the closest
  field name. Unknown keys are always errors, so a typo never silently
  drops a setting.
- `CV1005`: `target.mgmt_address` is required. Without it no executor could
  reach the device.
- The device table is empty: a device whose file does not match the schema
  is not checked further, so later layers do not report noise.

A file that is not valid YAML at all fails with `CV1001` and exit code `3`
(usage or parse error) instead of `1`. See [exit codes](../concepts/exit-codes.md).

Next: [Demo 07: Validator server](07-validator-server.md).
