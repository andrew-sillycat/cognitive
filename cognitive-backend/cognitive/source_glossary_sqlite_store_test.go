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
	db, err := sql.Open("sqlite", "file:glossary_test?mode=memory&cache=shared&_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	store, err := NewSQLiteSourceTermStore(ctx, db)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}

	term := &SourceTerm{Term: "手机号", Definition: "移动电话号码", Usage: "去除 +86 前缀", Aliases: []string{"手机", "phone"}, Category: "客户域/联系方式", Status: SourceTermActive}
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
	if got.Usage != "去除 +86 前缀" {
		t.Errorf("usage roundtrip failed: %q", got.Usage)
	}
	if len(got.Aliases) != 2 || got.Aliases[0] != "手机" {
		t.Errorf("aliases roundtrip failed: %v", got.Aliases)
	}

	got.Status = SourceTermDeprecated
	if err := store.Update(ctx, got); err != nil {
		t.Fatalf("update: %v", err)
	}

	n, _ := store.Count(ctx)
	if n != 1 {
		t.Errorf("count = %d, want 1", n)
	}

	depr, _ := store.List(ctx, SourceTermFilter{Status: SourceTermDeprecated})
	if len(depr) != 1 {
		t.Errorf("filter by status: got %d, want 1", len(depr))
	}
}
