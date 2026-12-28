package logobject

import (
	"database/sql"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func facility() *schema.OntologyModel {
	return &schema.OntologyModel{Version: "1",
		EntityTypes: map[string]schema.EntityTypeDef{"CreditFacility": {Properties: map[string]schema.PropertyDef{
			"approval_status": {Type: "string", Validation: &schema.ValidationDef{Enum: []string{"Draft", "Reviewing", "Returned", "Approved"}}},
		}}},
		LogObjectTypes: []schema.LogObjectTypeDef{{ID: "approval", Version: "1", Kind: "state_transition", Source: schema.LogSource{Namespace: "domain", ObjectType: "CreditFacility", Property: "approval_status"}, Capture: schema.LogCapture{OnChange: true}, ReadPolicy: "read", Semantics: schema.LogSemantics{TerminalValues: []string{"Approved"}, ReworkTransitions: []schema.LogTransition{{From: "Reviewing", To: "Returned"}}}}}}
}

func TestProtectedDomain(t *testing.T) {
	both(t, func(t *testing.T, db *sql.DB, pg bool) {
		typ := "text"
		if pg {
			typ = "jsonb"
		}
		must := func(err error) {
			t.Helper()
			if err != nil {
				t.Fatal(err)
			}
		}
		_, err := db.Exec(`CREATE TABLE entity (tenant_id TEXT,id TEXT PRIMARY KEY,entity_type TEXT,props ` + typ + `,inline_values ` + typ + `,business_state TEXT,instance_rev BIGINT)`)
		must(err)
		_, err = db.Exec(`INSERT INTO entity VALUES('tenant','A','CreditFacility','{"approval_status":"Draft"}',NULL,'',1)`)
		must(err)
		m := facility()
		p, err := Compile(m)
		must(err)
		must(p.ProtectDomain(t.Context(), db, pg))
		must(p.ProtectDomain(t.Context(), db, pg))
		blocked := []string{
			`UPDATE entity SET props='{"approval_status":"Approved"}'`,
			`UPDATE entity SET props='{}'`,
			`UPDATE entity SET inline_values='{"approval_status":{"value":"Approved"}}'`,
			`UPDATE entity SET entity_type='Other'`,
			`DELETE FROM entity`,
		}
		if pg {
			blocked = append(blocked, `TRUNCATE entity`)
		} else {
			blocked = append(blocked, `INSERT OR REPLACE INTO entity VALUES('tenant','A','CreditFacility','{"approval_status":"Approved"}',NULL,'',1)`)
		}
		for _, stmt := range blocked {
			if _, err = db.Exec(stmt); err == nil {
				t.Fatal("bypass: " + stmt)
			}
		}
		_, err = db.Exec(`UPDATE entity SET props='{"approval_status":"Draft","other":true}'`)
		must(err)
		count(t, db, 0, "")
		// An authorized write follows the same guard on both engines.
		tx, err := db.Begin()
		must(err)
		defer tx.Rollback()
		v := State{Type: "CreditFacility", ID: "A", Property: "approval_status", Value: "Draft"}
		c := p.Begin(tx, Commit{"tenant", "reviewer", "C", at(0)})
		s, err := c.Scope("domain", "root", func() (int64, []State, error) { return 2, []State{v}, nil })
		must(err)
		v.Value = "Approved"
		must(s.Save([]State{v}))
		must(c.Flush(t.Context()))
		_, err = tx.Exec(`UPDATE entity SET props='{"approval_status":"Approved"}',inline_values='{"approval_status":{"value":"Approved"}}',instance_rev=2`)
		must(err)
		must(tx.Commit())
		count(t, db, 1, "")
		if !pg {
			if _, err = db.Exec(`INSERT OR REPLACE INTO ot_log_entry SELECT * FROM ot_log_entry`); err == nil {
				t.Fatal("replaced history")
			}
		}
		m.LogObjectTypes = nil
		empty, err := Compile(m)
		must(err)
		if empty.ProtectDomain(t.Context(), db, pg) == nil {
			t.Fatal("old model disabled protection")
		}
	})
}
