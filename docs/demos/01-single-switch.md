---
title: "Demo 01: Single switch"
---

# Demo 01: Single switch

One Catalyst 9300 access switch with two VLANs, an access port, a
management SVI and a default route.

## The file

`demo/01-single-switch.yaml`:

<!-- demo-file: demo/01-single-switch.yaml -->
```yaml
# Demo 01: one Catalyst 9300 access switch.
# Run: gleip validate -f demo/01-single-switch.yaml --output table
apiVersion: gleipnet/v1
kind: ConfigSet
devices:
  - target:
      device: sw-lab-01
      region: us-central1
      site: lab
      platform: iosxe
      model: C9300-48P
      software_version: "17.12.4"
      mgmt_address: 10.0.0.11
    intent:
      system:
        hostname: sw-lab-01
      layer2:
        vlans:
          - id: 10
            name: USERS
          - id: 99
            name: MGMT
      interfaces:
        - name: GigabitEthernet1/0/1
          description: "Desk 1"
          enabled: true
          mode: access
          access_vlan: 10
        - name: Vlan99
          description: "Management SVI"
          enabled: true
          ipv4:
            address: 10.0.0.11/24
      routing:
        static_routes:
          - prefix: 0.0.0.0/0
            next_hop: 10.0.0.1
            name: DEFAULT
```

## Run it

```sh
gleip validate -f demo/01-single-switch.yaml --output table
```

<!-- demo-run: validate -f demo/01-single-switch.yaml --output table | exit 0 -->
```text
DEVICE     REGION       PLATFORM  MODEL      PROFILE                         ERRORS  WARNINGS
sw-lab-01  us-central1  iosxe     C9300-48P  catalyst-9300-48p (unverified)  0       0

VALID: 1 device(s), 0 error(s), 0 warning(s)
```

Exit code: `0`.

## What happened

- The file parsed and matched the schema (layer 1).
- VLAN IDs, the address and the route are well formed (layer 2).
- VLANs, access ports and SVIs exist on `iosxe` (layer 3).
- There is one device, so nothing can clash (layer 4).
- `C9300-48P` matched the `catalyst-9300-48p` profile, and
  `GigabitEthernet1/0/1` is a port on it (layer 5). The profile is
  unverified, so any finding here would have been a warning.

No findings, so the findings table is not printed.

Next: [Demo 02: Groups](02-groups.md).
