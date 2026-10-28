---
title: Sierra ContextEngine 组件设计（CognitiveFactory 实现）
status: Proposed
version: v0.1
date: 2026-08-31
---

# Sierra ContextEngine 组件设计（CognitiveFactory 实现）

## 1. 结论

我们要建设的不是 Sierra 内部系统的复刻，也不是一个把八类 Context 拼进 Prompt 的装配器。

目标组件是一个可发布、可回放、可审计的企业 Context Engine：

```text
Event / Intent
  → Subject / Journey Resolution
  → Condition / Policy Selection
  → Context Projection and Assembly
  → Deterministic Reasoning + Proof
  → Action Proposal
  → Action Guard
  → Harness / Tool Gateway
  → Outcome Receipt / Trace
  → Replay / Evaluation / New Release
```

其中：

- Sierra 公开的八类 Context、Condition、渐进披露、Journey、Trace、Simulation 和 Release Governance，是产品能力参考；
- 企业本体、事实快照、证据闭包、确定性规则、Action Guard、Runtime Package 和协议，是 CognitiveFactory 的工程实现；
- Sierra 未公开的数据库、队列、内部 Agent 调用链、规划算法和事务实现，不写成已知事实。

架构图：[`diagrams/sierra-context-engine-components.html`](diagrams/sierra-context-engine-components.html)

## 2. 产品边界

### 2.1 CognitiveFactory

CognitiveFactory 是设计时控制面：

```text
validate → build → test / simulate → verify → release
```

它负责生产和发布 Runtime Package，不维持业务 Session，不直接调用外部业务写接口。

### 2.2 CognitiveRuntime / ContextEngine

ContextEngine 是运行时确定性语义边界，负责：

- 解析 Intent、主体和 Journey；
- 从已发布 Package 和在线事实快照中选择有限上下文；
- 判断 Condition、Policy、证据和状态迁移是否成立；
- 产出 Context Envelope、Proof、DecisionRecord 和 ActionProposal；
- 对 ActionProposal 做确定性 Guard 裁决；
- 记录 Trace、Outcome 和可回放状态。

ContextEngine 不负责：

- Agent Goal Loop；
- 模型提供商路由；
- 人机交互界面；
- 外部 Tool 的真实执行；
- 在线凭据和生产系统连接池；
- 未经企业平台授权的动作审批。

### 2.3 Agent Harness / Tool Gateway

Harness 是可替换执行外壳，负责 Session、模型调用、Tool 调度、人工审批、幂等执行和回执读取。它消费 ContextEngine 输出，但不能绕过 Action Guard。

## 3. 总体分层

```text
┌─────────────────────────────────────────────────────────────┐
│ 设计时控制面                                                │
│ CognitiveFactory → Verification → Runtime Package Registry │
└─────────────────────────────────────────────────────────────┘
                              ↓ 只读加载
┌─────────────────────────────────────────────────────────────┐
│ CognitiveRuntime 确定性语义边界                             │
│ Intent / Journey / Condition / Context / Proof / Guard      │
└─────────────────────────────────────────────────────────────┘
                              ↓ 允许、审批或拒绝
┌─────────────────────────────────────────────────────────────┐
│ 外部执行平面                                                │
│ Harness → Tool Gateway → Business System → Outcome Receipt  │
└─────────────────────────────────────────────────────────────┘
                              ↓
                   Trace / Replay / Evaluation
```

Runtime Package 与在线事实必须分离：

```text
Runtime Package
  = 不可变语义、规则、契约和验证摘要

Online Fact Snapshot
  = 当前客户、订单、项目、Journey、事件和权限状态
```

## 4. 组件清单

| 组件 | 核心职责 | 输入 | 输出 | 当前状态 |
|---|---|---|---|---|
| `CognitiveFactory` | 校验、构建、仿真、验证和发布 | IndustryPack、Dataset、Source Mapping | Runtime Package、Verification Report、Release Snapshot | 已有基础实现 |
| `RuntimePackageRegistry` | 保存不可变制品、摘要、环境指针和回滚链 | 已验证 Artifact | 指定版本 Package | 已有本地 Release Registry；生产 Registry 待补 |
| `IntentGateway` | 校验调用目标、主体、数据范围、动作范围和预算 | Event、IntentEnvelope、ActorContext | 标准化 ContextRequest | 目标组件 |
| `IdentitySubjectResolver` | 外部身份合并、主体链接、对象范围确认 | external ID、Source、SubjectRef | canonical subject、identity proof | 已有进程内 IdentityResolver；可信身份注入待补 |
| `JourneyOrchestrator` | 选择焦点 Journey、读取状态、应用合法状态迁移 | subject、event、Journey template | focus journey、related journeys、state | 已有单 Journey 状态机；多 Journey 与等待条件待补 |
| `SemanticProjectionStore` | 提供 TBox、ABox、事实快照、关系、Memory 和 Signal | Source Adapter 输出 | 有来源的有限语义子图 | 已有进程内图和 Store；持久化待补 |
| `ContextBlockRegistry` | 管理八类 Context Block 的版本、来源、状态和适用范围 | 已发布 Package | 候选 ContextBlock 集合 | 已有 pack-level blocks |
| `ConditionPolicySelector` | 先判定条件、权限、阶段、证据和披露级别 | runtime context、candidate blocks | included / omitted verdicts | 已有小型确定性 DSL；证据和权限维度待加强 |
| `ContextAssembler` | 组装最小相关集，执行预算和稳定排序 | selected blocks、subgraph、budget | ContextEnvelope、omission trace | 已有基础实现 |
| `ReasoningProofEngine` | 规则裁决、证据闭包、状态资格和解释 | ContextEnvelope、Logic、Policy | DecisionRecord、Proof、ActionProposal | 只有局部 Journey/图推理；通用 Proof Engine 待补 |
| `ActionGuard` | 对写动作做权限、证据、幂等、审批和副作用门禁 | ActionProposal、ActorContext | allow / deny / require_approval | 已有基础实现，不执行工具 |
| `RuntimeProtocolAdapter` | 向任意 Harness 提供稳定协议 | ContextRequest、ReasoningRequest | Context、Proof、Proposal、Trace | 已有 DeepSeek MCP reference adapter |
| `TraceOutcomeStore` | 保存装配、裁决、动作和结果的审计链 | TraceEvent、OutcomeReceipt | ReplayInput、EvaluationCase | 已有本地对象；持久化和聚合待补 |

## 5. 核心对象

### 5.1 IntentEnvelope

Intent 不是任意 Prompt，而是一次运行的授权与语义边界。

```json
{
  "schema_version": "cognitive-intent/1.0",
  "request_id": "req-20260831-001",
  "intent": "advance_sales_opportunity",
  "subject": {
    "type": "Project",
    "id": "project-001"
  },
  "goal": "判断是否可以进入方案确认阶段",
  "actor": {
    "id": "sales:user-018",
    "roles": ["sales_consultant"],
    "authentication_level": "verified"
  },
  "data_scope": ["customer", "project", "interaction"],
  "permitted_actions": ["create_task", "draft_message"],
  "required_evidence": ["customer_requirement", "decision_maker"],
  "context_budget": {
    "max_tokens": 8000,
    "max_hops": 2
  },
  "runtime_version": "retail.customer-journey@1.2.0"
}
```

不变量：

- Intent 只能激活 Package 已发布的能力；
- `permitted_actions` 是上限，不是执行授权；
- `data_scope` 必须与 Actor 权限取交集；
- Runtime 版本在一个 Session 或安全迁移点之前保持固定。

### 5.2 ContextBlock

ContextBlock 是最小发布和选择单元，不等同于一段 Prompt 文本。

```yaml
schema_version: context-block/1.0
id: refund.policy.delivered-missing-item
type: rule_policy
version: 1.3.0
status: released
source:
  source_id: policy:after-sales:refund@7
  observed_at: 2026-08-30T08:00:00+08:00
scope:
  industry: auto_retail
  channel: [web, wechat, callcenter]
when:
  all:
    - path: intent.name
      equals: request_refund
    - path: order.status
      equals: delivered
requires_evidence:
  - order_record
  - delivery_record
  - customer_claim
priority: 90
disclosure:
  level: 1
  mode: on_match
budget:
  estimated_tokens: 420
content_ref: knowledge://after-sales/refund-policy@7#delivered-missing-item
```

每次选择必须产生 verdict：

```text
included
condition_not_met
scope_denied
permission_denied
evidence_missing
status_filtered
budget_exceeded
superseded
```

未进入上下文的 Block 不能静默消失，必须进入 omission trace。

### 5.3 Memory

Memory 必须拆成四类，避免模型推断污染权威状态：

```text
AuthoritativeState  CRM、订单、支付等系统当前事实
EventHistory        下单、付款、沟通、退款、审批和回执
ConversationMemory 会话连续性和短期工作记忆
DerivedSignal       偏好、意向、风险、情绪等推断信号
```

统一记录至少包含：

```yaml
memory_id: memory:customer-001:preference-018
subject_id: customer-001
kind: derived_signal
content: 偏好周六上午试驾
status: asserted
confidence: 0.81
source:
  source_id: conversation:wechat:8891
  source_type: dialogue
  observed_at: 2026-08-30T10:22:00+08:00
derived_by:
  method: model_extraction
  model_revision: model@2026-08-30
validity:
  valid_from: 2026-08-30T10:22:00+08:00
  expires_at: 2026-09-30T10:22:00+08:00
policy:
  usable_for_decision: false
  usable_for_personalization: true
```

`DerivedSignal` 默认不能独立支撑资金、权限、合规和不可逆动作。

### 5.4 ContextEnvelope

```json
{
  "schema_version": "context-envelope/1.0",
  "request_id": "req-20260831-001",
  "runtime_version": "retail.customer-journey@1.2.0",
  "fact_snapshot": "retail-facts@2026-08-31T09:30:00+08:00",
  "focus_journey_id": "journey:project-001:sales",
  "related_journey_ids": ["journey:customer-001:renewal"],
  "subject": {"type": "Project", "id": "project-001"},
  "contexts": {
    "journey": [],
    "tool": [],
    "rule_policy": [],
    "workflow": [],
    "knowledge": [],
    "memory": [],
    "glossary": [],
    "response": []
  },
  "semantic_subgraph": {
    "seed_ids": ["project-001"],
    "max_hops": 2,
    "facts": [],
    "relations": []
  },
  "selection": {
    "included_block_ids": [],
    "omitted": [],
    "used_tokens": 0,
    "token_budget": 8000
  },
  "evidence_refs": []
}
```

### 5.5 Proof 与 DecisionRecord

```json
{
  "schema_version": "reasoning-proof/1.0",
  "proof_id": "proof:project-001:stage-20260831",
  "claim": "project-001 is eligible for proposal_confirmation",
  "verdict": "not_eligible",
  "rules": ["sales-stage-policy@4#proposal-confirmation"],
  "premises": [
    {
      "fact": "Project.stage = requirement_confirmation",
      "source": "crm:project:project-001@20260831T093000+0800"
    }
  ],
  "missing_evidence": ["decision_maker"],
  "policy_results": [
    {
      "policy_id": "sales-stage-policy@4",
      "result": "blocked",
      "reason": "required evidence is incomplete"
    }
  ],
  "runtime_version": "retail.customer-journey@1.2.0",
  "fact_snapshot": "retail-facts@2026-08-31T09:30:00+08:00"
}
```

Proof 的目标不是解释模型思维过程，而是记录可复核的事实、规则、证据和裁决路径。

### 5.6 ActionProposal 与 OutcomeReceipt

```yaml
proposal:
  id: proposal:project-001:create-task:01
  journey_id: journey:project-001:sales
  subject_id: project-001
  target_object: task:new
  action_type: create_task
  parameters:
    title: 补充确认客户决策人
    due_at: 2026-09-02T18:00:00+08:00
  reason: required evidence decision_maker is missing
  evidence:
    - proof:project-001:stage-20260831
  actor_identity: sales:user-018
  idempotency_key: project-001/create-task/decision-maker/v1
  status: proposed

guard_decision:
  verdict: allow
  checked_policies:
    - actor_permission
    - evidence_binding
    - idempotency_required
    - action_scope

outcome_receipt:
  id: receipt:crm:task-8891
  proposal_id: proposal:project-001:create-task:01
  status: succeeded
  external_reference: crm:task:8891
  observed_at: 2026-08-31T09:31:08+08:00
  source: crm-action-gateway@3
```

ActionProposal 不是已执行事实。只有可信 Tool Gateway 返回 OutcomeReceipt 后，才能更新 Journey 和企业事实状态。

## 6. 运行链路

### 6.1 Context 请求

```text
1. IntentGateway 校验 IntentEnvelope schema。
2. RuntimePackageRegistry 固定 runtime_version 和 artifact_digest。
3. IdentitySubjectResolver 把外部身份映射到 canonical subject。
4. JourneyOrchestrator 选择一个 focus_journey_id，并读取相关 Journey。
5. SemanticProjectionStore 读取固定时点事实、事件、Memory 和 Signal。
6. ContextBlockRegistry 返回 Package 内候选 Block。
7. ConditionPolicySelector 对每个 Block 计算 verdict。
8. ContextAssembler 按业务优先级、稳定 ID、item/token 预算装配。
9. 返回 ContextEnvelope 和 omission trace。
```

排序必须稳定：

```text
business_priority DESC
evidence_strength DESC
context_type_order ASC
block_id ASC
```

模型相关性可以作为候选信号，但不得覆盖权限、证据、状态和强制优先级。

### 6.2 推理和动作

```text
ContextEnvelope
  → Logic / Policy Reasoning
  → Proof
  → DecisionRecord
  → ActionProposal
  → Action Guard
       ├─ deny              → Trace
       ├─ require_approval  → Harness / Human Approval
       └─ allow             → Tool Gateway
  → OutcomeReceipt
  → Journey State Update
  → Next Event
```

Action Guard 的绝对门禁包括：

- Actor 身份和权限；
- Action 是否在 Intent 与 Package 声明范围内；
- 必需证据是否闭包；
- 目标对象与 Journey 主体是否匹配；
- 幂等键是否存在且未冲突；
- 金额、风险、隐私和不可逆性是否需要审批；
- Guard 不可用、证据未知或权限未知时 fail closed。

## 7. Runtime 协议

稳定协议不绑定某一个 Harness：

```text
runtime.describe
intent.resolve
context.get
reasoning.run
reasoning.explain
action.propose
action.evaluate
outcome.submit
trace.export
checkpoint.export
checkpoint.restore
```

推荐统一请求头：

```json
{
  "protocol_version": "cognitive-runtime/1.0",
  "request_id": "req-20260831-001",
  "runtime_version": "retail.customer-journey@1.2.0",
  "actor_context_ref": "actor-context:sales-user-018:20260831T0930",
  "fact_snapshot": "retail-facts@2026-08-31T09:30:00+08:00",
  "trace_mode": "full"
}
```

MCP、Python、stdio 和 HTTP 只是 Transport Adapter；契约语义必须一致。

## 8. Runtime Package

```text
CognitiveRuntimePackage/
├─ manifest.json
├─ ontology/
│  ├─ tbox.json
│  ├─ relation-types.json
│  └─ constraints.json
├─ context/
│  ├─ blocks.json
│  ├─ conditions.json
│  └─ disclosure-policy.json
├─ journeys/
│  ├─ templates.json
│  └─ state-machines.json
├─ reasoning/
│  ├─ logic.json
│  ├─ policies.json
│  └─ evidence-gates.json
├─ actions/
│  ├─ contracts.json
│  ├─ guards.json
│  └─ outcomes.json
├─ knowledge/
│  ├─ source-registry.json
│  └─ index-manifest.json
├─ functions/
│  └─ manifest.json
├─ schemas/
├─ smoke-tests/
└─ verification-summary.json
```

Package 必须包含：

- 版本、状态、父版本和兼容性范围；
- ontology、knowledge、policy、function 和 dataset revision；
- 每个文件的摘要与总 artifact digest；
- 支持的 Intent、Action 和 Outcome；
- 验证数据集引用与资格结论；
- 编译器版本和发布时间。

Package 不得包含：

- 在线凭据；
- Session 状态；
- 完整 Gold 答案；
- 生产工具句柄；
- 未发布的候选规则；
- 企业全部 ABox 事实副本。

## 9. 零售客户旅程用例

### 9.1 场景

客户在微信中询问竞品差异，并表达“如果周六有时间，可以试驾”。

### 9.2 概率部件

模型可以提出候选：

```text
topic = competitor_compare
intent_candidate = schedule_test_drive
preference_candidate = saturday_morning
```

候选必须带来源、模型版本和置信信息，状态为 `candidate` 或 `asserted_signal`，不能直接变成订单、预约或客户承诺。

### 9.3 确定性裁决

ContextEngine 检查：

```text
客户身份是否已确认
当前 Journey 是否允许进入试驾阶段
需求识别是否完成
门店和车型是否明确
试驾时间是否可用
创建预约是否在 permitted_actions 中
是否存在幂等键
是否需要人工确认
```

### 9.4 结果

如果信息不足：

```text
Decision = insufficient_evidence
ActionProposal = ask_for_store_and_vehicle
Outcome = unknown
```

如果信息完整：

```text
Decision = eligible
ActionProposal = schedule_test_drive
ActionGuard = allow 或 require_approval
OutcomeReceipt = succeeded / failed / pending
```

只有 `OutcomeReceipt = succeeded` 才能把 Journey 更新为 `test_drive_scheduled`。

## 10. 现有实现映射

| 设计对象 | 当前代码 | 判断 |
|---|---|---|
| `ContextBlock` | `context_engine/context/blocks.py` | 已实现基本契约、状态、scope、condition、disclosure |
| `Condition` | `context_engine/context/conditions.py` | 已实现小型 data-only DSL；尚未覆盖证据和权限专用操作符 |
| `ContextAssembler` | `context_engine/context/assembler.py` | 已实现八类容器、渐进披露、预算和 omission trace |
| `ContextPolicy` | `context_engine/context/policy.py` | 已实现 item/token/disclosure 边界；策略层仍较薄 |
| `IdentityResolver` | `context_engine/context/identity.py` | 已实现进程内映射；可信身份来源和冲突治理待补 |
| `Signal / MemoryRecord` | `context_engine/context/signals.py` | 已实现基本存储；四类 Memory 和生命周期策略待补 |
| `JourneyReasoner` | `context_engine/journey/*` | 已实现模板与状态迁移；长期等待、唤醒和多 Journey 待补 |
| `ReasoningEngine` | `context_engine/reasoning/engine.py` | 当前主要编排子图、Journey 与 Context；通用 Proof 仍未闭合 |
| `ActionProposal / OutcomeRecord` | `context_engine/decision/contracts.py` | 已有核心对象 |
| `GuardrailEngine` | `context_engine/decision/guardrails.py` | 已有身份、幂等和自定义 Guard 基线；ToolGateway 不在内 |
| `AuditTrace` | `context_engine/governance/audit.py` | 已有本地 Trace；持久化、查询和链式摘要待补 |
| `ReleaseSnapshot` | `context_engine/governance/release.py` | 已有 promote / rollback；生产 Registry 与签名待补 |
| Harness Adapter | `context_engine/adapters/deepseek_harness/*` | 已有 MCP reference adapter；生产身份注入和持久化 trace 待补 |

当前测试 `tests/test_sierra_context_runtime.py` 已覆盖：

- 初始最小上下文；
- 条件满足后披露更深 Context；
- token budget omission；
- Signal、Memory 和身份回放；
- Action 幂等、身份和审批 Guard；
- Outcome 关联；
- Checkpoint 和 Release Snapshot。

这些测试证明本地契约和确定性回放，不证明生产连接器、真实模型效果或 Sierra 内部等价实现。

## 11. 需要补齐的组件

### P0：协议与证据闭包

1. 增加 `IntentEnvelope`、`ContextEnvelope`、`Proof` 和 `OutcomeReceipt` 的正式 schema；
2. 把 `ReasoningEngine` 拆成 Context Projection 与 Proof-producing Decision 两个明确接口；
3. 为 Condition 增加证据、权限、有效期和来源状态判定；
4. 所有决定绑定 `runtime_version + fact_snapshot + policy_revision + function_revision`；
5. Action Guard 在未知状态下统一 fail closed。

### P1：持久化与长周期 Journey

1. SQLite 保存 ABox、Identity、Signal、Memory、Journey checkpoint 和 Trace；
2. 以 append-only Event / Outcome 作为回放输入；
3. 增加等待条件、到期、唤醒和安全点迁移；
4. 一个用户允许多个 Journey，每次请求只激活一个 `focus_journey_id`；
5. 对 DerivedSignal 增加 TTL、撤销、来源冲突和用途策略。

### P2：企业执行边界

1. 定义 `ToolContract = CapabilityContract + SideEffectContract`；
2. 引入独立 Action Gateway，负责权限票据、幂等执行和结果 read-back；
3. 对资金、权限、合规、隐私和不可逆动作配置硬门禁；
4. 将人工审批建模为可回放对象，不隐藏在 Harness 会话里；
5. 加入超时、重复回执、部分成功和补偿语义。

### P3：发布与评测

1. Package 签名、摘要、兼容性检查和环境指针；
2. sealed dataset 的 replay、regression、boundary、shadow 和 canary；
3. 分开报告 Context 召回、Condition eligibility、Proof closure、Action compliance、Outcome success；
4. 发布门记录完整 verification receipt；
5. 线上 Outcome 只作为新数据候选，不自动改写生产 Policy。

## 12. 验收标准

第一版 Sierra-aligned ContextEngine 只有在以下条件同时满足时才可称为“组件闭环”：

1. 同一 Runtime Package、事实快照、Intent、Policy 和 Function 版本可产生相同资格判断；
2. 每个 included / omitted Context Block 都有可查询原因；
3. 每个 Decision 都能导出 Proof、Evidence 和 Source；
4. 每个 ActionProposal 都经过 Action Guard，且未知状态 fail closed；
5. 每个外部写动作都绑定幂等键和 OutcomeReceipt；
6. Journey 状态只由合法 Event 或成功 Outcome 推进；
7. Runtime 版本在一次运行中不可漂移；
8. Package 可验证摘要、可回滚、可重新加载；
9. Harness 可以替换而不修改行业本体和 Policy；
10. smoke、contract、boundary、replay 和 regression 报告分别保存，不混成一个“准确率”。

## 13. 最终定位

```text
Sierra Context Types
  = 可组合的 Agent 工作材料

CognitiveFactory
  = 本体、Context、规则、证据、动作和数据集的生产与发布控制面

CognitiveRuntime / ContextEngine
  = Intent 驱动、证据约束、可回放的企业确定性推理运行时

Agent Harness
  = 可替换的模型、Session、Tool 和审批执行外壳
```

最核心的设计原则是：

> 模型负责发现候选和处理模糊语义；ContextEngine 负责守住企业事实、证据、权限、状态迁移和动作边界。

