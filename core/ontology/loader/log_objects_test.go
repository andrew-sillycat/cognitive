package loader_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/modelcheck"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestLogObjectPack(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "ontology"), 0755); err != nil {
		t.Fatal(err)
	}
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("manifest.yaml", `name: review
version: "1.0"
industry: banking
model_pack_type: l1_solution_package
cognitive_domains: [{key: credit, label: Credit}]
entities: [Facility]
log_object_types_file: ontology/history.yaml
`)
	write("ontology/entities-test.yaml", `entities:
  Facility:
    alias: Facility
    cognitive_domain: credit
    identity: {fields: [id]}
    properties:
      id: {type: string}
`)
	write("ontology/history.yaml", `host_object_types:
  - namespace: harvest
    object_type: GapItem
    properties:
      status: {enum: [open, resolved], initial: true, on_change: true}
log_object_types:
  - id: gap_history
    version: "1.0"
    source: {namespace: harvest, object_type: GapItem, property: status}
    kind: state_transition
    capture: {initial: true, on_change: true}
    retention_class: sealed
    read_policy: gap_read
    semantics:
      terminal_values: [resolved]
      rework_transitions: [{from: resolved, to: open}]
`)
	p, err := loader.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Model.HostObjectTypes) != 1 || len(p.Model.LogObjectTypes) != 1 || p.Model.LogObjectTypes[0].RetentionClass != "sealed" {
		t.Fatal("lost log declarations")
	}
	for name, edit := range map[string]func(*schema.OntologyModel){
		"duplicate": func(m *schema.OntologyModel) {
			d := m.LogObjectTypes[0]
			d.ID = "duplicate"
			m.LogObjectTypes = append(m.LogObjectTypes, d)
		},
		"enum":     func(m *schema.OntologyModel) { m.LogObjectTypes[0].Semantics.TerminalValues[0] = "unknown" },
		"property": func(m *schema.OntologyModel) { m.LogObjectTypes[0].Source.Property = "wrong" },
		"initial": func(m *schema.OntologyModel) {
			props := m.HostObjectTypes[0].Properties
			state := props["status"]
			state.Initial = false
			props["status"] = state
		},
		"edge": func(m *schema.OntologyModel) {
			s := &m.LogObjectTypes[0].Semantics
			s.ReworkTransitions = append(s.ReworkTransitions, s.ReworkTransitions[0])
		},
		"write": func(m *schema.OntologyModel) {
			m.Actions = []schema.ActionDef{{ID: "change", TargetEntity: "gap_history"}}
		},
		"link": func(m *schema.OntologyModel) {
			m.Actions = []schema.ActionDef{{ID: "change", Effects: []schema.ActionEffectDef{{Target: "history_gap_history"}}}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			m := schema.CloneOntologyModel(p.Model)
			edit(m)
			for _, i := range modelcheck.ValidateModel(m).Issues {
				if i.Code == "log_object.invalid" {
					return
				}
			}
			t.Fatal("invalid declaration accepted")
		})
	}
}
