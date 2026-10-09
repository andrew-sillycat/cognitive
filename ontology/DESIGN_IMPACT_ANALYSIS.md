# 跨模型影响分析设计

## 问题
当前系统缺少"谁在用这个模型元素，修改会影响什么"的分析能力。具体缺失：
1. 修改一个 LogicDef，不知道影响哪些 Action、Capability、Journey
2. 修改一个 ActionDef，不知道影响哪些 Orchestration、Journey
3. 修改一个 EventTypeDef，不知道影响哪些 Capability、Journey
4. 删除一个 EntityDef，不知道会破坏哪些引用

这在设计工具、版本升级、重构时造成盲点，无法提前评估变更影响。

## 方案

### 核心思路：构建反向引用索引（Usage Index）

在加载期扫描所有引用关系，构建"被引用者 → 引用者"的反向映射。运行时查询时快速返回影响范围。

### Schema 增强

在 `meta_registry.go` 中增加 Usage Index 结构：

```go
// UsageIndex 反向引用索引 — 回答"谁在用这个元素，修改会影响什么"
type UsageIndex struct {
    // Logic 使用关系
    LogicUsage      map[string]*LogicUsageInfo      // LogicID -> 使用信息
    
    // Action 使用关系
    ActionUsage     map[string]*ActionUsageInfo     // ActionID -> 使用信息
    
    // Event 使用关系
    EventUsage      map[string]*EventUsageInfo      // EventType -> 使用信息
    
    // Entity 使用关系
    EntityUsage     map[string]*EntityUsageInfo     // EntityType -> 使用信息
    
    // Capability 使用关系
    CapabilityUsage map[string]*CapabilityUsageInfo // CapabilityID -> 使用信息
}

// LogicUsageInfo Logic 被使用的详细信息
type LogicUsageInfo struct {
    LogicID         string
    UsedByActions   []UsageRef // 哪些 Action 应用了这个 Logic
    UsedByCapabilities []UsageRef // 哪些 Capability 的 RuleSet 包含这个 Logic
    DirectTriggers  []string   // LogicDef.ActionRef 直接触发的 Action
}

// ActionUsageInfo Action 被使用的详细信息
type ActionUsageInfo struct {
    ActionID            string
    UsedByOrchestrations []UsageRef // 哪些 Orchestration 引用了这个 Action
    UsedByJourneys      []UsageRef // 哪些 Journey 的 Stage 引用了这个 Action
    UsedByCapabilities  []UsageRef // 哪些 Capability 的 ActionContract 约束了这个 Action
    ProducesEvents      []string   // 产生哪些 Event
    AppliesLogics       []UsageRef // 应用哪些 Logic
}

// EventUsageInfo Event 被使用的详细信息
type EventUsageInfo struct {
    EventType          string
    ProducedByActions  []string   // 哪些 Action 产生这个 Event
    SubscribedByCapabilities []UsageRef // 哪些 Capability 订阅这个 Event
    WaitedByJourneys   []UsageRef // 哪些 Journey 的 Stage 等待这个 Event
    TriggersOrchestrations []string // 触发哪些 Orchestration
}

// EntityUsageInfo Entity 被使用的详细信息
type EntityUsageInfo struct {
    EntityType         string
    UsedByRelations    []string   // 作为 source 或 target 的 Relation
    UsedByActions      []string   // ActionDef.TargetEntity 引用
    UsedByCapabilities []string   // Capability.Participants 引用
    UsedByJourneys     []string   // Journey.BoundObjectType 引用
    UsedByLogics       []string   // LogicDef.AppliesTo 引用
}

// CapabilityUsageInfo Capability 被使用的详细信息
type CapabilityUsageInfo struct {
    CapabilityID      string
    UsedByJourneys    []UsageRef // 哪些 Journey 的 Stage 引用这个 Capability
    SubscribesToEvents []string   // 订阅哪些 Event
    ContainsLogics    []string   // RuleSet 包含哪些 Logic
}

// UsageRef 引用位置详细信息
type UsageRef struct {
    RefererID   string // 引用者 ID
    RefererType string // 引用者类型：Action/Capability/Journey/Orchestration
    Context     string // 引用上下文：如 "stage:approval" / "rule_set" / "pipeline:step_3"
    Purpose     string // 引用目的（如果有声明）
}
```

### 构建算法

在 `loader` 包中增加 `BuildUsageIndex` 函数：

```go
// BuildUsageIndex 扫描整个 OntologyModel，构建反向引用索引
func BuildUsageIndex(model *schema.OntologyModel) *UsageIndex {
    idx := &UsageIndex{
        LogicUsage:      make(map[string]*LogicUsageInfo),
        ActionUsage:     make(map[string]*ActionUsageInfo),
        EventUsage:      make(map[string]*EventUsageInfo),
        EntityUsage:     make(map[string]*EntityUsageInfo),
        CapabilityUsage: make(map[string]*CapabilityUsageInfo),
    }
    
    // 1. 扫描 Actions
    for _, action := range model.Actions {
        actionInfo := &ActionUsageInfo{ActionID: action.ID}
        
        // Action 应用的 Logic
        for _, applied := range action.AppliedLogics {
            logicInfo := ensureLogicUsage(idx, applied.LogicID)
            logicInfo.UsedByActions = append(logicInfo.UsedByActions, UsageRef{
                RefererID:   action.ID,
                RefererType: "Action",
                Context:     fmt.Sprintf("stage:%s", applied.Stage),
                Purpose:     applied.Purpose,
            })
            
            actionInfo.AppliesLogics = append(actionInfo.AppliesLogics, UsageRef{
                RefererID:   applied.LogicID,
                RefererType: "Logic",
                Context:     applied.Stage,
            })
        }
        
        // Action 产生的 Event
        for _, produced := range action.ProducedEvents {
            eventInfo := ensureEventUsage(idx, produced.EventType)
            eventInfo.ProducedByActions = append(eventInfo.ProducedByActions, action.ID)
            
            actionInfo.ProducesEvents = append(actionInfo.ProducesEvents, produced.EventType)
        }
        
        // Action 的 TargetEntity
        if action.TargetEntity != "" {
            entityInfo := ensureEntityUsage(idx, action.TargetEntity)
            entityInfo.UsedByActions = append(entityInfo.UsedByActions, action.ID)
        }
        
        idx.ActionUsage[action.ID] = actionInfo
    }
    
    // 2. 扫描 Capabilities
    for _, cap := range model.Capabilities {
        capInfo := &CapabilityUsageInfo{CapabilityID: cap.ID}
        
        // Capability 订阅的 Event
        if cap.Activation.TriggerEvent != "" {
            eventInfo := ensureEventUsage(idx, cap.Activation.TriggerEvent)
            eventInfo.SubscribedByCapabilities = append(eventInfo.SubscribedByCapabilities, UsageRef{
                RefererID:   cap.ID,
                RefererType: "Capability",
                Context:     "activation",
            })
            
            capInfo.SubscribesToEvents = append(capInfo.SubscribesToEvents, cap.Activation.TriggerEvent)
        }
        
        // Capability RuleSet 包含的 Logic
        if cap.RuleSet != nil {
            for _, logicID := range cap.RuleSet.Rules {
                logicInfo := ensureLogicUsage(idx, logicID)
                logicInfo.UsedByCapabilities = append(logicInfo.UsedByCapabilities, UsageRef{
                    RefererID:   cap.ID,
                    RefererType: "Capability",
                    Context:     "rule_set",
                })
                
                capInfo.ContainsLogics = append(capInfo.ContainsLogics, logicID)
            }
        }
        
        // Capability Participants 引用的 Entity
        for _, part := range cap.Participants.Related {
            entityInfo := ensureEntityUsage(idx, part.Entity)
            entityInfo.UsedByCapabilities = append(entityInfo.UsedByCapabilities, cap.ID)
        }
        
        idx.CapabilityUsage[cap.ID] = capInfo
    }
    
    // 3. 扫描 Orchestrations
    for _, orch := range model.Orchestrations {
        for i, step := range orch.Pipeline {
            actionInfo := ensureActionUsage(idx, step.Block)
            actionInfo.UsedByOrchestrations = append(actionInfo.UsedByOrchestrations, UsageRef{
                RefererID:   orch.ID,
                RefererType: "Orchestration",
                Context:     fmt.Sprintf("pipeline:step_%d", i+1),
            })
        }
        
        // Orchestration 触发 Event
        if orch.Trigger != "" {
            eventInfo := ensureEventUsage(idx, orch.Trigger)
            eventInfo.TriggersOrchestrations = append(eventInfo.TriggersOrchestrations, orch.ID)
        }
    }
    
    // 4. 扫描 Journeys（如果存在）
    for _, journey := range model.Journeys {
        // Journey BoundObjectType
        if journey.BoundObjectType != "" {
            entityInfo := ensureEntityUsage(idx, journey.BoundObjectType)
            entityInfo.UsedByJourneys = append(entityInfo.UsedByJourneys, journey.ID)
        }
        
        // Journey Stages 引用的 Capability 和 Orchestration
        for _, stage := range journey.Stages {
            for _, capID := range stage.Capabilities {
                capInfo := ensureCapabilityUsage(idx, capID)
                capInfo.UsedByJourneys = append(capInfo.UsedByJourneys, UsageRef{
                    RefererID:   journey.ID,
                    RefererType: "Journey",
                    Context:     fmt.Sprintf("stage:%s", stage.ID),
                })
            }
            
            for _, orchID := range stage.Orchestrations {
                actionInfo := ensureActionUsage(idx, orchID) // Orchestration 也存在 ActionUsage 中
                actionInfo.UsedByJourneys = append(actionInfo.UsedByJourneys, UsageRef{
                    RefererID:   journey.ID,
                    RefererType: "Journey",
                    Context:     fmt.Sprintf("stage:%s", stage.ID),
                })
            }
            
            // Journey Stage WaitFor Event
            if stage.WaitFor != nil && stage.WaitFor.EventType != "" {
                eventInfo := ensureEventUsage(idx, stage.WaitFor.EventType)
                eventInfo.WaitedByJourneys = append(eventInfo.WaitedByJourneys, UsageRef{
                    RefererID:   journey.ID,
                    RefererType: "Journey",
                    Context:     fmt.Sprintf("stage:%s:wait", stage.ID),
                })
            }
        }
    }
    
    // 5. 扫描 Relations
    for _, rel := range model.Relations {
        sourceInfo := ensureEntityUsage(idx, rel.SourceEntity)
        sourceInfo.UsedByRelations = append(sourceInfo.UsedByRelations, rel.Type)
        
        targetInfo := ensureEntityUsage(idx, rel.TargetEntity)
        targetInfo.UsedByRelations = append(targetInfo.UsedByRelations, rel.Type)
    }
    
    // 6. 扫描 Logics 的 AppliesTo
    for _, logic := range model.Logic {
        if logic.AppliesTo != "" {
            entityInfo := ensureEntityUsage(idx, logic.AppliesTo)
            entityInfo.UsedByLogics = append(entityInfo.UsedByLogics, logic.ID)
        }
        
        // Logic.ActionRef（直接触发）
        if logic.ActionRef != "" {
            logicInfo := ensureLogicUsage(idx, logic.ID)
            logicInfo.DirectTriggers = append(logicInfo.DirectTriggers, logic.ActionRef)
        }
    }
    
    return idx
}

// 辅助函数：确保 Usage 条目存在
func ensureLogicUsage(idx *UsageIndex, logicID string) *LogicUsageInfo {
    if idx.LogicUsage[logicID] == nil {
        idx.LogicUsage[logicID] = &LogicUsageInfo{LogicID: logicID}
    }
    return idx.LogicUsage[logicID]
}

// ... 其他 ensure 函数类似
```

### 查询 API

在 `registry` 包中提供查询接口：

```go
// GetImpactAnalysis 获取修改某个元素的影响分析
func (r *Registry) GetImpactAnalysis(elementType, elementID string) (*ImpactAnalysisResult, error) {
    switch elementType {
    case "Logic":
        return r.getLogicImpact(elementID)
    case "Action":
        return r.getActionImpact(elementID)
    case "Event":
        return r.getEventImpact(elementID)
    case "Entity":
        return r.getEntityImpact(elementID)
    case "Capability":
        return r.getCapabilityImpact(elementID)
    default:
        return nil, fmt.Errorf("unsupported element type: %s", elementType)
    }
}

// ImpactAnalysisResult 影响分析结果
type ImpactAnalysisResult struct {
    ElementType   string              `json:"element_type"`
    ElementID     string              `json:"element_id"`
    DirectImpacts []ImpactEntry       `json:"direct_impacts"`   // 直接影响
    IndirectImpacts []ImpactEntry     `json:"indirect_impacts"` // 间接影响（级联）
    RiskLevel     string              `json:"risk_level"`       // low/medium/high/critical
    Recommendations []string          `json:"recommendations"`
}

// ImpactEntry 单个影响条目
type ImpactEntry struct {
    AffectedType    string `json:"affected_type"`    // Action/Capability/Journey/...
    AffectedID      string `json:"affected_id"`
    ImpactType      string `json:"impact_type"`      // used_by/triggers/depends_on
    Context         string `json:"context"`
    Severity        string `json:"severity"`         // breaking/warning/info
}

func (r *Registry) getLogicImpact(logicID string) (*ImpactAnalysisResult, error) {
    usage, exists := r.usageIndex.LogicUsage[logicID]
    if !exists {
        return &ImpactAnalysisResult{
            ElementType: "Logic",
            ElementID:   logicID,
            RiskLevel:   "low",
            Recommendations: []string{"此 Logic 未被任何元素引用，可以安全删除"},
        }, nil
    }
    
    result := &ImpactAnalysisResult{
        ElementType: "Logic",
        ElementID:   logicID,
    }
    
    // 直接影响：被哪些 Action 使用
    for _, ref := range usage.UsedByActions {
        result.DirectImpacts = append(result.DirectImpacts, ImpactEntry{
            AffectedType: "Action",
            AffectedID:   ref.RefererID,
            ImpactType:   "used_by",
            Context:      ref.Context,
            Severity:     determineSeverity(ref),
        })
    }
    
    // 直接影响：被哪些 Capability 使用
    for _, ref := range usage.UsedByCapabilities {
        result.DirectImpacts = append(result.DirectImpacts, ImpactEntry{
            AffectedType: "Capability",
            AffectedID:   ref.RefererID,
            ImpactType:   "used_by",
            Context:      ref.Context,
            Severity:     "breaking",
        })
    }
    
    // 间接影响：通过 Action 影响的 Orchestration 和 Journey
    for _, ref := range usage.UsedByActions {
        actionUsage := r.usageIndex.ActionUsage[ref.RefererID]
        if actionUsage != nil {
            for _, orchRef := range actionUsage.UsedByOrchestrations {
                result.IndirectImpacts = append(result.IndirectImpacts, ImpactEntry{
                    AffectedType: "Orchestration",
                    AffectedID:   orchRef.RefererID,
                    ImpactType:   "transitive_via_action",
                    Context:      fmt.Sprintf("via %s", ref.RefererID),
                    Severity:     "warning",
                })
            }
            
            for _, journeyRef := range actionUsage.UsedByJourneys {
                result.IndirectImpacts = append(result.IndirectImpacts, ImpactEntry{
                    AffectedType: "Journey",
                    AffectedID:   journeyRef.RefererID,
                    ImpactType:   "transitive_via_action",
                    Context:      fmt.Sprintf("via %s", ref.RefererID),
                    Severity:     "warning",
                })
            }
        }
    }
    
    // 风险等级评估
    result.RiskLevel = assessRiskLevel(result)
    
    // 建议
    result.Recommendations = generateRecommendations(result)
    
    return result, nil
}

func determineSeverity(ref UsageRef) string {
    // 如果是 pre_validation 且 required=true，修改会 breaking
    if strings.Contains(ref.Context, "pre_validation") {
        return "breaking"
    }
    return "warning"
}

func assessRiskLevel(result *ImpactAnalysisResult) string {
    breakingCount := 0
    for _, impact := range result.DirectImpacts {
        if impact.Severity == "breaking" {
            breakingCount++
        }
    }
    
    if breakingCount > 5 {
        return "critical"
    } else if breakingCount > 0 {
        return "high"
    } else if len(result.DirectImpacts) > 3 {
        return "medium"
    }
    return "low"
}

func generateRecommendations(result *ImpactAnalysisResult) []string {
    var recs []string
    
    if result.RiskLevel == "critical" {
        recs = append(recs, "警告：此修改影响超过 5 个关键模块，建议分阶段迁移")
        recs = append(recs, "建议：先创建新版本，逐步迁移引用者，再废弃旧版本")
    }
    
    if len(result.DirectImpacts) > 0 {
        recs = append(recs, fmt.Sprintf("需要通知 %d 个直接依赖方", len(result.DirectImpacts)))
    }
    
    if len(result.IndirectImpacts) > 0 {
        recs = append(recs, fmt.Sprintf("注意 %d 个间接影响，建议做集成测试", len(result.IndirectImpacts)))
    }
    
    return recs
}
```

## 加载期校验增强

在 `modelcheck` 包中增加引用闭合校验：

```go
// ValidateReferences 校验所有引用的闭合性
func ValidateReferences(model *schema.OntologyModel, idx *UsageIndex) []ValidationError {
    var errors []ValidationError
    
    // 1. 检查 Action.AppliedLogics 引用的 Logic 是否存在
    logicMap := buildLogicMap(model.Logic)
    for _, action := range model.Actions {
        for _, applied := range action.AppliedLogics {
            if _, exists := logicMap[applied.LogicID]; !exists {
                errors = append(errors, ValidationError{
                    Severity: "error",
                    Element:  fmt.Sprintf("Action:%s", action.ID),
                    Message:  fmt.Sprintf("引用了不存在的 Logic: %s", applied.LogicID),
                })
            }
        }
    }
    
    // 2. 检查 Action.ProducedEvents 引用的 Event 是否存在
    eventMap := buildEventMap(model.EventTypes)
    for _, action := range model.Actions {
        for _, produced := range action.ProducedEvents {
            if _, exists := eventMap[produced.EventType]; !exists {
                errors = append(errors, ValidationError{
                    Severity: "error",
                    Element:  fmt.Sprintf("Action:%s", action.ID),
                    Message:  fmt.Sprintf("引用了不存在的 EventType: %s", produced.EventType),
                })
            }
        }
    }
    
    // 3. 检查孤儿 Event（没有任何 Producer）
    for _, event := range model.EventTypes {
        usage, exists := idx.EventUsage[event.Name]
        if !exists || len(usage.ProducedByActions) == 0 {
            errors = append(errors, ValidationError{
                Severity: "warning",
                Element:  fmt.Sprintf("EventType:%s", event.Name),
                Message:  "没有任何 Action 产生此事件，可能是孤儿事件",
            })
        }
    }
    
    // ... 更多校验
    
    return errors
}
```

## 迁移路径

1. **Schema 增强** - 在 `meta_registry.go` 中增加 UsageIndex 类型
2. **加载器增强** - 在加载完成后调用 `BuildUsageIndex`
3. **校验增强** - 增加引用闭合校验和孤儿检测
4. **查询 API** - 在 Registry 中提供 `GetImpactAnalysis` 接口
5. **CLI 工具** - 在 `ontologyctl` 中增加 `impact` 子命令：
   ```bash
   ontologyctl impact logic validate_document_completeness
   ontologyctl impact action route_document
   ```
6. **设计工具集成** - 在本体设计界面中，修改元素时自动显示影响分析

## 示例输出

```bash
$ ontologyctl impact logic validate_document_completeness

=== 影响分析：Logic / validate_document_completeness ===

风险等级: HIGH

直接影响 (3个):
  ✗ Action: route_document (used_by, stage:pre_validation) [BREAKING]
  ✗ Action: archive_document (used_by, stage:pre_validation) [BREAKING]
  ⚠ Capability: document_processing (used_by, rule_set) [BREAKING]

间接影响 (2个):
  ⚠ Orchestration: standard_routing_flow (transitive_via_action: route_document) [WARNING]
  ⚠ Journey: contract_renewal (transitive_via_action: route_document, stage:initiate) [WARNING]

建议:
  - 需要通知 3 个直接依赖方
  - 注意 2 个间接影响，建议做集成测试
  - 修改前确认所有 pre_validation 阶段的逻辑变更不会破坏前置条件
```

## 设计原则

1. **单向依赖** - UsageIndex 依赖 OntologyModel，不反向
2. **加载期构建** - 索引在加载完成后一次性构建，运行时只读
3. **完整性优先** - 宁可多记录一些关系，不漏掉关键依赖
4. **可扩展** - 新增模型元素时，在 BuildUsageIndex 中增加对应扫描逻辑
