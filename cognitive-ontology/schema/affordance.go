package schema

// AffordanceDef 可行动性声明 — 某个 Action 在什么条件下对某实体可用
type AffordanceDef struct {
	Action          string           `yaml:"action"`
	AvailableWhen   []ConditionDef   `yaml:"available_when"`
	UnavailableWhen []BlockReasonDef `yaml:"unavailable_when,omitempty"`
	RiskLevel       string           `yaml:"risk_level"`
	HumanApproval   bool             `yaml:"human_approval"`
}

// ConditionDef 条件表达式
type ConditionDef struct {
	Condition string `yaml:"condition"`
}

// BlockReasonDef 不可用原因
type BlockReasonDef struct {
	Condition string `yaml:"condition"`
	Message   string `yaml:"message"`
}

// CognitiveRuleDef 认知规则 — Agent 行为治理的元规则
type CognitiveRuleDef struct {
	Name      string `yaml:"name"`
	Trigger   string `yaml:"trigger"`
	Condition string `yaml:"condition"`
	Action    string `yaml:"action"`
	Message   string `yaml:"message"`
}
