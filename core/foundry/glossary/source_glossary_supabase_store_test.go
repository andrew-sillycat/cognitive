package glossary

import (
	"context"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

// TestSupabaseSourceTermStore_RoundTrip 验证 Supabase store 建表/增改查全链，
// 重点确认 term_usage 列(避开 usage 保留字)与应用层时戳(避开 NOW() 方言坑)。
func TestSupabaseSourceTermStore_RoundTrip(t *testing.T) {
	ctx := context.Background()
	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatalf("open supabase: %v", err)
	}
	db.SetMaxOpenConns(1) // 单连接：内存库不跨连接共享，锁定一个实例
	defer db.Close()

	store, err := NewSupabaseSourceTermStore(ctx, db)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}

	term := &SourceTerm{Term: "手机号", Definition: "移动电话号码", Note: "去除 +86 前缀", Category: "客户域/联系方式"}
	if err := store.Create(ctx, term); err != nil {
		t.Fatalf("create: %v", err)
	}
	if term.ID == "" {
		t.Fatal("create: id not assigned")
	}

	got, err := store.GetByID(ctx, term.ID)
	if err != nil || got == nil {
		t.Fatalf("get: %v (got=%v)", err, got)
	}
	if got.Note != "去除 +86 前缀" {
		t.Errorf("note roundtrip failed: %q", got.Note)
	}

	got.Note = "含 +86 与不含两种"
	if err := store.Update(ctx, got); err != nil {
		t.Fatalf("update: %v", err)
	}

	n, _ := store.Count(ctx)
	if n != 1 {
		t.Errorf("count = %d, want 1", n)
	}

	byCat, _ := store.List(ctx, SourceTermFilter{Category: "客户域"})
	if len(byCat) != 1 {
		t.Errorf("filter by category: got %d, want 1", len(byCat))
	}
}
