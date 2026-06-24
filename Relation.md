<!-- EGONETICS-CFL-RELATION-GENERATED:START -->
---
db_id: cfl_75b51d64b24891b7
cfl_id: l0-cflbuilder-cfl
layer: L0
source_path: /Users/Shared/intelligence-resource-management/CFLbuilder-L0
generated_by: l0-postgres-state-cfl
relation_policy: internal_primary_full_source_external_interface_only
relation_count: 9
---

# l0-cflbuilder-cfl Relation

Relation 不是三条静态说明, 而是该 CFL 与其他 CFL 的 typed control edge。区分规则:

- 内部主要矛盾: 可建立 Relation 分支、共享 GitHub 权限、完整共享源码。
- 内部次要矛盾: 只能共享 typed Relation 接口与对象图投影, 不默认共享完整源码。
- 外部矛盾: 只提供部分代码接口/契约, 不共享 GitHub 权限, 不共享完整源码。

## 内部主要矛盾 Relation

- kind: `internal_primary`
  target: `l1-runtime-environment-cfl`
  type: `internal_primary_runtime_dependency`
  source_access: `full_source`
  github_permission: `shared_relation_branch`
  relation_branch_required: `true`
  rationale: 这是该 CFL 的主干控制路径: 只有这类 Relation 可以建立 Relation 分支、共享 GitHub 权限并完整共享源码。

## 内部次要矛盾 Relation

- kind: `internal_secondary`
  target: `l0-r-cfl`
  type: `internal_secondary_coordination`
  source_access: `relation_interface`
  github_permission: `read_relation_interface`
  relation_branch_required: `false`
  rationale: 这是同系统内的协作路径: 共享 Relation 接口和对象图投影, 但不自动共享完整源码。
- kind: `model_api_dependency`
  target: `l0-model-api-cfl`
  type: `model_api_dependency`
  source_access: `relation_interface`
  github_permission: `read_relation_interface`
  relation_branch_required: `false`
  rationale: 所有非模型 API 提供者 CFL 的模型调用都必须依赖该 CFL, 避免局部 prompt 直连模型。
- kind: `state_dependency`
  target: `l0-postgres-state-cfl`
  type: `state_dependency`
  source_access: `relation_interface`
  github_permission: `read_relation_interface`
  relation_branch_required: `false`
  rationale: CFL 的共享 State、Relation 投影、审计和可重建索引进入 PG object graph, 不落成私有孤岛。
- kind: `authz_dependency`
  target: `l0-openfga-relation-auth-cfl`
  type: `authz_dependency`
  source_access: `relation_interface`
  github_permission: `read_relation_interface`
  relation_branch_required: `false`
  rationale: 主体、资源、动作与权限必须经 Relation 授权判定, 不能由调用方自己声明。
- kind: `message_bus_dependency`
  target: `l0-nats-jetstream-cfl`
  type: `message_bus_dependency`
  source_access: `relation_interface`
  github_permission: `read_relation_interface`
  relation_branch_required: `false`
  rationale: CFL 间运行时通信通过事件、mailbox、request-reply 表达, 不靠源码 import 或私有内存调用。
- kind: `identity_dependency`
  target: `l0-workload-identity-cfl`
  type: `identity_dependency`
  source_access: `relation_interface`
  github_permission: `read_relation_interface`
  relation_branch_required: `false`
  rationale: 运行时调用必须先知道调用主体是谁, 身份与授权分离后才能做 Relation 判定。
- kind: `value_gate_dependency`
  target: `l0-value-cfl`
  type: `value_gate_dependency`
  source_access: `relation_interface`
  github_permission: `read_relation_interface`
  relation_branch_required: `false`
  rationale: Pattern/Relation 只定义结构, 是否允许动作、边界通透、模型调用和状态迁移必须由 ValueGate 裁决。

## 外部矛盾 Relation

- kind: `external_interface`
  target: `l0-postgres-state-cfl`
  type: `external_interface_boundary`
  source_access: `interface_only`
  github_permission: `none`
  relation_branch_required: `false`
  rationale: 这是跨边界调用路径: 只能暴露部分代码接口/契约, 不共享 GitHub 权限、不共享完整源码。

CRUD 接口: 该 CFL 通过 `db_id=cfl_75b51d64b24891b7` 在 PG object graph 中创建、读取、更新、删除自己的 Relation 投影; 共享信息进入 `cfl_og.cfl_subjects` / `cfl_og.cfl_relations`, 不建私有孤岛。
<!-- EGONETICS-CFL-RELATION-GENERATED:END -->
