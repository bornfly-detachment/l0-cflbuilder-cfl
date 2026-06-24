# CFLbuilder-L0 构建约束

CFLbuilder-L0 只构建 L0 CFL。CFLbuilder-L1 和 CFLbuilder-L2 的逻辑宪法不同，不能混用。

1. 系统架构约束：/Users/Shared/product-docs/prd-core/2026-05-22-CFL-canonical-authority-and-PRVS-permission.md
2. 文件目录组织：/Users/Shared/intelligence-resource-management/runtime/go/l0-model-api-cfl/CONSTITUTION.md，PRVSE每个要有 pattern.md ，二级目录要有同名文件的md，三级目录里面的文件开头要有明确注释。 目录不超过3级，第三级目录 要有全局索引 md，文字不超过200行，超过就需要拆分设计了，整理已经复杂度失控

2026-06 权威补全输入：

- /Users/Shared/egonetics-desktop-runtime/docs/00-relation-authority/obsidian-vault-recent-md/references/PRVSE-L2-L0-Spacetime-Definition-Index.md
- /Users/Shared/egonetics-desktop-runtime/docs/00-relation-authority/global-cfl-index/CFL-INVENTORY-PATHS.md
- /Users/Shared/egonetics-global-storage-L1-CFL/RELATION-NATURE-DEFINITION.md
- /Users/Shared/egonetics-desktop-runtime/schemas/001_runtime_prvse_control.sql

Pattern 确定性：L2主观信息（权威人话源）Egonetics= CFL+ EFL （按照 PRVSE、L2~L0分层通信反馈控制架构）搭建的AIRuntime。CFLbuilder-L0 只把这个作为上游约束引用，不把 L2/EFL 误构建成 L0 builder 自己的业务。

Relation 三类：① CFL 代码库之间 `cfl_dependency`；② 时空关系 `data_lineage` 只读投影；③ L2 处理关系以 `rooted_in_human_original` 人话根上溯到 PRD、Pattern、代码。

后端三大基础设施是 L0 构建前提，不是可选实现：

- 持久化存储：`postgres-state-cfl` 提供 PostgreSQL 状态、事件、记忆、PRVSE、审计底座。
- 通信：`nats-jetstream-cfl` 提供可回放的 runtime event / feedback / audit 事件总线。
- 权限控制：`openfga-relation-auth-cfl` 提供 Relation/ReBAC 授权 PDP；Gateway 只能作为 PEP。

UX 人话-AI-数据库闭环必须成立：

```text
UX 人话/intent
-> Runtime Agent
-> l0-model-api-cfl
-> PR 查询契约
-> openfga-relation-auth-cfl 权限裁决
-> 后端选择受控 SQL
-> postgres-state-cfl / PostgreSQL
-> Pattern-grounded Relation rows
-> UX projection
```

缺这个闭环，后端 CFL 只是局部工具，不是 Runtime。

注释里面 Relation 要有rid索引，编译器维护整个运行系统的全局 rid，最小rid 具体到每个三级目录里的文件，rid的元数据还需要提取文件注释的编译器能力，保证最小信息获取依赖，最后再度代码，确认细节。

前端UIUX 是人机交互，遵循L2开发范式，前端代码复用fe cfl。 这里人独立构建

复杂度上限针对的是 L2 主观信息，不是总行数：reference / 约束宪法文档总行数不设上限（其 L2 占比本就很低）。封顶的是「单文件 L2 主观信息不得超过 200 行」，超过即表示主观复杂度失控，必须拆分。一刀切要求任何 md 都少于 200 行是教条。该规则是宪法级校验，必须由可执行代码强制执行。

信息量校验：Pattern 核心价值不得超过 100 字，任何 CFL 必须一句话说清存在价值。

测试宪法原则：再一再二不再三。CFL 内同一失败以不同方式尝试 3 次仍失败，必须自底向上反馈，不能继续原地重试。

超时反馈原则：超过 1 分钟没有反馈，按 bug 处理进入分析流程，先查网络、控制论组件故障、Relation 阻塞、Value gate 阻塞、模型 API 无响应，不能继续等待。

信息层级原则：任何 L0 CFL 内部代码和 Markdown 必须尽量是 L0/L1，L2 比例不得超过 30%；所有 L2 主观信息必须显式标注。

人类原话原则：人的信息必须无损原话保存，保留 source、timestamp 和 who/when/where/what/why。
