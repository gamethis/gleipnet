---
title: Fix common errors
---

# Fix common errors

Each section shows a real message from `gleip validate`, what causes it,
and the fix. The messages come from running the files in
`testdata/configs/invalid/` and `demo/` in the repo. Fix layer 1 (CV1xxx)
errors first: until the file parses, no other check runs.

## CV1001: syntax error

```text
error     CV1001  -       $ (line 2)  did not find expected node content
```

The YAML or JSON does not parse. Look at the line given and the line before
it. Common causes are an unclosed `[` or `{`, a tab used for indent, or a
missing space after `:`. The exit code is 3.

## CV1002: unknown field

```text
error     CV1002  -       devices[0].intent.system.hostnme (line 15)  unknown field "hostnme"; did you mean "hostname"?
```

A key is not in the schema. Usually it is a typo, and the message suggests
the right name. Check the field in the [glossary](../reference/glossary.md).

## CV1005: required field missing

```text
error     CV1005  -       devices[0].target.region (line 6)  required field "region" is missing
```

Every `target` needs `device`, `region`, `platform`, `model`,
`software_version` and `mgmt_address`. Add the missing one.

## CV2002: VLAN out of range

```text
error     CV2002  r1      devices[0].intent.layer2.vlans[0].id  VLAN 4095 out of range 1-4094
```

VLAN IDs must be 1 to 4094. Pick another ID.

## CV2003: duplicate entry

```text
error     CV2003  r1      devices[0].intent.interfaces[1]  duplicate name "GigabitEthernet1/0/1" (first at intent.interfaces[0])
```

A list has two items with the same key. Merge the two entries into one.

## CV2004: secret given as a literal

```text
error     CV2004  r1      devices[0].intent.routing.bgp.neighbors[0].password  secret must be a reference (env://, file://, vault://, gsm://), never a literal value
```

Replace the value with a reference, for example
`password: "vault://kv/network/bgp/isp-a#md5"`. Then remove the literal from
your version history. See [Secrets and TLS](../concepts/secrets-and-tls.md).

## CV2007: switchport and routed settings on one interface

```text
error     CV2007  r1      devices[0].intent.interfaces[0]  interface GigabitEthernet1/0/1 mixes switchport settings (mode/VLANs) with routed settings (IP address or mode routed)
```

An interface is either a switch port (`mode: access` or `trunk`, VLANs) or a
routed port (`ipv4`, `mode: routed`). Remove one set. For a layer 3 address
on a VLAN, use an SVI such as `Vlan99`.

## CV3001: controller-mode device

```text
error     CV3001  r1      devices[0].target.mode  controller-mode devices are configured only through SD-WAN Manager; Gleipnet manages autonomous mode only
```

Gleipnet does not manage devices a controller owns
([ADR-0011](../adr/0011-controller-platforms-out-of-scope.md)). Remove the
device from the file, or set `mode: autonomous` if the device really runs on
its own.

## CV3002: feature not on this platform

```text
error     CV3002  r1      devices[0].intent.native.nxapi  native.nxapi is not available on iosxe (available on: nxos)
```

```text
error     CV3002  r1      devices[0].intent.layer2.vlans  layer2.vlans is not available on iosxr (available on: iosxe, nxos, ios)
warning   CV5101  r1      devices[0].intent.layer2.vlans  ASR-9901 cannot run layer2.vlans (profile lists layer2 as unsupported) (model profile asr-9901 not yet verified against its datasheet)
```

The section does not exist on that OS family. The message lists where it
does exist. Check `target.platform` first: a wrong platform causes many of
these at once. The second example also shows a layer 5 warning for the same
path.

## CV5103: port does not exist on this model

```text
warning   CV5103  sw-lab-03  devices[0].intent.interfaces[0].name  C9300-48P has no port GigabitEthernet1/0/52 (model profile catalyst-9300-48p not yet verified against its datasheet)
```

The model profile has no port by that name. Check the port number and
`target.model`. It is a warning while the profile is unverified. Under
`--strict` it fails the run.

## CV2011: raw CLI

```text
warning   CV2011  sw-lab-03  devices[0].intent.native.cli  raw CLI lines are compared against running-config text; idempotency is best-effort
```

`intent.native.cli` works, but Gleipnet cannot promise to apply it the same
way twice. Move the setting to a typed field if the schema has one. Search
the [glossary](../reference/glossary.md) for it.

## Still stuck

Run `gleip rules` for every code and its meaning, or see the
[rule catalog](../reference/rules.md).
