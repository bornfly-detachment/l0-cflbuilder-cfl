# State

核心价值：运行 CFLbuilder-L0 CLI，并保存构建时需要的最小运行状态。

State 只包含 runtime 执行状态，不持有宪法解释权。

模型没有权限；未来 agent-loop 如需调用模型，必须由 CFLbuilder-L0 的 Value 和 Relation 授权。
