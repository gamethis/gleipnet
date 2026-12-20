# 0029. Identity and access security

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 5 (XE), 7, 8
- Goals served (ADR-0012): safety
- Source: parity review of Cisco Terraform providers and Ansible collections, 2026-12-19

## Context

Missing vs Terraform XE `service_template`, `policy_map_event`, `parameter_map*`, `eap_profile`, `device_sensor`, `dot1x`, `cts`, `access_list_role_based`, `device_tracking`, `crypto_pki`, `crypto_gdoi`, `crypto_map_gdoi`, `vlan_access_map`, `vlan_filter`, `privilege`; NX-OS `macsec`, `esg`; XR `macsec`, `macsec_policy`.

## Decision

Add:
- 802.1X / IBNS 2.0: global system-auth-control, interface timers, max-reauth, PAE, auth order and priority; service templates, control policies (event/class/action), parameter maps (webauth), EAP profiles, device-sensor.
- TrustSec: SGT assignment, role-based ACLs (SGACL), CTS credentials (secret ref), SXP peers; NX-OS endpoint security groups.
- SISF device-tracking policies and attachments.
- MACsec policies and interface binding (keys by secret ref).
- PKI trustpoints in full: enrollment (terminal/SCEP/URL), subject-name, RSA/EC key pair, revocation-check, auto-enroll, certificate chain refs; PKI server.
- GETVPN (GDOI) group members and crypto maps, placed under `vpn` (crypto VPN), not under security.
- VLAN access maps and filters (VACL).
- Privilege levels for commands.

All key material is a secret reference (CV2004).
