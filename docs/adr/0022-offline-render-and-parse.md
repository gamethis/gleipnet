# 0022. Offline render and parse, from one symmetric table per resource

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 3 (XE), 10 (IOS CLI)
- Goals served (ADR-0012): repeatability, simplicity
- Source: parity review of Cisco Terraform providers and Ansible collections, 2026-12-19

## Context

Ansible exposes `rendered` (config in, device commands out, no device) and
`parsed` (saved `show running-config` in, structured data out). Both use one
table per resource in `rm_templates` (https://github.com/ansible-collections/cisco.ios/tree/main/plugins/module_utils/network/ios/rm_templates):
each parser has a regex to read a line and a template to write it, so reading
and writing cannot drift apart. Gleipnet has previews (render) and the poller
(read from a device) but no offline parse.

## Decision

- Add `Gleipnet render -f cfg.yaml --device d --transport cli|restconf|netconf|nxapi` and `Gleipnet parse --platform p -f show-run.txt` (CLI + server + gRPC, parity tested).
- CLI-based platforms define each resource as one Go table of entries `{name, read regexp, write template, field path}`, used both by the SSH driver (write) and the poller (read).
- Property test per resource: `parse(render(x)) == x` on generated and fuzzed intents.
- `parse` is also the brownfield import: a saved config becomes a ConfigSet with CP1xxx gaps reported, without touching a device.

## Consequences

- Recorded configs from real devices become golden inputs (ADR-0037).
- Lines no entry reads are CP1001/CP1003 as in ADR-0006.
