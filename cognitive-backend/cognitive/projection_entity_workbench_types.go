package cognitive

// --- Entity Workbench Projection 投影响应类型 ---
// 遵循 semantic-layer/projections/entity-workbench.md 契约。
// 每个字段追溯到 owning context，projection 本身不拥有任何领域事实。

// EntityWorkbenchProjection GET /api/cognitive/projections/entity-workbench/{entityType} 响应。
type EntityWorkbenchProjection struct {
	EntityType  string                     `json:"entity_type"`
	Profile     ProjectionProfile          `json:"profile"`
	Cognitions  []ProjectionCognitionGroup `json:"cognitions"`
	Relations   []ProjectionRelation       `json:"relations"`
	Rules       []ProjectionRule           `json:"rules"`
	IntentHints ProjectionIntentHints      `json:"intent_hints"`
}

// ProjectionProfile — 来自 Ontology Model 上下文。
type ProjectionProfile struct {
	Alias          string              `json:"alias"`
	Description    string              `json:"description"`
	Semantic       *ProjectionSemantic `json:"semantic,omitempty"`
	IdentityFields []string            `json:"identity_fields"`
}

// ProjectionSemantic 语义补充信息。
type ProjectionSemantic struct {
	Aliases []string `json:"aliases,omitempty"`
}

// ProjectionCognitionGroup 按 source.system + source.object 分组的认知集合。
// 无数据来源的属性（declared/derived）归到 System=nil 的组。
type ProjectionCognitionGroup struct {
	System      *SourceNode       `json:"system"`
	Object      *SourceNode       `json:"object"`
	IdentityMap map[string]string `json:"identity_map"`
	Schedule    *string           `json:"schedule"`
	AttrCount   int               `json:"attr_count"`
	Attrs       []CognitionAttr   `json:"attrs"`
}

// CognitionAttr 分组内的单条认知属性。
type CognitionAttr struct {
	Attr            SourceNode   `json:"attr"`
	Type            string       `json:"type"`
	Level           string       `json:"level"`
	Description     string       `json:"description,omitempty"`
	AIUsage         string       `json:"ai_usage,omitempty"`
	SupplyKind      string       `json:"supply_kind"`
	Aliases         []string     `json:"aliases,omitempty"`
	SourceAttr      *SourceNode  `json:"source_attr,omitempty"`
	IsIdentityField bool         `json:"is_identity_field"`
	Expert          *ExpertBlock `json:"expert,omitempty"`
}

// SourceNode key + alias 对。贯穿 system / object / attr / source_attr 四处。
type SourceNode struct {
	Key   string `json:"key"`
	Alias string `json:"alias"`
}

// ProjectionRelation 关系卡片（投影版）。
type ProjectionRelation struct {
	Direction    string `json:"direction"`
	Name         string `json:"name"`
	SourceEntity string `json:"source_entity"`
	TargetEntity string `json:"target_entity"`
	Cardinality  string `json:"cardinality"`
	Description  string `json:"description,omitempty"`
}

// ProjectionRule 规则卡片（投影版）。
type ProjectionRule struct {
	ID          string `json:"id"`
	Intent      string `json:"intent"`
	Description string `json:"description"`
	Resolution  string `json:"resolution"`
}

// ProjectionIntentHints 意图提示（投影版）。
type ProjectionIntentHints struct {
	EntityAliases []string `json:"entity_aliases"`
	TemplateCount int      `json:"template_count"`
}
