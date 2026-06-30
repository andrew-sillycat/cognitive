package cognitive

import (
	"context"
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

// TestSQLiteSourceTermStore_RoundTrip 验证 SQLite store 建表/增改查全链，
// 重点确认 term_usage 列(避开 usage 保留字)与应用层时戳(避开 NOW() 方言坑)。
func TestSQLiteSourceTermStore_RoundTrip(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file::memory:?cache=private&_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	db.SetMaxOpenConns(1) // 单连接：内存库不跨连接共享，锁定一个实例
	defer db.Close()

	store, err := NewSQLiteSourceTermStore(ctx, db)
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

	// store 构造时 seed 了 5 条 demo 词，加新建 1 条 = 6。
	n, _ := store.Count(ctx)
	if n != 6 {
		t.Errorf("count = %d, want 6 (5 seed + 1 new)", n)
	}

	// category 过滤：seed 里"客户域/联系方式"+"客户域"命中 + 新建的"客户域/联系方式"，应 ≥2。
	byCat, _ := store.List(ctx, SourceTermFilter{Category: "客户域"})
	if len(byCat) < 2 {
		t.Errorf("filter by category: got %d, want >=2", len(byCat))
	}
}
