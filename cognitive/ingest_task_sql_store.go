package cognitive

import (
	"context"
	"database/sql"

	"dintal.io/harvest/foundry/factingestion"
)

// SQL 入图任务存储已迁入 foundry/factingestion，本文件仅保留恒等别名与单行委托。确认仓内外无消费者后随 cognitive 兼容层整体删除。

type SQLIngestTaskStore = factingestion.SQLIngestTaskStore

func NewSQLIngestTaskStore(ctx context.Context, db *sql.DB, dialect string) (*SQLIngestTaskStore, error) {
	return factingestion.NewSQLIngestTaskStore(ctx, db, dialect)
}
