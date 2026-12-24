package derivation_test

import (
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/derivation"
)

func BenchmarkDerivationRecordValidate50Steps(b *testing.B) {
	now := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	steps := make([]derivation.DerivationStep, 0, 50)
	for i := 0; i < 50; i++ {
		val := derivation.Value{Type: "money_fen", Text: strconv.FormatInt(3000000000+int64(i)*10000, 10)}
		in := derivation.Input{Value: val, Source: fmt.Sprintf("FIN-%03d.exposure_amount_fen", i)}
		if i > 0 {
			prevVal := steps[i-1].Outputs["limit_fen"]
			in = derivation.Input{Value: prevVal, From: &derivation.OutputRef{StepID: steps[i-1].ID, Port: "limit_fen"}}
		}
		steps = append(steps, derivation.DerivationStep{
			ID:      fmt.Sprintf("step-%03d", i),
			Key:     derivation.AlignmentKey{OperatorID: "calc_limit", TargetID: fmt.Sprintf("FIN-%03d", i), Site: "credit_gate", RelationIDs: []string{"REL-A", "REL-B"}},
			Version: "1.0.0",
			Status:  derivation.Evaluated,
			Inputs:  map[string]derivation.Input{"exposure": in},
			Outputs: map[string]derivation.Value{"limit_fen": val},
		})
	}
	rec := derivation.DerivationRecord{
		Schema: 1, RunID: "run-bench", Host: "action_log",
		Tenant: "credit", DataTenant: "credit", Org: "njcb", Actor: "reviewer",
		CaseID: "DD-BENCH", Stage: "formal", AsOf: now, ExecutedAt: now,
		ScopeDigest: "sha256:scope", ModelVersion: "2.1.1", Steps: steps,
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := rec.Validate(); err != nil {
			b.Fatal(err)
		}
	}
}
