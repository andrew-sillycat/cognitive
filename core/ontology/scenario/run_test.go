package scenario_test

import (
	"context"
	"errors"
	"maps"
	"math"
	"strconv"
	"testing"
	"time"

	d "github.com/andrew-sillycat/cognitive/core/ontology/derivation"
	"github.com/andrew-sillycat/cognitive/core/ontology/query/exact"
	"github.com/andrew-sillycat/cognitive/core/ontology/scenario"
)

func TestAdjust(t *testing.T) {
	for _, tc := range []struct{ before, bps, want int64 }{
		{6000000000, -2549, 4470600000}, {1, -1, 0}, {1, -10000, 0},
		{1<<53 + 1, 0, 1<<53 + 1}, {math.MaxInt64, 0, math.MaxInt64},
	} {
		if got, err := scenario.Adjust(tc.before, nil, tc.bps); err != nil || got != tc.want {
			t.Fatalf("adjust %+v: %d %v", tc, got, err)
		}
	}
	override := int64(1<<53 + 1)
	if got, err := scenario.Adjust(0, &override, 0); err != nil || got != override {
		t.Fatal(got, err)
	}
	negative := int64(-1)
	for _, tc := range []struct {
		before int64
		value  *int64
		bps    int64
	}{{-1, nil, 0}, {1, &override, 1}, {1, &negative, 0}, {1, nil, -10001}, {math.MaxInt64, nil, 1}, {1, nil, math.MaxInt64}} {
		if _, err := scenario.Adjust(tc.before, tc.value, tc.bps); err == nil {
			t.Fatalf("invalid adjustment accepted: %+v", tc)
		}
	}
}

type amounts = map[string]int64

// A pure integer subtraction exercises both branch inheritance and output
// alignment without a service, database or precomputed return value.
func balance() scenario.Plan[amounts, int64] {
	edit := func(field string, value int64) *scenario.Edit[amounts] {
		return &scenario.Edit[amounts]{Inputs: amounts{field: value}, Apply: func(a amounts) error {
			a[field] = value
			return nil
		}}
	}
	return scenario.Plan[amounts, int64]{
		Base: amounts{"amount": 1<<53 + 5, "cost": 1}, Basis: "revision-1", Fork: maps.Clone[amounts],
		Shock: *edit("cost", 2), Action: edit("amount", 1<<53+6),
		Evaluate: func(_ context.Context, _ string, a amounts) (int64, error) {
			return exact.Add(a["amount"], -a["cost"])
		},
	}
}

func header() d.DerivationRecord {
	return d.DerivationRecord{Host: "ledger", Tenant: "org", DataTenant: "owner", Org: "dept", Actor: "a", ModelVersion: "v1", AsOf: time.Unix(1, 0), ScopeDigest: "authorized"}
}

func steps(s scenario.Stage[amounts, int64]) []d.DerivationStep {
	value := func(n int64) d.Value { return d.Value{Type: "money_fen", Text: strconv.FormatInt(n, 10)} }
	return []d.DerivationStep{{
		ID: s.Name + "-local", Key: d.AlignmentKey{TargetID: "item", OperatorID: "subtract", Site: "balance", ContractIDs: []string{"1", "2"}},
		Version: "1", Status: d.Evaluated, Inputs: map[string]d.Input{
			"amount": {Value: value(s.View["amount"]), Source: "amount"},
			"cost":   {Value: value(s.View["cost"]), Source: "cost"},
		}, Outputs: map[string]d.Value{"balance": value(s.Result)},
	}}
}

func TestStageIsolationAndTrace(t *testing.T) {
	p := balance()
	seq, err := scenario.Run(t.Context(), p)
	if err != nil || len(seq) != 3 || seq[0].Result != 1<<53+4 || seq[1].Result != 1<<53+3 || seq[2].Result != 1<<53+4 ||
		seq[2].View["cost"] != 2 || seq[1].View["amount"] != p.Base["amount"] || p.Base["cost"] != 1 {
		t.Fatal(seq, err)
	}
	r, err := seq.Trace(header(), steps)
	if err != nil || len(r[0].Changes) != 0 || len(r[1].Changes) != 1 || len(r[2].Changes) != 1 ||
		r[1].Changes[0].Before.Text != "9007199254740996" || r[2].Changes[0].Before.Text != "9007199254740995" ||
		r[0].Record.RunID != r[2].Record.RunID || !r[0].Record.SameScope(*r[1].Record) || r[0].Record.ChangeDigest == r[1].Record.ChangeDigest {
		t.Fatal(r, err)
	}
	p.Action = nil
	again, err := scenario.Run(t.Context(), p)
	if err != nil || len(again) != 2 {
		t.Fatal(again, err)
	}
	next, err := again.Trace(header(), steps)
	if err != nil || next[1].Record.RunID == r[1].Record.RunID || next[1].Record.ChangeDigest != r[1].Record.ChangeDigest {
		t.Fatal(next, err)
	}
}

func TestTraceAlignment(t *testing.T) {
	p := balance()
	p.Action = nil
	seq, err := scenario.Run(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		change func(*d.DerivationStep)
		want   error
	}{
		{"different contract", func(s *d.DerivationStep) { s.Key.ContractIDs = []string{"2"} }, nil},
		{"missing input", func(s *d.DerivationStep) { s.Status = d.MissingInput; s.Reason = "missing"; s.Outputs = nil }, nil},
		{"different version", func(s *d.DerivationStep) { s.Version = "2" }, scenario.ErrAlignment},
		{"different type", func(s *d.DerivationStep) { s.Outputs["balance"] = d.Value{Type: "integer", Text: "0"} }, scenario.ErrAlignment},
		{"broken reference", func(s *d.DerivationStep) {
			s.Inputs["cost"] = d.Input{Value: s.Inputs["cost"].Value, From: &d.OutputRef{StepID: "missing", Port: "value"}}
		}, d.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			traces, err := seq.Trace(header(), func(s scenario.Stage[amounts, int64]) []d.DerivationStep {
				result := steps(s)
				if s.Name == scenario.Shocked {
					tc.change(&result[0])
				}
				return result
			})
			if !errors.Is(err, tc.want) || err == nil && len(traces[1].Changes) != 0 || err != nil && traces != nil {
				t.Fatal(traces, err)
			}
		})
	}
	if _, err := seq.Trace(header(), func(s scenario.Stage[amounts, int64]) []d.DerivationStep {
		result := steps(s)
		dup := result[0]
		dup.ID = "another-invocation"
		return append(result, dup)
	}); !errors.Is(err, scenario.ErrAlignment) {
		t.Fatal(err)
	}
}

func TestNoPartialRun(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if seq, err := scenario.Run(ctx, balance()); !errors.Is(err, context.Canceled) || seq != nil {
		t.Fatal(seq, err)
	}
	p := balance()
	p.Action.Apply = func(a amounts) error {
		a["cost"] = -1
		_, err := scenario.Adjust(a["cost"], nil, 0)
		return err
	}
	if seq, err := scenario.Run(t.Context(), p); !errors.Is(err, scenario.ErrInvalid) || seq != nil || p.Base["cost"] != 1 {
		t.Fatal(seq, err)
	}
}
