package engine

import (
	"context"
	"fmt"
	"time"

	"dintal.io/harvest/fde/review"
	"dintal.io/ontology/provenance"
	"dintal.io/ontology/registry"
)

type CollectRequest struct {
	EntityType string
	Field      string
	Source     string
	Schedule   string
}

type CollectResult struct {
	GapCount    int
	Ingested    int
	ReviewTasks []string
	Assignees   []string
}

// Collect 采集链路：Gap检测 → 模拟采集 → 入库(unverified) → 触发审核
func (e *Engine) Collect(ctx context.Context, req CollectRequest) (*CollectResult, error) {
	if e.store == nil {
		return nil, fmt.Errorf("no registry store configured")
	}
	if e.trigger == nil {
		return nil, fmt.Errorf("no review trigger configured")
	}

	// ① Gap 检测：查缺少该字段的实体
	entities, err := e.store.Query(ctx, registry.EntityFilter{EntityType: req.EntityType})
	if err != nil {
		return nil, fmt.Errorf("query entities: %w", err)
	}

	var gaps []*registry.Entity
	for _, ent := range entities {
		if _, has := ent.Props[req.Field]; !has {
			gaps = append(gaps, ent)
		}
	}

	result := &CollectResult{GapCount: len(gaps)}

	// ② 模拟采集 + 入库（Phase 1 用 mock 值）
	now := time.Now()
	for _, ent := range gaps {
		ent.Props[req.Field] = mockCollectValue(req.Field)
		ent.LifecycleState = registry.LifecycleExperimental
		if err := e.store.Put(ctx, ent); err != nil {
			continue
		}
		result.Ingested++

		// 写入 provenance
		if e.tracker != nil {
			e.tracker.Record(ctx, &provenance.Provenance{
				EntityID:     ent.ID,
				PropertyName: req.Field,
				Origin: provenance.Origin{
					SourceID:    req.Source,
					CollectedAt: now,
				},
				Derivation: provenance.Derivation{
					Pipeline:         "harvest-collect",
					ExtractorVersion: "mock-v1",
					Confidence:       0.7,
					DerivedAt:        now,
				},
				CreatedAt: now,
			})
		}

		// ③ 触发审核
		taskID := fmt.Sprintf("review-%s-%s", ent.ID, req.Field)
		if err := e.trigger.Submit(ent.ID, ent.EntityType, taskID); err == nil {
			result.ReviewTasks = append(result.ReviewTasks, taskID)
			if task := e.reviewQueue.Get(taskID); task != nil {
				result.Assignees = append(result.Assignees, task.Assignee)
			}
		}
	}

	return result, nil
}

func mockCollectValue(field string) any {
	switch {
	case containsAny(field, "count", "num", "amount"):
		return 10000
	case containsAny(field, "price", "cost"):
		return 99.99
	case containsAny(field, "date", "time"):
		return "2025-01-01"
	default:
		return "mock_value"
	}
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if len(s) >= len(sub) {
			for i := 0; i <= len(s)-len(sub); i++ {
				if s[i:i+len(sub)] == sub {
					return true
				}
			}
		}
	}
	return false
}

// SetReview 注入审核组件（Engine 创建后调用）
func (e *Engine) SetReview(trigger *review.Trigger, queue *review.Queue) {
	e.trigger = trigger
	e.reviewQueue = queue
}

// SetTracker 注入溯源追踪器
func (e *Engine) SetTracker(t provenance.Tracker) {
	e.tracker = t
}
