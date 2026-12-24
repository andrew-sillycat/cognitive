package ontologydesign

import (
	"slices"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// Apply the extended relation fields as a patch over the original definition.
// In particular, the client cannot supply discovery rules, truth policy or
// projections, and old clients cannot accidentally erase these contracts.
func (d *draft) editRelation(c Change, prev schema.RelationDef, r *schema.RelationDef) error {
	m := d.model
	assign := func(dst *string, value *string) {
		if value != nil {
			*dst = strings.TrimSpace(*value)
		}
	}
	assign(&r.Direction, c.Direction)
	assign(&r.ForwardLabel, c.ForwardLabel)
	assign(&r.ReverseLabel, c.ReverseLabel)
	if err := schema.ValidateRelationDefinition(*r); err != nil {
		return invalid("%v", err)
	}
	assign(&r.ForwardAPI, c.ForwardAPI)
	assign(&r.ReverseAPI, c.ReverseAPI)
	if !validText(r.ForwardLabel, "") || !validText(r.ReverseLabel, "") {
		return invalid("关系双向名称过长或包含非法字符")
	}
	if r.ForwardAPI != "" && r.ForwardAPI == r.ReverseAPI {
		return invalid("正向和反向 API 标识不能相同")
	}
	for _, end := range []struct{ owner, api string }{{r.SourceEntity, r.ForwardAPI}, {r.TargetEntity, r.ReverseAPI}} {
		if end.api == "" {
			continue
		}
		if !identifier.MatchString(end.api) {
			return invalid("关系 API 标识无效")
		}
		if _, exists := m.EntityTypes[end.owner].Properties[end.api]; exists || relationAPIInUse(m, end.owner, end.api, r.Type) {
			return invalid("对象 %s 的属性或关系已使用 API 标识 %s", end.owner, end.api)
		}
	}

	if c.Timeline != nil {
		r.Timeline = *c.Timeline
	}
	if c.Mapping != nil {
		r.Mapping = c.Mapping
		// Preserve an imported discovery or derivation contract when an
		// editor submits its default mode along with a name change.
		if prev.Mapping == nil && (prev.Discovery.Mode != "" || prev.Discovery.Rule != "" || prev.Derivation.Mode != "") &&
			*c.Mapping == (schema.RelationMappingDef{Mode: "direct"}) {
			r.Mapping = nil
		}
	}
	if c.Mapping != nil && c.Mapping.Mode == "unconfigured" {
		if c.Action != "update" || *c.Mapping != (schema.RelationMappingDef{Mode: "unconfigured"}) {
			return invalid("仅编辑已有关系时可清除数据来源，清除时不能携带映射参数")
		}
		r.Mapping = nil
	}
	if c.AdjudicationMode != nil {
		mode := *c.AdjudicationMode
		if mode != "unconfigured" && (m.Governance == nil || strings.TrimSpace(m.Governance.RiskTier) == "") {
			return invalid("请先在本体模型中配置治理风险等级，再指定确认机制")
		}
		switch mode {
		case "unconfigured":
			if c.Action != "update" {
				return invalid("新建关系时未指定确认机制请省略此项")
			}
			r.TruthPolicy = nil
		case schema.AdjudicationAutoIfAnchored, schema.AdjudicationHumanConfirm, schema.AdjudicationHumanOnly:
			// Only the selected mode is editable. Omitted fields preserve all
			// evidence requirements and the old policy, even for legacy clients.
			if prev.TruthPolicy == nil || prev.TruthPolicy.AdjudicationMode != mode {
				r.TruthPolicy = &schema.TruthPolicyDef{AdjudicationMode: mode}
			}
		default:
			return invalid("确认机制无效")
		}
	}
	if c.RelationProperties != nil {
		r.Properties = nil
		for _, p := range c.RelationProperties {
			// Some older editors only understand enum choices on type=enum.
			// Do not silently drop choice lists or struct bindings on a rename
			// of the relation or a change to a different property.
			for _, old := range prev.Properties {
				if p.Name == old.Name && p.Type == old.Type {
					if p.Enum == nil {
						p.Enum = old.Enum
					}
					if p.StructRef == "" && schema.IsStructTypeRef(p.Type) {
						p.StructRef = old.StructRef
					}
					break
				}
			}
			r.Properties = append(r.Properties, schema.RelationPropDef(p))
		}
	}
	if c.IdentityProps != nil {
		r.IdentityProps = append([]string(nil), c.IdentityProps...)
	}

	topologyChanged := r.SourceEntity != prev.SourceEntity || r.TargetEntity != prev.TargetEntity ||
		r.Direction != prev.Direction || schema.RelationCardinalityCode(r.Cardinality) != schema.RelationCardinalityCode(prev.Cardinality)
	mappingChanged := !sameDefinition(prev.Mapping, r.Mapping)
	if topologyChanged || mappingChanged {
		if err := validateMapping(m, *r); err != nil {
			return err
		}
	}
	propertiesChanged := !slices.EqualFunc(prev.Properties, r.Properties, sameRelationProperty) || !slices.Equal(prev.IdentityProps, r.IdentityProps)
	if propertiesChanged {
		if err := validateRelationProperties(m, prev, *r); err != nil {
			return err
		}
	}
	for _, p := range r.Properties {
		if !validText("", p.Description) {
			return invalid("关系属性 %s 的说明过长或包含非法字符", p.Name)
		}
	}
	apiChanged := prev.ForwardAPI != r.ForwardAPI || prev.ReverseAPI != r.ReverseAPI
	policyChanged := !sameDefinition(prev.TruthPolicy, r.TruthPolicy)
	if c.Action == "create" && c.AdjudicationMode != nil && m.IsHumanOnlyRelation(c.Key) && *c.AdjudicationMode != schema.AdjudicationHumanOnly {
		return invalid("该关系仅可由人工认定")
	}
	if c.Action == "update" && (policyChanged || topologyChanged || mappingChanged || propertiesChanged || apiChanged || prev.Timeline != r.Timeline) {
		return d.checkRelationStructure(c)
	}
	return nil
}

func relationAPIInUse(m *schema.OntologyModel, owner, api, except string) bool {
	for _, r := range m.Relations {
		if r.Type != except && (r.SourceEntity == owner && r.ForwardAPI == api || r.TargetEntity == owner && r.ReverseAPI == api) {
			return true
		}
	}
	return false
}

func scalarType(typ string) bool {
	switch typ {
	case "string", "text", "integer", "int", "int64", "long", "float", "double", "number",
		"decimal", "money_fen", "rate_bps", "boolean", "bool", "date", "datetime", "timestamp", "enum":
		return true
	}
	return false
}

func sameRelationProperty(a, b schema.RelationPropDef) bool {
	return a.Name == b.Name && a.Type == b.Type && a.StructRef == b.StructRef && a.Required == b.Required && slices.Equal(a.Enum, b.Enum)
}

func validateRelationProperties(m *schema.OntologyModel, prev, r schema.RelationDef) error {
	if err := schema.ValidateRelationProperties(r.Type, r.Properties, m.Governance); err != nil {
		return invalid("关系属性不符合模型限制，%v", err)
	}
	props := make(map[string]schema.RelationPropDef, len(r.Properties))
	for _, p := range r.Properties {
		props[p.Name] = p
		// Some packs put enum choices on an ordinary string. Keep such
		// declarations as-is while adding another property.
		if slices.ContainsFunc(prev.Properties, func(old schema.RelationPropDef) bool { return sameRelationProperty(old, p) }) {
			continue
		}
		if !identifier.MatchString(p.Name) {
			return invalid("关系属性标识 %q 无效", p.Name)
		}
		if err := checkPropertyType(m, p.Type, p.StructRef); err != nil {
			return err
		}
		if (p.Type == "enum") != (len(p.Enum) > 0) {
			return invalid("仅枚举属性需要填写非空选项，请检查 %s", p.Name)
		}
		seen := map[string]bool{}
		for _, value := range p.Enum {
			key := strings.TrimSpace(value)
			if key == "" || !validText(value, "") || seen[key] {
				return invalid("关系属性 %s 的枚举选项无效或重复", p.Name)
			}
			seen[key] = true
		}
	}
	for _, name := range r.IdentityProps {
		p, ok := props[name]
		if !ok || !p.Required || !scalarType(p.Type) {
			return invalid("关系区分属性 %q 须为已声明且不重复的必填标量", name)
		}
		delete(props, name)
	}
	return nil
}
