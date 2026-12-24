package businessmap

import (
	"context"
	"testing"

	foundryanalysis "dintal.io/harvest/foundry/analysis"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// 故意埋缺口的本体：
//   - Ghost：无关系引用 → orphan_type；无 identity/定义/属性 → definition_gap
//   - Widget.size 带 Validation 但 Widget 无 LogicDef → rule_gap
//   - Gadget 完整且被关系引用、有规则 → 不命中任何结构缺口
func ontologyHealthTestModel() *schema.OntologyModel {
	max := 100.0
	return &schema.OntologyModel{
		Version: "1.0",
		Domain:  "health_test",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Gadget": {
				Alias:          "小器件",
				NLDefinition:   "一个完整定义的实体",
				IdentityFields: []string{"sn"},
				Properties: map[string]schema.PropertyDef{
					"sn": {Type: "string", Required: true},
				},
			},
			"Widget": {
				Alias:          "部件",
				NLDefinition:   "带不变式但无规则覆盖的实体",
				IdentityFields: []string{"code"},
				Properties: map[string]schema.PropertyDef{
					"code": {Type: "string", Required: true},
					"size": {Type: "float", Validation: &schema.ValidationDef{Max: &max}},
				},
			},
			"Ghost": {
				// 三者皆缺：identity 空、定义空、属性空 → definition_gap；且无关系 → orphan_type
			},
		},
		Relations: []schema.RelationDef{
			{Type: "contains", SourceEntity: "Gadget", TargetEntity: "Widget", Cardinality: "one_to_many"},
		},
		Logic: []schema.LogicDef{
			{ID: "r1", Name: "Gadget 校验", Intent: "Gadget 字段校验", LogicType: "validation", AppliesTo: "Gadget"},
		},
	}
}

func TestOntologyHealthStructuralGaps(t *testing.T) {
	svc := NewCapabilityService(staticSnapshot{model: ontologyHealthTestModel()}, nil) // oag=nil：空类型不参与

	view, err := svc.GetCapabilityHealth(context.Background(), foundryanalysis.GetCapabilityHealthRequest{TenantID: "t1"})
	if err != nil {
		t.Fatalf("GetCapabilityHealth() error = %v", err)
	}

	// 空类型未测：OAG 为 nil 时必须诚实标记，不得把全部类型算成空。
	if view.Quality.EmptyTypesMeasured {
		t.Fatal("EmptyTypesMeasured should be false when oag is nil")
	}
	if view.Quality.EmptyTypes != 0 {
		t.Fatalf("EmptyTypes = %d, want 0 (unmeasured, not fabricated)", view.Quality.EmptyTypes)
	}

	gapByType := map[foundryanalysis.OntologyGapType][]string{}
	for _, g := range view.Gaps {
		gapByType[foundryanalysis.OntologyGapType(g.Type)] = append(gapByType[foundryanalysis.OntologyGapType(g.Type)], g.Anchor.ID)
	}

	if got := gapByType[foundryanalysis.OntologyGapOrphanType]; len(got) != 1 || got[0] != "Ghost" {
		t.Fatalf("orphan_type anchors = %v, want [Ghost]", got)
	}
	if got := gapByType[foundryanalysis.OntologyGapDefinition]; len(got) != 1 || got[0] != "Ghost" {
		t.Fatalf("definition_gap anchors = %v, want [Ghost]", got)
	}
	if got := gapByType[foundryanalysis.OntologyGapRule]; len(got) != 1 || got[0] != "Widget.size" {
		t.Fatalf("rule_gap anchors = %v, want [Widget.size]", got)
	}
	if _, ok := gapByType[foundryanalysis.OntologyGapEmptyType]; ok {
		t.Fatal("empty_type gaps must not appear when oag is unavailable")
	}

	// 因果锚点：受影响实体应包含命中缺口的三类。
	wantAffected := map[string]bool{"Ghost": true, "Widget": true}
	for _, e := range view.AffectsEntityTypes {
		delete(wantAffected, e)
	}
	if len(wantAffected) != 0 {
		t.Fatalf("AffectsEntityTypes missing %v, got %v", wantAffected, view.AffectsEntityTypes)
	}

	// 成熟度评分：3 类型中 1 个定义不全 → completeness=2/3；1 个孤儿 → ref=2/3；
	// rule_cov=0；无方向关系 → symmetry=1。分数应落在 fragile/developing 边界，State 非空。
	if view.Maturity.State == "" {
		t.Fatal("maturity state is empty")
	}
	if view.Maturity.DefinitionCompleteness <= 0 || view.Maturity.DefinitionCompleteness >= 1 {
		t.Fatalf("definition_completeness = %v, want strictly between 0 and 1", view.Maturity.DefinitionCompleteness)
	}
}

func TestOntologyHealthEmptyTypeMeasuredWithOAG(t *testing.T) {
	// fakeOAG 对所有类型返回空 Objects → 实例数 0 → 全部判为空类型，且 measured=true。
	svc := NewCapabilityService(staticSnapshot{model: ontologyHealthTestModel()}, &fakeOAG{})

	view, err := svc.GetCapabilityHealth(context.Background(), foundryanalysis.GetCapabilityHealthRequest{TenantID: "t1"})
	if err != nil {
		t.Fatalf("GetCapabilityHealth() error = %v", err)
	}
	if !view.Quality.EmptyTypesMeasured {
		t.Fatal("EmptyTypesMeasured should be true when oag is wired")
	}
	if view.Quality.EmptyTypes != 3 {
		t.Fatalf("EmptyTypes = %d, want 3 (all empty under empty fakeOAG)", view.Quality.EmptyTypes)
	}
}

func TestOntologyHealthRejectsUnknownCapability(t *testing.T) {
	svc := NewCapabilityService(staticSnapshot{model: ontologyHealthTestModel()}, nil)
	_, err := svc.GetCapabilityHealth(context.Background(), foundryanalysis.GetCapabilityHealthRequest{CapabilityID: "source-supply-health"})
	if err == nil {
		t.Fatal("expected error for unsupported capability, got nil")
	}
}
