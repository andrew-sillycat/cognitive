package review

import (
	"fmt"
	"time"
)

// Trigger 审核触发器 — 根据 ReviewRule 判断是否需要审核
type Trigger struct {
	rules    map[string]*ReviewRule // entityType → rule
	queue    *Queue
	assigner *Assigner
}

func NewTrigger(rules []*ReviewRule, queue *Queue, assigner *Assigner) *Trigger {
	m := make(map[string]*ReviewRule, len(rules))
	for _, r := range rules {
		m[r.EntityType] = r
	}
	return &Trigger{rules: m, queue: queue, assigner: assigner}
}

// ShouldAutoVerify 判断是否可以自动验证（不需要人工审核）
func (t *Trigger) ShouldAutoVerify(entityType, trustLevel string, confidence float64) bool {
	rule, ok := t.rules[entityType]
	if !ok {
		return false
	}
	for _, cond := range rule.AutoVerify {
		if cond.TrustLevel == trustLevel && confidence >= cond.MinConfidence {
			return true
		}
	}
	return false
}

// Submit 提交审核任务（当 ShouldAutoVerify 返回 false 时调用）
func (t *Trigger) Submit(entityID, entityType, taskID string) error {
	rule, ok := t.rules[entityType]
	if !ok {
		return fmt.Errorf("no review rule for entity type: %s", entityType)
	}

	task := &ReviewTask{
		ID:          taskID,
		EntityID:    entityID,
		EntityType:  entityType,
		Priority:    rule.Priority,
		SkillTag:    rule.SkillTag,
		SLADeadline: time.Now().Add(time.Duration(rule.SLAHours) * time.Hour),
	}
	t.queue.Enqueue(task)

	return t.assigner.Assign(taskID)
}
