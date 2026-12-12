package glossary

import (
	"context"
	"dintal.io/harvest/foundry/snapshot"
	"fmt"
	"sort"
	"strings"
)

// SourceGlossaryService 源域术语库服务层 — 释义/同义词/字典/分类四能力。
//
// 持 snapshot.Provider 读模型包字典(OntologyModel.Dictionaries)，持 SourceTermStore
// 存用户录入的术语(释义/备注/分类)。字典只读(随包)，术语可编辑(落库)。
// 同义词独立成 SynonymStore（2026-06-30 从 SourceTerm.Aliases 拆出，完全独立不引用）。
// 分类 Phase 1 按术语 category 路径(如 "客户域/联系方式")运行时拼树，不接统一分类骨架。
type SourceGlossaryService struct {
	snapshot snapshot.Provider
	store    SourceTermStore
	synonyms SynonymStore
	dicts    DictionaryStore
}

// SourceTermStore 源域术语持久化接口。生产注入 SQLite/PostgreSQL，测试可喂 mem。
type SourceTermStore interface {
	Count(ctx context.Context) (int, error)
	List(ctx context.Context, filter SourceTermFilter) ([]SourceTerm, error)
	GetByID(ctx context.Context, id string) (*SourceTerm, error)
	Create(ctx context.Context, t *SourceTerm) error
	Update(ctx context.Context, t *SourceTerm) error
}

// NewSourceGlossaryService 构造。synonyms/dicts 可为 nil（未配置则对应能力降级）。
func NewSourceGlossaryService(snap snapshot.Provider, store SourceTermStore, synonyms SynonymStore, dicts DictionaryStore) *SourceGlossaryService {
	return &SourceGlossaryService{snapshot: snap, store: store, synonyms: synonyms, dicts: dicts}
}

// --- stats ---

// GetStats 顶部统计栏。
func (s *SourceGlossaryService) GetStats(ctx context.Context) (*GlossaryStatsResponse, error) {
	terms, err := s.listTerms(ctx, SourceTermFilter{})
	if err != nil {
		return nil, err
	}
	resp := &GlossaryStatsResponse{Terms: len(terms)}
	cats := map[string]struct{}{}
	for _, t := range terms {
		if t.Definition != "" {
			resp.Defined++
		}
		for _, c := range categoryAncestors(t.Category) {
			cats[c] = struct{}{}
		}
	}
	resp.Categories = len(cats)
	resp.Dictionaries = len(s.dictionaries())
	return resp, nil
}

// --- terms ---

// ListTerms 术语列表（释义 tab）。
func (s *SourceGlossaryService) ListTerms(ctx context.Context, filter SourceTermFilter) (*GlossaryTermListResponse, error) {
	items, err := s.listTerms(ctx, filter)
	if err != nil {
		return nil, err
	}
	return &GlossaryTermListResponse{Items: items}, nil
}

// GetTerm 术语详情。
func (s *SourceGlossaryService) GetTerm(ctx context.Context, id string) (*SourceTerm, error) {
	if s.store == nil {
		return nil, fmt.Errorf("source_glossary: term store not configured")
	}
	t, err := s.store.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, fmt.Errorf("source_glossary: term %q not found", id)
	}
	return t, nil
}

// CreateTerm 新建术语。
func (s *SourceGlossaryService) CreateTerm(ctx context.Context, t *SourceTerm) (*SourceTerm, error) {
	if s.store == nil {
		return nil, fmt.Errorf("source_glossary: term store not configured")
	}
	if strings.TrimSpace(t.Term) == "" {
		return nil, &ValidationError{Field: "term", Message: "标准词不能为空"}
	}
	if err := s.store.Create(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

// UpdateTerm 编辑术语（释义/备注/分类）。别名不在本表，归同义词表（独立）。
func (s *SourceGlossaryService) UpdateTerm(ctx context.Context, id string, fields map[string]any) (*SourceTerm, error) {
	if s.store == nil {
		return nil, fmt.Errorf("source_glossary: term store not configured")
	}
	t, err := s.store.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, fmt.Errorf("source_glossary: term %q not found", id)
	}
	if v, ok := fields["term"].(string); ok && v != "" {
		t.Term = v
	}
	if v, ok := fields["definition"].(string); ok {
		t.Definition = v
	}
	if v, ok := fields["note"].(string); ok {
		t.Note = v
	}
	if v, ok := fields["category"].(string); ok {
		t.Category = v
	}
	if err := s.store.Update(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

// --- synonyms（独立 SynonymStore，不再从 SourceTerm 投影）---

// ListSynonyms 同义词组列表（同义词 tab）：标准词 + 其别名。从独立同义词表读。
func (s *SourceGlossaryService) ListSynonyms(ctx context.Context) (*SynonymListResponse, error) {
	if s.synonyms == nil {
		return &SynonymListResponse{Items: []SynonymItem{}}, nil
	}
	list, err := s.synonyms.List(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]SynonymItem, 0, len(list))
	for _, syn := range list {
		items = append(items, SynonymItem{
			ID:       syn.ID,
			Term:     syn.Term,
			Aliases:  syn.Aliases,
			Category: syn.Category,
		})
	}
	return &SynonymListResponse{Items: items}, nil
}

// LookupSynonym 按别名或标准词查所属同义词组（采集器归一用）。
func (s *SourceGlossaryService) LookupSynonym(ctx context.Context, alias string) (*Synonym, bool, error) {
	if s.synonyms == nil {
		return nil, false, nil
	}
	return s.synonyms.Lookup(ctx, alias)
}

// --- dictionaries（独立可写 store + model_pack 只读，合并：store 优先）---

// ListDictionaries 字典列表（字典 tab）。合并独立 store（可写/种子）+ model_pack 只读。
func (s *SourceGlossaryService) ListDictionaries(ctx context.Context) (*DictionaryListResponse, error) {
	seen := map[string]bool{}
	items := make([]DictionaryItem, 0)
	// 1. 独立 store（可写，含种子）优先
	if s.dicts != nil {
		list, err := s.dicts.List(ctx)
		if err != nil {
			return nil, err
		}
		for _, d := range list {
			items = append(items, DictionaryItem{Key: d.Key, Alias: d.Alias, EntryCount: len(d.Entries)})
			seen[d.Key] = true
		}
	}
	// 2. model_pack 只读补齐（store 没有的）
	for _, d := range s.dictionaries() {
		if seen[d.Key] {
			continue
		}
		items = append(items, DictionaryItem{Key: d.Key, Alias: d.Alias, EntryCount: len(d.Entries)})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Key < items[j].Key })
	return &DictionaryListResponse{Items: items}, nil
}

// GetDictionaryEntries 字典值列表。store 优先，回退 model_pack。
func (s *SourceGlossaryService) GetDictionaryEntries(ctx context.Context, key string) (*DictEntryListResponse, error) {
	if s.dicts != nil {
		if d, _ := s.dicts.Get(ctx, key); d != nil {
			entries := make([]DictEntryItem, 0, len(d.Entries))
			for _, e := range d.Entries {
				st := e.State
				if st == "" {
					st = "active"
				}
				entries = append(entries, DictEntryItem{Code: e.Code, Label: e.Label, Meaning: e.Meaning, State: st})
			}
			return &DictEntryListResponse{Key: d.Key, Alias: d.Alias, Entries: entries}, nil
		}
	}
	for _, d := range s.dictionaries() {
		if d.Key != key {
			continue
		}
		entries := make([]DictEntryItem, 0, len(d.Entries))
		for _, e := range d.Entries {
			st := e.State
			if st == "" {
				st = "active"
			}
			entries = append(entries, DictEntryItem{Code: e.Code, Label: e.Label, Meaning: e.Meaning, State: st})
		}
		return &DictEntryListResponse{Key: d.Key, Alias: d.Alias, Entries: entries}, nil
	}
	return nil, fmt.Errorf("source_glossary: dictionary %q not found", key)
}

// CreateDictionary 新建字典（独立 store）。
func (s *SourceGlossaryService) CreateDictionary(ctx context.Context, d *Dictionary) error {
	if s.dicts == nil {
		return fmt.Errorf("source_glossary: dictionary store not configured")
	}
	return s.dicts.Save(ctx, d)
}

// AddDictionaryEntry 给字典加值（code 唯一，upsert）。
func (s *SourceGlossaryService) AddDictionaryEntry(ctx context.Context, dictKey string, e DictionaryEntry) error {
	if s.dicts == nil {
		return fmt.Errorf("source_glossary: dictionary store not configured")
	}
	if _, err := s.dicts.Get(ctx, dictKey); err != nil {
		return err
	}
	return s.dicts.AddEntry(ctx, dictKey, e)
}

// --- categories（按术语 category 路径运行时拼树）---

// GetCategories 分类树（分类 tab）。
func (s *SourceGlossaryService) GetCategories(ctx context.Context) (*CategoryTreeResponse, error) {
	terms, err := s.listTerms(ctx, SourceTermFilter{})
	if err != nil {
		return nil, err
	}
	return buildCategoryTree(terms), nil
}

// --- internal ---

func (s *SourceGlossaryService) listTerms(ctx context.Context, filter SourceTermFilter) ([]SourceTerm, error) {
	if s.store == nil {
		return []SourceTerm{}, nil
	}
	items, err := s.store.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []SourceTerm{}
	}
	return items, nil
}

func (s *SourceGlossaryService) dictionaries() []dictView {
	if s.snapshot == nil {
		return nil
	}
	m := s.snapshot.CurrentModel()
	if m == nil {
		return nil
	}
	out := make([]dictView, 0, len(m.Dictionaries))
	for _, d := range m.Dictionaries {
		dv := dictView{Key: d.Key, Alias: d.Alias}
		for _, e := range d.Entries {
			dv.Entries = append(dv.Entries, dictEntryView{Code: e.Code, Label: e.Label, Meaning: e.Meaning, State: e.State})
		}
		out = append(out, dv)
	}
	return out
}

// dictView / dictEntryView 把 schema 字典脱耦成服务层视图，避免 handler 直依赖 schema。
type dictView struct {
	Key     string
	Alias   string
	Entries []dictEntryView
}

type dictEntryView struct {
	Code    string
	Label   string
	Meaning string
	State   string
}

// categoryAncestors 把 "客户域/联系方式" 拆成 ["客户域", "客户域/联系方式"]，用于去重计数。
func categoryAncestors(path string) []string {
	if path == "" {
		return nil
	}
	parts := strings.Split(path, "/")
	out := make([]string, 0, len(parts))
	cur := ""
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if cur == "" {
			cur = p
		} else {
			cur = cur + "/" + p
		}
		out = append(out, cur)
	}
	return out
}

// buildCategoryTree 按术语 category 路径拼递归树，统计每节点命中术语数（含子类累加）。
func buildCategoryTree(terms []SourceTerm) *CategoryTreeResponse {
	type agg struct {
		label    string
		count    int
		children map[string]bool
	}
	nodes := map[string]*agg{} // key = 完整路径
	roots := map[string]bool{}

	for _, t := range terms {
		anc := categoryAncestors(t.Category)
		for i, full := range anc {
			n, ok := nodes[full]
			if !ok {
				label := full
				if idx := strings.LastIndex(full, "/"); idx >= 0 {
					label = full[idx+1:]
				}
				n = &agg{label: label, children: map[string]bool{}}
				nodes[full] = n
				if i == 0 {
					roots[full] = true
				}
			}
			n.count++
			if i > 0 {
				nodes[anc[i-1]].children[full] = true
			}
		}
	}

	var build func(full string) CategoryNode
	build = func(full string) CategoryNode {
		n := nodes[full]
		node := CategoryNode{Key: full, Label: n.label, Count: n.count}
		childKeys := make([]string, 0, len(n.children))
		for c := range n.children {
			childKeys = append(childKeys, c)
		}
		sort.Strings(childKeys)
		for _, c := range childKeys {
			node.Children = append(node.Children, build(c))
		}
		return node
	}

	rootKeys := make([]string, 0, len(roots))
	for r := range roots {
		rootKeys = append(rootKeys, r)
	}
	sort.Strings(rootKeys)

	resp := &CategoryTreeResponse{Total: len(terms)}
	for _, r := range rootKeys {
		resp.Nodes = append(resp.Nodes, build(r))
	}
	return resp
}
