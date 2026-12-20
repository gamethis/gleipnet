# 0042. QoS queuing and application visibility

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 5/7/8
- Goals served (ADR-0012): infrastructure as code
- Source: review of Cisco configuration guides and hardening guides, 2026-12-19. Partly checked against cisco.com search results on 2026-12-19 (pages not opened in full); see Verification.

## Context

QoS guides (Catalyst, Nexus, IOS XR) and the Application Visibility and Control guide cover queuing and NBAR, which today's QoS model (class/policy maps, police, shape, bandwidth percent, priority) lacks.

## Decision

Add queue-limit, WRED (random-detect profiles), fair-queue, bandwidth remaining, priority levels, buffers (Catalyst queue-softmax-multiplier), table-maps, hierarchical policies (XR HQoS), NX-OS network-qos and queuing policy types (one home: here, removed from ADR-0032), AutoQoS on access ports, NBAR2 protocol discovery, `match protocol` and custom protocols, Performance Monitor contexts.

## Verification (2026-12-19)

Source: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-11/configuration_guide/qos/b_1711_qos_9300_cg/configuring_qos.html

Verified: `table-map`; `qos queue-softmax-multiplier` is global, 100-1200, default 100 (Catalyst 9300 17.16 command reference).

Still unverified: queue-limit, random-detect, fair-queue, bandwidth remaining, auto qos, ip nbar protocol-discovery, performance monitor context, XR HQoS, NX-OS network-qos/queuing.

NX-OS 10.6(x): verified `policy-map type network-qos`, `class type network-qos`, `system qos` + `service-policy type network-qos {<name>|default-nq-policy}`; matching queuing policies apply automatically (https://www.cisco.com/c/en/us/td/docs/dcn/nx-os/nexus9000/106x/configuration/qos/cisco-nexus-9000-series-nx-os-quality-of-service-configuration-guide-106x/m-configuring-network-qos.html). Verified `policy-map type queuing`, `class type queuing`, `bandwidth percent`, `priority level <1-7>`, `service-policy type queuing output {<name>|default-out-policy}` under `system qos`.

IOS XE third pass: Catalyst 9300 17.12 verified `queue-limit <size> [packets] {cos|dscp} <v> percent <p>`, `random-detect {cos-based|dscp-based|precedence-based}`, `random-detect dscp <v> percent <min> <max>`, `auto qos voip|trust|video|classify`. Router-only (generic reference, not in 9300 index): `fair-queue`, `bandwidth remaining {percent|ratio}`. `ip nbar protocol-discovery [ipv4|ipv6]` (XE 3.3S); `performance monitor context <n> profile application-assurance` (17.3+).
