# 0028. IOS XR route policies (RPL) and sets

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 8
- Goals served (ADR-0012): infrastructure as code
- Source: parity review of Cisco Terraform providers and Ansible collections, 2026-12-19

## Context

IOS XR uses RPL, not route-maps. Evidence: Terraform XR `route_policy`, `prefix_set`, `as_path_set`, `community_set`, `large_community_set`, `extcommunity_*_set`, `rd_set`, `esi_set`, `etag_set`, `mac_set`, `tag_set`; Ansible `iosxr_route_maps`. XE lacks large-community lists (`large_community_list_expanded`).

## Decision

- Typed sets for all of the above (shared names across platforms where a list type exists: prefix-list ↔ prefix-set).
- `route_policies` with an RPL body as text (validated for balanced `if/endif` and referenced sets only), plus a typed subset for common match/set statements that also renders to route-maps on IOS/XE/NX-OS.
- Large-community lists on XE and NX-OS.

## Rejected

- A full RPL AST: a language, not config; costs simplicity.
