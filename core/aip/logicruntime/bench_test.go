package logicruntime

import (
	"encoding/json"
	"testing"

	"dintal.io/harvest/foundry/logicassets"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func BenchmarkRuleExactExpressionEval(b *testing.B) {
	def := logicassets.Definition{
		ID:      "RULE_FACILITY_COLLATERAL_LTV",
		Name:    "押品覆盖率红线",
		Purpose: "精确整数 LTV 准入计算",
		Contract: json.RawMessage(`{
			"inputs":[
				{"name":"exposure_amount_fen","type":"Number","required":true},
				{"name":"appraised_value_fen","type":"Number","required":true},
				{"name":"lien_rank","type":"Number","required":true}
			],
			"output":{"name":"breach","type":"Boolean"}
		}`),
		Implementation: logicassets.Implementation{
			Kind:   "rule",
			Config: json.RawMessage(`{"editor":{"ruleMode":"expression","expression":"exposure_amount_fen * 10000 / max(1, appraised_value_fen) > 7000 && lien_rank >= 1"}}`),
		},
	}
	p, err := compile(def)
	if err != nil {
		b.Fatal(err)
	}
	facts := map[string]any{
		"exposure_amount_fen": int64(3150000000),
		"appraised_value_fen": int64(6000000000),
		"lien_rank":           int64(1),
	}
	ctx := b.Context()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		out, err := execute(ctx, p, facts)
		if err != nil || out != false {
			b.Fatalf("unexpected rule output: %v %v", out, err)
		}
	}
}

func BenchmarkReplayHistoricalVersion(b *testing.B) {
	ctx := b.Context()
	db, err := testsupabase.Open(b, "bench_replay")
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()
	store, err := logicassets.NewStore(ctx, db)
	if err != nil {
		b.Fatal(err)
	}
	rt := &Runtime{Store: store}
	draft, err := store.SaveDraft(ctx, "bench-space", "architect", logicassets.Draft{
		Definition: logicassets.Definition{
			ID:       "RULE_LTV_HIST",
			Name:     "LTV 1.0",
			Purpose:  "Historical benchmark",
			Contract: json.RawMessage(`{"inputs":[{"name":"ltv_bps","type":"Integer","required":true}],"output":{"name":"pass","type":"Boolean"}}`),
			Implementation: logicassets.Implementation{
				Kind:   "rule",
				Config: json.RawMessage(`{"editor":{"ruleMode":"expression","expression":"ltv_bps <= 7000"}}`),
			},
		},
	})
	if err != nil {
		b.Fatal(err)
	}
	if _, err := store.SaveVersion(ctx, "bench-space", draft.ID, "architect", "1.0.0", draft.Revision); err != nil {
		b.Fatal(err)
	}
	active, err := rt.Activate(ctx, "bench-space", draft.ID, "1.0.0", 0)
	if err != nil {
		b.Fatal(err)
	}
	draft.Implementation.Config = json.RawMessage(`{"editor":{"ruleMode":"expression","expression":"ltv_bps <= 5000"}}`)
	draft, err = store.SaveDraft(ctx, "bench-space", "architect", *draft)
	if err != nil {
		b.Fatal(err)
	}
	if _, err := store.SaveVersion(ctx, "bench-space", draft.ID, "architect", "2.0.0", draft.Revision); err != nil {
		b.Fatal(err)
	}
	if _, err := rt.Activate(ctx, "bench-space", draft.ID, "2.0.0", active.Revision); err != nil {
		b.Fatal(err)
	}
	inputs := map[string]any{"ltv_bps": int64(5250)}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		run, err := rt.ReplayHistoricalVersion(ctx, "bench-space", draft.ID, "1.0.0", "auditor", inputs)
		if err != nil || run.Output != true {
			b.Fatalf("historical replay benchmark failed: %+v %v", run, err)
		}
	}
}
