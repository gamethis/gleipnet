# Architecture decision records

One file per decision, numbered, never renumbered. A decision that changes is
**superseded** by a new ADR, not edited: the old file gets a `Superseded by`
line and keeps its text.

Write an ADR when a change:

- adds a runtime dependency, or lets a public package (`spec`, `validate`) import something new;
- changes a public API, the bundle format, the YAML schema version, a rule code's meaning, or an exit code;
- moves the line between what Gleipnet does and what the upstream app does;
- changes a safety default (drift guard, TLS verify, secret handling, rollback);
- picks a transport, library or test strategy a later phase depends on.

Template: [template.md](./template.md). Use the `adr` skill to write one.

| # | Decision | Status |
| --- | --- | --- |
| [0001](./0001-config-layer-only.md) | Config layer only; authorization and change control live upstream | Accepted |
| [0002](./0002-four-parts-one-binary.md) | Four parts, one module, one binary, CLI and server for each | Accepted |
| [0003](./0003-validator-is-a-public-library.md) | Validator is a public library with a hard dependency boundary | Superseded by 0013 |
| [0004](./0004-region-bound-apply-on-change.md) | Executors are region-bound and apply only changed devices | Accepted |
| [0005](./0005-drift-guard-blocks-by-default.md) | Drift guard compares live config to a baseline and blocks by default | Accepted |
| [0006](./0006-poller-is-read-only.md) | Poller is read-only, keeps unmapped config and reports it | Accepted |
| [0007](./0007-model-profiles-unverified-warn.md) | Unverified model profiles warn, never error | Accepted |
| [0008](./0008-tests-run-in-wsl.md) | Tests and tools run in WSL Debian | Accepted |
| [0009](./0009-tools-pinned-in-separate-module.md) | Dev tools pinned in `tools/go.mod`, not the root module | Accepted |
| [0010](./0010-gnmi-library.md) | gNMI client library | Proposed |
| [0011](./0011-controller-platforms-out-of-scope.md) | Controller-managed platforms are out of scope | Accepted |
| [0012](./0012-project-goals.md) | Project goals decide trade-offs (safety first) | Accepted |
| [0013](./0013-proto-is-the-schema-source.md) | Protobuf is the schema source and the API contract | Accepted (spike done) |
| [0014](./0014-docs-site-on-github-pages.md) | Documentation site on GitHub Pages from docs/ | Accepted |
| [0015](./0015-tester-part.md) | Tester: fifth part, read-only operational-state checks | Proposed |
| [0016](./0016-acceptance-tests.md) | Every feature and config item has an acceptance test; apply order is tested | Accepted |
| [0017](./0017-product-name-gleipnet.md) | The product is named Gleipnet, with the CLI `gleip` | Accepted |
| [0018](./0018-release-please.md) | Releases are cut by Release Please from conventional commits | Accepted |
| [0019](./0019-multi-vendor-platform-roadmap.md) | Multi-vendor platform roadmap: which platforms come after Cisco, in what order | Proposed |
| [0020](./0020-parity-with-terraform-and-ansible.md) | Gleipnet covers at least what Cisco's Terraform providers and Ansible collections can configure | Accepted |
| [0021](./0021-list-ownership-modes.md) | List ownership: merge, replace, full, and explicit removal | Accepted |
| [0022](./0022-offline-render-and-parse.md) | Offline render and parse, from one symmetric table per resource | Accepted |
| [0023](./0023-evpn-vxlan-and-l2vpn.md) | EVPN, VXLAN and L2VPN are platform-neutral resources | Accepted |
| [0024](./0024-bgp-depth.md) | BGP: all address families, templates, per-neighbor AF policy, BMP | Accepted |
| [0025](./0025-igp-depth.md) | IGP depth: OSPF, OSPFv3, IS-IS, EIGRP, key chains, BFD templates | Accepted |
| [0026](./0026-multicast-depth.md) | Multicast depth | Accepted |
| [0027](./0027-mpls-and-segment-routing.md) | MPLS and segment routing depth | Accepted |
| [0028](./0028-iosxr-rpl-and-sets.md) | IOS XR route policies (RPL) and sets | Accepted |
| [0029](./0029-identity-and-access-security.md) | Identity and access security | Accepted |
| [0030](./0030-management-plane-and-services-depth.md) | Management plane, services and interface detail | Accepted |
| [0031](./0031-fhrp-depth.md) | FHRP depth | Accepted |
| [0032](./0032-datacenter-fabric-and-timing.md) | Data-center fabric and timing | Accepted |
| [0033](./0033-oam.md) | OAM | Accepted |
| [0034](./0034-apply-actions.md) | Save, commit, checkpoint and maintenance mode are explicit apply steps | Accepted |
| [0035](./0035-scope-voice-wireless-san-platform.md) | Scope decision: voice, embedded wireless, SAN, and hardware/platform settings | Accepted |
| [0036](./0036-yang-paths-and-version-tags-in-proto.md) | YANG paths, CLI and version gates live on the proto fields | Accepted |
| [0037](./0037-testing-lessons-from-terraform-and-ansible.md) | Test tiers adopted from Cisco's Terraform and Ansible projects | Accepted |
| [0038](./0038-hardening-features.md) | Device hardening settings are typed config | Accepted |
| [0039](./0039-hardening-baseline-rules.md) | Validator hardening baseline (CV6xxx) | Accepted |
| [0040](./0040-layer2-depth.md) | Layer 2 depth: MST, STP defaults, Q-in-Q, port-channel tuning, REP, trunk hardening | Accepted |
| [0041](./0041-ip-services-and-forwarding.md) | Forwarding and IP services depth | Accepted |
| [0042](./0042-qos-and-application-visibility.md) | QoS queuing and application visibility | Accepted |
| [0043](./0043-service-provider-features.md) | Service-provider features named explicitly | Accepted |
| [0044](./0044-aaa-radius-and-monitoring-depth.md) | RADIUS detail and monitoring sessions | Accepted |
| [0045](./0045-platform-programmability-and-licensing.md) | Licensing, NX-OS features and programmability | Accepted |
| [0046](./0046-frr-platform.md) | FRR is a supported platform, for its routing configuration only | Accepted |
| [0047](./0047-arista-eos-platform.md) | Arista EOS is a supported platform | Proposed |
| [0048](./0048-juniper-junos-platform.md) | Juniper Junos and Junos Evolved are a supported platform | Proposed |
| [0049](./0049-sonic-platform.md) | SONiC is a supported platform, through CONFIG_DB and its FRR routing | Proposed |
| [0050](./0050-nokia-srlinux-platform.md) | Nokia SR Linux is a supported platform, driven over gNMI | Proposed |
| [0051](./0051-aruba-aoscx-platform.md) | HPE Aruba AOS-CX is a supported platform, for self-managed switches | Proposed |
| [0052](./0052-contribution-workflow.md) | Changes reach main through issue, branch, reviews and a squash merge | Accepted |
| [0053](./0053-software-version-detected-not-declared.md) | The device's software version is detected, not declared | Accepted |
| [0054](./0054-config-storage-and-metrics-for-every-server.md) | Every server takes settings the same ways, reads and writes any storage, counts every read and write, and logs at five levels | Accepted |
| [0055](./0055-container-network-acceptance-level.md) | Every config and every server is also proven on a container network | Accepted |
| [0056](./0056-vendor-plugins-and-standalone-schema-sections.md) | Vendor platforms are build-time plugins, and schema sections are standalone packages | Accepted |
| [0057](./0057-docs-generated-and-versioned-per-release.md) | Docs are generated from their source and published once per release | Proposed |
