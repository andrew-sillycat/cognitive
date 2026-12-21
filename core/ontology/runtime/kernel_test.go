package runtime

import (
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func testModel(version string) *schema.OntologyModel {
	return &schema.OntologyModel{
		Version: version,
		Domain:  "test",
		EntityTypes: map[string]schema.EntityTypeDef{
			"car_model": {
				IdentityFields: []string{"brand", "name"},
				Properties: map[string]schema.PropertyDef{
					"brand": {Type: "string", Required: true},
					"name":  {Type: "string", Required: true},
					"price": {
						Type: "number",
						Validation: &schema.ValidationDef{
							Min:        floatPtr(0),
							Max:        floatPtr(500000),
							Plasticity: schema.PlasticityElastic,
						},
					},
					"vin": {
						Type: "string",
						Validation: &schema.ValidationDef{
							Pattern:    "^[A-Z0-9]{17}$",
							Plasticity: schema.PlasticityRigid,
						},
					},
				},
			},
		},
	}
}

func floatPtr(f float64) *float64 { return &f }

func TestKernelHotReload(t *testing.T) {
	k := NewKernel(testModel("1.0.0"))
	if k.Current().Version != "1.0.0" {
		t.Fatal("initial version mismatch")
	}

	var hookCalled bool
	k.OnReload(func(old, new *Snapshot) {
		hookCalled = true
	})

	err := k.Apply(testModel("2.0.0"))
	if err != nil {
		t.Fatalf("apply failed: %v", err)
	}
	if k.Current().Version != "2.0.0" {
		t.Fatal("version not updated after reload")
	}
	if !hookCalled {
		t.Fatal("reload hook not called")
	}
	if len(k.History()) != 2 {
		t.Fatalf("expected 2 history entries, got %d", len(k.History()))
	}
}

func TestKernelApplyRejectsBrokenFinalAssetReference(t *testing.T) {
	k := NewKernel(testModel("1.0.0"))
	candidate := testModel("2.0.0")
	candidate.AnalysisSpecs = []schema.AnalysisSpec{{DefinitionEnvelope: schema.DefinitionEnvelope{ID: "risk"}, MethodRefs: []string{"missing"}}}
	if err := k.Apply(candidate); err == nil {
		t.Fatal("expected checkpoint to reject dangling analysis reference")
	}
	if k.Current().Version != "1.0.0" {
		t.Fatalf("rejected model replaced current snapshot: %s", k.Current().Version)
	}
}

func TestKernelApplyRejectsPhase1ViolationsWithoutFinalAssets(t *testing.T) {
	k := NewKernel(testModel("1.0.0"))
	selfCycle := testModel("2.0.0")
	selfCycle.StructTypes = map[string]schema.StructTypeDef{
		"Node": {
			Alias: "自环结构体",
			Fields: map[string]schema.StructFieldDef{
				"self": {Type: schema.ValueTypeStruct, StructRef: "Node"},
			},
		},
	}
	if err := k.Apply(selfCycle); err == nil {
		t.Fatal("expected Kernel.Apply to reject self-cyclic StructType even without final solution assets")
	}
	if k.Current().Version != "1.0.0" {
		t.Fatalf("rejected model replaced active snapshot: %s", k.Current().Version)
	}
}

func TestEvolutionElasticAutoApprove(t *testing.T) {
	k := NewKernel(testModel("1.0.0"))
	ev := NewEvolver(k)
	originalSnapshot := k.Current()

	req := &EvolutionRequest{
		ID:         "evo-001",
		EntityType: "car_model",
		Field:      "price",
		Reason:     "仰望U9售价超百万，当前max=50万不合理",
		Evidence:   []string{"https://example.com/yangwang-u9"},
		Proposed: ProposedChange{
			Type:     ChangeValidationRange,
			OldValue: map[string]float64{"max": 500000},
			NewValue: map[string]float64{"max": 2000000},
		},
	}

	result := ev.Evaluate(req)
	if result.Verdict != VerdictApproved {
		t.Fatalf("expected approved, got %s: %s", result.Verdict, result.Reason)
	}

	err := ev.ApplyApproved(result)
	if err != nil {
		t.Fatalf("apply approved failed: %v", err)
	}
	// 验证新模型已生效
	snap := k.Current()
	prop := snap.Model.EntityTypes["car_model"].Properties["price"]
	if *prop.Validation.Max != 2000000 {
		t.Fatalf("expected max=2000000, got %f", *prop.Validation.Max)
	}
	original := originalSnapshot.Model.EntityTypes["car_model"].Properties["price"]
	if *original.Validation.Max != 500000 {
		t.Fatalf("historical snapshot was mutated, max=%f", *original.Validation.Max)
	}
}

func TestEvolutionRigidRejected(t *testing.T) {
	k := NewKernel(testModel("1.0.0"))
	ev := NewEvolver(k)

	req := &EvolutionRequest{
		ID:         "evo-002",
		EntityType: "car_model",
		Field:      "vin",
		Reason:     "想放宽VIN格式",
		Proposed: ProposedChange{
			Type:     ChangeValidationRange,
			NewValue: map[string]float64{},
		},
	}

	result := ev.Evaluate(req)
	if result.Verdict != VerdictRejected {
		t.Fatalf("expected rejected for rigid field, got %s", result.Verdict)
	}
}
