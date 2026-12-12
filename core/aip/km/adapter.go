package km

import (
	"context"
	"fmt"
	"strings"

	"dintal.io/harvest/foundry/pipeline"
)

// PipelineArtifactStore 是 km 适配器需要的最小 artifact store 接口。
// 复用 cognitive.FilePipelineArtifactStore 的两个方法，避免 import 循环。
type PipelineArtifactStore interface {
	PutRows(ctx context.Context, runID, nodeID, port, artifactType string, rows []pipeline.Row) (pipeline.ArtifactRef, error)
	GetRows(ctx context.Context, artifact pipeline.ArtifactRef) ([]pipeline.Row, error)
}

// KnowledgeRAGSinkAdapter 实现 sink.knowledge-rag@1：消费 chunk_set，写入 KnowledgeStore。
type KnowledgeRAGSinkAdapter struct {
	store         KnowledgeStore
	artifactStore PipelineArtifactStore
}

func NewKnowledgeRAGSinkAdapter(store KnowledgeStore, artifactStore PipelineArtifactStore) *KnowledgeRAGSinkAdapter {
	return &KnowledgeRAGSinkAdapter{store: store, artifactStore: artifactStore}
}

// WithArtifactStore 注入运行时 artifact store。main.go 在装配链式 registry 前调用。
func (a *KnowledgeRAGSinkAdapter) WithArtifactStore(store PipelineArtifactStore) *KnowledgeRAGSinkAdapter {
	a.artifactStore = store
	return a
}

// configString 读取算子配置中的字符串字段；缺失或 nil 返回 ""，避免 fmt.Sprint(nil) 产生 "<nil>"。
func configString(config map[string]any, key string) string {
	value, ok := config[key]
	if !ok || value == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(value))
}

func (a *KnowledgeRAGSinkAdapter) Execute(ctx context.Context, req pipeline.RuntimeNodeRequest) (map[string][]pipeline.ArtifactRef, error) {
	kbID := configString(req.Node.Config, "knowledge_base_id")
	if kbID == "" {
		return nil, fmt.Errorf("km sink: knowledge_base_id is required")
	}
	tenantID := configString(req.Node.Config, "tenant_id")
	if tenantID == "" {
		tenantID = req.TenantID
	}
	documentID := configString(req.Node.Config, "document_id")
	if documentID == "" {
		return nil, fmt.Errorf("km sink: document_id is required")
	}
	artifactID := configString(req.Node.Config, "artifact_id")

	chunkArtifacts := req.Inputs["chunks"]
	if len(chunkArtifacts) == 0 {
		return nil, fmt.Errorf("km sink: chunks input is empty")
	}
	cfg := RecordConfig{
		KnowledgeBaseID: kbID,
		TenantID:        tenantID,
		WorkspaceID:     configString(req.Node.Config, "workspace_id"),
		DocumentID:      documentID,
		ArtifactID:      artifactID,
		Classification:  configString(req.Node.Config, "classification"),
		AssertionLevel:  configString(req.Node.Config, "assertion_level"),
		ReviewState:     configString(req.Node.Config, "review_state"),
	}
	cfg.LinkedObjectRefs = stringSliceConfig(req.Node.Config["linked_object_refs"])
	cfg.PeriodRefs = stringSliceConfig(req.Node.Config["period_refs"])

	var records []EvidenceRecord
	for _, artifact := range chunkArtifacts {
		rows, err := a.artifactStore.GetRows(ctx, artifact)
		if err != nil {
			return nil, fmt.Errorf("km sink: read chunks: %w", err)
		}
		for _, row := range rows {
			rec, err := RecordFromChunkRow(row, cfg)
			if err != nil {
				return nil, fmt.Errorf("km sink: build record: %w", err)
			}
			records = append(records, rec)
		}
	}
	kbName := configString(req.Node.Config, "knowledge_base_name")
	if kbName == "" {
		kbName = kbID
	}
	if err := a.store.EnsureKnowledgeBase(ctx, kbID, kbName); err != nil {
		return nil, fmt.Errorf("km sink: ensure kb: %w", err)
	}
	receipt, err := a.store.UpsertEvidence(ctx, records)
	if err != nil {
		return nil, fmt.Errorf("km sink: upsert: %w", err)
	}
	receiptRow := pipeline.Row{
		"knowledge_base_id": kbID,
		"document_id":       documentID,
		"accepted":          receipt.Accepted,
		"skipped":           receipt.Skipped,
		"chunk_ids":         receipt.ChunkIDs,
	}
	receiptArtifact, err := a.artifactStore.PutRows(ctx, req.RunID, req.Node.ID, "receipt", "write_receipt", []pipeline.Row{receiptRow})
	if err != nil {
		return nil, fmt.Errorf("km sink: write receipt: %w", err)
	}
	return map[string][]pipeline.ArtifactRef{"receipt": {receiptArtifact}}, nil
}

func stringSliceConfig(value any) []string {
	switch v := value.(type) {
	case []string:
		return append([]string(nil), v...)
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if s := strings.TrimSpace(fmt.Sprint(item)); s != "" {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}
