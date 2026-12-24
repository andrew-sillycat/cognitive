package snapshot

import (
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestBackingPolymorphicEndpoints(t *testing.T) {
	m := &schema.OntologyModel{EntityTypes: map[string]schema.EntityTypeDef{"Guarantee": {}, "Org": {}, "Person": {}}, Interfaces: []schema.InterfaceDef{{Name: "Party", Implementations: []schema.InterfaceImplDef{{EntityType: "Person"}, {EntityType: "Org"}}}}, Relations: []schema.RelationDef{
		{Type: "guarantee", SourceEntity: "Party", TargetEntity: "Org", Cardinality: "M:N", Mapping: &schema.RelationMappingDef{Mode: "backing_object", BridgeEntity: "Guarantee", SourceLink: "from", TargetLink: "to"}},
		{Type: "from", SourceEntity: "Guarantee", TargetTypes: []string{"Org", "Person"}, Cardinality: "M:N"},
		{Type: "to", SourceEntity: "Guarantee", TargetEntity: "Org", Cardinality: "N:1"},
	}}
	if err := ValidateBackingObject(m, m.Relations[0]); err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]string{{"Org"}, {"Person", "Org", "Unknown"}, {"Org", "Person", "Guarantee"}} {
		m.Relations[1].TargetTypes = bad
		if ValidateBackingObject(m, m.Relations[0]) == nil {
			t.Fatal("invalid union", bad)
		}
	}
}
