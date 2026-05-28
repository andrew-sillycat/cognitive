package runtime

import (
	"fmt"
	"time"

	"dintal.io/ontology/schema"
)

// Evolver 本体演化处理器 — 评估 Agent 的演化请求
type Evolver struct {
	kernel *Kernel
}

// NewEvolver 创建演化处理器
func NewEvolver(kernel *Kernel) *Evolver {
	return &Evolver{kernel: kernel}
}

// Evaluate 评估演化请求：根据 Plasticity 决定自动批准或需人工审批
func (e *Evolver) Evaluate(req *EvolutionRequest) *EvolutionResult {
	snap := e.kernel.Current()
	et, ok := snap.Model.EntityTypes[req.EntityType]
	if !ok {
		return &EvolutionResult{
			Request: req,
			Verdict: VerdictRejected,
			Reason:  fmt.Sprintf("entity type %q not found", req.EntityType),
		}
	}

	plasticity := e.resolveFieldPlasticity(&et, req.Field)

	switch plasticity {
	case schema.PlasticityRigid:
		return &EvolutionResult{
			Request: req,
			Verdict: VerdictRejected,
			Reason:  "field plasticity is rigid — cannot be modified",
		}
	case schema.PlasticityElastic:
		return &EvolutionResult{
			Request: req,
			Verdict: VerdictApproved,
			Reason:  "auto-approved: field plasticity is elastic",
		}
	default:
		return &EvolutionResult{
			Request: req,
			Verdict: VerdictPending,
			Reason:  "requires human approval: field plasticity is firm",
		}
	}
}

// ApplyApproved 将已批准的演化请求应用到当前模型（生成新版本）
func (e *Evolver) ApplyApproved(result *EvolutionResult) error {
	if result.Verdict != VerdictApproved {
		return fmt.Errorf("cannot apply non-approved evolution")
	}
	snap := e.kernel.Current()
	// 深拷贝当前模型用于变更
	newModel := deepCopyModel(snap.Model)
	if err := applyChange(newModel, result.Request); err != nil {
		return err
	}
	now := time.Now()
	result.AppliedAt = &now
	return e.kernel.Apply(newModel)
}

func (e *Evolver) resolveFieldPlasticity(et *schema.EntityTypeDef, field string) string {
	prop, ok := et.Properties[field]
	if !ok {
		return schema.PlasticityFirm
	}
	if prop.Validation == nil || prop.Validation.Plasticity == "" {
		return schema.PlasticityFirm
	}
	return prop.Validation.Plasticity
}

func deepCopyModel(src *schema.OntologyModel) *schema.OntologyModel {
	dst := &schema.OntologyModel{
		Version:     src.Version,
		Domain:      src.Domain,
		Description: src.Description,
		EntityTypes: make(map[string]schema.EntityTypeDef, len(src.EntityTypes)),
	}
	for k, v := range src.EntityTypes {
		dst.EntityTypes[k] = v
	}
	return dst
}

func applyChange(model *schema.OntologyModel, req *EvolutionRequest) error {
	switch req.Proposed.Type {
	case ChangeAddProperty:
		et := model.EntityTypes[req.EntityType]
		if et.Properties == nil {
			et.Properties = make(map[string]schema.PropertyDef)
		}
		switch v := req.Proposed.NewValue.(type) {
		case schema.PropertyDef:
			et.Properties[req.Field] = v
		default:
			et.Properties[req.Field] = schema.PropertyDef{Type: "string"}
		}
		model.EntityTypes[req.EntityType] = et
		return nil
	case ChangeValidationRange:
		et := model.EntityTypes[req.EntityType]
		prop := et.Properties[req.Field]
		if prop.Validation == nil {
			prop.Validation = &schema.ValidationDef{}
		}
		if v, ok := req.Proposed.NewValue.(map[string]float64); ok {
			if min, exists := v["min"]; exists {
				prop.Validation.Min = &min
			}
			if max, exists := v["max"]; exists {
				prop.Validation.Max = &max
			}
		}
		et.Properties[req.Field] = prop
		model.EntityTypes[req.EntityType] = et
		return nil
	default:
		return fmt.Errorf("unsupported change type: %s", req.Proposed.Type)
	}
}
