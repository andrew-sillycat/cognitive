package cognitive

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

// EvidenceStore 证据节点存储接口。
type EvidenceStore interface {
	CreateNode(ctx context.Context, n *EvidenceNode) error
	GetNode(ctx context.Context, id string) (*EvidenceNode, error)
	ListNodesBySource(ctx context.Context, sourceURI string) ([]*EvidenceNode, error)
	LinkEvidence(ctx context.Context, ref *EvidenceRef) error
	ListEvidenceForEntity(ctx context.Context, entityType, entityID string) ([]*EvidenceRef, error)
}

// EvidenceNode 证据节点实例。
type EvidenceNode struct {
	ID            string `json:"id"`
	DefID         string `json:"def_id"`
	SourceURI     string `json:"source_uri"`
	ChunkIndex    *int   `json:"chunk_index,omitempty"`
	ContentHash   string `json:"content_hash,omitempty"`
	SchemaVersion string `json:"schema_version"`
	CreatedAt     string `json:"created_at,omitempty"`
}

// EvidenceRef 实体→证据关联。
type EvidenceRef struct {
	ID             string  `json:"id"`
	EntityType     string  `json:"entity_type"`
	EntityID       string  `json:"entity_id"`
	PropertyKey    string  `json:"property_key,omitempty"`
	EvidenceNodeID string  `json:"evidence_node_id"`
	Confidence     float64 `json:"confidence"`
	CreatedAt      string  `json:"created_at,omitempty"`
}

// WriteEvidenceNodeRequest 写入证据节点请求。
type WriteEvidenceNodeRequest struct {
	DefID         string `json:"def_id"`
	SourceURI     string `json:"source_uri"`
	ChunkIndex    *int   `json:"chunk_index,omitempty"`
	ContentHash   string `json:"content_hash,omitempty"`
	SchemaVersion string `json:"schema_version"`
}

// LinkEvidenceRequest 建立实体→证据关联请求。
type LinkEvidenceRequest struct {
	EntityType     string  `json:"entity_type"`
	EntityID       string  `json:"entity_id"`
	PropertyKey    string  `json:"property_key,omitempty"`
	EvidenceNodeID string  `json:"evidence_node_id"`
	Confidence     float64 `json:"confidence"`
}

// EvidenceService 证据节点服务。
type EvidenceService struct {
	store EvidenceStore
}

func NewEvidenceService(store EvidenceStore) *EvidenceService {
	return &EvidenceService{store: store}
}

func (s *EvidenceService) WriteNode(ctx context.Context, req WriteEvidenceNodeRequest) (*EvidenceNode, error) {
	if req.DefID == "" {
		return nil, fmt.Errorf("def_id is required")
	}
	if req.SourceURI == "" {
		return nil, fmt.Errorf("source_uri is required")
	}
	node := &EvidenceNode{
		ID:            uuid.New().String(),
		DefID:         req.DefID,
		SourceURI:     req.SourceURI,
		ChunkIndex:    req.ChunkIndex,
		ContentHash:   req.ContentHash,
		SchemaVersion: req.SchemaVersion,
	}
	if err := s.store.CreateNode(ctx, node); err != nil {
		return nil, err
	}
	return node, nil
}

func (s *EvidenceService) LinkEvidence(ctx context.Context, req LinkEvidenceRequest) (*EvidenceRef, error) {
	if req.EntityType == "" || req.EntityID == "" {
		return nil, fmt.Errorf("entity_type and entity_id are required")
	}
	if req.EvidenceNodeID == "" {
		return nil, fmt.Errorf("evidence_node_id is required")
	}
	confidence := req.Confidence
	if confidence == 0 {
		confidence = 1.0
	}
	ref := &EvidenceRef{
		ID:             uuid.New().String(),
		EntityType:     req.EntityType,
		EntityID:       req.EntityID,
		PropertyKey:    req.PropertyKey,
		EvidenceNodeID: req.EvidenceNodeID,
		Confidence:     confidence,
	}
	if err := s.store.LinkEvidence(ctx, ref); err != nil {
		return nil, err
	}
	return ref, nil
}

func (s *EvidenceService) GetEntityEvidence(ctx context.Context, entityType, entityID string) ([]*EvidenceRef, error) {
	return s.store.ListEvidenceForEntity(ctx, entityType, entityID)
}

func (s *EvidenceService) GetNode(ctx context.Context, id string) (*EvidenceNode, error) {
	return s.store.GetNode(ctx, id)
}

func (s *EvidenceService) ListNodesBySource(ctx context.Context, sourceURI string) ([]*EvidenceNode, error) {
	return s.store.ListNodesBySource(ctx, sourceURI)
}
