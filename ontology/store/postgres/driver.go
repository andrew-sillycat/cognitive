// Package postgres 提供认知中心本体定义层（L0）、实例事实层（L1）与作业运营对象空间（Operational）的 PostgreSQL 持久化实现。
//
// 使用 github.com/jackc/pgx/v5/stdlib 注册 database/sql 驱动 "pgx"（纯 Go，零 CGo），
// 与 store/sqlite 共享标准 SQL ON CONFLICT (...) DO UPDATE SET col = EXCLUDED.col 语义。
package postgres

import (
	"context"
	"database/sql"
	"encoding/json"

	"dintal.io/ontology/store/sqlutil"
	_ "github.com/jackc/pgx/v5/stdlib"
)

// DriverName 是向 database/sql 注册的 PostgreSQL 驱动名。
const DriverName = "pgx"

// Open 使用 pgx stdlib 打开并验证 PostgreSQL 连接池。
func Open(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := sql.Open(DriverName, dsn)
	if err != nil {
		return nil, err
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func pgExec(ctx context.Context, ex sqlutil.Executor, query string, args ...any) (sql.Result, error) {
	return sqlutil.ExecPostgres(ctx, ex, query, args...)
}

func pgQuery(ctx context.Context, ex sqlutil.Executor, query string, args ...any) (*sql.Rows, error) {
	return sqlutil.QueryPostgres(ctx, ex, query, args...)
}

func pgQueryRow(ctx context.Context, ex sqlutil.Executor, query string, args ...any) *sql.Row {
	return sqlutil.QueryRowPostgres(ctx, ex, query, args...)
}

func mustJSON(v any) []byte {
	if v == nil {
		return []byte("null")
	}
	b, err := json.Marshal(v)
	if err != nil {
		return []byte("null")
	}
	return b
}

func defaultStr(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func nullableJSON(b []byte) any {
	if len(b) == 0 {
		return nil
	}
	return string(b)
}
