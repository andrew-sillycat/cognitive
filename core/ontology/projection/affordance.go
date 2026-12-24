package projection

import "github.com/andrew-sillycat/cognitive/core/ontology/schema"

// AffordanceView Agent 消费的可行动性视图
type AffordanceView struct {
	EntityType     string
	Affordances    []schema.AffordanceDef
	CognitiveRules []schema.CognitiveRuleDef
}

// AffordanceView 生成可行动性视图
func (p *Projector) AffordanceView(entityType string) *AffordanceView {
	et, ok := p.ontology.EntityTypes[entityType]
	if !ok {
		return nil
	}
	return &AffordanceView{
		EntityType:     entityType,
		Affordances:    et.Affordances,
		CognitiveRules: et.CognitiveRules,
	}
}
