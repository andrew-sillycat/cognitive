package analysis

import "testing"

// 目标已有同名用例；保留迁入覆盖，以 Migration 后缀避免覆盖或重名。
func TestScenarioReadinessOutputDataFormatMigration(t *testing.T) {
	scenario := ScenarioSummaryView{
		ID:                   "lead-followup",
		Title:                "线索跟进提醒",
		Description:          "识别需要及时跟进的销售线索。",
		RelatedEntityTypes:   []string{"Customer", "SalesLead", "Dealer", "SalesOwner"},
		RelatedRelationTypes: []string{"CustomerCreatesSalesLead", "DealerOwnsSalesLead", "SalesOwnerOwnsSalesLead"},
		Metrics: ScenarioMetricView{
			EntityTypes:      4,
			Instances:        430,
			RelationCoverage: 0.8,
			SourceCoverage:   1,
		},
	}
	quality := QualitySummaryView{Verified: 390, Candidate: 40, Total: 430, Score: 0.95, State: "verified"}
	gaps := DeriveScenarioGaps(scenario.Metrics)
	out := BuildAnalysisSummary(scenario, quality, gaps)

	if out.Scenario.ScenarioID != "lead-followup" {
		t.Fatalf("scenario_id = %q", out.Scenario.ScenarioID)
	}
	if out.Algorithm.Formula != "entity_coverage*0.25 + relation_coverage*0.20 + source_coverage*0.20 + evidence_coverage*0.20 + quality_score*0.15" {
		t.Fatalf("formula = %q", out.Algorithm.Formula)
	}
	if out.Readiness.Score != 0.9525 {
		t.Fatalf("readiness score = %v, want 0.9525", out.Readiness.Score)
	}
	if out.Readiness.State != ReadinessStatePartial {
		t.Fatalf("readiness state = %q, want partial", out.Readiness.State)
	}
	if len(out.Gaps) != 1 || out.Gaps[0].Type != GapTypeRelation {
		t.Fatalf("gaps = %#v, want relation_gap", out.Gaps)
	}
	if out.Gaps[0].SuggestedAction.ActionType != "backfill_relation" {
		t.Fatalf("suggested action = %q", out.Gaps[0].SuggestedAction.ActionType)
	}
	if out.Schedule.Mode != "snapshot_projection" || out.Schedule.Cycle != "5m" {
		t.Fatalf("schedule = %#v", out.Schedule)
	}
	if out.OutputFormat.Format != "application/json" {
		t.Fatalf("output format = %q", out.OutputFormat.Format)
	}
}
