package ragflow

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

// ChunkBinding 把稳定业务 ID 映射到 RAGFlow 内部 ID。
// 业务侧（Pipeline sink、citations）只看业务 ID；本表只在 ragflow.Store 内部使用。
type ChunkBinding struct {
	BusinessChunkID   string `json:"business_chunk_id"`
	KnowledgeBaseID   string `json:"knowledge_base_id"`
	DocumentID        string `json:"document_id"`
	RAGFlowDatasetID  string `json:"ragflow_dataset_id"`
	RAGFlowDocumentID string `json:"ragflow_document_id"`
	RAGFlowChunkID    string `json:"ragflow_chunk_id"`
	ContentHash       string `json:"content_hash"`
	CreatedAt         string `json:"created_at"`
	UpdatedAt         string `json:"updated_at"`
}

type BindingStore struct {
	db *sqlutil.DB
}

func NewBindingStore(ctx context.Context, db *sql.DB) (*BindingStore, error) {
	s := &BindingStore{db: sqlutil.Wrap(db)}
	if err := s.migrate(ctx); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *BindingStore) migrate(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS km_chunk_bindings (
		business_chunk_id   TEXT NOT NULL,
		knowledge_base_id   TEXT NOT NULL,
		document_id         TEXT NOT NULL,
		ragflow_dataset_id  TEXT NOT NULL,
		ragflow_document_id TEXT NOT NULL,
		ragflow_chunk_id    TEXT NOT NULL,
		content_hash        TEXT NOT NULL,
		created_at          TEXT NOT NULL,
		updated_at          TEXT NOT NULL,
		PRIMARY KEY (knowledge_base_id, business_chunk_id)
	)`)
	if err != nil {
		return fmt.Errorf("ragflow binding migrate: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS km_document_mappings (
		knowledge_base_id   TEXT NOT NULL,
		document_id         TEXT NOT NULL,
		ragflow_dataset_id  TEXT NOT NULL,
		ragflow_document_id TEXT NOT NULL,
		created_at          TEXT NOT NULL,
		PRIMARY KEY (knowledge_base_id, document_id)
	)`)
	if err != nil {
		return fmt.Errorf("ragflow document mapping migrate: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS km_knowledge_base_mappings (
		knowledge_base_id  TEXT PRIMARY KEY,
		ragflow_dataset_id TEXT NOT NULL,
		created_at         TEXT NOT NULL
	)`)
	if err != nil {
		return fmt.Errorf("ragflow knowledge base mapping migrate: %w", err)
	}
	return nil
}

func (s *BindingStore) Upsert(ctx context.Context, b ChunkBinding) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := s.db.ExecContext(ctx, `INSERT INTO km_chunk_bindings
		(business_chunk_id, knowledge_base_id, document_id, ragflow_dataset_id, ragflow_document_id, ragflow_chunk_id, content_hash, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(knowledge_base_id, business_chunk_id) DO UPDATE SET
			ragflow_dataset_id=excluded.ragflow_dataset_id,
			ragflow_document_id=excluded.ragflow_document_id,
			ragflow_chunk_id=excluded.ragflow_chunk_id,
			content_hash=excluded.content_hash,
			updated_at=excluded.updated_at`,
		b.BusinessChunkID, b.KnowledgeBaseID, b.DocumentID, b.RAGFlowDatasetID, b.RAGFlowDocumentID, b.RAGFlowChunkID, b.ContentHash, now, now)
	if err != nil {
		return fmt.Errorf("ragflow binding upsert: %w", err)
	}
	return nil
}

func (s *BindingStore) GetByBusiness(ctx context.Context, knowledgeBaseID, businessChunkID string) (ChunkBinding, bool, error) {
	var b ChunkBinding
	err := s.db.QueryRowContext(ctx, `SELECT business_chunk_id, knowledge_base_id, document_id, ragflow_dataset_id, ragflow_document_id, ragflow_chunk_id, content_hash, created_at, updated_at
		FROM km_chunk_bindings WHERE knowledge_base_id = ? AND business_chunk_id = ?`, knowledgeBaseID, businessChunkID).
		Scan(&b.BusinessChunkID, &b.KnowledgeBaseID, &b.DocumentID, &b.RAGFlowDatasetID, &b.RAGFlowDocumentID, &b.RAGFlowChunkID, &b.ContentHash, &b.CreatedAt, &b.UpdatedAt)
	if err == sql.ErrNoRows {
		return ChunkBinding{}, false, nil
	}
	if err != nil {
		return ChunkBinding{}, false, fmt.Errorf("ragflow binding get by business: %w", err)
	}
	return b, true, nil
}

func (s *BindingStore) ListByDocument(ctx context.Context, knowledgeBaseID, documentID string) ([]ChunkBinding, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT business_chunk_id, knowledge_base_id, document_id, ragflow_dataset_id, ragflow_document_id, ragflow_chunk_id, content_hash, created_at, updated_at
		FROM km_chunk_bindings WHERE knowledge_base_id = ? AND document_id = ?`, knowledgeBaseID, documentID)
	if err != nil {
		return nil, fmt.Errorf("ragflow binding list by document: %w", err)
	}
	defer rows.Close()
	var out []ChunkBinding
	for rows.Next() {
		var b ChunkBinding
		if err := rows.Scan(&b.BusinessChunkID, &b.KnowledgeBaseID, &b.DocumentID, &b.RAGFlowDatasetID, &b.RAGFlowDocumentID, &b.RAGFlowChunkID, &b.ContentHash, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, fmt.Errorf("ragflow binding list by document: %w", err)
		}
		out = append(out, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ragflow binding list by document: %w", err)
	}
	return out, nil
}

// GetByRAGFlowChunkID 反查：用 RAGFlow 内部 chunk id 找回业务绑定。
// 用于检索结果回译——RAGFlow retrieval 只返回它自己的 chunk id。
func (s *BindingStore) GetByRAGFlowChunkID(ctx context.Context, knowledgeBaseID, ragflowChunkID string) (ChunkBinding, bool, error) {
	var b ChunkBinding
	err := s.db.QueryRowContext(ctx, `SELECT business_chunk_id, knowledge_base_id, document_id, ragflow_dataset_id, ragflow_document_id, ragflow_chunk_id, content_hash, created_at, updated_at
		FROM km_chunk_bindings WHERE knowledge_base_id = ? AND ragflow_chunk_id = ?`, knowledgeBaseID, ragflowChunkID).
		Scan(&b.BusinessChunkID, &b.KnowledgeBaseID, &b.DocumentID, &b.RAGFlowDatasetID, &b.RAGFlowDocumentID, &b.RAGFlowChunkID, &b.ContentHash, &b.CreatedAt, &b.UpdatedAt)
	if err == sql.ErrNoRows {
		return ChunkBinding{}, false, nil
	}
	if err != nil {
		return ChunkBinding{}, false, fmt.Errorf("ragflow binding get by ragflow chunk id: %w", err)
	}
	return b, true, nil
}

func (s *BindingStore) GetDatasetMapping(ctx context.Context, knowledgeBaseID string) (string, bool, error) {
	var ds string
	err := s.db.QueryRowContext(ctx, `SELECT ragflow_dataset_id FROM km_knowledge_base_mappings WHERE knowledge_base_id = ?`, knowledgeBaseID).Scan(&ds)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("ragflow binding get dataset mapping: %w", err)
	}
	return ds, true, nil
}

func (s *BindingStore) PutDatasetMapping(ctx context.Context, knowledgeBaseID, ragflowDatasetID string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := s.db.ExecContext(ctx, `INSERT INTO km_knowledge_base_mappings (knowledge_base_id, ragflow_dataset_id, created_at) VALUES (?, ?, ?)
		ON CONFLICT(knowledge_base_id) DO UPDATE SET ragflow_dataset_id=excluded.ragflow_dataset_id`, knowledgeBaseID, ragflowDatasetID, now)
	if err != nil {
		return fmt.Errorf("ragflow binding put dataset mapping: %w", err)
	}
	return nil
}

func (s *BindingStore) GetDocumentMapping(ctx context.Context, knowledgeBaseID, documentID string) (string, string, error) {
	var ds, doc string
	err := s.db.QueryRowContext(ctx, `SELECT ragflow_dataset_id, ragflow_document_id FROM km_document_mappings WHERE knowledge_base_id = ? AND document_id = ?`, knowledgeBaseID, documentID).Scan(&ds, &doc)
	if err == sql.ErrNoRows {
		return "", "", nil
	}
	if err != nil {
		return "", "", fmt.Errorf("ragflow binding get document mapping: %w", err)
	}
	return ds, doc, nil
}

func (s *BindingStore) PutDocumentMapping(ctx context.Context, knowledgeBaseID, documentID, ragflowDatasetID, ragflowDocumentID string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := s.db.ExecContext(ctx, `INSERT INTO km_document_mappings (knowledge_base_id, document_id, ragflow_dataset_id, ragflow_document_id, created_at) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(knowledge_base_id, document_id) DO UPDATE SET ragflow_dataset_id=excluded.ragflow_dataset_id, ragflow_document_id=excluded.ragflow_document_id`,
		knowledgeBaseID, documentID, ragflowDatasetID, ragflowDocumentID, now)
	if err != nil {
		return fmt.Errorf("ragflow binding put document mapping: %w", err)
	}
	return nil
}
