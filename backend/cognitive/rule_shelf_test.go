package cognitive

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"dintal.io/ontology/loader"
	"dintal.io/ontology/schema"
)

func loadEconomicRuleShelfModel(t *testing.T) *schema.OntologyModel {
	t.Helper()
	root := filepath.Clean(filepath.Join("..", "..", "cognitive-solutions", "solutions", "futian-economic-analysis"))
	loaded, err := loader.LoadSolution(root)
	if err != nil {
		t.Fatalf("load economic solution: %v", err)
	}
	return loaded.Model
}

func TestRuleShelfUsesSemanticContractExports(t *testing.T) {
	model := loadEconomicRuleShelfModel(t)
	service := NewRuleShelfService(StaticSnapshot{Model: model})

	logicPage, err := service.List(context.Background(), RuleShelfParams{AssetType: RuleAssetLogic, Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("list logic shelf: %v", err)
	}
	if logicPage.Source.Solution.ID != "futian-economic-analysis" || logicPage.Source.Solution.Version != "0.6.1" {
		t.Fatalf("unexpected solution source: %#v", logicPage.Source.Solution)
	}
	if len(logicPage.Source.Domains) != 1 || logicPage.Source.Domains[0].Version != "0.2.0" || logicPage.Source.Domains[0].Contract != "economic-monitoring-public" {
		t.Fatalf("unexpected domain source: %#v", logicPage.Source.Domains)
	}
	if logicPage.Summary.Logic != 6 || logicPage.Summary.Policies != 5 || logicPage.Summary.Actions != 5 || logicPage.Total != 6 {
		t.Fatalf("unexpected shelf counts: summary=%#v total=%d", logicPage.Summary, logicPage.Total)
	}

	var growth *RuleShelfItem
	for i := range logicPage.Items {
		if logicPage.Items[i].ID == "period-growth-delta" {
			growth = &logicPage.Items[i]
			break
		}
	}
	if growth == nil {
		t.Fatal("period-growth-delta is missing from public Logic exports")
	}
	if !growth.Runnable || growth.AssetRef != "logic://period-growth-delta@1.0.0" || len(growth.Inputs) != 2 || growth.Output == nil || growth.Output.Name != "growth_delta_pp" {
		t.Fatalf("growth Logic contract is incomplete: %#v", growth)
	}
	if growth.IntentRevision != schema.LogicIntentRevision(growth.Intent) {
		t.Fatalf("intent revision mismatch: %#v", growth)
	}

	policyPage, err := service.List(context.Background(), RuleShelfParams{AssetType: RuleAssetPolicy, Keyword: "analysis-evidence", Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("list policy shelf: %v", err)
	}
	if policyPage.Total != 1 || policyPage.Items[0].ID != "analysis-evidence-required" || len(policyPage.Items[0].Rules) != 3 {
		t.Fatalf("policy shelf filter mismatch: %#v", policyPage)
	}

	actionPage, err := service.List(context.Background(), RuleShelfParams{AssetType: RuleAssetAction, Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("list action shelf: %v", err)
	}
	if actionPage.Total != 5 || !actionPage.Items[0].RequiresApproval {
		t.Fatalf("action shelf mismatch: %#v", actionPage)
	}
}

func TestEconomicGrowthLogicRunsFromSolutionSnapshot(t *testing.T) {
	model := loadEconomicRuleShelfModel(t)
	service := NewLogicDryRunService(StaticSnapshot{Model: model}, nil)

	result, err := service.Run(context.Background(), DryRunRequest{
		LogicID: "period-growth-delta",
		Input:   "solution test sample: tests/samples/05-contribution-ranking.yaml#securities",
		Context: map[string]string{"current_growth_rate": "10.5", "baseline_growth_rate": "7.0"},
	})
	if err != nil {
		t.Fatalf("run economic growth Logic: %v", err)
	}
	if !result.Matched || result.Result["growth_delta_pp"] != "3.5" {
		t.Fatalf("unexpected dry-run result: %#v", result)
	}
	if result.LogicVersion != "1.0.0" || result.Source == nil || result.Source.SolutionID != "futian-economic-analysis" || result.Source.DomainVersion != "0.2.0" {
		t.Fatalf("dry-run release provenance is incomplete: %#v", result)
	}
	if len(result.EvidenceRefs) != 1 || len(result.ReviewFlags) != 0 {
		t.Fatalf("dry-run evidence gate mismatch: %#v", result)
	}
}

func TestEconomicGrowthLogicRejectsMissingTypedInput(t *testing.T) {
	model := loadEconomicRuleShelfModel(t)
	service := NewLogicDryRunService(StaticSnapshot{Model: model}, nil)

	_, err := service.Run(context.Background(), DryRunRequest{
		LogicID: "period-growth-delta",
		Context: map[string]string{"current_growth_rate": "10.5"},
	})
	if err == nil || !strings.Contains(err.Error(), "baseline_growth_rate") {
		t.Fatalf("missing required input error = %v", err)
	}
}
