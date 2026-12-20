# 0025. IGP depth: OSPF, OSPFv3, IS-IS, EIGRP, key chains, BFD templates

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 3/5/7/8
- Goals served (ADR-0012): infrastructure as code, safety
- Source: parity review of Cisco Terraform providers and Ansible collections, 2026-12-19

## Context

OSPF areas hold only id and type; OSPFv3 reuses the OSPFv2 type; IS-IS and EIGRP are minimal; key chains and BFD templates are missing. Evidence: Terraform XE `ospf`, `ospf_vrf`, `ospfv3*`, `interface_ospfv3`, `isis`, `interface_isis`, `eigrp_vrf`, `key_chain`, `bfd_template_single_hop/multi_hop`; NX-OS `ospfv3`, `keychain`, `bfd`; XR `router_ospf_area*`, `router_isis*`, `key_chain`; Ansible `*_ospfv2`, `*_ospfv3`, `*_ospf_interfaces`, `ios_bfd_templates`, `nxos_bfd_global`.

## Decision

- OSPF: area ranges, stub/NSSA options (no-summary, default-information), area auth, SPF/LSA timers, max-metric router-lsa, summary-address, distribute-list, BFD all-interfaces, VRF processes, interface cost/priority/network/auth/hello/dead.
- OSPFv3: own type with ipv4/ipv6 address families and per-interface settings.
- IS-IS: NET list, level, metric-style, address families, NSF, SR integration, interface metric/circuit-type/point-to-point/passive.
- EIGRP: named-mode AFs, stub, metric weights, AF-interface settings.
- `security.key_chains` (keys by secret ref, lifetimes, algorithm) referenced by OSPF/IS-IS/EIGRP/BGP/HSRP auth.
- BFD: global (slow-timers, echo source), single-hop and multi-hop templates, interface template reference.
