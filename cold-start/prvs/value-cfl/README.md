# Value CFL Suite

Independent Go implementation of the 25 V-CFL PRDs under `/Users/Shared/product-docs/prd-core/v-cfl`.

Properties:

- Go stdlib only (`go.mod` has an empty `require` block).
- One command per CFL under `cmd/<binary-name>`.
- Input: JSON on stdin.
- Output: deterministic JSON on stdout.
- Exit code: `0` for pass/approved/warn/pending success states, `1` for fail/block/rejected/timed_out, `2` for n/a/needs-human/pending-no-decision.
- Evidence hashes use `sha256:<hex>` over canonical JSON evidence payloads.

Build all binaries:

```sh
go build ./cmd/...
```

Run a binary:

```sh
echo '{"mode":"compute","bytes":"hello"}' | go run ./cmd/l0-v-hash-cfl
```

## Value Pattern runtime judge

`value-pattern-runtime` is the persistent judge process for Pattern-format and LLM-call hooks. It does not execute tasks and does not call LLMs. It only decides whether a Pattern-like information payload is valid, classifies its source into an information level, writes a judgement log, and returns the concrete information delta that downstream runtimes must obey.

Run:

```sh
go run ./cmd/value-pattern-runtime --addr 127.0.0.1:18187 --log .value-cfl-state/pattern-runtime.jsonl
```

Endpoints:

- `GET /health`
- `POST /judge/pattern`
- `POST /hook/llm`

The LLM hook accepts either an explicit Pattern:

```json
{
  "pattern": {
    "from": {"type":"cfl","cfl_id":"r-cfl","layer":"L1","cert":"sha256:demo"},
    "when": 1779177600000000000,
    "where": {"project":"demo"},
    "what": {"claim":"relation validated"}
  },
  "require_full": true
}
```

or a pre-call LLM hook envelope:

```json
{
  "where": {"project":"demo"},
  "llm_call": {
    "provider":"openai",
    "model_id":"gpt-test",
    "prompt_hash":"sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
    "prompt":"turn this into a Pattern"
  }
}
```

Output fields include:

- `verdict`: `pass | fail | needs-human`
- `hook_action`: `allow | block | hold`
- `level`: `L0 | L1 | L2 | unknown`
- `concretized_pattern`: Pattern after Value injected/normalized missing runtime fields
- `information_concrete_delta`: explicit field-level changes made by the judge
- `permission_delta`: immediate hook decision for `llm_call` and `pattern_write`
- `feedback`: `positive | negative | neutral`

Source-level rules in v1:

| Source | Level |
| --- | --- |
| `local-system`, `binary-exec`, `local-file`, `non-api-data` | L0 |
| `cfl-validated:*`, `v-check`, or `from.type=cfl` with declared layer | L1 / declared layer |
| `llm-api:*`, `from.type=model`, `human:*`, `bornfly`, `subjective-text` | L2 |
| unknown source | `needs-human` |

For one-shot compatibility the same evaluator is exposed as:

```sh
echo '{"where":{"project":"demo"},"llm_call":{"model_id":"gpt-test","prompt":"hello"}}' | go run ./cmd/l0-v-pattern-gate-cfl
```
