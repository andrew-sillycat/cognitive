package logobject

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/action"
	"github.com/andrew-sillycat/cognitive/core/ontology/fact"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
	_ "modernc.org/sqlite"
)

func TestMain(m *testing.M) { os.Exit(testsupabase.Run(m)) }

func both(t *testing.T, run func(*testing.T, *sql.DB, bool)) {
	for _, pg := range []bool{false, true} {
		name := "sqlite"
		if pg {
			name = "postgres"
		}
		t.Run(name, func(t *testing.T) {
			var db *sql.DB
			var err error
			if pg {
				db, err = testsupabase.Open(t, "")
			} else {
				db, err = sql.Open("sqlite", filepath.Join(t.TempDir(), "test.db")+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
				if err == nil {
					t.Cleanup(func() { db.Close() })
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			tx, err := db.Begin()
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()
			if err = Migrate(t.Context(), tx, pg); err != nil {
				t.Fatal(err)
			}
			if err = tx.Commit(); err != nil {
				t.Fatal(err)
			}
			run(t, db, pg)
		})
	}
}

func fixtureModel() *schema.OntologyModel {
	m := &schema.OntologyModel{Version: "1"}
	for i, kind := range []string{"ChangeProposal", "GapItem"} {
		state := schema.HostStateDef{Initial: true, OnChange: true, Enum: []string{"pending", "accepted", "rejected", "superseded"}, Acceptance: &schema.AcceptanceDef{Accepted: "accepted", Superseded: "superseded"}}
		sem := schema.LogSemantics{TerminalValues: []string{"accepted", "rejected", "superseded"}}
		if i == 1 {
			state.Enum = []string{"open", "resolved"}
			state.Acceptance = nil
			sem = schema.LogSemantics{TerminalValues: []string{"resolved"}, ReworkTransitions: []schema.LogTransition{{From: "resolved", To: "open"}}}
		}
		m.HostObjectTypes = append(m.HostObjectTypes, schema.HostObjectTypeDef{Namespace: "harvest", ObjectType: kind, Properties: map[string]schema.HostStateDef{"status": state}})
		m.LogObjectTypes = append(m.LogObjectTypes, schema.LogObjectTypeDef{ID: kind + "History", Version: "1", Kind: "state_transition", Source: schema.LogSource{Namespace: "harvest", ObjectType: kind, Property: "status"}, Capture: schema.LogCapture{Initial: true, OnChange: true}, ReadPolicy: "read", Semantics: sem})
	}
	return m
}

func mount(t *testing.T, m *schema.OntologyModel) *Plan {
	t.Helper()
	p, err := Compile(m)
	if err != nil {
		t.Fatal(err)
	}
	if p, err = p.BindHost("harvest", fixtureModel().HostObjectTypes, func(id string) bool { return id == "read" }); err != nil {
		t.Fatal(err)
	}
	return p
}

func proposal(id, value string) State {
	return State{Type: "ChangeProposal", ID: id, Property: "status", Value: value, ValueDigest: "digest:" + id, EvidenceRef: "anchor:" + id, AuditRef: "audit:" + id}
}
func gap(value string) State {
	return State{Type: "GapItem", ID: "G", Property: "status", Value: value}
}
func at(minute int) time.Time { return time.Date(2025, 12, 29, 9, minute, 0, 0, time.UTC) }
func count(t *testing.T, db *sql.DB, want int, where string) {
	t.Helper()
	var n int
	if err := db.QueryRow("SELECT count(*) FROM ot_log_entry " + where).Scan(&n); err != nil || n != want {
		t.Fatalf("%s: count=%d want=%d err=%v", where, n, want, err)
	}
}

// A host owns the row fence, business writes, command receipt and outer commit.
func save(ctx context.Context, db *sql.DB, p *Plan, id string, rev int64, minute int, before []State, saves ...[]State) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	c := p.Begin(tx, Commit{Tenant: "tenant", Actor: "owner", Ref: fmt.Sprintf("%s-R%d", id, rev), At: at(minute)})
	for i, after := range saves {
		got, err := c.Scope("harvest", id, func() (int64, []State, error) {
			if i != 0 {
				return 0, nil, errors.New("second lock")
			}
			return rev, before, nil
		})
		if err != nil {
			return err
		}
		if got.Revision() != rev {
			return errors.New("revision changed")
		}
		if err = got.Save(after); err != nil {
			return err
		}
	}
	if err = c.Flush(ctx); err != nil {
		return err
	}
	return tx.Commit()
}

func TestHostDecisions(t *testing.T) {
	both(t, func(t *testing.T, db *sql.DB, pg bool) {
		m := fixtureModel()
		p := mount(t, m)
		unbound, err := Compile(m)
		if err != nil {
			t.Fatal(err)
		}
		if err = save(t.Context(), db, unbound, "bad", 1, 0, nil, []State{gap("open")}); err == nil {
			t.Fatal("unbound host activated")
		}
		links := p.Links()
		if len(links) != 2 || !links[0].ReadOnly || links[0].Cardinality != "1:N" || links[0].ID != "history_ChangeProposalHistory" {
			t.Fatal(links)
		}
		if _, err := p.BindHost("harvest", nil, func(string) bool { return true }); err == nil {
			t.Fatal("unregistered host")
		}
		if _, err := p.BindHost("harvest", m.HostObjectTypes, nil); err == nil {
			t.Fatal("unregistered policy")
		}
		m.LogObjectTypes = m.LogObjectTypes[:1]
		before := []State{proposal("A", "pending"), proposal("B", "pending"), gap("open")}
		r41 := []State{proposal("B", "rejected"), gap("resolved"), proposal("A", "accepted")}
		ctx := t.Context()
		must := func(err error) {
			t.Helper()
			if err != nil {
				t.Fatal(err)
			}
		}
		must(save(ctx, db, mount(t, m), "one", 41, 20, before, r41))
		count(t, db, 2, "")
		must(save(ctx, db, p, "two", 41, 20, before, r41))
		count(t, db, 5, "")
		r42 := append([]State{proposal("C", "pending")}, r41...)
		must(save(ctx, db, p, "two", 42, 70, r41, r42))
		r43 := []State{proposal("A", "superseded"), proposal("C", "accepted"), gap("resolved"), proposal("B", "rejected")}
		temp := append([]State(nil), r43...)
		temp[2] = gap("open")
		must(save(ctx, db, p, "two", 43, 90, r42, temp, r43))
		count(t, db, 6, "WHERE scope_id='two'")
		count(t, db, 2, "WHERE scope_id='two' AND prev_log_id IS NOT NULL")
		must(save(ctx, db, p, "two", 44, 91, r43, temp, r43))
		count(t, db, 8, "")
		for _, field := range []string{"value", "anchor", "delete", "duplicate", "enum", "chain", "retire"} {
			before := append([]State(nil), r43...)
			next := append([]State(nil), r43...)
			switch field {
			case "value":
				next[1].ValueDigest = "changed"
			case "anchor":
				next[1].EvidenceRef = "changed"
			case "delete":
				next = next[:3]
			case "duplicate":
				next = append(next, next[1])
			case "enum":
				next[0].Value = "invalid"
			case "chain":
				before[2] = gap("open")
			case "retire":
				next[1].Value = "superseded"
			}
			if err := save(ctx, db, p, "two", 45, 92, before, next); err == nil {
				t.Errorf("permitted %s", field)
			}
		}
		must(save(ctx, db, p, "three", 1, 0, nil, []State{proposal("A", "accepted")}))
		count(t, db, 1, "WHERE scope_id='three' AND entry_kind='initial'")
		must(save(ctx, db, p, "derived", 43, 90, append(r42, proposal("derived", "accepted")), append(r43, proposal("derived", "superseded"))))
		count(t, db, 3, "WHERE scope_id='derived'")
		m.LogObjectTypes[0].Capture.Initial = false
		skip := mount(t, m)
		must(save(ctx, db, skip, "skip", 1, 0, nil, []State{proposal("A", "pending")}))
		count(t, db, 0, "WHERE scope_id='skip'")
		must(save(ctx, db, skip, "skip", 2, 1, []State{proposal("A", "pending")}, []State{proposal("A", "rejected")}))
		count(t, db, 1, "WHERE scope_id='skip' AND entry_kind='transition' AND prev_log_id IS NULL")
	})
}

func TestVerifiedReplacementHistory(t *testing.T) {
	both(t, func(t *testing.T, db *sql.DB, pg bool) {
		m := fixtureModel()
		m.Actions = []schema.ActionDef{{ID: "replace", TargetEntity: "ChangeProposal",
			Parameters: []schema.ActionParamDef{{Name: "replaces", Type: "string", Required: true}},
			StateTransitions: []schema.ActionStateTransitionDef{
				{ObjectType: "ChangeProposal", Property: "status", From: "pending", To: "accepted"},
				{ObjectType: "ChangeProposal", Property: "status", From: "accepted", To: "superseded"},
			}}}
		p := mount(t, m)
		guards, err := action.Compile(m, nil)
		if err != nil {
			t.Fatal(err)
		}
		scope := fact.Scope{Tenant: "tenant", Namespace: "harvest", ID: "DD-17"}
		fields := map[fact.Field]fact.Cell{}
		image := func() fact.Surface {
			s, err := fact.Freeze(scope, fields)
			if err != nil {
				t.Fatal(err)
			}
			return s
		}
		k := fact.Field{Type: "ChangeProposal", Property: "status", ID: "A"}
		n := k
		n.ID = "C"
		a := fact.Cell{Value: "accepted", Digest: "old", Dimension: "income", Evidence: "original"}
		c := fact.Cell{Value: "pending", Digest: "corrected", Dimension: "income", Evidence: "new"}
		fields[k], fields[n] = a, c
		fields[fact.Field{Type: "GapItem", ID: "G", Property: "status"}] = fact.Cell{Value: "resolved"}
		before := image()
		a.Value, c.Value, c.Replaces = "superseded", "accepted", "A"
		fields[k], fields[n] = a, c
		after := image()
		e := []schema.EvidenceRef{{ID: "new"}}
		in := action.Input{Scope: scope, Before: before, Actor: "reviewer", ActorKind: "human", At: at(43), ModelVersion: "1", ActionVersion: "1",
			Authorized: true, VerifiedEvidence: e, ExpectedRevision: 42, Revision: 42, Proposal: schema.ActionProposal{
				ID: "P", ActionRef: "replace", Parameters: map[string]any{"replaces": "A"}, EvidenceRefs: e, TargetRef: schema.ObjectRef{Type: k.Type, ID: n.ID}}}
		if d, err := guards.Verify(t.Context(), in, action.Outcome{After: after}); err != nil || d.Decision != "allow" {
			t.Fatal(d, err)
		}
		tx, err := db.Begin()
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		capture := p.Begin(tx, Commit{Tenant: scope.Tenant, Actor: in.Actor, Ref: "R43", At: in.At})
		if err = capture.Stage(43, before, after); err != nil {
			t.Fatal(err)
		}
		if err = capture.Flush(t.Context()); err != nil {
			t.Fatal(err)
		}
		if err = tx.Commit(); err != nil {
			t.Fatal(err)
		}
		count(t, db, 2, "WHERE commit_ref='R43' AND object_id IN ('A','C')")
		count(t, db, 0, "WHERE object_id='G'")
	})
}
