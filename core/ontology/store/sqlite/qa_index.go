package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// QAIndexRecord 是问答 trace 与实体的反向索引一行。
// trace 本体存于 agentops（Langfuse），本表只承担 entity → trace_id 的反查。
type QAIndexRecord struct {
	TraceID    string
	TenantID   string
	EntityType string
	EntityID   string
	Intent     string
	UserID     string
	OccurredAt time.Time
}

type QAIndexStore struct {
	db *sql.DB
}

func NewQAIndexStore(db *sql.DB) *QAIndexStore {
	return &QAIndexStore{db: db}
}

// Insert 批量插入索引行，主键冲突走 IGNORE 保证幂等。
// 与 mysql 版差异：INSERT IGNORE → INSERT OR IGNORE（SQLite 等价语法）。
// nullIfEmpty 复用 helpers.go，此处不重定义。
func (s *QAIndexStore) Insert(ctx context.Context, records []QAIndexRecord) error {
	if len(records) == 0 {
		return nil
	}
	var (
		placeholders = make([]string, 0, len(records))
		args         = make([]any, 0, len(records)*7)
	)
	for _, r := range records {
		if r.TraceID == "" || r.EntityType == "" || r.EntityID == "" {
			continue
		}
		placeholders = append(placeholders, "(?,?,?,?,?,?,?)")
		args = append(args, r.TraceID, r.TenantID, r.EntityType, r.EntityID, nullIfEmpty(r.Intent), nullIfEmpty(r.UserID), r.OccurredAt)
	}
	if len(placeholders) == 0 {
		return nil
	}
	q := "INSERT OR IGNORE INTO qa_entity_index (trace_id,tenant_id,entity_type,entity_id,intent,user_id,occurred_at) VALUES " + strings.Join(placeholders, ",")
	if _, err := s.db.ExecContext(ctx, q, args...); err != nil {
		return fmt.Errorf("qa_entity_index insert: %w", err)
	}
	return nil
}

// ListByEntity 按实体反查最近的 trace_id，按时间倒序。
func (s *QAIndexStore) ListByEntity(ctx context.Context, entityType, entityID string, limit int) ([]QAIndexRecord, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT trace_id,tenant_id,entity_type,entity_id,COALESCE(intent,''),COALESCE(user_id,''),occurred_at
		 FROM qa_entity_index WHERE entity_type=? AND entity_id=? ORDER BY occurred_at DESC LIMIT ?`,
		entityType, entityID, limit)
	if err != nil {
		return nil, fmt.Errorf("qa_entity_index list by entity: %w", err)
	}
	defer rows.Close()
	return scanQAIndexRows(rows)
}

// ListByTenant 按租户拉取近期 trace 概览，留给业务场景 tab 后续使用。
func (s *QAIndexStore) ListByTenant(ctx context.Context, tenantID string, since time.Time, limit int) ([]QAIndexRecord, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT trace_id,tenant_id,entity_type,entity_id,COALESCE(intent,''),COALESCE(user_id,''),occurred_at
		 FROM qa_entity_index WHERE tenant_id=? AND occurred_at>=? ORDER BY occurred_at DESC LIMIT ?`,
		tenantID, since, limit)
	if err != nil {
		return nil, fmt.Errorf("qa_entity_index list by tenant: %w", err)
	}
	defer rows.Close()
	return scanQAIndexRows(rows)
}

func scanQAIndexRows(rows *sql.Rows) ([]QAIndexRecord, error) {
	var out []QAIndexRecord
	for rows.Next() {
		var r QAIndexRecord
		if err := rows.Scan(&r.TraceID, &r.TenantID, &r.EntityType, &r.EntityID, &r.Intent, &r.UserID, &r.OccurredAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
