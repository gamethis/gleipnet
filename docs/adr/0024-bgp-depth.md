# 0024. BGP: all address families, templates, per-neighbor AF policy, BMP

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 3/5/7/8
- Goals served (ADR-0012): infrastructure as code
- Source: parity review of Cisco Terraform providers and Ansible collections, 2026-12-19

## Context

Missing vs Terraform (`bgp_address_family_vpnv4/vpnv6/l2vpn/ipv4_mvpn`, `bgp_peer_session_template`, `bgp_peer_policy_template`, `bgp_bmp_server`; XR `router_bgp_af_group/session_group/neighbor_group`, `bgp_as_format`) and Ansible (`*_bgp_neighbor_address_family`, `nxos_bgp_templates`, `iosxr_bgp_templates`).

## Decision

- Address families: ipv4/ipv6 unicast and multicast, vpnv4, vpnv6, l2vpn evpn, ipv4 mvpn, per VRF.
- Per-neighbor per-AF: activate, send-community (standard/extended/large/both), route-reflector-client, next-hop-self, soft-reconfiguration, allowas-in, maximum-prefix (+ threshold, warning-only), default-originate, weight, route-map/prefix-list in/out.
- Neighbor: local-as (no-prepend, replace-as), ttl-security, password ref, timers, BFD, fall-over, description, shutdown.
- Process: bestpath options, graceful-restart, dampening, log-neighbor-changes, AS format, BMP servers.
- One `templates` model covering IOS peer-session/peer-policy, NX-OS template peer, and XR session/af/neighbor groups; renderers map it per platform.

## Consequences

- Existing `peer_groups` stay for IOS/XE; validator warns when both groups and templates set the same knob.
