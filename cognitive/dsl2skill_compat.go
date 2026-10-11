package cognitive

import (
	"dintal.io/harvest/aip/action"
	"dintal.io/ontology/schema"
)

// RenderBlockSkill 保留旧包入口；实现位于 aip/action。
func RenderBlockSkill(def schema.ActionDef, in BlockInput, model *schema.OntologyModel) string {
	return action.RenderBlockSkill(def, action.BlockInput{
		Data:        in.Data,
		ContextView: in.ContextView,
	}, model)
}
