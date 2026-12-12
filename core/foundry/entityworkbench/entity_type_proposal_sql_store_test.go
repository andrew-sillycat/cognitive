package entityworkbench

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func TestSQLEntityTypeProposalStorePersistsAcrossReopen(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "entity-proposals.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	store, err := NewSQLEntityTypeProposalStore(ctx, db, PipelineStoreSQLite)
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

	reopenedDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reopenedDB.Close()
	reopened, err := NewSQLEntityTypeProposalStore(ctx, reopenedDB, PipelineStoreSQLite)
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
