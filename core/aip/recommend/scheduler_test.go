package recommend

import (
	"context"
	"testing"
)

// TestSchedulerComputesBatchIntoStore 调度器跑一轮后，batch 探针结果落进缓存，
// 之后实时 Recommend() 能读到（实时路径不内联 batch）。
func TestSchedulerComputesBatchIntoStore(t *testing.T) {
	store := NewMemRecommendationStore()
	eng := NewEngine(nil)

	ranBatch := 0
	eng.Register(&Recommender{
		CapabilityID: "x",
		Probes: []Probe{
			&stubProbe{id: "batch1", kind: ProbeBatch, by: ResolvedByData, ranLog: &ranBatch,
				cands: []Candidate{testCandidate("画像候选", 0.7, ResolvedByData)}},
		},
	})

	sched := NewScheduler(eng, store, nil)
	sched.Register(ScheduleTarget{
		CapabilityID: "x",
		EntityIDs:    []string{"Task"},
		ContextFn:    func() *RecommendContext { return &RecommendContext{EntityIDs: []string{"Task"}} },
	})

	// 直接跑一轮（不依赖 cron 计时）
	sched.runOnce(context.Background())

	if ranBatch != 1 {
		t.Fatalf("batch probe ran %d times, want 1", ranBatch)
	}

	// 缓存里应有结果，且盖了 ComputedAt
	cached, ok := store.Get("batch1:Task")
	if !ok || len(cached) != 1 {
		t.Fatalf("cache miss after schedule run: %+v", cached)
	}
	if cached[0].ComputedAt == "" {
		t.Error("batch candidate should carry ComputedAt timestamp")
	}

	// 实时路径读缓存（batch 探针不再 Run）
	rc := &RecommendContext{EntityIDs: []string{"Task"}, Cache: store}
	res, _ := eng.Recommend(context.Background(), "x", rc)
	if ranBatch != 1 {
		t.Errorf("realtime Recommend must NOT re-run batch probe, ran=%d", ranBatch)
	}
	if len(res.Candidates) != 1 || candidateName(res.Candidates[0]) != "画像候选" {
		t.Errorf("realtime should read cached batch result, got %+v", res.Candidates)
	}
}

// TestSchedulerSkipsRealtimeProbes 调度器只预计算 batch，不碰 realtime 探针。
func TestSchedulerSkipsRealtimeProbes(t *testing.T) {
	store := NewMemRecommendationStore()
	eng := NewEngine(nil)
	ranRealtime := 0
	eng.Register(&Recommender{
		CapabilityID: "x",
		Probes: []Probe{
			&stubProbe{id: "rt", kind: ProbeRealtime, ranLog: &ranRealtime,
				cands: []Candidate{testCandidate("rt", 0.6, ResolvedByStructural)}},
		},
	})
	sched := NewScheduler(eng, store, nil)
	sched.Register(ScheduleTarget{
		CapabilityID: "x", EntityIDs: []string{"Task"},
		ContextFn: func() *RecommendContext { return &RecommendContext{EntityIDs: []string{"Task"}} },
	})
	sched.runOnce(context.Background())
	if ranRealtime != 0 {
		t.Errorf("scheduler ran realtime probe %d times, want 0 (batch only)", ranRealtime)
	}
}

// TestSchedulerBadCronSpec Start 对非法 cron spec 返回错误。
func TestSchedulerBadCronSpec(t *testing.T) {
	sched := NewScheduler(NewEngine(nil), NewMemRecommendationStore(), nil)
	if err := sched.Start(context.Background(), "not-a-cron"); err == nil {
		t.Error("expected error for bad cron spec")
		sched.Stop()
	}
}
