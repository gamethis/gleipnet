---
title: Write your first ConfigSet
---

# Write your first ConfigSet

This guide builds a file for one Catalyst 9300 access switch, then validates
it. The finished file is `demo/01-single-switch.yaml` in the repo.

## 1. Start the document

Every file starts with the schema version and kind:

```yaml
apiVersion: gleipnet/v1
kind: ConfigSet
devices:
```

## 2. Describe the device

Add a device with its `target`. These five fields are required:

```yaml
devices:
  - target:
      device: sw-lab-01            # unique name, used as the key in results
      region: us-central1          # which regional worker owns it
      platform: iosxe              # iosxe, nxos, iosxr, ios or frr
      model: C9300-48P             # picks the model profile
      mgmt_address: 10.0.0.11      # how Gleipnet reaches the device
```

`site`, `role`, `license`, `serial` and `software_version` are optional.
Leave `software_version` out: the executor reads the version from the
device. Set it, quoted, only to refuse a device that runs another version. See the
[glossary](../reference/glossary.md) for every `Target` field.

## 3. Add intent

Under the device, add `intent`. Describe the result you want:

```yaml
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

Plain lists like these are [managed lists](../concepts/managed-lists.md) in
`merge` mode. Items not listed would be left alone on the device.

## 4. Validate

```sh
gleip validate -f demo/01-single-switch.yaml --output table
```

```text
DEVICE     REGION       PLATFORM  MODEL      PROFILE                         ERRORS  WARNINGS
sw-lab-01  us-central1  iosxe     C9300-48P  catalyst-9300-48p (unverified)  0       0

VALID: 1 device(s), 0 error(s), 0 warning(s)
```

Exit code 0. The file is valid. The profile is `(unverified)`, so any model
limit findings would be warnings. See
[Model profiles](../concepts/model-profiles.md).

## Next

- Share settings across devices: [Use groups](use-groups.md).
- See what a broken file looks like: [Demo 04](../demos/04-invalid-vlan.md).
