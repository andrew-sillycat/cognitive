package cognitive

import foundryanalysis "dintal.io/harvest/foundry/analysis"

// Deprecated compatibility wrappers. New Foundry projections should import
// foundry/analysis directly.
type ReadinessInput = foundryanalysis.ReadinessInput

func BuildAnalysisSummary(scenario ScenarioSummaryView, quality QualitySummaryView, gaps []GapAnalysisItemView) AnalysisSummaryView {
	return foundryanalysis.BuildAnalysisSummary(scenario, quality, gaps)
}

func CalculateReadiness(input ReadinessInput) ReadinessView {
	return foundryanalysis.CalculateReadiness(input)
}

func CalculateQualitySummary(quality HomeTwinQuality) QualitySummaryView {
	return foundryanalysis.CalculateQualitySummary(quality)
}

func DeriveScenarioGaps(metrics ScenarioMetricView) []GapAnalysisItemView {
	return foundryanalysis.DeriveScenarioGaps(metrics)
}
