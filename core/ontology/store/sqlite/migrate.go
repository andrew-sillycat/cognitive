package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/andrew-sillycat/cognitive/core/ontology/logobject"
)

// Migrate initializes the local SQLite ledger schema idempotently inside a
// single transaction so Claw standalone runtimes share the same entity,
// relation, and provenance semantics as central Supabase runtimes.
func Migrate(ctx context.Context, db *sql.DB) error {
	if db == nil {
		return fmt.Errorf("sqlite migrate: nil database")
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("sqlite migrate begin tx: %w", err)
	}
	defer tx.Rollback()

	for _, ddl := range migrations {
		if _, err := tx.ExecContext(ctx, ddl); err != nil {
			return fmt.Errorf("sqlite migrate: %w", err)
		}
	}
	if err := logobject.Migrate(ctx, tx, false); err != nil {
		return err
	}
	return tx.Commit()
}

var migrations = []string{
	`CREATE TABLE IF NOT EXISTS entity (
		id                 TEXT PRIMARY KEY,
		entity_type        TEXT NOT NULL,
		tenant_id          TEXT NOT NULL,
		source_id          TEXT,
		identity_fields    TEXT NOT NULL DEFAULT '{}',
		props              TEXT NOT NULL DEFAULT '{}',
		inline_values      TEXT,
		feature_refs       TEXT,
		schema_release_ref TEXT,
		content_hash       TEXT NOT NULL DEFAULT '',
		seq                INTEGER NOT NULL DEFAULT 0,
		instance_rev       INTEGER NOT NULL DEFAULT 1,
		lifecycle_state    TEXT NOT NULL DEFAULT 'active' CHECK (lifecycle_state IN ('experimental','active','deprecated')),
		sync_state         TEXT DEFAULT 'pending',
		business_state     TEXT,
		schema_version     TEXT NOT NULL DEFAULT '1.0',
		oss_refs           TEXT,
		rag_refs           TEXT,
		created_at         TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
		updated_at         TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
	)`,
	`CREATE INDEX IF NOT EXISTS idx_sqlite_entity_type_tenant ON entity (entity_type, tenant_id)`,
	`CREATE INDEX IF NOT EXISTS idx_sqlite_entity_type_lifecycle ON entity (entity_type, lifecycle_state)`,

	`CREATE TABLE IF NOT EXISTS entity_relation (
		relation_id     TEXT PRIMARY KEY,
		tenant_id       TEXT NOT NULL DEFAULT '',
		from_entity_id  TEXT NOT NULL,
		relation_type   TEXT NOT NULL,
		to_entity_id    TEXT NOT NULL,
		properties      TEXT,
		confidence      REAL NOT NULL DEFAULT 1.0,
		run_id          TEXT,
		review_state    TEXT,
		lifecycle_state TEXT NOT NULL DEFAULT 'active' CHECK (lifecycle_state IN ('experimental','active','deprecated')),
		schema_version  TEXT NOT NULL DEFAULT '1.0',
		provenance_refs TEXT,
		instance_rev    INTEGER NOT NULL DEFAULT 1,
		effective_from  TEXT NOT NULL,
		effective_to    TEXT,
		created_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
	)`,
	`CREATE INDEX IF NOT EXISTS idx_sqlite_relation_from ON entity_relation (from_entity_id, relation_type)`,
	`CREATE INDEX IF NOT EXISTS idx_sqlite_relation_to ON entity_relation (to_entity_id, relation_type)`,
	`CREATE INDEX IF NOT EXISTS idx_sqlite_relation_tenant_type ON entity_relation (tenant_id, relation_type)`,
	`CREATE INDEX IF NOT EXISTS idx_sqlite_relation_effective ON entity_relation (from_entity_id, relation_type, to_entity_id, effective_from)`,

	`CREATE TABLE IF NOT EXISTS entity_provenance (
		id            INTEGER PRIMARY KEY AUTOINCREMENT,
		entity_id     TEXT NOT NULL,
		property_name TEXT NOT NULL DEFAULT '',
		origin        TEXT NOT NULL DEFAULT '{}',
		derivation    TEXT NOT NULL DEFAULT '{}',
		created_at    TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
	)`,
	`CREATE INDEX IF NOT EXISTS idx_sqlite_provenance_entity ON entity_provenance (entity_id, property_name)`,

	`CREATE TABLE IF NOT EXISTS provenance_mutation (
		id             INTEGER PRIMARY KEY AUTOINCREMENT,
		provenance_id  INTEGER NOT NULL,
		mutation_type  TEXT NOT NULL,
		actor          TEXT NOT NULL,
		previous_value TEXT,
		new_value      TEXT,
		reason         TEXT,
		evidence       TEXT,
		created_at     TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
	)`,
	`CREATE INDEX IF NOT EXISTS idx_sqlite_provenance_mutation ON provenance_mutation (provenance_id)`,

	`CREATE TABLE IF NOT EXISTS entity_state_history (
		id          INTEGER PRIMARY KEY AUTOINCREMENT,
		entity_id   TEXT NOT NULL,
		entity_type TEXT NOT NULL,
		from_state  TEXT NOT NULL DEFAULT '',
		to_state    TEXT NOT NULL,
		changed_by  TEXT NOT NULL DEFAULT '',
		changed_at  TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
	)`,
	`CREATE INDEX IF NOT EXISTS idx_sqlite_state_history_entity ON entity_state_history (entity_id, changed_at)`,
}
