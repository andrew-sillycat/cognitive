package schema

import "testing"

func TestNormalizeObjectFeaturesIsAtomicAndDoesNotMutateSharedProperties(t *testing.T) {
	properties := map[string]PropertyDef{"legacy": {Type: "string"}}
	entity := EntityTypeDef{
		Properties: properties,
		Features:   map[string]FeatureDef{"new": {Type: "number"}},
	}

	if err := entity.NormalizeObjectFeatures(); err != nil {
		t.Fatal(err)
	}
	if _, leaked := properties["new"]; leaked {
		t.Fatal("normalization mutated the source Properties map")
	}
	if len(entity.Properties) != 2 || entity.Features != nil {
		t.Fatalf("unexpected normalized entity: %#v", entity)
	}

	conflictProperties := map[string]PropertyDef{"same": {Type: "string"}}
	conflicting := EntityTypeDef{
		Properties: conflictProperties,
		Features: map[string]FeatureDef{
			"first": {Type: "number"},
			"same":  {Type: "number"},
		},
	}
	if err := conflicting.NormalizeObjectFeatures(); err == nil {
		t.Fatal("expected duplicate vocabulary error")
	}
	if _, partiallyMerged := conflictProperties["first"]; partiallyMerged {
		t.Fatal("failed normalization partially mutated Properties")
	}
}
