package cognitive

import (
	"context"
	"fmt"
	"sort"
	"strings"
)

// SourceGlossaryService 源域术语库服务层 — 释义/同义词/字典/分类四能力。
//
// 持 SnapshotProvider 读模型包字典(OntologyModel.Dictionaries)，持 SourceTermStore
// 存用户录入的术语/归一态。字典只读(随包)，术语可编辑(落库)。
// 分类 Phase 1 按术语 category 路径(如 "客户域/联系方式")运行时拼树，不接统一分类骨架。
type SourceGlossaryService struct {
	snapshot SnapshotProvider
	store    SourceTermStore
}

// SourceTermStore 源域术语持久化接口。生产注入 SQLite/MySQL，测试可喂 mem。
type SourceTermStore interface {
	Count(ctx context.Context) (int, error)
	List(ctx context.Context, filter SourceTermFilter) ([]SourceTerm, error)
	GetByID(ctx context.Context, id string) (*SourceTerm, error)
	Create(ctx context.Context, t *SourceTerm) error
	Update(ctx context.Context, t *SourceTerm) error
}

func NewSourceGlossaryService(snap SnapshotProvider, store SourceTermStore) *SourceGlossaryService {
	return &SourceGlossaryService{snapshot: snap, store: store}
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
		} else {
			resp.PendingDefine++
		}
		if t.Status == SourceTermPendingMerge {
			resp.PendingMerge++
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
	if t.Status == "" {
		t.Status = SourceTermDraft
	}
	if t.Aliases == nil {
		t.Aliases = []string{}
	}
	if err := s.store.Create(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

// UpdateTerm 编辑术语（释义/口径/别名/分类/状态）。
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
	if v, ok := fields["usage"].(string); ok {
		t.Usage = v
	}
	if v, ok := fields["category"].(string); ok {
		t.Category = v
	}
	if v, ok := fields["status"].(string); ok && v != "" {
		t.Status = v
	}
	if v, ok := fields["aliases"].([]any); ok {
		aliases := make([]string, 0, len(v))
		for _, a := range v {
			if s, ok := a.(string); ok {
				aliases = append(aliases, s)
			}
		}
		t.Aliases = aliases
	}
	if err := s.store.Update(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

// --- synonyms ---

// ListSynonyms 同义词归一列表（同义词 tab）。state 非空时只返回该状态。
func (s *SourceGlossaryService) ListSynonyms(ctx context.Context, state string) (*SynonymListResponse, error) {
	terms, err := s.listTerms(ctx, SourceTermFilter{Status: state})
	if err != nil {
		return nil, err
	}
	items := make([]SynonymItem, 0, len(terms))
	for _, t := range terms {
		items = append(items, SynonymItem{
			ID:       t.ID,
			Term:     t.Term,
			Aliases:  t.Aliases,
			Status:   t.Status,
			Category: t.Category,
		})
	}
	return &SynonymListResponse{Items: items}, nil
}

// --- dictionaries（从模型包派生，只读）---

// ListDictionaries 字典列表（字典 tab）。
func (s *SourceGlossaryService) ListDictionaries(_ context.Context) (*DictionaryListResponse, error) {
	dicts := s.dictionaries()
	items := make([]DictionaryItem, 0, len(dicts))
	for _, d := range dicts {
		items = append(items, DictionaryItem{Key: d.Key, Alias: d.Alias, EntryCount: len(d.Entries)})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Key < items[j].Key })
	return &DictionaryListResponse{Items: items}, nil
}

// GetDictionaryEntries 字典值列表。
func (s *SourceGlossaryService) GetDictionaryEntries(_ context.Context, key string) (*DictEntryListResponse, error) {
	for _, d := range s.dictionaries() {
		if d.Key != key {
			continue
		}
		entries := make([]DictEntryItem, 0, len(d.Entries))
		for _, e := range d.Entries {
			state := e.State
			if state == "" {
				state = "active"
			}
			entries = append(entries, DictEntryItem{Code: e.Code, Label: e.Label, Meaning: e.Meaning, State: state})
		}
		return &DictEntryListResponse{Key: d.Key, Alias: d.Alias, Entries: entries}, nil
	}
	return nil, fmt.Errorf("source_glossary: dictionary %q not found", key)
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
