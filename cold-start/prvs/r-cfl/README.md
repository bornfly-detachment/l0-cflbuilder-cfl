# r-cfl

Independent Go implementation of the 10 R-CFL PRDs under
`/Users/Shared/product-docs/prd-core/r-cfl`.

R-CFL owns Relation-layer L0 checks for communication, feedback, and control
between CFLs. It does not judge content truth (V), own Pattern payloads (P), run
state machines (S), or evolve global structure (E).

## Properties

- Go stdlib only (`go.mod` has an empty `require` block).
- One command per CFL under `cmd/<binary-name>`.
- Input: JSON on stdin.
- Output: deterministic JSON on stdout.
- Exit code: `0` for `pass` / `allow`, `1` for `fail` / `deny`, `2` for `n/a` / `needs-human`.
- No network, no external files, no mutable state in v1 validators.

## Commands

| Command | PRD responsibility |
|---|---|
| `l0-r-temporal-order-cfl` | monotonic UTC unix-ms event order |
| `l0-r-hash-chain-cfl` | `prev_hash` / `self_hash` chain integrity |
| `l0-r-causal-link-cfl` | causal DAG, missing parents, cycles, ts inversion |
| `l0-r-append-only-gate-cfl` | stateless append gate for new log events |
| `l0-r-spatial-embed-cfl` | L0/L1/L2 spatial embedding access check |
| `l0-r-derivation-link-cfl` | deterministic multi-step derivation replay |
| `l0-r-protocol-validate-cfl` | HTTP / JSON / JSONL / CFL stdin JSON protocol checks |
| `l0-r-schema-consistency-cfl` | cross-CFL schema drift and producer/consumer compatibility |
| `l0-r-deterministic-tag-cfl` | deterministic / nondeterministic / statistical relation tag |
| `l0-r-statistical-law-cfl` | mean, Pearson, and frequency statistical-law checks |

## Build all

```sh
go build ./cmd/...
# or
./scripts/build-all.sh
```

## Run examples

```sh
printf '%s\n' '{"events":[{"id":"a","ts":1},{"id":"b","ts":2}]}' \
  | go run ./cmd/l0-r-temporal-order-cfl

printf '%s\n' '{"relation_kind":"derivation","source":"binary-exec","operator":"sha256"}' \
  | go run ./cmd/l0-r-deterministic-tag-cfl
```
