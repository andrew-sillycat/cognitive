package logobject

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

func Migrate(ctx context.Context, tx *sql.Tx, postgres bool) error {
	ddl := []string{
		`CREATE TABLE IF NOT EXISTS ot_log_entry(
		log_id TEXT PRIMARY KEY NOT NULL, tenant_id TEXT NOT NULL,namespace TEXT NOT NULL,scope_id TEXT NOT NULL,
		object_type TEXT NOT NULL, object_id TEXT NOT NULL, log_type_id TEXT NOT NULL,
		definition_version TEXT NOT NULL,release_ref TEXT NOT NULL,retention_class TEXT NOT NULL,
		source_revision BIGINT NOT NULL CHECK(source_revision>0),prev_log_id TEXT REFERENCES ot_log_entry(log_id),
		entry_kind TEXT NOT NULL,before_value TEXT NOT NULL,after_value TEXT NOT NULL CHECK(after_value<>'' AND after_value<>before_value),
		commit_ref TEXT NOT NULL,actor_ref TEXT NOT NULL,audit_ref TEXT NOT NULL,
		occurred_at BIGINT NOT NULL,recorded_at BIGINT NOT NULL,effective_at BIGINT NOT NULL,time_quality TEXT NOT NULL,
		terminal BOOLEAN, rework BOOLEAN,
		CHECK((entry_kind='initial' AND before_value='' AND prev_log_id IS NULL) OR (entry_kind='transition' AND before_value<>'')))`,
		`CREATE UNIQUE INDEX IF NOT EXISTS ot_log_chain ON ot_log_entry(tenant_id,namespace,scope_id,object_type,object_id,log_type_id,source_revision DESC)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS ot_log_successor ON ot_log_entry(prev_log_id) WHERE prev_log_id IS NOT NULL`,
		`CREATE INDEX IF NOT EXISTS ot_log_commit ON ot_log_entry(tenant_id,namespace,scope_id,commit_ref,log_id)`,
	}
	if postgres {
		ddl = append(ddl, `CREATE OR REPLACE FUNCTION ot_immutable() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN RAISE EXCEPTION 'append-only history'; END $$`,
			`CREATE OR REPLACE TRIGGER ot_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON ot_log_entry FOR EACH STATEMENT EXECUTE FUNCTION ot_immutable()`)
	} else {
		// REPLACE can implicitly delete a conflicting row without firing
		// DELETE triggers. Cover every unique key and remove the hidden rowid.
		ddl[0] += " WITHOUT ROWID"
		ddl = append(ddl, `CREATE TRIGGER IF NOT EXISTS ot_no_replace BEFORE INSERT ON ot_log_entry
		WHEN EXISTS(SELECT 1 FROM ot_log_entry WHERE log_id=NEW.log_id OR prev_log_id=NEW.prev_log_id OR
		  (tenant_id,namespace,scope_id,object_type,object_id,log_type_id,source_revision)=
		  (NEW.tenant_id,NEW.namespace,NEW.scope_id,NEW.object_type,NEW.object_id,NEW.log_type_id,NEW.source_revision))
		BEGIN SELECT RAISE(ABORT,'duplicate history'); END`)
		for _, op := range []string{"UPDATE", "DELETE"} {
			ddl = append(ddl, "CREATE TRIGGER IF NOT EXISTS ot_block_"+op+" BEFORE "+op+" ON ot_log_entry BEGIN SELECT RAISE(ABORT,'append-only history'); END")
		}
	}
	for _, q := range ddl {
		if _, err := tx.ExecContext(ctx, q); err != nil {
			return err
		}
	}
	return nil
}

func placeholders(n, cols int) string {
	row := "(" + strings.Repeat("?,", cols-1) + "?)"
	return strings.Repeat(row+",", n-1) + row
}

func (s *Scope) appendBatch(ctx context.Context, batch []change, recorded int64) error {
	c := s.owner
	// One indexed predecessor lookup per changed identity, in one round trip.
	var args []any
	for _, v := range batch {
		args = append(args, v.kind, v.id, v.log)
	}
	q := `WITH wanted(kind,id,log) AS (VALUES ` + placeholders(len(batch), 3) + `)
	SELECT e.object_type,e.object_id,e.log_type_id,e.log_id,e.after_value,e.source_revision,e.effective_at
	FROM wanted w JOIN ot_log_entry e ON e.log_id=(
	SELECT log_id FROM ot_log_entry WHERE tenant_id=? AND namespace=? AND scope_id=? AND object_type=w.kind AND object_id=w.id AND log_type_id=w.log ORDER BY source_revision DESC LIMIT 1)`
	rows, err := sqlutil.QueryPostgres(ctx, c.tx, q, append(args, c.commit.Tenant, s.ns, s.id)...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var k key
		var prev, after string
		var rev, at int64
		if err = rows.Scan(&k.kind, &k.id, &k.log, &prev, &after, &rev, &at); err != nil {
			return err
		}
		i := slices.IndexFunc(batch, func(v change) bool { return v.key == k })
		if i < 0 || rev >= s.revision || after != batch[i].before {
			return errors.New("history predecessor mismatch")
		}
		v := &batch[i]
		v.prev = prev
		if at > v.effective {
			v.quality = "adjusted"
			if at-v.effective > 5000 {
				v.quality = "unreliable"
			}
			v.effective = at
		}
	}
	if err = rows.Err(); err != nil {
		return err
	}
	args = args[:0]
	for _, v := range batch {
		kind := "transition"
		if v.before == "" {
			kind = "initial"
		}
		var terminal, rework, prev any
		if v.prev != "" {
			prev = v.prev
		}
		sem := v.def.Semantics
		// Freeze interpretation under the entry's own definition. NULL means
		// unspecified, not "non-terminal" or "zero rework".
		if len(sem.TerminalValues) > 0 {
			terminal = slices.Contains(sem.TerminalValues, v.after)
		}
		if len(sem.ReworkTransitions) > 0 {
			rework = slices.Contains(sem.ReworkTransitions, schema.LogTransition{From: v.before, To: v.after})
		}
		args = append(args, v.idLog, c.commit.Tenant, s.ns, s.id, v.kind, v.id, v.log, v.def.Version, c.plan.release, v.def.RetentionClass,
			s.revision, prev, kind, v.before, v.after, c.commit.Ref, c.commit.Actor, v.audit, c.commit.At.UnixMilli(), recorded, v.effective, v.quality, terminal, rework)
	}
	res, err := sqlutil.ExecPostgres(ctx, c.tx, `INSERT INTO ot_log_entry(log_id,tenant_id,namespace,scope_id,object_type,object_id,log_type_id,
	definition_version,release_ref,retention_class,source_revision,prev_log_id,entry_kind,before_value,after_value,commit_ref,actor_ref,
	audit_ref,occurred_at,recorded_at,effective_at,time_quality,terminal,rework) VALUES `+placeholders(len(batch), 24), args...)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || int(n) != len(batch) {
		return errors.New("incomplete history batch")
	}
	return nil
}
