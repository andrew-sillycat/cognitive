# Harvest Refinement Stable Core Design

## 背景

当前 §10.11 的本体微调闭环已经验证了业务方向，但现有 `changeflow` demo 和 19 状态硬编码状态机不适合作为稳定产品内核。稳定版本需要回到 DinTalClaw / RnDMaster / Harvest 的分层关系：DinTalClaw 负责运行时、LLM、Skill、Tool、UI；Harvest 负责采集、调度、推理、Gap 和治理编排；Ontology 负责本体、实体、质量状态和溯源。

本设计只收敛 `dintal-harvest` 内部稳定核心，不修改 `dintalclaw-masters` 运行时，不做 RnDMaster UI，不继续扩展 demo。

## 目标

构建一个可测试、可提交、可被 DinTalClaw 后续注册调用的 Harvest refinement 核心版本：

- 将导师本体微调闭环从 demo 收敛为正式 `refinement` 包。
- 用简化阶段替代复杂硬编码状态机。
- 将采集、审核、数据补齐表达为子任务状态，而不是继续膨胀主状态。
- 保留 Harvest guardrail，确保流程安全和审计完整。
- 预留 `tools` 包装层，后续由 DinTalClaw 调用 `harvest.RegisterTools(...)`。
- 更新 `master.json` 声明 mentor 和 data_architect 角色能力。

## 非目标

- 不修改 `dintalclaw-masters/cmd/dinclaw/main.go`。
- 不修改 RnDMaster UI。
- 不直接操作 Git 仓、PR 或远端分支。
- 不接 LLM SDK。
- 不引入数据库、Redis、Celery、HTTP 服务或外部队列。
- 不让 Harvest 直接操作 DB；后续仍通过 ontology Registry / Provenance 接口。
- 不把运行时 flow 状态写进 Git。

## 分层设计

```text
DinTalClaw / RnDMaster
  后续通过 Skill / Tool 调用 Harvest，本阶段只预留接口
        │
        ▼
dintal-harvest/tools
  Tool wrapper：将 refinement service 包装成可注册工具
        │
        ▼
dintal-harvest/refinement
  稳定核心：阶段、guardrail、审计、任务链接
        │
        ▼
dintal-ontology
  Registry / Provenance / model pack / QualityState
```

依赖方向保持：`DinTalClaw → harvest → ontology`。Harvest 不 import DinTalClaw 运行时实现，只依赖最小工具接口。

## 核心模型

新增正式包：

```text
refinement/
  types.go
  service.go
  guardrail.go
  memory_store.go
```

主流程阶段：

```go
type Stage string

const (
    StageDraft              Stage = "draft"
    StagePlanned            Stage = "planned"
    StageOntologyReviewing  Stage = "ontology_reviewing"
    StageOntologyApproved   Stage = "ontology_approved"
    StageOntologyApplied    Stage = "ontology_applied"
    StageDataResolving      Stage = "data_resolving"
    StageBlocked            Stage = "blocked"
    StageRejected           Stage = "rejected"
    StageClosed             Stage = "closed"
)
```

子任务状态：

```go
type CollectionTaskStatus string
const (
    CollectionReady     CollectionTaskStatus = "ready"
    CollectionRunning   CollectionTaskStatus = "running"
    CollectionSucceeded CollectionTaskStatus = "succeeded"
    CollectionFailed    CollectionTaskStatus = "failed"
)

type ReviewTaskStatus string
const (
    ReviewPending  ReviewTaskStatus = "pending"
    ReviewApproved ReviewTaskStatus = "approved"
    ReviewRejected ReviewTaskStatus = "rejected"
)

type DataResolutionStatus string
const (
    DataNotRequired DataResolutionStatus = "not_required"
    DataPending     DataResolutionStatus = "pending"
    DataIncomplete  DataResolutionStatus = "incomplete"
    DataVerified    DataResolutionStatus = "verified"
)
```

核心聚合：

```text
RefinementFlow
  ID
  Stage
  Draft
  Plan
  OntologyReviews
  AppliedChangeID
  CollectionTasks
  DataReviews
  DataResolution
  Transitions
  CreatedBy
  CreatedAt
  UpdatedAt
```

## 服务流程

`refinement.Service` 暴露以下动作：

```text
CreateDraft
GeneratePlan
SubmitOntologyReview
RecordOntologyVerdict
ApplyApprovedChange
GenerateCollectionTasks
RecordCollectionResult
CreateDataReviewTasks
RecordDataVerdict
MarkKnownGap
Close
GetFlow
```

成功路径：

```text
CreateDraft
  → GeneratePlan
  → SubmitOntologyReview
  → RecordOntologyVerdict(approved by DataArchitect)
  → ApplyApprovedChange
  → GenerateCollectionTasks
  → RecordCollectionResult(succeeded)
  → CreateDataReviewTasks
  → RecordDataVerdict(approved by Reviewer)
  → Close
```

失败补偿：

```text
RecordCollectionResult(failed)
  → StageBlocked 或 StageDataResolving
  → 可重新 GenerateCollectionTasks / RecordCollectionResult
  → 长期失败 MarkKnownGap
  → Close
```

本体变更已应用后，采集失败不能自动 rollback ontology。查询侧应表达“本体已支持，但暂无 verified 数据”。

## Guardrail

Harvest 核心必须拒绝以下行为：

- 未生成计划不能提交本体审核。
- 未经 DataArchitect 审核通过不能 apply ontology。
- Reviewer 不能审批本体变更。
- DataArchitect 的本体审批不能替代数据审核。
- 本体已 apply 后，采集失败不能回滚本体。
- rejected / unverified 数据不能进入 verified 查询语义。
- 所有关键动作必须追加 transition/audit。

## Tool 预留

新增 `tools` 包中稳定接口形态：

```go
type ToolRegistry interface {
    Register(tool Tool) error
}

type Tool interface {
    Name() string
    Description() string
    Execute(ctx context.Context, params map[string]any) (string, error)
}

func RegisterRefinementTools(registry ToolRegistry, svc *refinement.Service) error
```

预留工具名：

```text
harvest.refinement.create_draft
harvest.refinement.generate_plan
harvest.refinement.submit_ontology_review
harvest.refinement.record_ontology_verdict
harvest.refinement.apply_approved_change
harvest.refinement.generate_collection_tasks
harvest.refinement.record_collection_result
harvest.refinement.create_data_reviews
harvest.refinement.record_data_verdict
harvest.refinement.get_flow
```

本阶段 tool wrapper 只依赖 Harvest 自定义最小接口，不 import DinTalClaw runtime。

## master.json 声明调整

增加 souls：

```text
mentor
  创建本体微调草案、发起变更闭环。

data_architect
  审核本体变更、确认版本影响。
```

增加 capabilities：

```text
harvest.refinement.read
harvest.refinement.write
harvest.ontology.review
harvest.data.review
```

## 测试策略

最低测试覆盖：

- happy path 可闭环。
- 未经本体审核不能 apply。
- Reviewer 不能审批 ontology。
- Collection failed 不会 rollback ontology。
- Known gap 可以 close flow。
- Tool wrapper 可以 dispatch `create_draft` 和 `get_flow`。

验证命令：

```bash
go test ./refinement ./tools
go test ./...
```

## 提交策略

当前工作区存在大量历史暂存和未跟踪文件，稳定版本完成后不能直接 `git add -A`。只提交本次稳定版相关文件，至少包括：

```text
refinement/
tools/ refinement wrapper 相关文件
master.json
docs/superpowers/specs/2026-05-26-harvest-refinement-stable-core-design.md
必要的架构索引/§10.11 文档更新
```

提交前必须再次检查 `git status` 和 `git diff`，排除 `.DS_Store`、`__pycache__`、二进制产物和旧 demo 无关文件。

## 自检

- 无 TBD/TODO 占位。
- 不修改 DinTalClaw runtime。
- 不做 UI。
- 不接 LLM SDK。
- 不引入外部队列或数据库写入。
- 主流程阶段保持简化，采集/审核细节进入子任务状态。
