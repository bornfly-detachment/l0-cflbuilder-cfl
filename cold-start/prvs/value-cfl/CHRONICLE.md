# value-cfl Chronicle ↔ Git ledger

- Recorded at: 2026-05-18 (Asia/Shanghai)
- GitHub repository: https://github.com/bornfly-detachment/value-cfl
- Local implementation source: /Users/Shared/codex-workspace/value
- Local Git sync clone: /Users/Shared/intelligence-resource-management/runtime/go/value-cfl
- PRD source: /Users/Shared/product-docs/prd-core/v-cfl/
- Runtime scope: Value CFL binaries, evaluator/test/human validation primitives, and pattern-level value classification.
- Provenance note: the repository had an untracked pattern-level CFL from the local sync path; this handoff commits it with the ledger so Chronicle and Git carry the same code boundary.
- Verification command: `go test ./...`

## 2026-05-18 handoff record

This record anchors the value-cfl code to its standalone GitHub repository after Claude Code-created repository setup and Codex-side local CFL implementation work. Future changes should update this ledger or add a dated Chronicle entry in the same repository.

## 2026-05-19 Value Pattern runtime judge

Added a persistent `value-pattern-runtime` so Value can act as an independent judge for Pattern-format information and LLM-call hooks. The runtime classifies source provenance into L0/L1/L2, blocks invalid Pattern payloads, emits explicit information-concretization deltas, and appends every judgement to a hash-chained log. The one-shot `l0-v-pattern-gate-cfl` command exposes the same evaluator for CFL compatibility.

## 2026-05-19 IRM shared resource relocation

Moved the local Git sync clone into the shared Intelligence Resource Management Go CFL resource pool:

```text
/Users/Shared/intelligence-resource-management/runtime/go/value-cfl
```

This path is now the canonical local runtime path for cross-project calls. The previous loose top-level `/Users/Shared/value-cfl` path should be treated as retired.
