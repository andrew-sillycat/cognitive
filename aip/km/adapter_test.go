package km

import (
	"context"
	"path/filepath"
	"testing"

	"dintal.io/harvest/foundry/pipeline"
)

// stubStore is a minimal KnowledgeStore for adapter tests.
type stubStore struct {
	ensured   map[string]bool
	upserted  []EvidenceRecord
	deleted   []string
	healthErr error
}

func (s *stubStore) EnsureKnowledgeBase(_ context.Context, kbID, _ string) error {
	if s.ensured == nil {
		s.ensured = map[string]bool{}
	}
	s.ensured[kbID] = true
	return nil
}
func (s *stubStore) UpsertEvidence(_ context.Context, records []EvidenceRecord) (UpsertReceipt, error) {
	s.upserted = append(s.upserted, records...)
	return UpsertReceipt{Accepted: len(records), ChunkIDs: chunkIDsOf(records)}, nil
}
func (s *stubStore) DeleteByDocument(_ context.Context, _, docID string) error {
	s.deleted = append(s.deleted, docID)
	return nil
}
func (s *stubStore) Search(context.Context, SearchRequest) ([]EvidenceResult, error) {
	return nil, nil
}
func (s *stubStore) Health(_ context.Context) error { return s.healthErr }

func chunkIDsOf(records []EvidenceRecord) []string {
	out := make([]string, 0, len(records))
	for _, r := range records {
		out = append(out, r.ChunkID)
	}
	return out
}

func TestKnowledgeRAGSinkAdapter_UpsertsChunksAndReturnsReceipt(t *testing.T) {
	store := &stubStore{}
	artifactStore, err := newTestArtifactStore(t)
	if err != nil {
		t.Fatalf("artifact store: %v", err)
	}
	adapter := NewKnowledgeRAGSinkAdapter(store, artifactStore)

	chunks := []pipeline.Row{
		{"_chunk_id": "chunk-a", "text": "金融业改善。", "_source_page": 12, "_source_block_start": 1, "_source_block_end": 2, "_evidence_ref": "report#page=12&blocks=1-2"},
		{"_chunk_id": "chunk-b", "text": "证券交易额回升。", "_source_page": 13, "_source_block_start": 3, "_source_block_end": 4, "_evidence_ref": "report#page=13&blocks=3-4"},
	}
	chunkArtifact, err := artifactStore.PutRows(context.Background(), "run-1", "chunk-node", "chunks", "chunk_set", chunks)
	if err != nil {
		t.Fatalf("put chunks: %v", err)
	}

	node := pipeline.DefinitionNode{
		ID: "rag-sink",
		Config: map[string]any{
			"knowledge_base_id": "kb:t:ws:e",
			"tenant_id":         "t",
			"workspace_id":      "ws",
			"document_id":       "doc:t:report-2025-03",
			"artifact_id":       "report-2025-03",
			"classification":    "internal",
		},
	}
	desc := pipeline.OperatorDescriptor{Kind: "sink", Outputs: []pipeline.PortDef{{Name: "receipt", Type: "write_receipt"}}}
	req := pipeline.RuntimeNodeRequest{
		RunID: "run-1", TaskID: "task-1", TenantID: "t",
		Node: node, Descriptor: desc,
		Inputs: map[string][]pipeline.ArtifactRef{"chunks": {chunkArtifact}},
	}
	out, err := adapter.Execute(context.Background(), req)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	receipts := out["receipt"]
	if len(receipts) != 1 {
		t.Fatalf("receipt artifacts = %d, want 1", len(receipts))
	}
	rows, err := artifactStore.GetRows(context.Background(), receipts[0])
	if err != nil {
		t.Fatalf("get receipt rows: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("receipt rows = %d, want 1", len(rows))
	}
	if got := rows[0]["accepted"]; got != float64(2) {
		t.Fatalf("accepted = %v, want 2", got)
	}
	if len(store.upserted) != 2 {
		t.Fatalf("store upserted = %d, want 2", len(store.upserted))
	}
}

func newTestArtifactStore(t *testing.T) (PipelineArtifactStore, error) {
	t.Helper()
	return NewFileArtifactStoreForTest(filepath.Join(t.TempDir(), "artifacts"))
}

func TestKnowledgeRAGSinkAdapter_MissingConfigErrors(t *testing.T) {
	store := &stubStore{}
	artifactStore, err := newTestArtifactStore(t)
	if err != nil {
		t.Fatalf("artifact store: %v", err)
	}
	adapter := NewKnowledgeRAGSinkAdapter(store, artifactStore)

	// missing knowledge_base_id entirely (key absent)
	desc := pipeline.OperatorDescriptor{Kind: "sink", Outputs: []pipeline.PortDef{{Name: "receipt", Type: "write_receipt"}}}
	_, err = adapter.Execute(context.Background(), pipeline.RuntimeNodeRequest{
		RunID: "run-1", TaskID: "task-1", TenantID: "t",
		Node: pipeline.DefinitionNode{ID: "rag-sink", Config: map[string]any{
			"document_id": "doc:t:r",
		}},
		Descriptor: desc,
		Inputs:     map[string][]pipeline.ArtifactRef{"chunks": {{URI: "artifact://pipeline/run-1/n/chunks/x", Type: "chunk_set", Digest: "sha256:x"}}},
	})
	if err == nil {
		t.Fatal("expected error when knowledge_base_id is missing")
	}

	// missing document_id entirely (key absent)
	_, err = adapter.Execute(context.Background(), pipeline.RuntimeNodeRequest{
		RunID: "run-1", TaskID: "task-1", TenantID: "t",
		Node: pipeline.DefinitionNode{ID: "rag-sink", Config: map[string]any{
			"knowledge_base_id": "kb:t:ws:e",
		}},
		Descriptor: desc,
		Inputs:     map[string][]pipeline.ArtifactRef{"chunks": {{URI: "artifact://pipeline/run-1/n/chunks/x", Type: "chunk_set", Digest: "sha256:x"}}},
	})
	if err == nil {
		t.Fatal("expected error when document_id is missing")
	}
}
