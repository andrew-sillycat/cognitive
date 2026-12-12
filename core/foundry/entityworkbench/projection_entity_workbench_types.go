package entityworkbench

// --- Entity Workbench Projection 投影响应类型 ---
// 遵循 semantic-layer/projections/entity-workbench.md 契约。
// 每个字段追溯到 owning context，projection 本身不拥有任何领域事实。

// EntityWorkbenchProjection GET /api/cognitive/projections/entity-workbench/{entityType} 响应。
type EntityWorkbenchProjection struct {
	EntityType      string                     `json:"entity_type"`
	SchemaVersion   string                     `json:"schema_version,omitempty"`
	Profile         ProjectionProfile          `json:"profile"`
	Cognitions      []ProjectionCognitionGroup `json:"cognitions"`
	StorageBindings []ProjectionStorageBinding `json:"storage_bindings"`
	ObjectViews     []ProjectionObjectView     `json:"object_views"`
	Relations       []ProjectionRelation       `json:"relations"`
	Rules           []ProjectionRule           `json:"rules"`
	Actions         []ProjectionAction         `json:"actions"`
	IntentHints     ProjectionIntentHints      `json:"intent_hints"`
}

// ProjectionProfile — 来自 Ontology Model 上下文。
type ProjectionProfile struct {
	Alias          string              `json:"alias"`
	Description    string              `json:"description"`
	Domain         string              `json:"domain,omitempty"`
	ObjectKind     string              `json:"object_kind,omitempty"`
	LifecycleState string              `json:"lifecycle_state,omitempty"`
	PrimaryDisplay string              `json:"primary_display,omitempty"`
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
	Attr            SourceNode            `json:"attr"`
	Type            string                `json:"type"`
	Level           string                `json:"level"`
	Description     string                `json:"description,omitempty"`
	AIUsage         string                `json:"ai_usage,omitempty"`
	SupplyKind      string                `json:"supply_kind"`
	Aliases         []string              `json:"aliases,omitempty"`
	SourceAttr      *SourceNode           `json:"source_attr,omitempty"`
	IsIdentityField bool                  `json:"is_identity_field"`
	Modality        string                `json:"modality,omitempty"`
	Cardinality     string                `json:"cardinality,omitempty"`
	Temporality     ProjectionTemporality `json:"temporality,omitempty"`
	Carrier         string                `json:"carrier,omitempty"`
	BindingRef      string                `json:"binding_ref,omitempty"`
	Projections     []ProjectionFeature   `json:"projections,omitempty"`
	Expert          *ExpertBlock          `json:"expert,omitempty"`
}

// ProjectionTemporality is the public time contract for a feature. It keeps
// valid-time and recorded-time field names visible without exposing storage
// implementation details.
type ProjectionTemporality struct {
	Mode            string `json:"mode,omitempty"`
	ValidTimeField  string `json:"valid_time_field,omitempty"`
	RecordedAtField string `json:"recorded_at_field,omitempty"`
}

// ProjectionFeature is a rebuildable consumer projection declared by a
// feature. The target is intentionally a logical consumer name (graph,
// search, timeseries, object or vector).
type ProjectionFeature struct {
	Target string   `json:"target"`
	Mode   string   `json:"mode,omitempty"`
	Fields []string `json:"fields,omitempty"`
	Index  string   `json:"index,omitempty"`
}

// ProjectionStorageBinding is deployment-neutral routing metadata. Runtime
// endpoints and credentials are deliberately absent from this response.
type ProjectionStorageBinding struct {
	Ref          string            `json:"ref"`
	EntityType   string            `json:"entity_type"`
	Feature      string            `json:"feature"`
	ConnectorRef string            `json:"connector_ref"`
	Locator      map[string]string `json:"locator,omitempty"`
	Freshness    string            `json:"freshness,omitempty"`
	Consistency  string            `json:"consistency,omitempty"`
	Capabilities []string          `json:"capabilities,omitempty"`
}

// ProjectionObjectView is a bounded feature composition for a role/task.
type ProjectionObjectView struct {
	Name         string   `json:"name"`
	Features     []string `json:"features"`
	Audience     string   `json:"audience,omitempty"`
	Completeness string   `json:"completeness,omitempty"`
	Description  string   `json:"description,omitempty"`
}

// ProjectionAction is an immutable reference to an ActionDef owned by the
// action-definition capability. The workbench never edits it inline.
type ProjectionAction struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Status      string `json:"status,omitempty"`
}

// SourceNode key + alias 对。贯穿 system / object / attr / source_attr 四处。
type SourceNode struct {
	Key   string `json:"key"`
	Alias string `json:"alias"`
}

// ProjectionRelation 关系卡片（投影版）。
type ProjectionRelation struct {
	ID           string `json:"id,omitempty"`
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
