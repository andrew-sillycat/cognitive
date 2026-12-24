package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"dintal.io/harvest/foundry/evidence"
	"dintal.io/harvest/foundry/factingestion"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

// evidenceStoreAdapter 持有 *sql.DB 实现 evidence.Store（使用 Supabase 参数绑定）。
type evidenceStoreAdapter struct {
	db *sql.DB
}

func (s *evidenceStoreAdapter) wrap() *sqlutil.DB {
	return sqlutil.Wrap(s.db)
}

func (s *evidenceStoreAdapter) CreateNode(ctx context.Context, n *evidence.Node) error {
	_, err := s.wrap().ExecContext(ctx,
		`INSERT INTO evidence_node (id, def_id, source_uri, chunk_index, content_hash, schema_version)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		n.ID, n.DefID, n.SourceURI, n.ChunkIndex, n.ContentHash, n.SchemaVersion)
	if err != nil {
		return fmt.Errorf("evidence_node insert: %w", err)
	}
	return nil
}

func (s *evidenceStoreAdapter) GetNode(ctx context.Context, id string) (*evidence.Node, error) {
	var n evidence.Node
	var chunkIdx sql.NullInt64
	err := s.wrap().QueryRowContext(ctx,
		`SELECT id, def_id, source_uri, chunk_index, COALESCE(content_hash,''), schema_version, CAST(created_at AS TEXT)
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

func (s *evidenceStoreAdapter) ListNodesBySource(ctx context.Context, sourceURI string) ([]*evidence.Node, error) {
	rows, err := s.wrap().QueryContext(ctx,
		`SELECT id, def_id, source_uri, chunk_index, COALESCE(content_hash,''), schema_version, CAST(created_at AS TEXT)
		 FROM evidence_node WHERE source_uri = ? ORDER BY chunk_index`, sourceURI)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*evidence.Node
	for rows.Next() {
		var n evidence.Node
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

func (s *evidenceStoreAdapter) LinkEvidence(ctx context.Context, ref *evidence.Ref) error {
	if ref.CreatedAt == "" {
		ref.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	_, err := s.wrap().ExecContext(ctx,
		`INSERT INTO entity_evidence_ref (id, entity_type, entity_id, property_key, evidence_node_id, confidence, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		ref.ID, ref.EntityType, ref.EntityID, ref.PropertyKey, ref.EvidenceNodeID, ref.Confidence, ref.CreatedAt)
	if err != nil {
		return fmt.Errorf("entity_evidence_ref insert: %w", err)
	}
	return nil
}

func (s *evidenceStoreAdapter) ListEvidenceForEntity(ctx context.Context, entityType, entityID string) ([]*evidence.Ref, error) {
	rows, err := s.wrap().QueryContext(ctx,
		`SELECT id, entity_type, entity_id, property_key, evidence_node_id, confidence, CAST(created_at AS TEXT)
		 FROM entity_evidence_ref WHERE entity_type = ? AND entity_id = ? ORDER BY created_at`,
		entityType, entityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*evidence.Ref
	for rows.Next() {
		var r evidence.Ref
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

// evidenceLinkerAdapter 把 evidence.Service 适配为 factingestion.EvidenceLinker。
type evidenceLinkerAdapter struct {
	svc *evidence.Service
}

func (a *evidenceLinkerAdapter) CreateNode(ctx context.Context, in *factingestion.EvidenceNodeInput) (string, error) {
	node, err := a.svc.WriteNode(ctx, evidence.WriteNodeRequest{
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
	_, err := a.svc.LinkEvidence(ctx, evidence.LinkRequest{
		EntityType:     entityType,
		EntityID:       entityID,
		EvidenceNodeID: nodeID,
		Confidence:     confidence,
	})
	return err
}
