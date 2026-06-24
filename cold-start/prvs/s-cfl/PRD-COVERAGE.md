# PRD Coverage

Source PRDs: `/Users/Shared/product-docs/prd-core/s-cfl/*.md`.

## A. Runtime orchestration

- `l1-s-runtime-orchestrator-cfl`: implements `start`, `status`, and `stop`,
  deterministic CFL status snapshots, and runtime state file persistence.
- `l1-s-state-machine-cfl`: implements `state_def[current_state][event]` lookup,
  legal transition output, and rejected transition reasons.

## B. Directionality and feedback monitoring

- `l1-s-feedback-direction-cfl`: pass/fail rates, recent-window slope,
  insufficient-data `n/a`, and positive/negative/neutral/diverging labels.
- `l1-s-controllability-cfl`: weighted controllability score with strategy ladder:
  continue → slow_down → retry → escalate_inbox → trigger_evolution.
- `l1-s-lifecycle-death-cfl`: resource exhaustion, fail streak, negative feedback,
  goal completed, and goal abandoned decisions.

## C. L2 trio engineering

- `l1-s-resource-policy-cfl`: budget/consumed arithmetic, warning threshold, stop
  action, remaining ratio.
- `l1-s-goal-decompose-cfl`: deterministic task chains for verify, transform,
  audit, and compose goals; missing/unknown rules fail.
- `l1-s-constitution-check-cfl`: predicate checklist, critical/warning ordering,
  block and route_to_inbox action aggregation.

## D. Bidirectional communication

- `l1-s-top-down-cfl`: deterministic message id and event-kind/target-layer
  dispatch plan.
- `l1-s-bottom-up-cfl`: pass/fail/n-a counts, metric average, deterministic Top-N
  error buckets.

## E. Contradiction handling

- `l1-s-contradiction-detect-cfl`: L2-vs-L0 physical, L2-vs-L1 rule, and L1 task
  resource conflict detection.
- `l1-s-inbox-router-cfl`: deterministic entry id, L2 Inbox path suggestion, and
  severity/kind priority table.

## Verification mapping

`internal/cfl/state_test.go` covers all 12 CFLs plus a CLI JSON smoke test.
Build, vet, and module-list checks prove all command entry points compile with
stdlib only.
