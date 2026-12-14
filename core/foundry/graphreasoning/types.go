package graphreasoning

import (
	"errors"

	"dintal.io/harvest/foundry/objectset"
)

var ErrConflict = errors.New("子图实例已变更，请刷新后重试")

type Scope = objectset.Scope

type Overview struct {
	Domain         string             `json:"domain"`
	ModelVersion   string             `json:"modelVersion"`
	Base           string             `json:"base"`
	Sample         bool               `json:"sample"`
	CanWriteSets   bool               `json:"canWriteSets"`
	CanWriteGraphs bool               `json:"canWriteGraphs"`
	EntityTypes    []EntityTypeMeta   `json:"entityTypes"`
	RelationTypes  []RelationTypeMeta `json:"relationTypes"`
	ObjectSets     []objectset.Asset  `json:"objectSets"`
	Graphs         []GraphInstance    `json:"graphs"`
	SeedNodes      []Node             `json:"seedNodes"`
	InitialGraph   Subgraph           `json:"initialGraph"`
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

type Node struct {
	ID         string         `json:"id"`
	EntityType string         `json:"entityType"`
	TypeLabel  string         `json:"typeLabel"`
	Label      string         `json:"label"`
	Properties map[string]any `json:"properties"`
}

type Edge struct {
	ID           string         `json:"id"`
	RelationType string         `json:"relationType"`
	Label        string         `json:"label"`
	From         string         `json:"from"`
	To           string         `json:"to"`
	Confidence   float64        `json:"confidence"`
	Properties   map[string]any `json:"properties"`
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
	ID          string `json:"id"`
	Name        string `json:"name"`
	ShockKind   string `json:"shockKind"`
	EntityID    string `json:"entityId"`
	Property    string `json:"property,omitempty"`
	DeltaPctBps int64  `json:"deltaPctBps,omitempty"`
	MaxHops     int    `json:"maxHops"`
}

type TemplateSpec struct {
	RootEntityType string   `json:"rootEntityType"`
	MaxHops        int      `json:"maxHops"`
	Relations      []string `json:"relations"`
	Direction      string   `json:"direction"`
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
	Instance     GraphInstance   `json:"instance"`
	History      []GraphInstance `json:"history"`
	Hydrated     Subgraph        `json:"hydrated"`
	StaleNodeIDs []string        `json:"staleNodeIds"`
	StaleEdgeIDs []string        `json:"staleEdgeIds"`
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
}

type QueryRequest struct {
	Mode         string        `json:"mode"`
	SeedIDs      []string      `json:"seedIds,omitempty"`
	ScopeNodeIDs []string      `json:"scopeNodeIds,omitempty"`
	ObjectSet    *ObjectSetRef `json:"objectSet,omitempty"`
	SourceID     string        `json:"sourceId,omitempty"`
	TargetID     string        `json:"targetId,omitempty"`
	Relations    []string      `json:"relations,omitempty"`
	Direction    string        `json:"direction,omitempty"`
	MaxHops      int           `json:"maxHops,omitempty"`
	WeightField  string        `json:"weightField,omitempty"`
	ThresholdBps int64         `json:"thresholdBps,omitempty"`
	Shock        *ShockSpec    `json:"shock,omitempty"`
}

type QueryResponse struct {
	Mode        string             `json:"mode"`
	Graph       Subgraph           `json:"graph"`
	Paths       []PathResult       `json:"paths"`
	Cycles      []CycleResult      `json:"cycles"`
	Penetration *PenetrationReport `json:"penetration,omitempty"`
	Simulation  *SimulationReport  `json:"simulation,omitempty"`
	Truncated   bool               `json:"truncated"`
	Warnings    []string           `json:"warnings"`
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
	Paths                   []PenetrationPath `json:"paths"`
}

type PenetrationReport struct {
	TargetID     string              `json:"targetId"`
	TargetLabel  string              `json:"targetLabel"`
	ThresholdBps int64               `json:"thresholdBps"`
	Holders      []PenetrationHolder `json:"holders"`
}

type FacilityImpact struct {
	FacilityID        string `json:"facilityId"`
	FacilityLabel     string `json:"facilityLabel"`
	ExposureAmountFen int64  `json:"exposureAmountFen"`
	BeforeCollateral  int64  `json:"beforeCollateralFen"`
	AfterCollateral   int64  `json:"afterCollateralFen"`
	BeforeLtvBps      int64  `json:"beforeLtvBps"`
	AfterLtvBps       int64  `json:"afterLtvBps"`
	BeforeState       string `json:"beforeState"`
	AfterState        string `json:"afterState"`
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

type SimulationReport struct {
	ReadOnly               bool                  `json:"readOnly"`
	ShockSummary           string                `json:"shockSummary"`
	TotalAtRiskExposureFen int64                 `json:"totalAtRiskExposureFen"`
	ImpactedCount          int                   `json:"impactedCount"`
	CycleAmplified         bool                  `json:"cycleAmplified"`
	FacilityImpacts        []FacilityImpact      `json:"facilityImpacts"`
	ImpactedNodes          []ContagionNodeImpact `json:"impactedNodes"`
	ImpactedByType         map[string][]string   `json:"impactedByType"`
}
