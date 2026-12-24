package pipeline

import (
	"context"
	"fmt"
	"strings"
	"testing"

	foundrysnapshot "dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestSchemaBoundChatDocumentExtractor_BindsCandidateToKnownChunkEvidence(t *testing.T) {
	model := &schema.OntologyModel{
		Version: "0.2.0",
		EntityTypes: map[string]schema.EntityTypeDef{"Finding": {
			IdentityFields: []string{"code"},
			Properties:     map[string]schema.PropertyDef{"code": {Type: "string", Required: true}, "name": {Type: "string"}},
		}},
	}
	chat := &recordingPipelineDocumentChat{response: "```json\n{\"candidates\":[{\"chunk_id\":\"chunk-001\",\"confidence\":0.91,\"properties\":{\"code\":\"F-01\",\"name\":\"增长结论\"}}]}\n```"}
	extractor := NewSchemaBoundChatDocumentExtractor(chat, foundrysnapshot.Static{Model: model})
	rows, err := extractor.ExtractDocumentCandidates(context.Background(), DocumentExtractRequest{
		Target: OntologyTarget{Kind: "entity", Ref: "Finding", ModelVersion: "0.2.0"},
		Config: map[string]any{"min_confidence": 0.65},
		Chunks: []Row{{"_chunk_id": "chunk-001", "_source_path": "/evidence/report.docx", "_source_page": 2, "_source_row": 8, "_source_block_start": 8, "_source_block_end": 9, "text": "指标保持增长。"}},
	})
	if err != nil || len(rows) != 1 {
		t.Fatalf("extract candidate: rows=%#v err=%v", rows, err)
	}
	if rows[0]["code"] != "F-01" || rows[0]["_source_path"] != "/evidence/report.docx" || rows[0]["_chunk_id"] != "chunk-001" || !strings.Contains(chat.prompt, "identity_fields") {
		t.Fatalf("schema or evidence binding was lost: row=%#v prompt=%s", rows[0], chat.prompt)
	}
}

func TestChunkPipelineDocument_EnforcesTokenBudgetAndEvidenceSpans(t *testing.T) {
	text := strings.Repeat("知识工程", 80)
	blocks := []Row{{
		"block_kind": "paragraph", "text": text, "_document_digest": "sha256:doc",
		"_source_path": "/evidence/a.md", "_source_page": 1, "_source_row": 1, "_source_block": 1,
		"_char_start": 0, "_char_end": len([]rune(text)), "heading_path": "测试",
	}}
	chunks := chunkPipelineDocument(blocks, "section-aware", 64)
	if len(chunks) < 2 {
		t.Fatalf("oversized block was not split: %#v", chunks)
	}
	for _, chunk := range chunks {
		if pipelineAnyInt(chunk["_token_estimate"], 0) > 64 || !pipelineValuePresent(chunk["_evidence_ref"]) {
			t.Fatalf("chunk exceeded budget or lost evidence: %#v", chunk)
		}
	}
}

func TestNormalizePipelineDocumentLayout_PreservesTableRowsAndCells(t *testing.T) {
	text := "行业\t增速\n金融业（占41.1%）\t19.8"
	blocks := []Row{{
		"block_kind": "table_row", "text": text, "_document_digest": "sha256:doc",
		"_source_path": "/evidence/a.pdf", "_source_page": 2, "_source_row": 4, "_source_block": 4,
	}}
	normalized := normalizePipelineDocumentLayout(blocks, "table-first")
	if len(normalized) != 1 || normalized[0]["text"] != text {
		t.Fatalf("layout destroyed table structure: %#v", normalized)
	}
	chunks := chunkPipelineDocument(normalized, "section-aware", 800)
	if len(chunks) != 1 || !strings.Contains(fmt.Sprint(chunks[0]["text"]), "金融业（占41.1%）\t19.8") {
		t.Fatalf("chunking destroyed table structure: %#v", chunks)
	}
}

type recordingPipelineDocumentChat struct {
	response string
	prompt   string
}

func (c *recordingPipelineDocumentChat) Chat(_ context.Context, prompt string) (string, error) {
	c.prompt = prompt
	return c.response, nil
}

func TestExtractorRejectsMissingCandidatesAndReservedProperties(t *testing.T) {
	model := &schema.OntologyModel{EntityTypes: map[string]schema.EntityTypeDef{"Finding": {}}}
	for _, reply := range []string{`{}`, `{"candidates":[{"chunk_id":"c1","confidence":0.9,"properties":{"_source_page":100}}]}`} {
		extractor := NewSchemaBoundChatDocumentExtractor(&recordingPipelineDocumentChat{response: reply}, foundrysnapshot.Static{Model: model})
		rows, err := extractor.ExtractDocumentCandidates(context.Background(), DocumentExtractRequest{
			Target: OntologyTarget{Kind: "entity", Ref: "Finding"},
			Chunks: []Row{{"_chunk_id": "c1", "text": "业务内容"}},
		})
		if err == nil || len(rows) != 0 {
			t.Errorf("invalid model response accepted: %s", reply)
		}
	}
}
