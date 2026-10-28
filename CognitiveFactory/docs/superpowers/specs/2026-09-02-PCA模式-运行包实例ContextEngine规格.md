# PCA Context Engine 模式：运行包实例规格

状态：Superseded by [Horizon 式长任务与 Journey 协同：Context Engine 落地规格](./2026-09-02-Horizon式长任务与Journey协同-落地规格.md)  
日期：2026-09-02  
适用场景：企业开户尽职调查（可扩展到贷款审批、理赔、采购、客户投诉等长任务）

## 1. 文档目的

本规格定义一个按 PCA Context Engine 运行边界落地的 Runtime Package Instance（运行包实例）：

- 企业本体、规则、工具、知识和 Journey 定义在发布时固化为可移植运行包；
- 每次业务办理创建一个持久化运行包实例，绑定主体、客体和目标；
- 每条消息或业务事件只驱动一次可追溯的上下文组装与推理；
- 大模型只生成候选意图、候选下一 Journey、证明和 ActionProposal；
- 权限、状态迁移、证据门槛、幂等写入和外部副作用由确定性守门裁决；
- 外部系统回执形成 OutcomeReceipt，回写客体状态，继续下一 Journey；
- 所有事件、证据、决策和回执可重放、评估和审计。

本文件是运行时和接口规格，不是对 PCA 领域代码的复制，也不是把全部企业流程改写为固定工作流。

## 2. 设计结论

### 2.1 PCA 模式的可复用部分

现有 PCA Context Engine 已验证以下边界，运行包实例沿用其形状：

1. 运行时显式接收数据根目录、案例库路径、模型和提供商配置；
2. 知识版本、配置版本和数据指纹在运行结果中可追踪；
3. 凭证只在执行时注入，不进入运行包制品；
4. 案例状态进入独立 Store，而不是写入不可变制品；
5. 领域适配器负责把通用引擎接到既有责任、知识和模型链路；
6. 推理结果必须投影为可审计的事实、决策、提案和追踪信息。

### 2.2 不复用的部分

PCA 的责任路由和盲评逻辑属于现有领域适配器，不直接成为通用 Journey 引擎。新的银行开户尽调运行包只复用接口边界和生命周期，不复制 PCA 的领域判断、文件结构或数据表。

### 2.3 Journey 不是固定 Workflow

Workflow 只描述必须遵守的顺序约束；Journey 描述“围绕某个业务目标，在某个主体权限下，推动某个客体状态变化”的可复用业务场景。

- JourneyDefinition：无状态的场景定义；
- JourneyRun：一次 Journey 的运行实例；
- WorkflowBlock：Journey 中必须按序执行的局部约束；
- Plan：当前事实下由模型提出的候选路径；
- Journey Graph：可选 Journey 之间的有向图；
- Guard：决定候选路径和 Action 是否允许落地。

因此，整体不是一条写死的流程，而是“受约束的 Journey 图 + 运行时状态和证据驱动的选择”。

## 3. 术语与边界

| 术语 | 定义 | 时态 | 是否可写 |
|---|---|---|---|
| RuntimePackage | Factory 生成并签名的本体、Journey、上下文块、规则和函数清单 | 设计时 | 否 |
| RuntimePackageInstance | 运行包在一个租户中的可审计运行容器 | 运行时 | 是 |
| LongTaskCase | 围绕一个长期业务目标的案件 | 运行时 | 是 |
| Subject | 当前执行者或责任角色，决定权限与可用能力 | 运行时 | 是 |
| CoreObject | 被办理、状态会变化的业务客体 | 运行时 | 是 |
| Goal | 本次办理要达成的业务结果 | 运行时 | 是 |
| JourneyDefinition | 一类场景的目标、触发器、证据门槛、可选上下文和转移条件 | 设计时 | 否 |
| JourneyRun | JourneyDefinition 的一次运行实例 | 运行时 | 是 |
| ContextBlock | 可按条件加载的本体、工具、规则、知识、记忆等片段 | 设计时/运行时投影 | 定义只读 |
| ContextEnvelope | 给一次推理的最小、带版本和排除项的上下文水池 | 运行时 | 否 |
| ReasoningInstance | 一次模型推理及其结构化输出 | 运行时 | 追加 |
| ActionProposal | 推理提出的外部动作候选 | 运行时 | 追加 |
| GuardDecision | 确定性权限、政策、证据和幂等校验结果 | 运行时 | 追加 |
| OutcomeReceipt | 外部系统执行结果及状态变化证明 | 运行时 | 追加 |
| RuntimeEvent | 不可变事件日志中的一条事件 | 运行时 | 追加 |

## 4. 总体架构

~~~text
                    CognitiveFactory（控制平面）
  本体/规则/工具/知识/术语/话术/Journey
              │ validate → build → test/simulate → verify → release
              ▼
       RuntimePackage（不可变、可签名、可回滚）
              │ instantiate
              ▼
 ┌────────────────────────────────────────────────────────────┐
 │ RuntimePackageInstance（运行平面）                         │
 │  EventStore + CaseStore + ObjectGraph + EvidenceStore       │
 │                                                            │
 │  消息/事件 → Subject/Object/Goal Resolver                  │
 │           → Journey Resolver                               │
 │           → Context Projector（最小上下文水池）             │
 │           → Reasoning Harness（模型候选与证明）             │
 │           → Deterministic Guard（权限/政策/状态/幂等）      │
 │           → Action Gateway（需要时才执行）                  │
 │           → OutcomeReceipt → 状态回写 → 下一 Journey        │
 └────────────────────────────────────────────────────────────┘
              │
              ▼
  银行核心、征信/工商/制裁查询、影像系统、人工审批、消息渠道
~~~

### 4.1 控制平面与运行平面

控制平面生成、验证和发布制品；运行平面只加载已发布制品并处理实例数据。运行平面不得修改制品中的本体、规则、权限或 Journey 定义。

### 4.2 Context Engine 的职责

Context Engine 不是一个只负责存记忆的数据库，也不是直接执行所有动作的工作流引擎。它负责：

1. 读取事件和实例快照；
2. 解析主体、客体和目标；
3. 选择可进入的 Journey；
4. 从企业语义海洋投影最小上下文；
5. 调用模型生成候选推理、下一 Journey 和 ActionProposal；
6. 调用确定性 Guard 进行裁决；
7. 持久化证明、决策、提案和结果；
8. 根据结果生成后续事件。

外部写入由 Action Gateway 执行；没有通过 Guard 的提案不得执行。

## 5. 核心数据模型

### 5.1 不可变运行包

~~~yaml
RuntimePackage:
  package_id: bank-kyc
  package_version: 0.1.0
  artifact_id: cf-artifact-20260902-001
  artifact_digest: sha256:...
  ontology_revision: bank-ontology-20260901
  policy_revision: aml-policy-20260901
  context_types:
    - object
    - tool
    - rule
    - workflow
    - knowledge
    - memory
    - glossary
  journey_definitions:
    - kyc-intake
    - kyc-document-review
    - kyc-ubo-verification
    - kyc-on-site-check
    - kyc-risk-screening
    - kyc-approval
    - kyc-account-opening
    - kyc-post-opening-monitoring
  function_manifest_digest: sha256:...
  guardrail_digest: sha256:...
  signature:
    algorithm: ed25519
    key_id: factory-release-key-01
~~~

制品不得包含：客户事实、案例事件、会话记忆、访问令牌、数据库连接、模型密钥、外部系统句柄。

### 5.2 运行包实例

~~~yaml
RuntimePackageInstance:
  instance_id: rpi_01J...
  tenant_id: bank-nanjing
  package_id: bank-kyc
  package_version: 0.1.0
  artifact_digest: sha256:...
  status: active
  state_version: 17
  created_at: 2026-09-02T10:00:00+08:00
  last_event_id: evt_...
  data_root: /var/lib/cognitivefactory/instances/rpi_01J
  case_store: sqlite:///.../case.db
~~~

实例只允许追加事件和产生新版本快照。任何状态修改必须由事件归因，不能直接覆盖历史值。

### 5.3 长任务案件

~~~yaml
LongTaskCase:
  case_id: case_kyc_0001
  instance_id: rpi_01J...
  case_type: enterprise_account_opening
  subject_refs:
    - type: enterprise_legal_representative
      id: person_001
      role: applicant
    - type: bank_customer_manager
      id: employee_017
      role: responsible_operator
    - type: kyc_agent
      id: agent_kyc_01
      role: automated_reviewer
  core_object_ref:
    type: enterprise_account_application
    id: app_0001
  related_objects:
    - type: enterprise
      id: company_001
    - type: bank_account
      id: account_pending_0001
  goal:
    goal_id: complete_enterprise_kyc
    success_states:
      - approved
      - rejected
      - manual_review_required
  status: active
  active_journey_runs: []
  state_version: 17
~~~

### 5.4 JourneyDefinition

~~~yaml
JourneyDefinition:
  journey_id: kyc-document-review
  version: 0.1.0
  name: 资料核验
  goal: 判断企业开户资料是否齐全、真实、有效
  triggers:
    - event_type: application_submitted
    - event_type: document_uploaded
  subject_requirements:
    allowed_roles:
      - kyc_agent
      - compliance_reviewer
    required_scopes:
      - kyc.document.read
      - kyc.document.verify
  core_object_types:
    - enterprise_account_application
  entry_states:
    - documents_collecting
    - documents_pending_review
  exit_outcomes:
    - documents_complete
    - documents_missing
    - suspected_fraud
  required_evidence:
    - business_license
    - legal_representative_identity
    - articles_of_association
  context_blocks:
    - id: kyc-document-sop
      type: workflow
      when: subject.role == kyc_agent
    - id: document-verification-tools
      type: tool
      when: subject.scope contains kyc.document.verify
    - id: document-policy
      type: rule
      when: object.application_type == enterprise
  candidate_next_journeys:
    - kyc-ubo-verification
    - kyc-document-recollection
    - kyc-manual-review
  transition_guards:
    - all_required_evidence_present
    - no_unresolved_high_risk_finding
~~~

JourneyDefinition 只声明目标、适用范围、证据和可选后继；它不保存某个企业的当前状态，也不直接调用外部系统。

### 5.5 JourneyRun

~~~yaml
JourneyRun:
  journey_run_id: jr_0007
  definition_id: kyc-document-review@0.1.0
  parent_case_id: case_kyc_0001
  subject_ref:
    type: kyc_agent
    id: agent_kyc_01
  core_object_ref:
    type: enterprise_account_application
    id: app_0001
  status: active
  current_state: verifying
  required_evidence:
    - business_license
    - legal_representative_identity
  evidence_refs:
    - ev_001
    - ev_002
  candidate_next_journeys: []
  current_plan_ref: plan_0009
  state_version: 4
~~~

### 5.6 事件和证据

~~~yaml
RuntimeEvent:
  event_id: evt_0009
  event_type: document_uploaded
  aggregate_ref:
    type: enterprise_account_application
    id: app_0001
  subject_ref:
    type: bank_customer_manager
    id: employee_017
  occurred_at: 2026-09-02T10:12:00+08:00
  causation_id: msg_0008
  correlation_id: case_kyc_0001
  payload:
    document_type: business_license
    document_id: doc_001
  evidence_refs:
    - ev_001
  idempotency_key: bank-nanjing:doc_001:uploaded:v1
  source:
    system: document-service
    version: 3.2.1

EvidenceRef:
  evidence_id: ev_001
  type: scanned_document
  uri: object-store://...
  sha256: ...
  captured_at: 2026-09-02T10:11:58+08:00
  authority: document-service
  verification_status: verified
  retention_class: kyc-7-years
~~~

证据只引用不可变内容。模型的判断可以引用证据，但不能把推断写成客观事实。

## 6. 企业开户尽调的 Journey 图

### 6.1 业务对象状态

核心客体是“企业开户申请”，企业、法定代表人、股权结构、账户和尽调报告是关联对象。开户申请的状态由事件和回执驱动：

~~~text
draft
  → submitted
  → documents_collecting
  → documents_pending_review
  → identity_pending
  → ownership_pending
  → on_site_pending
  → risk_screening
  → approval_pending
  → account_opening
  → approved
       └→ monitoring
  → rejected / manual_review_required / suspended
~~~

状态迁移由客体的状态机和证据门槛共同决定，不能由模型自由改写。

### 6.2 多 Journey 组合

~~~text
J0 开户意图确认
 │
 ├──J1 资料收集 ─────────────┐
 ├──J2 法定代表人身份核验 ────┤ 可并行
 └──J3 UBO/股权穿透 ─────────┘
             │
             ▼
       J4 实地经营核查
             │
             ▼
       J5 AML/制裁/涉诈筛查
             │
       ┌─────┴─────┐
       ▼           ▼
 J6 普通审批    J7 强化尽调/人工复核
       │           │
       └─────┬─────┘
             ▼
       J8 账户开立
             │
             ▼
       J9 开户后持续监测
~~~

图中的连线是允许的 Journey 转移，不是每个案件都必须走完的固定顺序。J2 发现复杂股权时可以创建额外的股权穿透子 Journey；J5 发现高风险时可以跳转 J7；J1 资料缺失时可回到补件 Journey，而不是重置整个案件。

### 6.3 Journey 选择规则

运行时对每个候选 Journey 计算：

~~~text
eligible =
  trigger_match
  AND core_object_type_match
  AND object_state_in(entry_states)
  AND subject_scope_satisfies
  AND required_evidence_available
  AND transition_policy_allows
~~~

模型可以排序和解释候选，但不能放宽上述条件。没有匹配 Journey 时，实例进入“未覆盖场景”队列，转临时 Plan 或人工处理，不得猜测性执行写操作。

## 7. 上下文组装规格

### 7.1 输入

一次组装由以下输入确定：

- 当前 RuntimePackageInstance 和最新快照；
- 触发事件及其证据；
- Subject 身份、角色、租户和权限范围；
- CoreObject 当前权威状态；
- Goal 及完成条件；
- 当前和候选 JourneyDefinition；
- 版本、时间、地域和合规策略。

### 7.2 七类上下文块

| 类型 | 过滤维度 | 开户尽调示例 |
|---|---|---|
| 对象 | 客体类型、关系、状态 | 企业、申请、法定代表人、UBO |
| 工具/API | 主体权限、Journey 能力、环境 | OCR、工商查询、制裁名单查询 |
| 规则/政策 | 地区、产品、风险等级、生效期 | AML、异地开户、限额政策 |
| 流程/SOP | Journey、阶段、必须顺序 | 面签、双人上门、审批顺序 |
| 知识 | 目标、对象属性、问题类型 | 开户材料说明、产品适配知识 |
| 记忆 | 租户、对象、案件、时间范围 | 企业历史开户、历史补件和沟通 |
| 术语/话术 | 渠道、角色、品牌、语言 | 客户经理说明口径、合规提示语 |

证据是独立的 Evidence Plane，由事件引用；它不是可被相似度召回替换的普通知识块。

### 7.3 主体、客体、目标的三重消减

~~~text
企业语义海洋
   │
   ├─ Subject Lens：谁在做？能看什么、调用什么、批准什么？
   ├─ Object Lens：正在办理哪个客体？它现在是什么状态？
   └─ Goal Lens：本次要达成什么结果？哪些信息与结果无关？
          │
          ▼
      Journey 选择
          │
          ▼
      ContextEnvelope（最小上下文水池）
~~~

主体决定能力和权限边界，客体决定事实和状态，目标决定信息相关性；三者缺一不可。

### 7.4 ContextEnvelope

~~~yaml
ContextEnvelope:
  envelope_id: ctx_0010
  instance_id: rpi_01J...
  case_id: case_kyc_0001
  journey_run_id: jr_0007
  goal:
    id: complete_enterprise_kyc
    current_subgoal: verify_documents
  subject_scope:
    subject_id: agent_kyc_01
    role: kyc_agent
    allowed_actions:
      - document.read
      - document.verify
      - case.request_missing
    denied_actions:
      - account.create
      - account.freeze
      - approval.finalize
  object_slice:
    application_id: app_0001
    authoritative_state: documents_pending_review
    facts:
      - business_license_uploaded
      - legal_representative_identity_pending
  context_blocks:
    - id: document-verification-sop
      type: workflow
      revision: 12
    - id: kyc-document-policy
      type: rule
      revision: 9
    - id: ocr-and-document-tools
      type: tool
      revision: 4
  evidence_refs:
    - ev_001
    - ev_002
  excluded:
    - unrelated_product_catalog
    - account_freeze_api
    - retail-customer-policy
  unknowns:
    - beneficial_owner_not_verified
  envelope_digest: sha256:...
~~~

同一个企业案件在“客户经理收集资料”和“合规 Agent 风险筛查”两个 Journey 中，主体透镜不同，得到的工具和规则不同；客体仍是同一开户申请，但状态和证据切片随事件变化。

## 8. 推理与确定性守门

### 8.1 ReasoningInstance

模型输出必须是结构化候选：

~~~yaml
ReasoningInstance:
  reasoning_id: rsn_0012
  envelope_id: ctx_0010
  model:
    provider: configured-at-runtime
    model_id: configured-at-runtime
  candidates:
    intent:
      label: missing_identity_document
      confidence: 0.91
    next_journeys:
      - journey_id: kyc-document-recollection
        rationale: legal_representative_identity_pending
    actions:
      - action_id: request_missing_document
        arguments:
          document_type: legal_representative_identity
  proof:
    evidence_refs:
      - ev_001
      - ev_002
    assumptions:
      - identity_document_not_received
  status: candidate
~~~

推理结果不是事实、不是权限、不是执行结果。低置信度或证据不足时必须显式返回 unknown。

### 8.2 GuardDecision

守门至少检查：

1. 主体是否具备该工具和动作范围；
2. 客体是否处于允许的状态；
3. Journey 转移是否存在于已发布图；
4. 所需证据是否完整、来源可信、未过期；
5. 规则和政策是否在生效期且适用于该对象；
6. 是否命中高风险、制裁、欺诈或人工审批条件；
7. 是否存在相同幂等键的已执行动作；
8. 是否违反数据最小化、脱敏、租户隔离和留痕要求。

~~~yaml
GuardDecision:
  decision_id: gd_0013
  proposal_id: ap_0013
  result: allowed | denied | needs_approval
  checks:
    permission: pass
    object_state: pass
    evidence_gate: fail
    policy: pass
    idempotency: pass
  reasons:
    - missing: legal_representative_identity
  required_approval:
    role: compliance_reviewer
  decided_by: deterministic-guard-v1
  guard_revision: guard-20260901
~~~

### 8.3 ActionProposal 与执行

动作分为：

- Read Action：查询外部事实，可在权限和速率限制通过后执行；
- Human Action：请求客户补件、分派人工、发起审批；
- Write Action：创建账户、修改限额、冻结账户、发送正式通知，必须经过 Guard、审批（如需要）和幂等执行器。

模型不可直接获得写权限。Action Gateway 只接受已允许且带幂等键的提案。

## 9. OutcomeReceipt 与闭环

~~~yaml
OutcomeReceipt:
  receipt_id: out_0021
  proposal_id: ap_0020
  action_type: document_query
  execution_status: succeeded
  external_system:
    name: enterprise-kyc-service
    request_id: req_8842
    response_hash: sha256:...
  before:
    application_state: identity_pending
  after:
    application_state: identity_verified
  produced_events:
    - event_type: identity_verified
      event_id: evt_0022
  evidence_refs:
    - ev_009
  executed_at: 2026-09-02T11:03:00+08:00
~~~

回执处理事务必须完成：

1. 保存回执和外部引用；
2. 追加产生的领域事件；
3. 按客体状态机更新新版本快照；
4. 重新计算当前 JourneyRun 的退出条件；
5. 解析下一组可进入 Journey；
6. 生成下一次上下文组装请求；
7. 记录关联的 causation_id 和 correlation_id。

没有回执的 ActionProposal 状态只能是 proposed、denied 或 pending_approval，不得标记为 succeeded。

## 10. 运行时接口

接口名称可映射为 Python、HTTP 或消息接口，语义必须保持一致。

### 10.1 创建实例

~~~text
POST /v1/runtime-package-instances
输入：tenant_id、package_id、package_version、root_case、initial_event
输出：instance_id、case_id、artifact_digest、state_version
~~~

规则：只允许已发布且签名有效的 RuntimePackage；重复的初始幂等键返回原实例。

### 10.2 追加事件

~~~text
POST /v1/runtime-package-instances/{instance_id}/events
输入：RuntimeEvent
输出：event_id、new_state_version、affected_journeys
~~~

规则：事件只追加；检查 correlation_id、causation_id、对象版本和幂等键。

### 10.3 解析 Journey

~~~text
POST /v1/cases/{case_id}/journeys/resolve
输入：event_id、subject_ref、goal_ref
输出：candidate_journeys、selected_journey、reasons、blocked_conditions
~~~

### 10.4 获取上下文

~~~text
POST /v1/journey-runs/{journey_run_id}/context
输入：event_id、token_budget、redaction_profile
输出：ContextEnvelope、envelope_digest、excluded、unknowns
~~~

### 10.5 运行推理

~~~text
POST /v1/journey-runs/{journey_run_id}/reason
输入：envelope_id、model_profile
输出：ReasoningInstance、candidate_next_journeys、ActionProposal
~~~

### 10.6 守门和执行

~~~text
POST /v1/action-proposals/{proposal_id}/guard
POST /v1/action-proposals/{proposal_id}/execute
POST /v1/action-proposals/{proposal_id}/outcome
~~~

execute 只能接收 GuardDecision.result 为 allowed 且审批条件满足的提案。

### 10.7 重放

~~~text
POST /v1/cases/{case_id}/replay
输入：event_range、package_digest、model_mode、side_effect_mode=disabled
输出：状态轨迹、上下文摘要、决策差异、证据覆盖和守门差异
~~~

## 11. 持久化规格

首个实现使用 SQLite，生产环境可替换为兼容的关系数据库。表结构至少包括：

| 表 | 关键字段 | 约束 |
|---|---|---|
| runtime_package_instance | instance_id、tenant_id、artifact_digest、state_version | 实例唯一 |
| long_task_case | case_id、core_object_ref、goal、status | 案件唯一 |
| subject_binding | case_id、subject_id、role、scopes | 权限版本化 |
| business_object | object_type、object_id、state、version | 状态单调版本 |
| journey_run | journey_run_id、definition_id、state、status | 可并行 |
| runtime_event | event_id、type、aggregate_ref、causation_id、correlation_id | 追加不可变 |
| evidence | evidence_id、sha256、authority、verification_status | 内容寻址 |
| context_envelope | envelope_id、digest、block_revisions、excluded | 可重建 |
| reasoning_instance | reasoning_id、envelope_id、model_ref、proof | 候选追加 |
| action_proposal | proposal_id、idempotency_key、status | 幂等唯一 |
| guard_decision | decision_id、proposal_id、guard_revision、result | 不可覆盖 |
| outcome_receipt | receipt_id、proposal_id、external_ref、status | 回执唯一 |
| audit_trace | trace_id、span、input_digest、output_digest | 可追踪 |

### 11.1 并发和幂等

- 以 case_id 的 state_version 做乐观锁；
- 相同 correlation_id 的事件可并行读取，但状态提交按版本排序；
- 相同 action_type、object_ref、idempotency_key 的动作只允许一次成功执行；
- 超时、重试和人工接管必须追加事件，不得删除原事件；
- 读操作可以重试，写操作必须先查询执行记录再重试。

### 11.2 快照与重放

快照只是加速结构，不是事实来源。事实来源是 RuntimeEvent 和 Evidence。任意快照都必须能由事件重放得到；重放时默认关闭外部副作用。

## 12. PCA 适配器规格

### 12.1 适配器职责

PCAContextEngine 作为既有责任路由运行时的适配器，保留现有的：

- 显式 data_root、case_db_path 和运行时配置；
- 知识指纹、配置修订和数据平面版本；
- RoutingCaseStore 等案例持久化边界；
- 模型客户端在执行时解析；
- 对结果、证明和审计轨迹的投影。

### 12.2 统一接口

~~~python
class ContextEngineAdapter:
    def run_case(
        self,
        *,
        instance_id: str,
        case_id: str,
        event_id: str,
        context_envelope: "ContextEnvelope",
        execution_mode: str = "proposal_only",
    ) -> "ReasoningResult":
        ...
~~~

PCA 适配器可以在内部调用现有的 run_case 链路，但必须把结果映射为 ReasoningInstance、Decision、ActionProposal 和 AuditTrace。银行开户适配器应实现同一接口，内部使用银行对象图、KYC 查询和 AML 规则。

### 12.3 凭证和外部句柄

凭证、数据库连接、HTTP 客户端和模型客户端均由部署环境或租户密钥服务在调用时注入。RuntimePackage、ContextEnvelope 和审计日志中只保存 provider、key_id、请求哈希和脱敏元数据，不保存秘密值。

## 13. 安全与治理不变量

以下不变量必须由代码和测试保证，不能仅依赖提示词：

1. 未知事实不得自动变成通过；
2. Subject 没有 scope 时，工具不会进入 ContextEnvelope；
3. 被排除的工具不能由模型通过名称猜测调用；
4. 客体状态只能由合法事件或已验证回执迁移；
5. 写动作必须有 GuardDecision 和幂等键；
6. 高风险、制裁命中和证据冲突必须转人工或拒绝；
7. 租户、案件和对象之间必须隔离；
8. 所有模型输出都带 envelope_digest、evidence_refs 和模型版本；
9. 所有外部执行都有 OutcomeReceipt；
10. 发布后的 artifact_digest、guard_revision 和 policy_revision 不可隐式改变。

## 14. Factory 生成与发布

每个银行运行包必须通过以下流水线：

~~~text
validate
  → 检查对象类型、Journey 图、上下文块引用、函数清单、规则语法
build
  → 生成 RuntimePackage、清单、摘要和签名
test
  → 单元、契约、状态迁移、权限、幂等、重放测试
simulate
  → 用开户尽调数据集回放正常、缺件、高风险、冲突和人工接管路径
verify
  → 检查证据覆盖、ActionGuard、敏感数据、可移植性和副作用隔离
release
  → 发布版本、灰度范围、回滚版本和变更说明
~~~

### 14.1 制品验收

发布前必须生成：

- package manifest；
- artifact_digest 和签名；
- 本体、规则、Journey、函数和守门修订号；
- 上下文块引用闭包；
- 测试和模拟报告；
- 已知缺口和不适用范围。

## 15. 评估规格

评估不能只看“模型回答是否像人”，至少分开统计：

| 指标 | 说明 |
|---|---|
| Journey 召回率 | 正确候选 Journey 是否被找出 |
| Journey 资格准确率 | 候选是否满足主体、客体、状态和触发条件 |
| 上下文精度 | 必需块是否加载，越权块是否排除 |
| 证据覆盖率 | 决策是否能回指权威证据 |
| 状态迁移准确率 | 是否只发生合法客体状态迁移 |
| Guard 正确率 | 应拒绝动作是否全部拒绝，应放行动作是否未被误拒 |
| 幂等正确率 | 重试是否产生重复副作用 |
| 回放一致性 | 同一制品、事件和输入是否得到一致确定性结果 |
| 人工接管率 | 高风险、未知和冲突场景是否正确升级 |
| 外部执行错误率 | API 超时、拒绝、部分成功和回执缺失 |

模型质量、知识召回和确定性守门必须分开报告，避免用总体成功率掩盖权限或状态错误。

## 16. 分阶段实现

### 第一期：可运行最小切片

目标：证明“一个运行包实例 + 一个案件 + 三个 Journey + 可重放闭环”。

- 实现 RuntimePackageInstance、LongTaskCase、JourneyRun；
- SQLite EventStore 和 CaseStore；
- 主体/客体/目标解析；
- J0 开户意图确认、J1 资料收集、J2 资料核验；
- ContextEnvelope 和七类上下文块；
- proposal_only 模式，外部写动作全部 Mock；
- 事件、证据、推理、Guard 和回执可重放。

### 第二期：复杂 Journey

- 增加 UBO 穿透、实地核查、AML 筛查、普通审批和强化尽调；
- 支持并行子 Journey、超时、重试、补件和人工接管；
- 引入真实只读查询适配器；
- 增加政策生效期、地域和客户分层过滤。

### 第三期：生产治理

- 签名制品、租户密钥服务和生产数据库；
- Action Gateway 的审批、限流、熔断和补偿；
- 灰度发布、回滚和版本共存；
- 数据集沉淀、盲评、回放差异和持续改进；
- 监控指标、告警、审计导出和合规留存。

### 16.1 建议文件落点

~~~text
context_engine/runtime/
  instance.py          # RuntimePackageInstance
  case.py              # LongTaskCase、SubjectBinding、CoreObject
  event_store.py       # 事件追加、幂等、重放
  journey_resolver.py  # Journey 资格和转移
  context_projector.py # ContextEnvelope
  reasoning.py         # 模型候选和证明
  guard.py             # 确定性守门
  outcome.py           # 回执和状态回写

context_engine/adapters/pca/
  instance.py          # 既有 PCA 运行时适配器
  adapter.py           # 统一 ContextEngineAdapter

runtime/data/industries/bank-kyc/
  pack.json
  ontology.json
  journeys.json
  context_blocks.json
  policies.json
  function_manifest.json

tests/runtime/
  test_instance_lifecycle.py
  test_event_replay.py
  test_journey_resolution.py
  test_context_projection.py
  test_guard_idempotency.py
  test_bank_kyc_simulation.py
~~~

## 17. 验收标准

实现完成需满足：

1. 能从已发布 RuntimePackage 创建一个隔离的 RuntimePackageInstance；
2. 能绑定多个 Subject、一个核心开户申请客体和一个长期 Goal；
3. 能追加事件、引用证据并恢复案件状态；
4. 能在同一案件中并行运行多个 JourneyRun；
5. 能根据主体权限、客体状态和目标生成最小 ContextEnvelope；
6. 模型只能产生候选推理、下一 Journey 和 ActionProposal；
7. Guard 能拒绝越权、缺证据、非法状态和重复写入；
8. 外部执行结果能形成 OutcomeReceipt 并产生领域事件；
9. 回执能驱动客体状态和下一 Journey；
10. 关闭副作用后可从事件重放同一案件；
11. PCA 适配器和银行适配器都能实现统一运行接口；
12. 包含完整的制品摘要、证据引用、守门决定和审计追踪。

## 18. 尚未解决的最大问题

本规格可以指导 Runtime Package Instance 的第一版实现，但还不能替代银行正式的 AML/KYC 政策确认。尤其是 UBO 判定、制裁名单来源、影像留存期限、人工审批权限和账户限额规则，必须由南京银行提供可验证的权威数据和版本化政策；在这些输入确认前，系统只能运行沙箱或 proposal_only 模式，不能宣称可直接生产开户。
