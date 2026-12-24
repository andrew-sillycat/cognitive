package governance

import (
	"context"
	"testing"

	"dintal.io/harvest/foundry/entityworkbench"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// memMappingStore 内存实现，验证 MappingService 的校验门 + CRUD 编排，不碰 DB。
// 与 foundry/datasupply/mapping_test.go 及 foundry/entityworkbench/mapping_fixture_test.go 中的定义同源，改动需同步。
type memMappingStore struct {
	data   map[string]map[string]*schema.SourceMappingDef // entityType -> key -> binding
	audits []string
}

func newMemStore() *memMappingStore {
	return &memMappingStore{data: map[string]map[string]*schema.SourceMappingDef{}}
}

func (m *memMappingStore) GetMapping(_ context.Context, et, key string) (*schema.SourceMappingDef, error) {
	if m.data[et] == nil {
		return nil, nil
	}
	return m.data[et][key], nil
}
func (m *memMappingStore) ListMappings(_ context.Context, et string) ([]*schema.SourceMappingDef, error) {
	var out []*schema.SourceMappingDef
	for _, b := range m.data[et] {
		out = append(out, b)
	}
	return out, nil
}
func (m *memMappingStore) UpsertMapping(_ context.Context, et, version, actor string, b *schema.SourceMappingDef) (bool, error) {
	if m.data[et] == nil {
		m.data[et] = map[string]*schema.SourceMappingDef{}
	}
	_, existed := m.data[et][b.Key]
	m.data[et][b.Key] = b
	m.audits = append(m.audits, actor+":"+version)
	return !existed, nil
}
func (m *memMappingStore) DeleteMapping(_ context.Context, et, version, actor, key string) (bool, error) {
	if m.data[et] == nil || m.data[et][key] == nil {
		return false, nil
	}
	delete(m.data[et], key)
	m.audits = append(m.audits, "del:"+actor)
	return true, nil
}

// governanceTestModel 含一个绑定了来源的 entity-type + 一个无来源的，用于覆盖映射/未映射两态。
func governanceTestModel() *schema.OntologyModel {
	alias := "退回原因"
	return &schema.OntologyModel{
		Version: "1.0", Domain: "ducha",
		EntityTypes: map[string]schema.EntityTypeDef{
			"CheckRecord": {
				Alias:          "复核记录",
				IdentityFields: []string{"GUID0"},
				Properties: map[string]schema.PropertyDef{
					"GUID0":        {Type: "string", Supply: schema.SupplyDef{Kind: schema.SupplySourced}},
					"CHECK_REASON": {Type: "text", Supply: schema.SupplyDef{Kind: schema.SupplySourced}, Semantic: &schema.SemanticDef{Alias: alias, Aliases: []string{"审核原因", "无效原因"}}},
				},
			},
		},
	}
}

func newGovernanceSvc(t *testing.T) (*GovernanceProjectionService, *memMappingStore, *entityworkbench.MemOverlayStore) {
	t.Helper()
	snap := snapshot.NewLive(governanceTestModel())
	store := newMemStore()
	overlays := entityworkbench.NewMemOverlayStore()
	svc := NewGovernanceProjectionService(snap, store, overlays)
	return svc, store, overlays
}

func TestGovernanceListObjects(t *testing.T) {
	svc, store, _ := newGovernanceSvc(t)
	// 给 CHECK_REASON 建一个映射 binding
	store.UpsertMapping(context.Background(), "CheckRecord", "1.0", "tester", &schema.SourceMappingDef{
		Key:         "ds-ducha-01",
		BindsEntity: "CheckRecord",
		Descriptor:  map[string]string{"source_object": "DC_CHECK_RECORD"},
		FieldMap:    map[string]string{"CHECK_REASON": "CHECK_REASON"},
	})

	resp, err := svc.ListObjects(context.Background(), "")
	if err != nil {
		t.Fatalf("ListObjects: %v", err)
	}
	if resp.Total != 1 {
		t.Fatalf("Total = %d, want 1", resp.Total)
	}
	item := resp.Items[0]
	if item.ID != "CheckRecord" {
		t.Errorf("ID = %q, want CheckRecord", item.ID)
	}
	if item.Biz != "复核记录" {
		t.Errorf("Biz = %q, want 复核记录", item.Biz)
	}
	if item.Raw != "DC_CHECK_RECORD" {
		t.Errorf("Raw = %q, want DC_CHECK_RECORD", item.Raw)
	}
	if item.FieldCount != 2 {
		t.Errorf("FieldCount = %d, want 2", item.FieldCount)
	}
	if item.MappedCount != 1 {
		t.Errorf("MappedCount = %d, want 1 (仅 CHECK_REASON 映射)", item.MappedCount)
	}
}

func TestGovernanceListObjectsSrcFilter(t *testing.T) {
	svc, store, _ := newGovernanceSvc(t)
	store.UpsertMapping(context.Background(), "CheckRecord", "1.0", "tester", &schema.SourceMappingDef{
		Key: "ds-ducha-01", BindsEntity: "CheckRecord",
	})

	// 过滤一个不存在的源 → 空
	resp, err := svc.ListObjects(context.Background(), "no-such-source")
	if err != nil {
		t.Fatalf("ListObjects: %v", err)
	}
	if resp.Total != 0 {
		t.Errorf("Total = %d, want 0 (R-05 空是合法事实)", resp.Total)
	}
}

func TestGovernanceFieldDetailProfilingEmpty(t *testing.T) {
	svc, _, _ := newGovernanceSvc(t)

	resp, err := svc.GetFieldDetail(context.Background(), "CheckRecord")
	if err != nil {
		t.Fatalf("GetFieldDetail: %v", err)
	}
	// 画像未接入 — preview_rows 空、画像字段 null（R-05 不伪造）
	if len(resp.PreviewRows) != 0 {
		t.Errorf("PreviewRows len = %d, want 0 (画像未接入)", len(resp.PreviewRows))
	}
	for _, f := range resp.Fields {
		if f.NullPct != nil {
			t.Errorf("field %s NullPct = %v, want nil (画像未接入)", f.Name, *f.NullPct)
		}
		if f.UniqueCount != nil {
			t.Errorf("field %s UniqueCount != nil, want nil", f.Name)
		}
		if len(f.TopVals) != 0 {
			t.Errorf("field %s TopVals len = %d, want 0", f.Name, len(f.TopVals))
		}
	}
}

func TestGovernanceFieldDetailSynonymsSource(t *testing.T) {
	svc, _, overlays := newGovernanceSvc(t)
	// overlay 补充一个同义词
	syn := "退件原因"
	overlays.UpsertOverlay(context.Background(), "CheckRecord", &CognitionOverlay{
		Key:      "CHECK_REASON",
		Synonyms: []string{syn},
	})

	resp, err := svc.GetFieldDetail(context.Background(), "CheckRecord")
	if err != nil {
		t.Fatalf("GetFieldDetail: %v", err)
	}

	var checkReason *GovernanceFieldItem
	for i := range resp.Fields {
		if resp.Fields[i].Name == "CHECK_REASON" {
			checkReason = &resp.Fields[i]
		}
	}
	if checkReason == nil {
		t.Fatal("CHECK_REASON field missing")
	}
	// schema aliases(审核原因/无效原因) + overlay(退件原因) 都应出现，且均为 ontology 来源、可编辑
	gotValues := map[string]GovernanceSynonym{}
	for _, s := range checkReason.Synonyms {
		gotValues[s.Value] = s
	}
	for _, want := range []string{"审核原因", "无效原因", "退件原因"} {
		s, ok := gotValues[want]
		if !ok {
			t.Errorf("synonym %q missing", want)
			continue
		}
		if s.Source != governanceSynonymSourceOntology {
			t.Errorf("synonym %q source = %q, want ontology", want, s.Source)
		}
		if s.Locked {
			t.Errorf("synonym %q locked = true, want false (本体补充可编辑)", want)
		}
	}
}

func TestGovernanceFieldDetailNotFound(t *testing.T) {
	svc, _, _ := newGovernanceSvc(t)
	_, err := svc.GetFieldDetail(context.Background(), "NoSuchEntity")
	if err == nil {
		t.Fatal("expected error for unknown entity")
	}
}

func TestGovernanceFieldMappingStatus(t *testing.T) {
	svc, store, _ := newGovernanceSvc(t)
	store.UpsertMapping(context.Background(), "CheckRecord", "1.0", "tester", &schema.SourceMappingDef{
		Key: "ds-ducha-01", BindsEntity: "CheckRecord",
		FieldMap: map[string]string{"CHECK_REASON": "CHECK_REASON"},
	})

	resp, _ := svc.GetFieldDetail(context.Background(), "CheckRecord")
	for _, f := range resp.Fields {
		switch f.Name {
		case "CHECK_REASON":
			if f.Status != "ok" || f.MappedTo == nil {
				t.Errorf("CHECK_REASON status=%q mappedTo=%v, want ok+non-nil", f.Status, f.MappedTo)
			}
		case "GUID0":
			if f.Status != "none" || f.MappedTo != nil {
				t.Errorf("GUID0 status=%q mappedTo=%v, want none+nil", f.Status, f.MappedTo)
			}
		}
	}
}
