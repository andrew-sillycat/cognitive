# Journey 元数据定义

设计契约 v0.1 · 2026-09-17 · 待业务评审

适用于：企业材料 → 候选 Journey → 专家审查 → Journey 设计 → 应用组合。

本文定义我们的通用工作台制品，不代表 Sierra 官方内部 schema。它是目标数据契约，尚未替换现有 people/builder.mjs 的 0.3 原型结构。

## 1. Journey 的定义与粒度

**Journey 是围绕一个业务对象、为达成一个可验证目标而定义的业务行为契约。它规定适用范围、启动条件、所需上下文、允许的决策与行动、状态变化、结果证据和责任边界。**

一个 Journey 应有独立的目标、责任与结束条件。目标不同、执行周期不同或失败处理独立时，应拆成多个 Journey，用事件协同。一个 Journey 可以包含多个状态和可选行动，不要求固定顺序，也不要求每次都调用工具。

例：“设备报修受理”与“维修结果验收”有不同目标、责任人和完成证据，应分别定义。收集设备编号、核验归属、发建单通知通常是前者内部的决策或行动。

三种制品必须区分：

| 对象 | 含义 | 关键标识 |
|---|---|---|
| JourneyCandidate | 从材料整理或由专家提出的候选，可缺字段、有冲突 | candidate_id、revision |
| JourneyDefinition | 经逐步完善的业务定义，可被多个应用引用 | journey_id、version |
| JourneyInstance | 某个具体业务对象的一次目标执行 | instance_id、definition_ref、subject_ref |

定义状态与执行状态分开。Definition 的 draft/reviewed/released 不等于 Instance 的 waiting/succeeded/failed。

## 2. 顶层元数据

类型约定：Ref = 稳定 ID + 固定版本；PredicateRef = 经审查的条件定义引用；字段路径采用 JSON Pointer。未明确的信息为 unknown，不以空串、0 或 false 代替。

“建候选”只需少量字段；“设计审核”完成业务边界；“发布校验”补齐机器可验证契约。发布条件不意味着当前原型已经具备发布能力。

| 分组 | 字段 | 类型 | 含义与约束 | 要求阶段 |
|---|---|---|---|---|
| 标识 | schema_version | string | 元数据结构版本，与业务定义版本分开 | 建候选 |
| 标识 | journey_id | string | 稳定 ID，改名不改 ID；候选接受时生成 | 接受候选 |
| 标识 | version | string | 业务定义版本，发布后不可原地修改 | 接受候选 |
| 标识 | name | string | 业务可读名称，例如“设备报修受理” | 建候选 |
| 标识 | summary | string | 一句话解释处理什么事 | 设计审核 |
| 标识 | domain、tags | string、string[] | 业务领域和检索标签，不决定执行逻辑 | 可选 |
| 目标 | intent.goal | string | 要实现的业务结果，避免只描述操作 | 建候选 |
| 目标 | intent.business_value | string | 为什么值得开展，如减少受理遗漏 | 设计审核 |
| 目标 | intent.in_scope、out_of_scope | string[] | 负责什么、不负责什么 | 设计审核 |
| 对象 | subjects.primary_type_ref | Ref | 主要业务对象类型，如 ServiceRequest；不放具体客户 ID | 设计审核 |
| 对象 | subjects.related_types | object[] | 相关对象类型、关系、用途与基数 | 按需 |
| 对象 | subjects.instance_key | string[] | 运行时如何定位同一个目标，如 tenant + request_id + goal_key | 发布校验 |
| 人与责任 | responsibility.owner_role_ref | Ref | 谁对业务结果负责 | 设计审核 |
| 人与责任 | responsibility.participants | object[] | 谁申请、提供证据、作决定、审批、执行 | 设计审核 |
| 人与责任 | responsibility.escalation_role_ref | Ref | 异常移交给谁 | 设计审核 |
| 范围 | applicability | object | 组织、地区、产品、渠道、语言、有效时间的适用约束 | 设计审核 |
| 启动 | activation.triggers | object[] | 事件、人工请求或定时触发，引用载荷契约 | 设计审核；发布前形式化 |
| 启动 | activation.eligibility | PredicateRef | 满足哪些前提可以启动；未知时如何补证 | 发布校验 |
| 启动 | activation.reentry | object | 去重键、重复触发处理、冷却期、是否允许并发重入 | 发布校验 |
| 上下文 | context.requirements | object[] | 为每项判断所需的最少事实，含类型、来源、新鲜度和未知处理 | 设计审核；发布前形式化 |
| 上下文 | context.block_refs | object[] | 引用哪个 Context Block 版本，在什么状态和条件下提供 | 按需 |
| 行为 | behavior.initial_state | string | 实例起始状态 | 发布校验 |
| 行为 | behavior.states | StateDefinition[] | 有界状态、进入要求、等待与退出约束 | 设计审核；发布前形式化 |
| 行为 | behavior.transitions | TransitionDefinition[] | 事件 + 条件 + 证据 → 目标状态 | 发布校验 |
| 决策 | decisions | DecisionDefinition[] | 在哪个状态、依据哪些事实和政策、产生哪些候选或选择 | 按需；可为空 |
| 行动 | actions | ActionDefinition[] | 允许提出和执行的动作、工具引用、确认要求和回执契约 | 按需；可为空 |
| 结果 | outcomes.success | OutcomeDefinition[] | 可接受的结果、判定条件、事件及必需证据 | 设计审核；发布前形式化 |
| 结果 | outcomes.failure、cancellation | object[] | 失败和取消的条件、处置、责任与结果记录 | 设计审核 |
| 结果 | outcomes.metrics | object[] | 指标定义、分子分母、观察时间窗；与是否完成分开 | 可选 |
| 异常 | exception_policy | object | 未知、阻断、超时、重试、人工移交策略 | 设计审核；发布前形式化 |
| 协同 | relations | JourneyRelation[] | 父子、并行、接续关系，事件关联和结果汇合规则 | 按需；可为空 |
| 依据 | provenance | object | 字段级来源、推断、专家补充、冲突与未解决问题 | 建候选 |
| 治理 | governance | object | 制品状态、创建修改记录、审核记录、变更说明 | 接受候选 |
| 验证 | validation | object | 场景用例、预期结果、版本绑定的验证记录与发布门槛 | 发布校验 |

## 3. 五个必须结构化的子契约

### A. 来源与字段审查

来源不是定义上的一个网址列表。工作台必须能回答：“这个字段为何如此定义，依据哪一段材料，谁作了什么判断？”

MaterialRef：

- material_id、revision、content_hash：标识原始材料及不可变修订。
- locator：文字行号/段落、PDF 页码与选区、录音起止时间、图片坐标等定位信息。
- quote：可审查摘录；对转写、OCR 保留原文件引用及派生文本版本。

FieldAssertion：

| 字段 | 定义 |
|---|---|
| field_path | 对应定义字段，如 /intent/goal；数组项需稳定 ID，避免排序后错位 |
| value | 材料整理出的或专家提出的值；未知值可为 null |
| basis | source_explicit / inferred / expert_authored |
| source_refs | 具体 MaterialRef 列表；专家补充可以没有材料，但需理由 |
| confidence | 可选；有模型提取时记录分值、方法与模型版本，不作为审批依据 |
| review_status | pending / accepted / rejected / needs_evidence / conflict |
| reviewed_by、reviewed_at、rationale | 谁确认、何时确认、为什么采用；自动生成不能填成人类审核 |

provenance 同时保存 origin_candidate_refs、field_assertions、conflicts、open_questions。多个材料对同一规则给出不同值，保存各自断言和裁决依据；不可按出现频率自动决定企业政策。引用的材料更新后产生影响检查，旧发布版本仍引用旧材料快照。

**来源证据与执行证据分开：SOP 证明规则的出处；API 回执或客户确认，才证明某次业务动作已发生。**

### B. 状态、事件与证据

StateDefinition：id、name、purpose、entry_predicate_ref、required_evidence_refs、allowed_decision_ids、allowed_action_ids、terminal_kind。

terminal_kind = non_terminal / success / failure / cancelled。非终态必须绑定等待超时策略、未知路径和阻断路径；适用时可以引用共享异常策略。

TransitionDefinition：id、from_state、event_type_ref、guard_ref、required_evidence_refs、to_state。每个引用都必须可解析；目标只能是已定义状态。同一事件命中多条互斥迁移时应报冲突或有显式优先级。

EventTypeRef 声明事件名、版本、载荷 schema 和可信生产方。实际 Event 存在运行层，至少包含 event_id、occurred_at、received_at、source、actor_ref、subject_ref、correlation_id、payload、evidence_refs。重复 event_id 不重复迁移或写业务系统。

EvidenceRequirement：id、description、schema_ref、accepted_sources、subject_binding、freshness、verification_rule_ref。不能只凭一个名为“receipt”的字符串就信任业务完成；必须匹配当前对象、动作和有效期。

状态从事件与已验证证据投影得到。等待补证、等待人工批准和被规则阻断应可见；不同 Journey 实例独立记录状态。

### C. 上下文与决策

ContextRequirement：id、fact_path、value_type、source_ref、freshness、required_for、on_missing、access_policy_ref。required_for 指向哪些决策或动作；未知事实不自动补成“否”。

ContextBlockBinding：block_id、version、purpose、state_ids、disclosure_predicate_ref。授权由权限系统和动作护栏执行，不能把“披露这个 Block”当成执行许可。

DecisionDefinition：id、question、state_ids、input_refs、mode、policy_refs、output_schema_ref、unknown_target。

mode 可为 deterministic / model_assisted / human。模型可归类、提出候选方案及理由；价格、资格、权限等约束须由版本化政策和执行护栏核验。低置信度是否移交由业务规则决定，不能用置信度代替授权。

八类 Context Block（Journey、Memory、Knowledge、Tool、Rule/Policy、Workflow、Glossary、Response）是可引用的并列资产，不要求每个 Journey 都包含八种。若需要提供 Journey Block，它通过 definition_ref 引用 JourneyDefinition，避免维护第二份业务逻辑。客户记忆按对象与权限读取，不复制到每个 Journey 定义。

### D. 行动与结果

ActionDefinition：id、purpose、tool_ref、input_bindings、output_schema_ref、side_effect、guard_refs、permission_ref、confirmation、approval_policy_ref、idempotency_key_template、timeout、retry_policy_ref、on_error、receipt_requirement_ref、success_event_ref。

- side_effect 可区分 read / write / external_notification；工具能力和副作用必须明确。
- confirmation 明确谁必须同意、同意覆盖哪个动作及参数、何时失效。需要审批的动作还要绑定真实审批契约。
- 写操作必须定义幂等、防止重复执行以及失败/结果未知后的对账路径。不可简单把所有超时当作未执行并重试。
- 可补偿动作引用补偿方案；不可补偿动作明确移交、核对与后续处置，不承诺自动回滚。

OutcomeDefinition：id、description、predicate_ref、event_type_ref、required_evidence_refs、terminal_state_id。

运行次序：动作提案 → 条件、权限及确认检查 → 执行或等待批准 → 记录回执 → 形成事件 → 按结果规则判断是否完成。提出动作或发送“处理成功”的话术不构成结果证据。

一个 Journey 可以有多个合规结果。例如取消订阅处理中，客户接受有效挽留方案或明确要求后完成取消，都可能是服务目标的完成；挽留率作为业务指标单独计算。是否可计费属于应用/商业契约，应另行绑定结果，不默认所有 success 都收费。

### E. 协同与验证

JourneyRelation：id、target_definition_ref、kind、trigger_event_ref、correlation_key、join_policy、on_child_failure。kind 可为 child / parallel / follows；独立生命周期的状态不得相互覆盖。并行关系需要明确是否等待全部、任一或特定结果。

TestCaseRef：id、version、purpose、sealed_inputs_ref、expected_states、expected_actions、expected_outcomes。测试输入为脱敏或合成数据，预期结果由业务契约给出，不能直接复制本次模型输出。

ValidationRunRef：id、definition_version、dependency_lock_ref、suite_version、runner_version、executed_at、results_ref。报告区分结构检查、条件用例、模型对话测试与真实集成测试，不能将条件测试通过说成整个 Agent 已验证。

## 4. 从材料到可发布定义的分层要求

| 层级 | 最少应具备 | 允许的缺口 |
|---|---|---|
| 候选 | candidate_id、revision、name、goal、字段来源或专家提出理由、待办 | 对象、角色、规则等可以 unknown；不可用于执行 |
| 已接受草稿 | journey_id、version、候选引用、专家接受记录 | 可继续完善，接受候选不等于批准政策 |
| 已审核定义 | 目标范围、对象、责任、启动、成功/退出、上下文、行为与异常说明；关键冲突有裁决 | 技术绑定未完成时不能发布运行 |
| 可发布制品 | 条件/状态/事件/证据可校验、依赖固定版本、所需工具与权限绑定、版本化审核记录、相应测试通过 | 阻断问题不得遗漏；无动作的 Journey 不强制虚构工具集成 |

Definition 状态建议：draft → in_review → reviewed → released → deprecated。退回审查回到 draft。任何语义或依赖变更使对应审核和测试过期；released 内容不可覆盖，修改产生新版本。

部署是 ApplicationRelease 的状态，不能仅因 Journey 标记 released 就认为应用已经在运行。草稿可提前导出，制品必须带 readiness 和 unresolved_issues。

PLM/业务专家首次只需确认八个业务问题：**名称、目标、对象、触发、责任人、完成标准、不可越过的规则、来源依据。** 工作台据此展示候选，其余字段按缺口逐步引导补齐，不把完整元数据表一次性变成必填表单。

## 5. 与应用、运行实例的关系

ApplicationDefinition 持有应用目标、用户/渠道、入口 Journey、journey_refs、系统适配器映射。一个应用可包含多个 Journey；同一个 Journey 版本可被多个应用引用。不要在 Journey 上设置唯一必填 application_id。

ApplicationRelease 固定所有 Journey、Block、政策、工具适配器和测试的版本/内容摘要，形成可回放的依赖锁定清单。应用与运行系统负责执行时权限、凭据和数据隔离。

JourneyInstance 持有 instance_id、definition_ref、application_release_ref、subject_ref、correlation_id、event_log_ref、evidence_refs、action_receipts、current_state_projection、started_at、ended_at。真实客户事实、动作结果和当前执行状态不写入定义。

## 6. 对现有工作台的字段映射

以下是后续迁移设计，不是已经完成的代码修改。

| 当前 people/builder.mjs | 目标契约 | 需要补充 |
|---|---|---|
| id / version / name / domain | journey_id / version / name / domain | schema_version、业务摘要、治理记录 |
| goal | intent.goal | 业务价值、范围与非目标 |
| subject_type | subjects.primary_type_ref | 对象模型版本、关联对象、实例识别键 |
| owner_role / participant_roles | responsibility | 角色引用、决策/审批职责、异常负责人 |
| trigger.event / condition | activation | 多触发、载荷契约、去重与重入 |
| block_ids | context.block_refs | 版本、用途、按状态披露、事实契约 |
| 单个 guard | decisions / actions 的条件和护栏 | 每个动作分别授权；避免全局布尔值代替执行权限 |
| success / failure / cancellation | outcomes | 类型化的结果证据、分支结果与责任 |
| timeout_hours / retry_limit / unknown_policy | exception_policy + 状态/动作覆盖项 | 不同等待和动作的不同策略 |
| relations | relations | 固定版本、关联键、汇合规则、子任务失败处置 |
| sources 字符串 + intake 候选 refs | provenance | 合并字段级来源与审核，使定义独立导出后仍可追溯 |
| cases / snapshots | validation / 版本制品 | 实际测试范围、版本锁定、审核与测试失效机制 |
| 无完整状态图；evaluate 只判行动条件与结果 | behavior | 显式状态、事件迁移和证据验证；不得把现有条件预览当成运行时 |

下一步页面应围绕这些业务分组引导专家审查；存储和执行契约再依据本定义细化为 JSON Schema。本文不声称已有机器 schema 校验器或发布运行平台。
