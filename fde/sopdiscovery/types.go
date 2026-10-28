// Package sopdiscovery discovers reusable procedure candidates from documents,
// interviews, templates and revision records. It deliberately stops at a
// reviewable candidate; publishing remains an explicit governance action.
package sopdiscovery

import (
	"context"
	"time"
)

type SourceKind string

const (
	SourceDocument     SourceKind = "document"
	SourceTemplate     SourceKind = "template"
	SourceInterview    SourceKind = "interview"
	SourceRevision     SourceKind = "revision"
	SourceOperationLog SourceKind = "operation_log"
)

type AssertionType string

const (
	AssertionExplicit        AssertionType = "explicit"
	AssertionObservedPattern AssertionType = "observed_pattern"
	AssertionInferred        AssertionType = "inferred"
)

type StepKind string

const (
	StepQuery       StepKind = "query"
	StepLogic       StepKind = "logic"
	StepLLM         StepKind = "llm"
	StepHumanReview StepKind = "human_review"
	StepAction      StepKind = "action"
	StepComposition StepKind = "composition"
)

type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
	SeverityInfo    Severity = "info"
)

const (
	GovernanceProposeOnly = "propose_only"
	StatusAwaitingReview  = "awaiting_confirmation"
	StatusDraft           = "draft"
	DecisionApprove       = "approve"
	DecisionReject        = "reject"
)

// SourceMaterial is normalized text produced by the existing document
// pipeline. Binary parsing/OCR is intentionally outside this capability.
type SourceMaterial struct {
	ID       string            `json:"id"`
	Kind     SourceKind        `json:"kind"`
	Title    string            `json:"title"`
	Content  string            `json:"content"`
	URI      string            `json:"uri,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

type EvidenceRef struct {
	ID       string `json:"id" yaml:"id"`
	SourceID string `json:"source_id" yaml:"source_id"`
	Locator  string `json:"locator" yaml:"locator"`
	Quote    string `json:"quote,omitempty" yaml:"quote,omitempty"`
}

// ExtractedStep is the per-source result of the first model capability.
// It is evidence, not yet a procedure definition.
type ExtractedStep struct {
	Key           string        `json:"key,omitempty"`
	Name          string        `json:"name"`
	Goal          string        `json:"goal,omitempty"`
	Inputs        []string      `json:"inputs,omitempty"`
	Outputs       []string      `json:"outputs,omitempty"`
	Preconditions []string      `json:"preconditions,omitempty"`
	Decisions     []string      `json:"decisions,omitempty"`
	HumanGate     bool          `json:"human_gate,omitempty"`
	OrderHint     int           `json:"order_hint,omitempty"`
	Assertion     AssertionType `json:"assertion_type"`
	Confidence    float64       `json:"confidence"`
	Evidence      []EvidenceRef `json:"evidence"`
}

type SourceExtraction struct {
	SourceID    string          `json:"source_id"`
	Steps       []ExtractedStep `json:"steps"`
	Diagnostics []Diagnostic    `json:"diagnostics,omitempty"`
}

// EvidenceGroup is the deterministic, cross-source grouping supplied to the
// second model capability.
type EvidenceGroup struct {
	Key       string          `json:"key"`
	Name      string          `json:"name"`
	Goal      string          `json:"goal,omitempty"`
	SourceIDs []string        `json:"source_ids"`
	Support   int             `json:"support"`
	Evidence  []EvidenceRef   `json:"evidence"`
	Examples  []ExtractedStep `json:"examples"`
}

type SynthesisInput struct {
	ProcedureID       string            `json:"procedure_id"`
	DomainRef         string            `json:"domain_ref"`
	Name              string            `json:"name"`
	Context           map[string]string `json:"context,omitempty"`
	EvidenceGroups    []EvidenceGroup   `json:"evidence_groups"`
	MinPatternSources int               `json:"min_pattern_sources"`
}

type SynthesizedStep struct {
	ID             string        `json:"id,omitempty" yaml:"id,omitempty"`
	Name           string        `json:"name" yaml:"name"`
	Goal           string        `json:"goal,omitempty" yaml:"goal,omitempty"`
	Kind           StepKind      `json:"kind" yaml:"kind"`
	Order          int           `json:"order" yaml:"order"`
	Inputs         []string      `json:"inputs,omitempty" yaml:"inputs,omitempty"`
	Outputs        []string      `json:"outputs,omitempty" yaml:"outputs,omitempty"`
	Preconditions  []string      `json:"preconditions,omitempty" yaml:"preconditions,omitempty"`
	Decisions      []string      `json:"decisions,omitempty" yaml:"decisions,omitempty"`
	DependsOn      []string      `json:"depends_on,omitempty" yaml:"depends_on,omitempty"`
	EvidenceRefs   []string      `json:"evidence_refs" yaml:"evidence_refs"`
	Assertion      AssertionType `json:"assertion_type,omitempty" yaml:"assertion_type,omitempty"`
	Confidence     float64       `json:"confidence,omitempty" yaml:"confidence,omitempty"`
	ReviewRequired bool          `json:"review_required,omitempty" yaml:"review_required,omitempty"`
}

type Synthesis struct {
	Inputs     []string          `json:"inputs,omitempty"`
	Outputs    []string          `json:"outputs,omitempty"`
	Exceptions []string          `json:"exceptions,omitempty"`
	Steps      []SynthesizedStep `json:"steps"`
}

type DiscoverRequest struct {
	ProcedureID       string            `json:"procedure_id"`
	DomainRef         string            `json:"domain_ref"`
	Name              string            `json:"name"`
	Version           string            `json:"version,omitempty"`
	Context           map[string]string `json:"context,omitempty"`
	Sources           []SourceMaterial  `json:"sources"`
	MinPatternSources int               `json:"min_pattern_sources,omitempty"`
}

type Diagnostic struct {
	Severity Severity `json:"severity"`
	Code     string   `json:"code"`
	Message  string   `json:"message"`
	SourceID string   `json:"source_id,omitempty"`
	StepID   string   `json:"step_id,omitempty"`
}

type GovernanceState struct {
	Mode   string `json:"mode"`
	Status string `json:"status"`
}

type ProcedureCandidate struct {
	ID               string            `json:"id"`
	DomainRef        string            `json:"domain_ref"`
	Name             string            `json:"name"`
	Version          string            `json:"version"`
	Inputs           []string          `json:"inputs,omitempty"`
	Outputs          []string          `json:"outputs,omitempty"`
	Exceptions       []string          `json:"exceptions,omitempty"`
	Steps            []SynthesizedStep `json:"steps"`
	Evidence         []EvidenceRef     `json:"evidence"`
	EvidenceCoverage float64           `json:"evidence_coverage"`
	SourceCount      int               `json:"source_count"`
	ReadyForReview   bool              `json:"ready_for_review"`
	Diagnostics      []Diagnostic      `json:"diagnostics,omitempty"`
	Governance       GovernanceState   `json:"governance"`
	CreatedAt        time.Time         `json:"created_at"`
}

type ReviewDecision struct {
	Decision        string   `json:"decision"`
	Reviewer        string   `json:"reviewer"`
	Comment         string   `json:"comment,omitempty"`
	ApprovedStepIDs []string `json:"approved_step_ids,omitempty"`
}

// ProcedureDefinition is still a draft after confirmation. The caller must
// submit it through ChangeProposal/DomainRelease governance to publish it.
type ProcedureDefinition struct {
	ID         string            `json:"id" yaml:"id"`
	DomainRef  string            `json:"domain_ref" yaml:"domain_ref"`
	Name       string            `json:"name" yaml:"name"`
	Version    string            `json:"version" yaml:"version"`
	Status     string            `json:"status" yaml:"status"`
	Inputs     []string          `json:"inputs,omitempty" yaml:"inputs,omitempty"`
	Outputs    []string          `json:"outputs,omitempty" yaml:"outputs,omitempty"`
	Exceptions []string          `json:"exceptions,omitempty" yaml:"exceptions,omitempty"`
	Steps      []SynthesizedStep `json:"steps" yaml:"steps"`
	Evidence   []EvidenceRef     `json:"evidence" yaml:"evidence"`
	ReviewedBy string            `json:"reviewed_by" yaml:"reviewed_by"`
	ReviewedAt time.Time         `json:"reviewed_at" yaml:"reviewed_at"`
	ReviewNote string            `json:"review_note,omitempty" yaml:"review_note,omitempty"`
}

type ExtractionContext struct {
	ProcedureName string            `json:"procedure_name"`
	DomainRef     string            `json:"domain_ref"`
	Context       map[string]string `json:"context,omitempty"`
}

type EvidenceExtractor interface {
	Extract(ctx context.Context, source SourceMaterial, extractionContext ExtractionContext) (SourceExtraction, error)
}

type ProcedureSynthesizer interface {
	Synthesize(ctx context.Context, input SynthesisInput) (Synthesis, error)
}
