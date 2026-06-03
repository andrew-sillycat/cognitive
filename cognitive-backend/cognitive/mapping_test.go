package cognitive

import (
	"context"
	"testing"

	"dintal.io/ontology/schema"
)

// memBindingStore 内存实现，验证 MappingService 的校验门 + CRUD 编排，不碰 DB。
type memBindingStore struct {
	data   map[string]map[string]*schema.SourceBindingDef // entityType -> key -> binding
	audits []string
}

func newMemStore() *memBindingStore {
	return &memBindingStore{data: map[string]map[string]*schema.SourceBindingDef{}}
}

func (m *memBindingStore) GetBinding(_ context.Context, et, key string) (*schema.SourceBindingDef, error) {
	if m.data[et] == nil {
		return nil, nil
	}
	return m.data[et][key], nil
}
func (m *memBindingStore) ListBindings(_ context.Context, et string) ([]*schema.SourceBindingDef, error) {
	var out []*schema.SourceBindingDef
	for _, b := range m.data[et] {
		out = append(out, b)
	}
	return out, nil
}
func (m *memBindingStore) UpsertBinding(_ context.Context, et, version, actor string, b *schema.SourceBindingDef) (bool, error) {
	if m.data[et] == nil {
		m.data[et] = map[string]*schema.SourceBindingDef{}
	}
	_, existed := m.data[et][b.Key]
	m.data[et][b.Key] = b
	m.audits = append(m.audits, actor+":"+version)
	return !existed, nil
}
func (m *memBindingStore) DeleteBinding(_ context.Context, et, version, actor, key string) (bool, error) {
	if m.data[et] == nil || m.data[et][key] == nil {
		return false, nil
	}
	delete(m.data[et], key)
	m.audits = append(m.audits, "del:"+actor)
	return true, nil
}

func mappingTestModel() *schema.OntologyModel {
	return &schema.OntologyModel{
		Version: "1.0", Domain: "d",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Dealer": {
				IdentityFields: []string{"code"},
				Properties: map[string]schema.PropertyDef{
					"code": {Type: "string"},
					"city": {Type: "string"},
				},
			},
		},
	}
}

func newMappingSvc() (*MappingService, *memBindingStore) {
	store := newMemStore()
	svc := NewMappingService(StaticSnapshot{Model: mappingTestModel()}, store, "1.0")
	return svc, store
}

func TestMapping_UpsertValidBinding(t *testing.T) {
	svc, store := newMappingSvc()
	b := &schema.SourceBindingDef{
		Key: "crm", ProviderType: schema.ProviderSystem, BindsEntity: "Dealer",
		FieldMap:    map[string]string{"src_code": "code", "src_city": "city"},
		IdentityMap: map[string]string{"src_code": "code"},
	}
	res, err := svc.UpsertBinding(context.Background(), "Dealer", "alice", b)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Applied || !res.Created || !res.Validation.OK {
		t.Fatalf("expected applied+created+ok, got %+v", res)
	}
	if len(store.audits) != 1 {
		t.Fatalf("expected 1 audit entry, got %d", len(store.audits))
	}
}

func TestMapping_RejectFieldMapOutOfBounds(t *testing.T) {
	svc, store := newMappingSvc()
	b := &schema.SourceBindingDef{
		Key: "crm", ProviderType: schema.ProviderSystem, BindsEntity: "Dealer",
		FieldMap: map[string]string{"src_x": "no_such_prop"},
	}
	res, err := svc.UpsertBinding(context.Background(), "Dealer", "alice", b)
	if err != nil {
		t.Fatal(err)
	}
	if res.Applied || res.Validation.OK {
		t.Fatalf("out-of-bounds field_map must be rejected, got %+v", res.Validation)
	}
	if len(store.audits) != 0 {
		t.Fatal("rejected write must not produce audit")
	}
}

func TestMapping_RejectCrossEntityBinding(t *testing.T) {
	svc, _ := newMappingSvc()
	b := &schema.SourceBindingDef{Key: "x", ProviderType: schema.ProviderSystem, BindsEntity: "Brand"}
	res, err := svc.UpsertBinding(context.Background(), "Dealer", "alice", b)
	if err != nil {
		t.Fatal(err)
	}
	if res.Applied {
		t.Fatal("cross-entity binds_entity must be rejected (single-object constraint)")
	}
}

func TestMapping_ListAndDelete(t *testing.T) {
	svc, _ := newMappingSvc()
	b := &schema.SourceBindingDef{Key: "crm", ProviderType: schema.ProviderSystem, BindsEntity: "Dealer", FieldMap: map[string]string{"s": "code"}}
	if _, err := svc.UpsertBinding(context.Background(), "Dealer", "a", b); err != nil {
		t.Fatal(err)
	}
	list, err := svc.ListBindings(context.Background(), "Dealer")
	if err != nil || len(list) != 1 {
		t.Fatalf("list = %v (err=%v)", list, err)
	}
	deleted, err := svc.DeleteBinding(context.Background(), "Dealer", "a", "crm")
	if err != nil || !deleted {
		t.Fatalf("delete = %v (err=%v)", deleted, err)
	}
	list, _ = svc.ListBindings(context.Background(), "Dealer")
	if len(list) != 0 {
		t.Fatalf("expected empty after delete, got %d", len(list))
	}
}

func TestMapping_UnknownEntity(t *testing.T) {
	svc, _ := newMappingSvc()
	_, err := svc.ListBindings(context.Background(), "Ghost")
	if err == nil {
		t.Fatal("expected error for unknown entity_type")
	}
}
