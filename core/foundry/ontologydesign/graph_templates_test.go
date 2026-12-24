package ontologydesign

import (
	"slices"
	"testing"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestTemplateDraftAndPublish(t *testing.T) {
	m, err := loader.LoadYAML("../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, legacy := range []bool{false, true} {
		current := schema.CloneOntologyModel(m)
		if legacy {
			current.GraphReasoning = nil
		}
		live := snapshot.NewLive(current)
		svc := openStore(t, ":memory:", live)
		d := read(t, svc, "a")
		if d.Dirty || len(d.GraphTemplates) != 3 {
			t.Fatal("missing initial catalog")
		}
		p := schema.GraphReasoningPreset{
			ID: "control_cycles", Label: "循环控制", Algorithm: "cycles", Relations: []string{"actual_control"},
			LockedParameters: []string{"relations"}, Presentation: &schema.GraphReasoningPresentation{Placements: []string{"more", "inspector"}, Order: 2},
		}
		create := Change{Kind: "graph_template", Action: "create", Key: p.ID, Label: p.Label, GraphTemplate: &p}
		p.Relations = []string{"missing"}
		reject(t, svc, d, create, ErrInvalid)
		p.Relations = []string{"actual_control"}
		d = change(t, svc, d, create)
		reject(t, svc, d, create, ErrInvalid)
		if !d.Dirty || len(d.GraphTemplates) != 4 || !slices.Equal(d.AddedTemplates, []string{p.ID}) || len(read(t, svc, "b").GraphTemplates) != 3 {
			t.Fatal("draft leaked or lost default entries")
		}
		if legacy && current.GraphReasoning != nil || !legacy && len(current.GraphReasoning.Presets) != 3 {
			t.Fatal("draft mutated runtime model")
		}
		d = change(t, svc, d, Change{Kind: "graph_template", Action: "delete", Key: p.ID})
		if d.Dirty {
			t.Fatal("deleting a new draft must undo it")
		}
		d = change(t, svc, d, create)
		d = read(t, svc, "a")
		raw, err := svc.Export(t.Context(), "a", d.Base, d.Revision)
		if err != nil {
			t.Fatal(err)
		}
		after, err := loader.Parse(raw)
		if err != nil || after.GraphReasoning == nil || len(after.GraphReasoning.Presets) != 4 || !sameDefinition(p, after.GraphReasoning.Presets[3]) {
			t.Fatalf("roundtrip %v", err)
		}
		report, err := svc.Precheck(t.Context(), "a", "", d.Base, d.Revision)
		if err != nil || !report.Ready || len(report.Diffs) != 1 || report.Diffs[0].Kind != "graph_template" {
			t.Fatalf("precheck %+v %v", report, err)
		}
		outcome, err := svc.Publish(t.Context(), "a", "", "alice", PublishRequest{Base: d.Base, Revision: d.Revision})
		if err != nil {
			t.Fatal(err)
		}
		if outcome.Document.Dirty || len(live.CurrentModel().GraphReasoning.Presets) != 4 {
			t.Fatal("did not publish the new template")
		}
		reject(t, svc, outcome.Document, Change{Kind: "graph_template", Action: "delete", Key: p.ID}, ErrInvalid)
		p.Disabled = true
		change(t, svc, outcome.Document, Change{Kind: "graph_template", Action: "update", Key: p.ID, Label: p.Label, GraphTemplate: &p})
		if live.CurrentModel().GraphReasoning.Presets[3].Disabled {
			t.Fatal("offline draft leaked")
		}
	}
}
