package reasoning

import (
	"fmt"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
)

type Goal string

const (
	GoalPropertyLookup   Goal = "property_lookup"
	GoalLookup           Goal = "lookup"
	GoalList             Goal = "list"
	GoalRelationLookup   Goal = "relation_lookup"
	GoalTraverse         Goal = "traverse"
	GoalEligibilityCheck Goal = "eligibility_check"
	GoalCompare          Goal = "compare"
)

type StepType string

const (
	StepOAGQuery       StepType = "oag_query"
	StepRuleEval       StepType = "rule_eval"
	StepCompose        StepType = "compose"
	StepAnswerAssembly StepType = "answer_assembly"
	StepGapSignal      StepType = "gap_signal"
	StepSkillExec      StepType = "skill_exec"
)

type RuleStatus string

const (
	RuleStatusMatched       RuleStatus = "matched"
	RuleStatusSkipped       RuleStatus = "skipped"
	RuleStatusNeedsEvidence RuleStatus = "needs_evidence"
)

type ReasoningIntent struct {
	IntentID        string          `json:"intent_id"`
	UserQuery       string          `json:"user_query"`
	Domain          string          `json:"domain,omitempty"`
	Goal            Goal            `json:"goal"`
	TargetObjects   []TargetObject  `json:"target_objects,omitempty"`
	RequestedOutput RequestedOutput `json:"requested_output"`
	Constraints     map[string]any  `json:"constraints,omitempty"`
	Confidence      float64         `json:"confidence"`
	UnresolvedSlots []string        `json:"unresolved_slots,omitempty"`
	MetaConcept     string          `json:"meta_concept,omitempty"` // 系统元本体概念
	MetaRoute       string          `json:"meta_route,omitempty"`   // meta 短路路由
}

type TargetObject struct {
	EntityType  string         `json:"entity_type"`
	ObjectID    string         `json:"object_id,omitempty"`
	Constraints map[string]any `json:"constraints,omitempty"`
}

type RequestedOutput struct {
	Format string   `json:"format,omitempty"`
	Fields []string `json:"fields,omitempty"`
}

type ReasoningPlan struct {
	PlanID        string             `json:"plan_id"`
	IntentID      string             `json:"intent_id"`
	OntologyQuery *OntologyQueryPlan `json:"ontology_query,omitempty"`
	Steps         []ReasoningStep    `json:"steps"`
}

type ReasoningStep struct {
	StepID    string           `json:"step_id"`
	Type      StepType         `json:"type"`
	DependsOn []string         `json:"depends_on,omitempty"`
	OAGQuery  oag.QueryRequest `json:"oag_query,omitempty"`
	RuleID    string           `json:"rule_id,omitempty"`
}

func (s ReasoningStep) Validate() error {
	switch s.Type {
	case StepOAGQuery, StepRuleEval, StepCompose, StepAnswerAssembly, StepGapSignal, StepSkillExec:
		return nil
	default:
		return fmt.Errorf("illegal reasoning step type: %s", s.Type)
	}
}

type RuleEvaluation struct {
	RuleID     string         `json:"rule_id"`
	Status     RuleStatus     `json:"status"`
	Output     map[string]any `json:"output,omitempty"`
	Confidence float64        `json:"confidence,omitempty"`
	Reason     string         `json:"reason,omitempty"`
	InputRefs  []string       `json:"input_refs,omitempty"`
}

type ReasoningAnswer struct {
	Answer      string           `json:"answer"`
	Conclusion  map[string]any   `json:"conclusion"`
	Citations   []AnswerCitation `json:"citations,omitempty"`
	Warnings    []string         `json:"warnings,omitempty"`
	NextActions []ActionRequest  `json:"next_actions,omitempty"`
}

type AnswerCitation struct {
	CitationID    string `json:"citation_id"`
	ClaimPath     string `json:"claim_path"`
	QueryID       string `json:"query_id,omitempty"`
	ObjectID      string `json:"object_id,omitempty"`
	RelationID    string `json:"relation_id,omitempty"`
	EvidenceRef   string `json:"evidence_ref,omitempty"`
	ProvenanceRef string `json:"provenance_ref,omitempty"`
	Usage         string `json:"usage"`
}

type ActionRequest struct {
	Type  string `json:"type"`
	Label string `json:"label"`
}

type GapSignal struct {
	GapID             string              `json:"gap_id"`
	GapType           string              `json:"gap_type"`
	IntentID          string              `json:"intent_id"`
	PlanID            string              `json:"plan_id"`
	Missing           map[string]any      `json:"missing"`
	EvidenceOfAbsence []EvidenceOfAbsence `json:"evidence_of_absence"`
	Reason            string              `json:"reason"`
	SuggestedAction   ActionRequest       `json:"suggested_action"`
}

type EvidenceOfAbsence struct {
	QueryID     string         `json:"query_id"`
	QueryType   string         `json:"query_type"`
	Filters     map[string]any `json:"filters,omitempty"`
	ResultCount int            `json:"result_count"`
}

type ReasoningTrace struct {
	TraceID         string           `json:"trace_id"`
	UserQuery       string           `json:"user_query"`
	Intent          ReasoningIntent  `json:"intent"`
	Plan            ReasoningPlan    `json:"plan"`
	OAGQueries      []OAGQueryTrace  `json:"oag_queries,omitempty"`
	RuleEvaluations []RuleEvaluation `json:"rule_evaluations,omitempty"`
	GapSignals      []GapSignal      `json:"gap_signals,omitempty"`
	AnswerID        string           `json:"answer_id"`
	CreatedAt       time.Time        `json:"created_at"`
}

type OAGQueryTrace struct {
	QueryID     string   `json:"query_id"`
	QueryType   string   `json:"query_type"`
	ResultRefs  []string `json:"result_refs,omitempty"`
	ResultCount int      `json:"result_count"`
}

type AskResult struct {
	Answer ReasoningAnswer `json:"answer"`
	Trace  ReasoningTrace  `json:"trace"`
}
