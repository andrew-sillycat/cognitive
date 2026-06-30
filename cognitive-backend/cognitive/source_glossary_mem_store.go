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

// termMatches 在 term/释义/备注 里命中关键词。别名不在 SourceTerm（归同义词表），不在此匹配。
func termMatches(t SourceTerm, q string) bool {
	return strings.Contains(t.Term, q) || strings.Contains(t.Definition, q) || strings.Contains(t.Note, q)
}

// seed 种子数据，对齐 glossary.html mock。
func (s *MemSourceTermStore) seed() {
	now := time.Now()
	s.items = []SourceTerm{
		{ID: "sterm-001", Term: "手机号", Definition: "客户或人员的移动电话号码，是识别同一主体的关键联系字段。", Note: "旧系统中可能为空或填占位符 00000000000；空值不能直接合并主体。一个客户可能有多个手机号。", Category: "客户域/联系方式", UpdatedAt: now},
		{ID: "sterm-002", Term: "客户", Definition: "与本机构发生业务往来的外部主体，可以是个人或企业。", Category: "客户域", UpdatedAt: now},
		{ID: "sterm-003", Term: "单位", Definition: "", Note: "机构/部门/org 含义边界未定。", Category: "组织域", UpdatedAt: now},
		{ID: "sterm-004", Term: "逾期", Definition: "应办结时间晚于截止时限的状态，依据日历日期判定。", Category: "督办域/时限", UpdatedAt: now},
		{ID: "sterm-005", Term: "金额", Definition: "", Note: "含税/不含税口径未明确。", Category: "", UpdatedAt: now},
	}
	s.seq = len(s.items)
}
