---
title: Model profiles and limits
---

# Model profiles and limits

A config can be valid YAML and valid for its platform, but still ask for
something the hardware cannot do. A model profile describes one hardware
model. The validator uses it for layer 5 checks (CV5xxx).

## Matching a profile

The validator looks up a profile by `target.model` (case does not matter)
and `target.platform`. Both must match. If no profile matches, it reports
CV5107 as a warning and runs only the platform checks.

The built-in profiles ship with each platform's plugin (ADR-0056). A
build holds only the profiles of the platforms it registers:

| File | Model | Platform |
| --- | --- | --- |
| `plugins/cisco/iosxe/models/c9300.yaml` | C9300-48P | iosxe |
| `plugins/cisco/iosxe/models/c8300.yaml` | C8300-1N1S-6T | iosxe |
| `plugins/cisco/ios/models/c2960x.yaml` | WS-C2960X-24PS-L | ios |
| `plugins/cisco/nxos/models/n9k-93180yc-fx3.yaml` | N9K-C93180YC-FX3 | nxos |
| `plugins/cisco/iosxr/models/asr9901.yaml` | ASR-9901 | iosxr |
| `plugins/frr/models/frr-10.yaml` | frr | frr |

A plugin's profile must name that plugin's platform, or the catalog fails
with CV5108.

## What a profile checks

| Check | Code | Example |
| --- | --- | --- |
| Unsupported feature | CV5101 | VLANs on an ASR 9901 |
| Firmware | CV5102 | A release not in the supported list, or below a feature's minimum. With no `software_version`, a feature no supported train has is an error; one only some trains have is a warning |
| Port exists | CV5103 | `GigabitEthernet1/0/52` on a 48-port switch |
| Scale | CV5104 | More VLANs than the model supports |
| License | CV5105 | A feature the device's license tier does not include |
| PoE budget | CV5106 | Requested PoE watts above the model's budget |

Port patterns use numeric ranges, for example
`GigabitEthernet{1-8}/0/{1-48}`. Logical interfaces such as `Vlan99`,
`Loopback0` and `Port-channel1` are not checked against ports.

A feature name covers everything under it. If a profile lists `vpn` as
unsupported, `vpn.ipsec` is unsupported too.

## Smart limits

Scale checks count objects in the resolved intent: VLANs, interfaces, SVIs,
port-channels, tunnels, VRFs, static routes (all, and IPv4 and IPv6
separately), OSPF processes, BGP neighbors, ACLs, ACL entries, local users
and stack members. The profile's `scale` keys are `vlans`, `interfaces`,
`svis`, `port_channels`, `tunnels`, `vrfs`, `static_routes`,
`static_routes_ipv4`, `static_routes_ipv6`, `ospf_processes`,
`bgp_neighbors`, `acls`, `acl_entries`, `local_users` and `stack_members`.

- Above the limit: CV5104 at the profile's severity.
- At 80% of the limit or more: CV5104 as a warning, so you see the edge
  before you reach it.

For a stack, the PoE budget is multiplied by the number of stack members.

## Unverified profiles warn

A profile with `verified: false` has numbers that are not all checked
against a cited vendor source. Of the built-in profiles, `frr-10.yaml` and
`n9k-93180yc-fx3.yaml` are verified. The other Cisco profiles cite their
sources but stay unverified: each says in its file what is still unsourced
or disputed between Cisco documents. While a profile is unverified, all
its CV5xxx findings are **warnings**, not errors
([ADR-0007](../adr/0007-model-profiles-unverified-warn.md)). The table output
marks the profile `(unverified)`.

A profile becomes `verified: true` only with a `source.url` and a
`source.checked` date. Shipping made-up limits as errors would reject valid
configs.

Use `--strict` if you want warnings to fail the run. See
[Demo 05](../demos/05-warnings-strict.md).

## Your own profiles

Pass `--model-catalog DIR` to use the `*.yaml` files in `DIR` instead of the
built-in profiles. A bad profile file is CV5108. Go callers use
`validate.WithModelCatalog`. `GET /v1/models` on the validator server lists
the profiles in use.
