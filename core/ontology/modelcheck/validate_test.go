package modelcheck

import (
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func codes(r *ModelValidationReport) map[string]int {
	out := map[string]int{}
	for _, i := range r.Issues {
		out[i.Code]++
	}
	return out
}

func TestValidateModel_CleanModel(t *testing.T) {
	m := &schema.OntologyModel{
		Version: "1.0",
		Domain:  "auto_retail",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Brand": {
				IdentityFields: []string{"name"},
				Properties: map[string]schema.PropertyDef{
					"name": {Type: "string", Required: true},
				},
			},
		},
		Logic: []schema.LogicDef{
			{ID: "l1", Intent: "name 必填", LogicType: "validation", AppliesTo: "Brand",
				Resolution: schema.ResolutionDef{Kind: schema.ResolutionDeterministic}, Expression: "name != ''"},
		},
	}
	r := ValidateModel(m)
	if !r.OK || r.Errors != 0 {
		t.Fatalf("clean model should pass, got %d errors: %+v", r.Errors, r.Issues)
	}
}

func TestValidateModel_DanglingRelationAndLogic(t *testing.T) {
	m := &schema.OntologyModel{
		Version: "1.0",
		Domain:  "d",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Brand": {IdentityFields: []string{"name"}, Properties: map[string]schema.PropertyDef{"name": {Type: "string"}}},
		},
		Relations: []schema.RelationDef{
			{Type: "produces", SourceEntity: "Brand", TargetEntity: "Ghost", Cardinality: "one_to_many"},
		},
		Logic: []schema.LogicDef{
			{ID: "l1", LogicType: "validation", AppliesTo: "Phantom"},
		},
	}
	r := ValidateModel(m)
	c := codes(r)
	if c["relation.target_dangling"] != 1 {
		t.Fatalf("want relation.target_dangling, got %+v", c)
	}
	if c["logic.applies_to_dangling"] != 1 {
		t.Fatalf("want logic.applies_to_dangling, got %+v", c)
	}
	if r.OK {
		t.Fatal("model with dangling refs must not be OK")
	}
}

func TestValidateModel_RejectsWhitespaceIntent(t *testing.T) {
	m := &schema.OntologyModel{
		Version: "1.0",
		Domain:  "d",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Task": {IdentityFields: []string{"id"}, Properties: map[string]schema.PropertyDef{"id": {Type: "string"}}},
		},
		Logic: []schema.LogicDef{{ID: "l1", Intent: "  ", LogicType: "inference", AppliesTo: "Task"}},
	}
	r := ValidateModel(m)
	if r.OK || codes(r)["logic.intent_missing"] != 1 {
		t.Fatalf("whitespace Intent must be a blocking error: %+v", r.Issues)
	}
}

func TestValidateModel_IdentityNotClosed(t *testing.T) {
	m := &schema.OntologyModel{
		Version: "1.0", Domain: "d",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Dealer": {IdentityFields: []string{"dealer_code"}, Properties: map[string]schema.PropertyDef{"name": {Type: "string"}}},
		},
	}
	r := ValidateModel(m)
	if codes(r)["entity.identity_dangling"] != 1 {
		t.Fatalf("want entity.identity_dangling, got %+v", r.Issues)
	}
}

func TestValidateModel_SupplyClosure(t *testing.T) {
	m := &schema.OntologyModel{
		Version: "1.0", Domain: "d",
		EntityTypes: map[string]schema.EntityTypeDef{
			"VehicleTrim": {
				IdentityFields: []string{"vin"},
				Properties: map[string]schema.PropertyDef{
					"vin":          {Type: "string"},
					"resale_value": {Type: "float", Supply: schema.SupplyDef{Kind: schema.SupplyDerived, Descriptor: map[string]string{"logic_ref": "no_such_logic"}}},
					"guide_price":  {Type: "float", Supply: schema.SupplyDef{Kind: schema.SupplySourced, Descriptor: map[string]string{"source_ref": "no_such_mapping"}}},
				},
			},
		},
	}
	r := ValidateModel(m)
	c := codes(r)
	if c["property.derived_logic_dangling"] != 1 {
		t.Fatalf("want property.derived_logic_dangling, got %+v", c)
	}
	if c["property.sourced_source_dangling"] != 1 {
		t.Fatalf("want property.sourced_source_dangling, got %+v", c)
	}
}

func TestValidateModel_FieldMapOutOfBounds(t *testing.T) {
	m := &schema.OntologyModel{
		Version: "1.0", Domain: "d",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Dealer": {
				IdentityFields: []string{"code"},
				Properties:     map[string]schema.PropertyDef{"code": {Type: "string"}},
				BoundMappings: []schema.SourceMappingDef{
					{Key: "crm", BindsEntity: "Dealer",
						FieldMap: map[string]string{"src_code": "code", "src_extra": "nonexistent_prop"}},
				},
			},
		},
	}
	r := ValidateModel(m)
	if codes(r)["mapping.field_map_dangling"] != 1 {
		t.Fatalf("want mapping.field_map_dangling, got %+v", r.Issues)
	}
}

// TestValidateMapping_LocationIsFieldPrecise 保证 mapping 体检 issue 的 location 末段精确
// 定位到表单字段，供前端声明式映射编辑器逐项红框高亮（I-007）。
func TestValidateMapping_LocationIsFieldPrecise(t *testing.T) {
	et := &schema.EntityTypeDef{
		IdentityFields: []string{"code"},
		Properties:     map[string]schema.PropertyDef{"code": {Type: "string"}},
	}
	binding := &schema.SourceMappingDef{
		Key:         "crm",
		BindsEntity: "Dealer",
		FieldMap:    map[string]string{"src_extra": "nonexistent_prop"},
		IdentityMap: map[string]string{"src_code": "name"}, // 不覆盖 identity field code
	}
	r := ValidateMapping("Dealer", et, binding)

	locByCode := map[string]string{}
	for _, i := range r.Issues {
		locByCode[i.Code] = i.Location
	}
	if got, want := locByCode["mapping.field_map_dangling"], "entity.Dealer.bound_source.crm.field_map.src_extra"; got != want {
		t.Fatalf("field_map_dangling location: got %q want %q", got, want)
	}
	if got, want := locByCode["mapping.identity_map_gap"], "entity.Dealer.bound_source.crm.identity_map.code"; got != want {
		t.Fatalf("identity_map_gap location: got %q want %q", got, want)
	}
}

func TestValidateMapping_CrossEntityLocation(t *testing.T) {
	et := &schema.EntityTypeDef{
		IdentityFields: []string{"code"},
		Properties:     map[string]schema.PropertyDef{"code": {Type: "string"}},
	}
	binding := &schema.SourceMappingDef{
		Key:         "crm",
		BindsEntity: "OtherEntity",
	}
	r := ValidateMapping("Dealer", et, binding)
	locByCode := map[string]string{}
	for _, i := range r.Issues {
		locByCode[i.Code] = i.Location
	}
	if got, want := locByCode["mapping.cross_entity"], "entity.Dealer.bound_source.crm.binds_entity"; got != want {
		t.Fatalf("cross_entity location: got %q want %q", got, want)
	}
}

func TestValidateBytes_ParsesYAML(t *testing.T) {
	yaml := []byte(`
version: "1.0"
domain: d
entity_types:
  Brand:
    identity_fields: [name]
    properties:
      name:
        type: string
`)
	r, err := ValidateBytes(yaml)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !r.OK {
		t.Fatalf("expected OK, got %+v", r.Issues)
	}
}

func TestValidateBytes_BadYAML(t *testing.T) {
	if _, err := ValidateBytes([]byte("::: not yaml :::")); err == nil {
		t.Fatal("expected parse error for malformed yaml")
	}
}
