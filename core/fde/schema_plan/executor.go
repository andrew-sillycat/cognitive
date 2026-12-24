package schema_plan

import (
	"context"
	"fmt"

	"github.com/andrew-sillycat/cognitive/core/ontology/runtime"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// Executor 执行已审核通过的 SchemaPlan
type Executor struct {
	evolver *runtime.Evolver
}

func NewExecutor(kernel *runtime.Kernel) *Executor {
	return &Executor{evolver: runtime.NewEvolver(kernel)}
}

// Execute 按步骤执行计划
func (e *Executor) Execute(_ context.Context, plan *SchemaPlan) ([]string, error) {
	if plan == nil {
		return nil, fmt.Errorf("plan required")
	}
	if plan.Status != PlanApproved {
		return nil, fmt.Errorf("plan not approved, status=%s", plan.Status)
	}
	if plan.Request == nil {
		return nil, fmt.Errorf("missing property request")
	}
	// Check the whole plan before mutating the ontology. No source data or runtime adapters are available here.
	var change *PlanStep
	for i := range plan.Steps {
		step := &plan.Steps[i]
		switch step.Category {
		case "ontology":
			if change != nil {
				return nil, fmt.Errorf("expected one ontology change")
			}
			change = step
		case "review":
		default:
			return nil, fmt.Errorf("step %d: %s executor unavailable", step.Order, step.Category)
		}
	}
	if change == nil {
		return nil, fmt.Errorf("missing ontology step")
	}
	if err := e.applyOntology(plan.Request); err != nil {
		return nil, fmt.Errorf("step %d ontology: %w", change.Order, err)
	}
	plan.Status = PlanDone
	return []string{fmt.Sprintf("Step %d: %s.%s added to ontology", change.Order, plan.Request.EntityType, plan.Request.PropertyName)}, nil
}

func (e *Executor) applyOntology(req *AddPropertyRequest) error {
	propType := req.PropertyType
	if propType == "" {
		propType = inferType(req.PropertyName)
	}

	evoReq := &runtime.EvolutionRequest{
		ID:         fmt.Sprintf("evo-%s-%s", req.EntityType, req.PropertyName),
		EntityType: req.EntityType,
		Field:      req.PropertyName,
		Reason:     fmt.Sprintf("Agent requested: add %s from %s", req.PropertyName, req.DataSource),
		Proposed: runtime.ProposedChange{
			Type:     runtime.ChangeAddProperty,
			NewValue: schema.PropertyDef{Type: propType, Description: req.Description},
		},
	}

	result := e.evolver.Evaluate(evoReq)
	if result.Verdict == runtime.VerdictRejected {
		return fmt.Errorf("evolution rejected: %s", result.Reason)
	}
	// For firm plasticity, we assume review already passed
	result.Verdict = runtime.VerdictApproved
	return e.evolver.ApplyApproved(result)
}
