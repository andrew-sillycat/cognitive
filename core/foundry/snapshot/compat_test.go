package snapshot

import (
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/modelpack"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// TestCompat_NativeCompatible 红线4：后端判 load_status。
// futian-v0.2 manifest 的 requires 与本引擎常量完全匹配 → native_compatible。
func TestCompat_NativeCompatible(t *testing.T) {
	m := &modelpack.Manifest{
		Requires: modelpack.RequiresDef{
			OntologyEngineVersion: ">=0.2.0",
			MetamodelEpoch:        EngineMetamodelEpoch, // cognitive-center-v0.2
		},
	}
	model := &schema.OntologyModel{
		EntityTypes: map[string]schema.EntityTypeDef{
			"Foo": {Description: "foo entity", IdentityFields: []string{"id"}},
		},
		Relations: []schema.RelationDef{{Type: "r"}},
	}
	r := CheckCompat(m, model)
	if r.Status != LoadStatusNativeCompatible {
		t.Fatalf("status = %q, want native_compatible (gaps=%v reason=%q)", r.Status, r.Gaps, r.Reason)
	}
}

// TestCompat_UnloadableBadEngineVersion 引擎版本不满足 → unloadable + reason。
func TestCompat_UnloadableBadEngineVersion(t *testing.T) {
	m := &modelpack.Manifest{
		Requires: modelpack.RequiresDef{
			OntologyEngineVersion: ">=99.0.0", // 引擎达不到
			MetamodelEpoch:        EngineMetamodelEpoch,
		},
	}
	r := CheckCompat(m, &schema.OntologyModel{})
	if r.Status != LoadStatusUnloadable {
		t.Fatalf("status = %q, want unloadable", r.Status)
	}
	if r.Reason == "" {
		t.Fatal("unloadable reason empty")
	}
}

// TestCompat_ConvertedEpochMismatch 纪元不一致 → converted + gaps 非空（旧纪元包转换装载）。
func TestCompat_ConvertedEpochMismatch(t *testing.T) {
	m := &modelpack.Manifest{
		Requires: modelpack.RequiresDef{
			OntologyEngineVersion: ">=0.2.0",
			MetamodelEpoch:        "legacy-v0.1", // 旧纪元
		},
	}
	r := CheckCompat(m, &schema.OntologyModel{})
	if r.Status != LoadStatusConverted {
		t.Fatalf("status = %q, want converted (gaps=%v reason=%q)", r.Status, r.Gaps, r.Reason)
	}
	if len(r.Gaps) == 0 {
		t.Fatal("converted 应带 gaps（旧纪元转换补缺口）")
	}
}
