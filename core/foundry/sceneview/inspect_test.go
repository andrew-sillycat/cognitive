package sceneview

import (
	"slices"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestInspectModelAndCarryForward(t *testing.T) {
	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	active := &schema.OntologyModel{
		Domain:  "credit",
		Version: "1.0",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Asset": {
				Alias:          "押品",
				IdentityFields: []string{"id"},
				Properties: map[string]schema.PropertyDef{
					"id":         {Type: "string", Required: true},
					"appraised":  {Type: "money_fen"},
					"book_value": {Type: "money_fen"},
				},
			},
		},
	}
	live := snapshot.NewLive(active)
	svc, err := New(t.Context(), db, live)
	if err != nil {
		t.Fatal(err)
	}

	scope := Scope{Tenant: "t1", Org: "org1"}
	cat, err := svc.Read(t.Context(), scope, true)
	if err != nil {
		t.Fatal(err)
	}
	cat, err = svc.Change(t.Context(), scope, Change{
		Base: cat.Base, Action: "publish", ID: "v-safe", Name: "估值简表", Entity: "Asset", Fields: []string{"id", "appraised"},
	})
	if err != nil {
		t.Fatal(err)
	}
	cat, err = svc.Change(t.Context(), scope, Change{
		Base: cat.Base, Action: "publish", ID: "v-impacted", Name: "账面对比", Entity: "Asset", Fields: []string{"id", "book_value"},
	})
	if err != nil {
		t.Fatal(err)
	}

	candidate := schema.CloneOntologyModel(active)
	candidate.Version = "1.1"
	delete(candidate.EntityTypes["Asset"].Properties, "book_value")

	checks, err := svc.InspectModel(t.Context(), scope, active, candidate)
	if err != nil {
		t.Fatal(err)
	}
	if len(checks) != 2 {
		t.Fatalf("expected 2 view checks, got %d", len(checks))
	}
	if !slices.Equal(checks[0].BrokenFields, []string{"book_value"}) || len(checks[1].BrokenFields) != 0 {
		t.Fatalf("unexpected broken field checks: %+v", checks)
	}

	migrated, err := svc.CarryForward(t.Context(), scope, active, candidate)
	if err != nil {
		t.Fatal(err)
	}
	if migrated != 1 {
		t.Fatalf("expected 1 view migrated, got %d", migrated)
	}

	live.SetModel(candidate)
	nextCat, err := svc.Read(t.Context(), scope, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(nextCat.Views) != 1 || nextCat.Views[0].ID != "v-safe" {
		t.Fatalf("expected only v-safe on new base, got %+v", nextCat.Views)
	}
}
