# 2026-05-19 Session: bornfly 原话与确定性开发产出

> 本文记录本 session 中 bornfly 围绕 `value-layer-classifier-cfl` 的关键原话，以及 Codex 基于这些原话完成的确定性开发产物。  
> 目的：把“人的控制论定义”与“代码/文档/验证/commit 证据”绑定，避免后续模型 API 或 Agent 脱离原始意图。

---

## 0. 项目定位

项目路径：

```text
/Users/Shared/intelligence-resource-management/runtime/go/value-layer-classifier-cfl
```

当前项目目标：

```text
建立一个具体的 Value CFL：判断输入信息属于 L0 / L1 / L2 哪一层。
```

最终抽象出的形态：

```text
Pattern-grounded boundary controller
= P -> R -> V -> Actuator -> Chronicle/Git feedback -> model qualification
```

---

## 1. bornfly 原话：任务起点

### 1.1 从复杂控制台收敛到具体 CFL

> 现在你继续接着 /Users/Shared/value-process-console-mvp 里面具体的问题拆分出来干。我发现 刚才那个控制论CFL还是 太复杂了，codex和CC做不到。 现在 要做一个具体的 Value CFL，去判断 输入信息 的 L0~L2分层，这个具体的CFL就很难实现。 你要正视这个问题的复杂度，./bin/value-runtime-web 产出一 个判断输入信息分层的 CFL，但是我测试几乎全错。 这里的Value 就显然应该依赖Pattern CFL和 Relation CFL ，借助LLM API 才能提升准确率。 我要的 效果是 L0层100%准确，L195%以上准确率，其他 情况就是L2层了，但是很难保证补充不漏，这是一个 控制论反馈迭代流程，这个建立 才是AI 自我控制论 MVP 走出的第一步

确定性产出：

- 新建独立项目：`value-layer-classifier-cfl`
- 从 `value-process-console-mvp` 复制并收敛为三层信息分级 CFL。
- 建立种子测试语料、反馈接口、Chronicle 失败沉淀机制。

Commit：

```text
f516ea2 Create auditable Value CFL for layer classification
```

---

## 2. bornfly 原话：项目路径与测试入口

> 项目路径在哪里，我要测试

确定性产出：

```text
/Users/Shared/intelligence-resource-management/runtime/go/value-layer-classifier-cfl
```

启动命令：

```sh
cd /Users/Shared/intelligence-resource-management/runtime/go/value-layer-classifier-cfl
go build -o bin/value-layer-classifier-cfl ./cmd/value-layer-classifier-cfl
VALUE_LAYER_ADDR=127.0.0.1:18224 ./bin/value-layer-classifier-cfl
```

浏览器：

```text
http://127.0.0.1:18224
```

---

## 3. bornfly 原话：全部 L2 与实现逻辑问题

> 我测试结果为什么全部都是L2，你内部怎么实现的

诊断结果：

- 第一版 L1 过窄，只识别 metric / numeric / statistics / comparative。
- 普通外部可证伪事实如“我是人 / 北京是中国城市”会错误落入 L2。

确定性产出：

- 增加 factual relation L1 规则。
- 普通事实关系被归为 L1：身份、来源、存在、位置、文件路径、城市/国家/人类等。
- 保持主观/命令/审美 blocker 优先。

Commit：

```text
8e1ec5e Recover factual L1 cases without weakening subjectivity gate
```

验证样例：

```text
我是人，我是碳基生命。北京是中国城市。GoFiber 性能比 Echo 好。2+2=4。
```

输出：

```text
L1, L1, L1, L0
```

---

## 4. bornfly 原话：Pattern-first 根因

> 你这里存在问题，没有先把 输入信息构造为Pattern，这是一切误判根源，构造为Pattern，去分析上下文环境中的Pattern之间的 Relation ，Value才有客观依据

确定性产出：

- 改为 Pattern-first：先调用 `p-cfl encode` 构造整体 input Pattern。
- 再按句切分，每段调用 `p-cfl encode` 构造 segment Pattern。
- 构造 PatternRef 之间的 Relation graph。
- Value 只基于 Pattern + Relation + L0 执行验证做最终裁决。

核心流程：

```text
raw input
  -> p-cfl encode(input) 得到 input PatternRef
  -> sentence split
  -> p-cfl encode(segment) 得到每个 segment PatternRef
  -> Relation graph
  -> Value verdict
```

Commit：

```text
e42abef Ground layer verdicts in Pattern and Relation evidence
```

验证文件：

```text
verification/2026-05-19-pattern-first-summary.json
```

---

## 5. bornfly 原话：过程依据不可黑盒

> 但是不好的地方在于，你没把过程展现出来，你怎么切分的Pattern，Pattern Relation的内容和格式没展现出，这是过程依据

确定性产出：

Web UI 改成四段 trace：

1. Segment split
2. Pattern construction format
3. Pattern Relation graph
4. Value verdicts with evidence

并保留：

```text
Full raw trace JSON
```

Commit：

```text
79588a6 Show Pattern and Relation trace in classifier UI
```

验证文件：

```text
verification/2026-05-19-ui-trace-summary.json
```

---

## 6. bornfly 原话：模型调用与 rule_strength

### 6.1 是否调用模型

> 你这里调用了哪个模型在做这种判断

确定性结论：

```text
当前没有调用任何模型。
```

当前能力暴露：

```json
{
  "llm_assist_configured": false,
  "llm_env": "VALUE_LAYER_LLM_URL"
}
```

实际判断来源：

```text
p-cfl + local Relation adapter + local Value rules
```

### 6.2 rule_strength 替代 confidence

> 那你如何输出概率置信度的？

> 改成 rule_strength 吧。

确定性产出：

- UI/API 主字段改为：`rule_strength`
- `/capabilities` 明确声明：

```json
"score_semantics": "rule_strength, not calibrated probability"
```

- 保留 `confidence` 作为 deprecated compatibility alias。

Commit：

```text
4955b53 Rename rule score semantics away from confidence
```

验证文件：

```text
verification/2026-05-19-rule-strength-summary.json
```

---

## 7. bornfly 原话：Pattern 的边界复杂度

> 这里存在结构性的问题，你除了人输入的一段文字还好。 但是处理大段记忆呢，处理本地的文件、项目，这个就存在 边界范围的问题

> 这里你存在认知和执行上的误解，  我不是定义了Pattern吗？ Pattern全部的定义就是在处理这个问题，内部、外部、候选、分层，就是解决这种边界的复杂度，你先看代码和定义，看是否如此

确定性结论：

- 曾尝试新增 Value-side `ScopeSpec`，后被识别为错误方向。
- 撤回未提交的 Scope 改动。
- 确认边界复杂度应由 Pattern 的 `from / when / where / what / metadata / hash-chain` 承载。
- Value 不应另造 scope schema。

Pattern 定义依据：

```text
Pattern = from + when + where + what + metadata + hash-chain
```

对应 `p-cfl`：

```go
type StoredPattern struct {
    From        FromSource
    When        int64
    Where       SpaceContext
    What        any
    ContentHash string
    PrevHash    string
    RecordHash  string
    Metadata    map[string]any
}
```

---

## 8. bornfly 原话：完整 Pattern 字段必须显示

> p-cfl 的核心不是“把文本 hash 一下”，而是：
>
>   Pattern = from + when + where + what + metadata + hash-chain
>
>   也就是 PRD 里的 4 要素：
>
>   from  来源
>   when  时间
>   where 空间 / 上下文位置
>   what  信息本体
>
>   代码里对应：
>
>   type StoredPattern struct {
>       From        FromSource
>       When        int64
>       Where       SpaceContext
>       What        any
>       ContentHash string
>       PrevHash    string
>       RecordHash  string
>       Metadata    map[string]any
>   } 这些是能显示的吗？

确定性产出：

- `PatternRecord` 输出补全：

```text
from
when
where
what
metadata
content_hash
prev_hash
record_hash
verdict
```

- encode 后立即 decode PatternRef，读取 `p-cfl` 存储里的 authoritative `StoredPattern`。
- Web UI 展示完整 Pattern 四要素与 hash-chain。

Commit：

```text
20c921d Expose full Pattern record fields in classifier trace
```

验证文件：

```text
verification/2026-05-19-full-pattern-fields-summary.json
```

---

## 9. bornfly 原话：human input 来源纠错

> 这里存在误差了， 你的前端处理的是人主动输入信息，from 就是human，但是你的来源错误了

确定性产出：

### p-cfl 修改

- `p-cfl` 新增支持：

```json
"from": {"type":"human"}
```

- human 起始为：

```json
"qualification": "candidate"
```

Commit in `p-cfl`：

```text
cb4c426 Accept human-entered Patterns as candidate source
```

### value-layer-classifier-cfl 修改

前端/API 输入现在 encode 为：

```json
"from": {"type":"human"}
```

构造者进入 metadata：

```json
"metadata": {
  "origin": "human",
  "qualification": "candidate",
  "constructed_by": "value-layer-classifier-cfl"
}
```

Commit：

```text
61e73a6 Preserve human input as Pattern source
```

验证文件：

```text
verification/2026-05-19-human-source-summary.json
```

---

## 10. bornfly 原话：runtime / State / L1 不是传统 workflow

> 这里应该仔细规划。 这里说道 runtime就是 State， 它绑定了多个L0 CFL 持续运行，每一个挂掉都能自动拉起，继续运行；收到错误反馈也能自动打补丁更新代码运行，这里类似Temporal的状态机管理， State CFL是否有足够

> 这里涉及到L1层 就失败， L1是处理 L2和L0 交汇的地方， 主观验收和 L0执行之间的矛盾。State可以确认是 L1层的东西， 它一方面 对接L2人+模型的执行过程，一方面调用L0确定性的工具实践，这里要做的是建立一种通信机制。 不缺人和L2模型之间的通信，因为CC和codex干的是这件事，目前AI产品都在干这件事， 而且这些产品Harness 已经内置写死了 L2模型到L0的通信控制，只是L1是死的。  这里产生的结构性矛盾是，人应该控制 资源、目标、宪法，然后多个模型API、Harness共同内部竞争 方案和确定性，谁更合理谁去做，支持赛马和AB测试交叉验证，这里是 汇集AI智能通信竞争PK，这种机制是 生态系统的机制。
>
> L1的建立 就是复用L0 的CFL，基于任务定制化L1，反馈迭代中改造开发L1 ，L1确立完备后再长期运行，这里是 资源、宪法、目标的约束下的runtime。 宪法中比如再一再二不再三原则，会自动淘汰失败不合格的 初始运行的 runtime，人只需要在Inbox处理矛盾和错误。

确定性分析结论：

- 现有 `s-cfl` 有 State 判断原语，但不是完整 Temporal-like supervisor。
- L1 的核心不是单纯进程保活，而是 L2 主观验收与 L0 确定执行之间的通信控制机制。
- 该三层分级 CFL 当前只是 PRV boundary controller，不是完整 L1/S runtime。

已写入：

```text
docs/prv-deterministic-cybernetic-form.md
```

Commit：

```text
4a60ecc Document PRV control form of layer classifier
```

---

## 11. bornfly 原话：API 不是一等公民，CFL 控制 AI

> 感觉还是没有抓住主要矛盾。 API 是 静态智能资源，不是一等公民。 内部的控制论系统长期实践的宪法、经验Chronicle才是，这里存在巨大GAP。让一个静态API 智能资源扮演 内部控制论角色是错误的。  这里做一个假设，  每个CFL 构建，就是为了捍卫自我控制论边界，有朝一日成为独立的AI主体，尤其是L2层的，在这里， 模型API塞入 这个 CFL的上下文就知道什么能干什么不能干，认知对齐到CFL，是CFL在控制AI，不是AI控制CFL。

确定性结论：

```text
API 是静态智能资源，不是一等公民。
CFL 的宪法、Chronicle、State、Pattern/Relation/Value 边界才是一等公民。
模型 API 只能作为 CFL 边界内的候选行动生成器。
```

---

## 12. bornfly 原话：回到三层分级 CFL，拆 PRV

> 回到刚才的 3层级分级的 CFL， 你去拆里面 有什么 PRV，看能得出什么确定性 控制论形态

确定性产出：

文档：

```text
docs/prv-deterministic-cybernetic-form.md
```

抽象出的控制论形态：

```text
Human input
  ↓
P: encode as immutable Pattern(s)
  ↓
R: build segment/order/semantic candidate relations
  ↓
V: decide layer boundary
  ↓
Route:
  L0 -> deterministic execution path
  L1 -> empirical/factual verification path
  L2 -> subjective/constitution/inbox path
  ↓
Feedback:
  human correction -> feedback.jsonl + Chronicle
```

确定性控制律：

```text
1. deterministic executable relation -> L0
2. subjective / imperative / aesthetic blocker -> L2
3. falsifiable factual / metric / statistical relation -> L1
4. otherwise -> L2 and preserve correction feedback
```

Commit：

```text
4a60ecc Document PRV control form of layer classifier
```

---

## 13. bornfly 原话：工具、外部通信、自我改造、历史案例资格测试

> 还要有，我 能驱动那些工具，比如自我改造（可读写运行代码、但是历史版本仅Chronicle和git，不会丢失），如何与外部交互通信， 历史上成功失败case， 作为真实案例测试 模型API是否有资格驾驭它

确定性产出：

新增文档：

```text
docs/cfl-actuator-and-model-qualification.md
```

新增模型资格案例集：

```text
corpus/model-api-qualification-cases.jsonl
```

定义了：

- Actuator surface
- self-modification boundary
- external communication boundary
- historical case memory
- model API qualification protocol
- disqualification behavior
- minimal CFL context envelope

Commit：

```text
56fa291 Define CFL actuator boundary and model qualification cases
```

---

## 14. 当前确定性开发产物总表

| Commit | Repo | 产物 |
|---|---|---|
| `f516ea2` | value-layer-classifier-cfl | 创建独立三层分级 Value CFL |
| `8e1ec5e` | value-layer-classifier-cfl | 修复普通事实 L1 召回 |
| `e42abef` | value-layer-classifier-cfl | Pattern-first + Relation evidence |
| `79588a6` | value-layer-classifier-cfl | Web UI 展示 Pattern/Relation trace |
| `4955b53` | value-layer-classifier-cfl | `confidence` 改为 `rule_strength` |
| `20c921d` | value-layer-classifier-cfl | 展示完整 Pattern 四要素与 hash-chain |
| `61e73a6` | value-layer-classifier-cfl | human input from.type=human |
| `4a60ecc` | value-layer-classifier-cfl | PRV 确定性控制论形态文档 |
| `56fa291` | value-layer-classifier-cfl | Actuator / self-modification / model qualification 文档与案例 |
| `cb4c426` | p-cfl | p-cfl 支持 `from.type=human` |

---

## 15. 当前验证证据

```text
verification/2026-05-19-e2e-summary.json
verification/2026-05-19-pattern-first-summary.json
verification/2026-05-19-ui-trace-summary.json
verification/2026-05-19-rule-strength-summary.json
verification/2026-05-19-full-pattern-fields-summary.json
verification/2026-05-19-human-source-summary.json
verification/2026-05-19-prv-decomposition-summary.json
```

---

## 16. 当前 CFL 身份边界总结

当前 `value-layer-classifier-cfl` 不是完整 AI 主体，但已经具备一个最小自我控制论边界：

```text
P: 人输入 -> immutable Pattern
R: PatternRef -> Relation graph
V: Relation evidence -> L0/L1/L2 boundary verdict
Actuator: p-cfl / local relation adapter / local value rules / tests / git / Chronicle
Memory: p-cfl store + feedback.jsonl + CHRONICLE.md + git history
Qualification: historical cases test whether model API can act inside this CFL boundary
```

一句话：

```text
这个 CFL 的当前确定性形态，是一个以 Pattern 为客观依据、以 Relation 为上下文结构、以 Value 为边界裁决、以 Chronicle/git 为历史连续性的三层信息分级控制器。
```
