package schema

// RelationDef §6.3 关系元模型
type RelationDef struct {
	Type         string              `yaml:"type"`
	Alias        string              `yaml:"alias"`
	Description  string              `yaml:"description,omitempty"`
	SourceEntity string              `yaml:"source_entity"`
	TargetEntity string              `yaml:"target_entity"`
	Cardinality  string              `yaml:"cardinality"`
	Direction    string              `yaml:"direction,omitempty"`
	Discovery    RelationDiscovery   `yaml:"discovery,omitempty"`
	Properties   []RelationPropDef   `yaml:"properties,omitempty"`
}

type RelationDiscovery struct {
	Mode                string  `yaml:"mode"`
	Rule                string  `yaml:"rule,omitempty"`
	ConfidenceThreshold float64 `yaml:"confidence_threshold,omitempty"`
}

type RelationPropDef struct {
	Name        string `yaml:"name"`
	Type        string `yaml:"type"`
	Description string `yaml:"description,omitempty"`
}

// RuleDef §6.4 规则元模型
type RuleDef struct {
	ID              string `yaml:"id"`
	Name            string `yaml:"name"`
	Description     string `yaml:"description,omitempty"`
	RuleType        string `yaml:"rule_type"`
	ExecutionMode   string `yaml:"execution_mode"`
	AppliesTo       string `yaml:"applies_to"`
	TriggerOn       string `yaml:"trigger_on,omitempty"`
	ConditionExpr   string `yaml:"condition_expression,omitempty"`
	AIAssertTemplate string `yaml:"ai_assert_template,omitempty"`
	OnConflict      string `yaml:"on_conflict,omitempty"`
}

// CapabilityDef §6.7 能力元模型
type CapabilityDef struct {
	ID           string          `yaml:"id"`
	Name         string          `yaml:"name"`
	Alias        string          `yaml:"alias"`
	Description  string          `yaml:"description,omitempty"`
	ToolName     string          `yaml:"tool_name"`
	TargetEntity string          `yaml:"target_entity"`
	Parameters   []CapParamDef   `yaml:"parameters,omitempty"`
	Preconditions []string       `yaml:"preconditions,omitempty"`
	Effects      []CapEffectDef  `yaml:"effects,omitempty"`
	Governance   CapGovernance   `yaml:"governance,omitempty"`
}

type CapParamDef struct {
	Name     string `yaml:"name"`
	Type     string `yaml:"type"`
	Required bool   `yaml:"required"`
	Source   string `yaml:"source,omitempty"`
}

type CapEffectDef struct {
	EffectType string `yaml:"effect_type"`
	Target     string `yaml:"target"`
	Expression string `yaml:"expression,omitempty"`
}

type CapGovernance struct {
	RequiresApproval bool   `yaml:"requires_approval"`
	AuditLevel       string `yaml:"audit_level,omitempty"`
}

// EventTypeDef §6.8 事件元模型
type EventTypeDef struct {
	Name            string             `yaml:"name"`
	Alias           string             `yaml:"alias"`
	Description     string             `yaml:"description,omitempty"`
	Category        string             `yaml:"category"`
	RelatedEntities []EventEntityRef   `yaml:"related_entities,omitempty"`
	Properties      []EventPropDef     `yaml:"properties,omitempty"`
	Triggers        []string           `yaml:"triggers,omitempty"`
}

type EventEntityRef struct {
	Role       string `yaml:"role"`
	EntityType string `yaml:"entity_type"`
	Required   bool   `yaml:"required"`
}

type EventPropDef struct {
	Name        string `yaml:"name"`
	Type        string `yaml:"type"`
	Required    bool   `yaml:"required"`
	Description string `yaml:"description,omitempty"`
}

// InterfaceDef §6.9 接口元模型
type InterfaceDef struct {
	Name             string               `yaml:"name"`
	Alias            string               `yaml:"alias"`
	Description      string               `yaml:"description,omitempty"`
	SharedProperties []InterfacePropDef   `yaml:"shared_properties,omitempty"`
	Implementations  []InterfaceImplDef   `yaml:"implementations,omitempty"`
}

type InterfacePropDef struct {
	Name         string `yaml:"name"`
	Type         string `yaml:"type"`
	SemanticRole string `yaml:"semantic_role,omitempty"`
	Required     bool   `yaml:"required"`
}

type InterfaceImplDef struct {
	EntityType      string            `yaml:"entity_type"`
	PropertyBindings map[string]string `yaml:"property_bindings"`
}

// HypothesisDef §6.10 假设与验证元模型
type HypothesisDef struct {
	ID                 string `yaml:"id"`
	Statement          string `yaml:"statement"`
	Status             string `yaml:"status"`
	VerificationMethod string `yaml:"verification_method,omitempty"`
	CapabilityID       string `yaml:"capability_id,omitempty"`
}

// ModelProviderDef §6.11 模型提供者元模型
type ModelProviderDef struct {
	ID        string              `yaml:"id"`
	Name      string              `yaml:"name"`
	Alias     string              `yaml:"alias,omitempty"`
	Provider  string              `yaml:"provider"`
	ModelType string              `yaml:"model_type"`
	Version   string              `yaml:"version,omitempty"`
	Caps      []ModelCapability   `yaml:"capabilities,omitempty"`
	Specs     ModelSpecs          `yaml:"specs,omitempty"`
	Pricing   ModelPricing        `yaml:"pricing,omitempty"`
	Routing   ModelRouting        `yaml:"routing,omitempty"`
	Status    string              `yaml:"status"`
}

type ModelCapability struct {
	Domain      string `yaml:"domain"`
	Proficiency string `yaml:"proficiency"`
	Description string `yaml:"description,omitempty"`
}

type ModelSpecs struct {
	ContextWindow      int      `yaml:"context_window,omitempty"`
	MaxOutputTokens    int      `yaml:"max_output_tokens,omitempty"`
	SupportsVision     bool     `yaml:"supports_vision,omitempty"`
	SupportsTools      bool     `yaml:"supports_tools,omitempty"`
	SupportsStreaming  bool     `yaml:"supports_streaming,omitempty"`
	EmbeddingDimensions int    `yaml:"embedding_dimensions,omitempty"`
	Languages          []string `yaml:"languages,omitempty"`
}

type ModelPricing struct {
	InputPer1K   float64 `yaml:"input_per_1k,omitempty"`
	OutputPer1K  float64 `yaml:"output_per_1k,omitempty"`
	LatencyP50MS int     `yaml:"latency_p50_ms,omitempty"`
	LatencyP95MS int     `yaml:"latency_p95_ms,omitempty"`
	RateLimitRPM int     `yaml:"rate_limit_rpm,omitempty"`
}

type ModelRouting struct {
	PreferredFor  []string `yaml:"preferred_for,omitempty"`
	FallbackTo    string   `yaml:"fallback_to,omitempty"`
	MinConfidence float64  `yaml:"min_confidence,omitempty"`
}
