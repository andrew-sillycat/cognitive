package integration_test

import (
	"context"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/conflict"
	"github.com/andrew-sillycat/cognitive/core/ontology/internal/memstore"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/projection"
	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/validation"
)

func TestFullLoop(t *testing.T) {
	ctx := context.Background()

	// 1. 加载本体
	ont, err := loader.LoadYAML("testdata/model_packs/auto_retail/ontology.yaml")
	if err != nil {
		t.Fatalf("load ontology: %v", err)
	}
	if ont.Domain != "auto_retail" {
		t.Fatalf("expected domain auto_retail, got %s", ont.Domain)
	}
	et := ont.EntityTypes["VehicleTrim"]
	if len(et.IdentityFields) != 4 {
		t.Fatalf("expected 4 identity fields, got %d", len(et.IdentityFields))
	}

	// 2. 生成投影
	proj := projection.NewProjector(ont)
	schedView := proj.SchedulerView("VehicleTrim")
	if schedView == nil {
		t.Fatal("scheduler view is nil")
	}
	validView := proj.ValidatorView("VehicleTrim")
	if validView == nil {
		t.Fatal("validator view is nil")
	}
	storageView := proj.StorageView("VehicleTrim")
	if storageView.ConflictStrategy != "latest_wins" {
		t.Fatalf("expected latest_wins, got %s", storageView.ConflictStrategy)
	}

	// 3. 校验实体
	props := map[string]any{
		"brand":        "比亚迪",
		"model_series": "汉",
		"year":         2024,
		"trim_name":    "EV 旗舰型",
		"guide_price":  float64(25.98),
	}
	result := validation.ValidateEntity(&et, props)
	if !result.Passed {
		t.Fatalf("validation failed: %v", result.Errors)
	}

	// 校验失败场景
	badProps := map[string]any{
		"brand":       "比亚迪",
		"guide_price": float64(999.0), // 超出 max=500
	}
	badResult := validation.ValidateEntity(&et, badProps)
	if badResult.Passed {
		t.Fatal("expected validation to fail for out-of-range price")
	}

	// 4. 计算 EntityID + ContentHash
	identity := map[string]any{
		"brand":        "比亚迪",
		"model_series": "汉",
		"year":         2024,
		"trim_name":    "EV 旗舰型",
	}
	entityID := registry.ComputeEntityID("VehicleTrim", identity)
	contentHash := registry.ComputeContentHash(props)
	if entityID == "" || contentHash == "" {
		t.Fatal("entityID or contentHash is empty")
	}

	// 5. 写入 RegistryStore（内存）
	store := memstore.NewRegistryStore()
	now := time.Now()
	entity := &registry.Entity{
		ID:             entityID,
		EntityType:     "VehicleTrim",
		TenantID:       "test_tenant",
		IdentityFields: identity,
		Props:          props,
		ContentHash:    contentHash,
		Seq:            1,
		LifecycleState: registry.LifecycleExperimental,
		SyncState:      registry.SyncPending,
		SchemaVersion:  ont.Version,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := store.Put(ctx, entity); err != nil {
		t.Fatalf("put entity: %v", err)
	}

	// 6. 写入 Provenance
	provStore := memstore.NewProvenanceStore()
	prov := &provenance.Provenance{
		EntityID: entityID,
		Origin: provenance.Origin{
			SourceID:    "autohome_api",
			RawItemID:   "raw_001",
			CollectedAt: now,
		},
		Derivation: provenance.Derivation{
			Pipeline:         "api_extract",
			ExtractorVersion: "1.0.0",
			Confidence:       0.95,
			DerivedAt:        now,
		},
		CreatedAt: now,
	}
	if err := provStore.Record(ctx, prov); err != nil {
		t.Fatalf("record provenance: %v", err)
	}

	// 7. 冲突仲裁 + Mutation
	incoming := map[string]any{
		"brand":        "比亚迪",
		"model_series": "汉",
		"year":         2024,
		"trim_name":    "EV 旗舰型",
		"guide_price":  float64(23.98),
	}
	strategy := conflict.Get(storageView.ConflictStrategy)
	resolved := strategy.Resolve(entity, incoming)
	if resolved["guide_price"] != float64(23.98) {
		t.Fatalf("expected resolved price 23.98, got %v", resolved["guide_price"])
	}
	mut := &provenance.Mutation{
		ProvenanceID:  prov.ID,
		MutationType:  "conflict_override",
		Actor:         "system:latest_wins",
		PreviousValue: float64(25.98),
		NewValue:      float64(23.98),
		Reason:        "latest_wins strategy",
		MutatedAt:     now,
	}
	if err := provStore.RecordMutation(ctx, mut); err != nil {
		t.Fatalf("record mutation: %v", err)
	}

	// 8. 按 lifecycle_state 过滤查询
	verified := registry.LifecycleActive
	results, err := store.Query(ctx, registry.EntityFilter{
		EntityType:     "VehicleTrim",
		LifecycleState: &verified,
	})
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if len(results) != 0 {
		t.Fatal("expected 0 verified entities")
	}

	// 查询 unverified 应该能找到
	unverified := registry.LifecycleExperimental
	results, err = store.Query(ctx, registry.EntityFilter{
		EntityType:     "VehicleTrim",
		LifecycleState: &unverified,
	})
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 unverified entity, got %d", len(results))
	}

	// 9. 验证溯源链完整
	provs, err := provStore.GetByEntity(ctx, entityID)
	if err != nil {
		t.Fatalf("get provenance: %v", err)
	}
	if len(provs) != 1 {
		t.Fatalf("expected 1 provenance, got %d", len(provs))
	}
	muts, err := provStore.ListMutations(ctx, prov.ID)
	if err != nil {
		t.Fatalf("list mutations: %v", err)
	}
	if len(muts) != 1 {
		t.Fatalf("expected 1 mutation, got %d", len(muts))
	}

	t.Log("full loop passed: load → validate → register → provenance → conflict → mutation → query")
}
