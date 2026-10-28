# Ontology 改造总结

## 改造目标

基于前期分析，吸收 Onto-Model 和 Sierra 架构的设计理念，补充现有模型缺失的关系和概念，增强跨模型影响分析能力。

核心原则：
1. **映射到现有元模型，补缺失关系** - 不引入平行的权威模型
2. **优先补充关系，不增实体** - Action—Logic、Action—Event、跨模型影响分析
3. **区分设计时声明和运行时能力** - 先建模型，逐步实现运行时

## 已完成的改造（第一批）

### 1. Action—Logic 关系 ✅

**Schema 变更：**
- `ActionDef` 增加 `AppliedLogics []AppliedLogicRef` 字段
- 新增 `AppliedLogicRef` 类型，包含 `LogicID`、`Stage`（pre/during/post）、`Purpose`、`Required`
- 定义 `LogicStage` 常量：`pre_validation`、`execution`、`post_validation`

**核心价值：**
- 显式声明 Action 执行时必须应用哪些 Logic
- 支持反向查询：修改 Logic 时知道影响哪些 Action
- 运行时可自动组装 Action 需要的规则集

**设计文档：** `/Users/andredw/workspace/cognitive/ontology/DESIGN_ACTION_LOGIC_RELATION.md`

### 2. Action—Event 关系 ✅

**Schema 变更：**
- `ActionDef` 增加 `ProducedEvents []ProducedEventRef` 字段
- `EventTypeDef` 增加 `Producers []EventProducerRef` 字段（由加载器自动推导）
- 新增 `ProducedEventRef` 和 `EventProducerRef` 类型
- 定义 `EventCondition` 常量：`always`、`on_success`、`on_failure`

**核心价值：**
- 单一真相来源：Action 声明产生什么 Event
- 自动推导：加载器从 Action.ProducedEvents 自动推导 Event.Producers
- 双向可查：支持正向（Action → Events）和反向（Event → Actions）查询
- 支持事件驱动编排和影响分析

**设计文档：** `/Users/andredw/workspace/cognitive/ontology/DESIGN_ACTION_EVENT_RELATION.md`

### 3. Journey 场景模型 ✅

**Schema 变更：**
- 新增 `journey.go`，定义 `JourneyDef` 和 `JourneyInstance`
- `JourneyDef` 包含：
  - 绑定对象（`BoundObjectType`）
  - 目标与成功标准（`Objective`、`SuccessCriteria`）
  - 参与主体（`Participants`）
  - 阶段与流程（`Stages`、`Branches`、`ExceptionFlows`）
  - 超时与升级（`Timeouts`）
  - 前后置条件（`Preconditions`、`Postconditions`）
- `JourneyInstance` 包含：
  - 执行进度（`CurrentStage`、`Status`）
  - 等待状态（`WaitingFor`）
  - 执行历史（`ExecutionLog`）
  - 决策记录（`Decisions`）
  - 子任务（`SubTasks`）
- `OntologyModel` 增加 `Journeys []JourneyDef` 字段

**核心价值：**
- Journey 围绕业务对象（而非客户）持续推进目标
- 明确区分场景设计模板（JourneyDef）和执行实例（JourneyInstance）
- 与 Capability 和 Orchestration 协同，而非替代
- 支持等待、超时、异常流程（设计时声明，运行时逐步支持）

**设计文档：** `/Users/andredw/workspace/cognitive/ontology/DESIGN_JOURNEY_MODEL.md`

### 4. 跨模型影响分析 ✅

**Schema 变更：**
- 新增 `usage_index.go`，定义 `UsageIndex` 和各类 `UsageInfo`
- 新增 `ImpactAnalysisResult` 和 `ImpactEntry` 类型
- 支持的使用关系：
  - `LogicUsage` - Logic 被哪些 Action、Capability 使用
  - `ActionUsage` - Action 被哪些 Orchestration、Journey、Capability 使用
  - `EventUsage` - Event 被哪些 Capability、Journey 订阅，被哪些 Action 产生
  - `EntityUsage` - Entity 被哪些 Relation、Action、Capability、Journey、Logic 使用
  - `CapabilityUsage` - Capability 被哪些 Journey 使用
  - `OrchestrationUsage` - Orchestration 被哪些 Journey 使用
  - `JourneyUsage` - Journey 使用哪些 Entity、Capability、Orchestration、Event

**Loader 实现：**
- 新增 `loader/usage_index.go`，实现 `BuildUsageIndex` 函数
- 扫描所有引用关系，构建反向映射
- 提供 `GetLogicImpact`、`GetActionImpact`、`GetEventImpact` 查询函数
- 支持直接影响和间接影响（级联）分析
- 自动评估风险等级（low/medium/high/critical）
- 生成修改建议

**核心价值：**
- 回答"谁在用这个元素，修改会影响什么"
- 支持设计工具、版本升级、重构决策
- 预先评估变更影响，避免盲目修改

**设计文档：** `/Users/andredw/workspace/cognitive/ontology/DESIGN_IMPACT_ANALYSIS.md`

## 文件清单

### 新增文件
1. `/Users/andredw/workspace/cognitive/ontology/schema/journey.go` - Journey 模型定义
2. `/Users/andredw/workspace/cognitive/ontology/schema/usage_index.go` - 影响分析基础类型
3. `/Users/andredw/workspace/cognitive/ontology/loader/usage_index.go` - 影响分析实现
4. `/Users/andredw/workspace/cognitive/ontology/DESIGN_ACTION_LOGIC_RELATION.md` - 设计文档
5. `/Users/andredw/workspace/cognitive/ontology/DESIGN_ACTION_EVENT_RELATION.md` - 设计文档
6. `/Users/andredw/workspace/cognitive/ontology/DESIGN_JOURNEY_MODEL.md` - 设计文档
7. `/Users/andredw/workspace/cognitive/ontology/DESIGN_IMPACT_ANALYSIS.md` - 设计文档

### 修改文件
1. `/Users/andredw/workspace/cognitive/ontology/schema/meta_models.go` - 增加 Action—Logic、Action—Event 关系
2. `/Users/andredw/workspace/cognitive/ontology/schema/types.go` - OntologyModel 增加 Journeys 字段

## 向后兼容性

所有新增字段都是 `omitempty`，保持向后兼容：
- 现有 YAML 文件无需修改即可加载
- 未声明 `AppliedLogics` 的 Action 仍然有效
- 未声明 `ProducedEvents` 的 Action 仍然有效
- 没有 `Journeys` 的模型包仍然有效

## 后续工作

### 第二批（中优先级）
1. **条件化上下文** - 增强 LegacyScenarioPolicyDef.ContextView，支持优先级和条件
2. **场景设计契约** - 增强 Journey 的前后置条件、参与主体、备选流程
3. **主体—角色—权限** - 补充业务主体、业务角色、责任和动作授权之间的关系

### 第三批（按场景引入）
1. **聚合边界** - 借鉴聚合根、内部实体和聚合不变量，表达共同变更边界
2. **材料驱动构建** - 依赖、缓存、验证的概念

### 运行时支持
1. **加载器集成** - 在加载完成后自动调用 `BuildUsageIndex`
2. **校验增强** - 增加引用闭合校验和孤儿检测（`modelcheck` 包）
3. **查询 API** - 在 `registry` 包中暴露 `GetImpactAnalysis` 接口
4. **CLI 工具** - 在 `ontologyctl` 中增加 `impact` 子命令
5. **Journey 运行时** - 先支持线性 Journey（无等待、无分支），逐步增加完整能力

## 验证清单

- [x] Schema 定义完整，类型安全
- [x] 保持向后兼容
- [x] 设计文档齐全
- [ ] 单元测试（待补充）
- [ ] 加载器集成（待补充）
- [ ] 校验逻辑（待补充）
- [ ] CLI 工具（待补充）
- [ ] 实际 YAML 示例（待补充）

## 设计原则确认

✅ **不用 Onto-Model 的 Rule 替换我们的 LogicDef** - LogicDef 已包含意图、裁决方式、证据要求、运行留痕等丰富定义

✅ **不把 Onto-Model 的六套 YAML 原样变成平台里的第二套权威模型** - 只吸收关系和概念，映射到现有元模型

✅ **Journey 围绕业务对象，不围绕客户** - 绑定具体业务事项（订单、合同、项目）

✅ **Journey 是持续推进的执行框架，不仅是观察视角** - 包含执行历史、决策、等待状态

✅ **区分设计时声明和运行时能力** - WaitFor、Timeouts、ExceptionFlows 先作为设计约束，运行时逐步支持

## 下一步建议

1. **补充单元测试** - 确保新增类型和函数的正确性
2. **集成到加载器** - 在 `loader` 包中调用 `BuildUsageIndex`
3. **增加校验逻辑** - 在 `modelcheck` 包中增加引用闭合校验
4. **实现 CLI 工具** - 在 `ontologyctl` 中增加 `impact` 命令
5. **编写 YAML 示例** - 提供完整的 Journey、Action—Logic、Action—Event 示例
6. **运行时集成** - 在 `registry` 或 `runtime` 包中暴露影响分析 API
