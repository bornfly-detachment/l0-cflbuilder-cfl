# Scope

This project implements v1 of the 25 Value CFL PRDs as standalone Go commands.

Defaults chosen for unresolved PRD questions:

- Predicate language: `simple` stdlib implementation, no CEL.
- Schema language: `simple-fields` plus deterministic subsets of `pattern-schema-v4` and `json-schema-draft-07`.
- Hash algorithms: `sha256` and `sha512`; `blake2b` returns `n/a` because stdlib does not provide it.
- Statistical tests: stdlib math approximations.
- HITL notification: file-backed inbox only.
- Multiclass aggregation default: `macro`; binary mode remains available explicitly.
- Hash output format: `sha256:<hex>` / `sha512:<hex>`.

Stateful L1/L2/meta CFLs accept optional `state_path` fields even when the PRD did not spell them out; this keeps v1 executable without daemons while preserving stdin/stdout operation.
