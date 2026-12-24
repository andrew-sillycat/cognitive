package graphreasoning

import (
	"context"
	"errors"
	"github.com/andrew-sillycat/cognitive/core/ontology/derivation"
	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/scenario"

	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/objectset"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

var ErrConflict = errors.New("子图实例已变更，请刷新后重试")

type Scope = objectset.Scope

// Evaluator bridges foundry/graphreasoning to AIP Function & Rule Logic runtimes
// without introducing a foundry -> aip dependency.
type Evaluator interface {
	EvaluateFunction(ctx context.Context, namespace string, def functions.Definition, inputs map[string]any) (map[string]any, error)
	EvaluateRule(ctx context.Context, namespace, ruleID, version, actor string, inputs map[string]any) (bool, error)
}

type Overview struct {
	Domain           string                        `json:"domain"`
	DomainLabel      string                        `json:"domainLabel"`
	ModelVersion     string                        `json:"modelVersion"`
	Base             string                        `json:"base"`
	Sample           bool                          `json:"sample"`
	CanWriteSets     bool                          `json:"canWriteSets"`
	CanWriteGraphs   bool                          `json:"canWriteGraphs"`
	EntityTypes      []EntityTypeMeta              `json:"entityTypes"`
	RelationTypes    []RelationTypeMeta            `json:"relationTypes"`
	ReasoningPresets []schema.GraphReasoningPreset `json:"reasoningPresets"`
	Skeleton         OntologySkeleton              `json:"skeleton"`
	ObjectSets       []objectset.Asset             `json:"objectSets"`
	Graphs           []GraphInstance               `json:"graphs"`
	SeedNodes        []Node                        `json:"seedNodes"`
	InitialGraph     Subgraph                      `json:"initialGraph"`
}

type EntityTypeMeta struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

type RelationTypeMeta struct {
	Key          string   `json:"key"`
	Label        string   `json:"label"`
	SourceTypes  []string `json:"sourceTypes"`
	TargetTypes  []string `json:"targetTypes"`
	Count        int      `json:"count"`
	WeightFields []string `json:"weightFields"`
}

type SkeletonPropertyMeta struct {
	Key      string   `json:"key"`
	Label    string   `json:"label"`
	Type     string   `json:"type"`
	Required bool     `json:"required"`
	Numeric  bool     `json:"numeric"`
	Identity bool     `json:"identity"`
	Enum     []string `json:"enum"`
}

type SkeletonFunctionMeta struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Version    string   `json:"version"`
	Mode       string   `json:"mode"`
	Inputs     []string `json:"inputs"`
	Output     string   `json:"output"`
	OutputType string   `json:"outputType"`
	Formula    string   `json:"formula"`
}

type SkeletonRuleMeta struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Version         string   `json:"version"`
	Status          string   `json:"status"` // "active" | "draft"
	HostObject      string   `json:"hostObject"`
	JoinedRelations []string `json:"joinedRelations"`
	Inputs          []string `json:"inputs"`
	Severity        string   `json:"severity"`
	ActionRef       string   `json:"actionRef"`
	Expression      string   `json:"expression"`
}

type SkeletonActionParamMeta struct {
	Name     string `json:"name"`
	Label    string `json:"label"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
	Source   string `json:"source,omitempty"`
}

type SkeletonActionMeta struct {
	ID               string                    `json:"id"`
	Label            string                    `json:"label"`
	Description      string                    `json:"description"`
	TargetEntity     string                    `json:"targetEntity"`
	RequiresApproval bool                      `json:"requiresApproval"`
	Preconditions    []string                  `json:"preconditions"`
	Parameters       []SkeletonActionParamMeta `json:"parameters"`
	SceneViewID      string                    `json:"sceneViewId,omitempty"`
}

type SkeletonInterfaceMeta struct {
	Name             string                 `json:"name"`
	Label            string                 `json:"label"`
	Description      string                 `json:"description"`
	Implementers     []string               `json:"implementers"`
	SharedProperties []SkeletonPropertyMeta `json:"sharedProperties"`
	Count            int                    `json:"count"`
}

type SkeletonEntityType struct {
	Key            string                 `json:"key"`
	Label          string                 `json:"label"`
	Description    string                 `json:"description"`
	Count          int                    `json:"count"`
	IdentityFields []string               `json:"identityFields"`
	Interfaces     []string               `json:"interfaces"`
	Properties     []SkeletonPropertyMeta `json:"properties"`
	BoundFunctions []string               `json:"boundFunctions"`
	BoundRules     []string               `json:"boundRules"`
	BoundActions   []string               `json:"boundActions"`
	SceneViewID    string                 `json:"sceneViewId,omitempty"`
}

type SkeletonRelationType struct {
	Key          string                 `json:"key"`
	Label        string                 `json:"label"`
	Description  string                 `json:"description"`
	SourceTypes  []string               `json:"sourceTypes"`
	TargetTypes  []string               `json:"targetTypes"`
	Cardinality  string                 `json:"cardinality"`
	ForwardLabel string                 `json:"forwardLabel"`
	ReverseLabel string                 `json:"reverseLabel"`
	HumanOnly    bool                   `json:"humanOnly"`
	Count        int                    `json:"count"`
	WeightFields []string               `json:"weightFields"`
	Properties   []SkeletonPropertyMeta `json:"properties"`
}

type OntologySkeleton struct {
	EntityTypes []SkeletonEntityType    `json:"entityTypes"`
	Interfaces  []SkeletonInterfaceMeta `json:"interfaces"`
	Relations   []SkeletonRelationType  `json:"relations"`
	Functions   []SkeletonFunctionMeta  `json:"functions"`
	Rules       []SkeletonRuleMeta      `json:"rules"`
	Actions     []SkeletonActionMeta    `json:"actions"`
}

type NodeInterfaceProjection struct {
	Interface string         `json:"interface"`
	Label     string         `json:"label"`
	Values    map[string]any `json:"values"`
}

type NodeFunctionMetric struct {
	basis      inputBasis
	version    string
	FunctionID string         `json:"functionId"`
	Name       string         `json:"name"`
	OutputKey  string         `json:"outputKey"`
	OutputType string         `json:"outputType"`
	State      string         `json:"state"` // "computed" | "missing_evidence"
	Value      any            `json:"value,omitempty"`
	Display    string         `json:"display"`
	Formula    string         `json:"formula"`
	Inputs     map[string]any `json:"inputs"`
}

type NodeRuleVerdict struct {
	basis      inputBasis
	RuleID     string         `json:"ruleId"`
	Name       string         `json:"name"`
	Version    string         `json:"version"`
	State      string         `json:"state"` // "violation" | "pass" | "missing_evidence" | "inactive_draft"
	Severity   string         `json:"severity"`
	Summary    string         `json:"summary"`
	ActionRef  string         `json:"actionRef,omitempty"`
	Expression string         `json:"expression"`
	Inputs     map[string]any `json:"inputs"`
}

type NodeActionCandidate struct {
	ActionID            string         `json:"actionId"`
	Label               string         `json:"label"`
	Description         string         `json:"description"`
	RequiresApproval    bool           `json:"requiresApproval"`
	Ready               bool           `json:"ready"`
	TriggerRuleID       string         `json:"triggerRuleId,omitempty"`
	Reason              string         `json:"reason"`
	SuggestedParameters map[string]any `json:"suggestedParameters,omitempty"`
	SceneViewID         string         `json:"sceneViewId,omitempty"`
}

type Node struct {
	ID                   string                    `json:"id"`
	EntityType           string                    `json:"entityType"`
	TypeLabel            string                    `json:"typeLabel"`
	Label                string                    `json:"label"`
	Properties           map[string]any            `json:"properties"`
	RiskStatus           string                    `json:"riskStatus"` // "normal" | "violation" | "missing_evidence"
	PrimaryBadge         string                    `json:"primaryBadge,omitempty"`
	Interfaces           []string                  `json:"interfaces"`
	InterfaceProjections []NodeInterfaceProjection `json:"interfaceProjections"`
	FunctionMetrics      []NodeFunctionMetric      `json:"functionMetrics"`
	RuleVerdicts         []NodeRuleVerdict         `json:"ruleVerdicts"`
	CandidateActions     []NodeActionCandidate     `json:"candidateActions"`
}

// BackingSource identifies the contract and the two accepted source links.
// These IDs allow evidence resolution, but do not assert original-document verification.
type BackingSource struct {
	ContractID       string `json:"contractId"`
	SourceRelationID string `json:"sourceRelationId"`
	TargetRelationID string `json:"targetRelationId"`
}

type Edge struct {
	BackingSources  []BackingSource       `json:"backingSources,omitempty"`
	Evidence        []oag.EvidenceSummary `json:"evidence,omitempty"`
	EvidenceMissing bool                  `json:"evidenceMissing,omitempty"`
	ID              string                `json:"id"`
	RelationType    string                `json:"relationType"`
	Label           string                `json:"label"`
	From            string                `json:"from"`
	To              string                `json:"to"`
	Confidence      float64               `json:"confidence"`
	HumanOnly       bool                  `json:"humanOnly"`
	Properties      map[string]any        `json:"properties"`
}

type Subgraph struct {
	Nodes     []Node `json:"nodes"`
	Edges     []Edge `json:"edges"`
	Truncated bool   `json:"truncated"`
}

type NodePosition struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type GraphAnnotation struct {
	TargetID   string `json:"targetId"`
	TargetKind string `json:"targetKind"`
	Label      string `json:"label"`
	Tone       string `json:"tone,omitempty"`
	UpdatedAt  string `json:"updatedAt,omitempty"`
}

type SavedScenario struct {
	CanvasOnly         bool                  `json:"canvasOnly,omitempty"`
	ID                 string                `json:"id"`
	Name               string                `json:"name"`
	Preset             string                `json:"preset,omitempty"`
	ShockKind          string                `json:"shockKind"`
	EntityID           string                `json:"entityId,omitempty"`
	ObjectSet          *ObjectSetRef         `json:"objectSet,omitempty"`
	Property           string                `json:"property,omitempty"`
	DeltaPctBps        int64                 `json:"deltaPctBps"`
	OverrideValue      *int64                `json:"overrideValue,omitempty"`
	RelationAnchorID   string                `json:"relationAnchorId,omitempty"`
	RelationShock      *RelationShockSpec    `json:"relationShock,omitempty"`
	DisabledEdgeIDs    []string              `json:"disabledEdgeIds,omitempty"`
	ExcludedBackingIDs []string              `json:"excludedBackingIds,omitempty"`
	ActionSimulation   *ActionSimulationSpec `json:"actionSimulation,omitempty"`
	MaxHops            int                   `json:"maxHops"`
}

type TemplateSpec struct {
	AnalysisPreset   string   `json:"analysisPreset,omitempty"`
	RootEntityType   string   `json:"rootEntityType,omitempty"`
	RootInterface    string   `json:"rootInterface,omitempty"`
	MaxHops          int      `json:"maxHops"`
	Relations        []string `json:"relations"`
	Direction        string   `json:"direction"`
	BoundFunctionIDs []string `json:"boundFunctionIds"`
	BoundRuleIDs     []string `json:"boundRuleIds"`
	BoundActionIDs   []string `json:"boundActionIds"`
}

type GraphInstance struct {
	ID           string                  `json:"id"`
	Revision     int                     `json:"revision"`
	Name         string                  `json:"name"`
	Description  string                  `json:"description,omitempty"`
	Kind         string                  `json:"kind"`
	Shared       bool                    `json:"shared"`
	Mine         bool                    `json:"mine"`
	NodeIDs      []string                `json:"nodeIds"`
	EdgeIDs      []string                `json:"edgeIds"`
	Positions    map[string]NodePosition `json:"positions,omitempty"`
	Annotations  []GraphAnnotation       `json:"annotations"`
	Scenarios    []SavedScenario         `json:"scenarios"`
	Template     *TemplateSpec           `json:"template,omitempty"`
	NodeCount    int                     `json:"nodeCount"`
	EdgeCount    int                     `json:"edgeCount"`
	ModelVersion string                  `json:"modelVersion"`
	UpdatedAt    string                  `json:"updatedAt"`
}

type HydratedGraphResponse struct {
	Instance         GraphInstance   `json:"instance"`
	History          []GraphInstance `json:"history"`
	Hydrated         Subgraph        `json:"hydrated"`
	StaleNodeIDs     []string        `json:"staleNodeIds"`
	StaleEdgeIDs     []string        `json:"staleEdgeIds"`
	StaleScenarioIDs []string        `json:"staleScenarioIds"`
}

type GraphMutationRequest struct {
	Action string        `json:"action"`
	Graph  GraphInstance `json:"graph"`
}

type ObjectSetRef struct {
	ID       string `json:"id"`
	Revision int    `json:"revision"`
}

type ShockSpec struct {
	EntityID      string `json:"entityId"`
	Property      string `json:"property"`
	DeltaPctBps   int64  `json:"deltaPctBps,omitempty"`
	OverrideValue *int64 `json:"overrideValue,omitempty"`
	ExpectedValue *int64 `json:"expectedValue,omitempty"`
}

type ActionSimulationSpec struct {
	ActionID   string         `json:"actionId"`
	TargetID   string         `json:"targetId"`
	Parameters map[string]any `json:"parameters,omitempty"`
}

type FunctionRun struct {
	ID           string `json:"id"`
	Version      string `json:"version"`
	RunID        string `json:"runId"`
	RequestHash  string `json:"requestHash"`
	Domain       string `json:"domain"`
	ModelVersion string `json:"modelVersion"`
}
type QueryRequest struct {
	AsOf               string                `json:"as_of,omitempty"`
	AnchorID           string                `json:"anchorId,omitempty"`
	Mode               string                `json:"mode"`
	Preset             string                `json:"preset,omitempty"`
	SeedIDs            []string              `json:"seedIds,omitempty"`
	ScopeNodeIDs       []string              `json:"scopeNodeIds,omitempty"`
	ObjectSet          *ObjectSetRef         `json:"objectSet,omitempty"`
	SourceID           string                `json:"sourceId,omitempty"`
	TargetID           string                `json:"targetId,omitempty"`
	Relations          []string              `json:"relations,omitempty"`
	Direction          string                `json:"direction,omitempty"`
	MaxHops            int                   `json:"maxHops,omitempty"`
	WeightField        string                `json:"weightField,omitempty"`
	ThresholdBps       int64                 `json:"thresholdBps,omitempty"`
	Shock              *ShockSpec            `json:"shock,omitempty"`
	RelationShock      *RelationShockSpec    `json:"relationShock,omitempty"`
	ExcludedBackingIDs []string              `json:"excludedBackingIds,omitempty"`
	DisabledEdgeIDs    []string              `json:"disabledEdgeIds,omitempty"`
	ActionSimulation   *ActionSimulationSpec `json:"actionSimulation,omitempty"`
	Spec               *searchSpec           `json:"-"`
}

type QueryResponse struct {
	DisplayTruncated     bool               `json:"displayTruncated"`
	DependencyIncomplete bool               `json:"dependencyIncomplete"`
	AsOf                 string             `json:"as_of,omitempty"`
	Baseline             *BaselineInfo      `json:"baseline,omitempty"`
	FunctionRun          *FunctionRun       `json:"functionRun,omitempty"`
	Mode                 string             `json:"mode"`
	Graph                Subgraph           `json:"graph"`
	Paths                []PathResult       `json:"paths"`
	Cycles               []CycleResult      `json:"cycles"`
	Penetration          *PenetrationReport `json:"penetration,omitempty"`
	Simulation           *SimulationReport  `json:"simulation,omitempty"`
	Truncated            bool               `json:"truncated"`
	Warnings             []string           `json:"warnings"`
}

type PathResult struct {
	Hops    int      `json:"hops"`
	NodeIDs []string `json:"nodeIds"`
	EdgeIDs []string `json:"edgeIds"`
	Summary string   `json:"summary"`
}

type CycleResult struct {
	Length         int      `json:"length"`
	NodeIDs        []string `json:"nodeIds"`
	EdgeIDs        []string `json:"edgeIds"`
	Relations      []string `json:"relations"`
	MinAmountFen   int64    `json:"minAmountFen"`
	TotalAmountFen int64    `json:"totalAmountFen"`
	RiskLevel      string   `json:"riskLevel"`
	Summary        string   `json:"summary"`
}

type PenetrationPath struct {
	NodeIDs        []string `json:"nodeIds"`
	EdgeIDs        []string `json:"edgeIds"`
	StepWeightsBps []int64  `json:"stepWeightsBps"`
	EffectiveBps   int64    `json:"effectiveBps"`
	Formula        string   `json:"formula"`
}

type PenetrationHolder struct {
	HolderID                string            `json:"holderId"`
	HolderLabel             string            `json:"holderLabel"`
	HolderType              string            `json:"holderType"`
	DirectBps               int64             `json:"directBps"`
	IndirectBps             int64             `json:"indirectBps"`
	TotalBps                int64             `json:"totalBps"`
	ExceedsControlThreshold bool              `json:"exceedsControlThreshold"`
	HumanControlVerified    bool              `json:"humanControlVerified"`
	HumanControlBasis       string            `json:"humanControlBasis,omitempty"`
	VerificationState       string            `json:"verificationState"` // "verified_match" | "verified_human_only" | "unverified_candidate" | "below_threshold" | "incomplete"
	Paths                   []PenetrationPath `json:"paths"`
}

type PenetrationReport struct {
	TargetID     string              `json:"targetId"`
	TargetLabel  string              `json:"targetLabel"`
	ThresholdBps int64               `json:"thresholdBps"`
	Holders      []PenetrationHolder `json:"holders"`
}

type FacilityImpact struct {
	FacilityID               string `json:"facilityId"`
	FacilityLabel            string `json:"facilityLabel"`
	ExposureAmountFen        int64  `json:"exposureAmountFen"`
	ShockedExposureFen       int64  `json:"shockedExposureFen"`
	AfterExposureFen         int64  `json:"afterExposureFen"`
	BeforeCollateral         int64  `json:"beforeCollateralFen"`
	ShockedCollateral        int64  `json:"shockedCollateralFen"`
	AfterCollateral          int64  `json:"afterCollateralFen"`
	BeforeEffectiveLimitFen  int64  `json:"beforeEffectiveLimitFen"`
	ShockedEffectiveLimitFen int64  `json:"shockedEffectiveLimitFen"`
	EffectiveLimitFen        int64  `json:"effectiveLimitFen"`
	BeforeShortfallFen       int64  `json:"beforeShortfallFen"`
	ShockedShortfallFen      int64  `json:"shockedShortfallFen"`
	AfterShortfallFen        int64  `json:"afterShortfallFen"`
	BeforeLtvBps             int64  `json:"beforeLtvBps"`
	ShockedLtvBps            int64  `json:"shockedLtvBps"`
	AfterLtvBps              int64  `json:"afterLtvBps"`
	BeforeState              string `json:"beforeState"`
	ShockedState             string `json:"shockedState"`
	AfterState               string `json:"afterState"`
	RuleID                   string `json:"ruleId,omitempty"`
	RuleSeverity             string `json:"ruleSeverity,omitempty"`
}

type ContagionNodeImpact struct {
	NodeID            string   `json:"nodeId"`
	Label             string   `json:"label"`
	EntityType        string   `json:"entityType"`
	Hop               int      `json:"hop"`
	Severity          string   `json:"severity"`
	Reason            string   `json:"reason"`
	ViaPath           []string `json:"viaPath"`
	AtRiskExposureFen int64    `json:"atRiskExposureFen"`
}

type RuleTransition struct {
	NodeID           string `json:"nodeId"`
	NodeLabel        string `json:"nodeLabel"`
	EntityType       string `json:"entityType"`
	RuleID           string `json:"ruleId"`
	RuleName         string `json:"ruleName"`
	Severity         string `json:"severity"`
	BeforeState      string `json:"beforeState"`
	ShockedState     string `json:"shockedState"`
	AfterState       string `json:"afterState"`
	Changed          bool   `json:"changed"`
	ResolvedByAction bool   `json:"resolvedByAction"`
	Summary          string `json:"summary"`
}

type ActionProposal struct {
	ActionID            string         `json:"actionId"`
	Label               string         `json:"label"`
	Description         string         `json:"description"`
	TargetID            string         `json:"targetId"`
	TargetLabel         string         `json:"targetLabel"`
	TargetEntity        string         `json:"targetEntity"`
	RequiresApproval    bool           `json:"requiresApproval"`
	TriggerRuleID       string         `json:"triggerRuleId,omitempty"`
	SuggestedParameters map[string]any `json:"suggestedParameters"`
	EffectPreview       string         `json:"effectPreview"`
	Simulated           bool           `json:"simulated"`
	ResolvedViolation   bool           `json:"resolvedViolation"`
	SceneViewID         string         `json:"sceneViewId,omitempty"`
}

type SimulationStageSnapshot struct {
	Changes                 []scenario.Change            `json:"changes,omitempty"`
	Derivation              *derivation.DerivationRecord `json:"derivation,omitempty"`
	State                   string                       `json:"state"`
	Stage                   string                       `json:"stage"`
	Label                   string                       `json:"label"`
	Applied                 bool                         `json:"applied"`
	CycleAmplified          bool                         `json:"cycleAmplified"`
	CycleCount              int                          `json:"cycleCount"`
	ApplicableFacilityCount int                          `json:"applicableFacilityCount"`
	AtRiskExposureFen       int64                        `json:"atRiskExposureFen"`
	TotalCollateralFen      int64                        `json:"totalCollateralFen"`
	TotalShortfallFen       int64                        `json:"totalShortfallFen"`
	AggregateLtvBps         int64                        `json:"aggregateLtvBps"`
	FacilityBreachCount     int                          `json:"facilityBreachCount"`
	RuleViolationCount      int                          `json:"ruleViolationCount"`
}

type SimulationReport struct {
	State                  string                    `json:"state"`
	ReadOnly               bool                      `json:"readOnly"`
	ShockSummary           string                    `json:"shockSummary"`
	ActionSummary          string                    `json:"actionSummary,omitempty"`
	TotalAtRiskExposureFen int64                     `json:"totalAtRiskExposureFen"`
	ImpactedCount          int                       `json:"impactedCount"`
	CycleAmplified         bool                      `json:"cycleAmplified"`
	Stages                 []SimulationStageSnapshot `json:"stages"`
	FacilityImpacts        []FacilityImpact          `json:"facilityImpacts"`
	ImpactedNodes          []ContagionNodeImpact     `json:"impactedNodes"`
	ImpactedByType         map[string][]string       `json:"impactedByType"`
	RuleTransitions        []RuleTransition          `json:"ruleTransitions"`
	ActionProposals        []ActionProposal          `json:"actionProposals"`
}
