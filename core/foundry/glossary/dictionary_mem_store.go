package glossary

import (
	"context"
	"fmt"
	"sort"
	"sync"
)

// MemDictionaryStore 字典内存仓储（测试 / 未接持久化用）。
type MemDictionaryStore struct {
	mu  sync.RWMutex
	m   map[string]*Dictionary
	seq int
}

func NewMemDictionaryStore() *MemDictionaryStore {
	s := &MemDictionaryStore{m: map[string]*Dictionary{}}
	return s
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
