package sceneview

import (
	"errors"
	"os"
	"slices"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func sampleService(t *testing.T) (*Service, *snapshot.Live) {
	t.Helper()
	data, err := os.ReadFile("../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml")
	if err != nil {
		t.Fatal(err)
	}
	m, err := loader.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	live := snapshot.NewLive(m)
	if err := supabase.Migrate(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	s, err := New(t.Context(), db, live)
	if err != nil {
		t.Fatal(err)
	}
	return s, live
}

func TestSceneViewsPublishedProjection(t *testing.T) {
	s, _ := sampleService(t)
	scope := Scope{Tenant: "tenant", Org: "branch"}
	ctx := t.Context()
	c, err := s.Read(ctx, scope, true)
	if err != nil || len(c.Views) != 2 || len(c.Entities) != 5 {
		t.Fatalf("catalog %+v %v", c, err)
	}
	v, r, err := s.Resolve(ctx, scope, c.Base, "collateral-lease", 1, "DD-001")
	if err != nil || len(r.Values) != 7 || r.Values["lease_info.has_waiver_letter"] != false || r.Evidence["lease_info.is_leased"] == "" {
		t.Fatalf("bad lease projection %+v %v", r, err)
	}
	if r.Values["prior_lien_fen"] != nil || r.Evidence["prior_lien_fen"] != "" {
		t.Fatal("disclosed sibling view values")
	}
	_, value, err := s.Resolve(ctx, scope, c.Base, "collateral-value", 1, "DD-002")
	if err != nil || value.Values["prior_lien_fen"] != int64(0) || value.Values["lease_info.is_leased"] != nil {
		t.Fatalf("bad value projection %+v %v", value, err)
	}
	if _, _, err := s.Resolve(ctx, scope, c.Base, v.ID, 1, "CON-001"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("wrong object %v", err)
	}

	cmd := Change{Base: c.Base, Action: "save", ID: v.ID, Entity: v.Entity, Name: "新草稿", Revision: 1, Fields: []string{"lease_info.has_waiver_letter", "asset_cert_no"}}
	updated, err := s.Change(ctx, scope, cmd)
	if err != nil || updated.ChangedID != v.ID {
		t.Fatalf("save %+v %v", updated, err)
	}
	if _, err := s.Change(ctx, scope, cmd); !errors.Is(err, ErrConflict) {
		t.Fatalf("stale save %v", err)
	}
	published, old, err := s.Resolve(ctx, scope, c.Base, v.ID, 1, r.ID)
	if err != nil || published.Name != v.Name || published.Revision != 1 || !slices.Equal(v.Fields, published.Fields) || len(old.Values) != 7 {
		t.Fatalf("exposed draft %+v %v", published, err)
	}
	if _, _, err := s.Resolve(ctx, scope, c.Base, v.ID, 2, r.ID); !errors.Is(err, ErrConflict) {
		t.Fatalf("consumed unpublished revision %v", err)
	}
	cmd.Action, cmd.Revision = "publish", 2
	if _, err = s.Change(ctx, scope, cmd); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Resolve(ctx, scope, c.Base, v.ID, 1, r.ID); !errors.Is(err, ErrConflict) {
		t.Fatalf("consumed obsolete revision %v", err)
	}
	latest, only, err := s.Resolve(ctx, scope, c.Base, v.ID, 3, r.ID)
	if err != nil || latest.Name != cmd.Name || !slices.Equal(latest.Fields, cmd.Fields) || len(only.Values) != 2 || len(only.Evidence) != 2 {
		t.Fatalf("published projection %+v %+v %v", latest, only, err)
	}
	if _, err = s.Change(ctx, scope, Change{Base: c.Base, ID: v.ID, Action: "delete", Revision: 3}); err != nil {
		t.Fatal(err)
	}
	reader, err := s.Read(ctx, scope, false)
	if err != nil || len(reader.Views) != 1 || reader.Views[0].ID != "collateral-value" {
		t.Fatalf("seed reappeared %+v %v", reader, err)
	}
	if _, _, err := s.Resolve(ctx, scope, c.Base, v.ID, 1, r.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("resolved deleted view %v", err)
	}
	cmd.Revision = 0
	if _, err := s.Change(ctx, scope, cmd); !errors.Is(err, ErrConflict) {
		t.Fatalf("revived deleted revision %v", err)
	}
}

func TestSceneViewValidationAndScope(t *testing.T) {
	s, snap := sampleService(t)
	ctx := t.Context()
	scope := Scope{Tenant: "A", Org: "East"}
	c, err := s.Read(ctx, scope, true)
	if err != nil {
		t.Fatal(err)
	}
	cmd := Change{Base: c.Base, Action: "publish", Entity: "CollateralAsset", Name: "申请材料"}
	for _, paths := range [][]string{nil, {"asset_cert_no", "asset_cert_no"}, {"lease_info"}, {"lease_info.source_anchor"}, {"lease_info.source_anchor.bbox"}, {"lease_info.invalid"}, {"contract_no"}} {
		cmd.Fields = paths
		if _, err := s.Change(ctx, scope, cmd); !errors.Is(err, ErrInvalid) {
			t.Fatalf("expected invalid fields %q: %v", paths, err)
		}
	}
	cmd.Fields = []string{"lease_info.source_anchor.file_name", "lease_info.is_leased"}
	d, err := s.Change(ctx, scope, cmd)
	if err != nil || d.ChangedID == "" {
		t.Fatalf("publish directly %v", err)
	}
	cmd.ID = d.ChangedID
	if _, err := s.Change(ctx, scope, cmd); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate create %v", err)
	}
	for _, other := range []Scope{{Tenant: "B", Org: "East"}, {Tenant: "A", Org: "West"}} {
		if _, _, err := s.Resolve(ctx, other, c.Base, cmd.ID, 1, "DD-001"); !errors.Is(err, ErrNotFound) {
			t.Fatalf("wrong scope %v", err)
		}
	}
	m := schema.CloneOntologyModel(snap.CurrentModel())
	m.Description += " same-version replacement"
	snap.SetModel(m)
	if _, _, err := s.Resolve(ctx, scope, c.Base, cmd.ID, 1, "DD-001"); !errors.Is(err, ErrConflict) {
		t.Fatalf("stale model read %v", err)
	}
	if _, err := s.Change(ctx, scope, cmd); !errors.Is(err, ErrConflict) {
		t.Fatalf("stale model write %v", err)
	}
}

func TestSameDomainDoesNotActivateFixtures(t *testing.T) {
	s, snap := sampleService(t)
	m := schema.CloneOntologyModel(snap.CurrentModel())
	m.Source = nil
	snap.SetModel(m)
	ctx := t.Context()
	scope := Scope{Tenant: "A", Org: "East"}
	c, err := s.Read(ctx, scope, true)
	if err != nil || len(c.Views) != 0 {
		t.Fatalf("seeded views for non-demo model: %+v, %v", c, err)
	}
	c, err = s.Change(ctx, scope, Change{Base: c.Base, Action: "publish", Entity: "CollateralAsset", Name: "押品", Fields: []string{"asset_cert_no"}})
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.Records(ctx, scope, c.Base, c.ChangedID, 1)
	if err != nil || p.Sample || len(p.Records) != 0 {
		t.Fatalf("leaked demo records for non-demo model: %+v, %v", p, err)
	}
}

func TestSceneViewCyclicStruct(t *testing.T) {
	m := &schema.OntologyModel{
		StructTypes: map[string]schema.StructTypeDef{"Node": {Fields: map[string]schema.StructFieldDef{
			"parent": {Type: "struct", StructRef: "Node"}, "id": {Type: "string"}, "other": {Type: "json"},
		}}},
		EntityTypes: map[string]schema.EntityTypeDef{"Tree": {Properties: map[string]schema.PropertyDef{
			"root": {Type: "struct", StructRef: "Node"}, "root.id": {Type: "string"},
		}}},
	}
	got := entities(m)
	if len(got) != 1 || len(got[0].Fields) != 1 || got[0].Fields[0].Path != "root.id" || got[0].Fields[0].Group != "Node" {
		t.Fatalf("invalid path expansion %+v", got)
	}
}

func TestSceneViewConcurrentSave(t *testing.T) {
	s, _ := sampleService(t)
	ctx := t.Context()
	scope := Scope{Tenant: "A", Org: "East"}
	c, err := s.Read(ctx, scope, true)
	if err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 2)
	for _, name := range []string{"甲", "乙"} {
		go func() {
			_, err := s.Change(ctx, scope, Change{Base: c.Base, Action: "save", ID: "collateral-value", Name: name, Entity: "CollateralAsset", Revision: 1, Fields: []string{"asset_cert_no"}})
			results <- err
		}()
	}
	first, second := <-results, <-results
	if !(first == nil && errors.Is(second, ErrConflict) || second == nil && errors.Is(first, ErrConflict)) {
		t.Fatalf("expected one conflict: %v %v", first, second)
	}
}
