---
title: Acceptance catalog
---

<!-- Generated from test/acceptance/catalog.yaml. Do not edit; run task docs:acceptance. -->

# Acceptance catalog

Every acceptance case, what it proves, and its status. Current phase: **1**. 70 cases: 10 implemented, 60 planned. See [how acceptance tests work](./index.md).

## Validator

### ACC-VAL-001: Mock estate validates with exactly the expected warning

Phase 1 · level `fake` · **implemented** · `TestACCVAL001`

- **Given:** testdata/configs/mock-estate.yaml
- **When:** gleip validate -f &lt;file&gt; --output json
- **Then:** exit 0, valid true, 0 errors, 1 warning CV2011 on c2960x-st0417-01
- **Features:** `validator.cli.validate`
- **Config objects:** ConfigSet, Device, Intent, Metadata, Native, Target

### ACC-VAL-002: Every broken fixture fails with its expected code at its expected path

Phase 1 · level `fake` · **implemented** · `TestACCVAL002`

- **Given:** each testdata/configs/invalid/*.yaml with a "# expect: CODE @ path" header
- **When:** gleip validate -f &lt;file&gt; --output json
- **Then:** exit 1 and the report holds that code at that path
- **Features:** `validator.rejects-invalid`, `validator.controller-mode-rejected`, `validator.secret-literal-rejected`, `validator.cli.exit-codes`

### ACC-VAL-003: Region filter scopes devices to one region

Phase 1 · level `fake` · **implemented** · `TestACCVAL003`

- **Given:** mock estate
- **When:** validate with --region us-central1, us-east4, us-west1
- **Then:** 3, 1 and 1 devices in scope
- **Features:** `validator.region-filter`

### ACC-VAL-004: Exit codes match the contract

Phase 1 · level `fake` · **implemented** · `TestACCVAL004`

- **Given:** missing file, syntax error, unknown command, warnings with --strict, stdin input
- **When:** gleip runs
- **Then:** 3, 3, 3, 1, and 0 for a valid document on stdin
- **Features:** `validator.cli.exit-codes`, `validator.strict`, `validator.cli.stdin`

### ACC-VAL-005: Results file holds the same report as stdout

Phase 1 · level `fake` · **implemented** · `TestACCVAL005`

- **Given:** mock estate
- **When:** validate --output json --results-file &lt;tmp&gt;
- **Then:** file content equals stdout
- **Features:** `validator.cli.results-file`

### ACC-VAL-006: Validator server answers the same as the CLI

Phase 1 · level `fake` · **implemented** · `TestACCVAL006`

- **Given:** gleip validator serve --insecure-http on a free port
- **When:** POST each fixture to /v1/validate and run the CLI on it
- **Then:** bodies byte-identical; /healthz ok; /v1/schema and /v1/rules served
- **Features:** `validator.server.http`, `validator.parity`, `validator.schema`, `validator.rules`

### ACC-VAL-007: Server refuses to start without TLS unless told otherwise

Phase 1 · level `fake` · **implemented** · `TestACCVAL007`

- **Given:** no --tls-cert/--tls-key
- **When:** gleip validator serve
- **Then:** exit 3 with a message naming --insecure-http
- **Features:** `validator.server.tls-required`, `security.tls-verify-default`

### ACC-VAL-008: Model limits flag what a model cannot do

Phase 1 · level `fake` · **implemented** · `TestACCVAL008`

- **Given:** device-all-options.yaml on C9300-48P and again on C8300-1N1S-6T
- **When:** validate
- **Then:** C9300 reports CV5101 for VPN; C8300 reports layer 2 and port findings
- **Features:** `validator.model-limits`

### ACC-VAL-016: FRR routers validate; host and Cisco-only settings are rejected on FRR

Phase 1 · level `fake` · **implemented** · `TestACCVAL016`

- **Given:** testdata/configs/frr-router.yaml, then the same device with NTP and with VLANs added
- **When:** gleip validate -f &lt;file&gt; --output json
- **Then:** the router is valid with no findings; NTP and VLANs each fail with CV3002 (ADR-0046)
- **Features:** `validator.platform.frr`

### ACC-VAL-009: Validator gRPC service answers the same as the CLI

Phase 2 · level `fake` · **planned**

- **Given:** validator serve with gRPC enabled
- **When:** Validate RPC on each fixture
- **Then:** report equals the CLI JSON report
- **Notes:** lands with the protobuf rework (ADR-0013) before phase 2
- **Features:** `validator.grpc`

## Config items

### ACC-CFG-000: Every config field in the schema is accepted by the validator

Phase 1 · level `fake` · **implemented** · `TestACCCFG000`

- **Given:** testdata/configs/device-all-options.yaml
- **When:** validate
- **Then:** no schema-layer (CV1xxx) issue, and every field reachable from ConfigSet is set somewhere in the file
- **Features:** `validator.config-accepted`

### ACC-CFG-001: System settings apply and round trip

Phase 3 · level `fake` · **planned**

- **Config objects:** Archive, Banners, SummerTime, System, SystemServices, Timezone

### ACC-CFG-002: Management plane applies and round trips

Phase 3 · level `fake` · **planned**

- **Config objects:** GNMI, HTTP, Line, Lines, Management, SSH, VTYLine

### ACC-CFG-003: AAA applies and round trips

Phase 3 · level `fake` · **planned**

- **Config objects:** AAA, AAAGroup, AAAServer, MethodList, MethodLists, ServerSet, User

### ACC-CFG-004: Layer 2 applies and round trips

Phase 3 · level `fake` · **planned**

- **Config objects:** ARPInspection, DHCPSnooping, IPSourceGuard, LACP, Layer2, MACAddressTable, PrivateVLAN, STPPriority, SpanningTree, StaticMAC, Toggle, VLAN

### ACC-CFG-005: Stacking applies and round trips

Phase 3 · level `fake` · **planned**

- **Config objects:** StackMember, Stacking, StackwiseVirtual

### ACC-CFG-006: Interfaces and every interface option apply and round trip

Phase 3 · level `fake` · **planned**

- **Config objects:** BFD, ChannelGroup, Dot1X, FHRPGroup, IPv4, IPv6, Interface, InterfaceEIGRP, InterfaceOSPF, InterfaceQoS, PoE, PortSTP, PortSecurity, StormControl, TrackRef

### ACC-CFG-007: Tunnels (GRE, IPsec VTI, DMVPN) apply and round trip

Phase 3 · level `fake` · **planned**

- **Config objects:** Keepalive, NHRP, NHS, Tunnel

### ACC-CFG-008: Routing (VRFs, static, OSPF, EIGRP, IS-IS) applies and round trips

Phase 3 · level `fake` · **planned**

- **Config objects:** EIGRP, ISIS, OSPF, OSPFArea, Redistribute, RouteTargets, Routing, StaticRoute, VRF

### ACC-CFG-009: BGP applies and round trips

Phase 3 · level `fake` · **planned**

- **Config objects:** AFNeighbor, Aggregate, BGP, BGPAddressFamily, BGPNeighbor, BGPTimers, PeerGroup

### ACC-CFG-010: Routing policy applies and round trips

Phase 3 · level `fake` · **planned**

- **Config objects:** ASPathEntry, ASPathList, CommunityEntry, CommunityList, PBRPolicy, Policy, PrefixList, PrefixListEntry, RouteMap, RouteMapEntry, RouteMapMatch, RouteMapSet

### ACC-CFG-011: Tracking, IP SLA, MPLS, segment routing and multicast apply and round trip

Phase 3 · level `fake` · **planned**

- **Config objects:** IGMPSnooping, IPSLA, LDP, MPLS, Multicast, PIM, PrefixSID, SLASchedule, SegmentRouting, TrackObject, Tracking

### ACC-CFG-012: Security (ACLs, object groups, zone firewall, CoPP, uRPF, PKI) applies and round trips

Phase 3 · level `fake` · **planned**

- **Config objects:** ACL, ACLEntry, CoPP, CoPPOverride, ObjectGroup, PortMatch, Security, Trustpoint, URPF, ZoneFirewall, ZoneMember, ZonePair, ZonePolicy, ZonePolicyClass

### ACC-CFG-013: VPN (IKEv2, IPsec, crypto maps, FlexVPN) applies and round trips

Phase 3 · level `fake` · **planned**

- **Config objects:** CryptoMap, DPD, FlexVPN, IKEAuth, IKEv2, IKEv2Keyring, IKEv2Policy, IKEv2Profile, IKEv2Proposal, IPsec, IPsecProfile, KeyringPeer, TransformSet, VPN

### ACC-CFG-014: NAT applies and round trips

Phase 3 · level `fake` · **planned**

- **Config objects:** DynamicNAT, NAT, NATPool, StaticNAT

### ACC-CFG-015: Services (NTP, syslog, SNMP, DHCP) apply and round trip

Phase 3 · level `fake` · **planned**

- **Config objects:** AddressRange, DHCPPool, DHCPRelay, DHCPServer, NTP, NTPKey, NTPServer, SNMP, SNMPCommunity, SNMPGroup, SNMPKey, SNMPTrapHost, SNMPUser, SNMPView, Services, Syslog, SyslogBuffer, SyslogHost

### ACC-CFG-016: QoS applies and round trips

Phase 3 · level `fake` · **planned**

- **Config objects:** ClassMap, ClassMatch, Police, PolicyClass, PolicyMap, QoS, QoSSet, Shape

### ACC-CFG-017: Visibility (NetFlow, SPAN, telemetry) applies and round trips

Phase 3 · level `fake` · **planned**

- **Config objects:** FlowExporter, FlowMonitor, FlowRecord, MonitorInterface, NetFlow, SPAN, SPANSource, Telemetry, TelemetryReceiver, TelemetrySubscription, Visibility

### ACC-CFG-018: Native escape hatches (yang, cli) apply idempotently

Phase 3 · level `fake` · **planned**

- **Config objects:** Native, NativeYANG

## Publisher

### ACC-PUB-001: Invalid config is never published

Phase 2 · level `fake` · **planned**

- **Given:** each invalid fixture
- **When:** POST /v1/bundles and gleip publish
- **Then:** rejected with the report; no bundle written to any sink
- **Features:** `publisher.invalid-never-published`

### ACC-PUB-002: Bundle is built, indexed and written to every sink

Phase 2 · level `fake` · **planned**

- **Given:** mock estate; local, push and GCS (fake) sinks
- **When:** publish
- **Then:** bundle golden matches; per-device index points at it; push goes only to each region's executor
- **Features:** `publisher.bundle`, `publisher.sink.local`, `publisher.sink.push`

### ACC-PUB-003: Previews never contain secret values

Phase 2 · level `fake` · **planned**

- **Given:** config with secret refs whose resolved values are registered
- **When:** publish
- **Then:** no registered value in bundle, previews, logs or results
- **Features:** `publisher.previews-no-secrets`, `security.secrets-never-logged`

### ACC-PUB-004: GCS sink and source round trip

Phase 4 · level `fake` · **planned**

- **Given:** fake GCS
- **When:** publish, then two executors in one region poll
- **Then:** each device applied once
- **Features:** `publisher.sink.gcs`, `executor.device-lock`

## Executor

### ACC-EXE-001: Executor touches only its own region

Phase 3 · level `fake` · **planned**

- **Given:** mock estate bundle, fake devices for every region
- **When:** executor --region us-central1 applies
- **Then:** other-region fakes receive zero requests
- **Features:** `executor.region-filter`

### ACC-EXE-002: Only changed devices are applied, and applying twice changes nothing

Phase 3 · level `fake` · **planned**

- **Given:** 3-device bundle, then the same bundle, then one device changed
- **When:** apply three times
- **Then:** first applies all, second writes nothing, third writes only the changed device
- **Features:** `executor.apply-changed-only`, `executor.idempotent`

### ACC-EXE-003: Drift guard policies

Phase 3 · level `fake` · **planned**

- **Given:** device changed out of band; volatile-only change; expected_base_sha256 mismatch; no baseline
- **When:** apply with on_drift block, warn, overwrite and on_missing_baseline block, adopt
- **Then:** block writes nothing and reports blocked_drift; volatile change passes; warn and overwrite apply; mismatch refused; adopt takes the live baseline
- **Features:** `executor.drift.block`, `executor.drift.warn`, `executor.drift.overwrite`, `executor.expected-base`, `executor.baseline.missing`

### ACC-EXE-004: Baseline accept adopts drift on purpose

Phase 3 · level `fake` · **planned**

- **Given:** blocked drift
- **When:** POST /v1/devices/{name}/baseline/accept, then apply
- **Then:** apply proceeds; the drift report is kept
- **Features:** `executor.baseline.accept`

### ACC-EXE-005: Failed post-check and mid-apply timeout roll back

Phase 3 · level `fake` · **planned**

- **Given:** fake that fails post-check, fake that stalls mid-apply, fake changed between check and apply
- **When:** apply
- **Then:** each fake ends equal to its backup; status failed or blocked_drift
- **Features:** `executor.rollback`, `executor.concurrent-change`

### ACC-EXE-006: Full scope makes the device equal the file and keeps management access

Phase 3 · level `fake` · **planned**

- **Given:** device with extra config; scope full
- **When:** apply
- **Then:** extra config removed; management access never dropped
- **Features:** `executor.scope-full`

### ACC-EXE-007: Secrets never in logs, diffs or results; insecure TLS warns

Phase 3 · level `fake` · **planned**

- **Given:** registered secret values; one device with tls_insecure
- **When:** plan and apply
- **Then:** no secret value in any output; a TLS warning per connection to that device
- **Features:** `security.secrets-never-logged`, `security.tls-insecure-warns`, `executor.transport.restconf`

## Apply order

### ACC-ORD-001: Referenced objects are created before their users

Phase 3 · level `fake` · **planned**

- **Given:** one change set adding a VRF, ACL, prefix list, route map, class and policy maps, VLAN, port-channel, track object, IKEv2 and IPsec chain, AAA servers, NTP keys, trustpoint, and every interface, routing and service that uses them
- **When:** apply to a fake that records each write in order
- **Then:** every object is written before any write that references it
- **Features:** `executor.order.create`
- **Config objects:** AAAGroup, AAAServer, ACL, ACLEntry, ClassMap, IKEv2Keyring, IKEv2Policy, IKEv2Profile, IKEv2Proposal, IPsecProfile, NTPKey, PolicyMap, PrefixList, RouteMap, RouteTargets, TrackObject, TransformSet, Trustpoint, VLAN, VRF

### ACC-ORD-002: Removals run in reverse dependency order

Phase 3 · level `fake` · **planned**

- **Given:** the same set, then a file with all of it removed (managed full)
- **When:** apply
- **Then:** every reference is cleared before the object it points to is deleted
- **Features:** `executor.order.remove`

### ACC-ORD-003: Management access changes apply last and never lock the executor out

Phase 3 · level `fake` · **planned**

- **Given:** change of management interface address, VRF, SSH settings, AAA method lists and vty access-class together with other changes
- **When:** apply
- **Then:** management writes come last; new access exists before old access is removed; the fake stays reachable after every write
- **Features:** `executor.order.management-last`

### ACC-ORD-004: Apply order is deterministic

Phase 3 · level `fake` · **planned**

- **Given:** the same change set with list items and map keys shuffled
- **When:** apply to fresh fakes 20 times
- **Then:** identical write sequences every time
- **Features:** `executor.order.deterministic`

### ACC-ORD-005: Firmware changes run alone

Phase 9 · level `fake` · **planned**

- **Given:** a firmware request and config changes in one bundle
- **When:** apply
- **Then:** config and firmware run as separate steps, never interleaved, with a post-version check between
- **Features:** `executor.firmware`
- **Config objects:** Firmware

## Poller

### ACC-POL-001: Poller never writes to a device

Phase 3 · level `fake` · **planned**

- **Given:** read-only wrapper around every driver
- **When:** capture every fixture device
- **Then:** zero write calls recorded
- **Features:** `poller.read-only`

### ACC-POL-002: Capture round trip gives an empty plan

Phase 3 · level `fake` · **planned**

- **Given:** fake XE seeded from real-format fixtures
- **When:** capture, validate, plan against the same device; then edit one field, apply, capture again
- **Then:** first plan empty; second capture differs only in that field
- **Features:** `poller.round-trip`
- **Config objects:** Facts, InventoryItem

### ACC-POL-003: Unmapped config and secrets are reported, never dropped or written

Phase 3 · level `fake` · **planned**

- **Given:** fixture with EEM applet, unknown lines and a plaintext key
- **When:** capture
- **Then:** CP1001-CP1003 for unmapped lines, kept in native; CP1005 and capture://unresolved for the key; key value absent from every output
- **Features:** `poller.unmapped-reported`, `poller.secrets-never-written`

### ACC-POL-004: Drift report against published intent

Phase 3 · level `fake` · **planned**

- **Given:** managed device changed out of band
- **When:** poll
- **Then:** drift report names each changed path
- **Features:** `poller.drift-report`

## Transports and platforms

### ACC-TRN-001: NETCONF confirmed-commit applies, rolls back on missed confirm, and falls back

Phase 5 · level `fake` · **planned**

- **Features:** `executor.transport.netconf`

### ACC-TRN-002: gNMI read path captures the same state as NETCONF

Phase 6 · level `fake` · **planned**

- **Features:** `executor.transport.gnmi-read`

### ACC-TRN-003: NX-OS via NX-API applies, checkpoints and rolls back, including NX-OS-only features

Phase 7 · level `fake` · **planned**

- **Features:** `executor.transport.nxapi`
- **Config objects:** NXOS, NativeNXAPI, SFlow, VNI, VPC, VXLANEVPN

### ACC-TRN-004: IOS XR applies with commit-confirmed and rolls back

Phase 8 · level `fake` · **planned**

- **Features:** `executor.transport.iosxr`

### ACC-TRN-005: Classic IOS over SSH CLI applies, captures and round trips

Phase 10 · level `fake` · **planned**

- **Features:** `executor.transport.ssh-cli`

## Tester

### ACC-TST-001: Test plan lists every derived check without contacting a device

Phase 3 · level `fake` · **planned**

- **Given:** mock estate bundle
- **When:** gleip test plan --output json
- **Then:** one check per derived rule (CT1001-CT4002) per device, golden matches; zero network connections
- **Notes:** slice 3c.1
- **Features:** `tester.plan`, `tester.derive`

### ACC-TST-002: Explicit checks merge with derived ones; skip and disable work

Phase 3 · level `fake` · **planned**

- **Given:** checks block with bgp min_prefixes_received, routes, interfaces expect any, skip CT4001, defaults disable CT4002
- **When:** gleip test plan
- **Then:** explicit checks added; CT4001 skipped on that device; CT4002 absent everywhere
- **Notes:** slice 3c.1
- **Features:** `tester.checks-block`

### ACC-TST-003: Checks that name objects the intent lacks are rejected

Phase 3 · level `fake` · **planned**

- **Given:** a check on an undefined neighbor; a check kind the platform lacks; a reachability target matching no device
- **When:** gleip validate
- **Then:** CV2017, CV3006 and CV4010 at the exact paths; exit 1
- **Notes:** slice 3c.1
- **Features:** `tester.checks-validated`

### ACC-TST-004: Editing checks never changes the device hash, so never causes an apply

Phase 3 · level `fake` · **planned**

- **Given:** a device, then the same device with its checks block changed
- **When:** validate both
- **Then:** resolved_sha256 identical
- **Notes:** slice 3c.1
- **Features:** `tester.checks-not-hashed`

### ACC-TST-005: Healthy network passes; each broken state fails with its code

Phase 3 · level `fake` · **planned**

- **Given:** fake XE whose state is healthy, then with an interface down, BGP Idle, static route missing, VLAN suspended, HSRP Init, tunnel down, no IPsec SA, NHRP unregistered, NTP unsynchronized, wrong software version
- **When:** gleip test run --region us-central1
- **Then:** healthy gives exit 0 and all pass; each break fails only its check with CT1001, CT2001, CT2003, CT1003, CT3001, CT3002, CT3003, CT3004, CT4001, CT4002 and exit 1
- **Notes:** slice 3c.2, IOS XE RESTCONF
- **Features:** `tester.run`

### ACC-TST-006: Tester never writes to a device

Phase 3 · level `fake` · **planned**

- **Given:** recording fakes on every transport; a reader that attempts a write
- **When:** run every check
- **Then:** zero write calls; the transport guard refuses the writing reader; SSH show allowlist rejects anything else
- **Features:** `tester.read-only`

### ACC-TST-007: Tester touches only its own region

Phase 3 · level `fake` · **planned**

- **Given:** mock estate, fakes for every region
- **When:** test run --region us-central1
- **Then:** other-region fakes receive zero requests
- **Features:** `tester.region-filter`

### ACC-TST-008: Unknown is never a pass

Phase 3 · level `fake` · **planned**

- **Given:** unreachable device, bad credentials, unparseable state, unsupported check, busy device
- **When:** test run
- **Then:** CT9001, CT9001, CT9003, CT9004, CT9005; result unknown; non-zero exit even with all else passing
- **Features:** `tester.unknown-never-pass`

### ACC-TST-009: Waits for convergence before failing

Phase 3 · level `fake` · **planned**

- **Given:** BGP that reaches Established 20 s after start
- **When:** test run --settle 5s --wait 60s, then --wait 10s
- **Then:** first passes; second fails CT2001 after the wait
- **Features:** `tester.run`

### ACC-TST-010: Runs after an apply, report only

Phase 3 · level `fake` · **planned**

- **Given:** executor apply of a change that leaves a BGP session down
- **When:** apply completes
- **Then:** a test report is attached to the job; the apply is not rolled back or marked failed (until the owner decides otherwise)
- **Notes:** depends on owner question 3 in docs/proposals/tester.md
- **Features:** `tester.after-apply`

### ACC-TST-011: Periodic runs on schedule with jitter and rate limits

Phase 3 · level `fake` · **planned**

- **Given:** tester serve with a short interval over 50 fake devices at 3 sites
- **When:** run for two intervals
- **Then:** each device tested once per interval; per-site concurrency never exceeded
- **Features:** `tester.periodic`

### ACC-TST-012: Reachability probes run only when allowed

Phase 3 · level `fake` · **planned**

- **Given:** reachability check
- **When:** test run without and with --allow-probes
- **Then:** without, skipped with a reason and no ping sent; with, CT5001 passes or fails from the fake
- **Notes:** depends on owner question 2
- **Features:** `tester.probes-opt-in`

### ACC-TST-013: Server, gRPC and CLI give byte-identical results

Phase 3 · level `fake` · **planned**

- **Given:** tester serve --region us-central1
- **When:** POST /v1/tests/plan, POST /v1/tests then GET /v1/tests/{id}, TesterService RPCs, and the CLI on the same input
- **Then:** identical result JSON; /v1/checks lists every CT code
- **Features:** `tester.server`, `tester.parity`

### ACC-TST-014: Keeps testing when everything outside its region is down

Phase 3 · level `fake` · **planned**

- **Given:** no publisher, no other region, bundle in local cache only
- **When:** test run
- **Then:** completes normally from the cache
- **Features:** `tester.static-stability`

### ACC-TST-015: State checks on NX-OS, IOS XR and classic IOS

Phase 7 · level `fake` · **planned**

- **Given:** fakes per platform
- **When:** test run
- **Then:** same derived checks pass and fail as on IOS XE; checks a platform cannot do report CT9004
- **Notes:** one mapping per platform phase (7 NX-OS, 8 IOS XR, 10 IOS)
- **Features:** `tester.platforms`

### ACC-TST-016: Lab run against real virtual devices

Phase 10 · level `lab` · **planned**

- **Given:** containerlab Cat8000v, XRd, Nexus 9000v from the mock estate
- **When:** apply, then test run
- **Then:** all derived checks pass; shutting a BGP peer fails CT2001
- **Features:** `tester.run`

## Feature index

| Feature | Cases |
| --- | --- |
| `validator.cli.validate` | ACC-VAL-001 |
| `validator.cli.stdin` | ACC-VAL-004 |
| `validator.cli.results-file` | ACC-VAL-005 |
| `validator.cli.exit-codes` | ACC-VAL-002, ACC-VAL-004 |
| `validator.region-filter` | ACC-VAL-003 |
| `validator.strict` | ACC-VAL-004 |
| `validator.schema` | ACC-VAL-006 |
| `validator.rules` | ACC-VAL-006 |
| `validator.server.http` | ACC-VAL-006 |
| `validator.server.tls-required` | ACC-VAL-007 |
| `validator.parity` | ACC-VAL-006 |
| `validator.rejects-invalid` | ACC-VAL-002 |
| `validator.controller-mode-rejected` | ACC-VAL-002 |
| `validator.secret-literal-rejected` | ACC-VAL-002 |
| `validator.model-limits` | ACC-VAL-008 |
| `validator.platform.frr` | ACC-VAL-016 |
| `validator.config-accepted` | ACC-CFG-000 |
| `validator.grpc` | ACC-VAL-009 |
| `publisher.invalid-never-published` | ACC-PUB-001 |
| `publisher.bundle` | ACC-PUB-002 |
| `publisher.sink.local` | ACC-PUB-002 |
| `publisher.sink.push` | ACC-PUB-002 |
| `publisher.sink.gcs` | ACC-PUB-004 |
| `publisher.previews-no-secrets` | ACC-PUB-003 |
| `executor.region-filter` | ACC-EXE-001 |
| `executor.apply-changed-only` | ACC-EXE-002 |
| `executor.idempotent` | ACC-EXE-002 |
| `executor.drift.block` | ACC-EXE-003 |
| `executor.drift.warn` | ACC-EXE-003 |
| `executor.drift.overwrite` | ACC-EXE-003 |
| `executor.expected-base` | ACC-EXE-003 |
| `executor.baseline.missing` | ACC-EXE-003 |
| `executor.baseline.accept` | ACC-EXE-004 |
| `executor.rollback` | ACC-EXE-005 |
| `executor.concurrent-change` | ACC-EXE-005 |
| `executor.order.create` | ACC-ORD-001 |
| `executor.order.remove` | ACC-ORD-002 |
| `executor.order.management-last` | ACC-ORD-003 |
| `executor.order.deterministic` | ACC-ORD-004 |
| `executor.device-lock` | ACC-PUB-004 |
| `executor.scope-full` | ACC-EXE-006 |
| `executor.transport.restconf` | ACC-EXE-007 |
| `executor.transport.netconf` | ACC-TRN-001 |
| `executor.transport.gnmi-read` | ACC-TRN-002 |
| `executor.transport.nxapi` | ACC-TRN-003 |
| `executor.transport.iosxr` | ACC-TRN-004 |
| `executor.transport.ssh-cli` | ACC-TRN-005 |
| `executor.firmware` | ACC-ORD-005 |
| `poller.read-only` | ACC-POL-001 |
| `poller.round-trip` | ACC-POL-002 |
| `poller.unmapped-reported` | ACC-POL-003 |
| `poller.secrets-never-written` | ACC-POL-003 |
| `poller.drift-report` | ACC-POL-004 |
| `tester.plan` | ACC-TST-001 |
| `tester.derive` | ACC-TST-001 |
| `tester.checks-block` | ACC-TST-002 |
| `tester.checks-validated` | ACC-TST-003 |
| `tester.checks-not-hashed` | ACC-TST-004 |
| `tester.run` | ACC-TST-005, ACC-TST-009, ACC-TST-016 |
| `tester.read-only` | ACC-TST-006 |
| `tester.region-filter` | ACC-TST-007 |
| `tester.unknown-never-pass` | ACC-TST-008 |
| `tester.after-apply` | ACC-TST-010 |
| `tester.periodic` | ACC-TST-011 |
| `tester.probes-opt-in` | ACC-TST-012 |
| `tester.server` | ACC-TST-013 |
| `tester.parity` | ACC-TST-013 |
| `tester.static-stability` | ACC-TST-014 |
| `tester.platforms` | ACC-TST-015 |
| `security.secrets-never-logged` | ACC-PUB-003, ACC-EXE-007 |
| `security.tls-verify-default` | ACC-VAL-007 |
| `security.tls-insecure-warns` | ACC-EXE-007 |
