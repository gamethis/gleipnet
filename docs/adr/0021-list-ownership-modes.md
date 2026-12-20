# 0021. List ownership: merge, replace, full, and explicit removal

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 1 (rework)
- Goals served (ADR-0012): safety, repeatability
- Source: parity review of Cisco Terraform providers and Ansible collections, 2026-12-19

## Context

Today a list is `managed: merge` (touch listed items only) or `managed: full`
(device equals the list; unlisted items are deleted), and `intent.scope: full`
makes the whole device equal the file. Ansible resource modules offer more:
`merged`, `replaced` (each listed item is owned whole; siblings untouched),
`overridden` (= our `full`), `deleted` (remove named items). Terraform providers
have per-resource `delete_mode: all|attributes`: own a whole container, or only
the leaves you set. Without these, brownfield rollout across many sites forces
either partial edits that leave stale sub-options, or `full`, which deletes
unknown siblings.

## Decision

- Add `managed: replace` for keyed lists: each listed item becomes exactly as written (unset attributes removed), unlisted items stay.
- Add a per-item `absent: true` tombstone: removes that one item, even under `merge`. Removal by omission happens only under `full`.
- Containers (non-list sections) get `own: leaves|all`: `leaves` (default) changes only fields set in the file; `all` makes the section equal the file.
- Validator: CV rule for `absent` combined with other attributes; warning when `full` or `own: all` targets a management-access section (extends CV2010).

## Consequences

- Planner and drift guard compute removals from these modes; acceptance tests cover each mode per resource (ADR-0016, ADR-0037).
- The poller emits `merge` lists by default and never tombstones.

## Rejected

- One global mode per apply (Ansible `state`): mixes intent with how it is applied; a file could not express both kept and removed items.
