package cognitive

import (
	"context"
	"fmt"
	"sort"

	"dintal.io/ontology/schema"
)

// GetEntityWorkbenchProjection 聚合投影 — 把 Ontology Model、Source Binding、
// Intent Mapping 三个上下文的数据组合成统一读模型。
//
// 遵循 semantic-layer/projections/entity-workbench.md 契约。
func (s *EntityWorkbenchService) GetEntityWorkbenchProjection(ctx context.Context, entityType string) (*EntityWorkbenchProjection, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("entity_workbench: ontology snapshot is nil")
	}
	et, ok := model.EntityTypes[entityType]
	if !ok {
		return nil, fmt.Errorf("entity_workbench: entity_type %q not found", entityType)
	}

	// --- Profile (Ontology Model) ---
	profile := buildProjectionProfile(et)

	// --- Cognitions (Ontology Model + Source Binding) ---
	bindings, _ := s.store.ListBindings(ctx, entityType)
	cognitions := buildProjectionCognitions(et, bindings)

	// --- Relations (Ontology Model) ---
	relations := buildProjectionRelations(model.Relations, entityType)

	// --- Rules / Logics (Ontology Model / Reasoning Semantics) ---
	rules := buildProjectionRules(model.Logic, entityType)

	// --- Intent Hints (Intent Mapping) ---
	hints := buildProjectionIntentHints(et, model)

	return &EntityWorkbenchProjection{
		EntityType:  entityType,
		Profile:     profile,
		Cognitions:  cognitions,
		Relations:   relations,
		Rules:       rules,
		IntentHints: hints,
	}, nil
}

// --- 内部构建函数 ---

func buildProjectionProfile(et schema.EntityTypeDef) ProjectionProfile {
	p := ProjectionProfile{
		Alias:          et.Alias,
		Description:    et.Description,
		IdentityFields: safeStrings(et.IdentityFields),
	}
	if et.Alias != "" {
		p.Semantic = &ProjectionSemantic{
			Aliases: []string{et.Alias},
		}
	}
	return p
}

// propSrcInfo property 到源字段的溯源信息（函数内部用）。
type propSrcInfo struct {
	bindingKey string
	sourceName string
	objectKey  string
	objectName string
	fieldKey   string
	schedule   string
}

func buildProjectionCognitions(et schema.EntityTypeDef, bindings []*schema.SourceBindingDef) []ProjectionCognitionGroup {
	// 构建覆盖映射
	coveredBy := make(map[string][]string)
	for _, bs := range et.BoundSources {
		for _, target := range bs.FieldMap {
			coveredBy[target] = append(coveredBy[target], bs.Key)
		}
	}
	for _, b := range bindings {
		for _, target := range b.FieldMap {
			coveredBy[target] = append(coveredBy[target], b.Key)
		}
	}

	// property → 首个覆盖源的详细信息
	propSource := make(map[string]*propSrcInfo)
	for _, bs := range et.BoundSources {
		srcName := bs.Descriptor["source"]
		objKey := bs.Descriptor["object"]
		objName := bs.Descriptor["object_name"]
		sched := projScheduleFromBinding(bs.Descriptor, bs.ProviderType)
		for srcField, targetProp := range bs.FieldMap {
			if _, exists := propSource[targetProp]; !exists {
				propSource[targetProp] = &propSrcInfo{
					bindingKey: bs.Key, sourceName: srcName,
					objectKey: objKey, objectName: objName,
					fieldKey: srcField, schedule: sched,
				}
			}
		}
	}
	for _, b := range bindings {
		srcName := b.Descriptor["source"]
		objKey := b.Descriptor["object"]
		objName := b.Descriptor["object_name"]
		sched := projScheduleFromBinding(b.Descriptor, b.ProviderType)
		for srcField, targetProp := range b.FieldMap {
			if _, exists := propSource[targetProp]; !exists {
				propSource[targetProp] = &propSrcInfo{
					bindingKey: b.Key, sourceName: srcName,
					objectKey: objKey, objectName: objName,
					fieldKey: srcField, schedule: sched,
				}
			}
		}
	}

	// 按 binding_key + object_key 分组
	type groupKey struct{ bindingKey, objectKey string }
	groupMap := make(map[groupKey]*ProjectionCognitionGroup)
	groupOrder := make([]groupKey, 0)

	// 为每个 BoundSource 预注册组（保证输出顺序 = 本体声明顺序）
	for _, bs := range et.BoundSources {
		gk := groupKey{bindingKey: bs.Key, objectKey: bs.Descriptor["object"]}
		if _, exists := groupMap[gk]; !exists {
			srcName := bs.Descriptor["source"]
			if srcName == "" {
				srcName = bs.Key
			}
			grp := &ProjectionCognitionGroup{
				System:      &SourceNode{Key: bs.Key, Alias: srcName},
				IdentityMap: bs.IdentityMap,
			}
			if objKey := bs.Descriptor["object"]; objKey != "" {
				objName := bs.Descriptor["object_name"]
				if objName == "" {
					objName = objKey
				}
				grp.Object = &SourceNode{Key: objKey, Alias: objName}
			}
			if sched := projScheduleFromBinding(bs.Descriptor, bs.ProviderType); sched != "" {
				grp.Schedule = &sched
			}
			groupMap[gk] = grp
			groupOrder = append(groupOrder, gk)
		}
	}

	// null 组（declared/derived 无源属性）
	nullGK := groupKey{}

	for key, prop := range et.Properties {
		attr := buildProjAttr(key, prop, propSource, et.IdentityFields)

		var gk groupKey
		if si := propSource[key]; si != nil {
			gk = groupKey{bindingKey: si.bindingKey, objectKey: si.objectKey}
		}

		if _, exists := groupMap[gk]; !exists {
			grp := &ProjectionCognitionGroup{}
			if gk != nullGK {
				if si := propSource[key]; si != nil {
					displaySrc := si.sourceName
					if displaySrc == "" {
						displaySrc = si.bindingKey
					}
					grp.System = &SourceNode{Key: si.bindingKey, Alias: displaySrc}
					if si.objectKey != "" {
						displayObj := si.objectName
						if displayObj == "" {
							displayObj = si.objectKey
						}
						grp.Object = &SourceNode{Key: si.objectKey, Alias: displayObj}
					}
					if si.schedule != "" {
						grp.Schedule = &si.schedule
					}
				}
			}
			groupMap[gk] = grp
			groupOrder = append(groupOrder, gk)
		}
		groupMap[gk].Attrs = append(groupMap[gk].Attrs, attr)
	}

	// 按 groupOrder 输出，每组内按 key 排序
	groups := make([]ProjectionCognitionGroup, 0, len(groupOrder))
	for _, gk := range groupOrder {
		grp := groupMap[gk]
		sort.Slice(grp.Attrs, func(i, j int) bool {
			return grp.Attrs[i].Attr.Key < grp.Attrs[j].Attr.Key
		})
		grp.AttrCount = len(grp.Attrs)
		groups = append(groups, *grp)
	}
	return groups
}

func buildProjAttr(
	key string, prop schema.PropertyDef,
	propSource map[string]*propSrcInfo,
	identityFields []string,
) CognitionAttr {
	supplyKind := effectiveSupplyKind(prop.Supply.Kind)
	alias := cognitionLabel(prop, key)
	desc := cognitionDescription(prop)
	level := "instance"
	if prop.Scope == schema.ScopeType {
		level = "type"
	}
	aiUsage := ""
	if prop.Semantic != nil {
		aiUsage = prop.Semantic.AIUsage
	}

	attr := CognitionAttr{
		Attr:            SourceNode{Key: key, Alias: alias},
		Type:            prop.Type,
		Level:           level,
		Description:     desc,
		AIUsage:         aiUsage,
		SupplyKind:      supplyKind,
		IsIdentityField: containsStr(identityFields, key),
	}

	// source_attr
	if si := propSource[key]; si != nil {
		attr.SourceAttr = &SourceNode{Key: si.fieldKey, Alias: alias}
	}

	// aliases: 从 Semantic.Aliases 取
	if prop.Semantic != nil && len(prop.Semantic.Aliases) > 0 {
		attr.Aliases = prop.Semantic.Aliases
	}

	// expert block
	if supplyKind == schema.SupplyExpert {
		attr.Expert = buildExpertBlock(prop.Supply.Descriptor)
	}

	return attr
}

func buildProjectionRelations(relations []schema.RelationDef, entityType string) []ProjectionRelation {
	items := make([]ProjectionRelation, 0)
	for _, r := range relations {
		if r.SourceEntity != entityType && r.TargetEntity != entityType {
			continue
		}
		dir := "outgoing"
		if r.TargetEntity == entityType && r.SourceEntity != entityType {
			dir = "incoming"
		}
		items = append(items, ProjectionRelation{
			Direction:    dir,
			Name:         firstNonEmpty(r.Alias, r.Type),
			SourceEntity: r.SourceEntity,
			TargetEntity: r.TargetEntity,
			Cardinality:  r.Cardinality,
			Description:  r.Description,
		})
	}
	return items
}

func buildProjectionRules(logics []schema.LogicDef, entityType string) []ProjectionRule {
	items := make([]ProjectionRule, 0)
	for _, l := range logics {
		if l.AppliesTo != entityType {
			continue
		}
		items = append(items, ProjectionRule{
			ID:          l.ID,
			Intent:      l.Intent,
			Description: l.Description,
			Resolution:  l.Resolution.Kind,
		})
	}
	return items
}

func buildProjectionIntentHints(et schema.EntityTypeDef, model *schema.OntologyModel) ProjectionIntentHints {
	aliases := []string{}
	if et.Alias != "" {
		aliases = append(aliases, et.Alias)
	}
	templateCount := 0
	for _, l := range model.Logic {
		if l.AppliesTo == et.Alias || l.AppliesTo == "" {
			templateCount++
		}
	}
	return ProjectionIntentHints{
		EntityAliases: aliases,
		TemplateCount: templateCount,
	}
}

// projScheduleFromBinding 从 binding descriptor 或 provider_type 推导同步频率描述。
func projScheduleFromBinding(descriptor map[string]string, providerType string) string {
	if s := descriptor["schedule"]; s != "" {
		return s
	}
	if providerType == schema.ProviderSystem {
		return "每日增量"
	}
	if providerType == schema.ProviderExpert {
		return "按需"
	}
	return ""
}
