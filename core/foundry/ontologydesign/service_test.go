package ontologydesign

import (
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func exampleModel() *schema.OntologyModel {
	return &schema.OntologyModel{Domain: "sales", Version: "1", EntityTypes: map[string]schema.EntityTypeDef{
		"Company": {Alias: "企业", IdentityFields: []string{"code"}, Properties: map[string]schema.PropertyDef{
			"code":    {Type: "string", Required: true},
			"contact": {Type: "string", Cardinality: schema.CardinalityOptional, Semantic: &schema.SemanticDef{Alias: "联系人", Aliases: []string{"代表人"}, AIUsage: "识别联系人"}},
		}},
		"User": {IdentityFields: []string{"id"}, Properties: map[string]schema.PropertyDef{"id": {Type: "string", Required: true}}},
	}}
}

func openStore(t *testing.T, path string, snap snapshot.Provider) *Service {
	t.Helper()
	db, err := testsupabase.Open(t, path)

	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	s, err := New(t.Context(), db, snap)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
func read(t *testing.T, s *Service, tenant string) *Document {
	t.Helper()
	doc, err := s.Read(t.Context(), tenant)
	if err != nil {
		t.Fatal(err)
	}
	return doc
}
func change(t *testing.T, s *Service, d *Document, c Change) *Document {
	t.Helper()
	c.Base, c.Revision = d.Base, d.Revision
	updated, err := s.Change(t.Context(), "a", "alice", c)
	if err != nil {
		t.Fatalf("change %+v: %v", c, err)
	}
	if updated.Revision != d.Revision+1 {
		t.Errorf("revision went from %d to %d", d.Revision, updated.Revision)
	}
	if actual := read(t, s, "a"); !reflect.DeepEqual(updated, actual) {
		t.Fatalf("database projection differs from response: got %+v want %+v", actual, updated)
	}
	return updated
}
func reject(t *testing.T, s *Service, d *Document, c Change, expected error) {
	t.Helper()
	c.Base, c.Revision = d.Base, d.Revision
	_, err := s.Change(t.Context(), "a", "alice", c)
	if !errors.Is(err, expected) {
		t.Fatalf("change %+v: got %v want %v", c, err, expected)
	}
}

func TestDraftLifecycleAndRoundTrip(t *testing.T) {
	m := exampleModel()
	user := m.EntityTypes["User"]
	user.PropertyGroups = []schema.PropertyGroupDef{}
	m.EntityTypes["User"] = user
	original := schema.CloneOntologyModel(m)
	path := filepath.Join(t.TempDir(), "model.db")
	base := snapshot.NewLive(m)
	s := openStore(t, path, base)
	start := read(t, s, "a")
	if start.Revision != 0 || start.Dirty || start.Relations == nil || start.RemovedEntities == nil || start.RemovedRelations == nil || start.Entities[1].Label != "User" {
		t.Fatal(start)
	}
	create := Change{Kind: "entity", Action: "create", Key: "Order", Label: "订单", PrimaryKey: "id", PrimaryType: "int"}
	d := change(t, s, start, create)
	reject(t, s, start, create, ErrConflict)
	reject(t, s, d, create, ErrInvalid)
	d = change(t, s, d, Change{Kind: "entity", Action: "update", Key: "Order", Label: "业务订单", Description: "已开立订单"})
	d = change(t, s, d, Change{Kind: "property", Action: "create", Owner: "Order", Key: "total", Label: "总价", Type: "float"})
	d = change(t, s, d, Change{Kind: "property", Action: "update", Owner: "Order", Key: "total", Label: "订单金额", Type: "money_fen", Required: true})
	d = change(t, s, d, Change{Kind: "property", Action: "update", Owner: "Company", Key: "contact", Label: "主要联系人", Type: "string", Required: true})
	d = change(t, s, d, Change{Kind: "relation", Action: "create", Key: "buyer", Label: "买方", Source: "Order", Target: "Company", Cardinality: "N:1",
		Direction: relationText("directed"), ForwardLabel: relationText("买方为"), ReverseLabel: relationText("下单")})
	d = change(t, s, d, Change{Kind: "relation", Action: "update", Key: "buyer", Label: "购买人", Source: "Order", Target: "User", Cardinality: "1:1"})
	if !d.Dirty || !d.Relations[0].Changed || d.Relations[0].Target != "User" || d.Entities[1].Label != "业务订单" || d.Entities[1].Properties[1].Type != "money_fen" {
		t.Fatalf("wrong draft %+v", d)
	}
	reject(t, s, d, Change{Kind: "entity", Action: "delete", Key: "Order"}, ErrInvalid)
	reject(t, s, d, Change{Kind: "property", Action: "delete", Owner: "Order", Key: "id"}, ErrInvalid)
	reject(t, s, d, Change{Kind: "property", Action: "update", Owner: "Order", Key: "id", Type: "string", Required: true}, ErrInvalid)
	reject(t, s, d, Change{Kind: "relation", Action: "update", Key: "buyer", Label: "购买人", Source: "User", Target: "Ghost", Cardinality: "N:1"}, ErrInvalid)
	if !reflect.DeepEqual(read(t, s, "b"), start) {
		t.Fatal("another tenant inherited edits")
	}
	if err := s.db.Raw().Close(); err != nil {
		t.Fatal(err)
	}
	s = openStore(t, path, base)
	if !reflect.DeepEqual(d, read(t, s, "a")) {
		t.Fatal("restart lost draft")
	}
	raw, err := s.Export(t.Context(), "a", d.Base, d.Revision)
	if err != nil {
		t.Fatal(err)
	}
	exported, err := loader.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	contact := exported.EntityTypes["Company"].Properties["contact"]
	if contact.Semantic.AIUsage != "识别联系人" || contact.Semantic.Aliases[0] != "代表人" || !contact.Required || contact.Cardinality != schema.CardinalityOne || exported.EntityTypes["Order"].Properties["total"].Type != "money_fen" {
		t.Fatal("lost advanced fields on export")
	}
	d = change(t, s, d, Change{Kind: "relation", Action: "delete", Key: "buyer"})
	d = change(t, s, d, Change{Kind: "property", Action: "delete", Owner: "Order", Key: "total"})
	d = change(t, s, d, Change{Kind: "entity", Action: "delete", Key: "Order"})
	d = change(t, s, d, Change{Kind: "entity", Action: "delete", Key: "User"})
	if !reflect.DeepEqual(d.RemovedEntities, []string{"User"}) {
		t.Fatal(d.RemovedEntities)
	}
	reset := change(t, s, d, Change{Action: "reset"})
	if reset.Dirty || len(reset.RemovedEntities) > 0 || !reflect.DeepEqual(m, original) {
		t.Fatal("reset damaged the published model or retained draft edits")
	}
	reject(t, s, d, create, ErrConflict)
}

func TestDraftRejectsBadChangesAndDependencies(t *testing.T) {
	m := exampleModel()
	m.Relations = []schema.RelationDef{{Type: "owns", SourceEntity: "User", TargetEntity: "Company", Cardinality: "1:N"}}
	m.Logic = []schema.LogicDef{{ID: "check", Intent: "require contact", LogicType: "validation", AppliesTo: "Company", Reads: []string{"owns"}, Expression: "contact != ''"}}
	s := openStore(t, ":memory:", snapshot.NewLive(m))
	d := read(t, s, "a")
	for _, c := range []Change{
		{Kind: "property", Action: "delete", Key: "contact", Owner: "Company"},
		{Kind: "property", Action: "update", Key: "contact", Owner: "Company", Type: "int"},
		{Kind: "property", Action: "create", Key: "notes", Owner: "Company", Label: "注释", Type: "unknown"},
		{Kind: "relation", Action: "create", Key: "other", Label: "独立关系", Source: "Company", Target: "Ghost", Cardinality: "1:N"},
		{Kind: "relation", Action: "delete", Key: "owns"},
		{Kind: "entity", Action: "create", Key: "invalid-key", Label: "无效标识", PrimaryKey: "id"},
		{Kind: "entity", Action: "create", Key: "DDCase", Label: "案卷", PrimaryKey: "id"},
		{Kind: "entity", Action: "delete", Key: "Company"},
		{Kind: "entity", Action: "update", Key: "Company", PrimaryKey: "contact"},
		{Action: "unhandled"},
	} {
		reject(t, s, d, c, ErrInvalid)
	}
	reject(t, s, d, Change{Kind: "entity", Action: "delete", Key: "Ghost"}, ErrNotFound)
	if !reflect.DeepEqual(d, read(t, s, "a")) {
		t.Fatal("invalid edits changed persistent state")
	}
}

func TestDraftFollowsSnapshotContent(t *testing.T) {
	m := exampleModel()
	m.Relations = []schema.RelationDef{{Type: "owns", SourceEntity: "User", TargetEntity: "Company", Cardinality: "1:N"}}
	live := snapshot.NewLive(m)
	s := openStore(t, ":memory:", live)
	first := read(t, s, "a")
	d := change(t, s, first, Change{Kind: "relation", Action: "delete", Key: "owns"})
	if !d.Dirty || !reflect.DeepEqual(d.RemovedRelations, []string{"owns"}) {
		t.Fatal(d)
	}
	next := schema.CloneOntologyModel(m)
	next.Description = "another pack with same domain and version"
	live.SetModel(next)
	if other := read(t, s, "a"); other.Dirty || other.Base == d.Base || other.Revision != 0 {
		t.Fatal("reused mismatched draft")
	}
	reject(t, s, d, Change{Action: "reset"}, ErrConflict)
	live.SetModel(m)
	if !reflect.DeepEqual(read(t, s, "a"), d) {
		t.Fatal("old draft missing after reactivation")
	}
}

func TestConcurrentChangeOneWinner(t *testing.T) {
	s := openStore(t, ":memory:", snapshot.NewLive(exampleModel()))
	for round := 0; round < 2; round++ {
		d := read(t, s, "a")
		results := make(chan error, 2)
		for _, name := range []string{"one", "two"} {
			go func() {
				_, err := s.Change(t.Context(), "a", name, Change{Base: d.Base, Revision: d.Revision, Action: "update", Kind: "entity", Key: "Company", Label: name})
				results <- err
			}()
		}
		a, b := <-results, <-results
		if !(a == nil && errors.Is(b, ErrConflict) || b == nil && errors.Is(a, ErrConflict)) {
			t.Fatalf("race: %v / %v", a, b)
		}
		if got := read(t, s, "a"); got.Revision != round+1 {
			t.Fatal(got)
		}
	}
}

func TestCreditModelDraft(t *testing.T) {
	m, err := loader.LoadYAML("../../ontology/testdata/model_packs/corporate_credit_dd/ontology.yaml")
	if err != nil {
		t.Fatal(err)
	}
	model := schema.CloneOntologyModel(m)
	s := openStore(t, ":memory:", snapshot.NewLive(m))
	d := read(t, s, "a")
	d = change(t, s, d, Change{Kind: "entity", Action: "create", Key: "Vendor", Label: "供应商", PrimaryKey: "id"})
	reject(t, s, d, Change{Kind: "property", Action: "delete", Owner: "FinancialSnapshot", Key: "audited_revenue_cny"}, ErrInvalid)
	reject(t, s, d, Change{Kind: "entity", Action: "delete", Key: "Organization"}, ErrInvalid)
	reject(t, s, d, Change{Kind: "relation", Action: "delete", Key: "equity_holding"}, ErrInvalid)
	raw, err := s.Export(t.Context(), "a", d.Base, d.Revision)
	if err != nil {
		t.Fatal(err)
	}
	after, err := loader.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(after.EntityTypes) != len(m.EntityTypes)+1 || after.EntityTypes["Vendor"].ConflictStrategy != schema.ConflictStrategyHumanReview || after.Interfaces[0].Name != m.Interfaces[0].Name || !reflect.DeepEqual(model, m) {
		t.Fatal("fixture drift")
	}
}

func TestExportRejectsEmbeddedCredential(t *testing.T) {
	m := exampleModel()
	e := m.EntityTypes["User"]
	e.BoundMappings = []schema.SourceMappingDef{{Key: "source", BindsEntity: "User", Descriptor: map[string]string{"api_key": "mock-secret"}}}
	m.EntityTypes["User"] = e
	s := openStore(t, ":memory:", snapshot.NewLive(m))
	d := read(t, s, "a")
	raw, err := s.Export(t.Context(), "a", d.Base, d.Revision)
	if !errors.Is(err, ErrInvalid) || len(raw) != 0 || strings.Contains(err.Error(), "mock-secret") {
		t.Fatalf("unexpected export or error: %s %v", raw, err)
	}
}

func TestExternalReferencesProtectDraft(t *testing.T) {
	cases := []struct {
		name  string
		setup func(*schema.OntologyModel)
	}{
		{"接口字段", func(m *schema.OntologyModel) {
			m.Interfaces = []schema.InterfaceDef{{Name: "Provider", Implementations: []schema.InterfaceImplDef{{EntityType: "Company", PropertyBindings: map[string]string{"name": "contact"}}}}}
		}},
		{"数据映射", func(m *schema.OntologyModel) {
			e := m.EntityTypes["Company"]
			e.BoundMappings = []schema.SourceMappingDef{{Key: "erp", BindsEntity: "Company", FieldMap: map[string]string{"salesperson": "contact"}}}
			m.EntityTypes["Company"] = e
		}},
		{"模型任务", func(m *schema.OntologyModel) {
			m.ModelVersions = []schema.ModelVersionDef{{ID: "v1", CapabilityProfiles: []schema.ModelCapabilityProfileDef{{ID: "profile", EntityTypes: []string{"Company"}, Properties: []string{"contact"}}}}}
		}},
		{"动作条件", func(m *schema.OntologyModel) {
			m.Actions = []schema.ActionDef{{ID: "issue", TargetEntity: "Company", Preconditions: []string{"contact != ''"}}}
		}},
		{"时态字段", func(m *schema.OntologyModel) {
			e := m.EntityTypes["Company"]
			p := e.Properties["code"]
			p.Temporality.RecordedAtField = "contact"
			e.Properties["code"] = p
		}},
		{"函数", func(m *schema.OntologyModel) {
			m.Functions = []schema.FunctionSpec{{DefinitionEnvelope: schema.DefinitionEnvelope{ID: "lookup"}, AllowedReads: []schema.FunctionReadScope{{ObjectType: "Company", Properties: []string{"contact"}}}}}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := exampleModel()
			tc.setup(m)
			s := openStore(t, ":memory:", snapshot.NewLive(m))
			d := read(t, s, "a")
			reject(t, s, d, Change{Kind: "property", Action: "delete", Owner: "Company", Key: "contact"}, ErrInvalid)
			d = change(t, s, d, Change{Kind: "property", Action: "update", Owner: "Company", Key: "contact", Label: "销售代表", Type: "string"})
			if d.Entities[0].Properties[1].Label != "销售代表" {
				t.Fatal("safe annotation update lost")
			}
		})
	}
}

func TestLegacyCompositeKeyLabels(t *testing.T) {
	m, err := loader.LoadYAML("../../ontology/testdata/model_packs/auto_retail/ontology.yaml")
	if err != nil {
		t.Fatal(err)
	}
	s := openStore(t, ":memory:", snapshot.NewLive(m))
	d := read(t, s, "a")
	for _, name := range m.EntityTypes["VehicleTrim"].IdentityFields {
		reject(t, s, d, Change{Kind: "property", Action: "delete", Owner: "VehicleTrim", Key: name}, ErrInvalid)
	}
	d = change(t, s, d, Change{Kind: "entity", Action: "update", Key: "VehicleTrim", Description: "车系规格"})
	for _, e := range d.Entities {
		if e.Key == "VehicleTrim" {
			if e.Label != "VehicleTrim" || e.Description != "车系规格" || len(e.PrimaryKeys) != 4 {
				t.Fatal(e)
			}
			return
		}
	}
	t.Fatal("missing vehicle trim")
}
