# PRD Coverage

Source PRDs: `/Users/Shared/product-docs/prd-core/r-cfl/*.md`.

## ① Spacetime relation CFLs

- `l0-r-temporal-order-cfl`: strict/non-strict monotonic scan, tolerance window,
  complete `backdate` / `duplicate_ts` violations.
- `l0-r-hash-chain-cfl`: configurable hash/prev keys, genesis empty mode,
  `prev_mismatch` and `self_hash_wrong` details.
- `l0-r-causal-link-cfl`: deterministic Kahn topological order with lexical
  tiebreak, missing-parent/self-parent/cycle/ts-inversion violations.
- `l0-r-append-only-gate-cfl`: tail-state static gate for timestamp advance,
  previous-hash continuity, and optional duplicate-id detection.
- `l0-r-spatial-embed-cfl`: subject/object from→L inference and L0/L1/L2
  no-upward-read matrix with unknown-level deny.

## ② Objective-law relation CFLs

- `l0-r-derivation-link-cfl`: replay and compare hard-coded deterministic
  operators: sha256, sha512, base64 encode/decode, JSON canonicalize.
- `l0-r-protocol-validate-cfl`: protocol checks for `http`, `json`, `jsonl`, and
  `cfl-stdin-json`, plus caller-specified required fields.
- `l0-r-schema-consistency-cfl`: same-name field drift and producer-field
  superset compatibility against consumer required fields.
- `l0-r-deterministic-tag-cfl`: source-priority and operator rule table returning
  deterministic, nondeterministic, statistical, or unknown.
- `l0-r-statistical-law-cfl`: mean convergence, Pearson correlation, and
  frequency-distribution max-deviation checks.

## Verification mapping

`internal/cfl/relation_test.go` covers at least one pass/fail path for all ten
CFLs plus a CLI JSON smoke test. Build/vet commands validate all command entry
points remain stdlib-only and compile independently.
