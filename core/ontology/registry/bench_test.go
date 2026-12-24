package registry_test

import (
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
)

func BenchmarkComputeScopedRelationID(b *testing.B) {
	identity := []string{"contract_no", "tranche_no", "guarantee_mode"}
	props := map[string]any{
		"contract_no":    "NJCB-2026-GUAR-00891",
		"tranche_no":     int64(2),
		"guarantee_mode": "joint_liability",
		"amount_fen":     int64(9007199254740993),
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		id := registry.ComputeScopedRelationID("external_guarantee", "ORG-A", "ORG-B", identity, props)
		if id == "" {
			b.Fatal("empty relation id")
		}
	}
}

func BenchmarkNormalizeFeatureStorage(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ent := &registry.Entity{
			ID:         "FIN-A",
			EntityType: "CreditFacility",
			TenantID:   "credit",
			Props: map[string]any{
				"facility_id":         "FIN-A",
				"exposure_amount_fen": int64(4500000000),
				"margin_ratio_bps":    int64(2000),
				"scope":               "apply_this_case",
			},
		}
		ent.NormalizeFeatureStorage()
		if len(ent.InlineValues) != 4 {
			b.Fatal("unexpected inline values count")
		}
	}
}
