package glossary

import (
	"context"
	"dintal.io/harvest/foundry/snapshot"
	"fmt"
	"sort"
)

// VocabularyService 术语子页服务层 — 提供词汇表 summary、只读术语（alias/sys_meta/operation）。
//
// 持有 snapshot.Provider（而非裸 model 指针），换包后 CurrentModel() 即见新模型 ——
// 与认知全域热换机制一致（见 LiveSnapshot）。
type VocabularyService struct {
	snapshot    snapshot.Provider
	termStore   TermStore
	domainStore BusinessDomainStore
	polisher    ChatPolisher
}

// TermStore 业务词汇持久化接口
type TermStore interface {
	Count(ctx context.Context) (int, error)
	List(ctx context.Context, filter TermFilter) ([]GlossaryTerm, error)
	Create(ctx context.Context, t *GlossaryTerm) error
	Update(ctx context.Context, t *GlossaryTerm) error
}

// BusinessDomainStore 业务领域持久化接口
type BusinessDomainStore interface {
	Count(ctx context.Context) (int, error)
	List(ctx context.Context) ([]BusinessDomain, error)
	Create(ctx context.Context, d *BusinessDomain) error
}

// NewVocabularyService 构造术语服务。首参为 snapshot.Provider（生产传 *LiveSnapshot），
// 换包后 CurrentModel() 即见新模型 —— 不再持有裸 model 指针，避免换包后术语页陈旧。
func NewVocabularyService(snap snapshot.Provider, ts TermStore, ds BusinessDomainStore, polisher ChatPolisher) *VocabularyService {
	return &VocabularyService{snapshot: snap, termStore: ts, domainStore: ds, polisher: polisher}
}

// --- Summary ---

type VocabularySummaryItem struct {
	Kind  string `json:"kind"`
	Count int    `json:"count"`
}

type VocabularySummaryResponse struct {
	Items []VocabularySummaryItem `json:"items"`
}

func (s *VocabularyService) GetSummary(ctx context.Context) (*VocabularySummaryResponse, error) {
	glossaryCount := 0
	if s.termStore != nil {
		c, _ := s.termStore.Count(ctx)
		glossaryCount = c
	}
	domainCount := 0
	if s.domainStore != nil {
		c, _ := s.domainStore.Count(ctx)
		domainCount = c
	}
	aliasCount := s.countAliases()
	sysMetaCount := 0
	opCount := 0
	if m := s.snapshot.CurrentModel(); m != nil && m.IntentHints != nil {
		sysMetaCount = len(m.IntentHints.SysMetaGlossary)
		opCount = len(m.IntentHints.OperationKeys)
	}
	return &VocabularySummaryResponse{Items: []VocabularySummaryItem{
		{Kind: "glossary", Count: glossaryCount},
		{Kind: "domain", Count: domainCount},
		{Kind: "alias", Count: aliasCount},
		{Kind: "sys_meta", Count: sysMetaCount},
		{Kind: "operation", Count: opCount},
	}}, nil
}

func (s *VocabularyService) countAliases() int {
	m := s.snapshot.CurrentModel()
	if m == nil {
		return 0
	}
	count := 0
	for _, td := range m.EntityTypes {
		for pname, prop := range td.Properties {
			if prop.DisplayLabel != "" && prop.DisplayLabel != pname {
				count++
			} else if prop.Semantic != nil && len(prop.Semantic.Aliases) > 0 {
				count++
			}
		}
	}
	return count
}

// --- Vocabulary by kind ---

type VocabularyResponse struct {
	Items any `json:"items"`
}

// DomainModelAliasEntity 属性别名 — 实体维度
type DomainModelAliasEntity struct {
	EntityTypeID  string                     `json:"entity_type_id"`
	EntityLabel   string                     `json:"entity_label"`
	EntityAliases []string                   `json:"entity_aliases,omitempty"`
	Properties    []DomainModelAliasProperty `json:"properties"`
}

// DomainModelAliasProperty 属性别名条目
type DomainModelAliasProperty struct {
	PropertyID    string   `json:"property_id"`
	PropertyLabel string   `json:"property_label"`
	Aliases       []string `json:"aliases"`
}

// SysMetaGlossaryItem 系统元词
type SysMetaGlossaryItem struct {
	Key     string   `json:"key"`
	Label   string   `json:"label"`
	Aliases []string `json:"aliases"`
}

// OperationKeyItem 操作元词
type OperationKeyItem struct {
	Key     string `json:"key"`
	Label   string `json:"label"`
	Meaning string `json:"meaning"`
}

func (s *VocabularyService) GetByKind(_ context.Context, kind string) (*VocabularyResponse, error) {
	switch kind {
	case "alias":
		return &VocabularyResponse{Items: s.buildAliases()}, nil
	case "sys_meta":
		return &VocabularyResponse{Items: s.buildSysMeta()}, nil
	case "operation":
		return &VocabularyResponse{Items: s.buildOperationKeys()}, nil
	default:
		return &VocabularyResponse{Items: []any{}}, nil
	}
}

func (s *VocabularyService) buildAliases() []DomainModelAliasEntity {
	m := s.snapshot.CurrentModel()
	if m == nil {
		return nil
	}
	var result []DomainModelAliasEntity
	for name, td := range m.EntityTypes {
		label := td.Alias
		if label == "" {
			label = name
		}
		// 实体自身的别名
		var entityAliases []string
		if td.Alias != "" && td.Alias != name {
			entityAliases = append(entityAliases, td.Alias)
		}

		var props []DomainModelAliasProperty
		for pname, prop := range td.Properties {
			// 收集属性别名：display_label + semantic.aliases
			var aliases []string
			if prop.DisplayLabel != "" && prop.DisplayLabel != pname {
				aliases = append(aliases, prop.DisplayLabel)
			}
			if prop.Semantic != nil {
				if prop.Semantic.Alias != "" && prop.Semantic.Alias != pname && prop.Semantic.Alias != prop.DisplayLabel {
					aliases = append(aliases, prop.Semantic.Alias)
				}
				aliases = append(aliases, prop.Semantic.Aliases...)
			}
			if len(aliases) == 0 {
				continue
			}
			plabel := prop.DisplayLabel
			if plabel == "" {
				plabel = pname
			}
			props = append(props, DomainModelAliasProperty{
				PropertyID:    pname,
				PropertyLabel: plabel,
				Aliases:       aliases,
			})
		}
		if len(props) == 0 && len(entityAliases) == 0 {
			continue
		}
		sort.Slice(props, func(i, j int) bool { return props[i].PropertyID < props[j].PropertyID })
		result = append(result, DomainModelAliasEntity{
			EntityTypeID:  name,
			EntityLabel:   label,
			EntityAliases: entityAliases,
			Properties:    props,
		})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].EntityTypeID < result[j].EntityTypeID })
	return result
}

func (s *VocabularyService) buildSysMeta() []SysMetaGlossaryItem {
	m := s.snapshot.CurrentModel()
	if m == nil || m.IntentHints == nil {
		return nil
	}
	var items []SysMetaGlossaryItem
	for _, meta := range m.IntentHints.SysMetaGlossary {
		items = append(items, SysMetaGlossaryItem{
			Key:     meta.Concept,
			Label:   meta.Concept,
			Aliases: meta.Aliases,
		})
	}
	return items
}

func (s *VocabularyService) buildOperationKeys() []OperationKeyItem {
	m := s.snapshot.CurrentModel()
	if m == nil || m.IntentHints == nil {
		return nil
	}
	// 按 operation 分组，列出所有 keywords
	grouped := map[string][]string{}
	for kw, op := range m.IntentHints.OperationKeys {
		grouped[op] = append(grouped[op], kw)
	}
	var items []OperationKeyItem
	for op, keywords := range grouped {
		sort.Strings(keywords)
		for _, kw := range keywords {
			items = append(items, OperationKeyItem{
				Key:     kw,
				Label:   op,
				Meaning: op,
			})
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Key < items[j].Key })
	return items
}

// --- Terms CRUD ---

type TermListResponse struct {
	Items []GlossaryTerm `json:"items"`
}

func (s *VocabularyService) ListTerms(ctx context.Context, status, query string) (*TermListResponse, error) {
	if s.termStore == nil {
		return &TermListResponse{Items: []GlossaryTerm{}}, nil
	}
	items, err := s.termStore.List(ctx, TermFilter{Status: status, Query: query})
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []GlossaryTerm{}
	}
	return &TermListResponse{Items: items}, nil
}

func (s *VocabularyService) CreateTerm(ctx context.Context, term, definition string, tags []string, status string) (*GlossaryTerm, error) {
	if s.termStore == nil {
		return nil, fmt.Errorf("term store not configured")
	}
	if term == "" {
		return nil, fmt.Errorf("term is required")
	}
	if status == "" {
		status = "draft"
	}
	if tags == nil {
		tags = []string{}
	}
	t := &GlossaryTerm{Term: term, Definition: definition, Tags: tags, Status: status}
	if err := s.termStore.Create(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *VocabularyService) UpdateTerm(ctx context.Context, id string, fields map[string]any) (*GlossaryTerm, error) {
	if s.termStore == nil {
		return nil, fmt.Errorf("term store not configured")
	}
	// 先查出来再 patch
	items, err := s.termStore.List(ctx, TermFilter{})
	if err != nil {
		return nil, err
	}
	var found *GlossaryTerm
	for i := range items {
		if items[i].ID == id {
			found = &items[i]
			break
		}
	}
	if found == nil {
		return nil, fmt.Errorf("term %s not found", id)
	}
	if v, ok := fields["term"].(string); ok && v != "" {
		found.Term = v
	}
	if v, ok := fields["definition"].(string); ok {
		found.Definition = v
	}
	if v, ok := fields["status"].(string); ok && v != "" {
		found.Status = v
	}
	if v, ok := fields["tags"].([]any); ok {
		tags := make([]string, 0, len(v))
		for _, t := range v {
			if s, ok := t.(string); ok {
				tags = append(tags, s)
			}
		}
		found.Tags = tags
	}
	if err := s.termStore.Update(ctx, found); err != nil {
		return nil, err
	}
	return found, nil
}

// --- Polish ---

// ChatPolisher LLM 润色接口（复用 reasoning.ChatClient）
type ChatPolisher interface {
	Chat(ctx context.Context, query string) (string, error)
}

type PolishResponse struct {
	PolishedDefinition string `json:"polished_definition"`
}

func (s *VocabularyService) PolishTerm(ctx context.Context, term, definition string) (*PolishResponse, error) {
	if s.polisher == nil {
		return &PolishResponse{PolishedDefinition: definition}, nil
	}
	prompt := fmt.Sprintf("请帮我润色以下业务术语的定义，使其更加简洁、准确、专业。只返回润色后的定义文本，不要解释。\n\n术语: %s\n原始定义: %s", term, definition)
	polished, err := s.polisher.Chat(ctx, prompt)
	if err != nil {
		return &PolishResponse{PolishedDefinition: definition}, nil
	}
	return &PolishResponse{PolishedDefinition: polished}, nil
}

// --- Domains CRUD ---

type DomainListResponse struct {
	Items []BusinessDomain `json:"items"`
}

func (s *VocabularyService) ListDomains(ctx context.Context) (*DomainListResponse, error) {
	if s.domainStore == nil {
		return &DomainListResponse{Items: []BusinessDomain{}}, nil
	}
	items, err := s.domainStore.List(ctx)
	if err != nil {
		return nil, err
	}
	// 补充 entity_type_labels
	for i := range items {
		items[i].EntityTypeLabels = s.resolveEntityLabels(items[i].EntityTypeIDs)
	}
	if items == nil {
		items = []BusinessDomain{}
	}
	return &DomainListResponse{Items: items}, nil
}

func (s *VocabularyService) CreateDomain(ctx context.Context, name, description string, entityTypeIDs []string) (*BusinessDomain, error) {
	if s.domainStore == nil {
		return nil, fmt.Errorf("domain store not configured")
	}
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if entityTypeIDs == nil {
		entityTypeIDs = []string{}
	}
	d := &BusinessDomain{Name: name, Description: description, EntityTypeIDs: entityTypeIDs}
	if err := s.domainStore.Create(ctx, d); err != nil {
		return nil, err
	}
	d.EntityTypeLabels = s.resolveEntityLabels(d.EntityTypeIDs)
	return d, nil
}

func (s *VocabularyService) resolveEntityLabels(ids []string) []string {
	m := s.snapshot.CurrentModel()
	if m == nil {
		return ids
	}
	labels := make([]string, 0, len(ids))
	for _, id := range ids {
		if td, ok := m.EntityTypes[id]; ok && td.Alias != "" {
			labels = append(labels, td.Alias)
		} else {
			labels = append(labels, id)
		}
	}
	return labels
}
