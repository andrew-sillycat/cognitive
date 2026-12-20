package jobcenter

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Store 持久化运行记录与调度（横切，与 job_type 无关）。
type Store interface {
	SaveSchedule(ctx context.Context, s Schedule) error
	GetSchedule(ctx context.Context, id string) (*Schedule, error)
	ListSchedules(ctx context.Context, jobType string) ([]Schedule, error)
	SaveRun(ctx context.Context, r Run) error
	GetRun(ctx context.Context, id string) (*Run, error)
	ListRuns(ctx context.Context, jobType string, status RunStatus) ([]Run, error)
}

// Center 是作业调度中枢。
type Center struct {
	mu    sync.RWMutex
	store Store
	types map[string]JobTypeDescriptor // 声明式注册，不 hardcode
	execs map[string]Executor          // job_type -> 域内执行逻辑
	now   func() time.Time
	idSeq func() string
}

// NewCenter 构造作业中心。
func NewCenter(store Store, idGen func() string) *Center {
	return &Center{
		store: store,
		types: map[string]JobTypeDescriptor{},
		execs: map[string]Executor{},
		now:   time.Now,
		idSeq: idGen,
	}
}

// RegisterType 声明式注册 job_type + 域内 executor（各域启动时调）。幂等，按 job_type 覆盖。
// 落实 Red Line 1：作业中心不枚举 job_type，由各域注册。
func (c *Center) RegisterType(d JobTypeDescriptor, exec Executor) error {
	if d.JobType == "" {
		return fmt.Errorf("jobcenter: job_type required")
	}
	if exec == nil {
		return fmt.Errorf("jobcenter: executor required for %s", d.JobType)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.types[d.JobType] = d
	c.execs[d.JobType] = exec
	return nil
}

// Types 返回已注册描述符（驱动 GET /api/jobs/types 的渲染）。
func (c *Center) Types() []JobTypeDescriptor {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]JobTypeDescriptor, 0, len(c.types))
	for _, d := range c.types {
		out = append(out, d)
	}
	return out
}

// Trigger 立即运行一次某 job_type（手动/调度/链触发）。
// 同步执行 executor，按 Schedule.Retry 重试，记录统一信封。
// triggerSource: manual | schedule:<id> | chain:<upstream_job_type>
func (c *Center) Trigger(ctx context.Context, jobType string, params map[string]any, triggerSource string, retry int, backoff time.Duration) (Run, error) {
	return c.trigger(ctx, jobType, params, triggerSource, "", retry, backoff)
}

func (c *Center) trigger(ctx context.Context, jobType string, params map[string]any, triggerSource, scheduleID string, retry int, backoff time.Duration) (Run, error) {
	c.mu.RLock()
	exec, ok := c.execs[jobType]
	c.mu.RUnlock()
	if !ok {
		return Run{}, fmt.Errorf("jobcenter: job_type %s not registered", jobType)
	}

	run := Run{
		RunID:         c.idSeq(),
		JobType:       jobType,
		Status:        RunRunning,
		TriggerSource: triggerSource,
		ScheduleID:    scheduleID,
		StartedAt:     c.now(),
	}
	if err := c.store.SaveRun(ctx, run); err != nil {
		return Run{}, fmt.Errorf("record job start: %w", err)
	}

	var res ExecResult
	var err error
	for attempt := 0; ; attempt++ {
		run.Retry = attempt
		res, err = exec(ctx, params)
		if err == nil {
			break
		}
		if attempt >= retry {
			break // 重试用尽
		}
		if backoff > 0 {
			select {
			case <-ctx.Done():
				err = ctx.Err()
			case <-time.After(backoff):
			}
		}
	}

	run.EndedAt = c.now()
	if err != nil {
		run.Status = RunFailed
		run.ErrorSummary = err.Error()
	} else {
		run.Status = RunDone
		run.Metrics = res.Metrics
		run.Artifacts = res.Artifacts
		run.ProvenanceRef = res.ProvenanceRef
	}
	if saveErr := c.store.SaveRun(ctx, run); saveErr != nil {
		return run, fmt.Errorf("record job outcome %s: %w", run.Status, saveErr)
	}

	// 线性触发链：成功后触发以本 job_type 为 trigger_on 的 triggered 调度（Phase 1 只线性）。
	if run.Status == RunDone {
		c.fireChain(ctx, jobType)
	}
	return run, err
}

// fireChain 触发下游 triggered 调度（A 完成 → B）。线性，无分支无回环。
func (c *Center) fireChain(ctx context.Context, upstream string) {
	all, err := c.store.ListSchedules(ctx, "")
	if err != nil {
		return
	}
	for _, s := range all {
		if s.Enabled && s.Mode == ModeTriggered && s.TriggerOn == upstream {
			// 防自触发回环：下游 job_type 不得等于上游。
			if s.JobType == upstream {
				continue
			}
			_, _ = c.Trigger(ctx, s.JobType, s.Params, "chain:"+upstream, s.Retry, s.Backoff)
		}
	}
}

// CreateSchedule 创建调度计划。
func (c *Center) CreateSchedule(ctx context.Context, s Schedule) (Schedule, error) {
	c.mu.RLock()
	_, ok := c.types[s.JobType]
	c.mu.RUnlock()
	if !ok {
		return Schedule{}, fmt.Errorf("jobcenter: job_type %s not registered", s.JobType)
	}
	if s.ID == "" {
		s.ID = c.idSeq()
	}
	if err := c.store.SaveSchedule(ctx, s); err != nil {
		return Schedule{}, err
	}
	return s, nil
}

// RunSchedule 立即按某调度运行一次（POST /schedules/{id}/runs）。
func (c *Center) RunSchedule(ctx context.Context, scheduleID string, overrideParams map[string]any) (Run, error) {
	s, err := c.store.GetSchedule(ctx, scheduleID)
	if err != nil || s == nil {
		return Run{}, fmt.Errorf("jobcenter: schedule %s not found", scheduleID)
	}
	params := s.Params
	if overrideParams != nil {
		params = overrideParams
	}
	return c.trigger(ctx, s.JobType, params, "schedule:"+scheduleID, scheduleID, s.Retry, s.Backoff)
}
