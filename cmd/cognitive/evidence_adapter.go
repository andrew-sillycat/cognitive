package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"dintal.io/harvest/cognitive"
	"dintal.io/harvest/foundry/factingestion"
)

// evidenceStoreAdapter 直接持有 *sql.DB 实现 cognitive.EvidenceStore。
// SQL 语句与 ontology/store/{sqlite,mysql}/evidence_store.go 一致，
// 避免 harvest 反向 import ontology store 私有类型。
type evidenceStoreAdapter struct {
	db *sql.DB
}

func (s *evidenceStoreAdapter) CreateNode(ctx context.Context, n *cognitive.EvidenceNode) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO evidence_node (id, def_id, source_uri, chunk_index, content_hash, schema_version)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		n.ID, n.DefID, n.SourceURI, n.ChunkIndex, n.ContentHash, n.SchemaVersion)
	if err != nil {
		return fmt.Errorf("evidence_node insert: %w", err)
	}
	return nil
}

func (s *evidenceStoreAdapter) GetNode(ctx context.Context, id string) (*cognitive.EvidenceNode, error) {
	var n cognitive.EvidenceNode
	var chunkIdx sql.NullInt64
	err := s.db.QueryRowContext(ctx,
		`SELECT id, def_id, source_uri, chunk_index, content_hash, schema_version, created_at
		 FROM evidence_node WHERE id = ?`, id).
		Scan(&n.ID, &n.DefID, &n.SourceURI, &chunkIdx, &n.ContentHash, &n.SchemaVersion, &n.CreatedAt)
	if err != nil {
		return nil, err
	}
	if chunkIdx.Valid {
		v := int(chunkIdx.Int64)
		n.ChunkIndex = &v
	}
	return &n, nil
}

func (s *evidenceStoreAdapter) ListNodesBySource(ctx context.Context, sourceURI string) ([]*cognitive.EvidenceNode, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, def_id, source_uri, chunk_index, content_hash, schema_version, created_at
		 FROM evidence_node WHERE source_uri = ? ORDER BY chunk_index`, sourceURI)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*cognitive.EvidenceNode
	for rows.Next() {
		var n cognitive.EvidenceNode
		var chunkIdx sql.NullInt64
		if err := rows.Scan(&n.ID, &n.DefID, &n.SourceURI, &chunkIdx, &n.ContentHash, &n.SchemaVersion, &n.CreatedAt); err != nil {
			return nil, err
		}
		if chunkIdx.Valid {
			v := int(chunkIdx.Int64)
			n.ChunkIndex = &v
		}
		out = append(out, &n)
	}
	return out, rows.Err()
}

func (s *evidenceStoreAdapter) LinkEvidence(ctx context.Context, ref *cognitive.EvidenceRef) error {
	if ref.CreatedAt == "" {
		ref.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO entity_evidence_ref (id, entity_type, entity_id, property_key, evidence_node_id, confidence, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		ref.ID, ref.EntityType, ref.EntityID, ref.PropertyKey, ref.EvidenceNodeID, ref.Confidence, ref.CreatedAt)
	if err != nil {
		return fmt.Errorf("entity_evidence_ref insert: %w", err)
	}
	return nil
}

func (s *evidenceStoreAdapter) ListEvidenceForEntity(ctx context.Context, entityType, entityID string) ([]*cognitive.EvidenceRef, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, entity_type, entity_id, property_key, evidence_node_id, confidence, created_at
		 FROM entity_evidence_ref WHERE entity_type = ? AND entity_id = ? ORDER BY created_at`,
		entityType, entityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*cognitive.EvidenceRef
	for rows.Next() {
		var r cognitive.EvidenceRef
		var propKey sql.NullString
		if err := rows.Scan(&r.ID, &r.EntityType, &r.EntityID, &propKey, &r.EvidenceNodeID, &r.Confidence, &r.CreatedAt); err != nil {
			return nil, err
		}
		if propKey.Valid {
			r.PropertyKey = propKey.String
		}
		out = append(out, &r)
	}
	return out, rows.Err()
}

// evidenceLinkerAdapter 把 cognitive.EvidenceService 适配为 factingestion.EvidenceLinker。
type evidenceLinkerAdapter struct {
	svc *cognitive.EvidenceService
}

func (a *evidenceLinkerAdapter) CreateNode(ctx context.Context, in *factingestion.EvidenceNodeInput) (string, error) {
	node, err := a.svc.WriteNode(ctx, cognitive.WriteEvidenceNodeRequest{
		DefID:         in.DefID,
		SourceURI:     in.SourceURI,
		ChunkIndex:    in.ChunkIndex,
		SchemaVersion: "1",
	})
	if err != nil {
		return "", err
	}
	return node.ID, nil
}

func (a *evidenceLinkerAdapter) LinkToEntity(ctx context.Context, entityType, entityID, nodeID string, confidence float64) error {
	_, err := a.svc.LinkEvidence(ctx, cognitive.LinkEvidenceRequest{
		EntityType:     entityType,
		EntityID:       entityID,
		EvidenceNodeID: nodeID,
		Confidence:     confidence,
	})
	return err
}
