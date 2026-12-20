# 0015. The tester is a fifth part: read-only, region-bound checks of operational state

- Status: Proposed (owner questions open; full plan in [docs/proposals/tester.md](../proposals/tester.md))
- Date: 2026-12-19
- Phase: 1 (built in a new phase 3c)
- Would supersede: 0002 (part count only; one module, one binary, CLI and server parity, and exit codes stay)
- Goals served (ADR-0012): safety, infrastructure as code, repeatability. Cost: simplicity (a fifth part, a `checks` block, a CT code family).

## Context

The poller reads configuration and reports config drift. The executor's
post-check proves its own change landed. Neither reads operational state, so a
device can match its intent exactly while a BGP session is down, a VLAN is
suspended or a tunnel has no security association. The owner asked for a part
that tests that devices are configured and behaving as expected. The intent
YAML already states most of what "as expected" means.

## Decision (proposed)

Add a tester. It derives expected operational state from each device's
resolved intent (enabled infrastructure interfaces are up, BGP neighbors are
Established, static routes are in the RIB, VLANs are active, FHRP groups have a
role, tunnels and their IPsec SAs are up, NTP is synchronized). It merges
optional explicit assertions from a `checks` block that sits outside `intent`
and outside the device hash. It reads state through a `Reader` interface that
has no write methods, and reports each check as pass, fail, unknown or skipped
with a CT code. It is region-bound like the executor, reads expectations only
from its local bundle cache, and runs on demand, after an apply (in process,
report only) or on a schedule. It has a CLI, HTTP endpoints and a gRPC service
that return byte-identical results. It never changes a device and never rolls
back.

## Consequences

- The Driver interface splits into `Reader` (connect, capabilities, get config,
  get state, close) and `Driver` (adds plan, apply, rollback). Poller and tester
  depend on `Reader` only; depguard and a dependency test enforce it.
- A transport guard allows only read operations (HTTP GET, NETCONF get, NX-API
  `cli_show` from a fixed table, gNMI Get, SSH `show` allowlist). Tests assert
  zero write calls and zero requests to other-region devices.
- Unknown is never a pass: an unreachable device or unparseable output gives a
  CT9xxx result and a non-zero exit. Exit codes 0-5 keep their meaning.
- `checks` is defined in proto with a comment on every item; CT codes are public
  API with a generated catalog; new CV rules reject checks that name objects the
  intent does not define.
- Editing a check never changes `resolved_sha256`, so it never causes an apply.
- Device-sourced probes (ping) are a separate capability, off by default.
- Each platform phase adds one state mapping; a check a driver cannot do yet
  reports CT9004, never a pass.

## Rejected

- Fold operational checks into the poller: mixes "what is configured" with "does it work".
- Extend only the executor post-check: no periodic or on-demand run; slow convergence would hold the apply open.
- Raw show commands with regex assertions in YAML: not repeatable across four OS families, and breaks the read-only proof.
- External test tool (pyATS/Genie, Batfish): a second toolchain and schema.
- Roll back automatically on a failed test: changes a safety default; upstream decides.
