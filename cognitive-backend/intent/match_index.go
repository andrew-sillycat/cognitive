package intent

import (
	"context"
	"fmt"
	"log"
	"regexp"
	"strings"

	"dintal.io/ontology/registry"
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

// LoadEntityInstances 把 Registry 中已有实体的 display name → (entity_type, id) 映射写入 idx.EntityNames，
// 让 RuleMatch 能在用户提到具体实例名时识别出 (Type, ID)，进而被 AskService 反向索引到 qa_entity_index。
//
// 拉所有 quality_state（包括 unverified / conflict）：用户可能问到任意状态的实例。
// 同名实例最后一条赢：当前 demo 阶段够用，未来如有需要再升级为 name → []record。
// pageSize 控制每个 EntityType 单页大小，<= 0 取默认 500；总条数无硬上限。
//
// 单个 EntityType 拉失败只记 warning，不中断；返回最后一个错误供 caller 决定是否提级。
func LoadEntityInstances(ctx context.Context, idx *MatchIndex, model *schema.OntologyModel, store registry.RegistryStore, tenantID string, pageSize int) error {
	if idx == nil || model == nil || store == nil {
		return fmt.Errorf("LoadEntityInstances: idx/model/store cannot be nil")
	}
	if pageSize <= 0 {
		pageSize = 500
	}
	var lastErr error
	for typeName := range model.EntityTypes {
		offset := 0
		for {
			entities, err := store.Query(ctx, registry.EntityFilter{
				EntityType: typeName,
				TenantID:   tenantID,
				Limit:      pageSize,
				Offset:     offset,
			})
			if err != nil {
				log.Printf("LoadEntityInstances: query %s offset=%d: %v", typeName, offset, err)
				lastErr = err
				break
			}
			for _, e := range entities {
				name := pickEntityDisplayName(e)
				if name == "" {
					continue
				}
				idx.EntityNames[name] = map[string]any{
					"entity_type": e.EntityType,
					"id":          e.ID,
				}
			}
			if len(entities) < pageSize {
				break
			}
			offset += pageSize
		}
	}
	return lastErr
}

// pickEntityDisplayName 选择最适合作为关键词匹配的可读名：
//   1. props.name —— 业务可读名，最优
//   2. identity_fields.code / identity_fields.name —— 业务编码或别名，次之
//   3. Entity.ID —— 兜底，确保至少能写入索引
func pickEntityDisplayName(e *registry.Entity) string {
	if e == nil {
		return ""
	}
	if v, ok := e.Props["name"].(string); ok && v != "" {
		return v
	}
	if v, ok := e.IdentityFields["name"].(string); ok && v != "" {
		return v
	}
	if v, ok := e.IdentityFields["code"].(string); ok && v != "" {
		return v
	}
	return e.ID
}
