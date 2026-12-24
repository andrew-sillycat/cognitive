package copilot

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// Only project displayable schema fields. The model never receives source
// mappings, credentials, executable definitions, instance rows or drafts.
func describe(m *schema.OntologyModel, ref *Reference) (string, error) {
	if m == nil {
		if ref != nil {
			return "", ErrUnknownRef
		}
		return "", nil
	}
	rows := []string{fmt.Sprintf("生效本体 %s · %s", m.Domain, m.Version)}
	switch {
	case ref == nil:
		names := slices.Sorted(maps.Keys(m.EntityTypes))
		for i, id := range names {
			names[i] = label(id, m.EntityTypes[id].Alias)
		}
		links := make([]string, 0, len(m.Relations))
		for _, rel := range m.Relations {
			links = append(links, label(rel.Type, rel.Alias))
		}
		slices.Sort(links)
		rows = append(rows, fmt.Sprintf("实体类型 %d 种　%s", len(names), examples(names)), fmt.Sprintf("关系类型 %d 种　%s", len(links), examples(links)))
	case ref.Kind == "entity":
		entity, ok := m.EntityTypes[ref.ID]
		if !ok {
			return "", ErrUnknownRef
		}
		rows = append(rows, "实体 "+label(ref.ID, entity.Alias))
		if entity.Description != "" {
			rows = append(rows, clip(entity.Description, 500))
		}
		if len(entity.IdentityFields) > 0 {
			rows = append(rows, "标识字段　"+strings.Join(entity.IdentityFields, "、"))
		}
		if entity.PrimaryDisplay != "" {
			rows = append(rows, "标题属性　"+entity.PrimaryDisplay)
		}
		props := map[string]schema.PropertyDef{}
		maps.Copy(props, entity.Features)
		maps.Copy(props, entity.Properties)
		fields := slices.Sorted(maps.Keys(props))
		for i, id := range fields {
			p := props[id]
			fields[i] = field(id, p.Type, p.Required)
		}
		rows = append(rows, fmt.Sprintf("字段 %d 个　%s", len(fields), examples(fields)))
		var links []string
		for _, r := range m.Relations {
			if r.SourceEntity == ref.ID || r.TargetEntity == ref.ID || slices.Contains(r.SourceTypes, ref.ID) || slices.Contains(r.TargetTypes, ref.ID) {
				links = append(links, relation(r))
			}
		}
		if len(links) > 0 {
			slices.Sort(links)
			rows = append(rows, "直接关联　"+examples(links))
		}
	case ref.Kind == "relation":
		match := func(r schema.RelationDef) bool { return r.Type == ref.ID }
		i := slices.IndexFunc(m.Relations, match)
		if i < 0 {
			return "", ErrUnknownRef
		}
		if slices.ContainsFunc(m.Relations[i+1:], match) {
			return "", ErrAmbiguousRef
		}
		r := m.Relations[i]
		rows = append(rows, "关系 "+relation(r))
		if r.Description != "" {
			rows = append(rows, clip(r.Description, 500))
		}
		var fields []string
		for _, p := range r.Properties {
			fields = append(fields, field(p.Name, p.Type, p.Required))
		}
		rows = append(rows, fmt.Sprintf("关系字段 %d 个　%s", len(fields), examples(fields)))
	default:
		return "", ErrUnknownRef
	}
	return clip(strings.Join(rows, "\n"), 3500), nil
}

func examples(values []string) string {
	const limit = 20
	if len(values) > limit {
		return strings.Join(values[:limit], "、") + " 等（仅列前 20 项）"
	}
	return strings.Join(values, "、")
}

func label(id, alias string) string {
	if alias == "" || id == alias {
		return id
	}
	return alias + "（" + id + "）"
}

func field(name, kind string, required bool) string {
	if required {
		kind += " · 必填"
	}
	return name + "（" + kind + "）"
}

func relation(r schema.RelationDef) string {
	from, to := r.SourceEntity, r.TargetEntity
	if len(r.SourceTypes) > 0 {
		from = strings.Join(r.SourceTypes, " / ")
	}
	if len(r.TargetTypes) > 0 {
		to = strings.Join(r.TargetTypes, " / ")
	}
	return strings.TrimSpace(label(r.Type, r.Alias) + "　" + from + " → " + to + " " + r.Cardinality)
}

func offlineAnswer(req Request, facts string) (string, string) {
	const guide = "模型未启用。可在本体管理中查看实体、属性与关系。新增时先定义实体标识和字段，再指定关系两端及基数。修改前核对当前版本，删除前检查依赖。助手只读，不会代为保存或删除。"
	if req.Context == nil && (strings.Contains(req.Message, "如何") || strings.Contains(req.Message, "怎么") || facts == "") {
		return guide, "help"
	}
	return "模型未启用，以下内容由服务端直接读取。\n" + facts, "ontology"
}
