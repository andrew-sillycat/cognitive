package cognitive

// Deprecated: analysis read models now live in foundry/analysis. These aliases
// keep the transitional cognitive package source-compatible while callers move
// to the Foundry package.
import foundryanalysis "dintal.io/harvest/foundry/analysis"

type GapType = foundryanalysis.GapType

const (
	GapTypeData     = foundryanalysis.GapTypeData
	GapTypeRelation = foundryanalysis.GapTypeRelation
	GapTypeSource   = foundryanalysis.GapTypeSource
)

type OntologyGapType = foundryanalysis.OntologyGapType

const (
	OntologyGapDefinition = foundryanalysis.OntologyGapDefinition
	OntologyGapOrphanType = foundryanalysis.OntologyGapOrphanType
	OntologyGapRule       = foundryanalysis.OntologyGapRule
	OntologyGapRelation   = foundryanalysis.OntologyGapRelation
	OntologyGapEmptyType  = foundryanalysis.OntologyGapEmptyType
)

type GapAnchorView = foundryanalysis.GapAnchorView
type GapActionView = foundryanalysis.GapActionView
type GapAnalysisItemView = foundryanalysis.GapAnalysisItemView
type MaturityState = foundryanalysis.MaturityState

const (
	MaturityStateFragile    = foundryanalysis.MaturityStateFragile
	MaturityStateDeveloping = foundryanalysis.MaturityStateDeveloping
	MaturityStateMature     = foundryanalysis.MaturityStateMature
)

type GetCapabilityHealthRequest = foundryanalysis.GetCapabilityHealthRequest
type CapabilityExplanationView = foundryanalysis.CapabilityExplanationView
type OntologyMaturityView = foundryanalysis.OntologyMaturityView
type OntologyQualityView = foundryanalysis.OntologyQualityView
type CapabilityAISuggestion = foundryanalysis.CapabilityAISuggestion
type CapabilityHealthView = foundryanalysis.CapabilityHealthView
type ReadinessState = foundryanalysis.ReadinessState

const (
	ReadinessStateUnmeasured = foundryanalysis.ReadinessStateUnmeasured
	ReadinessStateBlocked    = foundryanalysis.ReadinessStateBlocked
	ReadinessStatePartial    = foundryanalysis.ReadinessStatePartial
	ReadinessStateReady      = foundryanalysis.ReadinessStateReady
)

type ReadinessView = foundryanalysis.ReadinessView
type QualitySummaryView = foundryanalysis.QualitySummaryView
type ScenarioAnalysisExplanationView = foundryanalysis.ScenarioAnalysisExplanationView
type ScenarioAlgorithmView = foundryanalysis.ScenarioAlgorithmView
type ScenarioRequiredDataView = foundryanalysis.ScenarioRequiredDataView
type ScenarioOutputFormatView = foundryanalysis.ScenarioOutputFormatView
type ScenarioScheduleView = foundryanalysis.ScenarioScheduleView
type AnalysisSummaryView = foundryanalysis.AnalysisSummaryView
