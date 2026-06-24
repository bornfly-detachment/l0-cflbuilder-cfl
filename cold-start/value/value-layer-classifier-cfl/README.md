# value-layer-classifier-cfl

独立的 **Value CFL：输入信息 L0/L1/L2 分层裁决器**。

它从 `/Users/Shared/value-process-console-mvp` 复制出可运行代码后收敛为一个具体 CFL：不再尝试一次性做完整控制论控制台，只解决第一步——判断一段输入信息属于哪一层，并把失败判断积累为未来 RL / 规则迭代数据。

## 分层契约

| Layer | 判准 | 当前实现策略 |
|---|---|---|
| L0 | 确定性、可执行验证；目标 100% 准确 | 算术等式实际执行、纯数字、布尔、hash、JSON 语法验证 |
| L1 | 可证伪的经验 / 统计 / 规律 / 测量关系；规则命中目标 ≥95% | Pattern 证据（metric、number+unit、evidence marker）+ Relation 证据（comparative/statistical relation）双证据收敛 |
| L2 | 主观、命令、审美、歧义、缺少 L0/L1 高置信证据 | 安全默认桶；错判通过 feedback 进入 Chronicle |

## Pattern / Relation / LLM 的职责边界

当前顺序已经改为正统 CFL 顺序：

```text
raw input
  -> p-cfl encode(input) 得到 input PatternRef
  -> sentence split
  -> p-cfl encode(segment) 得到每个 segment PatternRef
  -> 构造 Relation graph：contains_segment / temporal_order / deterministic_candidate / l1_falsifiable_relation / l2_blocker_relation / unresolved_relation
  -> Value 只基于 PatternRef + Relation evidence + 可执行 L0 检查做最终裁决
```

- Pattern CFL：先把原始输入与片段变成不可变 Pattern。默认调用：`/Users/Shared/intelligence-resource-management/runtime/go/p-cfl/bin/p-cfl`。
- Relation CFL：在 PatternRef 之间建立上下文关系。当前是本地 Relation adapter，输出 `relations[]` 和每段 evidence；后续可替换为真实 `r-cfl` binary。
- Value CFL：唯一裁决者，输出最终 L0/L1/L2；不直接把裸文本当客观依据。
- LLM API：可选辅助，只能补 L1/L2 召回；不能把未验证文本升级成 L0。

如果 `p-cfl` 不可用，runtime 会生成 `sha256:fallback:*`，但 evidence 会明确标记 `pattern_ref_fallback`，不能伪装成真正 Pattern CFL 证据。


## Web 过程追踪 UI

浏览器里每次 `Classify + Trace` 会展示四段过程依据：

1. **Segment split**：输入被切成哪些 segment，每段对应哪个 pattern scope。
2. **Pattern construction format**：input + 每个 segment 的完整 Pattern 结构：`from / when / where / what / metadata / content_hash / prev_hash / record_hash / verdict`。
3. **Pattern Relation graph**：PatternRef 之间的 Relation 表，包含 `kind / from / to / detail / rule_strength`。
4. **Value verdicts with evidence**：每段最终 L0/L1/L2 以及 evidence 列表；第一条必须是 `Pattern CFL / pattern_construction`。

底部 `Full raw trace JSON` 保留完整机器可读过程，方便把失败样本直接变成训练/回归语料。

## 运行

```sh
cd /Users/Shared/intelligence-resource-management/runtime/go/value-layer-classifier-cfl
go build -o bin/value-layer-classifier-cfl ./cmd/value-layer-classifier-cfl
VALUE_LAYER_ADDR=127.0.0.1:18224 ./bin/value-layer-classifier-cfl
open http://127.0.0.1:18224
```

API：

```sh
curl -s -X POST http://127.0.0.1:18224/classify --data '把 src/foo.go 拆开。GoFiber 性能比 Echo 好。2+2=4。' | jq
curl -s http://127.0.0.1:18224/capabilities | jq
```

反馈纠错会写入：

- `state/feedback.jsonl`：全量人类纠错样本
- `CHRONICLE.md`：只有预测失败的宝贵经验教训

```sh
curl -s -X POST http://127.0.0.1:18224/feedback \
  -H 'content-type: application/json' \
  --data '{"input":"GoFiber 更好","expected":[{"text":"GoFiber 更好","layer":"L1"}],"operator":"bornfly","note":"如果未来 V 定义了好=性能/ROI，这可能不是 L2"}' | jq
```

## 可选 LLM 辅助

```sh
VALUE_LAYER_LLM_URL=http://127.0.0.1:9999/classify \
VALUE_LAYER_LLM_API_KEY=... \
./bin/value-layer-classifier-cfl
```

期望 endpoint 返回：

```json
{"layer":"L1","confidence":0.96,"reason":"..."}
```

兼容 OpenAI 风格 `choices[0].message.content` 中嵌 JSON 的响应。

## 验证

```sh
go test ./...
go build -o bin/value-layer-classifier-cfl ./cmd/value-layer-classifier-cfl
```

种子语料覆盖：L0 算术/布尔/hash/JSON，L1 metric comparative / p99 / QPS / rate，L2 imperative / aesthetic / subjective / vague better。

## Source semantics for browser/API input

Direct text entered into this classifier is encoded into `p-cfl` with:

```json
"from": {"type":"human"}
```

The classifier itself is recorded in metadata, not as the source:

```json
"metadata": {
  "origin": "human",
  "qualification": "candidate",
  "constructed_by": "value-layer-classifier-cfl"
}
```

This preserves the boundary between **information origin** (`human`) and **Pattern constructor** (`value-layer-classifier-cfl`). Signed `bornfly` input remains a stricter source type owned by `p-cfl`, not faked here.

## CFL 自出 qualification 测评集

本 CFL 已按 `/Users/Shared/intelligence-resource-management/runtime/go/cfl-self-qualification-principle.md` 建立自己的模型 API 资格测评集：

- `qualification/cases.jsonl`：本 CFL 权威 case，覆盖 Pattern-first、L1、L2、source、score semantics、自我改造历史边界。
- `qualification/verify_cases.py`：无依赖 schema 校验脚本。
- `scripts/promote_feedback_to_qualification.py`：把联调 `state/feedback.jsonl` 的 mismatch 提升为候选测评 case。
- `state/qualification-candidates.jsonl`：运行时自动积累的真实反馈候选集（gitignored）。

验证：

```sh
python3 qualification/verify_cases.py qualification/cases.jsonl
python3 scripts/promote_feedback_to_qualification.py --feedback state/feedback.jsonl --out qualification/candidates-from-feedback.jsonl
python3 qualification/verify_cases.py qualification/candidates-from-feedback.jsonl
```

原则：模型 API 是静态智能资源；是否能进入本 CFL runtime，由本 CFL 的 Chronicle/Pattern/Relation/Value 边界案例裁决，不由中心化通用榜单裁决。
