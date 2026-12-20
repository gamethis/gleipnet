---
title: Groups and merge order
---

# Groups and merge order

Groups let you write shared settings once. A group is a named block of
intent under `groups:`. A device pulls groups in with its `use:` list. This
serves goal 6, scale ([ADR-0012](../adr/0012-project-goals.md)): a thousand
devices can share one baseline.

Groups are never pushed on their own. They only matter through `use:`.

## Merge order

The validator resolves each device the same way (`spec.Resolve`):

1. Start with an empty intent.
2. Merge each group in `use:`, in the order listed.
3. Merge the device's own `intent:` last.

Later sources win. So the device's own intent always wins over its groups,
and a later group wins over an earlier one.

## How two sources merge

- **Maps** (sections such as `services`, `snmp`, `system`) merge key by key.
  A key set only in the earlier source stays.
- **Lists** are replaced whole. A later list does not add to an earlier one.
  It takes its place.
- **Scalar values** (strings, numbers, booleans) are replaced.

Example. The group sets two SNMP keys. The device sets one:

```yaml
groups:
  baseline:
    services:
      snmp:
        contact: "netops@example.com"
        location: "unknown"
devices:
  - target:
      # ...
    use:
      - baseline
    intent:
      services:
        snmp:
          location: "DC1, Row 5"
```

The resolved device has `contact: "netops@example.com"` (from the group) and
`location: "DC1, Row 5"` (from the device). This is an explanation of the
merge, not program output.

## Lists replace, they do not append

If a group lists NTP servers A and B, and a device lists server C, the device
ends up with only C. To add to a shared list, repeat the full list on the
device, or move the extra item into a second group that lists all of them.

## Managed-list mode carries over

A [managed list](managed-lists.md) written as `{managed: full, items: [...]}`
is a map with two keys. A plain list on the device only sets `items`. So if a
group says `managed: full` and the device gives a plain list, the device's
items replace the group's items, and `managed: full` stays.

This was checked by comparing hashes. A group with
`vlans: {managed: full, items: [{id: 10, name: A}]}` and a device with
`vlans: [{id: 20, name: B}]` resolves to the same `resolved_sha256` as a
device with `vlans: {managed: full, items: [{id: 20, name: B}]}` and no
group. A device with only the plain list and no group gives a different hash.

To be sure of the mode, write it on the device too.

## Undefined groups

A `use:` entry that names a group the file does not define is an error
(CV2006). That device is not resolved, so no other per-device check runs on
it.

## Try it

[Demo 02](../demos/02-groups.md) runs a file with two groups and two devices.
The [Use groups](../guides/use-groups.md) guide shows how to lay groups out.
