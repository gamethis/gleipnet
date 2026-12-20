# 0037. Test tiers adopted from Cisco's Terraform and Ansible projects

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 1 onward
- Goals served (ADR-0012): safety, repeatability
- Source: parity review of Cisco Terraform providers and Ansible collections, 2026-12-19

## Context

How they test (verify each before use; some points come from memory, not re-read):
- Terraform providers: per-resource acceptance tests (`TF_ACC=1`, device URL and credentials from env) against Cat8000v/Cat9000v, XRd, NX-OSv; each test creates, checks attributes, imports and verifies, then re-plans and expects an empty plan; tests generated from the resource definitions with "minimum" and "full" variants and version/platform skip tags. Public CI runs only build, lint and generate-diff; device tests run on private runners (https://github.com/CiscoDevNet/terraform-provider-iosxe README).
- Ansible collections: unit tests with recorded `show` output fixtures asserting exact command lists per state; integration targets per module and per state (merged/replaced/overridden/deleted/gathered/rendered/parsed) that run twice and assert `changed == false`, plus round-trip targets; run on virtual IOSv/CSR/N9Kv/XRv9k (https://github.com/ansible-collections/cisco.ios/tree/main/tests).
- scrapli: recorded-session replay transports; containerlab e2e. pyATS/unicon: YAML mock devices; Genie golden output/parsed pairs and learn+diff of operational state. gNMI: in-process fake servers.

## Decision

Extend the testing strategy and ADR-0016:

| Tier | What | Where | Gate |
| --- | --- | --- | --- |
| T0 | lint, buf lint/breaking, generate-diff, glossary, parity matrix | every change | yes |
| T1 | rules, render goldens, parse of recorded device fixtures | every change | yes, 95% coverage |
| T2 | property: parse(render(x)) == x; fuzz short (long nightly) | every change | short yes |
| T3 | stateful fakes (RESTCONF/NETCONF datastore with running + candidate + confirm timer, gNMI in-process, scrapligo replay): apply → read back → diff; second apply sends zero changes; confirm-timer lapse rolls back (fake clock) | every change | yes |
| T4 | lab: containerlab XRd, IOL, Cat8000v, N9Kv; per resource × list mode (merge/replace/full/absent) minimum and full tests; idempotency; rollback lapse; drift detection; version-tagged skips with a reason | self-hosted KVM runner, nightly and release | release gate |
| T5 | fixture refresh: record device output into `testdata/devices/<platform>/<version>/` with provenance and secret scrub | manual or monthly | no |
| T6 | DevNet always-on sandbox read-only smoke | nightly | no |

- Fakes keep state (they return what was written), so tests prove behaviour, not canned replies.
- The per-resource test matrix is generated from proto `example` options (ADR-0036).

## Consequences

- T4 needs Cisco images that cannot be committed or redistributed: a private registry and a self-hosted runner. Owner decision before phase 3.
- Never run lab tests against shared sandboxes as a gate.
