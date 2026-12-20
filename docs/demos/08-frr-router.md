---
title: "Demo 08: FRR router"
---

# Demo 08: FRR router

FRR is the routing suite on a Linux host. Gleipnet manages only its routing
configuration ([ADR-0046](../adr/0046-frr-platform.md)). The Linux host owns
interfaces, users, SSH, NTP and the firewall.

This file has two FRR devices. The first is valid. The second makes three
mistakes that are easy to carry over from a Cisco config.

## The file

`demo/08-frr-router.yaml`:

<!-- demo-file: demo/08-frr-router.yaml -->
```yaml
# Demo 08: FRR routers on Linux hosts (ADR-0046).
# Run: gleip validate -f demo/08-frr-router.yaml --output table
apiVersion: gleipnet/v1
kind: ConfigSet
devices:
  # A valid FRR edge router: BGP, OSPF, BFD and a prefix list.
  - target:
      device: frr-edge-01
      region: us-central1
      platform: frr
      model: frr
      software_version: "10.2.1"
      mgmt_address: 10.50.0.1
      transport_preference:
        - vtysh
    intent:
      system:
        hostname: frr-edge-01
      interfaces:
        - name: lo
          ipv4:
            address: 10.255.50.1/32
        - name: eth1
          description: "Uplink to core"
          ipv4:
            address: 10.50.1.1/31
          ospf:
            process: 1
            area: 0
            network_type: point-to-point
          bfd:
            interval_ms: 300
            min_rx_ms: 300
            multiplier: 3
      routing:
        ospf:
          - process: 1
            router_id: 10.255.50.1
            areas:
              - id: 0
        bgp:
          asn: 65050
          router_id: 10.255.50.1
          neighbors:
            - address: 10.50.1.0
              remote_as: 65000
              description: "core"
              bfd: true
          address_families:
            - afi: ipv4-unicast
              networks:
                - 10.255.50.1/32
              neighbors:
                - address: 10.50.1.0
                  activate: true
                  prefix_list_out: LOOPBACKS
        policy:
          prefix_lists:
            - name: LOOPBACKS
              entries:
                - seq: 10
                  action: permit
                  prefix: 10.255.0.0/16
                  ge: 32

  # Three mistakes on an FRR host.
  - target:
      device: frr-edge-02
      region: us-central1
      platform: frr
      model: frr
      software_version: "10.2.1"
      mgmt_address: 10.50.0.2
      transport_preference:   # CV3005: FRR uses vtysh
        - sshcli
    intent:
      system:
        hostname: frr-edge-02
      services:
        ntp:                            # CV3002: the Linux host owns NTP
          servers:
            - address: 10.255.0.10
      interfaces:
        - name: GigabitEthernet0/0/1    # CV3003: not a Linux interface name
          ipv4:
            address: 10.50.2.1/31
```

## Table output

```sh
gleip validate -f demo/08-frr-router.yaml --output table
```

<!-- demo-run: validate -f demo/08-frr-router.yaml --output table | exit 1 -->
```text
DEVICE       REGION       PLATFORM  MODEL  PROFILE  ERRORS  WARNINGS
frr-edge-01  us-central1  frr       frr    frr-10   0       0
frr-edge-02  us-central1  frr       frr    frr-10   3       0

SEVERITY  CODE    DEVICE       PATH                                       MESSAGE
error     CV3003  frr-edge-02  devices[1].intent.interfaces[0].name       "GigabitEthernet0/0/1" is not a valid frr interface name
error     CV3002  frr-edge-02  devices[1].intent.services.ntp             host.ntp is not available on frr (available on: iosxe, nxos, iosxr, ios)
error     CV3005  frr-edge-02  devices[1].target.transport_preference[0]  transport sshcli is not available on frr

INVALID: 2 device(s), 3 error(s), 0 warning(s)
```

Exit code: `1`.

## What happened

- `frr-edge-01` passes. FRR supports BGP, OSPF, BFD, prefix lists and Linux
  names such as `lo` and `eth1`. Its model `frr` matches the `frr-10`
  profile, checked against the FRR release notes for 10.0 to 10.7.
- `frr-edge-02` has three errors:
  - **CV3005**: `sshcli` is a Cisco transport. FRR is reached with `vtysh`
    over SSH.
  - **CV3002**: NTP is a host setting. Set it on the Linux host, not in
    Gleipnet. The same applies to AAA, SSH, syslog, SNMP, ACLs and link
    settings such as MTU.
  - **CV3003**: `GigabitEthernet0/0/1` is a Cisco name. Linux names are up
    to 15 characters with no `/`, for example `eth1`, `swp1` or `bond0.100`.

## The fix

Change the `transport_preference` item to `vtysh`, remove the `services`
block, and rename the interface to the Linux name, for example `eth2`.

Previous: [Demo 07: Validator server](07-validator-server.md).
