package review

import "fmt"

// Assigner 审核分配器 — 根据 review_rules 匹配审核员并分配
type Assigner struct {
	identity IdentityProvider
	queue    *Queue
}

func NewAssigner(identity IdentityProvider, queue *Queue) *Assigner {
	return &Assigner{identity: identity, queue: queue}
}

// Assign 为任务分配审核员（负载均衡：选当前任务最少的）
func (a *Assigner) Assign(taskID string) error {
	task := a.queue.Get(taskID)
	if task == nil {
		return fmt.Errorf("task %s not found", taskID)
	}

	reviewers, err := a.identity.GetReviewers(task.SkillTag)
	if err != nil {
		return fmt.Errorf("get reviewers: %w", err)
	}
	if len(reviewers) == 0 {
		return fmt.Errorf("no reviewers for skill_tag: %s", task.SkillTag)
	}

	// 负载均衡：选当前已分配任务最少的审核员
	best := reviewers[0]
	bestLoad := len(a.queue.GetByAssignee(best.UserID))
	for _, r := range reviewers[1:] {
		load := len(a.queue.GetByAssignee(r.UserID))
		if load < bestLoad {
			best = r
			bestLoad = load
		}
	}

	a.queue.Assign(taskID, best.UserID)
	return nil
}
