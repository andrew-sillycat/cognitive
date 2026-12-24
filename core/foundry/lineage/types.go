package lineage

import (
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
)

type RefType string

const (
	RefRawEvidence RefType = "raw_evidence"
	RefEntity      RefType = "entity"
)

type ObjectRef struct {
	RefType       RefType `json:"ref_type"`
	RefID         string  `json:"ref_id"`
	PropertyPath  string  `json:"property_path,omitempty"`
	SchemaVersion string  `json:"schema_version,omitempty"`
}

type ActorRef struct {
	ActorType string `json:"actor_type"`
	ActorID   string `json:"actor_id"`
	Role      string `json:"role,omitempty"`
}

type EventType string

const (
	EventEntityUpserted EventType = "EntityUpserted"
)

type TraceStatus string

const (
	TraceStatusSuccess TraceStatus = "success"
	TraceStatusFailed  TraceStatus = "failed"
	TraceStatusPartial TraceStatus = "partial"
)

type TraceRecord struct {
	TraceID       string      `json:"trace_id"`
	TenantID      string      `json:"tenant_id"`
	EventType     EventType   `json:"event_type"`
	EventTime     time.Time   `json:"event_time"`
	Actor         ActorRef    `json:"actor"`
	Subject       ObjectRef   `json:"subject"`
	ParentTraceID string      `json:"parent_trace_id,omitempty"`
	RootTraceID   string      `json:"root_trace_id,omitempty"`
	InputRefs     []ObjectRef `json:"input_refs,omitempty"`
	OutputRefs    []ObjectRef `json:"output_refs,omitempty"`
	EvidenceRefs  []ObjectRef `json:"evidence_refs,omitempty"`
	PolicyRefs    []ObjectRef `json:"policy_refs,omitempty"`
	Status        TraceStatus `json:"status"`
	ErrorCode     string      `json:"error_code,omitempty"`
}

type RelationType string

const (
	RelationDerivedFrom RelationType = "derived_from"
)

type LineageEdge struct {
	EdgeID       string       `json:"edge_id"`
	TenantID     string       `json:"tenant_id"`
	FromRef      ObjectRef    `json:"from_ref"`
	ToRef        ObjectRef    `json:"to_ref"`
	RelationType RelationType `json:"relation_type"`
	TraceID      string       `json:"trace_id,omitempty"`
	CreatedAt    time.Time    `json:"created_at"`
}

type AuditLog struct {
	AuditID   string    `json:"audit_id"`
	TenantID  string    `json:"tenant_id"`
	Action    string    `json:"action"`
	Actor     ActorRef  `json:"actor"`
	TargetRef ObjectRef `json:"target_ref"`
	TraceID   string    `json:"trace_id,omitempty"`
	Reason    string    `json:"reason,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type FindingType string

const (
	FindingMissingFactProvenance FindingType = "missing_fact_provenance"
	FindingMissingEvidence       FindingType = "missing_evidence"
	FindingSchemaVersionGap      FindingType = "schema_version_gap"
)

type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityHigh     Severity = "high"
	SeverityMedium   Severity = "medium"
)

type FindingStatus string

const (
	FindingOpen         FindingStatus = "open"
	FindingAcknowledged FindingStatus = "acknowledged"
	FindingAssigned     FindingStatus = "assigned"
	FindingAcceptedRisk FindingStatus = "accepted_risk"
	FindingIgnored      FindingStatus = "ignored"
	FindingFixed        FindingStatus = "fixed"
	FindingReopened     FindingStatus = "reopened"
)

type LineageHealthFinding struct {
	FindingID   string        `json:"finding_id"`
	TenantID    string        `json:"tenant_id"`
	FindingType FindingType   `json:"finding_type"`
	Severity    Severity      `json:"severity"`
	TargetRef   ObjectRef     `json:"target_ref"`
	Status      FindingStatus `json:"status"`
	Impact      []string      `json:"impact,omitempty"`
	DetectedAt  time.Time     `json:"detected_at"`
	Description string        `json:"description,omitempty"`
}

type FindingFilter struct {
	TenantID    string
	FindingType FindingType
	Status      FindingStatus
	TargetRef   ObjectRef
}

type TraceQueryType string

const (
	TraceQueryFactLineage   TraceQueryType = "fact_lineage"
	TraceQueryLineageHealth TraceQueryType = "lineage_health"
)

type TraceQuery struct {
	TenantID  string           `json:"tenant_id"`
	QueryType TraceQueryType   `json:"query_type"`
	Target    TraceQueryTarget `json:"target"`
}

type TraceQueryTarget struct {
	Ref ObjectRef `json:"ref"`
}

type EvidenceSummary struct {
	SourceID        string    `json:"source_id,omitempty"`
	RawItemID       string    `json:"raw_item_id,omitempty"`
	EvidenceLocator string    `json:"evidence_locator,omitempty"`
	CollectedAt     time.Time `json:"collected_at,omitempty"`
	Confidence      float64   `json:"confidence,omitempty"`
}

type TraceQueryResult struct {
	RootRef           ObjectRef              `json:"root_ref"`
	Entity            *registry.Entity       `json:"entity,omitempty"`
	EvidenceSummaries []EvidenceSummary      `json:"evidence_summaries,omitempty"`
	Edges             []LineageEdge          `json:"edges,omitempty"`
	Traces            []TraceRecord          `json:"traces,omitempty"`
	Audits            []AuditLog             `json:"audits,omitempty"`
	HealthFindings    []LineageHealthFinding `json:"health_findings,omitempty"`
}

type FindingAction string

const (
	FindingActionAcknowledge FindingAction = "acknowledge"
	FindingActionAssign      FindingAction = "assign"
	FindingActionAcceptRisk  FindingAction = "accept_risk"
	FindingActionIgnore      FindingAction = "ignore"
	FindingActionMarkFixed   FindingAction = "mark_fixed"
	FindingActionReopen      FindingAction = "reopen"
)

type FindingHandlingCommand struct {
	FindingID          string        `json:"finding_id"`
	Action             FindingAction `json:"action"`
	Actor              ActorRef      `json:"actor"`
	Reason             string        `json:"reason,omitempty"`
	Assignee           string        `json:"assignee,omitempty"`
	VerificationPassed bool          `json:"verification_passed,omitempty"`
}

type FindingHandlingResult struct {
	Finding        LineageHealthFinding `json:"finding"`
	EmittedActions []string             `json:"emitted_actions,omitempty"`
}
