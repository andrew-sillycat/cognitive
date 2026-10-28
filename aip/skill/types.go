// Package skill 实现业务能力（GraphSkill）运行时 — 结构化推理执行单元。
package skill

import (
	"context"
	"time"
)

// SkillPack 业务能力规格 — 从 YAML 加载，定义一个可执行的业务能力。
type SkillPack struct {
	ID          string        `yaml:"id"`
	Version     string        `yaml:"version"`
	Name        string        `yaml:"name"`
	Description string        `yaml:"description"`
	Triggers    []string      `yaml:"triggers"`
	Input       SkillInput    `yaml:"input"`
	Runtime     SkillRuntime  `yaml:"runtime,omitempty"`
	Steps       []SkillStep   `yaml:"steps,omitempty"`
	Output      SkillOutput   `yaml:"output"`
	Evidence    string        `yaml:"evidence"` // "required" | "optional"
	Governance  GovernanceDef `yaml:"governance"`
}

// SkillInput 技能输入要求
type SkillInput struct {
	Target  SkillTargetDef             `yaml:"target"`
	Payload map[string]PayloadFieldDef `yaml:"payload,omitempty"`
	Context []ContextRelDef            `yaml:"context,omitempty"`
}

type PayloadFieldDef struct {
	Type     string `yaml:"type"`
	Required bool   `yaml:"required,omitempty"`
}

// SkillRuntime delegates a whole Skill to a registered deterministic handler.
// Operations are descriptive sub-operations exposed for inspection and trace.
type SkillRuntime struct {
	Handler    string   `yaml:"handler,omitempty"`
	Operations []string `yaml:"operations,omitempty"`
	Invocation string   `yaml:"invocation,omitempty"` // empty/intent | explicit
}

// SkillTargetDef 目标对象声明
type SkillTargetDef struct {
	EntityType string `yaml:"entity_type"`
	Required   bool   `yaml:"required"`
}

// ContextRelDef 上下文关系需求
type ContextRelDef struct {
	Relation string `yaml:"relation"`
}

// SkillStep 执行步骤
type SkillStep struct {
	ID        string         `yaml:"id"`
	Type      string         `yaml:"type"` // "oag_query" | "logic_eval" | "llm_eval"
	Query     map[string]any `yaml:"query,omitempty"`
	LogicRef  string         `yaml:"logic_ref,omitempty"`
	Prompt    string         `yaml:"prompt,omitempty"` // llm_eval 的推理提示词
	InputRefs []string       `yaml:"input_refs,omitempty"`
}

// SkillOutput 输出 schema 声明
type SkillOutput struct {
	Schema map[string]OutputFieldDef `yaml:"schema"`
}

// OutputFieldDef 输出字段定义
type OutputFieldDef struct {
	Type   string   `yaml:"type"`             // "enum" | "number" | "boolean" | "string" | "array" | "object"
	Values []string `yaml:"values,omitempty"` // enum 可选值
	Items  string   `yaml:"items,omitempty"`  // array 标量元素类型（与 Fields 二选一）
	// Fields 描述对象结构：type=object 时直接生效；type=array 且元素为对象时，
	// 表达数组每个元素的字段 schema（此时 Items 留空）。
	Fields map[string]OutputFieldDef `yaml:"fields,omitempty"`
}

// GovernanceDef 治理模式声明
type GovernanceDef struct {
	Mode          string `yaml:"mode"`           // "propose_only"
	ConfirmAction string `yaml:"confirm_action"` // 人确认后触发的 ActionDef ID
}

// SkillTarget 执行时的目标对象
type SkillTarget struct {
	EntityID   string
	EntityType string
}

type SkillExecutionRequest struct {
	Target  SkillTarget
	Payload map[string]any
}

type NativeHandlerRequest struct {
	SkillID string
	Target  SkillTarget
	Payload map[string]any
}

type NativeHandlerResult struct {
	Output   map[string]any
	Evidence []EvidenceItem
	Steps    []StepTrace
}

type NativeHandler interface {
	Execute(ctx context.Context, request NativeHandlerRequest) (*NativeHandlerResult, error)
}

// SkillResult 技能执行结果
type SkillResult struct {
	SkillID    string          `json:"skill_id"`
	Target     SkillTarget     `json:"target"`
	Output     map[string]any  `json:"output"`
	Evidence   []EvidenceItem  `json:"evidence"`
	Governance GovernanceState `json:"governance"`
	Steps      []StepTrace     `json:"steps"`
	ExecutedAt time.Time       `json:"executed_at"`
}

// EvidenceItem 证据条目 — 关联到具体执行步骤的数据来源。
type EvidenceItem struct {
	StepRef string `json:"step_ref"`
	Field   string `json:"field"`
	Value   any    `json:"value"`
	Source  string `json:"source"`
}

// GovernanceState 治理状态
type GovernanceState struct {
	Mode          string `json:"mode"`           // "propose_only"
	PendingAction string `json:"pending_action"` // confirm_action ID
	Status        string `json:"status"`         // "awaiting_confirmation" | "confirmed" | "rejected"
}

// StepTrace 步骤执行记录
type StepTrace struct {
	StepID   string `json:"step_id"`
	Type     string `json:"type"`
	Duration int64  `json:"duration_ms"`
	Error    string `json:"error,omitempty"`
}
