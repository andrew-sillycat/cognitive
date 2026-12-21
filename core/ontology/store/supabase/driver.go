// Package supabase stores ontology definitions, facts and operational records.
package supabase

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase/connection"
)

func Open(ctx context.Context, dsn string) (*sql.DB, error) {
	return connection.Open(ctx, dsn, "cognitive")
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
