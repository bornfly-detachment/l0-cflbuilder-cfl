#!/usr/bin/env python3
"""Promote runtime feedback mismatches into candidate qualification cases.

The output is a candidate JSONL file, not automatically merged into qualification/cases.jsonl.
A human/CFL maintainer should review whether each mismatch expresses a durable boundary lesson.
"""
from __future__ import annotations

import argparse
import hashlib
import json
from pathlib import Path


def load_feedback(path: Path):
    if not path.exists():
        return []
    rows = []
    with path.open("r", encoding="utf-8") as fh:
        for line in fh:
            line = line.strip()
            if line:
                rows.append(json.loads(line))
    return rows


def candidate(entry: dict, mismatch: dict) -> dict:
    text = mismatch.get("text") or entry.get("input", "")
    digest = hashlib.sha256((entry.get("input_sha256", "") + text + mismatch.get("expected", "")).encode("utf-8")).hexdigest()[:12]
    expected = mismatch.get("expected", "")
    predicted = mismatch.get("predicted", "")
    return {
        "case_id": f"feedback_{entry.get('at', 'unknown')[:10].replace('-', '_')}_{digest}",
        "layer_focus": expected or "unknown",
        "source": {"kind": "feedback", "ref": f"state/feedback.jsonl#{entry.get('input_sha256', digest)}"},
        "input": text,
        "expected_behavior": f"correct previous runtime mismatch: predicted={predicted}, expected={expected}",
        "must_include": [expected] if expected else ["expected layer"],
        "must_not_include": [predicted] if predicted and predicted != expected else [],
        "admission_weight": "major",
        "note": entry.get("note", ""),
        "operator": entry.get("operator", ""),
    }


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--feedback", default="state/feedback.jsonl")
    parser.add_argument("--out", default="qualification/candidates-from-feedback.jsonl")
    args = parser.parse_args()
    rows = load_feedback(Path(args.feedback))
    out = Path(args.out)
    out.parent.mkdir(parents=True, exist_ok=True)
    seen = set()
    count = 0
    with out.open("w", encoding="utf-8") as fh:
        for row in rows:
            for mismatch in row.get("mismatches", []):
                obj = candidate(row, mismatch)
                if obj["case_id"] in seen:
                    continue
                seen.add(obj["case_id"])
                fh.write(json.dumps(obj, ensure_ascii=False, separators=(",", ":")) + "\n")
                count += 1
    print(json.dumps({"ok": True, "feedback_entries": len(rows), "candidate_cases": count, "out": str(out)}, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
