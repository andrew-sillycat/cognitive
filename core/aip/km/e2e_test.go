package km_test

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/aip/km"
	"dintal.io/harvest/aip/km/ragflow"
	"dintal.io/harvest/foundry/pipeline"
)

// TestKnowledgeRAG_FullVerticalSlice wires the real ragflow.Store against a fake
// RAGFlow HTTP server, then drives the sink adapter with realistic chunk rows and
// asserts retrieval returns business IDs and citations — not RAGFlow internal IDs.
//
// This test lives in package km_test (not km) so it can import the ragflow
// subpackage without forming an import cycle (ragflow already imports km).
// The trade-off is that the test-artifact helper in km (NewFileArtifactStoreForTest,
// lowercase) is not accessible here, so a minimal PipelineArtifactStore is
// inlined below.
func TestKnowledgeRAG_FullVerticalSlice(t *testing.T) {
	fake := newE2EFake()
	srv := httptest.NewServer(fake.handler())
	defer srv.Close()

	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatalf("open supabase: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	bindings, err := ragflow.NewBindingStore(context.Background(), db)
	if err != nil {
		t.Fatalf("binding store: %v", err)
	}
	store := ragflow.NewStore(srv.URL, "tok", bindings)

	artifactStore, err := newE2EArtifactStore(filepath.Join(t.TempDir(), "artifacts"))
	if err != nil {
		t.Fatalf("artifact store: %v", err)
	}
	adapter := km.NewKnowledgeRAGSinkAdapter(store, artifactStore)

	chunks := []pipeline.Row{
		{"_chunk_id": "chunk-fin-1", "text": "金融业增速有所改善，主要受证券交易额回升等因素影响。", "_source_page": 12, "_source_page_end": 12, "_source_block_start": 7, "_source_block_end": 9, "_evidence_ref": "report-2025-03#page=12&blocks=7-9", "heading_path": "三、行业运行 / 金融业"},
		{"_chunk_id": "chunk-fin-2", "text": "证券交易额增速回升，拉动金融业整体表现。", "_source_page": 12, "_source_page_end": 12, "_source_block_start": 10, "_source_block_end": 12, "_evidence_ref": "report-2025-03#page=12&blocks=10-12", "heading_path": "三、行业运行 / 金融业"},
	}
	chunkArtifact, err := artifactStore.PutRows(context.Background(), "run-e2e", "chunk-node", "chunks", "chunk_set", chunks)
	if err != nil {
		t.Fatalf("put chunks: %v", err)
	}

	node := pipeline.DefinitionNode{
		ID: "rag-sink",
		Config: map[string]any{
			"knowledge_base_id":   "kb:tenant-a:ws-econ:economic-analysis",
			"knowledge_base_name": "economic-analysis",
			"tenant_id":           "tenant-a",
			"workspace_id":        "ws-econ",
			"document_id":         "doc:tenant-a:report-2025-03",
			"artifact_id":         "report-2025-03",
			"classification":      "internal",
			"linked_object_refs":  []string{"kos:economic-monitoring:industry:financial"},
		},
	}
	desc := pipeline.OperatorDescriptor{Kind: "sink", Outputs: []pipeline.PortDef{{Name: "receipt", Type: "write_receipt"}}}
	out, err := adapter.Execute(context.Background(), pipeline.RuntimeNodeRequest{
		RunID: "run-e2e", TaskID: "task-e2e", TenantID: "tenant-a",
		Node: node, Descriptor: desc,
		Inputs: map[string][]pipeline.ArtifactRef{"chunks": {chunkArtifact}},
	})
	if err != nil {
		t.Fatalf("sink execute: %v", err)
	}
	receiptRows, err := artifactStore.GetRows(context.Background(), out["receipt"][0])
	if err != nil {
		t.Fatalf("get receipt: %v", err)
	}
	// accepted serializes as float64 after JSON round-trip
	if receiptRows[0]["accepted"] != float64(2) {
		t.Fatalf("accepted = %v, want 2", receiptRows[0]["accepted"])
	}

	results, err := store.Search(context.Background(), km.SearchRequest{
		KnowledgeBaseID: "kb:tenant-a:ws-econ:economic-analysis",
		Query:           "金融业改善原因", TopK: 5,
	})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("expected retrieval results")
	}
	for _, r := range results {
		if r.ChunkID == "" || r.DocumentID == "" {
			t.Fatalf("result leaked provider id or missing business id: %+v", r)
		}
		if r.Citation.DocumentID == "" {
			t.Fatalf("result missing citation: %+v", r)
		}
		// must never expose ragflow internal ids (chk-, ds-, doc-)
		if hasRAGFlowPrefix(r.ChunkID) {
			t.Fatalf("chunk id looks like a ragflow id: %q", r.ChunkID)
		}
	}
}

func hasRAGFlowPrefix(s string) bool {
	return strings.HasPrefix(s, "chk-") || strings.HasPrefix(s, "ds-") || strings.HasPrefix(s, "doc-")
}

// e2eFake is a minimal fake RAGFlow HTTP server for the e2e test.
type e2eFake struct {
	mu         sync.Mutex
	dsCounter  int
	docCounter int
	chkCounter int
	chunks     map[string]string // content -> ragflowChunkID
}

func newE2EFake() *e2eFake { return &e2eFake{chunks: map[string]string{}} }

func (f *e2eFake) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/datasets", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			f.mu.Lock()
			f.dsCounter++
			id := "ds-" + strconv.Itoa(f.dsCounter)
			f.mu.Unlock()
			writeE2EJSON(w, map[string]any{"code": 0, "data": map[string]any{"id": id, "name": "kb", "chunk_method": "naive"}})
			return
		}
		writeE2EJSON(w, map[string]any{"code": 0, "data": []any{}})
	})
	mux.HandleFunc("/api/v1/datasets/", func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Query().Get("type") == "empty":
			f.mu.Lock()
			f.docCounter++
			id := "doc-" + strconv.Itoa(f.docCounter)
			f.mu.Unlock()
			writeE2EJSON(w, map[string]any{"code": 0, "data": []map[string]string{{"id": id, "name": "doc"}}})
		case r.Method == http.MethodPost && strings.Contains(r.URL.Path, "/chunks"):
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			content, _ := body["content"].(string)
			f.mu.Lock()
			f.chkCounter++
			id := "chk-" + strconv.Itoa(f.chkCounter)
			f.chunks[content] = id
			f.mu.Unlock()
			writeE2EJSON(w, map[string]any{"code": 0, "data": map[string]any{"chunk": map[string]any{"id": id, "content": content}}})
		case r.Method == http.MethodDelete:
			writeE2EJSON(w, map[string]any{"code": 0})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})
	mux.HandleFunc("/api/v1/retrieval", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		hits := []map[string]any{}
		for content, id := range f.chunks {
			hits = append(hits, map[string]any{"id": id, "content": content, "document_id": "doc-1", "dataset_id": "ds-1", "similarity": 0.9, "docnm_kwd": "report-2025-03"})
			break
		}
		f.mu.Unlock()
		writeE2EJSON(w, map[string]any{"code": 0, "data": map[string]any{"chunks": hits}})
	})
	return mux
}

func writeE2EJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

// e2eArtifactStore is a minimal PipelineArtifactStore for the e2e test, mirroring
// the JSON-file-backed testhelper inside the km package. Inlined here because
// NewFileArtifactStoreForTest is package-private and the e2e test must live in
// km_test to avoid an import cycle through ragflow -> km.
type e2eArtifactStore struct {
	root string
	mu   sync.Mutex
}

func newE2EArtifactStore(root string) (*e2eArtifactStore, error) {
	if err := os.MkdirAll(root, 0o750); err != nil {
		return nil, err
	}
	return &e2eArtifactStore{root: root}, nil
}

func (s *e2eArtifactStore) PutRows(_ context.Context, runID, nodeID, port, artifactType string, rows []pipeline.Row) (pipeline.ArtifactRef, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if rows == nil {
		rows = []pipeline.Row{}
	}
	raw, err := json.Marshal(rows)
	if err != nil {
		return pipeline.ArtifactRef{}, err
	}
	dir := filepath.Join(s.root, runID, nodeID)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return pipeline.ArtifactRef{}, err
	}
	digest := sha256Hex(raw)
	name := fmt.Sprintf("%s-%s.json", port, digest)
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, raw, 0o640); err != nil {
		return pipeline.ArtifactRef{}, err
	}
	return pipeline.ArtifactRef{
		URI:    "artifact://pipeline/" + runID + "/" + nodeID + "/" + port + "/" + digest,
		Type:   artifactType,
		Digest: "sha256:" + digest,
		Count:  int64(len(rows)),
	}, nil
}

func (s *e2eArtifactStore) GetRows(_ context.Context, artifact pipeline.ArtifactRef) ([]pipeline.Row, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	parts := splitE2EArtifactURI(artifact.URI)
	if len(parts) != 4 {
		return nil, fmt.Errorf("bad artifact uri %q", artifact.URI)
	}
	runID, nodeID, port, digest := parts[0], parts[1], parts[2], parts[3]
	path := filepath.Join(s.root, runID, nodeID, port+"-"+digest+".json")
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var rows []pipeline.Row
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, err
	}
	return rows, nil
}

func splitE2EArtifactURI(uri string) []string {
	const prefix = "artifact://pipeline/"
	if len(uri) <= len(prefix) {
		return nil
	}
	rest := uri[len(prefix):]
	var parts []string
	start := 0
	for i := 0; i < len(rest); i++ {
		if rest[i] == '/' {
			parts = append(parts, rest[start:i])
			start = i + 1
		}
	}
	parts = append(parts, rest[start:])
	return parts
}

func sha256Hex(b []byte) string {
	h := sha256.New()
	h.Write(b)
	return fmt.Sprintf("%x", h.Sum(nil))
}
