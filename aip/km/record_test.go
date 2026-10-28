package km

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"dintal.io/harvest/foundry/pipeline"
)

func TestRecordFromChunkRow_MapsAllEvidenceFields(t *testing.T) {
	row := pipeline.Row{
		"_chunk_id":           "chunk-abc123",
		"_document_digest":    "sha256:docxyz",
		"_source_path":        "/inbox/report-2025-03.docx",
		"_source_page":        12,
		"_source_page_end":    12,
		"_source_row":         3,
		"_source_block_start": 7,
		"_source_block_end":   9,
		"_evidence_ref":       "/inbox/report-2025-03.docx#page=12&blocks=7-9",
		"text":                "金融业增速有所改善，主要受证券交易额回升等因素影响。",
		"heading_path":        "三、行业运行 / 金融业",
	}
	hash := sha256.Sum256([]byte(row["text"].(string)))
	expectedHash := "sha256:" + hex.EncodeToString(hash[:])

	rec, err := RecordFromChunkRow(row, RecordConfig{
		KnowledgeBaseID:  "kb:tenant-a:ws-econ:economic-analysis",
		TenantID:         "tenant-a",
		WorkspaceID:      "ws-econ",
		DocumentID:       "doc:tenant-a:report-2025-03",
		ArtifactID:       "report-2025-03",
		Classification:   "internal",
		LinkedObjectRefs: []string{"kos:economic-monitoring:industry:financial"},
	})
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if rec.ChunkID != "chunk-abc123" {
		t.Fatalf("chunk id = %q", rec.ChunkID)
	}
	if rec.ContentHash != expectedHash {
		t.Fatalf("content hash = %q, want %q", rec.ContentHash, expectedHash)
	}
	if rec.SourceLocator.ArtifactID != "report-2025-03" || rec.SourceLocator.Page != 12 || rec.SourceLocator.PageEnd != 12 {
		t.Fatalf("locator = %+v", rec.SourceLocator)
	}
	if rec.SourceLocator.EvidenceRef != "/inbox/report-2025-03.docx#page=12&blocks=7-9" {
		t.Fatalf("evidence ref = %q", rec.SourceLocator.EvidenceRef)
	}
	if rec.Content != "金融业增速有所改善，主要受证券交易额回升等因素影响。" {
		t.Fatalf("content = %q", rec.Content)
	}
	if rec.Classification != "internal" || rec.TenantID != "tenant-a" {
		t.Fatalf("security = %+v", rec)
	}
	if len(rec.LinkedObjectRefs) != 1 || rec.LinkedObjectRefs[0] != "kos:economic-monitoring:industry:financial" {
		t.Fatalf("linked refs = %+v", rec.LinkedObjectRefs)
	}
}

func TestRecordFromChunkRow_RequiresChunkIDAndContent(t *testing.T) {
	if _, err := RecordFromChunkRow(pipeline.Row{"text": "hi"}, RecordConfig{}); err == nil {
		t.Fatal("expected error on missing chunk id")
	}
	if _, err := RecordFromChunkRow(pipeline.Row{"_chunk_id": "c1"}, RecordConfig{}); err == nil {
		t.Fatal("expected error on missing content")
	}
}
