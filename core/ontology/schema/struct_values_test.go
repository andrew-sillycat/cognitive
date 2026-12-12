package schema

import (
	"encoding/json"
	"errors"
	"testing"

	"dintal.io/ontology/propjson"
)

func TestCustomStructPatch(t *testing.T) {
	maxFen := float64(1 << 53)
	m := OntologyModel{StructTypes: map[string]StructTypeDef{"Charge": {Fields: map[string]StructFieldDef{
		"fee":    {Type: ValueTypeMoneyFen, Required: true, Validation: &ValidationDef{Max: &maxFen}},
		"active": {Type: "boolean", Required: true},
		"rate":   {Type: ValueTypeDecimal},
		"days":   {Type: "date[]"},
		"kind":   {Type: "enum", Validation: &ValidationDef{Enum: []string{"fixed", "variable"}}},
		"code":   {Type: "string", Validation: &ValidationDef{Pattern: "^[A-Z]{2}$"}},
	}}}}
	et := EntityTypeDef{Properties: map[string]PropertyDef{"charges": {Type: ValueTypeStructArray, StructRef: "Charge"}}}
	rel := RelationDef{Properties: []RelationPropDef{{Name: "charges", Type: ValueTypeStructArray, StructRef: "Charge"}}}
	for _, tc := range []struct{ body, path string }{
		{`{}`, ""},
		{`{"charges":[]}`, ""},
		{`{"charges":[{"fee":9007199254740992,"active":false,"days":["2024-02-29"],"rate":0.001,"code":"AB","kind":"fixed"}]}`, ""},
		{`{"charges":[{"fee":9007199254740993,"active":true}]}`, "charges[0].fee"},
		{`{"charges":[{"fee":2.0,"active":true}]}`, "charges[0].fee"},
		{`{"charges":[{"fee":0,"active":"false"}]}`, "charges[0].active"},
		{`{"charges":[{"fee":0,"active":false,"days":["2024-01-01","2025-02-29"]}]}`, "charges[0].days[1]"},
		{`{"charges":[{"fee":1,"active":true,"kind":"other"}]}`, "charges[0].kind"},
		{`{"charges":[{"fee":1,"active":true,"code":"!?"}]}`, "charges[0].code"},
		{`{"charges[0].fee":1}`, "charges[0].fee"},
		{`{"charges":null}`, "charges"},
		{`{"charges":{}}`, "charges"},
	} {
		var props propjson.Values
		if err := json.Unmarshal([]byte(tc.body), &props); err != nil {
			t.Fatal(err)
		}
		for _, err := range []error{m.ValidateStructPatch(et, props), m.ValidateRelationStructPatch(rel, props)} {
			var issue *StructIssue
			if tc.path == "" && err == nil {
				continue
			}
			if tc.path == "" || !errors.As(err, &issue) || issue.Path != tc.path {
				t.Errorf("%s: want %q, got %v", tc.body, tc.path, err)
			}
		}
	}
}
