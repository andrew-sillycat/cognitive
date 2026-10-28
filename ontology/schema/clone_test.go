package schema

import "testing"

func TestCloneOntologyModelIsolatesFederatedNestedState(t *testing.T) {
	maximum := 100.0
	source := &OntologyModel{
		Source: &ModelSourceDef{DomainReleases: []DomainReleaseDef{{Ref: "domain://one"}}},
		EntityTypes: map[string]EntityTypeDef{
			"Sensor": {
				Properties: map[string]PropertyDef{
					"temperature": {
						Validation:  &ValidationDef{Max: &maximum},
						Projections: []ProjectionDef{{Target: ProjectionGraph, Fields: []string{"temperature"}}},
					},
				},
				ObjectViews: []ObjectViewDef{{Name: "monitor", Features: []string{"temperature"}}},
			},
		},
		StorageBindings: []StorageBindingDef{{
			Ref: "temperature", Locator: map[string]string{"measurement": "source"}, Capabilities: []string{"range"},
		}},
	}

	clone := CloneOntologyModel(source)
	feature := clone.EntityTypes["Sensor"].Properties["temperature"]
	*feature.Validation.Max = 200
	feature.Projections[0].Fields[0] = "changed"
	clone.EntityTypes["Sensor"].ObjectViews[0].Features[0] = "changed"
	clone.StorageBindings[0].Locator["measurement"] = "changed"
	clone.StorageBindings[0].Capabilities[0] = "changed"
	clone.Source.DomainReleases[0].Ref = "changed"

	original := source.EntityTypes["Sensor"].Properties["temperature"]
	if *original.Validation.Max != 100 || original.Projections[0].Fields[0] != "temperature" {
		t.Fatalf("feature state leaked into source: %#v", original)
	}
	if source.EntityTypes["Sensor"].ObjectViews[0].Features[0] != "temperature" {
		t.Fatal("object view mutation leaked into source")
	}
	if source.StorageBindings[0].Locator["measurement"] != "source" || source.StorageBindings[0].Capabilities[0] != "range" {
		t.Fatal("storage binding mutation leaked into source")
	}
	if source.Source.DomainReleases[0].Ref != "domain://one" {
		t.Fatal("release metadata mutation leaked into source")
	}
}
