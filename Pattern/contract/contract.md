# Contract

核心价值：定义 CFLbuilder-L0 能接收什么、输出什么、拒绝什么。

输入合约：

- workspace root
- `rules/constitution.json`
- CFL source tree
- Markdown documents
- cold-start Git repositories
- target builder layer: L0 only

输出合约：

- zero exit：宪法校验通过
- non-zero exit：宪法校验失败
- stderr：失败条目
- stdout：通过摘要

Value 依赖：

- CFLbuilder-L0 必须调用 `value-cfl/cmd/l0-v-cfl-construction-cfl` 校验构建宪法参数。
- CFLbuilder-L0 必须通过三层级信息分类接口高频调用 `value-layer-classifier-cfl`，校验 L0 builder 表面的 L0/L1/L2 比例。
- CFLbuilder-L0 不在自身实现 Value 判官。

拒绝边界：

- 不生成业务 CFL 的功能逻辑
- 不构建 L1/L2 CFL
- 不把 CFLbuilder-L1/L2 宪法混入 L0 builder
- 不让 LLM 决定权限
- 不接受超过 200 行的 Markdown
- 不接受超过 100 字的 Pattern 核心价值
- 不接受 L2 比例超过 30% 的 CFL 内部信息
- 不接受未保留 5W/source/timestamp 的人类原话
