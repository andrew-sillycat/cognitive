package schema_plan

import "time"

// AddPropertyRequest Agent 提出的"增加属性"请求（从自然语言解析）
type AddPropertyRequest struct {
	EntityType   string
	PropertyName string
	PropertyType string // 推断或指定: string|integer|float|text|document
	Description  string
	DataSource   string // "汽车之家"
	Schedule     string // "24小时一次" / "每天" / cron 表达式
	Storage      string // 可选覆盖: registry|ragflow|graphstore
}

// PlanStatus 计划状态
type PlanStatus string

const (
	PlanDraft         PlanStatus = "draft"
	PlanPendingReview PlanStatus = "pending_review"
	PlanApproved      PlanStatus = "approved"
	PlanExecuting     PlanStatus = "executing"
	PlanDone          PlanStatus = "done"
	PlanRejected      PlanStatus = "rejected"
)

// PlanStep 执行计划中的一步
type PlanStep struct {
	Order    int
	Category string // ontology | connector | routing | schedule | review
	Title    string
	Detail   map[string]any
}

// SchemaPlan 本体演化执行计划
type SchemaPlan struct {
	ID          string
	Description string
	Steps       []PlanStep
	Status      PlanStatus
	Request     *AddPropertyRequest
	CreatedAt   time.Time
}
