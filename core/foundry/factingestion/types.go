package factingestion

import (
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
)

type CandidateState string

const (
	CandidateStateReceived    CandidateState = "received"
	CandidateStateValidated   CandidateState = "validated"
	CandidateStateGated       CandidateState = "gated"
	CandidateStateAccepted    CandidateState = "accepted"
	CandidateStateNeedsReview CandidateState = "needs_review"
	CandidateStateRejected    CandidateState = "rejected"
	CandidateStateSuperseded  CandidateState = "superseded"
)

type CandidateType string

const (
	CandidateTypeEntity   CandidateType = "entity"
	CandidateTypeRelation CandidateType = "relation"
)

type DecisionMethod string

const (
	DecisionMethodTrustGate            DecisionMethod = "trust_gate"
	DecisionMethodEvaluationSkillMerge DecisionMethod = "evaluation_skill_merge"
	DecisionMethodReviewDecision       DecisionMethod = "review_decision"
	DecisionMethodDuplicateSkip        DecisionMethod = "duplicate_skip"
)

type TrustGateDecision string

const (
	TrustGateDecisionAccepted    TrustGateDecision = "accepted"
	TrustGateDecisionNeedsReview TrustGateDecision = "needs_review"
	TrustGateDecisionRejected    TrustGateDecision = "rejected"
)

type FieldMergeStrategy string

const (
	FieldMergeCanonical   FieldMergeStrategy = "canonical"
	FieldMergeObservation FieldMergeStrategy = "observation"
)

type FieldPolicy struct {
	MergeStrategy   FieldMergeStrategy
	MaxObservations int
}

type FieldObservation struct {
	EntityID      string
	EntityType    string
	FieldPath     string
	Value         any
	SourceID      string
	RawItemID     string
	EvidenceScore float64
	TrustScore    float64
	CollectedAt   time.Time
	CreatedAt     time.Time
}

type CandidateLedgerEntry struct {
	HandoffID          string
	RunID              string
	TaskID             string
	CandidateID        string
	CandidateType      CandidateType
	EntityType         string
	RelationType       string
	RawItemID          string
	CandidateState     CandidateState
	DecisionMethod     DecisionMethod
	DecisionReason     string
	EvidenceScore      float64
	TrustScore         float64
	EntityID           string
	RelationInstanceID string
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type EvaluationTrace struct {
	TraceID           string
	HandoffID         string
	RunID             string
	CandidateID       string
	EvidenceScore     float64
	EvaluationResult  EvaluationResult
	TrustGateDecision TrustGateDecision
	TrustScore        float64
	EntityID          string
	RelationID        string
	FinalState        CandidateState
	Reason            string
	CreatedAt         time.Time
}

type RelationInstance struct {
	InstanceID     string
	RelationType   string
	FromEntityID   string
	ToEntityID     string
	Props          map[string]any
	LifecycleState registry.LifecycleState
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type ReviewTask struct {
	TaskID        string
	HandoffID     string
	RunID         string
	CandidateID   string
	CandidateType CandidateType
	EntityID      string
	RelationID    string
	Reason        string
	Priority      string
	CreatedAt     time.Time
}
