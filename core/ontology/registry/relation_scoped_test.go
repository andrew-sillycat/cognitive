package registry_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/internal/memstore"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
)

func TestComputeScopedRelationID_BasicAndBackwardCompat(t *testing.T) {
	legacy := registry.ComputeRelationID("consolidation", "org_parent", "org_child")
	scopedEmpty := registry.ComputeScopedRelationID("consolidation", "org_parent", "org_child", nil, map[string]any{"period": "2025"})
	if legacy != scopedEmpty {
		t.Fatalf("empty identityProps must match ComputeRelationID: %q != %q", scopedEmpty, legacy)
	}
	scopedBlankOnly := registry.ComputeScopedRelationID("consolidation", "org_parent", "org_child", []string{"  ", ""}, map[string]any{"period": "2025"})
	if legacy != scopedBlankOnly {
		t.Fatalf("whitespace-only identityProps must match ComputeRelationID: %q != %q", scopedBlankOnly, legacy)
	}

	id2024 := registry.ComputeScopedRelationID("consolidation", "org_parent", "org_child", []string{"period"}, map[string]any{"period": "2024"})
	id2025 := registry.ComputeScopedRelationID("consolidation", "org_parent", "org_child", []string{"period"}, map[string]any{"period": "2025"})
	if id2024 == id2025 || id2024 == legacy {
		t.Fatalf("multi-period edges between same entities collided: 2024=%s 2025=%s legacy=%s", id2024, id2025, legacy)
	}
}

func TestComputeScopedRelationID_CollisionResistanceAndOrderInvariance(t *testing.T) {
	// 1. Delimiter injection: single key a="x|b=y" vs two keys a="x", b="y"
	singleInjected := registry.ComputeScopedRelationID("rel", "u1", "u2", []string{"a"}, map[string]any{
		"a": "x|b=y",
	})
	twoKeys := registry.ComputeScopedRelationID("rel", "u1", "u2", []string{"a", "b"}, map[string]any{
		"a": "x",
		"b": "y",
	})
	if singleInjected == twoKeys {
		t.Fatalf("delimiter injection collided: %s", singleInjected)
	}

	// 2. Key declaration order & duplicate keys must produce identical IDs
	orderAB := registry.ComputeScopedRelationID("governance_role", "np_1", "org_1", []string{"role", "valid_from"}, map[string]any{
		"role":       "董事长",
		"valid_from": "2023-01-01",
	})
	orderBADup := registry.ComputeScopedRelationID("governance_role", "np_1", "org_1", []string{"valid_from", "role", "role"}, map[string]any{
		"role":       "董事长",
		"valid_from": "2023-01-01",
	})
	if orderAB != orderBADup {
		t.Fatalf("key order/duplication changed relation ID: %s != %s", orderAB, orderBADup)
	}

	// 3. Type safety: int(1) == int64(1) == json.Number("1"), but != string("1")
	idInt := registry.ComputeScopedRelationID("rel", "u1", "u2", []string{"period"}, map[string]any{"period": 1})
	idInt64 := registry.ComputeScopedRelationID("rel", "u1", "u2", []string{"period"}, map[string]any{"period": int64(1)})
	idJSONNum := registry.ComputeScopedRelationID("rel", "u1", "u2", []string{"period"}, map[string]any{"period": json.Number("1")})
	idStr := registry.ComputeScopedRelationID("rel", "u1", "u2", []string{"period"}, map[string]any{"period": "1"})
	if idInt != idInt64 || idInt != idJSONNum {
		t.Fatalf("equivalent integer representations diverged: int=%s int64=%s jsonNum=%s", idInt, idInt64, idJSONNum)
	}
	if idInt == idStr {
		t.Fatalf("number 1 collided with string \"1\": %s", idInt)
	}

	// 4. Large float vs scientific string
	idFloatMillion := registry.ComputeScopedRelationID("rel", "u1", "u2", []string{"amt"}, map[string]any{"amt": float64(1000000.0)})
	idSciStr := registry.ComputeScopedRelationID("rel", "u1", "u2", []string{"amt"}, map[string]any{"amt": "1e+06"})
	if idFloatMillion == idSciStr {
		t.Fatalf("float 1000000.0 collided with string \"1e+06\": %s", idFloatMillion)
	}

	// 5. Missing key vs explicit nil vs literal "<nil>" must all be distinct
	idNilMap := registry.ComputeScopedRelationID("rel", "u1", "u2", []string{"k"}, nil)
	idMissingKey := registry.ComputeScopedRelationID("rel", "u1", "u2", []string{"k"}, map[string]any{"other": "1"})
	idExplicitNull := registry.ComputeScopedRelationID("rel", "u1", "u2", []string{"k"}, map[string]any{"k": nil})
	idLiteralNilStr := registry.ComputeScopedRelationID("rel", "u1", "u2", []string{"k"}, map[string]any{"k": "<nil>"})
	if idNilMap != idMissingKey {
		t.Fatalf("nil map and missing key should match: %s != %s", idNilMap, idMissingKey)
	}
	if idMissingKey == idExplicitNull || idMissingKey == idLiteralNilStr || idExplicitNull == idLiteralNilStr {
		t.Fatalf("missing/null/<nil> collided: missing=%s null=%s strNil=%s", idMissingKey, idExplicitNull, idLiteralNilStr)
	}
}

func TestMemstorePutRelation_PreservesMultipleScopedEdges(t *testing.T) {
	store := memstore.NewRegistryStore()
	ctx := context.Background()

	r1 := &registry.RelationInstance{
		TenantID:       "t1",
		RelationType:   "supply_trade",
		FromEntityID:   "org_supplier",
		ToEntityID:     "org_buyer",
		IdentityProps:  []string{"period"},
		Props:          map[string]any{"period": "2024", "annual_trade_fen": int64(50000000)},
		LifecycleState: registry.LifecycleActive,
	}
	r2 := &registry.RelationInstance{
		TenantID:       "t1",
		RelationType:   "supply_trade",
		FromEntityID:   "org_supplier",
		ToEntityID:     "org_buyer",
		IdentityProps:  []string{"period"},
		Props:          map[string]any{"period": "2025", "annual_trade_fen": int64(68000000)},
		LifecycleState: registry.LifecycleActive,
	}
	if err := store.PutRelation(ctx, r1); err != nil {
		t.Fatal(err)
	}
	if err := store.PutRelation(ctx, r2); err != nil {
		t.Fatal(err)
	}
	got, err := store.QueryRelations(ctx, registry.RelationFilter{
		TenantID:     "t1",
		RelationType: "supply_trade",
		FromEntityID: "org_supplier",
		ToEntityID:   "org_buyer",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 distinct multi-period edges, got %d", len(got))
	}
}
