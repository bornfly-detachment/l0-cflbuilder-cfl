# Value

核心价值：用少量内部校验器证明 CFLbuilder-L0 的宪法正在生效。

内部 Value 不超过 7 个：

1. Markdown 不超过 200 行。
2. Pattern 核心价值不超过 100 字。
3. CFLbuilder-L0 自身 PRVS 目录存在。
4. 二级目录存在同名 Markdown。
5. PRVS 冷启动仓库来自 GitHub origin。
6. 三次失败必须自底向上反馈。
7. 超过 60 秒无反馈按 bug 处理。

关系衍生 Value 可以扩展，但不能污染内部核心校验器。

当前关系衍生检查包括：

- 三大后端基础设施 CFL：持久化存储、通信、权限控制。
- UX 人话到 AI、受控 SQL、PostgreSQL、Pattern-grounded Relation 的闭环。
