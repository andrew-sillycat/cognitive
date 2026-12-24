package vecstore

import (
	"context"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func TestSupabasePutLoad(t *testing.T) {
	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := NewSupabaseStore(db)
	ctx := context.Background()
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	items := []VecItem{
		{Kind: VecKindEntity, Key: "Document", Text: "doc", Vec: []float64{0.1, 0.2, 0.3}},
		{Kind: VecKindRelation, Key: "mentions", Text: "m", Vec: []float64{0.4, 0.5, 0.6}},
	}
	if err := s.PutVectors(ctx, "v1", items); err != nil {
		t.Fatal(err)
	}
	got, err := s.LoadByModel(ctx, "v1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d items, want 2", len(got))
	}
	// 验证向量值
	for _, it := range got {
		if it.Key == "Document" {
			if len(it.Vec) != 3 || it.Vec[0] != 0.1 {
				t.Fatalf("vec wrong: %v", it.Vec)
			}
		}
	}
	// 未命中版本
	miss, _ := s.LoadByModel(ctx, "v2")
	if len(miss) != 0 {
		t.Fatalf("v2 should miss, got %d", len(miss))
	}
	// 覆盖写
	if err := s.PutVectors(ctx, "v1", []VecItem{{Kind: VecKindEntity, Key: "X", Vec: []float64{1}}}); err != nil {
		t.Fatal(err)
	}
	got2, _ := s.LoadByModel(ctx, "v1")
	if len(got2) != 1 {
		t.Fatalf("overwrite failed: %d", len(got2))
	}
}
