---
title: "Demo 03: Multi-region"
---

# Demo 03: Multi-region

One file holds a WAN router in `us-central1` and an IOS XR core router in
`us-east4`. A regional pipeline checks only its own devices with
`--region`.

## The file

`demo/03-multi-region.yaml`:

<!-- demo-file: demo/03-multi-region.yaml -->
```yaml
# Demo 03: one file, devices in two regions.
# Run: gleip validate -f demo/03-multi-region.yaml --region us-east4 --output table
apiVersion: gleipnet/v1
kind: ConfigSet
groups:
  baseline:
    services:
      ntp:
        servers:
          - address: 10.255.0.10
devices:
  - target:
      device: wan-chi-01
      region: us-central1
      site: chi
      platform: iosxe
      model: C8300-1N1S-6T
      software_version: "17.12.4"
      mgmt_address: 10.10.0.5
    use:
      - baseline
    intent:
      system:
        hostname: wan-chi-01
      interfaces:
        - name: Loopback0
          enabled: true
          ipv4:
            address: 10.254.0.5/32
  - target:
      device: core-ash-01
      region: us-east4
      site: ash
      platform: iosxr
      model: ASR-9901
      software_version: "7.11.2"
      mgmt_address: 10.30.0.1
    use:
      - baseline
    intent:
      system:
        hostname: core-ash-01
      interfaces:
        - name: Loopback0
          enabled: true
          ipv4:
            address: 10.254.1.1/32
```

## All regions

```sh
gleip validate -f demo/03-multi-region.yaml --output table
```

<!-- demo-run: validate -f demo/03-multi-region.yaml --output table | exit 0 -->
```text
DEVICE       REGION       PLATFORM  MODEL          PROFILE                             ERRORS  WARNINGS
wan-chi-01   us-central1  iosxe     C8300-1N1S-6T  catalyst-8300-1n1s-6t (unverified)  0       0
core-ash-01  us-east4     iosxr     ASR-9901       asr-9901 (unverified)               0       0

VALID: 2 device(s), 0 error(s), 0 warning(s)
```

Exit code: `0`.

## One region

```sh
gleip validate -f demo/03-multi-region.yaml --region us-east4 --output table
```

<!-- demo-run: validate -f demo/03-multi-region.yaml --region us-east4 --output table | exit 0 -->
```text
DEVICE                     REGION       PLATFORM  MODEL          PROFILE                             ERRORS  WARNINGS
wan-chi-01 (other region)  us-central1  iosxe     C8300-1N1S-6T  catalyst-8300-1n1s-6t (unverified)  0       0
core-ash-01                us-east4     iosxr     ASR-9901       asr-9901 (unverified)               0       0

VALID: 2 device(s), 0 error(s), 0 warning(s)
```

Exit code: `0`.

## What happened

- With `--region us-east4`, `wan-chi-01` is marked `(other region)`. It
  gets no per-device checks. In JSON its `in_scope` is `false`.
- It still counts for cross-device checks. If both routers had the same
  `mgmt_address`, CV4002 would still fire.
- The same `baseline` group serves both platforms. NTP means the same thing
  on IOS XE and IOS XR; the planned executor renders it per platform.

The region filter can also come from `GLEIP_VALIDATOR_REGION` or a
`--config` file. See [Validate from the CLI](../guides/validate-cli.md#precedence-shown).
Read [Regions](../concepts/regions.md) for why regions exist.

Next: [Demo 04: Invalid VLAN and secret](04-invalid-vlan.md).
