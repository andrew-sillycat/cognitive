package review

import "time"

// ReviewTask 审核任务
type ReviewTask struct {
	ID          string
	EntityID    string
	EntityType  string
	Priority    Priority
	SkillTag    string
	Assignee    string
	Status      TaskStatus
	SLADeadline time.Time
	CreatedAt   time.Time
	ResolvedAt  *time.Time
}

type Priority string

const (
	PriorityHigh   Priority = "high"
	PriorityNormal Priority = "normal"
	PriorityLow    Priority = "low"
)

type TaskStatus string

const (
	StatusPending  TaskStatus = "pending"
	StatusAssigned TaskStatus = "assigned"
	StatusResolved TaskStatus = "resolved"
)

// Verdict 审核裁决
type Verdict struct {
	TaskID         string
	Action         VerdictAction
	CorrectedProps map[string]any
	Reason         string
	Actor          string
}

type VerdictAction string

const (
	ActionApprove VerdictAction = "approve"
	ActionReject  VerdictAction = "reject"
	ActionCorrect VerdictAction = "correct"
)

// Reviewer 审核员
type Reviewer struct {
	UserID    string
	Name      string
	SkillTags []string
	Capacity  int
}

// ReviewRule 审核规则（从 model_pack YAML 加载）
type ReviewRule struct {
	EntityType string
	AutoVerify []AutoVerifyCondition
	SkillTag   string
	SLAHours   int
	Priority   Priority
}

type AutoVerifyCondition struct {
	TrustLevel    string
	MinConfidence float64
}
