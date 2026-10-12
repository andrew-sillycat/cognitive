package cognitive

import (
	"context"
	"database/sql"

	"dintal.io/harvest/foundry/pipeline"
)

// SQL 管线回填存储已迁入 foundry/pipeline，本文件仅保留恒等别名与单行委托。

type SQLPipelineBackfillStore = pipeline.SQLPipelineBackfillStore

func NewSQLPipelineBackfillStore(ctx context.Context, db *sql.DB, dialect string) (*SQLPipelineBackfillStore, error) {
	return pipeline.NewSQLPipelineBackfillStore(ctx, db, dialect)
}
