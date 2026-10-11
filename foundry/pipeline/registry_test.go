package pipeline

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadOperatorPacks_AcceptsExplicitAPI_MCP_AndSkillImplementations(t *testing.T) {
	dir := t.TempDir()
	manifests := map[string]string{
		"api.yaml":   operatorPackFixture("extension.enrich@1.0", "api://knowledge/enrich@1.0"),
		"mcp.yaml":   operatorPackFixture("extension.lookup@2.1", "mcp://catalog/entity_lookup@2.1"),
		"skill.yaml": operatorPackFixture("extension.procedure@0.3", "skill://discover-procedure@0.3"),
	}
	for name, content := range manifests {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	registry, err := LoadOperatorPacks(dir)
	if err != nil {
		t.Fatalf("load operator packs: %v", err)
	}
	if got := len(registry.List()); got != 3 {
		t.Fatalf("operators=%d want 3", got)
	}
	for _, ref := range []string{"extension.enrich@1.0", "extension.lookup@2.1", "extension.procedure@0.3"} {
		if _, ok := registry.Resolve(ref); !ok {
			t.Fatalf("missing %s", ref)
		}
	}
}

func TestLoadOperatorPacks_RejectsUnknownFieldsAndUnversionedRefs(t *testing.T) {
	dir := t.TempDir()
	content := strings.Replace(operatorPackFixture("extension.invalid@1", "api://knowledge/invalid@1"), "  name: Extension", "  name: Extension\n  executable: true", 1)
	if err := os.WriteFile(filepath.Join(dir, "invalid.yaml"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadOperatorPacks(dir); err == nil || !strings.Contains(err.Error(), "field executable not found") {
		t.Fatalf("unknown field must fail closed, got %v", err)
	}

	dir = t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "invalid.yaml"), []byte(operatorPackFixture("extension.invalid", "api://knowledge/invalid@1")), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadOperatorPacks(dir); err == nil || !strings.Contains(err.Error(), "namespace.name@version") {
		t.Fatalf("unversioned ref must fail closed, got %v", err)
	}
}

func TestComposeOperatorRegistries_RejectsVersionOverride(t *testing.T) {
	descriptor := OperatorDescriptor{
		Ref: "extension.same@1", Name: "Same", Kind: "transform", Category: "扩展",
		Implementation: "api://same@1", SchemaRef: "schema://same@1", Profiles: []string{"structured"},
		Inputs: []PortDef{{Name: "records", Type: "record_batch"}}, Outputs: []PortDef{{Name: "records", Type: "record_batch"}},
	}
	left := NewStaticOperatorRegistry([]OperatorDescriptor{descriptor})
	right := NewStaticOperatorRegistry([]OperatorDescriptor{descriptor})
	if _, err := ComposeOperatorRegistries(left, right); err == nil || !strings.Contains(err.Error(), "duplicate operator ref") {
		t.Fatalf("duplicate version must be rejected, got %v", err)
	}
}

func TestStaticOperatorRegistry_ReturnsImmutableDescriptorCopies(t *testing.T) {
	descriptor := OperatorDescriptor{
		Ref: "extension.copy@1", Name: "Copy", Kind: "transform", Category: "扩展",
		Implementation: "api://copy@1", SchemaRef: "schema://copy@1", Profiles: []string{"structured"},
		Outputs: []PortDef{{Name: "records", Type: "record_batch"}}, ConfigFields: []ConfigFieldDef{{Key: "mode", Label: "模式", Type: "select", Options: []string{"safe"}}},
	}
	registry := NewStaticOperatorRegistry([]OperatorDescriptor{descriptor})
	resolved, _ := registry.Resolve(descriptor.Ref)
	resolved.Profiles[0] = "document"
	resolved.Outputs[0].Type = "corrupted"
	resolved.ConfigFields[0].Options[0] = "unsafe"
	again, _ := registry.Resolve(descriptor.Ref)
	if again.Profiles[0] != "structured" || again.Outputs[0].Type != "record_batch" || again.ConfigFields[0].Options[0] != "safe" {
		t.Fatalf("registry descriptor was mutated through caller copy: %#v", again)
	}
}

func TestLoadOperatorPacks_IncludesKnowledgeRAGSink(t *testing.T) {
	registry, err := LoadOperatorPacks("../../operator_packs")
	if err != nil {
		t.Fatalf("load packs: %v", err)
	}
	desc, ok := registry.Resolve("sink.knowledge-rag@1")
	if !ok {
		t.Fatal("sink.knowledge-rag@1 not registered")
	}
	if desc.Kind != "sink" {
		t.Fatalf("kind = %q", desc.Kind)
	}
	if desc.Implementation != "runtime://pipeline/knowledge-rag-sink@1" {
		t.Fatalf("implementation = %q", desc.Implementation)
	}
	hasChunksInput := false
	for _, p := range desc.Inputs {
		if p.Name == "chunks" && p.Type == "chunk_set" {
			hasChunksInput = true
		}
	}
	if !hasChunksInput {
		t.Fatal("missing chunks:chunk_set input")
	}
	hasReceiptOutput := false
	for _, p := range desc.Outputs {
		if p.Name == "receipt" && p.Type == "write_receipt" {
			hasReceiptOutput = true
		}
	}
	if !hasReceiptOutput {
		t.Fatal("missing receipt:write_receipt output")
	}
	hasDocumentProfile := false
	for _, p := range desc.Profiles {
		if p == "document" {
			hasDocumentProfile = true
		}
	}
	if !hasDocumentProfile {
		t.Fatal("sink must support document profile")
	}
}

func operatorPackFixture(ref, implementation string) string {
	return `api_version: cognitive.operator/v1
kind: OperatorDescriptor
descriptor:
  ref: ` + ref + `
  name: Extension
  kind: transform
  category: AI 与扩展
  description: test extension
  implementation: ` + implementation + `
  schema_ref: schema://extension/test@1
  profiles: [structured]
  inputs:
    - { name: records, type: record_batch, required: true }
  outputs:
    - { name: records, type: record_batch, required: true }
`
}
