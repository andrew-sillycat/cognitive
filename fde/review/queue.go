package review

import (
	"sync"
	"time"
)

// Queue 审核队列（内存实现，后续可换 ontology RegistryStore 持久化）
type Queue struct {
	mu    sync.RWMutex
	tasks map[string]*ReviewTask
	seq   int
}

func NewQueue() *Queue {
	return &Queue{tasks: make(map[string]*ReviewTask)}
}

func (q *Queue) Enqueue(task *ReviewTask) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.seq++
	task.Status = StatusPending
	task.CreatedAt = time.Now()
	q.tasks[task.ID] = task
}

func (q *Queue) Assign(taskID, assignee string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	t, ok := q.tasks[taskID]
	if !ok || t.Status != StatusPending {
		return false
	}
	t.Assignee = assignee
	t.Status = StatusAssigned
	return true
}

func (q *Queue) Resolve(taskID string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	t, ok := q.tasks[taskID]
	if !ok || t.Status != StatusAssigned {
		return false
	}
	now := time.Now()
	t.Status = StatusResolved
	t.ResolvedAt = &now
	return true
}

func (q *Queue) GetPending(skillTag string) []*ReviewTask {
	q.mu.RLock()
	defer q.mu.RUnlock()
	var result []*ReviewTask
	for _, t := range q.tasks {
		if t.Status == StatusPending && t.SkillTag == skillTag {
			result = append(result, t)
		}
	}
	return result
}

func (q *Queue) GetByAssignee(assignee string) []*ReviewTask {
	q.mu.RLock()
	defer q.mu.RUnlock()
	var result []*ReviewTask
	for _, t := range q.tasks {
		if t.Assignee == assignee && t.Status == StatusAssigned {
			result = append(result, t)
		}
	}
	return result
}

func (q *Queue) Get(taskID string) *ReviewTask {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return q.tasks[taskID]
}
