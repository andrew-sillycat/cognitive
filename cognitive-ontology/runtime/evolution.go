package runtime

import "time"

// EvolutionRequest Agent 提议的本体演化请求
type EvolutionRequest struct {
	ID         string
	EntityType string
	Field      string
	Reason     string
	Evidence   []string
	Proposed   ProposedChange
	CreatedAt  time.Time
}

// ProposedChange 具体变更提议
type ProposedChange struct {
	Type       ChangeType
	OldValue   any
	NewValue   any
}

// ChangeType 变更类型
type ChangeType string

const (
	ChangeValidationRange ChangeType = "validation_range"
	ChangeValidationEnum  ChangeType = "validation_enum"
	ChangeAddProperty     ChangeType = "add_property"
	ChangeAddEntityType   ChangeType = "add_entity_type"
)

// EvolutionVerdict 演化审批结果
type EvolutionVerdict string

const (
	VerdictApproved EvolutionVerdict = "approved"
	VerdictRejected EvolutionVerdict = "rejected"
	VerdictPending  EvolutionVerdict = "pending"
)

// EvolutionResult 演化处理结果
type EvolutionResult struct {
	Request  *EvolutionRequest
	Verdict  EvolutionVerdict
	Reason   string
	AppliedAt *time.Time
}
