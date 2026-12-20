---
title: Gleipnet
nav_order: 1
---

# Gleipnet

Gleipnet is a configuration layer for network devices from many vendors.
The validator covers Cisco IOS XE, NX-OS, IOS XR and classic IOS, and FRRouting
([ADR-0046](adr/0046-frr-platform.md)). Arista EOS, Juniper Junos, SONiC, Nokia
SR Linux and HPE Aruba AOS-CX are proposed next
([ADR-0019](adr/0019-multi-vendor-platform-roadmap.md)).

You describe what each device should look like in one YAML file. Gleipnet
checks that file, and later phases will publish it and apply it to devices.
You write intent, such as "VLAN 10 is called USERS". You do not write vendor
commands or templates.

## Status

Only the validator is built. It is phase 1 of the [build plan](plan.md).

The publisher, executor and poller are **planned, not available**. Pages that
describe them say so. Nothing in Gleipnet can change a device today.

| Part | What it does | Status |
| --- | --- | --- |
| Validator | Checks a multi-device config file. Go library, CLI, HTTP server and gRPC server. | Built (phase 1) |
| Publisher | Takes a config by API, validates it, and publishes a bundle. | Planned (phase 2) |
| Executor | Runs in one region. Applies bundles to that region's devices, with a drift guard. | Planned (phase 3) |
| Poller | Runs in one region, read-only. Captures device config into YAML and reports gaps. | Planned (phase 3b) |
| Tester | Runs in one region, read-only. Checks that devices behave as their intent says. | Proposed ([ADR-0015](adr/0015-tester-part.md)) |

All parts ship in one binary, `gleip`, with a CLI command and a server mode
for each ([ADR-0002](adr/0002-four-parts-one-binary.md)).

## Goals

When goals conflict, this order wins ([ADR-0012](adr/0012-project-goals.md)):

1. **Safety.** Never harm a running network or leak a credential. Block on doubt.
2. **Static stability.** A regional executor or poller keeps working when everything outside its region is down.
3. **Infrastructure as code.** The YAML file is the source of truth.
4. **Repeatability.** Same input, same result.
5. **Simplicity.** One file format, one binary, one schema.
6. **Scale.** The same model works for one device and for thousands.

## Scope

Gleipnet is the config layer only. Authorization, change tickets, approvals
and change windows belong to the application that calls Gleipnet
([ADR-0001](adr/0001-config-layer-only.md)).

Controller-managed platforms are out of scope: Cisco ACI, Meraki, Catalyst
Center, Catalyst SD-WAN in controller mode, Nexus Dashboard Fabric
Controller ([ADR-0011](adr/0011-controller-platforms-out-of-scope.md)), and
other vendors' controllers such as Juniper Mist, Aruba Central and UniFi
([ADR-0019](adr/0019-multi-vendor-platform-roadmap.md), proposed).

## Sections

- [Concepts](concepts/index.md): how Gleipnet works and why.
- [Guides](guides/index.md): how to write and check a configuration.
- [Demos](demos/index.md): runnable examples with their real output.
- [Reference](reference/index.md): glossary of every schema item and the rule catalog.
- [Acceptance tests](acceptance/index.md): how every feature and config item is tested.
- [Decisions (ADRs)](adr/README.md): every design decision and its reasons.
- [Build plan](plan.md): the original plan and the scope of each build phase.
- [Repo agents](agents.md): the specialist agents that work on this repo.
- [Contributing](CONTRIBUTING.md): rules, issues, reviews and the merge workflow.

## Quick start

Validate a file and print a table:

```sh
gleip validate -f demo/01-single-switch.yaml --output table
```

```text
DEVICE     REGION       PLATFORM  MODEL      PROFILE                         ERRORS  WARNINGS
sw-lab-01  us-central1  iosxe     C9300-48P  catalyst-9300-48p (unverified)  0       0

VALID: 1 device(s), 0 error(s), 0 warning(s)
```

The `demo/` folder sits at the repo root, next to `docs/`. See
[Demo 01](demos/01-single-switch.md) for the walk-through.
