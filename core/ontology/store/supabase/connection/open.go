// Package connection opens direct or session-pooled Supabase connections.
// The SQL protocol alone does not identify a Supabase project.
package connection

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

var testSchema = regexp.MustCompile("^cog_test_[0-9a-f]{24}$")

// Open selects a private application schema and verifies the service before
// creating anything. An empty schema is reserved for a read-only source.
func Open(ctx context.Context, dsn, schema string) (*sql.DB, error) {
	return open(ctx, dsn, schema, false)
}

// OpenFixture refuses non-local and unmarked projects before any schema DDL.
// Only the synthetic seed command needs access to the default fixture schema.
func OpenFixture(ctx context.Context, dsn string) (*sql.DB, error) {
	return open(ctx, dsn, "cognitive", true)
}

func open(ctx context.Context, dsn, schema string, fixture bool) (*sql.DB, error) {
	if strings.TrimSpace(dsn) == "" {
		return nil, errors.New("SUPABASE_DB_URL is required")
	}
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return nil, errors.New("invalid Supabase database URL")
	}
	if schema != "" && schema != "cognitive" && schema != "credit_dd" {
		return nil, errors.New("invalid Supabase application schema")
	}
	readOnly := schema == ""
	testScope := testSchema.MatchString(cfg.RuntimeParams["search_path"])
	if (fixture || testScope) && (cfg.Host != "127.0.0.1" || len(cfg.Fallbacks) != 0) {
		return nil, errors.New("fixture requires a single isolated loopback service")
	}
	if testScope {
		schema = cfg.RuntimeParams["search_path"]
	}
	if schema != "" {
		cfg.RuntimeParams["search_path"] = schema
	}
	var opts []stdlib.OptionOpenDB
	if readOnly {
		// Session poolers may ignore default_transaction_read_only in the
		// startup packet. Apply it on the session before the first query,
		// then restore it whenever database/sql borrows a connection.
		opts = append(opts, stdlib.OptionAfterConnect(setReadOnly),
			stdlib.OptionResetSession(func(ctx context.Context, conn *pgx.Conn) error {
				if err := setReadOnly(ctx, conn); err != nil {
					return driver.ErrBadConn
				}
				return nil
			}))
	}
	db := stdlib.OpenDB(*cfg, opts...)
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	fail := func(reason string) (*sql.DB, error) { db.Close(); return nil, errors.New(reason) }
	var ok bool
	if err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM pg_catalog.pg_roles WHERE rolname='supabase_admin')
 AND pg_catalog.to_regnamespace('auth') IS NOT NULL AND pg_catalog.to_regnamespace('storage') IS NOT NULL`).Scan(&ok); err != nil {
		return fail("cannot verify Supabase database connection")
	}
	if !ok {
		return fail("Supabase role or service schemas missing")
	}
	if fixture || testScope {
		var marker string
		if err := db.QueryRowContext(ctx, "SHOW cognitive.fixture").Scan(&marker); err != nil || marker != "isolated" {
			return fail("unmarked test service")
		}
	}
	if schema != "" {
		var exists bool
		if err = db.QueryRowContext(ctx, "SELECT pg_catalog.to_regnamespace($1) IS NOT NULL", schema).Scan(&exists); err != nil {
			return fail("cannot inspect application schema")
		}
		if !exists && !readOnly && cfg.RuntimeParams["default_transaction_read_only"] != "on" {
			if _, err = db.ExecContext(ctx, "CREATE SCHEMA IF NOT EXISTS "+pgx.Identifier{schema}.Sanitize()); err != nil {
				return fail(fmt.Sprintf("cannot create Supabase schema %s", schema))
			}
		}
		var active string
		if err = db.QueryRowContext(ctx, "SELECT current_schema()").Scan(&active); err != nil || active != schema {
			return fail("Supabase session does not have the required private search_path")
		}
	}
	return db, nil
}

func setReadOnly(ctx context.Context, conn *pgx.Conn) error {
	_, err := conn.Exec(ctx, "SET SESSION CHARACTERISTICS AS TRANSACTION READ ONLY")
	return err
}
