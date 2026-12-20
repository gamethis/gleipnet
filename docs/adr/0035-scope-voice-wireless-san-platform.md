# 0035. Scope decision: voice, embedded wireless, SAN, and hardware/platform settings

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: decided
- Goals served (ADR-0012): simplicity
- Source: parity review of Cisco Terraform providers and Ansible collections, 2026-12-19

## Context

Terraform XE has about 25 voice/CUBE resources (`voice_*`, `dial_peer_voice`, `sip_ua`, `sccp`) and about 30 embedded-wireless (Catalyst 9800) resources (`wireless_*`). Ansible NX-OS has Fibre Channel/SAN modules (`nxos_vsan`, `nxos_zone_zoneset`, `nxos_devicealias`, `nxos_fc_interfaces`). Terraform XE/XR also have platform resources (`card`, `controller`, `license`, `platform`, `switch`, `redundancy_application_group`, `hw_module_*`, `fpd`, `controller_optics`, `call_home`).

## Decision (proposed, owner to choose)

- Voice/CUBE: out of scope; `native` only.
- Embedded wireless: out of scope for now; a later ADR may add it as its own section.
- SAN (MDS/Nexus FC): out of scope.
- Platform and hardware: in scope where it is configuration (redundancy, stack, licence level, optics, call-home); out of scope where it is lifecycle (FPD upgrades), which stays with firmware (phase 9).

## Consequences

- The parity matrix (ADR-0020) marks these resources with this ADR, so the parity test passes.

## Added 2026-12-19 (Cisco guide review)

Also proposed out of scope, `native` only: RIP/RIPng, WCCP, LISP outside SD-Access, OTV, Flex Links, BNG/subscriber, lawful intercept, SSL VPN, Kron, Embedded Packet Capture, Guest Shell/app hosting, ZTP/PnP profiles (ADRs 0040-0045).
