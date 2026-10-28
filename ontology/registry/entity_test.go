package registry

import "testing"

func TestNormalizeFeatureStorageMergesLegacyAndRichValues(t *testing.T) {
	entity := &Entity{
		Props: map[string]any{"legacy_only": "legacy", "shared": "stale"},
		InlineValues: map[string]FeatureValue{
			"rich_only": {Value: "rich"},
			"shared":    {Value: "authoritative"},
		},
	}

	entity.NormalizeFeatureStorage()

	if got := entity.InlineValues["legacy_only"].Value; got != "legacy" {
		t.Fatalf("legacy value was not promoted, got %#v", got)
	}
	if got := entity.Props["rich_only"]; got != "rich" {
		t.Fatalf("rich value was not mirrored, got %#v", got)
	}
	if got := entity.Props["shared"]; got != "authoritative" {
		t.Fatalf("InlineValues should win conflicts, got %#v", got)
	}
}
