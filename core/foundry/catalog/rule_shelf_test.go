//go:build industry

package catalog

import (
	"context"
	"path/filepath"
	"testing"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// 与 aip/logic/economic_growth_solution_test.go 的加载 fixture 同源；保持真实 solution 加载。
func loadEconomicRuleShelfModel(t *testing.T) *schema.OntologyModel {
	t.Helper()
	root := filepath.Clean(filepath.Join("..", "..", "..", "solutions", "solutions", "futian-economic-analysis"))
	loaded, err := loader.LoadSolution(root)
	if err != nil {
		t.Fatalf("load economic solution: %v", err)
	}
	return loaded.Model
}

func TestRuleShelfUsesSemanticContractExports(t *testing.T) {
	model := loadEconomicRuleShelfModel(t)
	service := NewRuleShelfService(snapshot.Static{Model: model})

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
