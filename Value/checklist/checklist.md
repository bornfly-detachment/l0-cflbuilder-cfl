# Checklist

核心价值：把 CFLbuilder-L0 宪法转成失败即退出的检查。

当前校验器：

- `Relation/cfl/dependencies.json` 定义 PRVS 依赖步骤。
- 内置 Relation executor 调用 p-cfl、r-cfl、value-cfl。

CFLbuilder-L0 不在本地复制 Value 判官。它只执行 Relation 定义的依赖，并读取 pass/fail verdict。
