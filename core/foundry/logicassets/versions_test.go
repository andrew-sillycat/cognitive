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

func TestImmutableVersionsAndStructuredComparison(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "versions.db")
	open := func() (*sql.DB, *Store) {
		t.Helper()
		db, err := testsupabase.Open(t, path)

		if err != nil {
			t.Fatal(err)
		}
		db.SetMaxOpenConns(1)
		s, err := NewStore(ctx, db)
		if err != nil {
			t.Fatal(err)
		}
		return db, s
	}
	db, s := open()
	d, err := s.SaveDraft(ctx, "org", "alice", Draft{Definition: Definition{ID: "check", Name: "Check", Purpose: "validate", Contract: json.RawMessage(`{"inputs":[],"output":{"type":"Boolean"}}`), Implementation: Implementation{Kind: "rule", Config: json.RawMessage(`{"expression":"true","a/b~c":9007199254740993}`)}}})
	if err != nil {
		t.Fatal(err)
	}
	v, err := s.SaveVersion(ctx, "org", d.ID, "alice", "1.0.0", d.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if v.CreatedBy != "alice" || v.Revision != 1 {
		t.Fatal(v)
	}
	if _, err = s.SaveVersion(ctx, "org", d.ID, "bob", "1.0.0", d.Revision); !errors.Is(err, ErrConflict) {
		t.Fatalf("overwrote version: %v", err)
	}
	d.Implementation.Config = json.RawMessage(`{"expression":"false","a/b~c":9007199254740994}`)
	d, err = s.SaveDraft(ctx, "org", "bob", *d)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.SaveVersion(ctx, "org", d.ID, "alice", "2.0.0", 1); !errors.Is(err, ErrConflict) {
		t.Fatalf("accepted stale draft: %v", err)
	}
	if _, err = s.SaveVersion(ctx, "org", d.ID, "alice", "bad", d.Revision); !errors.Is(err, ErrInvalid) {
		t.Fatalf("bad version: %v", err)
	}
	if _, err = s.SaveVersion(ctx, "org", d.ID, "bob", "2.0.0", d.Revision); err != nil {
		t.Fatal(err)
	}
	db.Close()
	db, s = open()
	defer db.Close()
	old, err := s.GetVersion(ctx, "org", d.ID, "1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	if string(old.Implementation.Config) == string(d.Implementation.Config) {
		t.Fatal("draft edit changed snapshot")
	}
	if _, err = s.GetVersion(ctx, "other-org", d.ID, "1.0.0"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("version leaked")
	}
	items, err := s.ListVersions(ctx, "org", d.ID)
	if err != nil || len(items) != 2 {
		t.Fatalf("versions: %v %v", items, err)
	}
	changes, err := Compare(old.Definition, d.Definition)
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) != 2 || changes[0].Path != "/implementation/config/a~1b~0c" || changes[0].Before != json.Number("9007199254740993") {
		t.Fatalf("precision/path lost: %+v", changes)
	}
	if same, err := Compare(old.Definition, old.Definition); err != nil || len(same) != 0 {
		t.Fatal(same, err)
	}
	before := old.Definition
	after := old.Definition
	before.Tests = json.RawMessage(`{"cases":[null,{"input":"a"}]}`)
	after.Tests = json.RawMessage(`{"cases":[false]}`)
	changes, err = Compare(before, after)
	if err != nil || len(changes) != 2 || changes[0].Operation != "replace" || changes[1].Operation != "remove" {
		t.Fatalf("array/null diff: %+v %v", changes, err)
	}
}
