package datasupply

import (
	"context"
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

// TestSQLiteSchemaCache_RoundTrip 验证数据源字段 schema 缓存的 SQLite 持久化：
// miss 返回 nil（与 MemSchemaCache 语义一致）、put→get 往返、重复 put 覆盖。
func TestSQLiteSchemaCache_RoundTrip(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:schemacache_test?mode=memory&cache=shared&_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	cache, err := NewSQLiteSchemaCache(ctx, db)
	if err != nil {
		t.Fatalf("new cache: %v", err)
	}

	// 1. miss → nil, nil
	got, err := cache.GetSchema(ctx, "ducha_task")
	if err != nil {
		t.Fatalf("get miss: %v", err)
	}
	if got != nil {
		t.Fatalf("get miss: want nil, got %+v", got)
	}

	// 2. put → get 往返，含嵌套 fields
	s := &DataSourceSchema{
		SourceKey:  "ducha_task",
		SourceName: "督查任务表",
		TableName:  "ducha_task",
		Fields: []DataSourceField{
			{Name: "id", Type: "int", FullType: "bigint", Nullable: false, Constraints: []string{"PK"}, SourcePath: "ducha_task.id"},
			{Name: "title", Type: "string", FullType: "varchar(256)", Nullable: true, Constraints: []string{}, SourcePath: "ducha_task.title"},
		},
	}
	if err := cache.PutSchema(ctx, "ducha_task", s); err != nil {
		t.Fatalf("put: %v", err)
	}

	got, err = cache.GetSchema(ctx, "ducha_task")
	if err != nil || got == nil {
		t.Fatalf("get after put: %v (got=%v)", err, got)
	}
	if got.SourceName != "督查任务表" || got.TableName != "ducha_task" {
		t.Errorf("scalar roundtrip failed: name=%q table=%q", got.SourceName, got.TableName)
	}
	if len(got.Fields) != 2 {
		t.Fatalf("fields roundtrip: want 2, got %d", len(got.Fields))
	}
	if got.Fields[0].Name != "id" || got.Fields[0].FullType != "bigint" || got.Fields[0].Nullable {
		t.Errorf("field[0] roundtrip failed: %+v", got.Fields[0])
	}
	if len(got.Fields[0].Constraints) != 1 || got.Fields[0].Constraints[0] != "PK" {
		t.Errorf("field[0] constraints roundtrip failed: %+v", got.Fields[0].Constraints)
	}

	// 3. 重复 put 覆盖
	s2 := &DataSourceSchema{
		SourceKey:  "ducha_task",
		SourceName: "督查任务表(改)",
		TableName:  "ducha_task",
		Fields:     []DataSourceField{{Name: "id", Type: "int"}},
	}
	if err := cache.PutSchema(ctx, "ducha_task", s2); err != nil {
		t.Fatalf("put overwrite: %v", err)
	}
	got, err = cache.GetSchema(ctx, "ducha_task")
	if err != nil || got == nil {
		t.Fatalf("get after overwrite: %v", err)
	}
	if got.SourceName != "督查任务表(改)" {
		t.Errorf("overwrite failed: name=%q", got.SourceName)
	}
	if len(got.Fields) != 1 {
		t.Errorf("overwrite fields: want 1, got %d", len(got.Fields))
	}
}
