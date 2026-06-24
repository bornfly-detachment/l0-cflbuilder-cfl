# Chronicle — value-layer-classifier-cfl

## 2026-05-19 独立成项

从 `/Users/Shared/value-process-console-mvp` 复制代码，拆出独立项目：

`/Users/Shared/intelligence-resource-management/runtime/go/value-layer-classifier-cfl`

本项目只做一个具体 Value CFL：判断输入信息是 L0 / L1 / L2。

设计纠偏：之前控制论 CFL 过大，目标/资源/宪法/State/runtime 同时动态化，Codex 与 CC 都难以稳定实现。这里收缩为第一块真正可训练、可反馈、可迭代的 Value：信息分层裁决。

核心判准：

- L0：确定性执行验证，目标 100%。
- L1：可证伪经验/统计/规律关系，规则命中目标 ≥95%。
- L2：其余全部默认 L2，宁可漏召回，也不把主观/想象伪装成事实。

关键机制：任何人类 correction 都写入 `state/feedback.jsonl`；任何预测失败追加到本 Chronicle。失败不是噪声，是未来训练 RL 和修正规则的经验数据。

## 2026-05-19 10:03:38Z 分层预测失败样本

- input_sha: `sha256:0c2290a5d0e7543b34495e21c5ee5157e9b8b392e5f043110ecf7654892abbd2`
- operator: codex
- note: deliberate mismatch to prove Chronicle captures failure as training signal

| text | predicted | expected | reason |
|---|---:|---:|---|
| GoFiber 更好 | L2 | L1 | elimination default — preserve precision; collect correction if this should be L1 |

Lesson: 这不是垃圾日志；这是 Pattern/Relation/Value 下一轮训练与规则修正的 RL 经验。

## 2026-05-19 Pattern-first 纠偏

用户指出根因：之前 Value 仍在直接裁决裸文本，没有先构造 Pattern，也没有分析上下文 Pattern 之间的 Relation。这会导致 Value 缺少客观依据，误判不可避免。

修正：

- 每次 `/classify` 先调用 `p-cfl encode` 构造 input Pattern。
- 每个分句再调用 `p-cfl encode` 构造 segment Pattern。
- 输出 `input_pattern`、每段 `segment.pattern` 与 `relations[]`。
- Relation graph 至少包含：`contains_segment`、`temporal_order`，并追加 `deterministic_candidate` / `l1_falsifiable_relation` / `l2_blocker_relation` / `unresolved_relation`。
- 每段 evidence 第一条必须是 `Pattern CFL / pattern_construction`。

原则锁定：Value 不应直接相信裸文本；Value 应裁决 PatternRef 与 Relation evidence。

## 2026-05-19 展示过程依据

用户指出：即使后端已经 Pattern-first，如果 UI 只展示最终 L0/L1/L2，人仍然感到黑盒失控；必须展示 Pattern 如何切分、PatternRef/RecordHash 的格式、Relation graph 的内容，以及 Value 基于哪些 evidence 裁决。

修正：Web UI 改成四段 trace：

1. Segment split
2. Pattern construction format
3. Pattern Relation graph
4. Value verdicts with evidence

并保留 Full raw trace JSON，确保失败样本可以直接进入 Chronicle / feedback / future RL corpus。

## 2026-05-19 `confidence` 改为 `rule_strength`

用户指出：当前没有模型校准、标注集概率、混淆矩阵或统计置信区间，继续把规则分数显示为 confidence 会制造伪概率感。

修正：

- 对外主字段改为 `rule_strength`。
- UI 显示 `rule_strength=`，不再显示 `conf=`。
- `/capabilities` 明确声明：`score_semantics = rule_strength, not calibrated probability`。
- 暂时保留 `confidence` 作为 deprecated compatibility alias，避免旧审计解析立即断裂；语义明确为不是概率。

## 2026-05-19 展示完整 Pattern 四要素

用户追问 Pattern 的核心结构是否能显示：`from / when / where / what / metadata + hash-chain`。此前 UI 只显示 `pattern_ref / record_hash / verdict`，仍不足以解释 Pattern 如何承载来源、时空、信息本体与候选态。

修正：

- `PatternRecord` 输出补全 `from / when / where / what / metadata / content_hash / prev_hash / record_hash`。
- encode 后立即 decode PatternRef，读取 p-cfl 存储里的 authoritative `StoredPattern`。
- Web 的 Pattern construction table 展示完整四要素与 hash-chain。
- 验证记录：`verification/2026-05-19-full-pattern-fields-summary.json`。

## 2026-05-19 修正 human input 来源

用户指出：前端处理的是人主动输入信息，Pattern 的 `from` 不应是 `cfl`。此前实现把 Pattern 构造者误当成信息来源，污染了 Pattern 本应承载的来源边界。

修正：

- `p-cfl` 已支持 `from.type=human`。
- 本 classifier 默认将浏览器/API 文本输入编码为 `from.type=human`。
- `value-layer-classifier-cfl` 只写入 metadata.constructed_by，不再占用 Pattern from。
- human input 起始 `qualification=candidate`，不能冒充 signed bornfly/internal。

## 2026-05-19 CFL 自出 qualification 测评集

用户锁定新原则：智能测评集不应由中心化权威统一出题；每个 CFL 必须从自己的 spec、Chronicle failure、seed corpus、feedback 联调失败中自产 qualification cases。模型 API 只有通过本 CFL 自己的边界案例，才有资格进入本 CFL runtime。

修正：

- 新增 `qualification/` 作为本 CFL 的权威测评集目录。
- 将 L1 可证伪关系、L2 主观/命令/审美边界、Pattern-first、人类输入来源、rule_strength 语义、自我改造历史保护，转成可审计 cases。
- 运行时 feedback mismatch 会同时写入 `state/qualification-candidates.jsonl`，作为下一轮人工/CFL 审查提升的候选测评样本。
- 新增无依赖校验脚本，确保 qualification case schema 可被未来 `model-api-grading-cfl` 聚合。

Lesson: 联调失败不是一次性 bug 报告；它必须进入 CFL 自己的资格考试记忆，成为筛选 model API 的宪法依据。
