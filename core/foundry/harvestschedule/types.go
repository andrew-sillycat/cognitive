package harvestschedule

// 采集调度前端契约类型。
// 对应前端 web/src/fde/legacy/api/harvestSchedule.api.ts。

// ScheduleItem 调度列表/响应项（全部字段）。
type ScheduleItem struct {
	ID          string   `json:"id"`
	SrcID       string   `json:"src_id"`
	CollectorID string   `json:"collector_id,omitempty"`
	SrcName     string   `json:"src_name"`
	SrcCat      string   `json:"src_cat"`  // db | api | file | mq | upload
	SrcType     string   `json:"src_type"` // Oracle / REST / OBS / PgSQL ...
	Host        string   `json:"host"`
	DB          string   `json:"db,omitempty"`
	SrcStatus   string   `json:"src_status"` // ok | err | pending
	TaskName    string   `json:"task_name"`
	TaskType    TaskType `json:"task_type"`
	Mode        Mode     `json:"mode"`
	Enabled     bool     `json:"enabled"`
	Cron        string   `json:"cron,omitempty"`       // Quartz 6 段，mode=cron 时有值
	Event       string   `json:"event,omitempty"`      // mode=event 时的事件标识
	EventDesc   string   `json:"event_desc,omitempty"` // mode=event 时的描述
	Incr        Incr     `json:"incr"`
	Cursor      string   `json:"cursor,omitempty"` // incr=incremental 时的游标字段
	Range       []string `json:"range"`            // 采集范围（表/端点/路径）
	Scope       string   `json:"scope,omitempty"`
	Profile     bool     `json:"profile"`     // 采集后自动画像
	DriftCheck  bool     `json:"drift_check"` // Schema drift 检测
	OnFail      OnFail   `json:"on_fail"`
	RetryMax    int      `json:"retry_max"`
	NextRun     string   `json:"next_run"` // "今日 02:00" / "事件触发" / "手动触发" / "— (已暂停)"
	LastRun     string   `json:"last_run"` // "今日 02:00 · ✓ 1m52s" / "—"
}

// SchedulePayload 新建/编辑 body（不含 id/src_* 衍生字段，由后端补全）。
type SchedulePayload struct {
	SrcID       string   `json:"src_id"`
	CollectorID string   `json:"collector_id,omitempty"`
	TaskName    string   `json:"task_name"`
	TaskType    TaskType `json:"task_type"`
	Mode        Mode     `json:"mode"`
	Cron        string   `json:"cron,omitempty"`
	Event       string   `json:"event,omitempty"`
	EventDesc   string   `json:"event_desc,omitempty"`
	Incr        Incr     `json:"incr"`
	Cursor      string   `json:"cursor,omitempty"`
	Range       []string `json:"range"`
	Scope       string   `json:"scope,omitempty"`
	Profile     bool     `json:"profile"`
	DriftCheck  bool     `json:"drift_check"`
	OnFail      OnFail   `json:"on_fail"`
	RetryMax    int      `json:"retry_max"`
}

// Stats 调度统计响应。
type Stats struct {
	Sources       int `json:"sources"`         // 涉及的数据源数（去重）
	Enabled       int `json:"enabled"`         // 已启用调度数
	Cron          int `json:"cron"`            // 定时且启用的任务数
	EventOrManual int `json:"event_or_manual"` // 事件或手动且启用的任务数
	Today         int `json:"today"`           // 今日有运行记录的任务数
}

// 枚举类型。

type TaskType string

const (
	TaskTypeMetadataHarvest TaskType = "metadata_harvest"
	TaskTypeSourceProfile   TaskType = "source_profile"
)

type Mode string

const (
	ModeCron   Mode = "cron"
	ModeEvent  Mode = "event"
	ModeManual Mode = "manual"
)

type Incr string

const (
	IncrFull        Incr = "full"
	IncrIncremental Incr = "incremental"
)

type OnFail string

const (
	OnFailRetry OnFail = "retry"
	OnFailSkip  OnFail = "skip"
	OnFailHalt  OnFail = "halt"
)

// ScheduleListResponse 列表分页响应（与项目其它 list 接口约定一致）。
type ScheduleListResponse struct {
	Items []ScheduleItem `json:"items"`
	Total int            `json:"total"`
}

// TogglePayload toggle 请求体。
type TogglePayload struct {
	Enabled bool `json:"enabled"`
}

// ObjectsResponse 数据源对象列表响应。
type ObjectsResponse struct {
	Items []string `json:"items"`
}
