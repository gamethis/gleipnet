# 0026. Multicast depth

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 5/7/8
- Goals served (ADR-0012): infrastructure as code
- Source: parity review of Cisco Terraform providers and Ansible collections, 2026-12-19

## Context

PIM holds only an RP address and interfaces. Evidence: Terraform XE `pim`, `pim_ipv6`, `msdp`, `multicast`, `interface_pim*`; NX-OS `igmp`, `msdp`; XR `router_pim_*`, `router_igmp*`, `router_mld*`, multicast static routes; Ansible `nxos_pim`, `nxos_pim_interface`, `nxos_igmp`, `nxos_igmp_interface`.

## Decision

Per VRF: multicast-routing, PIM (static RPs with group ACLs, SSM range, BSR candidates, auto-RP, anycast-RP, register source), IPv6 PIM, MSDP peers, IGMP and MLD router settings (version, join/static groups, SSM translate, query timers), interface PIM (mode, DR priority, hello, boundary), multicast static routes.
