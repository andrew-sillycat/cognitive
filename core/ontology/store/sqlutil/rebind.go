package sqlutil

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
)

// Dialect 表示关系型持久化后端方言（生产 PostgreSQL + 本地/单测 SQLite）。
type Dialect string

const (
	DialectPostgres Dialect = "postgres"
	DialectSQLite   Dialect = "sqlite"
)

// DetectDialect 通过检查 database/sql 驱动类型名无网络往返地识别方言，避免在 PostgreSQL 服务端产生探测报错日志。
func DetectDialect(db *sql.DB) Dialect {
	if db == nil {
		return DialectPostgres
	}
	driverType := strings.ToLower(fmt.Sprintf("%T", db.Driver()))
	if strings.Contains(driverType, "sqlite") {
		return DialectSQLite
	}
	return DialectPostgres
}

// Rebind 按目标方言将 SQL 中的 ? 占位符转换为对应引擎格式（SQLite 保留 ?，PostgreSQL 转换为 $1, $2, ...）。
func Rebind(dialect Dialect, query string) string {
	if dialect == DialectSQLite {
		return query
	}
	return RebindPostgres(query)
}

// RebindPostgres 词法安全地将 SQL 语句中字面量/标识符/注释之外的 ? 顺序替换为 PostgreSQL 的 $1, $2, ...。
// 若需输出字面量问号运算符（不推荐，建议优先使用 jsonb_exists 函数），可书写 ?? 转义为单个 ?。
func RebindPostgres(query string) string {
	if !strings.ContainsRune(query, '?') {
		return query
	}
	var b strings.Builder
	b.Grow(len(query) + 16)
	paramIdx := 1
	n := len(query)
	for i := 0; i < n; {
		ch := query[i]
		switch {
		case ch == '\'':
			// 单引号字符串字面量（支持 '' 转义）
			b.WriteByte(ch)
			i++
			for i < n {
				c := query[i]
				b.WriteByte(c)
				i++
				if c == '\'' {
					if i < n && query[i] == '\'' {
						b.WriteByte(query[i])
						i++
						continue
					}
					break
				}
			}
		case ch == '"':
			// 双引号 SQL 标识符（支持 "" 转义）
			b.WriteByte(ch)
			i++
			for i < n {
				c := query[i]
				b.WriteByte(c)
				i++
				if c == '"' {
					if i < n && query[i] == '"' {
						b.WriteByte(query[i])
						i++
						continue
					}
					break
				}
			}
		case ch == '-' && i+1 < n && query[i+1] == '-':
			// 单行注释 -- ... \n
			for i < n && query[i] != '\n' {
				b.WriteByte(query[i])
				i++
			}
		case ch == '/' && i+1 < n && query[i+1] == '*':
			// 块注释 /* ... */
			b.WriteString("/*")
			i += 2
			for i < n {
				if query[i] == '*' && i+1 < n && query[i+1] == '/' {
					b.WriteString("*/")
					i += 2
					break
				}
				b.WriteByte(query[i])
				i++
			}
		case ch == '$':
			// Dollar-quoted 字符串 $$...$$ 或 $tag$...$tag$
			if tag, ok := matchDollarTag(query[i:]); ok {
				b.WriteString(tag)
				i += len(tag)
				end := strings.Index(query[i:], tag)
				if end >= 0 {
					b.WriteString(query[i : i+end+len(tag)])
					i += end + len(tag)
				} else {
					b.WriteString(query[i:])
					i = n
				}
			} else {
				b.WriteByte(ch)
				i++
			}
		case ch == '?':
			if i+1 < n && query[i+1] == '?' {
				b.WriteByte('?')
				i += 2
				continue
			}
			b.WriteByte('$')
			b.WriteString(strconv.Itoa(paramIdx))
			paramIdx++
			i++
		default:
			b.WriteByte(ch)
			i++
		}
	}
	return b.String()
}

func matchDollarTag(s string) (string, bool) {
	if len(s) < 2 || s[0] != '$' {
		return "", false
	}
	if s[1] == '$' {
		return "$$", true
	}
	if !isIdentStart(s[1]) {
		return "", false
	}
	for i := 2; i < len(s); i++ {
		if s[i] == '$' {
			return s[:i+1], true
		}
		if !isIdentChar(s[i]) {
			return "", false
		}
	}
	return "", false
}

func isIdentStart(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
}

func isIdentChar(c byte) bool {
	return isIdentStart(c) || (c >= '0' && c <= '9')
}

// Executor 抽象 *sql.DB 与 *sql.Tx 的公共执行接口。
type Executor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// ExecPostgres 将 ? 占位符重绑定为 $1..$N 后在 PostgreSQL 连接/事务上执行。
func ExecPostgres(ctx context.Context, ex Executor, query string, args ...any) (sql.Result, error) {
	return ex.ExecContext(ctx, RebindPostgres(query), args...)
}

// QueryPostgres 将 ? 占位符重绑定为 $1..$N 后在 PostgreSQL 连接/事务上查询多行。
func QueryPostgres(ctx context.Context, ex Executor, query string, args ...any) (*sql.Rows, error) {
	return ex.QueryContext(ctx, RebindPostgres(query), args...)
}

// QueryRowPostgres 将 ? 占位符重绑定为 $1..$N 后在 PostgreSQL 连接/事务上查询单行。
func QueryRowPostgres(ctx context.Context, ex Executor, query string, args ...any) *sql.Row {
	return ex.QueryRowContext(ctx, RebindPostgres(query), args...)
}

// DB 是方言自适应的 *sql.DB 包装器：SQLite 下保留 ?，PostgreSQL 下自动重绑定为 $1..$N。
type DB struct {
	raw     *sql.DB
	dialect Dialect
}

// Wrap 构造方言自适应数据库包装器。
func Wrap(db *sql.DB) *DB {
	return &DB{raw: db, dialect: DetectDialect(db)}
}

// WrapWithDialect 按指定方言构造包装器（"sqlite" 为 SQLite，其余按 PostgreSQL 重绑定）。
func WrapWithDialect(db *sql.DB, dialect string) *DB {
	d := DialectPostgres
	if dialect == string(DialectSQLite) {
		d = DialectSQLite
	}
	return &DB{raw: db, dialect: d}
}

func (w *DB) Raw() *sql.DB     { return w.raw }
func (w *DB) Dialect() Dialect { return w.dialect }

func (w *DB) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return w.raw.ExecContext(ctx, Rebind(w.dialect, query), args...)
}

func (w *DB) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return w.raw.QueryContext(ctx, Rebind(w.dialect, query), args...)
}

func (w *DB) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return w.raw.QueryRowContext(ctx, Rebind(w.dialect, query), args...)
}

func (w *DB) BeginTx(ctx context.Context, opts *sql.TxOptions) (*Tx, error) {
	tx, err := w.raw.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &Tx{raw: tx, dialect: w.dialect}, nil
}

// Tx 是方言自适应的 *sql.Tx 包装器。
type Tx struct {
	raw     *sql.Tx
	dialect Dialect
}

func (t *Tx) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return t.raw.ExecContext(ctx, Rebind(t.dialect, query), args...)
}

func (t *Tx) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return t.raw.QueryContext(ctx, Rebind(t.dialect, query), args...)
}

func (t *Tx) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return t.raw.QueryRowContext(ctx, Rebind(t.dialect, query), args...)
}

func (t *Tx) Dialect() Dialect { return t.dialect }
func (t *Tx) Commit() error    { return t.raw.Commit() }
func (t *Tx) Rollback() error  { return t.raw.Rollback() }
