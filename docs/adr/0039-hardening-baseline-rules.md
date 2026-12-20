# 0039. Validator hardening baseline (CV6xxx)

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 1 (rules on existing fields), then as fields land
- Goals served (ADR-0012): safety
- Source: review of Cisco configuration guides and hardening guides, 2026-12-19. Guide URLs and the commands listed under Verification were checked against live Cisco pages on 2026-12-19.

## Context

Operators want warnings when a config falls short of Cisco hardening guidance (Harden IOS Devices (https://www.cisco.com/c/en/us/support/docs/ip/access-lists/13608-21.html); Use Cisco IOS XE Hardening Guide (https://www.cisco.com/c/en/us/support/docs/ios-nx-os-software/ios-xe-16/220270-use-cisco-ios-xe-hardening-guide.html); Cisco IOS XR Software Hardening Guide (https://sec.cloudapps.cisco.com/security/center/resources/Cisco-IOS-XR-HardeningGuide); Cisco Guide to Securing NX-OS Software Devices (NX-OS 5.1, 2011 — dated; Cisco has no current NX-OS hardening guide); Smart Install advisory cisco-sa-20180409-smi (https://www.cisco.com/c/en/us/support/docs/csa/cisco-sa-20180409-smi.html); Infrastructure Protection ACLs (https://www.cisco.com/c/en/us/support/docs/ip/access-lists/43920-iacl.html)). The validator has only CV2004 (literal secret) and CV2010 (lock-out).

## Decision

- New code range CV6xxx, warnings only, enabled by `--baseline <name>` (CLI, server, gRPC). Built-in baseline `cisco-hardening`.
- A baseline is a data file: rule codes, severities and parameters (max exec-timeout, minimum RSA size). Enterprises can supply CIS L1/L2-style variants without code changes.
- Waivers per device or path must carry a reason, which is kept in the report.
- Interfaces and devices gain an optional `role` (edge, core, access, dc-leaf, ...) so edge-only rules do not raise false warnings.

Initial rules (those marked * work on today's schema):
CV6001* plain HTTP server on · CV6002 HTTP(S) without access-class · CV6003* SSH not v2 · CV6004* line without login or exec-timeout 0 or above limit · CV6005 VTY without access-class · CV6006 telnet allowed · CV6007* AAA new-model off or no server group with local fallback · CV6008* no enable secret · CV6009* password encryption off · CV6010* no remote syslog or no log timestamps · CV6011* no NTP or NTP without authentication · CV6012* SNMPv1/v2c community (stronger warning when RW or no ACL) · CV6013* SNMPv3 below priv · CV6014* no CoPP where the platform has no default · CV6015 Smart Install not disabled · CV6016 legacy services on · CV6017 no login block-for · CV6018 no config archive log · CV6019 weak SSH crypto · CV6020 redirects/unreachables/proxy-arp on edge interfaces · CV6021 routing adjacency without authentication · CV6022 eBGP neighbor without maximum-prefix or inbound filter · CV6023 FHRP without auth · CV6024* access port in VLAN 1, trunk native VLAN 1, trunk allowing all VLANs, DTP on · CV6025 SVIs or relay present but DHCP snooping/DAI off · CV6026* no login banner · CV6027 no uRPF on edge · CV6028 no iACL on edge · CV6029 firmware apply without image hash · CV6030 management not in a VRF and not restricted · CV6031* RESTCONF/NETCONF/NX-API/gNMI without TLS.

## Consequences

- Each rule has a passing and a failing case and cites its guide section in `gleip rules`.

## Verification (2026-12-19)

Rule premises confirmed against section headings of Harden IOS Devices (13608-21): CV6003 "SSHv2", CV6004 "EXEC Timeout", CV6006 "Control Transport for vty and tty Lines", CV6010 "Send Logs to a Central Location", CV6011 "Network Time Protocol", CV6012 "SNMP Community Strings", CV6014 Control Plane Policing/Protection, CV6015 cisco-sa-20180409-smi, CV6016 "Disable Unused Services", CV6018 "Configuration Change Notification and Logging", CV6020 "IP ICMP Redirects" / "ICMP Unreachables" / "Proxy ARP", CV6021 "Routing Protocol Authentication", CV6022 "Secure BGP > Configure Maximum Prefixes", CV6023 "Secure First Hop Redundancy Protocols", CV6025 "IP Source Guard and Dynamic ARP Inspection", CV6026 "Warning Banners", CV6027 "Unicast RPF", CV6028 "Limit Access to the Network with Infrastructure ACLs" (plus iACL paper 43920), CV6030 "Management Plane Protection". Each rule's help text cites its heading.

Not yet tied to a Cisco section: CV6008, CV6009, CV6017, CV6019, CV6024, CV6029, CV6031. Find a source (IOS XE hardening guide, campus design guide) or mark them as Gleipnet's own policy before building them.
