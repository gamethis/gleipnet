# 0012. Project goals decide trade-offs

- Status: Accepted
- Date: 2026-12-19
- Phase: 1

## Context

The owner stated the goal of the repo: safety, static stability, infrastructure
as code, repeatability, and a simpler way to manage network devices than other
infrastructure-as-code methods. It drives toward a simple way to build and
manage enterprise-grade hardware at scale, for large interconnected distributed
networks that join devices across 1 to thousands of locations in diverse
geographic areas.

## Decision

Every design choice is judged against these goals, in this order when they
conflict:

1. **Safety.** Never harm a running network or leak a credential. Block on
   doubt (drift, missing baseline, unknown schema); verify TLS; roll back on a
   failed post-check.
2. **Static stability.** Each executor and poller keeps working when anything
   outside its region is down: it needs only its bundle source, its local state
   and its own devices. No runtime call to a central service on the apply path.
3. **Infrastructure as code.** The YAML is the source of truth. Every change is
   a reviewed file; every device state can be captured back into a file.
4. **Repeatability.** Same input, same result: canonical hashes, idempotent
   apply (second run changes nothing), byte-identical CLI and server output,
   pinned tools, static binaries.
5. **Simplicity.** One file format, one binary, one schema across four OS
   families. An operator writes intent, not vendor commands or templates. A
   feature that needs a new concept must remove more complexity than it adds.
6. **Scale.** The same model works for 1 device and for thousands across
   thousands of sites: groups for shared config, region-bound workers, per-site
   rate limits, only changed devices touched.

## Consequences

- Reviews and ADRs cite which goal a choice serves and which it costs.
- Safety and static stability are tested properties, not claims (see ADR-0004,
  ADR-0005, ADR-0006).
- A feature that is convenient but breaks repeatability (e.g. raw CLI) stays an
  escape hatch with a warning (CV2011), never the main path.

## Rejected

- Ranking simplicity or scale above safety: a simple tool that can break a
  thousand sites at once is the failure this repo exists to prevent.
