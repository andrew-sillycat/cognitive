package graphreasoning

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
)

func TestSavedScenarioJSON(t *testing.T) {
	for _, field := range []string{"deltaPctBps", "overrideValue"} {
		raw := `{"entityId":"asset","property":"value","` + field + `":0}`
		for _, v := range []any{new(SavedScenario), new(ShockSpec)} {
			if err := json.Unmarshal([]byte(raw), v); err != nil {
				t.Fatal(err)
			}
			out, err := json.Marshal(v)
			if err != nil || !strings.Contains(string(out), `"`+field+`":0`) || strings.Contains(string(out), "deltaPctBps") == strings.Contains(string(out), "overrideValue") {
				t.Fatalf("lost explicit zero or mixed the two modes: %T %s %v", v, out, err)
			}
		}
	}
	for _, tail := range []string{"", `,"deltaPctBps":null`, `,"overrideValue":null`, `,"deltaPctBps":0,"overrideValue":0`, `,"deltaPctBps":-2549,"overrideValue":101`, `,"deltaPctBps":0,"tenant":"other"`} {
		for _, dst := range []any{new(SavedScenario), new(ShockSpec)} {
			if json.Unmarshal([]byte(`{"entityId":"A","property":"value"`+tail+`}`), dst) == nil {
				t.Errorf("%T accepted ambiguous edit %q", dst, tail)
			}
		}
		if json.Unmarshal([]byte(`{"shockKind":"relation","entityId":"A","relationShock":{"edgeId":"A-B","property":"amount"`+tail+`}}`), new(SavedScenario)) == nil {
			t.Errorf("accepted ambiguous relation edit %q", tail)
		}
	}
	var old []SavedScenario
	if err := json.Unmarshal([]byte(`[{"shockKind":"contagion","entityId":"A","deltaPctBps":0},{"shockKind":"collateral","entityId":"B","property":"value","deltaPctBps":-2549}]`), &old); err != nil || old[1].DeltaPctBps != -2549 {
		t.Fatalf("old records: %+v %v", old, err)
	}
	model := industrialModel(true)
	other := model.GraphReasoning.Presets[2]
	other.ID = "another_shock"
	model.GraphReasoning.Presets = append(model.GraphReasoning.Presets, other)
	if err := old[1].pinPreset(model); err == nil {
		t.Fatal("ambiguous legacy scenario should not select the first template")
	}
}

func TestSavedScenarioReferences(t *testing.T) {
	ctx := t.Context()
	scope := Scope{Tenant: "synthetic-industrial", Org: "demo", User: "analyst", DataTenant: "synthetic-industrial"}
	model := industrialModel(true)
	model.EntityTypes["Commitment"] = schema.EntityTypeDef{Properties: map[string]schema.PropertyDef{"amount_fen": {Type: "money_fen"}}}
	model.Relations = append(model.Relations,
		schema.RelationDef{Type: "guarantee", SourceEntity: "Industry", TargetEntity: "Industry", Cardinality: "M:N", Mapping: &schema.RelationMappingDef{Mode: "backing_object", BridgeEntity: "Commitment", SourceLink: "from", TargetLink: "to"}},
		schema.RelationDef{Type: "from", SourceEntity: "Commitment", TargetEntity: "Industry", Cardinality: "N:1"},
		schema.RelationDef{Type: "to", SourceEntity: "Commitment", TargetEntity: "Industry", Cardinality: "N:1"})
	model.GraphReasoning.Presets[2].Relations = []string{"contributes_to", "guarantee"}
	svc := seedIndustrialModel(t, model)
	store := supabase.NewRegistryStore(svc.db.Raw())
	start := time.Now().UTC().Truncate(time.Second).Add(-time.Hour)
	end := start.Add(2 * time.Hour)
	for _, contract := range []string{"G1", "G2"} {
		err := store.Put(ctx, &registry.Entity{ID: contract, EntityType: "Commitment", TenantID: scope.DataTenant, SourceID: "contracts", IdentityFields: map[string]any{"code": contract}, Props: map[string]any{"amount_fen": int64(12300)}, LifecycleState: registry.LifecycleActive})
		if err != nil {
			t.Fatal(err)
		}
		for role, id := range map[string]string{"from": "IND-B", "to": "IND-C"} {
			leg := &registry.RelationInstance{ID: contract + role, RelationType: role, TenantID: scope.DataTenant, FromEntityID: contract, ToEntityID: id, ReviewState: registry.ReviewApproved, LifecycleState: registry.LifecycleActive, EffectiveFrom: start}
			if contract == "G1" {
				leg.EffectiveTo = &end
			}
			if err := store.PutRelation(ctx, leg); err != nil {
				t.Fatal(err)
			}
		}
	}
	zero := int64(0)
	amount, share := int64(12300), int64(6000)
	edits := []SavedScenario{
		{ID: "mixed", Name: "产值归零并解除一份合同", ShockKind: "property", Preset: "chain_shock", EntityID: "IND-A", Property: "output_fen", OverrideValue: &zero, RelationAnchorID: "IND-C", DisabledEdgeIDs: []string{"c-bc"}, ExcludedBackingIDs: []string{"G1"}},
		{ID: "contract", Name: "解除另一份合同", ShockKind: "relation", Preset: "chain_shock", EntityID: "IND-B", ExcludedBackingIDs: []string{"G2"}},
		{ID: "direct", Name: "排除直接关系", ShockKind: "relation", EntityID: "IND-B", DisabledEdgeIDs: []string{"c-ab"}},
		{ID: "legacy", Name: "历史比例", ShockKind: "collateral", EntityID: "IND-A", Property: "output_fen", DeltaPctBps: -2549},
		{ID: "amount", Name: "调整一份合同金额", ShockKind: "relation", EntityID: "IND-B", RelationShock: &RelationShockSpec{ContractID: "G1", Property: "amount_fen", ExpectedValue: &amount, OverrideValue: &zero}},
		{ID: "share", Name: "调整产值和直接关系比例", ShockKind: "property", EntityID: "IND-A", Property: "output_fen", DeltaPctBps: -101, RelationAnchorID: "IND-C", RelationShock: &RelationShockSpec{EdgeID: "c-bc", Property: "output_share_bps", ExpectedValue: &share, DeltaPctBps: -2549}},
	}
	saved, err := svc.SaveGraph(ctx, scope, GraphInstance{Name: "产业链", NodeIDs: []string{"IND-A"}, Scenarios: edits}, false)
	if err != nil {
		t.Fatal(err)
	}
	hydrated, err := svc.HydrateGraph(ctx, scope, saved.ID, 0, "")
	if err != nil || len(hydrated.StaleScenarioIDs) != 0 {
		t.Fatalf("reopen valid edits: %+v %v", hydrated, err)
	}
	got := hydrated.Instance.Scenarios
	if len(got) != len(edits) || got[0].OverrideValue == nil || *got[0].OverrideValue != 0 || got[0].Preset != "chain_shock" || got[0].RelationAnchorID != "IND-C" ||
		!slices.Equal(got[0].DisabledEdgeIDs, []string{"c-bc"}) || !slices.Equal(got[0].ExcludedBackingIDs, []string{"G1"}) || got[3].DeltaPctBps != -2549 || got[3].Preset != "chain_shock" {
		t.Fatalf("lost scenario input %+v", got)
	}
	contractEdit, edgeEdit := got[4].RelationShock, got[5].RelationShock
	if contractEdit == nil || contractEdit.OverrideValue == nil || *contractEdit.OverrideValue != 0 || contractEdit.ContractID != "G1" ||
		edgeEdit == nil || edgeEdit.EdgeID != "c-bc" || edgeEdit.DeltaPctBps != -2549 || got[5].DeltaPctBps != -101 ||
		contractEdit.ExpectedValue != nil || edgeEdit.ExpectedValue != nil || edits[4].RelationShock.ExpectedValue == nil {
		t.Fatalf("lost edit, persisted transient value or mutated request: %+v %+v", contractEdit, edgeEdit)
	}
	expired, err := svc.HydrateGraphAt(ctx, scope, saved.ID, 0, "", end)
	if err != nil || !slices.Equal(expired.StaleScenarioIDs, []string{"mixed", "amount"}) {
		t.Fatalf("only the expired contract should be stale: %+v %v", expired, err)
	}
	tpl, err := svc.SaveGraph(ctx, scope, GraphInstance{Name: "推演模板", Kind: "template", Template: &TemplateSpec{RootEntityType: "Industry"}, Scenarios: edits}, false)
	if err != nil {
		t.Fatal(err)
	}
	expanded, err := svc.HydrateGraphAt(ctx, scope, tpl.ID, 0, "IND-B", end)
	if err != nil || !slices.Equal(expanded.StaleScenarioIDs, []string{"mixed", "amount"}) {
		t.Fatalf("reopening a template must also check contracts: %+v %v", expanded, err)
	}
	for _, invalid := range []SavedScenario{
		{ShockKind: "property", EntityID: "IND-A", Property: "code"},
		{ShockKind: "property", EntityID: "IND-A", Property: "output_fen", DeltaPctBps: -1, OverrideValue: &zero},
		{ShockKind: "relation", EntityID: "IND-B"},
		{ShockKind: "relation", EntityID: "IND-A", ExcludedBackingIDs: []string{"G1"}},
		{ShockKind: "relation", EntityID: "IND-A", DisabledEdgeIDs: []string{"c-bc"}},
		{ShockKind: "relation", EntityID: "IND-B", DisabledEdgeIDs: []string{"G1from"}},
		{ShockKind: "relation", EntityID: "IND-B", DisabledEdgeIDs: []string{"rel_backed:guarantee:IND-B:IND-C"}},
		{ShockKind: "relation", EntityID: "IND-B", DisabledEdgeIDs: []string{"c-bc"}, Preset: "missing"},
		{ShockKind: "relation", EntityID: "IDX-PPI", DisabledEdgeIDs: []string{"d-1"}, Preset: "chain_shock"},
		{ShockKind: "relation", EntityID: "IND-B", RelationShock: contractEdit, DisabledEdgeIDs: []string{"c-bc"}},
		{ShockKind: "relation", EntityID: "IND-B", RelationShock: edgeEdit, ExcludedBackingIDs: []string{"G2"}},
		{ShockKind: "relation", EntityID: "IND-A", RelationShock: contractEdit},
		{ShockKind: "relation", EntityID: "IND-B", RelationShock: &RelationShockSpec{ContractID: "G1", EdgeID: "c-bc", Property: "amount_fen", OverrideValue: &zero}},
		{ShockKind: "relation", EntityID: "IND-B", RelationShock: &RelationShockSpec{EdgeID: "c-bc", Property: "not_declared", OverrideValue: &zero}},
		{ShockKind: "relation", EntityID: "IND-B", RelationShock: &RelationShockSpec{EdgeID: "c-bc", Property: "output_share_bps", OverrideValue: &amount}},
	} {
		invalid.Name = "不可重放"
		if _, err := svc.SaveGraph(ctx, scope, GraphInstance{Name: "invalid", Scenarios: []SavedScenario{invalid}}, false); err == nil {
			t.Errorf("accepted invalid scenario %+v", invalid)
		}
	}
	if _, err := svc.db.ExecContext(ctx, `UPDATE entity SET props='{"amount_fen":15600}' WHERE id=? AND tenant_id=?`, "G1", scope.DataTenant); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SaveGraph(ctx, scope, GraphInstance{Name: "过期输入", Scenarios: edits[4:5]}, false); !errors.Is(err, ErrScenarioInputChanged) {
		t.Fatalf("saving an unconfirmed changed input: %v", err)
	}
	updated, err := svc.HydrateGraph(ctx, scope, saved.ID, 0, "")
	if err != nil || len(updated.StaleScenarioIDs) != 0 {
		t.Fatalf("saved condition should reopen against a fresh contract value: %+v %v", updated, err)
	}
	if _, err := svc.db.ExecContext(ctx, "UPDATE entity SET props='{}' WHERE id=? AND tenant_id=?", "IND-A", scope.DataTenant); err != nil {
		t.Fatal(err)
	}
	missing, err := svc.HydrateGraph(ctx, scope, saved.ID, 0, "")
	if err != nil || !slices.Equal(missing.StaleScenarioIDs, []string{"mixed", "legacy", "share"}) {
		t.Fatalf("missing current value: %+v %v", missing, err)
	}
	if _, err := svc.db.ExecContext(ctx, "UPDATE entity SET props='{}' WHERE id=? AND tenant_id=?", "G1", scope.DataTenant); err != nil {
		t.Fatal(err)
	}
	missing, err = svc.HydrateGraph(ctx, scope, saved.ID, 0, "")
	if err != nil || !slices.Equal(missing.StaleScenarioIDs, []string{"mixed", "legacy", "amount", "share"}) {
		t.Fatalf("missing contract value: %+v %v", missing, err)
	}
}
