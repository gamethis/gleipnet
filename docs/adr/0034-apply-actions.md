# 0034. Save, commit, checkpoint and maintenance mode are explicit apply steps

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 3/5/7/8
- Goals served (ADR-0012): safety, static stability
- Source: parity review of Cisco Terraform providers and Ansible collections, 2026-12-19

## Context

Terraform XE exposes `iosxe_save_config` and `iosxe_commit`, and provider settings `auto_commit`, `lock_release_timeout` and `reuse_connection` for NETCONF candidate use (https://github.com/CiscoDevNet/terraform-provider-iosxe/blob/main/docs/index.md). Ansible NX-OS has `nxos_rollback`, `nxos_snapshot`, `nxos_gir`. Gleipnet's plan mentions commit-confirm and rollback but not saving or draining.

## Decision

The executor workflow gains explicit, ordered steps, each with a policy in the bundle (`apply_options`):
- `save`: copy running to startup after post-check passes (default on).
- NETCONF: lock, edit candidate, confirmed-commit with timeout, confirm after post-check, unlock; fall back to running only when the device lacks the candidate capability (logged).
- NX-OS: named checkpoint before apply, rollback to it on failure.
- `maintenance`: optional drain (NX-OS GIR, XR/XE graceful shutdown of routing) before apply and restore after, with a timeout.

## Consequences

- Each step is tested on fakes (fake clock for confirm timers) and in the lab tier (ADR-0037).
