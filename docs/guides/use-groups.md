---
title: Use groups
---

# Use groups

Groups hold settings that many devices share. Write them once under
`groups:` and pull them in with `use:`. Read
[Groups and merge order](../concepts/groups.md) for the exact rules.

## A common layout

Use layers from broad to narrow:

1. A **baseline** group for every device: NTP, syslog, SNMP contact, admin
   users.
2. A **site** group per site: SNMP location, local servers.
3. Optionally a **role** group: settings for all access switches, all WAN
   routers.
4. The device's own `intent:` for what is unique to it.

List them in that order in `use:`. Later entries win, and the device's own
intent wins last.

```yaml
groups:
  baseline:
    services:
      ntp:
        servers:
          - address: 10.255.0.10
            prefer: true
          - address: 10.255.0.11
      snmp:
        contact: "netops@example.com"
        location: "unknown"
    aaa:
      users:
        managed: merge            # never delete accounts not listed
        items:
          - name: netadmin
            privilege: 15
            secret: "env://NETADMIN_SECRET"
  site-dc1:
    services:
      snmp:
        location: "DC1, Row 4"

devices:
  - target:
      device: sw-dc1-01
      # ...
    use:
      - baseline
      - site-dc1
    intent:
      system:
        hostname: sw-dc1-01
```

`sw-dc1-01` gets the baseline NTP servers, the admin user, the baseline SNMP
contact, and the `site-dc1` SNMP location.

## Rules of thumb

- **Maps merge, lists replace.** A device that lists one NTP server loses
  the group's two. Put the whole list where it belongs.
- **Write the mode where it matters.** A group's `managed: full` carries
  over to a device that gives a plain list. Write `managed:` on the device if
  you need to be sure.
- **Keep secrets as references** in groups too. A literal is CV2004 on every
  device that uses the group.
- **Name groups after what they are**, such as `baseline`, `site-dc1` or
  `role-access`. The name never reaches a device.
- **Check the hash.** Each device's `resolved_sha256` in the JSON report
  changes only when its resolved intent changes. Use it to see which devices
  a group edit touches.

## Validate

```sh
gleip validate -f demo/02-groups.yaml --output table
```

A `use:` entry that names a missing group is CV2006. See
[Demo 02](../demos/02-groups.md) for the full file and output.
