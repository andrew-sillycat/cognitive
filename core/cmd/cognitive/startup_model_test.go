package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func TestEmptyWorkspaceDoesNotInstallOrHideAModel(t *testing.T) {
	ctx := context.Background()
	db, err := testsupabase.Open(t, "")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := supabase.Migrate(ctx, db); err != nil {
			t.Fatal(err)
		}
		model, templates, err := startupModel(ctx, db, "")
		if err != nil {
			t.Fatal(err)
		}
		if model == nil || len(model.EntityTypes) != 0 || len(templates) != 0 {
			t.Fatal("unexpected model or template in empty workspace")
		}
		active, err := snapshot.NewModelPackService(db, snapshot.NewLive(model), t.TempDir()).GetActive(ctx)
		if err != nil || active != nil {
			t.Fatalf("unexpected active pack: %+v, %v", active, err)
		}
	}
	path := filepath.Join(t.TempDir(), "ontology.yaml")
	if err := os.WriteFile(path, []byte("version: 1.0.0\ndomain: x\nentity_types: {}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := startupModel(ctx, db, path); err == nil || !strings.Contains(err.Error(), "at least one entity_type") {
		t.Fatalf("empty pack must fail validation: %v", err)
	}
	pack := filepath.Join("..", "..", defaultModelPack)
	model, _, err := startupModel(ctx, db, pack)
	if err != nil || len(model.EntityTypes) == 0 {
		t.Fatalf("load explicit pack: %v", err)
	}
	if _, _, err := startupModel(ctx, db, ""); err == nil || !strings.Contains(err.Error(), "already contains") {
		t.Fatalf("empty startup must reject installed definitions: %v", err)
	}
	entities, err := supabase.NewSchemaStore(db).ListEntityTypes(ctx)
	if err != nil || len(entities) != len(model.EntityTypes) {
		t.Fatalf("definitions changed after refused startup: count=%d err=%v", len(entities), err)
	}
}
