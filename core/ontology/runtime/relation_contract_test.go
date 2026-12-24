package runtime

import (
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"gopkg.in/yaml.v3"
)

func TestRelationContractAtImportAndActivation(t *testing.T) {
	model := testModel("2.0.0")
	rel := schema.RelationDef{
		Type: "successor", Alias: "车型更替", SourceEntity: "car_model", TargetEntity: "car_model",
		Direction: "directed", Cardinality: "1:N", ForwardLabel: "后续车型", ReverseLabel: "前代车型",
	}
	k := NewKernel(testModel("1.0.0"))
	for _, cardinality := range []string{"1:1", "1:N", "N:1", "M:N", "N:M", "1:M", "M:1", "one_to_one", "one_to_many", "many_to_one", "many_to_many"} {
		rel.Cardinality = cardinality
		model.Relations = []schema.RelationDef{rel}
		b, err := yaml.Marshal(model)
		if err != nil {
			t.Fatal(err)
		}
		parsed, err := loader.Parse(b)
		if err != nil {
			t.Fatalf("import %s: %v", cardinality, err)
		}
		if parsed.Relations[0].Cardinality != cardinality {
			t.Fatalf("changed declared cardinality %s", cardinality)
		}
		if err := k.Apply(parsed); err != nil {
			t.Fatalf("activate %s: %v", cardinality, err)
		}
	}
	before, history := k.Current(), len(k.History())
	for _, tc := range []struct {
		issue      string
		invalidate func(*schema.RelationDef)
	}{
		{"type_missing", func(r *schema.RelationDef) { r.Type = "" }},
		{"alias_missing", func(r *schema.RelationDef) { r.Alias = "  " }},
		{"source_missing", func(r *schema.RelationDef) { r.SourceEntity = "" }},
		{"target_missing", func(r *schema.RelationDef) { r.TargetEntity = "" }},
		{"source_ambiguous", func(r *schema.RelationDef) { r.SourceTypes = []string{"car_model"} }},
		{"target_dangling", func(r *schema.RelationDef) { r.TargetEntity = "unknown" }},
		{"cardinality_missing", func(r *schema.RelationDef) { r.Cardinality = "" }},
		{"cardinality_invalid", func(r *schema.RelationDef) { r.Cardinality = "0:N" }},
		{"direction_missing", func(r *schema.RelationDef) { r.Direction = "" }},
		{"direction_invalid", func(r *schema.RelationDef) { r.Direction = "unknown" }},
		{"forward_label_missing", func(r *schema.RelationDef) { r.ForwardLabel = " " }},
		{"reverse_label_missing", func(r *schema.RelationDef) { r.ReverseLabel = "" }},
		{"type_duplicate", nil},
	} {
		t.Run(tc.issue, func(t *testing.T) {
			model.Relations = []schema.RelationDef{rel}
			if tc.invalidate == nil {
				model.Relations = append(model.Relations, rel)
			} else {
				tc.invalidate(&model.Relations[0])
			}
			b, err := yaml.Marshal(model)
			if err != nil {
				t.Fatal(err)
			}
			want := "[relation." + tc.issue + "]"
			if _, err := loader.Parse(b); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("import: want %s, got %v", want, err)
			}
			if err := k.Apply(model); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("activation: want %s, got %v", want, err)
			}
			if k.Current() != before || len(k.History()) != history {
				t.Fatal("invalid relation replaced the active model or changed its history")
			}
		})
	}
}
