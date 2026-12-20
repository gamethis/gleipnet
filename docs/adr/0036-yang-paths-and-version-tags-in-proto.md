# 0036. YANG paths, CLI and version gates live on the proto fields

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 1 (rework)
- Goals served (ADR-0012): repeatability, simplicity
- Source: parity review of Cisco Terraform providers and Ansible collections, 2026-12-19

## Context

Terraform providers generate resources, docs and tests from one YAML per resource holding the YANG path with key templates (e.g. `.../evpn/instance/instance[evpn-instance-num=%v]`), attributes, example values and test tags (`IOSXE1712`, `C9000V`) (https://github.com/CiscoDevNet/terraform-provider-iosxe/tree/main/gen/definitions). ADR-0013 already makes proto the single source.

## Decision

Add proto options per field and message:
- `yang` per platform (path with key templates), `nxapi_dn` for NX-OS DME, `cli` template reference for CLI platforms.
- `min_version` per platform and `platforms` allowed list → drives CV3002 and CV5102 instead of hand-written tables.
- `example` values → used to generate the minimum and full acceptance tests per resource (ADR-0016, ADR-0037) and the docs examples.

## Consequences

- Driver mapping code is generated, not hand-written, for RESTCONF/NETCONF/gNMI/NX-API.
- The glossary page shows each field's platforms, versions and device paths.
