package operational_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func processStores(t *testing.T, run func(*testing.T, operational.Store)) {
	t.Helper()
	t.Run("memory", func(t *testing.T) { run(t, operational.NewMemoryStore()) })
	t.Run("postgres", func(t *testing.T) {
		run(t, operational.NewSQLStore(processDB(t)))
	})
}

func processDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := testsupabase.Open(t, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := supabase.Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	return db
}

func processCoordinator(store operational.Store) *operational.Coordinator {
	model := creditDDTestModel()
	model.MaterialCatalog = nil
	return operational.NewCoordinator(operational.StaticModelProvider{Model: model}, store, nil)
}

func request(actor, key string, revision int64) context.Context {
	return operational.WithCaseRequest(context.Background(), operational.CaseRequest{ActorID: actor, Branch: "north", Key: key, ExpectedRev: revision})
}

func sameResponse(t *testing.T, first, second *operational.DDCase) {
	t.Helper()
	a, _ := json.Marshal(first)
	b, _ := json.Marshal(second)
	if string(a) != string(b) || first == nil || second == nil || first.Replayed == second.Replayed {
		t.Fatalf("expected one commit and one replay: %s / %s", a, b)
	}
}

func TestCaseProcessConcurrentRetry(t *testing.T) {
	processStores(t, func(t *testing.T, store operational.Store) {
		c := processCoordinator(store)
		parallel := func(fn func() (*operational.DDCase, error)) *operational.DDCase {
			t.Helper()
			var rows [2]*operational.DDCase
			var errs [2]error
			var wg sync.WaitGroup
			for i := range rows {
				wg.Go(func() { rows[i], errs[i] = fn() })
			}
			wg.Wait()
			if errs[0] != nil || errs[1] != nil {
				t.Fatalf("concurrent errors: %v", errs)
			}
			sameResponse(t, rows[0], rows[1])
			if rows[0].Replayed {
				return rows[1]
			}
			return rows[0]
		}
		create := func() (*operational.DDCase, error) { return c.CreateCase(request("alice", "create", 0), processCase()) }
		initial := parallel(create)
		b := processCase()
		b.ID = "B"
		if _, err := c.CreateCase(request("alice", "create", 0), b); !errors.Is(err, operational.ErrCaseCommandConflict) {
			t.Fatal(err)
		}
		if row, err := store.GetCase(t.Context(), "bank", "B"); err != nil || row != nil {
			t.Fatalf("orphan: %+v %v", row, err)
		}
		send := func() (*operational.DDCase, error) {
			return c.AdvanceCaseStatus(request("alice", "send", 1), "bank", "A", schema.CaseStatusInReview)
		}
		submitted := parallel(send)
		if _, err := c.AssignReviewer(t.Context(), "bank", "A", "lead", "bob"); err != nil {
			t.Fatal(err)
		}
		if _, err := c.AdvanceCaseStatus(request("alice", "send", 3), "bank", "A", schema.CaseStatusReadyToSeal); !errors.Is(err, operational.ErrCaseCommandConflict) {
			t.Fatal(err)
		}
		if _, err := c.AdvanceCaseStatus(request("alice", "advance", 2), "bank", "A", schema.CaseStatusReadyToSeal); !errors.Is(err, operational.ErrCaseRevision) {
			t.Fatal(err)
		}
		seal := func() (*operational.DDCase, error) { return c.SealCase(request("bob", "seal", 3), "bank", "A", "bob") }
		final := parallel(seal)
		for _, tc := range []struct {
			first *operational.DDCase
			retry func() (*operational.DDCase, error)
		}{{initial, create}, {submitted, send}, {final, seal}} {
			again, err := tc.retry()
			if err != nil {
				t.Fatal(err)
			}
			sameResponse(t, tc.first, again)
		}
		h, err := c.ProcessLog(request("bob", "", 0), "bank", "A", 0, "")
		if err != nil || len(h.Items) != 3 || h.HeadRev != 4 || h.Items[0].Previous != 2 || h.Items[0].To != "Sealed" {
			t.Fatalf("history: %+v %v", h, err)
		}
	})
}

func TestCaseProcessPagingAndRevocation(t *testing.T) {
	processStores(t, func(t *testing.T, store operational.Store) {
		c := processCoordinator(store)
		dd := processCase()
		dd.ReviewerActorID, dd.ReviewerAssignedBy = "bob", "lead"
		if _, err := c.CreateCase(t.Context(), dd); err != nil {
			t.Fatal(err)
		}
		advance := func(actor, key, status string, rev int64) {
			t.Helper()
			if _, err := c.AdvanceCaseStatus(request(actor, key, rev), "bank", "A", status); err != nil {
				t.Fatal(err)
			}
		}
		advance("alice", "send", "InReview", 1)
		advance("bob", "fix", "Mitigating", 2)
		advance("alice", "ready", "ReadyToSeal", 3)
		advance("bob", "return", "Mitigating", 4)
		viewer := request("bob", "", 0)
		h, err := c.ProcessLog(viewer, "bank", "A", 2, "")
		if err != nil || h.Incomplete || h.Returns != 1 || h.Remediations != 2 || h.NextCursor == "" || h.Items[0].Revision != 5 {
			t.Fatalf("%+v %v", h, err)
		}
		advance("alice", "resend", "InReview", 5)
		if _, err := c.AdvanceCaseStatus(request("alice", "stale", 2), "bank", "A", "Mitigating"); !errors.Is(err, operational.ErrCaseRevision) {
			t.Fatal(err)
		}
		p, err := c.ProcessLog(viewer, "bank", "A", 2, h.NextCursor)
		if err != nil || p.InstanceRev != 6 || p.HeadRev != 5 || p.Status != "Mitigating" || p.CurrentStatus != "InReview" || !p.AsOf.Equal(h.AsOf) || p.Items[0].Revision != 3 || p.Transitions != 4 || p.Returns != 1 {
			t.Fatalf("%+v %v", p, err)
		}
		if _, err := c.ProcessLog(viewer, "bank", "A", 2, h.NextCursor+"a"); err == nil {
			t.Fatal("tampered cursor accepted")
		}
		if _, err := c.ProcessLog(viewer, "bank", "B", 2, h.NextCursor); !errors.Is(err, operational.ErrValidation) {
			t.Fatal(err)
		}
		if _, err := c.AssignReviewer(t.Context(), "bank", "A", "lead", "carol"); err != nil {
			t.Fatal(err)
		}
		if _, err := c.ProcessLog(viewer, "bank", "A", 2, h.NextCursor); !errors.Is(err, operational.ErrCaseForbidden) {
			t.Fatal(err)
		}
		if _, err := c.AdvanceCaseStatus(request("bob", "return", 4), "bank", "A", "Mitigating"); !errors.Is(err, operational.ErrCaseForbidden) {
			t.Fatal(err)
		}
	})
}

func TestCaseProcessClockAndExpiry(t *testing.T) {
	at := time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)
	c := processCoordinator(operational.NewMemoryStore()).WithClock(func() time.Time { return at })
	if _, err := c.CreateCase(t.Context(), processCase()); err != nil {
		t.Fatal(err)
	}
	actor := request("alice", "", 0)
	at = at.Add(-250 * time.Millisecond)
	if _, err := c.AdvanceCaseStatus(actor, "bank", "A", "InReview"); err != nil {
		t.Fatal(err)
	}
	h, err := c.ProcessLog(actor, "bank", "A", 1, "")
	if err != nil || h.Items[0].Quality != "adjusted" || h.Items[0].DurationMS == nil || *h.Items[0].DurationMS != 0 || h.Incomplete {
		t.Fatalf("%+v %v", h, err)
	}
	at = at.Add(-time.Minute)
	if _, err := c.AdvanceCaseStatus(actor, "bank", "A", "Mitigating"); err != nil {
		t.Fatal(err)
	}
	p, err := c.ProcessLog(actor, "bank", "A", 20, "")
	if err != nil || !p.TimeUnreliable || !p.Incomplete || p.Items[0].DurationMS != nil || p.OpenMS != nil || p.Transitions != 2 {
		t.Fatalf("%+v %v", p, err)
	}
	at = at.Add(7 * time.Minute)
	if _, err := c.ProcessLog(actor, "bank", "A", 1, h.NextCursor); !errors.Is(err, operational.ErrValidation) {
		t.Fatal(err)
	}
}

func TestCaseEventFailureRollsBack(t *testing.T) {
	t.Run("postgres", func(t *testing.T) {
		db := processDB(t)
		c := processCoordinator(operational.NewSQLStore(db))
		checkEventRollback(t, c, func(fail bool) {
			ddl := `ALTER TABLE op_state_event DROP CONSTRAINT fail_event`
			if fail {
				ddl = `ALTER TABLE op_state_event ADD CONSTRAINT fail_event CHECK (FALSE) NOT VALID`
			}
			if _, err := db.Exec(ddl); err != nil {
				t.Fatal(err)
			}
		})
		if _, err := db.Exec(`UPDATE op_dd_case SET title='unexpected' WHERE id='A'`); err != nil {
			t.Fatal(err)
		}
		if _, err := c.SealCase(request("bob", "seal", 2), "bank", "A", "bob"); !errors.Is(err, operational.ErrCaseChanged) {
			t.Fatalf("replay changed first result: %v", err)
		}
	})
	t.Run("memory", func(t *testing.T) {
		var now time.Time
		c := processCoordinator(operational.NewMemoryStore()).WithClock(func() time.Time { return now })
		checkEventRollback(t, c, func(fail bool) {
			now = time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
			if fail {
				// Outside the range of a JSON timestamp: receipt creation must fail.
				now = time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)
			}
		})
	})
}

func checkEventRollback(t *testing.T, c *operational.Coordinator, setFailure func(bool)) {
	t.Helper()
	dd := processCase()
	dd.ReviewerActorID, dd.ReviewerAssignedBy = "bob", "lead"
	steps := []func() (*operational.DDCase, error){
		func() (*operational.DDCase, error) { return c.CreateCase(request("alice", "create", 0), dd) },
		func() (*operational.DDCase, error) {
			return c.AdvanceCaseStatus(request("alice", "submit", 1), "bank", "A", "InReview")
		},
		func() (*operational.DDCase, error) { return c.SealCase(request("bob", "seal", 2), "bank", "A", "bob") },
	}
	for i, step := range steps {
		setFailure(true)
		if _, err := step(); err == nil {
			t.Fatalf("step %d ignored failure", i)
		}
		row, err := c.Store().GetCase(t.Context(), "bank", "A")
		if err != nil || i == 0 && row != nil || i != 0 && (row == nil || row.InstanceRev != int64(i) || row.SealedAt != nil) {
			t.Fatalf("step %d leaked: %+v %v", i, row, err)
		}
		setFailure(false)
		if result, err := step(); err != nil || result.Replayed || result.InstanceRev != int64(i+1) {
			t.Fatalf("step %d retry: %+v %v", i, result, err)
		}
	}
}

func TestCaseHistoryMigrationAndBrokenChain(t *testing.T) {
	db := processDB(t)
	if _, err := db.Exec(`ALTER TABLE op_dd_case DROP COLUMN history_from_creation`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO op_dd_case(id,tenant_id,branch_org_id,subject_entity_id,owner_actor_id,status)
		VALUES('old','bank','north','factory','alice','InReview')`); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := supabase.Migrate(t.Context(), db); err != nil {
			t.Fatal(err)
		}
	}
	c := processCoordinator(operational.NewSQLStore(db))
	viewer := request("alice", "", 0)
	h, err := c.ProcessLog(viewer, "bank", "old", 0, "")
	if err != nil || h.Coverage != "from_migration" || !h.Incomplete || h.BrokenChain || len(h.Items) != 0 || h.OpenMS != nil {
		t.Fatalf("%+v %v", h, err)
	}
	if _, err := c.AdvanceCaseStatus(viewer, "bank", "old", "Mitigating"); err != nil {
		t.Fatal(err)
	}
	h, err = c.ProcessLog(viewer, "bank", "old", 0, "")
	if err != nil || h.BrokenChain || len(h.Items) != 1 || h.Items[0].From != "InReview" || h.Items[0].DurationMS != nil {
		t.Fatalf("%+v %v", h, err)
	}
	if _, err := c.CreateCase(viewer, processCase()); err != nil {
		t.Fatal(err)
	}
	if _, err := c.AdvanceCaseStatus(viewer, "bank", "A", "InReview"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM op_state_event WHERE case_id='A' AND revision=1`); err != nil {
		t.Fatal(err)
	}
	h, err = c.ProcessLog(viewer, "bank", "A", 0, "")
	if err != nil || !h.Incomplete || !h.BrokenChain || h.Items[0].DurationMS != nil {
		t.Fatalf("%+v %v", h, err)
	}
}
func processCase() *operational.DDCase {
	return &operational.DDCase{ID: "A", TenantID: "bank", BranchOrgID: "north", SubjectEntityID: "factory", OwnerActorID: "alice"}
}

func TestCaseProcessLog(t *testing.T) {
	processStores(t, func(t *testing.T, store operational.Store) {
		ctx := context.Background()
		model := creditDDTestModel()
		model.MaterialCatalog = nil
		at := time.Date(2026, 12, 28, 8, 50, 0, 0, time.UTC)
		c := operational.NewCoordinator(operational.StaticModelProvider{Model: model}, store, nil).
			WithClock(func() time.Time { return at })
		if _, err := c.CreateCase(ctx, processCase()); err != nil {
			t.Fatal(err)
		}
		advance := func(actor, status string, minutes int) {
			t.Helper()
			at = at.Add(time.Duration(minutes) * time.Minute)
			request := operational.WithCaseRequest(ctx, operational.CaseRequest{ActorID: actor, Branch: "north"})
			if _, err := c.AdvanceCaseStatus(request, "bank", "A", status); err != nil {
				t.Fatal(err)
			}
		}
		advance("alice", schema.CaseStatusInReview, 10)
		at = at.Add(35 * time.Minute)
		if _, err := c.AssignReviewer(ctx, "bank", "A", "manager", "bob"); err != nil {
			t.Fatal(err)
		}
		advance("alice", schema.CaseStatusReadyToSeal, 25)
		advance("bob", schema.CaseStatusInReview, 20)
		at = at.Add(20 * time.Minute)
		if _, err := c.SealCase(ctx, "bank", "A", "bob"); err != nil {
			t.Fatal(err)
		}
		viewer := operational.WithCaseRequest(ctx, operational.CaseRequest{ActorID: "alice", Branch: "north"})
		log, err := c.ProcessLog(viewer, "bank", "A", 20, "")
		if err != nil || len(log.Items) != 5 || log.Transitions != 4 || log.Returns != 1 ||
			log.Items[0].Revision != 6 || log.Items[2].Revision != 4 || log.Items[3].Revision != 2 ||
			log.Items[1].ActorID != "bob" || log.Coverage != "from_creation" || log.Incomplete {
			t.Fatalf("history: %+v %v", log, err)
		}
		if _, memory := store.(*operational.MemoryStore); memory {
			if log.DurationMS["InReview"] != 4800000 || log.DurationMS["ReadyToSeal"] != 1200000 || log.OpenMS != nil {
				t.Fatalf("wrong intervals: %+v", log)
			}
		}
	})
}

func TestCaseRevisionTracksReviewerAndStatus(t *testing.T) {
	processStores(t, func(t *testing.T, store operational.Store) {
		ctx := context.Background()
		c := operational.NewCoordinator(operational.StaticModelProvider{Model: creditDDTestModel()}, store, nil)
		in := processCase()
		in.InstanceRev = 90
		created, err := c.CreateCase(ctx, in)
		if err != nil || created.InstanceRev != 1 {
			t.Fatalf("created: %+v %v", created, err)
		}
		assigned, err := c.AssignReviewer(ctx, "bank", "A", "manager", "bob")
		if err != nil || assigned.InstanceRev != 2 {
			t.Fatalf("assigned: %+v %v", assigned, err)
		}
		submit := operational.WithCaseRequest(ctx, operational.CaseRequest{ActorID: "alice", Branch: "north"})
		advanced, err := c.AdvanceCaseStatus(submit, "bank", "A", schema.CaseStatusInReview)
		if err != nil || advanced.InstanceRev != 3 {
			t.Fatalf("advanced: %+v %v", advanced, err)
		}
		rows, err := c.ListCasesForBranch(ctx, "bank", "north")
		if err != nil || len(rows) != 1 || rows[0].InstanceRev != 3 {
			t.Fatalf("listed: %+v %v", rows, err)
		}
	})
}
