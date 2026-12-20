---
title: "Demo 05: Warnings and strict"
---

# Demo 05: Warnings and strict

Warnings do not fail a run by default. `--strict` turns every warning into a
failure, for pipelines that must be clean.

## The file

`demo/05-warnings-strict.yaml`:

<!-- demo-file: demo/05-warnings-strict.yaml -->
```yaml
# Demo 05: warnings pass by default and fail under --strict.
# Run: gleip validate -f demo/05-warnings-strict.yaml --output table
#      gleip validate -f demo/05-warnings-strict.yaml --strict --output table
apiVersion: gleipnet/v1
kind: ConfigSet
devices:
  - target:
      device: sw-lab-03
      region: us-central1
      platform: iosxe
      model: C9300-48P
      software_version: "17.12.4"
      mgmt_address: 10.0.0.13
    intent:
      system:
        hostname: sw-lab-03
      interfaces:
        - name: GigabitEthernet1/0/52     # CV5103: the C9300-48P has ports 1-48
          enabled: true
      native:
        cli:                              # CV2011: raw CLI is best-effort
          - "ip dhcp snooping"
```

## Run it

```sh
gleip validate -f demo/05-warnings-strict.yaml --output table
```

<!-- demo-run: validate -f demo/05-warnings-strict.yaml --output table | exit 0 -->
```text
DEVICE     REGION       PLATFORM  MODEL      PROFILE                         ERRORS  WARNINGS
sw-lab-03  us-central1  iosxe     C9300-48P  catalyst-9300-48p (unverified)  0       2

SEVERITY  CODE    DEVICE     PATH                                  MESSAGE
warning   CV5103  sw-lab-03  devices[0].intent.interfaces[0].name  C9300-48P has no port GigabitEthernet1/0/52 (model profile catalyst-9300-48p not yet verified against its datasheet)
warning   CV2011  sw-lab-03  devices[0].intent.native.cli          raw CLI lines are compared against running-config text; idempotency is best-effort

VALID: 1 device(s), 0 error(s), 2 warning(s)
```

Exit code: `0`. The report is valid, with two warnings.

## Run it strict

```sh
gleip validate -f demo/05-warnings-strict.yaml --strict --output table
```

<!-- demo-run: validate -f demo/05-warnings-strict.yaml --strict --output table | exit 1 -->
```text
DEVICE     REGION       PLATFORM  MODEL      PROFILE                         ERRORS  WARNINGS
sw-lab-03  us-central1  iosxe     C9300-48P  catalyst-9300-48p (unverified)  0       2

SEVERITY  CODE    DEVICE     PATH                                  MESSAGE
warning   CV5103  sw-lab-03  devices[0].intent.interfaces[0].name  C9300-48P has no port GigabitEthernet1/0/52 (model profile catalyst-9300-48p not yet verified against its datasheet)
warning   CV2011  sw-lab-03  devices[0].intent.native.cli          raw CLI lines are compared against running-config text; idempotency is best-effort

INVALID: 1 device(s), 0 error(s), 2 warning(s)
```

Exit code: `1`. The findings are the same; only the verdict changes.

## What happened

- `CV5103`: the `C9300-48P` profile has ports 1 to 48, so
  `GigabitEthernet1/0/52` does not exist on it. It is a warning, not an
  error, because the profile is not yet verified against Cisco's datasheet.
  Once a profile is verified, a missing port is an error.
- `CV2011`: raw CLI lines in `native.cli` are compared as text against the
  running config, so idempotency is best-effort. It is always a warning.

See [model profiles](../concepts/model-profiles.md) and
[rules and layers](../concepts/rules-and-layers.md).

Next: [Demo 06: Schema errors](06-schema-errors.md).
