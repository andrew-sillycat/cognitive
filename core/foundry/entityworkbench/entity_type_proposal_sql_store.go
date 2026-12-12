package entityworkbench

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"dintal.io/ontology/store/sqlutil"
	"github.com/google/uuid"
)

// SQLEntityTypeProposalStore 保存对象创建草稿/审批提案，避免服务重启后丢失。
// 正式进入本体快照仍由审批和发布流程负责；这里只保存可审查的提交请求。
type SQLEntityTypeProposalStore struct {
	db      *sqlutil.DB
	dialect string
}

func NewSQLEntityTypeProposalStore(ctx context.Context, db *sql.DB, dialect string) (*SQLEntityTypeProposalStore, error) {
	if db == nil {
		return nil, fmt.Errorf("entity type proposal store: db required")
	}
	store := &SQLEntityTypeProposalStore{db: sqlutil.WrapWithDialect(db, dialect), dialect: dialect}
	var ddl string
	switch dialect {
	case PipelineStoreSQLite:
		ddl = `CREATE TABLE IF NOT EXISTS entity_type_proposal (
			approval_id TEXT PRIMARY KEY,
			request_json TEXT NOT NULL,
			status TEXT NOT NULL,
			created_at TEXT NOT NULL DEFAULT (datetime('now'))
		)`
	case PipelineStorePostgres:
		ddl = `CREATE TABLE IF NOT EXISTS entity_type_proposal (
			approval_id VARCHAR(191) PRIMARY KEY,
			request_json JSONB NOT NULL,
			status VARCHAR(32) NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`
	default:
		return nil, fmt.Errorf("entity type proposal store: unsupported dialect %q", dialect)
	}
	if _, err := db.ExecContext(ctx, ddl); err != nil {
		return nil, fmt.Errorf("entity type proposal store migrate: %w", err)
	}
	return store, nil
}

func (s *SQLEntityTypeProposalStore) CreateProposal(ctx context.Context, proposal *EntityTypeProposal) (string, error) {
	if proposal == nil {
		return "", fmt.Errorf("entity type proposal is required")
	}
	requestJSON, err := json.Marshal(proposal.Request)
	if err != nil {
		return "", fmt.Errorf("encode entity type proposal: %w", err)
	}
	approvalID := "approval-et-" + uuid.NewString()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO entity_type_proposal(approval_id, request_json, status) VALUES(?, ?, ?)`, approvalID, requestJSON, "pending"); err != nil {
		return "", fmt.Errorf("save entity type proposal: %w", err)
	}
	return approvalID, nil
}

// GetProposal 用于审批页和重启恢复验证；正式审批状态后续可在同一行更新。
func (s *SQLEntityTypeProposalStore) GetProposal(ctx context.Context, approvalID string) (*EntityTypeProposal, string, error) {
	var raw []byte
	var status string
	err := s.db.QueryRowContext(ctx, `SELECT request_json, status FROM entity_type_proposal WHERE approval_id = ?`, approvalID).Scan(&raw, &status)
	if err == sql.ErrNoRows {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", fmt.Errorf("get entity type proposal: %w", err)
	}
	var request CreateEntityTypeRequest
	if err := json.Unmarshal(raw, &request); err != nil {
		return nil, "", fmt.Errorf("decode entity type proposal: %w", err)
	}
	return &EntityTypeProposal{Request: request}, status, nil
}
