# ciscoctl agents

Specialists that only make sense in this repo. Generic work (test authoring,
fresh-eyes review, release) uses the org-level workers (`tester`, `reviewer`,
`release-engineer`); they read [CLAUDE.md](../CLAUDE.md) on arrival.

| Agent | Does | Model / effort | Why |
| --- | --- | --- | --- |
| [`driver-engineer`](../.claude/agents/driver-engineer.md) | One device transport driver end to end: driver, fake device, conformance suite, idempotency | opus / high | Protocol semantics, rollback and race windows; a wrong turn touches a real device later |
| [`rule-author`](../.claude/agents/rule-author.md) | Adds or changes one validator rule with its code, cases and fixtures | sonnet / high | Bounded by an existing rule framework and test helpers |
| [`model-profile-curator`](../.claude/agents/model-profile-curator.md) | Verifies one model profile against Cisco datasheets and cites them | opus / medium | Reading datasheets and release notes needs judgment; editing YAML does not |
| [`safety-auditor`](../.claude/agents/safety-auditor.md) | Read-only audit of the safety promises: secrets, TLS, drift guard, read-only poller, region filter | opus / high | Its value is finding what the author missed |

Every agent runs Go only through `scripts/wsl.sh` (ADR-0008), runs gates in the
foreground, and never commits or pushes unless the owner asked in the session.
