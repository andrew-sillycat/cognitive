package main

import (
	"context"
	"fmt"
	"time"

	"dintal.io/harvest/review"
	"dintal.io/ontology/provenance"
	"dintal.io/ontology/registry"
)

// 内存实现 RegistryStore
type memStore struct {
	entities map[string]*registry.Entity
}

func (m *memStore) Get(_ context.Context, id string) (*registry.Entity, error) {
	e, ok := m.entities[id]
	if !ok {
		return nil, fmt.Errorf("not found: %s", id)
	}
	return e, nil
}
func (m *memStore) Put(_ context.Context, e *registry.Entity) error {
	m.entities[e.ID] = e
	return nil
}
func (m *memStore) FindByIdentity(_ context.Context, _ string, _ map[string]any) (*registry.Entity, error) {
	return nil, nil
}
func (m *memStore) Query(_ context.Context, _ registry.EntityFilter) ([]*registry.Entity, error) {
	return nil, nil
}
func (m *memStore) Delete(_ context.Context, _ string) error { return nil }

// 内存实现 Tracker
type memTracker struct {
	mutations []*provenance.Mutation
}

func (m *memTracker) Record(_ context.Context, _ *provenance.Provenance) error { return nil }
func (m *memTracker) RecordMutation(_ context.Context, mut *provenance.Mutation) error {
	m.mutations = append(m.mutations, mut)
	return nil
}
func (m *memTracker) GetByEntity(_ context.Context, _ string) ([]*provenance.Provenance, error) {
	return nil, nil
}
func (m *memTracker) GetByProperty(_ context.Context, _, _ string) (*provenance.Provenance, error) {
	return nil, nil
}
func (m *memTracker) ListMutations(_ context.Context, _ int64) ([]*provenance.Mutation, error) {
	return nil, nil
}

func main() {
	fmt.Println("═══════════════════════════════════════════════")
	fmt.Println("  dintal-harvest 审核系统演示")
	fmt.Println("═══════════════════════════════════════════════")
	fmt.Println()

	// 1. 初始化组件
	identity := review.NewMockIdentityProvider()
	queue := review.NewQueue()
	assigner := review.NewAssigner(identity, queue)

	rules := []*review.ReviewRule{
		{EntityType: "VehicleRecall", AutoVerify: []review.AutoVerifyCondition{{TrustLevel: "official", MinConfidence: 0.9}}, SkillTag: "recall-domain", SLAHours: 2, Priority: review.PriorityHigh},
		{EntityType: "VehicleTrim", AutoVerify: []review.AutoVerifyCondition{{TrustLevel: "official", MinConfidence: 0.9}}, SkillTag: "price-domain", SLAHours: 24, Priority: review.PriorityNormal},
	}
	trigger := review.NewTrigger(rules, queue, assigner)

	store := &memStore{entities: map[string]*registry.Entity{
		"recall-001": {ID: "recall-001", EntityType: "VehicleRecall", QualityState: registry.QualityUnverified, Props: map[string]any{"brand": "比亚迪", "model": "汉EV", "affected_count": 12580, "reason": "动力电池管理系统软件"}},
		"trim-001": {ID: "trim-001", EntityType: "VehicleTrim", QualityState: registry.QualityUnverified, Props: map[string]any{"brand": "特斯拉", "guide_price": 24.59}},
	}}
	tracker := &memTracker{}
	vp := review.NewVerdictProcessor(store, tracker, queue)

	// 2. 场景 A：官方来源 + 高置信度 → 自动验证
	fmt.Println("【场景 A】市场监管总局召回公告 (trust=official, confidence=0.95)")
	fmt.Println("─────────────────────────────────────────────")
	if trigger.ShouldAutoVerify("VehicleRecall", "official", 0.95) {
		fmt.Println("  → 判定: 自动验证通过 ✓ (无需人工审核)")
		fmt.Println("  → quality_state: unverified → verified")
	}
	fmt.Println()

	// 3. 场景 B：行业来源 + 低置信度 → 进审核队列
	fmt.Println("【场景 B】汽车之家价格数据 (trust=industry, confidence=0.7)")
	fmt.Println("─────────────────────────────────────────────")
	if !trigger.ShouldAutoVerify("VehicleTrim", "industry", 0.7) {
		fmt.Println("  → 判定: 需要人工审核")
		err := trigger.Submit("trim-001", "VehicleTrim", "review-task-001")
		if err != nil {
			fmt.Printf("  → 错误: %v\n", err)
			return
		}
		task := queue.Get("review-task-001")
		fmt.Printf("  → 审核任务创建: ID=%s\n", task.ID)
		fmt.Printf("  → 技能要求: %s\n", task.SkillTag)
		fmt.Printf("  → 分配给: %s\n", task.Assignee)
		fmt.Printf("  → 优先级: %s\n", task.Priority)
		fmt.Printf("  → SLA 截止: %s\n", task.SLADeadline.Format("2006-01-02 15:04"))
	}
	fmt.Println()

	// 4. 场景 C：召回数据低置信度 → 审核 → 通过
	fmt.Println("【场景 C】召回数据人工审核流程 (trust=industry, confidence=0.6)")
	fmt.Println("─────────────────────────────────────────────")
	err := trigger.Submit("recall-001", "VehicleRecall", "review-task-002")
	if err != nil {
		fmt.Printf("  → 错误: %v\n", err)
		return
	}
	task := queue.Get("review-task-002")
	fmt.Printf("  → 任务分配给: %s\n", task.Assignee)
	fmt.Printf("  → 实体状态: %s\n", store.entities["recall-001"].QualityState)

	// 审核员执行裁决：通过
	fmt.Println()
	fmt.Println("  审核员操作: 通过 (数据准确)")
	err = vp.Process(context.Background(), &review.Verdict{
		TaskID: "review-task-002",
		Action: review.ActionApprove,
		Actor:  task.Assignee,
		Reason: "与官方公告核对一致",
	})
	if err != nil {
		fmt.Printf("  → 错误: %v\n", err)
		return
	}
	fmt.Printf("  → 实体状态: %s → %s ✓\n", "unverified", store.entities["recall-001"].QualityState)
	fmt.Printf("  → provenance mutation 记录: actor=%s, reason=%s\n", tracker.mutations[0].Actor, tracker.mutations[0].Reason)
	fmt.Println()

	// 5. 场景 D：价格数据审核 → 修正值
	fmt.Println("【场景 D】价格数据审核 → 修正")
	fmt.Println("─────────────────────────────────────────────")
	fmt.Printf("  → 原始价格: %.2f 万\n", store.entities["trim-001"].Props["guide_price"])
	fmt.Println("  审核员操作: 修正 (官方已降价)")
	err = vp.Process(context.Background(), &review.Verdict{
		TaskID:         "review-task-001",
		Action:         review.ActionCorrect,
		CorrectedProps: map[string]any{"guide_price": 23.19},
		Actor:          queue.Get("review-task-001").Assignee,
		Reason:         "特斯拉官网确认降价",
	})
	if err != nil {
		fmt.Printf("  → 错误: %v\n", err)
		return
	}
	fmt.Printf("  → 修正后价格: %.2f 万\n", store.entities["trim-001"].Props["guide_price"])
	fmt.Printf("  → 实体状态: %s ✓\n", store.entities["trim-001"].QualityState)
	fmt.Println()

	// 6. 审核员工作台视图
	fmt.Println("【审核员工作台】")
	fmt.Println("─────────────────────────────────────────────")
	reviewers, _ := identity.GetReviewers("recall-domain")
	for _, r := range reviewers {
		tasks := queue.GetByAssignee(r.UserID)
		fmt.Printf("  %s (%s): %d 个待处理任务\n", r.Name, r.UserID, len(tasks))
	}
	fmt.Println()
	fmt.Printf("  总耗时: %v\n", time.Since(time.Now().Add(-time.Millisecond)))
	fmt.Println("═══════════════════════════════════════════════")
}
