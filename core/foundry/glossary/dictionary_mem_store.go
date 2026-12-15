package glossary

import (
	"context"
	"fmt"
	"sort"
	"sync"
)

// MemDictionaryStore 字典内存仓储（测试 / 未接持久化用），含种子数据。
type MemDictionaryStore struct {
	mu  sync.RWMutex
	m   map[string]*Dictionary
	seq int
}

func NewMemDictionaryStore() *MemDictionaryStore {
	s := &MemDictionaryStore{m: map[string]*Dictionary{}}
	s.seed()
	return s
}

// 种子：政务场景常用受控编码表。
func (s *MemDictionaryStore) seed() {
	seeds := []Dictionary{
		{Key: "admin_division_code", Alias: "行政区划码", Entries: []DictionaryEntry{
			{Code: "440304", Label: "福田区", Meaning: "深圳市市辖区"},
			{Code: "440303", Label: "罗湖区", Meaning: "深圳市市辖区"},
			{Code: "440305", Label: "南山区", Meaning: "深圳市市辖区"},
			{Code: "440300", Label: "深圳市", Meaning: "地级市"},
			{Code: "440000", Label: "广东省", Meaning: "省级"},
		}},
		{Key: "id_type", Alias: "证件类型", Entries: []DictionaryEntry{
			{Code: "resident_id", Label: "居民身份证"},
			{Code: "passport", Label: "护照"},
			{Code: "org_license", Label: "营业执照"},
			{Code: "unified_credit", Label: "统一社会信用代码"},
		}},
		{Key: "task_status", Alias: "任务状态", Entries: []DictionaryEntry{
			{Code: "pending", Label: "待处理"},
			{Code: "processing", Label: "处理中"},
			{Code: "done", Label: "已完成"},
			{Code: "returned", Label: "已退回"},
		}},
		{Key: "industry_sector", Alias: "行业分类", Entries: []DictionaryEntry{
			{Code: "finance", Label: "金融业"},
			{Code: "wholesale_retail", Label: "批发和零售业"},
			{Code: "real_estate", Label: "房地产业"},
			{Code: "profitable_service", Label: "营利性服务业"},
			{Code: "non_profit_service", Label: "非营利性服务业"},
		}},
	}
	for i := range seeds {
		s.m[seeds[i].Key] = &seeds[i]
	}
	s.seq = len(seeds)
}

func (s *MemDictionaryStore) List(_ context.Context) ([]Dictionary, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Dictionary, 0, len(s.m))
	for _, d := range s.m {
		out = append(out, *d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out, nil
}

func (s *MemDictionaryStore) Get(_ context.Context, key string) (*Dictionary, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, ok := s.m[key]
	if !ok {
		return nil, nil
	}
	c := *d
	return &c, nil
}

func (s *MemDictionaryStore) Save(_ context.Context, d *Dictionary) error {
	if d.Key == "" {
		return fmt.Errorf("dictionary: key required")
	}
	if d.Alias == "" {
		return fmt.Errorf("dictionary: alias required")
	}
	if d.Entries == nil {
		d.Entries = []DictionaryEntry{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c := *d
	s.m[d.Key] = &c
	return nil
}

func (s *MemDictionaryStore) AddEntry(_ context.Context, dictKey string, e DictionaryEntry) error {
	if e.Code == "" {
		return fmt.Errorf("dictionary entry: code required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.m[dictKey]
	if !ok {
		return ErrDictionaryNotFound
	}
	for i := range d.Entries {
		if d.Entries[i].Code == e.Code {
			d.Entries[i] = e // upsert
			return nil
		}
	}
	d.Entries = append(d.Entries, e)
	return nil
}

func (s *MemDictionaryStore) DeleteEntry(_ context.Context, dictKey, code string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.m[dictKey]
	if !ok {
		return ErrDictionaryNotFound
	}
	for i := range d.Entries {
		if d.Entries[i].Code == code {
			d.Entries = append(d.Entries[:i], d.Entries[i+1:]...)
			return nil
		}
	}
	return ErrDictEntryNotFound
}

func (s *MemDictionaryStore) Delete(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.m[key]; !ok {
		return ErrDictionaryNotFound
	}
	delete(s.m, key)
	return nil
}
