package km

import "testing"

func TestEvidenceRecord_StableFields(t *testing.T) {
	rec := EvidenceRecord{
		KnowledgeBaseID: "kb:tenant-a:ws-econ:economic-analysis",
		DocumentID:      "doc:tenant-a:report-2025-03",
		ChunkID:         "chunk-abc123",
		Content:         "金融业增速有所改善，主要受证券交易额回升等因素影响。",
		SourceLocator: SourceLocator{
			ArtifactID: "report-2025-03",
			Page:       12,
			Paragraph:  3,
		},
		LinkedObjectRefs: []string{"kos:economic-monitoring:industry:financial"},
		Classification:   "internal",
		TenantID:         "tenant-a",
		ContentHash:      "sha256:9a6d",
	}
	if rec.ChunkID == "" || rec.DocumentID == "" || rec.KnowledgeBaseID == "" {
		t.Fatal("business ids must be populated")
	}
	if rec.SourceLocator.ArtifactID == "" {
		t.Fatal("source locator artifact id required")
	}
	if len(rec.LinkedObjectRefs) == 0 {
		t.Fatal("at least one linked object ref required for evidence records")
	}
}

func TestEvidenceResult_IncludesCitation(t *testing.T) {
	res := EvidenceResult{
		ChunkID:   "chunk-abc123",
		Content:   "金融业增速有所改善……",
		Score:     0.91,
		MatchedBy: []string{"lexical", "vector"},
		Citation: Citation{
			DocumentID: "doc:tenant-a:report-2025-03",
			SourceLocator: SourceLocator{
				ArtifactID: "report-2025-03",
				Page:       12,
			},
		},
	}
	if res.Citation.DocumentID == "" || res.Citation.SourceLocator.ArtifactID == "" {
		t.Fatal("evidence result must carry a business citation, not a provider id")
	}
}
