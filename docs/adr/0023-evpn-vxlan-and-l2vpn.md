# 0023. EVPN, VXLAN and L2VPN are platform-neutral resources

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 5 (XE), 7 (NX-OS), 8 (XR)
- Goals served (ADR-0012): simplicity, scale
- Source: parity review of Cisco Terraform providers and Ansible collections, 2026-12-19

## Context

EVPN/VXLAN exists only under `nxos.vxlan_evpn`. IOS XE and IOS XR configure it too:
- Terraform XE: `evpn`, `evpn_instance`, `evpn_ethernet_segment`, `interface_nve`, `vlan_configuration`, `bridge_domain`, `l2_vfi`, `interface_bdi`.
- Terraform XR: `evpn*`, `l2vpn*` (xconnect groups, pw-class, bridge-group, VFI), `interface_bvi`.
- Terraform NX-OS: `nvo`, `evpn`, `hmm`, `bridge_domain`.
- Ansible: `ios_evpn_global`, `ios_evpn_evi`, `ios_evpn_ethernet`, `ios_vxlan_vtep`, `nxos_vxlan_vtep(_vni)`, `nxos_evpn_vni`, `nxos_overlay_global`, `iosxr_l2_interfaces` (l2transport).

## Decision

Add an `intent.overlay` section shared by all platforms:
- `evpn`: global (replication type, router-id, default-gateway advertise, ip local-learning), EVIs (id, RD/RT import/export or auto, encapsulation, VLAN or bridge-domain binding), ethernet segments (ESI, redundancy mode).
- `nve`: source interface, host-reachability bgp, members (VNI, mcast group or ingress-replication, suppress-arp, multisite), anycast gateway MAC.
- `bridge_domains` with BDI/BVI interfaces, `l2vpn`: xconnect groups, pseudowire classes, VPLS VFIs, l2transport subinterfaces.
- `nxos.vxlan_evpn` is migrated into `overlay` (schema v1 is not yet released, so no compatibility shim).

## Consequences

- Platform rules (CV3002) gate each sub-feature; model profiles gate hardware support (CV5101).
- Cross-device rules: VNI-to-VLAN consistency and matching RTs across leaves (new CV4xxx).
