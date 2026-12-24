package intent

import (
	"context"
	"log"
	"sort"
	"strings"
	"sync"

	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	ahocorasick "github.com/cloudflare/ahocorasick"
)

// TermKind 同义词条目类型
type TermKind string

const (
	TermEntity     TermKind = "entity"
	TermInstance   TermKind = "instance"
	TermProperty   TermKind = "property"
	TermRelation   TermKind = "relation"
	TermOperation  TermKind = "operation"
	TermCapability TermKind = "capability"
	TermMeta       TermKind = "meta" // 系统元本体概念（实体类型列表、关系列表等）
)

// TermEntry 同义词索引中的一条记录
type TermEntry struct {
	Kind        TermKind // 命中类型
	CanonicalID string   // 本体标准标识（entity type name / property key / relation type）
	EntityType  string   // 所属实体类型（Property/Instance 时用）
	Priority    int      // 同形异义消歧（高优先）
}

// MatchHit AC 扫描后的单条命中
type MatchHit struct {
	Surface string    // 命中的原文 span
	Start   int       // span 在 query 中的起始 byte offset
	End     int       // span 在 query 中的结束 byte offset（exclusive）
	Entry   TermEntry // 消歧后最高优先级条目
}

// SynonymIndex L0 精确匹配层 — AC 多模自动机 + HashMap
type SynonymIndex struct {
	mu       sync.RWMutex
	terms    map[string][]TermEntry // surface form (lowercase) → entries
	patterns []string               // 与 AC matcher 的 pattern index 对齐
	matcher  *ahocorasick.Matcher
	dirty    bool
}

// NewSynonymIndex 创建空索引
func NewSynonymIndex() *SynonymIndex {
	return &SynonymIndex{
		terms: make(map[string][]TermEntry),
		dirty: true,
	}
}

// Add 注册一条同义词
func (si *SynonymIndex) Add(surface string, entry TermEntry) {
	key := strings.ToLower(strings.TrimSpace(surface))
	if key == "" {
		return
	}
	si.mu.Lock()
	defer si.mu.Unlock()
	si.terms[key] = append(si.terms[key], entry)
	si.dirty = true
}

// Remove 移除指定 surface 的所有条目
func (si *SynonymIndex) Remove(surface string) {
	key := strings.ToLower(strings.TrimSpace(surface))
	si.mu.Lock()
	defer si.mu.Unlock()
	delete(si.terms, key)
	si.dirty = true
}

// CompileIfDirty 重编译 AC 自动机（terms 有变更时调用）
func (si *SynonymIndex) CompileIfDirty() {
	si.mu.Lock()
	defer si.mu.Unlock()
	if !si.dirty {
		return
	}
	si.compile()
}

func (si *SynonymIndex) compile() {
	patterns := make([]string, 0, len(si.terms))
	for surface := range si.terms {
		patterns = append(patterns, surface)
	}
	si.patterns = patterns
	si.matcher = ahocorasick.NewStringMatcher(patterns)
	si.dirty = false
}

// Match 扫描 query，返回所有命中（最长优先 + 优先级消歧）
func (si *SynonymIndex) Match(query string) []MatchHit {
	si.mu.RLock()
	defer si.mu.RUnlock()
	if si.matcher == nil || len(si.patterns) == 0 {
		return nil
	}

	lowerQuery := strings.ToLower(query)
	hits := si.matcher.Match([]byte(lowerQuery))

	// hits 是 pattern index 列表，需要找到每个 pattern 在 query 中的位置
	type rawHit struct {
		surface string
		start   int
		end     int
		entry   TermEntry
	}

	var raw []rawHit
	for _, idx := range hits {
		surface := si.patterns[idx]
		// 找该 pattern 在 query 中所有出现位置
		offset := 0
		for {
			pos := strings.Index(lowerQuery[offset:], surface)
			if pos == -1 {
				break
			}
			start := offset + pos
			end := start + len(surface)
			// 取优先级最高的 entry
			entries := si.terms[surface]
			best := entries[0]
			for _, e := range entries[1:] {
				if e.Priority > best.Priority {
					best = e
				}
			}
			raw = append(raw, rawHit{surface: surface, start: start, end: end, entry: best})
			offset = start + 1
		}
	}

	if len(raw) == 0 {
		return nil
	}

	// 按 span 长度降序排序（最长优先）
	sort.Slice(raw, func(i, j int) bool {
		li := raw[i].end - raw[i].start
		lj := raw[j].end - raw[j].start
		if li != lj {
			return li > lj
		}
		return raw[i].start < raw[j].start
	})

	// 去除被更长 span 完全覆盖的短 span
	var result []MatchHit
	taken := make([]bool, len(lowerQuery))
	for _, h := range raw {
		overlap := false
		for i := h.start; i < h.end; i++ {
			if taken[i] {
				overlap = true
				break
			}
		}
		if overlap {
			continue
		}
		for i := h.start; i < h.end; i++ {
			taken[i] = true
		}
		result = append(result, MatchHit{
			Surface: h.surface,
			Start:   h.start,
			End:     h.end,
			Entry:   h.entry,
		})
	}

	// 按出现位置排序
	sort.Slice(result, func(i, j int) bool {
		return result[i].Start < result[j].Start
	})
	return result
}

// Size 返回当前索引条目数
func (si *SynonymIndex) Size() int {
	si.mu.RLock()
	defer si.mu.RUnlock()
	return len(si.terms)
}

// BuildFromModel 从本体模型全量构建索引
func BuildSynonymIndex(model *schema.OntologyModel) *SynonymIndex {
	si := NewSynonymIndex()
	if model == nil {
		return si
	}

	for name, td := range model.EntityTypes {
		// 实体：name + Alias + Semantic.Aliases（通过 PropertyDef 上的）
		si.addEntity(name, td)

		// 属性
		for pname, prop := range td.Properties {
			si.addProperty(name, pname, prop)
		}
	}

	// 关系
	for _, rel := range model.Relations {
		si.addRelation(rel)
	}

	// 能力
	for _, cap := range model.LegacyScenarioPolicies {
		si.addCapability(cap)
	}

	// 操作词 + 元本体术语 — 完全从 model pack IntentHints 加载，禁止硬编码
	if model.IntentHints != nil {
		for kw, op := range model.IntentHints.OperationKeys {
			si.Add(kw, TermEntry{Kind: TermOperation, CanonicalID: op, Priority: 5})
		}
		for _, meta := range model.IntentHints.SysMetaGlossary {
			for _, alias := range meta.Aliases {
				si.Add(alias, TermEntry{Kind: TermMeta, CanonicalID: meta.Concept, EntityType: meta.Route, Priority: 2})
			}
		}
	}

	si.mu.Lock()
	si.compile()
	si.mu.Unlock()
	return si
}

func (si *SynonymIndex) addEntity(name string, td schema.EntityTypeDef) {
	entry := TermEntry{Kind: TermEntity, CanonicalID: name, Priority: 10}
	si.Add(name, entry)
	if td.Alias != "" {
		si.Add(td.Alias, entry)
	}
}

func (si *SynonymIndex) addProperty(entityType, pname string, prop schema.PropertyDef) {
	entry := TermEntry{Kind: TermProperty, CanonicalID: pname, EntityType: entityType, Priority: 8}
	si.Add(pname, entry)
	if prop.DisplayLabel != "" {
		si.Add(prop.DisplayLabel, entry)
	}
	if prop.Semantic != nil {
		if prop.Semantic.Alias != "" {
			si.Add(prop.Semantic.Alias, entry)
		}
		for _, syn := range prop.Semantic.Aliases {
			si.Add(syn, entry)
		}
	}
}

func (si *SynonymIndex) addRelation(rel schema.RelationDef) {
	entry := TermEntry{Kind: TermRelation, CanonicalID: rel.Type, Priority: 8}
	si.Add(rel.Type, entry)
	if rel.Alias != "" {
		si.Add(rel.Alias, entry)
	}
}

func (si *SynonymIndex) addCapability(cap schema.LegacyScenarioPolicyDef) {
	entry := TermEntry{Kind: TermCapability, CanonicalID: cap.ID, Priority: 6}
	si.Add(cap.Name, entry)
	if cap.Alias != "" {
		si.Add(cap.Alias, entry)
	}
}

// AddSkillTriggers 将业务能力（SkillPack）的 triggers 注入同义词索引。
// skillID 作为 CanonicalID，每个 trigger 作为一条 TermCapability 条目。
func (si *SynonymIndex) AddSkillTriggers(skillID string, triggers []string) {
	entry := TermEntry{Kind: TermCapability, CanonicalID: skillID, Priority: 7}
	for _, trigger := range triggers {
		si.Add(trigger, entry)
	}
}

// LoadInstances 从 Registry 加载实体实例名到索引，让 L0 能识别具体实例。
// 单个 EntityType 拉失败只记 warning，不中断。完成后需调用 CompileIfDirty。
func (si *SynonymIndex) LoadInstances(ctx context.Context, model *schema.OntologyModel, store registry.RegistryStore, tenantID string, pageSize int) error {
	if model == nil || store == nil {
		return nil
	}
	if pageSize <= 0 {
		pageSize = 500
	}
	var lastErr error
	for typeName, typeDef := range model.EntityTypes {
		offset := 0
		for {
			entities, err := store.Query(ctx, registry.EntityFilter{
				EntityType: typeName,
				TenantID:   tenantID,
				Limit:      pageSize,
				Offset:     offset,
			})
			if err != nil {
				log.Printf("SynonymIndex.LoadInstances: query %s offset=%d: %v", typeName, offset, err)
				lastErr = err
				break
			}
			for _, e := range entities {
				name := pickInstanceName(e, typeDef.PrimaryDisplay)
				if name == "" {
					continue
				}
				si.Add(name, TermEntry{
					Kind:        TermInstance,
					CanonicalID: e.ID,
					EntityType:  e.EntityType,
					Priority:    12, // 实例名优先级最高
				})
			}
			if len(entities) < pageSize {
				break
			}
			offset += pageSize
		}
	}
	return lastErr
}

// pickInstanceName 选取实例可读名。优先用 primary_display 声明的字段。
func pickInstanceName(e *registry.Entity, primaryDisplay string) string {
	if e == nil {
		return ""
	}
	// 优先用本体声明的 primary_display 字段
	if primaryDisplay != "" {
		if v, ok := e.Props[primaryDisplay].(string); ok && v != "" {
			return v
		}
	}
	// fallback: 常见字段名
	for _, key := range []string{"name", "UNIT_NAME", "TASK_NAME", "ITEM_NAME", "title", "名称"} {
		if v, ok := e.Props[key].(string); ok && v != "" {
			return v
		}
	}
	if v, ok := e.IdentityFields["name"].(string); ok && v != "" {
		return v
	}
	return ""
}
