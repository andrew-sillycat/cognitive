package projection

import "github.com/andrew-sillycat/cognitive/core/ontology/schema"

// Projector 从本体模型生成各消费者视图
type Projector struct {
	ontology *schema.OntologyModel
}

// NewProjector 创建投影器
func NewProjector(ont *schema.OntologyModel) *Projector {
	return &Projector{ontology: ont}
}

// SchedulerView 调度器消费视图
type SchedulerView struct {
	EntityType    string
	BoundMappings []schema.SourceMappingDef
}

// ValidatorView 校验引擎消费视图
type ValidatorView struct {
	EntityType      string
	RequiredFields  []string
	ValidationRules map[string]schema.ValidationDef
}

// StorageRouterView 写入层消费视图
type StorageRouterView struct {
	EntityType       string
	Primary          string
	Attachments      string
	ConflictStrategy string
	FeatureRoutes    []FeatureStorageRoute
}

// SchedulerView 生成调度视图
func (p *Projector) SchedulerView(entityType string) *SchedulerView {
	et, ok := p.ontology.EntityTypes[entityType]
	if !ok {
		return nil
	}
	if err := et.NormalizeObjectFeatures(); err != nil {
		return nil
	}
	return &SchedulerView{
		EntityType:    entityType,
		BoundMappings: et.BoundMappings,
	}
}

// ValidatorView 生成校验视图
func (p *Projector) ValidatorView(entityType string) *ValidatorView {
	et, ok := p.ontology.EntityTypes[entityType]
	if !ok {
		return nil
	}
	if err := et.NormalizeObjectFeatures(); err != nil {
		return nil
	}
	var required []string
	rules := make(map[string]schema.ValidationDef)
	for name, prop := range et.Properties {
		if prop.Required {
			required = append(required, name)
		}
		if prop.Validation != nil {
			rules[name] = *prop.Validation
		}
	}
	return &ValidatorView{
		EntityType:      entityType,
		RequiredFields:  required,
		ValidationRules: rules,
	}
}
