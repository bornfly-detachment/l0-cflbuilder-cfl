# PRD Coverage

Source PRDs: `/Users/Shared/product-docs/prd-core/v-cfl` (25 PRDs + `INDEX.md`).

This module implements one command per PRD:

## V-L0

- `cmd/l0-v-correctness-ratio-cfl`: accuracy/recall/precision/F1 with binary and multiclass aggregation.
- `cmd/l0-v-consumption-cfl`: counter/timer/resource delta, rate, budget ratio.
- `cmd/l0-v-binary-cfl`: stdlib `simple` predicate evaluator (`&&`, `||`, comparisons, `exists`, `contains`).
- `cmd/l0-v-cost-benefit-cfl`: total ROI, marginal slope, breakeven.
- `cmd/l0-v-test-execution-cfl`: result/function/effect/extreme test execution.
- `cmd/l0-v-format-cfl`: JSON format validation with simple-fields and deterministic schema subsets.
- `cmd/l0-v-hash-cfl`: sha256/sha512 compute and verify.
- `cmd/l0-v-signature-cfl`: Ed25519 keygen/sign/verify.

## V-L1

- `cmd/l1-v-budget-cfl`: file-backed allocate/consume/check/reset budget state.
- `cmd/l1-v-perceiver-cfl`: JSONL/JSON-array event projection to observations.
- `cmd/l1-v-evaluator-cfl`: predicate-rule scoring with aggregate distribution.
- `cmd/l1-v-deviation-cfl`: feedback/local-global/homeostasis/threshold deviation.
- `cmd/l1-v-rw-info-cfl`: entropy/KL/MI/info gain.
- `cmd/l1-v-rw-align-cfl`: cosine/tag-overlap/weighted-match alignment.
- `cmd/l1-v-rw-rank-cfl`: single/multi-criteria and Pareto ranking.
- `cmd/l1-v-rw-relevance-cfl`: keyword overlap, exact match, TF-IDF, BM25.
- `cmd/l1-v-rw-optimality-cfl`: regret/gap/relative efficiency.
- `cmd/l1-v-rw-constitution-cfl`: soft constitution compliance reward.
- `cmd/l1-v-rw-opportunity-cfl`: opportunity cost and regret ratio.

## V-L2

- `cmd/l2-v-empirical-test-cfl`: AB/extreme/generalization empirical checks.
- `cmd/l2-v-constitution-cfl`: hard constitution block / needs-human gate.
- `cmd/l2-v-identity-dynamic-cfl`: dynamic identity consistency/anomaly heuristic.
- `cmd/l2-v-human-validate-cfl`: file-backed HITL submit/query/respond inbox.

## V-cfl

- `cmd/cfl-v-reference-data-cfl`: deterministic reference data get/list/rotate/generate.
- `cmd/cfl-v-independence-audit-cfl`: neutrality, anti-infiltration, and kernel-direct audit harness.

## v1 decisions for PRD open questions

- Go/stdib-only, no third-party dependencies.
- `simple` predicate language instead of CEL.
- JSON schema support is a deterministic v1 subset, not full draft-07.
- Hash algorithms are limited to stdlib (`sha256`, `sha512`); `blake2b` returns `n/a`.
- Statistical routines use stdlib approximations.
- HITL notification is file-only.
- Multiclass metric default is `macro`; binary remains explicit.
- Hash strings include algorithm prefix (`sha256:<hex>`).
