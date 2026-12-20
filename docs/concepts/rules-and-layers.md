---
title: Rules, codes and layers
---

# Rules, codes and layers

The validator checks a ConfigSet in five layers. Each finding has a stable
code such as `CV2002`. The first digit after `CV` is the layer.

| Layer | Codes | Checks | Example |
| --- | --- | --- | --- |
| 1. Schema | CV1xxx | YAML or JSON syntax, unknown fields, types, allowed values, required fields | `hostnme` instead of `hostname` (CV1002) |
| 2. Semantic | CV2xxx | Values make sense on their own: addresses, VLAN IDs, duplicates, secrets, references | VLAN 4095 (CV2002) |
| 3. Platform | CV3xxx | The OS family supports the feature, interface name and transport | VLANs on IOS XR (CV3002) |
| 4. Cross-device | CV4xxx | Devices agree with each other: unique names and addresses, both ends of a link, BGP peers | Two devices with one management address (CV4002) |
| 5. Model | CV5xxx | The hardware model supports the ports, features, scale, license and firmware | Port 52 on a 48-port switch (CV5103) |

`CV0001` means the run was cancelled before it finished.

The full list is in the [rule catalog](../reference/rules.md). The CLI prints
it with `gleip rules`.

## Layer 1 stops the rest

If the file does not parse or does not match the schema, the validator
reports layer 1 errors only. Layers 2 to 5 need a parsed file, so they do not
run. Fix layer 1 errors first. Layer 1 errors carry a line number.

## Severity

Each finding is an `error` or a `warning`.

- An error makes the report invalid.
- A warning does not, unless you pass `--strict`.

Some codes change severity. CV5xxx errors become warnings while the model
profile is unverified ([ADR-0007](../adr/0007-model-profiles-unverified-warn.md)).
CV5104 is also a warning at 80% of a scale limit.

## Codes are public API

Codes never change meaning and are never reused or renumbered. Scripts and
CI jobs can match on them safely. A rule that changes meaning gets a new code
and an ADR ([docs/adr README](../adr/README.md)).

## Your own rules

Go callers can add rules with `validate.WithRules`. A rule has a `Code()` and
a `Check()` that returns issues. Pick a prefix other than `CV` for your own
codes.
