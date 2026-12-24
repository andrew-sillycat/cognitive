package logicassets

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/foundry/functions"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestLegacyMigrationPreservesVersionsDraftsAndSource(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "migration.db")
	db, err := testsupabase.Open(t, path)

	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	store, err := NewStore(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	source := functions.Definition{Spec: schema.FunctionSpec{DefinitionEnvelope: schema.DefinitionEnvelope{ID: "total", Name: "计算总额", Version: "1.0.0"}, Inputs: []schema.FunctionPort{{Name: "amount", Type: "number", Required: true, ValueTypeRef: "Amount", ValueTypeVersion: "1.0.0"}}, Outputs: []schema.FunctionPort{{Name: "result", Type: "number"}}}, Implementation: functions.Implementation{Kind: "expression", Source: "amount * 2"}, Revision: 3}
	definition, err := ConvertFunction("source-project-ns", "project-A", source)
	if err != nil {
		t.Fatal(err)
	}
	result, err := store.ImportLegacy(ctx, "org", "alice", definition)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Created || result.Draft.Revision != 1 || result.Version.Revision != 0 {
		t.Fatal(result)
	}
	var restored functions.Definition
	if err = json.Unmarshal(result.Draft.Origin.Payload, &restored); err != nil || restored.Spec.Inputs[0].ValueTypeRef != "Amount" || restored.Revision != 3 {
		t.Fatal("source lost", restored, err)
	}
	repeated, err := store.ImportLegacy(ctx, "org", "alice", definition)
	if err != nil || repeated.Created {
		t.Fatal("not idempotent", repeated, err)
	}
	edited := *result.Draft
	edited.Name = "已编辑的新资产"
	edited.Origin = nil
	updated, err := store.SaveDraft(ctx, "org", "alice", edited)
	if err != nil || updated.Origin == nil {
		t.Fatal("origin lost", updated, err)
	}
	source.Spec.Version = "2.0.0"
	source.Revision = 4
	source.Implementation.Source = "amount * 3"
	second, err := ConvertFunction("source-project-ns", "project-A", source)
	if err != nil {
		t.Fatal(err)
	}
	imported, err := store.ImportLegacy(ctx, "org", "alice", second)
	if err != nil || imported.Draft.Name != "已编辑的新资产" || imported.Draft.Revision != 2 {
		t.Fatal("draft overwritten", imported, err)
	}
	if imported.Version.Version != "2.0.0" || imported.Version.Origin.Version != "2.0.0" {
		t.Fatal(imported)
	}
	versions, err := store.ListVersions(ctx, "org", definition.ID)
	if err != nil || len(versions) != 2 {
		t.Fatal(versions, err)
	}
	source.Implementation.Source = "amount * 4"
	changed, err := ConvertFunction("source-project-ns", "project-A", source)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.ImportLegacy(ctx, "org", "alice", changed); !errors.Is(err, ErrConflict) {
		t.Fatal("immutable import overwritten", err)
	}
	if _, err = store.GetActive(ctx, "org", definition.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("migration auto-activated", err)
	}
	if _, err = store.GetDraft(ctx, "other-org", definition.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("migration crossed organization")
	}
	second.Origin.Digest = "bad"
	if _, err = store.ImportLegacy(ctx, "org", "alice", second); !errors.Is(err, ErrInvalid) {
		t.Fatal("bad provenance accepted", err)
	}
}

func TestLogicMigrationRetainsBoundariesAndUnknownVersion(t *testing.T) {
	source := schema.LogicDef{ID: "legacy", Name: "旧判断", Version: "old-release", Intent: "判断资格", Expression: "age > 17", Resolution: schema.ResolutionDef{Kind: schema.ResolutionDeterministic}, Scope: &schema.LogicScopeDef{Domain: "onboarding"}, Inputs: []schema.LogicPortDef{{Name: "age", Type: "Integer"}}, Output: &schema.LogicPortDef{Name: "decision", Type: "Boolean"}}
	d, err := ConvertLogic("org", source)
	if err != nil {
		t.Fatal(err)
	}
	if d.Origin.Version != "old-release" || d.Purpose != source.Intent {
		t.Fatal(d)
	}
	var config struct {
		Editor struct {
			MigrationIssues []string `json:"migrationIssues"`
		} `json:"editor"`
	}
	if err = json.Unmarshal(d.Implementation.Config, &config); err != nil || len(config.Editor.MigrationIssues) == 0 {
		t.Fatal("scope lost", err)
	}
}
