package glossary

import (
	"context"
	"testing"
)

// taxStubStore 提供按 kind 路径编码的术语。
type taxStubStore struct{ terms []SourceTerm }

func (s *taxStubStore) Count(context.Context) (int, error) { return len(s.terms), nil }
func (s *taxStubStore) List(_ context.Context, _ SourceTermFilter) ([]SourceTerm, error) {
	return s.terms, nil
}
func (s *taxStubStore) GetByID(context.Context, string) (*SourceTerm, error) { return nil, nil }
func (s *taxStubStore) Create(context.Context, *SourceTerm) error            { return nil }
func (s *taxStubStore) Update(context.Context, *SourceTerm) error            { return nil }
func (s *taxStubStore) Delete(context.Context, string) error                 { return nil }

// stubSynStore 测试用同义词仓储。
type stubSynStore struct{ items []Synonym }

func (s *stubSynStore) List(context.Context) ([]Synonym, error) { return s.items, nil }
func (s *stubSynStore) GetByID(_ context.Context, id string) (*Synonym, error) {
	for i := range s.items {
		if s.items[i].ID == id {
			c := s.items[i]
			return &c, nil
		}
	}
	return nil, nil
}
func (s *stubSynStore) Lookup(_ context.Context, alias string) (*Synonym, bool, error) {
	for i := range s.items {
		if s.items[i].Term == alias {
			c := s.items[i]
			return &c, true, nil
		}
	}
	return nil, false, nil
}
func (s *stubSynStore) Save(context.Context, *Synonym) error { return nil }
func (s *stubSynStore) Delete(context.Context, string) error { return nil }

func TestGetTaxonomy_KindGroupingAndAliases(t *testing.T) {
	store := &taxStubStore{terms: []SourceTerm{
		{ID: "1", Term: "金融工作局", Category: "dept/金融工作局"},
		{ID: "2", Term: "教育局", Category: "dept/教育局"},
		{ID: "3", Term: "海洋金融", Category: "domain/海洋金融"},
	}}
	// 别名独立在同义词表：给 金融工作局/教育局 配别名。
	synStore := &stubSynStore{items: []Synonym{
		{ID: "s1", Term: "金融工作局", Aliases: []string{"金融局", "金监局"}},
		{ID: "s2", Term: "教育局", Aliases: []string{"教委"}},
	}}
	svc := NewSourceGlossaryService(nil, store, synStore, nil)

	// 只取 dept 这一维
	resp, err := svc.GetTaxonomy(context.Background(), "dept")
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Nodes) != 1 || resp.Nodes[0].ID != "dept" {
		t.Fatalf("want single dept root, got %+v", resp.Nodes)
	}
	dept := resp.Nodes[0]
	if dept.Kind != "dept" {
		t.Fatalf("kind = %s", dept.Kind)
	}
	if len(dept.Children) != 2 {
		t.Fatalf("want 2 dept children, got %d", len(dept.Children))
	}
	// 找金融工作局，验别名挂上
	var found *TaxonomyNode
	for i := range dept.Children {
		if dept.Children[i].Name == "金融工作局" {
			found = &dept.Children[i]
		}
	}
	if found == nil {
		t.Fatal("金融工作局 node missing")
	}
	if len(found.Aliases) != 2 {
		t.Fatalf("aliases not attached, got %v", found.Aliases)
	}
	if found.ParentID != "dept" {
		t.Fatalf("parent_id = %s", found.ParentID)
	}
}

func TestGetTaxonomy_FilterByKind(t *testing.T) {
	store := &taxStubStore{terms: []SourceTerm{
		{ID: "1", Term: "金融工作局", Category: "dept/金融工作局"},
		{ID: "2", Term: "海洋金融", Category: "domain/海洋金融"},
	}}
	svc := NewSourceGlossaryService(nil, store, NewMemSynonymStore(), nil)
	resp, _ := svc.GetTaxonomy(context.Background(), "domain")
	if len(resp.Nodes) != 1 || resp.Nodes[0].ID != "domain" {
		t.Fatalf("domain filter leaked other kinds: %+v", resp.Nodes)
	}
}
