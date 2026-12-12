package schema

// ObjectRef is the stable reference shared by design and runtime contracts.
type ObjectRef struct {
	Type string `yaml:"type" json:"type"`
	ID   string `yaml:"id" json:"id"`
}

// EvidenceRef points at an immutable evidence record without embedding the
// source material in an ontology definition.
type EvidenceRef struct {
	ID      string `yaml:"id" json:"id"`
	Type    string `yaml:"type,omitempty" json:"type,omitempty"`
	Locator string `yaml:"locator,omitempty" json:"locator,omitempty"`
}

// EvidenceRecord is the immutable runtime evidence envelope referenced by
// facts, decisions and reports. The original document or payload stays in its
// source system; this record stores only provenance and a locator/hash.
type EvidenceRecord struct {
	ID              string         `yaml:"id" json:"id"`
	EvidenceTypeRef string         `yaml:"evidence_type_ref" json:"evidence_type_ref"`
	SourceRef       string         `yaml:"source_ref" json:"source_ref"`
	Locator         string         `yaml:"locator,omitempty" json:"locator,omitempty"`
	ContentHash     string         `yaml:"content_hash,omitempty" json:"content_hash,omitempty"`
	ObservedAt      string         `yaml:"observed_at,omitempty" json:"observed_at,omitempty"`
	AccessScope     string         `yaml:"access_scope,omitempty" json:"access_scope,omitempty"`
	Metadata        map[string]any `yaml:"metadata,omitempty" json:"metadata,omitempty"`
}

// FactAssertion is the instance-level, versioned value of a PropertyDef.
type FactAssertion struct {
	ObjectRef       ObjectRef     `yaml:"object_ref" json:"object_ref"`
	PropertyRef     string        `yaml:"property_ref" json:"property_ref"`
	Value           any           `yaml:"value,omitempty" json:"value,omitempty"`
	ValidFrom       string        `yaml:"valid_from,omitempty" json:"valid_from,omitempty"`
	ValidTo         string        `yaml:"valid_to,omitempty" json:"valid_to,omitempty"`
	TransactionTime string        `yaml:"transaction_time,omitempty" json:"transaction_time,omitempty"`
	SourceRef       string        `yaml:"source_ref,omitempty" json:"source_ref,omitempty"`
	EvidenceRefs    []EvidenceRef `yaml:"evidence_refs,omitempty" json:"evidence_refs,omitempty"`
	Confidence      *float64      `yaml:"confidence,omitempty" json:"confidence,omitempty"`
	Status          string        `yaml:"status,omitempty" json:"status,omitempty"`
}

// BusinessEvent is an immutable event envelope used to correlate object
// facts, Journey transitions, action receipts and downstream consumers.
type BusinessEvent struct {
	ID            string         `yaml:"id" json:"id"`
	Type          string         `yaml:"type" json:"type"`
	OccurredAt    string         `yaml:"occurred_at" json:"occurred_at"`
	Actor         string         `yaml:"actor,omitempty" json:"actor,omitempty"`
	ObjectRefs    []ObjectRef    `yaml:"object_refs,omitempty" json:"object_refs,omitempty"`
	Payload       map[string]any `yaml:"payload,omitempty" json:"payload,omitempty"`
	CausationID   string         `yaml:"causation_id,omitempty" json:"causation_id,omitempty"`
	CorrelationID string         `yaml:"correlation_id,omitempty" json:"correlation_id,omitempty"`
	EvidenceRefs  []EvidenceRef  `yaml:"evidence_refs,omitempty" json:"evidence_refs,omitempty"`
	ReleaseRef    string         `yaml:"release_ref,omitempty" json:"release_ref,omitempty"`
}

type ActionProposal struct {
	ID             string         `yaml:"id" json:"id"`
	ActionRef      string         `yaml:"action_ref" json:"action_ref"`
	TargetRef      ObjectRef      `yaml:"target_ref" json:"target_ref"`
	Parameters     map[string]any `yaml:"parameters,omitempty" json:"parameters,omitempty"`
	ProposedBy     string         `yaml:"proposed_by,omitempty" json:"proposed_by,omitempty"`
	EvidenceRefs   []EvidenceRef  `yaml:"evidence_refs,omitempty" json:"evidence_refs,omitempty"`
	ApprovalRef    string         `yaml:"approval_ref,omitempty" json:"approval_ref,omitempty"`
	IdempotencyKey string         `yaml:"idempotency_key,omitempty" json:"idempotency_key,omitempty"`
	Status         string         `yaml:"status,omitempty" json:"status,omitempty"`
}

type GuardDecision struct {
	ProposalRef  string        `yaml:"proposal_ref" json:"proposal_ref"`
	Checks       []GuardCheck  `yaml:"checks,omitempty" json:"checks,omitempty"`
	Decision     string        `yaml:"decision" json:"decision"`
	Reason       string        `yaml:"reason,omitempty" json:"reason,omitempty"`
	LogicRefs    []string      `yaml:"logic_refs,omitempty" json:"logic_refs,omitempty"` // 参与裁决的治理 Logic
	EvidenceRefs []EvidenceRef `yaml:"evidence_refs,omitempty" json:"evidence_refs,omitempty"`
	DecidedAt    string        `yaml:"decided_at,omitempty" json:"decided_at,omitempty"`
}

type GuardCheck struct {
	Name   string `yaml:"name" json:"name"`
	Passed bool   `yaml:"passed" json:"passed"`
	Reason string `yaml:"reason,omitempty" json:"reason,omitempty"`
}

type ActionReceipt struct {
	ProposalRef    string        `yaml:"proposal_ref" json:"proposal_ref"`
	ExternalRef    string        `yaml:"external_ref,omitempty" json:"external_ref,omitempty"`
	Result         string        `yaml:"result" json:"result"`
	Effects        []string      `yaml:"effects,omitempty" json:"effects,omitempty"`
	ProducedEvents []string      `yaml:"produced_events,omitempty" json:"produced_events,omitempty"`
	EvidenceRefs   []EvidenceRef `yaml:"evidence_refs,omitempty" json:"evidence_refs,omitempty"`
	IdempotencyKey string        `yaml:"idempotency_key,omitempty" json:"idempotency_key,omitempty"`
	CompletedAt    string        `yaml:"completed_at,omitempty" json:"completed_at,omitempty"`
}

type MemoryWrite struct {
	When             string   `yaml:"when" json:"when"`
	Target           string   `yaml:"target" json:"target"`
	RecordType       string   `yaml:"record_type" json:"record_type"`
	SchemaRef        string   `yaml:"schema_ref" json:"schema_ref"`
	ValueFrom        string   `yaml:"value_from" json:"value_from"`
	EvidenceRequired []string `yaml:"evidence_required,omitempty" json:"evidence_required,omitempty"`
	ValidTime        string   `yaml:"valid_time,omitempty" json:"valid_time,omitempty"`
	MergePolicy      string   `yaml:"merge_policy" json:"merge_policy"`
	Sensitivity      string   `yaml:"sensitivity,omitempty" json:"sensitivity,omitempty"`
	Retention        string   `yaml:"retention,omitempty" json:"retention,omitempty"`
}

// ObjectInstance is the runtime identity of an object governed by a
// published object type definition.
type ObjectInstance struct {
	ObjectTypeRef string         `yaml:"object_type_ref" json:"object_type_ref"`
	ObjectID      string         `yaml:"object_id" json:"object_id"`
	Identity      map[string]any `yaml:"identity,omitempty" json:"identity,omitempty"`
	CurrentState  string         `yaml:"current_state,omitempty" json:"current_state,omitempty"`
	ReleaseRef    string         `yaml:"release_ref" json:"release_ref"`
}

type TimeRange struct {
	From string `yaml:"from" json:"from"`
	To   string `yaml:"to,omitempty" json:"to,omitempty"`
}

// AnalysisPlan is a per-request execution plan. It selects published
// AnalysisSpecs; it does not redefine an analysis or become a Workflow.
type AnalysisPlan struct {
	ID               string      `yaml:"id" json:"id"`
	AnalysisRequest  string      `yaml:"analysis_request,omitempty" json:"analysis_request,omitempty"`
	AnalysisSpecRefs []string    `yaml:"analysis_spec_refs" json:"analysis_spec_refs"`
	Period           TimeRange   `yaml:"period" json:"period"`
	Scope            []ObjectRef `yaml:"scope,omitempty" json:"scope,omitempty"`
	PageBudget       string      `yaml:"page_budget,omitempty" json:"page_budget,omitempty"`
	SelectedSections []string    `yaml:"selected_sections,omitempty" json:"selected_sections,omitempty"`
	Status           string      `yaml:"status" json:"status"`
	ReleaseRef       string      `yaml:"release_ref" json:"release_ref"`
}

// AnalysisExecution records one run of an AnalysisPlan and its reproducible
// inputs. Function/Logic run records remain references to runtime receipts.
type AnalysisExecution struct {
	ID              string        `yaml:"id" json:"id"`
	AnalysisPlanRef string        `yaml:"analysis_plan_ref" json:"analysis_plan_ref"`
	DataSnapshotRef string        `yaml:"data_snapshot_ref" json:"data_snapshot_ref"`
	FunctionRuns    []string      `yaml:"function_runs,omitempty" json:"function_runs,omitempty"`
	LogicRuns       []string      `yaml:"logic_runs,omitempty" json:"logic_runs,omitempty"`
	EvidenceRefs    []EvidenceRef `yaml:"evidence_refs,omitempty" json:"evidence_refs,omitempty"`
	StartedAt       string        `yaml:"started_at" json:"started_at"`
	CompletedAt     string        `yaml:"completed_at,omitempty" json:"completed_at,omitempty"`
	Status          string        `yaml:"status" json:"status"`
	ReleaseRef      string        `yaml:"release_ref" json:"release_ref"`
}

// MetricObservation is the runtime value of a MetricSpec for one subject and
// period. It is never written back into MetricSpec.
type MetricObservation struct {
	ID              string         `yaml:"id,omitempty" json:"id,omitempty"`
	MetricSpecRef   string         `yaml:"metric_spec_ref" json:"metric_spec_ref"`
	SubjectRef      ObjectRef      `yaml:"subject_ref" json:"subject_ref"`
	Period          TimeRange      `yaml:"period" json:"period"`
	Dimensions      map[string]any `yaml:"dimensions,omitempty" json:"dimensions,omitempty"`
	Value           any            `yaml:"value,omitempty" json:"value,omitempty"`
	DataSnapshotRef string         `yaml:"data_snapshot_ref" json:"data_snapshot_ref"`
	EvidenceRefs    []EvidenceRef  `yaml:"evidence_refs,omitempty" json:"evidence_refs,omitempty"`
	ReleaseRef      string         `yaml:"release_ref" json:"release_ref"`
}

type Report struct {
	ID                string        `yaml:"id" json:"id"`
	ReportTemplateRef string        `yaml:"report_template_ref" json:"report_template_ref"`
	AnalysisPlanRef   string        `yaml:"analysis_plan_ref" json:"analysis_plan_ref"`
	Period            TimeRange     `yaml:"period" json:"period"`
	Version           string        `yaml:"version" json:"version"`
	Sections          []string      `yaml:"sections,omitempty" json:"sections,omitempty"`
	EvidenceRefs      []EvidenceRef `yaml:"evidence_refs,omitempty" json:"evidence_refs,omitempty"`
	Status            string        `yaml:"status" json:"status"`
	ReleaseRef        string        `yaml:"release_ref" json:"release_ref"`
}

type ReportSectionInstance struct {
	ID             string              `yaml:"id" json:"id"`
	SectionSpecRef string              `yaml:"section_spec_ref" json:"section_spec_ref"`
	ReportRef      string              `yaml:"report_ref" json:"report_ref"`
	Sequence       int                 `yaml:"sequence" json:"sequence"`
	Metrics        []MetricObservation `yaml:"metrics,omitempty" json:"metrics,omitempty"`
	Conclusions    []string            `yaml:"conclusions,omitempty" json:"conclusions,omitempty"`
	EvidenceRefs   []EvidenceRef       `yaml:"evidence_refs,omitempty" json:"evidence_refs,omitempty"`
	PageRefs       []string            `yaml:"page_refs,omitempty" json:"page_refs,omitempty"`
}
