package entityworkbench

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func TestSQLEntityTypeProposalStorePersistsAcrossReopen(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "entity-proposals.db")
	db, err := testsupabase.Open(t, dbPath)

	if err != nil {
		t.Fatal(err)
	}
	store, err := NewSQLEntityTypeProposalStore(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	approvalID, err := store.CreateProposal(ctx, &EntityTypeProposal{Request: CreateEntityTypeRequest{
		Key: "Customer", Label: "客户", Domain: "sales", Description: "客户业务身份",
		PrimaryKey: &ObjectPrimaryKeyDef{Key: "customer_id", Label: "客户编号", Type: "string"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	reopenedDB, err := testsupabase.Open(t, dbPath)

	if err != nil {
		t.Fatal(err)
	}
	defer reopenedDB.Close()
	reopened, err := NewSQLEntityTypeProposalStore(ctx, reopenedDB)
	if err != nil {
		t.Fatal(err)
	}
	proposal, status, err := reopened.GetProposal(ctx, approvalID)
	if err != nil {
		t.Fatal(err)
	}
	if proposal == nil || status != "pending" || proposal.Request.Key != "Customer" || proposal.Request.Label != "客户" {
		t.Fatalf("proposal did not survive reopen: proposal=%+v status=%q", proposal, status)
	}
}
