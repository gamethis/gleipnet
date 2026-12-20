---
title: "Demo 04: Invalid VLAN and secret"
---

# Demo 04: Invalid VLAN and secret

A switch config with two mistakes: VLAN 4095, and a BGP password written as
plain text.

## The file

`demo/04-invalid-vlan.yaml`:

<!-- demo-file: demo/04-invalid-vlan.yaml -->
```yaml
# Demo 04: a config with mistakes the validator catches.
# Run: gleip validate -f demo/04-invalid-vlan.yaml --output table
apiVersion: gleipnet/v1
kind: ConfigSet
devices:
  - target:
      device: sw-lab-02
      region: us-central1
      platform: iosxe
      model: C9300-48P
      software_version: "17.12.4"
      mgmt_address: 10.0.0.12
    intent:
      system:
        hostname: sw-lab-02
      layer2:
        vlans:
          - id: 10
            name: USERS
          - id: 4095         # CV2002: out of range 1-4094
            name: BAD
      interfaces:
        - name: GigabitEthernet1/0/2
          enabled: true
          mode: access
          access_vlan: 10
      routing:
        bgp:
          asn: 65000
          neighbors:
            - address: 192.0.2.1
              remote_as: 65001
              password: "Sup3rSecret"     # CV2004: secrets must be references
```

## Table output

```sh
gleip validate -f demo/04-invalid-vlan.yaml --output table
```

<!-- demo-run: validate -f demo/04-invalid-vlan.yaml --output table | exit 1 -->
```text
DEVICE     REGION       PLATFORM  MODEL      PROFILE                         ERRORS  WARNINGS
sw-lab-02  us-central1  iosxe     C9300-48P  catalyst-9300-48p (unverified)  2       0

SEVERITY  CODE    DEVICE     PATH                                                 MESSAGE
error     CV2002  sw-lab-02  devices[0].intent.layer2.vlans[1].id                 VLAN 4095 out of range 1-4094
error     CV2004  sw-lab-02  devices[0].intent.routing.bgp.neighbors[0].password  secret must be a reference (env://, file://, vault://, gsm://), never a literal value

INVALID: 1 device(s), 2 error(s), 0 warning(s)
```

Exit code: `1`.

## JSON output

```sh
gleip validate -f demo/04-invalid-vlan.yaml --output json
```

<!-- demo-run: validate -f demo/04-invalid-vlan.yaml --output json | exit 1 -->
```json
{
  "valid": false,
  "strict": false,
  "schema_version": "v1",
  "validator_version": "v0.1.0-dev",
  "errors": 2,
  "warnings": 0,
  "devices": [
    {
      "device": "sw-lab-02",
      "region": "us-central1",
      "platform": "iosxe",
      "model": "C9300-48P",
      "software_version": "17.12.4",
      "model_profile": "catalyst-9300-48p",
      "profile_verified": false,
      "in_scope": true,
      "resolved_sha256": "69d96d97f9d51801da516acd5611021f8420ac61cd58ca517192d08a7d511186",
      "errors": 2,
      "warnings": 0
    }
  ],
  "issues": [
    {
      "code": "CV2002",
      "severity": "error",
      "device": "sw-lab-02",
      "path": "devices[0].intent.layer2.vlans[1].id",
      "message": "VLAN 4095 out of range 1-4094"
    },
    {
      "code": "CV2004",
      "severity": "error",
      "device": "sw-lab-02",
      "path": "devices[0].intent.routing.bgp.neighbors[0].password",
      "message": "secret must be a reference (env://, file://, vault://, gsm://), never a literal value"
    }
  ]
}
```

Exit code: `1`.

## What happened

- `vlans[1]` is the second VLAN, counting from 0. The path points straight
  at the bad `id`.
- The report never echoes the literal password. It names the field only.
- Both findings are errors, so the file is invalid and the exit code is 1.

## The fix

Change the VLAN ID to one in range, for example `{id: 40, name: GUEST}`.
Replace the password with a reference, for example
`password: "vault://kv/network/bgp/peer-192-0-2-1#md5"`. More fixes are in
[Fix common errors](../guides/fix-common-errors.md).

Next: [Demo 05: Warnings and strict](05-warnings-strict.md).
