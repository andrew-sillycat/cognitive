package changeflow

import "time"

type ChangeFlowStatus string

const (
	StatusDraftCreated                  ChangeFlowStatus = "draft_created"
	StatusPlanning                      ChangeFlowStatus = "planning"
	StatusPlanReady                     ChangeFlowStatus = "plan_ready"
	StatusOntologyReviewPending         ChangeFlowStatus = "ontology_review_pending"
	StatusOntologyReviewRejected        ChangeFlowStatus = "ontology_review_rejected"
	StatusOntologyReviewApproved        ChangeFlowStatus = "ontology_review_approved"
	StatusOntologyApplying              ChangeFlowStatus = "ontology_applying"
	StatusOntologyApplyFailed           ChangeFlowStatus = "ontology_apply_failed"
	StatusOntologyApplied               ChangeFlowStatus = "ontology_applied"
	StatusCollectionPlanning            ChangeFlowStatus = "collection_planning"
	StatusCollectionReady               ChangeFlowStatus = "collection_ready"
	StatusCollectionRunning             ChangeFlowStatus = "collection_running"
	StatusCollectionSucceeded           ChangeFlowStatus = "collection_succeeded"
	StatusCollectionFailed              ChangeFlowStatus = "collection_failed"
	StatusOntologyAppliedDataIncomplete ChangeFlowStatus = "ontology_applied_data_incomplete"
	StatusDataReviewPending             ChangeFlowStatus = "data_review_pending"
	StatusDataVerified                  ChangeFlowStatus = "data_verified"
	StatusDataRejected                  ChangeFlowStatus = "data_rejected"
	StatusClosed                        ChangeFlowStatus = "closed"
)

type ChangeFlowEvent string

const (
	EventCreateDraft              ChangeFlowEvent = "create_draft"
	EventGeneratePlan             ChangeFlowEvent = "generate_plan"
	EventPlanGenerated            ChangeFlowEvent = "plan_generated"
	EventPlanFailed               ChangeFlowEvent = "plan_failed"
	EventSubmitOntologyReview     ChangeFlowEvent = "submit_ontology_review"
	EventApproveOntologyChange    ChangeFlowEvent = "approve_ontology_change"
	EventRejectOntologyChange     ChangeFlowEvent = "reject_ontology_change"
	EventReviseDraft              ChangeFlowEvent = "revise_draft"
	EventApplyOntologyChange      ChangeFlowEvent = "apply_ontology_change"
	EventOntologyChangeApplied    ChangeFlowEvent = "ontology_change_applied"
	EventApplyFailed              ChangeFlowEvent = "apply_failed"
	EventRevisePlan               ChangeFlowEvent = "revise_plan"
	EventGenerateCollectionTasks  ChangeFlowEvent = "generate_collection_tasks"
	EventCollectionTasksGenerated ChangeFlowEvent = "collection_tasks_generated"
	EventStartCollection          ChangeFlowEvent = "start_collection"
	EventCollectionSucceeded      ChangeFlowEvent = "collection_succeeded"
	EventCollectionFailed         ChangeFlowEvent = "collection_failed"
	EventRetryCollection          ChangeFlowEvent = "retry_collection"
	EventReviseCollectionPlan     ChangeFlowEvent = "revise_collection_plan"
	EventMarkDataIncomplete       ChangeFlowEvent = "mark_data_incomplete"
	EventCreateDataReviewTasks    ChangeFlowEvent = "create_data_review_tasks"
	EventAutoVerifyData           ChangeFlowEvent = "auto_verify_data"
	EventApproveOrCorrectData     ChangeFlowEvent = "approve_or_correct_data"
	EventRejectData               ChangeFlowEvent = "reject_data"
	EventReviseAndRetryCollection ChangeFlowEvent = "revise_and_retry_collection"
	EventCloseFlow                ChangeFlowEvent = "close_flow"
	EventCloseWithKnownGap        ChangeFlowEvent = "close_with_known_gap"
)

type DraftChangeKind string

const (
	DraftAddProperty    DraftChangeKind = "add_property"
	DraftModifyProperty DraftChangeKind = "modify_property"
	DraftAddRelation    DraftChangeKind = "add_relation"
)

type RiskLevel string

const (
	RiskLow    RiskLevel = "low"
	RiskMedium RiskLevel = "medium"
	RiskHigh   RiskLevel = "high"
)

type OntologyReviewStatus string

const (
	OntologyReviewPending  OntologyReviewStatus = "pending"
	OntologyReviewApproved OntologyReviewStatus = "approved"
	OntologyReviewRejected OntologyReviewStatus = "rejected"
)

type ReviewVerdict string

const (
	VerdictApproved  ReviewVerdict = "approved"
	VerdictRejected  ReviewVerdict = "rejected"
	VerdictCorrected ReviewVerdict = "corrected"
)

type CollectionTaskStatus string

const (
	CollectionTaskReady     CollectionTaskStatus = "ready"
	CollectionTaskRunning   CollectionTaskStatus = "running"
	CollectionTaskSucceeded CollectionTaskStatus = "succeeded"
	CollectionTaskFailed    CollectionTaskStatus = "failed"
)

type DataReviewStatus string

const (
	DataReviewPending  DataReviewStatus = "pending"
	DataReviewVerified DataReviewStatus = "verified"
	DataReviewRejected DataReviewStatus = "rejected"
)

type DraftSourceContext struct {
	Type  string `json:"type"`
	ID    string `json:"id"`
	Title string `json:"title"`
}

type OntologyChangeDraft struct {
	ID          string             `json:"id"`
	Kind        DraftChangeKind    `json:"kind"`
	EntityType  string             `json:"entityType"`
	Field       string             `json:"field"`
	FieldType   string             `json:"fieldType"`
	Description string             `json:"description"`
	Reason      string             `json:"reason"`
	Source      DraftSourceContext `json:"source"`
	CreatedBy   string             `json:"createdBy"`
	CreatedAt   time.Time          `json:"createdAt"`
}

type OntologyDiff struct {
	Kind        DraftChangeKind `json:"kind"`
	EntityType  string          `json:"entityType"`
	Field       string          `json:"field"`
	FieldType   string          `json:"fieldType"`
	Description string          `json:"description"`
}

type ImpactAnalysis struct {
	AffectedEntityTypes []string `json:"affectedEntityTypes"`
	AffectedQueries     []string `json:"affectedQueries"`
	RequiresCollection  bool     `json:"requiresCollection"`
	Notes               []string `json:"notes"`
}

type CollectionSuggestion struct {
	EntityType string `json:"entityType"`
	Field      string `json:"field"`
	Source     string `json:"source"`
	Schedule   string `json:"schedule"`
	Reason     string `json:"reason"`
}

type ChangePlan struct {
	ID                    string                 `json:"id"`
	FlowID                string                 `json:"flowId"`
	DraftID               string                 `json:"draftId"`
	Diff                  OntologyDiff           `json:"diff"`
	Impact                ImpactAnalysis         `json:"impact"`
	Risk                  RiskLevel              `json:"risk"`
	CollectionSuggestions []CollectionSuggestion `json:"collectionSuggestions"`
	CreatedAt             time.Time              `json:"createdAt"`
}

type OntologyReviewTask struct {
	ID           string               `json:"id"`
	FlowID       string               `json:"flowId"`
	PlanID       string               `json:"planId"`
	Status       OntologyReviewStatus `json:"status"`
	ReviewerRole string               `json:"reviewerRole"`
	Verdict      ReviewVerdict        `json:"verdict"`
	Reason       string               `json:"reason"`
	ReviewedBy   string               `json:"reviewedBy"`
	ReviewedAt   *time.Time           `json:"reviewedAt"`
	CreatedAt    time.Time            `json:"createdAt"`
}

type CollectionTask struct {
	ID              string               `json:"id"`
	FlowID          string               `json:"flowId"`
	AppliedChangeID string               `json:"appliedChangeId"`
	EntityType      string               `json:"entityType"`
	Field           string               `json:"field"`
	Source          string               `json:"source"`
	Status          CollectionTaskStatus `json:"status"`
	Attempt         int                  `json:"attempt"`
	LastError       string               `json:"lastError"`
	CreatedAt       time.Time            `json:"createdAt"`
	UpdatedAt       time.Time            `json:"updatedAt"`
}

type DataReviewTask struct {
	ID               string           `json:"id"`
	FlowID           string           `json:"flowId"`
	CollectionTaskID string           `json:"collectionTaskId"`
	AppliedChangeID  string           `json:"appliedChangeId"`
	EntityID         string           `json:"entityId"`
	EntityType       string           `json:"entityType"`
	Status           DataReviewStatus `json:"status"`
	Verdict          ReviewVerdict    `json:"verdict"`
	ReviewerRole     string           `json:"reviewerRole"`
	ReviewedBy       string           `json:"reviewedBy"`
	ReviewedAt       *time.Time       `json:"reviewedAt"`
	CreatedAt        time.Time        `json:"createdAt"`
}

type StateTransition struct {
	ID       string           `json:"id"`
	FlowID   string           `json:"flowId"`
	Event    ChangeFlowEvent  `json:"event"`
	From     ChangeFlowStatus `json:"from"`
	To       ChangeFlowStatus `json:"to"`
	Actor    string           `json:"actor"`
	Reason   string           `json:"reason"`
	At       time.Time        `json:"at"`
	Metadata map[string]any   `json:"metadata"`
}

type OntologyChangeFlow struct {
	ID              string               `json:"id"`
	Status          ChangeFlowStatus     `json:"status"`
	Draft           OntologyChangeDraft  `json:"draft"`
	Plan            *ChangePlan          `json:"plan,omitempty"`
	OntologyReviews []OntologyReviewTask `json:"ontologyReviews,omitempty"`
	AppliedChangeID string               `json:"appliedChangeId"`
	CollectionTasks []CollectionTask     `json:"collectionTasks,omitempty"`
	DataReviews     []DataReviewTask     `json:"dataReviews,omitempty"`
	Transitions     []StateTransition    `json:"transitions,omitempty"`
	CreatedBy       string               `json:"createdBy"`
	CreatedAt       time.Time            `json:"createdAt"`
	UpdatedAt       time.Time            `json:"updatedAt"`
}
