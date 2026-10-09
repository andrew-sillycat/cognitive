package schema

// CandidateChangeSet is the reviewable boundary for AI or human model edits.
// A candidate never mutates a published OntologyModel directly.
type CandidateChangeSet struct {
	ID                  string   `yaml:"id" json:"id"`
	BaseRelease         string   `yaml:"base_release" json:"base_release"`
	ProposedChanges     []string `yaml:"proposed_changes,omitempty" json:"proposed_changes,omitempty"`
	SourceRefs          []string `yaml:"source_refs,omitempty" json:"source_refs,omitempty"`
	Confidence          *float64 `yaml:"confidence,omitempty" json:"confidence,omitempty"`
	UnresolvedQuestions []string `yaml:"unresolved_questions,omitempty" json:"unresolved_questions,omitempty"`
	ImpactRefs          []string `yaml:"impact_refs,omitempty" json:"impact_refs,omitempty"`
	Status              string   `yaml:"status" json:"status"`
}

type SemanticDiff struct {
	ID                string   `yaml:"id" json:"id"`
	BaseRevision      string   `yaml:"base_revision" json:"base_revision"`
	TargetRevision    string   `yaml:"target_revision" json:"target_revision"`
	Added             []string `yaml:"added,omitempty" json:"added,omitempty"`
	Removed           []string `yaml:"removed,omitempty" json:"removed,omitempty"`
	Changed           []string `yaml:"changed,omitempty" json:"changed,omitempty"`
	AffectedJourneys  []string `yaml:"affected_journeys,omitempty" json:"affected_journeys,omitempty"`
	AffectedAnalyses  []string `yaml:"affected_analysis_specs,omitempty" json:"affected_analysis_specs,omitempty"`
	AffectedResources []string `yaml:"affected_resources,omitempty" json:"affected_resources,omitempty"`
	AffectedReleases  []string `yaml:"affected_releases,omitempty" json:"affected_releases,omitempty"`
}

type ReviewRecord struct {
	ID           string        `yaml:"id" json:"id"`
	Reviewer     string        `yaml:"reviewer" json:"reviewer"`
	Decision     string        `yaml:"decision" json:"decision"`
	Comments     []string      `yaml:"comments,omitempty" json:"comments,omitempty"`
	RiskLevel    string        `yaml:"risk_level,omitempty" json:"risk_level,omitempty"`
	EvidenceRefs []EvidenceRef `yaml:"evidence_refs,omitempty" json:"evidence_refs,omitempty"`
	DecidedAt    string        `yaml:"decided_at,omitempty" json:"decided_at,omitempty"`
}

type CommitRecord struct {
	ID                string   `yaml:"id" json:"id"`
	ParentRevision    string   `yaml:"parent_revision,omitempty" json:"parent_revision,omitempty"`
	Author            string   `yaml:"author" json:"author"`
	ChangeSetRef      string   `yaml:"change_set_ref" json:"change_set_ref"`
	ValidationSummary string   `yaml:"validation_summary,omitempty" json:"validation_summary,omitempty"`
	EvaluationSummary string   `yaml:"evaluation_summary,omitempty" json:"evaluation_summary,omitempty"`
	ReviewRefs        []string `yaml:"review_refs,omitempty" json:"review_refs,omitempty"`
	ContentDigest     string   `yaml:"content_digest" json:"content_digest"`
}

type ReleaseRecord struct {
	ID                 string   `yaml:"id" json:"id"`
	CommitRef          string   `yaml:"commit_ref" json:"commit_ref"`
	OntologyRevision   string   `yaml:"ontology_revision" json:"ontology_revision"`
	PolicyRevision     string   `yaml:"policy_revision" json:"policy_revision"`
	LogicRevision      string   `yaml:"logic_revision" json:"logic_revision"`
	JourneyRevision    string   `yaml:"journey_revision" json:"journey_revision"`
	AnalysisRevision   string   `yaml:"analysis_revision" json:"analysis_revision"`
	WorkflowRefs       []string `yaml:"workflow_refs,omitempty" json:"workflow_refs,omitempty"`
	ContentDigest      string   `yaml:"content_digest" json:"content_digest"`
	ReleaseManifestRef string   `yaml:"release_manifest_ref" json:"release_manifest_ref"`
}

// EvaluationSuite is the acceptance contract a definition must pass before
// release. Journeys and solution assets reference suites by id; the suite
// itself owns datasets, cases, metrics and pass thresholds.
type EvaluationSuite struct {
	DefinitionEnvelope `yaml:",inline" json:",inline"`
	DatasetRefs        []string            `yaml:"dataset_refs,omitempty" json:"dataset_refs,omitempty"`
	EvalCases          []EvaluationCase    `yaml:"eval_cases,omitempty" json:"eval_cases,omitempty"`
	Metrics            []string            `yaml:"metrics,omitempty" json:"metrics,omitempty"`
	PassThresholds     []PassThreshold     `yaml:"pass_thresholds,omitempty" json:"pass_thresholds,omitempty"`
	ReplayPolicy       string              `yaml:"replay_policy,omitempty" json:"replay_policy,omitempty"`
}

// EvaluationCase is one scenario a suite replays against the definition.
type EvaluationCase struct {
	ID          string   `yaml:"id" json:"id"`
	Name        string   `yaml:"name,omitempty" json:"name,omitempty"`
	Given       []string `yaml:"given,omitempty" json:"given,omitempty"`
	Expect      []string `yaml:"expect,omitempty" json:"expect,omitempty"`
	EvidenceRefs []string `yaml:"evidence_refs,omitempty" json:"evidence_refs,omitempty"`
}

// PassThreshold binds one metric to the minimum value the suite accepts.
type PassThreshold struct {
	Metric   string  `yaml:"metric" json:"metric"`
	Operator string  `yaml:"operator,omitempty" json:"operator,omitempty"` // >= / <= / ==
	Value    float64 `yaml:"value" json:"value"`
}
