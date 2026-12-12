package collector

// 前端展示投影层（presentation projection）。
//
// 把采集器内部领域模型（Collector / CollectConfig / FileItem）投影成前端契约
// （见 dintal-harvest-app .../cognitive/types.ts 的 Collector* 契约）。
//
// 端点：/api/harvest/collector/:id/{header,dashboard,files,config}（见 presentation_handler.go）。
// 内部领域模型是权威事实源，本层只做**读投影 + 展示派生**，不反向改写领域。
// JSON tag 一律 camelCase，直配前端 TS 契约。
//
// 事实源边界：
//   - header/config：可从已存 Collector 直接投影。
//   - files/dashboard：依赖 svc.Profile 产出的 FileItem；OBS connector（T-026）未接时为空态。
//   - 纯 UI 元数据（purposeLabels.color / examples / 各 note / purposeLlmInstruction）
//     领域模型无对应字段，本层给平台级默认或留空，缺口记 evidence。

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// ── header ──────────────────────────────────────────────────────────────────

// HeaderMeta 采集器头部元信息（对应 CollectorHeaderMeta）。
type HeaderMeta struct {
	ID         string `json:"id"`
	Bucket     string `json:"bucket"`
	Prefix     string `json:"prefix"`
	TotalFiles int    `json:"totalFiles"`
	FileTypes  string `json:"fileTypes"` // "pdf · docx · xls · ofd · wps"
	Locked     bool   `json:"locked"`    // 执行态（active）锁配置
}

// ProjectHeader 从 Collector 投影 header。totalFiles 由调用方按 profile 结果传入
// （unconfigured 时传 0，空态）。
func ProjectHeader(c Collector, totalFiles int) HeaderMeta {
	return HeaderMeta{
		ID:         c.ID,
		Bucket:     c.Bucket,
		Prefix:     c.Prefix,
		TotalFiles: totalFiles,
		FileTypes:  fileTypesLabel(c.Config.TypeRoutes),
		Locked:     c.Status == CollectorActive,
	}
}

// fileTypesLabel 从类型路由汇出 "pdf · docx · xls" 展示串（去重、去前导点、保序）。
func fileTypesLabel(routes []TypeRoute) string {
	seen := map[string]bool{}
	var exts []string
	for _, r := range routes {
		for _, e := range r.Extensions {
			e = strings.TrimPrefix(strings.TrimSpace(e), ".")
			if e == "" || seen[e] {
				continue
			}
			seen[e] = true
			exts = append(exts, e)
		}
	}
	return strings.Join(exts, " · ")
}

// ── files ───────────────────────────────────────────────────────────────────

// FileTagView 展示标签（对应 CollectorFileTag）。
type FileTagView struct {
	Kind  string `json:"kind"`  // date | dept | dom | docno
	Value string `json:"value"` // 归一后标准词
}

// FileItemView 文件列表项（对应 CollectorFileItem）。
type FileItemView struct {
	Name        string         `json:"name"`
	Ext         string         `json:"ext"`
	Status      Light          `json:"status"`     // g | y | r | w（灯）
	Tags        []FileTagView  `json:"tags"`       // 命中的展示标签
	Importance  FileImportance `json:"importance"` // h | m | l
	ProfileTime string         `json:"profileTime"`
}

// FileImportance 前端重要性枚举（h/m/l）。
type FileImportance string

const (
	ImportanceHigh FileImportance = "h"
	ImportanceMid  FileImportance = "m"
	ImportanceLow  FileImportance = "l"
)

// ProjectFiles 把内部 FileItem 列表投影成前端文件列表。
func ProjectFiles(items []FileItem) []FileItemView {
	out := make([]FileItemView, 0, len(items))
	for _, it := range items {
		out = append(out, FileItemView{
			Name:        it.Name,
			Ext:         it.Ext,
			Status:      lightOf(it.Status),
			Tags:        projectTags(it.Tags),
			Importance:  projectImportance(it.Imp),
			ProfileTime: profileTimeLabel(it),
		})
	}
	return out
}

// projectTags 领域 Tag.Kind → 前端 FileTagKind；无对应枚举（如 filetype）跳过。
func projectTags(tags []Tag) []FileTagView {
	out := make([]FileTagView, 0, len(tags))
	for _, t := range tags {
		kind, ok := tagKind(t.Kind)
		if !ok {
			continue
		}
		out = append(out, FileTagView{Kind: kind, Value: t.Value})
	}
	return out
}

func tagKind(internal string) (string, bool) {
	switch internal {
	case "domain":
		return "dom", true
	case "dept":
		return "dept", true
	case "date":
		return "date", true
	case "docno":
		return "docno", true
	default:
		return "", false // filetype 等前端无标签枚举，不展示
	}
}

func projectImportance(l ImpLevel) FileImportance {
	switch l {
	case ImpHigh:
		return ImportanceHigh
	case ImpLow:
		return ImportanceLow
	default:
		return ImportanceMid
	}
}

// profileTimeLabel 按文件状态派生展示时间串（对齐 mock：完成=时间，失败=时间·原因，排队=—）。
func profileTimeLabel(it FileItem) string {
	switch it.Status {
	case FileDone:
		return it.ProfiledAt
	case FilePending:
		return joinDot(it.ProfiledAt, "待确认")
	case FileFailed:
		if it.ProfiledAt == "" {
			return joinDot("—", it.ErrorReason)
		}
		return joinDot(it.ProfiledAt, it.ErrorReason)
	case FileRunning:
		if it.ProfiledAt == "" {
			return "— 处理中"
		}
		return it.ProfiledAt
	default: // FileQueued
		return "— 排队"
	}
}

func joinDot(a, b string) string {
	if b == "" {
		return a
	}
	return a + " · " + b
}

// ── dashboard ─────────────────────────────────────────────────────────────

// LightCounts 四灯计数（对应 CollectorDashboardContract.lights）。
type LightCounts struct {
	Green  int `json:"green"`
	Yellow int `json:"yellow"`
	Red    int `json:"red"`
	White  int `json:"white"`
}

// DeptNode 领域下的部门分布（对应 CollectorDeptNode）。
type DeptNode struct {
	Name   string `json:"name"`
	Count  int    `json:"count"`
	Status Light  `json:"status"`
}

// DomainNode 领域分布（对应 CollectorDomainNode）。
type DomainNode struct {
	Name        string     `json:"name"`
	Count       int        `json:"count"`
	Status      Light      `json:"status"`
	Departments []DeptNode `json:"departments"`
}

// PercentNode 按类型/部门的完成率分布（对应 byType/byDept 元素）。
type PercentNode struct {
	Name    string `json:"name"`
	Count   int    `json:"count"`
	Status  Light  `json:"status"`
	Percent string `json:"percent"` // "78%" 或 "—"
}

// DashboardContract 仪表盘汇总（对应 CollectorDashboardContract）。
type DashboardContract struct {
	TotalFiles        int           `json:"totalFiles"`
	CompletionPercent int           `json:"completionPercent"`
	Lights            LightCounts   `json:"lights"`
	ByDomain          []DomainNode  `json:"byDomain"`
	ByType            []PercentNode `json:"byType"`
	ByDept            []PercentNode `json:"byDept"`
}

const (
	tagDomain    = "domain"
	tagDept      = "dept"
	unclassified = "其他/未分类"
	unknownDept  = "未识别部门"
)

// ProjectDashboard 把内部 FileItem 列表聚合成仪表盘契约。
// 空列表 → 全零空态（unconfigured 时的诚实呈现）。
func ProjectDashboard(items []FileItem) DashboardContract {
	d := DashboardContract{
		TotalFiles: len(items),
		ByDomain:   []DomainNode{},
		ByType:     []PercentNode{},
		ByDept:     []PercentNode{},
	}
	for _, it := range items {
		switch lightOf(it.Status) {
		case LightGreen:
			d.Lights.Green++
		case LightYellow:
			d.Lights.Yellow++
		case LightRed:
			d.Lights.Red++
		default:
			d.Lights.White++
		}
	}
	d.CompletionPercent = pct(d.Lights.Green, len(items))
	d.ByDomain = aggregateByDomain(items)
	d.ByType = aggregateByExt(items)
	d.ByDept = aggregateByDept(items)
	return d
}

// tagValue 取文件某 kind 的标签值，无则返回 fallback。
func tagValue(it FileItem, kind, fallback string) string {
	for _, t := range it.Tags {
		if t.Kind == kind && t.Value != "" {
			return t.Value
		}
	}
	return fallback
}

func aggregateByDomain(items []FileItem) []DomainNode {
	type deptAgg struct {
		count  int
		lights []Light
	}
	type domAgg struct {
		count  int
		lights []Light
		depts  map[string]*deptAgg
		order  []string
	}
	doms := map[string]*domAgg{}
	var order []string
	for _, it := range items {
		dn := tagValue(it, tagDomain, unclassified)
		da, ok := doms[dn]
		if !ok {
			da = &domAgg{depts: map[string]*deptAgg{}}
			doms[dn] = da
			order = append(order, dn)
		}
		da.count++
		da.lights = append(da.lights, lightOf(it.Status))
		pn := tagValue(it, tagDept, unknownDept)
		pa, ok := da.depts[pn]
		if !ok {
			pa = &deptAgg{}
			da.depts[pn] = pa
			da.order = append(da.order, pn)
		}
		pa.count++
		pa.lights = append(pa.lights, lightOf(it.Status))
	}
	sortByCountDesc(order, func(k string) int { return doms[k].count })
	out := make([]DomainNode, 0, len(order))
	for _, dn := range order {
		da := doms[dn]
		sortByCountDesc(da.order, func(k string) int { return da.depts[k].count })
		depts := make([]DeptNode, 0, len(da.order))
		for _, pn := range da.order {
			pa := da.depts[pn]
			depts = append(depts, DeptNode{Name: pn, Count: pa.count, Status: worstLight(pa.lights)})
		}
		out = append(out, DomainNode{Name: dn, Count: da.count, Status: worstLight(da.lights), Departments: depts})
	}
	return out
}

func aggregateByExt(items []FileItem) []PercentNode {
	return aggregatePercent(items, func(it FileItem) string {
		if it.Ext == "" {
			return "未知"
		}
		return it.Ext
	})
}

func aggregateByDept(items []FileItem) []PercentNode {
	return aggregatePercent(items, func(it FileItem) string {
		return tagValue(it, tagDept, unknownDept)
	})
}

// aggregatePercent 按 key 分组，算 count/最差灯/完成率（green/count）。
func aggregatePercent(items []FileItem, keyOf func(FileItem) string) []PercentNode {
	type agg struct {
		count  int
		green  int
		lights []Light
	}
	m := map[string]*agg{}
	var order []string
	for _, it := range items {
		k := keyOf(it)
		a, ok := m[k]
		if !ok {
			a = &agg{}
			m[k] = a
			order = append(order, k)
		}
		a.count++
		l := lightOf(it.Status)
		a.lights = append(a.lights, l)
		if l == LightGreen {
			a.green++
		}
	}
	sortByCountDesc(order, func(k string) int { return m[k].count })
	out := make([]PercentNode, 0, len(order))
	for _, k := range order {
		a := m[k]
		out = append(out, PercentNode{
			Name:    k,
			Count:   a.count,
			Status:  worstLight(a.lights),
			Percent: percentLabel(a.green, a.count),
		})
	}
	return out
}

// sortByCountDesc 按 count 降序、同 count 按 name 升序，稳定确定输出。
func sortByCountDesc(keys []string, countOf func(string) int) {
	sort.SliceStable(keys, func(i, j int) bool {
		ci, cj := countOf(keys[i]), countOf(keys[j])
		if ci != cj {
			return ci > cj
		}
		return keys[i] < keys[j]
	})
}

func pct(part, total int) int {
	if total <= 0 {
		return 0
	}
	return (part*100 + total/2) / total // 四舍五入
}

func percentLabel(part, total int) string {
	if total <= 0 {
		return "—"
	}
	return strconv.Itoa(pct(part, total)) + "%"
}

// ── config ──────────────────────────────────────────────────────────────────

// TypeRouteView 类型路由展示（对应 CollectorTypeRouteRule）。
type TypeRouteView struct {
	Extensions string `json:"extensions"`
	Path       string `json:"path"`
	IsLlm      bool   `json:"isLlm"`
	Note       string `json:"note"`
}

// FilenameRuleView 文件名规则展示（对应 CollectorFilenameRule）。
type FilenameRuleView struct {
	Tag          string `json:"tag"`
	Pattern      string `json:"pattern"`
	Examples     string `json:"examples"`
	GlossaryBind string `json:"glossaryBind,omitempty"`
}

// ImportanceRuleView 重要性规则展示（对应 CollectorImportanceRule）。
type ImportanceRuleView struct {
	Level   FileImportance `json:"level"`
	Pattern string         `json:"pattern"`
	Note    string         `json:"note"`
}

// ExcludeRuleView 排除规则展示（对应 CollectorExcludeRule）。
type ExcludeRuleView struct {
	Kind    string `json:"kind"`
	Pattern string `json:"pattern"`
	Note    string `json:"note,omitempty"`
}

// PurposeLabelView 用途标签（对应 CollectorPurposeLabel）。
type PurposeLabelView struct {
	ID         string `json:"id"`
	Label      string `json:"label"`
	Downstream string `json:"downstream"`
	Color      string `json:"color"` // UI 拥有，后端不产（缺口）
}

// PurposeHardRuleView 用途硬规则（对应 CollectorPurposeHardRule）。
type PurposeHardRuleView struct {
	Purpose   string `json:"purpose"`
	Condition string `json:"condition"`
	Note      string `json:"note"`
}

// LlmScopeView LLM 处理范围。
type LlmScopeView struct {
	Metadata bool `json:"metadata"`
	Content  bool `json:"content"`
	Chunking bool `json:"chunking"`
}

// IncrementStrategyView 增量策略展示。
type IncrementStrategyView struct {
	NewFile      string `json:"newFile"`
	ModifiedFile string `json:"modifiedFile"`
	DeletedFile  string `json:"deletedFile"`
}

// ScheduleView 夜间调度展示。
type ScheduleView struct {
	StartHour     int `json:"startHour"`
	EndHour       int `json:"endHour"`
	QuotaPerNight int `json:"quotaPerNight"`
	RetryCount    int `json:"retryCount"`
}

// ConfigContract 采集规则配置（对应 CollectorConfigContract）。
type ConfigContract struct {
	TaxonomyTree          string                `json:"taxonomyTree"`
	TypeRoutes            []TypeRouteView       `json:"typeRoutes"`
	FilenameRules         []FilenameRuleView    `json:"filenameRules"`
	ImportanceRules       []ImportanceRuleView  `json:"importanceRules"`
	ExcludeRules          []ExcludeRuleView     `json:"excludeRules"`
	LlmPrompt             string                `json:"llmPrompt"`
	LlmScope              LlmScopeView          `json:"llmScope"`
	ConfidenceThreshold   float64               `json:"confidenceThreshold"`
	PurposeLabels         []PurposeLabelView    `json:"purposeLabels"`
	PurposeHardRules      []PurposeHardRuleView `json:"purposeHardRules"`
	PurposeLlmInstruction string                `json:"purposeLlmInstruction"`
	IncrementStrategy     IncrementStrategyView `json:"incrementStrategy"`
	Schedule              ScheduleView          `json:"schedule"`
}

// ProjectConfig 把 CollectConfig 投影成前端配置契约。
func ProjectConfig(cfg CollectConfig) ConfigContract {
	return ConfigContract{
		TaxonomyTree:          taxonomyTreeLabel(cfg.TaxonomyBinding),
		TypeRoutes:            projectTypeRoutes(cfg.TypeRoutes),
		FilenameRules:         projectNameRules(cfg.NameRules),
		ImportanceRules:       projectImpRules(cfg.ImpRules),
		ExcludeRules:          projectExcludeRules(cfg.ExcludeRules),
		LlmPrompt:             cfg.LlmProfile.Prompt,
		LlmScope:              LlmScopeView{Metadata: cfg.LlmProfile.ProcessMeta, Content: cfg.LlmProfile.ProcessContent, Chunking: false},
		ConfidenceThreshold:   cfg.LlmProfile.ConfidenceThr,
		PurposeLabels:         defaultPurposeLabels(),
		PurposeHardRules:      projectUsageRules(cfg.UsageRules),
		PurposeLlmInstruction: "",
		IncrementStrategy:     projectIncremental(cfg.Incremental),
		Schedule:              projectSchedule(cfg.Window),
	}
}

func taxonomyTreeLabel(b TaxonomyBinding) string {
	if b.PrimaryKind == "" {
		return ""
	}
	return fmt.Sprintf("分类树（primary: %s）", b.PrimaryKind)
}

func projectTypeRoutes(routes []TypeRoute) []TypeRouteView {
	out := make([]TypeRouteView, 0, len(routes))
	for _, r := range routes {
		out = append(out, TypeRouteView{
			Extensions: strings.Join(r.Extensions, " "),
			Path:       handlerPathLabel(r.Handler),
			IsLlm:      r.UseLLM,
			Note:       "",
		})
	}
	return out
}

func handlerPathLabel(h HandlerKind) string {
	switch h {
	case HandlerStructured:
		return "结构化解析 → 表头+类型推断"
	case HandlerLLM:
		return "文档抽取 → LLM 画像"
	case HandlerOFDConvert:
		return "OFD 解析 → 转 text 后 LLM"
	default:
		return "兜底 → 尝试解析/标红待人工"
	}
}

func projectNameRules(rules []NameRule) []FilenameRuleView {
	out := make([]FilenameRuleView, 0, len(rules))
	for _, r := range rules {
		v := FilenameRuleView{Tag: r.Tag, Pattern: r.Pattern, Examples: ""}
		if r.TaxonomyID != "" {
			v.GlossaryBind = "← 归一到术语库（" + r.TaxonomyID + "）"
		}
		out = append(out, v)
	}
	return out
}

func projectImpRules(rules []ImpRule) []ImportanceRuleView {
	out := make([]ImportanceRuleView, 0, len(rules))
	for _, r := range rules {
		out = append(out, ImportanceRuleView{Level: projectImportance(r.Level), Pattern: r.Pattern, Note: ""})
	}
	return out
}

func projectExcludeRules(rules []ExcludeRule) []ExcludeRuleView {
	out := make([]ExcludeRuleView, 0, len(rules))
	for _, r := range rules {
		out = append(out, ExcludeRuleView{Kind: excludeKindLabel(r.Kind), Pattern: r.Value})
	}
	return out
}

func excludeKindLabel(k ExcludeKind) string {
	switch k {
	case ExcludeExt:
		return "扩展名"
	case ExcludePrefix:
		return "前缀"
	case ExcludeDir:
		return "目录"
	default:
		return string(k)
	}
}

func projectUsageRules(rules []UsageRule) []PurposeHardRuleView {
	out := make([]PurposeHardRuleView, 0, len(rules))
	for _, r := range rules {
		out = append(out, PurposeHardRuleView{Purpose: r.Usage, Condition: r.Pattern, Note: ""})
	}
	return out
}

// defaultPurposeLabels 平台级用途标签语义（FilePurpose 五分类，见采集器 spec §F）。
// color 为纯 UI 属性，后端不产，留空（缺口记 evidence）。
func defaultPurposeLabels() []PurposeLabelView {
	return []PurposeLabelView{
		{ID: "knowledge", Label: "知识", Downstream: "→ 成图链"},
		{ID: "data_query", Label: "数问", Downstream: "→ 数据草图"},
		{ID: "rag", Label: "RAG", Downstream: "→ 切片索引"},
		{ID: "reference", Label: "引用", Downstream: "→ 全文注入 prompt"},
		{ID: "archive", Label: "存档", Downstream: "→ 不路由"},
	}
}

func projectIncremental(c IncrementalConf) IncrementStrategyView {
	return IncrementStrategyView{
		NewFile:      newPolicyLabel(c.OnNew),
		ModifiedFile: modifyPolicyLabel(c.OnModified),
		DeletedFile:  deletePolicyLabel(c.OnDeleted),
	}
}

func newPolicyLabel(p NewFilePolicy) string {
	switch p {
	case NewAutoQueue:
		return "自动入队，按规则分类+排优先级，夜间窗口跑"
	case NewMarkConfirm:
		return "仅标记，手动确认后入队"
	default:
		return string(p)
	}
}

func modifyPolicyLabel(p ModifyPolicy) string {
	switch p {
	case ModifyReprofile:
		return "重新 profile（覆盖旧 Dataset）"
	case ModifyIgnore:
		return "忽略，保留旧 profile"
	case ModifyConfirm:
		return "标待确认，人工决定"
	default:
		return string(p)
	}
}

func deletePolicyLabel(p DeletePolicy) string {
	switch p {
	case DeleteMarkSourceDeleted:
		return "Dataset 标\"源已删除\"，保留历史 profile"
	case DeleteSyncRemove:
		return "同步删 Dataset"
	case DeleteIgnore:
		return "不处理"
	default:
		return string(p)
	}
}

func projectSchedule(w NightWindow) ScheduleView {
	return ScheduleView{
		StartHour:     parseHour(w.Start),
		EndHour:       parseHour(w.End),
		QuotaPerNight: w.QuotaValue,
		RetryCount:    w.MaxRetry,
	}
}

// parseHour 从 "22:00" 取小时数；解析失败返回 0。
func parseHour(hhmm string) int {
	hhmm = strings.TrimSpace(hhmm)
	if hhmm == "" {
		return 0
	}
	h := hhmm
	if i := strings.IndexByte(hhmm, ':'); i >= 0 {
		h = hhmm[:i]
	}
	n, err := strconv.Atoi(strings.TrimSpace(h))
	if err != nil {
		return 0
	}
	return n
}
