package planner

import (
	"context"
	"fmt"
	"sync"
)

// Executor 执行 ExecutionPlan，按拓扑排序并行调度
type Executor struct {
	registry *StorageRegistry
}

func NewExecutor(registry *StorageRegistry) *Executor {
	return &Executor{registry: registry}
}

// Execute 执行计划，返回聚合结果
func (e *Executor) Execute(ctx context.Context, plan *ExecutionPlan) (*QueryResult, error) {
	results := make(map[string]*StepResult, len(plan.Steps))
	var mu sync.Mutex

	batches := plan.Batches()
	for _, batch := range batches {
		var wg sync.WaitGroup
		errs := make([]error, len(batch))

		for bi, stepIdx := range batch {
			wg.Add(1)
			go func(idx, batchIdx int) {
				defer wg.Done()
				step := plan.Steps[idx]

				// 注入依赖结果
				step = e.injectDeps(step, results, &mu)

				adapter := e.registry.Get(step.Storage)
				if adapter == nil {
					errs[batchIdx] = fmt.Errorf("no adapter for storage: %s", step.Storage)
					return
				}

				result, err := adapter.Execute(ctx, step)
				if err != nil {
					errs[batchIdx] = err
					return
				}

				mu.Lock()
				results[step.ID] = result
				mu.Unlock()
			}(stepIdx, bi)
		}
		wg.Wait()

		for _, err := range errs {
			if err != nil {
				return nil, err
			}
		}
	}

	return e.merge(results, plan), nil
}

func (e *Executor) injectDeps(step QueryStep, results map[string]*StepResult, mu *sync.Mutex) QueryStep {
	if len(step.DependsOn) == 0 {
		return step
	}
	mu.Lock()
	defer mu.Unlock()

	// hydrate: 从前序 traverse 结果中提取实体 ID 列表
	if step.Operation == "hydrate" {
		for _, depID := range step.DependsOn {
			if r, ok := results[depID]; ok && len(r.Entities) > 0 {
				ids := make([]string, len(r.Entities))
				for i, ent := range r.Entities {
					ids[i] = ent.ID
				}
				if step.Filters == nil {
					step.Filters = map[string]any{}
				}
				step.Filters["entity_ids"] = ids
			}
		}
	}

	// get_raw_file: 从 provenance 结果中提取 raw_url
	if step.Operation == "get_raw_file" {
		for _, depID := range step.DependsOn {
			if r, ok := results[depID]; ok && r.Provenance != nil {
				if url, ok := r.Provenance["raw_url"].(string); ok {
					step.QueryText = url
				}
			}
		}
	}

	return step
}

func (e *Executor) merge(results map[string]*StepResult, plan *ExecutionPlan) *QueryResult {
	qr := &QueryResult{
		Properties: map[string]any{},
		Freshness:  "fresh",
	}

	for _, step := range plan.Steps {
		r, ok := results[step.ID]
		if !ok || r == nil {
			continue
		}

		for k, v := range r.Properties {
			qr.Properties[k] = v
		}
		qr.Chunks = append(qr.Chunks, r.Chunks...)
		qr.Related = append(qr.Related, r.Entities...)
		for k, v := range r.Provenance {
			if qr.Provenance == nil {
				qr.Provenance = map[string]any{}
			}
			qr.Provenance[k] = v
		}
		if r.Stale {
			qr.Freshness = "stale"
		}
	}
	return qr
}
