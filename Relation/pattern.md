# Relation

核心价值：定义 CFLbuilder-L0 与人、CFL、Chronicle 的可见性、三类 Relation 和反馈关系。

CFLbuilder-L0 的 Relation 只负责构建过程中的权限、可见性、RID、三类 Relation 引用和反馈方向。

默认规则：没有显式 Relation 的对象不可见，不可调用，不可读取。

2026-06 权威 Relation 三类：

1. CFL 代码库之间：`cfl_dependency`。真相在各 CFL repo 的 `dependencies.json`；性质由主体视角判定。
2. 时空关系：`data_lineage`。这是可重建的只读投影，用于 as_of 查询、排序、遍历，不是真相层。
3. L2 处理关系：人话上溯链。以 `rooted_in_human_original` 为根，沿 `derives_from`、`implements`、`depends_on` 回到代码。

本地关系映射：

- `Relation/cfl` 使用第 1 类，处理 builder 与 PRVS/L0 后端 CFL 的依赖和通信。
- `Relation/chronicle` 使用第 2 类，记录时间、RID、失败、反馈和可重建轨迹。
- `Relation/human` 使用第 3 类，保存人的无损原话，作为 L2 处理关系的根。
