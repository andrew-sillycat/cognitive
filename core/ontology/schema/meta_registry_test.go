package schema

import "testing"

func TestMetaRegistryExposesFeatureAndStorageBindingContracts(t *testing.T) {
	feature, ok := MetaModelRegistry["feature"]
	if !ok {
		t.Fatal("feature meta-model is missing")
	}
	wantFeatureFields := map[string]bool{
		"modality": false, "cardinality": false, "temporality": false,
		"carrier": false, "binding_ref": false, "projections": false,
	}
	for _, field := range feature.Fields {
		if _, wanted := wantFeatureFields[field.Name]; wanted {
			wantFeatureFields[field.Name] = true
		}
	}
	for field, found := range wantFeatureFields {
		if !found {
			t.Errorf("feature meta-model does not expose %s", field)
		}
	}
	if compatibility := MetaModelRegistry["property"]; compatibility.Name != "property" || len(compatibility.Fields) != len(feature.Fields) {
		t.Fatalf("property compatibility meta-model diverged: %#v", compatibility)
	}
	binding, ok := MetaModelRegistry["storage_binding"]
	if !ok || binding.Name != "storage_binding" {
		t.Fatalf("storage binding meta-model is missing: %#v", binding)
	}
}

func TestMetaRegistryExposesBusinessResourceContract(t *testing.T) {
	resource, ok := MetaModelRegistry["business_resource"]
	if !ok {
		t.Fatal("business resource meta-model is missing")
	}
	if resource.Category != MetaCategoryInert || resource.Lifecycle == nil || resource.Lifecycle.InitState != BusinessResourceStageRegister {
		t.Fatalf("business resource meta-model = %#v", resource)
	}
	wantFields := map[string]bool{
		"resource_ref":       false,
		"version":            false,
		"lifecycle_stage":    false,
		"access":             false,
		"implementation_ref": false,
	}
	for _, field := range resource.Fields {
		if _, wanted := wantFields[field.Name]; wanted {
			wantFields[field.Name] = true
		}
	}
	for field, found := range wantFields {
		if !found {
			t.Errorf("business resource meta-model does not expose %s", field)
		}
	}
}

func TestMetaRegistryDoesNotExposeRemovedGenericDefinitions(t *testing.T) {
	for _, name := range []string{"capability", "analysis_definition"} {
		if _, ok := MetaModelRegistry[name]; ok {
			t.Fatalf("removed generic definition %q is still registered", name)
		}
	}
}
