package intent

import "strings"

// RuleMatch L1 规则匹配：纯内存 map 查找，<10ms
func RuleMatch(query string, idx *MatchIndex) *Intent {
	intent := &Intent{
		Constraints: make(map[string]any),
		Trace:       []string{"L1:rule_match"},
	}

	// 1. 匹配操作词
	for kw, op := range idx.OperationKeys {
		if strings.Contains(query, kw) {
			intent.Operation = op
			intent.Trace = append(intent.Trace, "op:"+kw+"→"+op)
			break
		}
	}

	// 2. 匹配实体关键词
	for kw, entityType := range idx.EntityKeywords {
		if strings.Contains(query, kw) {
			intent.Entities = append(intent.Entities, EntityRef{
				Type:       entityType,
				Name:       kw,
				Confidence: 0.9,
			})
			intent.Trace = append(intent.Trace, "entity:"+kw+"→"+entityType)
			break
		}
	}

	// 3. 匹配实体实例名
	for name, data := range idx.EntityNames {
		if strings.Contains(query, name) {
			eType, _ := data["entity_type"].(string)
			eID, _ := data["id"].(string)
			intent.Entities = append(intent.Entities, EntityRef{
				Type:       eType,
				ID:         eID,
				Name:       name,
				Confidence: 1.0,
			})
			intent.Trace = append(intent.Trace, "instance:"+name)
			break
		}
	}

	// 4. 匹配属性关键词
	for kw, props := range idx.PropertyKeywords {
		if strings.Contains(query, kw) {
			intent.Properties = append(intent.Properties, props...)
			intent.Trace = append(intent.Trace, "prop:"+kw)
		}
	}

	// 4.5 匹配关系关键词
	for kw, relType := range idx.RelationKeywords {
		if strings.Contains(query, kw) {
			intent.Relation = relType
			intent.Trace = append(intent.Trace, "rel:"+kw+"→"+relType)
			break
		}
	}

	// 5. 匹配约束模式
	for _, pat := range idx.ConstraintPats {
		if m := pat.FindStringSubmatch(query); m != nil {
			intent.Constraints[pat.String()] = m[1:]
			intent.Trace = append(intent.Trace, "constraint:"+pat.String())
		}
	}

	// 6. 匹配能力
	for kw, capID := range idx.CapabilityKeys {
		if strings.Contains(query, kw) {
			intent.CapabilityID = capID
			intent.Trace = append(intent.Trace, "cap:"+kw+"→"+capID)
			break
		}
	}

	// 计算置信度
	if len(intent.Entities) > 0 && intent.Operation != "" {
		intent.Confidence = 0.8
		intent.ResolvedBy = "rule"
	} else if len(intent.Entities) > 0 || intent.Operation != "" || intent.Relation != "" {
		intent.Confidence = 0.4
		intent.ResolvedBy = "rule"
	}

	if intent.Confidence == 0 {
		return nil
	}
	return intent
}
