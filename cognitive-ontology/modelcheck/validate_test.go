package modelcheck

import (
	"testing"

	"dintal.io/ontology/schema"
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
					"guide_price":  {Type: "float", Supply: schema.SupplyDef{Kind: schema.SupplySourced, Descriptor: map[string]string{"source_ref": "no_such_binding"}}},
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
				BoundSources: []schema.SourceBindingDef{
					{Key: "crm", ProviderType: schema.ProviderSystem, BindsEntity: "Dealer",
						FieldMap: map[string]string{"src_code": "code", "src_extra": "nonexistent_prop"}},
				},
			},
		},
	}
	r := ValidateModel(m)
	if codes(r)["binding.field_map_dangling"] != 1 {
		t.Fatalf("want binding.field_map_dangling, got %+v", r.Issues)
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
