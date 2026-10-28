---
title: DinTal 原生 Context Engine 增强设计
status: Proposed
version: v0.1
date: 2026-09-02
---

# DinTal 原生 Context Engine 增强设计

## 0. 结论先行

Context Engine 不应作为 CognitiveFactory 之外的第二个平台，也不应替换 DinTalClaw 的 Agent Runtime。正确的落点是 DinTal Runtime Engine 内部的一层运行控制能力：

    CognitiveFactory（设计、编译、测试、发布）
                    ↓ ReasoningPackage / ContextEngineArtifact
    DinTal Runtime Engine
      ├─ LongTask Coordinator  持续目标、唤醒、等待、恢复
      ├─ Context Engine        对象/主体/目标驱动的上下文投影
      ├─ Agentic Core          LLM、Planning、ReAct、Skill、Tool
      ├─ Safety Pipeline       权限、策略、审批、敏感动作守门
      └─ Gateway / DinTalClaw  外部系统和本地环境执行

一句话定义：

> CognitiveFactory 生产可验证的上下文和推理制品；DinTal Context Engine 在消息或业务信号到达时，从企业语义海洋投影出当前主体、客体、目标和 Journey 所需的最小上下文水池，再交给现有 Agent Runtime 推理；外部写操作仍必须经过 Safety 和 Gateway。

这使 DinTal 保留现有的平台、工作空间、员工、工具、知识、模型网关和 AgentOps，同时获得跨会话、可暂停、可恢复、可审计的业务长任务能力。

## 1. 为什么要增强

DinTal 已具备 Context Engine 所需的大部分基础能力：

- Workspace、租户和组织边界；
- Task、数智员工、Skill、Tool 和 MCP 资产；
- Ontology、Graphify、RAG 和 GraphRAG；
- Runtime Engine 的意图识别、静态/动态规划、ReAct、上下文压缩、记忆和安全 Hook；
- DinTalClaw 的文件、浏览器、Shell、HTTP 和沙箱能力；
- 模型网关、API/MCP 网关和 AgentOps；
- EasyDataset 数据飞轮。

缺少的是一层“持续责任”：

    一个业务目标
      → 持久的长任务实例
      → 多次消息、回调、定时器和人工操作
      → 每次重新投影最小上下文
      → 选择或切换 Journey
      → 生成候选决定和 ActionProposal
      → 守门后执行
      → 结果回执
      → 更新客体状态和证据
      → 继续、等待、升级或完成

增强对象不是另造一个大模型，而是 Runtime Engine 中的长任务控制层和上下文投影层。

## 2. 与 DinTal 现有分层的关系

    ┌────────────────────────────────────────────────────┐
    │ CognitiveFactory：设计控制面                       │
    │ 本体包、Journey、Context Block、规则、测试、发布    │
    └──────────────────┬─────────────────────────────────┘
                       │ released package
    ┌──────────────────▼─────────────────────────────────┐
    │ DinTal Runtime Engine：生产运行面                   │
    │ LongTask / Context Engine / Agentic Core / Safety   │
    └──────────────────┬─────────────────────────────────┘
                       │ read / propose / execute
    ┌──────────────────▼─────────────────────────────────┐
    │ Dintal Ontology + Harvest：事实和语义底座            │
    │ Schema / Registry / State / Provenance / Harvest    │
    └────────────────────────────────────────────────────┘

### 2.1 dintal-ontology

负责实体类型、属性、关系、事件、状态、本体模型包、Registry、身份解析、去重、冲突处理、质量状态和 Provenance。

不负责 LLM、意图识别、网络爬取、调度、Skill 执行和外部写操作。

### 2.2 dintal-harvest

负责把数据源、文档、API 和人工输入变成候选事实与可追溯事实：

    Source → Candidate → TrustGate → Identity/Conflict
           → Review → Provenance → Registry

不把长任务状态、会话状态或 Agent Prompt 写入本体层。

### 2.3 DinTalClaw Runtime

负责 LLM、Tool、Skill、Browser、Shell、UI 和本地执行环境。它是执行手，不是企业事实的唯一真相源。

### 2.4 CognitiveFactory

负责定义包的生成、验证、回放、评测和发布；不持有在线客户实例、凭据或未完成的外部调用。

## 3. 目标架构

    消息 / 事件 / 定时器 / 外部回调
                         │
                         ▼
               身份与 Workspace 解析
                         │
                         ▼
                  Signal Router
                 去重、抑制、唤醒
                         │
                         ▼
                LongTask Coordinator
          PlaybookInstance / Engagement
                         │
                         ▼
                  Journey Resolver
                         │
                         ▼
                 Context Engine
              企业语义海洋 → 场景水池
                         │
                         ▼
                   Agentic Core
             Planning / ReAct / Skill / Tool
                         │
                         ▼
                  Safety Pipeline
                权限 / Policy / 审批 / 幂等
                         │
                         ▼
              Gateway / DinTalClaw 执行
                         │
                         ▼
       OutcomeReceipt → 事件 → 对象状态 → 下一次唤醒

Context Engine 可以执行只读查询、状态检查、规则计算和上下文裁剪，但不能直接退款、开户、冻结、修改 CRM 或绕过人工审批。

## 4. 核心建模

    Subject（主体） = 谁在当前窗口工作
    Object（客体）  = 哪个业务对象是状态锚点
    Goal（目标）    = 要取得什么业务结果
    Journey         = 为目标和状态选择的局部业务场景

企业开户尽调示例：

| 维度 | 示例 | 作用 |
|---|---|---|
| 主体 | 企业法人、客户经理、KYC Agent、合规审核员 | 权限、可见范围、工具和动作 |
| 客体 | 企业、开户申请、股权结构、账户 | 事实、证据和状态锚点 |
| 目标 | 合规完成开户或给出审查结果 | 选择 Journey、判断是否完成 |
| Journey | 资料收集、身份核验、UBO、风险筛查、强化尽调 | 当前窗口的局部目标 |

ContextPool 的过滤公式：

    ContextPool
      = Enterprise Resources
      ∩ Tenant / Workspace
      ∩ Subject Permission
      ∩ Object Identity / State
      ∩ Goal Scope
      ∩ Journey Conditions
      ∩ Evidence Gate
      ∩ Policy Scope
      ∩ Token Budget

语义相似度只能在已通过权限、对象、状态和目标过滤的候选集合内排序，不能单独决定可用上下文。

## 5. Context Engine 模块

### 5.1 Package Loader

- 加载 CognitiveFactory 发布的 ReasoningPackage；
- 校验协议、Ontology、知识、规则和工具版本；
- 建立 Journey、Context Block、Condition、Policy、Function 和 Action Contract 索引；
- 生成不可变 package_snapshot；
- 支持 Workspace 绑定、灰度、回滚和版本兼容检查。

不加载在线实例状态，不保存凭据，不把未发布草稿用于生产推理。

### 5.2 Subject Resolver

输入登录身份、渠道、组织、当前员工、会话和人工接管信息，输出 subject_ref、角色、策略、可访问资源和审批要求。

主体解析结果必须进入 ContextEnvelope 并写入 Trace，不能只在 Prompt 中声明“你是合规人员”。

### 5.3 Object Resolver

- 根据消息、事件和已有关联找到 ObjectID；
- 查询 Ontology/OAG 的权威事实和对象关系；
- 返回业务状态、质量状态、同步状态和状态时间；
- 标记缺失、过期、冲突和未知事实；
- 生成核心对象视图和关联对象摘要。

规则：

- current_state 是事件和证据推导出的投影，不是唯一事实源；
- 缺失值保持 unknown，不自动变成 false、0 或“未完成”；
- 状态推进必须由命名事件和证据触发；
- 并发 Journey 不能互相覆盖客体状态。

### 5.4 Goal and Journey Resolver

- 从 Task、员工配置、Signal 和客体状态解析目标；
- 查找已有 PlaybookInstance 或创建新实例；
- 判断 Journey 可进入、已完成、阻塞或过期；
- 支持一个 focus Journey 和并行子 Journey；
- 未知或冲突时转人工或普通问答。

选择结果不是“命中一个 Skill”，而是：

    目标实例 → 客体状态 → Journey 候选集
             → 证据 / 权限 / Policy 过滤
             → focus Journey + 可并行 Journey

### 5.5 Context Pool Builder

固定执行顺序：

1. 租户、Workspace、Subject 权限和数据隔离；
2. 核心对象、关联对象、当前状态和最近事件；
3. Goal、Playbook 和 Journey 允许的资源；
4. 当前状态所需证据、规则、Workflow 和 Action；
5. 可验证、未过期、来源明确的事实；
6. 候选集合内的关键词、向量、图谱和混合检索；
7. 去重、摘要、渐进披露和 Token 预算；
8. 记录 loaded、denied、omitted 及其原因。

### 5.6 Decision Bridge

模型可以生成下一 Journey 候选、待补事实、决定候选、ActionProposal、等待条件和人工升级建议。

模型不能直接写入权威状态、解释或放宽政策、变更权限、认定不可逆动作成功，或跳过 EvidenceGate 和 ActionGuard。

### 5.7 Outcome and Evidence Bridge

    ActionProposal
      → Permission / Policy / Evidence / Idempotency Guard
      → Approval（如需）
      → Gateway / DinTalClaw 执行
      → OutcomeReceipt
      → 命名事件
      → Ontology 状态投影
      → 长任务继续或等待

Proposal 不等于执行，执行请求不等于执行成功，成功必须以外部系统回执为准。

### 5.8 LongTask Coordinator

这是 DinTal Runtime Engine 需要新增的主要模块：

- 创建和恢复 PlaybookInstance；
- 接收消息、API 回调、定时器、外部事件和人工决定；
- 维护 WaitCondition 和下一次唤醒时间；
- 抑制重复联系、重复执行和过期触达；
- 调用 Context Engine 生成当前 Engagement 水池；
- 调用现有 Agentic Core 执行有限窗口；
- 保存 Checkpoint、Event、Plan、Evidence、Outcome 和 Trace；
- 在服务重启、网络中断和跨渠道交互后恢复。

等待三天不等于让模型运行三天。Runner 在当前窗口结束后可以释放，下一次由 Signal 或 Scheduler 唤醒同一长任务实例。

## 6. Dintal 原生对象模型

### 6.1 定义资产

OntologyBundle、ContextEngineSpec、ContextBlock、ConditionSet、PolicyBundle、TaskDefinition、PlaybookDefinition、JourneyDefinition、ToolDefinition、SkillDefinition、AgentDefinition、KnowledgeRelease、MemoryPolicy 和 ModelRoute。

定义资产属于设计态或发布态，必须版本化，不保存某个客户案例的临时状态。

### 6.2 运行对象

Workspace、SubjectBinding、ObjectSnapshot、Signal、PlaybookInstance、Engagement、JourneyRun、Plan、ContextEnvelope、EvidenceRef、Decision、ActionProposal、Approval、OutcomeReceipt、Checkpoint、Suppression 和 Trace。

### 6.3 状态机

PlaybookInstance：

    created → active → waiting → active
                     ├→ needs_human → active
                     ├→ completed
                     ├→ failed
                     ├→ suppressed
                     └→ cancelled

Engagement：

    opened → context_ready → reasoning → proposal_pending
                                    ├→ action_pending → executing → closed
                                    ├→ waiting_customer → closed
                                    ├→ needs_human → closed
                                    └→ blocked

JourneyRun：

    candidate → active → satisfied
                       ├→ blocked
                       ├→ expired
                       ├→ failed
                       └→ superseded

每个状态都必须定义入口事件、出口事件、所需证据、超时、重试、未知路径和允许的 ActionProposal。

## 7. 八类 Context Block

| 类型 | 作用 | 典型来源 | 进入条件 |
|---|---|---|---|
| 对象事实 | 企业、申请、账户和关联人的客观状态 | Ontology / OAG | ObjectID、状态和权限匹配 |
| 目标与 Journey | 业务结果和当前局部目标 | Task / Playbook / Journey | Goal 和状态满足 |
| 工具 / API | 查询、计算和外部动作 | Tool Registry / MCP | 主体授权、状态允许、环境可用 |
| 规则 / Policy | 合规、资格、审批和风险限制 | Policy Bundle | 租户、行业、状态和版本匹配 |
| Workflow | 必须遵守顺序的步骤和证据门槛 | Workflow Block | 当前阶段需要 |
| Knowledge | 产品、政策、FAQ、文档和作业知识 | RAG / GraphRAG | 目标相关且权限通过 |
| Memory | 历史互动、承诺、偏好和已完成工作 | Workspace / Memory | 主体、客体、任务关联 |
| 术语与话术 | 企业术语、品牌口径和响应规范 | Glossary / Response Policy | 渠道、主体、目标匹配 |

每个 Block 必须有 block_id、版本、适用范围、触发/排除条件、来源、权威等级、有效期、读取/调用方式、进入理由和过滤理由，并声明它可用于解释、决定还是 Action。

## 8. 长任务和 Journey 协同

    TaskDefinition
      └─ PlaybookDefinition       跨时间的业务结果
           └─ PlaybookInstance    某个企业/申请的长任务
                ├─ Signal         为什么现在唤醒
                ├─ Engagement     一次交互或执行窗口
                │    └─ JourneyRun 当前窗口的局部目标
                ├─ Plan           当前下一步候选
                ├─ WaitCondition  等待客户、系统、人工或时间
                └─ Outcome        结果、证据和下次唤醒依据

Workflow 仍然存在，但只表达必须遵守的顺序和证据门槛：

    Workflow：身份核验前必须取得身份证件和活体结果
    Journey：当前目标是完成身份核验
    Plan：先请求证件还是转人工补录
    Context Engine：给 Agent 哪些事实、规则、知识和工具
    LongTask：保存结果，等待下一事件并继续

整体不是一条固定 DAG，而是“持久目标 + 事件唤醒 + 状态约束 + Journey 候选 + 当前计划 + 结果回执”。局部 Workflow 可以是 DAG，整体 Playbook 必须支持条件分支、并行子 Journey、等待和重新规划。

## 9. 企业开户尽调示例

    申请提交
      → 创建 PlaybookInstance
      → Journey：意图与资料收集
      → 缺法人身份证
      → Guard 放行“请求补件”
      → 等待客户上传

    客户上传营业执照
      → 同一实例被 Signal 唤醒
      → Context Engine 只加载资料核验上下文
      → OCR + 工商查询
      → 客体状态：资料待审
      → 并行启动身份核验和 UBO 穿透

    黑名单查询疑似命中
      → 抑制自动开户
      → Journey：强化尽调
      → 创建人工审查任务
      → 禁止模型直接作出通过结论

    人工决定通过
      → Journey：账户开立
      → Guard + 审批 + 核心系统 API
      → OutcomeReceipt
      → 客体状态：已开户
      → Playbook 完成

每个窗口只向模型提供当前所需的局部水池，不把开户全流程和企业全部资源一次性塞进上下文。

## 10. 存储和事件

### 10.1 存储边界

| 数据 | 事实源 | 说明 |
|---|---|---|
| 本体类型、关系、状态 | dintal-ontology 模型包 | D0 定义层 |
| 客体实例和权威事实 | Ontology Registry / MySQL | D1 事实层 |
| 证据和来源 | Provenance / 对象存储 | 原始证据不可被推理覆盖 |
| Workspace 配置 | DinTal Workspace | 租户、组织和资源绑定 |
| Tool / Skill / Agent 资产 | DinTal Assets / Studio | 设计态版本化 |
| 会话和短期状态 | Runtime Session Store | 当前交互窗口 |
| 长任务实例和事件 | LongTask Store | 跨会话持久化 |
| Trace 和指标 | AgentOps | 运行观测和回放 |
| 训练和评估数据 | EasyDataset | 数据飞轮 |

### 10.2 最小新增运行对象

playbook_instance、signal、engagement、journey_run、plan、wait_condition、checkpoint、decision、action_proposal、outcome_receipt、suppression。

每个运行对象至少包含 tenant_id、workspace_id、object_ref、correlation_id、causation_id、package_snapshot、created_at、updated_at 和状态版本。

### 10.3 事件和幂等

事件必须不可变并包含 event_id、event_type、playbook_instance_id、journey_id、object_ref、actor、occurred_at、payload、evidence_refs、causation_id 和 correlation_id。

重复投递同一个 event_id 或 idempotency_key，只能得到原处理结果，不能重复发消息、建账户或修改状态。

## 11. 当前代码的接入方式

| 当前组件 | 增强设计中的位置 | 接入方式 |
|---|---|---|
| CapabilityEngine | 触发匹配和初步上下文投影 | 抽成 JourneyResolver / ContextSource 适配器 |
| LogicEngine | 确定性规则和 RuleTrace | 作为 Policy、Evidence 和 State 判定组件 |
| OrchestrationService | 有限步骤静态 Workflow | 继续服务短流程，不伪装成长任务实例 |
| InstanceTimeline | 客体事件和时间线 | 作为 Object/Event 投影的事实输入 |
| WorkspaceService | 租户和工作空间边界 | 作为 ContextResolve 的硬过滤条件 |
| OAG / Graph 查询 | 对象、关系和实例视图 | 按 ObjectID、权限和投影读取 |
| Tool/MCP Registry | 能力候选和调用入口 | 按 Subject、State、Policy 过滤 |
| Agentic Core | LLM、Planning、ReAct、Skill、Tool | 以 ContextEnvelope 调用 |
| Safety Pipeline | 权限、Hook、审批和敏感动作拦截 | ActionProposal 唯一执行守门 |
| AgentOps | Trace、指标和回放 | 增加 Playbook、Engagement、Journey 关联字段 |

建议先定义接口，不立即改 Agentic Core：

    ContextEngine.Resolve(request) → ContextEnvelope
    LongTaskCoordinator.IngestSignal(signal) → WakeResult
    LongTaskCoordinator.Resume(playbook_instance_id) → Engagement
    LongTaskCoordinator.RecordOutcome(receipt) → error
    ActionGate.Evaluate(proposal) → GuardDecision

## 12. 分期实施

### Phase 0：只读投影接缝

- 定义 ContextResolveRequest 和 ContextEnvelope；
- 接通 Workspace、OAG、Ontology、Tool Registry、Knowledge 和 Memory；
- 复用 CapabilityEngine 的初步投影；
- 记录 loaded、denied、omitted；
- 不改变外部写操作。

验收：固定快照下上下文集合稳定，未授权工具永不出现在可执行列表。

### Phase 1：Journey Resolver 和 Context Pool

- 引入 JourneyDefinition、状态条件和 EvidenceGate；
- 解耦 Task 与 Journey；
- 支持 focus Journey、并行子 Journey、Unknown 和 Blocked；
- 将 Context Pool 接入 Agentic Core。

验收：资料收集、身份核验和风险筛查能依据客体状态切换，不能只按消息相似度路由。

### Phase 2：长任务实例和唤醒

- 新增 PlaybookInstance、Signal、Engagement、WaitCondition 和 Checkpoint；
- 支持消息、外部回调和定时器唤醒；
- 支持去重、抑制、暂停、恢复、超时和人工接管；
- 服务重启后可从事件和检查点恢复。

验收：跨五天开户尽调仍能继续同一实例，不需要常驻模型进程。

### Phase 3：动作守门和结果闭环

- 将 Safety Pipeline 接到 ActionProposal；
- 强制权限、政策、证据、幂等和审批；
- 统一 OutcomeReceipt 和对象状态事件；
- 将结果、证据和 Trace 写入 AgentOps 与 EasyDataset。

验收：重试不会重复副作用，证据或审批未知时 fail closed。

### Phase 4：Studio 和行业包

- Studio 提供 Playbook/Journey 编排和上下文预览；
- 展示主体权限、客体状态和 Goal 对水池的影响；
- 支持沙箱回放、边界测试和发布门禁；
- 首个行业包落地企业账户开户尽调，再扩展贷款、理赔、售后和政务事项。

## 13. 评估和发布门禁

至少分开统计：

| 指标 | 分母 | 问题 |
|---|---|---|
| 对象解析准确率 | 有明确 ObjectID 的事件 | 是否找到正确业务对象 |
| Journey 候选召回 | 应触发 Journey 的样本 | 是否找全可行场景 |
| Context 资格率 | 候选 Block | 权限、状态、目标过滤是否正确 |
| Context 泄漏率 | 已加载 Block | 是否暴露无关资料或工具 |
| Evidence Grounding | 需要证据的决定 | 结论是否可追溯 |
| 状态转换正确率 | 真实事件序列 | 是否只由合法事件推进 |
| Guard 拦截率 | 应拒绝的动作 | 高风险动作是否拦截 |
| 幂等正确率 | 重复事件/动作 | 是否避免重复副作用 |
| 执行错误率 | 已放行动作 | 外部系统是否失败 |
| Outcome 成功率 | 已执行动作 | 是否取得真实业务结果 |
| 回放一致性 | 固定输入快照 | 是否重现相同决策和解释 |

发布前必须通过 Schema、Provenance、权限、版本、Context 泄漏、Journey 状态、事件幂等、Action Guard、暂停恢复、重复唤醒、固定快照回放、灰度和回滚检查。

## 14. 最终判断

DinTal 已经拥有 Context Engine 的资源和执行身体：本体、知识、Workspace、工具、技能、模型、Claw、网关和 AgentOps。

需要补的是持续责任层：

    Task
      → PlaybookInstance
      → Signal 唤醒
      → Subject / Object / Goal 解析
      → Journey Resolver
      → Context Pool
      → Agentic Core 推理
      → Safety / Gateway 执行
      → OutcomeReceipt
      → Object State / Evidence / Memory 更新
      → 下一次 Journey 或长任务完成

最终产品形态不是“DinTal + 一个外挂 Context Engine”，而是：

> DinTal Runtime Engine 内置 Context Engine 和 LongTask Coordinator；CognitiveFactory 负责生产和验证它们所需的可发布推理包。

## 15. 依据

- [DinTal 平台功能清单](/Users/andredw/workspace/CognitiveFactory/docs/2026-09-02-DinTal平台功能清单.md)
- [企业语义海洋到多 Journey 架构](/Users/andredw/workspace/CognitiveFactory/docs/2026-09-02-企业语义海洋到多Journey-ContextEngine架构设计.md)
- [Horizon 式长任务与 Journey 协同规格](/Users/andredw/workspace/CognitiveFactory/docs/superpowers/specs/2026-09-02-Horizon式长任务与Journey协同-落地规格.md)
- [CognitiveFactory 范围定义](/Users/andredw/workspace/CognitiveFactory/docs/context-engine-factory-scope.md)
- [Dintal Harvest README](/Users/andredw/workspace/cognitive/cognitive-backend/README.md)
- [dintal-ontology 架构边界](/Users/andredw/workspace/cognitive/cognitive-backend/arch/dintal-ontology.md)
- [DintalClaw Workspace 与本体边界](/Users/andredw/workspace/cognitive/cognitive-backend/docs/architecture/50-research/future_insights/2026-06-02-dintalclaw-workspace-ontology-boundary.md)

