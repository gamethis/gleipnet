# 0031. FHRP depth

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 3/5/7/8
- Goals served (ADR-0012): safety
- Source: parity review of Cisco Terraform providers and Ansible collections, 2026-12-19

## Context

FHRP groups lack auth, preempt delay and VRRPv3. Evidence: Terraform XE `fhrp`, `interface_hsrp`, `interface_vrrp`, `vrrp_v2`; NX-OS `vrrpv3`; XR `router_hsrp_*`, `router_vrrp_*`; Ansible `*_hsrp_interfaces`.

## Decision

HSRP: version, auth (key-chain or secret ref), preempt delay (minimum/reload/sync), timers, track with decrement or shutdown, IPv6 groups, MAC, name. VRRP v2/v3 with address families. Global FHRP settings (delay, version).
