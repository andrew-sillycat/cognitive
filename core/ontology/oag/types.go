package oag

import (
	"fmt"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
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
	ScopeAgentDefault        = "agent_default"
	ScopeReviewer            = "reviewer"
	ScopeAdmin               = "admin"
	PartialAllowWithWarnings = "allow_with_warnings"
	PartialRequireComplete   = "require_complete"
)

type ErrorCode string

const (
	ErrInvalidQueryType    ErrorCode = "invalid_query_type"
	ErrPermissionDenied    ErrorCode = "permission_denied"
	ErrRegistryUnavailable ErrorCode = "registry_unavailable"
	ErrUnsupportedQuery    ErrorCode = "unsupported_query"
	ErrLimitExceeded       ErrorCode = "limit_exceeded"
	ErrIncompleteSnapshot  ErrorCode = "incomplete_snapshot"
	ErrInvalidFeature      ErrorCode = "invalid_feature"
	ErrBindingUnavailable  ErrorCode = "binding_unavailable"
	ErrResolverUnavailable ErrorCode = "resolver_unavailable"
	ErrReleaseMismatch     ErrorCode = "release_mismatch"
	ErrInvalidConstraint   ErrorCode = "invalid_constraint"
)

type QueryError struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
}

func (e *QueryError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

type QueryRequest struct {
	ReleaseRef  string         `json:"release_ref,omitempty"`
	QueryType   QueryType      `json:"query_type"`
	Target      Target         `json:"target"`
	Query       Query          `json:"query"`
	Constraints Constraints    `json:"constraints"`
	Output      Output         `json:"output"`
	Traversal   *TraversalPlan `json:"traversal,omitempty"`
}

type Target struct {
	CaseID        string   `json:"case_id,omitempty"`
	EnterpriseID  string   `json:"enterprise_id,omitempty"`
	Direction     string   `json:"direction,omitempty"`
	Layers        []string `json:"layers,omitzero"`
	ObjectIDs     []string `json:"object_ids,omitzero"`
	RelationIDs   []string `json:"relation_ids,omitzero"`
	EntityTypes   []string `json:"entity_types,omitzero"`
	RelationTypes []string `json:"relation_types,omitzero"`
	PropertyPaths []string `json:"property_paths,omitempty"`
	FeaturePaths  []string `json:"feature_paths,omitempty"`
	MetaConcept   string   `json:"meta_concept,omitempty"` // schema_meta: EntityTypes / Relations / BoundMappings / Features / StorageBindings / Capabilities
}

type Query struct {
	Cypher        string         `json:"cypher,omitempty"`
	CypherParams  map[string]any `json:"cypher_params,omitempty"`
	Text          string         `json:"text,omitempty"`
	RetrievalMode string         `json:"retrieval_mode,omitempty"`
	VectorFields  []string       `json:"vector_fields,omitempty"`
	Filters       map[string]any `json:"filters,omitempty"`
}

type Constraints struct {
	AsOfMs               int64                     `json:"as_of_ms,omitempty"`
	ValidAtEpoch         string                    `json:"valid_at_epoch,omitempty"`
	TenantID             string                    `json:"tenant_id,omitempty"`
	LifecycleStates      []registry.LifecycleState `json:"lifecycle_states,omitempty"`
	PermissionScope      string                    `json:"permission_scope,omitempty"`
	MaxDepth             int                       `json:"max_depth,omitempty"`
	Limit                int                       `json:"limit,omitempty"`
	RelationLimitPerNode int                       `json:"relation_limit_per_node,omitempty"`
	RelationFilter       string                    `json:"relation_filter,omitempty"` // 限定关系目标实体类型
	AsOf                 *time.Time                `json:"as_of,omitempty"`
	ValidAt              *time.Time                `json:"valid_at,omitempty"`
	Freshness            map[string]string         `json:"freshness,omitempty"`
	Consistency          string                    `json:"consistency,omitempty"`
	PartialResultPolicy  string                    `json:"partial_result_policy,omitempty"`
}

type Output struct {
	IncludeEvidence      bool   `json:"include_evidence,omitempty"`
	Evidence             string `json:"evidence,omitempty"`
	IncludeSourceSummary bool   `json:"include_source_summary,omitempty"`
	IncludeExplanation   bool   `json:"include_explanation,omitempty"`
	IncludeQueryPlan     bool   `json:"include_query_plan,omitempty"`
}

// DataScope is supplied by the trusted application adapter, never by a
// request. Partial describes completeness inside this scope only. A zero
// scope from a bare registry conveys no assumption of enterprise coverage.
type DataScope struct {
	Origin string `json:"origin"`
	Range  string `json:"range"`
}

const (
	OriginLocal      = "local"
	OriginCentral    = "central"
	RangeCase        = "authorized_case"
	RangePortfolio   = "authorized_portfolio"
	RangeTenant      = "authorized_tenant"
	RangeApplication = "authorized_application"
)

type OAGQueryResult struct {
	DataScope DataScope `json:"data_scope,omitzero"`
	// Bounded source count for adapter receipts, never an unscoped total.
	CandidateCount int                    `json:"-"`
	Objects        []BusinessObjectView   `json:"objects,omitempty"`
	Relations      []BusinessRelationView `json:"relations,omitempty"`
	Traversal      *TraversalResult       `json:"traversal,omitempty"`
	Schema         *SchemaResult          `json:"schema,omitempty"`
	Evidence       []EvidenceSummary      `json:"evidence,omitempty"`
	Explanations   []Explanation          `json:"explanations,omitempty"`
	Warnings       []Warning              `json:"warnings,omitempty"`
	QueryPlan      *FederatedQueryPlan    `json:"query_plan,omitempty"`
	Partial        bool                   `json:"partial,omitempty"`
}

// SchemaResult schema_lookup / schema_meta 查询结果。
type SchemaResult struct {
	Concept string       `json:"concept,omitempty"` // meta 概念：EntityTypes / Relations 等
	Answer  string       `json:"answer"`            // 可读文本（与实例查询保持统一输出格式）
	Items   []SchemaItem `json:"items,omitempty"`   // 结构化列表
	Source  string       `json:"source"`            // "ontology_model"
}

// SchemaItem schema 查询中的单条条目。
type SchemaItem struct {
	Name        string         `json:"name"`
	Alias       string         `json:"alias,omitempty"`
	Type        string         `json:"type,omitempty"` // 属性类型 or 实体类型
	Description string         `json:"description,omitempty"`
	Extra       map[string]any `json:"extra,omitempty"` // 自由扩展字段
}

type BusinessObjectView struct {
	GraphNodeID      string                           `json:"graph_node_id,omitempty"`
	Label            string                           `json:"label,omitempty"`
	Subtitle         string                           `json:"subtitle,omitempty"`
	ConfidenceBps    int64                            `json:"confidence_bps,omitempty"`
	EvidenceIDs      []string                         `json:"evidence_ids,omitempty"`
	Layer            string                           `json:"layer,omitempty"`
	ObjectID         string                           `json:"object_id"`
	ObjectType       string                           `json:"object_type"`
	PrimaryProps     map[string]any                   `json:"primary_props,omitempty"`
	LifecycleState   registry.LifecycleState          `json:"lifecycle_state"`
	Features         map[string]registry.FeatureValue `json:"features,omitempty"`
	FeatureRefs      map[string][]registry.FeatureRef `json:"feature_refs,omitempty"`
	SchemaReleaseRef string                           `json:"schema_release_ref,omitempty"`
	Partial          bool                             `json:"partial,omitempty"`
}

type BusinessRelationView struct {
	ExactProperties map[string]string       `json:"exact_properties,omitempty"`
	EvidenceMissing bool                    `json:"evidence_missing,omitempty"`
	Label           string                  `json:"label,omitempty"`
	ConfidenceBps   int64                   `json:"confidence_bps,omitempty"`
	IsRiskEdge      bool                    `json:"is_risk_edge,omitempty"`
	EdgeLayer       string                  `json:"edge_layer"`
	EffectiveFrom   *time.Time              `json:"effective_from,omitempty"`
	EffectiveTo     *time.Time              `json:"effective_to,omitempty"`
	Properties      map[string]any          `json:"properties,omitempty"`
	EvidenceIDs     []string                `json:"evidence_ids,omitempty"`
	RelationID      string                  `json:"relation_id"`
	RelationType    string                  `json:"relation_type"`
	FromObjectID    string                  `json:"from_object_id"`
	ToObjectID      string                  `json:"to_object_id"`
	RunID           string                  `json:"run_id,omitempty"`
	ReviewState     string                  `json:"review_state,omitempty"`
	LifecycleState  registry.LifecycleState `json:"lifecycle_state"`
	Confidence      float64                 `json:"confidence,omitempty"`
	ProvenanceRefs  []int64                 `json:"provenance_refs,omitempty"`
}

// EvidenceSummary identifies a source within the caller's scope. A reference
// is not a grant to read bytes. Verified means the provider checked the
// original, never merely that a relation has been approved.
type EvidenceSummary struct {
	ChainKind      string   `json:"chain_kind,omitempty"`
	BoundTargets   []string `json:"bound_targets,omitempty"`
	Title          string   `json:"title,omitempty"`
	SHA256         string   `json:"sha256,omitempty"`
	Excerpt        string   `json:"excerpt,omitempty"`
	Verified       bool     `json:"verified"`
	EvidenceID     string   `json:"evidence_id"`
	RelationID     string   `json:"relation_id,omitempty"`
	SourceID       string   `json:"source_id,omitempty"`
	DocumentID     string   `json:"document_id,omitempty"`
	Locator        string   `json:"locator,omitempty"`
	ProvenanceRefs []int64  `json:"provenance_refs,omitempty"`
}

type Explanation struct {
	ScoreBps            int64    `json:"score_bps,omitempty"`
	Summary             string   `json:"summary,omitempty"`
	RelationID          string   `json:"relation_id,omitempty"`
	EvidenceIDs         []string `json:"evidence_ids,omitempty"`
	MatchType           string   `json:"match_type,omitempty"`
	MatchedField        string   `json:"matched_field,omitempty"`
	Score               float64  `json:"score,omitempty"`
	ProjectionStaleness string   `json:"projection_staleness,omitempty"`
}

type Warning struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
