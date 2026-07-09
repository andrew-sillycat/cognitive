package oag

import (
	"fmt"

	"dintal.io/ontology/registry"
)

type QueryType string

const (
	QueryObjectLookup   QueryType = "object_lookup"
	QueryObjectSearch   QueryType = "object_search"
	QueryRelationLookup QueryType = "relation_lookup"
	QueryNeighborhood   QueryType = "neighborhood"
	QueryGraphTraverse  QueryType = "graph_traverse"
	QueryEvidenceLookup QueryType = "evidence_lookup"
	QueryReviewQuery    QueryType = "review_query"
	QueryExplain        QueryType = "explain"
	QuerySchemaLookup   QueryType = "schema_lookup" // 查某实体类型的属性/定义
	QuerySchemaMeta     QueryType = "schema_meta"   // 查系统元本体概念（实体类型列表/关系/数据源等）
)

const (
	ScopeAgentDefault = "agent_default"
	ScopeReviewer     = "reviewer"
	ScopeAdmin        = "admin"
)

type ErrorCode string

const (
	ErrInvalidQueryType    ErrorCode = "invalid_query_type"
	ErrPermissionDenied    ErrorCode = "permission_denied"
	ErrRegistryUnavailable ErrorCode = "registry_unavailable"
	ErrUnsupportedQuery    ErrorCode = "unsupported_query"
	ErrLimitExceeded       ErrorCode = "limit_exceeded"
)

type QueryError struct {
	Code    ErrorCode
	Message string
}

func (e *QueryError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

type QueryRequest struct {
	QueryType   QueryType      `json:"query_type"`
	Target      Target         `json:"target"`
	Query       Query          `json:"query"`
	Constraints Constraints    `json:"constraints"`
	Output      Output         `json:"output"`
	Traversal   *TraversalPlan `json:"traversal,omitempty"`
}

type Target struct {
	ObjectIDs     []string `json:"object_ids,omitempty"`
	RelationIDs   []string `json:"relation_ids,omitempty"`
	EntityTypes   []string `json:"entity_types,omitempty"`
	RelationTypes []string `json:"relation_types,omitempty"`
	PropertyPaths []string `json:"property_paths,omitempty"`
	MetaConcept   string   `json:"meta_concept,omitempty"` // schema_meta 用: EntityTypes / Relations / BoundMappings / Properties / Capabilities
}

type Query struct {
	Text          string         `json:"text,omitempty"`
	RetrievalMode string         `json:"retrieval_mode,omitempty"`
	VectorFields  []string       `json:"vector_fields,omitempty"`
	Filters       map[string]any `json:"filters,omitempty"`
}

type Constraints struct {
	TenantID             string                  `json:"tenant_id,omitempty"`
	LifecycleStates        []registry.LifecycleState `json:"lifecycle_states,omitempty"`
	PermissionScope      string                  `json:"permission_scope,omitempty"`
	MaxDepth             int                     `json:"max_depth,omitempty"`
	Limit                int                     `json:"limit,omitempty"`
	RelationLimitPerNode int                     `json:"relation_limit_per_node,omitempty"`
	RelationFilter       string                  `json:"relation_filter,omitempty"` // 限定关系目标实体类型
}

type Output struct {
	Evidence             string `json:"evidence,omitempty"`
	IncludeSourceSummary bool   `json:"include_source_summary,omitempty"`
	IncludeExplanation   bool   `json:"include_explanation,omitempty"`
}

type OAGQueryResult struct {
	Objects      []BusinessObjectView   `json:"objects,omitempty"`
	Relations    []BusinessRelationView `json:"relations,omitempty"`
	Traversal    *TraversalResult       `json:"traversal,omitempty"`
	Schema       *SchemaResult          `json:"schema,omitempty"`
	Evidence     []EvidenceSummary      `json:"evidence,omitempty"`
	Explanations []Explanation          `json:"explanations,omitempty"`
	Warnings     []Warning              `json:"warnings,omitempty"`
}

// SchemaResult schema_lookup / schema_meta 查询结果。
type SchemaResult struct {
	Concept    string           `json:"concept,omitempty"`     // meta 概念：EntityTypes / Relations 等
	Answer     string           `json:"answer"`                // 可读文本（与实例查询保持统一输出格式）
	Items      []SchemaItem     `json:"items,omitempty"`       // 结构化列表
	Source     string           `json:"source"`                // "ontology_model"
}

// SchemaItem schema 查询中的单条条目。
type SchemaItem struct {
	Name        string         `json:"name"`
	Alias       string         `json:"alias,omitempty"`
	Type        string         `json:"type,omitempty"`        // 属性类型 or 实体类型
	Description string         `json:"description,omitempty"`
	Extra       map[string]any `json:"extra,omitempty"`       // 自由扩展字段
}

type BusinessObjectView struct {
	ObjectID     string                `json:"object_id"`
	ObjectType   string                `json:"object_type"`
	PrimaryProps map[string]any        `json:"primary_props,omitempty"`
	LifecycleState registry.LifecycleState `json:"lifecycle_state"`
}

type BusinessRelationView struct {
	RelationID     string                `json:"relation_id"`
	RelationType   string                `json:"relation_type"`
	FromObjectID   string                `json:"from_object_id"`
	ToObjectID     string                `json:"to_object_id"`
	RunID          string                `json:"run_id,omitempty"`
	ReviewState    string                `json:"review_state,omitempty"`
	LifecycleState   registry.LifecycleState `json:"lifecycle_state"`
	Confidence     float64               `json:"confidence,omitempty"`
	ProvenanceRefs []int64               `json:"provenance_refs,omitempty"`
}

type EvidenceSummary struct {
	ProvenanceRefs []int64 `json:"provenance_refs,omitempty"`
}

type Explanation struct {
	MatchType           string  `json:"match_type,omitempty"`
	MatchedField        string  `json:"matched_field,omitempty"`
	Score               float64 `json:"score,omitempty"`
	ProjectionStaleness string  `json:"projection_staleness,omitempty"`
}

type Warning struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
