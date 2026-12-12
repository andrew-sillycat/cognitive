package schema_plan

import (
	"dintal.io/harvest/fde/review"
)

// SubmitForReview 将 SchemaPlan 提交到审核队列
func SubmitForReview(plan *SchemaPlan, queue *review.Queue, assigner *review.Assigner) error {
	task := &review.ReviewTask{
		ID:         "review-" + plan.ID,
		EntityID:   plan.ID,
		EntityType: "OntologyEvolution",
		SkillTag:   "data-architect",
		Priority:   review.PriorityHigh,
	}
	queue.Enqueue(task)
	plan.Status = PlanPendingReview
	return assigner.Assign(task.ID)
}
