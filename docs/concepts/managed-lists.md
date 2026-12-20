---
title: Managed lists
---

# Managed lists

Some lists in the intent are **managed lists**: interfaces, VLANs, static
routes, BGP neighbors, NTP servers, local users and others. The
[glossary](../reference/glossary.md) marks which ones. A managed list says
whether Gleipnet may remove items that are on the device but not in the file.

## Two modes today

| Mode | Meaning |
| --- | --- |
| `merge` (default) | Change only the listed items. Leave other items on the device alone. |
| `full` | The device holds exactly the listed items. Unlisted items are removed. |

Write a plain list for `merge`:

```yaml
interfaces:
  - name: GigabitEthernet1/0/1
    access_vlan: 10
```

Write an object with `managed` and `items` to choose the mode:

```yaml
layer2:
  vlans:
    managed: full
    items:
      - id: 10
        name: USERS
      - id: 99
        name: MGMT
```

The object accepts only those two keys. Any other key is an error.

## Choosing a mode

- Use `merge` for things you share with other tools or people, such as local
  user accounts. The mock estate in the repo uses `merge` for `aaa.users` so
  Gleipnet never deletes an account it does not list.
- Use `full` for things Gleipnet should own completely, such as NTP servers
  or VLANs on an access switch. Stale items then go away.
- `intent.scope: full` makes the whole device equal the file. It warns
  (CV2010) when management access is missing. See
  [The ConfigSet](configset.md#scope-of-an-intent).

The planned executor and drift guard compute removals from these modes. The
validator checks the syntax and the items today. Nothing is removed from a
device yet, because no executor exists.

## Groups and managed lists

A group's `managed: full` carries over when a device gives a plain list. See
[Groups and merge order](groups.md#managed-list-mode-carries-over).

## Proposed: more modes

[ADR-0021](../adr/0021-list-ownership-modes.md) proposes `managed: replace`,
a per-item `absent: true` to remove one item, and `own: leaves|all` for
sections that are not lists. It is **Proposed**, not built. The validator
rejects these keys today.
