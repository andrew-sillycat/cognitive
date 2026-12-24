package logicassets

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func TestDraftPersistenceAndConflict(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "logic.db")
	open := func() (*sql.DB, *Store) {
		t.Helper()
		db, err := testsupabase.Open(t, path)

		if err != nil {
			t.Fatal(err)
		}
		db.SetMaxOpenConns(1)
		s, err := NewStore(ctx, db)
		if err != nil {
			db.Close()
			t.Fatal(err)
		}
		return db, s
	}
	db, s := open()
	d := Draft{Definition: Definition{ID: "account_check", Name: "开户校验", SourceProject: "onboarding", Contract: json.RawMessage(`{"inputs":[{"name":"company","type":"Company"}],"output":{"type":"CheckResult"}}`), Implementation: Implementation{Kind: "orchestration", Config: json.RawMessage(`{"blocks":[{"id":"check","kind":"conditional","thenBlocks":[{"id":"extract","kind":"llm","taskPrompt":"核对材料"}]}],"output":"check"}`)}, Tests: json.RawMessage(`[{"input":{"company":"A"},"expected":false}]`)}}
	saved, err := s.SaveDraft(ctx, "enterprise", "alice", d)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Revision != 1 || saved.UpdatedBy != "alice" {
		t.Fatal(saved)
	}
	if _, err = s.SaveDraft(ctx, "enterprise", "bob", d); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate create: %v", err)
	}
	db.Close()
	db, s = open()
	defer db.Close()
	loaded, err := s.GetDraft(ctx, "enterprise", d.ID)
	if err != nil {
		t.Fatal(err)
	}
	if string(loaded.Implementation.Config) != string(d.Implementation.Config) || string(loaded.Tests) != string(d.Tests) {
		t.Fatal("editor graph or tests lost")
	}
	if _, err = s.GetDraft(ctx, "another-space", d.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("space isolation: %v", err)
	}
	stale := *loaded
	loaded.Name = "更新名称"
	updated, err := s.SaveDraft(ctx, "enterprise", "alice", *loaded)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Revision != 2 {
		t.Fatal(updated)
	}
	if _, err = s.SaveDraft(ctx, "enterprise", "bob", stale); !errors.Is(err, ErrConflict) {
		t.Fatalf("stale update: %v", err)
	}
	current, err := s.GetDraft(ctx, "enterprise", d.ID)
	if err != nil || current.Name != "更新名称" {
		t.Fatalf("lost update: %v %v", current, err)
	}
	for _, kind := range []string{"rule", "code", "orchestration"} {
		next := d
		next.ID = kind
		next.Implementation.Kind = kind
		if _, err = s.SaveDraft(ctx, "enterprise", "alice", next); err != nil {
			t.Fatal(err)
		}
	}
	invalid := d
	invalid.ID = "invalid"
	invalid.Implementation.Config = json.RawMessage(`null`)
	if _, err = s.SaveDraft(ctx, "enterprise", "alice", invalid); !errors.Is(err, ErrInvalid) {
		t.Fatalf("invalid config: %v", err)
	}
}
