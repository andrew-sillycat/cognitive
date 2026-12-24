package ontologydesign

import (
	"context"
	"reflect"
	"testing"

	"dintal.io/harvest/foundry/datasupply/domain"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type controlCatalog struct{}

func (controlCatalog) Get(_ context.Context, id string) (*domain.Dataset, error) {
	if id != "ledger" {
		return nil, nil
	}
	return &domain.Dataset{ID: id, DataSourceID: "upload", Status: domain.StatusParsed, Schema: domain.Schema{Fields: []domain.DatasetField{{Name: "from_entity_id", Type: "string"}, {Name: "to_entity_id", Type: "string"}}}}, nil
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

type joinCatalog struct{ saved *domain.Dataset }

func (c *joinCatalog) Get(ctx context.Context, id string) (*domain.Dataset, error) {
	if c.saved != nil && id == c.saved.ID {
		return c.saved, nil
	}
	return nil, nil
}
func (c *joinCatalog) Save(ctx context.Context, d *domain.Dataset) error {
	c.saved = d
	return d.Validate()
}

func TestRelationGeneratedTable(t *testing.T) {
	m := exampleModel()
	s := openStore(t, ":memory:", snapshot.NewLive(m))
	catalog := new(joinCatalog)
	s.WithRelationCatalog(catalog)
	doc := read(t, s, "a")
	rev := doc.Revision
	req := JoinTableRequest{Base: doc.Base, Revision: &rev, Source: "Company", Target: "Company"}
	rev++
	if _, err := s.GenerateJoinTable(t.Context(), "a", req); err != ErrConflict || catalog.saved != nil {
		t.Fatal("stale request created a dataset")
	}
	rev--
	b, err := s.GenerateJoinTable(t.Context(), "a", req)
	if err != nil {
		t.Fatal(err)
	}
	ds := catalog.saved
	if !doc.CanGenerateJoinTable || ds.ID != b.Dataset || ds.RowCount != 0 || ds.Schema.Fields[0].Type != "string" || b.SourceField != "from_code" || b.TargetField != "to_code" || read(t, s, "a").Revision != 0 {
		t.Fatal(ds)
	}
	m.Relations = []schema.RelationDef{{Type: "companyLink", Cardinality: "M:N", SourceEntity: "Company", TargetEntity: "Company", Mapping: b}}
	if v := snapshot.CheckRelationSources(t.Context(), m, catalog)["companyLink"]; v.Status != "empty" {
		t.Fatal(v)
	}
	ds.Schema.Fields[0].Type = "int64"
	if v := snapshot.CheckRelationSources(t.Context(), m, catalog)["companyLink"]; v.Status != "blocked" {
		t.Fatal(v)
	}
}
