# Agent Loop

核心价值：定义 CFLbuilder-L0 自己的运行循环，并把模型调用强制交给 l0-model-api-cfl。

边界：

- 本 loop 属于 CFLbuilder-L0，不照搬 `environment` 历史代码。
- Relation executor 只能执行确定性依赖步骤，不是 Agent-loop。
- 需要模型或 Token 时，必须经 `l0-model-api-cfl`。
- 模型没有工具、权限或状态所有权。

最小循环：

1. 读取 Relation 定义的可见依赖。
2. 执行 Pattern、Relation、Value 的确定性校验。
3. 若需要模型，向 `l0-model-api-cfl` 发起受控调用。
4. 将结果写回 State trace 和 Relation inbox。
