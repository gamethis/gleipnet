# 0045. Licensing, NX-OS features and programmability

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 5/7/9
- Goals served (ADR-0012): simplicity, safety
- Source: review of Cisco configuration guides and hardening guides, 2026-12-19. Partly checked against cisco.com search results on 2026-12-19 (pages not opened in full); see Verification.

## Context

Configuration guides cover Smart Licensing transport and boot level, NX-OS `feature` toggles, hardware TCAM carving, Guest Shell / app hosting, EEM, and the NETCONF/RESTCONF/gNMI servers Gleipnet itself depends on.

## Decision

- Licensing (ADR-0035 says licence level is config): smart transport (CSLU, smart URL, proxy), boot level. Changing boot level needs a reload, so it follows firmware rules (phase 9).
- NX-OS features: the executor derives required `feature` lines from the intent (BGP section present ⇒ `feature bgp`); `nxos.features` stays for extras. The validator warns when a listed feature is disabled but needed.
- Management API servers (`management.restconf/netconf/gnmi/nxapi`): CV rule prevents disabling the transport the executor uses for that device (extends the CV2010 lock-out check).
- TCAM carving: typed, reload-required, applied only with an explicit apply option.
- EEM: moved out of ADR-0030; `native` only for now, because applets change config outside Gleipnet.
- Guest Shell / app hosting (note: Guest Shell is enabled by default on NX-OS, so a later hardening rule may want `guestshell destroy`), Kron, Embedded Packet Capture, ZTP/PnP: out of scope.

## Verification (2026-12-19)

Source: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-14/command_reference/b_1714_9300_cr/system_management_commands.html

Verified: `license smart transport {automatic|callhome|cslu|off|smart}` and `license smart url` (CSLU default since 17.3.2); `license boot level network-advantage|network-essentials [addon dna-advantage|dna-essentials]`, effective after reload; NX-OS 10.4 `hardware access-list tcam region <type> <size>` needs save and reload and is blocked once a TCAM template is applied; Guest Shell enabled by default on NX-OS.

Still unverified: NX-OS feature dependencies, Kron, monitor capture, EEM, CSLU proxy option.

Second pass (https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-12/command_reference/b_1712_9300_cr/system_management_commands.html and network_management_commands.html): verified `license smart proxy {address <host>|port <n>}`, `license smart url cslu <url>`, `monitor capture <name> {interface <if>|control-plane} {in|out|both}` with `match`, `buffer`, `start`.

NX-OS 10.6(x): verified "You must enable BGP before you can configure BGP" (`feature bgp`) (https://www.cisco.com/c/en/us/td/docs/dcn/nx-os/nexus9000/106x/configuration/unicast-routing-configuration/cisco-nexus-9000-series-nx-os-unicast-routing-configuration-guide/configuring-bgp.html), supporting the derived-feature design. Verified `feature interface-vlan` (not on Nexus 9800), `feature nv overlay` + `nv overlay evpn` + `feature vn-segment-vlan-based`, `[no] hardware access-list tcam region <region> <size>` (save + reload), EEM `event manager applet <name>` with `event` and `action <n> ...`.

IOS XE third pass: `event manager applet <name> [authorization bypass] [class <c>] [trap]` verified (9300 17.12). Kron unverified (command reference unreachable); stays out of scope.
