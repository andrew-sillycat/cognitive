package graphreasoning

import (
	"database/sql"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

const guarantee = "external_guarantee"

func TestScalarProperties(t *testing.T) {
	for _, raw := range []sql.NullString{{}, {Valid: true}, {Valid: true, String: "null"}} {
		props, err := scalars(raw)
		if err != nil || props == nil || len(props) != 0 {
			t.Fatalf("%v: %v", props, err)
		}
	}
	props, err := scalars(sql.NullString{Valid: true, String: `{"name":"A","count":6000000000,"ratio":0.5,"verified":true,"nested":{"x":1},"list":[1],"unsafe":9007199254740992}`})
	if err != nil || !maps.Equal(props, map[string]any{"name": "A", "count": int64(6000000000), "ratio": 0.5, "verified": true}) {
		t.Fatalf("%v: %v", props, err)
	}
}

func testGraph(edges ...Edge) *graph {
	data := &graph{nodes: map[string]Node{}, edges: edges}
	for _, edge := range edges {
		for _, id := range []string{edge.From, edge.To} {
			data.nodes[id] = Node{ID: id, Label: id}
		}
	}
	return data
}

func TestDescribeSummaryBrackets(t *testing.T) {
	forward := describe([]string{"A", "B"}, []*Edge{{ID: "ab", From: "A", To: "B", Label: "持股"}})
	if forward.Summary != "A —[持股]→ B" {
		t.Fatalf("forward summary must keep the closing bracket: %q", forward.Summary)
	}
	if !strings.Contains(forward.Summary, "]→ ") {
		t.Fatalf("forward summary must close the label bracket before the arrow: %q", forward.Summary)
	}
	reverse := describe([]string{"A", "B"}, []*Edge{{ID: "ba", From: "B", To: "A", Label: "持股"}})
	if reverse.Summary != "A ←[持股]— B" {
		t.Fatalf("reverse summary drifted: %q", reverse.Summary)
	}
	if !strings.Contains(reverse.Summary, "←[") {
		t.Fatalf("reverse summary must open the label bracket after the arrow: %q", reverse.Summary)
	}
	mixed := describe([]string{"A", "B", "C"}, []*Edge{
		{ID: "ab", From: "A", To: "B", Label: "担保"},
		{ID: "cb", From: "C", To: "B", Label: "持股"},
	})
	if mixed.Summary != "A —[担保]→ B ←[持股]— C" {
		t.Fatalf("mixed-direction summary drifted: %q", mixed.Summary)
	}
}

func TestExpandAndPathLimits(t *testing.T) {
	edges := []Edge{{ID: "direct", From: "A", To: "Z"}}
	for index := 350; index > 0; index-- {
		id := fmt.Sprintf("M%03d", index)
		edges = append(edges, Edge{ID: "start" + id, From: "A", To: id}, Edge{ID: "end" + id, From: id, To: "Z"})
	}
	data := testGraph(edges...)
	result := &QueryResponse{}
	data.search(t.Context(), QueryRequest{Mode: "paths", SourceID: "A", TargetID: "Z", Direction: "outbound", MaxHops: 6}, result)
	if !result.Graph.Truncated || len(result.Paths) != 50 || result.Paths[0].Hops != 1 || result.Paths[49].NodeIDs[1] != "M049" || len(result.Graph.Nodes) != 51 || len(result.Graph.Edges) != 99 {
		t.Fatalf("unexpected paths: %d, nodes: %d", len(result.Paths), len(result.Graph.Nodes))
	}
	data = testGraph(edges...)
	preview, _ := data.expand([]string{"Z"}, QueryRequest{Mode: "expand", Direction: "outbound", MaxHops: 1})
	if preview.Truncated || len(preview.Nodes) != 1 || len(preview.Edges) != 0 {
		t.Fatal("wrong direction")
	}
	preview, _ = data.expand([]string{"Z"}, QueryRequest{Mode: "expand", Direction: "inbound", MaxHops: 1})
	if !preview.Truncated || len(preview.Nodes) != 300 || len(preview.Edges) != 299 {
		t.Fatal("node cap")
	}
	for index := range edges {
		edges[index].From, edges[index].To = "A", "Z"
	}
	preview, _ = testGraph(edges...).expand([]string{"A"}, QueryRequest{Mode: "expand", Direction: "both", MaxHops: 1})
	if !preview.Truncated || len(preview.Edges) != 600 {
		t.Fatal("edge cap")
	}
}

func TestPathsOrderBeforeTruncation(t *testing.T) {
	edges := []Edge{{ID: "via-B", From: "A", To: "B"}, {ID: "via-C", From: "A", To: "C"}, {ID: "from-B", From: "B", To: "Z"}, {ID: "from-C", From: "C", To: "Z"}}
	for index := range 26 {
		edges = append(edges, Edge{ID: fmt.Sprintf("first-%02d", index), From: "S", To: "A"})
	}
	result := &QueryResponse{}
	testGraph(edges...).search(t.Context(), QueryRequest{Mode: "paths", SourceID: "S", TargetID: "Z", Direction: "outbound", MaxHops: 3}, result)
	if !result.Graph.Truncated || len(result.Paths) != 50 || result.Paths[25].NodeIDs[2] != "B" || result.Paths[26].NodeIDs[2] != "C" {
		t.Fatal("parallel relations displaced a lexicographically earlier path")
	}
}

func legacySpec(t *testing.T, id string) *searchSpec {
	t.Helper()
	for _, preset := range legacyPresets() {
		if preset.ID == id {
			return newSearchSpec(preset)
		}
	}
	t.Fatalf("unknown legacy preset %s", id)
	return nil
}

func TestDirectedCycles(t *testing.T) {
	data := testGraph(
		Edge{ID: "ab", From: "A", To: "B", RelationType: guarantee, Properties: map[string]any{"guarantee_amount_fen": int64(15)}},
		Edge{ID: "ba", From: "B", To: "A", RelationType: guarantee, Properties: map[string]any{"amount_fen": int64(20)}},
		Edge{ID: "bb", From: "B", To: "B", RelationType: guarantee},
		Edge{ID: "bc", From: "B", To: "C", RelationType: guarantee},
		Edge{ID: "ca", From: "C", To: "A", RelationType: guarantee})
	result := &QueryResponse{}
	data.search(t.Context(), QueryRequest{Mode: "cycles", MaxHops: 2, Relations: []string{guarantee}, Spec: legacySpec(t, "guarantee_cycles")}, result)
	if len(result.Cycles) != 1 || !slices.Equal(result.Cycles[0].NodeIDs, []string{"A", "B", "A"}) || result.Cycles[0].TotalAmountFen != 35 || result.Cycles[0].MinAmountFen != 15 {
		t.Fatalf("%+v", result)
	}
	if data.cycleWithin(map[string]bool{"B": true, "C": true}, guarantee) || !data.cycleWithin(map[string]bool{"A": true, "B": true}, guarantee) {
		t.Fatal("cycle outside affected nodes")
	}
}

func TestPenetrationFallbackAndMissingWeight(t *testing.T) {
	data := testGraph(
		Edge{ID: "control", From: "P", To: "A", RelationType: "actual_control", Properties: map[string]any{"beneficial_bps": int64(5000)}},
		Edge{ID: "missing", From: "Q", To: "A", RelationType: "actual_control"})
	result := &QueryResponse{}
	data.search(t.Context(), QueryRequest{Mode: "penetrate", TargetID: "A", MaxHops: 3, Spec: legacySpec(t, "equity_penetration")}, result)
	if len(result.Penetration.Holders) != 1 || !result.Penetration.Holders[0].ExceedsControlThreshold || len(result.Warnings) != 1 || len(result.Graph.Edges) != 1 {
		t.Fatalf("%+v", result)
	}
	for index, bps := range []int64{3333, 3333, 9000} {
		ids := []string{"P", "B", "C", "A"}
		data.edges = append(data.edges, Edge{ID: ids[index], From: ids[index], To: ids[index+1], RelationType: "equity_ownership", Properties: map[string]any{"custom_bps": bps}})
		data.nodes[ids[index]] = Node{ID: ids[index]}
	}
	result = &QueryResponse{}
	data.search(t.Context(), QueryRequest{Mode: "penetrate", SourceID: "P", TargetID: "A", WeightField: "custom_bps", MaxHops: 3, Spec: legacySpec(t, "equity_penetration")}, result)
	if len(result.Penetration.Holders) != 1 || result.Penetration.Holders[0].IndirectBps != 999 || len(result.Graph.Edges) != 3 {
		t.Fatalf("%+v", result.Penetration)
	}
}

func TestModelDrivenReasoningPresets(t *testing.T) {
	model := &schema.OntologyModel{
		Relations: []schema.RelationDef{
			{Type: "contributes_to", Properties: []schema.RelationPropDef{{Name: "load_share_bps", Type: "rate_bps"}}},
			{Type: "derived_from"},
		},
		GraphReasoning: &schema.GraphReasoningDef{Presets: []schema.GraphReasoningPreset{
			{ID: "load_trace", Label: "负荷溯源", Algorithm: schema.GraphReasoningAlgorithmPenetrate, Relations: []string{"contributes_to"}, WeightFields: []string{"load_share_bps"}, ThresholdBps: 2500},
			{ID: "reasoning_loop", Label: "指标循环论证", Algorithm: schema.GraphReasoningAlgorithmCycles, Relations: []string{"derived_from"}},
			{ID: "ghost", Label: "关系未入模型", Algorithm: schema.GraphReasoningAlgorithmCycles, Relations: []string{"missing_relation"}},
			{ID: "bad_algorithm", Label: "未知算法", Algorithm: "centrality", Relations: []string{"derived_from"}},
		}},
	}
	offered := offeredPresets(model)
	if len(offered) != 2 || offered[0].ID != "load_trace" || offered[1].ID != "reasoning_loop" {
		t.Fatalf("%+v", offered)
	}
	data := testGraph(
		Edge{ID: "xy", From: "X", To: "Y", RelationType: "contributes_to", Properties: map[string]any{"load_share_bps": int64(5000)}},
		Edge{ID: "yz", From: "Y", To: "Z", RelationType: "contributes_to", Properties: map[string]any{"load_share_bps": int64(6000)}},
		Edge{ID: "zy", From: "Z", To: "Y", RelationType: "derived_from"},
		Edge{ID: "yx", From: "Y", To: "X", RelationType: "derived_from"},
		Edge{ID: "xz", From: "X", To: "Z", RelationType: "derived_from"})
	req := QueryRequest{Mode: "penetrate", TargetID: "Z", MaxHops: 3}
	if err := resolveSearchSpec(model, &req); err != nil || req.Spec.Algorithm != "penetrate" || req.Spec.Direction != "inbound" {
		t.Fatalf("%v %+v", err, req.Spec)
	}
	result := &QueryResponse{}
	data.search(t.Context(), req, result)
	holder := result.Penetration.Holders
	if len(holder) != 2 || holder[0].HolderID != "X" || holder[0].IndirectBps != 3000 || holder[0].VerificationState != "unverified_candidate" || holder[1].HolderID != "Y" || holder[1].DirectBps != 6000 || result.Penetration.ThresholdBps != 2500 || len(holder[0].Paths) != 1 || holder[0].Paths[0].Formula != "50.00% × 60.00% = 30.00%" {
		t.Fatalf("%+v", result.Penetration)
	}
	req = QueryRequest{Mode: "cycles", Preset: "reasoning_loop", MaxHops: 3}
	if err := resolveSearchSpec(model, &req); err != nil {
		t.Fatal(err)
	}
	result = &QueryResponse{}
	data.search(t.Context(), req, result)
	if len(result.Cycles) != 1 || !slices.Equal(result.Cycles[0].NodeIDs, []string{"X", "Z", "Y", "X"}) || result.Cycles[0].RiskLevel != "medium" || result.Cycles[0].MinAmountFen != 0 {
		t.Fatalf("%+v", result.Cycles)
	}
	req = QueryRequest{Mode: "cycles", Relations: []string{"contributes_to"}, MaxHops: 3}
	if err := resolveSearchSpec(model, &req); err != nil {
		t.Fatal(err)
	}
	result = &QueryResponse{}
	data.search(t.Context(), req, result)
	if len(result.Cycles) != 0 {
		t.Fatalf("request relations must override the preset: %+v", result.Cycles)
	}
	for _, bad := range []QueryRequest{{Mode: "cycles", Preset: "ghost"}, {Mode: "cycles", Preset: "load_trace"}, {Mode: "expand", Preset: "reasoning_loop"}} {
		if err := resolveSearchSpec(model, &bad); err == nil {
			t.Fatalf("expected rejection: %+v", bad)
		}
	}
	undeclared := &schema.OntologyModel{Relations: model.Relations}
	if presets := offeredPresets(undeclared); len(presets) != 0 {
		t.Fatalf("a model without credit relations must offer no reasoning preset: %+v", presets)
	}
	if err := resolveSearchSpec(undeclared, &QueryRequest{Mode: "penetrate", TargetID: "Z"}); err == nil {
		t.Fatal("penetrate must be unavailable without a declared preset")
	}
}

func TestDeclaredCreditPresetsMatchLegacy(t *testing.T) {
	model, err := loader.LoadYAML("../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if model.GraphReasoning == nil || len(model.GraphReasoning.Presets) != 3 {
		t.Fatalf("the credit sample pack must declare its reasoning presets: %+v", model.GraphReasoning)
	}
	offered := offeredPresets(model)
	if len(offered) != 3 || offered[2].ID != "credit_sandbox" || offered[2].Finance == nil || len(offered[2].Scenarios) != 0 {
		t.Fatalf("%+v", offered)
	}
	// The sample opts two published analyses into the copilot. Their calculation
	// and the default visibility of legacy packs must remain unchanged.
	expected := legacyPresets()
	expected[0].AllowCopilot, expected[1].AllowCopilot = true, true
	if !reflect.DeepEqual(offered, expected) {
		t.Fatalf("declared credit presets drifted from the expected defaults:\n%+v\n%+v", offered, expected)
	}
	withoutDeclaration := *model
	withoutDeclaration.GraphReasoning = nil
	if !reflect.DeepEqual(offeredPresets(&withoutDeclaration), legacyPresets()) {
		t.Fatal("legacy presets must serve credit packs that predate the declaration")
	}
}

func TestLegacyCompatForOldRelationNames(t *testing.T) {
	model, err := loader.LoadYAML("../../ontology/testdata/model_packs/corporate_credit_dd/ontology.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if model.GraphReasoning != nil {
		t.Fatalf("the legacy credit pack must predate the graph_reasoning declaration: %+v", model.GraphReasoning)
	}
	offered := offeredPresets(model)
	byAlgorithm := map[string]schema.GraphReasoningPreset{}
	for _, preset := range offered {
		byAlgorithm[preset.Algorithm] = preset
	}
	penetrate, ok := byAlgorithm[schema.GraphReasoningAlgorithmPenetrate]
	if !ok || !slices.Contains(penetrate.Relations, "equity_holding") || slices.Contains(penetrate.Relations, "equity_ownership") || !slices.Contains(penetrate.WeightFields, "holding_ratio") {
		t.Fatalf("penetrate preset must adopt the legacy equity_holding relation and holding_ratio weight: %+v", penetrate)
	}
	cycles, ok := byAlgorithm[schema.GraphReasoningAlgorithmCycles]
	if !ok {
		t.Fatalf("legacy pack must still offer a cycles preset: %+v", offered)
	}
	spec := newSearchSpec(cycles)
	wantAll := allRelationTypes(model)
	if !slices.Equal(spec.Relations, wantAll) {
		t.Fatalf("default cycle scan must fall back to all declared relations %v, got %v", wantAll, spec.Relations)
	}
	for _, variant := range cycles.Variants {
		if len(variant.Relations) == 0 {
			t.Fatalf("legacy cycle variant %s must map onto declared relations: %+v", variant.ID, variant)
		}
		if slices.ContainsFunc(variant.Relations, func(key string) bool { return !relationDeclared(model, key) }) {
			t.Fatalf("legacy cycle variant %s references an undeclared relation: %+v", variant.ID, variant)
		}
	}
	data := testGraph(
		Edge{ID: "ab", From: "A", To: "B", RelationType: "provides_guarantee", Properties: map[string]any{"amount_fen": int64(30)}},
		Edge{ID: "bc", From: "B", To: "C", RelationType: "provides_guarantee", Properties: map[string]any{"amount_fen": int64(18)}},
		Edge{ID: "ca", From: "C", To: "A", RelationType: "provides_guarantee", Properties: map[string]any{"amount_fen": int64(22)}},
		Edge{ID: "noise", From: "A", To: "D", RelationType: "implicit_affiliation"})
	result := &QueryResponse{}
	data.search(t.Context(), QueryRequest{Mode: "cycles", MaxHops: 3, Spec: spec}, result)
	if len(result.Cycles) != 1 || !slices.Equal(result.Cycles[0].NodeIDs, []string{"A", "B", "C", "A"}) || result.Cycles[0].MinAmountFen != 18 || result.Cycles[0].TotalAmountFen != 70 {
		t.Fatalf("legacy guarantee ring must be detected under the default scan: %+v", result.Cycles)
	}
	simulate, ok := byAlgorithm[schema.GraphReasoningAlgorithmSimulate]
	if !ok {
		t.Fatalf("legacy pack must also keep scenario simulation available: %+v", offered)
	}
	if simulate.Finance != nil {
		t.Fatalf("a pack without the mitigation relation/entity must drop the credit facility calc: %+v", simulate.Finance)
	}
	for _, rel := range simulate.Relations {
		if !relationDeclared(model, rel) {
			t.Fatalf("contagion relations must only reference declared relations: %q", rel)
		}
	}
	if slices.Contains(simulate.Relations, "external_guarantee") || !slices.Contains(simulate.Relations, "provides_guarantee") {
		t.Fatalf("contagion relations must adopt the legacy provides_guarantee name: %+v", simulate.Relations)
	}
	if simulate.CycleRelation != "provides_guarantee" {
		t.Fatalf("cycle amplification relation must adopt the legacy guarantee name: %q", simulate.CycleRelation)
	}
}

func TestBuiltinPresetsOfferPerCapability(t *testing.T) {
	guaranteeOnly := &schema.OntologyModel{
		Relations: []schema.RelationDef{
			{Type: "equity_holding", Properties: []schema.RelationPropDef{{Name: "holding_ratio", Type: "rate_bps"}}},
			{Type: "provides_guarantee", Properties: []schema.RelationPropDef{{Name: "amount_fen", Type: "money_fen"}}},
		},
	}
	byAlgo := func(model *schema.OntologyModel) map[string]schema.GraphReasoningPreset {
		out := map[string]schema.GraphReasoningPreset{}
		for _, preset := range offeredPresets(model) {
			out[preset.Algorithm] = preset
		}
		return out
	}
	offered := byAlgo(guaranteeOnly)
	if _, ok := offered[schema.GraphReasoningAlgorithmPenetrate]; !ok {
		t.Fatalf("a pack with equity holding must still offer penetration: %+v", offered)
	}
	if _, ok := offered[schema.GraphReasoningAlgorithmCycles]; !ok {
		t.Fatalf("a pack with guarantee relations must offer guarantee cycles: %+v", offered)
	}
	if _, ok := offered[schema.GraphReasoningAlgorithmSimulate]; !ok {
		t.Fatalf("a pack with credit relations must offer scenario simulation: %+v", offered)
	}

	guaranteeless := &schema.OntologyModel{
		Relations: []schema.RelationDef{
			{Type: "equity_ownership", Properties: []schema.RelationPropDef{{Name: "share_bps", Type: "rate_bps"}}},
		},
	}
	offered = byAlgo(guaranteeless)
	if _, ok := offered[schema.GraphReasoningAlgorithmPenetrate]; !ok {
		t.Fatalf("a pack with equity ownership must offer penetration: %+v", offered)
	}
	if _, ok := offered[schema.GraphReasoningAlgorithmCycles]; ok {
		t.Fatalf("a pack without guarantee relations must not offer guarantee cycles: %+v", offered)
	}
	if _, ok := offered[schema.GraphReasoningAlgorithmSimulate]; !ok {
		t.Fatalf("a pack with equity/control must still offer scenario simulation: %+v", offered)
	}
}

func TestDeclaredPackIsNotAugmentedWithBuiltins(t *testing.T) {
	model := &schema.OntologyModel{
		Relations: []schema.RelationDef{
			{Type: "equity_ownership", Properties: []schema.RelationPropDef{{Name: "share_bps", Type: "rate_bps"}}},
			{Type: "external_guarantee", Properties: []schema.RelationPropDef{{Name: "amount_fen", Type: "money_fen"}}},
			{Type: "actual_control"},
		},
		GraphReasoning: &schema.GraphReasoningDef{Presets: []schema.GraphReasoningPreset{
			{ID: "only_equity", Label: "仅股权穿透", Algorithm: schema.GraphReasoningAlgorithmPenetrate, Relations: []string{"equity_ownership"}, WeightFields: []string{"share_bps"}},
		}},
	}
	offered := offeredPresets(model)
	if len(offered) != 1 || offered[0].ID != "only_equity" {
		t.Fatalf("a pack that declares any preset must get exactly its declared presets, no builtins: %+v", offered)
	}
	for _, algo := range []string{schema.GraphReasoningAlgorithmCycles, schema.GraphReasoningAlgorithmSimulate} {
		if err := resolveSearchSpec(model, &QueryRequest{Mode: algo}); err == nil {
			t.Fatalf("builtin %s must not be injected into a declared pack", algo)
		}
	}
}

func TestMultipleCyclePresetsResolveByID(t *testing.T) {
	model := &schema.OntologyModel{
		Relations: []schema.RelationDef{{Type: "guaranteed_by"}, {Type: "derived_from"}},
		GraphReasoning: &schema.GraphReasoningDef{Presets: []schema.GraphReasoningPreset{
			{ID: "guarantee_loops", Label: "担保闭环", Algorithm: schema.GraphReasoningAlgorithmCycles, Relations: []string{"guaranteed_by"}, MaxHops: 3},
			{ID: "reasoning_loops", Label: "论证闭环", Algorithm: schema.GraphReasoningAlgorithmCycles, Relations: []string{"derived_from"}, MaxHops: 5},
		}},
	}
	offered := offeredPresets(model)
	if len(offered) != 2 || offered[0].ID != "guarantee_loops" || offered[1].ID != "reasoning_loops" {
		t.Fatalf("both same-algorithm presets must each keep their own button entry: %+v", offered)
	}
	first := QueryRequest{Mode: "cycles", Preset: "guarantee_loops"}
	if err := resolveSearchSpec(model, &first); err != nil || !slices.Equal(first.Spec.Relations, []string{"guaranteed_by"}) || first.Spec.MaxHops != 3 {
		t.Fatalf("guarantee_loops resolved wrong: %v %+v", err, first.Spec)
	}
	second := QueryRequest{Mode: "cycles", Preset: "reasoning_loops"}
	if err := resolveSearchSpec(model, &second); err != nil || !slices.Equal(second.Spec.Relations, []string{"derived_from"}) || second.Spec.MaxHops != 5 {
		t.Fatalf("reasoning_loops resolved wrong: %v %+v", err, second.Spec)
	}
	ambiguous := QueryRequest{Mode: "cycles"}
	if err := resolveSearchSpec(model, &ambiguous); err != nil || !slices.Equal(ambiguous.Spec.Relations, []string{"guaranteed_by"}) {
		t.Fatalf("a preset-less cycles request must bind the first declared cycles preset: %v %+v", err, ambiguous.Spec)
	}
}

func TestOfferedPresetsDedupAndDropInvalidFields(t *testing.T) {
	model := &schema.OntologyModel{
		Relations: []schema.RelationDef{{Type: "contributes_to"}, {Type: "derived_from"}},
		GraphReasoning: &schema.GraphReasoningDef{Presets: []schema.GraphReasoningPreset{
			{ID: "dup", Label: "首个方案", Algorithm: schema.GraphReasoningAlgorithmPenetrate, Relations: []string{"contributes_to"}},
			{ID: "dup", Label: "重复标识方案", Algorithm: schema.GraphReasoningAlgorithmCycles, Relations: []string{"derived_from"}},
			{ID: "bad_direction", Label: "方向非法", Algorithm: schema.GraphReasoningAlgorithmCycles, Relations: []string{"derived_from"}, Direction: "sideways"},
			{ID: "bad_threshold", Label: "阈值非法", Algorithm: schema.GraphReasoningAlgorithmPenetrate, Relations: []string{"contributes_to"}, ThresholdBps: 20000},
			{ID: "ok", Label: "合法方案", Algorithm: schema.GraphReasoningAlgorithmCycles, Relations: []string{"derived_from"}},
		}},
	}
	offered := offeredPresets(model)
	ids := []string{}
	for _, preset := range offered {
		ids = append(ids, preset.ID)
	}
	if !slices.Equal(ids, []string{"dup", "ok"}) {
		t.Fatalf("offered presets must dedup by id and drop invalid direction/threshold: %v", ids)
	}
	if err := resolveSearchSpec(model, &QueryRequest{Mode: "cycles", Preset: "bad_direction"}); err == nil {
		t.Fatal("an invalid declared preset must not be executable through its stale id")
	}
}

func TestMissingWeightWithoutLabelEmitsNoEmptyWarning(t *testing.T) {
	model := &schema.OntologyModel{
		Relations: []schema.RelationDef{{Type: "contributes_to"}},
		GraphReasoning: &schema.GraphReasoningDef{Presets: []schema.GraphReasoningPreset{
			{ID: "load_trace", Label: "负荷溯源", Algorithm: schema.GraphReasoningAlgorithmPenetrate, Relations: []string{"contributes_to"}, WeightFields: []string{"load_share_bps"}},
		}},
	}
	req := QueryRequest{Mode: "penetrate", TargetID: "Z", MaxHops: 3}
	if err := resolveSearchSpec(model, &req); err != nil {
		t.Fatal(err)
	}
	data := testGraph(Edge{ID: "yz", From: "Y", To: "Z", RelationType: "contributes_to"})
	result := &QueryResponse{}
	data.search(t.Context(), req, result)
	if len(result.Warnings) != 0 {
		t.Fatalf("a preset without a missing-weight label must not emit an empty warning: %q", result.Warnings)
	}
}

func TestSimulationOverrideAndLTV(t *testing.T) {
	for _, test := range []struct {
		exposure int64
		state    string
	}{{7000, "pass"}, {7001, "warn"}, {8500, "warn"}, {8501, "breach"}} {
		ratio, state, err := ltv(test.exposure, 10000, 7000, 8500)
		if err != nil || state != test.state || ratio != test.exposure {
			t.Fatalf("%d: %s %v", ratio, state, err)
		}
	}
	data := testGraph(Edge{ID: "one", From: "A", To: "F", RelationType: "facility_mitigation"}, Edge{ID: "two", From: "B", To: "F", RelationType: "facility_mitigation"})
	for _, id := range []string{"A", "B"} {
		data.nodes[id] = Node{ID: id, EntityType: "CollateralAsset", Properties: map[string]any{"appraised_value_fen": int64(3000000000)}}
	}
	data.nodes["F"] = Node{ID: "F", EntityType: "CreditFacility", Properties: map[string]any{"exposure_amount_fen": int64(4500000000)}}
	value := int64(1500000000)
	out := &QueryResponse{}
	spec := legacySpec(t, "credit_sandbox")
	// This unit covers arithmetic without a published ontology rule.
	spec.Finance.RatioRule, spec.Finance.RatioFunction = "", ""
	err := data.simulate([]string{"A"}, QueryRequest{Mode: "simulate", MaxHops: 1, Shock: &ShockSpec{EntityID: "A", Property: "appraised_value_fen", OverrideValue: &value}, Spec: spec}, out)
	if err != nil || len(out.Simulation.FacilityImpacts) != 1 || out.Simulation.FacilityImpacts[0].AfterLtvBps != 10000 || data.nodes["A"].Properties["appraised_value_fen"] != int64(3000000000) {
		t.Fatalf("%+v %v", out.Simulation, err)
	}
}

func legacyFacilityModel() *schema.OntologyModel {
	return &schema.OntologyModel{
		Relations: []schema.RelationDef{
			{Type: "equity_holding", Properties: []schema.RelationPropDef{{Name: "holding_ratio", Type: "rate_bps"}}},
			{Type: "provides_guarantee", Properties: []schema.RelationPropDef{{Name: "amount_fen", Type: "money_fen"}}},
			{Type: "facility_mitigation"},
		},
		EntityTypes: map[string]schema.EntityTypeDef{
			"CreditFacility":  {Properties: map[string]schema.PropertyDef{"exposure_amount_fen": {Type: "money_fen"}, "nominal_amount_fen": {Type: "money_fen"}, "margin_ratio_bps": {Type: "rate_bps"}}},
			"CollateralAsset": {Properties: map[string]schema.PropertyDef{"appraised_value_fen": {Type: "money_fen"}, "discount_cap_bps": {Type: "rate_bps"}}},
		},
	}
}

func TestLegacySimulateFinanceKeptOnlyWhenModelSupportsIt(t *testing.T) {
	model := legacyFacilityModel()
	offered := map[string]schema.GraphReasoningPreset{}
	for _, preset := range offeredPresets(model) {
		offered[preset.Algorithm] = preset
	}
	simulate, ok := offered[schema.GraphReasoningAlgorithmSimulate]
	if !ok {
		t.Fatalf("legacy pack with facility relations must keep scenario simulation: %+v", offered)
	}
	finance := simulate.Finance
	if finance == nil || finance.ExposureEntity != "CreditFacility" || finance.MitigationRelation != "facility_mitigation" || finance.MitigantEntity != "CollateralAsset" {
		t.Fatalf("legacy pack with facility entities must keep the built-in facility calc declaration: %+v", finance)
	}
	if !slices.Contains(simulate.Relations, "provides_guarantee") || !slices.Contains(simulate.Relations, "facility_mitigation") {
		t.Fatalf("contagion relations must use the legacy names and keep the existing facility_mitigation: %+v", simulate.Relations)
	}
	delete(model.EntityTypes, "CollateralAsset")
	finance = nil
	for _, preset := range offeredPresets(model) {
		if preset.Algorithm == schema.GraphReasoningAlgorithmSimulate {
			finance = preset.Finance
		}
	}
	if finance != nil {
		t.Fatalf("missing mitigant entity must drop the facility calc: %+v", finance)
	}
}

func TestActionSuggestedParamsUseDeclaredFinance(t *testing.T) {
	model := legacyFacilityModel()
	model.GraphReasoning = &schema.GraphReasoningDef{Presets: []schema.GraphReasoningPreset{{
		ID: "custom_sandbox", Label: "自定义推演", Algorithm: schema.GraphReasoningAlgorithmSimulate,
		Relations: []string{"facility_mitigation"},
		Finance: &schema.GraphReasoningFinance{
			ExposureEntity: "CreditFacility", ExposureProperty: "exposure_amount_fen",
			MitigationRelation: "facility_mitigation", MitigantEntity: "CollateralAsset",
			MitigantValueProperty: "appraised_value_fen", MitigantCapProperty: "discount_cap_bps",
			DefaultCapBps: 5000, WarnBps: 6000, BreachBps: 9000,
		},
	}}}
	assets := &ontologyAssetBundle{}
	facility := Node{ID: "F", EntityType: "CreditFacility", Properties: map[string]any{
		"exposure_amount_fen": int64(9000000000), "nominal_amount_fen": int64(10000000000), "margin_ratio_bps": int64(1000),
	}}
	data := &graph{nodes: map[string]Node{
		"F": facility,
		"A": {ID: "A", EntityType: "CollateralAsset", Properties: map[string]any{"appraised_value_fen": int64(12000000000), "discount_cap_bps": int64(5000)}},
	}, edges: []Edge{{ID: "mit", From: "A", To: "F", RelationType: "facility_mitigation"}}}
	steps := data.adjacency([]string{"facility_mitigation"}, "both")["F"]
	params := buildActionSuggestedParams(t.Context(), nil, model, assets, data, steps, schema.ActionDef{ID: "confirm_collateral_ltv_margin"}, facility)
	if params["adjusted_exposure_fen"] != int64(6000000000) {
		t.Fatalf("adjusted exposure must use the declared cap (50%% of 120亿), got %+v", params)
	}
	if params["supplement_margin_bps"] != int64(4000) {
		t.Fatalf("margin must cover the shortfall to nominal, got %+v", params)
	}
}

func TestCycleSearchKeepsParallelEdgeIdentitiesAndAnchor(t *testing.T) {
	data := testGraph(
		Edge{ID: "ab2", From: "A", To: "B", RelationType: guarantee, Properties: map[string]any{"amount_fen": int64(21)}},
		Edge{ID: "ab1", From: "A", To: "B", RelationType: guarantee, Properties: map[string]any{"amount_fen": int64(11)}},
		Edge{ID: "ba", From: "B", To: "A", RelationType: guarantee, Properties: map[string]any{"amount_fen": int64(5)}},
		Edge{ID: "ac", From: "A", To: "C", RelationType: guarantee},
		Edge{ID: "ca", From: "C", To: "A", RelationType: guarantee})
	result := &QueryResponse{}
	data.search(t.Context(), QueryRequest{Mode: "cycles", AnchorID: "B", MaxHops: 2, Spec: legacySpec(t, "guarantee_cycles")}, result)
	if len(result.Cycles) != 2 || len(result.Graph.Edges) != 3 ||
		!slices.Equal(result.Cycles[0].EdgeIDs, []string{"ab1", "ba"}) || result.Cycles[0].TotalAmountFen != 16 ||
		!slices.Equal(result.Cycles[1].EdgeIDs, []string{"ab2", "ba"}) || result.Cycles[1].TotalAmountFen != 26 {
		t.Fatalf("%+v", result)
	}
}
