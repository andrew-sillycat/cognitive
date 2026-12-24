package snapshot

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dintal.io/harvest/foundry/datasupply/domain"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type testCatalog struct {
	d     *domain.Dataset
	calls int
}

func (c *testCatalog) Get(_ context.Context, id string) (*domain.Dataset, error) {
	c.calls++
	if c.d != nil && c.d.ID == id {
		return c.d, nil
	}
	return nil, os.ErrNotExist
}
func joinProfile() *domain.Dataset {
	return &domain.Dataset{ID: "links", DataSourceID: "source", Status: domain.StatusParsed, Schema: domain.Schema{Fields: []domain.DatasetField{{Name: "left_id", Type: "string"}, {Name: "right_id", Type: "string"}}}}
}

func TestRelationSourceSwitch(t *testing.T) {
	for _, mode := range []string{"missing", "join_table"} {
		t.Run(mode, func(t *testing.T) {
			dir := testPackDir(t)
			snap := NewLive(loadModelOnce(t, dir))
			old := snap.CurrentModel()
			f, err := os.OpenFile(filepath.Join(dir, "manifest.yaml"), os.O_APPEND|os.O_WRONLY, 0600)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = f.WriteString("relations_file: ontology/relations.yaml\n"); err != nil {
				t.Fatal(err)
			}
			if err = f.Close(); err != nil {
				t.Fatal(err)
			}
			rel := `relations:
  holds:
    alias: 持有
    direction: directed
    source_entity: Organization
    target_entity: Organization
    forward_label: 持有企业
    reverse_label: 持有人
    cardinality: N:M
`
			if mode == "join_table" {
				rel += "    mapping: {mode: join_table, dataset: links, source_field: left_id, target_field: right_id}\n"
			}
			if err := os.WriteFile(filepath.Join(dir, "ontology", "relations.yaml"), []byte(rel), 0600); err != nil {
				t.Fatal(err)
			}
			catalog := &testCatalog{}
			svc := NewModelPackService(newSupabaseTestDB(t), snap, filepath.Dir(dir)).WithRelationCatalog(catalog)
			imp, err := svc.Import(t.Context(), &ImportRequest{Path: dir}, nil)
			if err != nil {
				t.Fatal(err)
			}
			switchPack := func(want bool, detail string) {
				t.Helper()
				res, err := svc.SwitchActive(t.Context(), &SwitchRequest{PackID: imp.PackID})
				if err != nil {
					t.Fatal(err)
				}
				if res.Success != want || res.OldPreserved == want || (snap.CurrentModel() == old) == want {
					t.Fatalf("switch=%+v", res)
				}
				for _, v := range res.Verify {
					if strings.Contains(v.Item, "holds") && strings.Contains(v.Detail, detail) && (v.Status == "pass") == want {
						return
					}
				}
				t.Fatalf("no check matching %q in %+v", detail, res.Verify)
			}
			if mode == "missing" {
				switchPack(false, "生成关联表")
				return
			}
			switchPack(false, "无法验证")
			catalog.d = joinProfile()
			switchPack(true, "0 行")
			catalog.d.Status = domain.StatusSourceDeleted
			response, err := svc.Verify(t.Context())
			if err != nil || response.Items[len(response.Items)-1].Status != "fail" {
				t.Fatalf("stale profile passed: %+v, %v", response, err)
			}
		})
	}
}

func TestRelationSourceProfile(t *testing.T) {
	b := &schema.RelationMappingDef{Mode: "join_table", Dataset: "links", SourceField: "left_id", TargetField: "right_id"}
	r := schema.RelationDef{Type: "holds", Cardinality: "M:N", Mapping: b}
	c := &testCatalog{d: joinProfile()}
	check := func(status, part string) {
		t.Helper()
		m := &schema.OntologyModel{Relations: []schema.RelationDef{r}}
		result := CheckRelationSources(t.Context(), m, c)["holds"]
		if result.Status != status || !strings.Contains(result.Detail, part) {
			t.Fatalf("got %+v, want %s %q", result, status, part)
		}
	}
	check("empty", "0 行")
	b.TargetField = "left_id"
	check("blocked", "不同")
	b.TargetField = "unknown"
	check("blocked", "unknown")
	b.TargetField = "right_id"
	c.d.RowCount = 2
	check("blocked", "样本")
	c.d.Rows = []map[string]string{{"left_id": "a", "right_id": "b"}, {"left_id": "a", "right_id": " "}}
	check("blocked", "第 2 行")
	c.d.Rows[1]["right_id"] = "b"
	check("blocked", "重复")
	r.IdentityProps = []string{"role"}
	check("blocked", "role")
	c.d.Schema.Fields = append(c.d.Schema.Fields, domain.DatasetField{Name: "role"})
	c.d.Rows[0]["role"] = "one"
	c.d.Rows[1]["role"] = "two"
	check("checked", "2 行")
	c.calls = 0
	other := r
	other.Type = "signs"
	CheckRelationSources(t.Context(), &schema.OntologyModel{Relations: []schema.RelationDef{r, other}}, c)
	if c.calls != 1 {
		t.Fatalf("dataset reads %d", c.calls)
	}
	r.Cardinality = "1:N"
	check("", "")
	r.Cardinality = "many_to_many"
	for _, mode := range []string{"manual", "api"} {
		r.Mapping = &schema.RelationMappingDef{Mode: mode}
		check("warning", "")
	}
	for _, mode := range []string{"foreign_key", "direct", "backing_object", "unconfigured"} {
		r.Mapping = &schema.RelationMappingDef{Mode: mode}
		check("blocked", "")
	}
}
func TestRelationBackingObjectActivation(t *testing.T) {
	b := &schema.RelationMappingDef{Mode: "backing_object", BridgeEntity: "Membership", SourceLink: "person", TargetLink: "team"}
	m := &schema.OntologyModel{EntityTypes: map[string]schema.EntityTypeDef{"Membership": {}, "Person": {}, "Team": {}}, Relations: []schema.RelationDef{
		{Type: "members", SourceEntity: "Person", TargetEntity: "Team", Cardinality: "M:N", Mapping: b},
		{Type: "person", SourceEntity: "Membership", TargetEntity: "Person", Cardinality: "many_to_one"},
		{Type: "team", SourceEntity: "Membership", TargetEntity: "Team", Cardinality: "N:1"},
	}}
	svc := &ModelPackService{}
	verify := func(want string) {
		t.Helper()
		items := svc.verifyModel(t.Context(), m)
		if items[len(items)-1].Status != want {
			t.Fatalf("want %s: %+v", want, items)
		}
	}
	verify("pass")
	b.TargetLink = "person"
	verify("fail")
	b.TargetLink = "team"
	m.Relations[2].TargetEntity = "Person"
	verify("fail")
	m.Relations = m.Relations[:2]
	verify("fail")
	m.Relations[0].Mapping = nil
	m.Relations[0].Derivation.Mode = "rule"
	verify("wait")
}
