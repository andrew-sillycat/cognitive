package analysis

import "math"

type ReadinessInput struct {
	EntityCoverage   float64
	RelationCoverage float64
	SourceCoverage   float64
	EvidenceCoverage float64
	QualityScore     float64
}

func BuildAnalysisSummary(scenario ScenarioSummaryView, quality QualitySummaryView, gaps []GapAnalysisItemView) AnalysisSummaryView {
	metrics := scenario.Metrics
	readiness := CalculateReadiness(ReadinessInput{
		EntityCoverage:   coverageFromCount(metrics.EntityTypes),
		RelationCoverage: metrics.RelationCoverage,
		SourceCoverage:   metrics.SourceCoverage,
		EvidenceCoverage: coverageFromCount(metrics.Instances),
		QualityScore:     quality.Score,
	})
	if len(gaps) > 0 && readiness.State == ReadinessStateReady {
		readiness.State = ReadinessStatePartial
	}
	return AnalysisSummaryView{
		Scenario:     buildScenarioExplanation(scenario),
		Algorithm:    buildScenarioAlgorithm(),
		RequiredData: buildScenarioRequiredData(),
		OutputFormat: buildScenarioOutputFormat(),
		Schedule:     buildScenarioSchedule(),
		Readiness:    readiness,
		Quality:      quality,
		Gaps:         gaps,
	}
}

func CalculateReadiness(input ReadinessInput) ReadinessView {
	if input.EntityCoverage == 0 && input.RelationCoverage == 0 && input.SourceCoverage == 0 && input.EvidenceCoverage == 0 && input.QualityScore == 0 {
		return ReadinessView{State: ReadinessStateUnmeasured}
	}
	score := roundScore(input.EntityCoverage*0.25 + input.RelationCoverage*0.20 + input.SourceCoverage*0.20 + input.EvidenceCoverage*0.20 + input.QualityScore*0.15)
	return ReadinessView{
		Score:            score,
		State:            readinessStateFor(score),
		EntityCoverage:   roundScore(input.EntityCoverage),
		RelationCoverage: roundScore(input.RelationCoverage),
		SourceCoverage:   roundScore(input.SourceCoverage),
		EvidenceCoverage: roundScore(input.EvidenceCoverage),
		QualityScore:     roundScore(input.QualityScore),
	}
}

// RoundScore normalizes a projection score to four decimal places.
func RoundScore(value float64) float64 {
	return roundScore(value)
}

func CalculateQualitySummary(quality HomeTwinQuality) QualitySummaryView {
	total := quality.Verified + quality.Unverified + quality.Rejected
	if total == 0 {
		return QualitySummaryView{State: "unknown"}
	}
	candidate := quality.Unverified
	score := roundScore((float64(quality.Verified)*1.0 + float64(candidate)*0.5) / float64(total))
	return QualitySummaryView{
		Verified:  quality.Verified,
		Candidate: candidate,
		Rejected:  quality.Rejected,
		Total:     total,
		Score:     score,
		State:     qualityStateFor(score),
	}
}

func DeriveScenarioGaps(metrics ScenarioMetricView) []GapAnalysisItemView {
	var gaps []GapAnalysisItemView
	if metrics.EntityTypes == 0 || metrics.Instances == 0 {
		gaps = append(gaps, GapAnalysisItemView{
			Type:            GapTypeData,
			Reason:          "required entity instances are missing",
			Anchor:          GapAnchorView{Type: "entity_type", ID: "required_entities"},
			SuggestedAction: GapActionView{ActionType: "backfill_entity", Target: "required_entities"},
		})
	}
	if metrics.RelationCoverage < 1 {
		gaps = append(gaps, GapAnalysisItemView{
			Type:            GapTypeRelation,
			Reason:          "required relation coverage is incomplete",
			Anchor:          GapAnchorView{Type: "relation_type", ID: "required_relations"},
			SuggestedAction: GapActionView{ActionType: "backfill_relation", Target: "required_relations"},
		})
	}
	if metrics.SourceCoverage < 1 {
		gaps = append(gaps, GapAnalysisItemView{
			Type:            GapTypeSource,
			Reason:          "required datasource coverage is incomplete",
			Anchor:          GapAnchorView{Type: "datasource", ID: "required_sources"},
			SuggestedAction: GapActionView{ActionType: "configure_source", Target: "required_sources"},
		})
	}
	return gaps
}

func buildScenarioExplanation(scenario ScenarioSummaryView) ScenarioAnalysisExplanationView {
	return ScenarioAnalysisExplanationView{
		ScenarioID:    scenario.ID,
		Title:         scenario.Title,
		Description:   scenario.Description,
		BusinessGoal:  "评估该业务场景是否具备可被 Agent 或业务应用消费的本体化事实基础。",
		EntityTypes:   scenario.RelatedEntityTypes,
		RelationTypes: scenario.RelatedRelationTypes,
	}
}

func buildScenarioAlgorithm() ScenarioAlgorithmView {
	return ScenarioAlgorithmView{
		Name:    "scenario_readiness_weighted_score",
		Version: "v1",
		Logic: []string{
			"检查场景需要的 EntityType 是否存在且有实例覆盖。",
			"检查场景需要的 RelationType 是否存在且有关系实例覆盖。",
			"检查数据源是否覆盖场景相关实体与关系。",
			"检查事实是否具备证据覆盖与质量状态。",
			"按权重汇总为 readiness_score，并输出缺口归因。",
		},
		Formula: "entity_coverage*0.25 + relation_coverage*0.20 + source_coverage*0.20 + evidence_coverage*0.20 + quality_score*0.15",
	}
}

func buildScenarioRequiredData() []ScenarioRequiredDataView {
	return []ScenarioRequiredDataView{
		{Kind: "ontology", Required: []string{"EntityType", "RelationType", "Scenario"}, Source: "modelpack snapshot"},
		{Kind: "facts", Required: []string{"Entity", "RelationInstance"}, Source: "OAG business_graph_query"},
		{Kind: "sources", Required: []string{"DatasourceCoverage", "SupplyRunStat"}, Source: "采集适配读接口"},
		{Kind: "quality", Required: []string{"LifecycleState", "EvidenceSummary"}, Source: "事实入库与溯源治理读接口"},
	}
}

func buildScenarioOutputFormat() ScenarioOutputFormatView {
	return ScenarioOutputFormatView{
		Format: "application/json",
		Fields: []string{"scenario", "algorithm", "required_data", "output_format", "schedule", "readiness", "quality", "gaps"},
	}
}

func buildScenarioSchedule() ScenarioScheduleView {
	return ScenarioScheduleView{
		Mode:        "snapshot_projection",
		Cycle:       "5m",
		Trigger:     "modelpack_updated | fact_ingested | datasource_run_finished | manual_refresh",
		CachePolicy: "cognitive:{tenant_id}:{model_version}:{snapshot_version}:scenario:{scenario_id}",
	}
}

func readinessStateFor(score float64) ReadinessState {
	switch {
	case score >= 0.85:
		return ReadinessStateReady
	case score >= 0.60:
		return ReadinessStatePartial
	default:
		return ReadinessStateBlocked
	}
}

func qualityStateFor(score float64) string {
	switch {
	case score >= 0.85:
		return "verified"
	case score >= 0.65:
		return "candidate"
	case score >= 0.40:
		return "conflict"
	default:
		return "unknown"
	}
}

func coverageFromCount(count int) float64 {
	if count <= 0 {
		return 0
	}
	return 1
}

func roundScore(value float64) float64 {
	return math.Round(value*10000) / 10000
}
