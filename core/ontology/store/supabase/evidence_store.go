package supabase

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type EvidenceNode struct {
	ID            string
	DefID         string
	SourceURI     string
	ChunkIndex    *int
	ContentHash   string
	SchemaVersion string
	CreatedAt     string
}

type EvidenceRef struct {
	ID             string
	EntityType     string
	EntityID       string
	PropertyKey    string
	EvidenceNodeID string
	Confidence     float64
	CreatedAt      string
}

type EvidenceStore struct {
	db *sql.DB
}

func NewEvidenceStore(db *sql.DB) *EvidenceStore {
	return &EvidenceStore{db: db}
}

func (s *EvidenceStore) CreateNode(ctx context.Context, n *EvidenceNode) error {
	_, err := pgExec(ctx, s.db,
		`INSERT INTO evidence_node (id, def_id, source_uri, chunk_index, content_hash, schema_version)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		n.ID, n.DefID, n.SourceURI, n.ChunkIndex, n.ContentHash, n.SchemaVersion)
	if err != nil {
		return fmt.Errorf("evidence_node insert: %w", err)
	}
	return nil
}

func (s *EvidenceStore) GetNode(ctx context.Context, id string) (*EvidenceNode, error) {
	var n EvidenceNode
	var chunkIdx sql.NullInt64
	err := pgQueryRow(ctx, s.db,
		`SELECT id, def_id, source_uri, chunk_index, COALESCE(content_hash,''), schema_version, created_at::text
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

func (s *EvidenceStore) ListNodesBySource(ctx context.Context, sourceURI string) ([]*EvidenceNode, error) {
	rows, err := pgQuery(ctx, s.db,
		`SELECT id, def_id, source_uri, chunk_index, COALESCE(content_hash,''), schema_version, created_at::text
		 FROM evidence_node WHERE source_uri = ? ORDER BY chunk_index`, sourceURI)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*EvidenceNode
	for rows.Next() {
		var n EvidenceNode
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

func (s *EvidenceStore) LinkEvidence(ctx context.Context, ref *EvidenceRef) error {
	createdAt := time.Now().UTC()
	if ref.CreatedAt != "" {
		if parsed, err := time.Parse(time.RFC3339, ref.CreatedAt); err == nil {
			createdAt = parsed
		}
	} else {
		ref.CreatedAt = createdAt.Format(time.RFC3339)
	}
	_, err := pgExec(ctx, s.db,
		`INSERT INTO entity_evidence_ref (id, entity_type, entity_id, property_key, evidence_node_id, confidence, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		ref.ID, ref.EntityType, ref.EntityID, ref.PropertyKey, ref.EvidenceNodeID, ref.Confidence, createdAt)
	if err != nil {
		return fmt.Errorf("entity_evidence_ref insert: %w", err)
	}
	return nil
}

func (s *EvidenceStore) ListEvidenceForEntity(ctx context.Context, entityType, entityID string) ([]*EvidenceRef, error) {
	rows, err := pgQuery(ctx, s.db,
		`SELECT id, entity_type, entity_id, property_key, evidence_node_id, confidence, created_at::text
		 FROM entity_evidence_ref WHERE entity_type = ? AND entity_id = ? ORDER BY created_at`,
		entityType, entityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*EvidenceRef
	for rows.Next() {
		var r EvidenceRef
		var propKey sql.NullString
		if err := rows.Scan(&r.ID, &r.EntityType, &r.EntityID, &propKey, &r.EvidenceNodeID, &r.Confidence, &r.CreatedAt); err != nil {
			return nil, err
		}
		r.PropertyKey = propKey.String
		out = append(out, &r)
	}
	return out, rows.Err()
}
