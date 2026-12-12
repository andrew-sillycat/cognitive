package harvestschedule

import (
	"context"
	"fmt"
	"strings"
	"time"

	"dintal.io/harvest/platform/jobcenter"
)

// Service 采集调度领域服务。
//
// 设计：harvestschedule 存前端契约的丰富字段（src_id/incr/range/profile/drift_check/on_fail 等），
// 触发/toggle/cron 时委托给 jobcenter。jobcenter.Schedule.Params 不存的字段归本包 store 保管。
//
// 不改 jobcenter 包（它是通用作业中心）；本包是采集调度对 jobcenter 的领域封装。
type Service struct {
	store   ScheduleStore
	jc      *jobcenter.Center
	jcStore jobcenter.Store
	info    DataSourceInfoProvider
	idGen   func() string
	now     func() time.Time
	runner  *CronRunner
}

// WithCronRunner attaches process-local cron execution to the persisted
// schedule service. It is optional for tests and embedded callers.
func (s *Service) WithCronRunner(runner *CronRunner) *Service {
	s.runner = runner
	return s
}

// Restore reloads persisted plans after process startup and rebuilds both the
// jobcenter schedule projection and the local cron timers.
func (s *Service) Restore(ctx context.Context) error {
	items, err := s.store.List(ctx)
	if err != nil {
		return err
	}
	for _, item := range items {
		if err := s.syncToJobCenter(ctx, item); err != nil {
			return fmt.Errorf("restore schedule %s: %w", item.ID, err)
		}
		if s.runner != nil {
			if err := s.runner.Sync(item); err != nil {
				return err
			}
		}
	}
	return nil
}

// NewService 构造采集调度服务。
// jcStore 用于查 Run 记录（today 统计）；jc 用于 Trigger/CreateSchedule/RunSchedule。
func NewService(store ScheduleStore, jc *jobcenter.Center, jcStore jobcenter.Store, info DataSourceInfoProvider, idGen func() string) *Service {
	return &Service{
		store:   store,
		jc:      jc,
		jcStore: jcStore,
		info:    info,
		idGen:   idGen,
		now:     time.Now,
	}
}

// List 过滤+返回全量（分页在 handler 层做）。
// q 匹配 src_name/task_name/task_type/cron/event_desc；mode 精确匹配；enabled 仅当参数非空时过滤。
func (s *Service) List(ctx context.Context, q, mode string, enabled *bool) ([]ScheduleItem, error) {
	all, err := s.store.List(ctx)
	if err != nil {
		return nil, err
	}
	q = strings.ToLower(strings.TrimSpace(q))
	var out []ScheduleItem
	for _, it := range all {
		if q != "" && !matchQuery(it, q) {
			continue
		}
		if mode != "" && string(it.Mode) != mode {
			continue
		}
		if enabled != nil && it.Enabled != *enabled {
			continue
		}
		out = append(out, it)
	}
	return out, nil
}

func matchQuery(it ScheduleItem, q string) bool {
	hay := strings.ToLower(strings.Join([]string{
		it.SrcName, it.TaskName, string(it.TaskType), it.Cron, it.EventDesc,
	}, " "))
	return strings.Contains(hay, q)
}

// Get 取单条。
func (s *Service) Get(ctx context.Context, id string) (*ScheduleItem, error) {
	return s.store.Get(ctx, id)
}

// Create 新建调度。从 DataSourceInfoProvider 补 src_* 衍生字段，存 store；
// 若 mode=cron 且 enabled，同步建一条 jobcenter.Schedule 让 cron 引擎接管。
func (s *Service) Create(ctx context.Context, p SchedulePayload) (ScheduleItem, error) {
	if err := validateSchedulePayload(p); err != nil {
		return ScheduleItem{}, err
	}
	if s.info == nil {
		return ScheduleItem{}, fmt.Errorf("schedule data source provider is not configured")
	}
	info, err := s.info.Info(ctx, p.SrcID)
	if err != nil {
		return ScheduleItem{}, fmt.Errorf("schedule source: %w", err)
	}
	id := s.idGen()
	item := ScheduleItem{
		ID:         id,
		SrcID:      p.SrcID,
		TaskName:   p.TaskName,
		TaskType:   p.TaskType,
		Mode:       p.Mode,
		Enabled:    true,
		Cron:       p.Cron,
		Event:      p.Event,
		EventDesc:  p.EventDesc,
		Incr:       p.Incr,
		Cursor:     p.Cursor,
		Range:      p.Range,
		Scope:      p.Scope,
		Profile:    p.Profile,
		DriftCheck: p.DriftCheck,
		OnFail:     p.OnFail,
		RetryMax:   p.RetryMax,
		NextRun:    computeNextRun(p.Mode, p.Cron, true),
		LastRun:    "—",
	}
	item.SrcName = info.Name
	item.SrcType = info.Type
	item.SrcCat = info.Category
	item.Host = info.Host
	item.DB = info.DB
	item.SrcStatus = info.Status
	if err := s.store.Save(ctx, item); err != nil {
		return ScheduleItem{}, err
	}
	if err := s.syncToJobCenter(ctx, item); err != nil {
		// 同步失败不阻断创建（调度仍可在本包读写），记录到 LastRun 不合适——只返回 item，错误上层日志。
		// trigger 时若 job_type 未注册会再报错。
		_ = err
	}
	if s.runner != nil {
		_ = s.runner.Sync(item)
	}
	return item, nil
}

// Update 编辑调度。merge payload 到现有 item，保留 id/src_* 衍生字段。
func (s *Service) Update(ctx context.Context, id string, p SchedulePayload) (ScheduleItem, error) {
	if err := validateSchedulePayload(p); err != nil {
		return ScheduleItem{}, err
	}
	existing, err := s.store.Get(ctx, id)
	if err != nil {
		return ScheduleItem{}, err
	}
	if existing == nil {
		return ScheduleItem{}, fmt.Errorf("schedule %s not found", id)
	}
	if p.SrcID != existing.SrcID {
		if s.info == nil {
			return ScheduleItem{}, fmt.Errorf("schedule data source provider is not configured")
		}
		info, infoErr := s.info.Info(ctx, p.SrcID)
		if infoErr != nil {
			return ScheduleItem{}, fmt.Errorf("schedule source: %w", infoErr)
		}
		existing.SrcID, existing.SrcName, existing.SrcType, existing.SrcCat = p.SrcID, info.Name, info.Type, info.Category
		existing.Host, existing.DB, existing.SrcStatus = info.Host, info.DB, info.Status
	}
	existing.TaskName = p.TaskName
	existing.TaskType = p.TaskType
	existing.Mode = p.Mode
	existing.Cron = p.Cron
	existing.Event = p.Event
	existing.EventDesc = p.EventDesc
	existing.Incr = p.Incr
	existing.Cursor = p.Cursor
	existing.Range = p.Range
	existing.Scope = p.Scope
	existing.Profile = p.Profile
	existing.DriftCheck = p.DriftCheck
	existing.OnFail = p.OnFail
	existing.RetryMax = p.RetryMax
	existing.NextRun = computeNextRun(existing.Mode, existing.Cron, existing.Enabled)
	if err := s.store.Save(ctx, *existing); err != nil {
		return ScheduleItem{}, err
	}
	_ = s.syncToJobCenter(ctx, *existing)
	if s.runner != nil {
		_ = s.runner.Sync(*existing)
	}
	return *existing, nil
}

// Toggle 启用/暂停。改 enabled + 重算 NextRun + 同步 jobcenter。
func (s *Service) Toggle(ctx context.Context, id string, enabled bool) (ScheduleItem, error) {
	existing, err := s.store.Get(ctx, id)
	if err != nil {
		return ScheduleItem{}, err
	}
	if existing == nil {
		return ScheduleItem{}, fmt.Errorf("schedule %s not found", id)
	}
	existing.Enabled = enabled
	existing.NextRun = computeNextRun(existing.Mode, existing.Cron, enabled)
	if err := s.store.Save(ctx, *existing); err != nil {
		return ScheduleItem{}, err
	}
	_ = s.syncToJobCenter(ctx, *existing)
	if s.runner != nil {
		_ = s.runner.Sync(*existing)
	}
	return *existing, nil
}

// Trigger 立即触发。委托 jobcenter.Center.RunSchedule（若已同步建 schedule）
// 或 Trigger（event/manual 未建 schedule 时）。
func (s *Service) Trigger(ctx context.Context, id string) (jobcenter.Run, error) {
	existing, err := s.store.Get(ctx, id)
	if err != nil || existing == nil {
		return jobcenter.Run{}, fmt.Errorf("schedule %s not found", id)
	}
	params := buildJobParams(*existing)
	// 先尝试 RunSchedule（cron 同步过 schedule 的情况）
	if _, gerr := s.jcStore.GetSchedule(ctx, id); gerr == nil {
		return s.jc.RunSchedule(ctx, id, params)
	}
	// 否则直接 Trigger（event/manual）
	triggerSource := "manual"
	return s.jc.Trigger(ctx, string(existing.TaskType), params, triggerSource, existing.RetryMax, 0)
}

// Stats 调度统计。
func (s *Service) Stats(ctx context.Context) (Stats, error) {
	all, err := s.store.List(ctx)
	if err != nil {
		return Stats{}, err
	}
	srcSet := map[string]struct{}{}
	var st Stats
	for _, it := range all {
		if it.Enabled {
			st.Enabled++
			if it.Mode == ModeCron {
				st.Cron++
			} else {
				st.EventOrManual++
			}
		}
		srcSet[it.SrcID] = struct{}{}
	}
	st.Sources = len(srcSet)
	st.Today = s.countTodayRuns(ctx, all)
	return st, nil
}

// countTodayRuns 统计今日有运行记录的调度数。
// 遍历所有 run，按 ScheduleID 去重且 StartedAt 在今日。
func (s *Service) countTodayRuns(ctx context.Context, items []ScheduleItem) int {
	today := s.now().Format("2006-01-02")
	schedIDs := map[string]struct{}{}
	for _, it := range items {
		schedIDs[it.ID] = struct{}{}
	}
	runs, err := s.jcStore.ListRuns(ctx, "", "")
	if err != nil {
		return 0
	}
	todaySchedules := map[string]struct{}{}
	for _, r := range runs {
		if r.ScheduleID == "" {
			continue
		}
		if _, ok := schedIDs[r.ScheduleID]; !ok {
			continue
		}
		if r.StartedAt.Format("2006-01-02") == today {
			todaySchedules[r.ScheduleID] = struct{}{}
		}
	}
	return len(todaySchedules)
}

// Objects 数据源对象列表（采集范围勾选用）。
func (s *Service) Objects(ctx context.Context, srcID string) ([]string, error) {
	if s.info == nil {
		return nil, fmt.Errorf("schedule data source provider is not configured")
	}
	return s.info.Objects(ctx, srcID)
}

func validateSchedulePayload(p SchedulePayload) error {
	if p.SrcID == "" {
		return fmt.Errorf("schedule: src_id is required")
	}
	if p.TaskName == "" {
		return fmt.Errorf("schedule: task_name is required")
	}
	switch p.TaskType {
	case TaskTypeMetadataHarvest, TaskTypeSourceProfile:
	default:
		return fmt.Errorf("schedule: unsupported task_type %q", p.TaskType)
	}
	switch p.Mode {
	case ModeCron:
		if p.Cron == "" {
			return fmt.Errorf("schedule: cron is required for cron mode")
		}
	case ModeEvent, ModeManual:
	default:
		return fmt.Errorf("schedule: unsupported mode %q", p.Mode)
	}
	switch p.Incr {
	case IncrFull, IncrIncremental:
	default:
		return fmt.Errorf("schedule: unsupported incr %q", p.Incr)
	}
	switch p.OnFail {
	case OnFailRetry, OnFailSkip, OnFailHalt:
	default:
		return fmt.Errorf("schedule: unsupported on_fail %q", p.OnFail)
	}
	if p.RetryMax < 0 || p.RetryMax > 20 {
		return fmt.Errorf("schedule: retry_max must be between 0 and 20")
	}
	return nil
}

// syncToJobCenter 同步调度到 jobcenter。
// mode=cron 且 enabled → 建一条 jobcenter.Schedule 让 cron 引擎接管；
// 否则不建（event/manual 触发时直接调 Center.Trigger）。
// job_type 未注册时 CreateSchedule 返回错误，此处忽略（trigger 时再报）。
func (s *Service) syncToJobCenter(ctx context.Context, item ScheduleItem) error {
	if item.Mode != ModeCron || !item.Enabled {
		return nil
	}
	js := jobcenter.Schedule{
		ID:      item.ID,
		JobType: string(item.TaskType),
		Mode:    jobcenter.ModeCron,
		Cron:    item.Cron,
		Params:  buildJobParams(item),
		Enabled: item.Enabled,
		Retry:   item.RetryMax,
		NextRun: item.NextRun,
	}
	_, err := s.jc.CreateSchedule(ctx, js)
	return err
}

// buildJobParams 把 ScheduleItem 的领域字段塞进 jobcenter.Schedule.Params。
// job_type executor（如 collector）从 params 取 src_id/range 等。
func buildJobParams(it ScheduleItem) map[string]any {
	return map[string]any{
		"src_id":      it.SrcID,
		"task_name":   it.TaskName,
		"incr":        string(it.Incr),
		"cursor":      it.Cursor,
		"range":       it.Range,
		"scope":       it.Scope,
		"profile":     it.Profile,
		"drift_check": it.DriftCheck,
		"on_fail":     string(it.OnFail),
		"retry_max":   it.RetryMax,
	}
}

// computeNextRun 根据 mode/cron/enabled 算 next_run 显示文本。
// 真实 cron 下次触发时间由 jobcenter 引擎算；这里只给前端展示用文本。
func computeNextRun(mode Mode, cron string, enabled bool) string {
	if !enabled {
		return "— (已暂停)"
	}
	switch mode {
	case ModeCron:
		return "定时 " + cron
	case ModeEvent:
		return "事件触发"
	case ModeManual:
		return "手动触发"
	}
	return "—"
}
