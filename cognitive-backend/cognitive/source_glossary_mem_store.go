package cognitive

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

// MemSourceTermStore 内存实现（开发/演示/测试用），预填种子数据对齐 glossary.html。
type MemSourceTermStore struct {
	mu    sync.RWMutex
	items []SourceTerm
	seq   int
}

func NewMemSourceTermStore() *MemSourceTermStore {
	s := &MemSourceTermStore{}
	s.seed()
	return s
}

func (s *MemSourceTermStore) Count(_ context.Context) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.items), nil
}

func (s *MemSourceTermStore) List(_ context.Context, filter SourceTermFilter) ([]SourceTerm, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]SourceTerm, 0, len(s.items))
	for _, t := range s.items {
		if filter.Status != "" && t.Status != filter.Status {
			continue
		}
		if filter.Category != "" && !strings.HasPrefix(t.Category, filter.Category) {
			continue
		}
		if filter.Query != "" && !termMatches(t, filter.Query) {
			continue
		}
		result = append(result, t)
	}
	return result, nil
}

func (s *MemSourceTermStore) GetByID(_ context.Context, id string) (*SourceTerm, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for i := range s.items {
		if s.items[i].ID == id {
			t := s.items[i]
			return &t, nil
		}
	}
	return nil, nil
}

func (s *MemSourceTermStore) Create(_ context.Context, t *SourceTerm) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	t.ID = fmt.Sprintf("sterm-%03d", s.seq)
	t.UpdatedAt = time.Now()
	s.items = append(s.items, *t)
	return nil
}

func (s *MemSourceTermStore) Update(_ context.Context, t *SourceTerm) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.items {
		if s.items[i].ID == t.ID {
			t.UpdatedAt = time.Now()
			s.items[i] = *t
			return nil
		}
	}
	return fmt.Errorf("source_glossary: term %s not found", t.ID)
}

func termMatches(t SourceTerm, q string) bool {
	if strings.Contains(t.Term, q) || strings.Contains(t.Definition, q) {
		return true
	}
	for _, a := range t.Aliases {
		if strings.Contains(a, q) {
			return true
		}
	}
	return false
}

// seed 种子数据，对齐 glossary.html mock。
func (s *MemSourceTermStore) seed() {
	now := time.Now()
	s.items = []SourceTerm{
		{ID: "sterm-001", Term: "手机号", Definition: "客户或人员的移动电话号码，是识别同一主体的关键联系字段。", Usage: "旧系统中可能为空或填占位符 00000000000；空值不能直接合并主体。一个客户可能有多个手机号。", Aliases: []string{"手机", "电话", "联系电话", "phone", "mobile"}, Category: "客户域/联系方式", Status: SourceTermActive, UpdatedAt: now},
		{ID: "sterm-002", Term: "客户", Definition: "与本机构发生业务往来的外部主体，可以是个人或企业。", Aliases: []string{"顾客", "客户方", "customer", "cust"}, Category: "客户域", Status: SourceTermActive, UpdatedAt: now},
		{ID: "sterm-003", Term: "单位", Definition: "", Usage: "机构/部门/org 含义边界未定。", Aliases: []string{"机构", "部门", "org"}, Category: "组织域", Status: SourceTermPendingMerge, UpdatedAt: now},
		{ID: "sterm-004", Term: "逾期", Definition: "应办结时间晚于截止时限的状态，依据日历日期判定。", Aliases: []string{"超时", "过期", "overdue"}, Category: "督办域/时限", Status: SourceTermActive, UpdatedAt: now},
		{ID: "sterm-005", Term: "金额", Definition: "", Usage: "含税/不含税口径未明确。", Aliases: []string{"金额数", "amount", "money"}, Category: "", Status: SourceTermDraft, UpdatedAt: now},
	}
	s.seq = len(s.items)
}
