# s-cfl

Independent Go implementation of the 12 S-CFL PRDs under
`/Users/Shared/product-docs/prd-core/s-cfl`.

S-CFL owns the L1 State layer: runtime lifecycle, feedback direction,
controllability, L2 resource/goal/constitution engineering, bidirectional
L2↔L1↔L0 message shaping, and contradiction routing.

## Properties

- Go stdlib only (`go.mod` has an empty `require` block).
- One command per CFL under `cmd/<binary-name>`.
- Input: JSON on stdin.
- Output: deterministic JSON on stdout.
- Exit code: `0` for `pass` / `warn`, `1` for `fail`, `2` for `n/a` / `needs-human`.
- Validators are by-value and side-effect-free except `l1-s-runtime-orchestrator-cfl`,
  which persists a runtime state JSON file as required by its PRD.

## Commands

| Command | PRD responsibility |
|---|---|
| `l1-s-runtime-orchestrator-cfl` | runtime start/status/stop state snapshot |
| `l1-s-state-machine-cfl` | JSON-defined transition table validation |
| `l1-s-feedback-direction-cfl` | positive/negative/neutral/diverging trend analysis |
| `l1-s-controllability-cfl` | controllability score and intervention strategy |
| `l1-s-lifecycle-death-cfl` | alive/dead/stopped lifecycle decision |
| `l1-s-resource-policy-cfl` | budget remaining ratio and stop/warn/continue action |
| `l1-s-goal-decompose-cfl` | deterministic L2 goal → L1 CFL task chain rules |
| `l1-s-constitution-check-cfl` | hard constitution predicate checklist |
| `l1-s-top-down-cfl` | L2 event → dispatch message plan |
| `l1-s-bottom-up-cfl` | L0/L1 feedback aggregation for L2 |
| `l1-s-contradiction-detect-cfl` | cross-layer contradiction detection |
| `l1-s-inbox-router-cfl` | deterministic L2 Inbox entry plan and priority |

## Build all

```sh
go build ./cmd/...
# or
./scripts/build-all.sh
```

## Examples

```sh
printf '%s\n' '{"state_def":{"idle":{"start":"active"}},"current_state":"idle","event":"start"}' \
  | go run ./cmd/l1-s-state-machine-cfl

printf '%s\n' '{"pass_rate":0.9,"resource_remaining":0.8,"contradiction_count":0}' \
  | go run ./cmd/l1-s-controllability-cfl
```
