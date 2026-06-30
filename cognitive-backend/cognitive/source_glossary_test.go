package cognitive

import (
	"context"
	"testing"
)

// TestSourceGlossaryService_CategoryTree 验证按术语 category 路径拼递归树 + 计数累加。
func TestSourceGlossaryService_CategoryTree(t *testing.T) {
	ctx := context.Background()
	svc := NewSourceGlossaryService(nil, NewMemSourceTermStore())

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
	svc := NewSourceGlossaryService(nil, NewMemSourceTermStore())

	stats, err := svc.GetStats(ctx)
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if stats.Terms != 5 {
		t.Errorf("terms = %d, want 5", stats.Terms)
	}
	// 单位(pending_merge) → 计入 PendingMerge；金额、单位无释义 → PendingDefine。
	if stats.PendingMerge != 1 {
		t.Errorf("pending_merge = %d, want 1", stats.PendingMerge)
	}
	if stats.PendingDefine != 2 {
		t.Errorf("pending_define = %d, want 2", stats.PendingDefine)
	}
}
