//go:build industry

package logic

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// 与 foundry/catalog/rule_shelf_test.go 的加载 fixture 同源；保持真实 solution 加载。
func loadEconomicRuleShelfModel(t *testing.T) *schema.OntologyModel {
	t.Helper()
	root := filepath.Clean(filepath.Join("..", "..", "..", "solutions", "solutions", "futian-economic-analysis"))
	loaded, err := loader.LoadSolution(root)
	if err != nil {
		t.Fatalf("load economic solution: %v", err)
	}
	return loaded.Model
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
