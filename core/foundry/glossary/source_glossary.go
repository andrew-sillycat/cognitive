package glossary

import (
	"context"
	"dintal.io/harvest/foundry/snapshot"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync/atomic"
	"time"
)

var sourceTermIDSeq atomic.Uint64

func nextSourceTermID() string {
	return fmt.Sprintf("sterm-%d-%d", time.Now().UnixMilli(), sourceTermIDSeq.Add(1))
}

// standardCodePattern 强约束数据标准编号格式 {大写标准域}:{编号}（如 GB:32100-2015、JR/T:0197-2020、EAST:v5.0、1104:G01）。
var standardCodePattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9/_.-]*:[A-Za-z0-9][A-Za-z0-9._/-]*$`)

// dictionaryKeyPattern 工作区扩展码表标识格式（首字符字母，总长 1..64）。
var dictionaryKeyPattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]{0,63}$`)

// NormalizeAliases 规范化词条同义词别名：1) 首尾去空白 2) 过滤空串 3) 剔除与标准词相同的自指别名 4) 保序去重。
func NormalizeAliases(term string, raw []string) []string {
	canonical := strings.TrimSpace(term)
	if len(raw) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		a := strings.TrimSpace(item)
		if a == "" || a == canonical {
			continue
		}
		if _, dup := seen[a]; dup {
			continue
		}
		seen[a] = struct{}{}
		out = append(out, a)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// ValidateStandardCode 校验数据标准编号格式（空串合法，非空禁止自由散文或小写非标域前缀）。
func ValidateStandardCode(code string) error {
	if code == "" {
		return nil
	}
	if strings.TrimSpace(code) != code || len(code) > 128 || !standardCodePattern.MatchString(code) {
		return &ValidationError{
			Field:   "standard_code",
			Message: "标准编号须符合 {大写标准域}:{编号} 格式（如 GB:32100-2015、JR/T:0197-2020），禁止自由文本",
		}
	}
	return nil
}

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
	Delete(ctx context.Context, id string) error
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
		if strings.TrimSpace(t.StandardCode) != "" {
			resp.StandardTerms++
		}
		for _, c := range categoryAncestors(t.Category) {
			cats[c] = struct{}{}
		}
	}
	resp.Categories = len(cats)
	if dicts, err := s.ListDictionaries(ctx); err == nil && dicts != nil {
		resp.Dictionaries = len(dicts.Items)
	} else {
		resp.Dictionaries = len(s.dictionaries())
	}
	if bindings, err := s.ListTermBindings(ctx); err == nil && bindings != nil {
		resp.BoundFields = len(bindings.Items)
	}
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

// ListTermBindings 扫描当前活跃本体快照中的 term_ref 弱关联，生成《数据标准贯标/落标清单》。
func (s *SourceGlossaryService) ListTermBindings(ctx context.Context) (*TermBindingListResponse, error) {
	items := []TermBindingItem{}
	if s.snapshot == nil || s.snapshot.CurrentModel() == nil {
		return &TermBindingListResponse{Items: items}, nil
	}
	byID := map[string]SourceTerm{}
	byName := map[string]SourceTerm{}
	if terms, err := s.listTerms(ctx, SourceTermFilter{}); err == nil {
		for _, t := range terms {
			byID[t.ID] = t
			byName[t.Term] = t
		}
	}
	resolve := func(ref string) (string, string, string) {
		if t, ok := byID[ref]; ok {
			return t.ID, t.Term, t.StandardCode
		}
		if t, ok := byName[ref]; ok {
			return t.ID, t.Term, t.StandardCode
		}
		return "", ref, ""
	}
	m := s.snapshot.CurrentModel()
	entityKeys := make([]string, 0, len(m.EntityTypes))
	for k := range m.EntityTypes {
		entityKeys = append(entityKeys, k)
	}
	sort.Strings(entityKeys)
	for _, ek := range entityKeys {
		et := m.EntityTypes[ek]
		ownerLabel := et.Alias
		if ownerLabel == "" {
			ownerLabel = ek
		}
		propKeys := make([]string, 0, len(et.Properties))
		for pk := range et.Properties {
			propKeys = append(propKeys, pk)
		}
		sort.Strings(propKeys)
		for _, pk := range propKeys {
			pd := et.Properties[pk]
			ref := strings.TrimSpace(pd.TermRef)
			if ref == "" {
				continue
			}
			tid, tname, sc := resolve(ref)
			flabel := pd.DisplayLabel
			if pd.Semantic != nil && pd.Semantic.Alias != "" {
				flabel = pd.Semantic.Alias
			}
			if flabel == "" {
				flabel = pk
			}
			items = append(items, TermBindingItem{
				TermRef: ref, TermID: tid, Term: tname, StandardCode: sc,
				OwnerKind: "entity", OwnerKey: ek, OwnerLabel: ownerLabel,
				FieldKey: pk, FieldLabel: flabel, FieldType: pd.Type,
			})
		}
	}
	structKeys := make([]string, 0, len(m.StructTypes))
	for sk := range m.StructTypes {
		structKeys = append(structKeys, sk)
	}
	sort.Strings(structKeys)
	for _, sk := range structKeys {
		sd := m.StructTypes[sk]
		ownerLabel := sd.Alias
		if ownerLabel == "" {
			ownerLabel = sk
		}
		fkeys := make([]string, 0, len(sd.Fields))
		for fk := range sd.Fields {
			fkeys = append(fkeys, fk)
		}
		sort.Strings(fkeys)
		for _, fk := range fkeys {
			fd := sd.Fields[fk]
			ref := strings.TrimSpace(fd.TermRef)
			if ref == "" {
				continue
			}
			tid, tname, sc := resolve(ref)
			items = append(items, TermBindingItem{
				TermRef: ref, TermID: tid, Term: tname, StandardCode: sc,
				OwnerKind: "struct", OwnerKey: sk, OwnerLabel: ownerLabel,
				FieldKey: fk, FieldLabel: fk, FieldType: fd.Type,
			})
		}
	}
	for _, iface := range m.Interfaces {
		ownerLabel := iface.Alias
		if ownerLabel == "" {
			ownerLabel = iface.Name
		}
		for _, sp := range iface.SharedProperties {
			ref := strings.TrimSpace(sp.TermRef)
			if ref == "" {
				continue
			}
			tid, tname, sc := resolve(ref)
			items = append(items, TermBindingItem{
				TermRef: ref, TermID: tid, Term: tname, StandardCode: sc,
				OwnerKind: "interface", OwnerKey: iface.Name, OwnerLabel: ownerLabel,
				FieldKey: sp.Name, FieldLabel: sp.Name, FieldType: sp.Type,
			})
		}
	}
	return &TermBindingListResponse{Items: items}, nil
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

// CreateTerm 新建术语（内聚同义词别名归一化）。
func (s *SourceGlossaryService) CreateTerm(ctx context.Context, t *SourceTerm) (*SourceTerm, error) {
	if s.store == nil {
		return nil, fmt.Errorf("source_glossary: term store not configured")
	}
	t.Term = strings.TrimSpace(t.Term)
	if t.Term == "" {
		return nil, &ValidationError{Field: "term", Message: "标准词不能为空"}
	}
	t.StandardCode = strings.TrimSpace(t.StandardCode)
	if err := ValidateStandardCode(t.StandardCode); err != nil {
		return nil, err
	}
	t.Definition = strings.TrimSpace(t.Definition)
	t.Note = strings.TrimSpace(t.Note)
	t.Category = strings.TrimSpace(t.Category)
	t.Aliases = NormalizeAliases(t.Term, t.Aliases)
	if err := s.store.Create(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

// UpdateTerm 编辑术语（支持 PATCH 三态同义词更新与标准词改名自指剔除）。
func (s *SourceGlossaryService) UpdateTerm(ctx context.Context, id string, fields map[string]any) (*SourceTerm, error) {
	if s.store == nil {
		return nil, fmt.Errorf("source_glossary: term store not configured")
	}
	t, err := s.store.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, ErrTermNotFound
	}
	if rawTerm, hasTerm := fields["term"]; hasTerm {
		v, ok := rawTerm.(string)
		if !ok || strings.TrimSpace(v) == "" {
			return nil, &ValidationError{Field: "term", Message: "标准词不能为空"}
		}
		t.Term = strings.TrimSpace(v)
	}
	if v, ok := fields["definition"].(string); ok {
		t.Definition = strings.TrimSpace(v)
	}
	if v, ok := fields["note"].(string); ok {
		t.Note = strings.TrimSpace(v)
	}
	if v, ok := fields["category"].(string); ok {
		t.Category = strings.TrimSpace(v)
	}
	if rawStd, hasStd := fields["standard_code"]; hasStd {
		if rawStd == nil {
			t.StandardCode = ""
		} else if v, ok := rawStd.(string); ok {
			trimmed := strings.TrimSpace(v)
			if err := ValidateStandardCode(trimmed); err != nil {
				return nil, err
			}
			t.StandardCode = trimmed
		} else {
			return nil, &ValidationError{Field: "standard_code", Message: "标准编号须为字符串"}
		}
	}
	if rawAliases, hasAliases := fields["aliases"]; hasAliases {
		switch val := rawAliases.(type) {
		case nil:
			t.Aliases = nil
		case []string:
			t.Aliases = val
		case []any:
			parsed := make([]string, 0, len(val))
			for _, elem := range val {
				str, ok := elem.(string)
				if !ok {
					return nil, &ValidationError{Field: "aliases", Message: "同义词别名须为字符串数组"}
				}
				parsed = append(parsed, str)
			}
			t.Aliases = parsed
		default:
			return nil, &ValidationError{Field: "aliases", Message: "同义词别名须为字符串数组"}
		}
	}
	// 无论是否修改了 aliases，只要标准词变更都重新执行自指剔除与去重（GCE-2）。
	t.Aliases = NormalizeAliases(t.Term, t.Aliases)
	if err := s.store.Update(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

// DeleteTerm 真实从持久化库删除词条。
func (s *SourceGlossaryService) DeleteTerm(ctx context.Context, id string) error {
	if s.store == nil {
		return fmt.Errorf("source_glossary: term store not configured")
	}
	return s.store.Delete(ctx, id)
}

// --- synonyms（从 SourceTerm.Aliases 实时派生，兼容可选独立 SynonymStore）---

// ListSynonyms 同义词组列表：实时反射 SourceTerm.Aliases（有非空别名才列出）。
func (s *SourceGlossaryService) ListSynonyms(ctx context.Context) (*SynonymListResponse, error) {
	items := []SynonymItem{}
	coveredTerms := map[string]bool{}
	if s.store != nil {
		terms, err := s.store.List(ctx, SourceTermFilter{})
		if err != nil {
			return nil, err
		}
		for _, t := range terms {
			coveredTerms[t.Term] = true
			aliases := NormalizeAliases(t.Term, t.Aliases)
			if len(aliases) == 0 {
				continue
			}
			items = append(items, SynonymItem{
				ID:       t.ID,
				Term:     t.Term,
				Aliases:  aliases,
				Category: t.Category,
			})
		}
	}
	if s.synonyms != nil {
		list, err := s.synonyms.List(ctx)
		if err != nil {
			return nil, err
		}
		for _, syn := range list {
			if coveredTerms[syn.Term] {
				continue
			}
			aliases := NormalizeAliases(syn.Term, syn.Aliases)
			if len(aliases) == 0 {
				continue
			}
			items = append(items, SynonymItem{
				ID:       syn.ID,
				Term:     syn.Term,
				Aliases:  aliases,
				Category: syn.Category,
			})
		}
	}
	return &SynonymListResponse{Items: items}, nil
}

// LookupSynonym 按标准词或同义词查所属词条（标准词精确命中优先，避免别词条的别名劫持标准词 —— GCE-2）。
func (s *SourceGlossaryService) LookupSynonym(ctx context.Context, alias string) (*Synonym, bool, error) {
	q := strings.TrimSpace(alias)
	if q == "" {
		return nil, false, nil
	}
	if s.store != nil {
		terms, err := s.store.List(ctx, SourceTermFilter{})
		if err != nil {
			return nil, false, err
		}
		// Pass 1: 标准词精确优先
		for _, t := range terms {
			if t.Term == q {
				return &Synonym{ID: t.ID, Term: t.Term, Aliases: NormalizeAliases(t.Term, t.Aliases), Category: t.Category}, true, nil
			}
		}
		// Pass 2: 同义词别名精确命中
		for _, t := range terms {
			aliases := NormalizeAliases(t.Term, t.Aliases)
			for _, a := range aliases {
				if a == q {
					return &Synonym{ID: t.ID, Term: t.Term, Aliases: aliases, Category: t.Category}, true, nil
				}
			}
		}
	}
	if s.synonyms != nil {
		return s.synonyms.Lookup(ctx, q)
	}
	return nil, false, nil
}

// --- dictionaries（model_pack 内置权威只读 + workspace 扩展落库可增删改）---

func (s *SourceGlossaryService) isModelPackDictionary(key string) bool {
	for _, d := range s.dictionaries() {
		if d.Key == key {
			return true
		}
	}
	return false
}

func validateWorkspaceDictionary(d *Dictionary, isModelPack func(string) bool) error {
	d.Key = strings.TrimSpace(d.Key)
	d.Alias = strings.TrimSpace(d.Alias)
	if !dictionaryKeyPattern.MatchString(d.Key) {
		return &ValidationError{Field: "key", Message: "码表标识须以字母开头，仅含字母、数字、下划线或连字符（最长 64 字符）"}
	}
	if d.Alias == "" {
		return &ValidationError{Field: "alias", Message: "码表名称不能为空"}
	}
	if isModelPack(d.Key) {
		return &ValidationError{Field: "key", Message: fmt.Sprintf("码表 %q 属于模型包内置只读定义，禁止覆盖或篡改", d.Key)}
	}
	for i := range d.Entries {
		d.Entries[i].Code = strings.TrimSpace(d.Entries[i].Code)
		d.Entries[i].Label = strings.TrimSpace(d.Entries[i].Label)
		d.Entries[i].Meaning = strings.TrimSpace(d.Entries[i].Meaning)
		if d.Entries[i].Code == "" {
			return &ValidationError{Field: "entries.code", Message: "码值编码不能为空"}
		}
		if d.Entries[i].Label == "" {
			return &ValidationError{Field: "entries.label", Message: "码值显示名称不能为空"}
		}
	}
	return nil
}

// ListDictionaries 字典列表：model_pack 内置只读优先，其后合入 workspace 扩展码表。
func (s *SourceGlossaryService) ListDictionaries(ctx context.Context) (*DictionaryListResponse, error) {
	seen := map[string]bool{}
	items := make([]DictionaryItem, 0)
	for _, d := range s.dictionaries() {
		items = append(items, DictionaryItem{
			Key:        d.Key,
			Alias:      d.Alias,
			EntryCount: len(d.Entries),
			Source:     "model_pack",
			ReadOnly:   true,
		})
		seen[d.Key] = true
	}
	if s.dicts != nil {
		list, err := s.dicts.List(ctx)
		if err != nil {
			return nil, err
		}
		for _, d := range list {
			if seen[d.Key] {
				continue
			}
			items = append(items, DictionaryItem{
				Key:        d.Key,
				Alias:      d.Alias,
				EntryCount: len(d.Entries),
				Source:     "workspace",
				ReadOnly:   false,
			})
		}
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].ReadOnly != items[j].ReadOnly {
			return items[i].ReadOnly
		}
		return items[i].Key < items[j].Key
	})
	return &DictionaryListResponse{Items: items}, nil
}

// GetDictionaryEntries 字典值列表：model_pack 权威优先，其后查 workspace store。
func (s *SourceGlossaryService) GetDictionaryEntries(ctx context.Context, key string) (*DictEntryListResponse, error) {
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
		return &DictEntryListResponse{
			Key:      d.Key,
			Alias:    d.Alias,
			Source:   "model_pack",
			ReadOnly: true,
			Entries:  entries,
		}, nil
	}
	if s.dicts != nil {
		d, err := s.dicts.Get(ctx, key)
		if err != nil {
			return nil, err
		}
		if d != nil {
			entries := make([]DictEntryItem, 0, len(d.Entries))
			for _, e := range d.Entries {
				st := e.State
				if st == "" {
					st = "active"
				}
				entries = append(entries, DictEntryItem{Code: e.Code, Label: e.Label, Meaning: e.Meaning, State: st})
			}
			return &DictEntryListResponse{
				Key:      d.Key,
				Alias:    d.Alias,
				Source:   "workspace",
				ReadOnly: false,
				Entries:  entries,
			}, nil
		}
	}
	return nil, ErrDictionaryNotFound
}

// CreateDictionary 新建或更新工作区扩展码表（严禁覆盖 model_pack 只读码表）。
func (s *SourceGlossaryService) CreateDictionary(ctx context.Context, d *Dictionary) (*DictionaryItem, error) {
	if s.dicts == nil {
		return nil, fmt.Errorf("source_glossary: dictionary store not configured")
	}
	if err := validateWorkspaceDictionary(d, s.isModelPackDictionary); err != nil {
		return nil, err
	}
	if err := s.dicts.Save(ctx, d); err != nil {
		return nil, err
	}
	return &DictionaryItem{
		Key:        d.Key,
		Alias:      d.Alias,
		EntryCount: len(d.Entries),
		Source:     "workspace",
		ReadOnly:   false,
	}, nil
}

// ImportDictionaries 原子导入一批工作区码表：先全量校验（含 model_pack 只读冲突检测），任一不合法整单拒绝不落库（GCE-4）。
func (s *SourceGlossaryService) ImportDictionaries(ctx context.Context, dicts []Dictionary) ([]DictionaryItem, error) {
	if s.dicts == nil {
		return nil, fmt.Errorf("source_glossary: dictionary store not configured")
	}
	if len(dicts) == 0 {
		return nil, &ValidationError{Field: "file", Message: "导入内容未包含有效码表数据"}
	}
	for i := range dicts {
		if err := validateWorkspaceDictionary(&dicts[i], s.isModelPackDictionary); err != nil {
			return nil, err
		}
	}
	out := make([]DictionaryItem, 0, len(dicts))
	for i := range dicts {
		if err := s.dicts.Save(ctx, &dicts[i]); err != nil {
			return nil, err
		}
		out = append(out, DictionaryItem{
			Key:        dicts[i].Key,
			Alias:      dicts[i].Alias,
			EntryCount: len(dicts[i].Entries),
			Source:     "workspace",
			ReadOnly:   false,
		})
	}
	return out, nil
}

// AddDictionaryEntry 给工作区码表新增或更新码值（code 唯一 upsert，model_pack 只读码表必拒）。
func (s *SourceGlossaryService) AddDictionaryEntry(ctx context.Context, dictKey string, e DictionaryEntry) error {
	if s.dicts == nil {
		return fmt.Errorf("source_glossary: dictionary store not configured")
	}
	dictKey = strings.TrimSpace(dictKey)
	if s.isModelPackDictionary(dictKey) {
		return &ValidationError{Field: "key", Message: fmt.Sprintf("码表 %q 属于模型包内置只读定义，禁止修改码值", dictKey)}
	}
	e.Code = strings.TrimSpace(e.Code)
	e.Label = strings.TrimSpace(e.Label)
	e.Meaning = strings.TrimSpace(e.Meaning)
	if e.Code == "" {
		return &ValidationError{Field: "code", Message: "码值编码不能为空"}
	}
	if e.Label == "" {
		return &ValidationError{Field: "label", Message: "码值显示名称不能为空"}
	}
	d, err := s.dicts.Get(ctx, dictKey)
	if err != nil {
		return err
	}
	if d == nil {
		return ErrDictionaryNotFound
	}
	return s.dicts.AddEntry(ctx, dictKey, e)
}

// DeleteDictionaryEntry 删除工作区码表中的单条码值（model_pack 只读码表必拒）。
func (s *SourceGlossaryService) DeleteDictionaryEntry(ctx context.Context, dictKey, code string) error {
	if s.dicts == nil {
		return fmt.Errorf("source_glossary: dictionary store not configured")
	}
	dictKey = strings.TrimSpace(dictKey)
	if s.isModelPackDictionary(dictKey) {
		return &ValidationError{Field: "key", Message: fmt.Sprintf("码表 %q 属于模型包内置只读定义，禁止删除码值", dictKey)}
	}
	code = strings.TrimSpace(code)
	if code == "" {
		return &ValidationError{Field: "code", Message: "码值编码不能为空"}
	}
	return s.dicts.DeleteEntry(ctx, dictKey, code)
}

// DeleteDictionary 删除整张工作区扩展码表（model_pack 只读码表必拒）。
func (s *SourceGlossaryService) DeleteDictionary(ctx context.Context, dictKey string) error {
	if s.dicts == nil {
		return fmt.Errorf("source_glossary: dictionary store not configured")
	}
	dictKey = strings.TrimSpace(dictKey)
	if s.isModelPackDictionary(dictKey) {
		return &ValidationError{Field: "key", Message: fmt.Sprintf("码表 %q 属于模型包内置只读定义，禁止删除", dictKey)}
	}
	return s.dicts.Delete(ctx, dictKey)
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
