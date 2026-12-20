# 0032. Data-center fabric and timing

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 7 (NX-OS), 8 (XR)
- Goals served (ADR-0012): scale
- Source: parity review of Cisco Terraform providers and Ansible collections, 2026-12-19

## Context

Evidence: Terraform NX-OS `vpc`, `hmm`, `epbr`, `network_qos`, `queuing_qos`, `analytics`, `hardware_telemetry`, `ptp`; XR `ptp*`, `frequency_synchronization`, `cef_load_balancing*`, `lpts_punt_police`; Ansible `nxos_vpc`, `nxos_vpc_interface`, `nxos_ptp_*`, `nxos_gir*`.

## Decision

Add vPC options (peer-gateway, auto-recovery, delay restore, ARP/ND synchronize, orphan ports, vPC on port-channels), fabric forwarding (hmm) mode per SVI, ePBR, flow analytics and hardware telemetry, PTP (global and interface) and SyncE, CEF load-balancing (XR); network-qos/queuing moved to ADR-0042, LPTS to ADR-0038.

## Verification (2026-12-19, NX-OS 10.6(x))

Verified: vPC `peer-gateway`, `auto-recovery [reload-delay <240-3600>]`, `delay restore` (interface-VLAN option spelled `interfaces-vlan` in prose; syntax unconfirmed), `ip arp synchronize` / `ipv6 nd synchronize` (names only); ePBR `epbr service`, `epbr policy`, interface `epbr {ip|ipv6} policy <name> [reverse]`; PTP `feature ptp`, `ptp domain <0-127>`, `ptp priority1 <0-255>` (default 255). OTV absence on Nexus 9000 still unverified.

Fourth pass: `delay restore <1-3600>` (default 30 s), `delay restore interface-vlan <1-3600>` and `ip arp synchronize` under `vpc domain` (vPC Best Practices guide p.121, https://www.cisco.com/c/dam/en/us/td/docs/switches/datacenter/sw/design/vpc_design/vpc_best_practices_design_guide.pdf; Nexus 9000 10.2(x) guide uses the "interfaces-vlan" spelling, likely a typo). OTV: Cisco states "Not supported on Cisco Nexus 9000v" (Nexus 9000v guide); no official statement found for Nexus 9000 hardware.

Fifth pass: `delay restore interface-vlan <time-out>` has no documented default or range in the 10.5(x) command reference; the schema should require an explicit value. OTV on Nexus 9000 hardware: no cisco.com statement found; treat as unsupported by design choice, not by citation.
