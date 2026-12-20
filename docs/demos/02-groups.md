---
title: "Demo 02: Groups"
---

# Demo 02: Groups

Two switches share a `baseline` group and a `site-dc1` group. The second
switch overrides one value.

## The file

`demo/02-groups.yaml`:

<!-- demo-file: demo/02-groups.yaml -->
```yaml
# Demo 02: shared settings in groups, merged into each device.
# Run: gleip validate -f demo/02-groups.yaml --output table
apiVersion: gleipnet/v1
kind: ConfigSet
groups:
  baseline:                       # every device uses this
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
  site-dc1:                       # site-specific values
    services:
      snmp:
        location: "DC1, Row 4"
devices:
  - target:
      device: sw-dc1-01
      region: us-central1
      site: dc1
      platform: iosxe
      model: C9300-48P
      software_version: "17.12.4"
      mgmt_address: 10.10.0.21
    use:     # baseline first, then site-dc1 wins
      - baseline
      - site-dc1
    intent:
      system:
        hostname: sw-dc1-01
  - target:
      device: sw-dc1-02
      region: us-central1
      site: dc1
      platform: iosxe
      model: C9300-48P
      software_version: "17.12.4"
      mgmt_address: 10.10.0.22
    use:
      - baseline
      - site-dc1
    intent:
      system:
        hostname: sw-dc1-02
      services:
        snmp:   # the device's own intent wins last
          location: "DC1, Row 5"
```

## Run it

```sh
gleip validate -f demo/02-groups.yaml --output table
```

<!-- demo-run: validate -f demo/02-groups.yaml --output table | exit 0 -->
```text
DEVICE     REGION       PLATFORM  MODEL      PROFILE                         ERRORS  WARNINGS
sw-dc1-01  us-central1  iosxe     C9300-48P  catalyst-9300-48p (unverified)  0       0
sw-dc1-02  us-central1  iosxe     C9300-48P  catalyst-9300-48p (unverified)  0       0

VALID: 2 device(s), 0 error(s), 0 warning(s)
```

Exit code: `0`.

## What the merge gives

The report does not print the merged intent. This is what the merge rules
produce (explanation, not program output):

| Setting | sw-dc1-01 | sw-dc1-02 | Comes from |
| --- | --- | --- | --- |
| NTP servers | 10.255.0.10, 10.255.0.11 | 10.255.0.10, 10.255.0.11 | `baseline` |
| SNMP contact | netops@example.com | netops@example.com | `baseline` |
| SNMP location | DC1, Row 4 | DC1, Row 5 | `site-dc1`; device for sw-dc1-02 |
| User `netadmin` | yes | yes | `baseline` |
| Hostname | sw-dc1-01 | sw-dc1-02 | device |

The `snmp` map merged key by key, so `contact` survived when `location`
was replaced. See [Groups and merge order](../concepts/groups.md).

The secret is the reference `env://NETADMIN_SECRET`, so CV2004 does not
fire. Each device's `resolved_sha256` in `--output json` differs, because
the resolved intents differ.

Next: [Demo 03: Multi-region](03-multi-region.md).
