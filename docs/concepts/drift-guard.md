---
title: Drift guard
---

# Drift guard

> **Planned, not available.** The drift guard belongs to the executor, which
> is built in phase 3. No YAML field or command for it exists yet. This page
> explains the accepted design ([ADR-0005](../adr/0005-drift-guard-blocks-by-default.md)).

## The problem

Someone may change a device by hand, for example during an outage. If an
automated apply then writes the intent over that device, the manual fix is
gone without a trace.

## The design

- After each successful apply, the executor stores the device's running
  config as its **baseline**. It normalizes the text first, so timestamps and
  counters do not count as changes.
- Before each apply, it compares the live config to the baseline. It checks a
  fast platform signal first and a full hash second. The order is: lock,
  precheck, fast check, backup, full check, plan. If the bundle is unchanged
  and the fast check shows nothing changed, the run ends `no_change` without
  taking a backup. An unchanged bundle alone never skips the check.
- If they differ, the device has **drifted**. The `on_drift` setting decides
  what happens:
  - `block` (the default): stop, and apply nothing to that device.
  - `warn`: apply, and report the drift.
  - `overwrite`: apply, and replace the manual change.
- A bundle may carry `expected_base_sha256`. The executor refuses the apply
  if the baseline does not match it.
- If a device has no baseline yet, `on_missing_baseline` decides:
  `block` (the default) or `adopt` (take the live config as the baseline).
- A baseline-accept API lets an operator adopt drift on purpose.

Blocking by default serves goal 1, safety
([ADR-0012](../adr/0012-project-goals.md)): when in doubt, do nothing.

## Exit code

A blocked apply is a failed precondition. It will use exit code 4. See
[Exit codes](exit-codes.md).
