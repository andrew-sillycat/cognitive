package schema

import "testing"

func TestResolveTargetRef(t *testing.T) {
	model := &OntologyModel{
		EntityTypes: map[string]EntityTypeDef{"Organization": {}},
		Relations:   []RelationDef{{Type: "responsible_for"}},
	}
	if normalized, ok := ResolveTargetRef(model, TargetKindEntity, "entity://Organization"); !ok || normalized != "Organization" {
		t.Fatalf("entity ref not resolved: %q %v", normalized, ok)
	}
	if normalized, ok := ResolveTargetRef(model, TargetKindRelation, "relation://responsible_for"); !ok || normalized != "responsible_for" {
		t.Fatalf("relation ref not resolved: %q %v", normalized, ok)
	}
	if _, ok := ResolveTargetRef(model, TargetKindEntity, "Unknown"); ok {
		t.Fatal("unknown target must not resolve")
	}
}
