// Package actionlog upgrades the intent log without fabricating historical effects.
package actionlog

import (
	"context"
	"database/sql"
	"fmt"
)

// Migrate runs under the caller's schema transaction. Incompatible existing
// tables must stop the upgrade, never be accepted as a completed migration.
func Migrate(ctx context.Context, tx *sql.Tx) error {
	exec := func(s string) error {
		_, err := tx.ExecContext(ctx, s)
		if err != nil {
			return fmt.Errorf("action migration: %w (%s)", err, s)
		}
		return nil
	}
	if err := exec("CREATE TABLE IF NOT EXISTS action_schema_migration(version INTEGER PRIMARY KEY)"); err != nil {
		return err
	}
	if err := exec("LOCK TABLE action_schema_migration IN EXCLUSIVE MODE"); err != nil {
		return err
	}
	var installed int
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM action_schema_migration WHERE version=1").Scan(&installed); err != nil {
		return err
	}
	if installed != 0 {
		return nil
	}
	for _, field := range []string{"tenant_id TEXT", "org_id TEXT", "actor_id TEXT", "case_id TEXT", "command_id TEXT", "tx_seq BIGINT", "model_version TEXT", "action_version TEXT", "preflight_digest TEXT", "typed_parameters TEXT", "decision_basis TEXT", "atomic_changeset TEXT", "summary_template TEXT"} {
		if err := exec("ALTER TABLE action_log ADD COLUMN " + field); err != nil {
			return err
		}
	}
	for _, s := range []string{
		"CREATE INDEX action_log_replay ON action_log(tenant_id,tx_seq,log_id)",
		"CREATE TABLE action_watermark(tenant_id TEXT PRIMARY KEY,tx_seq BIGINT NOT NULL CHECK(tx_seq>0))",
		`CREATE TABLE action_proposal(tenant_id TEXT NOT NULL, proposal_id TEXT NOT NULL, action_id TEXT NOT NULL, binding TEXT NOT NULL,
    PRIMARY KEY(tenant_id,proposal_id))`,
		`CREATE TABLE action_receipt(tenant_id TEXT NOT NULL,org_id TEXT NOT NULL,actor_id TEXT NOT NULL,case_id TEXT NOT NULL,
    action_id TEXT NOT NULL,command_id TEXT NOT NULL,payload_hash TEXT NOT NULL,proposal_id TEXT NOT NULL,
    log_id TEXT NOT NULL REFERENCES action_log(log_id),tx_seq BIGINT NOT NULL,instance_rev BIGINT NOT NULL,
    PRIMARY KEY(tenant_id,org_id,actor_id,case_id,action_id,command_id),UNIQUE(tenant_id,proposal_id))`,
		`CREATE TABLE action_outbox(delivery_key TEXT PRIMARY KEY,tenant_id TEXT NOT NULL,tx_seq BIGINT NOT NULL,
    log_id TEXT NOT NULL REFERENCES action_log(log_id),payload TEXT NOT NULL,status TEXT NOT NULL DEFAULT 'pending')`,
	} {
		if err := exec(s); err != nil {
			return err
		}
	}
	if err := exec(`CREATE FUNCTION action_bump_rev() RETURNS trigger LANGUAGE plpgsql AS $$
   BEGIN NEW.instance_rev := OLD.instance_rev + 1; RETURN NEW; END $$`); err != nil {
		return err
	}
	// Keep existing writers in the version fence. A lock-only UPDATE of
	// updated_at and projection maintenance do not change business state.
	for _, r := range []struct{ table, cols string }{
		{"entity", "tenant_id,id,entity_type,props,identity_fields,inline_values,seq,content_hash,lifecycle_state,business_state,expires_at"},
		{"entity_relation", "tenant_id,relation_id,from_entity_id,to_entity_id,relation_type,properties,review_state,lifecycle_state,effective_from,effective_to,provenance_refs,confidence"},
		{"op_dd_case", "tenant_id,id,branch_org_id,subject_entity_id,owner_actor_id,reviewer_actor_id,reviewer_assigned_by,status,sealed_snapshot_digest"},
	} {
		if err := exec("ALTER TABLE " + r.table + " ADD COLUMN instance_rev BIGINT NOT NULL DEFAULT 1"); err != nil {
			return err
		}
		prefix := "CREATE TRIGGER " + r.table + "_rev "
		update := "UPDATE OF " + r.cols + " ON " + r.table + " FOR EACH ROW "
		s := prefix + "BEFORE " + update + "EXECUTE FUNCTION action_bump_rev()"
		if err := exec(s); err != nil {
			return err
		}
	}
	return exec("INSERT INTO action_schema_migration(version) VALUES(1)")
}
