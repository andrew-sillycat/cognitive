package ontologydesign

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/ontology/loader"
	"dintal.io/ontology/schema"
)

func leaseObject() Change {
	return Change{
		Kind: "entity", Action: "create", Key: "Lease", Label: "租约",
		PrimaryKey: "lease_id", PrimaryDisplay: "title", DataSource: "due_diligence_lease_register",
		Properties: []Property{
			{Key: "lease_id", Label: "租约编号", Type: "string", Required: true, SourceColumn: "合同.编号"},
			{Key: "title", Label: "标题", Type: "text", SourceColumn: "租约 名称"},
			{Key: "rent", Label: "年租金", Type: "money_fen", SourceColumn: "年租金-分"},
			{Key: "note", Label: "备注", Type: "string"},
		},
	}
}

func TestObjectWizardDraftRoundTrip(t *testing.T) {
	m, err := loader.LoadYAML("../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml")
	if err != nil {
		t.Fatal(err)
	}
	live := snapshot.NewLive(m)
	path := filepath.Join(t.TempDir(), "model.db")
	s := openStore(t, path, live)
	start := read(t, s, "a")
	if !start.ObjectWizard {
		t.Fatal("missing wizard capability")
	}
	input := leaseObject()
	input.Properties = append(input.Properties, Property{Key: "info", Label: "租约信息", Type: "struct", StructRef: "CollateralLeaseInfo"})
	d := change(t, s, start, input)
	if _, exists := m.EntityTypes[input.Key]; exists || !reflect.DeepEqual(read(t, s, "b"), start) {
		t.Fatal("draft affected another tenant or the published model")
	}
	if err := s.db.Raw().Close(); err != nil {
		t.Fatal(err)
	}
	s = openStore(t, path, live)
	if !reflect.DeepEqual(read(t, s, "a"), d) {
		t.Fatal("lost draft after restart")
	}
	raw, err := s.Export(t.Context(), "a", d.Base, d.Revision)
	if err != nil {
		t.Fatal(err)
	}
	exported, err := loader.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	e := exported.EntityTypes[input.Key]
	if e.PrimaryDisplay != "title" || !reflect.DeepEqual(e.IdentityFields, []string{"lease_id"}) || len(e.BoundMappings) != 1 || e.Properties["info"].StructRef != "CollateralLeaseInfo" {
		t.Fatalf("invalid object: %+v", e)
	}
	b := e.BoundMappings[0]
	if b.Key != input.DataSource || b.BindsEntity != input.Key || !reflect.DeepEqual(b.IdentityMap, map[string]string{"合同.编号": "lease_id"}) ||
		!reflect.DeepEqual(b.FieldMap, map[string]string{"合同.编号": "lease_id", "租约 名称": "title", "年租金-分": "rent"}) ||
		e.Properties["rent"].Supply.Descriptor["source_ref"] != b.Key || e.Properties["note"].Supply.Kind == schema.SupplySourced {
		t.Fatalf("inconsistent source mapping: %+v", b)
	}
	reject(t, s, d, Change{Kind: "property", Action: "delete", Owner: "Lease", Key: "rent"}, ErrInvalid)
	reject(t, s, d, Change{Kind: "property", Action: "update", Owner: "Lease", Key: "rent", Type: "string"}, ErrInvalid)
	// The title is protected even when it has no source mapping.
	manual := leaseObject()
	manual.Key, manual.DataSource = "ManualLease", ""
	for i := range manual.Properties {
		manual.Properties[i].SourceColumn = ""
	}
	d = change(t, s, d, manual)
	reject(t, s, d, Change{Kind: "property", Action: "delete", Owner: "ManualLease", Key: "title"}, ErrInvalid)
	d = change(t, s, d, Change{Kind: "property", Action: "delete", Owner: "ManualLease", Key: "rent"})
	change(t, s, d, Change{Kind: "entity", Action: "create", Key: "Ticket", Label: "标号", PrimaryKey: "id", PrimaryDisplay: "id", Properties: []Property{{Key: "id", Label: "编号", Type: "int", Required: true}}})
}

func TestObjectWizardRejectsPartialChanges(t *testing.T) {
	s := openStore(t, ":memory:", snapshot.NewLive(exampleModel()))
	d := read(t, s, "a")
	for name, edit := range map[string]func(*Change){
		"missing primary key":    func(c *Change) { c.Properties = c.Properties[1:] },
		"optional primary key":   func(c *Change) { c.Properties[0].Required = false },
		"key type mismatch":      func(c *Change) { c.PrimaryType = "int" },
		"primary type":           func(c *Change) { c.Properties[0].Type = "text" },
		"empty property list":    func(c *Change) { c.Properties = []Property{} },
		"missing title":          func(c *Change) { c.PrimaryDisplay = "nonexistent" },
		"title type":             func(c *Change) { c.PrimaryDisplay = "rent" },
		"bad dataset":            func(c *Change) { c.DataSource = "https://untrusted" },
		"columns without source": func(c *Change) { c.DataSource = "" },
		"unbound primary":        func(c *Change) { c.Properties[0].SourceColumn = "" },
		"column duplicate":       func(c *Change) { c.Properties[3].SourceColumn = " 合同.编号 " },
		"column control chars":   func(c *Change) { c.Properties[3].SourceColumn = "x\ny" },
		"property duplicate":     func(c *Change) { c.Properties[3].Key = "title" },
		"property key":           func(c *Change) { c.Properties[3].Key = "bad.field" },
		"property type":          func(c *Change) { c.Properties[3].Type = "unknown" },
		"struct reference":       func(c *Change) { c.Properties[3].Type = "struct"; c.Properties[3].StructRef = "Unknown" },
		"label":                  func(c *Change) { c.Properties[3].Label = strings.Repeat("长", 257) },
		"unexpected update":      func(c *Change) { c.Action = "update"; c.Key = "Company" },
	} {
		t.Run(name, func(t *testing.T) {
			c := leaseObject()
			edit(&c)
			reject(t, s, d, c, ErrInvalid)
		})
	}
	if !reflect.DeepEqual(d, read(t, s, "a")) {
		t.Fatal("rejected batch left partial changes")
	}
}

func TestObjectWizardProjectionOmitsDescriptors(t *testing.T) {
	m := exampleModel()
	e := m.EntityTypes["Company"]
	e.BoundMappings = []schema.SourceMappingDef{{Key: "erp", Descriptor: map[string]string{"password": "mock-secret"}, FieldMap: map[string]string{"office": "contact"}}}
	m.EntityTypes["Company"] = e
	doc := read(t, openStore(t, ":memory:", snapshot.NewLive(m)), "a")
	b, err := json.Marshal(doc)
	if err != nil || strings.Contains(string(b), "mock-secret") || !strings.Contains(string(b), `"source_column":"office"`) {
		t.Fatalf("source projection was unsafe or incomplete: %v", err)
	}
}

func TestSourceFieldsPersistAcrossDraftReload(t *testing.T) {
	m, err := loader.LoadYAML("../../testing/reference-ontology/ontology.yaml")
	if err != nil {
		t.Fatal(err)
	}
	snap := snapshot.NewLive(m)
	path := filepath.Join(t.TempDir(), "source.db")
	s := openStore(t, path, snap)
	input := leaseObject()
	fields := map[string]string{"currency": "币种", "amount_fen": "金额分"}
	input.Properties = append(input.Properties, Property{Key: "deposit", Label: "押金", Type: "struct", StructRef: "Money", SourceFields: fields}, Property{Key: "leases", Label: "记录", Type: "struct[]", StructRef: "LeaseInfo", SourceColumn: "记录JSON"})
	d := change(t, s, read(t, s, "a"), input)
	if err := s.db.Raw().Close(); err != nil {
		t.Fatal(err)
	}
	s = openStore(t, path, snap)
	reloaded := read(t, s, "a")
	if !reflect.DeepEqual(d, reloaded) {
		t.Fatal("draft changed after reopening")
	}
	var count int
	for _, e := range reloaded.Entities {
		if e.Key == input.Key {
			for _, p := range e.Properties {
				if p.Key == "deposit" && reflect.DeepEqual(p.SourceFields, fields) {
					count++
				}
				if p.Key == "leases" && p.SourceColumn == "记录JSON" {
					count++
				}
			}
		}
	}
	if count != 2 {
		t.Fatal("missing composite mappings")
	}
	raw, err := s.Export(t.Context(), "a", d.Base, d.Revision)
	if err != nil {
		t.Fatal(err)
	}
	exported, err := loader.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if exported.EntityTypes["Lease"].BoundMappings[0].FieldMap["金额分"] != "deposit.amount_fen" {
		t.Fatal("missing subpath")
	}
}
