package cognitive

// EntityWorkbenchHeader — §3.1 GET /entity-types/{entityType} 响应。
type EntityWorkbenchHeader struct {
	EntityType     string   `json:"entity_type"`
	DisplayName    string   `json:"display_name"`
	Alias          string   `json:"alias"`
	Synonyms       []string `json:"synonyms,omitempty"`
	Domain         string   `json:"domain"`
	Description    string   `json:"description"`
	HealthPercent  int      `json:"health_percent"`
	HealthStatus   string   `json:"health_status"`
	CognitionCount int      `json:"cognition_count"`
	RelationCount  int      `json:"relation_count"`
	InstanceCount  int      `json:"instance_count"`
	SourcesSummary string   `json:"sources_summary"`
	IdentityFields []string `json:"identity_fields"`
}

// CognitionCard — §3.2 单张认知卡片。
type CognitionCard struct {
	Key             string       `json:"key"`
	Label           string       `json:"label"`
	Synonyms        []string     `json:"synonyms,omitempty"`
	Type            string       `json:"type"`
	Level           string       `json:"level"`
	LevelDetail     *string      `json:"level_detail"`
	Description     string       `json:"description"`
	AIUsage         string       `json:"ai_usage"`
	CoveragePercent int          `json:"coverage_percent"`
	CoverageText    string       `json:"coverage_text"`
	Source          string       `json:"source"`
	SupplyKind      string       `json:"supply_kind"`
	Frequency       *string      `json:"frequency"`
	IsIdentityField bool         `json:"is_identity_field"`
	IsGap           bool         `json:"is_gap"`
	Suggestion      *string      `json:"suggestion"`
	FileLink        *string      `json:"file_link"`
	ExpertBlock     *ExpertBlock `json:"expert_block"`
}

// ExpertBlock 专家知识块 — expert supply_kind 时填充。
type ExpertBlock struct {
	Quote        string `json:"quote"`
	Author       string `json:"author"`
	ConfirmedBy  string `json:"confirmed_by"`
	VersionCount int    `json:"version_count"`
}

// CognitionListResponse §3.2 响应。
type CognitionListResponse struct {
	EntityType string          `json:"entity_type"`
	Cognitions []CognitionCard `json:"cognitions"`
	Total      int             `json:"total"`
}

// WorkbenchRelation — §3.3 关系卡片。
type WorkbenchRelation struct {
	ID                 string             `json:"id"`
	Direction          string             `json:"direction"`
	Name               string             `json:"name"`
	SourceEntity       string             `json:"source_entity"`
	TargetEntity       string             `json:"target_entity"`
	Cardinality        string             `json:"cardinality"`
	Description        string             `json:"description,omitempty"`
	JoinKey            string             `json:"join_key,omitempty"`
	AIUsage            string             `json:"ai_usage,omitempty"`
	DataEvidence       string             `json:"data_evidence,omitempty"`
	DiscoveryMode      string             `json:"discovery_mode"`
	Coverage           string             `json:"coverage"`
	CoverageDetail     string             `json:"coverage_detail,omitempty"`
	Frequency          string             `json:"frequency,omitempty"`
	PendingReview      bool               `json:"pending_review"`
	RelationProperties []RelationPropView `json:"relation_properties"`
}

// RelationPropView 关系自有属性视图。
type RelationPropView struct {
	Key  string `json:"key"`
	Type string `json:"type"`
}

// RelationListResponse §3.3 响应。
type RelationListResponse struct {
	EntityType string              `json:"entity_type"`
	Relations  []WorkbenchRelation `json:"relations"`
	Total      int                 `json:"total"`
}

// WorkbenchLogic — §3.4 事理卡片。
type WorkbenchLogic struct {
	ID            string  `json:"id"`
	Intent        string  `json:"intent"`
	Description   string  `json:"description"`
	Resolution    string  `json:"resolution"`
	Supply        string  `json:"supply"`
	RelatedAction *string `json:"related_action"`
}

// LogicListResponse §3.4 响应。
type LogicListResponse struct {
	EntityType string           `json:"entity_type"`
	Logics     []WorkbenchLogic `json:"logics"`
	Total      int              `json:"total"`
}

// WorkbenchAction — §3.5 行动卡片。
type WorkbenchAction struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Description   string  `json:"description"`
	Skill         string  `json:"skill"`
	Status        string  `json:"status"`
	TriggerSource *string `json:"trigger_source"`
}

// ActionListResponse §3.5 响应。
type ActionListResponse struct {
	EntityType string            `json:"entity_type"`
	Actions    []WorkbenchAction `json:"actions"`
	Total      int               `json:"total"`
}

// WorkbenchSource — §3.6 来历卡片。
type WorkbenchSource struct {
	Key               string `json:"key"`
	Name              string `json:"name"`
	IdentityMap       string `json:"identity_map"`
	SuppliedKnowledge string `json:"supplied_knowledge"`
	Schedule          string `json:"schedule"`
	PendingConfirm    bool   `json:"pending_confirm"`
}

// SourceGap §3.6 缺口项。
type SourceGap struct {
	Key     string `json:"key"`
	Message string `json:"message"`
}

// SourceListResponse §3.6 响应。
type SourceListResponse struct {
	EntityType string            `json:"entity_type"`
	Sources    []WorkbenchSource `json:"sources"`
	Gaps       []SourceGap       `json:"gaps"`
	Total      int               `json:"total"`
}

// CreateCognitionRequest §3.7 请求体。
type CreateCognitionRequest struct {
	Key              string            `json:"key"`
	Label            string            `json:"label"`
	Type             string            `json:"type"`
	Level            string            `json:"level"`
	Description      string            `json:"description"`
	IsIdentityField  bool              `json:"is_identity_field"`
	SourceBindingKey string            `json:"source_binding_key,omitempty"`
	IdentityMap      map[string]string `json:"identity_map,omitempty"`
	FieldMap         map[string]string `json:"field_map,omitempty"`
}

// CreateCognitionResponse §3.7 响应。
type CreateCognitionResponse struct {
	Key        string `json:"key"`
	Status     string `json:"status"`
	ApprovalID string `json:"approval_id"`
}

// CreateSourceRequest §3.8 请求体。
type CreateSourceRequest struct {
	Key         string            `json:"key"`
	Name        string            `json:"name"`
	IdentityMap map[string]string `json:"identity_map,omitempty"`
	Schedule    *SourceSchedule   `json:"schedule,omitempty"`
}

// SourceSchedule 数据源调度配置。
type SourceSchedule struct {
	Mode string `json:"mode"`
	Cron string `json:"cron,omitempty"`
}

// CreateSourceResponse §3.8 响应。
type CreateSourceResponse struct {
	Key    string `json:"key"`
	Status string `json:"status"`
}

// PatchCognitionRequest §3.9 请求体。
type PatchCognitionRequest struct {
	Description  *string  `json:"description,omitempty"`
	DisplayOrder *int     `json:"display_order,omitempty"`
	Alias        *string  `json:"alias,omitempty"`    // 业务命名（中文名）覆盖，本体补充层
	Synonyms     []string `json:"synonyms,omitempty"` // 同义词覆盖，本体补充层（source=ontology, locked=false）
}

// PatchCognitionResponse §3.9 响应。
type PatchCognitionResponse struct {
	Key          string   `json:"key"`
	Description  *string  `json:"description,omitempty"`
	DisplayOrder *int     `json:"display_order,omitempty"`
	Alias        *string  `json:"alias,omitempty"`
	Synonyms     []string `json:"synonyms,omitempty"`
}

// PropertyAnnotationResponse B-1b: GET /entity-types/{id}/properties item.
type PropertyAnnotationResponse struct {
	Name     string   `json:"name"`
	Type     string   `json:"type"`
	Required bool     `json:"required"`
	Supply   string   `json:"supply"`
	Alias    string   `json:"alias,omitempty"`
	Synonyms []string `json:"synonyms,omitempty"`
}

// PatchEntityTypeRequest B-1b: 对象级同义词轻量编辑。
type PatchEntityTypeRequest struct {
	Synonyms []string `json:"synonyms,omitempty"`
}

// PatchEntityTypeResponse B-1b: 对象级同义词轻量编辑响应。
type PatchEntityTypeResponse struct {
	EntityType     string   `json:"entity_type"`
	Synonyms       []string `json:"synonyms,omitempty"`
	IndexRebuild   string   `json:"index_rebuild"`
	RebuildTargets []string `json:"rebuild_targets"`
}

// SuggestMetadataRequest B-1a: AI 推荐认知元数据请求。
type SuggestMetadataRequest struct {
	SourceID      string         `json:"source_id"`
	FieldName     string         `json:"field_name"`
	FieldType     string         `json:"field_type"`
	EntityContext map[string]any `json:"entity_context,omitempty"`
}

// SuggestMetadataResponse B-1a: AI 推荐认知元数据响应。
type SuggestMetadataResponse struct {
	AttributeName string   `json:"attribute_name"`
	ChineseName   string   `json:"chinese_name"`
	Description   string   `json:"description"`
	AIUsage       string   `json:"ai_usage"`
	Synonyms      []string `json:"synonyms"`
}
