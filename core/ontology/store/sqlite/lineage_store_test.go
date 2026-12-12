package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"dintal.io/ontology/fact"
)

func TestLineageStoreLinksBothDirections(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, "file:"+filepath.Join(t.TempDir(), "lineage.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	s := NewLineageStore(db)
	if err := s.PutSource(ctx, &fact.Source{ID: "src-1", TenantID: "t-1", Kind: "document", URI: "s3://docs/a.pdf"}); err != nil {
		t.Fatal(err)
	}
	if err := s.PutEvidence(ctx, &fact.Evidence{ID: "ev-1", TenantID: "t-1", SourceID: "src-1", Locator: "page:2"}); err != nil {
		t.Fatal(err)
	}
	if err := s.LinkEvidence(ctx, &fact.EvidenceLink{ID: "link-1", TenantID: "t-1", FactID: "fact-1", EvidenceID: "ev-1"}); err != nil {
		t.Fatal(err)
	}
	got, err := s.EvidenceForFact(ctx, "t-1", "fact-1")
	if err != nil || len(got) != 1 || got[0].Locator != "page:2" {
		t.Fatalf("evidence lookup: %#v %v", got, err)
	}
	facts, err := s.FactsForEvidence(ctx, "t-1", "ev-1")
	if err != nil || len(facts) != 1 || facts[0] != "fact-1" {
		t.Fatalf("fact lookup: %#v %v", facts, err)
	}
}
