package logobject

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestHostOwnsRollback(t *testing.T) {
	both(t, func(t *testing.T, db *sql.DB, pg bool) {
		tx, err := db.Begin()
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		if _, err = tx.Exec("SAVEPOINT business_command"); err != nil {
			t.Fatal(err)
		}
		c := mount(t, fixtureModel()).Begin(tx, Commit{Tenant: "t", Actor: "user", Ref: "r", At: at(0)})
		s, err := c.Scope("harvest", "one", func() (int64, []State, error) {
			return 2, []State{proposal("A", "accepted")}, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Save([]State{proposal("A", "superseded")}); err != nil {
			t.Fatal(err)
		}
		if c.Flush(t.Context()) == nil {
			t.Fatal("missing replacement was accepted")
		}
		if _, err := tx.Exec("ROLLBACK TO SAVEPOINT business_command"); err != nil {
			t.Fatalf("host lost its transaction: %v", err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
	})
}

func TestBatchRollbackAndConflict(t *testing.T) {
	both(t, func(t *testing.T, db *sql.DB, pg bool) {
		ctx := t.Context()
		must := func(err error) {
			t.Helper()
			if err != nil {
				t.Fatal(err)
			}
		}
		exec := func(q string) { t.Helper(); _, err := db.Exec(q); must(err) }
		exec(`CREATE TABLE host_case(id TEXT PRIMARY KEY,rev INTEGER NOT NULL,decision TEXT NOT NULL)`)
		exec(`INSERT INTO host_case VALUES ('batch',1,'pending'),('race',1,'pending')`)
		exec(`CREATE TABLE host_receipt(cmd TEXT PRIMARY KEY,decision TEXT NOT NULL)`)
		exec(`CREATE TABLE host_audit(id TEXT PRIMARY KEY)`)
		if pg {
			exec(`CREATE FUNCTION fail_173() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.object_id='173' THEN RAISE EXCEPTION 'fault'; END IF; RETURN NEW; END $$`)
			exec(`CREATE TRIGGER fail_173 BEFORE INSERT ON ot_log_entry FOR EACH ROW EXECUTE FUNCTION fail_173()`)
		} else {
			exec(`CREATE TRIGGER fail_173 BEFORE INSERT ON ot_log_entry WHEN NEW.object_id='173' BEGIN SELECT RAISE(ABORT,'fault'); END`)
		}
		p := mount(t, fixtureModel())
		conflict := errors.New("stale")
		run := func(scope, cmd, decision string, expired bool) error {
			tx, err := db.BeginTx(ctx, nil)
			if err != nil {
				return err
			}
			defer tx.Rollback()
			// Acquire the host lock before replay and CAS, even on SQLite.
			if _, err = tx.Exec("UPDATE host_case SET rev=rev WHERE id=$1", scope); err != nil {
				return err
			}
			var prev string
			err = tx.QueryRow("SELECT decision FROM host_receipt WHERE cmd=$1", cmd).Scan(&prev)
			if err == nil {
				if prev != decision {
					return conflict
				}
				return nil
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			var before, after []State
			c := p.Begin(tx, Commit{Tenant: "tenant", Actor: "owner", Ref: cmd, At: at(0)})
			s, err := c.Scope("harvest", scope, func() (int64, []State, error) {
				var rev int64
				var old string
				if err := tx.QueryRow(`SELECT decision FROM host_case WHERE id=$1`, scope).Scan(&old); err != nil {
					return 0, nil, err
				}
				err := tx.QueryRow(`UPDATE host_case SET rev=rev+1,decision=$1 WHERE id=$2 AND rev=1 RETURNING rev`, decision, scope).Scan(&rev)
				if errors.Is(err, sql.ErrNoRows) {
					return 0, nil, conflict
				}
				n := 300
				if scope == "race" {
					n = 1
				}
				for i := 1; i <= n; i++ {
					id := fmt.Sprintf("%03d", i)
					before = append(before, proposal(id, old))
					after = append(after, proposal(id, decision))
				}
				return rev, before, err
			})
			if err != nil {
				return err
			}
			if expired {
				return errors.New("expired evidence")
			}
			if _, err = tx.Exec(`INSERT INTO host_receipt VALUES ($1,$2)`, cmd, decision); err != nil {
				return err
			}
			if _, err = tx.Exec(`INSERT INTO host_audit VALUES ($1)`, cmd); err != nil {
				return err
			}
			if err = s.Save(after); err != nil {
				return err
			}
			if err = c.Flush(ctx); err != nil {
				return err
			}
			return tx.Commit()
		}
		for _, expired := range []bool{false, true} {
			want := "fault"
			if expired {
				want = "expired evidence"
			}
			if err := run("batch", "cmd", "accepted", expired); err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("expected %s, got %v", want, err)
			}
			count(t, db, 0, "")
			var n int
			must(db.QueryRow("SELECT rev+(SELECT count(*) FROM host_receipt)+(SELECT count(*) FROM host_audit) FROM host_case WHERE id='batch' AND decision='pending'").Scan(&n))
			if n != 1 {
				t.Fatal("host changes survived")
			}
		}
		if pg {
			exec("DROP TRIGGER fail_173 ON ot_log_entry")
		} else {
			exec("DROP TRIGGER fail_173")
		}
		must(run("batch", "cmd", "accepted", false))
		must(run("batch", "cmd", "accepted", false))
		if !errors.Is(run("batch", "cmd", "rejected", false), conflict) {
			t.Fatal("command content mismatch not caught")
		}
		count(t, db, 300, "WHERE commit_ref='cmd' AND source_revision=2")
		results := make(chan error, 2)
		for _, choice := range []string{"accepted", "rejected"} {
			go func() { results <- run("race", choice, choice, false) }()
		}
		a, b := <-results, <-results
		if !(a == nil && errors.Is(b, conflict) || b == nil && errors.Is(a, conflict)) {
			t.Fatalf("race: %v %v", a, b)
		}
		count(t, db, 1, "WHERE scope_id='race'")
		for _, q := range []string{"DELETE FROM ot_log_entry", "UPDATE ot_log_entry SET actor_ref='change'"} {
			if _, err := db.Exec(q); err == nil {
				t.Fatal("history mutation allowed")
			}
		}
	})
}
