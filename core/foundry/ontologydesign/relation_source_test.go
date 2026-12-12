package ontologydesign

import (
	"context"
	"reflect"
	"testing"

	"dintal.io/harvest/foundry/datasupply/domain"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/ontology/loader"
	"dintal.io/ontology/schema"
)

type controlCatalog struct{}

func (controlCatalog) Get(_ context.Context, id string) (*domain.Dataset, error) {
	if id != "ledger" {
		return nil, nil
	}
	return &domain.Dataset{ID: id, DataSourceID: "upload", Status: domain.StatusParsed, Schema: domain.Schema{Fields: []domain.DatasetField{{Name: "from_entity_id"}, {Name: "to_entity_id"}}}}, nil
}
func TestRelationSourceBindingPreservesPolicy(t *testing.T) {
	m, err := loader.LoadYAML("../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml")
	if err != nil {
		t.Fatal(err)
	}
	old := schema.CloneOntologyModel(m)
	s := openStore(t, ":memory:", snapshot.NewLive(m)).WithRelationCatalog(controlCatalog{})
	d := read(t, s, "a")
	for _, r := range d.Relations {
		if !r.CanBindSource || r.SourceCheck == nil || r.SourceCheck.Status != "blocked" {
			t.Fatalf("unexpected initial state: %+v", r)
		}
	}
	c := Change{Kind: "relation_source", Action: "update", Key: "actual_control", Mapping: &schema.RelationMappingDef{Mode: "join_table", Dataset: "missing", SourceField: "from_entity_id", TargetField: "to_entity_id"}}
	reject(t, s, d, c, ErrInvalid)
	c.Mapping.Dataset = "ledger"
	injected := c
	injected.Target = "NaturalPerson"
	reject(t, s, d, injected, ErrInvalid)
	stale := d
	d = change(t, s, d, c)
	reject(t, s, stale, c, ErrConflict)
	if d.Revision != 1 || !d.Dirty || read(t, s, "b").Revision != 0 {
		t.Fatal("wrong revision or tenant")
	}
	for _, r := range d.Relations {
		if r.Key == c.Key && (r.SourceCheck.Status != "empty" || !r.ReadOnly || r.AdjudicationMode != "human_only" || len(r.SourceTypes) != 2) {
			t.Fatalf("unexpected bound state: %+v", r)
		}
	}
	raw, err := s.Export(t.Context(), "a", d.Base, d.Revision)
	if err != nil {
		t.Fatal(err)
	}
	updated, err := loader.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	index, _ := findRelation(updated, c.Key)
	if !reflect.DeepEqual(updated.Relations[index].Mapping, c.Mapping) || !reflect.DeepEqual(m, old) {
		t.Fatal("binding lost or active changed")
	}
	published := openStore(t, ":memory:", snapshot.NewLive(updated)).WithRelationCatalog(controlCatalog{})
	reject(t, published, read(t, published, "a"), c, ErrInvalid)
}
