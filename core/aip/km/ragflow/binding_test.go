package ragflow

import (
	"context"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func newTestBindingStore(t *testing.T) *BindingStore {
	t.Helper()
	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatalf("open supabase: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	store, err := NewBindingStore(context.Background(), db)
	if err != nil {
		t.Fatalf("new binding store: %v", err)
	}
	return store
}

func TestBindingStore_UpsertAndGetByBusiness(t *testing.T) {
	store := newTestBindingStore(t)
	ctx := context.Background()
	b := ChunkBinding{
		BusinessChunkID:   "chunk-abc",
		RAGFlowDatasetID:  "ds-1",
		RAGFlowDocumentID: "doc-1",
		RAGFlowChunkID:    "chk-1",
		KnowledgeBaseID:   "kb:tenant-a:ws:economic-analysis",
		DocumentID:        "doc:tenant-a:report-2025-03",
		ContentHash:       "sha256:9a6d",
	}
	if err := store.Upsert(ctx, b); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	got, ok, err := store.GetByBusiness(ctx, "kb:tenant-a:ws:economic-analysis", "chunk-abc")
	if err != nil || !ok {
		t.Fatalf("get by business: %v ok=%v", err, ok)
	}
	if got.RAGFlowChunkID != "chk-1" || got.RAGFlowDocumentID != "doc-1" || got.RAGFlowDatasetID != "ds-1" {
		t.Fatalf("got = %+v", got)
	}
}

func TestBindingStore_ListByDocument(t *testing.T) {
	store := newTestBindingStore(t)
	ctx := context.Background()
	for i, cid := range []string{"chunk-a", "chunk-b", "chunk-c"} {
		if err := store.Upsert(ctx, ChunkBinding{
			BusinessChunkID: cid, RAGFlowDatasetID: "ds-1", RAGFlowDocumentID: "doc-1", RAGFlowChunkID: "chk-" + cid,
			KnowledgeBaseID: "kb:t:ws:e", DocumentID: "doc:t:report", ContentHash: "sha256:" + string(rune('a'+i)),
		}); err != nil {
			t.Fatalf("upsert %s: %v", cid, err)
		}
	}
	bindings, err := store.ListByDocument(ctx, "kb:t:ws:e", "doc:t:report")
	if err != nil {
		t.Fatalf("list by document: %v", err)
	}
	if len(bindings) != 3 {
		t.Fatalf("len = %d, want 3", len(bindings))
	}
}

func TestBindingStore_GetDocumentMapping_LazilyCreatesDatasetAndDocument(t *testing.T) {
	store := newTestBindingStore(t)
	ctx := context.Background()
	ds, doc, err := store.GetDocumentMapping(ctx, "kb:t:ws:e", "doc:t:report")
	if err != nil || ds != "" || doc != "" {
		t.Fatalf("first lookup should be empty: ds=%q doc=%q err=%v", ds, doc, err)
	}
}
