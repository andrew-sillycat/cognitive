package km

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"dintal.io/harvest/foundry/pipeline"
)

// RecordConfig 由 sink 算子配置提供。DocumentID 与 ArtifactID 通常从 pipeline
// 任务上下文派生；KnowledgeBaseID/TenantID/WorkspaceID 来自算子 config。
type RecordConfig struct {
	KnowledgeBaseID  string
	TenantID         string
	WorkspaceID      string
	DocumentID       string
	ArtifactID       string
	Classification   string
	LinkedObjectRefs []string
	PeriodRefs       []string
	MethodologyRefs  []string
	ReleaseRefs      []string
	AssertionLevel   string
	ReviewState      string
}

// RecordFromChunkRow 把 pipeline document.chunk@1 产出的 chunk 行翻译成 EvidenceRecord。
// 字段契约见 ingest_pipeline_document_runtime.go 的 chunkPipelineDocument。
func RecordFromChunkRow(row pipeline.Row, cfg RecordConfig) (EvidenceRecord, error) {
	chunkID, ok := pipelineStringField(row, "_chunk_id")
	if !ok || chunkID == "" {
		return EvidenceRecord{}, fmt.Errorf("km: chunk row missing _chunk_id")
	}
	content, ok := pipelineStringField(row, "text")
	if !ok || content == "" {
		return EvidenceRecord{}, fmt.Errorf("km: chunk row %s missing text", chunkID)
	}
	digest := sha256.Sum256([]byte(content))
	loc := SourceLocator{
		ArtifactID:  cfg.ArtifactID,
		Page:        pipelineAnyInt(row["_source_page"], 0),
		PageEnd:     pipelineAnyInt(row["_source_page_end"], 0),
		Row:         pipelineAnyInt(row["_source_row"], 0),
		BlockStart:  pipelineAnyInt(row["_source_block_start"], 0),
		BlockEnd:    pipelineAnyInt(row["_source_block_end"], 0),
		EvidenceRef: pipelineStringFieldOrEmpty(row, "_evidence_ref"),
	}
	headingPath := pipelineStringFieldOrEmpty(row, "heading_path")
	title := headingPath
	if title == "" {
		title = chunkID
	}
	return EvidenceRecord{
		KnowledgeBaseID:  cfg.KnowledgeBaseID,
		DocumentID:       cfg.DocumentID,
		ChunkID:          chunkID,
		Content:          content,
		ContentHash:      "sha256:" + hex.EncodeToString(digest[:]),
		Title:            title,
		SourceLocator:    loc,
		LinkedObjectRefs: append([]string(nil), cfg.LinkedObjectRefs...),
		PeriodRefs:       append([]string(nil), cfg.PeriodRefs...),
		MethodologyRefs:  append([]string(nil), cfg.MethodologyRefs...),
		ReleaseRefs:      append([]string(nil), cfg.ReleaseRefs...),
		TenantID:         cfg.TenantID,
		WorkspaceID:      cfg.WorkspaceID,
		Classification:   cfg.Classification,
		AssertionLevel:   cfg.AssertionLevel,
		ReviewState:      cfg.ReviewState,
	}, nil
}

// pipelineAnyInt 容错解析 pipeline.Row 中的整型字段（int/int64/float64/string）。
func pipelineAnyInt(value any, fallback int) int {
	switch v := value.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case string:
		var n int
		_, err := fmt.Sscanf(v, "%d", &n)
		if err != nil {
			return fallback
		}
		return n
	}
	return fallback
}

// pipelineStringField 取 row 中字符串字段。键缺失或值为 nil 时返回 ok=false。
// 仅 string 类型被识别；其他类型回退到 fmt.Sprint 的字符串化结果。
func pipelineStringField(row pipeline.Row, key string) (string, bool) {
	value, exists := row[key]
	if !exists || value == nil {
		return "", false
	}
	if s, ok := value.(string); ok {
		return strings.TrimSpace(s), true
	}
	return strings.TrimSpace(fmt.Sprint(value)), true
}

// pipelineStringFieldOrEmpty 取字符串字段，缺失或 nil 返回空串。
func pipelineStringFieldOrEmpty(row pipeline.Row, key string) string {
	s, _ := pipelineStringField(row, key)
	return s
}
