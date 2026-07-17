package cognitive

// 本文件汇集认知中心"飞轮治理 / 平台自省"族的视图类型与共享枚举：
//   - 平台能力清单（PlatformCapability*）
//   - 本体健康分析（Capability* / OntologyMaturity* / OntologyQuality* / Gap*）
//   - 场景就绪度分析（Readiness* / QualitySummary* / AnalysisSummary* / Scenario*View）
// 服务实现见 capability.go / platform_capability.go / score.go / scenario.go。

// ── 缺口分类 ────────────────────────────────────────────────────────────────

// GapType 场景就绪度分析里的缺口大类（数据 / 关系 / 数据源）。
type GapType string

const (
	GapTypeData     GapType = "data_gap"
	GapTypeRelation GapType = "relation_gap"
	GapTypeSource   GapType = "source_gap"
)

// OntologyGapType 本体健康分析里的结构缺口类别。
// 与 GapType 同为字符串底座，可互相转换（健康分析复用统一缺口视图）。
type OntologyGapType string

const (
	OntologyGapDefinition OntologyGapType = "definition_gap"
	OntologyGapOrphanType OntologyGapType = "orphan_type"
	OntologyGapRule       OntologyGapType = "rule_gap"
	OntologyGapRelation   OntologyGapType = "relation_gap"
	OntologyGapEmptyType  OntologyGapType = "empty_type"
)

// GapAnchorView 缺口锚点 — 指向命中缺口的本体元素（实体类型 / 属性 / 关系 / 数据源）。
type GapAnchorView struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

// GapActionView 缺口的建议动作。
type GapActionView struct {
	ActionType string `json:"action_type"`
	Target     string `json:"target"`
}

// GapAnalysisItemView 单条缺口 — 因果锚回原则：每条缺口都带锚点 + 建议动作。
type GapAnalysisItemView struct {
	Type            GapType       `json:"type"`
	Reason          string        `json:"reason"`
	Anchor          GapAnchorView `json:"anchor"`
	SuggestedAction GapActionView `json:"suggested_action"`
}

// ── 本体健康分析（capability_id = ontology-health）─────────────────────────

// MaturityState 本体成熟度状态。
type MaturityState string

const (
	MaturityStateFragile    MaturityState = "fragile"
	MaturityStateDeveloping MaturityState = "developing"
	MaturityStateMature     MaturityState = "mature"
)

// GetCapabilityHealthRequest 平台自省能力分析请求。CapabilityID 空时默认 ontology-health。
type GetCapabilityHealthRequest struct {
	TenantID     string
	CapabilityID string
}

// CapabilityExplanationView 能力自述 — 解释这条分析"是什么、属哪一象、按什么粒度算"。
type CapabilityExplanationView struct {
	CapabilityID string `json:"capability_id"`
	Title        string `json:"title"`
	Phase        string `json:"phase"`
	Description  string `json:"description"`
	AnalysisUnit string `json:"analysis_unit"`
}

// OntologyMaturityView 本体成熟度评分 — 4 个结构指标加权汇总。
type OntologyMaturityView struct {
	Score                  float64       `json:"score"`
	State                  MaturityState `json:"state"`
	DefinitionCompleteness float64       `json:"definition_completeness"`
	ReferenceRate          float64       `json:"reference_rate"`
	RelationSymmetry       float64       `json:"relation_symmetry"`
	RuleCoverage           float64       `json:"rule_coverage"`
}

// OntologyQualityView 本体质量计数汇总。EmptyTypesMeasured=false 表示 OAG 未接入、空类型未测。
type OntologyQualityView struct {
	EntityTypes        int    `json:"entity_types"`
	WithDefinition     int    `json:"with_definition"`
	OrphanTypes        int    `json:"orphan_types"`
	EmptyTypes         int    `json:"empty_types"`
	Rules              int    `json:"rules"`
	State              string `json:"state"`
	EmptyTypesMeasured bool   `json:"empty_types_measured"`
}

// CapabilityAISuggestion 一条 AI 建议候选 — 只产建议不写本体（平台族铁律：只读 + 产候选）。
type CapabilityAISuggestion struct {
	Priority   string  `json:"priority"`
	Title      string  `json:"title"`
	Reason     string  `json:"reason"`
	ActionType string  `json:"action_type"`
	Target     string  `json:"target"`
	OwnerHint  string  `json:"owner_hint"`
	Confidence float64 `json:"confidence"`
}

// CapabilityHealthView 本体健康分析完整载荷 — 成熟度 + 质量 + 缺口 + 建议 + 因果锚点。
type CapabilityHealthView struct {
	Capability          CapabilityExplanationView `json:"capability"`
	Maturity            OntologyMaturityView      `json:"maturity"`
	Quality             OntologyQualityView       `json:"quality"`
	Gaps                []GapAnalysisItemView     `json:"gaps"`
	AISuggestions       []CapabilityAISuggestion  `json:"ai_suggestions"`
	AffectsScenarios    []string                  `json:"affects_scenarios"`
	AffectsEntityTypes  []string                  `json:"affects_entity_types"`
	AffectsCapabilities []string                  `json:"affects_capabilities"`
}

// ── 平台能力清单（OAG 查询面投影 + 运行时实测）─────────────────────────────

// PlatformCapabilityCategory 平台能力分类，与 OAG 查询原语族对齐。
type PlatformCapabilityCategory string

const (
	PlatformCapabilityCategoryObject   PlatformCapabilityCategory = "object"
	PlatformCapabilityCategoryRelation PlatformCapabilityCategory = "relation"
	PlatformCapabilityCategoryReview   PlatformCapabilityCategory = "review"
	PlatformCapabilityCategoryEvidence PlatformCapabilityCategory = "evidence"
	PlatformCapabilityCategoryExplain  PlatformCapabilityCategory = "explain"
	PlatformCapabilityCategoryAnalysis PlatformCapabilityCategory = "analysis" // 推荐引擎能力（指标探查等），非 OAG 原语
)

// 平台能力实测状态 — 设计铁律：实测不到标 unprobed，绝不把"没探测"说成"不可用"。
const (
	PlatformCapabilityUnprobed    = "unprobed"    // OAG 未接入，无法实测
	PlatformCapabilityAvailable   = "available"   // 实测通过
	PlatformCapabilityUnsupported = "unsupported" // OAG 声明但运行时未实现
	PlatformCapabilityError       = "error"       // 实测报错
)

// GetPlatformCapabilitiesRequest 平台能力清单请求。
type GetPlatformCapabilitiesRequest struct {
	TenantID string
}

// PlatformCapabilityView 单条平台能力 — 一个 OAG 查询原语的契约 + 实测结果 + grounding。
type PlatformCapabilityView struct {
	ID                  string                     `json:"id"`
	Name                string                     `json:"name"`
	Category            PlatformCapabilityCategory `json:"category"`
	Question            string                     `json:"question"`
	Status              string                     `json:"status"`
	StatusReason        string                     `json:"status_reason,omitempty"`
	ProbeMeasured       bool                       `json:"probe_measured"`
	ProbeSampleCount    int                        `json:"probe_sample_count"`
	ServesEntityTypes   []string                   `json:"serves_entity_types,omitempty"`
	ServesRelationTypes []string                   `json:"serves_relation_types,omitempty"`
	ResolvedBy          []string                   `json:"resolved_by,omitempty"`   // analysis 类：候选可追溯到哪层（structural/analogy/data/llm）
	ComputeKinds        []string                   `json:"compute_kinds,omitempty"` // analysis 类：realtime / batch
}

// PlatformCapabilityListView 平台能力清单完整载荷。
type PlatformCapabilityListView struct {
	Domain         string                   `json:"domain"`
	Version        string                   `json:"version"`
	Source         string                   `json:"source"`
	Probed         bool                     `json:"probed"`
	TotalDeclared  int                      `json:"total_declared"`
	TotalAvailable int                      `json:"total_available"`
	Capabilities   []PlatformCapabilityView `json:"capabilities"`
}

// ── 场景就绪度分析 ──────────────────────────────────────────────────────────

// ReadinessState 场景就绪度状态。
type ReadinessState string

const (
	ReadinessStateUnmeasured ReadinessState = "unmeasured"
	ReadinessStateBlocked    ReadinessState = "blocked"
	ReadinessStatePartial    ReadinessState = "partial"
	ReadinessStateReady      ReadinessState = "ready"
)

// ReadinessView 就绪度评分 — 实体/关系/数据源/证据/质量五项加权。
type ReadinessView struct {
	Score            float64        `json:"score"`
	State            ReadinessState `json:"state"`
	EntityCoverage   float64        `json:"entity_coverage"`
	RelationCoverage float64        `json:"relation_coverage"`
	SourceCoverage   float64        `json:"source_coverage"`
	EvidenceCoverage float64        `json:"evidence_coverage"`
	QualityScore     float64        `json:"quality_score"`
}

// QualitySummaryView 事实质量计数汇总（verified / candidate / rejected）。
type QualitySummaryView struct {
	Verified  int     `json:"verified"`
	Candidate int     `json:"candidate"`
	Rejected  int     `json:"rejected"`
	Total     int     `json:"total"`
	Score     float64 `json:"score"`
	State     string  `json:"state"`
}

// ScenarioAnalysisExplanationView 场景分析自述。
type ScenarioAnalysisExplanationView struct {
	ScenarioID    string   `json:"scenario_id"`
	Title         string   `json:"title"`
	Description   string   `json:"description"`
	BusinessGoal  string   `json:"business_goal"`
	EntityTypes   []string `json:"entity_types"`
	RelationTypes []string `json:"relation_types"`
}

// ScenarioAlgorithmView 就绪度算法说明（可解释性：公式公开）。
type ScenarioAlgorithmView struct {
	Name    string   `json:"name"`
	Version string   `json:"version"`
	Logic   []string `json:"logic"`
	Formula string   `json:"formula"`
}

// ScenarioRequiredDataView 算法依赖的数据种类及来源。
type ScenarioRequiredDataView struct {
	Kind     string   `json:"kind"`
	Required []string `json:"required"`
	Source   string   `json:"source"`
}

// ScenarioOutputFormatView 分析输出格式说明。
type ScenarioOutputFormatView struct {
	Format string   `json:"format"`
	Fields []string `json:"fields"`
}

// ScenarioScheduleView 分析调度策略。
type ScenarioScheduleView struct {
	Mode        string `json:"mode"`
	Cycle       string `json:"cycle"`
	Trigger     string `json:"trigger"`
	CachePolicy string `json:"cache_policy"`
}

// AnalysisSummaryView 场景就绪度分析完整载荷 — 自述 + 算法 + 依赖 + 输出 + 调度 + 就绪度 + 质量 + 缺口。
type AnalysisSummaryView struct {
	Scenario     ScenarioAnalysisExplanationView `json:"scenario"`
	Algorithm    ScenarioAlgorithmView           `json:"algorithm"`
	RequiredData []ScenarioRequiredDataView      `json:"required_data"`
	OutputFormat ScenarioOutputFormatView        `json:"output_format"`
	Schedule     ScenarioScheduleView            `json:"schedule"`
	Readiness    ReadinessView                   `json:"readiness"`
	Quality      QualitySummaryView              `json:"quality"`
	Gaps         []GapAnalysisItemView           `json:"gaps"`
}
