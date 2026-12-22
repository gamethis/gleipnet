---
title: The ConfigSet
---

# The ConfigSet

A ConfigSet is one YAML or JSON document. It describes many devices at once.
It is the only input format Gleipnet has
([ADR-0012](../adr/0012-project-goals.md), goal 5: simplicity).

## Shape

```yaml
apiVersion: gleipnet/v1      # required; unknown versions are rejected (CV1006)
kind: ConfigSet              # required
metadata:
  labels:                    # optional; echoed back, never validated or pushed
    change_ref: "upstream-1234"
groups:                      # optional; named blocks of shared intent
  baseline:
    services:
      ntp:
        servers:
          - address: 10.255.0.10
devices:                     # required; one entry per device
  - target:                  # who the device is
      device: sw-lab-01
      region: us-central1
      platform: iosxe
      model: C9300-48P
      mgmt_address: 10.0.0.11
    use:                     # groups to merge in, in order
      - baseline
    intent:                  # what the device should look like
      system:
        hostname: sw-lab-01
```

## The parts of a device

- **`target`** says which device this is and what hardware it is. The
  required fields are `device`, `region`, `platform`, `model` and
  `mgmt_address`. `device` must be unique across the whole file, in every
  region (CV4001). `software_version` is optional: the executor reads the
  real version from the device ([ADR-0053](../adr/0053-software-version-detected-not-declared.md)).
  Set it only to assert a version; a device running another one is refused.
- **`use`** lists group names. Their intent is merged in, in the order listed.
  See [Groups and merge order](groups.md).
- **`intent`** is the desired configuration in vendor-neutral terms. Sections
  include `system`, `management`, `aaa`, `layer2`, `interfaces`, `routing`,
  `security`, `services`, `qos` and `native`. Every section is optional.
- **`facts`** is device state read back by the planned poller. It is never
  pushed and does not count toward the device hash.
- **`firmware`** is an optional software upgrade or downgrade request.

`platform` is one of `iosxe`, `nxos`, `iosxr`, `ios` or `frr`. Its plugin
(ADR-0056) supplies the platform rules, the model profiles and the transports
that apply. A platform whose plugin is not in the build fails with CV3007.

## Intent, not commands

You write what you want, not how to get it. For example, a VLAN is
`{id: 10, name: USERS}`. The planned executor turns that into the right
commands or API calls for each platform.

When the schema does not model a setting yet, `intent.native` is an escape
hatch. It takes raw CLI lines, YANG payloads or NX-API payloads. Raw CLI gets
a warning (CV2011), because Gleipnet cannot promise to apply it the same way
twice.

## Scope of an intent

`intent.scope` sets how much of the device the intent owns:

- `merge` (the default) changes only what the file declares. Everything else
  on the device stays.
- `full` makes the device equal the file. Anything not in the file is removed.
  The validator warns (CV2010) when a `full` intent has no management access
  settings, because applying it could lock you out.

## The resolved hash

After groups are merged, each device has a resolved intent. The validator
reports a SHA-256 hash of it as `resolved_sha256`. The hash covers `target`,
`firmware` and the resolved intent, written as canonical JSON. It does not
cover `facts`. The same input always gives the same hash. The planned
executor uses it to skip devices that did not change
([ADR-0004](../adr/0004-region-bound-apply-on-change.md)).

## Where every field is described

The [glossary](../reference/glossary.md) lists every message, field and
allowed value, generated from the schema source.
