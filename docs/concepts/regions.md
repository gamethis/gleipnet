---
title: Regions
---

# Regions

Every device names a region in `target.region`, for example `us-central1`.
The field is required. Regions are how Gleipnet stays safe and keeps working
across many locations ([ADR-0004](../adr/0004-region-bound-apply-on-change.md)).

## Why regions

One file can hold the whole estate. But only a worker inside a region can
reach that region's devices. The planned design is:

- Each executor and poller knows its region when it starts.
- It acts only on devices whose `target.region` matches. It reports other
  devices as out of region and never contacts them.
- It needs nothing outside its region to work: its bundle source, its local
  state and its own devices. This is goal 2, static stability
  ([ADR-0012](../adr/0012-project-goals.md)).
- It applies a device only when the device's `resolved_sha256` changed and
  the live plan is not empty.

The executor and poller are **planned, not available**. Today, regions
affect only the validator.

## What `--region` does in the validator

`gleip validate --region R` limits per-device checks to devices in region
R. Devices in other regions:

- still appear in the report, marked `(other region)` in the table and
  `"in_scope": false` in JSON;
- get no per-device checks (layers 2, 3 and 5);
- still count for cross-device checks (layer 4). A duplicate management
  address in another region is still found.

This lets a regional pipeline check only its own devices without hiding
estate-wide conflicts.

## Try it

[Demo 03](../demos/03-multi-region.md) runs one file with two regions, with
and without `--region`.
