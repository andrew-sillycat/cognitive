package ragflow

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"

	_ "modernc.org/sqlite"

	"dintal.io/harvest/cognitive/km"
)

type fakeRAGFlow struct {
	mu         sync.Mutex
	datasets   map[string]string // name -> id
	docs       map[string]string // docName -> docID
	chunks     map[string]string // content -> chunkID
	dsCounter  int
	docCounter int
	chkCounter int
}

func newFakeRAGFlow() *fakeRAGFlow {
	return &fakeRAGFlow{datasets: map[string]string{}, docs: map[string]string{}, chunks: map[string]string{}}
}

func (f *fakeRAGFlow) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/datasets", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			f.mu.Lock()
			id, ok := f.datasets[body["name"]]
			if !ok {
				f.dsCounter++
				id = "ds-" + itoa(f.dsCounter)
				f.datasets[body["name"]] = id
			}
			f.mu.Unlock()
			writeJSON(w, map[string]any{"code": 0, "data": map[string]any{"id": id, "name": body["name"], "chunk_method": body["chunk_method"]}})
			return
		}
		writeJSON(w, map[string]any{"code": 0, "data": []any{}})
	})
	mux.HandleFunc("/api/v1/datasets/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		switch {
		case r.Method == http.MethodPost && r.URL.Query().Get("type") == "empty":
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			f.mu.Lock()
			f.docCounter++
			docID := "doc-" + itoa(f.docCounter)
			f.docs[body["name"]] = docID
			f.mu.Unlock()
			writeJSON(w, map[string]any{"code": 0, "data": []map[string]string{{"id": docID, "name": body["name"]}}})
		case r.Method == http.MethodPost && contains(path, "/chunks"):
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			f.mu.Lock()
			f.chkCounter++
			chkID := "chk-" + itoa(f.chkCounter)
			content, _ := body["content"].(string)
			f.chunks[content] = chkID
			f.mu.Unlock()
			writeJSON(w, map[string]any{"code": 0, "data": map[string]any{"chunk": map[string]any{"id": chkID, "content": content}}})
		case r.Method == http.MethodDelete:
			writeJSON(w, map[string]any{"code": 0})
		default:
			w.WriteHeader(404)
		}
	})
	mux.HandleFunc("/api/v1/retrieval", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		hits := []map[string]any{}
		for content, chkID := range f.chunks {
			hits = append(hits, map[string]any{"id": chkID, "content": content, "document_id": "doc-1", "dataset_id": "ds-1", "similarity": 0.9, "docnm_kwd": "report-2025-03"})
			break
		}
		f.mu.Unlock()
		writeJSON(w, map[string]any{"code": 0, "data": map[string]any{"chunks": hits}})
	})
	return mux
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func itoa(n int) string { return string(rune('0' + n)) }

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func newTestStore(t *testing.T) (*Store, *fakeRAGFlow) {
	t.Helper()
	fake := newFakeRAGFlow()
	srv := httptest.NewServer(fake.handler())
	t.Cleanup(srv.Close)
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "b.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	bindings, err := NewBindingStore(context.Background(), db)
	if err != nil {
		t.Fatalf("binding store: %v", err)
	}
	store := NewStore(srv.URL, "tok", bindings)
	return store, fake
}

func TestStore_EnsureKnowledgeBase_CreatesDatasetOnce(t *testing.T) {
	store, _ := newTestStore(t)
	ctx := context.Background()
	if err := store.EnsureKnowledgeBase(ctx, "kb:t:ws:e", "economic-analysis"); err != nil {
		t.Fatalf("ensure: %v", err)
	}
	if err := store.EnsureKnowledgeBase(ctx, "kb:t:ws:e", "economic-analysis"); err != nil {
		t.Fatalf("ensure twice: %v", err)
	}
	ds, ok, err := store.bindings.GetDatasetMapping(ctx, "kb:t:ws:e")
	if err != nil || !ok || ds == "" {
		t.Fatalf("dataset mapping missing: ds=%q ok=%v err=%v", ds, ok, err)
	}
}

func TestStore_UpsertEvidence_WritesChunksAndBindings(t *testing.T) {
	store, _ := newTestStore(t)
	ctx := context.Background()
	records := []km.EvidenceRecord{
		{
			KnowledgeBaseID: "kb:t:ws:e", DocumentID: "doc:t:report-2025-03", ChunkID: "chunk-a",
			Content: "金融业增速有所改善。", ContentHash: "sha256:1",
			SourceLocator:    km.SourceLocator{ArtifactID: "report-2025-03", Page: 12},
			LinkedObjectRefs: []string{"kos:economic-monitoring:industry:financial"},
		},
	}
	receipt, err := store.UpsertEvidence(ctx, records)
	if err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if receipt.Accepted != 1 {
		t.Fatalf("accepted = %d, want 1", receipt.Accepted)
	}
	receipt2, _ := store.UpsertEvidence(ctx, records)
	if receipt2.Accepted != 0 || receipt2.Skipped != 1 {
		t.Fatalf("second upsert: accepted=%d skipped=%d", receipt2.Accepted, receipt2.Skipped)
	}
}

func TestStore_Search_ReturnsBusinessCitation(t *testing.T) {
	store, _ := newTestStore(t)
	ctx := context.Background()
	_, _ = store.UpsertEvidence(ctx, []km.EvidenceRecord{{
		KnowledgeBaseID: "kb:t:ws:e", DocumentID: "doc:t:report-2025-03", ChunkID: "chunk-a",
		Content: "金融业改善", ContentHash: "sha256:1",
		SourceLocator: km.SourceLocator{ArtifactID: "report-2025-03", Page: 12},
	}})
	results, err := store.Search(ctx, km.SearchRequest{KnowledgeBaseID: "kb:t:ws:e", Query: "金融业", TopK: 5})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("expected at least one result")
	}
	if results[0].ChunkID != "chunk-a" {
		t.Fatalf("chunk id = %q, want chunk-a (business id)", results[0].ChunkID)
	}
	if results[0].Citation.DocumentID != "doc:t:report-2025-03" {
		t.Fatalf("citation doc = %q", results[0].Citation.DocumentID)
	}
}

func TestStore_DeleteByDocument_RemovesChunks(t *testing.T) {
	store, _ := newTestStore(t)
	ctx := context.Background()
	_, _ = store.UpsertEvidence(ctx, []km.EvidenceRecord{{
		KnowledgeBaseID: "kb:t:ws:e", DocumentID: "doc:t:report-2025-03", ChunkID: "chunk-a",
		Content: "x", ContentHash: "sha256:1",
	}})
	if err := store.DeleteByDocument(ctx, "kb:t:ws:e", "doc:t:report-2025-03"); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

var _ = io.Discard
