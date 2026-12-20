# 0030. Management plane, services and interface detail

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 3/5/7/8/10
- Goals served (ADR-0012): safety, infrastructure as code
- Source: parity review of Cisco Terraform providers and Ansible collections, 2026-12-19

## Context

Many sections exist but lack common knobs. Evidence: Terraform XE `line`, `logging`, `ntp`, `snmp_server`, `system`, `service`, `cdp`, `lldp`, `udld`, `errdisable`, `vtp`, `arp`, `template`, `ipv6_local_pool`, `eem`, `interface_ethernet`; XR `line_*`, `vty_pool`, `logging_vrf`, `service_timestamps`, `telnet`, `ftp`, `tftp_*`, `http_client`, `cli_alias`, `domain_vrf`, `error_disable_recovery`; NX-OS `eem`, `icmpv4`; Ansible `*_lldp_global`, `*_lldp_interfaces`, `*_logging_global`, `*_ntp_global`, `*_snmp_server`, `nxos_udld`, `nxos_vtp_*`, `ios_lacp_interfaces`.

## Decision

Add:
- Lines: logging synchronous, privilege level, transport input/output, session timeout, escape, aux; XR line templates and VTY pools.
- Logging: trap level, facility, per-VRF hosts with source interface, discriminators, rate-limit, persistent, timestamps.
- Management servers: telnet off by default (warning if on), HTTP client, FTP/TFTP client source, XR XML agent, CLI aliases, per-VRF domain and name servers.
- NTP: peers, master, access-group, per-VRF. SNMP: engine ID, contexts, ifindex persist, trap source, full trap list.
- Users: SSH public keys, password policy.
- LLDP/CDP: timers, holdtime, reinit, TLV select; per-interface transmit/receive/enable. UDLD global. Errdisable recovery causes and interval. VTP domain, version, password (secret ref).
- Interfaces: load-interval, carrier-delay, bandwidth, ip redirects/unreachables/proxy-arp, ARP timeout, per-port LACP priority and rate, IPv6 ACLs in/out; interface templates. Global ARP and static ARP entries.
- DHCPv6 and IPv6 local pools.
- EEM: moved to ADR-0045 (native only for now).
