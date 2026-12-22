---
title: Acceptance catalog
---

<!-- Generated from test/acceptance/catalog.yaml. Do not edit; run task docs:acceptance. -->

# Acceptance catalog

Every acceptance case, what it proves, and its status. Current phase: **1**. 448 cases: 31 implemented, 417 planned. See [how acceptance tests work](./index.md).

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

### ACC-VAL-017: SRv6 locators and static SIDs are checked, with FRR minimum versions

Phase 1 · level `fake` · **implemented** · `TestACCVAL017`

- **Given:** test/acceptance/testdata/all-fields/frr-srv6.yaml on FRR 10.7.1, then on 10.2.1, then with a SID outside its locator
- **When:** gleip validate -f &lt;file&gt; --output json
- **Then:** 10.7.1 is valid with no findings; 10.2.1 gives CV5102 for static SIDs; the stray SID gives CV2017
- **Features:** `validator.srv6`
- **Config objects:** SRv6, SRv6Locator, SRv6StaticSID

### ACC-VAL-009: Validator gRPC service gives the same report as the CLI

Phase 1 · level `fake` · **implemented** · `TestACCVAL009`

- **Given:** gleip validator serve --grpc-listen; every fixture, with and without region and strict
- **When:** Validate RPC and gleip validate --output json on the same input
- **Then:** valid, counts, every device (name, scope, hash) and every issue (code, severity, device, path, message) identical; valid matches the CLI exit code
- **Features:** `validator.grpc`, `validator.parity`

### ACC-VAL-010: ListRules matches gleip rules

Phase 1 · level `fake` · **implemented** · `TestACCVAL010`

- **Given:** running gRPC service
- **When:** ListRules RPC and gleip rules --output json
- **Then:** same codes in the same order with the same layer, severity and summary
- **Features:** `validator.grpc.rules`

### ACC-VAL-011: Invalid documents are reports, not RPC errors

Phase 1 · level `fake` · **implemented** · `TestACCVAL011`

- **Given:** a syntax error, an empty document, a document of another kind
- **When:** Validate RPC
- **Then:** a normal response with valid false and a CV1xxx issue; no RPC error
- **Features:** `validator.grpc.invalid-not-error`

### ACC-VAL-012: Document size limit holds over gRPC

Phase 1 · level `fake` · **implemented** · `TestACCVAL012`

- **Given:** GLEIP_VALIDATOR_MAX_BODY_BYTES=4096
- **When:** Validate with exactly 4096 bytes, then 4097
- **Then:** the first is answered; the second fails with ResourceExhausted
- **Features:** `validator.grpc.size-limit`

### ACC-VAL-013: gRPC uses TLS and clients must verify the server

Phase 1 · level `fake` · **implemented** · `TestACCVAL013`

- **Given:** serve with --tls-cert and --tls-key
- **When:** call from a client trusting the CA, one that does not, and a plaintext client
- **Then:** only the trusting client succeeds; no plaintext warning is logged
- **Features:** `validator.grpc.tls`, `security.tls-verify-default`

### ACC-VAL-014: Mutual TLS requires a client certificate

Phase 1 · level `fake` · **implemented** · `TestACCVAL014`

- **Given:** serve with --client-ca
- **When:** call without a client certificate, then with a CA-signed one
- **Then:** the first is refused; the second succeeds
- **Features:** `validator.grpc.mtls`

### ACC-VAL-015: Plaintext gRPC warns, and SIGTERM stops the server cleanly

Phase 1 · level `fake` · **implemented** · `TestACCVAL015`

- **Given:** serve with --insecure-http and --grpc-listen
- **When:** start, then send SIGTERM
- **Then:** a "without TLS" warning is logged; the process exits 0 within 15 s and the gRPC port closes
- **Features:** `validator.grpc.shutdown`, `security.tls-insecure-warns`

### ACC-VAL-018: A platform no plugin registers fails, never passes

Phase 1 · level `fake` · **implemented** · `TestACCVAL018`

- **Given:** the validator library imported with no vendor plugin (ADR-0056)
- **When:** validate the mock estate in-process
- **Then:** every device fails with CV3007 at target.platform, naming the plugin to import; the report is invalid
- **Features:** `validator.platform.not-in-build`

### ACC-VAL-019: A build carries only the vendors it selects

Phase 1 · level `fake` · **implemented** · `TestACCVAL019`

- **Given:** gleip built for one vendor, -tags gleip_custom,gleip_&lt;vendor&gt; (task build VENDORS=&lt;vendor&gt;, ADR-0056), for each indexed vendor
- **When:** validate the mock estate and the FRR router
- **Then:** a fixture of the vendor's own platforms is valid; any other fails with exit 1 and CV3007 naming the missing plugin
- **Features:** `validator.build.vendor-selection`

## Vendor version matrix

### ACC-VER-006: With no software version declared, a feature no supported release has is an error

Phase 1 · level `fake` · **implemented** · `TestACCVER006`

- **Given:** test/acceptance/testdata/version/frr-srv6-unset.yaml (no target.software_version) and the pinned catalog-old FRR profile, trains 10.0.x to 10.2.x
- **When:** gleip validate -f &lt;file&gt; --model-catalog test/acceptance/testdata/version/catalog-old --output json
- **Then:** SRv6 static SIDs give a CV5102 error saying no supported release has them; exit 1 (ADR-0053 decision 3)
- **Features:** `validator.model-limits`

### ACC-VER-007: With no software version declared, a feature only some supported releases have is a warning

Phase 1 · level `fake` · **implemented** · `TestACCVER007`

- **Given:** test/acceptance/testdata/version/frr-srv6-unset.yaml (no target.software_version) and the pinned catalog-mixed FRR profile, trains 10.2.x to 10.4.x
- **When:** gleip validate -f &lt;file&gt; --model-catalog test/acceptance/testdata/version/catalog-mixed --output json
- **Then:** SRv6 static SIDs and the uA behavior give CV5102 warnings naming 10.3.x and 10.4.x; no errors; exit 0 (ADR-0053 decision 3)
- **Features:** `validator.model-limits`

### ACC-VER-001: IOS XE validates at every supported train

Phase 2 · level `fake` · **implemented** · `TestACCVER001`

- **Given:** each IOS XE model profile with its software.supported trains, and a valid fixture holding that model
- **When:** validate the fixture at each train, at 0.0.1, and with an NX-API block added
- **Then:** no CV5102 on target.software_version and no other issue changes at any supported train; 0.0.1 gives CV5102; the NX-API block gives CV3002; a profile with no trains or no fixture fails
- **Features:** `versions.validator.iosxe`

### ACC-VER-002: NX-OS validates at every supported train

Phase 2 · level `fake` · **implemented** · `TestACCVER002`

- **Given:** each NX-OS model profile with its trains, and a valid fixture holding that model
- **When:** validate at each train, at 0.0.1, and with restconf turned on
- **Then:** as ACC-VER-001; restconf gives CV3002
- **Features:** `versions.validator.nxos`

### ACC-VER-003: IOS XR validates at every supported train

Phase 2 · level `fake` · **implemented** · `TestACCVER003`

- **Given:** each IOS XR model profile with its trains, and a valid fixture holding that model
- **When:** validate at each train, at 0.0.1, and with restconf turned on
- **Then:** as ACC-VER-001; restconf gives CV3002
- **Features:** `versions.validator.iosxr`

### ACC-VER-004: Classic IOS validates at every supported train

Phase 2 · level `fake` · **implemented** · `TestACCVER004`

- **Given:** each classic IOS model profile with its trains, and a valid fixture holding that model
- **When:** validate at each train, at 0.0.1, and with restconf turned on
- **Then:** as ACC-VER-001; restconf gives CV3002
- **Notes:** rebuild suffixes such as 15.2(7)E9 match train 15.2(7)E (GN-5)
- **Features:** `versions.validator.ios`

### ACC-VER-005: FRR validates at every supported train

Phase 1 · level `fake` · **implemented** · `TestACCVER005`

- **Given:** each FRR model profile with its trains, and a valid fixture holding that model
- **When:** validate at each train, at 0.0.1, and with restconf turned on
- **Then:** no CV5102 on target.software_version and no other issue changes at any supported train; 0.0.1 gives CV5102 and makes the config invalid (verified profile); restconf gives CV3002
- **Features:** `versions.validator.frr`

### ACC-VER-101: Every platform applies and round trips at every supported train, with the version detected

Phase 3 · level `fake` · **planned**

- **Given:** for each platform and train, a fake of that platform reporting that version, and the platform full fixture with no target.software_version (ADR-0053)
- **When:** apply, plan, capture
- **Then:** precheck accepts the detected train; version-gated features at or above their minimum apply, ones below it are refused at precheck with zero writes; the second plan is empty and the capture equals the resolved intent at every train
- **Notes:** IOS XE in phase 3; NX-OS 7, IOS XR 8, IOS 10; FRR and ADR-0047..0051 vendors in their own executor phase
- **Features:** `versions.apply`, `versions.detected`

### ACC-VER-102: Config types are gated by their minimum version per platform

Phase 2 · level `fake` · **planned**

- **Given:** the ADR-0036 platforms and min_version options on every config type
- **When:** validate each type at the train just below and at its min_version on each platform
- **Then:** below gives CV5102 naming the type and the minimum; at the minimum passes; a type with no platforms tag fails the catalog check
- **Notes:** needs the ADR-0036 proto options, which do not exist yet
- **Features:** `versions.min-version`

### ACC-VER-103: Real devices at each lab-available train apply and round trip

Phase 10 · level `lab` · **planned**

- **Given:** containerlab images of each train available for Cat8000v, XRd, Nexus 9000v and FRR
- **When:** apply the platform full fixture, plan, capture
- **Then:** empty plan and matching capture on each image
- **Features:** `versions.lab`

### ACC-VER-104: A device on a release outside software.supported is refused at precheck

Phase 3 · level `fake` · **planned**

- **Given:** a fixture with no target.software_version; a fake reporting a release not in the profile list
- **When:** apply, and gleip plan
- **Then:** status blocked_unsupported_version naming the detected release and the supported list; exit 4; zero writes
- **Features:** `executor.precheck.unsupported-version`

### ACC-VER-105: An unreadable version is refused, never assumed

Phase 3 · level `fake` · **planned**

- **Given:** fakes whose version output is empty, garbled, or in an unknown format; and a profile with no software.supported list
- **When:** apply
- **Then:** each is refused at precheck with blocked_unsupported_version and the cause; exit 4; zero writes
- **Features:** `executor.precheck.version-unparseable`

### ACC-VER-106: The detected version is recorded

Phase 3 · level `fake` · **planned**

- **Given:** a fixture with no target.software_version
- **When:** apply, then read results and GET /v1/jobs/{id}
- **Then:** both show the detected version and the supported train it matched
- **Features:** `executor.precheck.version-recorded`

### ACC-VER-107: Version formats parse per platform

Phase 3 · level `fake` · **planned**

- **Given:** fakes reporting 17.12.4 (IOS XE), 10.4(3) (NX-OS), 24.4.2 (IOS XR), 15.2(7)E9 (classic IOS) and 10.7.1 (FRR)
- **When:** apply against profiles listing the matching trains
- **Then:** each is matched to its train and accepted; a release one train outside each list is refused
- **Notes:** IOS XE in phase 3; NX-OS 7, IOS XR 8, IOS 10; FRR in its executor phase
- **Features:** `versions.detected`

### ACC-VER-108: A profile with no supported list skips the offline train check and precheck refuses the device

Phase 3 · level `fake` · **planned**

- **Given:** a model profile with no software.supported list, and a config for that model with no software_version
- **When:** validate, then apply against a fake
- **Then:** the validator runs no per-train check for that model; precheck refuses the device with blocked_unsupported_version, exit 4, zero writes
- **Features:** `versions.no-supported-list`

### ACC-VER-109: A device on an unlisted release may take a firmware-only upgrade to a supported release

Phase 9 · level `fake` · **planned**

- **Given:** a fake reporting a release outside software.supported; one bundle changing only firmware to a supported target_version, another also changing other intent
- **When:** apply each
- **Then:** the firmware-only bundle passes precheck and upgrades; the rest of the intent applies only after the reload, once the detected version is listed; the mixed bundle is refused before any write with blocked_unsupported_version
- **Features:** `versions.firmware-from-unlisted`

### ACC-VER-110: A supported release too old for a version-gated feature is refused before any write

Phase 3 · level `fake` · **planned**

- **Given:** a fake on a supported release below a feature's feature_min_version, and intent that uses that feature
- **When:** apply
- **Then:** status blocked_feature_version, exit 4, zero writes, naming the feature, its minimum and the detected version; the same intent on a release at or above the minimum applies
- **Features:** `executor.precheck.feature-version`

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

### ACC-PUB-005: Bundle carries everything an executor needs, and nothing it should not

Phase 2 · level `fake` · **planned**

- **Given:** mock estate with labels
- **When:** publish
- **Then:** metadata has id, created, validator_version, schema_version and labels; each device has target, resolved, resolved_sha256, render and report; report holds warnings only; golden matches apart from id and created
- **Features:** `publisher.bundle.contents`

### ACC-PUB-006: Resolved intent is the group merge with device overrides

Phase 2 · level `fake` · **planned**

- **Given:** mock estate (asr9k-eqx-dc2-core01 overrides the group snmp.location)
- **When:** publish
- **Then:** resolved snmp.location is the device value; group-only settings present on every device that uses the group; resolved_sha256 equals the validator report hash for the same device
- **Features:** `publisher.bundle.resolved`

### ACC-PUB-007: Same input gives the same bundle

Phase 2 · level `fake` · **planned**

- **Given:** the mock estate as YAML, as JSON, and with keys and groups reordered
- **When:** publish each
- **Then:** identical resolved and resolved_sha256 per device; bundle bytes identical apart from id and created
- **Features:** `publisher.bundle.deterministic`

### ACC-PUB-008: Per-device index points at the latest bundle, per region

Phase 2 · level `fake` · **planned**

- **Given:** two publishes where only one device changes
- **When:** read devices/&lt;region&gt;/&lt;device&gt;/current after each
- **Then:** every device points at the newest bundle; the unchanged devices keep the same resolved_sha256 so executors skip them
- **Features:** `publisher.bundle.index`, `executor.apply-changed-only`

### ACC-PUB-009: Labels pass through unvalidated

Phase 2 · level `fake` · **planned**

- **Given:** metadata.labels with arbitrary keys and values (change_ref, requested_by, unicode)
- **When:** publish, then an executor applies
- **Then:** labels appear unchanged in the bundle, the executor results and its log lines; no validation issue for any label
- **Features:** `publisher.bundle.labels`

### ACC-PUB-010: Previews are rendered per platform and match goldens

Phase 2 · level `fake` · **planned**

- **Given:** one device per platform plus native yang, nxapi and cli blocks
- **When:** publish
- **Then:** RESTCONF JSON for IOS XE, NX-API DME for NX-OS, NETCONF XML for IOS XR, CLI text for IOS; native blocks included; goldens match
- **Notes:** IOS XE in phase 2; other platforms add their renderer in 7, 8 and 10
- **Features:** `publisher.bundle.previews`

### ACC-PUB-011: Executor refuses a bundle it cannot trust

Phase 3 · level `fake` · **planned**

- **Given:** bundles with an unknown schema_version, a resolved block edited after publishing (hash no longer matches), and a missing field
- **When:** an executor loads each
- **Then:** each rejected before any device contact with a named reason; exit 4
- **Features:** `publisher.bundle.integrity`

### ACC-PUB-012: Bundles are write-once

Phase 2 · level `fake` · **planned**

- **Given:** a published bundle
- **When:** the sink is asked to write the same bundle id again, or a publish is retried
- **Then:** the stored bundle never changes; a retry creates a new id or returns the existing one unchanged
- **Features:** `publisher.bundle.write-once`

### ACC-PUB-013: CLI publish and the publisher server give the same bundle

Phase 2 · level `fake` · **planned**

- **Given:** the same config
- **When:** gleip publish -f cfg.yaml --sink file://dir, and POST /v1/bundles then GET /v1/bundles/{id}
- **Then:** bundles identical apart from id and created; same report and exit or HTTP status
- **Features:** `publisher.bundle.parity`

### ACC-PUB-014: A failing sink is reported and never leaves a half-written bundle

Phase 2 · level `fake` · **planned**

- **Given:** push to one region executor that returns 500; a local sink whose disk fills mid-write
- **When:** publish
- **Then:** other regions still receive the bundle; the result lists the failed sink and exits 1; no partial bundle file or index pointer is left behind
- **Features:** `publisher.bundle.sink-failure`

### ACC-PUB-015: Publishes a large estate

Phase 2 · level `fake` · **planned**

- **Given:** generated ConfigSet of 5000 devices across 50 regions and 2000 sites
- **When:** publish
- **Then:** succeeds within the time and memory budget recorded in the bench baseline; each region index lists only its devices
- **Features:** `publisher.bundle.scale`

### ACC-PUB-016: Local and push sinks store the same layout

Phase 2 · level `fake` · **planned**

- **Given:** a local folder sink and a push sink to a fake executor
- **When:** publish the mock estate
- **Then:** the folder holds bundles/&lt;id&gt;.json and devices/&lt;region&gt;/&lt;device&gt;/current for every device; the pushed body is byte-identical to bundles/&lt;id&gt;.json; ACC-PUB-024 holds the GCS sink to the same keys and bytes
- **Features:** `publisher.sink.layout`

### ACC-PUB-017: Local sink writes atomically

Phase 2 · level `fake` · **planned**

- **Given:** a local sink folder holding an earlier bundle
- **When:** publish and kill the publisher after the bundle temp file is written; publish and kill it after the bundle rename and before the index rename; then publish once with no kill
- **Then:** after each kill every file at a final name is complete and the index still points at an existing bundle; the first kill leaves only a temp file; the clean publish removes stale temp files, writes the bundle before its index and succeeds
- **Notes:** open questions - how a black-box test (ADR-0016) kills at exactly those two points, since the ADR-0055 chaos kill (docker kill) has no fixed timing; and how the clean publish treats a lock file the second kill leaves (ADR-0054 file:// locking)
- **Features:** `publisher.sink.local-atomic`, `publisher.sink.local`

### ACC-PUB-018: Local sink files are private, and a bad sink path fails only that sink

Phase 2 · level `fake` · **planned**

- **Given:** a local sink folder under umask 022; a sink path that does not exist; a sink path that is a regular file
- **When:** publish
- **Then:** bundle and index files have mode 0600 and folders 0700; each bad path fails only its sink, naming the path and the cause, exit 1 as in ACC-PUB-025, and creates nothing at that path
- **Features:** `publisher.sink.local-permissions`

### ACC-PUB-019: Push verifies the executor TLS certificate

Phase 2 · level `fake` · **planned**

- **Given:** push sinks to fake executors serving a trusted certificate, a certificate from an untrusted CA, a trusted certificate for another host name, an expired certificate, and plain HTTP
- **When:** publish to the trusted sink together with each other sink in turn, then to the plain HTTP one again with the sink's explicit lab-only plain-HTTP opt-in
- **Then:** the trusted sink succeeds; each bad certificate fails that sink naming certificate verification, exit 1 as in ACC-PUB-014, and its executor receives no request; plain HTTP is refused before any request to any sink with exit 3 naming the opt-in; with the opt-in it is sent and one warning is logged per push; the opt-in never skips certificate verification
- **Features:** `publisher.sink.push-tls`, `security.tls-verify-default`

### ACC-PUB-020: Push retries transient failures, not rejections

Phase 2 · level `fake` · **planned**

- **Given:** a retry policy of 3 attempts with a short backoff; push sinks to fake executors that answer 503 twice then 202, always 503, and 422
- **When:** publish once to all three
- **Then:** the first receives the same bundle id on all three attempts, stores it once, and the result records 3 attempts; the always-503 sink is reported failed after exactly 3 attempts; the 422 gets one attempt and is reported failed with the executor message; the publish exits 1
- **Features:** `publisher.sink.push-retry`

### ACC-PUB-021: Push reaches every executor of each region in the bundle, and no other

Phase 2 · level `fake` · **planned**

- **Given:** a region map with two executors each for r1 and r2, one for r4 and none for r3; a bundle with devices in r1, r2 and r3 and none in r4
- **When:** publish
- **Then:** each of the four r1 and r2 executors receives exactly one push, all with identical bytes; the r4 executor receives nothing; r3 is reported unmapped and the publish exits 1; ACC-EXE-044 covers one executor per region
- **Features:** `publisher.sink.push-routing`, `executor.region.publisher-routing`

### ACC-PUB-022: GCS writes use generation match

Phase 4 · level `fake` · **planned**

- **Given:** a fake GCS that enforces ifGenerationMatch and holds the first index write until both publishers have read the index generation; two publishers publishing different bundles to the same device index
- **When:** publish from both
- **Then:** every bundle object is created with ifGenerationMatch=0 and an existing name is never overwritten; no write is unconditional and every index write carries the generation it read; the second index write fails with 412, re-reads and retries; the final index points at the bundle with the later created time and never moves back
- **Features:** `publisher.sink.gcs-generation`, `publisher.bundle.write-once`

### ACC-PUB-023: GCS authentication failures are clear and never logged with secrets

Phase 4 · level `fake` · **planned**

- **Given:** a working local sink beside a fake GCS sink with no ADC credentials at all; the same with a registered token the fake rejects with 401; and with one it rejects with 403; each token and key is a registered secret
- **When:** publish at log level trace
- **Then:** each case fails only the GCS sink with a cause that tells the three apart (no credentials, rejected, not permitted), exit 1; no registered token, key or Authorization header value appears in any log line, result or error output
- **Features:** `publisher.sink.gcs-auth`, `security.secrets-never-logged`

### ACC-PUB-024: The GCS index is what executors read

Phase 4 · level `fake` · **planned**

- **Given:** the same publish to a fake GCS and to a local sink; an executor for one region sourcing from the fake GCS
- **When:** the executor polls
- **Then:** keys and bytes under bundles/ and devices/ equal those of the local sink; the fake request log shows the executor listing devices/&lt;region&gt;/, then reading each current and the bundle it names, and nothing under other regions; its results name that bundle id for each device
- **Features:** `publisher.sink.gcs-index`, `publisher.bundle.index`

### ACC-PUB-025: Several sinks in one publish report per sink

Phase 2 · level `fake` · **planned**

- **Given:** a local sink, a working push sink and a push sink to an executor that answers 500 (the GCS sink joins in phase 4)
- **When:** publish, then publish again after the executor recovers
- **Then:** the first result lists each sink with ok or failed and cause, the working sinks complete, exit 1; after the second every sink holds each bundle id once and unchanged (ACC-PUB-012), every index points at an existing bundle, the recovered sink holds the new bundle, exit 0
- **Features:** `publisher.sink.multi`, `publisher.sink.status`, `publisher.sink.idempotent`

### ACC-PUB-026: Sinks are configured by flag, environment, env file or config file

Phase 2 · level `fake` · **planned**

- **Given:** four different file:// folders, A by --sink, B by GLEIP_PUBLISHER_SINKS, C by a GLEIP_PUBLISHER_SINKS line in an --env-file, D by the config file
- **When:** gleip publish with all four, then with each higher source removed in turn; then an unknown scheme (ftp://x), a push URL with no host, and no sink at all, each at start-up of the publisher server and in gleip publish; from phase 4 also gs:// with no bucket
- **Then:** the bundle lands only in A, then only in B, then only in C, then only in D, and the result lists the effective sinks; each bad value exits 3 naming the cause before anything is written to any sink; no sink at all exits 3 naming the missing key, as ADR-0054 states for every required key
- **Features:** `publisher.sink.config`

### ACC-PUB-027: Nothing a sink writes holds a secret value

Phase 2 · level `fake` · **planned**

- **Given:** a config with secret refs whose values are registered; any credential the push sink uses is registered too
- **When:** publish to the local and push sinks at log level trace, and scan every written object, push request body and header (apart from the push's own authentication), log line, result and error (the GCS sink joins through ACC-PUB-023)
- **Then:** only ref strings appear; no registered value appears anywhere scanned
- **Features:** `publisher.sink.no-secrets`, `publisher.previews-no-secrets`

### ACC-PUB-028: Publisher server endpoints

Phase 2 · level `fake` · **planned**

- **Given:** publisher serve
- **When:** POST /v1/bundles, GET /v1/bundles/{id}, POST /v1/validate, GET /v1/schema, /healthz, /readyz, /version, /metrics
- **Then:** /healthz, /readyz, /version and /metrics answer 200 (/metrics in Prometheus text); each /v1 route answers with its documented status; unknown routes 404; wrong methods 405
- **Features:** `publisher.server.endpoints`

### ACC-PUB-029: Publisher validate endpoint equals the validator

Phase 2 · level `fake` · **planned**

- **Given:** the same document
- **When:** POST /v1/validate on the publisher and on the validator server, and gleip validate
- **Then:** report bodies byte-identical in all three (as in ACC-VAL-006); the two servers return the same HTTP status
- **Features:** `publisher.server.validate-parity`, `validator.parity`

### ACC-PUB-030: Publisher API uses verified TLS and optional mTLS

Phase 2 · level `fake` · **planned**

- **Given:** publisher serve with --tls-cert and --tls-key, then with --client-ca added, then with --insecure-http
- **When:** call over plain HTTP, from a client that does not trust the server certificate, from one that does; with --client-ca also with no client certificate, one signed by another CA, and one signed by the client CA
- **Then:** with TLS only the trusting client succeeds; with --client-ca only the CA-signed client certificate succeeds; with --insecure-http plain HTTP works and a warning is logged
- **Features:** `publisher.server.tls`, `security.tls-verify-default`

### ACC-PUB-031: Publisher rejects oversized and malformed requests

Phase 2 · level `fake` · **planned**

- **Given:** a body over max_body_bytes, a wrong content type, and a document with a YAML syntax error
- **When:** POST /v1/bundles
- **Then:** 413, 415 and 422 (the report holds CV1001); no bundle is written to any sink and no index changes
- **Features:** `publisher.server.limits`

### ACC-PUB-032: Publisher shuts down without half-published bundles

Phase 2 · level `fake` · **planned**

- **Given:** a publish in progress
- **When:** send SIGTERM
- **Then:** the publish finishes, or stops with no sink holding a partial bundle or an index pointer to a missing bundle; the process exits 0 within shutdown_timeout
- **Features:** `publisher.server.shutdown`, `publisher.bundle.sink-failure`

### ACC-PUB-033: Publisher metrics and request ids

Phase 2 · level `fake` · **planned**

- **Given:** a valid publish, an invalid publish, and a publish whose push sink answers 500
- **When:** GET /metrics and read logs
- **Then:** counts of published, rejected and failed-sink publishes; every log line of those three requests has request_id, and bundle_id once one exists; labels hold no device names, paths, config text or secrets
- **Features:** `publisher.server.metrics`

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

### ACC-EXE-008: Drift guard defaults are block, for drift and for a missing baseline

Phase 3 · level `fake` · **planned**

- **Given:** executor with no drift settings in its config or the bundle; one drifted device, one device with no baseline
- **When:** apply
- **Then:** both blocked with zero write calls; statuses blocked_drift and blocked_no_baseline; exit 4
- **Features:** `executor.drift.defaults`, `executor.drift.block`, `executor.baseline.missing`

### ACC-EXE-009: Fast check and full check agree, and the full check runs when the fast one cannot decide

Phase 3 · level `fake` · **planned**

- **Given:** fakes exposing a config-change counter (XE), a checksum (NX-OS) and a commit ID (XR), unchanged and changed; one fake with no fast check
- **When:** apply
- **Then:** unchanged fast marker skips the full read; changed marker triggers the full read; a changed marker with only volatile differences passes; no fast check falls back to the full read
- **Notes:** XE in phase 3, NX-OS in 7, XR in 8
- **Features:** `executor.drift.fast-check`

### ACC-EXE-010: Per-device drift policy in the bundle overrides the executor default

Phase 3 · level `fake` · **planned**

- **Given:** executor default block; bundle sets on_drift warn on device A and overwrite on device B; both drifted
- **When:** apply
- **Then:** A applies and logs a drift warning with the diff; B applies and the result records that drift was overwritten; neither is silent
- **Features:** `executor.drift.per-device-policy`, `executor.drift.warn`, `executor.drift.overwrite`

### ACC-EXE-011: expected_base_sha256 acts like If-Match

Phase 3 · level `fake` · **planned**

- **Given:** bundle device with expected_base_sha256 equal to the live hash, then different, then absent
- **When:** apply each
- **Then:** equal applies; different is refused (blocked_stale_base, zero writes) even with on_drift overwrite; absent falls back to the baseline check
- **Features:** `executor.expected-base`

### ACC-EXE-012: Missing baseline adopt takes the live config, then applies

Phase 3 · level `fake` · **planned**

- **Given:** device with no baseline; on_missing_baseline adopt
- **When:** apply
- **Then:** live config stored as baseline first (recorded as adopted), then the change applies; a later out-of-band change is caught as drift
- **Features:** `executor.baseline.missing`

### ACC-EXE-013: Drift report is written to results and the job, redacted

Phase 3 · level `fake` · **planned**

- **Given:** drifted device whose drift includes a changed secret
- **When:** apply (blocked)
- **Then:** results/&lt;region&gt;/&lt;device&gt;/&lt;bundle&gt;.json and GET /v1/jobs/{id} carry the baseline-vs-live diff by path; secret values appear in neither
- **Features:** `executor.drift.report`, `security.secrets-never-logged`

### ACC-EXE-014: One drifted device does not stop the others

Phase 3 · level `fake` · **planned**

- **Given:** 3-device bundle, one drifted
- **When:** apply
- **Then:** two devices applied; the drifted one blocked; exit 1 (partial); per-device statuses in results
- **Features:** `executor.drift.partial`

### ACC-EXE-015: Drift check is available on its own, from CLI and server

Phase 3 · level `fake` · **planned**

- **Given:** drifted and clean devices
- **When:** gleip drift check --device d --region r, and POST /v1/devices/{name}/drift-check
- **Then:** same result JSON from both; zero writes; exit 4 when drifted, 0 when clean
- **Features:** `executor.drift.check-command`

### ACC-EXE-016: Planning a drifted device never writes

Phase 3 · level `fake` · **planned**

- **Given:** drifted device
- **When:** POST /v1/plan and gleip plan
- **Then:** plan reports the drift and what would be applied; zero write calls
- **Features:** `executor.drift.plan-read-only`

### ACC-EXE-017: No window between drift check and apply

Phase 5 · level `fake` · **planned**

- **Given:** a change injected on the fake between the drift check and the first write
- **When:** apply over NETCONF (lock held), then over RESTCONF (no lock)
- **Then:** NETCONF rejects the outside change while locked and applies cleanly; RESTCONF post-check finds live != baseline + change, rolls back, status blocked_drift
- **Notes:** RESTCONF half is also covered in phase 3 by ACC-EXE-005
- **Features:** `executor.drift.lock-window`, `executor.concurrent-change`

### ACC-EXE-018: Baseline moves only after a successful apply, and history is kept

Phase 3 · level `fake` · **planned**

- **Given:** a device with baseline B1
- **When:** apply that passes post-check, then apply that fails post-check and rolls back
- **Then:** first stores B2 (with bundle id, transport, time) and keeps B1 in history; second leaves B2 as current
- **Features:** `executor.baseline.stored-after-success`

### ACC-EXE-019: Stored baselines do not leak secrets

Phase 3 · level `fake` · **planned**

- **Given:** device config with passwords, keys and communities, real values registered
- **When:** apply, then read the baseline store
- **Then:** human-readable baseline copy is redacted; full copy is encrypted at rest or local only; GET /v1/devices/{name} never returns secret values
- **Features:** `executor.baseline.protected`, `security.secrets-never-logged`

### ACC-EXE-020: No backup, no apply

Phase 3 · level `fake` · **planned**

- **Given:** a fake whose running-config read fails, and one whose backup cannot be stored
- **When:** apply
- **Then:** zero writes on both; status failed with the reason; exit 4
- **Features:** `executor.rollback.backup-first`

### ACC-EXE-021: A rollback is verified, not assumed

Phase 3 · level `fake` · **planned**

- **Given:** post-check failure on a fake
- **When:** apply
- **Then:** after rollback the executor re-reads the config; its normalized hash equals the backup hash; the result records both hashes
- **Features:** `executor.rollback.verified`, `executor.rollback`

### ACC-EXE-022: RESTCONF rollback restores the backup with configure replace

Phase 3 · level `fake` · **planned**

- **Given:** IOS XE fake over RESTCONF that fails post-check
- **When:** apply
- **Then:** configure replace of the stored backup runs; the log says RESTCONF has no candidate; device equals backup
- **Features:** `executor.rollback.restconf`

### ACC-EXE-023: Confirmed commit undoes the change when the executor cannot confirm

Phase 5 · level `fake` · **planned**

- **Given:** NETCONF (IOS XE, IOS XR) and IOS XR native commit-confirmed fakes; the device becomes unreachable right after commit
- **When:** apply
- **Then:** the executor never confirms; the fake reverts when its timer expires; the executor reports rolled_back_by_device after it reconnects
- **Notes:** IOS XR native commit-confirmed in phase 8
- **Features:** `executor.rollback.confirm-timer`

### ACC-EXE-024: NX-OS rolls back to its checkpoint

Phase 7 · level `fake` · **planned**

- **Given:** NX-API fake that fails post-check
- **When:** apply
- **Then:** a named checkpoint is taken before the first write and rolled back to; the log notes NX-OS has no confirm timer; the checkpoint is deleted afterwards
- **Features:** `executor.rollback.nxos-checkpoint`

### ACC-EXE-025: Classic IOS uses configure replace when archive is set, and says when it cannot

Phase 10 · level `fake` · **planned**

- **Given:** IOS fakes with and without archive configured
- **When:** apply that fails post-check
- **Then:** with archive, configure replace restores the backup; without, reverse commands run, the result is marked rollback best_effort, and the hash check reports any difference
- **Features:** `executor.rollback.ios`

### ACC-EXE-026: A dropped connection mid-apply still ends rolled back

Phase 3 · level `fake` · **planned**

- **Given:** a fake that drops the session after write 3 of 8, then accepts new sessions
- **When:** apply
- **Then:** the executor reconnects, rolls back writes 1-3, verifies against the backup; status failed with the cause
- **Features:** `executor.rollback.connection-lost`

### ACC-EXE-027: An executor that crashes mid-apply recovers on restart

Phase 3 · level `fake` · **planned**

- **Given:** the executor process is killed (SIGKILL) after write 4 of 8
- **When:** the executor restarts
- **Then:** it finds the unfinished job in its journal before taking new work, rolls the device back to the backup and verifies it; the device is never left half-applied
- **Features:** `executor.rollback.crash-recovery`

### ACC-EXE-028: SIGTERM during an apply finishes or rolls back, never stops halfway

Phase 3 · level `fake` · **planned**

- **Given:** an apply in progress with --shutdown-timeout 5s, once with a fast fake and once with a fake too slow to finish
- **When:** send SIGTERM
- **Then:** the fast apply completes and is reported; the slow one rolls back within the timeout; the process then exits 0
- **Features:** `executor.rollback.shutdown`

### ACC-EXE-029: A failed rollback is loud and blocks further applies

Phase 3 · level `fake` · **planned**

- **Given:** a fake that rejects the rollback itself
- **When:** apply that fails post-check
- **Then:** status rollback_failed with the diff between backup and live; exit 2; a metric and an error log; later bundles for that device are refused until a baseline accept
- **Features:** `executor.rollback.failed`

### ACC-EXE-030: Rollback is reported step by step, without secrets

Phase 3 · level `fake` · **planned**

- **Given:** a rolled-back apply whose change included a secret
- **When:** read results/&lt;region&gt;/&lt;device&gt;/&lt;bundle&gt;.json and GET /v1/jobs/{id}
- **Then:** both list the failed step, the cause, each undo step in order and the verify result; no secret value appears
- **Features:** `executor.rollback.report`, `security.secrets-never-logged`

### ACC-EXE-031: One device rolling back does not affect the others

Phase 3 · level `fake` · **planned**

- **Given:** 3-device bundle where one device fails post-check
- **When:** apply
- **Then:** the other two stay applied with new baselines; only the failed device rolls back; exit 1
- **Features:** `executor.rollback.isolated`, `executor.drift.partial`

### ACC-EXE-032: A failed firmware upgrade returns to the previous image

Phase 9 · level `fake` · **planned**

- **Given:** firmware upgrade whose new image fails the post-version check or never comes back after reload
- **When:** apply
- **Then:** the previous image is activated, the device reloads into it and reports the old version; status failed; config untouched
- **Features:** `executor.rollback.firmware`, `executor.firmware`

### ACC-EXE-033: Real devices roll back cleanly

Phase 10 · level `lab` · **planned**

- **Given:** containerlab Cat8000v, XRd and Nexus 9000v
- **When:** apply a change that fails a forced post-check, on each transport each platform supports
- **Then:** each device ends equal to its backup by hash
- **Features:** `executor.rollback.lab`

### ACC-EXE-034: The executor will not start without a region

Phase 3 · level `fake` · **planned**

- **Given:** no --region flag, no GLEIP_EXECUTOR_REGION, no region in the config file; then an empty string
- **When:** gleip executor serve, and gleip apply
- **Then:** both exit 3 with a message naming the three ways to set it; no source is read and no device contacted
- **Features:** `executor.region.required`

### ACC-EXE-035: Each region acts on exactly its devices in the mock estate

Phase 3 · level `fake` · **planned**

- **Given:** the mock estate bundle and fakes for every device
- **When:** run executors for us-central1, us-east4 and us-west1
- **Then:** they act on 3, 1 and 1 devices; each device is contacted by exactly one executor
- **Features:** `executor.region.counts`, `executor.region-filter`

### ACC-EXE-036: Out-of-region devices are reported, never contacted

Phase 3 · level `fake` · **planned**

- **Given:** a bundle with devices in three regions
- **When:** executor --region us-central1 applies
- **Then:** results and the job list the other devices with status out_of_region and no diff; no connection, DNS lookup or credential read happens for them
- **Features:** `executor.region.reported`

### ACC-EXE-037: Region match is exact

Phase 3 · level `fake` · **planned**

- **Given:** devices with region US-Central1, us-central1 (with a trailing space), us-central and us-central1-a
- **When:** executor --region us-central1 runs
- **Then:** none of them is acted on; the executor never matches by prefix, case or trimmed whitespace
- **Features:** `executor.region.exact-match`

### ACC-EXE-038: A bundle with no devices for this region is a no-op

Phase 3 · level `fake` · **planned**

- **Given:** a bundle whose devices are all in other regions
- **When:** apply
- **Then:** exit 0, status no_change; every device listed out_of_region; nothing written to the device index for this region
- **Features:** `executor.region.no-devices`

### ACC-EXE-039: A device whose live identity says another region is refused

Phase 3 · level `fake` · **planned**

- **Given:** a device listed in us-central1 whose management address answers as a device the inventory places in us-east4
- **When:** apply
- **Then:** precheck fails on hostname or serial mismatch; zero writes; status failed with both identities
- **Features:** `executor.region.mismatch-guard`

### ACC-EXE-040: Device endpoints refuse other-region devices

Phase 3 · level `fake` · **planned**

- **Given:** executor --region us-central1
- **When:** POST /v1/plan, GET /v1/devices/{name}, drift-check and baseline accept for a us-east4 device
- **Then:** each answers 404 or 409 naming the device region; nothing is contacted or changed
- **Features:** `executor.region.endpoints`

### ACC-EXE-041: CLI and server filter the same way

Phase 3 · level `fake` · **planned**

- **Given:** the mock estate bundle
- **When:** gleip apply --region us-central1, and executor serve --region us-central1 with POST /v1/bundles
- **Then:** identical per-device results, including the out_of_region entries
- **Features:** `executor.region.parity`

### ACC-EXE-042: Region setting precedence

Phase 3 · level `fake` · **planned**

- **Given:** region set by flag, GLEIP_EXECUTOR_REGION and the config file, in every combination
- **When:** start the executor
- **Then:** flag wins, then environment, then file; the region in force is logged at startup and shown by /version or /readyz
- **Features:** `executor.region.config-source`

### ACC-EXE-043: The executor reads and writes only its region paths

Phase 4 · level `fake` · **planned**

- **Given:** a shared local or GCS store holding indexes, results and baselines for three regions
- **When:** executor --region us-central1 applies
- **Then:** it reads only devices/us-central1/ and writes only results/us-central1/, baselines/us-central1/ and backups/us-central1/
- **Features:** `executor.region.storage`

### ACC-EXE-044: The publisher pushes each region only to its executor

Phase 2 · level `fake` · **planned**

- **Given:** publisher with a region to executor URL map for three regions; a bundle touching two of them
- **When:** publish
- **Then:** only the two matching executors receive a push; an unmapped region is reported and publishes nowhere
- **Features:** `executor.region.publisher-routing`, `publisher.sink.push`

### ACC-EXE-045: Moving a device to another region hands it over

Phase 4 · level `fake` · **planned**

- **Given:** a device managed in us-central1 with a baseline; a new bundle lists it in us-east4
- **When:** both executors process the new bundle
- **Then:** us-central1 reports it out_of_region and no longer touches it; us-east4 treats it as missing baseline (block or adopt per policy); never both executors at once
- **Features:** `executor.region.move`, `executor.baseline.missing`

### ACC-EXE-046: One job per device inside one executor

Phase 3 · level `fake` · **planned**

- **Given:** one executor; two bundles for the same device pushed 10 ms apart
- **When:** both are processed
- **Then:** the second waits until the first finishes, then runs against the new baseline; the fake never sees two sessions at once
- **Features:** `executor.lock.local`, `executor.device-lock`

### ACC-EXE-047: The lock covers the whole workflow

Phase 3 · level `fake` · **planned**

- **Given:** a fake recording session times and the lock store recording holds
- **When:** apply that ends with post-check and baseline store, and one that ends with rollback
- **Then:** the lock is taken before precheck and released only after the new baseline is stored or the rollback is verified
- **Features:** `executor.lock.held-through`

### ACC-EXE-048: Two executors in one region apply each device once

Phase 4 · level `fake` · **planned**

- **Given:** two executors for us-central1 sharing a GCS lock store; 20 fakes; both receive the same bundle
- **When:** both process it at the same time
- **Then:** each device applied exactly once; the other executor reports it locked_by with the holder id and skips it, or applies nothing because the plan is empty
- **Features:** `executor.lock.contention`, `executor.device-lock`

### ACC-EXE-049: The GCS lock is a lease with generation match

Phase 4 · level `fake` · **planned**

- **Given:** a fake GCS honouring ifGenerationMatch
- **When:** two executors race to create the same lock object
- **Then:** exactly one create succeeds (the other gets 412); the object holds holder id, job id, bundle id and expiry
- **Features:** `executor.lock.lease`

### ACC-EXE-050: Long jobs renew the lease

Phase 4 · level `fake` · **planned**

- **Given:** lease 10 s; an apply that takes 35 s (a slow fake, or a firmware reload)
- **When:** apply while a second executor keeps trying
- **Then:** the holder renews before expiry; the second executor never gets the lock during the job
- **Features:** `executor.lock.renew`

### ACC-EXE-051: An executor that loses its lease stops writing

Phase 4 · level `fake` · **planned**

- **Given:** lease renewals fail (lock store unreachable, or the object was taken over)
- **When:** the lease expires mid-apply
- **Then:** the executor makes no further write, rolls back what it applied if it can still reach the device, and reports lock_lost
- **Features:** `executor.lock.lost`

### ACC-EXE-052: A crashed holder does not block the device forever

Phase 4 · level `fake` · **planned**

- **Given:** an executor killed (SIGKILL) while holding a lock
- **When:** a second executor tries after the lease expires; the first restarts
- **Then:** the second takes the lock only after expiry and first finishes the crashed job recovery (ACC-EXE-027); the restarted first finds its lease gone and does not write
- **Features:** `executor.lock.crash`, `executor.rollback.crash-recovery`

### ACC-EXE-053: Locks are released on every path

Phase 3 · level `fake` · **planned**

- **Given:** jobs ending in success, no_change, blocked_drift, precheck failure, rollback and a panic in a driver
- **When:** each finishes
- **Then:** the lock is released every time; a holder deletes only its own lock (generation match), never another executor lock
- **Features:** `executor.lock.release`

### ACC-EXE-054: No lock store, no apply

Phase 4 · level `fake` · **planned**

- **Given:** a lock store that returns errors or times out
- **When:** apply
- **Then:** zero writes to any device; status blocked_lock_unavailable; exit 4; never treated as "no lock held"
- **Features:** `executor.lock.store-down`

### ACC-EXE-055: Read-only work does not take the write lock

Phase 4 · level `fake` · **planned**

- **Given:** a device locked by a running apply
- **When:** POST /v1/plan, drift-check, and a poller capture run
- **Then:** plan and drift-check answer 409 naming the lock holder and job id, never a result read mid-apply; a poller capture is not blocked by an apply lock, only by another capture
- **Features:** `executor.lock.read-only`

### ACC-EXE-056: Lock state is visible

Phase 4 · level `fake` · **planned**

- **Given:** a device locked by a running job
- **When:** GET /v1/devices/{name} and /metrics
- **Then:** the device shows holder, job id, bundle id and expiry; metrics show held locks, waits and contention count
- **Features:** `executor.lock.visible`

### ACC-EXE-057: Locks are per device, not per bundle or site

Phase 3 · level `fake` · **planned**

- **Given:** a 10-device bundle where one device is locked by another job
- **When:** apply
- **Then:** the 9 free devices proceed in parallel up to the worker limit; only the locked device waits or is skipped
- **Features:** `executor.lock.per-device`

### ACC-EXE-058: Every config field is idempotent

Phase 3 · level `fake` · **planned**

- **Given:** the all-fields set (device-all-options.yaml and test/acceptance/testdata/all-fields), each device on a fake of its platform
- **When:** apply, then plan, then apply again
- **Then:** the plan is empty and the second apply makes zero write calls; a field that keeps producing a diff fails with its path
- **Notes:** IOS XE fields in phase 3; NX-OS, IOS XR and IOS fields in phases 7, 8 and 10
- **Features:** `executor.idempotent.every-field`

### ACC-EXE-059: Idempotent on every platform

Phase 7 · level `fake` · **planned**

- **Given:** the mock estate device for each platform
- **When:** apply twice
- **Then:** second apply writes nothing on IOS XE, NX-OS, IOS XR and classic IOS
- **Notes:** IOS XE in phase 3; NX-OS 7, IOS XR 8, IOS 10
- **Features:** `executor.idempotent.platforms`

### ACC-EXE-060: Idempotent on every transport, and across transports

Phase 5 · level `fake` · **planned**

- **Given:** one IOS XE device reachable by RESTCONF, NETCONF and SSH CLI
- **When:** apply by one transport, then plan and apply by each of the others
- **Then:** every plan is empty and no transport writes; the stored hash does not depend on the transport used
- **Notes:** SSH CLI half in phase 10
- **Features:** `executor.idempotent.transports`

### ACC-EXE-061: Same bundle hash but a different live config is not skipped silently

Phase 3 · level `fake` · **planned**

- **Given:** a device applied from bundle B; then changed out of band
- **When:** bundle B is delivered again
- **Then:** the executor does not skip on hash alone; the drift guard reports blocked_drift (default), or the change is re-applied with on_drift overwrite or reconcile_drift true
- **Features:** `executor.idempotent.hash-unchanged-live-changed`, `executor.drift.block`

### ACC-EXE-062: Device defaults and normalisation never cause a diff

Phase 3 · level `fake` · **planned**

- **Given:** intent that sets values equal to device defaults, short interface names, upper and lower case, CIDR vs mask, ranges vs lists of VLANs
- **When:** apply twice
- **Then:** the second plan is empty; the device form and the intent form compare equal
- **Features:** `executor.idempotent.device-defaults`

### ACC-EXE-063: Order of unordered lists does not matter; order of ordered lists does

Phase 3 · level `fake` · **planned**

- **Given:** NTP servers, VLANs and trunk VLANs reordered in the bundle; ACL entries and route-map entries reordered by sequence number
- **When:** apply the reordered bundle
- **Then:** zero writes for the unordered lists; ACL and route-map order follows sequence numbers, not file order, and also writes nothing
- **Features:** `executor.idempotent.list-order`

### ACC-EXE-064: managed full and managed merge are both idempotent

Phase 3 · level `fake` · **planned**

- **Given:** a device with extra unlisted users, VLANs and NTP servers
- **When:** apply twice with merge, then twice with full
- **Then:** merge keeps the extras and the second apply writes nothing; full removes them once and the next apply writes nothing
- **Features:** `executor.idempotent.managed-modes`, `executor.order.remove`

### ACC-EXE-065: Secrets do not cause a diff on every run

Phase 3 · level `fake` · **planned**

- **Given:** passwords and keys that the device stores hashed or encrypted (type 7, type 8/9, encrypted BGP passwords)
- **When:** apply twice with the same secret ref; then rotate the secret behind the ref
- **Then:** the second apply writes nothing; after rotation exactly the changed secret is written once; no secret value appears in the plan or results
- **Features:** `executor.idempotent.secrets`, `security.secrets-never-logged`

### ACC-EXE-066: The same bundle delivered several ways is applied once

Phase 4 · level `fake` · **planned**

- **Given:** the same bundle id arriving by push, local folder and GCS within one second, and a push retried after a timeout
- **When:** the executor processes them
- **Then:** one job per device; the repeats report no_change or the existing job id; zero extra writes
- **Features:** `executor.idempotent.redelivery`

### ACC-EXE-067: Retrying after a failure converges

Phase 3 · level `fake` · **planned**

- **Given:** an apply that rolled back on a post-check failure; the cause is then fixed
- **When:** apply the same bundle again
- **Then:** the device is applied fully once; a further apply writes nothing
- **Features:** `executor.idempotent.retry-after-failure`, `executor.rollback`

### ACC-EXE-068: Random intents are idempotent

Phase 3 · level `fake` · **planned**

- **Given:** a seeded generator of valid intents (1000 per platform, seed logged)
- **When:** apply each to a fresh fake, then plan
- **Then:** every plan is empty; a failure prints the seed and the smallest failing intent
- **Features:** `executor.idempotent.property`

### ACC-EXE-069: A no-op run is reported as no_change

Phase 3 · level `fake` · **planned**

- **Given:** a bundle with nothing to change
- **When:** gleip apply, and POST /v1/bundles
- **Then:** every device status no_change; exit 0; the baseline and its history are not rewritten; no backup is taken when the hash check already proves nothing changed
- **Features:** `executor.idempotent.no-change-status`

### ACC-EXE-070: Real devices are idempotent

Phase 10 · level `lab` · **planned**

- **Given:** containerlab Cat8000v, XRd and Nexus 9000v
- **When:** apply the all-fields set each supports, twice
- **Then:** the second apply writes nothing on each device
- **Features:** `executor.idempotent.lab`

### ACC-EXE-071: Post-check passes only when the plan is empty after apply

Phase 3 · level `fake` · **planned**

- **Given:** a fake that silently ignores one write (accepts it, changes nothing)
- **When:** apply
- **Then:** the post-check re-plan is not empty; the change is rolled back; status failed naming the ignored path
- **Features:** `executor.postcheck.plan-empty`

### ACC-EXE-072: Live config must equal baseline plus this change, nothing more

Phase 3 · level `fake` · **planned**

- **Given:** a fake that applies the change and also alters an unrelated line (or the device adds one on its own)
- **When:** apply
- **Then:** post-check fails with the unexpected diff by path; rolled back; volatile-only differences do not fail it
- **Features:** `executor.postcheck.expected-config`

### ACC-EXE-073: Device still reachable after the change

Phase 3 · level `fake` · **planned**

- **Given:** a change that breaks the management path (fake refuses new sessions after commit); once with the apply session still open, once with that session also dropped; over RESTCONF, NX-API and SSH CLI, and over NETCONF confirmed-commit
- **When:** apply
- **Then:** without a confirm timer the apply session stays open until the post-check passes; a fresh session fails, so the change is rolled back over the open session and verified (status failed); if that session is gone or the rollback fails, status rollback_failed, exit 2, the device stays locked, and the report names the lost management path; with a confirm timer no confirm is sent and the device reverts on the timer; there is no out-of-band path
- **Features:** `executor.postcheck.reachable`, `executor.rollback.failed`

### ACC-EXE-074: Reachability is proven with a new session

Phase 3 · level `fake` · **planned**

- **Given:** a change to SSH, AAA or the vty access-class that leaves the current session open but blocks new logins
- **When:** apply
- **Then:** post-check opens a fresh session with the executor credentials; the login fails; the change is rolled back over the still-open session
- **Features:** `executor.postcheck.fresh-session`, `executor.order.lockout-proof`

### ACC-EXE-075: A post-check that cannot read is a failure, not a pass

Phase 3 · level `fake` · **planned**

- **Given:** a fake that answers the post-check read with 500, an empty body or a truncated config
- **When:** apply
- **Then:** post-check fails (unknown is never success); rolled back; the cause is reported
- **Features:** `executor.postcheck.read-failure`

### ACC-EXE-076: Post-check has its own timeout

Phase 3 · level `fake` · **planned**

- **Given:** a fake that hangs on the post-check read; postcheck_timeout 5s
- **When:** apply
- **Then:** post-check fails at 5 s; the change is rolled back; the job does not hang
- **Features:** `executor.postcheck.timeout`

### ACC-EXE-077: Post-check waits for the device to settle

Phase 3 · level `fake` · **planned**

- **Given:** a fake that returns the old value for 2 s after commit, then the new one
- **When:** apply with postcheck_settle 3s, then with 0s
- **Then:** with settle it passes; without it fails; retries during the settle window are bounded and logged
- **Features:** `executor.postcheck.settle`

### ACC-EXE-078: Post-check after a reload waits for the device to return

Phase 9 · level `fake` · **planned**

- **Given:** a change that reloads the device (firmware, or a reload-required setting); the fake is down for 60 s
- **When:** apply
- **Then:** post-check waits up to reload_timeout, reconnects, then checks version and config; never returns success before the device is back
- **Features:** `executor.postcheck.reload`, `executor.firmware`

### ACC-EXE-079: Health checks catch a change that applied but broke the network

Phase 3 · level `fake` · **planned**

- **Given:** a change after which a BGP neighbor that was up goes down, or an interface that was up goes down
- **When:** apply
- **Then:** the operational state captured before the change is compared after; a neighbor or interface that went down fails the post-check and the change is rolled back; ones already down do not
- **Features:** `executor.postcheck.health`

### ACC-EXE-080: Tester checks run as part of the post-check

Phase 3 · level `fake` · **planned**

- **Given:** a bundle with tester checks (ADR-0015) that fail after the change
- **When:** apply
- **Then:** the failed checks fail the post-check with their CT codes; rolled back; checks that cannot run count as failure, not pass
- **Notes:** depends on ADR-0015 being accepted
- **Features:** `executor.postcheck.tester`, `tester.checks-block`

### ACC-EXE-081: Confirmed commits are confirmed only after the post-check passes

Phase 5 · level `fake` · **planned**

- **Given:** NETCONF and IOS XR confirmed-commit fakes
- **When:** apply that passes the post-check, then one that fails it
- **Then:** confirm is sent only after a pass; on a fail no confirm is sent and the device reverts on its own timer as well as by explicit rollback
- **Features:** `executor.postcheck.confirm-after`, `executor.rollback.confirm-timer`

### ACC-EXE-082: Post-check results are reported

Phase 3 · level `fake` · **planned**

- **Given:** one passing and one failing apply
- **When:** read results and GET /v1/jobs/{id}
- **Then:** each check (plan, expected config, reachability, health, tester) is listed with pass or fail, duration and cause; no secret value appears
- **Features:** `executor.postcheck.report`, `security.secrets-never-logged`

### ACC-EXE-083: Real devices pass the post-check and catch a real break

Phase 10 · level `lab` · **planned**

- **Given:** containerlab Cat8000v, XRd and Nexus 9000v
- **When:** apply a good change, then one that shuts the BGP uplink
- **Then:** the good change passes; the bad one fails the health check and is rolled back
- **Features:** `executor.postcheck.lab`

### ACC-EXE-084: The backup is the full running config

Phase 3 · level `fake` · **planned**

- **Given:** a fake whose config is larger than one read page and includes native and unmapped sections
- **When:** apply
- **Then:** the backup holds the whole running config, not only the parts gleipnet manages; a truncated or partial read fails the backup and nothing is applied
- **Features:** `executor.backup.complete`, `executor.rollback.backup-first`

### ACC-EXE-085: Each backup carries a hash that is checked before use

Phase 3 · level `fake` · **planned**

- **Given:** a stored backup
- **When:** read it back, then corrupt one byte and run a rollback that needs it
- **Then:** the stored sha256 matches the file; the corrupted backup is refused before any rollback write and the result reports rollback_failed with the reason
- **Features:** `executor.backup.hash`

### ACC-EXE-086: A backup can restore the device exactly

Phase 3 · level `fake` · **planned**

- **Given:** a backup taken from a fake; the fake is then changed in many places
- **When:** restore from the backup through the platform rollback path
- **Then:** the device config hash equals the backup hash after normalisation
- **Features:** `executor.backup.restorable`

### ACC-EXE-087: Backups are stored per region and device, local by default

Phase 3 · level `fake` · **planned**

- **Given:** executor --region us-central1 with no backup settings
- **When:** apply to two devices
- **Then:** files at backups/us-central1/&lt;device&gt;/&lt;ts&gt;.cfg on the executor host, with mode 0600; nothing is uploaded
- **Features:** `executor.backup.location`

### ACC-EXE-088: Optional upload to the bucket never blocks the apply on success paths, and never loses the local copy

Phase 4 · level `fake` · **planned**

- **Given:** backup upload to a fake GCS turned on; once healthy, once failing
- **When:** apply
- **Then:** healthy uploads to the same path in the bucket; a failing upload is reported as a warning, the local copy is kept, and the apply still proceeds because the local backup exists
- **Features:** `executor.backup.upload`

### ACC-EXE-089: Retention keeps the newest backups and never the one in use

Phase 3 · level `fake` · **planned**

- **Given:** backup_retention 5 and 8 earlier backups for a device; one of the old backups is referenced by an unfinished job
- **When:** apply
- **Then:** the 5 newest remain plus the one the unfinished job needs; older ones are removed; retention never removes the backup of the current apply
- **Features:** `executor.backup.retention`

### ACC-EXE-090: Backups are protected because they hold secrets

Phase 3 · level `fake` · **planned**

- **Given:** a device config with passwords, keys and communities
- **When:** apply, then read logs, results, job responses and the file mode of the backup
- **Then:** the backup itself keeps the device secrets so it can restore them, but is 0600 locally and encrypted at rest in the bucket; no secret value from it appears in any log, result or API response
- **Features:** `executor.backup.secrets`, `security.secrets-never-logged`

### ACC-EXE-091: The backup is taken after the lock and before the drift guard

Phase 3 · level `fake` · **planned**

- **Given:** a recording fake and lock store
- **When:** apply, and a no-op apply
- **Then:** order is lock, precheck, fast drift check, backup, full drift guard, plan; when the bundle hash is unchanged and the fast check proves the live config equals the baseline, the run ends no_change before any backup (ACC-EXE-069)
- **Features:** `executor.backup.timing`

### ACC-EXE-092: Plan and drift check take no backup

Phase 3 · level `fake` · **planned**

- **Given:** a device
- **When:** POST /v1/plan, drift check and gleip plan
- **Then:** no backup file is written and the retention count is unchanged
- **Features:** `executor.backup.read-only`

### ACC-EXE-093: Each platform backs up in the form its rollback needs

Phase 7 · level `fake` · **planned**

- **Given:** one fake per platform
- **When:** apply
- **Then:** IOS XE and classic IOS store text usable by configure replace; NX-OS also records the checkpoint name; IOS XR stores the config and the commit ID
- **Notes:** IOS XE in phase 3; NX-OS 7, IOS XR 8, IOS 10
- **Features:** `executor.backup.per-platform`

### ACC-EXE-094: Backups can be found for a job

Phase 3 · level `fake` · **planned**

- **Given:** several applies to one device
- **When:** GET /v1/jobs/{id} and GET /v1/devices/{name}
- **Then:** each job names its backup path and hash; the device lists its backups newest first; contents are never returned by the API
- **Features:** `executor.backup.lookup`

### ACC-EXE-095: Real device backups restore exactly

Phase 10 · level `lab` · **planned**

- **Given:** containerlab Cat8000v, XRd and Nexus 9000v
- **When:** back up, change many settings, restore
- **Then:** each device hash equals its backup hash
- **Features:** `executor.backup.lab`

### ACC-EXE-096: An unreachable device fails precheck with no writes

Phase 3 · level `fake` · **planned**

- **Given:** a mgmt address that refuses connections, one that times out, one whose DNS name does not resolve
- **When:** apply with connect_timeout 3s
- **Then:** each fails precheck within the timeout with a distinct cause; zero writes; status failed; other devices continue
- **Features:** `executor.precheck.reachability`

### ACC-EXE-097: Authentication failure stops the device, and is not retried into a lockout

Phase 3 · level `fake` · **planned**

- **Given:** a fake that rejects the executor credentials and locks the account after 3 failed logins
- **When:** apply
- **Then:** exactly one login attempt per apply; precheck fails (status failed, phase precheck, cause auth) and no other transport is tried; the account is never locked; the cause carries no username, password or key
- **Features:** `executor.precheck.auth`, `security.secrets-never-logged`

### ACC-EXE-098: TLS is verified, and the lab opt-out warns

Phase 3 · level `fake` · **planned**

- **Given:** a fake with a self-signed certificate; then the same device with tls_insecure true
- **When:** apply
- **Then:** the first fails precheck on certificate verification; the second proceeds and logs a warning on every connection naming the device
- **Features:** `executor.precheck.tls`, `security.tls-verify-default`, `security.tls-insecure-warns`

### ACC-EXE-099: The device must be the platform the bundle says

Phase 3 · level `fake` · **planned**

- **Given:** a target platform iosxe pointing at a fake that reports NX-OS
- **When:** apply
- **Then:** precheck fails naming declared and actual platform; zero writes
- **Features:** `executor.precheck.platform`

### ACC-EXE-100: The device must be the model the bundle was validated for

Phase 3 · level `fake` · **planned**

- **Given:** target.model C9300-48P on a fake reporting C9300-24T
- **When:** apply
- **Then:** precheck fails naming both models, because the model limits were checked against the wrong hardware; zero writes
- **Features:** `executor.precheck.model`

### ACC-EXE-101: A set target.software_version must match the device

Phase 3 · level `fake` · **planned**

- **Given:** target.software_version 17.12.4 on a fake running 17.15.6; then one running 17.12.4; then the field unset (ADR-0053)
- **When:** apply
- **Then:** a set version that differs gives status failed, phase precheck, naming both versions, zero writes (not blocked_unsupported_version, which is only for a release outside the supported list); a matching one passes; unset, the detected version decides; a firmware upgrade bundle compares the detected pre-upgrade version, not target_version
- **Features:** `executor.precheck.software`

### ACC-EXE-102: Serial is checked when set

Phase 3 · level `fake` · **planned**

- **Given:** target.serial set and wrong; set and right; unset
- **When:** apply
- **Then:** wrong fails precheck naming both serials; right and unset pass; a stack checks the active member serial
- **Features:** `executor.precheck.serial`, `executor.region.mismatch-guard`

### ACC-EXE-103: The license tier must match the one validated

Phase 3 · level `fake` · **planned**

- **Given:** target.license network-advantage on a fake reporting network-essentials
- **When:** apply
- **Then:** precheck fails naming both tiers; zero writes
- **Features:** `executor.precheck.license`

### ACC-EXE-104: The transport must be available, with fallback logged

Phase 5 · level `fake` · **planned**

- **Given:** IOS XE fakes with RESTCONF off; with RESTCONF and NETCONF off; with all off
- **When:** apply
- **Then:** the selector falls back in preference order only on connection-level failures (refused, timeout, DNS, TLS, transport not enabled) and logs the chosen transport and why; an auth failure stops fallback for that device; with none usable precheck fails listing each transport and its reason
- **Notes:** SSH CLI fallback in phase 10
- **Features:** `executor.precheck.transport`

### ACC-EXE-105: Resources the chosen driver cannot apply fail before device contact

Phase 3 · level `fake` · **planned**

- **Given:** a bundle using a resource the chosen driver does not implement yet
- **When:** apply
- **Then:** the device fails with not_implemented naming the resource paths before any connection; other devices continue
- **Features:** `executor.precheck.not-implemented`

### ACC-EXE-106: Every secret ref must resolve before device contact

Phase 3 · level `fake` · **planned**

- **Given:** a bundle whose vault ref is missing, and one whose env var is unset
- **When:** apply
- **Then:** the device fails precheck naming the ref, not its value, before any connection; zero writes
- **Features:** `executor.precheck.secrets`, `security.secrets-never-logged`

### ACC-EXE-107: A device mid-commit or mid-reload is not touched

Phase 7 · level `fake` · **planned**

- **Given:** fakes reporting an uncommitted candidate by another user (IOS XR), a configuration session open (NX-OS), and a reload in progress
- **When:** apply
- **Then:** precheck fails with device_busy and the reason; zero writes; the other user changes are left alone
- **Notes:** IOS XE reload case in phase 3
- **Features:** `executor.precheck.device-busy`

### ACC-EXE-108: Precheck results are reported per check

Phase 3 · level `fake` · **planned**

- **Given:** one passing and one failing device
- **When:** read results and GET /v1/jobs/{id}
- **Then:** each check (reachability, auth, TLS, platform, model, software, serial, license, transport, secrets) is listed with pass or fail and cause; a failed precheck reports status failed with phase precheck and exit 1 or 2 by count
- **Features:** `executor.precheck.report`

### ACC-EXE-109: Plan never writes, on any transport

Phase 3 · level `fake` · **planned**

- **Given:** a recording fake device for each transport, each failing the test on any request that is not a read
- **When:** gleip plan and POST /v1/plan for a bundle with changes
- **Then:** zero write requests; no datastore lock held and no candidate left open on the device; no write lock taken (ACC-EXE-055); no backup (ACC-EXE-092); baseline, baseline history and last-applied bundle hash unchanged
- **Notes:** RESTCONF in phase 3; each later transport adds its run (5 NETCONF, 7 NX-API, 8 IOS XR, 10 SSH CLI)
- **Features:** `executor.plan.read-only`

### ACC-EXE-110: Plan shows each change by path with old and new value

Phase 3 · level `fake` · **planned**

- **Given:** a device where a description changes, a VLAN is added and an NTP server is added
- **When:** plan
- **Then:** exactly three changes, each with path, operation (add, change, remove), old and new value; nothing else listed; a golden matches
- **Features:** `executor.plan.diff`

### ACC-EXE-111: Native blocks are planned by reading the same path back

Phase 3 · level `fake` · **planned**

- **Given:** native yang and nxapi entries, unchanged and changed; a native cli entry
- **When:** plan
- **Then:** unchanged yang and nxapi show no change; changed ones show the path; cli lines are compared to the matching running-config section and marked best effort
- **Notes:** yang entries run in phase 3 over RESTCONF; nxapi entries need the NX-API transport (phase 7); how a cli entry is read back before SSH CLI (phase 10) is not yet decided
- **Features:** `executor.plan.native`

### ACC-EXE-112: Removals are shown explicitly

Phase 3 · level `fake` · **planned**

- **Given:** managed full lists with extra items on the device, plus one listed item to add and one to change; managed merge lists with extra items
- **When:** plan
- **Then:** full lists show each extra item as one remove; merge lists show none; the summary counts match the listed adds, changes and removes
- **Features:** `executor.plan.removals`

### ACC-EXE-113: Plan with scope full warns before anything is removed from management

Phase 3 · level `fake` · **planned**

- **Given:** intent scope full with and without the management access config the executor itself uses
- **When:** plan, then apply of the same bundle
- **Then:** without it, the plan flags every management-path removal as a lockout risk and apply refuses before any write; with it, the plan shows no management removal
- **Features:** `executor.plan.scope-full`, `executor.scope-full`

### ACC-EXE-114: Plans never contain secret values

Phase 3 · level `fake` · **planned**

- **Given:** changed passwords, keys and communities
- **When:** plan in every output format
- **Then:** secret fields show changed or unchanged with the ref name, never a value (new, or the old one read from the device), a hash or a length
- **Features:** `executor.plan.secrets`, `security.secrets-never-logged`

### ACC-EXE-115: Plan exit codes

Phase 3 · level `fake` · **planned**

- **Given:** a one-device bundle with no changes; one with changes; a 3-device bundle where one device fails precheck; a 3-device bundle where all three fail precheck; a one-device bundle blocked by drift
- **When:** gleip plan on each
- **Then:** no changes and changes both give 0, and the JSON summary says has_changes false or true; one device failing precheck gives 1; all failing gives 2; the drift-blocked device gives 4; zero write requests in every run
- **Notes:** several devices with only some blocked by drift follow ACC-EXE-014 (exit 1); several devices all blocked follow ACC-EXE-008 (exit 4)
- **Features:** `executor.plan.exit-codes`

### ACC-EXE-116: Plan output formats

Phase 3 · level `fake` · **planned**

- **Given:** the same plan
- **When:** gleip plan with --output table, json, yaml, no --output, and an unknown format
- **Then:** table, json and yaml each match a golden; json and yaml hold the same content; no --output gives table, as in gleip validate; an unknown format exits 3 before any device is contacted
- **Features:** `executor.plan.formats`

### ACC-EXE-117: CLI plan and the plan endpoint give the same result

Phase 3 · level `fake` · **planned**

- **Given:** the same bundle and device
- **When:** gleip plan --output json and POST /v1/plan
- **Then:** byte-identical JSON apart from job id and timestamps
- **Features:** `executor.plan.parity`

### ACC-EXE-118: Plan accepts a bundle from every source

Phase 4 · level `fake` · **planned**

- **Given:** the same bundle as a file, a local folder index, a push body and a GCS object
- **When:** plan from each
- **Then:** byte-identical plan JSON from each source, apart from job id, timestamps and any field naming the source
- **Features:** `executor.plan.sources`

### ACC-EXE-119: Plan runs the drift check and says what apply would do

Phase 3 · level `fake` · **planned**

- **Given:** a drifted device under on_drift block, warn and overwrite; a device with no baseline under on_missing_baseline block and adopt
- **When:** plan
- **Then:** the plan shows the drift diff and the outcome apply would have (blocked_drift; apply with a drift warning; apply over the drift); with no baseline it shows blocked_no_baseline, or the live config that would be adopted; zero write requests and no baseline stored
- **Notes:** extends ACC-EXE-016, which covers the read-only guarantee for one drifted device
- **Features:** `executor.plan.drift`, `executor.drift.plan-read-only`

### ACC-EXE-120: A stale plan is not applied blindly

Phase 3 · level `fake` · **planned**

- **Given:** a plan taken for a device with on_drift overwrite; then once with the device left unchanged, and once with the device changed by hand so a new plan would differ
- **When:** apply referencing the plan id, and a plain apply without a plan id
- **Then:** on the unchanged device apply re-plans, the plan matches, and exactly the planned steps are written; on the changed device apply refuses with plan_stale and both diffs, with zero write requests; a plain apply re-plans as normal and does not look for a plan id
- **Notes:** with on_drift block the drift guard answers first (blocked_drift, ACC-EXE-003), so this case uses overwrite
- **Features:** `executor.plan.stale`

### ACC-EXE-121: Plan covers many devices without touching other regions

Phase 3 · level `fake` · **planned**

- **Given:** the mock estate bundle and a recording fake for each of its 5 devices
- **When:** gleip plan --region us-central1
- **Then:** plans for the 3 in-region devices; the other 2 listed as out_of_region with no diff; their fakes receive zero requests
- **Features:** `executor.plan.multi-device`, `executor.region-filter`

### ACC-EXE-122: Real devices plan without writes and agree with apply

Phase 10 · level `lab` · **planned**

- **Given:** containerlab Cat8000v, XRd and Nexus 9000v
- **When:** plan, apply, plan again
- **Then:** the device config hash is unchanged by the first plan; the config difference made by apply equals the changes the plan showed; the last plan is empty
- **Features:** `executor.plan.lab`

### ACC-EXE-123: Local folder source picks up new bundles

Phase 3 · level `fake` · **planned**

- **Given:** executor serve --source file://&lt;dir&gt;; a bundle and index written by the publisher local sink
- **When:** advance the clock one poll interval
- **Then:** the bundle is processed once; its job id appears in GET /v1/jobs
- **Features:** `executor.source.local`

### ACC-EXE-124: Local source ignores partial and foreign files

Phase 3 · level `fake` · **planned**

- **Given:** in the folder: a temp file, a bundle truncated mid-write, a JSON file that is not a bundle, and a bundle whose devices are all in another region
- **When:** poll; then finish writing the truncated bundle and poll again
- **Then:** the temp file is ignored; the truncated and non-bundle files are logged with their paths and cause; the other-region bundle is a no-op listing its devices out_of_region (ACC-EXE-038); no device is contacted by the first poll; the completed bundle is then processed once; the executor keeps running
- **Features:** `executor.source.local-robust`

### ACC-EXE-125: HTTP push source accepts a bundle and returns a job

Phase 3 · level `fake` · **planned**

- **Given:** executor serve with TLS; POST /v1/bundles with a valid bundle
- **When:** push
- **Then:** 202 with a job id and a Location header; GET on that Location shows the job and its bundle id
- **Features:** `executor.source.push`

### ACC-EXE-126: Push rejects bad bundles with a clear status

Phase 3 · level `fake` · **planned**

- **Given:** a bundle whose hash is correct but whose config fails validation, an unknown schema_version, a body over the size limit, and a wrong content type
- **When:** push each
- **Then:** 422 with the validator report, before any device contact; 422 naming the schema version; 413; 415; no job created
- **Features:** `executor.source.push-reject`, `publisher.bundle.integrity`

### ACC-EXE-127: GCS source polls the index for its region only

Phase 4 · level `fake` · **planned**

- **Given:** a fake GCS with indexes for three regions; executor --source gs://bucket --region us-central1
- **When:** poll
- **Then:** only devices/us-central1/ is listed and read; bundles are fetched once each; nothing outside the region is read
- **Features:** `executor.source.gcs`, `executor.region.storage`

### ACC-EXE-128: GCS source survives an outage and catches up

Phase 4 · level `fake` · **planned**

- **Given:** the fake GCS returns 503 for 3 polls, then recovers with two new bundles
- **When:** run
- **Then:** polls back off and log the cause; devices keep their last applied state; after recovery the newest bundle per device is applied, older superseded ones are skipped
- **Features:** `executor.source.gcs-outage`

### ACC-EXE-129: Sources keep working when everything outside the region is down

Phase 4 · level `fake` · **planned**

- **Given:** publisher and bucket unreachable; a local bundle already present
- **When:** run the executor
- **Then:** it keeps serving /healthz, plans and applies from what it has; readyz reports the source as degraded, not the executor as down
- **Notes:** ADR-0012 static stability
- **Features:** `executor.source.static-stability`

### ACC-EXE-130: A newer bundle supersedes a queued older one

Phase 3 · level `fake` · **planned**

- **Given:** device d busy with bundle B1; B2 and then B3 (later created) queued for d
- **When:** B1 finishes
- **Then:** only B3 is applied; B2 is reported superseded with zero writes (a single queued bundle is applied, as in ACC-EXE-046)
- **Features:** `executor.source.supersede`

### ACC-EXE-131: Out-of-order delivery never rolls a device back to an older bundle

Phase 3 · level `fake` · **planned**

- **Given:** bundle B2 applied, then B1 (older created time) delivered by push
- **When:** process
- **Then:** B1 is refused as older than the applied bundle; status stale_bundle; zero writes
- **Features:** `executor.source.ordering`

### ACC-EXE-132: Only configured sources are active

Phase 3 · level `fake` · **planned**

- **Given:** executor serve with only --source file://&lt;dir&gt;
- **When:** push a bundle to /v1/bundles
- **Then:** 404 because the route is not registered; nothing processed; the configured sources are logged at startup and listed in /version
- **Features:** `executor.source.config`

### ACC-EXE-133: A missing or corrupt bundle in the source is skipped, not fatal

Phase 4 · level `fake` · **planned**

- **Given:** a fake GCS whose index points at a missing bundle object for one device, a truncated one for a second, and a valid bundle for a third
- **When:** poll twice
- **Then:** the third device is applied; the first two are logged with the object name and cause, nothing is contacted for them, and the next poll tries them again; the executor keeps running and /readyz does not report it down
- **Features:** `executor.source.corrupt`

### ACC-EXE-134: Executor server endpoints exist and are documented

Phase 3 · level `fake` · **planned**

- **Given:** executor serve
- **When:** GET /healthz, /readyz, /version and /metrics, then POST /v1/bundles, POST /v1/plan, GET /v1/jobs, GET /v1/jobs/{id}, GET /v1/devices/{name}, POST /v1/devices/{name}/drift-check and POST /v1/devices/{name}/baseline/accept
- **Then:** /healthz, /readyz, /version and /metrics answer 200 (/metrics in Prometheus text); each /v1 route answers with its documented status; unknown routes 404; wrong methods 405
- **Features:** `executor.server.endpoints`

### ACC-EXE-135: Jobs are asynchronous and traceable

Phase 3 · level `fake` · **planned**

- **Given:** a push that touches three devices
- **When:** GET /v1/jobs/{id} until done
- **Then:** status moves queued, running, then done when every device has a result; per-device status, timings and the bundle id are shown; a job older than job_retention (fake clock) returns 404 and a younger one is still returned
- **Features:** `executor.server.jobs`

### ACC-EXE-136: Every log line of a job carries its ids

Phase 3 · level `fake` · **planned**

- **Given:** a push carrying X-Request-ID r1 that touches three devices, and a job started from the local source
- **When:** read the JSON logs
- **Then:** every line of the push job has request_id r1, job_id and region; lines about one device also have device and bundle_id; the local-source job gets a generated request_id; the X-Request-ID response header on the push equals r1
- **Features:** `executor.server.correlation`

### ACC-EXE-137: TLS and mTLS on the executor API

Phase 3 · level `fake` · **planned**

- **Given:** executor serve with --tls-cert and --tls-key, then with --client-ca added, then with --insecure-http
- **When:** call over plain HTTP, from a client that does not trust the server certificate, from one that does; with --client-ca also with no client certificate, one signed by another CA, and one signed by the client CA
- **Then:** with TLS only the trusting client succeeds; with --client-ca only the CA-signed client certificate succeeds; with --insecure-http plain HTTP works and a warning is logged
- **Features:** `executor.server.tls`, `security.tls-verify-default`

### ACC-EXE-138: Executor CLI and server give the same results

Phase 3 · level `fake` · **planned**

- **Given:** the same bundle
- **When:** gleip apply, and POST /v1/bundles then GET /v1/jobs/{id}
- **Then:** per-device results JSON identical apart from ids and timestamps
- **Features:** `executor.server.parity`

### ACC-EXE-139: Health reflects work, not just liveness

Phase 3 · level `fake` · **planned**

- **Given:** a running executor with an unreachable source, then a full worker queue
- **When:** GET /healthz and /readyz
- **Then:** healthz stays 200; readyz stays 200 and its body names the degraded part (the source, then the queue); neither touches a device
- **Features:** `executor.server.health`

### ACC-EXE-140: Metrics cover applies, drift and rollbacks

Phase 3 · level `fake` · **planned**

- **Given:** a run with one applied, one drifted, one rolled back device
- **When:** GET /metrics
- **Then:** counters and histograms for each outcome; no device names, paths, secrets or config text in labels (ADR-0054); lock metrics are ACC-EXE-056
- **Features:** `executor.server.metrics`

### ACC-EXE-141: Results files are written per device and bundle

Phase 3 · level `fake` · **planned**

- **Given:** a three-device apply
- **When:** read results/&lt;region&gt;/&lt;device&gt;/&lt;bundle&gt;.json
- **Then:** one file per device with status, phase, transport, timings, diff summary, backup ref and post-check; written to a temp file and renamed, so a reader never sees a partial file
- **Features:** `executor.results.files`

### ACC-EXE-142: Exit codes mean the same thing everywhere

Phase 3 · level `fake` · **planned**

- **Given:** runs ending in success, no change, some devices failing, every device failing, an unknown flag, every device blocked by drift, and an unwritable --results-file
- **When:** gleip apply and gleip plan
- **Then:** 0, 0, 1, 2, 3, 4, 5 respectively; the table in docs/concepts/exit-codes.md matches
- **Features:** `executor.results.exit-codes`

### ACC-EXE-143: Results summary table and JSON agree

Phase 3 · level `fake` · **planned**

- **Given:** a mixed run
- **When:** --output table, json, yaml
- **Then:** the same counts and statuses in all three; table is the default, as for gleip validate
- **Features:** `executor.results.formats`

### ACC-EXE-144: Every status has a documented meaning

Phase 3 · level `fake` · **planned**

- **Given:** every status seen in the results of the executor cases in this catalog
- **When:** compare with the statuses table in the results reference
- **Then:** each status seen (applied, no_change, failed, blocked_drift, blocked_no_baseline, blocked_stale_base, blocked_unsupported_version, blocked_feature_version, blocked_lock_unavailable, locked_by, lock_lost, out_of_region, rollback_failed, rolled_back_by_device, device_busy, not_implemented, superseded, stale_bundle, waiting_for_reload) is documented with its meaning, and no undocumented status appears
- **Features:** `executor.results.statuses`

### ACC-EXE-145: Results are written back to the bucket

Phase 4 · level `fake` · **planned**

- **Given:** a GCS source with results write-back on
- **When:** apply
- **Then:** results objects appear under results/&lt;region&gt;/ in the bucket; a write-back failure is a warning, the local file is kept
- **Features:** `executor.results.write-back`

### ACC-EXE-146: Logs are JSON on stderr, results on stdout

Phase 3 · level `fake` · **planned**

- **Given:** gleip apply
- **When:** capture both streams
- **Then:** stderr lines all parse as JSON with level, time and msg; stdout holds only the result output
- **Features:** `executor.logging.format`

### ACC-EXE-147: A registered secret never appears in any output

Phase 3 · level `fake` · **planned**

- **Given:** real secret values registered for every ref in a bundle; apply with drift, a failure and a rollback
- **When:** scan logs, results, job responses, metrics, backup metadata, plan output and error messages
- **Then:** no registered value appears in any of them; only the backup file content (ACC-EXE-090) and the full baseline copy (ACC-EXE-019) hold secret values, and both stay protected as those cases say
- **Features:** `executor.logging.secret-scan`, `security.secrets-never-logged`

### ACC-EXE-148: Device error text is redacted before logging

Phase 3 · level `fake` · **planned**

- **Given:** a fake that echoes the submitted config, including secrets, in its error response
- **When:** apply with that fake failing
- **Then:** the logged and reported error has secret values replaced; the cause is still readable
- **Features:** `executor.logging.device-errors`

### ACC-EXE-149: Debug and trace logging stay redacted

Phase 3 · level `fake` · **planned**

- **Given:** --log-level debug, then --log-level trace
- **When:** apply and scan
- **Then:** device request and response bodies are logged only at trace, and only with secrets replaced; no auth headers or tokens appear at either level (ADR-0054)
- **Features:** `executor.logging.debug`

### ACC-EXE-150: Firmware upgrade runs the full install sequence

Phase 9 · level `fake` · **planned**

- **Given:** a bundle with firmware.target_version on a supported train, image ref, sha512, install_mode install and reload immediate
- **When:** apply on an IOS XE fake
- **Then:** image staged, sha512 verified, install add, activate, reload, commit; each step recorded; the device reports the target version
- **Features:** `executor.firmware.sequence`, `executor.firmware`

### ACC-EXE-151: An image whose hash does not match is never installed

Phase 9 · level `fake` · **planned**

- **Given:** a staged image with the wrong sha512
- **When:** apply
- **Then:** fails before install add; the image is removed from flash; zero config writes
- **Features:** `executor.firmware.hash`

### ACC-EXE-152: Not enough flash space fails before anything changes

Phase 9 · level `fake` · **planned**

- **Given:** a fake with less free flash than the image needs
- **When:** apply
- **Then:** fails at precheck with the space needed and free; nothing copied
- **Features:** `executor.firmware.space`

### ACC-EXE-153: Reload policy is obeyed

Phase 9 · level `fake` · **planned**

- **Given:** reload immediate; reload scheduled with a reload_window time; reload manual
- **When:** apply each, with a fake clock for the scheduled one
- **Then:** immediate reloads once the image is staged; scheduled stages now and reloads at reload_window, never before; manual stages the image, then reports waiting_for_reload with zero reloads
- **Features:** `executor.firmware.reload-policy`

### ACC-EXE-154: Firmware runs first and alone, before any config change

Phase 9 · level `fake` · **planned**

- **Given:** a bundle that changes firmware and config for one device
- **When:** apply
- **Then:** firmware runs alone first; config applies only after the reload and the post-version check, as a separate step never interleaved with firmware (ACC-ORD-005)
- **Features:** `executor.firmware.alone`, `executor.order.firmware`

### ACC-EXE-155: A target version outside the supported list is refused

Phase 9 · level `fake` · **planned**

- **Given:** firmware.target_version not in the software.supported list of a verified model profile
- **When:** validate and apply
- **Then:** the validator gives CV5102; the executor refuses before staging; zero changes
- **Features:** `executor.firmware.supported-target`

### ACC-EXE-156: Firmware upgrades on every Cisco platform

Phase 9 · level `fake` · **planned**

- **Given:** fakes for IOS XE, NX-OS, IOS XR and classic IOS
- **When:** apply an upgrade
- **Then:** each records its own platform install steps in its result and ends on the target version with config unchanged
- **Notes:** classic IOS in phase 10
- **Features:** `executor.firmware.platforms`

### ACC-EXE-157: The worker pool caps concurrent devices

Phase 3 · level `fake` · **planned**

- **Given:** 50 fakes in one region that each hold their session for 1 s; workers 5
- **When:** apply
- **Then:** the fakes never see more than 5 open sessions at once; all 50 are applied
- **Features:** `executor.concurrency.workers`

### ACC-EXE-158: Per-site rate limit holds during apply

Phase 3 · level `fake` · **planned**

- **Given:** 20 devices at one site and 20 at another; site rate limit 2 sessions per second
- **When:** apply
- **Then:** no more than 2 sessions begin at either site in any 1-second window; the second site is not slowed by the first
- **Features:** `executor.concurrency.site-rate`

### ACC-EXE-159: Per-device timeout ends a stuck apply with rollback

Phase 3 · level `fake` · **planned**

- **Given:** a fake that hangs mid-apply; apply_timeout 10s
- **When:** apply
- **Then:** the apply stops at 10 s (fake clock), rolls back, and frees the worker for the next queued device; status failed with cause timeout
- **Features:** `executor.concurrency.timeout`

### ACC-EXE-160: Large estates apply within the bench budget

Phase 4 · level `fake` · **planned**

- **Given:** a generated bundle of 2000 devices in one region on fast fakes
- **When:** apply
- **Then:** completes within the time and memory recorded in the bench baseline; no device is applied twice
- **Features:** `executor.concurrency.scale`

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

### ACC-ORD-006: Changing an object in use never leaves a gap

Phase 3 · level `fake` · **planned**

- **Given:** an ACL applied inbound on an interface and a route map used by a BGP neighbor, both edited
- **When:** apply to a fake that records writes and checks every reference after each write
- **Then:** no write leaves the interface or neighbor pointing at a missing or half-written object; entries are changed in place in sequence-number order, or a new object is built, re-pointed, then the old one removed
- **Features:** `executor.order.replace`

### ACC-ORD-007: Moving an interface to another VRF keeps its addresses

Phase 3 · level `fake` · **planned**

- **Given:** an interface with IPv4 and IPv6 addresses moved from VRF A to VRF B
- **When:** apply
- **Then:** VRF B exists first; the interface VRF changes, then its addresses are re-applied; the final state has both addresses in VRF B
- **Notes:** on IOS XE and NX-OS a VRF change clears interface addresses
- **Features:** `executor.order.vrf-move`

### ACC-ORD-008: Removing something still in use clears its users first

Phase 3 · level `fake` · **planned**

- **Given:** managed full lists removing a VRF that interfaces and routes still name, a VLAN access ports still use, a port-channel with members, and an AAA server group still in method lists
- **When:** apply
- **Then:** each user is changed or removed before the object; the fake never rejects a write
- **Features:** `executor.order.in-use-removal`, `executor.order.remove`

### ACC-ORD-009: A change with no safe order is refused before any write

Phase 3 · level `fake` · **planned**

- **Given:** a resolved intent whose changes cannot be ordered (a reference to an object the device lacks and the intent does not create)
- **When:** plan and apply
- **Then:** both refuse with a named reason and the dependency chain; zero writes
- **Features:** `executor.order.unresolvable`

### ACC-ORD-010: Order is per device and does not depend on bundle order

Phase 3 · level `fake` · **planned**

- **Given:** the same 3 devices listed in every order in the bundle
- **When:** apply to fresh fakes
- **Then:** each device gets the same write sequence every time; no device waits on another (cross-device rollout order belongs upstream, ADR-0001)
- **Features:** `executor.order.per-device`, `executor.order.deterministic`

### ACC-ORD-011: A failure mid-sequence rolls back in reverse order

Phase 3 · level `fake` · **planned**

- **Given:** a fake that rejects write 7 of 12
- **When:** apply
- **Then:** writes 1-6 are undone in reverse order (6 first); the device ends equal to its backup; the result names the failed step
- **Features:** `executor.order.rollback-reverse`, `executor.rollback`

### ACC-ORD-012: The plan shows the steps in the order apply will use

Phase 3 · level `fake` · **planned**

- **Given:** the ACC-ORD-001 change set
- **When:** plan, then apply
- **Then:** the numbered step list in the plan equals the recorded write sequence
- **Features:** `executor.order.plan-matches-apply`

### ACC-ORD-013: Every transport keeps the order

Phase 5 · level `fake` · **planned**

- **Given:** the ACC-ORD-001 change set
- **When:** apply over RESTCONF (separate requests), NETCONF (one edit-config, then commit), NX-API, IOS XR commit and SSH CLI
- **Then:** request order, or element and line order inside a single payload, follows the dependency order on each transport
- **Notes:** RESTCONF in phase 3; each later transport adds its run (5 NETCONF, 7 NX-API, 8 IOS XR, 10 SSH CLI)
- **Features:** `executor.order.transport`

### ACC-ORD-014: Native blocks apply after typed config, in the order written

Phase 3 · level `fake` · **planned**

- **Given:** typed changes plus native yang, nxapi and cli entries
- **When:** apply
- **Then:** typed changes first, then native entries in file order; a native entry referencing typed config finds it present
- **Features:** `executor.order.native-last`

### ACC-ORD-015: The executor proves new access works before removing old access

Phase 3 · level `fake` · **planned**

- **Given:** a change that replaces the SSH user, the AAA login method list and the vty access-class the executor itself connects through
- **When:** apply
- **Then:** new access is added, a fresh session logs in with it, and only then is the old access removed; if the fresh login fails, nothing old is removed and the change rolls back
- **Features:** `executor.order.lockout-proof`, `executor.order.management-last`

### ACC-ORD-016: Real devices accept the order

Phase 10 · level `lab` · **planned**

- **Given:** containerlab Cat8000v, XRd and Nexus 9000v
- **When:** apply the ACC-ORD-001, -002, -007 and -015 change sets
- **Then:** every write is accepted with no device error, and each device ends in the intended state
- **Features:** `executor.order.lab`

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

### ACC-POL-004: Drift report names each changed path against published intent

Phase 3 · level `fake` · **planned**

- **Given:** managed device whose published intent sets a description, a VLAN and a BGP neighbor; the fake is then changed out of band
- **When:** poll
- **Then:** report lists each drifted path with its intended and live value; a device matching its intent reports no drift
- **Features:** `poller.drift-report`

### ACC-POL-005: Drift report classifies added, changed and removed config

Phase 3 · level `fake` · **planned**

- **Given:** published intent; the fake then gains a VLAN, changes an interface description and loses a BGP neighbor
- **When:** poll
- **Then:** three entries marked added, changed and removed, each with its YAML path and device
- **Features:** `poller.drift.kinds`

### ACC-POL-006: Volatile changes are not drift

Phase 3 · level `fake` · **planned**

- **Given:** only timestamps, "Last configuration change" header, ntp clock-period, counters and uptime differ
- **When:** poll
- **Then:** no drift reported; the normalization rule that removed each difference is named in debug output
- **Features:** `poller.drift.volatile-ignored`

### ACC-POL-007: Merge scope ignores unlisted config; full scope reports it

Phase 3 · level `fake` · **planned**

- **Given:** a device with an extra interface and an extra static route not in its intent
- **When:** poll with intent scope merge, then with scope full
- **Then:** merge reports no drift for the extras (only listed items and managed-full lists count); full reports both as added
- **Features:** `poller.drift.scope`

### ACC-POL-008: Drift reports never reveal secrets

Phase 3 · level `fake` · **planned**

- **Given:** out-of-band change to a BGP password, an SNMP community and a local user secret, with the real values registered
- **When:** poll
- **Then:** drift entries name the paths and say the secret changed; no secret value, old or new, appears in the report, logs, API response or metrics
- **Features:** `poller.drift.redacted`, `security.secrets-never-logged`

### ACC-POL-009: Drift clears after an apply or a baseline accept, and the history stays

Phase 3 · level `fake` · **planned**

- **Given:** a drifted device
- **When:** executor applies intent (on_drift overwrite), poll; drift again, accept the baseline, poll
- **Then:** each following poll reports no drift; the earlier reports are still readable with their timestamps
- **Features:** `poller.drift.lifecycle`, `executor.baseline.accept`

### ACC-POL-010: Drift report is written, served and counted the same everywhere

Phase 3 · level `fake` · **planned**

- **Given:** a drifted device
- **When:** poll once via CLI (gleip poll --once) and via poller serve
- **Then:** captures/&lt;region&gt;/&lt;device&gt;/&lt;ts&gt;.report.json written; GET /v1/devices/{name}/report returns it byte-identical to the CLI; /metrics counts drifted devices; exit code 1 when any device drifted
- **Features:** `poller.drift.outputs`

### ACC-POL-011: A device that cannot be read is unknown, never "no drift"

Phase 3 · level `fake` · **planned**

- **Given:** unreachable device, bad credentials, unparseable config
- **When:** poll
- **Then:** drift status unknown with the reason; never reported as in sync; non-zero exit
- **Features:** `poller.drift.unknown`

### ACC-POL-012: Drift inside native blocks and unmapped config is reported

Phase 3 · level `fake` · **planned**

- **Given:** intent with a native yang block and a native cli line; the fake changes both, and adds an EEM applet the schema cannot express
- **When:** poll
- **Then:** native drift reported at its native path; the EEM applet reported as unmapped (CP1001) and as drift only when scope is full
- **Features:** `poller.drift.native`

### ACC-POL-013: Executor knows about drift the poller already found

Phase 3 · level `fake` · **planned**

- **Given:** poller reported drift on a device
- **When:** executor plans an apply for that device
- **Then:** plan shows blocked_drift citing the poller report, before contacting the device for a write; same result as its own drift check
- **Features:** `poller.drift.feeds-executor`

### ACC-POL-014: Every config field survives apply then capture

Phase 3 · level `fake` · **planned**

- **Given:** the all-fields set (device-all-options.yaml and test/acceptance/testdata/all-fields)
- **When:** apply each device to a fake of its platform, capture it, compare
- **Then:** the captured intent equals the resolved intent field for field; a field the capture loses fails with its path
- **Notes:** IOS XE fields in phase 3b; NX-OS, IOS XR and IOS fields in phases 7, 8 and 10
- **Features:** `poller.capture.every-field`

### ACC-POL-015: Round trip holds on every platform

Phase 7 · level `fake` · **planned**

- **Given:** fakes seeded from real-format running config for IOS XE, NX-OS, IOS XR and classic IOS
- **When:** capture, validate, plan against the same fake
- **Then:** plan empty on each platform; editing one field, applying and capturing again changes only that field
- **Notes:** IOS XE is ACC-POL-002 in phase 3b; NX-OS 7, IOS XR 8, IOS 10
- **Features:** `poller.capture.platforms`, `poller.round-trip`

### ACC-POL-016: Captured target and facts come from the device

Phase 3 · level `fake` · **planned**

- **Given:** a fake reporting model, serial, software version, license and inventory; then one whose model differs from the declared target
- **When:** capture
- **Then:** target and facts filled from the device; the mismatch is reported CP1007 with both values
- **Features:** `poller.capture.facts`

### ACC-POL-017: Captured YAML is valid gleipnet config

Phase 3 · level `fake` · **planned**

- **Given:** a capture of each fake
- **When:** gleip validate on the written YAML
- **Then:** no schema (CV1xxx) issue; the validator findings in the capture report equal a fresh validate run
- **Features:** `poller.capture.valid-yaml`

### ACC-POL-018: Capturing an unchanged device twice gives identical bytes

Phase 3 · level `fake` · **planned**

- **Given:** an unchanged fake whose config the device returns in a different order each time
- **When:** capture twice
- **Then:** the two YAML files are byte-identical apart from captured_at and uptime facts; lists keep a stable order
- **Features:** `poller.capture.stable`

### ACC-POL-019: Unmapped config round trips through native, or is left out on request

Phase 3 · level `fake` · **planned**

- **Given:** a fake with config the schema cannot express
- **When:** capture with include_native true (default), then false
- **Then:** with native, plan against the device is empty; without, the YAML holds typed config only and the report still lists each gap
- **Features:** `poller.capture.native-option`

### ACC-POL-020: Captured secrets must be replaced before an apply

Phase 3 · level `fake` · **planned**

- **Given:** a fake with a BGP password and SNMP community in its config
- **When:** capture, validate the YAML, then replace the placeholders with vault refs and plan
- **Then:** the YAML holds capture://unresolved placeholders (CP1005), validate fails with CV2005 so nothing can be applied; after replacement the plan is empty
- **Features:** `poller.capture.secret-placeholder`, `poller.secrets-never-written`

### ACC-POL-021: An unmanaged device can be onboarded from its capture

Phase 4 · level `fake` · **planned**

- **Given:** a brownfield fake gleipnet has never managed, added via POST /v1/devices
- **When:** capture, replace secrets, publish the YAML, executor applies with on_missing_baseline adopt
- **Then:** the first apply writes nothing; the device is now managed with a baseline
- **Features:** `poller.capture.brownfield`

### ACC-POL-022: A capture is a safe base for full scope

Phase 3 · level `fake` · **planned**

- **Given:** a capture with scope full
- **When:** plan against the same fake
- **Then:** empty plan; nothing would be removed, management access included
- **Features:** `poller.capture.scope-full`, `executor.scope-full`

### ACC-POL-023: CLI capture and the poller server give the same YAML and report

Phase 3 · level `fake` · **planned**

- **Given:** the same fake
- **When:** gleip capture -o out.yaml, and POST /v1/capture then GET /v1/devices/{name}/capture and /report
- **Then:** identical YAML and report apart from captured_at
- **Features:** `poller.capture.parity`

### ACC-POL-024: The whole estate round trips end to end

Phase 4 · level `fake` · **planned**

- **Given:** validator, publisher, executor and poller servers for each region, and fakes for the mock estate
- **When:** publish the mock estate, executors apply, pollers capture
- **Then:** each captured device equals its resolved intent from the bundle; every plan afterwards is empty
- **Features:** `poller.capture.estate`

### ACC-POL-025: Real devices round trip

Phase 10 · level `lab` · **planned**

- **Given:** containerlab Cat8000v, XRd and Nexus 9000v configured from the all-fields set their platform supports
- **When:** capture, then plan
- **Then:** empty plans; every CP gap listed in the phase report
- **Features:** `poller.capture.lab`

### ACC-POL-026: Every device is captured once per poll interval

Phase 3 · level `fake` · **planned**

- **Given:** poller with poll_interval 2s (default 1h) and 10 fakes, run for 10 s
- **When:** count captures per fake
- **Then:** each fake captured 5 times, plus or minus 1; the default is 1h when unset
- **Features:** `poller.schedule.interval`

### ACC-POL-027: Jitter spreads captures across the interval

Phase 3 · level `fake` · **planned**

- **Given:** 100 fakes, poll_interval 10s, jitter 50%
- **When:** record the first capture time of each fake
- **Then:** no more than the worker count start in the same 100 ms; start times span at least half the interval
- **Features:** `poller.schedule.jitter`

### ACC-POL-028: Per-site rate limit holds

Phase 3 · level `fake` · **planned**

- **Given:** 20 fakes at one site and 20 at another; site rate limit 2 sessions per second
- **When:** poll once
- **Then:** no site ever sees more than its limit; the other site is not slowed by the first
- **Features:** `poller.schedule.rate-limit`

### ACC-POL-029: The worker pool caps concurrent sessions

Phase 3 · level `fake` · **planned**

- **Given:** 50 fakes that each take 1 s, workers 5
- **When:** poll once
- **Then:** never more than 5 open sessions; the poll takes about 10 s
- **Features:** `poller.schedule.workers`

### ACC-POL-030: On-demand capture runs now and does not reset the schedule wrongly

Phase 3 · level `fake` · **planned**

- **Given:** a running poller
- **When:** POST /v1/capture for one device mid-interval
- **Then:** 202 with a job id; the capture runs within 1 s; that device next scheduled poll counts from this capture; unknown device gives 404
- **Features:** `poller.schedule.on-demand`

### ACC-POL-031: Never two captures of one device at once

Phase 3 · level `fake` · **planned**

- **Given:** a slow fake mid-capture
- **When:** the schedule fires again and an on-demand capture arrives
- **Then:** one session at a time to that device; the extra requests join the running capture or wait
- **Features:** `poller.schedule.no-overlap`

### ACC-POL-032: The device list follows the published index and the seed inventory

Phase 4 · level `fake` · **planned**

- **Given:** a region index with 3 devices, a seed inventory with 1 unmanaged device, and a device in another region
- **When:** poller runs; then a publish adds a device and removes one; then POST /v1/devices adds one
- **Then:** 4 devices polled at first; the list updates without restart; the other-region device is never contacted
- **Features:** `poller.schedule.device-list`

### ACC-POL-033: Failing devices back off and do not block others

Phase 3 · level `fake` · **planned**

- **Given:** one fake refusing connections, one with bad credentials, 8 healthy
- **When:** run for several intervals
- **Then:** failed devices retry with growing backoff up to the interval; each failure is reported with its cause; healthy devices are captured on time; latest.yaml of a failed device is never overwritten with nothing
- **Features:** `poller.schedule.failure-backoff`

### ACC-POL-034: A hung device times out

Phase 3 · level `fake` · **planned**

- **Given:** a fake that never answers after login
- **When:** poll with capture_timeout 3s
- **Then:** the capture fails at 3 s, the session closes, the worker is freed
- **Features:** `poller.schedule.slow-device`

### ACC-POL-035: A restart does not storm the devices

Phase 3 · level `fake` · **planned**

- **Given:** a poller with recent captures for 100 devices
- **When:** restart it
- **Then:** devices captured within the interval are not captured again at once; the rest start spread by jitter
- **Features:** `poller.schedule.restart`

### ACC-POL-036: gleip poll --once captures every device then exits

Phase 3 · level `fake` · **planned**

- **Given:** 5 fakes, one failing
- **When:** gleip poll --once --region r
- **Then:** 4 captures written; exit 1 (partial); exit 0 when all succeed
- **Features:** `poller.schedule.once`

### ACC-POL-037: SIGTERM finishes or abandons captures cleanly

Phase 3 · level `fake` · **planned**

- **Given:** captures in progress, --shutdown-timeout 5s
- **When:** send SIGTERM
- **Then:** no new captures start; running ones finish or are cancelled within the timeout; no partial YAML is written; exit 0
- **Features:** `poller.schedule.shutdown`

### ACC-POL-038: Two pollers in one region share the work

Phase 4 · level `fake` · **planned**

- **Given:** two pollers for the same region and 20 fakes
- **When:** run for 3 intervals
- **Then:** each device captured once per interval in total, not twice
- **Notes:** uses the same per-device lock as executors
- **Features:** `poller.schedule.shared-region`

### ACC-POL-039: Schedule health is visible

Phase 3 · level `fake` · **planned**

- **Given:** a running poller with one failing device
- **When:** GET /metrics and /readyz
- **Then:** devices polled, failures, last success per device and capture duration are exported; readyz stays ready while some devices fail
- **Features:** `poller.schedule.metrics`

### ACC-POL-040: Capture records the detected version and flags unsupported releases

Phase 3 · level `fake` · **planned**

- **Given:** fakes on a supported and an unsupported release
- **When:** capture
- **Then:** facts.software_version holds the detected release; target.software_version is not written; the unsupported device gets a report entry naming the release and the supported list
- **Features:** `poller.capture.software-version`

### ACC-POL-041: Poller server endpoints

Phase 3 · level `fake` · **planned**

- **Given:** poller serve --region r
- **When:** POST /v1/capture, POST /v1/devices, GET /v1/devices/{name}/capture and /report, /healthz, /readyz, /version, /metrics
- **Then:** /healthz, /readyz, /version and /metrics answer 200 (/metrics in Prometheus text); each /v1 route answers with its documented status; unknown routes 404; wrong methods 405
- **Features:** `poller.server.endpoints`

### ACC-POL-042: Poller API uses verified TLS and optional mTLS

Phase 3 · level `fake` · **planned**

- **Given:** poller serve with --tls-cert and --tls-key, then with --client-ca added, then with --insecure-http
- **When:** call over plain HTTP, from a client that does not trust the server certificate, from one that does; with --client-ca also with no client certificate, one signed by another CA, and one signed by the client CA
- **Then:** with TLS only the trusting client succeeds; with --client-ca only the CA-signed client certificate succeeds; with --insecure-http plain HTTP works and a warning is logged
- **Features:** `poller.server.tls`, `security.tls-verify-default`

### ACC-POL-043: Poller server rejects malformed, oversized and unknown requests

Phase 3 · level `fake` · **planned**

- **Given:** poller serve with a small max_body_bytes and one known device
- **When:** POST /v1/capture with broken JSON, with a body over the limit, and for an unknown device; GET /v1/devices/{name}/capture for an unknown device
- **Then:** 400, 413, 404 and 404, each with a JSON error body; no device is contacted and no capture is written; the server stays up
- **Features:** `poller.server.limits`

### ACC-POL-044: Poller refuses devices outside its region

Phase 3 · level `fake` · **planned**

- **Given:** poller --region us-central1
- **When:** POST /v1/devices and POST /v1/capture for a us-east4 device
- **Then:** 409 naming the device region; the device is never contacted
- **Features:** `poller.server.region`

### ACC-POL-045: Poller outputs never hold a secret value

Phase 3 · level `fake` · **planned**

- **Given:** real secret values registered for a fake whose config has passwords, keys and communities
- **When:** capture, then scan YAML, report, logs, metrics and API responses
- **Then:** no registered value appears; secrets show as capture://unresolved placeholders
- **Features:** `poller.server.secret-scan`, `poller.secrets-never-written`

### ACC-POL-046: Poller writes nothing to devices on any code path

Phase 3 · level `fake` · **planned**

- **Given:** a driver wrapper that fails on any write call; captures that succeed, fail, time out and hit unparseable config
- **When:** run the poller and gleip capture
- **Then:** zero write calls on every path, including error handling and retries
- **Features:** `poller.server.no-writes`, `poller.read-only`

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

## CTR

### ACC-CTR-001: Validator in a container gives the in-process report for every valid config

Phase 1 · level `container` · **implemented** · `TestACCCTR001`

- **Given:** a per-run management network and gleip validator serve in a container, TLS from a per-run CA
- **When:** each config under testdata/configs, test/acceptance/testdata/all-fields and demo is POSTed to /v1/validate over verified TLS
- **Then:** status and body equal the in-process validator service on the same bytes
- **Notes:** demo holds two intentionally invalid files; they are compared the same way
- **Features:** `container.validator.parity`

### ACC-CTR-002: Validator in a container rejects every invalid fixture with its expected code

Phase 1 · level `container` · **implemented** · `TestACCCTR002`

- **Given:** the validator container from ACC-CTR-001
- **When:** each testdata/configs/invalid file is POSTed to /v1/validate
- **Then:** 422, valid false, and the issue named in the file's expect header
- **Features:** `container.validator.rejects-invalid`

### ACC-CTR-003: Validator container refuses plain HTTP

Phase 1 · level `container` · **implemented** · `TestACCCTR003`

- **Given:** the validator container from ACC-CTR-001
- **When:** a plain HTTP request is sent to its TLS port
- **Then:** no 200 response; the server answers only over TLS
- **Features:** `container.validator.tls-only`

### ACC-CTR-004: Container responses and logs hold no run secret

Phase 1 · level `container` · **implemented** · `TestACCCTR004`

- **Given:** the validator container after ACC-CTR-001 to 003
- **When:** a config with a run-unique plaintext password is POSTed, then the response and docker logs are scanned for it and for the run's private keys
- **Then:** the config is rejected with CV2004, no secret or key material appears, and only then are the logs written to the evidence folder
- **Features:** `container.logs.secret-scan`

## CHAOS

### ACC-CHAOS-001: Executor container killed mid-apply leaves no device half-applied

Phase 3 · level `container` · **planned**

- **Given:** a config topology with executor and device containers
- **When:** docker kill of the executor while it applies
- **Then:** no device left mid-apply; per-device lock released; restart resumes or reports failed
- **Features:** `chaos.server-killed`

## Server settings, storage, metrics and logging

### ACC-SRV-001: Validator: every required key works from each settings source

Phase 2 · level `fake` · **planned**

- **Given:** Validator with every required key set, one source at a time: flag, GLEIP_* variable, --env-file, --config file, and PUT /v1/config for reloadable keys; config_api.auth also as a list, a YAML list in the config file and a comma-separated value (mtls,oidc) for the flag, the variable and the env file, with client_ca, tls.client_auth optional and the oidc settings set so the list is valid (the server has config_api.auth set to token and the caller sends the bearer token, because PUT is 403 when no auth method is enabled); every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** start validator serve and read GET /v1/config; start with config_api.auth given as an unknown method (mtls,foo), with an empty item (mtls,,oidc) and with a duplicate (mtls,mtls), in each form
- **Then:** each value is in force and GET /v1/config names its source; the list is the same two methods, mtls and oidc, from the YAML list, from --config-api-auth mtls,oidc, from GLEIP_CONFIG_API_AUTH=mtls,oidc and from that line in an env file; config_api.auth is restart-only, so PUT does not set it; each malformed list exits 3 naming config_api.auth, before any storage or device contact
- **Notes:** validator part is phase 1, but its ADR-0054 settings, storage and metrics work lands after; planned at phase 2 until built. the oidc entry in the list is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11)
- **Features:** `servers.validator.settings-sources`

### ACC-SRV-002: Validator: settings precedence is API &gt; flag &gt; env &gt; env file &gt; config file &gt; default

Phase 2 · level `fake` · **planned**

- **Given:** the same key set to different values in all five forms and left unset; the server has config_api.auth set to token and the caller sends the bearer token for the PUT; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** start validator serve, then PUT /v1/config
- **Then:** the effective value follows API, flag, env, env file, config file, default in that order; ACC-PUB-026 extends to env file and API
- **Notes:** validator part is phase 1, but its ADR-0054 settings, storage and metrics work lands after; planned at phase 2 until built
- **Features:** `servers.validator.settings-precedence`

### ACC-SRV-003: Validator: env file rejects foreign and unknown keys

Phase 2 · level `fake` · **planned**

- **Given:** an --env-file with a non-GLEIP_ key, one with an unknown GLEIP_ key, and one valid file with comments
- **When:** start validator serve
- **Then:** the first two exit 3 naming the file and key; the valid file loads
- **Notes:** validator part is phase 1, but its ADR-0054 settings, storage and metrics work lands after; planned at phase 2 until built
- **Features:** `servers.validator.settings-env-file`

### ACC-SRV-004: Validator: a missing required key stops start-up and names every missing key

Phase 2 · level `fake` · **planned**

- **Given:** two required keys unset in every form
- **When:** start validator serve and run gleip validate
- **Then:** exit 3 before any storage or device contact; the message names both keys
- **Notes:** validator part is phase 1, but its ADR-0054 settings, storage and metrics work lands after; planned at phase 2 until built
- **Features:** `servers.validator.settings-required`

### ACC-SRV-005: Validator: PUT /v1/config is atomic, logged, and refuses restart-only keys

Phase 2 · level `fake` · **planned**

- **Given:** a running validator serve with config_api.auth set to token and the bearer token sent on every PUT, and the ETag from GET /v1/config sent as If-Match on every PUT except where a step says otherwise; If-Match is required
- **When:** PUT a valid reloadable change; PUT a document mixing a valid value with an invalid one, and another mixing it with a restart-only key; PUT a restart-only key (listen, TLS files, tls.client_auth, storage root, config_api.auth, client_ca, oidc_issuer, oidc_audience, config_api_token); PUT region, set or not; PUT with If-Match set to the ETag from GET, again with that ETag now stale, and with no If-Match; PUT config_api.auth with a malformed list (unknown method, empty item, duplicate)
- **Then:** the valid change applies and logs request id, old and new value; each mixed one changes nothing (422 for the invalid value, 409 for the restart-only key); restart-only gives 409 naming the key; region gives 409 naming region, whether or not it is set, because it is restart-only on every part; a matching If-Match applies the change and the ETag from GET changes; a stale If-Match gets 412 and changes nothing; a PUT with no If-Match gets 428 and changes nothing; a malformed config_api.auth list gets 409, because the key is restart-only; every error is application/problem+json with the request ID; a restart drops runtime changes and the config file is unchanged on disk; the same get and update over gRPC follow the same rules, with 422 giving INVALID_ARGUMENT, 409 and 428 giving FAILED_PRECONDITION and 412 giving ABORTED (the expected hash on the gRPC update, required), and the same values changed or kept
- **Notes:** validator part is phase 1, but its ADR-0054 settings, storage and metrics work lands after; planned at phase 2 until built
- **Features:** `servers.validator.settings-runtime`

### ACC-SRV-006: Validator: GET /v1/config shows sources and never a resolved secret

Phase 2 · level `fake` · **planned**

- **Given:** settings including secret refs (env://, file://, vault://, gsm://) with registered real values, among them config_api_token as a secret ref
- **When:** GET /v1/config over HTTP and the get call over gRPC, with no config-API credential
- **Then:** each value shows its source; secrets, config_api_token included, show as their ref; no registered value appears; the call works with no auth method enabled and with none sent, because config_api.auth does not gate GET, which follows only the server's transport rules (tls.client_auth, see ACC-SRV-093); GET returns an ETag header, which is the value PUT must send as If-Match; HTTP and gRPC answers are identical
- **Notes:** validator part is phase 1, but its ADR-0054 settings, storage and metrics work lands after; planned at phase 2 until built
- **Features:** `servers.validator.settings-view`

### ACC-SRV-007: Validator: GET /v1/config is not gated, and PUT needs an enabled auth method; plain HTTP is refused under TLS

Phase 2 · level `fake` · **planned**

- **Given:** validator serve (a) with TLS and no config_api.auth method, (b) with TLS and config_api.auth set to token, (c) with insecure_http and config_api.auth set to token; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** call GET and PUT /v1/config over plain HTTP and over TLS, with no credential and with the right bearer token; repeat the get and update calls over gRPC
- **Then:** (a) GET works with no credential; PUT returns 403 with no credential and with the token, and changes nothing. (b) plain HTTP is refused; over TLS GET works with no credential, PUT with no credential gets 401, and PUT with the token applies the change. (c) GET works; PUT returns 403 even with the right token and changes nothing, because a bearer credential never crosses plain HTTP. Over gRPC, (a) and (c) give PERMISSION_DENIED and (b) gives UNAUTHENTICATED for the missing credential
- **Notes:** validator part is phase 1, but its ADR-0054 settings, storage and metrics work lands after; planned at phase 2 until built
- **Features:** `servers.validator.settings-tls`

### ACC-SRV-008: Validator: every key has all five forms and matches the settings reference

Phase 2 · level `fake` · **planned**

- **Given:** the generated key list for Validator and docs/reference/settings.md, including config_api.auth, tls.client_auth, client_ca, oidc_issuer, oidc_audience, config_api_token and region
- **When:** compare
- **Then:** every key has flag, variable (also its env file key), YAML path and, if reloadable, API path; default, required and reloadable match the table; config_api.auth, tls.client_auth, oidc_issuer, oidc_audience, client_ca, config_api_token and region are restart-only and have no API path; config_api_token takes only a secret reference, which must resolve to at least 32 bytes; config_api.auth is a list (YAML list, comma-separated flag, variable and env file value); tls.client_auth takes none, optional or require and defaults to require when client_ca is set and to none when it is not; region is optional here; the page is current
- **Notes:** validator part is phase 1, but its ADR-0054 settings, storage and metrics work lands after; planned at phase 2 until built
- **Features:** `servers.validator.settings-forms`

### ACC-SRV-009: Validator: every storage scheme works as source and output

Phase 2 · level `fake` · **planned**

- **Given:** fakes for file://, gs://, s3:// and azblob://
- **When:** run validator serve and gleip validate reading and writing the model catalog and validate -f input on each backend
- **Then:** the same results on each backend; the object layout is identical on every backend, so a copy moves between clouds
- **Notes:** validator part is phase 1, but its ADR-0054 settings, storage and metrics work lands after; planned at phase 2 until built
- **Features:** `servers.validator.storage-schemes`

### ACC-SRV-010: Validator: conditional writes hold on every backend, and a backend without them is refused

Phase 2 · level `fake` · **planned**

- **Given:** each backend fake; two writers racing on the same model catalog; then a backend fake that ignores preconditions
- **When:** write concurrently; then start validator serve on the non-conditional backend
- **Then:** create-only and replace-if-unchanged work; exactly one racer wins and the other re-reads or reports conflict; the non-conditional backend is refused at start-up with exit 3, never last-writer-wins
- **Notes:** validator part is phase 1, but its ADR-0054 settings, storage and metrics work lands after; planned at phase 2 until built
- **Features:** `servers.validator.storage-conditional`

### ACC-SRV-011: Validator: storage credentials come only from the default chain or env and file refs

Phase 2 · level `fake` · **planned**

- **Given:** each cloud fake with credentials from its default chain, from env:// and file:// refs, and a credential given as a plain setting value (PUT by a caller passing the config_api.auth token method); every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** start validator serve and scan logs at trace; then point each cloud fake at a TLS certificate no trusted CA signed and read and write
- **Then:** default chain and refs work; a literal in a secret-holding key is refused (at start-up, exit 3, or by PUT /v1/config: 422 for a reloadable key, 409 for a restart-only one such as config_api_token, because restart-only is checked before values) and neither the error, its problem+json detail nor the log repeats it; no credential appears in any log, metric or response; against the untrusted certificate every read and write fails, is counted as an error, and writes nothing
- **Notes:** validator part is phase 1, but its ADR-0054 settings, storage and metrics work lands after; planned at phase 2 until built
- **Features:** `servers.validator.storage-credentials`

### ACC-SRV-012: Validator: read, write, byte and duration series exist per kind, backend and result, with bounded labels

Phase 2 · level `fake` · **planned**

- **Given:** validator serve doing successful reads and writes, then each failure: not_found, denied, conflict, timeout, unavailable, invalid, other; run once with no region set and once with region r
- **When:** GET /metrics
- **Then:** gleip_reads_total, gleip_writes_total, gleip_read_bytes_total, gleip_write_bytes_total and gleip_io_duration_seconds carry part, region, kind, backend, result and reason (the duration histogram also carries op); region is r when set and an empty value when not, so the label is always present; each reason has a result=error series with that reason label; no label holds a device name, path or object key
- **Notes:** validator part is phase 1, but its ADR-0054 settings, storage and metrics work lands after; planned at phase 2 until built
- **Features:** `servers.validator.metrics-series`

### ACC-SRV-013: Validator: a CLI run writes its metrics to --metrics-file

Phase 2 · level `fake` · **planned**

- **Given:** gleip validate with --metrics-file to a local path, then to each storage URL
- **When:** run it
- **Then:** the file holds the same series in node-exporter textfile format, on every backend, with the region label (empty when no region is set)
- **Notes:** validator part is phase 1, but its ADR-0054 settings, storage and metrics work lands after; planned at phase 2 until built
- **Features:** `servers.validator.metrics-file`

### ACC-SRV-014: Validator: log levels by every settings form, per component, at runtime, redacted at trace

Phase 2 · level `fake` · **planned**

- **Given:** log_level set to trace, debug, info, warn and error by each of the five forms; log_levels with valid and unknown components; real secret values registered; the server has config_api.auth set to token and the caller sends the bearer token for the PUT; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** start validator serve, run gleip validate, PUT /v1/config to change levels
- **Then:** each level filters as documented, and a log_levels entry overrides log_level for that component only; an unknown component exits 3 (or 422 at runtime); a level change is always logged with old, new and source, whatever the current level (including a change to error), and raising to trace also logs a warn; at trace the secret scan finds nothing; every line has level, part, component, region where set, and request or job id
- **Notes:** validator part is phase 1, but its ADR-0054 settings, storage and metrics work lands after; planned at phase 2 until built
- **Features:** `servers.validator.logging`

### ACC-SRV-015: Publisher: every required key works from each settings source

Phase 2 · level `fake` · **planned**

- **Given:** Publisher with every required key set, one source at a time: flag, GLEIP_* variable, --env-file, --config file, and PUT /v1/config for reloadable keys; config_api.auth also as a list, a YAML list in the config file and a comma-separated value (mtls,oidc) for the flag, the variable and the env file, with client_ca, tls.client_auth optional and the oidc settings set so the list is valid (the server has config_api.auth set to token and the caller sends the bearer token, because PUT is 403 when no auth method is enabled); every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** start publisher serve and read GET /v1/config; start with config_api.auth given as an unknown method (mtls,foo), with an empty item (mtls,,oidc) and with a duplicate (mtls,mtls), in each form
- **Then:** each value is in force and GET /v1/config names its source; the list is the same two methods, mtls and oidc, from the YAML list, from --config-api-auth mtls,oidc, from GLEIP_CONFIG_API_AUTH=mtls,oidc and from that line in an env file; config_api.auth is restart-only, so PUT does not set it; each malformed list exits 3 naming config_api.auth, before any storage or device contact
- **Notes:** the oidc entry in the list is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11)
- **Features:** `servers.publisher.settings-sources`

### ACC-SRV-016: Publisher: settings precedence is API &gt; flag &gt; env &gt; env file &gt; config file &gt; default

Phase 2 · level `fake` · **planned**

- **Given:** the same key set to different values in all five forms and left unset; the server has config_api.auth set to token and the caller sends the bearer token for the PUT; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** start publisher serve, then PUT /v1/config
- **Then:** the effective value follows API, flag, env, env file, config file, default in that order; ACC-PUB-026 extends to env file and API
- **Features:** `servers.publisher.settings-precedence`

### ACC-SRV-017: Publisher: env file rejects foreign and unknown keys

Phase 2 · level `fake` · **planned**

- **Given:** an --env-file with a non-GLEIP_ key, one with an unknown GLEIP_ key, and one valid file with comments
- **When:** start publisher serve
- **Then:** the first two exit 3 naming the file and key; the valid file loads
- **Features:** `servers.publisher.settings-env-file`

### ACC-SRV-018: Publisher: a missing required key stops start-up and names every missing key

Phase 2 · level `fake` · **planned**

- **Given:** two required keys unset in every form
- **When:** start publisher serve and run gleip publish
- **Then:** exit 3 before any storage or device contact; the message names both keys
- **Features:** `servers.publisher.settings-required`

### ACC-SRV-019: Publisher: PUT /v1/config is atomic, logged, and refuses restart-only keys

Phase 2 · level `fake` · **planned**

- **Given:** a running publisher serve with config_api.auth set to token and the bearer token sent on every PUT, and the ETag from GET /v1/config sent as If-Match on every PUT except where a step says otherwise; If-Match is required
- **When:** PUT a valid reloadable change; PUT a document mixing a valid value with an invalid one, and another mixing it with a restart-only key; PUT a restart-only key (listen, TLS files, tls.client_auth, storage root, config_api.auth, client_ca, oidc_issuer, oidc_audience, config_api_token); PUT region, set or not; PUT with If-Match set to the ETag from GET, again with that ETag now stale, and with no If-Match; PUT config_api.auth with a malformed list (unknown method, empty item, duplicate)
- **Then:** the valid change applies and logs request id, old and new value; each mixed one changes nothing (422 for the invalid value, 409 for the restart-only key); restart-only gives 409 naming the key; region gives 409 naming region, whether or not it is set, because it is restart-only on every part; a matching If-Match applies the change and the ETag from GET changes; a stale If-Match gets 412 and changes nothing; a PUT with no If-Match gets 428 and changes nothing; a malformed config_api.auth list gets 409, because the key is restart-only; every error is application/problem+json with the request ID; a restart drops runtime changes and the config file is unchanged on disk; the same get and update over gRPC follow the same rules, with 422 giving INVALID_ARGUMENT, 409 and 428 giving FAILED_PRECONDITION and 412 giving ABORTED (the expected hash on the gRPC update, required), and the same values changed or kept
- **Features:** `servers.publisher.settings-runtime`

### ACC-SRV-020: Publisher: GET /v1/config shows sources and never a resolved secret

Phase 2 · level `fake` · **planned**

- **Given:** settings including secret refs (env://, file://, vault://, gsm://) with registered real values, among them config_api_token as a secret ref
- **When:** GET /v1/config over HTTP and the get call over gRPC, with no config-API credential
- **Then:** each value shows its source; secrets, config_api_token included, show as their ref; no registered value appears; the call works with no auth method enabled and with none sent, because config_api.auth does not gate GET, which follows only the server's transport rules (tls.client_auth, see ACC-SRV-094); GET returns an ETag header, which is the value PUT must send as If-Match; HTTP and gRPC answers are identical
- **Features:** `servers.publisher.settings-view`

### ACC-SRV-021: Publisher: GET /v1/config is not gated, and PUT needs an enabled auth method; plain HTTP is refused under TLS

Phase 2 · level `fake` · **planned**

- **Given:** publisher serve (a) with TLS and no config_api.auth method, (b) with TLS and config_api.auth set to token, (c) with insecure_http and config_api.auth set to token; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** call GET and PUT /v1/config over plain HTTP and over TLS, with no credential and with the right bearer token; repeat the get and update calls over gRPC
- **Then:** (a) GET works with no credential; PUT returns 403 with no credential and with the token, and changes nothing. (b) plain HTTP is refused; over TLS GET works with no credential, PUT with no credential gets 401, and PUT with the token applies the change. (c) GET works; PUT returns 403 even with the right token and changes nothing, because a bearer credential never crosses plain HTTP. Over gRPC, (a) and (c) give PERMISSION_DENIED and (b) gives UNAUTHENTICATED for the missing credential
- **Features:** `servers.publisher.settings-tls`

### ACC-SRV-022: Publisher: every key has all five forms and matches the settings reference

Phase 2 · level `fake` · **planned**

- **Given:** the generated key list for Publisher and docs/reference/settings.md, including config_api.auth, tls.client_auth, client_ca, oidc_issuer, oidc_audience, config_api_token and region
- **When:** compare
- **Then:** every key has flag, variable (also its env file key), YAML path and, if reloadable, API path; default, required and reloadable match the table; config_api.auth, tls.client_auth, oidc_issuer, oidc_audience, client_ca, config_api_token and region are restart-only and have no API path; config_api_token takes only a secret reference, which must resolve to at least 32 bytes; config_api.auth is a list (YAML list, comma-separated flag, variable and env file value); tls.client_auth takes none, optional or require and defaults to require when client_ca is set and to none when it is not; region is optional here; the page is current
- **Features:** `servers.publisher.settings-forms`

### ACC-SRV-023: Publisher: every storage scheme works as source and output

Phase 2 · level `fake` · **planned**

- **Given:** fakes for file://, gs://, s3:// and azblob://
- **When:** run publisher serve and gleip publish reading and writing bundles and indexes as sinks, and the input config on each backend
- **Then:** the same results on each backend; the layout (bundles/, devices/&lt;region&gt;/..., and the rest) is identical, so a copy moves between clouds
- **Features:** `servers.publisher.storage-schemes`

### ACC-SRV-024: Publisher: conditional writes hold on every backend, and a backend without them is refused

Phase 2 · level `fake` · **planned**

- **Given:** each backend fake; two writers racing on the same bundle; then a backend fake that ignores preconditions
- **When:** write concurrently; then start publisher serve on the non-conditional backend
- **Then:** create-only and replace-if-unchanged work; exactly one racer wins and the other re-reads or reports conflict; the non-conditional backend is refused at start-up with exit 3, never last-writer-wins
- **Features:** `servers.publisher.storage-conditional`

### ACC-SRV-025: Publisher: storage credentials come only from the default chain or env and file refs

Phase 2 · level `fake` · **planned**

- **Given:** each cloud fake with credentials from its default chain, from env:// and file:// refs, and a credential given as a plain setting value (PUT by a caller passing the config_api.auth token method); every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** start publisher serve and scan logs at trace; then point each cloud fake at a TLS certificate no trusted CA signed and read and write
- **Then:** default chain and refs work; a literal in a secret-holding key is refused (at start-up, exit 3, or by PUT /v1/config: 422 for a reloadable key, 409 for a restart-only one such as config_api_token, because restart-only is checked before values) and neither the error, its problem+json detail nor the log repeats it; no credential appears in any log, metric or response; against the untrusted certificate every read and write fails, is counted as an error, and writes nothing
- **Features:** `servers.publisher.storage-credentials`

### ACC-SRV-026: Publisher: read, write, byte and duration series exist per kind, backend and result, with bounded labels

Phase 2 · level `fake` · **planned**

- **Given:** publisher serve doing successful reads and writes, then each failure: not_found, denied, conflict, timeout, unavailable, invalid, other; run once with no region set and once with region r
- **When:** GET /metrics
- **Then:** gleip_reads_total, gleip_writes_total, gleip_read_bytes_total, gleip_write_bytes_total and gleip_io_duration_seconds carry part, region, kind, backend, result and reason (the duration histogram also carries op); region is r when set and an empty value when not, so the label is always present; each reason has a result=error series with that reason label; no label holds a device name, path or object key
- **Features:** `servers.publisher.metrics-series`

### ACC-SRV-027: Publisher: a CLI run writes its metrics to --metrics-file

Phase 2 · level `fake` · **planned**

- **Given:** gleip publish with --metrics-file to a local path, then to each storage URL
- **When:** run it
- **Then:** the file holds the same series in node-exporter textfile format, on every backend, with the region label (empty when no region is set)
- **Features:** `servers.publisher.metrics-file`

### ACC-SRV-028: Publisher: log levels by every settings form, per component, at runtime, redacted at trace

Phase 2 · level `fake` · **planned**

- **Given:** log_level set to trace, debug, info, warn and error by each of the five forms; log_levels with valid and unknown components; real secret values registered; the server has config_api.auth set to token and the caller sends the bearer token for the PUT; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** start publisher serve, run gleip publish, PUT /v1/config to change levels
- **Then:** each level filters as documented, and a log_levels entry overrides log_level for that component only; an unknown component exits 3 (or 422 at runtime); a level change is always logged with old, new and source, whatever the current level (including a change to error), and raising to trace also logs a warn; at trace the secret scan finds nothing; every line has level, part, component, region where set, and request or job id
- **Features:** `servers.publisher.logging`

### ACC-SRV-029: Executor: every required key works from each settings source

Phase 3 · level `fake` · **planned**

- **Given:** Executor with every required key set, one source at a time: flag, GLEIP_* variable, --env-file, --config file, and PUT /v1/config for reloadable keys; config_api.auth also as a list, a YAML list in the config file and a comma-separated value (mtls,oidc) for the flag, the variable and the env file, with client_ca, tls.client_auth optional and the oidc settings set so the list is valid (the server has config_api.auth set to token and the caller sends the bearer token, because PUT is 403 when no auth method is enabled); every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** start executor serve --region r and read GET /v1/config; start with config_api.auth given as an unknown method (mtls,foo), with an empty item (mtls,,oidc) and with a duplicate (mtls,mtls), in each form
- **Then:** each value is in force and GET /v1/config names its source; the list is the same two methods, mtls and oidc, from the YAML list, from --config-api-auth mtls,oidc, from GLEIP_CONFIG_API_AUTH=mtls,oidc and from that line in an env file; config_api.auth is restart-only, so PUT does not set it; each malformed list exits 3 naming config_api.auth, before any storage or device contact
- **Notes:** the oidc entry in the list is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11)
- **Features:** `servers.executor.settings-sources`

### ACC-SRV-030: Executor: settings precedence is API &gt; flag &gt; env &gt; env file &gt; config file &gt; default

Phase 3 · level `fake` · **planned**

- **Given:** the same key set to different values in all five forms and left unset; the server has config_api.auth set to token and the caller sends the bearer token for the PUT; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** start executor serve --region r, then PUT /v1/config
- **Then:** the effective value follows API, flag, env, env file, config file, default in that order; ACC-PUB-026 extends to env file and API
- **Features:** `servers.executor.settings-precedence`

### ACC-SRV-031: Executor: env file rejects foreign and unknown keys

Phase 3 · level `fake` · **planned**

- **Given:** an --env-file with a non-GLEIP_ key, one with an unknown GLEIP_ key, and one valid file with comments
- **When:** start executor serve --region r
- **Then:** the first two exit 3 naming the file and key; the valid file loads
- **Features:** `servers.executor.settings-env-file`

### ACC-SRV-032: Executor: a missing required key stops start-up and names every missing key

Phase 3 · level `fake` · **planned**

- **Given:** two required keys unset in every form
- **When:** start executor serve --region r and run gleip apply
- **Then:** exit 3 before any storage or device contact; the message names both keys
- **Features:** `servers.executor.settings-required`

### ACC-SRV-033: Executor: PUT /v1/config is atomic, logged, and refuses restart-only keys

Phase 3 · level `fake` · **planned**

- **Given:** a running executor serve --region r with config_api.auth set to token and the bearer token sent on every PUT, and the ETag from GET /v1/config sent as If-Match on every PUT except where a step says otherwise; If-Match is required
- **When:** PUT a valid reloadable change; PUT a document mixing a valid value with an invalid one, and another mixing it with a restart-only key; PUT a restart-only key (listen, TLS files, tls.client_auth, storage root, config_api.auth, client_ca, oidc_issuer, oidc_audience, config_api_token); PUT region, set or not; PUT with If-Match set to the ETag from GET, again with that ETag now stale, and with no If-Match; PUT config_api.auth with a malformed list (unknown method, empty item, duplicate)
- **Then:** the valid change applies and logs request id, old and new value; each mixed one changes nothing (422 for the invalid value, 409 for the restart-only key); restart-only gives 409 naming the key; region gives 409 naming region, whether or not it is set, because it is restart-only on every part; a matching If-Match applies the change and the ETag from GET changes; a stale If-Match gets 412 and changes nothing; a PUT with no If-Match gets 428 and changes nothing; a malformed config_api.auth list gets 409, because the key is restart-only; every error is application/problem+json with the request ID; a restart drops runtime changes and the config file is unchanged on disk; the same get and update over gRPC follow the same rules, with 422 giving INVALID_ARGUMENT, 409 and 428 giving FAILED_PRECONDITION and 412 giving ABORTED (the expected hash on the gRPC update, required), and the same values changed or kept
- **Features:** `servers.executor.settings-runtime`

### ACC-SRV-034: Executor: GET /v1/config shows sources and never a resolved secret

Phase 3 · level `fake` · **planned**

- **Given:** settings including secret refs (env://, file://, vault://, gsm://) with registered real values, among them config_api_token as a secret ref
- **When:** GET /v1/config over HTTP and the get call over gRPC, with no config-API credential
- **Then:** each value shows its source; secrets, config_api_token included, show as their ref; no registered value appears; the call works with no auth method enabled and with none sent, because config_api.auth does not gate GET, which follows only the server's transport rules (tls.client_auth, see ACC-SRV-095); GET returns an ETag header, which is the value PUT must send as If-Match; HTTP and gRPC answers are identical
- **Features:** `servers.executor.settings-view`

### ACC-SRV-035: Executor: GET /v1/config is not gated, and PUT needs an enabled auth method; plain HTTP is refused under TLS

Phase 3 · level `fake` · **planned**

- **Given:** executor serve --region r (a) with TLS and no config_api.auth method, (b) with TLS and config_api.auth set to token, (c) with insecure_http and config_api.auth set to token; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** call GET and PUT /v1/config over plain HTTP and over TLS, with no credential and with the right bearer token; repeat the get and update calls over gRPC
- **Then:** (a) GET works with no credential; PUT returns 403 with no credential and with the token, and changes nothing. (b) plain HTTP is refused; over TLS GET works with no credential, PUT with no credential gets 401, and PUT with the token applies the change. (c) GET works; PUT returns 403 even with the right token and changes nothing, because a bearer credential never crosses plain HTTP. Over gRPC, (a) and (c) give PERMISSION_DENIED and (b) gives UNAUTHENTICATED for the missing credential
- **Features:** `servers.executor.settings-tls`

### ACC-SRV-036: Executor: every key has all five forms and matches the settings reference

Phase 3 · level `fake` · **planned**

- **Given:** the generated key list for Executor and docs/reference/settings.md, including config_api.auth, tls.client_auth, client_ca, oidc_issuer, oidc_audience, config_api_token and region
- **When:** compare
- **Then:** every key has flag, variable (also its env file key), YAML path and, if reloadable, API path; default, required and reloadable match the table; config_api.auth, tls.client_auth, oidc_issuer, oidc_audience, client_ca, config_api_token and region are restart-only and have no API path; config_api_token takes only a secret reference, which must resolve to at least 32 bytes; config_api.auth is a list (YAML list, comma-separated flag, variable and env file value); tls.client_auth takes none, optional or require and defaults to require when client_ca is set and to none when it is not; region is required here, as ADR-0004 says; the page is current
- **Features:** `servers.executor.settings-forms`

### ACC-SRV-037: Executor: every storage scheme works as source and output

Phase 3 · level `fake` · **planned**

- **Given:** fakes for file://, gs://, s3:// and azblob://
- **When:** run executor serve --region r and gleip apply reading and writing bundle sources, baselines, backups, results and locks on each backend
- **Then:** the same results on each backend; the layout (bundles/, devices/&lt;region&gt;/..., and the rest) is identical, so a copy moves between clouds
- **Features:** `servers.executor.storage-schemes`

### ACC-SRV-038: Executor: conditional writes hold on every backend, and a backend without them is refused

Phase 3 · level `fake` · **planned**

- **Given:** each backend fake; two writers racing on the same baseline; then a backend fake that ignores preconditions
- **When:** write concurrently; then start executor serve --region r on the non-conditional backend
- **Then:** create-only and replace-if-unchanged work; exactly one racer wins and the other re-reads or reports conflict; the non-conditional backend is refused at start-up with exit 3, never last-writer-wins
- **Features:** `servers.executor.storage-conditional`

### ACC-SRV-039: Executor: storage credentials come only from the default chain or env and file refs

Phase 3 · level `fake` · **planned**

- **Given:** each cloud fake with credentials from its default chain, from env:// and file:// refs, and a credential given as a plain setting value (PUT by a caller passing the config_api.auth token method); every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** start executor serve --region r and scan logs at trace; then point each cloud fake at a TLS certificate no trusted CA signed and read and write
- **Then:** default chain and refs work; a literal in a secret-holding key is refused (at start-up, exit 3, or by PUT /v1/config: 422 for a reloadable key, 409 for a restart-only one such as config_api_token, because restart-only is checked before values) and neither the error, its problem+json detail nor the log repeats it; no credential appears in any log, metric or response; against the untrusted certificate every read and write fails, is counted as an error, and writes nothing
- **Features:** `servers.executor.storage-credentials`

### ACC-SRV-040: Executor: read, write, byte and duration series exist per kind, backend and result, with bounded labels

Phase 3 · level `fake` · **planned**

- **Given:** executor serve --region r doing successful reads and writes, then each failure: not_found, denied, conflict, timeout, unavailable, invalid, other
- **When:** GET /metrics
- **Then:** gleip_reads_total, gleip_writes_total, gleip_read_bytes_total, gleip_write_bytes_total and gleip_io_duration_seconds carry part, region r, kind, backend, result and reason (the duration histogram also carries op); each reason has a result=error series with that reason label; no label holds a device name, path or object key
- **Features:** `servers.executor.metrics-series`

### ACC-SRV-041: Executor: a CLI run writes its metrics to --metrics-file

Phase 3 · level `fake` · **planned**

- **Given:** gleip apply with --metrics-file to a local path, then to each storage URL
- **When:** run it
- **Then:** the file holds the same series in node-exporter textfile format, on every backend, with the region label (empty when no region is set)
- **Features:** `servers.executor.metrics-file`

### ACC-SRV-042: Executor: log levels by every settings form, per component, at runtime, redacted at trace

Phase 3 · level `fake` · **planned**

- **Given:** log_level set to trace, debug, info, warn and error by each of the five forms; log_levels with valid and unknown components; real secret values registered; the server has config_api.auth set to token and the caller sends the bearer token for the PUT; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** start executor serve --region r, run gleip apply, PUT /v1/config to change levels
- **Then:** each level filters as documented, and a log_levels entry overrides log_level for that component only; an unknown component exits 3 (or 422 at runtime); a level change is always logged with old, new and source, whatever the current level (including a change to error), and raising to trace also logs a warn; at trace the secret scan finds nothing; every line has level, part, component, region where set, and request or job id
- **Features:** `servers.executor.logging`

### ACC-SRV-043: Poller: every required key works from each settings source

Phase 3 · level `fake` · **planned**

- **Given:** Poller with every required key set, one source at a time: flag, GLEIP_* variable, --env-file, --config file, and PUT /v1/config for reloadable keys; config_api.auth also as a list, a YAML list in the config file and a comma-separated value (mtls,oidc) for the flag, the variable and the env file, with client_ca, tls.client_auth optional and the oidc settings set so the list is valid (the server has config_api.auth set to token and the caller sends the bearer token, because PUT is 403 when no auth method is enabled); every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** start poller serve --region r and read GET /v1/config; start with config_api.auth given as an unknown method (mtls,foo), with an empty item (mtls,,oidc) and with a duplicate (mtls,mtls), in each form
- **Then:** each value is in force and GET /v1/config names its source; the list is the same two methods, mtls and oidc, from the YAML list, from --config-api-auth mtls,oidc, from GLEIP_CONFIG_API_AUTH=mtls,oidc and from that line in an env file; config_api.auth is restart-only, so PUT does not set it; each malformed list exits 3 naming config_api.auth, before any storage or device contact
- **Notes:** the oidc entry in the list is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11)
- **Features:** `servers.poller.settings-sources`

### ACC-SRV-044: Poller: settings precedence is API &gt; flag &gt; env &gt; env file &gt; config file &gt; default

Phase 3 · level `fake` · **planned**

- **Given:** the same key set to different values in all five forms and left unset; the server has config_api.auth set to token and the caller sends the bearer token for the PUT; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** start poller serve --region r, then PUT /v1/config
- **Then:** the effective value follows API, flag, env, env file, config file, default in that order; ACC-PUB-026 extends to env file and API
- **Features:** `servers.poller.settings-precedence`

### ACC-SRV-045: Poller: env file rejects foreign and unknown keys

Phase 3 · level `fake` · **planned**

- **Given:** an --env-file with a non-GLEIP_ key, one with an unknown GLEIP_ key, and one valid file with comments
- **When:** start poller serve --region r
- **Then:** the first two exit 3 naming the file and key; the valid file loads
- **Features:** `servers.poller.settings-env-file`

### ACC-SRV-046: Poller: a missing required key stops start-up and names every missing key

Phase 3 · level `fake` · **planned**

- **Given:** two required keys unset in every form
- **When:** start poller serve --region r and run gleip capture
- **Then:** exit 3 before any storage or device contact; the message names both keys
- **Features:** `servers.poller.settings-required`

### ACC-SRV-047: Poller: PUT /v1/config is atomic, logged, and refuses restart-only keys

Phase 3 · level `fake` · **planned**

- **Given:** a running poller serve --region r with config_api.auth set to token and the bearer token sent on every PUT, and the ETag from GET /v1/config sent as If-Match on every PUT except where a step says otherwise; If-Match is required
- **When:** PUT a valid reloadable change; PUT a document mixing a valid value with an invalid one, and another mixing it with a restart-only key; PUT a restart-only key (listen, TLS files, tls.client_auth, storage root, config_api.auth, client_ca, oidc_issuer, oidc_audience, config_api_token); PUT region, set or not; PUT with If-Match set to the ETag from GET, again with that ETag now stale, and with no If-Match; PUT config_api.auth with a malformed list (unknown method, empty item, duplicate)
- **Then:** the valid change applies and logs request id, old and new value; each mixed one changes nothing (422 for the invalid value, 409 for the restart-only key); restart-only gives 409 naming the key; region gives 409 naming region, whether or not it is set, because it is restart-only on every part; a matching If-Match applies the change and the ETag from GET changes; a stale If-Match gets 412 and changes nothing; a PUT with no If-Match gets 428 and changes nothing; a malformed config_api.auth list gets 409, because the key is restart-only; every error is application/problem+json with the request ID; a restart drops runtime changes and the config file is unchanged on disk; the same get and update over gRPC follow the same rules, with 422 giving INVALID_ARGUMENT, 409 and 428 giving FAILED_PRECONDITION and 412 giving ABORTED (the expected hash on the gRPC update, required), and the same values changed or kept
- **Features:** `servers.poller.settings-runtime`

### ACC-SRV-048: Poller: GET /v1/config shows sources and never a resolved secret

Phase 3 · level `fake` · **planned**

- **Given:** settings including secret refs (env://, file://, vault://, gsm://) with registered real values, among them config_api_token as a secret ref
- **When:** GET /v1/config over HTTP and the get call over gRPC, with no config-API credential
- **Then:** each value shows its source; secrets, config_api_token included, show as their ref; no registered value appears; the call works with no auth method enabled and with none sent, because config_api.auth does not gate GET, which follows only the server's transport rules (tls.client_auth, see ACC-SRV-096); GET returns an ETag header, which is the value PUT must send as If-Match; HTTP and gRPC answers are identical
- **Features:** `servers.poller.settings-view`

### ACC-SRV-049: Poller: GET /v1/config is not gated, and PUT needs an enabled auth method; plain HTTP is refused under TLS

Phase 3 · level `fake` · **planned**

- **Given:** poller serve --region r (a) with TLS and no config_api.auth method, (b) with TLS and config_api.auth set to token, (c) with insecure_http and config_api.auth set to token; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** call GET and PUT /v1/config over plain HTTP and over TLS, with no credential and with the right bearer token; repeat the get and update calls over gRPC
- **Then:** (a) GET works with no credential; PUT returns 403 with no credential and with the token, and changes nothing. (b) plain HTTP is refused; over TLS GET works with no credential, PUT with no credential gets 401, and PUT with the token applies the change. (c) GET works; PUT returns 403 even with the right token and changes nothing, because a bearer credential never crosses plain HTTP. Over gRPC, (a) and (c) give PERMISSION_DENIED and (b) gives UNAUTHENTICATED for the missing credential
- **Features:** `servers.poller.settings-tls`

### ACC-SRV-050: Poller: every key has all five forms and matches the settings reference

Phase 3 · level `fake` · **planned**

- **Given:** the generated key list for Poller and docs/reference/settings.md, including config_api.auth, tls.client_auth, client_ca, oidc_issuer, oidc_audience, config_api_token and region
- **When:** compare
- **Then:** every key has flag, variable (also its env file key), YAML path and, if reloadable, API path; default, required and reloadable match the table; config_api.auth, tls.client_auth, oidc_issuer, oidc_audience, client_ca, config_api_token and region are restart-only and have no API path; config_api_token takes only a secret reference, which must resolve to at least 32 bytes; config_api.auth is a list (YAML list, comma-separated flag, variable and env file value); tls.client_auth takes none, optional or require and defaults to require when client_ca is set and to none when it is not; region is required here, as ADR-0004 says; the page is current
- **Features:** `servers.poller.settings-forms`

### ACC-SRV-051: Poller: every storage scheme works as source and output

Phase 3 · level `fake` · **planned**

- **Given:** fakes for file://, gs://, s3:// and azblob://
- **When:** run poller serve --region r and gleip capture reading and writing captures, reports and locks on each backend
- **Then:** the same results on each backend; the object layout is identical on every backend, so a copy moves between clouds
- **Features:** `servers.poller.storage-schemes`

### ACC-SRV-052: Poller: conditional writes hold on every backend, and a backend without them is refused

Phase 3 · level `fake` · **planned**

- **Given:** each backend fake; two writers racing on the same capture; then a backend fake that ignores preconditions
- **When:** write concurrently; then start poller serve --region r on the non-conditional backend
- **Then:** create-only and replace-if-unchanged work; exactly one racer wins and the other re-reads or reports conflict; the non-conditional backend is refused at start-up with exit 3, never last-writer-wins
- **Features:** `servers.poller.storage-conditional`

### ACC-SRV-053: Poller: storage credentials come only from the default chain or env and file refs

Phase 3 · level `fake` · **planned**

- **Given:** each cloud fake with credentials from its default chain, from env:// and file:// refs, and a credential given as a plain setting value (PUT by a caller passing the config_api.auth token method); every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** start poller serve --region r and scan logs at trace; then point each cloud fake at a TLS certificate no trusted CA signed and read and write
- **Then:** default chain and refs work; a literal in a secret-holding key is refused (at start-up, exit 3, or by PUT /v1/config: 422 for a reloadable key, 409 for a restart-only one such as config_api_token, because restart-only is checked before values) and neither the error, its problem+json detail nor the log repeats it; no credential appears in any log, metric or response; against the untrusted certificate every read and write fails, is counted as an error, and writes nothing
- **Features:** `servers.poller.storage-credentials`

### ACC-SRV-054: Poller: read, write, byte and duration series exist per kind, backend and result, with bounded labels

Phase 3 · level `fake` · **planned**

- **Given:** poller serve --region r doing successful reads and writes, then each failure: not_found, denied, conflict, timeout, unavailable, invalid, other
- **When:** GET /metrics
- **Then:** gleip_reads_total, gleip_writes_total, gleip_read_bytes_total, gleip_write_bytes_total and gleip_io_duration_seconds carry part, region r, kind, backend, result and reason (the duration histogram also carries op); each reason has a result=error series with that reason label; no label holds a device name, path or object key
- **Features:** `servers.poller.metrics-series`

### ACC-SRV-055: Poller: a CLI run writes its metrics to --metrics-file

Phase 3 · level `fake` · **planned**

- **Given:** gleip capture with --metrics-file to a local path, then to each storage URL
- **When:** run it
- **Then:** the file holds the same series in node-exporter textfile format, on every backend, with the region label (empty when no region is set)
- **Features:** `servers.poller.metrics-file`

### ACC-SRV-056: Poller: log levels by every settings form, per component, at runtime, redacted at trace

Phase 3 · level `fake` · **planned**

- **Given:** log_level set to trace, debug, info, warn and error by each of the five forms; log_levels with valid and unknown components; real secret values registered; the server has config_api.auth set to token and the caller sends the bearer token for the PUT; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** start poller serve --region r, run gleip capture, PUT /v1/config to change levels
- **Then:** each level filters as documented, and a log_levels entry overrides log_level for that component only; an unknown component exits 3 (or 422 at runtime); a level change is always logged with old, new and source, whatever the current level (including a change to error), and raising to trace also logs a warn; at trace the secret scan finds nothing; every line has level, part, component, region where set, and request or job id
- **Features:** `servers.poller.logging`

### ACC-SRV-057: Validator: config API auth mtls passes with a client cert from client_ca, a client with no cert gets 403, and an untrusted cert fails the handshake

Phase 2 · level `fake` · **planned**

- **Given:** validator serve over TLS with config_api.auth set to mtls, client_ca set and tls.client_auth set to optional (mtls needs client_ca and optional or require); a client cert signed by that CA, a client cert signed by another CA, and a bearer token that would pass if the token method were enabled; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** PUT a reloadable change over HTTP and over the gRPC update call, with each client cert and with none; GET /v1/config with no client cert and with the other CA's cert
- **Then:** the CA-signed cert applies the change and gRPC answers OK; no client cert gets 403 and PERMISSION_DENIED, not 401, because mtls is the only method and no HTTP challenge exists for a client certificate; the log names mtls and the reason missing, and nothing changes; a cert the CA does not sign fails the TLS handshake, so no request is processed and no 401 or 403 is sent, on GET /v1/config too, and nothing changes; the bearer token alone, with no client cert, gets the same 403, with the log naming mtls and missing, because a method that is not enabled never authenticates; GET /v1/config with no client cert works, because config_api.auth does not gate it
- **Notes:** validator part is phase 1, but its ADR-0054 settings, storage and metrics work lands after; planned at phase 2 until built. The ADR gives 403 for HTTP; PERMISSION_DENIED over gRPC is taken from the table's 403 row
- **Features:** `servers.validator.auth-mtls`

### ACC-SRV-058: Validator: config API auth oidc passes with a valid JWT and fails on every defect

Phase 2 · level `fake` · **planned**

- **Given:** validator serve over TLS with config_api.auth set to oidc and oidc_issuer and oidc_audience set; a fake issuer serving a JWKS over TLS that the server trusts; JWTs signed by a key in the JWKS with the right iss and aud and an exp an hour ahead, and others with a wrong iss, a wrong aud, an exp an hour past, a signature by a key not in the JWKS, alg none, and a malformed token; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** PUT a reloadable change over HTTP (Authorization: Bearer) and over gRPC (authorization: Bearer metadata) with each JWT as the bearer credential, then with no credential and with an empty bearer; count the JWKS fetches
- **Then:** the valid JWT applies the change over HTTP and gRPC; every other JWT, and no credential, gets 401 and UNAUTHENTICATED with a body that only says authentication failed and a WWW-Authenticate challenge, and nothing changes; the log names oidc and one reason from the fixed list: missing with no credential, expired for the past exp, wrong_audience for the wrong aud, wrong_issuer for the wrong iss, bad_signature for the key not in the JWKS (an unknown kid) and for alg none (an alg not allow-listed), and malformed for the malformed token; an empty bearer is never accepted and is logged as missing; the JWKS is fetched over verified TLS and cached, so two valid calls cause one fetch
- **Notes:** validator part is phase 1, but its ADR-0054 settings, storage and metrics work lands after; planned at phase 2 until built. oidc is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11): it is specified but not built until a Proposed ADR for the JWT and JWKS library is approved
- **Features:** `servers.validator.auth-oidc`

### ACC-SRV-059: Validator: config API auth token passes with the referenced secret and fails otherwise

Phase 2 · level `fake` · **planned**

- **Given:** validator serve over TLS with config_api.auth set to token and config_api_token set to an env:// reference holding a registered secret of 32 bytes or more; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** PUT a reloadable change over HTTP (Authorization: Bearer) and over gRPC (authorization: Bearer metadata) with the right bearer token, with a wrong token of the same length, with a prefix of the right token, with the right token plus one more character, with an empty bearer, and with no credential; then start with config_api_token set to a literal
- **Then:** only the right token applies the change; every other call gets 401 and UNAUTHENTICATED with a body that only says authentication failed and a WWW-Authenticate challenge, the log names token and one reason from the fixed list (wrong_token for the wrong token, the prefix and the extra character; missing with no credential; an empty bearer never matches and is logged as missing), and nothing changes; the literal is refused at start-up with exit 3, and neither the error nor the log repeats it; GET /v1/config shows config_api_token as its reference
- **Notes:** validator part is phase 1, but its ADR-0054 settings, storage and metrics work lands after; planned at phase 2 until built. Constant-time comparison cannot be observed in a black-box case. It needs a unit test on the compare function or a review. This case checks equality semantics only
- **Features:** `servers.validator.auth-token`

### ACC-SRV-060: Validator: config API auth with several methods enabled accepts any one that passes

Phase 2 · level `fake` · **planned**

- **Given:** validator serve over TLS with config_api.auth set to mtls, oidc and token, each fully configured (client_ca set, tls.client_auth optional), with a valid and an invalid credential of each kind; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** PUT a reloadable change over HTTP and over gRPC with only a valid client cert, with only a valid JWT, and with only the valid token; then with a valid client cert and an invalid bearer, with the valid token and no client cert, with no valid credential, and with the valid token and a cert from another CA
- **Then:** each valid credential alone applies the change; a request that passes any one method is authenticated even when its bearer is invalid; a bearer value is accepted if it passes oidc or token; with the valid token and a cert from another CA the handshake fails and nothing changes, because an untrusted cert is never ignored; with no valid credential the answer is 401 and UNAUTHENTICATED with a body that only says authentication failed and one WWW-Authenticate challenge per enabled bearer method (two here, oidc and token), nothing changes, and the log has one entry per enabled method with its reason from the fixed list (missing for the method with nothing to check) and no credential
- **Notes:** validator part is phase 1, but its ADR-0054 settings, storage and metrics work lands after; planned at phase 2 until built. oidc is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11): it is specified but not built until a Proposed ADR for the JWT and JWKS library is approved
- **Features:** `servers.validator.auth-multiple`

### ACC-SRV-061: Validator: the config update call is 403 with no auth method, and always under insecure_http

Phase 2 · level `fake` · **planned**

- **Given:** validator serve (a) with TLS and no config_api.auth method, (b) with insecure_http and config_api.auth set to token and oidc, with the valid token and a valid JWT ready, (c) with TLS and config_api.auth set to token; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** PUT a reloadable change over HTTP and over gRPC with no credential, with a wrong token, and with the valid token (and in (b) the valid JWT); GET /v1/config in each setup
- **Then:** in (a) and (b) every PUT gets 403 and PERMISSION_DENIED, never 401, and changes nothing, so the answer does not reveal whether a credential is right; in (b) the valid token and the valid JWT are refused too; no credential appears in a response or a log; GET /v1/config works in every setup; in (c) the same valid token applies the change, so only the setup made it 403
- **Notes:** validator part is phase 1, but its ADR-0054 settings, storage and metrics work lands after; planned at phase 2 until built
- **Features:** `servers.validator.auth-disabled`

### ACC-SRV-062: Validator: a failed config API check returns 401 and never leaks the token or JWT

Phase 2 · level `fake` · **planned**

- **Given:** validator serve over TLS with config_api.auth set to mtls, oidc and token, client_ca set and tls.client_auth optional, at log level trace; the real config_api_token, a wrong token and a JWT with a wrong aud registered as secrets for the output scan
- **When:** PUT with the wrong token, with the wrong-aud JWT and with no credential, over HTTP and over gRPC; connect with a client cert from another CA; scan every response body and header, every log line, GET /v1/config and /metrics
- **Then:** each PUT answers 401 and UNAUTHENTICATED; the HTTP body is application/problem+json with type, title, status, detail and the request ID, and its detail only says authentication failed, naming no method and no reason; the log lines carry the request ID, one entry per method tried and its reason from the fixed list (oidc is wrong_audience for the wrong-aud JWT, missing with no credential; token is wrong_token for the wrong token); the cert from another CA fails the handshake and nothing is processed; none of the registered values, and no part of an Authorization header, appears anywhere that was scanned
- **Notes:** validator part is phase 1, but its ADR-0054 settings, storage and metrics work lands after; planned at phase 2 until built. oidc is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11): it is specified but not built until a Proposed ADR for the JWT and JWKS library is approved
- **Features:** `servers.validator.auth-no-leak`

### ACC-SRV-063: Validator: with the OIDC JWKS unreachable, oidc fails closed and the other methods keep working

Phase 2 · level `fake` · **planned**

- **Given:** validator serve over TLS with config_api.auth set to oidc, token and mtls; the issuer's JWKS endpoint refusing connections, then answering with a certificate no trusted CA signed, then reachable; a valid JWT, the valid token and a valid client cert; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** start the server with the endpoint refusing connections; PUT a reloadable change with each credential in each of the three states; read /healthz and GET /v1/config
- **Then:** the server starts and keeps serving with the endpoint down; while it is down or answering with the untrusted certificate the JWT gets 401 and UNAUTHENTICATED naming oidc, is never accepted from unverified keys, and changes nothing; the token and the client cert still apply the change in all three states; once the endpoint is reachable the JWT works without a restart
- **Notes:** validator part is phase 1, but its ADR-0054 settings, storage and metrics work lands after; planned at phase 2 until built. Starts with an empty cache. How long keys stay cached, when they refresh and what expiry does are in ACC-SRV-097. oidc is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11): it is specified but not built until a Proposed ADR for the JWT and JWKS library is approved
- **Features:** `servers.validator.auth-jwks`

### ACC-SRV-064: Validator: region is optional, restart-only, and labels logs and metrics when set

Phase 2 · level `fake` · **planned**

- **Given:** validator serve with no region in any form, then with region r set by flag, GLEIP_* variable, --env-file and --config file in turn; config_api.auth set to token; a config set with devices in regions r and s; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** start; validate the set with no request region and with region s in the request; read the logs, /metrics and GET /v1/config; PUT region with the bearer token
- **Then:** with no region the server starts, with no exit 3, no log line carries a region and every gleip_* series has a region label with an empty value, and validation covers every region; with region r each form sets it, and GET /v1/config shows r, its source, and that it is not reloadable; every log line and gleip_* series carries region r; validation with no request region covers only region r devices (the default for WithRegion) and a request region s overrides it; PUT region gives 409 and FAILED_PRECONDITION naming region, set or not, and the effective value does not change
- **Notes:** validator part is phase 1, but its ADR-0054 settings, storage and metrics work lands after; planned at phase 2 until built
- **Features:** `servers.validator.region`

### ACC-SRV-065: Validator: every API error follows the status table, as problem+json with a request ID

Phase 2 · level `fake` · **planned**

- **Given:** validator serve with config_api.auth set to token; a driver that can cause each case: a body that cannot be parsed, an invalid value, an unknown key, a literal for a secret key, no credential, a restart-only key, an unknown resource, a method the path does not allow, a stale If-Match on PUT /v1/config, a missing If-Match, a stale expected hash on the gRPC update, a body over the size limit, a wrong content type, calls over a rate limit set low, an injected internal fault, a server that is not ready or shutting down, an unreachable storage backend, a storage call that times out and POST /v1/validate with a config that has errors, with a document that cannot be parsed, with a request the server cannot read as a request (a broken multipart body) and with an invalid request
- **When:** make each call over HTTP and the matching call over gRPC; start with a missing required key, a bad env file, an unknown GLEIP_ key, a backend without conditional writes, and an unreachable storage backend
- **Then:** each case answers its row of the status table: 400 and INVALID_ARGUMENT for a PUT /v1/config body that cannot be parsed, and for a validate request the server cannot read as a request; 422 and INVALID_ARGUMENT for an invalid value, an unknown key and a literal for a secret key that is not restart-only; 401 with WWW-Authenticate and UNAUTHENTICATED for no or a failed credential; 403 and PERMISSION_DENIED with the update call disabled; 404 and NOT_FOUND for an unknown resource; 405 with Allow, listing the methods the path does take, for a method the path does not allow (gRPC: UNIMPLEMENTED for a call the service lacks); 409 and FAILED_PRECONDITION for a restart-only key; 412 and ABORTED for a stale If-Match or expected hash, on PUT /v1/config; 428 and FAILED_PRECONDITION for a missing If-Match, on PUT /v1/config; 413 and RESOURCE_EXHAUSTED for a body over the limit; 415 and INVALID_ARGUMENT for a wrong content type; 429 with Retry-After and RESOURCE_EXHAUSTED over the rate limit; 500 and INTERNAL for the fault; 503 with Retry-After and UNAVAILABLE when not ready (/readyz included), shutting down or storage is unreachable; 504 and DEADLINE_EXCEEDED for a storage timeout; each case has one HTTP status and one gRPC code; every HTTP error body is application/problem+json with type, title, status, detail and the request ID, status equals the HTTP code, and detail holds no secret, token or rejected literal; every HTTP status seen is a standard RFC 9110 code; success is 200 or 204 with gRPC OK; POST /v1/validate with a config that has errors is 200 with the report and valid false, and so is a document that cannot be parsed, with a report holding a CV1xxx parse error; gRPC is OK with valid false for both; 400 is only for a request the server cannot read as a request; 422 is only for an invalid request; the order of the checks is ACC-SRV-101; start-up with a missing required key, a bad env file, an unknown GLEIP_ key or a backend without conditional writes exits 3, start-up with storage unreachable exits 4, and neither serves
- **Notes:** validator part is phase 1, but its ADR-0054 settings, storage and metrics work lands after; planned at phase 2 until built. The table is not one to one: 400, 415 and 422 all map to INVALID_ARGUMENT, 409 for a restart-only key and 428 to FAILED_PRECONDITION, 409 for a lock and 412 to ABORTED, and 413 and 429 to RESOURCE_EXHAUSTED. This case checks HTTP to gRPC per row, not the reverse; the shipped validator differs in three ways that a separate follow-up issue changes, with its own ACC-VAL cases: POST /v1/validate answers 422 with a report where this case expects 200 and valid false, error bodies are a plain error object and not problem+json, and /readyz answers 503 with no Retry-After
- **Features:** `servers.validator.status-codes`

### ACC-SRV-066: Publisher: config API auth mtls passes with a client cert from client_ca, a client with no cert gets 403, and an untrusted cert fails the handshake

Phase 2 · level `fake` · **planned**

- **Given:** publisher serve over TLS with config_api.auth set to mtls, client_ca set and tls.client_auth set to optional (mtls needs client_ca and optional or require); a client cert signed by that CA, a client cert signed by another CA, and a bearer token that would pass if the token method were enabled; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** PUT a reloadable change over HTTP and over the gRPC update call, with each client cert and with none; GET /v1/config with no client cert and with the other CA's cert
- **Then:** the CA-signed cert applies the change and gRPC answers OK; no client cert gets 403 and PERMISSION_DENIED, not 401, because mtls is the only method and no HTTP challenge exists for a client certificate; the log names mtls and the reason missing, and nothing changes; a cert the CA does not sign fails the TLS handshake, so no request is processed and no 401 or 403 is sent, on GET /v1/config too, and nothing changes; the bearer token alone, with no client cert, gets the same 403, with the log naming mtls and missing, because a method that is not enabled never authenticates; GET /v1/config with no client cert works, because config_api.auth does not gate it
- **Notes:** The ADR gives 403 for HTTP; PERMISSION_DENIED over gRPC is taken from the table's 403 row
- **Features:** `servers.publisher.auth-mtls`

### ACC-SRV-067: Publisher: config API auth oidc passes with a valid JWT and fails on every defect

Phase 2 · level `fake` · **planned**

- **Given:** publisher serve over TLS with config_api.auth set to oidc and oidc_issuer and oidc_audience set; a fake issuer serving a JWKS over TLS that the server trusts; JWTs signed by a key in the JWKS with the right iss and aud and an exp an hour ahead, and others with a wrong iss, a wrong aud, an exp an hour past, a signature by a key not in the JWKS, alg none, and a malformed token; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** PUT a reloadable change over HTTP (Authorization: Bearer) and over gRPC (authorization: Bearer metadata) with each JWT as the bearer credential, then with no credential and with an empty bearer; count the JWKS fetches
- **Then:** the valid JWT applies the change over HTTP and gRPC; every other JWT, and no credential, gets 401 and UNAUTHENTICATED with a body that only says authentication failed and a WWW-Authenticate challenge, and nothing changes; the log names oidc and one reason from the fixed list: missing with no credential, expired for the past exp, wrong_audience for the wrong aud, wrong_issuer for the wrong iss, bad_signature for the key not in the JWKS (an unknown kid) and for alg none (an alg not allow-listed), and malformed for the malformed token; an empty bearer is never accepted and is logged as missing; the JWKS is fetched over verified TLS and cached, so two valid calls cause one fetch
- **Notes:** oidc is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11): it is specified but not built until a Proposed ADR for the JWT and JWKS library is approved
- **Features:** `servers.publisher.auth-oidc`

### ACC-SRV-068: Publisher: config API auth token passes with the referenced secret and fails otherwise

Phase 2 · level `fake` · **planned**

- **Given:** publisher serve over TLS with config_api.auth set to token and config_api_token set to an env:// reference holding a registered secret of 32 bytes or more; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** PUT a reloadable change over HTTP (Authorization: Bearer) and over gRPC (authorization: Bearer metadata) with the right bearer token, with a wrong token of the same length, with a prefix of the right token, with the right token plus one more character, with an empty bearer, and with no credential; then start with config_api_token set to a literal
- **Then:** only the right token applies the change; every other call gets 401 and UNAUTHENTICATED with a body that only says authentication failed and a WWW-Authenticate challenge, the log names token and one reason from the fixed list (wrong_token for the wrong token, the prefix and the extra character; missing with no credential; an empty bearer never matches and is logged as missing), and nothing changes; the literal is refused at start-up with exit 3, and neither the error nor the log repeats it; GET /v1/config shows config_api_token as its reference
- **Notes:** Constant-time comparison cannot be observed in a black-box case. It needs a unit test on the compare function or a review. This case checks equality semantics only
- **Features:** `servers.publisher.auth-token`

### ACC-SRV-069: Publisher: config API auth with several methods enabled accepts any one that passes

Phase 2 · level `fake` · **planned**

- **Given:** publisher serve over TLS with config_api.auth set to mtls, oidc and token, each fully configured (client_ca set, tls.client_auth optional), with a valid and an invalid credential of each kind; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** PUT a reloadable change over HTTP and over gRPC with only a valid client cert, with only a valid JWT, and with only the valid token; then with a valid client cert and an invalid bearer, with the valid token and no client cert, with no valid credential, and with the valid token and a cert from another CA
- **Then:** each valid credential alone applies the change; a request that passes any one method is authenticated even when its bearer is invalid; a bearer value is accepted if it passes oidc or token; with the valid token and a cert from another CA the handshake fails and nothing changes, because an untrusted cert is never ignored; with no valid credential the answer is 401 and UNAUTHENTICATED with a body that only says authentication failed and one WWW-Authenticate challenge per enabled bearer method (two here, oidc and token), nothing changes, and the log has one entry per enabled method with its reason from the fixed list (missing for the method with nothing to check) and no credential
- **Notes:** oidc is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11): it is specified but not built until a Proposed ADR for the JWT and JWKS library is approved
- **Features:** `servers.publisher.auth-multiple`

### ACC-SRV-070: Publisher: the config update call is 403 with no auth method, and always under insecure_http

Phase 2 · level `fake` · **planned**

- **Given:** publisher serve (a) with TLS and no config_api.auth method, (b) with insecure_http and config_api.auth set to token and oidc, with the valid token and a valid JWT ready, (c) with TLS and config_api.auth set to token; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** PUT a reloadable change over HTTP and over gRPC with no credential, with a wrong token, and with the valid token (and in (b) the valid JWT); GET /v1/config in each setup
- **Then:** in (a) and (b) every PUT gets 403 and PERMISSION_DENIED, never 401, and changes nothing, so the answer does not reveal whether a credential is right; in (b) the valid token and the valid JWT are refused too; no credential appears in a response or a log; GET /v1/config works in every setup; in (c) the same valid token applies the change, so only the setup made it 403
- **Features:** `servers.publisher.auth-disabled`

### ACC-SRV-071: Publisher: a failed config API check returns 401 and never leaks the token or JWT

Phase 2 · level `fake` · **planned**

- **Given:** publisher serve over TLS with config_api.auth set to mtls, oidc and token, client_ca set and tls.client_auth optional, at log level trace; the real config_api_token, a wrong token and a JWT with a wrong aud registered as secrets for the output scan
- **When:** PUT with the wrong token, with the wrong-aud JWT and with no credential, over HTTP and over gRPC; connect with a client cert from another CA; scan every response body and header, every log line, GET /v1/config and /metrics
- **Then:** each PUT answers 401 and UNAUTHENTICATED; the HTTP body is application/problem+json with type, title, status, detail and the request ID, and its detail only says authentication failed, naming no method and no reason; the log lines carry the request ID, one entry per method tried and its reason from the fixed list (oidc is wrong_audience for the wrong-aud JWT, missing with no credential; token is wrong_token for the wrong token); the cert from another CA fails the handshake and nothing is processed; none of the registered values, and no part of an Authorization header, appears anywhere that was scanned
- **Notes:** oidc is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11): it is specified but not built until a Proposed ADR for the JWT and JWKS library is approved
- **Features:** `servers.publisher.auth-no-leak`

### ACC-SRV-072: Publisher: with the OIDC JWKS unreachable, oidc fails closed and the other methods keep working

Phase 2 · level `fake` · **planned**

- **Given:** publisher serve over TLS with config_api.auth set to oidc, token and mtls; the issuer's JWKS endpoint refusing connections, then answering with a certificate no trusted CA signed, then reachable; a valid JWT, the valid token and a valid client cert; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** start the server with the endpoint refusing connections; PUT a reloadable change with each credential in each of the three states; read /healthz and GET /v1/config
- **Then:** the server starts and keeps serving with the endpoint down; while it is down or answering with the untrusted certificate the JWT gets 401 and UNAUTHENTICATED naming oidc, is never accepted from unverified keys, and changes nothing; the token and the client cert still apply the change in all three states; once the endpoint is reachable the JWT works without a restart
- **Notes:** Starts with an empty cache. How long keys stay cached, when they refresh and what expiry does are in ACC-SRV-098. oidc is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11): it is specified but not built until a Proposed ADR for the JWT and JWKS library is approved
- **Features:** `servers.publisher.auth-jwks`

### ACC-SRV-073: Publisher: region is optional, restart-only, and only labels logs and metrics

Phase 2 · level `fake` · **planned**

- **Given:** publisher serve with no region in any form, then with region r set by flag, GLEIP_* variable, --env-file and --config file in turn; config_api.auth set to token; a config set with devices in regions r and s; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** start; publish the set; read the logs, /metrics and GET /v1/config; PUT region with the bearer token
- **Then:** with no region the server starts, with no exit 3, and no log line carries a region and every gleip_* series has a region label with an empty value; with region r each form sets it, and GET /v1/config shows r, its source, and that it is not reloadable; every log line and gleip_* series carries region r; the published bundle and indexes cover regions r and s either way, because the publisher only labels; PUT region gives 409 and FAILED_PRECONDITION naming region, set or not, and the effective value does not change
- **Features:** `servers.publisher.region`

### ACC-SRV-074: Publisher: every API error follows the status table, as problem+json with a request ID

Phase 2 · level `fake` · **planned**

- **Given:** publisher serve with config_api.auth set to token; a driver that can cause each case: a body that cannot be parsed, an invalid value, an unknown key, a literal for a secret key, no credential, a restart-only key, an unknown resource, a method the path does not allow, a stale If-Match on PUT /v1/config, a missing If-Match, a stale expected hash on the gRPC update, a body over the size limit, a wrong content type, calls over a rate limit set low, an injected internal fault, a server that is not ready or shutting down, an unreachable storage backend, a storage call that times out and a push sink call that times out
- **When:** make each call over HTTP and the matching call over gRPC; start with a missing required key, a bad env file, an unknown GLEIP_ key, a backend without conditional writes, and an unreachable storage backend
- **Then:** each case answers its row of the status table: 400 and INVALID_ARGUMENT for a body that cannot be parsed; 422 and INVALID_ARGUMENT for an invalid value, an unknown key and a literal for a secret key that is not restart-only; 401 with WWW-Authenticate and UNAUTHENTICATED for no or a failed credential; 403 and PERMISSION_DENIED with the update call disabled; 404 and NOT_FOUND for an unknown resource; 405 with Allow, listing the methods the path does take, for a method the path does not allow (gRPC: UNIMPLEMENTED for a call the service lacks); 409 and FAILED_PRECONDITION for a restart-only key; 412 and ABORTED for a stale If-Match or expected hash, on PUT /v1/config; 428 and FAILED_PRECONDITION for a missing If-Match, on PUT /v1/config; 413 and RESOURCE_EXHAUSTED for a body over the limit; 415 and INVALID_ARGUMENT for a wrong content type; 429 with Retry-After and RESOURCE_EXHAUSTED over the rate limit; 500 and INTERNAL for the fault; 503 with Retry-After and UNAVAILABLE when not ready (/readyz included), shutting down or storage is unreachable; 504 and DEADLINE_EXCEEDED for a storage or push sink timeout; each case has one HTTP status and one gRPC code; every HTTP error body is application/problem+json with type, title, status, detail and the request ID, status equals the HTTP code, and detail holds no secret, token or rejected literal; every HTTP status seen is a standard RFC 9110 code; success is 200 or 204 with gRPC OK; a publish job accepted gives 202 and gRPC OK with a job ID; the order of the checks is ACC-SRV-102; start-up with a missing required key, a bad env file, an unknown GLEIP_ key or a backend without conditional writes exits 3, start-up with storage unreachable exits 4, and neither serves
- **Notes:** The table is not one to one: 400, 415 and 422 all map to INVALID_ARGUMENT, 409 for a restart-only key and 428 to FAILED_PRECONDITION, 409 for a lock and 412 to ABORTED, and 413 and 429 to RESOURCE_EXHAUSTED. This case checks HTTP to gRPC per row, not the reverse
- **Features:** `servers.publisher.status-codes`

### ACC-SRV-075: Executor: config API auth mtls passes with a client cert from client_ca, a client with no cert gets 403, and an untrusted cert fails the handshake

Phase 3 · level `fake` · **planned**

- **Given:** executor serve --region r over TLS with config_api.auth set to mtls, client_ca set and tls.client_auth set to optional (mtls needs client_ca and optional or require); a client cert signed by that CA, a client cert signed by another CA, and a bearer token that would pass if the token method were enabled; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** PUT a reloadable change over HTTP and over the gRPC update call, with each client cert and with none; GET /v1/config with no client cert and with the other CA's cert
- **Then:** the CA-signed cert applies the change and gRPC answers OK; no client cert gets 403 and PERMISSION_DENIED, not 401, because mtls is the only method and no HTTP challenge exists for a client certificate; the log names mtls and the reason missing, and nothing changes; a cert the CA does not sign fails the TLS handshake, so no request is processed and no 401 or 403 is sent, on GET /v1/config too, and nothing changes; the bearer token alone, with no client cert, gets the same 403, with the log naming mtls and missing, because a method that is not enabled never authenticates; GET /v1/config with no client cert works, because config_api.auth does not gate it
- **Notes:** The ADR gives 403 for HTTP; PERMISSION_DENIED over gRPC is taken from the table's 403 row
- **Features:** `servers.executor.auth-mtls`

### ACC-SRV-076: Executor: config API auth oidc passes with a valid JWT and fails on every defect

Phase 3 · level `fake` · **planned**

- **Given:** executor serve --region r over TLS with config_api.auth set to oidc and oidc_issuer and oidc_audience set; a fake issuer serving a JWKS over TLS that the server trusts; JWTs signed by a key in the JWKS with the right iss and aud and an exp an hour ahead, and others with a wrong iss, a wrong aud, an exp an hour past, a signature by a key not in the JWKS, alg none, and a malformed token; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** PUT a reloadable change over HTTP (Authorization: Bearer) and over gRPC (authorization: Bearer metadata) with each JWT as the bearer credential, then with no credential and with an empty bearer; count the JWKS fetches
- **Then:** the valid JWT applies the change over HTTP and gRPC; every other JWT, and no credential, gets 401 and UNAUTHENTICATED with a body that only says authentication failed and a WWW-Authenticate challenge, and nothing changes; the log names oidc and one reason from the fixed list: missing with no credential, expired for the past exp, wrong_audience for the wrong aud, wrong_issuer for the wrong iss, bad_signature for the key not in the JWKS (an unknown kid) and for alg none (an alg not allow-listed), and malformed for the malformed token; an empty bearer is never accepted and is logged as missing; the JWKS is fetched over verified TLS and cached, so two valid calls cause one fetch
- **Notes:** oidc is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11): it is specified but not built until a Proposed ADR for the JWT and JWKS library is approved
- **Features:** `servers.executor.auth-oidc`

### ACC-SRV-077: Executor: config API auth token passes with the referenced secret and fails otherwise

Phase 3 · level `fake` · **planned**

- **Given:** executor serve --region r over TLS with config_api.auth set to token and config_api_token set to an env:// reference holding a registered secret of 32 bytes or more; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** PUT a reloadable change over HTTP (Authorization: Bearer) and over gRPC (authorization: Bearer metadata) with the right bearer token, with a wrong token of the same length, with a prefix of the right token, with the right token plus one more character, with an empty bearer, and with no credential; then start with config_api_token set to a literal
- **Then:** only the right token applies the change; every other call gets 401 and UNAUTHENTICATED with a body that only says authentication failed and a WWW-Authenticate challenge, the log names token and one reason from the fixed list (wrong_token for the wrong token, the prefix and the extra character; missing with no credential; an empty bearer never matches and is logged as missing), and nothing changes; the literal is refused at start-up with exit 3, and neither the error nor the log repeats it; GET /v1/config shows config_api_token as its reference
- **Notes:** Constant-time comparison cannot be observed in a black-box case. It needs a unit test on the compare function or a review. This case checks equality semantics only
- **Features:** `servers.executor.auth-token`

### ACC-SRV-078: Executor: config API auth with several methods enabled accepts any one that passes

Phase 3 · level `fake` · **planned**

- **Given:** executor serve --region r over TLS with config_api.auth set to mtls, oidc and token, each fully configured (client_ca set, tls.client_auth optional), with a valid and an invalid credential of each kind; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** PUT a reloadable change over HTTP and over gRPC with only a valid client cert, with only a valid JWT, and with only the valid token; then with a valid client cert and an invalid bearer, with the valid token and no client cert, with no valid credential, and with the valid token and a cert from another CA
- **Then:** each valid credential alone applies the change; a request that passes any one method is authenticated even when its bearer is invalid; a bearer value is accepted if it passes oidc or token; with the valid token and a cert from another CA the handshake fails and nothing changes, because an untrusted cert is never ignored; with no valid credential the answer is 401 and UNAUTHENTICATED with a body that only says authentication failed and one WWW-Authenticate challenge per enabled bearer method (two here, oidc and token), nothing changes, and the log has one entry per enabled method with its reason from the fixed list (missing for the method with nothing to check) and no credential
- **Notes:** oidc is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11): it is specified but not built until a Proposed ADR for the JWT and JWKS library is approved
- **Features:** `servers.executor.auth-multiple`

### ACC-SRV-079: Executor: the config update call is 403 with no auth method, and always under insecure_http

Phase 3 · level `fake` · **planned**

- **Given:** executor serve --region r (a) with TLS and no config_api.auth method, (b) with insecure_http and config_api.auth set to token and oidc, with the valid token and a valid JWT ready, (c) with TLS and config_api.auth set to token; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** PUT a reloadable change over HTTP and over gRPC with no credential, with a wrong token, and with the valid token (and in (b) the valid JWT); GET /v1/config in each setup
- **Then:** in (a) and (b) every PUT gets 403 and PERMISSION_DENIED, never 401, and changes nothing, so the answer does not reveal whether a credential is right; in (b) the valid token and the valid JWT are refused too; no credential appears in a response or a log; GET /v1/config works in every setup; in (c) the same valid token applies the change, so only the setup made it 403
- **Features:** `servers.executor.auth-disabled`

### ACC-SRV-080: Executor: a failed config API check returns 401 and never leaks the token or JWT

Phase 3 · level `fake` · **planned**

- **Given:** executor serve --region r over TLS with config_api.auth set to mtls, oidc and token, client_ca set and tls.client_auth optional, at log level trace; the real config_api_token, a wrong token and a JWT with a wrong aud registered as secrets for the output scan
- **When:** PUT with the wrong token, with the wrong-aud JWT and with no credential, over HTTP and over gRPC; connect with a client cert from another CA; scan every response body and header, every log line, GET /v1/config and /metrics
- **Then:** each PUT answers 401 and UNAUTHENTICATED; the HTTP body is application/problem+json with type, title, status, detail and the request ID, and its detail only says authentication failed, naming no method and no reason; the log lines carry the request ID, one entry per method tried and its reason from the fixed list (oidc is wrong_audience for the wrong-aud JWT, missing with no credential; token is wrong_token for the wrong token); the cert from another CA fails the handshake and nothing is processed; none of the registered values, and no part of an Authorization header, appears anywhere that was scanned
- **Notes:** oidc is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11): it is specified but not built until a Proposed ADR for the JWT and JWKS library is approved
- **Features:** `servers.executor.auth-no-leak`

### ACC-SRV-081: Executor: with the OIDC JWKS unreachable, oidc fails closed and the other methods keep working

Phase 3 · level `fake` · **planned**

- **Given:** executor serve --region r over TLS with config_api.auth set to oidc, token and mtls; the issuer's JWKS endpoint refusing connections, then answering with a certificate no trusted CA signed, then reachable; a valid JWT, the valid token and a valid client cert; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** start the server with the endpoint refusing connections; PUT a reloadable change with each credential in each of the three states; read /healthz and GET /v1/config
- **Then:** the server starts and keeps serving with the endpoint down; while it is down or answering with the untrusted certificate the JWT gets 401 and UNAUTHENTICATED naming oidc, is never accepted from unverified keys, and changes nothing; the token and the client cert still apply the change in all three states; once the endpoint is reachable the JWT works without a restart
- **Notes:** Starts with an empty cache. How long keys stay cached, when they refresh and what expiry does are in ACC-SRV-099. oidc is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11): it is specified but not built until a Proposed ADR for the JWT and JWKS library is approved
- **Features:** `servers.executor.auth-jwks`

### ACC-SRV-082: Executor: region is required, restart-only, and labels every log line and series

Phase 3 · level `fake` · **planned**

- **Given:** executor serve with region unset in every form, then with region r set by flag, GLEIP_* variable, --env-file and --config file in turn; config_api.auth set to token; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** start; read the logs, /metrics and GET /v1/config; PUT region with the bearer token, with the same value and with another
- **Then:** with no region the server exits 3 naming region, before any storage or device contact; with each form it starts in region r, and GET /v1/config shows r, its source, and that it is not reloadable; every log line and gleip_* series carries region r; each PUT region gives 409 and FAILED_PRECONDITION naming region, and r stays in force
- **Features:** `servers.executor.region`

### ACC-SRV-083: Executor: every API error follows the status table, as problem+json with a request ID

Phase 3 · level `fake` · **planned**

- **Given:** executor serve --region r with config_api.auth set to token; a driver that can cause each case: a body that cannot be parsed, an invalid value, an unknown key, a literal for a secret key, no credential, a restart-only key, an unknown resource, a method the path does not allow, a device that is not in the region, a device lock held by another job or executor, a stale If-Match on PUT /v1/config and on POST /v1/devices/{name}/baseline/accept, a missing If-Match, a stale expected hash on the gRPC update, a body over the size limit, a wrong content type, calls over a rate limit set low, an injected internal fault, a server that is not ready or shutting down, an unreachable storage backend, a storage call that times out and a device call that times out
- **When:** make each call over HTTP and the matching call over gRPC; start with a missing required key, a bad env file, an unknown GLEIP_ key, a backend without conditional writes, and an unreachable storage backend
- **Then:** each case answers its row of the status table: 400 and INVALID_ARGUMENT for a body that cannot be parsed; 422 and INVALID_ARGUMENT for an invalid value, an unknown key and a literal for a secret key that is not restart-only; 401 with WWW-Authenticate and UNAUTHENTICATED for no or a failed credential; 403 and PERMISSION_DENIED with the update call disabled; 404 and NOT_FOUND for an unknown resource; 404 and NOT_FOUND for a device not in the region, never a contact with the device; 405 with Allow, listing the methods the path does take, for a method the path does not allow (gRPC: UNIMPLEMENTED for a call the service lacks); 409 and FAILED_PRECONDITION for a restart-only key; 409 and ABORTED for a device lock held by another job or executor; 412 and ABORTED for a stale If-Match or expected hash, on PUT /v1/config and on baseline accept; 428 and FAILED_PRECONDITION for a missing If-Match, on PUT /v1/config and on baseline accept; 413 and RESOURCE_EXHAUSTED for a body over the limit; 415 and INVALID_ARGUMENT for a wrong content type; 429 with Retry-After and RESOURCE_EXHAUSTED over the rate limit; 500 and INTERNAL for the fault; 503 with Retry-After and UNAVAILABLE when not ready (/readyz included), shutting down or storage is unreachable; 504 and DEADLINE_EXCEEDED for a storage or device timeout; each case has one HTTP status and one gRPC code; every HTTP error body is application/problem+json with type, title, status, detail and the request ID, status equals the HTTP code, and detail holds no secret, token or rejected literal; every HTTP status seen is a standard RFC 9110 code; success is 200 or 204 with gRPC OK; an apply job accepted gives 202 and gRPC OK with a job ID; the order of the checks is ACC-SRV-103; start-up with a missing required key, a bad env file, an unknown GLEIP_ key or a backend without conditional writes exits 3, start-up with storage unreachable exits 4, and neither serves
- **Notes:** The table is not one to one: 400, 415 and 422 all map to INVALID_ARGUMENT, 409 for a restart-only key and 428 to FAILED_PRECONDITION, 409 for a lock and 412 to ABORTED, and 413 and 429 to RESOURCE_EXHAUSTED. This case checks HTTP to gRPC per row, not the reverse
- **Features:** `servers.executor.status-codes`

### ACC-SRV-084: Poller: config API auth mtls passes with a client cert from client_ca, a client with no cert gets 403, and an untrusted cert fails the handshake

Phase 3 · level `fake` · **planned**

- **Given:** poller serve --region r over TLS with config_api.auth set to mtls, client_ca set and tls.client_auth set to optional (mtls needs client_ca and optional or require); a client cert signed by that CA, a client cert signed by another CA, and a bearer token that would pass if the token method were enabled; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** PUT a reloadable change over HTTP and over the gRPC update call, with each client cert and with none; GET /v1/config with no client cert and with the other CA's cert
- **Then:** the CA-signed cert applies the change and gRPC answers OK; no client cert gets 403 and PERMISSION_DENIED, not 401, because mtls is the only method and no HTTP challenge exists for a client certificate; the log names mtls and the reason missing, and nothing changes; a cert the CA does not sign fails the TLS handshake, so no request is processed and no 401 or 403 is sent, on GET /v1/config too, and nothing changes; the bearer token alone, with no client cert, gets the same 403, with the log naming mtls and missing, because a method that is not enabled never authenticates; GET /v1/config with no client cert works, because config_api.auth does not gate it
- **Notes:** The ADR gives 403 for HTTP; PERMISSION_DENIED over gRPC is taken from the table's 403 row
- **Features:** `servers.poller.auth-mtls`

### ACC-SRV-085: Poller: config API auth oidc passes with a valid JWT and fails on every defect

Phase 3 · level `fake` · **planned**

- **Given:** poller serve --region r over TLS with config_api.auth set to oidc and oidc_issuer and oidc_audience set; a fake issuer serving a JWKS over TLS that the server trusts; JWTs signed by a key in the JWKS with the right iss and aud and an exp an hour ahead, and others with a wrong iss, a wrong aud, an exp an hour past, a signature by a key not in the JWKS, alg none, and a malformed token; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** PUT a reloadable change over HTTP (Authorization: Bearer) and over gRPC (authorization: Bearer metadata) with each JWT as the bearer credential, then with no credential and with an empty bearer; count the JWKS fetches
- **Then:** the valid JWT applies the change over HTTP and gRPC; every other JWT, and no credential, gets 401 and UNAUTHENTICATED with a body that only says authentication failed and a WWW-Authenticate challenge, and nothing changes; the log names oidc and one reason from the fixed list: missing with no credential, expired for the past exp, wrong_audience for the wrong aud, wrong_issuer for the wrong iss, bad_signature for the key not in the JWKS (an unknown kid) and for alg none (an alg not allow-listed), and malformed for the malformed token; an empty bearer is never accepted and is logged as missing; the JWKS is fetched over verified TLS and cached, so two valid calls cause one fetch
- **Notes:** oidc is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11): it is specified but not built until a Proposed ADR for the JWT and JWKS library is approved
- **Features:** `servers.poller.auth-oidc`

### ACC-SRV-086: Poller: config API auth token passes with the referenced secret and fails otherwise

Phase 3 · level `fake` · **planned**

- **Given:** poller serve --region r over TLS with config_api.auth set to token and config_api_token set to an env:// reference holding a registered secret of 32 bytes or more; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** PUT a reloadable change over HTTP (Authorization: Bearer) and over gRPC (authorization: Bearer metadata) with the right bearer token, with a wrong token of the same length, with a prefix of the right token, with the right token plus one more character, with an empty bearer, and with no credential; then start with config_api_token set to a literal
- **Then:** only the right token applies the change; every other call gets 401 and UNAUTHENTICATED with a body that only says authentication failed and a WWW-Authenticate challenge, the log names token and one reason from the fixed list (wrong_token for the wrong token, the prefix and the extra character; missing with no credential; an empty bearer never matches and is logged as missing), and nothing changes; the literal is refused at start-up with exit 3, and neither the error nor the log repeats it; GET /v1/config shows config_api_token as its reference
- **Notes:** Constant-time comparison cannot be observed in a black-box case. It needs a unit test on the compare function or a review. This case checks equality semantics only
- **Features:** `servers.poller.auth-token`

### ACC-SRV-087: Poller: config API auth with several methods enabled accepts any one that passes

Phase 3 · level `fake` · **planned**

- **Given:** poller serve --region r over TLS with config_api.auth set to mtls, oidc and token, each fully configured (client_ca set, tls.client_auth optional), with a valid and an invalid credential of each kind; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** PUT a reloadable change over HTTP and over gRPC with only a valid client cert, with only a valid JWT, and with only the valid token; then with a valid client cert and an invalid bearer, with the valid token and no client cert, with no valid credential, and with the valid token and a cert from another CA
- **Then:** each valid credential alone applies the change; a request that passes any one method is authenticated even when its bearer is invalid; a bearer value is accepted if it passes oidc or token; with the valid token and a cert from another CA the handshake fails and nothing changes, because an untrusted cert is never ignored; with no valid credential the answer is 401 and UNAUTHENTICATED with a body that only says authentication failed and one WWW-Authenticate challenge per enabled bearer method (two here, oidc and token), nothing changes, and the log has one entry per enabled method with its reason from the fixed list (missing for the method with nothing to check) and no credential
- **Notes:** oidc is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11): it is specified but not built until a Proposed ADR for the JWT and JWKS library is approved
- **Features:** `servers.poller.auth-multiple`

### ACC-SRV-088: Poller: the config update call is 403 with no auth method, and always under insecure_http

Phase 3 · level `fake` · **planned**

- **Given:** poller serve --region r (a) with TLS and no config_api.auth method, (b) with insecure_http and config_api.auth set to token and oidc, with the valid token and a valid JWT ready, (c) with TLS and config_api.auth set to token; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** PUT a reloadable change over HTTP and over gRPC with no credential, with a wrong token, and with the valid token (and in (b) the valid JWT); GET /v1/config in each setup
- **Then:** in (a) and (b) every PUT gets 403 and PERMISSION_DENIED, never 401, and changes nothing, so the answer does not reveal whether a credential is right; in (b) the valid token and the valid JWT are refused too; no credential appears in a response or a log; GET /v1/config works in every setup; in (c) the same valid token applies the change, so only the setup made it 403
- **Features:** `servers.poller.auth-disabled`

### ACC-SRV-089: Poller: a failed config API check returns 401 and never leaks the token or JWT

Phase 3 · level `fake` · **planned**

- **Given:** poller serve --region r over TLS with config_api.auth set to mtls, oidc and token, client_ca set and tls.client_auth optional, at log level trace; the real config_api_token, a wrong token and a JWT with a wrong aud registered as secrets for the output scan
- **When:** PUT with the wrong token, with the wrong-aud JWT and with no credential, over HTTP and over gRPC; connect with a client cert from another CA; scan every response body and header, every log line, GET /v1/config and /metrics
- **Then:** each PUT answers 401 and UNAUTHENTICATED; the HTTP body is application/problem+json with type, title, status, detail and the request ID, and its detail only says authentication failed, naming no method and no reason; the log lines carry the request ID, one entry per method tried and its reason from the fixed list (oidc is wrong_audience for the wrong-aud JWT, missing with no credential; token is wrong_token for the wrong token); the cert from another CA fails the handshake and nothing is processed; none of the registered values, and no part of an Authorization header, appears anywhere that was scanned
- **Notes:** oidc is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11): it is specified but not built until a Proposed ADR for the JWT and JWKS library is approved
- **Features:** `servers.poller.auth-no-leak`

### ACC-SRV-090: Poller: with the OIDC JWKS unreachable, oidc fails closed and the other methods keep working

Phase 3 · level `fake` · **planned**

- **Given:** poller serve --region r over TLS with config_api.auth set to oidc, token and mtls; the issuer's JWKS endpoint refusing connections, then answering with a certificate no trusted CA signed, then reachable; a valid JWT, the valid token and a valid client cert; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** start the server with the endpoint refusing connections; PUT a reloadable change with each credential in each of the three states; read /healthz and GET /v1/config
- **Then:** the server starts and keeps serving with the endpoint down; while it is down or answering with the untrusted certificate the JWT gets 401 and UNAUTHENTICATED naming oidc, is never accepted from unverified keys, and changes nothing; the token and the client cert still apply the change in all three states; once the endpoint is reachable the JWT works without a restart
- **Notes:** Starts with an empty cache. How long keys stay cached, when they refresh and what expiry does are in ACC-SRV-100. oidc is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11): it is specified but not built until a Proposed ADR for the JWT and JWKS library is approved
- **Features:** `servers.poller.auth-jwks`

### ACC-SRV-091: Poller: region is required, restart-only, and labels every log line and series

Phase 3 · level `fake` · **planned**

- **Given:** poller serve with region unset in every form, then with region r set by flag, GLEIP_* variable, --env-file and --config file in turn; config_api.auth set to token; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** start; read the logs, /metrics and GET /v1/config; PUT region with the bearer token, with the same value and with another
- **Then:** with no region the server exits 3 naming region, before any storage or device contact; with each form it starts in region r, and GET /v1/config shows r, its source, and that it is not reloadable; every log line and gleip_* series carries region r; each PUT region gives 409 and FAILED_PRECONDITION naming region, and r stays in force
- **Features:** `servers.poller.region`

### ACC-SRV-092: Poller: every API error follows the status table, as problem+json with a request ID

Phase 3 · level `fake` · **planned**

- **Given:** poller serve --region r with config_api.auth set to token; a driver that can cause each case: a body that cannot be parsed, an invalid value, an unknown key, a literal for a secret key, no credential, a restart-only key, an unknown resource, a method the path does not allow, a device that is not in the region, a device lock held by another job or executor, a stale If-Match on PUT /v1/config, a missing If-Match, a stale expected hash on the gRPC update, a body over the size limit, a wrong content type, calls over a rate limit set low, an injected internal fault, a server that is not ready or shutting down, an unreachable storage backend, a storage call that times out and a device call that times out
- **When:** make each call over HTTP and the matching call over gRPC; start with a missing required key, a bad env file, an unknown GLEIP_ key, a backend without conditional writes, and an unreachable storage backend
- **Then:** each case answers its row of the status table: 400 and INVALID_ARGUMENT for a body that cannot be parsed; 422 and INVALID_ARGUMENT for an invalid value, an unknown key and a literal for a secret key that is not restart-only; 401 with WWW-Authenticate and UNAUTHENTICATED for no or a failed credential; 403 and PERMISSION_DENIED with the update call disabled; 404 and NOT_FOUND for an unknown resource; 404 and NOT_FOUND for a device not in the region, never a contact with the device; 405 with Allow, listing the methods the path does take, for a method the path does not allow (gRPC: UNIMPLEMENTED for a call the service lacks); 409 and FAILED_PRECONDITION for a restart-only key; 409 and ABORTED for a device lock held by another job or executor; 412 and ABORTED for a stale If-Match or expected hash, on PUT /v1/config; 428 and FAILED_PRECONDITION for a missing If-Match, on PUT /v1/config; 413 and RESOURCE_EXHAUSTED for a body over the limit; 415 and INVALID_ARGUMENT for a wrong content type; 429 with Retry-After and RESOURCE_EXHAUSTED over the rate limit; 500 and INTERNAL for the fault; 503 with Retry-After and UNAVAILABLE when not ready (/readyz included), shutting down or storage is unreachable; 504 and DEADLINE_EXCEEDED for a storage or device timeout; each case has one HTTP status and one gRPC code; every HTTP error body is application/problem+json with type, title, status, detail and the request ID, status equals the HTTP code, and detail holds no secret, token or rejected literal; every HTTP status seen is a standard RFC 9110 code; success is 200 or 204 with gRPC OK; a capture job accepted gives 202 and gRPC OK with a job ID; the order of the checks is ACC-SRV-104; start-up with a missing required key, a bad env file, an unknown GLEIP_ key or a backend without conditional writes exits 3, start-up with storage unreachable exits 4, and neither serves
- **Notes:** The table is not one to one: 400, 415 and 422 all map to INVALID_ARGUMENT, 409 for a restart-only key and 428 to FAILED_PRECONDITION, 409 for a lock and 412 to ABORTED, and 413 and 429 to RESOURCE_EXHAUSTED. This case checks HTTP to gRPC per row, not the reverse
- **Features:** `servers.poller.status-codes`

### ACC-SRV-093: Validator: tls.client_auth sets whether a client cert is asked for, and mtls auth needs client_ca and optional or require

Phase 2 · level `fake` · **planned**

- **Given:** validator serve over TLS with config_api.auth set to token for the PUT; a cert signed by client_ca and a cert signed by another CA; tls.client_auth set to none, optional, require and left unset, each with client_ca set and not set; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** start the server in each combination; GET /v1/config and PUT /v1/config over HTTP and the get and update calls over gRPC, with the CA's cert, with the other CA's cert and with no cert, PUT also with the bearer token; start with config_api.auth set to mtls under each tls.client_auth value, with and without client_ca; start with tls.client_auth set to a value that is not none, optional or require
- **Then:** with client_ca set and tls.client_auth unset the server behaves as require: a client with no cert, or with the other CA's cert, fails the TLS handshake, GET /v1/config included, and the CA's cert works, so today's server-wide mutual TLS is unchanged; with client_ca not set and tls.client_auth unset it is none; with none no cert is asked for and every client reaches GET; with optional a client with no cert reaches GET and PUT goes on to the other methods (the token applies the change, no credential gets 401), and a client with the other CA's cert fails the handshake, even with a valid token; tls.client_auth optional or require with no client_ca exits 3 naming tls.client_auth and client_ca; config_api.auth mtls with no client_ca, or with tls.client_auth none, is refused at start-up with exit 3 naming the setting, and is accepted with optional or require; a tls.client_auth value outside none, optional and require exits 3; the same results hold over gRPC, where a failed handshake fails the channel before any call
- **Notes:** validator part is phase 1, but its ADR-0054 settings, storage and metrics work lands after; planned at phase 2 until built. Exit 3 for the invalid combinations follows from start-up settings errors exiting 3
- **Features:** `servers.validator.client-auth`

### ACC-SRV-094: Publisher: tls.client_auth sets whether a client cert is asked for, and mtls auth needs client_ca and optional or require

Phase 2 · level `fake` · **planned**

- **Given:** publisher serve over TLS with config_api.auth set to token for the PUT; a cert signed by client_ca and a cert signed by another CA; tls.client_auth set to none, optional, require and left unset, each with client_ca set and not set; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** start the server in each combination; GET /v1/config and PUT /v1/config over HTTP and the get and update calls over gRPC, with the CA's cert, with the other CA's cert and with no cert, PUT also with the bearer token; start with config_api.auth set to mtls under each tls.client_auth value, with and without client_ca; start with tls.client_auth set to a value that is not none, optional or require
- **Then:** with client_ca set and tls.client_auth unset the server behaves as require: a client with no cert, or with the other CA's cert, fails the TLS handshake, GET /v1/config included, and the CA's cert works, so today's server-wide mutual TLS is unchanged; with client_ca not set and tls.client_auth unset it is none; with none no cert is asked for and every client reaches GET; with optional a client with no cert reaches GET and PUT goes on to the other methods (the token applies the change, no credential gets 401), and a client with the other CA's cert fails the handshake, even with a valid token; tls.client_auth optional or require with no client_ca exits 3 naming tls.client_auth and client_ca; config_api.auth mtls with no client_ca, or with tls.client_auth none, is refused at start-up with exit 3 naming the setting, and is accepted with optional or require; a tls.client_auth value outside none, optional and require exits 3; the same results hold over gRPC, where a failed handshake fails the channel before any call
- **Notes:** Exit 3 for the invalid combinations follows from start-up settings errors exiting 3
- **Features:** `servers.publisher.client-auth`

### ACC-SRV-095: Executor: tls.client_auth sets whether a client cert is asked for, and mtls auth needs client_ca and optional or require

Phase 3 · level `fake` · **planned**

- **Given:** executor serve --region r over TLS with config_api.auth set to token for the PUT; a cert signed by client_ca and a cert signed by another CA; tls.client_auth set to none, optional, require and left unset, each with client_ca set and not set; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** start the server in each combination; GET /v1/config and PUT /v1/config over HTTP and the get and update calls over gRPC, with the CA's cert, with the other CA's cert and with no cert, PUT also with the bearer token; start with config_api.auth set to mtls under each tls.client_auth value, with and without client_ca; start with tls.client_auth set to a value that is not none, optional or require
- **Then:** with client_ca set and tls.client_auth unset the server behaves as require: a client with no cert, or with the other CA's cert, fails the TLS handshake, GET /v1/config included, and the CA's cert works, so today's server-wide mutual TLS is unchanged; with client_ca not set and tls.client_auth unset it is none; with none no cert is asked for and every client reaches GET; with optional a client with no cert reaches GET and PUT goes on to the other methods (the token applies the change, no credential gets 401), and a client with the other CA's cert fails the handshake, even with a valid token; tls.client_auth optional or require with no client_ca exits 3 naming tls.client_auth and client_ca; config_api.auth mtls with no client_ca, or with tls.client_auth none, is refused at start-up with exit 3 naming the setting, and is accepted with optional or require; a tls.client_auth value outside none, optional and require exits 3; the same results hold over gRPC, where a failed handshake fails the channel before any call
- **Notes:** Exit 3 for the invalid combinations follows from start-up settings errors exiting 3
- **Features:** `servers.executor.client-auth`

### ACC-SRV-096: Poller: tls.client_auth sets whether a client cert is asked for, and mtls auth needs client_ca and optional or require

Phase 3 · level `fake` · **planned**

- **Given:** poller serve --region r over TLS with config_api.auth set to token for the PUT; a cert signed by client_ca and a cert signed by another CA; tls.client_auth set to none, optional, require and left unset, each with client_ca set and not set; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** start the server in each combination; GET /v1/config and PUT /v1/config over HTTP and the get and update calls over gRPC, with the CA's cert, with the other CA's cert and with no cert, PUT also with the bearer token; start with config_api.auth set to mtls under each tls.client_auth value, with and without client_ca; start with tls.client_auth set to a value that is not none, optional or require
- **Then:** with client_ca set and tls.client_auth unset the server behaves as require: a client with no cert, or with the other CA's cert, fails the TLS handshake, GET /v1/config included, and the CA's cert works, so today's server-wide mutual TLS is unchanged; with client_ca not set and tls.client_auth unset it is none; with none no cert is asked for and every client reaches GET; with optional a client with no cert reaches GET and PUT goes on to the other methods (the token applies the change, no credential gets 401), and a client with the other CA's cert fails the handshake, even with a valid token; tls.client_auth optional or require with no client_ca exits 3 naming tls.client_auth and client_ca; config_api.auth mtls with no client_ca, or with tls.client_auth none, is refused at start-up with exit 3 naming the setting, and is accepted with optional or require; a tls.client_auth value outside none, optional and require exits 3; the same results hold over gRPC, where a failed handshake fails the channel before any call
- **Notes:** Exit 3 for the invalid combinations follows from start-up settings errors exiting 3
- **Features:** `servers.poller.client-auth`

### ACC-SRV-097: Validator: the OIDC JWKS is cached for its max-age held between 5 minutes and 24 hours, an unknown kid refreshes at most once a minute, and expired keys are never used

Phase 2 · level `fake` · **planned**

- **Given:** validator serve over TLS with config_api.auth set to oidc and token; a fake issuer serving a JWKS over TLS that the server trusts, with a Cache-Control max-age the case sets and a fetch counter; a test clock the server reads; a valid JWT for each key; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** serve the JWKS with max-age 3600, with max-age 60, with max-age 0, with max-age 172800, with no-store, with no-cache and with no Cache-Control, one run each, and PUT a reloadable change with a valid JWT over HTTP and over gRPC (authorization: Bearer metadata) one second before and one second after the expected expiry; with a JWT whose kid is not in the cache, sent twice within a minute and again more than a minute after the last fetch, the key published in the JWKS first; then let the cache expire with the endpoint down
- **Then:** max-age 3600 and no Cache-Control both keep the keys for one hour: one fetch before the second, a second fetch after; max-age 60, max-age 0, no-store and no-cache are each held to 5 minutes, and max-age 172800 to 24 hours; an unknown kid triggers one refresh, a second unknown kid within a minute triggers none and gets 401 with the log reason bad_signature, and one after a minute refreshes again; a JWT signed by a key that the refresh published is accepted; once the cache has expired and the refresh fails, a JWT signed by a key from the expired set gets 401 and UNAUTHENTICATED, because expired keys are never used, while the token still applies the change; when the endpoint is reachable again the JWT works without a restart
- **Notes:** validator part is phase 1, but its ADR-0054 settings, storage and metrics work lands after; planned at phase 2 until built. oidc is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11): it is specified but not built until a Proposed ADR for the JWT and JWKS library is approved
- **Features:** `servers.validator.auth-jwks-cache`

### ACC-SRV-098: Publisher: the OIDC JWKS is cached for its max-age held between 5 minutes and 24 hours, an unknown kid refreshes at most once a minute, and expired keys are never used

Phase 2 · level `fake` · **planned**

- **Given:** publisher serve over TLS with config_api.auth set to oidc and token; a fake issuer serving a JWKS over TLS that the server trusts, with a Cache-Control max-age the case sets and a fetch counter; a test clock the server reads; a valid JWT for each key; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** serve the JWKS with max-age 3600, with max-age 60, with max-age 0, with max-age 172800, with no-store, with no-cache and with no Cache-Control, one run each, and PUT a reloadable change with a valid JWT over HTTP and over gRPC (authorization: Bearer metadata) one second before and one second after the expected expiry; with a JWT whose kid is not in the cache, sent twice within a minute and again more than a minute after the last fetch, the key published in the JWKS first; then let the cache expire with the endpoint down
- **Then:** max-age 3600 and no Cache-Control both keep the keys for one hour: one fetch before the second, a second fetch after; max-age 60, max-age 0, no-store and no-cache are each held to 5 minutes, and max-age 172800 to 24 hours; an unknown kid triggers one refresh, a second unknown kid within a minute triggers none and gets 401 with the log reason bad_signature, and one after a minute refreshes again; a JWT signed by a key that the refresh published is accepted; once the cache has expired and the refresh fails, a JWT signed by a key from the expired set gets 401 and UNAUTHENTICATED, because expired keys are never used, while the token still applies the change; when the endpoint is reachable again the JWT works without a restart
- **Notes:** oidc is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11): it is specified but not built until a Proposed ADR for the JWT and JWKS library is approved
- **Features:** `servers.publisher.auth-jwks-cache`

### ACC-SRV-099: Executor: the OIDC JWKS is cached for its max-age held between 5 minutes and 24 hours, an unknown kid refreshes at most once a minute, and expired keys are never used

Phase 3 · level `fake` · **planned**

- **Given:** executor serve --region r over TLS with config_api.auth set to oidc and token; a fake issuer serving a JWKS over TLS that the server trusts, with a Cache-Control max-age the case sets and a fetch counter; a test clock the server reads; a valid JWT for each key; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** serve the JWKS with max-age 3600, with max-age 60, with max-age 0, with max-age 172800, with no-store, with no-cache and with no Cache-Control, one run each, and PUT a reloadable change with a valid JWT over HTTP and over gRPC (authorization: Bearer metadata) one second before and one second after the expected expiry; with a JWT whose kid is not in the cache, sent twice within a minute and again more than a minute after the last fetch, the key published in the JWKS first; then let the cache expire with the endpoint down
- **Then:** max-age 3600 and no Cache-Control both keep the keys for one hour: one fetch before the second, a second fetch after; max-age 60, max-age 0, no-store and no-cache are each held to 5 minutes, and max-age 172800 to 24 hours; an unknown kid triggers one refresh, a second unknown kid within a minute triggers none and gets 401 with the log reason bad_signature, and one after a minute refreshes again; a JWT signed by a key that the refresh published is accepted; once the cache has expired and the refresh fails, a JWT signed by a key from the expired set gets 401 and UNAUTHENTICATED, because expired keys are never used, while the token still applies the change; when the endpoint is reachable again the JWT works without a restart
- **Notes:** oidc is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11): it is specified but not built until a Proposed ADR for the JWT and JWKS library is approved
- **Features:** `servers.executor.auth-jwks-cache`

### ACC-SRV-100: Poller: the OIDC JWKS is cached for its max-age held between 5 minutes and 24 hours, an unknown kid refreshes at most once a minute, and expired keys are never used

Phase 3 · level `fake` · **planned**

- **Given:** poller serve --region r over TLS with config_api.auth set to oidc and token; a fake issuer serving a JWKS over TLS that the server trusts, with a Cache-Control max-age the case sets and a fetch counter; a test clock the server reads; a valid JWT for each key; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** serve the JWKS with max-age 3600, with max-age 60, with max-age 0, with max-age 172800, with no-store, with no-cache and with no Cache-Control, one run each, and PUT a reloadable change with a valid JWT over HTTP and over gRPC (authorization: Bearer metadata) one second before and one second after the expected expiry; with a JWT whose kid is not in the cache, sent twice within a minute and again more than a minute after the last fetch, the key published in the JWKS first; then let the cache expire with the endpoint down
- **Then:** max-age 3600 and no Cache-Control both keep the keys for one hour: one fetch before the second, a second fetch after; max-age 60, max-age 0, no-store and no-cache are each held to 5 minutes, and max-age 172800 to 24 hours; an unknown kid triggers one refresh, a second unknown kid within a minute triggers none and gets 401 with the log reason bad_signature, and one after a minute refreshes again; a JWT signed by a key that the refresh published is accepted; once the cache has expired and the refresh fails, a JWT signed by a key from the expired set gets 401 and UNAUTHENTICATED, because expired keys are never used, while the token still applies the change; when the endpoint is reachable again the JWT works without a restart
- **Notes:** oidc is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11): it is specified but not built until a Proposed ADR for the JWT and JWKS library is approved
- **Features:** `servers.poller.auth-jwks-cache`

### ACC-SRV-101: Validator: an update is checked in the order transport, authentication, parsing, restart-only keys, values

Phase 2 · level `fake` · **planned**

- **Given:** validator serve over TLS with config_api.auth set to token, and a second server with no method enabled; the valid token; the current ETag from GET /v1/config and a stale one; bodies that fail at one stage or at several
- **When:** PUT /v1/config over HTTP and send the gRPC update call with: a body that cannot be parsed; a body over the size limit; a wrong content type; a parseable body with a restart-only key and an invalid value; with a restart-only key and an unknown key; with only an invalid value; and a literal for config_api_token; each with the valid token, with a wrong token and, on the second server, with no credential, and each with the current If-Match, a stale one and none; and once over plain HTTP
- **Then:** plain HTTP is refused before anything else; on the server with no method enabled every body gets 403 and PERMISSION_DENIED, before any credential is read, whatever the credential and If-Match; with a wrong token every body gets 401 and UNAUTHENTICATED, whatever the body and If-Match; with the valid token an oversized body gets 413 and RESOURCE_EXHAUSTED even if its type is wrong and it cannot be parsed, a wrong content type gets 415 even if it cannot be parsed (HTTP only), and a body that cannot be parsed gets 400 and INVALID_ARGUMENT, each whatever the If-Match; a parseable body with no If-Match gets 428 and FAILED_PRECONDITION, and with a stale one 412 and ABORTED, even when it holds a restart-only key or an invalid value; with the current If-Match a restart-only key and an invalid value gets 409 and FAILED_PRECONDITION naming the key, not 422, and so does a restart-only key with an unknown key; a literal for config_api_token gets 409 naming the key, and the literal appears in no response, log, GET /v1/config or metric; a body with only an invalid value gets 422 and INVALID_ARGUMENT; nothing changes in any case
- **Notes:** validator part is phase 1, but its ADR-0054 settings, storage and metrics work lands after; planned at phase 2 until built
- **Features:** `servers.validator.check-order`

### ACC-SRV-102: Publisher: an update is checked in the order transport, authentication, parsing, restart-only keys, values

Phase 2 · level `fake` · **planned**

- **Given:** publisher serve over TLS with config_api.auth set to token, and a second server with no method enabled; the valid token; the current ETag from GET /v1/config and a stale one; bodies that fail at one stage or at several
- **When:** PUT /v1/config over HTTP and send the gRPC update call with: a body that cannot be parsed; a body over the size limit; a wrong content type; a parseable body with a restart-only key and an invalid value; with a restart-only key and an unknown key; with only an invalid value; and a literal for config_api_token; each with the valid token, with a wrong token and, on the second server, with no credential, and each with the current If-Match, a stale one and none; and once over plain HTTP
- **Then:** plain HTTP is refused before anything else; on the server with no method enabled every body gets 403 and PERMISSION_DENIED, before any credential is read, whatever the credential and If-Match; with a wrong token every body gets 401 and UNAUTHENTICATED, whatever the body and If-Match; with the valid token an oversized body gets 413 and RESOURCE_EXHAUSTED even if its type is wrong and it cannot be parsed, a wrong content type gets 415 even if it cannot be parsed (HTTP only), and a body that cannot be parsed gets 400 and INVALID_ARGUMENT, each whatever the If-Match; a parseable body with no If-Match gets 428 and FAILED_PRECONDITION, and with a stale one 412 and ABORTED, even when it holds a restart-only key or an invalid value; with the current If-Match a restart-only key and an invalid value gets 409 and FAILED_PRECONDITION naming the key, not 422, and so does a restart-only key with an unknown key; a literal for config_api_token gets 409 naming the key, and the literal appears in no response, log, GET /v1/config or metric; a body with only an invalid value gets 422 and INVALID_ARGUMENT; nothing changes in any case
- **Features:** `servers.publisher.check-order`

### ACC-SRV-103: Executor: an update is checked in the order transport, authentication, parsing, restart-only keys, values

Phase 3 · level `fake` · **planned**

- **Given:** executor serve --region r over TLS with config_api.auth set to token, and a second server with no method enabled; the valid token; the current ETag from GET /v1/config and a stale one; bodies that fail at one stage or at several
- **When:** PUT /v1/config over HTTP and send the gRPC update call with: a body that cannot be parsed; a body over the size limit; a wrong content type; a parseable body with a restart-only key and an invalid value; with a restart-only key and an unknown key; with only an invalid value; and a literal for config_api_token; each with the valid token, with a wrong token and, on the second server, with no credential, and each with the current If-Match, a stale one and none; and once over plain HTTP
- **Then:** plain HTTP is refused before anything else; on the server with no method enabled every body gets 403 and PERMISSION_DENIED, before any credential is read, whatever the credential and If-Match; with a wrong token every body gets 401 and UNAUTHENTICATED, whatever the body and If-Match; with the valid token an oversized body gets 413 and RESOURCE_EXHAUSTED even if its type is wrong and it cannot be parsed, a wrong content type gets 415 even if it cannot be parsed (HTTP only), and a body that cannot be parsed gets 400 and INVALID_ARGUMENT, each whatever the If-Match; a parseable body with no If-Match gets 428 and FAILED_PRECONDITION, and with a stale one 412 and ABORTED, even when it holds a restart-only key or an invalid value; with the current If-Match a restart-only key and an invalid value gets 409 and FAILED_PRECONDITION naming the key, not 422, and so does a restart-only key with an unknown key; a literal for config_api_token gets 409 naming the key, and the literal appears in no response, log, GET /v1/config or metric; a body with only an invalid value gets 422 and INVALID_ARGUMENT; nothing changes in any case; POST /v1/devices/{name}/baseline/accept follows the same order, with 428 for no If-Match and 412 for a stale one
- **Features:** `servers.executor.check-order`

### ACC-SRV-104: Poller: an update is checked in the order transport, authentication, parsing, restart-only keys, values

Phase 3 · level `fake` · **planned**

- **Given:** poller serve --region r over TLS with config_api.auth set to token, and a second server with no method enabled; the valid token; the current ETag from GET /v1/config and a stale one; bodies that fail at one stage or at several
- **When:** PUT /v1/config over HTTP and send the gRPC update call with: a body that cannot be parsed; a body over the size limit; a wrong content type; a parseable body with a restart-only key and an invalid value; with a restart-only key and an unknown key; with only an invalid value; and a literal for config_api_token; each with the valid token, with a wrong token and, on the second server, with no credential, and each with the current If-Match, a stale one and none; and once over plain HTTP
- **Then:** plain HTTP is refused before anything else; on the server with no method enabled every body gets 403 and PERMISSION_DENIED, before any credential is read, whatever the credential and If-Match; with a wrong token every body gets 401 and UNAUTHENTICATED, whatever the body and If-Match; with the valid token an oversized body gets 413 and RESOURCE_EXHAUSTED even if its type is wrong and it cannot be parsed, a wrong content type gets 415 even if it cannot be parsed (HTTP only), and a body that cannot be parsed gets 400 and INVALID_ARGUMENT, each whatever the If-Match; a parseable body with no If-Match gets 428 and FAILED_PRECONDITION, and with a stale one 412 and ABORTED, even when it holds a restart-only key or an invalid value; with the current If-Match a restart-only key and an invalid value gets 409 and FAILED_PRECONDITION naming the key, not 422, and so does a restart-only key with an unknown key; a literal for config_api_token gets 409 naming the key, and the literal appears in no response, log, GET /v1/config or metric; a body with only an invalid value gets 422 and INVALID_ARGUMENT; nothing changes in any case
- **Features:** `servers.poller.check-order`

### ACC-SRV-105: Validator: OIDC JWTs need exp, allow at most 60 seconds of skew, check nbf, and accept only RS256, PS256, ES256 and EdDSA with a matching key type

Phase 2 · level `fake` · **planned**

- **Given:** validator serve over TLS with config_api.auth set to oidc; a fake issuer serving over TLS a JWKS with an RSA, an EC and an Ed25519 key; a test clock; JWTs with the right iss and aud signed with RS256, PS256, ES256 and EdDSA by the matching keys, with no exp, with exp 30 seconds past, with exp 2 minutes past, with nbf 10 minutes ahead and with nbf in the past; JWTs signed with HS256 using the RSA public key as the secret, with alg none, with RS384, with ES384, and with alg RS256 naming the EC key; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** PUT a reloadable change over HTTP and over gRPC with each JWT as the bearer credential
- **Then:** each of the four allowed algorithms applies the change; exp 30 seconds past, inside the skew, applies it, and exp 2 minutes past gets 401 and UNAUTHENTICATED with the log reason expired; a JWT with no exp gets 401 with the log reason malformed; nbf 10 minutes ahead gets 401 with the log reason expired, and nbf in the past applies the change; HS256 with the public key as the secret, alg none, RS384, ES384 and an alg that does not match the key type each get 401 with the log reason bad_signature; nothing changes on any 401, and no JWT appears in the log or a response
- **Notes:** validator part is phase 1, but its ADR-0054 settings, storage and metrics work lands after; planned at phase 2 until built. oidc is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11): it is specified but not built until a Proposed ADR for the JWT and JWKS library is approved. Source: ADR-0054 Amendment 1 (PR #11), JWT rules
- **Features:** `servers.validator.auth-jwt-rules`

### ACC-SRV-106: Publisher: OIDC JWTs need exp, allow at most 60 seconds of skew, check nbf, and accept only RS256, PS256, ES256 and EdDSA with a matching key type

Phase 2 · level `fake` · **planned**

- **Given:** publisher serve over TLS with config_api.auth set to oidc; a fake issuer serving over TLS a JWKS with an RSA, an EC and an Ed25519 key; a test clock; JWTs with the right iss and aud signed with RS256, PS256, ES256 and EdDSA by the matching keys, with no exp, with exp 30 seconds past, with exp 2 minutes past, with nbf 10 minutes ahead and with nbf in the past; JWTs signed with HS256 using the RSA public key as the secret, with alg none, with RS384, with ES384, and with alg RS256 naming the EC key; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** PUT a reloadable change over HTTP and over gRPC with each JWT as the bearer credential
- **Then:** each of the four allowed algorithms applies the change; exp 30 seconds past, inside the skew, applies it, and exp 2 minutes past gets 401 and UNAUTHENTICATED with the log reason expired; a JWT with no exp gets 401 with the log reason malformed; nbf 10 minutes ahead gets 401 with the log reason expired, and nbf in the past applies the change; HS256 with the public key as the secret, alg none, RS384, ES384 and an alg that does not match the key type each get 401 with the log reason bad_signature; nothing changes on any 401, and no JWT appears in the log or a response
- **Notes:** oidc is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11): it is specified but not built until a Proposed ADR for the JWT and JWKS library is approved. Source: ADR-0054 Amendment 1 (PR #11), JWT rules
- **Features:** `servers.publisher.auth-jwt-rules`

### ACC-SRV-107: Executor: OIDC JWTs need exp, allow at most 60 seconds of skew, check nbf, and accept only RS256, PS256, ES256 and EdDSA with a matching key type

Phase 3 · level `fake` · **planned**

- **Given:** executor serve --region r over TLS with config_api.auth set to oidc; a fake issuer serving over TLS a JWKS with an RSA, an EC and an Ed25519 key; a test clock; JWTs with the right iss and aud signed with RS256, PS256, ES256 and EdDSA by the matching keys, with no exp, with exp 30 seconds past, with exp 2 minutes past, with nbf 10 minutes ahead and with nbf in the past; JWTs signed with HS256 using the RSA public key as the secret, with alg none, with RS384, with ES384, and with alg RS256 naming the EC key; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** PUT a reloadable change over HTTP and over gRPC with each JWT as the bearer credential
- **Then:** each of the four allowed algorithms applies the change; exp 30 seconds past, inside the skew, applies it, and exp 2 minutes past gets 401 and UNAUTHENTICATED with the log reason expired; a JWT with no exp gets 401 with the log reason malformed; nbf 10 minutes ahead gets 401 with the log reason expired, and nbf in the past applies the change; HS256 with the public key as the secret, alg none, RS384, ES384 and an alg that does not match the key type each get 401 with the log reason bad_signature; nothing changes on any 401, and no JWT appears in the log or a response
- **Notes:** oidc is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11): it is specified but not built until a Proposed ADR for the JWT and JWKS library is approved. Source: ADR-0054 Amendment 1 (PR #11), JWT rules
- **Features:** `servers.executor.auth-jwt-rules`

### ACC-SRV-108: Poller: OIDC JWTs need exp, allow at most 60 seconds of skew, check nbf, and accept only RS256, PS256, ES256 and EdDSA with a matching key type

Phase 3 · level `fake` · **planned**

- **Given:** poller serve --region r over TLS with config_api.auth set to oidc; a fake issuer serving over TLS a JWKS with an RSA, an EC and an Ed25519 key; a test clock; JWTs with the right iss and aud signed with RS256, PS256, ES256 and EdDSA by the matching keys, with no exp, with exp 30 seconds past, with exp 2 minutes past, with nbf 10 minutes ahead and with nbf in the past; JWTs signed with HS256 using the RSA public key as the secret, with alg none, with RS384, with ES384, and with alg RS256 naming the EC key; every PUT sends If-Match with the current ETag from GET /v1/config, which is required
- **When:** PUT a reloadable change over HTTP and over gRPC with each JWT as the bearer credential
- **Then:** each of the four allowed algorithms applies the change; exp 30 seconds past, inside the skew, applies it, and exp 2 minutes past gets 401 and UNAUTHENTICATED with the log reason expired; a JWT with no exp gets 401 with the log reason malformed; nbf 10 minutes ahead gets 401 with the log reason expired, and nbf in the past applies the change; HS256 with the public key as the secret, alg none, RS384, ES384 and an alg that does not match the key type each get 401 with the log reason bad_signature; nothing changes on any 401, and no JWT appears in the log or a response
- **Notes:** oidc is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11): it is specified but not built until a Proposed ADR for the JWT and JWKS library is approved. Source: ADR-0054 Amendment 1 (PR #11), JWT rules
- **Features:** `servers.poller.auth-jwt-rules`

### ACC-SRV-109: Validator: start-up exits 3 when an enabled config API method lacks its settings, the token is short or empty, or the issuer is not https

Phase 2 · level `fake` · **planned**

- **Given:** validator serve over TLS; config_api.auth set to token, to oidc and to mtls one at a time; config_api_token as an env:// reference to a value of 0, 31 and 32 bytes, and unset; oidc_issuer set to an http URL, to an https URL and unset; oidc_audience set and unset; client_ca set and unset
- **When:** start the server in each combination; on a server that starts, send PUT /v1/config with an empty bearer value
- **Then:** token enabled with no config_api_token, or a value of 0 or 31 bytes, exits 3 naming config_api_token and never printing the value, and 32 bytes starts; oidc enabled with no oidc_issuer, with no oidc_audience, or with an issuer that is not https exits 3 naming the setting; mtls enabled with no client_ca exits 3 naming client_ca; each failed start exits before any storage or device contact and does not serve; an empty bearer on a server that started gets 401, whichever methods are enabled, and is never accepted
- **Notes:** validator part is phase 1, but its ADR-0054 settings, storage and metrics work lands after; planned at phase 2 until built. oidc is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11): it is specified but not built until a Proposed ADR for the JWT and JWKS library is approved (the oidc rows). Source: ADR-0054 Amendment 1 (PR #11), start-up checks
- **Features:** `servers.validator.auth-startup`

### ACC-SRV-110: Publisher: start-up exits 3 when an enabled config API method lacks its settings, the token is short or empty, or the issuer is not https

Phase 2 · level `fake` · **planned**

- **Given:** publisher serve over TLS; config_api.auth set to token, to oidc and to mtls one at a time; config_api_token as an env:// reference to a value of 0, 31 and 32 bytes, and unset; oidc_issuer set to an http URL, to an https URL and unset; oidc_audience set and unset; client_ca set and unset
- **When:** start the server in each combination; on a server that starts, send PUT /v1/config with an empty bearer value
- **Then:** token enabled with no config_api_token, or a value of 0 or 31 bytes, exits 3 naming config_api_token and never printing the value, and 32 bytes starts; oidc enabled with no oidc_issuer, with no oidc_audience, or with an issuer that is not https exits 3 naming the setting; mtls enabled with no client_ca exits 3 naming client_ca; each failed start exits before any storage or device contact and does not serve; an empty bearer on a server that started gets 401, whichever methods are enabled, and is never accepted
- **Notes:** oidc is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11): it is specified but not built until a Proposed ADR for the JWT and JWKS library is approved (the oidc rows). Source: ADR-0054 Amendment 1 (PR #11), start-up checks
- **Features:** `servers.publisher.auth-startup`

### ACC-SRV-111: Executor: start-up exits 3 when an enabled config API method lacks its settings, the token is short or empty, or the issuer is not https

Phase 3 · level `fake` · **planned**

- **Given:** executor serve --region r over TLS; config_api.auth set to token, to oidc and to mtls one at a time; config_api_token as an env:// reference to a value of 0, 31 and 32 bytes, and unset; oidc_issuer set to an http URL, to an https URL and unset; oidc_audience set and unset; client_ca set and unset
- **When:** start the server in each combination; on a server that starts, send PUT /v1/config with an empty bearer value
- **Then:** token enabled with no config_api_token, or a value of 0 or 31 bytes, exits 3 naming config_api_token and never printing the value, and 32 bytes starts; oidc enabled with no oidc_issuer, with no oidc_audience, or with an issuer that is not https exits 3 naming the setting; mtls enabled with no client_ca exits 3 naming client_ca; each failed start exits before any storage or device contact and does not serve; an empty bearer on a server that started gets 401, whichever methods are enabled, and is never accepted
- **Notes:** oidc is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11): it is specified but not built until a Proposed ADR for the JWT and JWKS library is approved (the oidc rows). Source: ADR-0054 Amendment 1 (PR #11), start-up checks
- **Features:** `servers.executor.auth-startup`

### ACC-SRV-112: Poller: start-up exits 3 when an enabled config API method lacks its settings, the token is short or empty, or the issuer is not https

Phase 3 · level `fake` · **planned**

- **Given:** poller serve --region r over TLS; config_api.auth set to token, to oidc and to mtls one at a time; config_api_token as an env:// reference to a value of 0, 31 and 32 bytes, and unset; oidc_issuer set to an http URL, to an https URL and unset; oidc_audience set and unset; client_ca set and unset
- **When:** start the server in each combination; on a server that starts, send PUT /v1/config with an empty bearer value
- **Then:** token enabled with no config_api_token, or a value of 0 or 31 bytes, exits 3 naming config_api_token and never printing the value, and 32 bytes starts; oidc enabled with no oidc_issuer, with no oidc_audience, or with an issuer that is not https exits 3 naming the setting; mtls enabled with no client_ca exits 3 naming client_ca; each failed start exits before any storage or device contact and does not serve; an empty bearer on a server that started gets 401, whichever methods are enabled, and is never accepted
- **Notes:** oidc is pending the JWT library ADR (ADR-0054 Amendment 1, PR #11): it is specified but not built until a Proposed ADR for the JWT and JWKS library is approved (the oidc rows). Source: ADR-0054 Amendment 1 (PR #11), start-up checks
- **Features:** `servers.poller.auth-startup`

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
| `validator.parity` | ACC-VAL-006, ACC-VAL-009, ACC-PUB-029 |
| `validator.rejects-invalid` | ACC-VAL-002 |
| `validator.controller-mode-rejected` | ACC-VAL-002 |
| `validator.secret-literal-rejected` | ACC-VAL-002 |
| `validator.model-limits` | ACC-VAL-008, ACC-VER-006, ACC-VER-007 |
| `validator.platform.frr` | ACC-VAL-016 |
| `validator.platform.not-in-build` | ACC-VAL-018 |
| `validator.build.vendor-selection` | ACC-VAL-019 |
| `validator.srv6` | ACC-VAL-017 |
| `validator.config-accepted` | ACC-CFG-000 |
| `validator.grpc` | ACC-VAL-009 |
| `validator.grpc.rules` | ACC-VAL-010 |
| `validator.grpc.invalid-not-error` | ACC-VAL-011 |
| `validator.grpc.size-limit` | ACC-VAL-012 |
| `validator.grpc.tls` | ACC-VAL-013 |
| `validator.grpc.mtls` | ACC-VAL-014 |
| `validator.grpc.shutdown` | ACC-VAL-015 |
| `publisher.invalid-never-published` | ACC-PUB-001 |
| `publisher.bundle` | ACC-PUB-002 |
| `publisher.sink.local` | ACC-PUB-002, ACC-PUB-017 |
| `publisher.sink.push` | ACC-PUB-002, ACC-EXE-044 |
| `publisher.sink.gcs` | ACC-PUB-004 |
| `servers.validator.settings-sources` | ACC-SRV-001 |
| `servers.validator.settings-precedence` | ACC-SRV-002 |
| `servers.validator.settings-env-file` | ACC-SRV-003 |
| `servers.validator.settings-required` | ACC-SRV-004 |
| `servers.validator.settings-runtime` | ACC-SRV-005 |
| `servers.validator.settings-view` | ACC-SRV-006 |
| `servers.validator.settings-tls` | ACC-SRV-007 |
| `servers.validator.settings-forms` | ACC-SRV-008 |
| `servers.validator.storage-schemes` | ACC-SRV-009 |
| `servers.validator.storage-conditional` | ACC-SRV-010 |
| `servers.validator.storage-credentials` | ACC-SRV-011 |
| `servers.validator.metrics-series` | ACC-SRV-012 |
| `servers.validator.metrics-file` | ACC-SRV-013 |
| `servers.validator.logging` | ACC-SRV-014 |
| `servers.validator.auth-mtls` | ACC-SRV-057 |
| `servers.validator.auth-oidc` | ACC-SRV-058 |
| `servers.validator.auth-token` | ACC-SRV-059 |
| `servers.validator.auth-multiple` | ACC-SRV-060 |
| `servers.validator.auth-disabled` | ACC-SRV-061 |
| `servers.validator.auth-no-leak` | ACC-SRV-062 |
| `servers.validator.auth-jwks` | ACC-SRV-063 |
| `servers.validator.region` | ACC-SRV-064 |
| `servers.validator.status-codes` | ACC-SRV-065 |
| `servers.validator.client-auth` | ACC-SRV-093 |
| `servers.validator.auth-jwks-cache` | ACC-SRV-097 |
| `servers.validator.check-order` | ACC-SRV-101 |
| `servers.validator.auth-jwt-rules` | ACC-SRV-105 |
| `servers.validator.auth-startup` | ACC-SRV-109 |
| `servers.publisher.settings-sources` | ACC-SRV-015 |
| `servers.publisher.settings-precedence` | ACC-SRV-016 |
| `servers.publisher.settings-env-file` | ACC-SRV-017 |
| `servers.publisher.settings-required` | ACC-SRV-018 |
| `servers.publisher.settings-runtime` | ACC-SRV-019 |
| `servers.publisher.settings-view` | ACC-SRV-020 |
| `servers.publisher.settings-tls` | ACC-SRV-021 |
| `servers.publisher.settings-forms` | ACC-SRV-022 |
| `servers.publisher.storage-schemes` | ACC-SRV-023 |
| `servers.publisher.storage-conditional` | ACC-SRV-024 |
| `servers.publisher.storage-credentials` | ACC-SRV-025 |
| `servers.publisher.metrics-series` | ACC-SRV-026 |
| `servers.publisher.metrics-file` | ACC-SRV-027 |
| `servers.publisher.logging` | ACC-SRV-028 |
| `servers.publisher.auth-mtls` | ACC-SRV-066 |
| `servers.publisher.auth-oidc` | ACC-SRV-067 |
| `servers.publisher.auth-token` | ACC-SRV-068 |
| `servers.publisher.auth-multiple` | ACC-SRV-069 |
| `servers.publisher.auth-disabled` | ACC-SRV-070 |
| `servers.publisher.auth-no-leak` | ACC-SRV-071 |
| `servers.publisher.auth-jwks` | ACC-SRV-072 |
| `servers.publisher.region` | ACC-SRV-073 |
| `servers.publisher.status-codes` | ACC-SRV-074 |
| `servers.publisher.client-auth` | ACC-SRV-094 |
| `servers.publisher.auth-jwks-cache` | ACC-SRV-098 |
| `servers.publisher.check-order` | ACC-SRV-102 |
| `servers.publisher.auth-jwt-rules` | ACC-SRV-106 |
| `servers.publisher.auth-startup` | ACC-SRV-110 |
| `servers.executor.settings-sources` | ACC-SRV-029 |
| `servers.executor.settings-precedence` | ACC-SRV-030 |
| `servers.executor.settings-env-file` | ACC-SRV-031 |
| `servers.executor.settings-required` | ACC-SRV-032 |
| `servers.executor.settings-runtime` | ACC-SRV-033 |
| `servers.executor.settings-view` | ACC-SRV-034 |
| `servers.executor.settings-tls` | ACC-SRV-035 |
| `servers.executor.settings-forms` | ACC-SRV-036 |
| `servers.executor.storage-schemes` | ACC-SRV-037 |
| `servers.executor.storage-conditional` | ACC-SRV-038 |
| `servers.executor.storage-credentials` | ACC-SRV-039 |
| `servers.executor.metrics-series` | ACC-SRV-040 |
| `servers.executor.metrics-file` | ACC-SRV-041 |
| `servers.executor.logging` | ACC-SRV-042 |
| `servers.executor.auth-mtls` | ACC-SRV-075 |
| `servers.executor.auth-oidc` | ACC-SRV-076 |
| `servers.executor.auth-token` | ACC-SRV-077 |
| `servers.executor.auth-multiple` | ACC-SRV-078 |
| `servers.executor.auth-disabled` | ACC-SRV-079 |
| `servers.executor.auth-no-leak` | ACC-SRV-080 |
| `servers.executor.auth-jwks` | ACC-SRV-081 |
| `servers.executor.region` | ACC-SRV-082 |
| `servers.executor.status-codes` | ACC-SRV-083 |
| `servers.executor.client-auth` | ACC-SRV-095 |
| `servers.executor.auth-jwks-cache` | ACC-SRV-099 |
| `servers.executor.check-order` | ACC-SRV-103 |
| `servers.executor.auth-jwt-rules` | ACC-SRV-107 |
| `servers.executor.auth-startup` | ACC-SRV-111 |
| `servers.poller.settings-sources` | ACC-SRV-043 |
| `servers.poller.settings-precedence` | ACC-SRV-044 |
| `servers.poller.settings-env-file` | ACC-SRV-045 |
| `servers.poller.settings-required` | ACC-SRV-046 |
| `servers.poller.settings-runtime` | ACC-SRV-047 |
| `servers.poller.settings-view` | ACC-SRV-048 |
| `servers.poller.settings-tls` | ACC-SRV-049 |
| `servers.poller.settings-forms` | ACC-SRV-050 |
| `servers.poller.storage-schemes` | ACC-SRV-051 |
| `servers.poller.storage-conditional` | ACC-SRV-052 |
| `servers.poller.storage-credentials` | ACC-SRV-053 |
| `servers.poller.metrics-series` | ACC-SRV-054 |
| `servers.poller.metrics-file` | ACC-SRV-055 |
| `servers.poller.logging` | ACC-SRV-056 |
| `servers.poller.auth-mtls` | ACC-SRV-084 |
| `servers.poller.auth-oidc` | ACC-SRV-085 |
| `servers.poller.auth-token` | ACC-SRV-086 |
| `servers.poller.auth-multiple` | ACC-SRV-087 |
| `servers.poller.auth-disabled` | ACC-SRV-088 |
| `servers.poller.auth-no-leak` | ACC-SRV-089 |
| `servers.poller.auth-jwks` | ACC-SRV-090 |
| `servers.poller.region` | ACC-SRV-091 |
| `servers.poller.status-codes` | ACC-SRV-092 |
| `servers.poller.client-auth` | ACC-SRV-096 |
| `servers.poller.auth-jwks-cache` | ACC-SRV-100 |
| `servers.poller.check-order` | ACC-SRV-104 |
| `servers.poller.auth-jwt-rules` | ACC-SRV-108 |
| `servers.poller.auth-startup` | ACC-SRV-112 |
| `publisher.server.endpoints` | ACC-PUB-028 |
| `publisher.server.validate-parity` | ACC-PUB-029 |
| `publisher.server.tls` | ACC-PUB-030 |
| `publisher.server.limits` | ACC-PUB-031 |
| `publisher.server.shutdown` | ACC-PUB-032 |
| `publisher.server.metrics` | ACC-PUB-033 |
| `publisher.sink.layout` | ACC-PUB-016 |
| `publisher.sink.local-atomic` | ACC-PUB-017 |
| `publisher.sink.local-permissions` | ACC-PUB-018 |
| `publisher.sink.push-tls` | ACC-PUB-019 |
| `publisher.sink.push-retry` | ACC-PUB-020 |
| `publisher.sink.push-routing` | ACC-PUB-021 |
| `publisher.sink.gcs-generation` | ACC-PUB-022 |
| `publisher.sink.gcs-auth` | ACC-PUB-023 |
| `publisher.sink.gcs-index` | ACC-PUB-024 |
| `publisher.sink.multi` | ACC-PUB-025 |
| `publisher.sink.status` | ACC-PUB-025 |
| `publisher.sink.idempotent` | ACC-PUB-025 |
| `publisher.sink.config` | ACC-PUB-026 |
| `publisher.sink.no-secrets` | ACC-PUB-027 |
| `publisher.previews-no-secrets` | ACC-PUB-003, ACC-PUB-027 |
| `publisher.bundle.contents` | ACC-PUB-005 |
| `publisher.bundle.resolved` | ACC-PUB-006 |
| `publisher.bundle.deterministic` | ACC-PUB-007 |
| `publisher.bundle.index` | ACC-PUB-008, ACC-PUB-024 |
| `publisher.bundle.labels` | ACC-PUB-009 |
| `publisher.bundle.previews` | ACC-PUB-010 |
| `publisher.bundle.integrity` | ACC-PUB-011, ACC-EXE-126 |
| `publisher.bundle.write-once` | ACC-PUB-012, ACC-PUB-022 |
| `publisher.bundle.parity` | ACC-PUB-013 |
| `publisher.bundle.sink-failure` | ACC-PUB-014, ACC-PUB-032 |
| `publisher.bundle.scale` | ACC-PUB-015 |
| `executor.region-filter` | ACC-EXE-001, ACC-EXE-035, ACC-EXE-121 |
| `executor.region.required` | ACC-EXE-034 |
| `executor.region.counts` | ACC-EXE-035 |
| `executor.region.reported` | ACC-EXE-036 |
| `executor.region.exact-match` | ACC-EXE-037 |
| `executor.region.no-devices` | ACC-EXE-038 |
| `executor.region.mismatch-guard` | ACC-EXE-039, ACC-EXE-102 |
| `executor.region.endpoints` | ACC-EXE-040 |
| `executor.region.parity` | ACC-EXE-041 |
| `executor.region.config-source` | ACC-EXE-042 |
| `executor.region.storage` | ACC-EXE-043, ACC-EXE-127 |
| `executor.region.publisher-routing` | ACC-PUB-021, ACC-EXE-044 |
| `executor.region.move` | ACC-EXE-045 |
| `executor.apply-changed-only` | ACC-PUB-008, ACC-EXE-002 |
| `executor.idempotent` | ACC-EXE-002 |
| `executor.idempotent.every-field` | ACC-EXE-058 |
| `executor.idempotent.platforms` | ACC-EXE-059 |
| `executor.idempotent.transports` | ACC-EXE-060 |
| `executor.idempotent.hash-unchanged-live-changed` | ACC-EXE-061 |
| `executor.idempotent.device-defaults` | ACC-EXE-062 |
| `executor.idempotent.list-order` | ACC-EXE-063 |
| `executor.idempotent.managed-modes` | ACC-EXE-064 |
| `executor.idempotent.secrets` | ACC-EXE-065 |
| `executor.idempotent.redelivery` | ACC-EXE-066 |
| `executor.idempotent.retry-after-failure` | ACC-EXE-067 |
| `executor.idempotent.property` | ACC-EXE-068 |
| `executor.idempotent.no-change-status` | ACC-EXE-069 |
| `executor.idempotent.lab` | ACC-EXE-070 |
| `executor.postcheck.plan-empty` | ACC-EXE-071 |
| `executor.postcheck.expected-config` | ACC-EXE-072 |
| `executor.postcheck.reachable` | ACC-EXE-073 |
| `executor.postcheck.fresh-session` | ACC-EXE-074 |
| `executor.postcheck.read-failure` | ACC-EXE-075 |
| `executor.postcheck.timeout` | ACC-EXE-076 |
| `executor.postcheck.settle` | ACC-EXE-077 |
| `executor.postcheck.reload` | ACC-EXE-078 |
| `executor.postcheck.health` | ACC-EXE-079 |
| `executor.postcheck.tester` | ACC-EXE-080 |
| `executor.postcheck.confirm-after` | ACC-EXE-081 |
| `executor.postcheck.report` | ACC-EXE-082 |
| `executor.postcheck.lab` | ACC-EXE-083 |
| `executor.backup.complete` | ACC-EXE-084 |
| `executor.backup.hash` | ACC-EXE-085 |
| `executor.backup.restorable` | ACC-EXE-086 |
| `executor.backup.location` | ACC-EXE-087 |
| `executor.backup.upload` | ACC-EXE-088 |
| `executor.backup.retention` | ACC-EXE-089 |
| `executor.backup.secrets` | ACC-EXE-090 |
| `executor.backup.timing` | ACC-EXE-091 |
| `executor.backup.read-only` | ACC-EXE-092 |
| `executor.backup.per-platform` | ACC-EXE-093 |
| `executor.backup.lookup` | ACC-EXE-094 |
| `executor.backup.lab` | ACC-EXE-095 |
| `executor.precheck.reachability` | ACC-EXE-096 |
| `executor.precheck.auth` | ACC-EXE-097 |
| `executor.precheck.tls` | ACC-EXE-098 |
| `executor.precheck.platform` | ACC-EXE-099 |
| `executor.precheck.model` | ACC-EXE-100 |
| `executor.precheck.software` | ACC-EXE-101 |
| `executor.precheck.serial` | ACC-EXE-102 |
| `executor.precheck.license` | ACC-EXE-103 |
| `executor.precheck.transport` | ACC-EXE-104 |
| `executor.precheck.not-implemented` | ACC-EXE-105 |
| `executor.precheck.secrets` | ACC-EXE-106 |
| `executor.precheck.device-busy` | ACC-EXE-107 |
| `executor.precheck.report` | ACC-EXE-108 |
| `executor.plan.read-only` | ACC-EXE-109 |
| `executor.plan.diff` | ACC-EXE-110 |
| `executor.plan.native` | ACC-EXE-111 |
| `executor.plan.removals` | ACC-EXE-112 |
| `executor.plan.scope-full` | ACC-EXE-113 |
| `executor.plan.secrets` | ACC-EXE-114 |
| `executor.plan.exit-codes` | ACC-EXE-115 |
| `executor.plan.formats` | ACC-EXE-116 |
| `executor.plan.parity` | ACC-EXE-117 |
| `executor.plan.sources` | ACC-EXE-118 |
| `executor.plan.drift` | ACC-EXE-119 |
| `executor.plan.stale` | ACC-EXE-120 |
| `executor.plan.multi-device` | ACC-EXE-121 |
| `executor.plan.lab` | ACC-EXE-122 |
| `versions.validator.iosxe` | ACC-VER-001 |
| `versions.validator.nxos` | ACC-VER-002 |
| `versions.validator.iosxr` | ACC-VER-003 |
| `versions.validator.ios` | ACC-VER-004 |
| `versions.validator.frr` | ACC-VER-005 |
| `versions.apply` | ACC-VER-101 |
| `versions.min-version` | ACC-VER-102 |
| `versions.lab` | ACC-VER-103 |
| `versions.detected` | ACC-VER-101, ACC-VER-107 |
| `versions.no-supported-list` | ACC-VER-108 |
| `versions.firmware-from-unlisted` | ACC-VER-109 |
| `executor.precheck.feature-version` | ACC-VER-110 |
| `executor.precheck.unsupported-version` | ACC-VER-104 |
| `executor.precheck.version-unparseable` | ACC-VER-105 |
| `executor.precheck.version-recorded` | ACC-VER-106 |
| `poller.capture.software-version` | ACC-POL-040 |
| `executor.drift.block` | ACC-EXE-003, ACC-EXE-008, ACC-EXE-061 |
| `executor.drift.warn` | ACC-EXE-003, ACC-EXE-010 |
| `executor.drift.overwrite` | ACC-EXE-003, ACC-EXE-010 |
| `executor.expected-base` | ACC-EXE-003, ACC-EXE-011 |
| `executor.baseline.missing` | ACC-EXE-003, ACC-EXE-008, ACC-EXE-012, ACC-EXE-045 |
| `executor.baseline.accept` | ACC-EXE-004, ACC-POL-009 |
| `executor.drift.defaults` | ACC-EXE-008 |
| `executor.drift.fast-check` | ACC-EXE-009 |
| `executor.drift.per-device-policy` | ACC-EXE-010 |
| `executor.drift.report` | ACC-EXE-013 |
| `executor.drift.partial` | ACC-EXE-014, ACC-EXE-031 |
| `executor.drift.check-command` | ACC-EXE-015 |
| `executor.drift.plan-read-only` | ACC-EXE-016, ACC-EXE-119 |
| `executor.drift.lock-window` | ACC-EXE-017 |
| `executor.baseline.stored-after-success` | ACC-EXE-018 |
| `executor.baseline.protected` | ACC-EXE-019 |
| `executor.rollback` | ACC-EXE-005, ACC-EXE-021, ACC-EXE-067, ACC-ORD-011 |
| `executor.rollback.backup-first` | ACC-EXE-020, ACC-EXE-084 |
| `executor.rollback.verified` | ACC-EXE-021 |
| `executor.rollback.restconf` | ACC-EXE-022 |
| `executor.rollback.confirm-timer` | ACC-EXE-023, ACC-EXE-081 |
| `executor.rollback.nxos-checkpoint` | ACC-EXE-024 |
| `executor.rollback.ios` | ACC-EXE-025 |
| `executor.rollback.connection-lost` | ACC-EXE-026 |
| `executor.rollback.crash-recovery` | ACC-EXE-027, ACC-EXE-052 |
| `executor.rollback.shutdown` | ACC-EXE-028 |
| `executor.rollback.failed` | ACC-EXE-029, ACC-EXE-073 |
| `executor.rollback.report` | ACC-EXE-030 |
| `executor.rollback.isolated` | ACC-EXE-031 |
| `executor.rollback.firmware` | ACC-EXE-032 |
| `executor.rollback.lab` | ACC-EXE-033 |
| `executor.concurrent-change` | ACC-EXE-005, ACC-EXE-017 |
| `executor.order.create` | ACC-ORD-001 |
| `executor.order.remove` | ACC-EXE-064, ACC-ORD-002, ACC-ORD-008 |
| `executor.order.management-last` | ACC-ORD-003, ACC-ORD-015 |
| `executor.order.deterministic` | ACC-ORD-004, ACC-ORD-010 |
| `executor.order.replace` | ACC-ORD-006 |
| `executor.order.vrf-move` | ACC-ORD-007 |
| `executor.order.in-use-removal` | ACC-ORD-008 |
| `executor.order.unresolvable` | ACC-ORD-009 |
| `executor.order.per-device` | ACC-ORD-010 |
| `executor.order.rollback-reverse` | ACC-ORD-011 |
| `executor.order.plan-matches-apply` | ACC-ORD-012 |
| `executor.order.transport` | ACC-ORD-013 |
| `executor.order.native-last` | ACC-ORD-014 |
| `executor.order.lockout-proof` | ACC-EXE-074, ACC-ORD-015 |
| `executor.order.lab` | ACC-ORD-016 |
| `executor.device-lock` | ACC-PUB-004, ACC-EXE-046, ACC-EXE-048 |
| `executor.lock.local` | ACC-EXE-046 |
| `executor.lock.held-through` | ACC-EXE-047 |
| `executor.lock.contention` | ACC-EXE-048 |
| `executor.lock.lease` | ACC-EXE-049 |
| `executor.lock.renew` | ACC-EXE-050 |
| `executor.lock.lost` | ACC-EXE-051 |
| `executor.lock.crash` | ACC-EXE-052 |
| `executor.lock.release` | ACC-EXE-053 |
| `executor.lock.store-down` | ACC-EXE-054 |
| `executor.lock.read-only` | ACC-EXE-055 |
| `executor.lock.visible` | ACC-EXE-056 |
| `executor.lock.per-device` | ACC-EXE-057 |
| `executor.scope-full` | ACC-EXE-006, ACC-EXE-113, ACC-POL-022 |
| `executor.transport.restconf` | ACC-EXE-007 |
| `executor.transport.netconf` | ACC-TRN-001 |
| `executor.transport.gnmi-read` | ACC-TRN-002 |
| `executor.transport.nxapi` | ACC-TRN-003 |
| `executor.transport.iosxr` | ACC-TRN-004 |
| `executor.transport.ssh-cli` | ACC-TRN-005 |
| `executor.firmware` | ACC-EXE-032, ACC-EXE-078, ACC-EXE-150, ACC-ORD-005 |
| `executor.source.local` | ACC-EXE-123 |
| `executor.source.local-robust` | ACC-EXE-124 |
| `executor.source.push` | ACC-EXE-125 |
| `executor.source.push-reject` | ACC-EXE-126 |
| `executor.source.gcs` | ACC-EXE-127 |
| `executor.source.gcs-outage` | ACC-EXE-128 |
| `executor.source.static-stability` | ACC-EXE-129 |
| `executor.source.supersede` | ACC-EXE-130 |
| `executor.source.ordering` | ACC-EXE-131 |
| `executor.source.config` | ACC-EXE-132 |
| `executor.source.corrupt` | ACC-EXE-133 |
| `executor.server.endpoints` | ACC-EXE-134 |
| `executor.server.jobs` | ACC-EXE-135 |
| `executor.server.correlation` | ACC-EXE-136 |
| `executor.server.tls` | ACC-EXE-137 |
| `executor.server.parity` | ACC-EXE-138 |
| `executor.server.health` | ACC-EXE-139 |
| `executor.server.metrics` | ACC-EXE-140 |
| `executor.results.files` | ACC-EXE-141 |
| `executor.results.exit-codes` | ACC-EXE-142 |
| `executor.results.formats` | ACC-EXE-143 |
| `executor.results.statuses` | ACC-EXE-144 |
| `executor.results.write-back` | ACC-EXE-145 |
| `executor.logging.format` | ACC-EXE-146 |
| `executor.logging.secret-scan` | ACC-EXE-147 |
| `executor.logging.device-errors` | ACC-EXE-148 |
| `executor.logging.debug` | ACC-EXE-149 |
| `executor.firmware.sequence` | ACC-EXE-150 |
| `executor.firmware.hash` | ACC-EXE-151 |
| `executor.firmware.space` | ACC-EXE-152 |
| `executor.firmware.reload-policy` | ACC-EXE-153 |
| `executor.firmware.alone` | ACC-EXE-154 |
| `executor.order.firmware` | ACC-EXE-154 |
| `executor.firmware.supported-target` | ACC-EXE-155 |
| `executor.firmware.platforms` | ACC-EXE-156 |
| `executor.concurrency.workers` | ACC-EXE-157 |
| `executor.concurrency.site-rate` | ACC-EXE-158 |
| `executor.concurrency.timeout` | ACC-EXE-159 |
| `executor.concurrency.scale` | ACC-EXE-160 |
| `poller.read-only` | ACC-POL-001, ACC-POL-046 |
| `poller.round-trip` | ACC-POL-002, ACC-POL-015 |
| `poller.capture.every-field` | ACC-POL-014 |
| `poller.capture.platforms` | ACC-POL-015 |
| `poller.capture.facts` | ACC-POL-016 |
| `poller.capture.valid-yaml` | ACC-POL-017 |
| `poller.capture.stable` | ACC-POL-018 |
| `poller.capture.native-option` | ACC-POL-019 |
| `poller.capture.secret-placeholder` | ACC-POL-020 |
| `poller.capture.brownfield` | ACC-POL-021 |
| `poller.capture.scope-full` | ACC-POL-022 |
| `poller.capture.parity` | ACC-POL-023 |
| `poller.capture.estate` | ACC-POL-024 |
| `poller.capture.lab` | ACC-POL-025 |
| `poller.schedule.interval` | ACC-POL-026 |
| `poller.schedule.jitter` | ACC-POL-027 |
| `poller.schedule.rate-limit` | ACC-POL-028 |
| `poller.schedule.workers` | ACC-POL-029 |
| `poller.schedule.on-demand` | ACC-POL-030 |
| `poller.schedule.no-overlap` | ACC-POL-031 |
| `poller.schedule.device-list` | ACC-POL-032 |
| `poller.schedule.failure-backoff` | ACC-POL-033 |
| `poller.schedule.slow-device` | ACC-POL-034 |
| `poller.schedule.restart` | ACC-POL-035 |
| `poller.schedule.once` | ACC-POL-036 |
| `poller.schedule.shutdown` | ACC-POL-037 |
| `poller.schedule.shared-region` | ACC-POL-038 |
| `poller.schedule.metrics` | ACC-POL-039 |
| `poller.unmapped-reported` | ACC-POL-003 |
| `poller.secrets-never-written` | ACC-POL-003, ACC-POL-020, ACC-POL-045 |
| `poller.drift-report` | ACC-POL-004 |
| `poller.drift.kinds` | ACC-POL-005 |
| `poller.drift.volatile-ignored` | ACC-POL-006 |
| `poller.drift.scope` | ACC-POL-007 |
| `poller.drift.redacted` | ACC-POL-008 |
| `poller.drift.lifecycle` | ACC-POL-009 |
| `poller.drift.outputs` | ACC-POL-010 |
| `poller.drift.unknown` | ACC-POL-011 |
| `poller.drift.native` | ACC-POL-012 |
| `poller.drift.feeds-executor` | ACC-POL-013 |
| `poller.server.endpoints` | ACC-POL-041 |
| `poller.server.tls` | ACC-POL-042 |
| `poller.server.limits` | ACC-POL-043 |
| `poller.server.region` | ACC-POL-044 |
| `poller.server.secret-scan` | ACC-POL-045 |
| `poller.server.no-writes` | ACC-POL-046 |
| `tester.plan` | ACC-TST-001 |
| `tester.derive` | ACC-TST-001 |
| `tester.checks-block` | ACC-EXE-080, ACC-TST-002 |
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
| `security.secrets-never-logged` | ACC-PUB-003, ACC-PUB-023, ACC-EXE-007, ACC-EXE-013, ACC-EXE-019, ACC-EXE-030, ACC-EXE-065, ACC-EXE-082, ACC-EXE-090, ACC-EXE-097, ACC-EXE-106, ACC-EXE-114, ACC-EXE-147, ACC-POL-008 |
| `security.tls-verify-default` | ACC-VAL-007, ACC-VAL-013, ACC-PUB-019, ACC-PUB-030, ACC-EXE-098, ACC-EXE-137, ACC-POL-042 |
| `security.tls-insecure-warns` | ACC-VAL-015, ACC-EXE-007, ACC-EXE-098 |
| `container.validator.parity` | ACC-CTR-001 |
| `container.validator.rejects-invalid` | ACC-CTR-002 |
| `container.validator.tls-only` | ACC-CTR-003 |
| `container.logs.secret-scan` | ACC-CTR-004 |
| `chaos.server-killed` | ACC-CHAOS-001 |
