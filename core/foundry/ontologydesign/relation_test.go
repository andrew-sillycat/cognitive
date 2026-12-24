package ontologydesign

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func relationText(value string) *string { return &value }

func membership() Change {
	return Change{Action: "create", Kind: "relation", Key: "membership", Label: "任职", Source: "User", Target: "Company", Cardinality: "M:N",
		Direction: relationText("directed"), ForwardLabel: relationText("任职于"), ReverseLabel: relationText("聘任")}
}

func TestRelationDesignRoundTrip(t *testing.T) {
	m := exampleModel()
	s := openStore(t, ":memory:", snapshot.NewLive(m))
	base := read(t, s, "a")
	if !base.RelationDesign || !base.RelationContract {
		t.Fatal("missing relation design or contract capability")
	}
	var create Change
	decoder := json.NewDecoder(strings.NewReader(`{
		"kind":"relation", "action":"create", "key":"membership", "label":"任职",
		"source":"User", "target":"Company", "cardinality":"M:N", "direction":"directed",
		"forward_label":"任职于", "reverse_label":"聘任", "forward_api":"employers", "reverse_api":"employees",
		"mapping":{"mode":"join_table","dataset":"8d5-3e6.assignments","source_field":"人员 ID","target_field":"企业代码"},
		"timeline":true, "identity_props":["role","start"],
		"relation_properties":[
			{"name":"role","type":"enum","enum":["董事","经理"],"required":true},
			{"name":"start","type":"date","required":true},
			{"name":"salary","type":"struct","struct_ref":"Money","description":"年薪"}
		]
	}`))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&create); err != nil {
		t.Fatal(err)
	}
	d := change(t, s, base, create)
	reject(t, s, base, create, ErrConflict)
	if !reflect.DeepEqual(read(t, s, "other"), base) || len(m.Relations) != 0 {
		t.Fatal("relation escaped the tenant draft")
	}
	r := d.Relations[0]
	if !r.Changed || r.ReadOnly || !r.Timeline || r.Direction != "directed" || r.ForwardLabel != "任职于" || r.ReverseLabel != "聘任" ||
		r.ForwardAPI != "employers" || r.ReverseAPI != "employees" || !reflect.DeepEqual(create.Mapping, r.Mapping) ||
		!reflect.DeepEqual(create.RelationProperties, r.RelationProperties) || !slices.Equal(create.IdentityProps, r.IdentityProps) {
		t.Fatalf("unfaithful projection: %+v", r)
	}
	oldEditor := membership()
	oldEditor.Action, oldEditor.Label = "update", "高管任职"
	oldEditor.Direction, oldEditor.ForwardLabel, oldEditor.ReverseLabel = nil, nil, nil
	d = change(t, s, d, oldEditor)
	r.Label = oldEditor.Label
	if !reflect.DeepEqual(d.Relations[0], r) {
		t.Fatalf("legacy edit dropped fields: %+v", d.Relations[0])
	}
	raw, err := s.Export(t.Context(), "a", d.Base, d.Revision)
	if err != nil {
		t.Fatal(err)
	}
	exported, err := loader.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	got := exported.Relations[0]
	if got.Direction != r.Direction || got.ForwardLabel != r.ForwardLabel || got.ReverseLabel != r.ReverseLabel ||
		got.ForwardAPI != r.ForwardAPI || got.ReverseAPI != r.ReverseAPI ||
		!reflect.DeepEqual(got.Mapping, create.Mapping) || !got.Timeline || !slices.Equal(got.IdentityProps, r.IdentityProps) ||
		len(got.Properties) != 3 || !reflect.DeepEqual(got.Properties[0], schema.RelationPropDef(r.RelationProperties[0])) ||
		got.Properties[2].StructRef != "Money" {
		t.Fatalf("lossy export: %s", raw)
	}
	update := oldEditor
	update.Cardinality = "1:N"
	reject(t, s, d, update, ErrInvalid) // omitted join table must still be valid
	update = oldEditor
	update.RelationProperties = []RelationProperty{}
	reject(t, s, d, update, ErrInvalid) // removing both identity fields without clearing the key
	if err := json.Unmarshal([]byte(`{"identity_props":[],"timeline":false,"mapping":{"mode":"direct"},"reverse_api":""}`), &update); err != nil {
		t.Fatal(err)
	}
	d = change(t, s, d, update)
	if v := d.Relations[0]; len(v.IdentityProps)+len(v.RelationProperties) != 0 || v.Timeline || v.Mapping.Mode != "direct" || v.ReverseAPI != "" || v.ForwardAPI != "employers" {
		t.Fatalf("failed to clear fields: %+v", v)
	}
	if reset := change(t, s, d, Change{Action: "reset"}); reset.Dirty || len(reset.Relations) != 0 {
		t.Fatal(reset)
	}
}

func TestRequiredRelationDefinition(t *testing.T) {
	s := openStore(t, ":memory:", snapshot.NewLive(exampleModel()))
	d := read(t, s, "a")
	for _, action := range []string{"create", "update"} {
		for _, invalidate := range []func(*Change){
			func(c *Change) { c.Key = "" },
			func(c *Change) { c.Label = " " },
			func(c *Change) { c.Source = "" },
			func(c *Change) { c.Target = "" },
			func(c *Change) { c.Cardinality = "" },
			func(c *Change) { c.Cardinality = "unknown" },
			func(c *Change) { c.Direction = relationText(" ") },
			func(c *Change) { c.Direction = relationText("unknown") },
			func(c *Change) { c.ForwardLabel = relationText(" ") },
			func(c *Change) { c.ReverseLabel = relationText("") },
		} {
			c := membership()
			c.Action = action
			invalidate(&c)
			reject(t, s, d, c, ErrInvalid)
		}
		c := membership()
		c.Action = action
		if action == "update" {
			c.Direction = relationText("undirected")
		}
		d = change(t, s, d, c)
		if d.Relations[0].Direction != *c.Direction {
			t.Fatal("saved direction missing")
		}
	}
	reject(t, s, d, Change{Kind: "entity", Action: "update", Key: "Company", Direction: relationText("directed")}, ErrInvalid)
}

func TestExportRejectsAmbiguousOrDanglingRelations(t *testing.T) {
	rel := schema.RelationDef{Type: "membership", Alias: "任职", SourceEntity: "User", TargetEntity: "Company", Direction: "directed", Cardinality: "M:N", ForwardLabel: "任职于", ReverseLabel: "聘任"}
	dangling, ambiguous := rel, rel
	dangling.TargetEntity = "Missing"
	ambiguous.SourceEntity, ambiguous.SourceTypes = "", []string{"User", "User"}
	for issue, relations := range map[string][]schema.RelationDef{
		"type_duplicate":   {rel, rel},
		"target_dangling":  {dangling},
		"source_duplicate": {ambiguous},
	} {
		t.Run(issue, func(t *testing.T) {
			m := exampleModel()
			m.Relations = relations
			s := openStore(t, ":memory:", snapshot.NewLive(m))
			d := read(t, s, "a")
			if b, err := s.Export(t.Context(), "a", d.Base, d.Revision); !errors.Is(err, ErrInvalid) || len(b) > 0 || !strings.Contains(err.Error(), "[relation."+issue+"]") {
				t.Fatalf("invalid export: %s %v", b, err)
			}
		})
	}
}

func TestIncompleteLegacyRelationRequiresRepair(t *testing.T) {
	m := exampleModel()
	m.Relations = []schema.RelationDef{{Type: "membership", SourceEntity: "User", TargetEntity: "Company", Cardinality: "unknown"}}
	s := openStore(t, ":memory:", snapshot.NewLive(m))
	d := read(t, s, "a")
	if r := d.Relations[0]; r.Label != "" || r.Direction != "" || r.ForwardLabel != "" || r.ReverseLabel != "" {
		t.Fatalf("invented a missing definition: %+v", r)
	}
	if raw, err := s.Export(t.Context(), "a", d.Base, d.Revision); !errors.Is(err, ErrInvalid) || len(raw) != 0 {
		t.Fatalf("incomplete relation exported: %s %v", raw, err)
	}
	c := membership()
	c.Action = "update"
	stale := c
	stale.Direction, stale.ForwardLabel, stale.ReverseLabel = nil, nil, nil
	reject(t, s, d, stale, ErrInvalid)
	stale = c
	stale.Cardinality = d.Relations[0].Cardinality
	reject(t, s, d, stale, ErrInvalid)
	d = change(t, s, d, c)
	if _, err := s.Export(t.Context(), "a", d.Base, d.Revision); err != nil {
		t.Fatal(err)
	}
}

func TestRelationInvalidContract(t *testing.T) {
	s := openStore(t, ":memory:", snapshot.NewLive(exampleModel()))
	d := read(t, s, "a")
	for _, mapping := range []schema.RelationMappingDef{
		{Mode: "unknown"},
		{Mode: "direct", Dataset: "x"},
		{Mode: "join_table", Dataset: "records", SourceField: "user_id", TargetField: "user_id"},
		{Mode: "join_table", Dataset: "records", SourceField: "id"},
		{Mode: "join_table", Dataset: "records", SourceField: "id", TargetField: "id;query"},
		{Mode: "join_table", Dataset: "https://server", SourceField: "a", TargetField: "b"},
		{Mode: "join_table", Dataset: "records", SourceField: "a", TargetField: "b", BridgeEntity: "Company"},
		{Mode: "foreign_key", SourceField: "id", TargetField: "code"},
		{Mode: "backing_object", BridgeEntity: "Missing"},
	} {
		c := membership()
		c.Mapping = &mapping
		reject(t, s, d, c, ErrInvalid)
	}
	for _, p := range []RelationProperty{
		{Name: "bad.name", Type: "date"}, {Name: "x", Type: "unknown"}, {Name: "x", Type: "struct", StructRef: "Missing"},
		{Name: "x", Type: "string", StructRef: "Money"}, {Name: "x", Type: "enum"}, {Name: "x", Type: "enum", Enum: []string{"a", "a"}},
		{Name: "x", Type: "date", Enum: []string{"a"}}, {Name: "x", Type: "string", Description: "\x00"},
	} {
		c := membership()
		c.RelationProperties = []RelationProperty{p}
		reject(t, s, d, c, ErrInvalid)
	}
	c := membership()
	c.RelationProperties = []RelationProperty{{Name: "role", Type: "string", Required: true}, {Name: "start", Type: "date"}, {Name: "value", Type: "struct", StructRef: "Money", Required: true}}
	for _, props := range [][]string{{"missing"}, {"role", "role"}, {"start"}, {"value"}} {
		c.IdentityProps = props
		reject(t, s, d, c, ErrInvalid)
	}
	c.IdentityProps = nil
	c.RelationProperties = append(c.RelationProperties, c.RelationProperties[0])
	reject(t, s, d, c, ErrInvalid)
	c = membership()
	for _, api := range []string{"invalid.name", "id", "1name"} {
		c.ForwardAPI = &api
		reject(t, s, d, c, ErrInvalid)
	}
	api := "employers"
	c.ForwardAPI, c.ReverseAPI = &api, &api
	reject(t, s, d, c, ErrInvalid)
	c.ReverseAPI = nil
	d = change(t, s, d, c)
	c.Key = "other"
	reject(t, s, d, c, ErrInvalid)
	reject(t, s, d, Change{Kind: "property", Action: "create", Key: api, Label: "单位", Owner: "User", Type: "string"}, ErrInvalid)
	reject(t, s, d, Change{Kind: "entity", Action: "update", Key: "Company", ForwardAPI: &api}, ErrInvalid)
	if !reflect.DeepEqual(d, read(t, s, "a")) {
		t.Fatal("failed edits advanced the revision")
	}
}

func TestRelationForeignKeyAndBackingObject(t *testing.T) {
	m := exampleModel()
	m.EntityTypes["Assignment"] = schema.EntityTypeDef{
		IdentityFields: []string{"id"},
		Properties: map[string]schema.PropertyDef{
			"id":       {Type: "int", Required: true},
			"employee": {Type: "string"},
			"company":  {Type: "string"},
		},
	}
	s := openStore(t, ":memory:", snapshot.NewLive(m))
	d := read(t, s, "a")
	employee := Change{Kind: "relation", Action: "create", Key: "holder", Label: "任职人", Source: "Assignment", Target: "User", Cardinality: "many_to_one",
		Direction: relationText("directed"), ForwardLabel: relationText("由其担任"), ReverseLabel: relationText("担任"),
		Mapping: &schema.RelationMappingDef{Mode: "foreign_key", SourceField: "employee", TargetField: "id"}}
	for _, bad := range []schema.RelationMappingDef{
		{Mode: "foreign_key", SourceField: "id", TargetField: "id"},
		{Mode: "foreign_key", SourceField: "missing", TargetField: "id"},
		{Mode: "foreign_key", SourceField: "employee", TargetField: "id", Dataset: "extra"},
	} {
		c := employee
		c.Mapping = &bad
		reject(t, s, d, c, ErrInvalid)
	}
	wrongSide := employee
	wrongSide.Cardinality = "1:N"
	reject(t, s, d, wrongSide, ErrInvalid)
	d = change(t, s, d, employee)
	company := Change{Kind: "relation", Action: "create", Key: "employer", Label: "任职单位", Source: "Assignment", Target: "Company", Cardinality: "N:1",
		Direction: relationText("directed"), ForwardLabel: relationText("隶属"), ReverseLabel: relationText("设有岗位"),
		Mapping: &schema.RelationMappingDef{Mode: "foreign_key", SourceField: "company", TargetField: "code"}}
	d = change(t, s, d, company)
	via := membership()
	via.Cardinality = "N:M"
	via.Mapping = &schema.RelationMappingDef{Mode: "backing_object", BridgeEntity: "Assignment", SourceLink: "holder", TargetLink: "employer"}
	for _, bad := range []schema.RelationMappingDef{
		{Mode: "backing_object", BridgeEntity: "Assignment", SourceLink: "employer", TargetLink: "holder"},
		{Mode: "backing_object", BridgeEntity: "Assignment", SourceLink: "holder", TargetLink: "holder"},
		{Mode: "backing_object", BridgeEntity: "Assignment", SourceLink: "holder", TargetLink: "missing"},
		{Mode: "backing_object", BridgeEntity: "User", SourceLink: "holder", TargetLink: "employer"},
		{Mode: "backing_object", BridgeEntity: "Assignment", SourceLink: "holder", TargetLink: "employer", SourceField: "id"},
	} {
		c := via
		c.Mapping = &bad
		reject(t, s, d, c, ErrInvalid)
	}
	d = change(t, s, d, via)
	for _, r := range d.Relations {
		if r.Key == via.Key && r.StructureLock != "" || r.Key != via.Key && !strings.Contains(r.StructureLock, via.Key) {
			t.Fatalf("bad bridge lock: %+v", r)
		}
	}
	for _, c := range []Change{
		{Kind: "property", Action: "delete", Owner: "Assignment", Key: "employee"},
		{Kind: "property", Action: "update", Owner: "Assignment", Key: "company", Type: "int"},
		{Kind: "entity", Action: "delete", Key: "Assignment"},
		{Kind: "relation", Action: "delete", Key: "holder"},
		{Kind: "relation", Action: "update", Key: "employer", Label: "任职单位", Source: "Assignment", Target: "Company", Cardinality: "1:1"},
	} {
		reject(t, s, d, c, ErrInvalid)
	}
	d = change(t, s, d, Change{Kind: "relation", Action: "delete", Key: "membership"})
	for _, r := range d.Relations {
		if r.StructureLock != "" {
			t.Fatalf("stale bridge lock: %+v", r)
		}
	}
	d = change(t, s, d, Change{Kind: "relation", Action: "delete", Key: "holder"})
	d = change(t, s, d, Change{Kind: "property", Action: "delete", Owner: "Assignment", Key: "employee"})
	inverse := Change{Kind: "relation", Action: "create", Key: "assignments", Label: "岗位", Source: "Company", Target: "Assignment", Cardinality: "one_to_many",
		Direction: relationText("directed"), ForwardLabel: relationText("设有岗位"), ReverseLabel: relationText("隶属"),
		Mapping: &schema.RelationMappingDef{Mode: "foreign_key", SourceField: "code", TargetField: "company"}}
	d = change(t, s, d, inverse)
	inverse.Action, inverse.Cardinality = "update", "one_to_one"
	change(t, s, d, inverse)
}

func TestRelationExistingLogicAndLegacyDraft(t *testing.T) {
	m := exampleModel()
	m.Relations = []schema.RelationDef{
		{Type: "membership", Alias: "任职", Direction: "directed", SourceEntity: "User", TargetEntity: "Company", Cardinality: "many_to_many",
			LinkKind: schema.LinkKindDerivedClue, Discovery: schema.RelationDiscovery{Mode: "rule_based", Rule: "infer", ConfidenceThreshold: 0.8},
			Derivation:    schema.RelationDerivationDef{Mode: "property_match", SourceProperty: "id", TargetProperty: "contact"},
			Properties:    []schema.RelationPropDef{{Name: "role", Type: "string", Enum: []string{"a", "b"}, Required: true}},
			IdentityProps: []string{"role"}, Timeline: true},
		{Type: "poly", SourceTypes: []string{"User", "Company"}, TargetTypes: []string{"Company", "User"}},
	}
	m.Logic = []schema.LogicDef{
		{ID: "infer", Name: "任职推断", AppliesTo: "User", Intent: "infer", LogicType: "inference", Writes: []string{"membership"}},
		{ID: "check", AppliesTo: "User", Intent: "check", LogicType: "validation", Reads: []string{"membership.role", "membership"}},
		{ID: "other", AppliesTo: "User", Intent: "other", LogicType: "validation", Reads: []string{"membership_other"}},
	}
	s := openStore(t, ":memory:", snapshot.NewLive(m))
	base := read(t, s, "a")
	// Legacy draft shape includes uppercase relation property keys and lacks
	// mapping, required labels, API names and struct definitions.
	raw, err := json.Marshal(map[string]any{"Entities": m.EntityTypes, "Relations": m.Relations})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Raw().Exec("INSERT INTO ontology_design_draft(tenant_id,base_digest,revision,definitions,changed_by) VALUES($1,$2,7,$3,$4)", "a", base.Base, string(raw), "legacy"); err != nil {
		t.Fatal(err)
	}
	d := read(t, s, "a")
	r, poly := d.Relations[0], d.Relations[1]
	want := []RelationUsage{{Key: "infer", Label: "任职推断", Role: "writes"}, {Key: "infer", Label: "任职推断", Role: "rule"}, {Key: "check", Label: "check", Role: "reads"}}
	if d.Dirty || d.Revision != 7 || r.Direction != "directed" || r.Discovery != "rule_based" || r.Derivation != "property_match" || r.LinkKind != "derived_clue" || !reflect.DeepEqual(r.Usages, want) ||
		!poly.ReadOnly || len(poly.SourceTypes) != 2 || len(poly.TargetTypes) != 2 {
		t.Fatalf("legacy projection: %+v", d)
	}
	for _, field := range []string{"discovery", "derivation", "link_kind", "source_types", "target_types", "usages", "structure_lock"} {
		var c Change
		dec := json.NewDecoder(strings.NewReader(`{"` + field + `":null}`))
		dec.DisallowUnknownFields()
		if dec.Decode(&c) == nil {
			t.Fatalf("read-only field accepted: %s", field)
		}
	}
	c := membership()
	c.Action = "update"
	c.Label = "推断任职"
	c.RelationProperties = slices.Clone(r.RelationProperties)
	c.RelationProperties[0].Enum = nil // older editor omitted choices on type=string
	c.IdentityProps = r.IdentityProps
	c.Mapping = &schema.RelationMappingDef{Mode: "direct"}
	c.Direction = relationText("undirected")
	reject(t, s, d, c, ErrInvalid)
	c.Direction = nil
	d = change(t, s, d, c)
	stored, err := s.load(t.Context(), "a")
	if err != nil {
		t.Fatal(err)
	}
	expected := m.Relations[0]
	expected.Alias, expected.Cardinality = c.Label, c.Cardinality
	expected.ForwardLabel, expected.ReverseLabel = *c.ForwardLabel, *c.ReverseLabel
	if !reflect.DeepEqual(stored.model.Relations[0], expected) {
		t.Fatalf("lost advanced definition: %+v", stored.model.Relations[0])
	}
	c.RelationProperties = []RelationProperty{}
	c.IdentityProps = []string{}
	reject(t, s, d, c, ErrInvalid)
	reject(t, s, d, Change{Kind: "relation", Action: "delete", Key: "poly"}, ErrInvalid)
	reject(t, s, d, Change{Kind: "relation", Action: "delete", Key: "membership"}, ErrInvalid)
	reject(t, s, d, Change{Kind: "property", Action: "delete", Owner: "Company", Key: "contact"}, ErrInvalid)
	c = membership()
	c.Action = "update"
	c.Mapping = &schema.RelationMappingDef{Mode: "join_table", Dataset: "table", SourceField: "user", TargetField: "company"}
	reject(t, s, d, c, ErrInvalid)
}

func TestInlineRuleProtectedWithoutExternalReferences(t *testing.T) {
	for _, tc := range []struct{ pack, key string }{
		{"auto_retail", "competes_with"},
		{"corporate_credit_dd", "implicit_affiliation"},
	} {
		t.Run(tc.key, func(t *testing.T) {
			m, err := loader.LoadYAML("../../ontology/testdata/model_packs/" + tc.pack + "/ontology.yaml")
			if err != nil {
				t.Fatal(err)
			}
			s := openStore(t, ":memory:", snapshot.NewLive(m))
			d := read(t, s, "a")
			index := slices.IndexFunc(d.Relations, func(r Relation) bool { return r.Key == tc.key })
			if index < 0 {
				t.Fatal("fixture missing relation")
			}
			r := d.Relations[index]
			if r.ReadOnly || !strings.Contains(r.StructureLock, "规则") || len(r.Usages) != 0 {
				t.Fatalf("inline rule must protect only structure, without synthetic usages: %+v", r)
			}
			reject(t, s, d, Change{Kind: "relation", Action: "delete", Key: r.Key}, ErrInvalid)
			c := Change{Kind: "relation", Action: "update", Key: r.Key, Label: r.Label, Description: r.Description, Source: r.Source, Target: r.Target, Cardinality: "1:1"}
			reject(t, s, d, c, ErrInvalid)
			c.Cardinality = r.Cardinality
			newAPI := "newAPI"
			c.ForwardAPI = &newAPI
			reject(t, s, d, c, ErrInvalid)
			forward, reverse := "正向说明", "反向说明"
			c.ForwardAPI, c.ForwardLabel, c.ReverseLabel = nil, &forward, &reverse
			d = change(t, s, d, c)
			data, err := s.Export(t.Context(), "a", d.Base, d.Revision)
			if err != nil {
				t.Fatal(err)
			}
			after, err := loader.Parse(data)
			if err != nil {
				t.Fatal(err)
			}
			i, _ := findRelation(m, tc.key)
			want := m.Relations[i]
			want.ForwardLabel, want.ReverseLabel = forward, reverse
			if !reflect.DeepEqual(after.Relations[i], want) {
				t.Fatalf("rule changed after renaming: %+v", after.Relations[i])
			}
		})
	}
}

func TestRelationStructureLocksAreScoped(t *testing.T) {
	m := exampleModel()
	for _, key := range []string{"read_by", "write_to", "condition", "requires_review", "uses_policy", "with_answer", "free"} {
		m.Relations = append(m.Relations, schema.RelationDef{Type: key, SourceEntity: "User", TargetEntity: "Company", Cardinality: "M:N"})
	}
	m.Relations[4].TruthPolicy = &schema.TruthPolicyDef{}
	m.Relations[5].AnswerView = &schema.RelationAnswerView{Verbalize: "{target.contact}"}
	m.Operational = &schema.OperationalSpecDef{}
	m.Operational.ProposalPolicy.HumanOnlyRelations = []string{"requires_review"}
	m.Logic = []schema.LogicDef{{ID: "risk", Name: "关联判断", LogicType: "inference", Intent: "判定风险", AppliesTo: "User",
		Reads: []string{"relation://read_by", "read_by.role", "free_other"}, Writes: []string{"write_to[]"},
		Condition: &schema.LogicConditionDef{All: []schema.LogicPredicateDef{{Fact: "condition.date"}}}}}
	s := openStore(t, ":memory:", snapshot.NewLive(m))
	d := read(t, s, "a")
	for _, r := range d.Relations {
		if r.Key == "free" {
			if r.StructureLock != "" || len(r.Usages) > 0 {
				t.Fatalf("unrelated lock: %+v", r)
			}
			continue
		}
		if r.StructureLock == "" || ((r.Key == "read_by" || r.Key == "write_to") && len(r.Usages) != 1) {
			t.Fatalf("missing lock or duplicate usage: %+v", r)
		}
		reject(t, s, d, Change{Kind: "relation", Action: "delete", Key: r.Key}, ErrInvalid)
	}
	change(t, s, d, Change{Kind: "relation", Action: "delete", Key: "free"})
}
