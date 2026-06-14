package supplyruntime

import "time"

type CursorState struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

type TriggerSpec struct {
	Type     string `json:"type"`
	Schedule string `json:"schedule,omitempty"`
	Event    string `json:"event,omitempty"`
}

type CursorPolicy struct {
	Type     string `json:"type"`
	StateRef string `json:"state_ref"`
}

type CollectionTask struct {
	TaskID               string       `json:"task_id"`
	TenantID             string       `json:"tenant_id,omitempty"`
	SkillID              string       `json:"skill_id"`
	SkillVersion         string       `json:"skill_version"`
	DatasourceID         string       `json:"datasource_id"`
	DatasourceInstanceID string       `json:"datasource_instance_id"`
	DatasourceConfigRef  string       `json:"datasource_config_ref,omitempty"`
	SecretRefs           []string     `json:"secret_refs,omitempty"`
	Trigger              TriggerSpec  `json:"trigger"`
	CursorPolicy         CursorPolicy `json:"cursor_policy"`
	Enabled              bool         `json:"enabled"`
}

type DataSupplySkillManifest struct {
	SkillID         string          `json:"skill_id"`
	SkillVersion    string          `json:"skill_version"`
	OntologyBinding OntologyBinding `json:"ontology_binding"`
	OutputContract  OutputContract  `json:"output_contract"`
}

type OntologyBinding struct {
	ModelPack       string   `json:"model_pack"`
	OntologyVersion string   `json:"ontology_version"`
	EntityTargets   []string `json:"entity_targets,omitempty"`
	RelationTargets []string `json:"relation_targets,omitempty"`
}

type OutputContract struct {
	MustWriteResultJSON          bool `json:"must_write_result_json"`
	EvidenceRequiredForCandidate bool `json:"evidence_required_for_each_candidate"`
}

type SupplyRunStatus string

const (
	SupplyRunCreated           SupplyRunStatus = "created"
	SupplyRunRunning           SupplyRunStatus = "running"
	SupplyRunSucceeded         SupplyRunStatus = "succeeded"
	SupplyRunFailed            SupplyRunStatus = "failed"
	SupplyRunContractViolation SupplyRunStatus = "contract_violation"
)

type SupplyRun struct {
	RunID     string          `json:"run_id"`
	TaskID    string          `json:"task_id"`
	Status    SupplyRunStatus `json:"status"`
	StartedAt time.Time       `json:"started_at"`
	EndedAt   *time.Time      `json:"ended_at,omitempty"`
	Error     string          `json:"error,omitempty"`
}

type SkillRunRequest struct {
	RunID                 string          `json:"run_id"`
	TenantID              string          `json:"tenant_id,omitempty"`
	SkillID               string          `json:"skill_id"`
	SkillVersion          string          `json:"skill_version"`
	DatasourceID          string          `json:"datasource_id"`
	DatasourceInstanceRef string          `json:"datasource_instance_ref"`
	DatasourceConfigRef   string          `json:"datasource_config_ref,omitempty"`
	SecretRefs            []string        `json:"secret_refs,omitempty"`
	Cursor                *CursorState    `json:"cursor,omitempty"`
	FreshnessWindow       string          `json:"freshness_window,omitempty"`
	OntologyBinding       OntologyBinding `json:"ontology_binding"`
	TraceContext          TraceContext    `json:"trace_context"`
	OutputContract        OutputContract  `json:"output_contract"`
}

type TraceContext struct {
	TaskID    string `json:"task_id"`
	Trigger   string `json:"trigger,omitempty"`
	StateRef  string `json:"state_ref,omitempty"`
	StartedAt string `json:"started_at"`
}

type SkillRunResultStatus string

const (
	SkillRunSucceeded SkillRunResultStatus = "succeeded"
	SkillRunPartial   SkillRunResultStatus = "partial"
	SkillRunFailed    SkillRunResultStatus = "failed"
)

type SkillRunResult struct {
	RunID              string               `json:"run_id"`
	Status             SkillRunResultStatus `json:"status"`
	RawItems           []RawItem            `json:"raw_items,omitempty"`
	EntityCandidates   []EntityCandidate    `json:"entity_candidates,omitempty"`
	RelationCandidates []RelationCandidate  `json:"relation_candidates,omitempty"`
	NextCursor         *CursorState         `json:"next_cursor,omitempty"`
	Trace              ResultTrace          `json:"trace,omitempty"`
}

type RawItem struct {
	RawItemID    string `json:"raw_item_id"`
	MediaType    string `json:"media_type"`
	OriginalURI  string `json:"original_uri,omitempty"`
	ArtifactPath string `json:"artifact_path"`
	ContentHash  string `json:"content_hash"`
}

type RawEvidenceRef struct {
	RawItemID  string    `json:"raw_item_id"`
	ObjectURI  string    `json:"object_uri"`
	MediaType  string    `json:"media_type"`
	Hash       string    `json:"hash"`
	CapturedAt time.Time `json:"captured_at"`
}

type EntityCandidate struct {
	CandidateID    string         `json:"candidate_id"`
	EntityType     string         `json:"entity_type"`
	Props          map[string]any `json:"props,omitempty"`
	Confidence     float64        `json:"confidence"`
	RawItemID      string         `json:"raw_item_id"`
	EvidenceRefs   []EvidenceRef  `json:"evidence_refs"`
	EntityID       string         `json:"entity_id,omitempty"`
	LifecycleState   string         `json:"lifecycle_state,omitempty"`
	ReviewDecision string         `json:"review_decision,omitempty"`
}

type RelationCandidate struct {
	CandidateID        string         `json:"candidate_id"`
	RelationType       string         `json:"relation_type"`
	FromCandidateID    string         `json:"from_candidate_id,omitempty"`
	ToCandidateID      string         `json:"to_candidate_id,omitempty"`
	Props              map[string]any `json:"props,omitempty"`
	Confidence         float64        `json:"confidence"`
	RawItemID          string         `json:"raw_item_id"`
	EvidenceRefs       []EvidenceRef  `json:"evidence_refs"`
	RelationInstanceID string         `json:"relation_instance_id,omitempty"`
	LifecycleState       string         `json:"lifecycle_state,omitempty"`
	ReviewDecision     string         `json:"review_decision,omitempty"`
}

type EvidenceRef struct {
	FieldPath        string           `json:"field_path"`
	RawItemID        string           `json:"raw_item_id"`
	EvidenceLocation EvidenceLocation `json:"evidence_location"`
}

type EvidenceLocation struct {
	MediaType      string `json:"media_type"`
	CSSSelector    string `json:"css_selector,omitempty"`
	JSONPath       string `json:"json_path,omitempty"`
	PageBBox       string `json:"page_bbox,omitempty"`
	TimestampRange string `json:"timestamp_range,omitempty"`
	CellRef        string `json:"cell_ref,omitempty"`
	TextSpan       []int  `json:"text_span,omitempty"`
}

type ResultTrace struct {
	ModelID    string `json:"model_id,omitempty"`
	PromptHash string `json:"prompt_hash,omitempty"`
	InputHash  string `json:"input_hash,omitempty"`
	OutputHash string `json:"output_hash,omitempty"`
}

type ProvenanceContext struct {
	Origin     ProvenanceOrigin     `json:"origin"`
	Derivation ProvenanceDerivation `json:"derivation"`
}

type ProvenanceOrigin struct {
	SourceID         string           `json:"source_id"`
	RawItemID        string           `json:"raw_item_id"`
	OSSPath          string           `json:"oss_path"`
	EvidenceLocation EvidenceLocation `json:"evidence_location"`
	CollectedAt      time.Time        `json:"collected_at"`
}

type ProvenanceDerivation struct {
	Pipeline         string    `json:"pipeline"`
	ExtractorVersion string    `json:"extractor_version"`
	OntologyVersion  string    `json:"ontology_version"`
	ModelID          string    `json:"model_id,omitempty"`
	PromptHash       string    `json:"prompt_hash,omitempty"`
	Confidence       float64   `json:"confidence"`
	TraceID          string    `json:"trace_id"`
	InputHash        string    `json:"input_hash,omitempty"`
	OutputHash       string    `json:"output_hash,omitempty"`
	DerivedAt        time.Time `json:"derived_at"`
}

type HandoffCandidate struct {
	EntityCandidate   *EntityCandidate   `json:"entity_candidate,omitempty"`
	RelationCandidate *RelationCandidate `json:"relation_candidate,omitempty"`
	ProvenanceContext ProvenanceContext  `json:"provenance_context"`
}

type HandoffRequest struct {
	RunID      string             `json:"run_id"`
	TaskID     string             `json:"task_id"`
	Candidates []HandoffCandidate `json:"candidates"`
}

type HandoffAck struct {
	Durable   bool   `json:"durable"`
	HandoffID string `json:"handoff_id,omitempty"`
}
