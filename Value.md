<!-- EGONETICS-CFL-RELATION-GENERATED:START -->
---
db_id: cfl_75b51d64b24891b7
cfl_id: l0-cflbuilder-cfl
layer: L0
source_path: /Users/Shared/intelligence-resource-management/CFLbuilder-L0
generated_by: l0-postgres-state-cfl
value_layers: [L2, L1, L0]
---

# l0-cflbuilder-cfl Value

## 根本性质前置

Value 的根本性质不是外置评分器, 而是 CFL 控制边界上的可执行裁决结构。CFL 内部代码本身会分布 Value: API、函数、schema、interface、permission check、resource limit、state transition guard、test、validator、policy、retry/timeout rule、approval gate 都可能是 Value。

每个 Value 必须先声明三件事:

- value_scope: 服务 CFL 内部 Pattern, 还是服务外部 Relation Pattern。
- served_subject: 服务人、EFL、内部 CFL, 还是外部控制论信息。
- adjudication_object: 裁决权限、资源、Relation/信息渠道接口、目标、宪法约束、State 迁移或 Evolution 延续。

Value 的性质层级决定交给什么复杂度的智能裁决: L0 Value 交给确定性代码、schema、test、validator、policy check; L1 Value 交给 runtime、统计器、policy engine、经验系统或可解释 AI; L2 Value 涉及主观目标、意义、存在价值、长期方向和理论淘汰, 只能由人或 EFL 最终裁决。普通 CFL、模型 API 或低阶 agent 只能提供候选、证据、建议和过程反馈, 不能拥有 L2 最终裁决权。

## Value 条件模型

Value 不是无条件判断。每一次 Value 裁决都必须绑定 nature_subject + Pattern + State + Relation 四类条件, 再落到 value_layer 与 verdict。

### 裁决元组

- value_scope
- served_subject
- adjudication_object
- nature_subject
- pattern_ref
- state_ref
- relation_edge_ref
- evidence_ref
- value_layer
- verdict

### 性质主体条件

id: `nature_subject`

先确认 Value 在服务谁、由谁承担代价、谁拥有最终裁决资格。

- human_subject
- efl_subject
- l2_cfl_subject
- l1_cfl_subject
- l0_cfl_subject
- external_cybernetic_information

### Pattern 条件

id: `pattern_condition`

确认被裁决对象是内部 CFL Pattern、外部 Relation Pattern、候选 Pattern、冲突 Pattern 还是失效 Pattern。

- internal_cfl_pattern
- external_relation_pattern
- candidate_pattern
- conflicting_pattern
- broken_pattern

### State 条件

id: `state_condition`

确认当前状态是草稿、运行、阻塞、完成、退化、演化, 以及资源/风险/反馈是否越界。

- draft_state
- running_state
- blocked_state
- completed_state
- degraded_state
- evolving_state

### Relation 条件

id: `relation_condition`

确认调用方向、内部/外部矛盾、主要/次要矛盾、信息渠道、权限边界和反馈通道。

- internal_primary_relation
- internal_secondary_relation
- external_interface_relation
- human_cfl_relation
- efl_cfl_relation
- cfl_cfl_relation

## L2/L1/L0 CFL 与人/EFL 的主体关系枚举

### human_subject -[assigns_l2_value_direction_to]-> l2_cfl_subject

condition: 人的原话目标、长期生命力、不可逆授权、存在价值裁决

value_effect: L2 Value 的最高方向源; 必须保留 human/source/timestamp; 不能被模型摘要替代。

### efl_subject -[may_finalize_l2_value_for]-> l2_cfl_subject

condition: EFL 代表更高阶自我控制主体, 处理超出单个 CFL 范围的主观裁决

value_effect: 可与人共同或代理完成 L2 最终裁决; 普通 CFL 只能提交候选和证据。

### l2_cfl_subject -[asks_final_value_from]-> human_subject

condition: 目标、意义、身份、长期方向、不可逆动作、理论淘汰存在主观冲突

value_effect: verdict 必须是 needs-human 或 needs-efl, 不能自动 allow。

### l2_cfl_subject -[sets_goal_direction_for]-> l1_cfl_subject

condition: L1 请求资源、权限、Relation 通道或长期运行预算前

value_effect: L2 给出目标方向和主观边界; L1 只能在该边界内做经验评估。

### l1_cfl_subject -[returns_empirical_feedback_to]-> l2_cfl_subject

condition: 运行过程中产生资源消耗、正负反馈、阻塞、偏离、机会成本

value_effect: L1 用事实反馈检验 L2 目标/理论, 但不拥有 L2 主观终裁权。

### l0_cfl_subject -[grounds_deterministic_facts_for]-> l2_cfl_subject

condition: L2 主观裁决需要 schema、hash、权限、测试、沙盒等确定性事实

value_effect: L0 提供可判定事实底座; L2 不能违背 L0 宪法约束。

### l0_cfl_subject -[constrains_execution_boundary_for]-> l1_cfl_subject

condition: L1 要授予通信权限、操作控制权限、资源消耗权限或执行动作

value_effect: L0 约束 L1 的物理/代码/权限边界; 未知或证据缺失默认 block。

### l1_cfl_subject -[requests_deterministic_check_from]-> l0_cfl_subject

condition: 经验判断必须落到可执行边界、schema、hash、probe 或本地测试

value_effect: L1 不能用经验趋势覆盖 L0 确定性失败。

### l2_cfl_subject -[competes_theory_with]-> l2_cfl_subject

condition: 两个 L2 目标/理论/主观解释互相冲突

value_effect: 进入理论竞争与实践检验设计; 无人/EFL 裁决时 hold。

### l1_cfl_subject -[coordinates_runtime_value_with]-> l1_cfl_subject

condition: 同层 CFL 之间请求通信反馈、信息渠道、预算、deadline、事件 trace

value_effect: 由 L1 Value 做资源/反馈门控, 并将结果写回 State/Evolution。

### l0_cfl_subject -[validates_contract_with]-> l0_cfl_subject

condition: 同层 L0 CFL 之间交换 schema、identity、authz、message、sandbox、PG 约束

value_effect: 由确定性检查裁决; 不能引入主观解释。

### external_cybernetic_information -[provides_evidence_to]-> l2_l1_l0_cfl_subject

condition: 外部工具、SaaS、模型输出、网页、日志、第三方 app 状态进入系统

value_effect: 只能作为 evidence/candidate; 需经 Relation 和 Value 后才可影响权限、资源或目标。

## 分层定义

Value 不是 Goal、KPI、reward、验收标准或结果评分。Value 是主体对 Relation 变化的方向性判断: 是否值得、是否向上、是否符合主体、是否产生长期正反馈、是否值得付出代价、是否应当继续演化。

Value 既在目标之前, 也在目标之中, 也在结果之后:

- legislative: 什么是最高利益, 什么不能牺牲。
- prior: 当前先做什么, 为什么先做, 以什么代价做。
- process: 执行是否偏离, 是否出现正负反馈, 是否继续投入或止损。
- result: 是否完成真实价值, 不是形式完成。
- evolution: 实践是否改写认知、目标、约束和下一轮演化。

Value 来源必须同时记录:

- top_down_higher_order_subject: 更长时间尺度、更大反馈视野、更强生命力的控制论主体赋予方向。
- cost_bearing_certification: 同层级主体必须承担注意力、时间、资源、机会成本和失败风险, 否则只是口号或偏好。
- practice_verification: 实践过程和结果提供最强证据, 但必须跨短期、中期、长期反馈判断。

Value 也有 L2/L1/L0 性质层级:

- L2 Value: 目标与理论裁决。人的目标、上层 AI 目标、同层 CFL 需求进入主观竞争; L2 是形而上抽象理论的淘汰与实践检验设计。
- L1 Value: 资源、权限与 Relation 反馈门控。通信权限、操作控制权限、资源消耗权限、信息渠道接口必须形成可积累的经验数据。
- L0 Value: 宪法确定性门控。schema、hash、测试、沙盒、权限边界必须 100% 可判定; L0 只能不断优化。

## L2 Value: l2_goal_theory_arbitration

value_nature: `subjective_goal_value`
value_axis: `goal_theory_arbitration`
subjectivity: `subjective`
evaluation_mode: `theory_competition`
deterministic: `false`
judge_cfl: `l2-user-subjectivity-value-cfl`
classifier_cfl: `l0-value-layer-classifier-cfl`
default_unknown_action: `needs-human`

L2 Value 裁决目标与理论: 人的目标、上层 AI 目标、同层 CFL 需求发生冲突时, 哪个抽象理论/目标应被保留、淘汰或交给人。

### L2 主观性质阶段性定义

stage_definition_id: `value-l2-subjective-stage-2026-06-11`
stage_definition_file: `/Users/Shared/intelligence-resource-management/runtime/go/postgres-state-cfl/Value/L2-subjective-stage-definition.md`

Value 是控制论系统里的价值裁决权, 但不是一个外置评分器。 CFL 内部 API、函数、schema、permission check、resource limit、state transition guard、test、validator、policy 都可能是 Value, 因为它们在执行裁决。 每个 Value 必须先声明 value_scope: 服务内部 Pattern 还是外部 Relation Pattern; served_subject: 服务人、EFL、内部 CFL 还是外部控制论信息; adjudication_object: 裁决权限、资源、Relation/信息渠道接口、目标、宪法约束、State 迁移或 Evolution 延续。 Value 不是无条件判断; 每次裁决都必须绑定 nature_subject、pattern_ref、state_ref、relation_edge_ref 与 evidence_ref, 以性质主体、Pattern、State、Relation 为条件。 Value 的性质层级决定裁决智能复杂度: L0 交给确定性代码, L1 交给 runtime/经验系统, L2 主观目标、意义、存在价值、长期方向和理论淘汰只能由人或 EFL 最终裁决。 普通 CFL、模型 API 或低阶 agent 只能提供候选、证据、建议和反馈, 不能拥有 L2 最终裁决权。

这一定义确立 L2 Value 的阶段性性质: 它是控制论系统对部分 CFL、个体或集体的存在价值、授权资格、资源资格、Relation 开放资格、State 迁移资格和 Evolution 延续资格的主观裁决权。L2 主观 Value 的最终裁决者只能是人或 EFL; 普通 CFL、模型 API 和低阶 agent 只能提供候选、证据、建议和反馈。


### 动态方向判断模型

Value 不是 Goal、KPI、reward、静态验收或结果评分。Value 是控制论主体在时空实践中, 对目标、约束、代价、时间尺度、主体立场、反馈和意义所做的动态方向判断。

crud_aop_scope:
- create
- read
- update
- delete

spacetime_positions:
- legislative
- prior
- process
- result
- evolution

judgment_inputs:
- goal
- constraint
- cost
- time_scale
- subject_stance
- feedback
- meaning

directional_actions:
- maintain
- change
- invest
- abandon
- evolve
- stop
- turn
- reconstruct

anti_reduction_guards:
- not_goal
- not_kpi
- not_reward_only
- not_static_acceptance
- not_result_score

### 来源 / 代价 / 实践检验

Value 不是封闭主体内部凭空生成的偏好。Value 需要更高阶主体自顶向下赋予方向, 由代价承担获得真实性, 再由实践过程与结果检验、修正和重估。

value_source:
- top_down_higher_order_subject
- cost_bearing_certification
- practice_verification

authority_level:
- higher_order_subject
- cost_bearer
- practice_result
- self_control_kernel

time_horizon:
- short_term
- mid_term
- long_term

cost_required:
- attention
- time
- resource
- opportunity_cost
- failure_risk

evidence_channels:
- source_assignment
- cost_paid
- process_feedback
- result_feedback
- evolution_trace

process_feedback:
- positive_feedback
- negative_feedback
- deviation_signal
- path_quality

result_feedback:
- life_force_delta
- self_control_delta
- future_path_delta
- capability_delta

reversibility: `mixed`

risk_factors:
- external_control_capture
- short_term_metric_capture
- preference_mimicry
- platform_value_injection

### 性质门控

permission_gates:
- identity_T3_dynamic_check
- irreversible_external_action
- human_instruction_override

resource_gates:
- long_horizon_goal_budget
- human_attention_budget
- irreversible_risk_budget

relation_interface_gates:
- human_original_relation
- upper_ai_goal_relation
- peer_cfl_need_relation

goal_sources:
- human_survival_goal
- human_development_goal
- human_upward_vitality
- upper_ai_goal
- peer_cfl_need

### Gate Contract

- human_goal_source_preserved: 人的目标必须保留原话/source/timestamp, 不能被 AI 摘要替代。
- goal_subject_declared: 必须说明目标来自人、上层 AI、同层 CFL 需求或系统宪法。
- theory_competition_recorded: L2 抽象理论冲突必须记录候选、淘汰理由和实践检验方式。
- subjective_not_objectified: 意义、优先级、生命力、身份判断不能伪装成 L0/L1 客观结论。
- irreversible_or_identity_action_needs_human: T3、发布、删除、资金、身份、长期目标改写必须 needs-human。

### Verdict Contract

- allow: 证据充分且边界正确。
- block: 违反本层 Value、Pattern、Relation、权限或证据约束。
- hold: 信息不足、冲突或等待上游 Value。
- needs-human: L2 主观判断、不可逆动作或用户状态风险需要人类裁决。

## L1 Value: l1_resource_relation_feedback_gate

value_nature: `runtime_resource_relation_value`
value_axis: `resource_relation_feedback_gate`
subjectivity: `deterministic`
evaluation_mode: `empirical_accumulation`
deterministic: `true`
judge_cfl: `l1-irm-value-stats-cfl`
classifier_cfl: `l0-value-layer-classifier-cfl`
default_unknown_action: `hold`

L1 Value 裁决资源、权限和 Relation 反馈接口: 是否给通信权限、操作控制权限、资源消耗权限, 以及信息渠道是否足以形成经验累积。


### 动态方向判断模型

Value 不是 Goal、KPI、reward、静态验收或结果评分。Value 是控制论主体在时空实践中, 对目标、约束、代价、时间尺度、主体立场、反馈和意义所做的动态方向判断。

crud_aop_scope:
- create
- read
- update
- delete

spacetime_positions:
- legislative
- prior
- process
- result
- evolution

judgment_inputs:
- goal
- constraint
- cost
- time_scale
- subject_stance
- feedback
- meaning

directional_actions:
- maintain
- change
- invest
- abandon
- evolve
- stop
- turn
- reconstruct

anti_reduction_guards:
- not_goal
- not_kpi
- not_reward_only
- not_static_acceptance
- not_result_score

### 来源 / 代价 / 实践检验

Value 不是封闭主体内部凭空生成的偏好。Value 需要更高阶主体自顶向下赋予方向, 由代价承担获得真实性, 再由实践过程与结果检验、修正和重估。

value_source:
- top_down_higher_order_subject
- cost_bearing_certification
- practice_verification

authority_level:
- higher_order_subject
- cost_bearer
- practice_result
- self_control_kernel

time_horizon:
- short_term
- mid_term
- long_term

cost_required:
- attention
- time
- resource
- opportunity_cost
- failure_risk

evidence_channels:
- source_assignment
- cost_paid
- process_feedback
- result_feedback
- evolution_trace

process_feedback:
- positive_feedback
- negative_feedback
- deviation_signal
- path_quality

result_feedback:
- life_force_delta
- self_control_delta
- future_path_delta
- capability_delta

reversibility: `mixed`

risk_factors:
- external_control_capture
- short_term_metric_capture
- preference_mimicry
- platform_value_injection

### 性质门控

permission_gates:
- communication_permission
- operation_control_permission
- resource_consumption_permission

resource_gates:
- token_budget
- time_deadline
- memory_budget
- storage_budget
- api_cost_budget

relation_interface_gates:
- communication_feedback_interface
- information_channel_interface
- event_trace_interface
- approval_feedback_interface

goal_sources:
- parent_runtime_goal
- peer_cfl_request
- relation_contract_need

### Gate Contract

- permission_grant_declared: allow 必须声明授予哪类通信/操作/资源消耗权限。
- resource_budget_within_relation: token、时间、存储、内存、API 成本必须在 Relation 允许范围内。
- feedback_interface_available: 必须有通信反馈接口和信息渠道接口, 否则 hold。
- empirical_result_accumulates: 运行结果必须进入事件/统计/经验数据, 不能只停留在一次性输出。
- negative_feedback_routes_to_evolution: fail/block/hold 必须能进入 State/Evolution 反馈通道。

### Verdict Contract

- allow: 证据充分且边界正确。
- block: 违反本层 Value、Pattern、Relation、权限或证据约束。
- hold: 信息不足、冲突或等待上游 Value。
- needs-human: L2 主观判断、不可逆动作或用户状态风险需要人类裁决。

## L0 Value: l0_constitution_determinism_gate

value_nature: `deterministic_constitution_value`
value_axis: `constitution_determinism_gate`
subjectivity: `deterministic`
evaluation_mode: `deterministic_optimization`
deterministic: `true`
judge_cfl: `l0-value-cfl`
classifier_cfl: `l0-value-layer-classifier-cfl`
default_unknown_action: `block`

L0 Value 裁决确定性宪法约束: schema、hash、测试、权限边界、沙盒和物理执行是否 100% 可判定; 只能持续优化, 不能主观改写。


### 动态方向判断模型

Value 不是 Goal、KPI、reward、静态验收或结果评分。Value 是控制论主体在时空实践中, 对目标、约束、代价、时间尺度、主体立场、反馈和意义所做的动态方向判断。

crud_aop_scope:
- create
- read
- update
- delete

spacetime_positions:
- legislative
- prior
- process
- result
- evolution

judgment_inputs:
- goal
- constraint
- cost
- time_scale
- subject_stance
- feedback
- meaning

directional_actions:
- maintain
- change
- invest
- abandon
- evolve
- stop
- turn
- reconstruct

anti_reduction_guards:
- not_goal
- not_kpi
- not_reward_only
- not_static_acceptance
- not_result_score

### 来源 / 代价 / 实践检验

Value 不是封闭主体内部凭空生成的偏好。Value 需要更高阶主体自顶向下赋予方向, 由代价承担获得真实性, 再由实践过程与结果检验、修正和重估。

value_source:
- top_down_higher_order_subject
- cost_bearing_certification
- practice_verification

authority_level:
- higher_order_subject
- cost_bearer
- practice_result
- self_control_kernel

time_horizon:
- short_term
- mid_term
- long_term

cost_required:
- attention
- time
- resource
- opportunity_cost
- failure_risk

evidence_channels:
- source_assignment
- cost_paid
- process_feedback
- result_feedback
- evolution_trace

process_feedback:
- positive_feedback
- negative_feedback
- deviation_signal
- path_quality

result_feedback:
- life_force_delta
- self_control_delta
- future_path_delta
- capability_delta

reversibility: `mixed`

risk_factors:
- external_control_capture
- short_term_metric_capture
- preference_mimicry
- platform_value_injection

### 性质门控

permission_gates:
- source_access_permission
- sandbox_permission
- schema_contract_permission

resource_gates:
- cpu_bound
- memory_bound
- filesystem_bound
- process_bound

relation_interface_gates:
- typed_schema_contract
- hash_signature_contract
- test_probe_contract

goal_sources:
- constitution_invariant
- manifest_contract
- deterministic_testset

### Gate Contract

- schema_valid: 输入输出必须满足声明 schema/manifest/contract。
- hash_or_signature_valid: 可哈希对象必须有稳定 hash 或签名证据。
- test_or_probe_passed: 可执行校验、健康探针或本地测试必须通过。
- constitution_constraint_enforced: source_access、身份、sandbox、Relation 权限必须被确定执行。
- no_hidden_allow: 解析失败、未知字段、超时或证据缺失不得默认 allow。

### Verdict Contract

- allow: 证据充分且边界正确。
- block: 违反本层 Value、Pattern、Relation、权限或证据约束。
- hold: 信息不足、冲突或等待上游 Value。
- needs-human: L2 主观判断、不可逆动作或用户状态风险需要人类裁决。


CRUD 接口: 该 CFL 通过 `db_id=cfl_75b51d64b24891b7` 在 PG object graph 中读写三层 Value 门控投影; Value 判定必须带 value_layer, 并关联 PatternRef、Relation edge 与证据, 不能隐藏成模型直觉。
<!-- EGONETICS-CFL-RELATION-GENERATED:END -->
