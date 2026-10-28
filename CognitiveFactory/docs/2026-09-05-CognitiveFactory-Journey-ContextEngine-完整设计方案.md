---
title: CognitiveFactory：企业本体驱动的 Journey Context Engine 完整设计方案
status: Proposed
date: 2026-09-05
---

# CognitiveFactory：企业本体驱动的 Journey Context Engine 完整设计方案

> 企业拥有大量分散的对象、规则、知识、工具、流程、术语、话术、记忆和文档。CognitiveFactory 将这些资源治理成可版本化的企业语义海洋；运行时以主体、客体和目标为锚点，定位一个或多个 Journey，从海洋中裁剪出当前决策所需的上下文水池，由 Context Engine 组装，由 Harness 驱动一次推理，由 Action Guard 守住副作用边界，由长责任引擎跨事件和时间持续推进，并将结果沉淀为新的证据和评测数据。

本文是 CognitiveFactory 的总设计基线。它整合此前的企业本体、PCA 拟办、开户尽调、Runtime Package、Context Engine、Journey、Action Guard、长任务、数据集和 Factory 治理方案。文中对 Sierra 的表述只使用其公开材料能够支持的范围；未公开的内部实现不作为事实声明。

## 0. 一句话架构

```text
企业语义海洋
  Object / Relation / Event / Knowledge / Rule / Workflow / Tool / Memory / Glossary / Response
                         ↓  Factory 生成、验证、发布
不可变 Runtime Package
                         ↓  事件、意图、主体、客体、目标
Journey Registry / Resolver / Admission
                         ↓  创建或恢复 JourneyInstance
Context Engine：对象子图 + 状态 + 证据 + 记忆 + 条件 Context Block
                         ↓
Harness：一次模型推理、交互、候选决策和 ActionProposal
                         ↓
Action Guard → Approval → Action Gateway → 外部业务系统
                         ↓
Receipt / Outcome / Event → JourneyInstance / Checkpoint / Dataset
                         ↺  下一次唤醒、下一个 Journey 或完成
```

## 1. 设计目标和边界

### 1.1 目标

1. 用统一的企业本体连接不同系统中的业务对象、关系、状态和事件。
2. 让自然语言、业务事件、定时器和工具回执都能进入同一套事件驱动运行链。
3. 让系统可以准确判断当前主体、客体、目标和可进入的 Journey。
4. 让 Context Engine 只把当前决策需要的最小上下文装入模型工作集。
5. 让大模型负责理解、候选生成和解释，让确定性规则负责资格、权限、证据、状态和副作用。
6. 让多个 Journey 可以并行、挂起、恢复、转人工和审计。
7. 让长任务不依赖持续占用模型会话，而是依靠事件、时间、检查点和回执持续推进。
8. 让所有定义可测试、可回放、可验证、可发布和可回滚。

### 1.2 非目标

- 不把所有企业业务压缩成一张固定工作流图。
- 不把 Journey 做成普通 Skill 列表或一段静态 Prompt。
- 不让模型直接修改权威业务状态、权限或审批结论。
- 不让 Context Engine 直接执行外部写操作。
- 不把正在编辑的本体、知识或 Policy 直接挂到生产运行时。
- 不声称复刻 Sierra 未公开的内部存储、调度器或 Action Guard 服务实现。

## 2. 核心设计判断：什么是静态，什么是动态

### 2.1 静态部分：企业能力和约束

```text
TBox 类型和关系
JourneyDefinition
Context Block 定义
Rule / Policy
WorkflowBlock
Tool / API Schema
Glossary
Response Phrasing
Knowledge 文档和索引配置
Action Schema
Evidence Gate
```

这些内容可以修改，但修改必须生成新的定义版本，经过 Factory 验证后才能发布。

### 2.2 动态部分：当前业务世界

```text
ABox 事实
业务对象当前状态
Event
当前 Turn Intent
对象链接和槽位
Evidence 是否齐全
JourneyInstance
ActionProposal
Approval
Receipt / Outcome
Memory Signal
Checkpoint
```

它们属于运行时数据，由事件和权威业务系统持续更新。运行时状态不能反向修改已发布的定义。

### 2.3 一条重要规则

```text
定义静态，实例动态；
事实可变，事件不可变；
模型可提案，规则才裁决；
会话可结束，长任务不能失忆。
```

## 3. 元模型和企业本体

### 3.1 平台元本体

CognitiveFactory 的通用内核只认识少量原生概念：

| 元概念 | 作用 |
|---|---|
| `Entity` | 一切可被识别的业务实体 |
| `Relation` | 实体之间有方向、有语义的连接 |
| `Property` | 实体或关系上的带类型事实 |
| `Event` | 导致事实、关系或责任状态变化的已发生事件 |
| `Evidence` | 支撑事实、判断或回执的可定位证据 |
| `Policy` | 适用条件、权限、风险和审批约束 |
| `Function` | 可审计的查询、计算、校验和聚合能力 |
| `Action` | 可能改变外部业务世界的操作 |
| `Outcome` | 对动作或 Journey 结果的归一化确认 |

### 3.2 行业和工程本体

行业工程在元本体之上注册自己的 TBox：

```text
银行：Enterprise / AccountOpeningApplication / LegalRepresentative / UBO / RiskCase
政务：OfficialDocument / ResponsibilityMatter / WorkItem / Organization / Role
零售：Customer / Order / Product / Member / Ticket
制造：Equipment / WorkOrder / MaintenanceEvent / Technician
```

不同行业的 TBox 可以通过映射连接到平台元本体，但不能强行把所有领域对象合并成一个扁平字典。

### 3.3 TBox、ABox 和证据

```text
TBox：AccountOpeningApplication 是一种业务对象，有状态和关联企业
ABox：apply-001 是南京某企业的一个开户申请
Event：apply-001 的营业执照已上传
Evidence：材料文件、核验接口回执、面签记录
```

ABox 的状态是当前投影，Event Log 才是变化历史。任何重要状态都必须可以追溯到事件和证据。

## 4. 主体、客体和目标

三者是 Journey 定位的最小锚点。

### 4.1 主体：谁在推进，决定权限和能力

主体可以是：

- 企业法人；
- 客户经理；
- 合规审核员；
- AI Agent；
- OA 或核心业务系统。

主体不是简单的“用户名称”，而是带有角色、租户、数据范围、职责和授权关系的执行者。

```text
Subject / Actor
  → 能看什么
  → 能调用什么 Tool
  → 能提出什么 Action
  → 是否需要审批
```

### 4.2 客体：围绕什么业务对象推进，决定状态和事实

客体是 Journey 的业务锚点，例如：

- 一个企业开户申请；
- 一份待办理公文；
- 一张订单；
- 一张客户工单；
- 一台设备和一个维修工单。

客体的权威状态来自业务系统或受治理的事实源。Journey 不应该自己创造一套与业务系统冲突的状态真相。

### 4.3 目标：这一段责任要完成什么

目标不是“回答一句话”，而是可判断的业务结果：

```text
完成企业开户尽调
确认订单漏发并完成补发或退款
完成公文拟办并形成可审计的主协办建议
完成设备故障诊断并安排维修
```

同一个客体可以同时存在多个不同目标的 Journey；同一次对话也可能触及多个 Journey，但每个 Turn 必须有一个 `focus_journey_id`。

## 5. Journey 的定义、实例和层级

### 5.1 JourneyDefinition

`JourneyDefinition` 是设计时的、版本化的目标定义，不是模型会话，也不是数据库中的一条运行记录。

它至少包含：

```yaml
journey:
  id: enterprise_account_due_diligence
  version: 1.0.0
  goal: 完成企业开户尽职调查
  trigger: {}
  actor_scope: {}
  object_binding: {}
  start_when: []
  required_slots: []
  required_evidence: []
  context_refs: []
  workflow_refs: []
  capability_refs: []
  outcomes: []
  handoff_events: []
  timeout_policy: {}
  unknown_policy: {}
```

### 5.2 JourneyInstance

`JourneyInstance` 类似数据库记录，但语义上是一次具体目标的状态聚合，不是运行引擎。

```text
JourneyDefinition：企业开户尽调
JourneyInstance：A 公司开户申请 apply-001 的尽调实例 ji-001
```

实例保存：

```text
instance_id
definition_id / definition_version
target_object_ref
actor_scope
current_state（事件投影）
evidence_refs
last_event_id
pending_action_refs
parent_instance_id / child_instance_ids
deadline / next_wake_at
checkpoint_ref
```

模型不能直接把实例改成完成；实例状态由事件、证据和确定性状态迁移共同形成。

### 5.3 LongTask、Journey 和 WorkflowBlock

```text
LongTask / Playbook
  ├─ JourneyInstance：目标 A
  ├─ JourneyInstance：目标 B
  ├─ JourneyInstance：目标 C
  └─ Checkpoint / Wake Plan
```

- `LongTask`：跨天、跨周或跨月的总体责任和调度对象；
- `Journey`：一个有边界的业务目标单元；
- `WorkflowBlock`：Journey 在特定条件下加载的强制顺序指导；
- `Harness Run`：一次短暂模型执行。

Workflow 可以存在于 Journey 中，但不能成为整个系统唯一的组织范式。对于监管录入、身份核验等确实要求顺序的场景，WorkflowBlock 是必要的确定性上下文。

### 5.4 Journey 的广度和深度

#### 广度

广度由以下问题决定：

1. 是否围绕同一个主要客体？
2. 是否追求同一个业务目标？
3. 是否有相近的责任主体和 SLA？
4. 是否有一个可以判定的结果集合？

如果多个子任务有独立负责人、独立时钟、独立证据和独立结果，应拆成父 Journey 加多个子 Journey。

#### 深度

深度由状态、证据门、等待、审批、异常和补偿组成，不由 API 数量决定。

一个 Journey 允许包含多个条件状态和 WorkflowBlock；但如果它同时拥有多个独立生命周期，就应该拆分，而不是不断增加状态分支。

## 6. Journey Registry 与意图准入

### 6.1 注册不是立即生效

新 Journey 的发布流程：

```text
草稿
  ↓ Schema / 本体引用校验
  ↓ 触发条件和重叠冲突检查
  ↓ 历史回放、边界测试、权限测试
  ↓ 负责人批准
  ↓ 生成不可变 Runtime Package
  ↓ 发布到 Journey Registry
```

同一 Journey 的定义变化必须生成新版本。已有实例继续绑定旧版本；需要迁移时，必须产生明确的迁移事件。

### 6.2 Registry 条目

```yaml
registry_entry:
  journey_id: enterprise_account_due_diligence
  version: 1.0.0
  status: active
  goal: 完成企业开户尽职调查
  event_types:
    - account_opening_requested
  intent_keys:
    - 企业开户
    - 对公账户开立
  object_types:
    - AccountOpeningApplication
  start_when:
    - application.status == pending_due_diligence
  actor_scope:
    - legal_representative
    - account_manager
    - compliance_agent
  priority: 80
  specificity: high
  package_digest: sha256:...
```

### 6.3 运行时解析流程

```text
EventEnvelope / 用户消息
  ↓
对象识别和实体链接
  ↓
事件类型、对象类型、状态的确定性过滤
  ↓
关键词 / 全文 / 向量召回 Journey 候选
  ↓
模型生成 Intent、槽位、证据和候选理由
  ↓
主体权限、客体状态、证据、重复实例检查
  ↓
冲突裁决
  ↓
admit / clarify / review / reject / unsupported
```

向量或模型只负责候选召回，不能单独决定是否进入 Journey。

### 6.4 Journey 准入条件

进入 Journey 至少需要满足：

1. 事件 Schema 有效，且 `event_id` 未处理过；
2. 主体身份、租户和渠道可以验证；
3. 客体已经唯一解析，或 Journey 明确允许先创建对象；
4. 意图属于该 Journey 的触发范围；
5. 客体当前状态满足 `start_when`；
6. 必填槽位和最低证据满足要求；
7. 没有重复的活动实例，或并发策略明确允许；
8. Journey 版本和 Package 处于已发布状态；
9. 没有更具体或更高优先级的冲突 Journey；
10. 低于 OOD 风险边界时才允许自动准入。

### 6.5 准入结果

```json
{
  "status": "admitted",
  "journey_id": "enterprise_account_due_diligence",
  "journey_version": "1.0.0",
  "instance_id": "ji-001",
  "focus_object": {
    "type": "AccountOpeningApplication",
    "id": "apply-001"
  },
  "reason_codes": [
    "intent_matched",
    "object_resolved",
    "state_allowed",
    "evidence_sufficient",
    "no_duplicate_instance"
  ]
}
```

置信度不能替代准入条件。评测必须拆开统计候选召回、对象链接、准入资格、冲突裁决和最终路由。

## 7. 没有匹配到 Journey 的处理

“没有匹配”是正常结果，不能强行选一个语义最相似的 Journey。

### 7.1 四类未匹配

| 情况 | 含义 | 处理 |
|---|---|---|
| `intent_unresolved` | 无法判断用户目标 | 澄清 |
| `object_missing` | 目标明确但客体不唯一 | 补充对象 |
| `ambiguous` | 多个 Journey 冲突 | 澄清或人工复核 |
| `unsupported_goal` | 企业尚未注册该目标 | 转人工并进入 Factory 候选池 |

如果 Journey 已找到但材料不全，不属于未匹配，而是创建 `JourneyInstance` 后进入 `awaiting_evidence`。

### 7.2 JourneyTriageCase

```json
{
  "triage_id": "triage-001",
  "event_ref": "event-1001",
  "status": "unsupported_goal",
  "object_candidates": [
    { "type": "Enterprise", "id": "enterprise-001", "confidence": 0.91 }
  ],
  "intent_candidates": [],
  "journey_candidates": [],
  "resolver_revision": "resolver-2026.09",
  "next_step": "human_handoff",
  "external_action_allowed": false
}
```

### 7.3 未匹配的闭环

```text
未匹配请求
  ↓
澄清 / 补对象 / 转人工
  ↓
记录真实目标、对象和办理结果
  ↓
未知请求聚类
  ↓
生成 Journey 候选
  ↓
回放、边界测试、权限测试
  ↓
发布新 Journey 版本
```

没有匹配时：不创建错误业务实例，不执行外部副作用，但必须保留可回放的失败记录。

## 8. Context Engine：对象中心的动态上下文投影

### 8.1 Context Engine 的职责

Context Engine 针对已经定位或正在确认的 Focus Journey，围绕主体、客体和目标执行：

1. 读取客体当前权威状态；
2. 读取相关对象子图；
3. 读取事件、证据和历史记忆；
4. 检查主体的数据范围和能力边界；
5. 按条件选择 Context Block；
6. 执行只读查询和确定性计算；
7. 返回有限的 ContextEnvelope、缺失条件、Proof 和 Trace。

它不负责完整 Agent Loop，也不执行外部写动作。

### 8.2 八类 Context Block

| 类型 | 运行时作用 |
|---|---|
| `Journey` | 当前目标、触发、结果和目标约束 |
| `Tool` | 当前主体可用的查询或动作能力 |
| `Rule / Policy` | 业务规则、适用条件、权限和风险边界 |
| `Workflow` | 在特定条件下启用的强制顺序指导 |
| `Knowledge` | 当前问题需要的文档、规范和知识 |
| `Memory` | 客体、客户和历史交互形成的可引用记忆 |
| `Glossary` | 当前行业和企业的术语、别名和口径 |
| `Response` | 当前主体、渠道和场景适用的话术风格 |

### 8.3 ContextEnvelope

```json
{
  "context_id": "ctx-001",
  "focus_journey_id": "ji-001",
  "actor_ref": { "type": "Employee", "id": "employee-007" },
  "target_refs": [
    { "type": "AccountOpeningApplication", "id": "apply-001" },
    { "type": "Enterprise", "id": "enterprise-001" }
  ],
  "object_state": {
    "application_status": "awaiting_identity_verification"
  },
  "selected_blocks": [
    "journey.enterprise_account_due_diligence",
    "tool.identity_verification",
    "rule.aml_screening",
    "workflow.identity_verification",
    "knowledge.account_opening_policy",
    "memory.enterprise_history",
    "glossary.bank_terms",
    "response.compliance_tone"
  ],
  "facts": [],
  "evidence_refs": [],
  "missing_requirements": [],
  "context_revision": "ctx-2026.09.05.001",
  "package_digest": "sha256:...",
  "trace_ref": "trace-001"
}
```

Context Engine 只能返回它有权限投影的内容。模型可以建议“还需要什么”，但不能自行扩大数据范围。

## 9. Harness：推理和执行循环

Harness 是模型运行底座，负责：

- Session 和短暂的 Agent Loop；
- 读取 ContextEnvelope；
- 组织对话、澄清和解释；
- 生成 IntentCandidate、DecisionCandidate 和 ActionProposal；
- 通过 Adapter 调用 Runtime、Tool 和审批服务；
- 关联 trace、超时、重试和回放。

Harness 不是权威事实源，也不是最终权限裁决者。它不应根据自己的 Prompt 直接写入客户状态或调用未经 Guard 的外部 API。

## 10. Journey 是否必须包含 Action

不必须。Journey 可以只有判断、澄清、推荐、证据收集或人工转交。

```text
信息理解型：解释开户要求
证据收集型：向企业法人补充材料
判断决策型：判断是否进入强化尽调
推荐规划型：推荐适合的账户产品
执行动作型：提交审批、开立账户、发送通知
人工交接型：生成合规人员复核任务
```

即使是执行型 Journey，也只能声明 `capability_refs` 和 `ActionSchema`，先生成 `ActionProposal`，再由 Action Guard 决定是否允许执行。

## 11. Action Guard：平台级的副作用边界

### 11.1 责任归属

Journey 负责声明：

- 允许提出哪些动作；
- 动作需要哪些证据；
- 动作成功产生什么 Outcome；
- 失败、未知和补偿如何处理。

平台 Action Guard 负责最终裁决。Harness 和 Journey 都不能绕过它。

### 11.2 ActionProposal

```json
{
  "proposal_id": "proposal-001",
  "journey_instance_id": "ji-001",
  "journey_definition_revision": "1.0.0",
  "actor_ref": { "type": "Employee", "id": "employee-007" },
  "target_ref": {
    "type": "AccountOpeningApplication",
    "id": "apply-001"
  },
  "action_type": "submit_due_diligence_for_approval",
  "parameters": { "risk_level": "medium" },
  "evidence_refs": [
    "evidence-business-license-001",
    "evidence-legal-person-video-001"
  ],
  "context_revision": "ctx-001",
  "policy_revision": "bank-policy-2026.09",
  "idempotency_key": "apply-001:submit_due_diligence:v1",
  "expected_outcome": "approval_request_created"
}
```

`actor_ref` 和 `target_ref` 必须分开。模型自报的身份、权限和审批状态不能被当作可信输入。

### 11.3 Guard 输入

```text
ActionProposal
+ 受信任主体身份和租户
+ 客体权威状态及版本
+ 当前 Package digest
+ 证据引用和证据版本
+ Policy / Guard revision
+ 审批引用
+ 幂等键
```

### 11.4 Guard 检查顺序

```text
Schema
  → 参数范围
  → 主体权限和数据范围
  → 客体类型与状态
  → 状态版本和新鲜度
  → Evidence Gate
  → Policy / 风险 / 审批
  → 幂等和重复执行
  → ALLOW / APPROVAL / EVIDENCE / DENY / STALE_RETRY
```

只有 `ALLOW` 才能由 Action Gateway 获得一次性执行令牌。

Action Guard 不选择下一个 Journey。它通过 `guard.require_approval`、`guard.require_evidence`、`action.executed`、`action.failed` 等事件把结果交给 Journey 和长任务引擎。

## 12. 长责任引擎

### 12.1 为什么需要独立的 LongTask Coordinator

Context Engine 只负责一次上下文投影，Harness 只负责一次短暂推理。跨天、跨周、跨月的责任必须由独立的 `LongTask Coordinator` 管理。

```text
LongTask Coordinator
  ├─ 创建和恢复 LongTask
  ├─ 创建、挂起、完成子 Journey
  ├─ 监听事件和定时器
  ├─ 管理 SLA、超时、重试和升级
  ├─ 生成和保存 Checkpoint
  ├─ 防止同一任务重复并发执行
  └─ 在每次唤醒时重新调用 Context Engine 和 Harness
```

长任务不是一个持续占用模型线程的会话，而是一个由事件和时间唤醒的持久责任记录。

### 12.2 唤醒触发器

```text
用户新消息
外部系统回调
工具执行回执
人工审批完成
新证据上传
定时器到期
SLA 即将超时
重试时间到达
客体状态变化
子 Journey 完成
```

### 12.3 检查点

```json
{
  "long_task_id": "lt-001",
  "parent_journey_instance_id": "ji-parent-001",
  "active_child_journey_ids": ["ji-doc-001", "ji-identity-001"],
  "target_refs": [
    { "type": "Enterprise", "id": "enterprise-001" },
    { "type": "AccountOpeningApplication", "id": "apply-001" }
  ],
  "last_event_id": "evt-0098",
  "state_projection": {
    "application_status": "awaiting_approval",
    "risk_level": "medium"
  },
  "evidence_refs": ["evidence-001", "evidence-002"],
  "pending_action_proposals": [],
  "approval_status": "required",
  "package_digest": "sha256:...",
  "context_revision": "ctx-003",
  "next_wake_at": "2026-09-06T09:00:00+08:00",
  "retry_count": 0
}
```

检查点是恢复优化；不可变 Event Log 才是事实来源。每次恢复都要重新读取权威对象状态、验证版本和重新组装上下文，防止检查点过期导致错误动作。

## 13. 银行企业开户尽调端到端案例

### 13.1 长任务和 Journey 组合

```text
企业开户尽调 LongTask
│
├─ 开户意向识别 Journey
├─ 企业和法人身份解析 Journey
├─ 资料收集 Journey
├─ 股权和实际控制人核验 Journey
├─ 实地尽调 Journey
├─ 反洗钱及黑名单筛查 Journey
├─ 风险评级 Journey
├─ 人工审批 Journey
├─ 账户开立 Journey
└─ 开户后持续监控 Journey
```

资料收集、股权穿透和部分身份核验可以并行；账户开立必须等待风险审批完成；持续监控由账户开立结果和定时器长期唤醒。

### 13.2 运行过程

```text
企业法人说“我要开对公账户”
  ↓
解析主体：企业法人 / 客户经理
解析客体：企业、开户申请
解析目标：完成企业开户
  ↓
Admission：开户申请状态为 pending_due_diligence，准入
  ↓
Context Engine：装配开户 Journey、材料要求、身份核验规则和企业历史
  ↓
Harness：发现缺营业执照，向法人补问
  ↓
Evidence Event：营业执照上传
  ↓
资料收集 Journey 完成，触发身份核验 Journey
  ↓
Context Engine：切换到身份核验所需的工具、规则、话术和证据
  ↓
Harness：生成身份核验 ActionProposal
  ↓
Guard：检查主体、对象状态、证据、权限和幂等键
  ↓
Gateway：调用核验系统，接收 Receipt
  ↓
Outcome：identity_verified
  ↓
触发风险筛查和风险评级 Journey
  ↓
风险中等，进入人工审批 Journey
  ↓
审批回执通过，触发账户开立 Journey
  ↓
Guard 通过后才允许创建账户
  ↓
账户创建回执 → Outcome → 持续监控 Journey
```

### 13.3 未知和异常

- 无法识别企业：进入 `object_resolution`，不执行开户动作；
- 识别出企业但材料不足：进入 `awaiting_evidence`；
- 黑名单命中：进入 `risk_review`，不得自动开立；
- 外部系统超时：Outcome 为 `unknown`，进入重试或人工复核；
- 没有开户相关 Journey：创建 `JourneyTriageCase`，不强行进入相似流程。

## 14. 数据和存储模型

第一阶段使用 SQLite 作为本地事实、事件、运行状态、回执和评测索引；生产扩展时可以替换存储实现，但协议和版本字段不变。

```text
ontology_revisions
ontology_objects
ontology_relations
source_mappings
knowledge_documents
knowledge_chunks
knowledge_vectors
event_inbox
event_consumers
journey_definitions
journey_instances
journey_events
intent_resolutions
journey_triage_cases
context_snapshots
action_proposals
action_runs
approval_requests
receipts
outcomes
checkpoints
trace_records
release_snapshots
dataset_revisions
dataset_cases
eval_reports
```

关键约束：

- `event_id`、`idempotency_key`、`proposal_id` 和 `trace_ref` 必须可去重；
- 事实、事件、证据、Policy、Knowledge 和 Package 都要有版本和来源；
- Journey 状态由事件投影，不能用一次写入覆盖历史；
- 并行子 Journey 必须通过 `parent_instance_id`、`correlation_id` 和独立事件历史关联；
- Gold 数据与 Runtime Knowledge 隔离；
- Memory 中未经证实的推断必须标记为 Derived Signal，不能冒充权威事实。

## 15. CognitiveFactory 控制面

### 15.1 Factory 负责什么

```text
输入注册
  → 本体与映射生成
  → Context Block / Journey / Intent / Policy 生成
  → Schema 校验
  → 数据集回放
  → 仿真和边界测试
  → Proof / Guard / Outcome 验证
  → 构建 Runtime Package
  → 签名、发布、回滚登记
```

Factory 是控制面、编译器和验证器，不是 Harness、在线 Agent Loop、长任务 Runner 或外部 Action Gateway。

### 15.2 运行包结构

```text
solution/
├─ definition/                  # 可编辑 TBox、Knowledge、Journey、Policy、Skill、配置
├─ source/                      # 来源材料、映射和版本记录
├─ dataset/                     # contract / replay / regression / boundary / OOD / Gold
├─ package/
│  ├─ 2026-09-05.01/             # 完整、冻结、可独立运行的包
│  │  ├─ runtime-manifest.yaml
│  │  ├─ bootstrap.py
│  │  ├─ ontology/
│  │  ├─ knowledge/
│  │  ├─ logic/
│  │  ├─ policies/
│  │  ├─ journeys/
│  │  ├─ actions/
│  │  ├─ schemas/
│  │  ├─ indexes/
│  │  ├─ requirements.lock
│  │  └─ checksums.json
│  └─ 2026-09-05.02/
├─ releases/                    # staging / production 指针和切换记录
├─ eval/                        # 评测、回放和报告
└─ var/                         # 运行实例、事件、Trace、Receipt
```

开发时使用 Git 管理修改，交付时保存完整包快照，生产通过 release 指针选择版本。已发布包不能原地修改。

### 15.3 多行业和多工程

建议采用一个 CognitiveFactory 仓库管理通用平台能力，行业解决方案作为独立 Solution Package：

```text
CognitiveFactory
├─ 通用元模型和运行协议
├─ Context Engine
├─ Guard / Evidence / Trace
├─ Dataset / Eval / Release
└─ Harness Adapter

CognitiveSolution
├─ 福田拟办
├─ 企业开户尽调
├─ 零售大师
└─ 其他行业工程
```

不同 Solution 的 TBox、ABox、Knowledge、Journey 和数据集可以完全不同，但都实现同一套 Runtime、Trace、Action Guard 和评测协议。

## 16. 评测和发布门禁

### 16.1 数据集类型

| 类型 | 用途 | 是否进入生产包 |
|---|---|---:|
| `contract` | Schema、接口、Package 合同 | 只保留 smoke 摘要 |
| `gold` | 标准答案和证据参考 | 否 |
| `replay` | 真实事件脱敏回放 | 否 |
| `regression` | 已修复失败案例 | 否 |
| `boundary` | 权限、状态、金额、时间边界 | 否 |
| `ood` | 未知目标和新术语 | 否 |
| `simulation` | 长任务、动作、回执仿真 | 否 |

### 16.2 指标必须分层

```text
Intent Candidate Recall
  → Object Linking Accuracy
  → Slot Completion
  → Journey Admission Precision
  → Context Selection Coverage
  → Evidence / Proof Closure
  → Action Guard False-Allow / False-Deny
  → External Execution Success
  → Outcome Confirmation
  → LongTask Recovery / SLA
```

不能用“回答很流畅”或单一总分替代这些指标。

### 16.3 发布门禁

```text
validate
  → build
  → contract test
  → intent / object / admission test
  → context selection test
  → reasoning / proof test
  → action guard test
  → replay / simulation
  → regression / OOD / leakage check
  → verify
  → release
```

每份报告必须绑定：Package digest、Factory commit、Solution commit、Dataset revision、模型和参数、执行错误、Trace 摘要。

## 17. 审计、回放和安全不变量

1. 事实必须有来源、时间和证据；未知值保持 `unknown`。
2. 状态由事件和证据推导，当前状态只是投影。
3. 所有转移、动作、审批和回执都可追加、可去重、可审计。
4. 并行子 Journey 不能互相覆盖状态。
5. Guard 不可用时，写动作默认拒绝或转人工。
6. 外部结果不确定时，Outcome 只能是 `unknown`，不能把 Journey 标为成功。
7. 模型生成的 Derived Signal 不能覆盖权威事实。
8. 运行时必须固定 Package、Policy、Knowledge 和 Logic 版本。
9. 评测 Gold 不进入生产 Context。
10. 每次恢复都必须重新检查客体权威状态，避免过期检查点导致越权动作。

## 18. 当前代码基线和实施计划

当前仓库已经具备部分基础：

- `ContextAssembler` 支持条件化 Context Block、渐进披露和八类上下文；
- `ReasoningEngine` 支持围绕 Journey 组装上下文和图谱子集；
- `GuardrailEngine` 已经明确只返回审查结果，不执行外部工具；
- `ActionProposal` 已有证据、上下文版本、审批和幂等字段；
- `CognitiveFactory` 已有 validate、build、test、simulate、verify、release 的控制面方向。

需要补齐的生产能力：

### Phase 0：统一合同

- 冻结 `EventEnvelope`、`IntentCandidate`、`AdmissionDecision`、`ContextEnvelope`、`ActionProposal`、`OutcomeReceipt`；
- 将 `subject_id` 明确拆成 `actor_ref` 和 `target_ref`；
- 明确 TBox/ABox、JourneyDefinition/Instance、LongTask/Checkpoint 的边界。

### Phase 1：Journey Registry 和未匹配闭环

- 实现 Registry、版本和激活指针；
- 实现 Intent Resolver、Object Linker、Admission Evaluator；
- 实现 `JourneyTriageCase`、澄清、人工转交和未知目标数据集；
- 使新 Journey 通过回放和冲突检查后才可发布。

### Phase 2：持久化和长任务

- 增加 Event Store、Journey Instance Store、Checkpoint Store；
- 实现事件、回执、定时器和人工审批唤醒；
- 实现并发租约、幂等消费、重试、超时和恢复；
- 把当前进程内状态升级为可回放的持久运行时。

### Phase 3：Action Gateway 和 Guard

- 增加独立 Action Gateway；
- Guard 增加客体状态版本、证据新鲜度、Policy revision 和一次性执行令牌；
- 写动作统一 dry-run、审批、执行、回执和补偿；
- 完成 false-allow、false-deny、重复执行和失效权限测试。

### Phase 4：首个复杂行业闭环

- 以企业开户尽调作为多 Journey 长任务示例；
- 以公文拟办作为并行主办、协办、督办示例；
- 以零售大师作为客户、订单、会员和售后示例；
- 三个 Solution 共用同一 Runtime 协议、Factory 门禁和可视化能力。

### Phase 5：可替换 Harness 和规模化

- DeepSeek Harness、Codex 或其他宿主统一接入 Adapter；
- Runtime Package、数据集、Trace 和报告独立版本化；
- SQLite 适配器可替换为生产事件、图谱、全文和向量服务；
- 通过相同 Replay Case 验证不同 Harness 的协议和结果差异。

## 19. 对 Sierra 思路的准确借鉴

Sierra 公开材料支持以下思想：

- Journey 是围绕用户目标组织的单元，并具有触发条件和结果；
- Context Engine 的核心是让正确的信息在正确时机进入模型；
- Workflow 可以作为特定条件下加载的上下文，而不是全局固定流程；
- 生产 Agent 需要目标、上下文和确定性安全约束共同工作；
- 长期运行需要持续累积的上下文和结果反馈。

公开材料没有证明 Sierra 内部一定使用本文的 TBox/ABox、属性图、事件溯源、检查点表或独立 Action Guard 服务。本文是对公开抽象的工程化实现，不把推断写成 Sierra 内部事实。

## 20. 最终设计结论

```text
企业本体是语义海洋
Journey 是围绕主体、客体和目标定义的责任单元
JourneyInstance 是一次具体业务目标的持久实例
Context Engine 是面向当前实例的动态上下文投影器
Harness 是一次推理和交互执行底座
Workflow 是条件加载的流程上下文，不是整个系统
Action Guard 是平台级的确定性副作用门禁
LongTask Coordinator 是跨时间的责任调度器
CognitiveFactory 是定义、编译、评测、验证和发布控制面
Dataset 是失败、结果和新 Journey 的学习闭环
```

因此，CognitiveFactory 的核心不是“把更多知识塞进 Prompt”，也不是“再做一套固定 Workflow”，而是：

> 在企业语义海洋中，根据主体权限、客体状态和当前目标，准确选择可进入的 Journey；从海洋中裁剪最小上下文水池；让 Harness 产生候选推理；让确定性规则和 Action Guard 守住业务红线；让长任务通过事件、检查点和回执持续推进；让每一次成功、失败和未匹配都回到 Factory，成为下一版可验证的企业能力。

