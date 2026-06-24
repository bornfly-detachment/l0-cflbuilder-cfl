# Scope

`s-cfl` implements the S-L1 MVP from the 2026-05-17 S-CFL PRD set.

## In scope

- Runtime state snapshotting for `start` / `status` / `stop`.
- Stateless state-machine transition lookup.
- Feedback direction and controllability formulas.
- Lifecycle death/stopped/alive threshold checks.
- Resource policy, goal decomposition, and constitution checklist engineering.
- Top-down dispatch-plan generation and bottom-up feedback aggregation.
- Cross-layer contradiction detection and L2 Inbox routing plans.

## Out of scope

- Actually launching and supervising long-running P/R/V subprocesses.
- Atomic multi-writer coordination.
- Actual queue/inbox writes for top-down or inbox-router outputs.
- Real LLM goal decomposition.
- Full permission policy, schema validation, statistical correlation, or E-layer
  archive/restart behavior.

## v1 choices for PRD open questions

- Runtime orchestrator persists `runtime_id.state.json` under `state_dir` or
  `.s-cfl-state/`, but does not spawn real child processes; CFL refs receive
  deterministic `active` / `paused` status snapshots.
- Feedback direction uses linear regression over the most recent window and
  marks alternating high-variance feedback as `diverging`.
- Controllability uses the PRD default weights: pass rate 0.5, resource 0.3,
  contradiction 0.2.
- Goal decomposition is a hard-coded four-kind rule table: verify, transform,
  audit, compose.
- Constitution rules use a small predicate DSL compatible with the value CFL
  binary-check semantics for equality, comparison, boolean AND/OR, and `action.*`
  field paths.
- Top-down and Inbox CFLs only emit plans; callers perform actual persistence.
- Contradiction detection exposes the three PRD v1 kinds and deterministic
  main-before-secondary ordering.
