# r-cfl Chronicle ↔ Git ledger

- Recorded at: 2026-05-18 (Asia/Shanghai)
- GitHub repository: https://github.com/bornfly-detachment/r-cfl
- Local implementation source: /Users/Shared/codex-workspace/r-cfl
- Local Git sync clone: /Users/Shared/intelligence-resource-management/runtime/go/r-cfl
- PRD source: /Users/Shared/product-docs/prd-core/r-cfl/
- Runtime scope: Relation CFL binaries and hash/protocol/message relation primitives.
- Provenance note: the repository content was cross-checked against the codex workspace CFL directory before this ledger was committed, so Chronicle and Git point to the same artifact boundary.
- Verification command: `go test ./...`

## 2026-05-18 handoff record

This record anchors the r-cfl code to its standalone GitHub repository after Claude Code-created repository setup and Codex-side local CFL implementation work. Future changes should update this ledger or add a dated Chronicle entry in the same repository.

## 2026-05-19 IRM shared resource relocation

Moved the local Git sync clone into the shared Intelligence Resource Management Go CFL resource pool:

```text
/Users/Shared/intelligence-resource-management/runtime/go/r-cfl
```

This path is now the canonical local runtime path for cross-project calls. The previous loose top-level `/Users/Shared/r-cfl` path should be treated as retired.
