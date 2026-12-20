# 0043. Service-provider features named explicitly

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 8 (XR), 5 (XE routers)
- Goals served (ADR-0012): scale
- Source: review of Cisco configuration guides and hardening guides, 2026-12-19. Partly checked against cisco.com search results on 2026-12-19 (pages not opened in full); see Verification.

## Context

IOS XR L3VPN, BGP, MPLS and L2VPN guides and the IOS XE Carrier Ethernet guide name features that ADRs 0023, 0024 and 0027 cover only implicitly.

## Decision

Name and add:
- L3VPN: 6PE/6VPE, Inter-AS options A/B/C, carrier supporting carrier, label allocation modes, retain route-target.
- BGP: link-state AF (BGP-LS), Flowspec AFs, RPKI/RTR cache servers and origin validation.
- ACL-based forwarding (XR next-hop in ACEs) and PBTS.
- EVC: service instances with dot1q/second-dot1q encapsulation and rewrite (pop/push/translate) on XE; XR l2transport encapsulation and rewrite (extends ADR-0023).
- MPLS-TE tunnels with explicit paths, affinities, FRR, auto-tunnel (confirms ADR-0027 scope).
- BNG/subscriber management: out of scope.

## Verification (2026-12-19)

Source: https://www.cisco.com/c/en/us/td/docs/routers/asr9000/software/711x/mpls/configuration/guide/b-mpls-cg-asr9000-711x/implementing-mpls-te.html

Verified: XR ABF next-hop ip/vrf in ACEs (ASR 9000 PBR guide); PBTS forward-class steering on ASR 9000 — it does not apply to routes chosen by an ABF lookup; MPLS-TE guide exists.

Still unverified: 6PE/6VPE, Inter-AS A/B/C, CSC, BGP-LS AF syntax, flowspec, rpki server, XE EVC service instance/second-dot1q/rewrite, XR l2transport rewrite, TE explicit-path/affinity/FRR/auto-tunnel syntax.

Second pass (opened pages): verified 6PE `allocate-label all|route-policy <p>` under `address-family ipv6 unicast` with neighbor `address-family ipv6 labeled-unicast` (XR 7.11.x; IPv6 explicit-null from 7.5.3) and 6VPE `address-family vpnv6 unicast` (https://www.cisco.com/c/en/us/td/docs/routers/asr9000/software/711x/l3vpn/configuration/guide/b-l3vpn-cg-asr9000-711x/implementing-ipv6-VPN-provider-edge-transport-over-mpls.html); BGP-LS neighbor `address-family link-state link-state`, `address-family ipv4 flowspec`, `maximum-paths ebgp|ibgp <n>`, neighbor-AF `next-hop-self` (https://www.cisco.com/c/en/us/td/docs/iosxr/cisco8000/bgp/72x/b-bgp-cg-8k-72x/implementing-bgp.html); TE `explicit-path name` with `index <n> next-address strict ipv4 unicast <ip>`, `path-option <n> explicit name`, bitmap `affinity <v> mask <m>`, `fast-reroute`, `auto-tunnel p2mp-te tunnel-id`; XR `l2transport` with `encapsulation dot1q <v> second-dot1q <v>` and `rewrite ingress tag pop 1 symmetric` (technote 116453); IOS XE `service instance <id> ethernet` with `encapsulation dot1q <v> second-dot1q <v>` (ASR 1000 EVC guide). Still unverified: retain route-target all, CSC CLI, RPKI, TE affinity-map/attribute-names, auto-tunnel backup/mesh syntax, IOS XE `rewrite ingress tag pop`, Catalyst 8000 EVC, XR HQoS, VRF import from default VRF.

Third pass: verified `retain route-target all` under vpnv4/vpnv6 on Option B ASBRs and CSC (`address-family ipv4 labeled-unicast` on CSC neighbors, VRF `label mode route-policy`, `allocate-label route-policy|all`) (Cisco 8000 L3VPN guide https://www.cisco.com/c/en/us/td/docs/iosxr/cisco8000/l3vpn/l3vpn-config-cisco8000.pdf); RPKI `rpki server <ip>` with `transport tcp port <n>` and `refresh-time`, AF `bgp origin-as validation enable` and `bgp bestpath origin-as use validity` (off by default) (TAC 217020); TE `affinity-map <name> {<value>|bit-position <n>}`, interface `attribute-names`, tunnel `affinity {include|include-strict|exclude|exclude-all|flex-algo} <name>`, `auto-tunnel backup` with `tunnel-id min|max` (NCS 5500 MPLS command reference); XR HQoS child `service-policy` under a parent class, two queuing levels (Cisco 8000 MQC guide); `import from default-vrf route-policy` / `export to default-vrf route-policy` (TAC 218336); IOS XE `rewrite ingress tag pop 1 symmetric` and Catalyst 8000 EVC with bridge-domain/BDI (C8400 BDI guide https://www.cisco.com/c/en/us/td/docs/routers/c8400/c8400-software-config-guide/bdi.pdf, TAC 226119). (Both resolved in the fourth pass below.)

Fourth pass: `retain route-target {all|route-policy <name>}` in VPNv4/VPNv6 AF, default accept all (IOS XR routing command reference); `auto-tunnel mesh` with `tunnel-id min <0-65535> max <0-65535>`, `group <id>`, `attribute-set <name>` (no tunnels without it), `destination-list <prefix-list>` (ASR 9000 7.9.x MPLS guide pp.135-136, https://www.cisco.com/c/en/us/td/docs/routers/asr9000/software/asr9k-r7-9/mpls/configuration/guide/b-mpls-cg-asr9000-79x/implementing-mpls-te.pdf). Fifth pass: `attribute-set auto-mesh <name>` takes `affinity <v> mask <m>`, `signalled-bandwidth <kbps> class-type <n>` (not `bandwidth`), `autoroute announce`, `fast-reroute protect bandwidth node`, `auto-bw collect-bw-only`, `logging events lsp-status {state|insufficient-bandwidth|reoptimize|reroute}` (same guide, p.137).
