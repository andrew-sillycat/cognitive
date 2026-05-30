package intent

import (
	"context"
	"testing"

	"dintal.io/ontology/registry"
	"dintal.io/ontology/schema"
)

// fakeRegistry 仅供 LoadEntityInstances 单测使用。Get/Put/Find/Delete 不实现。
type fakeRegistry struct {
	byType map[string][]*registry.Entity
}

func (f *fakeRegistry) Get(_ context.Context, _ string) (*registry.Entity, error) {
	return nil, nil
}
func (f *fakeRegistry) Put(_ context.Context, _ *registry.Entity) error { return nil }
func (f *fakeRegistry) FindByIdentity(_ context.Context, _ string, _ map[string]any) (*registry.Entity, error) {
	return nil, nil
}
func (f *fakeRegistry) Delete(_ context.Context, _ string) error { return nil }
func (f *fakeRegistry) Query(_ context.Context, filter registry.EntityFilter) ([]*registry.Entity, error) {
	all := f.byType[filter.EntityType]
	from := filter.Offset
	if from > len(all) {
		from = len(all)
	}
	to := from + filter.Limit
	if filter.Limit <= 0 || to > len(all) {
		to = len(all)
	}
	return all[from:to], nil
}

func makeModel(types ...string) *schema.OntologyModel {
	m := &schema.OntologyModel{EntityTypes: map[string]schema.EntityTypeDef{}}
	for _, t := range types {
		m.EntityTypes[t] = schema.EntityTypeDef{}
	}
	return m
}

func TestLoadEntityInstances_PopulatesEntityNamesWithID(t *testing.T) {
	store := &fakeRegistry{byType: map[string][]*registry.Entity{
		"Process": {
			{ID: "i-P-01", EntityType: "Process", Props: map[string]any{"name": "员工差旅费报销流程"}},
		},
		"Activity": {
			{ID: "i-A-01", EntityType: "Activity", Props: map[string]any{"name": "提交出差申请"}},
			{ID: "i-A-02", EntityType: "Activity", Props: map[string]any{"name": "财务部二级审核"}},
		},
	}}
	idx := BuildMatchIndex(makeModel("Process", "Activity"))
	if err := LoadEntityInstances(context.Background(), idx, makeModel("Process", "Activity"), store, "", 100); err != nil {
		t.Fatalf("LoadEntityInstances: %v", err)
	}
	if got, want := len(idx.EntityNames), 3; got != want {
		t.Fatalf("EntityNames len = %d, want %d", got, want)
	}
	rec := idx.EntityNames["员工差旅费报销流程"]
	if rec["entity_type"] != "Process" || rec["id"] != "i-P-01" {
		t.Errorf("员工差旅费报销流程 record = %+v", rec)
	}
	if idx.EntityNames["提交出差申请"]["id"] != "i-A-01" {
		t.Errorf("提交出差申请 id missing or wrong: %+v", idx.EntityNames["提交出差申请"])
	}
}

func TestLoadEntityInstances_LastWinsOnDuplicate(t *testing.T) {
	store := &fakeRegistry{byType: map[string][]*registry.Entity{
		"Process": {{ID: "p-1", EntityType: "Process", Props: map[string]any{"name": "审批"}}},
		"Action":  {{ID: "a-1", EntityType: "Action", Props: map[string]any{"name": "审批"}}},
	}}
	idx := BuildMatchIndex(makeModel("Process", "Action"))
	if err := LoadEntityInstances(context.Background(), idx, makeModel("Process", "Action"), store, "", 100); err != nil {
		t.Fatalf("LoadEntityInstances: %v", err)
	}
	rec, ok := idx.EntityNames["审批"]
	if !ok {
		t.Fatal("审批 not registered")
	}
	gotType := rec["entity_type"].(string)
	if gotType != "Process" && gotType != "Action" {
		t.Errorf("审批 entity_type = %s, want Process or Action", gotType)
	}
	// 不强制顺序——map 迭代不稳定。只需要保证一条最后赢就行。
}

func TestLoadEntityInstances_FallbackNamePicker(t *testing.T) {
	store := &fakeRegistry{byType: map[string][]*registry.Entity{
		"Process": {
			{ID: "i-P-noname", EntityType: "Process", IdentityFields: map[string]any{"code": "P_FOO"}},
			{ID: "i-P-bare", EntityType: "Process"},
		},
	}}
	idx := BuildMatchIndex(makeModel("Process"))
	if err := LoadEntityInstances(context.Background(), idx, makeModel("Process"), store, "", 100); err != nil {
		t.Fatalf("LoadEntityInstances: %v", err)
	}
	if rec := idx.EntityNames["P_FOO"]; rec["id"] != "i-P-noname" {
		t.Errorf("P_FOO fallback to identity_fields.code failed: %+v", rec)
	}
	if rec := idx.EntityNames["i-P-bare"]; rec["id"] != "i-P-bare" {
		t.Errorf("bare entity fallback to ID failed: %+v", rec)
	}
}

func TestLoadEntityInstances_PaginatesPastSinglePage(t *testing.T) {
	entities := make([]*registry.Entity, 0, 12)
	for i := 0; i < 12; i++ {
		entities = append(entities, &registry.Entity{
			ID:         "i-" + string(rune('a'+i)),
			EntityType: "Process",
			Props:      map[string]any{"name": "name-" + string(rune('a'+i))},
		})
	}
	store := &fakeRegistry{byType: map[string][]*registry.Entity{"Process": entities}}
	idx := BuildMatchIndex(makeModel("Process"))
	if err := LoadEntityInstances(context.Background(), idx, makeModel("Process"), store, "", 5); err != nil {
		t.Fatalf("LoadEntityInstances: %v", err)
	}
	if got, want := len(idx.EntityNames), 12; got != want {
		t.Errorf("paginated load got %d names, want %d", got, want)
	}
}

func TestRuleMatch_FillsEntityRefIDFromInstance(t *testing.T) {
	idx := BuildMatchIndex(makeModel("Process"))
	idx.EntityNames["员工差旅费报销流程"] = map[string]any{
		"entity_type": "Process",
		"id":          "i-P-01",
	}
	intent := RuleMatch("查询 员工差旅费报销流程 谁负责", idx)
	if len(intent.Entities) == 0 {
		t.Fatal("RuleMatch did not pick up the instance")
	}
	got := intent.Entities[0]
	if got.Type != "Process" || got.ID != "i-P-01" || got.Name != "员工差旅费报销流程" {
		t.Errorf("EntityRef = %+v, want Type=Process ID=i-P-01 Name=员工差旅费报销流程", got)
	}
}
