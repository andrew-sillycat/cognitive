package intent

// EntityRef 意图中识别出的实体引用
type EntityRef struct {
	Type       string
	Name       string
	ID         string
	Confidence float64
}

// Intent 意图识别结果
type Intent struct {
	Entities        []EntityRef
	Operation       string // lookup|compare|list|filter|traverse|invoke
	Properties      []string
	Relation        string
	Constraints     map[string]any
	Confidence      float64
	ResolvedBy      string // rule|embedding|llm
	UnresolvedSpans []string
	CapabilityID    string
	MetaConcept     string // 系统元本体概念：EntityTypes / Relations / BoundMappings 等
	MetaRoute       string // meta 短路路由标识：meta.schema.entity.list 等
	Trace           []string
}

func (i *Intent) IsComplete() bool {
	return len(i.Entities) > 0 && i.Operation != "" && i.Confidence >= 0.7
}
