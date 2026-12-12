package factingestion

import "context"

// EvidenceLinker 是 factingestion 对证据节点写入的最小接口。
// 装配层用 adapter 把 cognitive.EvidenceService 包装成此接口注入。
type EvidenceLinker interface {
	CreateNode(ctx context.Context, input *EvidenceNodeInput) (nodeID string, err error)
	LinkToEntity(ctx context.Context, entityType, entityID, nodeID string, confidence float64) error
}

// EvidenceNodeInput 创建证据节点的输入。
type EvidenceNodeInput struct {
	DefID      string
	SourceURI  string
	ChunkIndex *int
}

func deriveDefID(mediaType string) string {
	switch mediaType {
	case "table":
		return "chunk_table"
	case "title":
		return "chunk_title"
	case "image_desc":
		return "chunk_image_desc"
	default:
		return "chunk_text"
	}
}

func deriveChunkIndex(textSpan []int) *int {
	if len(textSpan) >= 1 {
		v := textSpan[0]
		return &v
	}
	return nil
}
