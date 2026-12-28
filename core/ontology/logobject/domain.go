package logobject

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// A constant view persists the active domain bindings without using the
// history table as a configuration store. Only the publisher needs DDL.
func (p *Plan) ProtectDomain(ctx context.Context, db *sql.DB, pg bool) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	exec := func(q string) error { _, err := tx.ExecContext(ctx, q); return err }
	exists := "SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE type='view' AND name='ot_domain_contract')"
	if pg {
		exists = "SELECT to_regclass('ot_domain_contract') IS NOT NULL"
	}
	var present bool
	if err = tx.QueryRowContext(ctx, exists).Scan(&present); err != nil {
		return err
	}
	defs := []schema.LogObjectTypeDef{}
	for _, d := range p.defs {
		if d.Source.Namespace == "domain" {
			defs = append(defs, d)
		}
	}
	if len(defs) == 0 && !present {
		return nil
	}
	if pg {
		if err = exec("LOCK TABLE entity IN SHARE ROW EXCLUSIVE MODE"); err != nil {
			return err
		}
		if err = tx.QueryRowContext(ctx, exists).Scan(&present); err != nil {
			return err
		}
	}
	if present {
		var raw string
		var old []schema.LogObjectTypeDef
		if err = tx.QueryRowContext(ctx, "SELECT config FROM ot_domain_contract").Scan(&raw); err != nil {
			return err
		}
		if err = json.Unmarshal([]byte(raw), &old); err != nil {
			return err
		}
		for _, d := range old {
			n, ok := p.byID[d.ID]
			a, _ := json.Marshal(d)
			b, _ := json.Marshal(n)
			if !ok || n.Source != d.Source || n.ReadPolicy != d.ReadPolicy || n.Version == d.Version && string(a) != string(b) {
				return fmt.Errorf("cannot disable, rebind or overwrite active history %s", d.ID)
			}
		}
	}
	// The model checker permits only code tokens. DDL has no bind parameters;
	// additionally reject quotes and escapes before embedding the JSON literal.
	config, err := json.Marshal(defs)
	if err != nil || strings.ContainsAny(string(config), "'\\") {
		return errors.New("invalid domain contract")
	}
	view := "CREATE VIEW ot_domain_contract AS SELECT '" + string(config) + "' AS config"
	if pg {
		view = strings.Replace(view, "CREATE VIEW", "CREATE OR REPLACE VIEW", 1)
	} else if err = exec("DROP VIEW IF EXISTS ot_domain_contract"); err != nil {
		return err
	}
	if err = exec(view); err != nil {
		return err
	}
	ddl := sqliteGuards
	if pg {
		ddl = postgresGuards
	}
	for _, q := range ddl {
		if err = exec(q); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ProjectDomain reads the same authoritative property as NormalizeFeatureStorage.
// The dedicated business_state column, when tracked, has its own write path.
func (p *Plan) ProjectDomain(kind, id string, props, inline map[string]json.RawMessage, business string) ([]State, error) {
	var states []State
	for _, d := range p.defs {
		src := d.Source
		if src.Namespace != "domain" || src.ObjectType != kind {
			continue
		}
		name := src.Property
		value := business
		if name != "business_state" {
			raw := props[name]
			if b, ok := inline[name]; ok {
				var feature struct {
					Value json.RawMessage `json:"value"`
				}
				if err := json.Unmarshal(b, &feature); err != nil {
					return nil, err
				}
				raw = feature.Value
			}
			value = ""
			if err := json.Unmarshal(raw, &value); err != nil {
				return nil, err
			}
		}
		if !slices.Contains(p.states[src].Enum, value) {
			return nil, fmt.Errorf("invalid state: %s", name)
		}
		states = append(states, State{Type: kind, ID: id, Property: name, Value: value})
	}
	return states, nil
}

// Match each transition against the entry staged immediately before the
// entity CAS. No connection-local bypass flag is needed, even for bulk Put.
var postgresGuards = []string{
	`CREATE OR REPLACE FUNCTION ot_guard_entity() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE d jsonb; k text; a text; b text;
BEGIN
 FOR d IN SELECT value FROM ot_domain_contract, jsonb_array_elements(config::jsonb)
          WHERE value->'source'->>'object_type'=OLD.entity_type LOOP
  IF TG_OP='DELETE' OR (NEW.tenant_id,NEW.id,NEW.entity_type) IS DISTINCT FROM (OLD.tenant_id,OLD.id,OLD.entity_type)
     OR NEW.instance_rev<OLD.instance_rev THEN RAISE EXCEPTION 'protected entity'; END IF;
  k:=d->'source'->>'property';
  a:=COALESCE(OLD.inline_values->k->>'value',OLD.props->>k);
  b:=COALESCE(NEW.inline_values->k->>'value',NEW.props->>k);
  IF k='business_state' THEN a:=OLD.business_state; b:=NEW.business_state; END IF;
  IF (NEW.props->k IS DISTINCT FROM OLD.props->k AND NEW.props->>k IS DISTINCT FROM b)
     OR (NEW.inline_values->k IS NOT NULL AND NEW.inline_values->k->>'value' IS DISTINCT FROM b)
     OR (a IS DISTINCT FROM b AND NOT EXISTS (
       SELECT 1 FROM ot_log_entry WHERE tenant_id=OLD.tenant_id AND namespace='domain' AND scope_id='root'
       AND object_type=OLD.entity_type AND object_id=OLD.id AND log_type_id=d->>'id' AND definition_version=d->>'version'
       AND source_revision=OLD.instance_rev+1 AND source_revision=NEW.instance_rev AND before_value=a AND after_value=b
     )) THEN RAISE EXCEPTION 'unlogged state write'; END IF;
 END LOOP;
 IF TG_OP='DELETE' THEN RETURN OLD; END IF;
 RETURN NEW;
END $$`,
	`CREATE OR REPLACE TRIGGER ot_guard_entity BEFORE UPDATE OR DELETE ON entity FOR EACH ROW EXECUTE FUNCTION ot_guard_entity()`,
	`CREATE OR REPLACE TRIGGER ot_block_truncate BEFORE TRUNCATE ON entity FOR EACH STATEMENT EXECUTE FUNCTION ot_immutable()`,
}

var sqliteGuards = []string{
	`CREATE TRIGGER IF NOT EXISTS ot_guard_replace BEFORE INSERT ON entity BEGIN
 SELECT RAISE(ABORT,'protected entity') WHERE EXISTS(
 WITH defs AS (SELECT value->>'$.source.property' k,value->>'$.source.object_type' kind
 FROM ot_domain_contract,json_each(config))
 SELECT 1 FROM entity e JOIN defs ON e.entity_type=kind
 WHERE (e.id=NEW.id OR e.rowid=NEW.rowid) AND
 (NEW.id IS NOT e.id OR NEW.tenant_id IS NOT e.tenant_id OR NEW.entity_type IS NOT e.entity_type
 OR NEW.props->k IS NOT e.props->k
 OR COALESCE((NEW.inline_values->k)->>'value',NEW.props->>k) IS NOT COALESCE((e.inline_values->k)->>'value',e.props->>k)
 OR (k='business_state' AND NEW.business_state IS NOT e.business_state)));
 END`,
	`CREATE TRIGGER IF NOT EXISTS ot_guard_delete BEFORE DELETE ON entity
 WHEN EXISTS(SELECT 1 FROM ot_domain_contract,json_each(config) WHERE value->>'$.source.object_type'=OLD.entity_type)
 BEGIN SELECT RAISE(ABORT,'protected entity'); END`,
	`CREATE TRIGGER IF NOT EXISTS ot_guard_update BEFORE UPDATE ON entity BEGIN
 SELECT RAISE(ABORT,'unlogged state write') WHERE EXISTS(
 WITH defs AS (SELECT value->>'$.source.property' k,value->>'$.id' label,value->>'$.version' ver
 FROM ot_domain_contract,json_each(config) WHERE value->>'$.source.object_type'=OLD.entity_type),
 vals AS (SELECT *,CASE WHEN k='business_state' THEN OLD.business_state ELSE COALESCE((OLD.inline_values->k)->>'value',OLD.props->>k) END a,
 CASE WHEN k='business_state' THEN NEW.business_state ELSE COALESCE((NEW.inline_values->k)->>'value',NEW.props->>k) END b FROM defs)
 SELECT 1 FROM vals WHERE NEW.id IS NOT OLD.id OR NEW.tenant_id IS NOT OLD.tenant_id OR NEW.entity_type IS NOT OLD.entity_type
 OR NEW.instance_rev<OLD.instance_rev OR (NEW.props->k IS NOT OLD.props->k AND NEW.props->>k IS NOT b)
 OR (NEW.inline_values->k IS NOT NULL AND (NEW.inline_values->k)->>'value' IS NOT b)
 OR (a IS NOT b AND NOT EXISTS(
 SELECT 1 FROM ot_log_entry WHERE tenant_id=OLD.tenant_id AND namespace='domain' AND scope_id='root'
 AND object_type=OLD.entity_type AND object_id=OLD.id AND log_type_id=label AND definition_version=ver
 AND source_revision=OLD.instance_rev+1 AND source_revision=NEW.instance_rev AND before_value=a AND after_value=b)));
 END`,
}
