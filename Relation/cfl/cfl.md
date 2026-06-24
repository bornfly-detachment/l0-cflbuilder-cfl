# CFL

核心价值：管理 CFLbuilder-L0 与其他 CFL 的 `cfl_dependency` 关系和三层通信反馈方向。

权威 Relation 类型：

- 本文件只落第 1 类：CFL 代码库之间的 `cfl_dependency`。
- 时空 `data_lineage` 归 `Relation/chronicle`。
- L2 人话上溯链归 `Relation/human`。

后端基础设施依赖：

- `postgres-state-cfl` 是持久化存储底座，承接 PostgreSQL 状态、事件、记忆、PRVSE、审计。
- `nats-jetstream-cfl` 是通信底座，承接 runtime event、feedback、audit、authz fanout。
- `openfga-relation-auth-cfl` 是权限控制底座，承接 Relation/ReBAC 授权裁决。

三层通信方向：

- 自底向上：被构建 CFL 失败三次后向 CFLbuilder-L0 反馈结构性失败。
- 自顶向下：CFLbuilder-L0 向被构建 CFL 下发机器可读构建约束。
- 同层级之间：CFLbuilder-L0 读取 PRVS 冷启动 CFL 的公开 Pattern/Relation/Value/State 材料。

权限边界：

- 不复制具体 CFL 的业务能力。
- 不读取未建立 Relation 的 CFL 内部 State。
- Agent-loop 如需模型或 Token，必须通过 `l0-model-api-cfl`。

失败反馈：

- `verify` 只汇总问题，不直接修改被检查 CFL。
- 所有问题写入 `Relation/cfl/inbox-checklist.json`。
- 一个问题不代表整体失败；责任边界由 inbox checklist 交给对应 CFL 或人处理。

依赖执行：

- 依赖哪些 CFL 由 `Relation/cfl/dependencies.json` 定义。
- 内置 Relation executor 按清单顺序执行，外部 Codex/CC 不写死 harness。
- 依赖步骤必须有 RID、phase、relation、cwd、command、timeout 和 verdict。
