# 0027. MPLS and segment routing depth

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 8 (XR first), 5/7 where supported
- Goals served (ADR-0012): scale
- Source: parity review of Cisco Terraform providers and Ansible collections, 2026-12-19

## Context

Only LDP router-id, MPLS interfaces and SR prefix SIDs exist. Evidence: Terraform XR `mpls_ldp_*`, `mpls_traffic_eng`, `rsvp*`, `srlg`, `interface_tunnel_te`, `segment_routing_te*`, `segment_routing_v6`, `segment_routing_mapping_server`, `performance_measurement*`, `pce`; NX-OS `segment_routing`.

## Decision

Add LDP detail (address families, neighbors and auth, session protection, label allocation, mLDP), MPLS-TE and RSVP (interfaces, bandwidth, tunnel-te, SRLG), SR (SRGB/SRLB, mapping server, TI-LFA), SR-TE (policies by color and endpoint, candidate paths, explicit segment lists, ODN templates, PCE client), SRv6 locators, and performance measurement profiles. Gated per platform and model profile.
