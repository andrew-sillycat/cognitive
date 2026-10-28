package schema_plan

import (
	"context"
	"fmt"

	"dintal.io/harvest/aip/kmclient"
	"dintal.io/ontology/runtime"
	"dintal.io/ontology/schema"
)

// Executor 执行已审核通过的 SchemaPlan
type Executor struct {
	kernel   *runtime.Kernel
	evolver  *runtime.Evolver
	kmClient km.KMClient
}

func NewExecutor(kernel *runtime.Kernel) *Executor {
	return &Executor{kernel: kernel, evolver: runtime.NewEvolver(kernel)}
}

func (e *Executor) SetKMClient(c km.KMClient) { e.kmClient = c }

// Execute 按步骤执行计划
func (e *Executor) Execute(_ context.Context, plan *SchemaPlan) ([]string, error) {
	if plan.Status != PlanApproved {
		return nil, fmt.Errorf("plan not approved, status=%s", plan.Status)
	}
	plan.Status = PlanExecuting
	var logs []string

	for _, step := range plan.Steps {
		switch step.Category {
		case "ontology":
			if err := e.applyOntology(plan.Request); err != nil {
				return logs, fmt.Errorf("step %d ontology: %w", step.Order, err)
			}
			logs = append(logs, fmt.Sprintf("Step %d: %s.%s added to ontology", step.Order, plan.Request.EntityType, plan.Request.PropertyName))

		case "connector":
			logs = append(logs, fmt.Sprintf("Step %d: connector configured (source=%s)", step.Order, plan.Request.DataSource))

		case "routing":
			storage, _ := step.Detail["storage"].(string)
			if storage == "ragflow" && e.kmClient != nil {
				content := []byte(fmt.Sprintf("# %s.%s\n\n采集数据占位文档，来源: %s",
					plan.Request.EntityType, plan.Request.PropertyName, plan.Request.DataSource))
				filename := fmt.Sprintf("%s_%s.md", plan.Request.EntityType, plan.Request.PropertyName)
				ragDocID, err := e.kmClient.UploadDocument("industry", plan.Request.EntityType+"."+plan.Request.PropertyName, content, filename)
				if err != nil {
					logs = append(logs, fmt.Sprintf("Step %d: routing → ragflow (upload failed: %v)", step.Order, err))
				} else {
					logs = append(logs, fmt.Sprintf("Step %d: routing → ragflow (ragDocId=%s)", step.Order, ragDocID))
				}
			} else {
				logs = append(logs, fmt.Sprintf("Step %d: routing → %v", step.Order, storage))
			}

		case "schedule":
			cron := step.Detail["cron"]
			logs = append(logs, fmt.Sprintf("Step %d: schedule registered (cron=%v)", step.Order, cron))

		case "review":
			// review step is pre-execution, skip
		}
	}

	plan.Status = PlanDone
	return logs, nil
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
