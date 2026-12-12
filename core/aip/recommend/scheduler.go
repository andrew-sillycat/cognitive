package recommend

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
)

// Scheduler 周期预计算 batch 探针（规格 §5 调度基建）。
//
// goroutine + robfig/cron（CLAUDE.md 指定，禁 Redis/Celery/外部队列）。
// 每次 tick：对注册的 (capability, 实体集) 跑该能力的 batch 探针，结果写 RecommendationStore，
// 供实时 Recommend() 读缓存取用。实时探针不在这跑。
type Scheduler struct {
	engine *Engine
	store  RecommendationStore
	cron   *cron.Cron
	logger *slog.Logger

	mu      sync.Mutex
	targets []ScheduleTarget
	started bool
}

// ScheduleTarget 一个周期计算目标：对某能力、某租户的某批实体跑 batch 探针。
type ScheduleTarget struct {
	CapabilityID string
	TenantID     string
	EntityIDs    []string
	// ContextFn 按需构造该目标的 RecommendContext（注入 Model/Query 等）。
	// 调度器不持有快照/数据访问，由装配方通过闭包提供，保依赖单向。
	ContextFn func() *RecommendContext
}

// NewScheduler 构造调度器。logger 可 nil。
func NewScheduler(engine *Engine, store RecommendationStore, logger *slog.Logger) *Scheduler {
	if logger == nil {
		logger = slog.Default()
	}
	return &Scheduler{
		engine: engine,
		store:  store,
		cron:   cron.New(),
		logger: logger,
	}
}

// Register 登记一个周期计算目标。Start 前后均可调用（Start 后立即纳入下一轮）。
func (s *Scheduler) Register(t ScheduleTarget) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.targets = append(s.targets, t)
}

// Start 按 cronSpec 启动周期预计算，并立即跑一次冷启动填充缓存。
// cronSpec 例："@daily"、"0 3 * * *"（每日 3 点）。返回错误表示 spec 非法。
func (s *Scheduler) Start(ctx context.Context, cronSpec string) error {
	s.mu.Lock()
	if s.started {
		s.mu.Unlock()
		return nil
	}
	s.started = true
	s.mu.Unlock()

	if _, err := s.cron.AddFunc(cronSpec, func() { s.runOnce(ctx) }); err != nil {
		return err
	}
	s.cron.Start()
	// 冷启动：先跑一次，避免首日缓存全空（实时路径缓存未命中会返回空）。
	go s.runOnce(ctx)
	return nil
}

// Stop 停止调度器，释放 cron goroutine（dispose 路径明确，规格 §5）。
func (s *Scheduler) Stop() {
	if s.cron != nil {
		s.cron.Stop()
	}
}

// runOnce 跑一轮全部目标的 batch 探针，写缓存。
func (s *Scheduler) runOnce(ctx context.Context) {
	s.mu.Lock()
	targets := make([]ScheduleTarget, len(s.targets))
	copy(targets, s.targets)
	s.mu.Unlock()

	for _, t := range targets {
		s.computeTarget(ctx, t)
	}
}

// computeTarget 对单个目标跑其能力的 batch 探针，结果按 batchCacheKey 写缓存。
func (s *Scheduler) computeTarget(ctx context.Context, t ScheduleTarget) {
	r := s.engine.Recommender(t.CapabilityID)
	if r == nil || t.ContextFn == nil {
		return
	}
	rc := t.ContextFn()
	if rc == nil {
		return
	}

	for _, probe := range r.Probes {
		if probe.Kind() != ProbeBatch {
			continue // 调度器只预计算 batch 探针；realtime 走实时路径
		}
		started := time.Now()
		cands, err := probe.Run(ctx, rc)
		if err != nil {
			s.logger.Warn("recommend scheduler: probe failed",
				"capability", t.CapabilityID, "probe", probe.ID(), "err", err)
			continue
		}
		// 给候选盖上计算时间戳（实时合并时可区分新鲜度，规格 §5）
		now := nowRFC3339Sched()
		for i := range cands {
			cands[i].ComputedAt = now
		}
		key := batchCacheKey(probe, rc)
		s.store.Put(key, cands)
		s.logger.Info("recommend scheduler: batch computed",
			"capability", t.CapabilityID, "probe", probe.ID(),
			"candidates", len(cands), "took_ms", time.Since(started).Milliseconds())
	}
}

func nowRFC3339Sched() string {
	return time.Now().UTC().Format(time.RFC3339)
}
