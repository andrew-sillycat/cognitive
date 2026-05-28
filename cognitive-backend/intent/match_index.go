package intent

import (
	"regexp"
	"strings"

	"dintal.io/ontology/schema"
)

// MatchIndex 从本体编译的查找索引，纯内存，微秒级查找
type MatchIndex struct {
	EntityNames      map[string]map[string]any // name → entity instance data
	EntityKeywords   map[string]string         // keyword → entity type name
	PropertyKeywords map[string][]string       // keyword → property names
	RelationKeywords map[string]string         // keyword → relation type
	CapabilityKeys   map[string]string         // keyword → capability id
	OperationKeys    map[string]string         // keyword → operation
	ConstraintPats   []*regexp.Regexp
}

var defaultOperationKeys = map[string]string{
	"对比": "compare", "比较": "compare", "vs": "compare",
	"有哪些": "list", "列出": "list",
	"推荐": "filter", "筛选": "filter",
	"竞品": "traverse", "关系": "traverse",
}

var defaultConstraintPats = []*regexp.Regexp{
	regexp.MustCompile(`(\d+)\s*万(?:以内|左右|以下)`),
	regexp.MustCompile(`(\d+)\s*[~\-到]\s*(\d+)\s*万`),
	regexp.MustCompile(`(20[12]\d)\s*年`),
}

// BuildMatchIndex 从本体模型编译匹配索引
func BuildMatchIndex(model *schema.OntologyModel) *MatchIndex {
	idx := &MatchIndex{
		EntityNames:      make(map[string]map[string]any),
		EntityKeywords:   make(map[string]string),
		PropertyKeywords: make(map[string][]string),
		RelationKeywords: make(map[string]string),
		CapabilityKeys:   make(map[string]string),
		OperationKeys:    copyMap(defaultOperationKeys),
		ConstraintPats:   defaultConstraintPats,
	}

	// 从 model IntentHints 加载操作词（覆盖默认）
	if model.IntentHints != nil {
		for kw, op := range model.IntentHints.OperationKeys {
			idx.OperationKeys[kw] = op
		}
		if len(model.IntentHints.ConstraintPats) > 0 {
			idx.ConstraintPats = nil
			for _, pat := range model.IntentHints.ConstraintPats {
				if re, err := regexp.Compile(pat); err == nil {
					idx.ConstraintPats = append(idx.ConstraintPats, re)
				}
			}
		}
	}

	for name, td := range model.EntityTypes {
		idx.EntityKeywords[name] = name
		if td.Description != "" {
			for _, w := range extractKeywords(td.Description) {
				idx.EntityKeywords[w] = name
			}
		}
		for pname, pdef := range td.Properties {
			idx.PropertyKeywords[pname] = append(idx.PropertyKeywords[pname], pname)
			if pdef.Description != "" {
				for _, w := range extractKeywords(pdef.Description) {
					idx.PropertyKeywords[w] = append(idx.PropertyKeywords[w], pname)
				}
			}
		}
	}

	for _, rel := range model.Relations {
		idx.RelationKeywords[rel.Type] = rel.Type
		if rel.Alias != "" {
			idx.RelationKeywords[rel.Alias] = rel.Type
		}
	}

	for _, cap := range model.Capabilities {
		idx.CapabilityKeys[cap.Name] = cap.ID
		if cap.Alias != "" {
			idx.CapabilityKeys[cap.Alias] = cap.ID
		}
	}

	return idx
}

func extractKeywords(text string) []string {
	text = strings.NewReplacer("（", " ", "）", " ", "(", " ", ")", " ", "、", " ", "/", " ").Replace(text)
	var out []string
	for _, w := range strings.Fields(text) {
		if len([]rune(w)) >= 2 {
			out = append(out, w)
		}
	}
	return out
}

func copyMap(src map[string]string) map[string]string {
	m := make(map[string]string, len(src))
	for k, v := range src {
		m[k] = v
	}
	return m
}
