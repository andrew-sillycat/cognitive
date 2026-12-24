package scenario_test

import (
	"context"
	"fmt"
	"maps"
	"strconv"
	"testing"
	"time"

	d "github.com/andrew-sillycat/cognitive/core/ontology/derivation"
	"github.com/andrew-sillycat/cognitive/core/ontology/scenario"
)

func BenchmarkScenarioThreeStageRunAndTrace(b *testing.B) {
	const facilities = 50
	base := make(map[string]int64, facilities+1)
	base["collateral_fen"] = 6000000000
	for i := 0; i < facilities; i++ {
		base[fmt.Sprintf("FIN-%03d", i)] = int64(4000000000 + i*1000000)
	}
	plan := scenario.Plan[map[string]int64, map[string]int64]{
		Base:  base,
		Basis: "rev-bench-1",
		Fork:  maps.Clone[map[string]int64],
		Shock: scenario.Edit[map[string]int64]{
			Inputs: map[string]int64{"delta_bps": -2500},
			Apply: func(m map[string]int64) error {
				v, err := scenario.Adjust(m["collateral_fen"], nil, -2500)
				if err != nil {
					return err
				}
				m["collateral_fen"] = v
				return nil
			},
		},
		Action: &scenario.Edit[map[string]int64]{
			Inputs: map[string]int64{"FIN-000": 3150000000},
			Apply: func(m map[string]int64) error {
				m["FIN-000"] = 3150000000
				return nil
			},
		},
		Evaluate: func(_ context.Context, _ string, m map[string]int64) (map[string]int64, error) {
			ltv := make(map[string]int64, facilities)
			col := max(1, m["collateral_fen"])
			for i := 0; i < facilities; i++ {
				id := fmt.Sprintf("FIN-%03d", i)
				ltv[id] = m[id] * 10000 / col
			}
			return ltv, nil
		},
	}
	hdr := d.DerivationRecord{
		Host: "graphreasoning", Tenant: "credit", DataTenant: "credit",
		Org: "njcb", Actor: "analyst", ModelVersion: "2.1.1",
		AsOf: time.Unix(1700000000, 0).UTC(), ScopeDigest: "sha256:bench",
	}
	buildSteps := func(s scenario.Stage[map[string]int64, map[string]int64]) []d.DerivationStep {
		out := make([]d.DerivationStep, 0, facilities)
		colVal := d.Value{Type: "money_fen", Text: strconv.FormatInt(s.View["collateral_fen"], 10)}
		for i := 0; i < facilities; i++ {
			id := fmt.Sprintf("FIN-%03d", i)
			out = append(out, d.DerivationStep{
				ID:      fmt.Sprintf("%s-%03d", s.Name, i),
				Key:     d.AlignmentKey{OperatorID: "calc_collateral_ltv_bps", TargetID: id, Site: "facility_ltv"},
				Version: "1.0.0",
				Status:  d.Evaluated,
				Inputs: map[string]d.Input{
					"exposure_amount_fen": {Value: d.Value{Type: "money_fen", Text: strconv.FormatInt(s.View[id], 10)}, Source: id + ".exposure_amount_fen"},
					"appraised_value_fen": {Value: colVal, Source: "ASSET-A.appraised_value_fen"},
				},
				Outputs: map[string]d.Value{
					"ltv_bps": {Type: "rate_bps", Text: strconv.FormatInt(s.Result[id], 10)},
				},
			})
		}
		return out
	}

	ctx := b.Context()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		seq, err := scenario.Run(ctx, plan)
		if err != nil || len(seq) != 3 {
			b.Fatalf("scenario.Run failed: %v", err)
		}
		traces, err := seq.Trace(hdr, buildSteps)
		if err != nil || len(traces) != 3 || len(traces[1].Changes) != facilities || len(traces[2].Changes) != 1 {
			b.Fatalf("seq.Trace failed: %+v %v", traces, err)
		}
	}
}

func BenchmarkScenarioExactAdjust(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v, err := scenario.Adjust(6000000000, nil, -2549)
		if err != nil || v != 4470600000 {
			b.Fatalf("Adjust failed: %d %v", v, err)
		}
	}
}
