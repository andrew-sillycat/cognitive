// Package evidence owns source evidence attached to enterprise facts.
package evidence

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

type Store interface {
	CreateNode(ctx context.Context, n *Node) error
	GetNode(ctx context.Context, id string) (*Node, error)
	ListNodesBySource(ctx context.Context, sourceURI string) ([]*Node, error)
	LinkEvidence(ctx context.Context, ref *Ref) error
	ListEvidenceForEntity(ctx context.Context, entityType, entityID string) ([]*Ref, error)
}

type Node struct {
	ID            string `json:"id"`
	DefID         string `json:"def_id"`
	SourceURI     string `json:"source_uri"`
	ChunkIndex    *int   `json:"chunk_index,omitempty"`
	ContentHash   string `json:"content_hash,omitempty"`
	SchemaVersion string `json:"schema_version"`
	CreatedAt     string `json:"created_at,omitempty"`
}

type Ref struct {
	ID             string  `json:"id"`
	EntityType     string  `json:"entity_type"`
	EntityID       string  `json:"entity_id"`
	PropertyKey    string  `json:"property_key,omitempty"`
	EvidenceNodeID string  `json:"evidence_node_id"`
	Confidence     float64 `json:"confidence"`
	CreatedAt      string  `json:"created_at,omitempty"`
}

type WriteNodeRequest struct {
	DefID         string `json:"def_id"`
	SourceURI     string `json:"source_uri"`
	ChunkIndex    *int   `json:"chunk_index,omitempty"`
	ContentHash   string `json:"content_hash,omitempty"`
	SchemaVersion string `json:"schema_version"`
}

type LinkRequest struct {
	EntityType     string  `json:"entity_type"`
	EntityID       string  `json:"entity_id"`
	PropertyKey    string  `json:"property_key,omitempty"`
	EvidenceNodeID string  `json:"evidence_node_id"`
	Confidence     float64 `json:"confidence"`
}

type Service struct{ store Store }

func NewService(store Store) *Service { return &Service{store: store} }

func (s *Service) WriteNode(ctx context.Context, req WriteNodeRequest) (*Node, error) {
	if req.DefID == "" {
		return nil, fmt.Errorf("def_id is required")
	}
	if req.SourceURI == "" {
		return nil, fmt.Errorf("source_uri is required")
	}
	node := &Node{
		ID:            uuid.NewString(),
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

func (s *Service) LinkEvidence(ctx context.Context, req LinkRequest) (*Ref, error) {
	if req.EntityType == "" || req.EntityID == "" || req.EvidenceNodeID == "" {
		return nil, fmt.Errorf("entity_type, entity_id and evidence_node_id are required")
	}
	ref := &Ref{ID: uuid.NewString(), EntityType: req.EntityType, EntityID: req.EntityID, PropertyKey: req.PropertyKey, EvidenceNodeID: req.EvidenceNodeID, Confidence: req.Confidence}
	if err := s.store.LinkEvidence(ctx, ref); err != nil {
		return nil, err
	}
	return ref, nil
}

func (s *Service) GetEntityEvidence(ctx context.Context, entityType, entityID string) ([]*Ref, error) {
	return s.store.ListEvidenceForEntity(ctx, entityType, entityID)
}

func (s *Service) GetNode(ctx context.Context, id string) (*Node, error) {
	return s.store.GetNode(ctx, id)
}

func (s *Service) ListNodesBySource(ctx context.Context, sourceURI string) ([]*Node, error) {
	return s.store.ListNodesBySource(ctx, sourceURI)
}
