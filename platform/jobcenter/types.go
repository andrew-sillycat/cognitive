// Package jobcenter 是平台统一的作业调度中枢（T-028）。
//
// 横切能力：把元数据采集 / 知识入图 / 能力运行等各类后台作业，统一成可排期、
// 触发、重试、串接的「作业」。作业中心只认「信封」，不拆「信里写啥」——
// 各域声明 JobTypeDescriptor + 注册 executor，调度/重试/触发链/运行记录上浮到这里。
//
// 依据 T-028 spec。Red Line：不 hardcode job_type、不懂作业内部、Phase 1 只线性
// 触发链（不做 DAG 画布 / 分支 / worker 池）。
package jobcenter

import (
	"context"
	"time"
)

// ScheduleMode 调度模式。
type ScheduleMode string

const (
	ModeOnce      ScheduleMode = "once"      // 一次性
	ModeCron      ScheduleMode = "cron"      // cron 表达式
	ModeInterval  ScheduleMode = "interval"  // 固定间隔
	ModeTriggered ScheduleMode = "triggered" // 被上游作业完成触发
)

// RunStatus 运行状态（统一信封，所有 job_type 同构）。
type RunStatus string

const (
	RunQueued  RunStatus = "queued"
	RunRunning RunStatus = "running"
	RunDone    RunStatus = "done"
	RunFailed  RunStatus = "failed"
	RunHalted  RunStatus = "halted"
)

// JobTypeDescriptor 各域声明的作业类型描述符（驱动作业中心渲染，不 hardcode）。
type JobTypeDescriptor struct {
	JobType       string         `json:"job_type"`
	DisplayName   string         `json:"display_name"`
	OwnerModule   string         `json:"owner_module"`
	Icon          string         `json:"icon,omitempty"`
	ParamsSchema  map[string]any `json:"params_schema,omitempty"` // 新建调度表单由此渲染
	ScheduleModes []ScheduleMode `json:"schedule_modes,omitempty"`
	Metrics       []string       `json:"metrics,omitempty"`     // 该类型上报哪些监控摘要字段
	DetailView    DetailView     `json:"detail_view,omitempty"` // 领域详情 deep-link
}

// DetailView 领域运行详情入口（作业中心不复制领域 UI，deep-link 回源模块）。
type DetailView struct {
	Mode string `json:"mode"` // deep_link | embed_fragment
	URL  string `json:"url"`  // 含 {run_id} 占位
}

// Schedule 调度计划。
type Schedule struct {
	ID        string         `json:"id"`
	JobType   string         `json:"job_type"`
	Mode      ScheduleMode   `json:"mode"`
	Cron      string         `json:"cron,omitempty"`
	Interval  time.Duration  `json:"interval,omitempty"`
	TriggerOn string         `json:"trigger_on,omitempty"` // mode=triggered：上游 job_type 完成触发
	Params    map[string]any `json:"params,omitempty"`
	Enabled   bool           `json:"enabled"`
	Retry     int            `json:"retry"`   // 最大重试次数
	Backoff   time.Duration  `json:"backoff"` // 退避
	NextRun   string         `json:"next_run,omitempty"`
}

// Run 一次运行的统一信封（横切，所有 job_type 必报）。
// 作业中心的列表/统计/状态机全靠它；领域详情靠 deep-link，不进信封。
type Run struct {
	RunID         string         `json:"run_id"`
	JobType       string         `json:"job_type"`
	ScheduleID    string         `json:"schedule_id,omitempty"`
	Status        RunStatus      `json:"status"`
	TriggerSource string         `json:"trigger_source"` // manual | schedule | chain:<upstream>
	StartedAt     time.Time      `json:"started_at"`
	EndedAt       time.Time      `json:"ended_at,omitempty"`
	Retry         int            `json:"retry"` // 本次是第几次重试
	ErrorSummary  string         `json:"error_summary,omitempty"`
	ProvenanceRef string         `json:"provenance_ref,omitempty"`
	Metrics       map[string]any `json:"metrics,omitempty"` // 描述符声明字段的摘要值
	Artifacts     []string       `json:"artifacts,omitempty"`
}

// Duration 返回运行耗时。
func (r Run) Duration() time.Duration {
	if r.EndedAt.IsZero() {
		return time.Since(r.StartedAt)
	}
	return r.EndedAt.Sub(r.StartedAt)
}

// ExecResult 是 executor 执行产出（域内逻辑的结果摘要，回填信封）。
type ExecResult struct {
	Metrics       map[string]any
	Artifacts     []string
	ProvenanceRef string
}

// Executor 是某 job_type 的域内执行逻辑。作业中心调它，不懂它内部干啥。
// 各域（采集/入图/能力）实现并注册。返回 error 触发重试/标失败。
type Executor func(ctx context.Context, params map[string]any) (ExecResult, error)
