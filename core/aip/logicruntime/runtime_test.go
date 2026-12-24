package logicruntime

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/foundry/logicassets"
)

func TestActivatedRuleVersionsAndDurableRuns(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "runtime.db")
	open := func() (*sql.DB, *logicassets.Store) {
		t.Helper()
		db, err := testsupabase.Open(t, path)

		if err != nil {
			t.Fatal(err)
		}
		db.SetMaxOpenConns(1)
		s, err := logicassets.NewStore(ctx, db)
		if err != nil {
			t.Fatal(err)
		}
		return db, s
	}
	db, store := open()
	rt := &Runtime{Store: store}
	d, err := store.SaveDraft(ctx, "org", "builder", logicassets.Draft{Definition: logicassets.Definition{ID: "eligible", Name: "Eligibility", Purpose: "Age threshold", Contract: json.RawMessage(`{"inputs":[{"name":"age","type":"Integer","required":true}],"output":{"name":"eligible","type":"Boolean"}}`), Implementation: logicassets.Implementation{Kind: "rule", Config: json.RawMessage(`{"editor":{"rules":[{"fact":"age","operator":"gt","value":"17"}]}}`)}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.SaveVersion(ctx, "org", d.ID, "builder", "1.0.0", d.Revision); err != nil {
		t.Fatal(err)
	}
	active, err := rt.Activate(ctx, "org", d.ID, "1.0.0", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = rt.Activate(ctx, "org", d.ID, "1.0.0", 0); !errors.Is(err, logicassets.ErrConflict) {
		t.Fatalf("activation race ignored: %v", err)
	}
	no, err := rt.Run(ctx, "org", d.ID, "user", map[string]any{"age": 16})
	if err != nil || no.Status != "completed" || no.Output != false {
		t.Fatalf("false is not failure: %+v %v", no, err)
	}
	yes, err := rt.Run(ctx, "org", d.ID, "user", map[string]any{"age": 18})
	if err != nil || yes.Output != true || yes.Version != "1.0.0" {
		t.Fatalf("execution: %+v %v", yes, err)
	}
	bad, err := rt.Run(ctx, "org", d.ID, "user", map[string]any{"age": "18"})
	if err != nil || bad.Status != "failed" || bad.Error == "" {
		t.Fatalf("invalid input not recorded: %+v %v", bad, err)
	}
	d.Implementation.Config = json.RawMessage(`{"editor":{"rules":[{"fact":"age","operator":"gt","value":"20"}]}}`)
	d, err = store.SaveDraft(ctx, "org", "builder", *d)
	if err != nil {
		t.Fatal(err)
	}
	unchanged, err := rt.Run(ctx, "org", d.ID, "user", map[string]any{"age": 18})
	if err != nil || unchanged.Output != true {
		t.Fatal("draft changed active behavior", err)
	}
	if _, err = store.SaveVersion(ctx, "org", d.ID, "builder", "2.0.0", d.Revision); err != nil {
		t.Fatal(err)
	}
	if _, err = rt.Activate(ctx, "org", d.ID, "2.0.0", active.Revision); err != nil {
		t.Fatal(err)
	}
	changed, err := rt.Run(ctx, "org", d.ID, "user", map[string]any{"age": 18})
	if err != nil || changed.Output != false || changed.Version != "2.0.0" {
		t.Fatal(changed, err)
	}
	db.Close()
	db, store = open()
	rt.Store = store
	defer db.Close()
	persisted, err := store.GetRun(ctx, "org", yes.ID)
	if err != nil || persisted.Output != true || persisted.Version != "1.0.0" || len(persisted.Trace) != 2 {
		t.Fatal(persisted, err)
	}
	if err = store.FinishRun(ctx, "org", *persisted); !errors.Is(err, logicassets.ErrConflict) {
		t.Fatalf("terminal run mutable: %v", err)
	}
	if _, err = store.GetRun(ctx, "other", yes.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("run leaked")
	}
	if _, err = rt.Run(ctx, "other", d.ID, "user", map[string]any{"age": 18}); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("cross-space execution")
	}
	items, err := store.ListRuns(ctx, "org", d.ID)
	if err != nil || len(items) != 5 {
		t.Fatal(len(items), err)
	}
}

func TestCompileRejectsUnsupportedSemantics(t *testing.T) {
	base := logicassets.Definition{Contract: json.RawMessage(`{"inputs":[{"name":"age","type":"Integer"}],"output":{"name":"ok","type":"Boolean"}}`), Implementation: logicassets.Implementation{Kind: "rule"}}
	for _, config := range []string{
		`{"editor":{"rules":[{"fact":"missing","operator":"eq","value":"1"}]}}`,
		`{"editor":{"rules":[{"fact":"age","operator":"unknown","value":"1"}]}}`,
		`{"editor":{"rules":[{"fact":"age","operator":"gt","value":"9007199254740993"}]}}`,
		`{"editor":{"complexCondition":true,"rules":[{"fact":"age","operator":"gt","value":"17"}]}}`,
		`{"editor":{"evidence":["proof"],"rules":[{"fact":"age","operator":"gt","value":"17"}]}}`,
		`{"editor":{"rules":[{"fact":"age","operator":"gt","value":"17"}],"thenValue":"true"}}`,
	} {
		base.Implementation.Config = json.RawMessage(config)
		if _, err := compile(base); !errors.Is(err, logicassets.ErrInvalid) {
			t.Fatalf("accepted %s: %v", config, err)
		}
	}
	base.Implementation.Kind = "code"
	if _, err := compile(base); !errors.Is(err, logicassets.ErrInvalid) {
		t.Fatal("unbound code activated")
	}
}

func TestExpressionContractAndRuntime(t *testing.T) {
	d := logicassets.Definition{Contract: json.RawMessage(`{"inputs":[{"name":"amount","type":"Number","required":true},{"name":"divisor","type":"Number","required":true}],"output":{"name":"value","type":"Number"}}`), Implementation: logicassets.Implementation{Kind: "rule", Config: json.RawMessage(`{"editor":{"ruleMode":"expression","expression":"max(0, amount / divisor)"}}`)}}
	p, err := compile(d)
	if err != nil {
		t.Fatal(err)
	}
	value, err := execute(context.Background(), p, map[string]any{"amount": float64(20), "divisor": float64(4)})
	if err != nil || value != float64(5) {
		t.Fatal(value, err)
	}
	if _, err = execute(context.Background(), p, map[string]any{"amount": float64(20), "divisor": float64(0)}); err == nil {
		t.Fatal("zero denominator succeeded")
	}
	for _, expression := range []string{"amount + missing", "amount +", "unknown(amount)", ""} {
		raw, _ := json.Marshal(map[string]any{"editor": map[string]any{"ruleMode": "expression", "expression": expression}})
		d.Implementation.Config = raw
		if _, err = compile(d); err == nil {
			t.Fatalf("invalid expression activated: %s", expression)
		}
	}
	d.Implementation.Config = json.RawMessage(`{"editor":{"ruleMode":"expression","expression":"'incorrect type'"}}`)
	p, err = compile(d)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = execute(context.Background(), p, map[string]any{"amount": float64(20), "divisor": float64(4)}); err == nil {
		t.Fatal("output contract ignored")
	}
	d.Implementation.Config = json.RawMessage(`{"editor":{"ruleMode":"conditions","expression":"1 / 0","rules":[{"fact":"amount","operator":"gt","value":"1"}],"thenValue":"2","elseValue":"0"}}`)
	p, err = compile(d)
	if err != nil {
		t.Fatal(err)
	}
	value, err = execute(context.Background(), p, map[string]any{"amount": float64(20), "divisor": float64(4)})
	if err != nil || value != float64(2) {
		t.Fatal("inactive expression affected condition mode", value, err)
	}
}

func TestIntegerEditorComparisons(t *testing.T) {
	if cmp, err := compareEditorNumbers(int64(9007199254740993), int64(9007199254740992)); err != nil || cmp != 1 {
		t.Fatal("lost integer precision", cmp, err)
	}
	d := logicassets.Definition{ID: "limit", Name: "threshold", Contract: json.RawMessage(`{"inputs":[{"name":"value","type":"Integer","required":true}],"output":{"name":"matched","type":"Boolean"}}`), Implementation: logicassets.Implementation{Kind: "rule", Config: json.RawMessage(`{"editor":{"rules":[{"fact":"value","operator":"gt","value":"9007199254740991"}]}}`)}}
	p, err := compile(d)
	if err != nil {
		t.Fatal(err)
	}
	got, err := execute(t.Context(), p, map[string]any{"value": int64(9007199254740993)})
	if err != nil || got != true {
		t.Fatal(got, err)
	}
	p.Editor.Rules[0].Operator = "eq"
	got, err = execute(t.Context(), p, map[string]any{"value": int64(9007199254740991)})
	if err != nil || got != true {
		t.Fatal(got, err)
	}
}
