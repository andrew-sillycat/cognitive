package refinement

import "time"

type Stage string

const (
	StageDraft             Stage = "draft"
	StagePlanned           Stage = "planned"
	StageOntologyReviewing Stage = "ontology_reviewing"
	StageOntologyApproved  Stage = "ontology_approved"
	StageOntologyApplied   Stage = "ontology_applied"
	StageDataResolving     Stage = "data_resolving"
	StageBlocked           Stage = "blocked"
	StageRejected          Stage = "rejected"
	StageClosed            Stage = "closed"
)

type CollectionTaskStatus string

const (
	CollectionReady     CollectionTaskStatus = "ready"
	CollectionRunning   CollectionTaskStatus = "running"
	CollectionSucceeded CollectionTaskStatus = "succeeded"
	CollectionFailed    CollectionTaskStatus = "failed"
)

type ReviewTaskStatus string

const (
	ReviewPending  ReviewTaskStatus = "pending"
	ReviewApproved ReviewTaskStatus = "approved"
	ReviewRejected ReviewTaskStatus = "rejected"
)

type DataResolutionStatus string

const (
	DataNotRequired DataResolutionStatus = "not_required"
	DataPending     DataResolutionStatus = "pending"
	DataIncomplete  DataResolutionStatus = "incomplete"
	DataVerified    DataResolutionStatus = "verified"
)

type DraftSource struct {
	Type  string `json:"type"`
	ID    string `json:"id"`
	Title string `json:"title"`
}

type Draft struct {
	ID          string      `json:"id"`
	EntityType  string      `json:"entityType"`
	Field       string      `json:"field"`
	FieldType   string      `json:"fieldType"`
	Description string      `json:"description"`
	Reason      string      `json:"reason"`
	Source      DraftSource `json:"source"`
	CreatedBy   string      `json:"createdBy"`
	CreatedAt   time.Time   `json:"createdAt"`
}

type Plan struct {
	ID                 string    `json:"id"`
	FlowID             string    `json:"flowId"`
	DraftID            string    `json:"draftId"`
	Risk               string    `json:"risk"`
	AffectedEntityType string    `json:"affectedEntityType"`
	AffectedField      string    `json:"affectedField"`
	AffectedQueries    []string  `json:"affectedQueries"`
	RequiresCollection bool      `json:"requiresCollection"`
	CreatedAt          time.Time `json:"createdAt"`
}

type OntologyReview struct {
	ID           string           `json:"id"`
	FlowID       string           `json:"flowId"`
	Status       ReviewTaskStatus `json:"status"`
	ReviewerRole string           `json:"reviewerRole"`
	VerdictBy    string           `json:"verdictBy,omitempty"`
	Reason       string           `json:"reason,omitempty"`
	CreatedAt    time.Time        `json:"createdAt"`
	ReviewedAt   *time.Time       `json:"reviewedAt,omitempty"`
}

type CollectionTask struct {
	ID              string               `json:"id"`
	FlowID          string               `json:"flowId"`
	AppliedChangeID string               `json:"appliedChangeId"`
	EntityType      string               `json:"entityType"`
	Field           string               `json:"field"`
	Status          CollectionTaskStatus `json:"status"`
	Attempt         int                  `json:"attempt"`
	LastError       string               `json:"lastError,omitempty"`
	CreatedAt       time.Time            `json:"createdAt"`
	UpdatedAt       time.Time            `json:"updatedAt"`
}

type DataReview struct {
	ID               string           `json:"id"`
	FlowID           string           `json:"flowId"`
	CollectionTaskID string           `json:"collectionTaskId"`
	AppliedChangeID  string           `json:"appliedChangeId"`
	EntityID         string           `json:"entityId"`
	Status           ReviewTaskStatus `json:"status"`
	ReviewerRole     string           `json:"reviewerRole"`
	VerdictBy        string           `json:"verdictBy,omitempty"`
	Reason           string           `json:"reason,omitempty"`
	CreatedAt        time.Time        `json:"createdAt"`
	ReviewedAt       *time.Time       `json:"reviewedAt,omitempty"`
}

type Transition struct {
	ID     string    `json:"id"`
	FlowID string    `json:"flowId"`
	Action string    `json:"action"`
	From   Stage     `json:"from"`
	To     Stage     `json:"to"`
	Actor  string    `json:"actor"`
	Reason string    `json:"reason"`
	At     time.Time `json:"at"`
}

type Flow struct {
	ID              string               `json:"id"`
	Stage           Stage                `json:"stage"`
	Draft           Draft                `json:"draft"`
	Plan            *Plan                `json:"plan,omitempty"`
	OntologyReviews []OntologyReview     `json:"ontologyReviews,omitempty"`
	AppliedChangeID string               `json:"appliedChangeId,omitempty"`
	CollectionTasks []CollectionTask     `json:"collectionTasks,omitempty"`
	DataReviews     []DataReview         `json:"dataReviews,omitempty"`
	DataResolution  DataResolutionStatus `json:"dataResolution"`
	Transitions     []Transition         `json:"transitions,omitempty"`
	CreatedBy       string               `json:"createdBy"`
	CreatedAt       time.Time            `json:"createdAt"`
	UpdatedAt       time.Time            `json:"updatedAt"`
}
