# 0041. Forwarding and IP services depth

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 3/5/7/8/10
- Goals served (ADR-0012): infrastructure as code
- Source: review of Cisco configuration guides and hardening guides, 2026-12-19. Partly checked against cisco.com search results on 2026-12-19 (pages not opened in full); see Verification.

## Context

Cisco IP routing and IP addressing services guides cover features not yet planned.

## Decision

Add:
- ECMP: maximum-paths per protocol, address family and VRF (BGP ibgp/ebgp/eibgp included); CEF load-sharing algorithm; NX-OS `ip load-sharing address`.
- VRF route leaking: global-to-VRF route-replicate, import/export maps, XR import from default VRF (complements ADR-0024 route targets).
- Static routes: BFD tracking, permanent, tag, per-VRF IPv6 (check existing `StaticRoute` fields first).
- NAT: NAT64/NAT66, route-map NAT, NVI, extendable static PAT, timeouts, stateful NAT HA (NAT64 on Catalyst 9500/9600 is stateful `nat64 enable` per interface. Do not model NVI; IOS XE uses VASI for inter-VRF NAT (see third pass).)
- tunnel modes: ipsec ipv4/ipv6, gre multipoint, ipv6 (current references have no `ipv6ip` keyword), tunnel VRF, `tunnel protection ... shared` (DMVPN already typed under `tunnel.nhrp`; fill only missing knobs).
- DHCP: option 82 insertion and trust, relay information policy, smart relay, interface DHCP client options.
- mDNS service discovery gateway (Catalyst).
- RIP/RIPng: out of scope by choice (supported on Catalyst 9300 17.x; native only), stated so the parity matrix (ADR-0020) passes. WCCP (supported on Catalyst 9300; out by choice), LISP outside SD-Access, OTV (Cisco confirms only for Nexus 9000v; DCI on Nexus 9000 is VXLAN EVPN Multi-Site): out of scope.

## Verification (2026-12-19)

Source: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9600/software/release/17-16/configuration_guide/ip/b_1716_ip_9600_cg/configuring_stateful_network_address_translation64.html

Verified: Stateful NAT64 (`nat64 enable`, `nat64 prefix stateful`, `nat64 v4 pool`, `nat64 v6v4 list ... pool`); `ip dhcp smart-relay` (SD-WAN guide only); mDNS gateway as a feature (Bonjour guide); RIP and WCCP exist on Catalyst 9300 17.x.

Still unverified: maximum-paths variants, ip cef load-sharing algorithm, NX-OS hardware ecmp hash, route-replicate, static route bfd/permanent/tag, extendable PAT, NAT timeouts, stateful NAT HA, tunnel modes, tunnel protection shared, option 82 commands, exact mdns-sd syntax, NVI on Catalyst 8000 autonomous mode.

NX-OS 10.6(x): `hardware ecmp hash` does not exist; ECMP hashing is `ip load-sharing address {destination port destination|source-destination [port source-destination]|source} ... [rotate <1-63>] [concatenation]` (Unicast RIB and FIB chapter). OSPF `maximum-paths <1-16>` (default 8) verified. BGP AF `maximum-paths [ibgp] <n>` verified (also `eibgp`, `mixed`, `local` forms; default 1; CLI range 1-64 documented only for 6.1(2)I2(2); 10.4(3) scalability guide gives 128 ECMP paths on 9300-FX/GX class and 64 on 9500-R; 10.6(2)F allows 512-way on N9324C-SE1U and N9348Y2C6D-SE1U — take the limit from the model profile, not a fixed range) (10.1(x) command reference m_m_cmds.html, 10.6(x) BGP guide p.98).

IOS XE third pass: verified `maximum-paths eibgp|ibgp <n>` (eibgp exclusive with the others); `ip cef load-sharing algorithm {original|universal [id]}` only on Catalyst 9300 (no include-ports); `route-replicate from vrf <v> unicast {connected|ospf|eigrp|...}` (TAC 226098); `ip route ... [name] [permanent|track <1-500>] [tag]`; `ip route static bfd`; `ip nat inside source static ... extendable ... [redundancy ...]`; `ip nat translation {tcp-timeout|udp-timeout|timeout|...}`; box-to-box stateful NAT via `redundancy application redundancy group` (ASR 1000; not confirmed on Catalyst 8000); `tunnel mode ipsec ipv4|ipsec ipv6|gre multipoint`, `tunnel vrf`, `tunnel protection ipsec profile <p> shared`; `ip dhcp relay information option|policy {drop|encapsulate|keep|replace}|trust-all`; `mdns-sd gateway` with `mode service-peer` (Catalyst 9300 17.3.2+, DNA Advantage). NVI `ip nat enable`: Cisco states inter-VRF NAT on IOS XE uses VASI; do not model NVI, use VASI. Plain OSPF/EIGRP `maximum-paths` text unread.
