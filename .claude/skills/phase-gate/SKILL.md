---
name: phase-gate
description: Close a Gleipnet build phase — run the full gate in WSL, audit safety, and write the tested / not-tested report, then stop for the owner's go-ahead. Use when a phase's code is written, or when asked whether a phase is done.
---

# Closing a phase

The plan builds Gleipnet in phases (0-10). A phase is done only when all of
this is true, and the next phase never starts without the owner's go-ahead.

## Steps

1. **Gate.** Run `go tool -modfile=tools/go.mod task ci` through the `wsl-go`
   skill, as one command, in the background, and read the whole log. Every step
   must pass: fmt:check, modules:check, mod:tidy:check, vet, lint, vuln, apidiff, test:all (includes
   test:acceptance), test:version, test:race,
   cover:check (>= 95%), build:full, build:check-static. A step you skipped or ran
   separately is reported as such, never as "passed".
2. **Safety.** For phases touching drivers, workflow, executor, poller or
   logging, spawn `safety-auditor` and include its findings.
3. **ADRs.** Any decision from the "write an ADR when" list in
   `docs/adr/README.md` made during the phase has an ADR. A plan deviation is a
   decision.
4. **Report** to the owner, in this order:
   - What was built (one line per part).
   - **Tested**: each check and its result, with numbers (coverage %, fuzz time, cases).
   - **Acceptance**: the `TestCatalogComplete` line (cases implemented / planned), and each case ID for this phase with its result. Every case at or below this phase must be implemented; raise `current_phase` in the catalog when the phase closes.
   - **Not tested**: each thing and why (no real devices, no bucket, Smart App
     Control, unverified profiles). Silence reads as "tested".
   - **Plan deviations**, each with its ADR number.
   - **Installed / changed on the machine**, each with its undo command.
   - Commit state (nothing is committed unless the owner asked).
5. **Stop.** Ask for the go-ahead on the next phase. Do not start it.

## Never

- Call the gate green from separate partial runs.
- Lower the coverage gate or add to `.coverignore` to pass. Only generated code and `main.go` / `testutil` are excluded.
- Commit or push to finish the phase.
