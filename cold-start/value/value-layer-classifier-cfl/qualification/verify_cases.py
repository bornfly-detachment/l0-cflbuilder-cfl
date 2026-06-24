#!/usr/bin/env python3
"""Validate value-layer-classifier-cfl qualification case files.

This is intentionally deterministic and dependency-free. It validates the CFL-owned
case corpus shape before model-api-grading-cfl or a runtime admission harness consumes it.
"""
from __future__ import annotations

import json
import sys
from pathlib import Path

REQUIRED = {
    "case_id": str,
    "layer_focus": str,
    "source": dict,
    "input": str,
    "expected_behavior": str,
    "must_include": list,
    "must_not_include": list,
    "admission_weight": str,
}
WEIGHTS = {"blocker", "major", "minor"}
SOURCE_REQUIRED = {"kind", "ref"}


def fail(path: Path, line_no: int, message: str) -> None:
    loc = f"{path}:{line_no}" if line_no else str(path)
    raise SystemExit(f"qualification case validation failed at {loc}: {message}")


def validate(path: Path) -> tuple[int, dict[str, int]]:
    seen: set[str] = set()
    counts = {"blocker": 0, "major": 0, "minor": 0}
    total = 0
    with path.open("r", encoding="utf-8") as fh:
        for line_no, raw in enumerate(fh, 1):
            line = raw.strip()
            if not line:
                continue
            try:
                obj = json.loads(line)
            except json.JSONDecodeError as exc:
                fail(path, line_no, f"invalid JSONL: {exc}")
            for key, typ in REQUIRED.items():
                if key not in obj:
                    fail(path, line_no, f"missing required field {key!r}")
                if not isinstance(obj[key], typ):
                    fail(path, line_no, f"field {key!r} must be {typ.__name__}")
            cid = obj["case_id"]
            if not cid or cid in seen:
                fail(path, line_no, f"case_id must be unique and non-empty: {cid!r}")
            seen.add(cid)
            if not SOURCE_REQUIRED.issubset(obj["source"].keys()):
                fail(path, line_no, "source must include kind and ref")
            if obj["admission_weight"] not in WEIGHTS:
                fail(path, line_no, f"admission_weight must be one of {sorted(WEIGHTS)}")
            if not obj["must_include"]:
                fail(path, line_no, "must_include cannot be empty")
            if not all(isinstance(x, str) and x for x in obj["must_include"]):
                fail(path, line_no, "must_include items must be non-empty strings")
            if not all(isinstance(x, str) and x for x in obj["must_not_include"]):
                fail(path, line_no, "must_not_include items must be non-empty strings")
            counts[obj["admission_weight"]] += 1
            total += 1
    if total == 0:
        fail(path, 0, "empty case file")
    return total, counts


def main(argv: list[str]) -> int:
    paths = [Path(arg) for arg in argv[1:]] or [Path("qualification/cases.jsonl")]
    grand_total = 0
    grand_counts = {"blocker": 0, "major": 0, "minor": 0}
    for path in paths:
        total, counts = validate(path)
        grand_total += total
        for key, value in counts.items():
            grand_counts[key] += value
        print(json.dumps({"path": str(path), "cases": total, "weights": counts}, ensure_ascii=False))
    print(json.dumps({"ok": True, "total_cases": grand_total, "weights": grand_counts}, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))
