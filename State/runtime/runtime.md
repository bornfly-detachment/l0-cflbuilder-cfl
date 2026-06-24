# Runtime

核心价值：执行确定性 CLI 校验，返回通过或失败。

当前 runtime：

- `go run . verify`
- 读取 `rules/constitution.json`
- 读取 `Relation/cfl/dependencies.json`
- 内置 Relation executor 强制执行 PRVS 依赖流程
- 写入 `State/runtime/relation-executor-trace.json`
- 扫描 CFLbuilder workspace
- 输出问题列表
- 写入 `Relation/cfl/inbox-checklist.json`

CFLbuilder-L0 有自己的 agent-loop；它需要模型时必须通过 `l0-model-api-cfl`。

后端 Runtime 闭环：

```text
UX 人话
-> Runtime Agent
-> l0-model-api-cfl
-> PR 查询契约
-> openfga-relation-auth-cfl
-> 受控 SQL
-> postgres-state-cfl / PostgreSQL
-> Pattern-grounded Relation
-> UX projection
```

通信必须经 `nats-jetstream-cfl` 承接 runtime event、feedback、audit、authz fanout。
