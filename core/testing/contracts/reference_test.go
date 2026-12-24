package contracts_test

import (
	"os"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestReferenceContract(t *testing.T) {
	data, err := os.ReadFile("../reference-ontology/ontology.yaml")
	if err != nil {
		t.Fatal(err)
	}
	m, err := loader.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.EntityTypes) != 4 || len(m.Relations) != 4 {
		t.Fatal("expected four objects and four relations")
	}
	for _, tc := range []struct{ owner, key, typ, ref string }{
		{"Organization", "registered_capital", "struct", "Money"},
		{"Contract", "term", "struct", "DateRange"},
		{"Asset", "leases", "struct[]", "LeaseInfo"},
	} {
		p := m.EntityTypes[tc.owner].Properties[tc.key]
		if p.Type != tc.typ || p.StructRef != tc.ref {
			t.Errorf("%s.%s: got %s %s", tc.owner, tc.key, p.Type, p.StructRef)
		}
	}
	money, ok := schema.ResolveStructType(m.StructTypes, "Money")
	if !ok || !money.Fields["currency"].Required || !money.Fields["amount_fen"].Required || money.Fields["amount_fen"].Type != "money_fen" || money.Fields["raw_text"].Required {
		t.Fatal("Money contract changed")
	}
	for _, tc := range []struct{ before, after, code string }{
		{"identity_fields: [code]", "identity_fields: [unknown_id]", `identity_field "unknown_id" not found`},
		{"struct_ref: LeaseInfo", "struct_ref: UnknownLease", "UnknownLease"},
	} {
		bad := strings.Replace(string(data), tc.before, tc.after, 1)
		if _, err := loader.Parse([]byte(bad)); err == nil || !strings.Contains(err.Error(), tc.code) {
			t.Errorf("expected %s, got %v", tc.code, err)
		}
	}
}
