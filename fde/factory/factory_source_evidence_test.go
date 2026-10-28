package factory

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"

	"dintal.io/harvest/foundry/pipeline"
)

type factoryEvidenceParserFunc func(context.Context, pipeline.DocumentParseRequest) ([]pipeline.Row, error)

func (f factoryEvidenceParserFunc) ParseDocument(ctx context.Context, req pipeline.DocumentParseRequest) ([]pipeline.Row, error) {
	return f(ctx, req)
}

type factoryEvidenceOCRFunc func(context.Context, []pipeline.Row, map[string]any) ([]pipeline.Row, error)

func (f factoryEvidenceOCRFunc) RecognizeDocument(ctx context.Context, blocks []pipeline.Row, config map[string]any) ([]pipeline.Row, error) {
	return f(ctx, blocks, config)
}

func TestFactorySourceEvidencePersistsAddressableExcerpt(t *testing.T) {
	_, workspaces, workspaceID := newFactoryReleaseTestService(t)
	service := NewFactorySourceEvidenceService(workspaces)
	item, err := service.Add(context.Background(), workspaceID, FactorySourceEvidenceRequest{SourceRef: "制度.pdf", Locator: "page:3#line:12", Excerpt: "合同金额超过阈值时需要复核", MediaType: "application/pdf"})
	if err != nil || item.ID == "" {
		t.Fatalf("add evidence = %+v err=%v", item, err)
	}
	items, err := service.List(context.Background(), workspaceID)
	if err != nil || len(items) != 1 || items[0].Locator != "page:3#line:12" {
		t.Fatalf("list evidence = %+v err=%v", items, err)
	}
}

func TestFactorySourceEvidenceExtractTextCreatesStableLineAnchors(t *testing.T) {
	_, workspaces, workspaceID := newFactoryReleaseTestService(t)
	service := NewFactorySourceEvidenceService(workspaces)
	items, err := service.ExtractText(context.Background(), workspaceID, FactorySourceEvidenceExtractRequest{
		SourceRef: "制度.md",
		Content:   "第一条\n\n第二条\n第三条",
		Actor:     "builder",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 || items[0].Locator != "line:1" || items[1].Locator != "line:3" || items[2].Locator != "line:4" {
		t.Fatalf("extracted anchors = %#v", items)
	}
	if items[0].Digest == "" || items[0].CreatedBy != "builder" {
		t.Fatalf("anchor metadata = %#v", items[0])
	}
}

func TestFactorySourceEvidenceParseDocumentPersistsParserCoordinates(t *testing.T) {
	_, workspaces, workspaceID := newFactoryReleaseTestService(t)
	service := NewFactorySourceEvidenceService(workspaces).WithDocumentParser(factoryEvidenceParserFunc(func(_ context.Context, req pipeline.DocumentParseRequest) ([]pipeline.Row, error) {
		if req.SourcePath != "briefing.pptx" || req.DocumentDigest != "sha256:brief" {
			t.Fatalf("parser request lost source binding: %#v", req)
		}
		return []pipeline.Row{{"text": "标题", "_source_page": 2, "_source_slide": 2, "_source_block": 7}}, nil
	}))
	items, err := service.ParseDocument(context.Background(), workspaceID, FactorySourceEvidenceParseRequest{
		SourceRef: "briefing.pptx", MediaType: "pptx", Digest: "sha256:brief",
		ContentBase64: base64.StdEncoding.EncodeToString([]byte("pptx")), Actor: "builder",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Locator != "page:2#slide:2#block:7" || items[0].Excerpt != "标题" || items[0].CreatedBy != "builder" {
		t.Fatalf("parsed evidence = %#v", items)
	}
}

func TestFactorySourceEvidenceParseDocumentRunsOCRForScannedBlocks(t *testing.T) {
	_, workspaces, workspaceID := newFactoryReleaseTestService(t)
	ocrCalled := false
	service := NewFactorySourceEvidenceService(workspaces).
		WithDocumentParser(factoryEvidenceParserFunc(func(_ context.Context, _ pipeline.DocumentParseRequest) ([]pipeline.Row, error) {
			return []pipeline.Row{{"text": "", "_source_page": 4, "_source_block": 2, "_ocr_required": true, "_ocr_image_base64": "cG5n"}}, nil
		})).
		WithDocumentOCR(factoryEvidenceOCRFunc(func(_ context.Context, blocks []pipeline.Row, config map[string]any) ([]pipeline.Row, error) {
			ocrCalled = true
			if config["only_if_needed"] != true {
				t.Fatalf("OCR should run only for missing text: %#v", config)
			}
			blocks[0]["text"] = "扫描页文本"
			return blocks, nil
		}))
	items, err := service.ParseDocument(context.Background(), workspaceID, FactorySourceEvidenceParseRequest{
		SourceRef: "scan.pdf", MediaType: "pdf", Digest: "sha256:scan", ContentBase64: base64.StdEncoding.EncodeToString([]byte("pdf")),
	})
	if err != nil || !ocrCalled || len(items) != 1 || items[0].Excerpt != "扫描页文本" || items[0].Locator != "page:4#block:2" {
		t.Fatalf("OCR evidence = %#v err=%v called=%v", items, err, ocrCalled)
	}
}

func TestFactorySourceEvidenceRejectsScannedBlocksWithoutOCR(t *testing.T) {
	_, workspaces, workspaceID := newFactoryReleaseTestService(t)
	service := NewFactorySourceEvidenceService(workspaces).WithDocumentParser(factoryEvidenceParserFunc(func(_ context.Context, _ pipeline.DocumentParseRequest) ([]pipeline.Row, error) {
		return []pipeline.Row{{"text": "", "_ocr_required": true}}, nil
	}))
	_, err := service.ParseDocument(context.Background(), workspaceID, FactorySourceEvidenceParseRequest{SourceRef: "scan.pdf", MediaType: "pdf", ContentBase64: base64.StdEncoding.EncodeToString([]byte("pdf"))})
	if err == nil || !strings.Contains(err.Error(), "requiring OCR") {
		t.Fatalf("missing OCR provider must fail closed, got %v", err)
	}
}
