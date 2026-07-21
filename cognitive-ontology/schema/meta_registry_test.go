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
