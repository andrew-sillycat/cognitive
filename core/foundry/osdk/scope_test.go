package osdk

import (
	"slices"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestGatePolarityAndRequiredFacts(t *testing.T) {
	model := &schema.OntologyModel{EntityTypes: map[string]schema.EntityTypeDef{
		"Facility": {Properties: map[string]schema.PropertyDef{"exposure": {}}},
		"Asset":    {Properties: map[string]schema.PropertyDef{"value": {}}},
	}}
	links := []Link{{Key: "covers", Forward: "covers", Reverse: "back", Sources: []string{"Asset"}, Targets: []string{"Facility"}}}
	rules := map[string]Rule{"RULE_LTV": {ID: "RULE_LTV", Host: "Asset", Joined: []string{"covers"}, Inputs: []schema.LogicPortDef{{Name: "exposure"}, {Name: "value"}}}}
	for text, want := range map[string]bool{"RULE_LTV == true": true, "RULE_LTV == false": false, "!RULE_LTV": false, "RULE_LTV": true} {
		def := schema.ActionDef{TargetEntity: "Facility", Preconditions: []string{text, "exposure > 0"}, AppliedLogics: []schema.AppliedLogicRef{{LogicID: "RULE_LTV"}}}
		action, issues := resolveAction(model, def, links, rules)
		if len(issues) > 0 || !slices.Equal(action.Gates, []Gate{{"RULE_LTV", want}}) || !slices.Equal(action.Conditions, []string{"exposure > 0"}) || action.Facts["RULE_LTV:value"] != (Fact{"covers", "back", "Asset"}) {
			t.Fatalf("%q: %+v %v", text, action, issues)
		}
		if _, issues = resolveAction(model, def, nil, rules); len(issues) == 0 {
			t.Error("missing relation accepted")
		}
		if _, issues = resolveAction(model, def, links, nil); len(issues) == 0 {
			t.Error("missing rule accepted")
		}
	}
}
func TestScopeNameCollisions(t *testing.T) {
	for name, cat := range map[string]Catalog{
		"reverse alias":       {Links: []Link{{Key: "one", Forward: "one", Reverse: "two"}, {Key: "two", Forward: "two", Reverse: "back"}}},
		"long tool":           {Objects: []Object{{Key: strings.Repeat("a", 61)}}},
		"ambiguous traversal": {Links: []Link{{Key: "foo__bar", Forward: "foo__bar", Reverse: "r1", Sources: []string{"Obj"}}, {Key: "bar", Forward: "bar", Reverse: "r2", Sources: []string{"Obj__foo"}}}},
		"duplicate API":       {Functions: []Function{{API: "calc"}, {API: "calc"}}},
	} {
		resolved := ResolvedApplication{Catalog: cat}
		if len(resolved.validate()) == 0 {
			t.Errorf("accepted %s", name)
		}
	}
}
