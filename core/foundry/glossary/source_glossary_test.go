package glossary

import (
	"context"
	"testing"
)

// TestSourceGlossaryService_CategoryTree 验证按术语 category 路径拼递归树 + 计数累加。
func TestSourceGlossaryService_CategoryTree(t *testing.T) {
	ctx := context.Background()
	svc := NewSourceGlossaryService(nil, termsForTest(), NewMemSynonymStore(), nil)

	tree, err := svc.GetCategories(ctx)
	if err != nil {
		t.Fatalf("categories: %v", err)
	}
	// 种子：客户域(2:客户+手机号子)、组织域(1)、督办域(1)，金额无分类不计。
	byKey := map[string]CategoryNode{}
	for _, n := range tree.Nodes {
		byKey[n.Key] = n
	}
	cust, ok := byKey["客户域"]
	if !ok {
		t.Fatal("missing 客户域 root")
	}
	// 客户域 下含「客户」自身 + 子类「联系方式」(手机号) → count 累加为 2。
	if cust.Count != 2 {
		t.Errorf("客户域 count = %d, want 2", cust.Count)
	}
	if len(cust.Children) != 1 || cust.Children[0].Label != "联系方式" {
		t.Errorf("客户域 children = %+v, want [联系方式]", cust.Children)
	}
}

// TestSourceGlossaryService_Stats 验证统计栏派生。
func TestSourceGlossaryService_Stats(t *testing.T) {
	ctx := context.Background()
	svc := NewSourceGlossaryService(nil, termsForTest(), NewMemSynonymStore(), nil)

	stats, err := svc.GetStats(ctx)
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if stats.Terms != 5 {
		t.Errorf("terms = %d, want 5", stats.Terms)
	}
	if stats.Defined != 3 { // 手机号/客户/逾期 有释义；单位/金额 无
		t.Errorf("defined = %d, want 3", stats.Defined)
	}
}

func termsForTest() *MemSourceTermStore {
	s := NewMemSourceTermStore()
	s.items = []SourceTerm{
		{Term: "手机号", Category: "客户域/联系方式", Definition: "移动电话"},
		{Term: "客户", Category: "客户域", Definition: "交易对手"},
		{Term: "单位", Category: "组织域"}, {Term: "逾期", Category: "督办域/时限", Definition: "超过截止时间"}, {Term: "金额"}}
	return s
}
