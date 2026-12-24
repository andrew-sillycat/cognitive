package graph

import (
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestBusinessGraphExcludesOperationalAndHiddenTypes(t *testing.T) {
	deny := []schema.ProjectionDef{{Target: schema.ProjectionGraph, Mode: schema.ProjectionNone}}
	model := &schema.OntologyModel{EntityTypes: map[string]schema.EntityTypeDef{
		"Organization":               {},
		schema.OperationalTypeDDCase: {},
		"WorkTicket":                 {ObjectKind: schema.ObjectKindOperational, Projections: []schema.ProjectionDef{{Target: schema.ProjectionGraph, Mode: schema.ProjectionFullFact}}},
		"Dict":                       {ObjectKind: schema.ObjectKindDict},
		"Secret":                     {Projections: deny},
	}}
	if !AllowsEntity(model, "Organization") {
		t.Fatal("missing business entity")
	}
	for _, name := range []string{schema.OperationalTypeDDCase, "Dict", "WorkTicket", "Secret", "Unknown"} {
		if AllowsEntity(model, name) || AllowsEntity(nil, name) {
			t.Fatalf("leaked %s", name)
		}
	}
	if AllowsRelation(schema.RelationDef{Type: "linked", Projections: deny}) {
		t.Fatal("excluded relation")
	}
}
