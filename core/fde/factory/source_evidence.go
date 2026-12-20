package factory

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"dintal.io/harvest/fde/workspace"
	"dintal.io/harvest/foundry/pipeline"
)

type FactorySourceEvidence struct {
	ID        string `json:"id"`
	SourceRef string `json:"source_ref"`
	Locator   string `json:"locator,omitempty"`
	Excerpt   string `json:"excerpt,omitempty"`
	Digest    string `json:"digest,omitempty"`
	MediaType string `json:"media_type,omitempty"`
	CreatedBy string `json:"created_by,omitempty"`
	CreatedAt string `json:"created_at"`
}

type FactorySourceEvidenceRequest struct {
	ID        string `json:"id,omitempty"`
	SourceRef string `json:"source_ref"`
	Locator   string `json:"locator,omitempty"`
	Excerpt   string `json:"excerpt,omitempty"`
	Digest    string `json:"digest,omitempty"`
	MediaType string `json:"media_type,omitempty"`
	Actor     string `json:"-"`
}

// FactorySourceEvidenceExtractRequest turns a bounded text material into
// addressable evidence anchors. Binary/PDF/PPTX parsing belongs to the
// document pipeline adapters; this endpoint deliberately handles only text
// so it remains deterministic and safe in the local Factory.
type FactorySourceEvidenceExtractRequest struct {
	SourceRef  string `json:"source_ref"`
	MediaType  string `json:"media_type,omitempty"`
	Digest     string `json:"digest,omitempty"`
	Content    string `json:"content"`
	MaxAnchors int    `json:"max_anchors,omitempty"`
	Actor      string `json:"-"`
}

// FactorySourceEvidenceParseRequest accepts a bounded binary material and
// projects parser blocks into the same addressable evidence contract as text
// extraction. Larger production uploads should use the artifact pipeline and
// pass its immutable digest instead of embedding bytes in JSON.
type FactorySourceEvidenceParseRequest struct {
	SourceRef     string `json:"source_ref"`
	MediaType     string `json:"media_type"`
	Digest        string `json:"digest,omitempty"`
	ContentBase64 string `json:"content_base64"`
	MaxAnchors    int    `json:"max_anchors,omitempty"`
	Actor         string `json:"-"`
}

type FactorySourceEvidenceService struct {
	workspace *workspace.WorkspaceService
	parser    pipeline.DocumentParser
	ocr       pipeline.DocumentOCR
}

func NewFactorySourceEvidenceService(workspaceService *workspace.WorkspaceService) *FactorySourceEvidenceService {
	return &FactorySourceEvidenceService{workspace: workspaceService}
}

// WithDocumentParser connects the deterministic parser used by the ingestion
// pipeline to the Factory evidence inbox. It only emits source blocks; it
// never creates ontology candidates or mutates a release.
func (s *FactorySourceEvidenceService) WithDocumentParser(parser pipeline.DocumentParser) *FactorySourceEvidenceService {
	if s != nil {
		s.parser = parser
	}
	return s
}

// WithDocumentOCR attaches the same bounded OCR adapter used by the document
// pipeline. Factory evidence parsing invokes it only when parser blocks carry
// explicit OCR image evidence; native text never goes through a model.
func (s *FactorySourceEvidenceService) WithDocumentOCR(ocr pipeline.DocumentOCR) *FactorySourceEvidenceService {
	if s != nil {
		s.ocr = ocr
	}
	return s
}

func (s *FactorySourceEvidenceService) Add(ctx context.Context, workspaceID string, req FactorySourceEvidenceRequest) (*FactorySourceEvidence, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory source evidence service not configured")
	}
	workspaceID, sourceRef, locator := strings.TrimSpace(workspaceID), strings.TrimSpace(req.SourceRef), strings.TrimSpace(req.Locator)
	if workspaceID == "" || sourceRef == "" {
		return nil, fmt.Errorf("workspace id and source_ref are required")
	}
	excerpt := strings.TrimSpace(req.Excerpt)
	if len(sourceRef) > 500 || len(locator) > 500 || len(excerpt) > 8000 {
		return nil, fmt.Errorf("source evidence exceeds size limit")
	}
	id := strings.TrimSpace(req.ID)
	if id == "" {
		sum := sha256.Sum256([]byte(sourceRef + "|" + locator + "|" + excerpt))
		id = "evidence:" + hex.EncodeToString(sum[:])[:20]
	}
	item := &FactorySourceEvidence{ID: id, SourceRef: sourceRef, Locator: locator, Excerpt: excerpt, Digest: strings.TrimSpace(req.Digest), MediaType: strings.TrimSpace(req.MediaType), CreatedBy: strings.TrimSpace(req.Actor), CreatedAt: time.Now().UTC().Format(time.RFC3339)}
	encoded, err := json.Marshal(item)
	if err != nil {
		return nil, err
	}
	if err := s.workspace.PutCognition(ctx, workspaceID, "evidence", id, "source_evidence", string(encoded)); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *FactorySourceEvidenceService) List(ctx context.Context, workspaceID string) ([]FactorySourceEvidence, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory source evidence service not configured")
	}
	rows, err := s.workspace.ListCognitions(ctx, strings.TrimSpace(workspaceID), "evidence")
	if err != nil {
		return nil, err
	}
	items := make([]FactorySourceEvidence, 0, len(rows))
	for _, row := range rows {
		if row == nil || row.Key != "source_evidence" {
			continue
		}
		var item FactorySourceEvidence
		if err := json.Unmarshal([]byte(row.Value), &item); err != nil {
			return nil, fmt.Errorf("source evidence %s is invalid: %w", row.TargetID, err)
		}
		items = append(items, item)
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].CreatedAt < items[j].CreatedAt })
	return items, nil
}

// ExtractText persists one evidence item for each non-empty source line. A
// line locator is stable enough for pasted text and can later be replaced by
// a parser-specific page/paragraph locator without changing the candidate
// contract.
func (s *FactorySourceEvidenceService) ExtractText(ctx context.Context, workspaceID string, req FactorySourceEvidenceExtractRequest) ([]FactorySourceEvidence, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory source evidence service not configured")
	}
	sourceRef := strings.TrimSpace(req.SourceRef)
	content := strings.ReplaceAll(strings.TrimSpace(req.Content), "\r\n", "\n")
	content = strings.ReplaceAll(content, "\r", "\n")
	if strings.TrimSpace(workspaceID) == "" || sourceRef == "" || content == "" {
		return nil, fmt.Errorf("workspace id, source_ref and content are required")
	}
	if len(sourceRef) > 500 || len(content) > 2*1024*1024 {
		return nil, fmt.Errorf("source evidence content exceeds size limit")
	}
	limit := req.MaxAnchors
	if limit <= 0 || limit > 200 {
		limit = 200
	}
	digest := strings.TrimSpace(req.Digest)
	if digest == "" {
		sum := sha256.Sum256([]byte(content))
		digest = "sha256:" + hex.EncodeToString(sum[:])
	}
	items := make([]FactorySourceEvidence, 0, minInt(limit, 32))
	for lineNumber, raw := range strings.Split(content, "\n") {
		if len(items) >= limit {
			break
		}
		excerpt := strings.TrimSpace(raw)
		if excerpt == "" {
			continue
		}
		if len(excerpt) > 8000 {
			excerpt = excerpt[:8000]
		}
		item, err := s.Add(ctx, workspaceID, FactorySourceEvidenceRequest{
			SourceRef: sourceRef,
			Locator:   fmt.Sprintf("line:%d", lineNumber+1),
			Excerpt:   excerpt,
			Digest:    digest,
			MediaType: strings.TrimSpace(req.MediaType),
			Actor:     req.Actor,
		})
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	return items, nil
}

// ParseDocument runs a configured source parser and persists only non-empty
// blocks. Every locator is derived from parser coordinates and every item is
// bound to the original digest, so AI generation can cite the exact
// page/slide/sheet block it used.
func (s *FactorySourceEvidenceService) ParseDocument(ctx context.Context, workspaceID string, req FactorySourceEvidenceParseRequest) ([]FactorySourceEvidence, error) {
	if s == nil || s.workspace == nil || s.parser == nil {
		return nil, fmt.Errorf("factory document parser is not configured")
	}
	workspaceID, sourceRef, mediaType := strings.TrimSpace(workspaceID), strings.TrimSpace(req.SourceRef), strings.TrimSpace(req.MediaType)
	encoded := strings.TrimSpace(req.ContentBase64)
	if workspaceID == "" || sourceRef == "" || mediaType == "" || encoded == "" {
		return nil, fmt.Errorf("workspace id, source_ref, media_type and content_base64 are required")
	}
	if len(encoded) > 16*1024*1024 {
		return nil, fmt.Errorf("encoded source material exceeds 16 MiB")
	}
	content, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("decode source material: %w", err)
	}
	if len(content) == 0 || len(content) > 12*1024*1024 {
		return nil, fmt.Errorf("source material must be between 1 byte and 12 MiB")
	}
	digest := strings.TrimSpace(req.Digest)
	if digest == "" {
		sum := sha256.Sum256(content)
		digest = "sha256:" + hex.EncodeToString(sum[:])
	}
	blocks, err := parseSourceBlocks(ctx, s.parser, s.ocr, mediaType, sourceRef, digest, content)
	if err != nil {
		return nil, err
	}
	limit := req.MaxAnchors
	if limit <= 0 || limit > 1000 {
		limit = 1000
	}
	items := make([]FactorySourceEvidence, 0, minInt(limit, len(blocks)))
	for index, block := range blocks {
		if len(items) >= limit {
			break
		}
		excerpt := strings.TrimSpace(fmt.Sprint(block["text"]))
		if excerpt == "" || excerpt == "<nil>" {
			continue
		}
		if len(excerpt) > 8000 {
			excerpt = excerpt[:8000]
		}
		item, addErr := s.Add(ctx, workspaceID, FactorySourceEvidenceRequest{
			SourceRef: sourceRef, Locator: parsedEvidenceLocator(block, index+1), Excerpt: excerpt,
			Digest: digest, MediaType: mediaType, Actor: req.Actor,
		})
		if addErr != nil {
			return nil, addErr
		}
		items = append(items, *item)
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("document parser returned no addressable text blocks")
	}
	return items, nil
}

func parsedEvidenceLocator(block map[string]any, fallback int) string {
	parts := make([]string, 0, 5)
	for _, item := range []struct {
		key, label string
	}{
		{"_source_page", "page"}, {"_source_slide", "slide"}, {"_source_sheet", "sheet"}, {"_source_row", "row"}, {"_source_block", "block"},
	} {
		value := strings.TrimSpace(fmt.Sprint(block[item.key]))
		if value == "" || value == "<nil>" {
			continue
		}
		if number, ok := block[item.key].(float64); ok {
			value = fmt.Sprintf("%.0f", number)
		}
		parts = append(parts, item.label+":"+value)
	}
	if len(parts) == 0 {
		return fmt.Sprintf("block:%d", fallback)
	}
	return strings.Join(parts, "#")
}

func minInt(left, right int) int {
	if left < right {
		return left
	}
	return right
}

// parseSourceBlocks keeps the workspace and session upload paths on the same parser and OCR providers.
func parseSourceBlocks(ctx context.Context, parser pipeline.DocumentParser, ocr pipeline.DocumentOCR, mediaType, sourceRef, digest string, content []byte) ([]pipeline.Row, error) {
	if parser == nil {
		return nil, fmt.Errorf("%w: 未配置文档解析器", ErrWorkbenchUnavailable)
	}
	blocks, err := parser.ParseDocument(ctx, pipeline.DocumentParseRequest{MediaType: mediaType, SourcePath: sourceRef, DocumentDigest: digest, Content: content})
	if err != nil {
		return nil, err
	}
	needsOCR := false
	for _, block := range blocks {
		if required, _ := block["_ocr_required"].(bool); required {
			needsOCR = true
			break
		}
	}
	if needsOCR {
		if ocr == nil {
			return nil, fmt.Errorf("%w: 扫描件需要 OCR，当前未配置", ErrWorkbenchUnavailable)
		}
		blocks, err = ocr.RecognizeDocument(ctx, blocks, map[string]any{"engine": "auto", "languages": "zh-CN,en", "only_if_needed": true})
		if err != nil {
			return nil, fmt.Errorf("document OCR provider: %w", err)
		}
	}
	return blocks, nil
}
