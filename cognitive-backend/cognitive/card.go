package cognitive

// Card 通用卡片信封 —— 认知中心所有场景（S1 本体建模 / S4 探索诊断 / …）共享的渲染指令。
//
// 设计借鉴 NocoBase schema-component 的核心思路：卡片是「带类型声明的纯数据」，
// 前端按 type 查组件注册表来渲染——后端只声明 type + 给数据，不关心长什么样。
// 但刻意克制，不抄 NocoBase 的重量：
//   - type 一层映射前端预制组件，不做 NocoBase 式任意深度 schema 递归解释；
//   - payload 扁平，组件自读字段，不做 Formily 响应式 schema 树；
//   - 卡片是 plain JSON，无 context provider 链。
//
// 这样既得到「新增卡 = 加枚举 + 前端注册组件，渲染器零改动」的可扩展性，
// 又避开 NocoBase 全动态递归带来的性能债（认知中心一屏几十张卡，绰绰有余）。
type Card struct {
	ID      string         `json:"id"`
	Type    CardType       `json:"type"` // 渲染词典 key：前端按此查组件
	Title   string         `json:"title"`
	Status  CardStatus     `json:"status"`
	Summary string         `json:"summary,omitempty"`
	Payload map[string]any `json:"payload,omitempty"` // type 专属数据，扁平，组件自读
	Actions []CardAction   `json:"actions,omitempty"`
	Meta    CardMeta       `json:"meta"`

	// 以下为熔炉坊卡片流契约（ai-workbench.md §8）所需的顶层字段，可选；
	// 其余场景的卡片不设置即省略，不影响既有消费方。
	SourceModule string `json:"source_module,omitempty"` // 卡片来源模块（与 Meta.Source 同义，契约要求顶层暴露）
	CreatedAt    string `json:"created_at,omitempty"`    // 卡片生成时间（RFC3339），用于卡片流排序
}

// CardType 卡片类型枚举 —— 前后端共享的渲染词典 key。
// 新增一种卡 = 这里加一个枚举 + 前端注册表加一个组件，渲染器不动。
type CardType string

const (
	// 通用卡（PRD §四）
	CardTypeError    CardType = "error"
	CardTypeEmpty    CardType = "empty"
	CardTypeNextStep CardType = "next_step"

	// S1 本体建模
	CardTypeDataAccess     CardType = "data_access"
	CardTypeScanResult     CardType = "scan_result"
	CardTypeContext        CardType = "context" // 上下文卡：已加载模型包 / 资产摘要（契约 §8）
	CardTypeDiagnosis      CardType = "diagnosis"
	CardTypeChangeProposal CardType = "change_proposal"
	CardTypeDryRun         CardType = "dry_run"
	CardTypeReleaseCheck   CardType = "release_check"

	// 熔炉坊指标设计（ai-workbench.md §6/§8）
	CardTypeAnnotation CardType = "annotation" // 字段标注卡：上传表 → 列角色标注引导
	CardTypeMetric     CardType = "metric"     // 指标候选卡：discover-metrics 产出，confirm 写术语库

	// S4 探索诊断
	CardTypeLineage CardType = "lineage"
	CardTypeGap     CardType = "gap"
	CardTypeTrace   CardType = "trace"
	CardTypeStats   CardType = "stats"

	// 拟办状态迁移（§16）
	CardTypeTaskSource    CardType = "task_source"    // 来源卡：来文元信息
	CardTypeTaskExtract   CardType = "task_extract"   // 提炼卡：摘要/要点/识别单位
	CardTypeApprovalChain CardType = "approval_chain" // 审批链路卡
	CardTypeApprovalStep  CardType = "approval_step"  // 审批步骤卡：当前待批人 + 操作入口
)

// CardStatus 卡片状态 —— 操作后翻转（卡不消失，PRD §五）。
type CardStatus string

const (
	CardStatusPending   CardStatus = "pending"
	CardStatusDone      CardStatus = "done"
	CardStatusConfirmed CardStatus = "confirmed"
	CardStatusRejected  CardStatus = "rejected"
	CardStatusError     CardStatus = "error"
	CardStatusPhase2    CardStatus = "phase2" // 占位卡：功能在 Phase 2
)

// CardAction 卡片操作 —— 前端统一处理：点击 → 调 target → 按返回翻转 status。
type CardAction struct {
	ID       string         `json:"id"`
	Label    string         `json:"label"`
	Kind     CardActionKind `json:"kind"`
	Target   *CardTarget    `json:"target,omitempty"`
	Disabled bool           `json:"disabled,omitempty"`
	Phase    int            `json:"phase,omitempty"`
}

// CardActionKind 操作样式/主次 —— 前端据此渲染按钮。每卡至多一个 primary（PRD §五）。
type CardActionKind string

const (
	ActionPrimary CardActionKind = "primary"
	ActionDefault CardActionKind = "default"
	ActionWarn    CardActionKind = "warn"
	ActionLink    CardActionKind = "link"
)

// CardTarget 操作目标：调后端 API，或前端路由跳转（二选一）。
type CardTarget struct {
	Method string `json:"method,omitempty"` // API 类：GET/POST/...
	API    string `json:"api,omitempty"`    // API 类：如 /api/ai-workbench/proposals/{id}/confirm
	Route  string `json:"route,omitempty"`  // link 类：前端路由
}

// CardMeta 通用规范（PRD §五：数据来源 / 折叠 / 不可删 / 历史 / 分期）。
type CardMeta struct {
	Source      string `json:"source"`               // 数据来自哪个系统
	UpdatedAt   string `json:"updated_at,omitempty"` // 何时更新
	Collapsible bool   `json:"collapsible"`          // 可折叠（默认 true）
	Deletable   bool   `json:"deletable"`            // 恒 false：卡片操作历史不可删（PRD 红线 4）
	Phase       int    `json:"phase"`                // 1/2：标占位卡
}
