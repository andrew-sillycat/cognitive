//go:build industry

package loader

import (
	"os"
	"path/filepath"
	"testing"
	"unicode"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestLoadSolutionProjectsEconomicDomainIntoRuntimeModel(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", "..", "..", "solutions", "solutions", "futian-economic-analysis"))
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
	// Logic = 6 条事理 + 5 个 Policy 的 17 条条款编译出的 constraint Logic
	if len(loaded.Model.EntityTypes) != 25 || len(loaded.Model.Relations) != 24 || len(loaded.Model.Logic) != 23 || len(loaded.Model.PolicyPacks) != 5 || len(loaded.Model.Actions) != 5 {
		t.Fatalf("unexpected projection counts: entities=%d relations=%d logic=%d policies=%d actions=%d", len(loaded.Model.EntityTypes), len(loaded.Model.Relations), len(loaded.Model.Logic), len(loaded.Model.PolicyPacks), len(loaded.Model.Actions))
	}
	foundClaimSubjectRelation := false
	for _, relation := range loaded.Model.Relations {
		hasChineseName := false
		for _, character := range relation.Alias {
			if unicode.Is(unicode.Han, character) {
				hasChineseName = true
				break
			}
		}
		if !hasChineseName {
			t.Fatalf("relation %q lacks a Chinese display name: %q", relation.Type, relation.Alias)
		}
		if relation.Type == "claim-explains-subject" {
			foundClaimSubjectRelation = relation.Alias == "分析主张解释观察主体"
		}
	}
	if !foundClaimSubjectRelation {
		t.Fatalf("claim-explains-subject Chinese name is missing")
	}
	if len(loaded.Model.BusinessResources) != 8 {
		t.Fatalf("solution business resources = %d, want 8", len(loaded.Model.BusinessResources))
	}
	resourceTypes := map[string]int{}
	for _, resource := range loaded.Model.BusinessResources {
		resourceTypes[resource.Type]++
		if resource.Status != "active" || resource.ImplementationRef == "" || resource.OwnerRef == "" {
			t.Fatalf("solution resource is incomplete: %#v", resource)
		}
	}
	if resourceTypes["skill"] != 1 || resourceTypes["tool"] != 7 {
		t.Fatalf("solution resource types = %#v", resourceTypes)
	}
	if loaded.Model.Source == nil || loaded.Model.Source.SolutionID != "futian-economic-analysis" || loaded.Model.Source.SolutionVersion != "0.6.1" {
		t.Fatalf("solution source metadata is missing: %#v", loaded.Model.Source)
	}
	if len(loaded.Model.Source.DomainReleases) != 1 || loaded.Model.Source.DomainReleases[0].Version != "0.2.0" || len(loaded.Model.Source.DomainReleases[0].Exports.Logic) != 6 {
		t.Fatalf("domain release provenance is incomplete: %#v", loaded.Model.Source.DomainReleases)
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
			foundLogic = logic.AppliesTo == "indicator-fact" && logic.Intent != "" && logic.Resolution.Kind == "deterministic" &&
				logic.Implementation == "deterministic_expression" && len(logic.Inputs) == 2 && logic.Inputs[0].Type == "number" &&
				logic.Output != nil && logic.Output.Name == "growth_delta_pp" && len(logic.Reads) == 2 && len(logic.Writes) == 1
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
	pack := loaded.Model.PolicyPacks[0]
	if pack.Domain != "economic_monitoring" || len(pack.LogicRefs) == 0 {
		t.Fatalf("policy pack projection is incomplete: %#v", pack)
	}
	var constraint *schema.LogicDef
	for i := range loaded.Model.Logic {
		if loaded.Model.Logic[i].ID == pack.LogicRefs[0] {
			constraint = &loaded.Model.Logic[i]
		}
	}
	if constraint == nil || constraint.LogicType != schema.LogicTypeConstraint || constraint.Intent == "" || constraint.Scope == nil || constraint.Scope.Domain != "economic_monitoring" {
		t.Fatalf("policy rule did not compile into a constraint logic: %#v", constraint)
	}
	if loaded.ContentHash == "" || len(loaded.Files) < 10 {
		t.Fatalf("solution provenance is incomplete: hash=%q files=%d", loaded.ContentHash, len(loaded.Files))
	}
}

// TestIndustryRelationCatalogProjection isolates the relation contract from
// unrelated validation of solution-specific property types.
func TestIndustryRelationCatalogProjection(t *testing.T) {
	paths, err := filepath.Glob("../../../solutions/domains/*/relations/*.yaml")
	if err != nil || len(paths) == 0 {
		t.Fatalf("relation catalogs unavailable: %v", err)
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var model schema.OntologyModel
			assets := []loadedSolutionAsset{
				{Kind: "OntologyProjection", Data: []byte("spec: {}")},
				{Kind: "RelationCatalog", Path: path, Data: data},
			}
			if err := compileSolutionDomain(&model, "test", assets); err != nil {
				t.Fatal(err)
			}
			if len(model.Relations) == 0 {
				t.Fatal("no relations projected")
			}
			for _, r := range model.Relations {
				if err := schema.ValidateRelationDefinition(r); err != nil {
					t.Error(err)
				}
			}
			t.Logf("projected %d complete relation definitions", len(model.Relations))
		})
	}
}
