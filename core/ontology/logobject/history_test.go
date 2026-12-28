package logobject

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestReadHistory(t *testing.T) {
	both(t, func(t *testing.T, db *sql.DB, pg bool) {
		ctx := t.Context()
		m := fixtureModel()
		p := mount(t, m)
		must := func(err error) {
			t.Helper()
			if err != nil {
				t.Fatal(err)
			}
		}
		var before []State
		for i, n := range []int{0, 20, 60, 70} {
			v := []string{"open", "resolved"}[i%2]
			after := []State{gap(v), proposal("P", []string{"pending", "pending", "pending", "accepted"}[i])}
			must(save(ctx, db, p, "one", int64(i+1), n, before, after))
			before = after
		}
		m.LogObjectTypes[1].Version = "2"
		m.LogObjectTypes[1].Semantics = schema.LogSemantics{}
		p = mount(t, m)
		reader := NewReader(db)
		q := Query{Tenant: "tenant", Actor: "viewer", Namespace: "harvest", ScopeID: "one", Type: "GapItem", ID: "G", LogType: "GapItemHistory", Limit: 1}
		allowed := true
		auth := func(r Resource) Access {
			return Access{Scope: r.ScopeID == "one", Instance: r.ID == "G", Property: allowed, Policy: r.Policy == "read"}
		}
		h, err := reader.ReadHistory(ctx, p, q, auth)
		must(err)
		if h.Next == "" || len(h.Items) != 1 || h.Incomplete || h.Stats["1"].ClosedMS["open"] != 30*time.Minute.Milliseconds() || h.Stats["1"].Reworks != 1 || h.OpenMS != nil {
			t.Fatalf("bad statistics %+v", h)
		}
		q.Expand = h.Items[0].LogID
		h, err = reader.ReadHistory(ctx, p, q, auth)
		must(err)
		if len(h.Related) != 0 {
			t.Fatal("related access bypass")
		}
		h, err = reader.ReadHistory(ctx, p, q, func(r Resource) Access { return Access{true, true, true, true} })
		must(err)
		if len(h.Related) != 1 || h.Related[0].ID != "P" {
			t.Fatal("missing authorized change")
		}
		q.Expand = ""
		q.Cursor = h.Next
		allowed = false
		if _, err = reader.ReadHistory(ctx, p, q, auth); !errors.Is(err, ErrDenied) {
			t.Fatal("revocation ignored")
		}
		allowed = true
		for _, field := range []string{"scope", "actor", "tenant", "type", "cursor"} {
			bad := q
			switch field {
			case "scope":
				bad.ScopeID = "two"
			case "actor":
				bad.Actor = "other"
			case "tenant":
				bad.Tenant = "other"
			case "type":
				bad.Type = "ChangeProposal"
				bad.ID = "P"
				bad.LogType = "ChangeProposalHistory"
			case "cursor":
				bad.Cursor += "!"
			}
			if _, err = reader.ReadHistory(ctx, p, bad, func(Resource) Access { return Access{true, true, true, true} }); err == nil {
				t.Fatal(field)
			}
		}
		must(save(ctx, db, p, "one", 5, 50, before, []State{gap("open"), before[1]}))
		page, err := reader.ReadHistory(ctx, p, q, auth)
		must(err)
		if page.Items[0].Revision != 3 || page.Cutoff != 4 || page.AsOf != h.AsOf {
			t.Fatal("cursor drift")
		}
		q.Cursor = ""
		page, err = reader.ReadHistory(ctx, p, q, auth)
		must(err)
		if !page.Incomplete || page.Items[0].Quality != "unreliable" || page.OpenMS != nil {
			t.Fatal("unreliable time counted")
		}
	})
}

func TestFacilityDurations(t *testing.T) {
	both(t, func(t *testing.T, db *sql.DB, pg bool) {
		ctx := t.Context()
		p, err := Compile(facility())
		if err != nil {
			t.Fatal(err)
		}
		before := []State{{Type: "CreditFacility", ID: "FIN-A", Property: "approval_status", Value: "Draft"}}
		for i, n := range []int{0, 20, 30, 60} {
			after := append([]State(nil), before...)
			after[0].Value = []string{"Reviewing", "Returned", "Reviewing", "Approved"}[i]
			tx, err := db.Begin()
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()
			c := p.Begin(tx, Commit{"tenant", "owner", after[0].Value, at(n)})
			s, err := c.Scope("domain", "root", func() (int64, []State, error) { return int64(i + 1), before, nil })
			if err != nil {
				t.Fatal(err)
			}
			if err = s.Save(after); err != nil {
				t.Fatal(err)
			}
			if err = c.Flush(ctx); err != nil {
				t.Fatal(err)
			}
			if err = tx.Commit(); err != nil {
				t.Fatal(err)
			}
			before = after
		}
		q := Query{Tenant: "tenant", Actor: "viewer", Namespace: "domain", ScopeID: "root", Type: "CreditFacility", ID: "FIN-A", LogType: "approval"}
		h, err := NewReader(db).ReadHistory(ctx, p, q, func(Resource) Access { return Access{true, true, true, true} })
		if err != nil || !h.Incomplete || h.Stats["1"].ClosedMS["Reviewing"] != 50*time.Minute.Milliseconds() || h.Stats["1"].Reworks != 1 || h.OpenMS != nil {
			t.Fatalf("%+v: %v", h, err)
		}
	})
}
