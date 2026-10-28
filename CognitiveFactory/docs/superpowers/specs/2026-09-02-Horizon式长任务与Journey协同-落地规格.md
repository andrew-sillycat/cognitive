# Horizon 式长任务与 Journey 协同：Context Engine 落地规格

状态：Draft for implementation v0.2  
日期：2026-09-02  
适用场景：南京银行企业账户开户尽职调查  
适用范围：长任务运行时、Journey 编排、Context Engine、PCA 适配器和可审计闭环

## 0. 先修正上一版逻辑

上一版把 RuntimePackageInstance 当成“长任务本身”，这是不准确的。运行包实例只解决“用哪个已发布能力运行”，不能解释 Horizon 式长任务如何跨越多天、多次互动和多个系统继续推进。

本规格采用以下分层：

~~~text
RuntimePackage                  静态能力制品
  └─ PlaybookDefinition         长任务目标定义
       └─ PlaybookInstance       一个企业开户案件的长期目标实例
            ├─ Signal            唤醒和重规划的事实/事件
            ├─ Engagement        一次有边界的互动或执行窗口
            │    └─ JourneyRun   本次互动中完成的局部目标
            ├─ Plan              当前时刻的候选下一步
            ├─ ContextEnvelope   给本次推理的最小上下文
            └─ Outcome           业务结果和下一次唤醒依据
~~~

关键结论：

- Playbook 是长任务的持久目标；
- Engagement 是一次入站、出站或系统执行窗口；
- Journey 是一次窗口内可被选择和完成的局部业务目标；
- Context Engine 负责在每个窗口重新组装上下文、支持连续决策；
- Runner 是可休眠、可恢复的执行环境，不是业务状态的唯一存储；
- 长任务不是一条固定 DAG，而是事件驱动、目标约束、可重规划的控制循环。

## 1. 证据范围和标注规则

文档中的结论分为三类：

- **官方事实**：Sierra 官方页面明确公开的产品语义；
- **工程推断**：依据官方事实推导出的合理运行机制，不能称为 Sierra 内部实现；
- **本平台方案**：CognitiveFactory 为可落地、可审计而明确规定的实现。

不得把工程推断写成 Sierra 已公开的内部类名、数据库或调用顺序。

## 2. Sierra 官方证据存证

### 2.1 Horizon 的长任务语义

官方 Horizon 文章明确说明：

- Horizon 让 Agent 追求贷款发起、医疗预授权等长周期目标；
- Agent 可以在数天、数周或数月内主动与客户互动；
- Context Engine 用于串联每次互动，长程规划使 Agent 能在互动之间继续推理；
- Horizon 将长程规划和灵活 Context Engine 加到 Agent OS 上。

证据：

- [The next Horizon in agents](https://sierra.ai/blog/horizon)

### 2.2 Playbook、Signal、Suppress 和 Next Best Action

Horizon 产品页公开了以下结构：

- Signal：识别关键时刻并主动触达；
- Playbook：给 Agent 一个业务结果，由 Agent 在数周或数月内规划和执行；
- Built-in suppression：客户已在处理中、已退订或不再相关时不触达；
- Customer context、Persistent memory、Next-best-action decisioning；
- Goals and guardrails、Auditing and analysis。

证据：

- [Horizon 产品页](https://sierra.ai/product/horizon)

### 2.3 Context Engine 的持续推理和结果学习

官方 Context Engine 页面公开了：

- 将每次互动绑定到同一客户并跨渠道连续；
- 处理第一方和第三方实时信号；
- 在对话之间持续重新评估客户和需求；
- 依据完整上下文执行下一步行动决策；
- 每次互动的结果会形成后续决策的证据。

证据：

- [Context Engine 产品页](https://sierra.ai/product/context-engine)
- [Rent the intelligence, own the relationship](https://sierra.ai/blog/context-engine)

### 2.4 Journey 的局部目标语义

Context Engineering 文章把 Journey 定义为 Agent 知道如何追求的目标，并说明每个 Journey 有触发条件和结果；同时说明 Journey、Tool、Rule/Policy、Workflow、Knowledge、Memory、Glossary、Response phrasing 都是可组合上下文块。

证据：

- [Context engineering: the key to great agents](https://sierra.ai/blog/context-engineering-the-key-to-great-agents)

### 2.5 执行层的队列、状态机、检查点和休眠

Agency 工程文章公开了：

- 无状态控制面管理 Runner；
- 有状态 Runner 执行任务；
- 应用与 Runner 通过输入、输出队列解耦；
- Runner 可视为有限状态机；
- 输出队列可作为追加日志；
- 周期性 checkpoint 加增量事件可用于恢复；
- 休眠回收计算资源，恢复后继续工作。

证据：

- [Agency: Secure, scalable sandboxes for agents](https://sierra.ai/blog/agency-secure-scalable-sandboxes-for-agents)

### 2.6 证据边界

公开资料没有确认以下内部细节：

- Sierra 是否使用本规格中的 PlaybookInstance、Engagement、JourneyRun 这些类名；
- Horizon 是否直接调用 Agency 的某个内部 API；
- Sierra 的长程规划算法、数据库表结构、队列实现和模型路由；
- Context Engine 的具体实体图、向量库或特征工程实现。

本规格中的这些部分均标为“工程推断”或“本平台方案”。

## 3. 正确的运行逻辑

### 3.1 不是“长 Prompt”，而是“持久目标 + 短执行窗口”

长任务运行方式如下：

~~~text
外部信号 / 客户消息 / 定时器 / API 回调
                 │
                 ▼
        Signal Router + 去重 + 抑制
                 │
                 ▼
          唤醒 PlaybookInstance
                 │
                 ▼
     读取目标、状态、历史、证据、待办和时间约束
                 │
                 ▼
 Context Engine 投影本次 Engagement 的最小上下文
                 │
                 ▼
     Agent OS 在一个有限窗口内运行一个或多个 Journey
                 │
                 ▼
   生成回答 / ActionProposal / 下一 Journey / 等待条件
                 │
                 ▼
  Guard → Tool Gateway → OutcomeReceipt（如有外部动作）
                 │
                 ▼
    追加事件、更新客体状态、沉淀记忆和结果证据
                 │
                 ├─ 立即继续：创建下一个 Engagement
                 ├─ 延后唤醒：注册时间或外部事件
                 ├─ 等待客户：状态置为 waiting_customer
                 ├─ 转人工：状态置为 needs_human
                 └─ 完成/失败/抑制：结束 PlaybookInstance
~~~

Runner 可以在窗口结束后被释放；PlaybookInstance、事件和检查点必须持久化。因此“等待三天”不需要让模型连续运行三天。

### 3.2 长任务的五个一等对象

| 对象 | 作用 | 是否持久 |
|---|---|---|
| PlaybookInstance | 保存跨互动的目标和整体进度 | 是 |
| Signal | 说明为什么现在重新评估 | 是 |
| Engagement | 描述本次触达、回访或系统执行窗口 | 是 |
| Plan | 当前时刻下一步怎么做、何时再做 | 是 |
| Outcome | 真实业务结果及其证据 | 是 |

JourneyRun 是 Engagement 的子对象，不是整个长任务的替代品。

## 4. 开户尽调长任务实例

### 4.1 长任务目标

~~~yaml
PlaybookDefinition:
  playbook_id: enterprise-account-kyc
  version: 0.2.0
  name: 企业账户开户尽职调查
  goal: 在合规前提下完成企业账户开户或给出拒绝/人工审查结果
  success_outcomes:
    - account_opened
    - application_rejected
    - manual_review_completed
  suppression_rules:
    - application_already_completed
    - customer_opted_out
    - duplicate_application
    - legal_hold
  wake_sources:
    - application_submitted
    - document_uploaded
    - external_screening_completed
    - approval_decision_received
    - scheduled_follow_up_due
    - customer_message_received
  journey_catalog:
    - kyc-intake
    - kyc-document-collection
    - kyc-identity-verification
    - kyc-ubo-verification
    - kyc-on-site-check
    - kyc-risk-screening
    - kyc-standard-approval
    - kyc-enhanced-due-diligence
    - kyc-account-opening
    - kyc-follow-up-monitoring
~~~

### 4.2 一个 PlaybookInstance

~~~yaml
PlaybookInstance:
  playbook_instance_id: pb_kyc_0001
  playbook_definition_id: enterprise-account-kyc@0.2.0
  tenant_id: bank-nanjing
  goal:
    id: complete_enterprise_kyc
    target_outcome: account_opened_or_adjudicated
  subject_refs:
    - type: enterprise_legal_representative
      id: person_001
      role: applicant
    - type: bank_customer_manager
      id: employee_017
      role: relationship_owner
    - type: kyc_agent
      id: agent_kyc_01
      role: automated_reviewer
  core_object_ref:
    type: enterprise_account_application
    id: app_0001
  related_object_refs:
    - type: enterprise
      id: company_001
    - type: ownership_structure
      id: ownership_001
    - type: bank_account
      id: account_pending_0001
  status: active
  current_object_state: documents_collecting
  active_engagement_id: eng_0003
  pending_conditions:
    - legal_representative_identity_uploaded
    - ubo_verification_completed
  next_wakeup_at: 2026-09-03T09:00:00+08:00
  suppression_status: not_suppressed
  progress_version: 12
~~~

### 4.3 长任务时间线

~~~text
第 0 天：申请提交
  Signal(application_submitted)
  → 创建 PlaybookInstance
  → Engagement E0
  → Journey：开户意图确认 + 资料收集
  → 请求营业执照、章程、法人身份证和股权结构
  → 等待客户补件

第 1 天：客户上传营业执照
  Signal(document_uploaded)
  → 唤醒同一 PlaybookInstance
  → Context Engine 只加载营业执照核验上下文
  → Journey：资料核验
  → 发现法人身份证缺失
  → 发送补件请求
  → 设置 24 小时后提醒

第 2 天：法人完成视频面签
  Signal(identity_verified)
  → Journey：身份核验完成
  → 并行启动 UBO 穿透和实地核查
  → 等待外部查询/客户经理上传现场证据

第 3 天：黑名单查询命中疑似同名
  Signal(screening_match)
  → 抑制自动开户
  → Journey：强化尽调
  → 生成人工审查任务
  → 不允许模型直接作出通过结论

第 5 天：合规人员给出人工决定
  Signal(manual_review_completed)
  → 关闭强化尽调
  → Journey：账户开立或拒绝
  → ActionProposal 经过 Guard 和审批
  → 收到银行核心系统回执
  → Playbook 完成并生成 Outcome
~~~

这个时间线体现了 Horizon 机制的重点：同一个目标在不同时间被多次唤醒，每次只处理当前最有价值的一小段工作；不是一次会话把所有步骤跑完。

## 5. 对象模型

### 5.1 Signal

Signal 是触发评估的事实或观察，不等于结论。

~~~yaml
Signal:
  signal_id: sig_0007
  signal_type: document_uploaded
  subject_ref:
    type: enterprise
    id: company_001
  object_ref:
    type: enterprise_account_application
    id: app_0001
  observed_at: 2026-09-02T10:12:00+08:00
  source:
    system: document-service
    record_id: doc_001
  payload:
    document_type: business_license
  evidence_refs:
    - ev_001
  correlation_id: pb_kyc_0001
  dedupe_key: document-service:doc_001:uploaded:v1
~~~

Signal 来源可以是客户消息、业务系统事件、外部查询回调或定时器。信号路由器负责判断它影响哪些 PlaybookInstance。

### 5.2 Engagement

Engagement 是一次有限的互动或执行窗口：

~~~yaml
Engagement:
  engagement_id: eng_0003
  playbook_instance_id: pb_kyc_0001
  trigger_signal_id: sig_0007
  channel: customer_portal
  direction: outbound
  status: open
  started_at: 2026-09-02T10:13:00+08:00
  deadline_at: 2026-09-02T10:20:00+08:00
  focus_journey_id: kyc-document-collection
  runner_lease_id: lease_003
  context_envelope_id: ctx_0010
  close_reason: waiting_customer
~~~

Engagement 必须有开始、截止和关闭原因，避免“长任务”变成无限运行的 Agent 线程。

### 5.3 JourneyDefinition 与 JourneyRun

JourneyDefinition 是可复用的局部目标：

~~~yaml
JourneyDefinition:
  journey_id: kyc-document-collection
  version: 0.2.0
  trigger:
    signal_types:
      - application_submitted
      - document_uploaded
  goal: 收齐当前阶段所需的开户材料
  core_object_type: enterprise_account_application
  entry_states:
    - submitted
    - documents_collecting
  outcome_types:
    - evidence_complete
    - missing_evidence_identified
  context_blocks:
    - kyc-document-sop
    - document-requirement-policy
    - customer-manager-response-phrasing
  allowed_actions:
    - document.request
    - document.read
    - document.ocr
  next_journey_candidates:
    - kyc-document-review
    - kyc-identity-verification
~~~

JourneyRun 保存本次实际进度：

~~~yaml
JourneyRun:
  journey_run_id: jr_0011
  journey_definition_id: kyc-document-collection@0.2.0
  engagement_id: eng_0003
  playbook_instance_id: pb_kyc_0001
  subject_ref:
    type: bank_customer_manager
    id: employee_017
  core_object_ref:
    type: enterprise_account_application
    id: app_0001
  state: waiting_customer
  required_evidence:
    - business_license
    - articles_of_association
    - legal_representative_identity
  evidence_refs:
    - ev_001
  missing_evidence:
    - legal_representative_identity
  outcome: missing_evidence_identified
~~~

### 5.4 Plan

Plan 是当前事实下的候选方案，不是静态流程图：

~~~yaml
Plan:
  plan_id: plan_0012
  playbook_instance_id: pb_kyc_0001
  based_on:
    signal_ids:
      - sig_0007
    object_state_version: 12
    context_envelope_digest: sha256:...
  candidates:
    - type: request_customer_document
      priority: 1
      expected_progress: high
    - type: wait_for_customer
      priority: 2
      expected_progress: medium
    - type: start_identity_verification
      priority: 3
      blocked_by:
        - legal_representative_identity
  selected:
    type: request_customer_document
  next_wakeup:
    kind: timer
    at: 2026-09-03T09:00:00+08:00
  planner_status: candidate
~~~

模型可以提出 Plan；Guard 和 Playbook 状态机决定它是否有资格落地。

## 6. 三套状态必须分开

### 6.1 Playbook 状态：长任务是否仍在追求目标

~~~text
candidate
  → active
  → waiting_customer
  → waiting_external
  → waiting_internal
  → active
  → needs_human
  → active
  → completed

任意活动状态
  → suppressed
  → expired
  → failed
~~~

### 6.2 Engagement 状态：本次窗口是否结束

~~~text
open
  → awaiting_customer
  → awaiting_system
  → action_pending
  → closed

open
  → escalated
  → closed
~~~

### 6.3 CoreObject 状态：业务客体的权威状态

开户申请状态单独维护：

~~~text
submitted
→ documents_collecting
→ documents_pending_review
→ identity_pending
→ ownership_pending
→ on_site_pending
→ risk_screening
→ approval_pending
→ account_opening
→ approved / rejected / manual_review_required
→ monitoring
~~~

模型不能直接写入 CoreObject 状态。只有已验证领域事件或外部系统回执可以推动状态迁移。

## 7. Long-Horizon Planner 的职责

### 7.1 Planner 决定的不是“下一节点”，而是“下一次机会”

Planner 每次需要输出：

1. 现在是否需要创建 Engagement；
2. 当前 Engagement 选择哪个 Journey；
3. 是否需要调用工具或发起人工任务；
4. 如果不能推进，应等待谁、等待什么条件；
5. 何时由什么事件再次唤醒；
6. 当前计划是否应被抑制、取消或替换。

这比固定 Workflow 多一个时间维度：下一步可能不是动作，而是等待、提醒、观察或重新评估。

### 7.2 Planner 输入

- Playbook 目标和成功条件；
- CoreObject 权威状态及版本；
- Subject 责任、权限和可用渠道；
- 未完成证据和证据有效期；
- 历史 Engagement、Plan、Action、Outcome；
- 新 Signal 及其来源；
- 客户同意、退订、频率和时间窗口；
- JourneyDefinition、WorkflowBlock、Rule/Policy；
- 当前时间、SLA 和超时条件。

### 7.3 Planner 输出

~~~yaml
PlannerDecision:
  planner_decision_id: pd_0013
  playbook_instance_id: pb_kyc_0001
  decision: engage | wait | ask_human | suppress | complete | fail
  selected_journey:
    journey_id: kyc-document-collection
    version: 0.2.0
  proposed_actions:
    - action_type: document.request
      parameters:
        document_type: legal_representative_identity
  wait_condition:
    type: customer_upload
    object_ref: app_0001
  next_wakeup:
    kind: timer_or_event
    at: 2026-09-03T09:00:00+08:00
  rationale:
    evidence_refs:
      - ev_001
  unknowns:
    - legal_representative_identity_not_received
  status: candidate
~~~

## 8. Context Engine 与长任务的协同

### 8.1 分工

| 组件 | 负责什么 | 不负责什么 |
|---|---|---|
| Signal Router | 接收、去重、关联和分发信号 | 不做业务结论 |
| Playbook Store | 保存目标、状态、待办和唤醒条件 | 不生成模型回答 |
| Long-Horizon Planner | 选择现在做什么、等待什么、何时再评估 | 不绕过权限和政策 |
| Context Engine | 把本次目标所需事实投影为最小上下文 | 不直接拥有外部写权限 |
| Journey Resolver | 选择当前可进入的局部 Journey | 不修改客体事实 |
| Agent OS / Runner | 在有限窗口内完成对话、推理和工具编排 | 不持久化唯一业务状态 |
| Guard | 裁决权限、政策、证据、状态、幂等 | 不替模型完成开放式对话 |
| Action Gateway | 执行已允许的外部动作 | 不决定动作是否业务上合理 |
| Outcome Processor | 验证回执、产生领域事件和结果 | 不凭文字猜测成功 |
| Wake Scheduler | 根据事件/时间唤醒目标 | 不改变业务状态 |

### 8.2 每次唤醒的上下文组装

~~~text
PlaybookInstance + TriggerSignal
       ↓
Subject Resolver：主体、角色、scope、渠道同意
       ↓
Object Resolver：开户申请、企业、法人、UBO、当前权威状态
       ↓
Goal Resolver：本次长任务目标和当前子目标
       ↓
Journey Resolver：可进入 Journey 及所需 WorkflowBlock
       ↓
Context Projector：对象、工具、规则、流程、知识、记忆、术语/话术
       ↓
Evidence Join：只加入可追溯证据引用
       ↓
ContextEnvelope：包含 included、excluded、unknowns、revision、digest
~~~

同一个 PlaybookInstance 的不同 Engagement 不会复用一份静态 Prompt；每次都根据新 Signal、客体状态和目标重新投影。

### 8.3 Context Engine 的核心结果

Context Engine 每次至少产生：

- 当前事实切片；
- 与本次 Journey 相关的 ContextBlock；
- 被排除的上下文及原因；
- 未知量和冲突；
- 可用工具及权限；
- 证据引用；
- 上下文版本和摘要；
- 供 Planner、Agent 和 Guard 重放的 envelope_digest。

## 9. 长任务控制循环

以下是本平台方案的最小可实现算法：

~~~text
on_signal(signal):
  events = event_store.append_if_new(signal)
  playbooks = signal_router.match(signal)

  for playbook in playbooks:
    lock(playbook.id, expected_progress_version)

    if suppression_engine.blocks(playbook, signal):
      append(Suppressed(playbook, signal, reason))
      continue

    snapshot = playbook_store.load(playbook.id)
    plan = planner.propose(snapshot, signal)

    if plan.decision == wait:
      schedule(plan.next_wakeup)
      append(WaitingRegistered(plan))
      continue

    if plan.decision in [complete, fail, suppress]:
      guard.verify_terminal_transition(plan)
      append(PlaybookClosed(plan))
      continue

    engagement = engagement_store.open(playbook, signal, plan)
    journey = journey_resolver.select(snapshot, plan, signal)
    envelope = context_engine.project(snapshot, engagement, journey)
    reasoning = agent_os.run(envelope, execution_mode="proposal_only")

    for proposal in reasoning.action_proposals:
      guard_decision = guard.evaluate(proposal, snapshot, envelope)
      if guard_decision.allowed:
        receipt = action_gateway.execute(proposal)
        outcome_processor.apply(receipt)
      else:
        append(GuardRejected(proposal, guard_decision))

    result = outcome_evaluator.assess(engagement, reasoning, receipts)
    append(EngagementClosed(result))
    playbook_store.advance_from_events(playbook.id)
    next_plan = planner.replan(playbook_store.snapshot(playbook.id))
    scheduler.register(next_plan)
    checkpoint_store.write(playbook.id)
    release_lock(playbook.id)
~~~

关键要求：同一个 PlaybookInstance 在同一时刻只能有一个“推进锁”，但可以拥有多个互不覆盖状态的并行 JourneyRun。

## 10. 多 Journey 协同规则

### 10.1 Journey 是局部业务目标

开户尽调 Playbook 可以在不同时间选择：

- 资料收集 Journey；
- 法人身份核验 Journey；
- UBO 穿透 Journey；
- 实地核查 Journey；
- AML 筛查 Journey；
- 普通审批 Journey；
- 强化尽调 Journey；
- 账户开立 Journey；
- 开户后监测 Journey。

这些 Journey 不是九个固定步骤，而是带触发条件、目标、证据门槛和结果的可组合能力。

### 10.2 并行

资料收集完成后，身份核验、UBO 穿透和实地核查可以并行，因为它们有不同责任人和不同等待条件。

并行子 Journey 必须：

- 有独立 journey_run_id；
- 共享 playbook_instance_id 和 core_object_ref；
- 使用不同 correlation_id；
- 只能通过领域事件合并；
- 不能直接覆盖其他子 Journey 的状态；
- 合并前由确定性合并器检查证据和冲突。

### 10.3 重入和循环

Journey 可以重入。例如客户补件后再次进入资料核验；名单同名消歧后再次进入风险筛查。

重入必须产生新的 JourneyRun 和 attempt_no，不能覆盖旧运行记录：

~~~yaml
JourneyRunKey:
  journey_id: kyc-document-review
  playbook_instance_id: pb_kyc_0001
  attempt_no: 2
  trigger_event_id: evt_0019
~~~

### 10.4 动态路径不是无约束自由

动态选择只能发生在已发布 Journey 目录、策略、权限和客体状态允许的范围内。模型可以提出目录外的“未覆盖意图”，系统只能：

- 生成临时 Plan 且禁止写动作；
- 请求人工；
- 回到通用问答；
- 记录为待治理新 Journey 候选。

## 11. 休眠、唤醒和状态恢复

### 11.1 状态归属

以下状态必须在持久层：

- PlaybookInstance 目标、状态和待办；
- CoreObject 快照版本；
- Signal、Engagement、JourneyRun；
- Plan、ActionProposal、GuardDecision；
- OutcomeReceipt、EvidenceRef、MemoryRecord；
- next_wakeup_at、等待条件和抑制原因；
- checkpoint 和事件序号。

Runner 内存只能作为缓存和当前窗口工作区。

### 11.2 唤醒流程

~~~text
WakeScheduler / SignalRouter
        ↓
获取 playbook_instance_id 的租约
        ↓
加载最近 checkpoint
        ↓
按序重放 checkpoint 之后的事件
        ↓
验证 artifact_digest 和 policy_revision
        ↓
创建短期 Runner lease
        ↓
打开 Engagement，重新投影 ContextEnvelope
        ↓
运行 Journey，输出结果
        ↓
写 checkpoint + 增量事件
        ↓
关闭 Runner lease 或继续短窗口
~~~

### 11.3 等待条件

等待必须结构化，不能只写一句“等客户回复”：

~~~yaml
WaitCondition:
  wait_id: wait_0021
  playbook_instance_id: pb_kyc_0001
  kind: event | timer | human_task | external_callback
  expected_event_type: legal_representative_identity_uploaded
  object_ref: app_0001
  expires_at: 2026-09-04T18:00:00+08:00
  reminder_policy:
    first_after: 24h
    max_attempts: 2
  on_timeout: needs_human
~~~

## 12. 证据、存证和审计

### 12.1 EvidenceRecord

~~~yaml
EvidenceRecord:
  evidence_id: ev_0021
  source_type: api_response | document | message | human_review | timer
  source_system: bank-core
  source_record_id: req_8842
  locator:
    json_path: $.account.status
  payload_digest: sha256:...
  observed_at: 2026-09-05T14:30:00+08:00
  authority: bank-core-system
  validity:
    from: 2026-09-05T14:30:00+08:00
    to: null
  verification_status: verified
  retention_class: kyc-7-years
  redaction_profile: bank-audit-v1
~~~

每个结论必须能回指：

~~~text
Outcome
  → Decision
      → ReasoningInstance
          → ContextEnvelope
              → EvidenceRecord / source locator
~~~

### 12.2 Horizon 机制存证

本平台不得声称“复刻 Sierra 内部实现”。应保存以下两种存证：

1. **外部产品证据**：官方页面 URL、抓取日期、关键段落摘要和证据标签；
2. **本平台运行证据**：每个 Signal、唤醒、JourneyRun、上下文摘要、Guard、Action、Receipt 和 Outcome。

~~~yaml
SourceClaimReceipt:
  receipt_id: src_0001
  source_url: https://sierra.ai/product/horizon
  retrieved_at: 2026-09-02T12:00:00+08:00
  claim: playbook gives an outcome and plans/executes over weeks or months
  classification: official_fact
  use_in_design: PlaybookInstance is the long-task boundary
  not_proven:
    - internal database schema
    - internal planner algorithm
~~~

## 13. Action、Guard 和结果闭环

### 13.1 Action 生命周期

~~~text
模型候选
  → ActionProposal
  → 权限/政策/证据/客体状态/幂等 Guard
  → approved / needs_approval / denied
  → ActionGateway 执行
  → OutcomeReceipt
  → DomainEvent
  → Playbook replan
~~~

### 13.2 长任务特别需要的 Guard

- 同一 PlaybookInstance 的重复触达抑制；
- 客户和渠道同意、退订、联系时间窗；
- 已在处理中时不重复创建 Journey；
- 资料不齐时禁止身份通过；
- 风险命中时禁止自动开户；
- 写操作必须引用当前 object_state_version；
- 外部超时后查询幂等结果再重试；
- 多个子 Journey 的冲突必须转人工；
- Planner 不能把 wait 伪装成 success。

### 13.3 Outcome 的三种层次

| 层次 | 示例 | 是否足以完成 Playbook |
|---|---|---|
| 互动结果 | 客户已回复、已读短信 | 否 |
| 动作结果 | 查询成功、资料上传、审批提交 | 通常否 |
| 业务结果 | 账户已开立、申请已拒绝、人工审查已完成 | 是 |

只有业务结果满足 Playbook 成功条件，PlaybookInstance 才能进入 completed。

## 14. PCA 适配器如何嵌入长任务

### 14.1 PCA 的位置

现有 PCAContextEngine 是 EventRouting 责任路由能力的领域适配器，包含案例 Store、知识版本、模型配置和结果投影。它不是长任务调度器，也不应自己持有 PlaybookInstance 的全生命周期。

推荐嵌入方式：

~~~text
PlaybookInstance
  → Engagement
    → JourneyRun（如责任识别/责任分派）
      → PCAContextEngine.run_case(...)
        → ReasoningInstance / Decision / Evidence
          → Guard
            → Outcome
              → 返回 Playbook Planner
~~~

### 14.2 接口约束

~~~python
class LongTaskEngineAdapter:
    def handle_engagement(
        self,
        *,
        playbook_instance_id: str,
        engagement_id: str,
        journey_run_id: str,
        context_envelope: "ContextEnvelope",
        execution_mode: str = "proposal_only",
    ) -> "EngagementResult":
        ...
~~~

PCA 实现可以在内部继续使用：

- data_root；
- case_db_path；
- knowledge fingerprint/revision；
- execution-time model/provider；
- 现有 run_case 结果投影。

但 PlaybookStore、WakeScheduler、EngagementStore 和长期事件日志必须由通用长任务层拥有。

### 14.3 禁止事项

- 不把 PCA 的领域脚本复制到银行开户包；
- 不把 PCA case store 当作所有行业的 PlaybookStore；
- 不把模型凭证写入 RuntimePackage；
- 不让 run_case 直接改变银行开户客体状态；
- 不用 PCA 的一次性结果替代 OutcomeReceipt。

## 15. 持久化表和接口

### 15.1 最小表

| 表 | 作用 |
|---|---|
| playbook_definition | 长任务目标、成功条件、抑制和唤醒定义 |
| playbook_instance | 一个长期目标实例 |
| signal | 唤醒来源和去重 |
| engagement | 一次互动/执行窗口 |
| journey_run | 局部 Journey 的运行实例 |
| plan | 每次重规划的候选和选择 |
| wait_condition | 定时器、回调、客户等待和人工任务 |
| runtime_event | 不可变事件日志 |
| core_object_snapshot | 客体状态投影和版本 |
| evidence | 权威来源和内容摘要 |
| context_envelope | 每次推理使用的上下文摘要 |
| reasoning_instance | 模型候选、未知和证明 |
| action_proposal | 外部动作候选和幂等键 |
| guard_decision | 确定性裁决 |
| outcome_receipt | 外部执行回执 |
| runner_checkpoint | 窗口级恢复点 |
| memory_record | 经治理的长期观察和偏好 |

### 15.2 最小接口

~~~text
POST /signals
POST /playbooks/resolve
POST /playbooks/{id}/wake
POST /playbooks/{id}/plan
POST /engagements
POST /engagements/{id}/journeys/resolve
POST /journey-runs/{id}/context
POST /journey-runs/{id}/reason
POST /action-proposals/{id}/guard
POST /action-proposals/{id}/execute
POST /outcome-receipts
POST /playbooks/{id}/replay
GET  /playbooks/{id}/audit-trail
~~~

## 16. Factory 和发布

### 16.1 发布对象

Factory 发布的不是一个“运行中的长任务”，而是：

- RuntimePackage；
- PlaybookDefinition；
- JourneyDefinition；
- ContextBlock；
- Policy/Guard；
- Tool manifest；
- 状态机和事件契约；
- 评估数据集和仿真报告。

### 16.2 发布流水线

~~~text
validate
  → 校验 Playbook/Journey 图、状态、证据、触发器和抑制规则
build
  → 生成不可变 RuntimePackage
simulate
  → 回放开户正常、补件、高风险、超时、人工和重复事件
verify
  → 检查越权、重复触达、重复写入、状态冲突和回放一致性
release
  → 灰度、版本共存、回滚和变更存证
~~~

长任务实例不能修改已发布定义；新定义通过新版本进入后续唤醒，正在运行的实例按兼容策略继续旧版本或受控迁移。

## 17. 评估和验收

必须分别评估：

1. Signal 是否正确关联 PlaybookInstance；
2. 抑制规则是否避免重复或不应触达；
3. Planner 是否选择正确的 engage/wait/human/complete；
4. Journey 召回和资格判断；
5. ContextEnvelope 的必要块、排除块和证据覆盖；
6. 长任务跨天恢复和事件重放；
7. ActionGuard 的允许、拒绝和人工审批；
8. API 超时、重复回调和部分成功；
9. Outcome 是否真实满足业务目标；
10. 同一事件重复投递是否不产生重复副作用。

验收场景至少包括：

- 客户分两次补齐材料；
- 身份核验和 UBO 穿透并行；
- 外部名单返回疑似同名；
- 人工审批等待两天后恢复；
- 客户退订后禁止出站触达；
- 银行核心开户成功但通知失败；
- Runner 休眠后从 checkpoint 恢复；
- 同一回调重复三次。

## 18. 分阶段实现

### 第一期：先把长任务跑通

- PlaybookInstance、Signal、Engagement、WaitCondition；
- SQLite 事件日志和 PlaybookStore；
- 一个企业开户 Playbook；
- J0 意图确认、J1 资料收集、J2 资料核验；
- ContextEnvelope、proposal_only、Guard；
- 定时唤醒和事件唤醒；
- checkpoint/replay；
- 全部外部写操作使用 Mock。

### 第二期：接入 Horizon 式多互动

- 多 Journey 并行和重入；
- 出站触达、客户回复、渠道切换；
- 抑制、同意、频率和时间窗；
- 外部回调和等待条件；
- PCA 适配器嵌入一个 Journey；
- 银行只读查询和人工任务。

### 第三期：生产闭环

- 真实 Action Gateway、审批和补偿；
- 长任务调度集群、租约、队列和 Runner 休眠；
- 数据集沉淀和结果学习；
- 灰度、回滚、合规留存、审计导出；
- 业务结果计量和成本优化。

## 19. 最终判断

按 Sierra/Horizon 的公开语义，正确的协同关系是：

~~~text
Playbook = 长期业务目标与持久实例
Signal   = 什么时候重新看一眼
Plan     = 现在做什么、等什么、何时再做
Engagement = 一次互动或执行窗口
Journey  = 本次窗口要完成的局部目标
Context Engine = 为本次目标组装最小上下文并支持连续决策
Runner   = 可休眠、可恢复的短期执行环境
Outcome  = 真实业务结果，驱动下一次计划和长期学习
~~~

所以，Context Engine 不是“把 Journey 推到下一步”的简单状态机；它是长任务每次被唤醒时的上下文和决策引擎。真正让长任务持续工作的，是 PlaybookInstance、Signal、WaitCondition、Scheduler、Checkpoint、Outcome 和可重放事件共同形成的闭环。

本规格已经足以开始实现第一期长任务运行时，但在南京银行正式生产前，仍需补齐真实的 KYC/AML 政策、名单来源、审批权限、客户同意和数据留存要求。
