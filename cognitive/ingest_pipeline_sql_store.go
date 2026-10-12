package cognitive

import (
	"context"
	"database/sql"

	"dintal.io/harvest/foundry/pipeline"
)

// SQL 管线定义/版本/样本/生产 Run 存储已迁入 foundry/pipeline，本文件仅保留恒等别名与单行委托。

const (
	PipelineStoreSQLite = pipeline.PipelineStoreSQLite
	PipelineStoreMySQL  = pipeline.PipelineStoreMySQL
)

type SQLPipelineDefinitionStore = pipeline.SQLPipelineDefinitionStore

func NewSQLPipelineDefinitionStore(ctx context.Context, db *sql.DB, dialect string) (*SQLPipelineDefinitionStore, error) {
	return pipeline.NewSQLPipelineDefinitionStore(ctx, db, dialect)
}
