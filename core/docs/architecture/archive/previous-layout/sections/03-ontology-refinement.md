---
title: "§03 导师本体微调与变更闭环"
parent: dintal-harvest-architecture.md
version: v0.2
status: Draft
author: Claude
date: 2026-05-26
last_updated: 2026-05-27
---

# §03 导师本体微调与变更闭环

## 1. 背景与目标

导师能从业务语义和历史问答中发现本体缺口，但正式本体会影响意图路由、采集字段、校验规则、实体存储和查询可见性，不能被导师建议直接修改。本节定义独立于 §12 只读工作台的变更闭环：**导师对本体微调修正 → 查看本体详情 → 产生任务规划 → 提交本体审核 → 产生本体变更 → 采集任务生成 → 数据入库审核**。

目标是让业务反馈进入本体演进飞轮，同时保留 DataArchitect 对 schema 变更的治理权，以及 Reviewer 对采集数据质量的裁决权。

### 1.1 设计原则

1. **草案先行**：导师只能创建 `OntologyChangeDraft`，不能直接修改正式 `OntologyModel` 或 model pack。
2. **先规划后审核**：任何草案必须先形成 `ChangePlan`，明确本体 diff、影响范围、风险等级、采集任务建议。
3. **本体审核与数据审核分离**：DataArchitect 审核本体变更，Reviewer 审核采集结果，两个队列不能混用。
4. **版本是唯一正式入口**：只有 DataArchitect 通过后，才生成正式 `OntologyChange` 与版本事件。
5. **采集任务只消费已批准版本**：`CollectionTask` 必须由 approved ontology version 或已批准 `ChangePlan` 生成。
6. **全链路可追溯**：草案、规划、审核、版本、采集任务、数据审核都要能回连到触发它们的本体详情或历史问题。

## 2. 应用架构 (Application Architecture)

### 2.1 系统上下文 (Context)

§03 位于 Harvest 的本体治理与采集编排交界处。它承接 §12 暴露出的本体详情、历史问题、回答缺口和影响分析，但不属于只读图谱本身；它是把”看见问题”转化为”受控变更”的流程层。

参与角色：

| 角色 | 责任 | 禁止事项 |
|------|------|----------|
| 导师 | 提出本体微调草案、补充业务理由、触发规划 | 不得直接生成正式版本 |
| DataArchitect | 审核本体 diff、风险、元模型合规性 | 不审核采集数据质量 |
| Reviewer | 审核采集入库结果、修正或拒绝低置信数据 | 不裁决 schema 是否应变更 |
| Harvest Engine | 生成规划、采集任务、状态流转与追溯关系 | 不绕过 ontology Registry/Provenance 接口写库 |

### 2.2 容器图 (Container Diagram)

```mermaid
graph TD
    Mentor[导师] -->|提出微调| ChangeAPI[ChangeFlow API]
    Architect[DataArchitect] -->|本体审核| ChangeAPI
    Reviewer[Reviewer] -->|数据审核| ReviewAPI[Data Review API]

    Workbench[§12 Cognitive Graph Workbench] -->|本体详情 / 历史问题上下文| ChangeAPI

    ChangeAPI --> Draft[OntologyChangeDraft]
    ChangeAPI --> Planner[Change Planner<br/>影响分析 + 任务规划]
    Planner --> Plan[ChangePlan]
    Plan --> OReview[OntologyReviewTask]

    OReview -->|approve| OntologyTracer[OntologyTracer<br/>OntologyChange / Version]
    OReview -->|reject| Draft

    OntologyTracer -->|approved version| TaskPlanner[Collection Task Planner]
    Plan -->|approved plan| TaskPlanner
    TaskPlanner --> CTask[CollectionTask]
    CTask --> Pipeline[Ingest Pipeline<br/>§06 / §07]
    Pipeline -->|write via ontology| Registry[Entity Registry]
    Pipeline -->|unverified / conflict| DReview[DataReviewTask]
    DReview --> ReviewAPI

    Registry --> Provenance[Provenance]
    DReview -->|verified| Registry
```

### 2.3 核心服务职责

| 组件 | 职责 | 技术栈 | 边界 |
|------|------|--------|------|
| `ChangeFlow API` | 创建草案、生成规划、提交审核、记录审核结果 | Go HTTP / 后续 Tool 接口 | 不直接写正式本体 |
| `Change Planner` | 生成本体 diff、影响分析、风险等级、采集任务建议 | Go | 不调用 LLM SDK |
| `OntologyReviewTask` | 承载 DataArchitect 审核动作与意见 | Go DTO / 后续持久化 | 只裁决 schema 变更 |
| `Collection Task Planner` | 根据已批准变更生成采集任务 | Go | 只消费 approved version/plan |
| `Ingest Pipeline` | 执行采集、抽取、校验、索引、溯源 | Go | 复用 §06/§07 管线 |
| `DataReviewTask` | 承载 Reviewer 对采集数据的审核 | Go DTO / 后续持久化 | 只裁决数据质量 |
| `OntologyTracer` | 记录正式本体版本事件 | Go | 只接收审核通过的变更 |

## 3. 技术架构 (Technical Architecture)

### 3.1 技术栈总览

| 层级 | 选型 | 版本/形态 | 选型理由 |
|------|------|-----------|----------|
| 流程入口 | HTTP API / Tool wrapper | Go | 先在 demo 中验证，后续可注册到 DinTalClaw Tool |
| 状态模型 | 显式枚举状态机 | Go string enum | 防止草案绕过审核 |
| 规划器 | 规则驱动影响分析 | Go | 遵守 harvest 不持有 LLM provider 约束 |
| 采集调度 | goroutine + cron | 既有约束 | 禁止 Redis/Celery |
| 存储访问 | ontology Registry / Provenance interface | 既有边界 | harvest 不直接操作数据库 |
| 前端展示 | 接入 §12 图谱节点或独立流程视图 | 原生 HTML 优先 | 不扩大前端工程范围 |

### 3.2 分层拓扑

```mermaid
graph TD
    subgraph 展示与入口层
        WB[§12 Workbench]
        ChangeView[ChangeFlow View<br/>草案 / 规划 / 审核 / 任务]
        ReviewView[Data Review View]
    end

    subgraph 应用层
        ChangeAPI[ChangeFlow API]
        PlanAPI[Plan API]
        OntologyReviewAPI[Ontology Review API]
        CollectionTaskAPI[Collection Task API]
        DataReviewAPI[Data Review API]
    end

    subgraph 编排层
        DraftSvc[Draft Service]
        ImpactAnalyzer[Impact Analyzer]
        ChangePlanner[Change Planner]
        TaskPlanner[Collection Task Planner]
        StateMachine[ChangeFlow State Machine]
    end

    subgraph 领域层
        Model[OntologyModel]
        Changes[OntologyTracer]
        Pipeline[Ingest Pipeline]
        Registry[Entity Registry]
        Provenance[Provenance]
        Quality[Quality State Machine]
    end

    WB --> ChangeAPI
    ChangeView --> ChangeAPI
    ReviewView --> DataReviewAPI

    ChangeAPI --> DraftSvc
    PlanAPI --> ChangePlanner
    OntologyReviewAPI --> StateMachine
    CollectionTaskAPI --> TaskPlanner
    DataReviewAPI --> StateMachine

    ChangePlanner --> ImpactAnalyzer
    ImpactAnalyzer --> Model
    StateMachine --> Changes
    TaskPlanner --> Pipeline
    Pipeline --> Registry
    Pipeline --> Provenance
    Registry --> Quality
```

### 3.3 状态机分析

§03 的状态机不是单一”任务状态”，而是一个跨域流程状态机：前半段治理 **schema 是否可以变**，后半段治理 **变更带来的数据是否可以被查询使用**。它必须同时约束三类对象：

| 对象 | 归属 | 状态机责任 |
|------|------|------------|
| `OntologyChangeFlow` | 流程聚合根 | 串联草案、规划、审核、版本、采集、数据审核 |
| `OntologyReviewTask` | 本体审核子任务 | 只裁决本体 diff 是否能进入正式版本 |
| `DataReviewTask` | 数据审核子任务 | 只裁决采集结果是否可进入 verified 查询域 |

设计重点：

1. `OntologyChangeFlow.status` 是端到端汇总状态，不替代子任务状态。
2. `OntologyReviewTask` 与 `DataReviewTask` 必须分表/分类型建模，不能复用同一个 `review.ReviewTask` 结构表达两类审核。
3. 任何会生成正式 `OntologyChange`、`CollectionTask`、`verified Entity` 的迁移都必须有明确事件、角色和守卫条件。
4. 状态迁移必须追加 `StateTransition` 审计记录，不能只覆盖当前状态。

### 3.4 主状态机

```mermaid
stateDiagram-v2
    [*] --> draft_created: CreateDraft
    draft_created --> planning: GeneratePlan
    planning --> plan_ready: PlanGenerated
    planning --> draft_created: PlanFailed
    plan_ready --> ontology_review_pending: SubmitOntologyReview
    ontology_review_pending --> ontology_review_rejected: RejectOntologyChange
    ontology_review_pending --> ontology_review_approved: ApproveOntologyChange
    ontology_review_rejected --> draft_created: ReviseDraft
    ontology_review_approved --> ontology_applying: ApplyOntologyChange
    ontology_applying --> ontology_applied: OntologyChangeApplied
    ontology_applying --> ontology_apply_failed: ApplyFailed
    ontology_apply_failed --> plan_ready: RevisePlan
    ontology_applied --> collection_planning: GenerateCollectionTasks
    collection_planning --> collection_ready: CollectionTasksGenerated
    collection_ready --> collection_running: StartCollection
    collection_running --> collection_succeeded: CollectionSucceeded
    collection_running --> collection_failed: CollectionFailed
    collection_failed --> collection_ready: RetryCollection
    collection_failed --> collection_planning: ReviseCollectionPlan
    collection_failed --> ontology_applied_data_incomplete: MarkDataIncomplete
    ontology_applied_data_incomplete --> collection_planning: ReviseCollectionPlan
    ontology_applied_data_incomplete --> collection_ready: RetryCollection
    ontology_applied_data_incomplete --> closed: CloseWithKnownGap
    collection_succeeded --> data_review_pending: CreateDataReviewTasks
    collection_succeeded --> data_verified: AutoVerifyData
    data_review_pending --> data_verified: ApproveOrCorrectData
    data_review_pending --> data_rejected: RejectData
    data_rejected --> collection_ready: ReviseAndRetryCollection
    data_verified --> closed: CloseFlow
    closed --> [*]
```

### 3.5 状态定义

| 状态 | 含义 | 允许进入角色/系统 | 可执行动作 |
|------|------|------------------|------------|
| `draft_created` | 导师已提交草案，尚未规划 | 导师 | 修改草案、生成规划、撤回 |
| `planning` | 系统正在生成影响分析和任务规划 | 系统 | 完成规划、规划失败 |
| `plan_ready` | `ChangePlan` 已生成，可提交审核 | 导师 / DataArchitect | 提交本体审核、修改草案、重新规划 |
| `ontology_review_pending` | 等待 DataArchitect 审核 | DataArchitect | 通过、驳回 |
| `ontology_review_rejected` | 本体审核驳回 | 导师 | 根据驳回原因修改草案 |
| `ontology_review_approved` | 本体审核通过，尚未应用版本 | 系统 | 应用本体变更 |
| `ontology_applying` | 正在生成正式 `OntologyChange` 与新版本 | 系统 | 应用成功、应用失败 |
| `ontology_apply_failed` | 已通过审核但应用失败 | 系统 / DataArchitect | 修正规划、重新应用 |
| `ontology_applied` | 正式本体版本已生成 | 系统 | 生成采集任务 |
| `collection_planning` | 正在根据变更生成采集任务 | 系统 | 生成任务、规划失败 |
| `collection_ready` | 采集任务已创建，等待调度 | 系统 / DataOps | 启动采集、取消任务 |
| `collection_running` | 采集任务执行中 | 系统 | 完成、失败 |
| `collection_failed` | 采集失败 | 系统 / DataOps | 重试、回到规划、标记数据未闭环 |
| `ontology_applied_data_incomplete` | 本体已生效，但配套采集数据未补齐 | 导师 / DataOps / 系统 | 重试采集、修正规划、创建后续本体修正、带缺口关闭 |
| `collection_succeeded` | 采集完成，产生实体或属性值 | 系统 | 自动验证、创建数据审核任务 |
| `data_review_pending` | 等待 Reviewer 审核采集结果 | Reviewer | 通过、修正、拒绝 |
| `data_verified` | 数据已 verified，可进入查询域 | 系统 | 关闭流程 |
| `data_rejected` | 数据审核拒绝 | 导师 / DataOps | 修正规划并重跑采集 |
| `closed` | 流程闭环结束 | 系统 | 只读归档 |

### 3.6 事件、守卫条件与副作用

| 事件 | From | To | 触发者 | 守卫条件 | 副作用 |
|------|------|----|--------|----------|--------|
| `CreateDraft` | `[start]` | `draft_created` | 导师 | 包含目标本体引用、变更意图、业务理由 | 创建 `OntologyChangeDraft` 与审计记录 |
| `GeneratePlan` | `draft_created` | `planning` | 导师/系统 | 草案未关闭，目标本体存在 | 锁定当前本体版本快照 |
| `PlanGenerated` | `planning` | `plan_ready` | 系统 | 生成 diff、影响分析、风险等级、采集建议 | 写入 `ChangePlan` |
| `SubmitOntologyReview` | `plan_ready` | `ontology_review_pending` | 导师 | `ChangePlan` 完整且风险已标注 | 创建 `OntologyReviewTask` |
| `ApproveOntologyChange` | `ontology_review_pending` | `ontology_review_approved` | DataArchitect | 审核人具备 DataArchitect 角色，plan 未过期 | 记录审核意见与批准人 |
| `RejectOntologyChange` | `ontology_review_pending` | `ontology_review_rejected` | DataArchitect | 必须填写驳回原因 | 记录 rejection reason |
| `ApplyOntologyChange` | `ontology_review_approved` | `ontology_applying` | 系统 | 审核任务为 approved，目标版本仍匹配 | 调用 ontology runtime evolver |
| `OntologyChangeApplied` | `ontology_applying` | `ontology_applied` | 系统 | `ApplyApproved` 成功 | 生成 `OntologyChange`、新版本、重建索引 |
| `GenerateCollectionTasks` | `ontology_applied` | `collection_planning` | 系统 | 已存在 `AppliedChangeID` | 读取 `ChangePlan.collectionSuggestions` |
| `CollectionTasksGenerated` | `collection_planning` | `collection_ready` | 系统 | 至少一个任务或明确无需采集 | 创建 `CollectionTask[]` |
| `StartCollection` | `collection_ready` | `collection_running` | 系统 | 任务未取消，ConnectorProfile 可用 | 启动 §06/§07 Pipeline |
| `CollectionSucceeded` | `collection_running` | `collection_succeeded` | 系统 | Pipeline 完成并写入 Provenance | 关联产出实体与溯源 |
| `CollectionFailed` | `collection_running` | `collection_failed` | 系统 | Pipeline 任一步失败 | 记录失败 step、错误、重试次数 |
| `RetryCollection` | `collection_failed` / `ontology_applied_data_incomplete` | `collection_ready` | 系统 / DataOps | 未超过重试上限，ConnectorProfile 未失效 | 追加重试记录，不复制任务 |
| `ReviseCollectionPlan` | `collection_failed` / `ontology_applied_data_incomplete` | `collection_planning` | 导师 / DataOps | 失败原因指向数据源、字段映射或连接器配置 | 更新采集建议，保留原任务失败记录 |
| `MarkDataIncomplete` | `collection_failed` | `ontology_applied_data_incomplete` | 系统 | 本体已应用但采集无法完成 | 暴露“本体支持但数据未闭环”状态 |
| `CloseWithKnownGap` | `ontology_applied_data_incomplete` | `closed` | DataArchitect | 已接受该版本暂时无数据或无需采集 | 归档已知缺口，查询侧继续解释无可信数据 |
| `AutoVerifyData` | `collection_succeeded` | `data_verified` | 系统 | 满足 §07 自动 verified 条件 | 实体进入 verified 查询域 |
| `CreateDataReviewTasks` | `collection_succeeded` | `data_review_pending` | 系统 | 存在 unverified/conflict 数据 | 创建 `DataReviewTask[]` |
| `ApproveOrCorrectData` | `data_review_pending` | `data_verified` | Reviewer | Reviewer 有对应 skillTag，必要时填写修正字段 | 更新质量状态、记录 mutation |
| `RejectData` | `data_review_pending` | `data_rejected` | Reviewer | 必须填写拒绝原因 | 数据不可查询但保留溯源 |
| `CloseFlow` | `data_verified` | `closed` | 系统 | 无未完成子任务 | 归档流程 |

### 3.7 禁止迁移

| 禁止迁移 | 原因 |
|----------|------|
| `draft_created → ontology_applied` | 导师草案不得绕过规划和 DataArchitect 审核 |
| `plan_ready → collection_ready` | 草案未成为正式本体版本前不得生成采集任务 |
| `ontology_review_pending → collection_ready` | 审核未完成，采集字段没有正式 schema 依据 |
| `collection_succeeded → closed` | 采集完成不等于数据可查询，必须自动 verified 或进入 Reviewer 审核 |
| `collection_failed → ontology_review_rejected` | 采集失败不能反向改变已经通过的本体审核结论 |
| `collection_failed → draft_created` | 本体版本已生效，不能把已应用版本当作未发生；若本体设计错误，必须创建新的修正 Flow |
| `ontology_applied_data_incomplete → data_verified` | 没有 verified 数据或 Reviewer 裁决，不能把缺口标成完成 |
| `data_review_pending → ontology_applied` | 数据审核不能反向批准本体变更 |
| `ontology_review_rejected → ontology_applied` | 驳回后必须修改草案并重新提交 |

### 3.8 角色权限矩阵

| 动作 | 导师 | DataArchitect | Reviewer | 系统 |
|------|:---:|:-------------:|:--------:|:----:|
| 创建/修改草案 | ✅ | ✅ |  |  |
| 生成规划 | ✅ | ✅ |  | ✅ |
| 提交本体审核 | ✅ | ✅ |  |  |
| 审核本体变更 |  | ✅ |  |  |
| 应用本体版本 |  |  |  | ✅ |
| 生成采集任务 |  |  |  | ✅ |
| 执行采集任务 |  |  |  | ✅ |
| 审核采集数据 |  |  | ✅ |  |
| 自动 verified |  |  |  | ✅ |
| 关闭流程 |  |  |  | ✅ |

### 3.9 失败与回退策略

| 失败点 | 处理方式 | 保留信息 |
|--------|----------|----------|
| 规划失败 | 回到 `draft_created`，允许导师补充上下文 | 失败原因、缺失字段、目标本体快照 |
| 本体审核驳回 | 进入 `ontology_review_rejected`，必须由导师修订后重新规划或提交 | 驳回人、驳回原因、风险项 |
| 本体应用失败 | 进入 `ontology_apply_failed`，禁止直接跳过；由 DataArchitect 判断是否修正规划 | runtime error、版本冲突、目标版本 |
| 采集任务生成失败 | 停留在 `collection_planning`，允许修正 ConnectorProfile 或采集建议 | 失败的 connector/profile/field |
| 采集执行失败 | 进入 `collection_failed`，允许重试、修正规划，或标记本体已应用但数据未闭环 | pipeline step、错误、重试次数 |
| 本体已应用但采集长期失败 | 进入 `ontology_applied_data_incomplete`，版本不回滚；查询侧暴露“本体支持但暂无可信数据” | AppliedChangeID、失败任务、已知缺口说明 |
| 数据审核拒绝 | 进入 `data_rejected`，不删除实体和 provenance，但 rejected 数据不可被查询 | 拒绝原因、Reviewer、实体 ID |

### 3.10 本体已应用但采集失败的补偿策略

本体变更和采集任务不是同一个事务。本体审核通过并成功生成版本后，`ontology_applied` 就是正式历史事实；后续采集失败不能静默回滚该版本，只能通过补偿流程暴露和修复缺口。

```mermaid
graph TD
    Applied[ontology_applied<br/>本体版本已生效] --> Task[collection_running<br/>采集执行]
    Task -->|失败| Failed[collection_failed]
    Failed -->|临时错误| Retry[collection_ready<br/>重试采集]
    Failed -->|字段映射/数据源错误| Replan[collection_planning<br/>修正规划]
    Failed -->|长期无法补齐| Incomplete[ontology_applied_data_incomplete<br/>本体支持但数据未闭环]
    Incomplete -->|重试| Retry
    Incomplete -->|修正规划| Replan
    Incomplete -->|本体设计错误| NewFlow[创建新的 OntologyChangeFlow<br/>追加修正变更]
    Incomplete -->|接受已知缺口| Closed[closed<br/>带缺口归档]
```

补偿原则：

| 原则 | 说明 |
|------|------|
| 版本不静默回滚 | `ontology_applied` 后必须保留版本、审核记录和 trace；如本体设计错误，创建新的修正 Flow |
| 任务可重试 | 网络、限流、源站临时失败走 `RetryCollection`，不创建重复本体变更 |
| 规划可修正 | ConnectorProfile、字段映射、数据源选择错误走 `ReviseCollectionPlan` |
| 数据缺口显式暴露 | 长期失败进入 `ontology_applied_data_incomplete`，查询侧说明“本体支持但暂无可信数据” |
| 查询不得假装成功 | 没有 verified 数据时，回答应解释采集失败或数据未审核，而不是返回空结果当作事实 |

查询侧语义：

| 场景 | 回答策略 |
|------|----------|
| 本体未支持字段 | “当前本体不支持该问题所需字段” |
| 本体已支持但采集失败 | “当前本体已支持该字段，但采集任务失败，暂无可信数据” |
| 本体已支持且数据待审 | “已有采集数据，但尚未通过 Reviewer 审核，不能作为可信答案” |
| 数据 verified | 正常回答，并展示证据链 |

禁止动作：

1. 不得因采集失败自动删除新属性或回滚版本。
2. 不得把 `collection_failed` 伪装成“无数据”。
3. 不得让 failed/unverified 数据进入 verified 查询域。
4. 不得用 Reviewer 的数据审核结果反向修改本体审核结论。
5. 不得覆盖失败记录；每次重试都必须追加 transition。

### 3.11 审计与幂等要求

状态机必须追加审计记录：

```go
type StateTransition struct {
    ID        string           `json:"id"`
    FlowID    string           `json:"flowId"`
    Event     ChangeFlowEvent  `json:"event"`
    From      ChangeFlowStatus `json:"from"`
    To        ChangeFlowStatus `json:"to"`
    Actor     string           `json:"actor"`
    Reason    string           `json:"reason,omitempty"`
    At        time.Time        `json:"at"`
    Metadata  map[string]any   `json:"metadata,omitempty"`
}
```

幂等规则：

1. `CreateDraft` 使用客户端提交的 `idempotencyKey` 或基于目标本体 + 变更内容生成 hash，避免重复草案。
2. `ApplyOntologyChange` 必须检查 `OntologyReviewTask.status == approved` 和 `Flow.appliedChangeId == ""`。
3. `GenerateCollectionTasks` 必须按 `FlowID + AppliedChangeID + ConnectorProfileID` 去重。
4. `ApproveOrCorrectData` 必须检查 `DataReviewTask.status` 未 resolved，避免重复裁决。
5. 所有失败重试只追加 transition，不覆盖历史记录。

### 3.12 与现有代码的落差

| §03 设计要求 | 当前代码现状 | 缺陷 |
|----------------|--------------|------|
| `OntologyChangeFlow` 聚合根 | 尚无对应模型 | 无法端到端追踪流程 |
| `OntologyChangeDraft` | 只有 `schema_plan.AddPropertyRequest` | 缺少来源问题、回答缺口、证据、本体节点引用 |
| `ChangePlan` | 有 `schema_plan.SchemaPlan` | 缺少结构化 diff、影响分析、风险等级、采集建议 |
| `OntologyReviewTask` | 复用 `review.ReviewTask` + `EntityType=OntologyEvolution` | 与数据审核任务混用，角色边界不清 |
| 审核后才能应用本体 | `Engine.Evolve` 会 auto-approve pending verdict | 存在绕过 DataArchitect 的路径 |
| `CollectionTask` 由已批准变更生成 | `engine.Collect` 可直接用 `CollectRequest` 执行 | 无 `AppliedChangeID/FlowID` 绑定 |
| `DataReviewTask` 关联 ChangeFlow | 现有 `ReviewTask` 只关联 Entity | 无法追溯到本体变更和采集任务 |
| 状态迁移审计 | 目前只有部分 provenance mutation | 缺少流程级 `StateTransition` |

### 3.13 最小工程落地方案

第一版不做持久化、不接真实前端框架，只建立状态机边界：

```text
changeflow/
├── types.go          # Flow/Draft/Plan/Task/Status/Event DTO
├── state_machine.go  # Transition(event) + guard + side effect interface
├── planner.go        # 从 Draft 生成 ChangePlan，复用 schema_plan 的部分逻辑
├── store.go          # 内存 Store 接口与实现，后续替换为 ontology 存储
└── service.go        # CreateDraft / GeneratePlan / SubmitReview / Verdict / GenerateTasks
```

改造顺序：

1. 新增 `changeflow` 包，定义聚合根、状态、事件、transition 审计。
2. 将 `schema_plan.SchemaPlan` 适配为 `ChangePlan` 的内部规划结果，而不是直接作为主流程模型。
3. 新增 `OntologyReviewTask`，禁止再用 `review.ReviewTask{EntityType: "OntologyEvolution"}` 表示本体审核。
4. 修改 `Engine.Evolve`：只允许接受已批准 `OntologyReviewTask` 或 `AppliedChangeRequest`，删除 auto-approve 路径。
5. 新增 `CollectionTask`，由 `AppliedChangeID + ChangePlan` 生成；`engine.Collect` 只作为执行器，不再作为任意入口。
6. 扩展数据审核任务，加入 `FlowID`、`CollectionTaskID`、`AppliedChangeID`，保留与现有 `review.Queue` 的兼容适配层。
7. 将 §12 图谱只读接入 `ChangeFlow` 查询结果，用于展示流程节点和状态，不在图上直接编辑正式本体。
## 4. 数据架构 (Data Architecture)

### 4.1 核心实体关系

```mermaid
erDiagram
    ONTOLOGY_CHANGE_FLOW ||--|| ONTOLOGY_CHANGE_DRAFT : starts_from
    ONTOLOGY_CHANGE_FLOW ||--|| CHANGE_PLAN : plans
    ONTOLOGY_CHANGE_FLOW ||--o{ ONTOLOGY_REVIEW_TASK : submits
    ONTOLOGY_CHANGE_FLOW ||--o{ COLLECTION_TASK : generates
    ONTOLOGY_CHANGE_FLOW ||--o{ DATA_REVIEW_TASK : observes

    ONTOLOGY_CHANGE_DRAFT }o--|| ENTITY_TYPE_DEF : proposes_change
    ONTOLOGY_CHANGE_DRAFT }o--o{ PROPERTY_DEF : proposes_change
    ONTOLOGY_CHANGE_DRAFT }o--o{ RELATION_DEF : proposes_change

    CHANGE_PLAN }o--o{ QUERY_TRACE : justified_by
    CHANGE_PLAN }o--o{ CONNECTOR_PROFILE : impacts
    CHANGE_PLAN }o--o{ ENTITY_TYPE_DEF : impacts

    ONTOLOGY_REVIEW_TASK }o--|| ONTOLOGY_CHANGE : approves
    ONTOLOGY_CHANGE }o--|| ENTITY_TYPE_DEF : changes
    ONTOLOGY_CHANGE }o--o{ PROPERTY_DEF : changes

    COLLECTION_TASK }o--o{ CONNECTOR_PROFILE : executes
    COLLECTION_TASK ||--o{ REGISTRY_ENTITY : produces
    DATA_REVIEW_TASK }o--o{ REGISTRY_ENTITY : reviews
    REGISTRY_ENTITY ||--o{ PROVENANCE : has
```

### 4.2 流程 DTO

```go
type OntologyChangeFlow struct {
    ID              string               `json:"id"`
    Status          ChangeFlowStatus     `json:"status"`
    Draft           OntologyChangeDraft  `json:"draft"`
    Plan            ChangePlan           `json:"plan"`
    OntologyReviews []OntologyReviewTask `json:"ontologyReviews"`
    AppliedChangeID string               `json:"appliedChangeId,omitempty"`
    CollectionTasks []CollectionTask     `json:"collectionTasks"`
    DataReviews     []DataReviewTask     `json:"dataReviews"`
    CreatedBy       string               `json:"createdBy"`
    CreatedAt       time.Time            `json:"createdAt"`
    UpdatedAt       time.Time            `json:"updatedAt"`
}

type ChangeFlowStatus string

type ChangeFlowEvent string

const (
    FlowDraftCreated          ChangeFlowStatus = "draft_created"
    FlowPlanning              ChangeFlowStatus = "planning"
    FlowPlanReady             ChangeFlowStatus = "plan_ready"
    FlowOntologyReviewPending ChangeFlowStatus = "ontology_review_pending"
    FlowOntologyReviewRejected ChangeFlowStatus = "ontology_review_rejected"
    FlowOntologyReviewApproved ChangeFlowStatus = "ontology_review_approved"
    FlowOntologyApplying      ChangeFlowStatus = "ontology_applying"
    FlowOntologyApplyFailed   ChangeFlowStatus = "ontology_apply_failed"
    FlowOntologyApplied       ChangeFlowStatus = "ontology_applied"
    FlowCollectionPlanning    ChangeFlowStatus = "collection_planning"
    FlowCollectionReady       ChangeFlowStatus = "collection_ready"
    FlowCollectionRunning     ChangeFlowStatus = "collection_running"
    FlowCollectionSucceeded   ChangeFlowStatus = "collection_succeeded"
    FlowCollectionFailed      ChangeFlowStatus = "collection_failed"
    FlowOntologyAppliedDataIncomplete ChangeFlowStatus = "ontology_applied_data_incomplete"
    FlowDataReviewPending     ChangeFlowStatus = "data_review_pending"
    FlowDataVerified          ChangeFlowStatus = "data_verified"
    FlowDataRejected          ChangeFlowStatus = "data_rejected"
    FlowClosed                ChangeFlowStatus = "closed"
)
```

### 4.3 数据流向

```mermaid
graph LR
    Q[历史问题 / 回答缺口] -->|motivates| Draft[OntologyChangeDraft]
    Detail[本体详情 / 属性详情] -->|context| Draft
    Draft -->|impact analysis| Plan[ChangePlan]
    Plan -->|submit| OReview[OntologyReviewTask]
    OReview -->|approve| Change[OntologyChange / Version]
    OReview -->|reject| Draft
    Change -->|generate| CTask[CollectionTask]
    CTask -->|execute| Pipeline[Ingest Pipeline]
    Pipeline -->|unverified / conflict| DReview[DataReviewTask]
    DReview -->|approve| Entity[Verified Entity]
    Entity -->|answer evidence| Trace[QueryTrace / AnswerTrace]
    Trace -->|feedback| Q
```

### 4.4 API 设计

| API | 说明 | 返回 |
|-----|------|------|
| `POST /api/change-flows` | 导师提交本体微调草案 | `OntologyChangeFlow(status=drafted)` |
| `POST /api/change-flows/{id}/plan` | 生成影响分析与任务规划 | `OntologyChangeFlow(status=planned)` |
| `POST /api/change-flows/{id}/submit` | 提交 DataArchitect 本体审核 | `OntologyReviewTask` |
| `POST /api/change-flows/{id}/ontology-verdict` | DataArchitect 审核通过/驳回 | 更新后的 `OntologyChangeFlow` |
| `POST /api/change-flows/{id}/collection-tasks` | 根据已批准本体变更生成采集任务 | `CollectionTask[]` |
| `GET /api/change-flows/{id}` | 查看完整闭环状态 | `OntologyChangeFlow` |
| `POST /api/data-review-tasks/{id}/verdict` | Reviewer 审核采集数据 | 更新后的 `DataReviewTask` |

## 5. 交互设计 (Interaction Design)

### 5.1 导师本体微调入口

导师从本体类型、属性、关系或历史问题详情进入“提出微调”。右侧详情面板展示：

- 当前本体定义与元模型约束
- 触发微调的历史问题、回答缺口、证据链
- 建议变更类型：新增属性、修改属性说明、补充别名、新增关系、调整校验规则
- 影响范围：命中的历史问题、受影响实体类型、相关 ConnectorProfile、可能新增采集字段
- 草案状态：`drafted / planned / submitted_for_ontology_review / ...`

导师只能提交 `OntologyChangeDraft`，不能直接写正式 `OntologyModel` 或 `model_pack`。

### 5.2 任务规划与审核提交

点击“生成规划”后，系统展示 `ChangePlan`：

| 规划项 | 说明 |
|--------|------|
| 本体 diff | 新增/修改的 EntityType、Property、Relation、Rule |
| 影响分析 | 影响哪些历史问题、回答路径、实体实例、采集 Profile |
| 风险等级 | 低：别名/描述；中：新增属性；高：identity/rule/storage 变化 |
| 采集任务建议 | 需要新增或重跑哪些 CollectionTask |
| 审核要求 | DataArchitect 必审；高风险变更需二次确认 |

提交后生成 `OntologyReviewTask`，由 DataArchitect 审核。审核通过才产生正式 `OntologyChange` 与版本事件；审核驳回回到草案状态，保留驳回原因和修改历史。

### 5.3 本体变更到采集与数据审核

正式本体版本生成后，系统按 `ChangePlan` 生成采集任务：

```mermaid
graph TD
    Change[OntologyChange v1.1] --> Plan[ChangePlan]
    Plan --> C1[CollectionTask<br/>samr-recall: affected_count]
    C1 --> Pipeline[Pipeline 7 Steps]
    Pipeline --> Entity[Entity quality_state]
    Entity -->|verified| Queryable[可被推理查询]
    Entity -->|unverified / conflict| Review[DataReviewTask]
    Review -->|approve / correct| Queryable
    Review -->|reject| Hidden[不可见但保留溯源]
```

数据审核仍遵守 §07：官方高置信来源可以自动 verified；低置信、行业/UGC、冲突数据进入 Reviewer 队列。本体审核和数据审核在图上相连，但由不同角色裁决。

## 6. 范围与分期

### 6.1 本节做

1. 定义 `OntologyChangeFlow`、`OntologyChangeDraft`、`ChangePlan`、`OntologyReviewTask`、`CollectionTask`、`DataReviewTask` 流程模型。
2. 定义导师微调到本体审核的状态机。
3. 定义审核通过后生成正式 `OntologyChange` 与版本事件的边界。
4. 定义本体变更到采集任务、采集结果到数据审核的闭环。
5. 明确 DataArchitect 与 Reviewer 的职责分离。

### 6.2 本节不做

1. 不改变 §12 的只读认知图谱定位。
2. 不让导师直接编辑正式本体。
3. 不把本体审核和数据审核合并。
4. 不引入 Redis/Celery/外部队列。
5. 不在 harvest/ontology 中接入 LLM SDK。
6. 不绕过 ontology Registry/Provenance 直接写数据库。

### 6.3 实施分期

| 阶段 | 目标 | 验证方式 |
|------|------|----------|
| Phase 1 | 新增 ChangeFlow 只读/内存流程模型 | 能创建草案并查询状态 |
| Phase 2 | 新增 ChangePlan 生成能力 | 能展示 diff、影响分析、风险、采集建议 |
| Phase 3 | 新增 DataArchitect 本体审核 | 审核通过才生成 `OntologyChange` |
| Phase 4 | 新增 CollectionTask 规划 | 已批准版本能生成采集任务 |
| Phase 5 | 接入数据审核状态 | 采集结果按 §07 进入 Reviewer 审核 |
| Phase 6 | 与 §12 图谱联动 | 图谱能追溯草案、版本、任务、审核结果 |

## 7. 验收标准

1. 导师能从本体详情或历史问题生成 `OntologyChangeDraft`，但不能直接生成正式版本。
2. `ChangePlan` 能展示本体 diff、影响分析、风险等级、采集任务建议和审核要求。
3. DataArchitect 审核通过后才出现正式 `OntologyChange` 与新版本时间线事件。
4. DataArchitect 驳回后，草案保留驳回原因并回到可修改状态。
5. 已批准本体变更能生成 `CollectionTask`，并能追溯到触发它的草案和规划。
6. 采集结果若为 `unverified/conflict`，必须进入 Reviewer 数据审核队列。
7. 采集任务失败时必须进入 `collection_failed` 或 `ontology_applied_data_incomplete`，不得自动回滚本体版本。
8. 本体已支持但数据未闭环时，查询侧必须解释“暂无可信数据”的原因。
9. 本体审核任务与数据审核任务状态、角色、裁决动作分离。
10. 全链路不得违反 `harvest → ontology` 单向依赖、harvest 不直接操作数据库、harvest/ontology 不持有 LLM provider 的约束。

## 8. 技术决策记录 (ADR)

### [ADR-001] 导师微调必须走草案与 DataArchitect 审核

- **Status**: Accepted
- **Context**: 导师最了解业务语义，适合提出本体微调；但本体定义会影响意图路由、采集字段、校验、存储和查询可见性，不能让即时建议直接进入正式版本。
- **Decision**: 新增 `OntologyChangeFlow`，导师只能创建 `OntologyChangeDraft` 和触发 `ChangePlan`；正式 `OntologyChange` 必须由 DataArchitect 审核通过后生成。

| 方案 | 优势 | 劣势 | 适用场景 |
|------|------|------|----------|
| 导师直接改正式本体 | 速度最快 | 容易破坏 schema、采集任务和历史数据一致性 | 个人实验 |
| 草案 + DataArchitect 审核 | 兼顾业务输入与架构治理 | 多一个审核步骤 | 本节方案 |
| 只允许 DataArchitect 发起 | 治理最强 | 导师反馈进入本体太慢 | 强监管生产环境 |

- **Consequences**:
  - 好处：导师经验能进入闭环，同时保留本体版本治理。
  - 代价：需要新增草案、规划、审核状态模型。
  - 后续行动：实现 ChangeFlow API 与图谱节点/边扩展。

### [ADR-002] 本体审核与数据审核必须分离

- **Status**: Accepted
- **Context**: 本体审核决定“schema 能不能变”，数据审核决定“采集结果能不能被查询”。两者角色、证据、风险不同，混在一个任务队列会导致责任不清。
- **Decision**: 将 `OntologyReviewTask` 与 `DataReviewTask` 作为不同任务类型；前者由 DataArchitect 裁决，后者由 Reviewer 裁决。两类任务通过 `OntologyChangeFlow` 关联，但状态机独立。

| 方案 | 优势 | 劣势 | 适用场景 |
|------|------|------|----------|
| 合并审核队列 | UI 简单 | 角色边界混乱，容易误审 | 小型 demo |
| 分离审核队列 | 责任清晰，符合 §10 | 需要两类任务模型 | 本节方案 |
| 只审数据不审本体 | 实施快 | 本体变更缺少治理 | 不适合生产 |

- **Consequences**:
  - 好处：符合“DataArchitect 管本体、Reviewer 管数据”的组织边界。
  - 代价：工作台需要展示跨队列关联和端到端状态。
  - 后续行动：采集任务生成后，将数据状态按 §07 规则送入数据审核队列。

### [ADR-003] 采集任务只能由已批准本体变更生成

- **Status**: Accepted
- **Context**: 如果草案阶段就触发采集，会出现字段未被正式 schema 接纳但数据已进入审核或索引的问题。
- **Decision**: `CollectionTask` 只能由 `ontology_approved / ontology_applied` 之后的版本或已批准 `ChangePlan` 生成。

| 方案 | 优势 | 劣势 | 适用场景 |
|------|------|------|----------|
| 草案即采集 | 反馈快 | schema 与数据生命周期错位 | 探索实验 |
| 审核后采集 | 数据与正式本体一致 | 等待本体审核 | 本节方案 |
| 手工采集 | 灵活 | 难以追溯到本体变更 | 临时排障 |

- **Consequences**:
  - 好处：采集字段、校验和入库状态都有正式本体依据。
  - 代价：端到端闭环多一步等待。
  - 后续行动：任务规划阶段只生成建议，审核通过后才实例化 `CollectionTask`。

### [ADR-004] 采用显式状态机而不是复用审核队列状态

- **Status**: Accepted
- **Context**: 现有 `review.ReviewTask` 只表达数据审核的 pending/assigned/resolved，无法表达草案、规划、本体审核、版本应用、采集执行、数据审核的完整生命周期。
- **Decision**: 新增 `OntologyChangeFlow.status` 与 `StateTransition`，用显式事件驱动状态迁移；审核队列状态只作为子任务状态，不作为主流程状态。

| 方案 | 优势 | 劣势 | 适用场景 |
|------|------|------|----------|
| 复用 `review.ReviewTask.Status` | 改动少 | 无法表达跨域流程，混淆本体审核和数据审核 | 单一数据审核 |
| 显式 Flow 状态机 | 端到端可追溯，守卫条件清晰 | 需要新增状态模型和迁移校验 | 本节方案 |
| 工作流引擎 | 功能完整 | 过度设计，引入外部依赖风险 | 大规模流程平台 |

- **Consequences**:
  - 好处：所有关键迁移都有事件、角色、守卫条件和审计记录。
  - 代价：需要为状态迁移补充测试，避免非法跳转。
  - 后续行动：第一版在 `changeflow/state_machine.go` 中实现纯 Go 状态表。

## 9. 质量检查

- [x] 四大维度齐全（应用/技术/数据/ADR）
- [x] 所有图表使用 Mermaid
- [x] 系统边界清晰，外部依赖明确标注
- [x] 数据流向完整，无断裂链路
- [x] 技术选型有理由，未引入过度设计
- [x] 表格对比方案优劣
- [x] ADR 记录重大决策
- [x] 中文解释清晰，术语使用一致
