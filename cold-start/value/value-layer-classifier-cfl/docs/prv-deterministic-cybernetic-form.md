# PRV decomposition of value-layer-classifier-cfl

Date: 2026-05-19
Runtime: `value-layer-classifier-cfl`
Scope: current three-layer L0/L1/L2 information classifier

## 1. What P/R/V exists inside this CFL

### P — Pattern substrate

Implemented Pattern sources:

- Whole input Pattern: `input_pattern`.
- Per-segment Patterns: `segments[].pattern`.
- Each Pattern is constructed through `p-cfl encode`, then decoded back into the UI/API trace.
- Direct browser/API text is encoded as:

```json
"from": {"type":"human"}
```

- The classifier identity is not `from`; it is metadata:

```json
"metadata": {
  "constructed_by": "value-layer-classifier-cfl",
  "origin": "human",
  "qualification": "candidate"
}
```

Pattern fields now exposed:

```text
from / when / where / what / metadata / content_hash / prev_hash / record_hash
```

Meaning: the input is no longer a naked string. It becomes immutable evidence with source, time, location, body, metadata, and hash-chain position.

### R — Relation graph

Implemented Relation edges:

| Relation kind | Meaning |
|---|---|
| `contains_segment` | input Pattern contains segment Pattern |
| `temporal_order` | segment i precedes segment i+1 in the original input |
| `deterministic_candidate` | segment has deterministic L0 verification shape |
| `l1_falsifiable_relation` | segment has externally falsifiable factual/metric/statistical shape |
| `l2_blocker_relation` | segment has subjective / imperative / aesthetic blocker |
| `unresolved_relation` | no strong L0/L1 relation was found |

Current limitation: these relations are produced by a local Relation adapter, not by a standalone `r-cfl` binary. The shape is correct enough for MVP traceability, but not yet fully R-CFL-owned.

### V — Value裁决

Implemented Value decisions:

| Verdict | Condition |
|---|---|
| `L0` | deterministic/executable proof: arithmetic equality, boolean, hash shape, JSON syntax |
| `L1` | externally falsifiable factual/metric/statistical relation |
| `L2` | subjective/imperative/aesthetic blocker or insufficient L0/L1 evidence |

Important semantics:

- `rule_strength` is not probability.
- L0 can be `verified` or `refuted`, but still L0 because the class is deterministic.
- L1 is not truth; it is “can be checked by external practice/data”.
- L2 is not “bad”; it is “not eligible for deterministic/empirical treatment without additional constitution/value definition”.

## 2. The deterministic cybernetic form extracted

The CFL currently implements a deterministic **information-layer boundary gate**:

```text
Human input
  ↓  P: encode as immutable Pattern(s)
Pattern substrate
  ↓  R: build segment/order/semantic candidate relations
Relation graph
  ↓  V: decide layer boundary
Layer verdict
  ↓
Route/action:
  L0 -> executable deterministic check / direct L0 tool path
  L1 -> empirical/factual verification path
  L2 -> subjective/constitution/inbox path
  ↓
Feedback correction -> feedback.jsonl + Chronicle -> future rule/Value update
```

This is a small closed loop:

```text
Sensor      = P: Pattern construction from human input
Comparator  = R: relation extraction against layer criteria
Controller  = V: layer gate / boundary裁决
Actuator    = route to L0/L1/L2 handling path
Memory      = Pattern store + feedback.jsonl + Chronicle
Feedback    = human correction / mismatch record
```

So the deterministic control form is not “classifier as model”. It is:

```text
Pattern-grounded boundary controller
```

It controls whether information is allowed to enter:

- L0 deterministic execution,
- L1 empirical/factual verification,
- or L2 subjective/constitutional handling.

## 3. What this CFL proves

This CFL proves a minimal PRV control skeleton:

1. **P first**: no naked text judgement.
2. **R second**: all segment decisions attach to PatternRef relations.
3. **V last**: final layer labels are Value decisions over Pattern + Relation evidence.
4. **Feedback preserved**: wrong decisions are stored as future training/rule material, not discarded.

## 4. What is still missing for a mature cybernetic CFL

### Missing P maturity

- Segment Patterns are currently independently encoded with `parent_pattern_ref` metadata.
- A stricter P form may require `derive(parent_ref, new_content, modify_type=structuring)` for segment extraction so the child Patterns are formally derived, not just linked by metadata.
- Large memory/file/project inputs should enter through P as already-defined Pattern source/where/metadata, not through Value-side scope invention.

### Missing R maturity

- Relation graph is local code, not standalone R-CFL execution.
- No durable relation store yet.
- No cross-Pattern historical relation retrieval yet.

### Missing V maturity

- Current V rules are hand-authored boundary rules.
- There is no task-specific constitution-loaded Value yet.
- There is no calibrated evaluation corpus; `rule_strength` is rule strength only.

### Missing S maturity

- The CFL is not yet a long-running self-controlled State runtime.
- No supervisor-owned heartbeat/restart/evolution loop yet.
- Chronicle is written/read as file evidence, but not yet actively injected into every decision cycle.

## 5. Control-law candidate

A concise deterministic control law for this CFL:

```text
For each input Pattern P_i and segment Pattern P_s:

1. If P_s has deterministic executable relation R_d, classify L0.
2. Else if P_s has L2 blocker relation R_b, classify L2.
3. Else if P_s has falsifiable empirical/factual relation R_f, classify L1.
4. Else classify L2 and preserve mismatch feedback if corrected.
```

Priority matters:

```text
L0 deterministic proof > L2 blocker > L1 falsifiability > L2 default
```

This priority is a control boundary: it prevents subjective/imperative language from being accidentally upgraded into L1 merely because it contains a metric-looking phrase.

## 6. Current evidence snapshot

Latest verification artifact:

`verification/2026-05-19-prv-decomposition-summary.json`

Observed runtime result for:

```text
我是人，我是碳基生命。把 src/foo.go 拆开。GoFiber 性能比 Echo 好。2+2=4。
```

Layer output:

```text
L1, L2, L1, L0
```

Relation kinds:

```text
contains_segment
l1_falsifiable_relation
l2_blocker_relation
deterministic_candidate
temporal_order
```

This is the current deterministic cybernetic shape of the CFL.


## 7. Actuator and qualification extension

The PRV boundary is not sufficient unless the CFL also knows what it can drive and how to test static model APIs before letting them act inside the boundary.

See:

- `docs/cfl-actuator-and-model-qualification.md`
- `corpus/model-api-qualification-cases.jsonl`

These define the actuator surface, self-modification invariants, external communication rules, and historical cases that qualify or disqualify a model API as a usable static resource for this CFL.
