package pipeline

import (
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func validDefinition() Definition {
	return Definition{
		APIVersion: DefinitionAPIVersion,
		Kind:       DefinitionKind,
		Metadata:   DefinitionMetadata{ID: "pipeline://ingest/demo", Name: "组织数据入图", Revision: 1, Status: "draft"},
		Spec: DefinitionSpec{
			Profile: "structured",
			Target:  OntologyTarget{Kind: "entity", Ref: "Organization", Domain: "enterprise", ModelVersion: "0.2.0"},
			Nodes: []DefinitionNode{
				{ID: "source", OperatorRef: "source.table@1", Config: map[string]any{"resource_ref": "resource://db/hr", "source_object": "public.organization"}},
				{ID: "map", OperatorRef: "knowledge.entity-map@1", Config: map[string]any{"field_map": "org_code -> code"}},
				{ID: "gate", OperatorRef: "quality.gate@1", Config: map[string]any{"policy_ref": "policy://organization-quality@1"}},
				{ID: "load", OperatorRef: "sink.graph-upsert@1", Config: map[string]any{"human_confirm": true}},
				{ID: "quarantine", OperatorRef: "sink.quarantine@1", Config: map[string]any{"queue_ref": "queue://data-steward"}},
			},
			Edges: []DefinitionEdge{
				{ID: "e1", From: EdgeEndpoint{Node: "source", Port: "records"}, To: EdgeEndpoint{Node: "map", Port: "records"}},
				{ID: "e2", From: EdgeEndpoint{Node: "map", Port: "candidates"}, To: EdgeEndpoint{Node: "gate", Port: "candidates"}},
				{ID: "e3", From: EdgeEndpoint{Node: "gate", Port: "accepted"}, To: EdgeEndpoint{Node: "load", Port: "accepted"}},
				{ID: "e4", From: EdgeEndpoint{Node: "gate", Port: "issues"}, To: EdgeEndpoint{Node: "quarantine", Port: "issues"}},
			},
		},
	}
}

func testOntology() *schema.OntologyModel {
	return &schema.OntologyModel{
		Domain:      "enterprise",
		Version:     "0.2.0",
		EntityTypes: map[string]schema.EntityTypeDef{"Organization": {}},
		Relations:   []schema.RelationDef{{Type: "responsible_for"}},
	}
}

func TestValidateDefinition_AcceptsRegisteredTypedDAG(t *testing.T) {
	result := ValidateDefinition(validDefinition(), BuiltinOperatorRegistry(), testOntology())
	if !result.Valid {
		t.Fatalf("expected valid definition, got issues: %#v", result.Issues)
	}
}

func TestValidateDefinition_AcceptsLockedMultiTargetMappings(t *testing.T) {
	definition := validDefinition()
	department := OntologyTarget{Kind: "entity", Ref: "Department", Domain: "enterprise", ModelVersion: "0.2.0"}
	definition.Spec.Targets = []OntologyTarget{definition.Spec.Target, department}
	definition.Spec.Nodes[1].Config["target_schema_ref"] = "entity://Organization"
	definition.Spec.Nodes = append(definition.Spec.Nodes, DefinitionNode{
		ID: "map-department", OperatorRef: "knowledge.entity-map@1",
		Config: map[string]any{"target_schema_ref": "entity://Department", "field_map": "dept_code -> code"},
	})
	definition.Spec.Edges = append(definition.Spec.Edges,
		DefinitionEdge{ID: "e5", From: EdgeEndpoint{Node: "source", Port: "records"}, To: EdgeEndpoint{Node: "map-department", Port: "records"}},
		DefinitionEdge{ID: "e6", From: EdgeEndpoint{Node: "map-department", Port: "candidates"}, To: EdgeEndpoint{Node: "gate", Port: "candidates"}},
	)
	model := testOntology()
	model.EntityTypes["Department"] = schema.EntityTypeDef{}
	result := ValidateDefinition(definition, BuiltinOperatorRegistry(), model)
	if !result.Valid {
		t.Fatalf("multi-target definition must be valid: %#v", result.Issues)
	}
	resolved, err := ResolveDefinitionNodeTarget(definition, definition.Spec.Nodes[len(definition.Spec.Nodes)-1])
	if err != nil || resolved.Ref != "Department" {
		t.Fatalf("node target binding failed: target=%#v err=%v", resolved, err)
	}

	definition.Spec.Nodes[len(definition.Spec.Nodes)-1].Config["target_schema_ref"] = "entity://Unknown"
	invalid := ValidateDefinition(definition, BuiltinOperatorRegistry(), model)
	assertIssueCode(t, invalid, "node.target_scope")
	assertIssueCode(t, invalid, "target.unused")
}

func TestValidateDefinition_AcceptsSolutionSupportingTargetWithoutExpandingBusinessScope(t *testing.T) {
	definition := validDefinition()
	department := OntologyTarget{Kind: "entity", Ref: "Department", Domain: "enterprise", ModelVersion: "0.2.0"}
	definition.Spec.SupportingTargets = []OntologyTarget{department}
	definition.Spec.Nodes[1].Config["target_schema_ref"] = "entity://Organization"
	definition.Spec.Nodes = append(definition.Spec.Nodes, DefinitionNode{
		ID: "map-department-support", OperatorRef: "knowledge.entity-map@1",
		Config: map[string]any{"target_schema_ref": "entity://Department", "field_map": "dept_code -> code"},
	})
	definition.Spec.Edges = append(definition.Spec.Edges,
		DefinitionEdge{ID: "e-support-source", From: EdgeEndpoint{Node: "source", Port: "records"}, To: EdgeEndpoint{Node: "map-department-support", Port: "records"}},
		DefinitionEdge{ID: "e-support-quality", From: EdgeEndpoint{Node: "map-department-support", Port: "candidates"}, To: EdgeEndpoint{Node: "gate", Port: "candidates"}},
	)
	model := testOntology()
	model.EntityTypes["Department"] = schema.EntityTypeDef{}
	result := ValidateDefinition(definition, BuiltinOperatorRegistry(), model)
	if !result.Valid {
		t.Fatalf("supporting target definition must be valid: %#v", result.Issues)
	}
	if len(BusinessDefinitionTargets(definition)) != 1 || len(EffectiveDefinitionTargets(definition)) != 2 {
		t.Fatalf("supporting target leaked into user scope: business=%#v effective=%#v", BusinessDefinitionTargets(definition), EffectiveDefinitionTargets(definition))
	}
}

func TestValidateDefinition_RejectsUnknownOperatorAndOntologyTarget(t *testing.T) {
	def := validDefinition()
	def.Spec.Nodes[1].OperatorRef = "workspace.unpublished@1"
	def.Spec.Target.Ref = "UnknownEntity"
	result := ValidateDefinition(def, BuiltinOperatorRegistry(), testOntology())
	if result.Valid {
		t.Fatal("unknown operator and ontology target must be rejected")
	}
	assertIssueCode(t, result, "node.operator_unknown")
	assertIssueCode(t, result, "target.entity_unknown")
}

func TestValidateDefinition_RejectsPortMismatchAndCycle(t *testing.T) {
	def := validDefinition()
	def.Spec.Edges = append(def.Spec.Edges,
		DefinitionEdge{ID: "bad", From: EdgeEndpoint{Node: "source", Port: "records"}, To: EdgeEndpoint{Node: "gate", Port: "candidates"}},
		DefinitionEdge{ID: "cycle", From: EdgeEndpoint{Node: "map", Port: "candidates"}, To: EdgeEndpoint{Node: "source", Port: "records"}},
	)
	result := ValidateDefinition(def, BuiltinOperatorRegistry(), testOntology())
	if result.Valid {
		t.Fatal("port mismatch and cycle must be rejected")
	}
	assertIssueCode(t, result, "edge.port_incompatible")
	assertIssueCode(t, result, "definition.cycle")
}

func TestValidateDefinition_RequiresConfiguredWriteGate(t *testing.T) {
	def := validDefinition()
	delete(def.Spec.Nodes[3].Config, "human_confirm")
	result := ValidateDefinition(def, BuiltinOperatorRegistry(), testOntology())
	assertIssueCode(t, result, "node.config_required")
}

func TestValidateDefinition_RejectsOperatorFromAnotherProfile(t *testing.T) {
	def := validDefinition()
	def.Spec.Nodes[1].OperatorRef = "document.extract@1"
	def.Spec.Nodes[1].Config = map[string]any{"target_schema_ref": "entity://Organization"}
	result := ValidateDefinition(def, BuiltinOperatorRegistry(), testOntology())
	assertIssueCode(t, result, "node.profile_incompatible")
}

func TestOperatorPack_ExposesRealSkillOperatorOnlyToDocumentProfile(t *testing.T) {
	extensions, err := LoadOperatorPacks("../../operator_packs")
	if err != nil {
		t.Fatalf("load operator packs: %v", err)
	}
	descriptor, ok := extensions.Resolve("skill.discover-sop-from-evidence@0.1")
	if !ok || descriptor.Implementation != "skill://discover-sop-from-evidence@0.1" || len(descriptor.Profiles) != 1 || descriptor.Profiles[0] != "document" {
		t.Fatalf("unexpected skill operator descriptor: %#v", descriptor)
	}
}

func TestCompileDefinition_BuildsParallelSinkStage(t *testing.T) {
	definition := validDefinition()
	plan, validation := CompileDefinition(definition, BuiltinOperatorRegistry(), testOntology())
	if !validation.Valid || plan == nil {
		t.Fatalf("compile failed: %#v", validation.Issues)
	}
	if len(plan.Stages) != 4 {
		t.Fatalf("stages=%d want 4", len(plan.Stages))
	}
	last := plan.Stages[len(plan.Stages)-1]
	if len(last.Nodes) != 2 || last.Nodes[0].Node.ID != "load" || last.Nodes[1].Node.ID != "quarantine" {
		t.Fatalf("last stage must contain parallel sinks: %#v", last.Nodes)
	}
}

func assertIssueCode(t *testing.T, result ValidationResult, code string) {
	t.Helper()
	for _, issue := range result.Issues {
		if issue.Code == code {
			return
		}
	}
	t.Fatalf("missing issue code %q in %#v", code, result.Issues)
}
