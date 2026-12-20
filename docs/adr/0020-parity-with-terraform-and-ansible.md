# 0020. Gleipnet covers at least what Cisco's Terraform providers and Ansible collections can configure

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 1 (rework) onward
- Goals served (ADR-0012): infrastructure as code, simplicity. Cost: a larger schema.
- Source: parity review of Cisco Terraform providers and Ansible collections, 2026-12-19

## Context

Operators who move to Gleipnet from Terraform or Ansible must not lose a
feature. A review on 2026-12-19 compared the schema (`spec/*.go`, `proto/`)
with the device-level resource definitions of:

- Terraform: https://github.com/CiscoDevNet/terraform-provider-iosxe, -nxos, -iosxr (`gen/definitions/*.yaml`, about 200 / 59 / 230 resources).
- Ansible: https://github.com/ansible-collections/cisco.ios, cisco.nxos, cisco.iosxr (`plugins/modules`, resource modules).

Controller providers stay out (ADR-0011). Gaps can be configured today only
through `native` (raw YANG / NX-API / CLI), which is untyped, unchecked and
best-effort idempotent.

## Decision

1. Typed coverage is a superset of both tools' device resources, except areas an ADR puts out of scope (ADR-0035).
2. Gaps are filled area by area by ADRs 0021-0037. Each area lands in the platform phase that renders it (XE in 3/5, NX-OS in 7, XR in 8, IOS in 10).
3. A parity matrix `docs/reference/parity.md` maps every Terraform resource and Ansible module to its Gleipnet field path, or to an ADR that excludes it. A test fails when a listed resource has neither.
4. We are not limited to their models: when ours is simpler (one intent per device, groups, managed lists) we keep ours.

## Consequences

- The parity matrix is regenerated when a provider or collection adds resources (review each release of those tools).
- Every new field still needs a glossary comment (ADR-0013) and an acceptance test (ADR-0016).

## Rejected

- Wrapping Terraform or Ansible: two toolchains and their state models, against ADR-0012 simplicity.
