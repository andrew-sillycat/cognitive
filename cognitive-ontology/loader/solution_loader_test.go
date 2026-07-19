package loader

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSolutionProjectsEconomicDomainIntoRuntimeModel(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", "..", "cognitive-solutions", "solutions", "futian-economic-analysis"))
	if _, err := os.Stat(filepath.Join(root, "solution.yaml")); err != nil {
		t.Fatalf("economic solution fixture is unavailable: %v", err)
	}
	loaded, err := LoadSolution(root)
	if err != nil {
		t.Fatalf("load solution: %v", err)
	}
	if loaded.SolutionID != "futian-economic-analysis" || loaded.Version != "0.6.1" || loaded.Model.Domain != "futian_economic_analysis" {
		t.Fatalf("unexpected solution identity: %#v model=%#v", loaded, loaded.Model)
	}
	if len(loaded.Model.EntityTypes) != 25 || len(loaded.Model.Relations) != 24 || len(loaded.Model.Logic) != 6 || len(loaded.Model.Actions) != 5 {
		t.Fatalf("unexpected projection counts: entities=%d relations=%d logic=%d actions=%d", len(loaded.Model.EntityTypes), len(loaded.Model.Relations), len(loaded.Model.Logic), len(loaded.Model.Actions))
	}
	indicatorFact := loaded.Model.EntityTypes["indicator-fact"]
	if indicatorFact.Alias != "指标事实" || indicatorFact.PrimaryDisplay != "indicator_version_id" {
		t.Fatalf("indicator-fact projection mismatch: %#v", indicatorFact)
	}
	for _, identity := range indicatorFact.IdentityFields {
		if _, ok := indicatorFact.Properties[identity]; !ok {
			t.Fatalf("indicator-fact identity %q is not declared as a property", identity)
		}
	}
	if indicatorFact.Properties["value"].Description == "" || indicatorFact.Properties["evidence_refs"].Description == "" {
		t.Fatalf("schema-bound extraction descriptions are missing")
	}
	foundLogic := false
	for _, logic := range loaded.Model.Logic {
		if logic.ID == "period-growth-delta" {
			foundLogic = logic.AppliesTo == "indicator-fact" && logic.Intent != "" && logic.Resolution.Kind == "deterministic"
		}
	}
	if !foundLogic {
		t.Fatalf("logic projection is incomplete")
	}
	foundAction := false
	for _, action := range loaded.Model.Actions {
		if action.ID == "confirm-indicator-facts" {
			foundAction = action.TargetEntity == "indicator-fact" && action.Governance.RequiresApproval
		}
	}
	if !foundAction {
		t.Fatalf("action projection is incomplete")
	}
	if loaded.ContentHash == "" || len(loaded.Files) < 10 {
		t.Fatalf("solution provenance is incomplete: hash=%q files=%d", loaded.ContentHash, len(loaded.Files))
	}
}
