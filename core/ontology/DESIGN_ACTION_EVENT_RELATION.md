# Action—Event 关系设计

## 问题
当前 `EventTypeDef` 有 `Triggers` 字段（哪些东西会触发这个事件），但 `ActionDef` 没有声明它会产生哪些事件。这导致：
1. 无法回答"这个 Action 会产生哪些 Event"
2. 无法追踪事件的生产者
3. Event 驱动的编排缺少设计时验证

同时，`LegacyScenarioPolicyDef.Activation.TriggerEvent` 声明了能力订阅的事件，但缺少反向索引。

## 方案

### Schema 变更

#### 1. ActionDef 增加 ProducedEvents

```go
type ActionDef struct {
    // ... existing fields ...
    
    // ProducedEvents 该动作执行后产生的事件列表
    ProducedEvents []ProducedEventRef `yaml:"produced_events,omitempty"`
}

// ProducedEventRef 动作产生事件的声明
type ProducedEventRef struct {
    EventType string `yaml:"event_type"` // 引用 EventTypeDef.Name
    Condition string `yaml:"condition,omitempty"` // 产生条件（如 on_success/on_failure/always）
    Purpose   string `yaml:"purpose,omitempty"` // 人类可读说明
}
```

#### 2. 明确 EventTypeDef.Triggers 的语义

当前 `Triggers` 是 `[]string`，语义模糊。建议增强为结构化：

```go
type EventTypeDef struct {
    // ... existing fields ...
    
    // Triggers 废弃，用 Producers 替代
    Triggers []string `yaml:"triggers,omitempty"` // 保留向后兼容
    
    // Producers 显式声明哪些 Action 产生此事件
    Producers []EventProducerRef `yaml:"producers,omitempty"`
}

// EventProducerRef 事件生产者声明（自动从 ActionDef.ProducedEvents 推导）
type EventProducerRef struct {
    ActionID  string `yaml:"action_id"`
    Condition string `yaml:"condition,omitempty"`
}
```

**加载期处理**：
- 从所有 `ActionDef.ProducedEvents` 自动推导 `EventTypeDef.Producers`
- 保持 `Triggers` 向后兼容，但新设计优先用 `Producers`

### Stage 常量

```go
const (
    EventConditionAlways    = "always"     // 无条件产生
    EventConditionOnSuccess = "on_success" // 成功时产生
    EventConditionOnFailure = "on_failure" // 失败时产生
)
```

### 3. Capability 订阅关系

当前 `LegacyScenarioPolicyDef.Activation.TriggerEvent` 已经声明订阅，需要构建反向索引：

```go
// EventSubscription 事件订阅关系（运行时索引）
type EventSubscription struct {
    EventType    string
    Subscribers  []EventSubscriberRef
}

type EventSubscriberRef struct {
    CapabilityID string
    Priority     int // 从 CapActivationDef.RoutingPriority 取
}
```

### 加载期校验

在 `modelcheck` 包中增加：
- 所有 `ProducedEventRef.EventType` 必须引用存在的 `EventTypeDef`
- 所有 `CapActivationDef.TriggerEvent` 必须引用存在的 `EventTypeDef`
- 如果某个 `EventTypeDef` 没有任何 Producer，发出警告（可能是孤儿事件）

### 反向索引

运行时 Registry 维护双向映射：

```go
// EventFlow 事件流图
type EventFlow struct {
    // 生产者索引：Event -> 产生它的 Actions
    Producers map[string][]string // EventType -> []ActionID
    
    // 订阅者索引：Event -> 订阅它的 Capabilities
    Subscribers map[string][]CapabilitySubscription
}

type CapabilitySubscription struct {
    CapabilityID string
    Priority     int
}
```

## 迁移路径

1. **Schema 增强** - 增加字段，保持向后兼容
2. **加载器增强** - 解析 `produced_events`，自动推导 `EventTypeDef.Producers`
3. **校验增强** - 闭合校验 + 孤儿事件警告
4. **运行时索引** - 构建 EventFlow 双向映射
5. **查询 API** - 提供 `GetEventProducers(eventType)`、`GetEventSubscribers(eventType)`

## 示例

```yaml
actions:
  - id: route_document
    name: 文件路由
    produced_events:
      - event_type: document_routed
        condition: on_success
        purpose: 路由成功后通知下游
      - event_type: routing_failed
        condition: on_failure
        purpose: 路由失败需要人工介入

event_types:
  - name: document_routed
    category: business_flow
    # producers 字段由加载器自动推导，不需要手写
    related_entities:
      - role: document
        entity_type: IncomingDocument
        required: true
      - role: assigned_unit
        entity_type: OrganizationUnit
        required: true

capabilities:
  - id: handle_routed_document
    name: 处理已路由文件
    activation:
      trigger_event: document_routed
      routing_priority: 100
    # ...
```

## 与 Orchestration 的关系

`OrchestrationDef` 当前是线性管道（output → input 串接）。未来如果支持事件驱动编排：
- 可以声明某个 block 产生事件
- 后续 block 可以等待事件（类似 Onto-Model 的 `EVENT_WAIT`）
- 这需要增强 `OrchestrationDef`，但第一批不做，先把基础关系建立起来

## 设计原则

1. **单一真相来源** - Action 声明产生什么 Event（不在 Event 端重复声明）
2. **自动推导** - 加载器从 Action.ProducedEvents 自动推导 Event.Producers
3. **双向可查** - 运行时索引支持正向（Action → Events）和反向（Event → Actions）查询
4. **向后兼容** - 保留 EventTypeDef.Triggers，但新设计优先用自动推导的 Producers
