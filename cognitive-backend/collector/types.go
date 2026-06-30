// Package collector 是文件目录采集器（file-directory-collector）。
//
// 面向文件目录/桶（数千文件、多类型、半结构化命名），把文件 profile 后写入 Dataset。
// DB 源不经采集器（读字典即可）。采集只管"文件 → Dataset"，不碰图谱身份（身份归成图链 Load）。
//
// 依据：file-directory-collector-backend-spec.md + file-directory-collector.html
// 配置块 A 类型路由 / B 文件名规则 / C 重要性 / D 排除 / E LLM画像 / F 用途路由 /
// G 增量策略 / H 夜间调度 / 0 分类树绑定。
//
// 依赖地基：Dataset(①) · 术语库 taxonomy(②) · 作业中心 jobcenter(③)。
package collector

// CollectorStatus 采集任务状态。
type CollectorStatus string

const (
	CollectorDraft  CollectorStatus = "draft"  // 设计态，未跑
	CollectorActive CollectorStatus = "active" // 已启用，按窗口跑
	CollectorPaused CollectorStatus = "paused"
)

// Collector 采集任务聚合根。一个文件目录/桶一个 Collector。
type Collector struct {
	ID        string          `json:"id"`
	SourceID  string          `json:"source_id"` // 关联 DataSource（file 目录源）
	Bucket    string          `json:"bucket"`
	Prefix    string          `json:"prefix"` // 前缀，如 chanyeduban/
	Status    CollectorStatus `json:"status"`
	Config    CollectConfig   `json:"config"`     // 设计态配置（执行态只读）
	ConfigRev int             `json:"config_rev"` // 配置版本（改规则不影响已 profile 文件）
	CreatedAt string          `json:"created_at"`
	UpdatedAt string          `json:"updated_at"`
}

// CollectConfig 设计态配置。对应 mock 的 0/A/B/C/D/E/F/G/H 配置块。
type CollectConfig struct {
	TaxonomyBinding TaxonomyBinding // 0 分类树绑定（状态树骨架来源）
	TypeRoutes      []TypeRoute     // A 类型路由
	NameRules       []NameRule      // B 文件名提取规则
	ImpRules        []ImpRule       // C 重要性规则
	ExcludeRules    []ExcludeRule   // D 排除规则
	LlmProfile      LlmProfileConf  // E LLM 画像配置
	UsageRules      []UsageRule     // F 用途路由（硬规则覆盖 LLM）
	Incremental     IncrementalConf // G 增量策略
	Window          NightWindow     // H 夜间调度
}

// 0 分类树绑定：选术语库哪棵树作状态树骨架。
type TaxonomyBinding struct {
	PrimaryKind string `json:"primary_kind"` // domain | dept | filetype（钻取主维度）
}

// A 类型路由：扩展名 → 处理路径。
type TypeRoute struct {
	Extensions []string    `json:"extensions"` // pdf, docx, xls, ofd, wps...
	Handler    HandlerKind `json:"handler"`
	UseLLM     bool        `json:"use_llm"`
}

// HandlerKind 处理器类别。
type HandlerKind string

const (
	HandlerStructured HandlerKind = "structured_parse" // csv/xls，确定性 conf=1.0
	HandlerLLM        HandlerKind = "llm_extract"      // pdf/word/ofd，非确定 conf<1
	HandlerOFDConvert HandlerKind = "ofd_convert"      // ofd 先转换
	HandlerFallback   HandlerKind = "fallback"         // wps/未知，失败→红灯
)

// B 文件名提取规则：正则抽标签，归一到术语库标准词。
type NameRule struct {
	ID         string `json:"id"`
	Tag        string `json:"tag"`         // date | docno | dept | domain
	Pattern    string `json:"pattern"`     // 正则
	TaxonomyID string `json:"taxonomy_id"` // 归一目标：术语库分类节点 ID（dept/domain 必填）
}

// C 重要性规则。
type ImpRule struct {
	Pattern string   `json:"pattern"` // 含发文号/年度计划=高；征求意见稿/草稿=低
	Level   ImpLevel `json:"level"`
}

// ImpLevel 重要性。
type ImpLevel string

const (
	ImpHigh ImpLevel = "high" // 优先跑
	ImpMid  ImpLevel = "mid"
	ImpLow  ImpLevel = "low"  // 靠后/跳过
)

// D 排除规则：命中直接跳过，不入队、不占灯位、不计入统计。
type ExcludeRule struct {
	Kind  ExcludeKind `json:"kind"`  // ext | prefix | dir
	Value string      `json:"value"` // .tmp / ~$ / __MACOSX/
}

// ExcludeKind 排除维度。
type ExcludeKind string

const (
	ExcludeExt    ExcludeKind = "ext"    // 扩展名
	ExcludePrefix ExcludeKind = "prefix" // 文件名前缀
	ExcludeDir    ExcludeKind = "dir"    // 目录
)

// E LLM 画像配置（HandlerLLM 时生效）。
type LlmProfileConf struct {
	Enabled        bool    `json:"enabled"`
	Prompt         string  `json:"prompt"`
	ProcessMeta    bool    `json:"process_meta"`    // 处理字段元数据（默认 true）
	ProcessContent bool    `json:"process_content"` // 处理正文（开销大，长文本才开）
	ExtractFeature bool    `json:"extract_feature"` // 抽派生特征
	ConfidenceThr  float64 `json:"confidence_thr"`  // 低于此值 → 盲区，不落图
	LowConfDest    string  `json:"low_conf_dest"`   // gap（知识盲区）| adjudicate（冲突中心）
}

// F 用途路由：硬规则覆盖 LLM 推导（短路）。命中即定用途标签，跳过 LLM 判断。
type UsageRule struct {
	Pattern string `json:"pattern"` // 匹配文件名/类型
	Usage   string `json:"usage"`   // knowledge | data_query | rag | reference | archive
}

// G 增量策略：目录是活的，按策略处理增删改。
type IncrementalConf struct {
	OnNew      NewFilePolicy `json:"on_new"`      // 新文件
	OnModified ModifyPolicy  `json:"on_modified"` // mtime 变化
	OnDeleted  DeletePolicy  `json:"on_deleted"`  // 源端消失
}

type NewFilePolicy string

const (
	NewAutoQueue   NewFilePolicy = "auto_queue"   // 自动入队
	NewMarkConfirm NewFilePolicy = "mark_confirm" // 仅标记，手动确认后入队
)

type ModifyPolicy string

const (
	ModifyReprofile ModifyPolicy = "reprofile" // 重新 profile，覆盖旧 Dataset
	ModifyIgnore    ModifyPolicy = "ignore"    // 忽略，保留旧 profile
	ModifyConfirm   ModifyPolicy = "confirm"   // 标待确认，人工决定
)

type DeletePolicy string

const (
	DeleteMarkSourceDeleted DeletePolicy = "mark_deleted" // Dataset 标"源已删除"，保留历史
	DeleteSyncRemove        DeletePolicy = "sync_remove"  // 同步删 Dataset
	DeleteIgnore            DeletePolicy = "ignore"       // 不处理
)

// H 夜间调度窗口。
type NightWindow struct {
	Start      string `json:"start"`       // "22:00"
	End        string `json:"end"`         // "06:00"
	QuotaKind  string `json:"quota_kind"`  // token | file_count | duration
	QuotaValue int    `json:"quota_value"` // 配额上限，超出次日续跑
	MaxRetry   int    `json:"max_retry"`   // 失败次夜重试次数
}
