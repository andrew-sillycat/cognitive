package datasupply

import (
	"context"
	"testing"
)

// stubSupplyStore 最小 DataSupplyStore 实现，仅供 category_counts 测试注入已知 records。
type stubSupplyStore struct {
	records []*DataSourceRecord
}

func (s *stubSupplyStore) ListAll(context.Context) ([]*DataSourceRecord, error) {
	return s.records, nil
}
func (s *stubSupplyStore) GetByID(context.Context, string) (*DataSourceRecord, error) {
	return nil, nil
}
func (s *stubSupplyStore) Create(context.Context, *DataSourceRecord) error    { return nil }
func (s *stubSupplyStore) Update(context.Context, *DataSourceRecord) error    { return nil }
func (s *stubSupplyStore) Delete(context.Context, string) error               { return nil }
func (s *stubSupplyStore) UpdateStatus(context.Context, string, string) error { return nil }
func (s *stubSupplyStore) UpdateSchema(context.Context, string, []DataSourceObject) error {
	return nil
}
func (s *stubSupplyStore) ListPermissions(context.Context, string) ([]*DataSourcePermission, error) {
	return nil, nil
}

// TestCategoryCountsFixedKeys 验证 category_counts 含 all + 固定五类键（缺失类别补 0）。
// G-06: 修复前 categoryCounts 动态生成，缺 all/upload 键导致前端 Tab 计数缺失。
func TestCategoryCountsFixedKeys(t *testing.T) {
	store := &stubSupplyStore{records: []*DataSourceRecord{
		{ID: "a", Category: "db"},
		{ID: "b", Category: "db"},
		{ID: "c", Category: "api"},
		{ID: "d", Category: "upload"},
	}}
	svc := NewDataSupplyService(store, nil, nil)

	resp, err := svc.ListSources(context.Background(), "")
	if err != nil {
		t.Fatalf("ListSources: %v", err)
	}

	// 固定键必须全部存在（哪怕为 0）
	for _, key := range []string{"all", "db", "api", "mq", "file", "upload"} {
		if _, ok := resp.CategoryCounts[key]; !ok {
			t.Errorf("category_counts missing key %q", key)
		}
	}
	if resp.CategoryCounts["all"] != 4 {
		t.Errorf("category_counts[all] = %d, want 4", resp.CategoryCounts["all"])
	}
	if resp.CategoryCounts["db"] != 2 {
		t.Errorf("category_counts[db] = %d, want 2", resp.CategoryCounts["db"])
	}
	if resp.CategoryCounts["upload"] != 1 {
		t.Errorf("category_counts[upload] = %d, want 1", resp.CategoryCounts["upload"])
	}
	if resp.CategoryCounts["mq"] != 0 {
		t.Errorf("category_counts[mq] = %d, want 0 (固定键补零)", resp.CategoryCounts["mq"])
	}
}
