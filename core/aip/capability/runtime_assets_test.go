package capability

import (
	"context"
	"dintal.io/harvest/foundry/assets"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"testing"
)

func TestGapChecksInstanceRecords(t *testing.T) {
	ctx := context.Background()
	snap := snapshot.Static{Model: &schema.OntologyModel{EntityTypes: map[string]schema.EntityTypeDef{"Case": {Properties: map[string]schema.PropertyDef{
		"docs": {Type: "asset_set", AssetMeta: &schema.AssetMetaDef{SubProperties: []schema.AssetSubPropDef{{Key: "report", Required: true}}}},
	}}}}}
	store := assets.NewMemAssetStore()
	engine := NewCapabilityEngine(snap, nil, nil)
	if engine.checkAssetGap(ctx, "Case", "X", "docs") {
		t.Fatal("no service cannot establish a gap")
	}
	engine.WithAssets(assets.NewAssetService(snap, store))
	if !engine.checkAssetGap(ctx, "Case", "X", "docs") {
		t.Fatal("empty instance should have a gap")
	}
	if err := store.Create(ctx, &assets.AssetRecord{EntityType: "Case", EntityID: "X", PropertyName: "docs", SubKey: "report", Status: "approved"}); err != nil {
		t.Fatal(err)
	}
	if engine.checkAssetGap(ctx, "Case", "X", "docs") || !engine.checkAssetGap(ctx, "Case", "Y", "docs") {
		t.Fatal("coverage must be per instance")
	}
}
