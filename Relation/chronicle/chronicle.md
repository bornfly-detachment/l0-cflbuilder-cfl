# Chronicle

核心价值：记录 CFLbuilder-L0 构建过程的时间、RID、失败和反馈证据。

Chronicle 关系：

- 构建请求必须有 RID。
- 校验失败必须可追溯到规则和文件。
- 同一失败第三次仍未解决，必须自底向上反馈。
- 超过 60 秒无反馈，按 bug 处理。
- Chronicle 只承接时空 `data_lineage` 的只读投影证据，不持有 PRVSE 真相。
- as_of 查询必须能回到 source_ref、relation_path 和 explain。
