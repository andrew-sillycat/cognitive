package journeyruntime_test

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	j "dintal.io/harvest/foundry/journeyruntime"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlite"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func TestMain(m *testing.M) { os.Exit(testsupabase.Run(m)) }

func TestJourneyCursorPostgres(t *testing.T) {
	db, err := supabase.Open(t.Context(), testsupabase.DSN(t, "journey_cursor"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cursorSuite(t, db)
}

func TestJourneyCursorSQLite(t *testing.T) {
	db, err := sqlite.Open(t.Context(), filepath.Join(t.TempDir(), "goals.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cursorSuite(t, db)
}

func TestJourneyOutcomeRequiresOneVerifiedResult(t *testing.T) {
	match := &schema.ConditionExpr{StageIn: []string{"review"}}
	missing := &schema.ConditionExpr{Evidence: &schema.EvidencePresentPredicate{MaterialCode: "M56"}}
	f := schema.ConditionEvaluationContext{Stage: "review"}
	for _, tc := range []struct {
		spec schema.JourneyOutcomeSpec
		want string
	}{
		{schema.JourneyOutcomeSpec{Success: match}, "completed"},
		{schema.JourneyOutcomeSpec{Success: match, Failure: match}, ""},
		{schema.JourneyOutcomeSpec{Success: match, Escalation: missing}, ""},
		{schema.JourneyOutcomeSpec{Failure: match}, "failed"},
		{schema.JourneyOutcomeSpec{Escalation: match}, "escalated"},
		{schema.JourneyOutcomeSpec{Success: match, RequiredEvidence: []string{"M56"}}, ""},
	} {
		if got := j.EvaluateOutcome(&tc.spec, f); got != tc.want {
			t.Fatalf("%s want %s", got, tc.want)
		}
	}
}

func cursorSuite(t *testing.T, db *sql.DB) {
	ctx := t.Context()
	store, err := j.New(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	d := schema.JourneyDef{ID: "verify", Status: "published", Version: "1.0.0", InitialStage: "collect", ConcurrencyKey: []string{"order", "line"},
		GoalStages: []schema.JourneyGoalStage{{ID: "collect", AdvanceWhen: &schema.ConditionExpr{Evidence: &schema.EvidencePresentPredicate{MaterialCode: "M56"}}, NextStages: []string{"review"}}, {ID: "review"}},
		Outcome:    &schema.JourneyOutcomeSpec{Success: &schema.ConditionExpr{StageIn: []string{"review"}}, RequiredEvidence: []string{"M56"}}}
	identity := map[string]string{"line": "row", "order": "123"}
	i, err := store.Resolve(ctx, "tenant", d, "order1", "item", identity)
	if err != nil || i.Key != "123:row" {
		t.Fatal(i, err)
	}
	again, err := store.Resolve(ctx, "tenant", d, "order1", "item", identity)
	if err != nil || again.ID != i.ID {
		t.Fatal("resolve", again, err)
	}
	if _, err := store.Resolve(ctx, "tenant", d, "order1", "other", identity); !errors.Is(err, j.ErrStale) {
		t.Fatal("wrong subject", err)
	}
	for _, bad := range []map[string]string{nil, {"order": "123"}, {"order": "123", "line": "x:y"}} {
		if _, err := store.Resolve(ctx, "tenant", d, "order1", "item", bad); !errors.Is(err, j.ErrDenied) {
			t.Fatal("ambiguous identity", bad, err)
		}
	}
	e := j.Event{Key: "evt", Cursor: 2, Actor: "owner"}
	compile := func(n j.Instance) (j.Package, error) { return j.Package{Instance: n, PackageDigest: "test"}, nil }
	f := schema.ConditionEvaluationContext{Evidence: map[string]schema.EvidenceAvailability{"M56": schema.EvidenceExpired}}
	a, err := store.Activate(ctx, i, d, e, f, compile)
	if err != nil || a.Package.Instance.Status != "waiting" {
		t.Fatal("expired", a, err)
	}
	if _, err = store.Activate(ctx, i, d, e, f, compile); !errors.Is(err, j.ErrDuplicate) {
		t.Fatal("duplicate", err)
	}
	if _, err = store.Activate(ctx, i, d, j.Event{Key: "race", Actor: "owner", Cursor: 3}, f, compile); !errors.Is(err, j.ErrStale) {
		t.Fatal("CAS", err)
	}
	i = a.Package.Instance
	if _, err = store.Activate(ctx, i, d, j.Event{Key: "old", Actor: "owner", Cursor: 1}, f, compile); !errors.Is(err, j.ErrStale) {
		t.Fatal("late", err)
	}
	f.Evidence["M56"] = schema.EvidenceValid
	a, err = store.Activate(ctx, i, d, j.Event{Key: "new", Actor: "owner", Cursor: 3}, f, compile)
	if err != nil || a.Package.Instance.Stage != "review" || a.Package.Instance.OutcomeRef != "" {
		t.Fatal(a, err)
	}
	history, err := store.History(ctx, i)
	if err != nil || len(history) != 2 {
		t.Fatal(history, err)
	}
	result := j.Result{Kind: "action_proposals", Proposals: []j.Proposal{{Action: "confirm_order", Target: "item"}}}
	if err = store.Record(ctx, a, result); err != nil {
		t.Fatal(err)
	}
	a.Result = &result
	tx, err := sqlutil.Wrap(db).BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err = j.BindProposal(ctx, tx, a, "proposal"); err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	waiting, err := store.Get(ctx, i.Tenant, i.ID)
	if err != nil {
		t.Fatal(err)
	}
	returned := func(_ context.Context, _ *sqlutil.Tx, a j.Activation) (j.Decision, error) {
		if a.ProposalID != "proposal" {
			t.Fatal(a.ProposalID)
		}
		return j.Decision{Returned: true}, nil
	}
	reject := j.Event{Key: "returned", Cursor: 4, Actor: "reviewer"}
	if err = store.Reconcile(ctx, waiting, d, f, &reject, returned); err != nil {
		t.Fatal(err)
	}
	current, err := store.Get(ctx, i.Tenant, i.ID)
	if err != nil || current.Waiting != "" || current.Cursor != 4 {
		t.Fatal(current, err)
	}
	reject.Cursor++
	if _, err = store.Activate(ctx, current, d, reject, f, compile); !errors.Is(err, j.ErrDuplicate) {
		t.Fatal("replayed decision", err)
	}
}
