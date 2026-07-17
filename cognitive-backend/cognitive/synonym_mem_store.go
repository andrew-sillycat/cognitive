package cognitive

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

// MemSynonymStore 同义词内存仓储（测试 / 未接持久化用）。
type MemSynonymStore struct {
	mu   sync.RWMutex
	m    map[string]*Synonym
	seq  int
}

// NewMemSynonymStore 构造并 seed 几组示例同义词（与 SourceTerm seed 的词一致，但独立存）。
func NewMemSynonymStore() *MemSynonymStore {
	s := &MemSynonymStore{m: map[string]*Synonym{}}
	s.seed()
	return s
}

func (s *MemSynonymStore) seed() {
	items := []*Synonym{
		{ID: "syn-001", Term: "手机号", Aliases: []string{"手机", "电话", "联系电话", "phone", "mobile"}, Category: "客户域/联系方式"},
		{ID: "syn-002", Term: "客户", Aliases: []string{"顾客", "客户方", "customer", "cust"}, Category: "客户域"},
		{ID: "syn-003", Term: "单位", Aliases: []string{"机构", "部门", "org"}, Category: "组织域"},
		{ID: "syn-004", Term: "逾期", Aliases: []string{"超时", "过期", "overdue"}, Category: "督办域/时限"},
		{ID: "syn-005", Term: "金额", Aliases: []string{"金额数", "amount", "money"}},
	}
	for _, it := range items {
		it.Note = ""
		s.m[it.ID] = it
	}
	s.seq = len(items)
}

func (s *MemSynonymStore) List(_ context.Context) ([]Synonym, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Synonym, 0, len(s.m))
	for _, v := range s.m {
		out = append(out, *v)
	}
	return out, nil
}

func (s *MemSynonymStore) GetByID(_ context.Context, id string) (*Synonym, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.m[id]
	if !ok {
		return nil, nil
	}
	c := *v
	return &c, nil
}

// Lookup 按别名或标准词命中所属同义词组。
// "金融局" → 命中某组的别名 → 返回该组（标准词"金融工作局"）。命中标准词也返回。
func (s *MemSynonymStore) Lookup(_ context.Context, alias string) (*Synonym, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a := strings.TrimSpace(alias)
	if a == "" {
		return nil, false, nil
	}
	for _, v := range s.m {
		if v.Term == a {
			c := *v
			return &c, true, nil
		}
		for _, al := range v.Aliases {
			if al == a {
				c := *v
				return &c, true, nil
			}
		}
	}
	return nil, false, nil
}

func (s *MemSynonymStore) Save(_ context.Context, syn *Synonym) error {
	if strings.TrimSpace(syn.Term) == "" {
		return fmt.Errorf("synonym: term required")
	}
	if syn.Aliases == nil {
		syn.Aliases = []string{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if syn.ID == "" {
		s.seq++
		syn.ID = fmt.Sprintf("syn-%03d", s.seq)
	}
	c := *syn
	s.m[syn.ID] = &c
	return nil
}

func (s *MemSynonymStore) Delete(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.m, id)
	return nil
}
