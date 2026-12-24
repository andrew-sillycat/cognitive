package pipeline

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	foundrysnapshot "dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestLocalDocumentParserProviderContract(t *testing.T) {
	command := filepath.Clean(filepath.Join("..", "..", "doc-providers", "local-parser", "run"))
	if _, err := os.Stat(command); err != nil {
		t.Skipf("local parser provider is not checked out: %v", err)
	}
	var document bytes.Buffer
	archive := zip.NewWriter(&document)
	entry, err := archive.Create("ppt/slides/slide1.xml")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.WriteString(entry, `<p:sld xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"><a:p><a:r><a:t>标题</a:t></a:r></a:p><a:p><a:r><a:t>正文</a:t></a:r></a:p></p:sld>`)
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	provider, err := NewCommandDocumentParser(command, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	blocks, err := provider.ParseDocument(context.Background(), DocumentParseRequest{
		MediaType: "pptx", SourcePath: "/materials/briefing.pptx", DocumentDigest: "sha256:test", Content: document.Bytes(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(blocks) != 2 {
		t.Fatalf("local parser returned %d blocks, want 2: %#v", len(blocks), blocks)
	}
	if blocks[0]["text"] != "标题" || blocks[0]["block_kind"] != "heading" || blocks[0]["_source_slide"] != float64(1) {
		t.Fatalf("unexpected first slide block: %#v", blocks[0])
	}
	if blocks[1]["_source_path"] != "/materials/briefing.pptx" || blocks[1]["_document_digest"] != "sha256:test" || blocks[1]["_document_provider"] != "cognitive-local-document-parser" {
		t.Fatalf("provider contract did not bind immutable source evidence: %#v", blocks[1])
	}
}

func TestCommandDocumentParserCanonicalizesProviderOutput(t *testing.T) {
	command := writeDocumentProviderStub(t, `
case "$1" in
  parse) printf '%s' '{"provider":"mineru","provider_version":"3.4.4","blocks":[{"block_kind":"paragraph","text":"有效文本","_source_path":"temporary.pdf","_source_page":2,"_source_block":1,"_ocr_required":false}]}' ;;
  *) exit 2 ;;
esac`)
	provider, err := NewCommandDocumentParser(command, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	blocks, err := provider.ParseDocument(context.Background(), DocumentParseRequest{
		MediaType: "pdf", SourcePath: "/evidence/report.pdf", DocumentDigest: "sha256:abc", Content: []byte("%PDF"), Config: map[string]any{"parser": "auto"},
	})
	if err != nil || len(blocks) != 1 {
		t.Fatalf("parse provider result: blocks=%#v err=%v", blocks, err)
	}
	if blocks[0]["_source_path"] != "/evidence/report.pdf" || blocks[0]["_document_digest"] != "sha256:abc" || blocks[0]["_document_provider"] != "mineru" {
		t.Fatalf("provider output was not rebound to immutable source evidence: %#v", blocks[0])
	}
}

func TestCommandDocumentOCRMergesOnlyRequiredBlocks(t *testing.T) {
	command := writeDocumentProviderStub(t, `
case "$1" in
  ocr) cat >/dev/null; printf '%s' '{"provider":"paddleocr","provider_version":"3.7.0","results":[{"id":"7","text":"识别文本","confidence":0.97,"lines":[{"text":"识别文本","confidence":0.97}]}]}' ;;
  *) exit 2 ;;
esac`)
	provider, err := NewCommandDocumentOCR(command, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	encoded := base64.StdEncoding.EncodeToString([]byte("png"))
	blocks, err := provider.RecognizeDocument(context.Background(), []Row{
		{"text": "", "_source_block": 7, "_source_page": 1, "_ocr_required": true, "_ocr_image_base64": encoded},
		{"text": "原生文本", "_source_block": 8, "_source_page": 1, "_ocr_required": false},
	}, map[string]any{"languages": "zh-CN,en"})
	if err != nil {
		t.Fatal(err)
	}
	if blocks[0]["text"] != "识别文本" || blocks[0]["_ocr_status"] != "recognized" || blocks[0]["_ocr_provider"] != "paddleocr" {
		t.Fatalf("OCR result was not merged: %#v", blocks[0])
	}
	if _, exists := blocks[0]["_ocr_image_base64"]; exists || blocks[1]["_ocr_status"] != "not_required" {
		t.Fatalf("OCR evidence cleanup/status mismatch: %#v", blocks)
	}
}

func TestCommandDocumentOCRRejectsMissingImageEvidence(t *testing.T) {
	command := writeDocumentProviderStub(t, `exit 0`)
	provider, err := NewCommandDocumentOCR(command, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	_, err = provider.RecognizeDocument(context.Background(), []Row{{"_ocr_required": true}}, nil)
	if err == nil || !strings.Contains(err.Error(), "_ocr_image_base64") {
		t.Fatalf("missing OCR evidence must fail closed, got %v", err)
	}
}

func TestCommandDocumentOCRForcedVerificationPreservesParserText(t *testing.T) {
	command := writeDocumentProviderStub(t, `
case "$1" in
  ocr) cat >/dev/null; printf '%s' '{"provider":"paddleocr","provider_version":"3.7.0","results":[{"id":"3","text":"OCR 复核文本","confidence":0.91}]}' ;;
  *) exit 2 ;;
esac`)
	provider, err := NewCommandDocumentOCR(command, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	encoded := base64.StdEncoding.EncodeToString([]byte("png"))
	blocks := []Row{{
		"text": "MinerU 表格结构", "_source_block": 3, "_ocr_required": false, "_ocr_image_base64": encoded,
	}}
	preparePipelineDocumentOCRBlocks(blocks, map[string]any{"only_if_needed": false})
	result, err := provider.RecognizeDocument(context.Background(), blocks, map[string]any{"engine": "paddleocr", "languages": "zh-CN"})
	if err != nil {
		t.Fatal(err)
	}
	if result[0]["text"] != "MinerU 表格结构" || result[0]["_ocr_text"] != "OCR 复核文本" {
		t.Fatalf("forced OCR must preserve parser structure and attach verification text: %#v", result[0])
	}
}

func TestCommandDocumentExtractorBindsPublishedSchemaAndEvidence(t *testing.T) {
	command := writeDocumentProviderStub(t, `
case "$1" in
  extract)
    payload=$(cat)
    case "$payload" in *identity_fields*Finding*) ;; *) echo "schema contract missing" >&2; exit 3 ;; esac
    printf '%s' '{"provider":"local-schema","provider_version":"1.0.0","candidates":[{"chunk_id":"chunk-1","confidence":0.94,"properties":{"code":"F-01","name":"增长结论"}}]}'
    ;;
  *) exit 2 ;;
esac`)
	model := &schema.OntologyModel{Version: "0.2.0", EntityTypes: map[string]schema.EntityTypeDef{
		"Finding": {
			IdentityFields: []string{"code"},
			Properties: map[string]schema.PropertyDef{
				"code": {Type: "string", Required: true}, "name": {Type: "string"},
			},
		},
	}}
	provider, err := NewCommandDocumentExtractor(command, t.TempDir(), foundrysnapshot.Static{Model: model})
	if err != nil {
		t.Fatal(err)
	}
	rows, err := provider.ExtractDocumentCandidates(context.Background(), DocumentExtractRequest{
		Target:          OntologyTarget{Kind: "entity", Ref: "Finding", ModelVersion: "0.2.0"},
		Config:          map[string]any{"min_confidence": 0.7},
		DocumentContext: map[string]any{"tenant_id": "tenant-a"},
		Chunks: []Row{{
			"_chunk_id": "chunk-1", "_source_path": "/evidence/report.pdf", "_source_page": 2,
			"_source_row": 7, "_document_digest": "sha256:abc", "text": "指标保持增长。",
		}},
	})
	if err != nil || len(rows) != 1 {
		t.Fatalf("extract candidates: rows=%#v err=%v", rows, err)
	}
	if rows[0]["code"] != "F-01" || rows[0]["_target_ref"] != "Finding" || rows[0]["_source_path"] != "/evidence/report.pdf" || rows[0]["_extractor_provider"] != "local-schema" {
		t.Fatalf("schema/evidence binding mismatch: %#v", rows[0])
	}
}

func writeDocumentProviderStub(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "provider")
	content := "#!/bin/sh\nset -eu\n" + body + "\n"
	if err := os.WriteFile(path, []byte(content), 0o700); err != nil {
		t.Fatal(err)
	}
	return path
}
