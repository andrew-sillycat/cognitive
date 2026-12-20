package factory

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// WorkbenchDocument 上传文档（契约 §5）。
type WorkbenchDocument struct {
	DocumentID       string      `json:"document_id"`
	Filename         string      `json:"filename"`
	Kind             string      `json:"kind"`   // spec_doc | data_table
	Status           string      `json:"status"` // parsing | parsed | failed
	ExtractedSummary string      `json:"extracted_summary,omitempty"`
	RowCount         int         `json:"row_count,omitempty"`
	Columns          []DocColumn `json:"columns"`
	Locator          string      `json:"locator,omitempty"`
}

// DocColumn 数据表列（契约 §5）。
type DocColumn struct {
	Name   string `json:"name"`
	Sample string `json:"sample"`
}

const workbenchDocumentLimit = 12 << 20

// UploadDocument keeps only the parsed preview in the session. It does not publish evidence or modify the ontology.
func (s *AIWorkbenchService) UploadDocument(ctx context.Context, sessionID, filename string, body io.Reader) (*WorkbenchDocument, error) {
	if sessionID == "default" {
		return nil, fmt.Errorf("%w: 请先创建独立会话再上传附件", ErrWorkbenchBadRequest)
	}
	if _, ok := s.store.GetSession(sessionID); !ok {
		return nil, ErrWorkbenchNotFound
	}
	data, err := io.ReadAll(io.LimitReader(body, workbenchDocumentLimit+1))
	if err != nil || len(bytes.TrimSpace(data)) == 0 || len(data) > workbenchDocumentLimit {
		return nil, fmt.Errorf("%w: 文件为空、读取失败或超过 12 MiB", ErrWorkbenchUnprocessable)
	}
	filename = filepath.Base(filename)
	doc := &WorkbenchDocument{DocumentID: newWorkbenchID("doc"), Filename: filename, Columns: []DocColumn{}}
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(filename)), ".")
	switch ext {
	case "csv", "tsv", "txt", "md":
		if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
			return nil, fmt.Errorf("%w: 需要 UTF-8 文本", ErrWorkbenchUnprocessable)
		}
		data = bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})
		if ext == "csv" || ext == "tsv" {
			doc.Kind = "data_table"
			if err := parseWorkbenchTable(doc, data, ext); err != nil {
				return nil, fmt.Errorf("%w: %v", ErrWorkbenchUnprocessable, err)
			}
		} else {
			doc.Kind = "spec_doc"
			doc.ExtractedSummary = previewText(string(data))
		}
	case "pdf", "docx", "pptx", "xlsx", "png", "jpg", "jpeg":
		digest := fmt.Sprintf("sha256:%x", sha256.Sum256(data))
		blocks, err := parseSourceBlocks(ctx, s.parser, s.ocr, ext, filename, digest, data)
		if errors.Is(err, ErrWorkbenchUnavailable) {
			return nil, err
		}
		if err != nil {
			return nil, fmt.Errorf("%w: 文档解析失败", ErrWorkbenchUnprocessable)
		}
		doc.Kind = "spec_doc"
		for i, block := range blocks {
			text, _ := block["text"].(string)
			if strings.TrimSpace(text) == "" {
				continue
			}
			doc.ExtractedSummary = previewText(text)
			doc.Locator = parsedEvidenceLocator(block, i+1)
			break
		}
	default:
		return nil, fmt.Errorf("%w: 不支持该文件格式", ErrWorkbenchUnprocessable)
	}
	if doc.Kind == "spec_doc" && doc.ExtractedSummary == "" {
		return nil, fmt.Errorf("%w: 未解析出正文", ErrWorkbenchUnprocessable)
	}
	doc.Status = "parsed"
	s.store.PutDocument(sessionID, doc)
	return doc, nil
}

func previewText(text string) string {
	text = strings.TrimSpace(text)
	for i := range text {
		if i >= 1200 {
			return text[:i] + "…"
		}
	}
	return text
}

func parseWorkbenchTable(doc *WorkbenchDocument, data []byte, ext string) error {
	reader := csv.NewReader(bytes.NewReader(data))
	if ext == "tsv" {
		reader.Comma = '\t'
	}
	header, err := reader.Read()
	if err != nil || len(header) > 4096 {
		return fmt.Errorf("表头无效或列数超过 4096")
	}
	for _, name := range header {
		if strings.TrimSpace(name) == "" {
			return fmt.Errorf("表头包含空列名")
		}
		doc.Columns = append(doc.Columns, DocColumn{Name: previewText(name)})
	}
	for {
		row, err := reader.Read()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if doc.RowCount == 0 {
			for i, value := range row {
				doc.Columns[i].Sample = previewText(value)
			}
		}
		doc.RowCount++
	}
}
