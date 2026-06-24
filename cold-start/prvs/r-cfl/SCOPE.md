# Scope

`r-cfl` implements the R-L0 MVP from the 2026-05-17 R-CFL PRDs:

1. spacetime relation checks across CFL events;
2. objective-law relation checks across CFL protocols, schemas, and derivations.

## In scope

- Stateless stdin-JSON / stdout-JSON binaries.
- Deterministic validators only.
- Full violation details where the PRD asks for reproducible reasons.
- Hard-coded v1 rule tables where the PRD explicitly chooses hard-code over
  runtime configuration.

## Out of scope

- Atomic writes or multi-writer locking.
- Persistent relation graph storage.
- Content truth/value checks.
- Network calls, live HTTP requests, OAuth, provider routing, or retries.
- Full JSON Schema validation, type inference, schema evolution, regression, or
  hypothesis testing.

## v1 choices for PRD open questions

- Boolean defaults that the PRD names are represented with pointer booleans in
  Go so missing JSON can default correctly (`strict=true`, `genesis_empty=true`).
- Hash-chain `self_hash` is `sha256:` plus hex over canonical JSON with the
  configured self-hash key removed.
- Derivation replay hard-codes five operators: `sha256`, `sha512`,
  `base64-encode`, `base64-decode`, and `json-canonicalize`.
- Linked derivation chains verify each step input equals the previous actual
  output before applying that step.
- Spatial embedding uses an embedded from→L rule table synchronized with the
  PRD's L0 ≤ L1 ≤ L2 ordering; unknown levels deny.
- Statistical laws use epsilon thresholds rather than t-tests/chi-square; sample
  size below 30 returns `n/a`.
