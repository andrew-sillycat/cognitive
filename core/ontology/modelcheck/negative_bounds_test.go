package modelcheck

import (
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func modelWithLogic(logic ...schema.LogicDef) *schema.OntologyModel {
	return &schema.OntologyModel{
		Version: "1.0",
		Domain:  "government_oa_drafting",
		EntityTypes: map[string]schema.EntityTypeDef{
			"WorkItem": {
				IdentityFields: []string{"item_id"},
				Properties: map[string]schema.PropertyDef{
					"item_id": {Type: "string", Required: true},
					"action":  {Type: "text"},
				},
			},
		},
		Logic: logic,
	}
}

func cardLogic() schema.LogicDef {
	return schema.LogicDef{
		ID: "card_co_territory", Name: "属地实施协办资格",
		Intent:       "识别当前事项是否存在实质性属地落地执行义务",
		LogicType:    "inference",
		AppliesTo:    "WorkItem",
		Resolution:   schema.ResolutionDef{Kind: schema.ResolutionReasoning},
		OnConflict:   schema.ConflictRequireHumanReview,
		Reads:        []string{"WorkItem.action"},
		Prohibitions: []string{"知识卡不得直接指定具体单位"},
		ReviewWhen:   []string{"只有属地弱线索，无法确认独立落地任务"},
	}
}

// reasoning 缺负向下界 = 空壳智能裁决，对位 deterministic 缺 expression。
func TestReasoningWithoutProhibitionsWarns(t *testing.T) {
	bounded := ValidateModel(modelWithLogic(cardLogic()))
	if n := codes(bounded)["logic.prohibitions_missing"]; n != 0 {
		t.Errorf("logic with prohibitions must not warn, got %d", n)
	}

	bare := cardLogic()
	bare.Prohibitions = nil
	report := ValidateModel(modelWithLogic(bare))
	if n := codes(report)["logic.prohibitions_missing"]; n != 1 {
		t.Errorf("logic.prohibitions_missing = %d, want 1", n)
	}
	if report.Errors != 0 {
		t.Errorf("missing prohibitions is a warning, not an error: %+v", report.Issues)
	}
}

// 空 resolution 默认 reasoning，同样要求负向下界。
func TestEmptyResolutionTreatedAsReasoning(t *testing.T) {
	l := cardLogic()
	l.Resolution = schema.ResolutionDef{}
	l.Prohibitions = nil
	if n := codes(ValidateModel(modelWithLogic(l)))["logic.prohibitions_missing"]; n != 1 {
		t.Errorf("empty resolution.kind defaults to reasoning and must warn, got %d", n)
	}
}

// on_conflict 拼错必须是 error —— 无声接受会让冲突裁决静默走默认分支。
// prefer_more_specific_scope 是 UX 规范已在用的合法取值，必须接受。
func TestOnConflictValidation(t *testing.T) {
	for _, valid := range []string{"", schema.ConflictHigherPriorityWins, schema.ConflictMergeOutputs,
		schema.ConflictRequireHumanReview, schema.ConflictBlockOutput, schema.ConflictPreferMoreSpecificScope} {
		l := cardLogic()
		l.OnConflict = valid
		if n := codes(ValidateModel(modelWithLogic(l)))["logic.on_conflict_invalid"]; n != 0 {
			t.Errorf("on_conflict %q must be accepted", valid)
		}
	}
	l := cardLogic()
	l.OnConflict = "whatever_wins"
	if n := codes(ValidateModel(modelWithLogic(l)))["logic.on_conflict_invalid"]; n != 1 {
		t.Errorf("unknown on_conflict must be an error, got %d", n)
	}
}

// 互斥引用必须指向已声明事理，且不能自指。
func TestExclusiveWithReferences(t *testing.T) {
	a, b := cardLogic(), cardLogic()
	b.ID = "card_responsibility"
	a.ExclusiveWith = []string{"card_responsibility"}
	if n := codes(ValidateModel(modelWithLogic(a, b)))["logic.exclusive_with_dangling"]; n != 0 {
		t.Errorf("valid exclusive_with must not report dangling, got %d", n)
	}

	dangling := cardLogic()
	dangling.ExclusiveWith = []string{"card_never_declared"}
	if n := codes(ValidateModel(modelWithLogic(dangling)))["logic.exclusive_with_dangling"]; n != 1 {
		t.Errorf("dangling exclusive_with must error, got %d", n)
	}

	selfRef := cardLogic()
	selfRef.ExclusiveWith = []string{selfRef.ID}
	if n := codes(ValidateModel(modelWithLogic(selfRef)))["logic.exclusive_with_self"]; n != 1 {
		t.Errorf("self exclusion must error, got %d", n)
	}
}
