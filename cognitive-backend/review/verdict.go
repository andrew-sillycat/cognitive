package review

import (
	"context"
	"fmt"

	"dintal.io/ontology/provenance"
	"dintal.io/ontology/quality"
	"dintal.io/ontology/registry"
)

// VerdictProcessor 裁决处理器 — 执行审核裁决并更新实体状态
type VerdictProcessor struct {
	store   registry.RegistryStore
	tracker provenance.Tracker
	queue   *Queue
}

func NewVerdictProcessor(store registry.RegistryStore, tracker provenance.Tracker, queue *Queue) *VerdictProcessor {
	return &VerdictProcessor{store: store, tracker: tracker, queue: queue}
}

// Process 处理审核裁决
func (vp *VerdictProcessor) Process(ctx context.Context, v *Verdict) error {
	task := vp.queue.Get(v.TaskID)
	if task == nil {
		return fmt.Errorf("task %s not found", v.TaskID)
	}

	entity, err := vp.store.Get(ctx, task.EntityID)
	if err != nil {
		return fmt.Errorf("get entity: %w", err)
	}

	switch v.Action {
	case ActionApprove:
		if err := quality.TransitionQuality(string(entity.QualityState), "verified"); err != nil {
			return err
		}
		entity.QualityState = registry.QualityVerified

	case ActionReject:
		if err := quality.TransitionQuality(string(entity.QualityState), "rejected"); err != nil {
			return err
		}
		entity.QualityState = registry.QualityRejected

	case ActionCorrect:
		if err := quality.TransitionQuality(string(entity.QualityState), "verified"); err != nil {
			return err
		}
		for k, val := range v.CorrectedProps {
			entity.Props[k] = val
		}
		entity.QualityState = registry.QualityVerified

	default:
		return fmt.Errorf("unknown verdict action: %s", v.Action)
	}

	if err := vp.store.Put(ctx, entity); err != nil {
		return fmt.Errorf("update entity: %w", err)
	}

	// 记录 provenance mutation
	mutation := &provenance.Mutation{
		MutationType: "manual_review",
		Actor:        "user:" + v.Actor,
		Reason:       v.Reason,
	}
	if v.Action == ActionCorrect {
		mutation.NewValue = v.CorrectedProps
	}
	if err := vp.tracker.RecordMutation(ctx, mutation); err != nil {
		return fmt.Errorf("record mutation: %w", err)
	}

	vp.queue.Resolve(v.TaskID)
	return nil
}
