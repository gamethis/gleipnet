# 0046. FRR is a supported platform, for its routing configuration only

- Status: Accepted (owner, 2026-12-19); validator part built, executor and poller later
- Date: 2026-12-19
- Phase: 1 (validator), later phase for executor and poller
- Goals served (ADR-0012): simplicity (one intent format beyond Cisco), scale.
  Cost: a fifth platform in every rule table, and a new transport.

## Context

Gleipnet was renamed to be vendor-neutral, with FRR named as the next
platform (ADR-0017). FRR is a routing suite for Linux: bgpd, ospfd, ospf6d,
isisd, ldpd, pimd, bfdd, vrrpd, pbrd, eigrpd, staticd and zebra, managed with
`vtysh` and one `frr.conf`. It has no hardware model, no license tiers, and
no VLAN database, switch ports or crypto. The Linux host owns interfaces,
users, SSH, NTP and firewalling; FRR only adds routing on top of them.

## Decision

- New platform `frr` (`TARGET_PLATFORM_FRR`), with its own bit in the
  platform registry (`validate/platform.go`).
- **In scope** for `frr`: static routes, VRFs (Linux VRF devices must already
  exist), BGP (including EVPN address family), OSPFv2, OSPFv3, IS-IS, EIGRP,
  BFD, PBR, VRRP, MPLS/LDP, segment routing, PIM multicast, prefix lists,
  route maps, community and AS-path lists, per-interface routing settings
  (OSPF/IS-IS cost, BFD, description, addresses through zebra).
- **Rejected on `frr`** (CV3002 feature not on this platform): layer 2
  switching, stacking, PoE, 802.1X, port security, HSRP, IP SLA, tunnels,
  IKEv2/IPsec/DMVPN/FlexVPN, NAT, zone firewall, QoS, NetFlow, sFlow, SPAN,
  telemetry, DHCP server, RESTCONF, NX-API, gNMI, AAA users, and `native.yang`
  / `native.nxapi`. These belong to the Linux host or have no FRR daemon.
  `native.cli` is allowed: raw `frr.conf` lines, still warned (CV2011).
- **Interfaces**: Linux names (`eth0`, `swp1`, `bond0`, `lo`, `vrf-*`,
  `eth0.100`). Gleipnet never creates Linux interfaces; referencing one only
  configures FRR on it.
- **Model profile**: `target.model: frr` with one profile per supported FRR
  major release line (start: `frr-10`), carrying `software.supported` and
  `feature_min_version` (e.g. mgmtd-based features). No ports, licenses or
  PoE in the profile.
- **Transport** (executor/poller phase): new value `vtysh`: SSH to the host,
  read `vtysh -c 'show running-config'`, render a full `frr.conf`, apply with
  `frr-reload.py --reload` (diff-based, idempotent), back up and roll back by
  reloading the previous file. Drift guard hashes the normalized running
  config, as for classic IOS. The mgmtd northbound interface is a later
  option, recorded when FRR's YANG coverage is broad enough.
- Capture (poller) parses `show running-config`; unmapped lines are CP1001
  and copied to `native.cli`.

## Consequences

- Every feature in the registry gets an explicit `frr` yes or no; a test
  fails if a feature has no entry for a platform.
- New acceptance cases (ADR-0016) for FRR acceptance and rejection, an FRR
  demo and fixture, and glossary text naming FRR where a field applies.
- Lab tests can use the official FRR container image, so FRR is the first
  platform with a free, real device for integration tests.
- SONiC, Cumulus/NVUE and VyOS embed FRR but own its config through their
  own databases; they are out of scope until their own ADR.

## Rejected

- Treat FRR as `ios`-like CLI: wrong interface names, wrong feature set, and
  IOS rules (VLAN ranges, HSRP) would pass silently.
- Also manage the Linux host (interfaces, users, firewall): a different
  layer, better left to the host's own tooling.
