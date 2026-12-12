package schema

// UsageIndex 反向引用索引 — 回答"谁在用这个元素，修改会影响什么"。
// 在加载期扫描所有引用关系构建，运行时只读查询。
type UsageIndex struct {
	// SolutionAssetUsage 是最终方案资产的统一反向引用索引。
	// Kind 使用 analysis_spec/function/evidence_type/metric_spec/
	// analysis_method_spec/report_section_spec/workflow 等稳定类型名。
	SolutionAssetUsage map[string]*SolutionAssetUsageInfo

	// Logic 使用关系
	LogicUsage map[string]*LogicUsageInfo // LogicID -> 使用信息

	// Action 使用关系
	ActionUsage map[string]*ActionUsageInfo // ActionID -> 使用信息

	// Event 使用关系
	EventUsage map[string]*EventUsageInfo // EventType -> 使用信息

	// Entity 使用关系
	EntityUsage map[string]*EntityUsageInfo // EntityType -> 使用信息

	// ScenarioPolicy 使用关系
	ScenarioPolicyUsage map[string]*ScenarioPolicyUsageInfo // ScenarioPolicyID -> 使用信息

	// Orchestration 使用关系
	OrchestrationUsage map[string]*OrchestrationUsageInfo // OrchestrationID -> 使用信息

	// Journey 使用关系
	JourneyUsage map[string]*JourneyUsageInfo // JourneyID -> 使用信息
}

// LogicUsageInfo Logic 被使用的详细信息
type LogicUsageInfo struct {
	LogicID                string
	UsedByActions          []UsageRef // 哪些 Action 应用了这个 Logic
	UsedByScenarioPolicies []UsageRef // 哪些 ScenarioPolicy 的 RuleSet 包含这个 Logic
	DirectTriggers         []string   // LogicDef.ActionRef 直接触发的 Action
}

// ActionUsageInfo Action 被使用的详细信息
type ActionUsageInfo struct {
	ActionID               string
	UsedByOrchestrations   []UsageRef // 哪些 Orchestration 引用了这个 Action
	UsedByWorkflows        []UsageRef // 哪些最终 Workflow 引用了这个 Action
	UsedByJourneys         []UsageRef // 哪些 Journey 的 Stage 引用了这个 Action
	UsedByScenarioPolicies []UsageRef // 哪些 ScenarioPolicy 的 ActionContract 约束了这个 Action
	ProducesEvents         []string   // 产生哪些 Event
	AppliesLogics          []UsageRef // 应用哪些 Logic
}

// EventUsageInfo Event 被使用的详细信息
type EventUsageInfo struct {
	EventType                    string
	ProducedByActions            []string   // 哪些 Action 产生这个 Event
	SubscribedByScenarioPolicies []UsageRef // 哪些 ScenarioPolicy 订阅这个 Event
	WaitedByJourneys             []UsageRef // 哪些 Journey 的 Stage 等待这个 Event
	TriggersOrchestrations       []string   // 触发哪些 Orchestration
}

// EntityUsageInfo Entity 被使用的详细信息
type EntityUsageInfo struct {
	EntityType             string
	UsedByRelations        []string // 作为 source 或 target 的 Relation
	UsedByActions          []string // ActionDef.TargetEntity 引用
	UsedByScenarioPolicies []string // ScenarioPolicy.Participants 引用
	UsedByJourneys         []string // Journey.BoundObjectType 引用
	UsedByLogics           []string // LogicDef.AppliesTo 引用
}

// ScenarioPolicyUsageInfo ScenarioPolicy 被使用的详细信息
type ScenarioPolicyUsageInfo struct {
	ScenarioPolicyID   string
	UsedByJourneys     []UsageRef // 哪些 Journey 的 Stage 引用这个 ScenarioPolicy
	SubscribesToEvents []string   // 订阅哪些 Event
	ContainsLogics     []string   // RuleSet 包含哪些 Logic
}

// OrchestrationUsageInfo Orchestration 被使用的详细信息
type OrchestrationUsageInfo struct {
	OrchestrationID  string
	UsedByJourneys   []UsageRef // 哪些 Journey 的 Stage 引用这个 Orchestration
	TriggeredByEvent string     // 触发此 Orchestration 的 Event
	ContainsActions  []string   // Pipeline 包含哪些 Action
}

// JourneyUsageInfo Journey 被使用的详细信息
type JourneyUsageInfo struct {
	JourneyID            string
	BoundToEntity        string   // 绑定的 EntityType
	UsesScenarioPolicies []string // 引用的 ScenarioPolicy
	UsesOrchestrations   []string // 引用的 Orchestration
	WaitsForEvents       []string // 等待的 Event
}

// SolutionAssetUsageInfo 记录最终方案资产自身的依赖和被依赖关系。
// 统一索引让影响分析不需要为每一种领域资产再复制一套查询模型。
type SolutionAssetUsageInfo struct {
	Kind       string
	ID         string
	UsedBy     []UsageRef // 哪些定义引用了此资产
	References []UsageRef // 此资产引用了哪些定义
}

// UsageRef 引用位置详细信息
type UsageRef struct {
	RefererID   string // 引用者 ID
	RefererType string // 引用者类型：Action/ScenarioPolicy/Journey/Orchestration
	Context     string // 引用上下文：如 "stage:approval" / "rule_set" / "pipeline:step_3"
	Purpose     string // 引用目的（如果有声明）
}

// NewUsageIndex 创建空的使用索引
func NewUsageIndex() *UsageIndex {
	return &UsageIndex{
		SolutionAssetUsage:  make(map[string]*SolutionAssetUsageInfo),
		LogicUsage:          make(map[string]*LogicUsageInfo),
		ActionUsage:         make(map[string]*ActionUsageInfo),
		EventUsage:          make(map[string]*EventUsageInfo),
		EntityUsage:         make(map[string]*EntityUsageInfo),
		ScenarioPolicyUsage: make(map[string]*ScenarioPolicyUsageInfo),
		OrchestrationUsage:  make(map[string]*OrchestrationUsageInfo),
		JourneyUsage:        make(map[string]*JourneyUsageInfo),
	}
}

// EnsureSolutionAssetUsage 确保最终方案资产的使用信息存在。
func (idx *UsageIndex) EnsureSolutionAssetUsage(kind, id string) *SolutionAssetUsageInfo {
	key := kind + ":" + id
	if idx.SolutionAssetUsage[key] == nil {
		idx.SolutionAssetUsage[key] = &SolutionAssetUsageInfo{Kind: kind, ID: id}
	}
	return idx.SolutionAssetUsage[key]
}

// EnsureLogicUsage 确保 Logic 使用信息存在
func (idx *UsageIndex) EnsureLogicUsage(logicID string) *LogicUsageInfo {
	if idx.LogicUsage[logicID] == nil {
		idx.LogicUsage[logicID] = &LogicUsageInfo{LogicID: logicID}
	}
	return idx.LogicUsage[logicID]
}

// EnsureActionUsage 确保 Action 使用信息存在
func (idx *UsageIndex) EnsureActionUsage(actionID string) *ActionUsageInfo {
	if idx.ActionUsage[actionID] == nil {
		idx.ActionUsage[actionID] = &ActionUsageInfo{ActionID: actionID}
	}
	return idx.ActionUsage[actionID]
}

// EnsureEventUsage 确保 Event 使用信息存在
func (idx *UsageIndex) EnsureEventUsage(eventType string) *EventUsageInfo {
	if idx.EventUsage[eventType] == nil {
		idx.EventUsage[eventType] = &EventUsageInfo{EventType: eventType}
	}
	return idx.EventUsage[eventType]
}

// EnsureEntityUsage 确保 Entity 使用信息存在
func (idx *UsageIndex) EnsureEntityUsage(entityType string) *EntityUsageInfo {
	if idx.EntityUsage[entityType] == nil {
		idx.EntityUsage[entityType] = &EntityUsageInfo{EntityType: entityType}
	}
	return idx.EntityUsage[entityType]
}

// EnsureScenarioPolicyUsage 确保 ScenarioPolicy 使用信息存在
func (idx *UsageIndex) EnsureScenarioPolicyUsage(scenarioPolicyID string) *ScenarioPolicyUsageInfo {
	if idx.ScenarioPolicyUsage[scenarioPolicyID] == nil {
		idx.ScenarioPolicyUsage[scenarioPolicyID] = &ScenarioPolicyUsageInfo{ScenarioPolicyID: scenarioPolicyID}
	}
	return idx.ScenarioPolicyUsage[scenarioPolicyID]
}

// EnsureOrchestrationUsage 确保 Orchestration 使用信息存在
func (idx *UsageIndex) EnsureOrchestrationUsage(orchestrationID string) *OrchestrationUsageInfo {
	if idx.OrchestrationUsage[orchestrationID] == nil {
		idx.OrchestrationUsage[orchestrationID] = &OrchestrationUsageInfo{OrchestrationID: orchestrationID}
	}
	return idx.OrchestrationUsage[orchestrationID]
}

// EnsureJourneyUsage 确保 Journey 使用信息存在
func (idx *UsageIndex) EnsureJourneyUsage(journeyID string) *JourneyUsageInfo {
	if idx.JourneyUsage[journeyID] == nil {
		idx.JourneyUsage[journeyID] = &JourneyUsageInfo{JourneyID: journeyID}
	}
	return idx.JourneyUsage[journeyID]
}

// ImpactAnalysisResult 影响分析结果
type ImpactAnalysisResult struct {
	ElementType     string        `json:"element_type"`
	ElementID       string        `json:"element_id"`
	DirectImpacts   []ImpactEntry `json:"direct_impacts"`   // 直接影响
	IndirectImpacts []ImpactEntry `json:"indirect_impacts"` // 间接影响（级联）
	RiskLevel       string        `json:"risk_level"`       // low/medium/high/critical
	Recommendations []string      `json:"recommendations"`
}

// ImpactEntry 单个影响条目
type ImpactEntry struct {
	AffectedType string `json:"affected_type"` // Action/ScenarioPolicy/Journey/...
	AffectedID   string `json:"affected_id"`
	ImpactType   string `json:"impact_type"` // used_by/triggers/depends_on/transitive
	Context      string `json:"context"`
	Severity     string `json:"severity"` // breaking/warning/info
}

// Impact risk level 常量
const (
	RiskLevelLow      = "low"
	RiskLevelMedium   = "medium"
	RiskLevelHigh     = "high"
	RiskLevelCritical = "critical"
)

// Impact severity 常量
const (
	SeverityBreaking = "breaking"
	SeverityWarning  = "warning"
	SeverityInfo     = "info"
)

// Impact type 常量
const (
	ImpactTypeUsedBy     = "used_by"
	ImpactTypeTriggers   = "triggers"
	ImpactTypeDependsOn  = "depends_on"
	ImpactTypeTransitive = "transitive"
)
