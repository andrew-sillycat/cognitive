# PCA 拟办 Journey：主体、客体与主协办双路由设计

> 状态：设计基线，尚未进入代码实现
>
> 原则：先冻结业务对象和事件边界，再实现状态机、上下文装配和推理逻辑。

## 一、设计结论

拟办不是围绕一个固定的“主体对象”进行判断，而是围绕一个可办理、可分派、可追踪的责任客体进行判断。

```text
RoutingCase
  └─ ResponsibilityMatter
       └─ WorkItem
            ├─ HandlingObject（可选）
            ├─ 主办责任单位
            └─ 协办责任单位
```

这里有两个必须区分的概念：

1. `RoutingCase` 是一次来文办理生命周期的技术载体，即 Journey 的生命周期主体。
2. `ResponsibilityMatter` 是本次拟办真正要处理和路由的责任客体。

`RoutingCase` 不等于责任主体，不能解释为“谁负责”。主办、协办单位是后续推理和人工确认产生的角色绑定。

## 二、主体、客体和责任角色

### 2.1 Journey 主体

```text
subject_ref = RoutingCase
```

它代表一次完整的收文办理过程：

```text
来文接收 → AI 拟办 → 办公室修正 → 领导批办 → 分派 → 办理 → 督办 → 回执 → 归档
```

这是技术上的生命周期主体，不是自然语言中的动作主体。

### 2.2 路由客体

`ResponsibilityMatter` 是必需的路由客体。它表达“这份来文中需要被办理和分派的责任事项”。

一个 `RoutingCase` 可以包含多个 `ResponsibilityMatter`，一份来文中的不同责任事项可以有不同的主办和协办单位。

### 2.3 WorkItem

`WorkItem` 是可以独立分派、独立证明、独立验收的最小责任单元。

```yaml
WorkItem:
  obligation_text: 研提资金安排意见
  deliverables: [资金意见材料]
  procedure: 财政资金/预算审核
  evidence_refs: [source-span-001]
  handling_object: null
```

`WorkItem` 不要求原文必须有语法主体。比如“请于本周五前研提意见并反馈”，可以在没有明确主体和具体业务对象的情况下形成可审计的责任任务。

### 2.4 HandlingObject

`HandlingObject` 是原文明确出现的具体业务对象，例如：

```text
项目、设施、材料、计划、问题、会议、整改事项、合同
```

它是可选的，只能由来源证据提升，不能为了填充本体而臆造。

因此必须区分：

```text
ResponsibilityMatter = 必须存在的路由责任客体
HandlingObject       = 可选的命名业务对象
```

## 三、角色不是“主体字段”

拟办过程中出现的单位和人员承担不同关系，不应全部塞进 `subject` 字段。

| 角色 | 关系 | 权限/职责 |
|---|---|---|
| 来文单位 | `source_actor` | 提供来文或提出办理请求 |
| 拟办人 | `proposer` | 分析材料并形成办理建议 |
| 批办领导 | `approver` | 审定、修改或否决拟办意见 |
| 主办责任单位 | `lead_assignee` | 牵头办理并负责最终综合结果 |
| 协办责任单位 | `co_assignee` | 完成独立协同 WorkItem 并提交成果 |
| 业务经办人 | `executor` | 实际处理被分派的 WorkItem |
| 催办人 | `supervisor` | 跟踪时限、催办、升级和结果核验 |

主办、协办是 `RoleAssignment`，其作用域必须绑定到具体 `WorkItem`，不能只有一个案件级单位名单。

## 四、PCAProposal 不是最终分派

AI 只产生拟办建议，不直接写入最终责任事实。

```yaml
PCAProposal:
  routing_case_id: case-001
  matters:
    - matter_id: matter-001
      work_items:
        - work_item_id: wi-001
          proposed_role_assignments:
            - unit: 区住建局
              role: lead
            - unit: 区财政局
              role: co
          evidence_refs: [source-span-021, rule-014]
          responsibility_proof: proof-001
  route: 分办落实
  requires_human_review: true
```

生命周期分为四种事实：

```text
AI 建议       = PCAProposal
办公室修正    = proposal.corrected 事件
领导确认      = proposal.approved 事件
最终分派      = assignment.confirmed 事实
```

原始 AI 建议必须保持不可变。文员修正和领导批办通过新版本或新事件记录，不覆盖原建议，确保能够比较“AI 建议—人工修正—最终结果”。

## 五、Journey 层级

拟办不是一条线性工作流，而是一个父 Journey 和多个并行子 Journey。

```text
OfficialDocumentHandlingJourney
│
├─ PCAReviewJourney
│   ├─ AI 拟办
│   ├─ 办公室修正
│   └─ 领导批办
│
├─ LeadExecutionJourney
│   └─ 主办单位办理 WorkItem
│
├─ CoExecutionJourney（每个独立协办 WorkItem 一个）
│   └─ 协办单位提交独立成果
│
└─ SupervisionJourney
    ├─ 到期提醒
    ├─ 催办
    ├─ 逾期升级
    └─ 办理结果核验
```

督办是分派之后可并行启动的子 Journey，而不是简单地把父 Journey 的状态改成“督办中”。

```text
主办办理 ─────────────────→ 办理完成
       └─ 督办/催办/逾期升级（并行）
```

## 六、父 Journey 状态

| 状态 | 进入事件 | 主要责任者 | 必要证据 | 退出事件 |
|---|---|---|---|---|
| `received` | `document.received` | 收文系统 | 原文和来源标识 | `case.proof_checked` |
| `ai_reasoning` | `case.proof_checked` | ContextEngine | 责任事项、WorkItem、证据链 | `proposal.created` |
| `proposed` | `proposal.created` | 拟办人 | PCAProposal | `review.required` / `proposal.approved` |
| `office_correction` | `review.required` | 办公室拟办人 | 修正原因和依据 | `proposal.corrected` |
| `office_corrected` | `proposal.corrected` | 办公室拟办人 | 新的主协办建议和证据 | `proposal.approved` |
| `approved` | `proposal.approved` | 批办领导 | 批示或确认记录 | `assignment.confirmed` |
| `assigned` | `assignment.confirmed` | 收发/业务系统 | OA 分派回执 | `work.started` |
| `in_progress` | `work.started` | 主办/协办单位 | 办理过程证据 | `outcome.completed` |
| `completed` | `outcome.completed` | 主办单位 | 主办结果和协办回执 | `case.closed` |
| `closed` | `case.closed` | 收文系统 | 归档凭证 | 终态 |

`blocked`、`unknown` 和 `review` 必须是显式状态，不能隐藏在 Prompt 分支中。

## 七、主办、协办双路由

主办和协办必须按 WorkItem 分派：

```yaml
LeadAssignment:
  work_item_id: wi-001
  unit_id: unit-housing
  role: lead
  operator_id: person-a
  due_at: 2026-09-10T18:00:00+08:00

CoAssignment:
  work_item_id: wi-002
  unit_id: unit-finance
  role: co
  operator_id: person-b
  due_at: 2026-09-08T18:00:00+08:00
```

主办单位负责：

- 牵头组织办理；
- 汇总协办成果；
- 对最终办理结果负责；
- 提交最终 `OutcomeReceipt`。

协办单位负责：

- 完成被分派的独立 WorkItem；
- 提交意见、材料、核查结果或专业结论；
- 对自身成果的真实性负责。

只记录“某单位协办”不足以形成责任证明，必须同时记录“协办什么、依据什么、交付什么”。

## 八、事件和证据

每个状态变化都由不可变事件驱动：

```text
document.received
case.proof_checked
proposal.created
review.required
proposal.corrected
proposal.approved
assignment.confirmed
work.started
supervision.created
supervision.cleared
outcome.completed
case.closed
```

责任证明至少包含：

```text
WorkItem
  → 责任句或当前任务证据
  → 组织职责/权责函数证据
  → 主办或协办角色规则
  → 独立贡献或牵头贡献闭合
```

人工修正可以改变责任绑定，但必须记录：

```text
修正人、修正时间、修正前值、修正后值、修正原因、引用依据
```

## 九、上下文引擎的职责边界

ContextEngine 在每个 Journey 阶段只装配当前决策所需的上下文：

```text
输入：制品版本 + RoutingCase 快照 + 当前 Journey 状态 + 事件 + 证据
输出：ContextBundle + PCAProposal 或状态转换建议
```

模型可以：

- 识别责任事项和 WorkItem 候选；
- 召回可能的主办、协办单位；
- 解释证据和生成责任证明候选；
- 标记不确定和需要人工复核的部分。

确定性逻辑必须负责：

- 证据是否属于当前案件；
- 单位是否在适用辖域内；
- 主办/协办是否满足角色规则；
- 是否存在独立贡献；
- 是否允许进入最终分派；
- 分派、回执和归档是否幂等。

## 十、必须冻结的设计不变式

1. 语义主体不是 `ResponsibilityMatter` 的必填字段，缺失时保持 `unknown`，不虚构。
2. 每个 `RoutingCase` 必须至少有一个可审计的 `ResponsibilityMatter` 或进入复核状态。
3. `HandlingObject` 只有在来源明确时才建立；不存在时允许无对象责任事项。
4. 主办、协办必须绑定到 `WorkItem`，不能只在案件级保存单位列表。
5. AI 建议、办公室修正、领导批办和 OA 最终分派必须是不同事件或版本。
6. 督办是可以并行启动的子 Journey，不能覆盖主办和协办执行状态。
7. 最终责任事实以领导批办和 OA 分派回执为准，不能以模型输出为准。
8. 所有结论都必须能回放到当时的制品版本、来源证据和事件快照。

## 十一、设计后的实现顺序

当前阶段不先改推理代码，按以下顺序落地：

1. 冻结上述对象字典和角色关系；
2. 冻结 Journey 状态、事件和终态；
3. 冻结 `PCAProposal`、`AssignmentDecision`、`OutcomeReceipt` 契约；
4. 用 5 个真实案件验证“无主体、有客体”和“有主体、有多个 WorkItem”两类情况；
5. 再实现父 Journey 与主办/协办/督办子 Journey；
6. 最后接入 ContextEngine 装配、证据门禁、回放和评测。

最终模型不是“识别一份事项的主体和客体”，而是：

```text
来文
→ RoutingCase 生命周期
→ ResponsibilityMatter 路由客体
→ WorkItem 原子义务
→ PCAProposal 主协办建议
→ 办公室修正
→ 领导确认
→ 主办/协办双路由
→ 督办并行跟踪
→ OutcomeReceipt 办理闭环
```

## 十二、用真实 source-only 案件校验模型

以下样本只使用 `eval/expanded_cases_102_forms` 中的来源文本和当前文书表单，不读取 hidden Gold。它们说明“语义主体可缺失、责任客体必须可构造、具体业务对象按来源提升”的模型可以覆盖不同文种。

| 案件特征 | 建模方式 | 不能做的事 |
|---|---|---|
| 安全生产整改通知，原文使用“各地区、各企业” | `ResponsibilityMatter` 由整改、闭环管理、书面报送等 WorkItem 构成；语义主体保持 `unknown` | 不能把“各地区、各企业”直接扩展成具体协办单位 |
| 体育中心片区交办事项，出现市体育中心、停车场、城市更新单元 | 建立多个 Matter 和命名 `HandlingObject`，分别绑定空间联动、停车资源、开放运营等 WorkItem | 不能把一份来文压成一个全局主办/协办名单 |
| 美丽城区—美丽单元—美丽细胞通知 | 按谋划、划定、填报、总结等独立义务拆 WorkItem；同一 Matter 可以有主办和多个协办 | 不能只依据“相关部门”生成协办证明 |
| 商场和门店外摆规范征求意见函 | 以《规范（征求意见稿）》为 `HandlingObject`，形成研提意见、汇总、反馈 WorkItem | 不能把发文机关当成本次办理的主办单位 |
| 生物医药创新研发中心场地租赁函 | 以研发中心、园区一期 106、租赁合同为命名对象，形成续租手续 WorkItem | 不能从项目名称推导额外职责 |

这些样本验证了三条设计边界：

1. 原文有明确主语时，可以保存为事实；原文无明确主语时，不影响责任事项建模。
2. 原文出现多个业务对象或多个动作时，必须拆成多个 WorkItem，责任单位按 WorkItem 绑定。
3. 来源只提供适用范围或泛化称谓时，只能生成范围事实，不能自动升级为具体主办或协办证明。

因此，第一批实现测试应覆盖两组最小样本：

```text
无语义主体 + 有责任客体：整改通知、征求意见函
有语义主体 + 多个业务对象：片区交办、项目租赁、建设事项
```

## 十三、当前代码与设计基线的差距

本节只记录设计审计结果，不在本轮修改代码。

### 13.1 RoutingCase 状态与 Journey 状态必须分离

当前 `RoutingCase` 已有 `received`、`proof_checked`、`adjudicating` 等状态，它们描述的是 ContextEngine 的推理流水线；本设计中的 `proposed`、`office_corrected`、`assigned`、`supervision`、`completed` 描述的是公文办理生命周期。

两者不能共用一套状态枚举：

```text
RoutingCaseState  = 推理与拟办计算过程
JourneyStage      = 公文办理业务生命周期
```

应由事件把两者关联起来，而不是把 Journey 阶段硬塞入 RoutingCase 的推理状态。比如：

```text
case.proof_checked       → JourneyStage.ai_reasoning
proposal.created         → JourneyStage.proposed
assignment.confirmed     → JourneyStage.assigned
outcome.completed        → JourneyStage.completed
```

### 13.2 案件级主协办字段只能是投影

`lead_unit_ids` 和 `co_unit_ids` 可以作为快速查询投影，但权威关系必须来自：

```text
RoleAssignment(work_item_id, organization_unit_id, role, decision_source)
```

原因是同一份来文的不同 WorkItem 可能由不同单位负责。案件级列表不能反向覆盖 WorkItem 级责任。

### 13.3 PCAProposal、AssignmentDecision、OutcomeReceipt 必须分成三个制品

它们的权限和事实等级不同：

| 制品 | 产生者 | 事实等级 | 能否直接分派 |
|---|---|---|---:|
| `PCAProposal` | ContextEngine | 建议 | 否 |
| `AssignmentDecision` | 办公室/批办领导/OA | 权威分派 | 是 |
| `OutcomeReceipt` | 主办/协办业务系统 | 办理回执 | 否，作为闭环证据 |

办公室修正和领导批办不能通过覆盖原 `PCAProposal` 实现，必须形成新版本或不可变事件。

### 13.4 双路由契约还需要执行字段

除了单位和角色，正式分派至少需要：

```text
assignment_id
work_item_id
organization_unit_id
operator_id（已知时）
role = lead | co
due_at
acknowledged_at
decision_source
evidence_refs
```

这样才能追踪“谁在什么时候收到什么责任、是否确认、是否按时提交”。

### 13.5 督办必须是子 Journey

督办不能作为主 Journey 的一个互斥状态，否则会覆盖主办和协办的真实执行状态。它必须通过 `parent_journey_instance_id`、`correlation_id` 和独立事件历史关联到父 Journey。

以上差距意味着实现顺序仍然是：先冻结独立的 Journey 状态域、事件契约和三个制品契约，再改状态机和运行时。

## 十四、三个核心契约草案

### 14.1 JourneyEvent

`JourneyEvent` 是所有生命周期变化的唯一事实入口。它不等同于某个数据库状态字段，也不允许用当前状态覆盖历史。

```yaml
JourneyEvent:
  schema_version: journey-event/1.0
  event_id: je-001
  event_type: proposal.corrected
  state_domain: journey
  journey_instance_id: journey-instance:case-001
  parent_journey_instance_id: null
  child_journey_instance_id: null
  case_id: case-001
  occurred_at: 2026-09-02T10:00:00+08:00
  recorded_at: 2026-09-02T10:00:01+08:00
  actor_ref: person:clerk-001
  actor_role: office_clerk
  source_system: authoring_studio
  correlation_id: case-001
  causation_id: je-000
  from_stage: proposed
  to_stage: office_corrected
  payload: {}
  evidence_refs: [office-note-001]
  artifact_revision: pca-context-engine/2026-09-02.1
  idempotency_key: case-001:proposal.corrected:3
```

强制规则：

- 事件不可变；重试同一个 `idempotency_key` 不得产生第二次状态变化。
- `state_domain` 明确事件属于 Journey、RoutingCase、Assignment 还是 Supervision，不能混用状态枚举。
- `causation_id` 指向触发本事件的上一个事件，`correlation_id` 串起同一办理链。
- 每个影响责任判断的事件都必须有来源证据或人工修正依据。
- 事件只能改变状态投影，不能直接修改历史 Proposal 或已确认 Assignment。

### 14.2 AssignmentDecision

`AssignmentDecision` 是办公室修正、领导批办或 OA 分派后形成的责任事实。AI 生成的 `PCAProposal` 不能直接充当它。

```yaml
AssignmentDecision:
  schema_version: assignment-decision/1.0
  decision_id: ad-001
  routing_case_id: case-001
  journey_instance_id: journey-instance:case-001
  responsibility_matter_id: matter-001
  work_item_id: wi-001
  decision_version: 2
  decision_status: confirmed
  decision_source: oa_dispatch
  role_assignments:
    - organization_unit_id: unit-housing
      operator_id: person:executor-a
      role: lead
      due_at: 2026-09-10T18:00:00+08:00
    - organization_unit_id: unit-finance
      operator_id: person:executor-b
      role: co
      due_at: 2026-09-08T18:00:00+08:00
  approved_by: person:leader-001
  approved_at: 2026-09-02T11:00:00+08:00
  supersedes_decision_id: ad-000
  evidence_refs: [leader-instruction-001, oa-receipt-001]
  proof_refs: [proof-001]
  idempotency_key: case-001:wi-001:assignment:2
```

强制规则：

- 默认每个 `WorkItem` 恰好一个主办单位，协办单位可为零个或多个；多主办必须由明确政策允许并记录原因。
- 同一单位不能同时被标记为同一 WorkItem 的主办和协办，除非规则明确允许。
- 责任绑定必须带 `work_item_id`，案件级主协办列表只能由它投影生成。
- 新决定通过 `decision_version` 和 `supersedes_decision_id` 替代旧决定，不能原地覆盖。
- `confirmed` 才能触发 `assignment.confirmed` 和实际双路由；`proposed` 或 `review` 不能派发。

### 14.3 OutcomeReceipt

`OutcomeReceipt` 是业务单位提交的办理回执，不等于系统自动判断的“完成”。回执需要经过验证才能推动 Journey 进入完成态。

```yaml
OutcomeReceipt:
  schema_version: outcome-receipt/1.0
  receipt_id: or-001
  routing_case_id: case-001
  journey_instance_id: journey-instance:case-001
  responsibility_matter_id: matter-001
  work_item_id: wi-001
  assignment_id: ad-001
  outcome_type: completed
  submitted_by: person:executor-a
  submitting_unit_id: unit-housing
  submitted_at: 2026-09-09T16:00:00+08:00
  result_summary: 已完成核查并提交汇总材料
  deliverable_refs: [file-001]
  evidence_refs: [oa-receipt-002, file-001]
  verification_status: verified
  verified_by: person:clerk-001
  verified_at: 2026-09-09T17:00:00+08:00
  idempotency_key: case-001:wi-001:outcome:1
```

强制规则：

- `completed` 是提交者声明，不是最终事实；必须经过 `verified` 或显式人工例外批准。
- `partial`、`unable_to_complete` 和 `rejected` 不得自动关闭 WorkItem。
- 每个 WorkItem 可以有多次回执，但只能有一个当前有效的已验证回执。
- 主办最终回执只有在全部必需 WorkItem 已验证，或领导批准例外时，才能关闭父 Journey。
- 回执必须能解析到交付物、系统记录、文档片段或其他可审计证据。

### 14.4 三个契约的关系

```text
PCAProposal
  └─ proposal.corrected / proposal.approved
       └─ AssignmentDecision
            └─ assignment.confirmed
                 └─ OutcomeReceipt
                      └─ receipt.verified
                           └─ JourneyStage.completed / closed
```

这条链把“模型建议”“人工确认”“系统分派”“业务回执”严格分开，避免模型输出直接变成责任事实，也避免收到一份回执就无证据地关闭案件。

## 十五、设计审计结果（2026-09-02）

对当前 `context_engine/core/business.py` 和 `context_engine/adapters/pca/model_projection.py` 做了静态核对，结果如下：

| 设计要求 | 当前证据 | 结论 |
|---|---|---|
| `RoutingCase`、`ResponsibilityMatter`、`WorkItem` 分层 | `business.py` 已有对应模型 | 基本满足 |
| Journey 有生命周期主体和追踪客体 | `JourneyInstance.subject_ref/tracked_object_ref`、PCA Journey 定义已存在 | 基本满足 |
| 独立的 `JourneyEvent` | 当前只有 `RoutingCaseEvent`，没有 `state_domain`、父子 Journey、因果链等字段 | 未满足 |
| 独立的 `AssignmentDecision` | 当前没有该模型 | 未满足 |
| 独立的 `OutcomeReceipt` | 当前没有该模型 | 未满足 |
| 主办/协办执行字段 | `RoleAssignment` 目前只有单位、角色、状态和证据，没有经办人、期限、确认时间 | 未满足 |
| 督办作为并行子 Journey | 当前 PCA 定义仍把 `supervision` 放在父 Journey 的状态列表中 | 概念未对齐 |
| 状态引用完整 | 当前 PCA Journey 的转换使用了 `office_correction`，但状态列表只有 `office_corrected` | 存在定义错误 |

这份审计不意味着立即修改代码。它的作用是明确：当前实现只能视为旧模型的部分承载，不能直接宣称已经实现本设计。进入实现阶段时，应优先解决上述契约和状态域问题，而不是先调模型 Prompt 或增加路由规则。

## 十六、对象关系图和端到端时序

### 16.1 对象关系

```text
SourceDocument
    │ document.received
    ▼
RoutingCase（Journey 生命周期载体）
    │ 1..n
    ▼
ResponsibilityMatter（必需的路由责任客体）
    │ 1..n
    ▼
WorkItem（原子责任义务）
    │ 0..n
    ├──────── targets ────────> HandlingObject（命名业务对象，可选）
    │
    ├──────── assigned-by ────> AssignmentDecision
    │                              │
    │                              ├─ lead → OrganizationUnit / Operator
    │                              └─ co   → OrganizationUnit / Operator
    │
    └──────── produces ───────> OutcomeReceipt

RoutingCase
    ├─ has ──────> PCAProposal（模型建议，不是最终分派）
    ├─ has ──────> PCAReviewJourney
    ├─ starts ───> LeadExecutionJourney
    ├─ starts ───> CoExecutionJourney（按 WorkItem）
    └─ starts ───> SupervisionJourney（并行）
```

### 16.2 端到端时序

```text
收文系统        ContextEngine       拟办人        批办领导       OA/路由系统       主办/协办       督办人
   │                │                │              │               │              │              │
   │ document.received              │              │               │              │              │
   ├────────────────>│              │              │               │              │              │
   │                │ 生成 Matter、WorkItem、PCAProposal           │              │              │
   │                ├──────────────>│              │               │              │              │
   │                │                │ review.required              │              │              │
   │                │                ├──────────────┤               │              │              │
   │                │                │ proposal.corrected            │              │              │
   │                │                ├──────────────────────────────>│              │              │
   │                │                │              │ proposal.approved             │              │
   │                │                │              ├───────────────>│              │              │
   │                │                │              │               │ assignment.confirmed
   │                │                │              │               ├──────────────>│              │
   │                │                │              │               │              │ receipt / progress
   │                │                │              │               │              │──────────────┤
   │                │                │              │               │              │              │ overdue / due
   │                │                │              │               │              │              ├─────────────>
   │                │                │              │               │              │              │ supervision events
   │                │                │              │               │              │              │
   │                │                │              │               │              │ outcome.submit
   │                │                │              │               │              ├──────────────>│
   │                │                │              │               │              │ receipt.verified
   │                │                │              │               │              │──────────────>│
```

这里最关键的时序约束是：

```text
AI 只能生成 PCAProposal
办公室可以修正 Proposal
领导或 OA 才能确认 AssignmentDecision
主办/协办才能提交 OutcomeReceipt
验证回执后才能关闭 Journey
```

## 十七、字段级来源和权威等级

为了防止模型候选、人工修正和 OA 事实混在一起，每个会影响责任判断的字段都要带来源和权威等级。

```text
provenance_kind = source | model | human | oa | system
authority_level = observed | candidate | corrected | approved | confirmed | verified
```

### 17.1 对象字段矩阵

| 对象 | 必填字段 | 可选字段 | 允许的权威来源 |
|---|---|---|---|
| `RoutingCase` | `case_id`、`source_document_ids`、事件历史 | 语义主体、外部业务对象 | 收文系统、来源文件 |
| `ResponsibilityMatter` | `matter_id`、`handling_request`、至少一个 WorkItem、证据 | `subject_ref`、`handling_object_ids` | 来源文本、规则解析、人工修正 |
| `WorkItem` | `work_item_id`、`obligation_text`、证据 | `HandlingObject`、程序阶段、交付物、期限 | 来源文本、程序知识、人工修正 |
| `RoleAssignment` | `work_item_id`、单位、角色、状态、证据 | 经办人、期限、确认时间 | Proposal、人工修正、领导批办、OA |
| `PCAProposal` | 案件、WorkItem、路线、候选角色、证明候选 | 复核原因、模型置信度 | ContextEngine，只能是候选 |
| `AssignmentDecision` | 案件、WorkItem、最终角色、批准/确认来源 | 经办人、期限、替代版本 | 办公室、领导、OA |
| `OutcomeReceipt` | 案件、WorkItem、提交单位、结果、证据 | 交付物、验证人、验证时间 | 主办/协办系统，验证后才闭环 |

### 17.2 字段写入权限

```text
SourceDocument / source span
  → 可以写入来源事实和引用位置

ContextEngine / LLM
  → 只能写 candidate、proof candidate、review reason

办公室拟办人
  → 可以追加 corrected 事件，不能删除原 Proposal

批办领导 / OA
  → 可以产生 approved、confirmed 的责任分派

主办 / 协办业务系统
  → 可以提交 OutcomeReceipt，不能自行把 Journey 改为 closed

验证器 / 督办人
  → 可以产生 verified、supervision 和例外批准事件
```

这套权限划分保证了：模型可以帮助理解非结构化来文，但不能越过人工审批和 OA 权威边界直接制造主办、协办或办理完成事实。
