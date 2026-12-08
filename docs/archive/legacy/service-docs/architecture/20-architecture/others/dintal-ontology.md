# dintal-ontology 架构文档

> 使行业领域知识可计算 — 本体驱动的知识基础设施

> **本文档面向任何计算过程阅读（AI Agent、规则引擎、训练管线、人类分析师）。** dintal-ontology 的使命是将行业领域的事理（结构与规律）形式化为可加载、可校验、可投影、可演化的计算契约。Agent 认知循环是其第一消费者，但不是唯一消费者，也不是设计的上限。后续所有涉及 dintal-ontology 的设计、实现、评审，必须以本文档为唯一参考基线。

## 0. 产品设计定位：与 Palantir 的对比

dintal-ontology 吸收了 Palantir 最精华的"本体即契约 (Ontology-as-Contract)"思想，但用了一种对 AI Agent 运行时更敏捷、延迟更低的物理落地方式。

### 物理部署：集中式微服务 vs 嵌入式引擎

| | Palantir Foundry | dintal-ontology |
|---|---|---|
| 部署形态 | 集中式微服务集群（Phonograph/Mantle + Ontology Metadata Service） | 纯 Go library，编译进 DinTalClaw 进程 |
| 访问方式 | 网络 RPC（gRPC/REST） | 进程内函数调用，零网络开销 |
| 扩容模式 | 水平扩容，支撑 PB 级数据 + 数千应用并发 | 单进程内存快照，适配 Agent 单兵场景 |
| 类比 | MySQL（独立服务） | SQLite（嵌入式） |

### OSDK 的本质差异

Palantir 的 OSDK 是"壳"——开发者操作强类型对象（如 `VehicleTrim.get(...)`），底层封装复杂网络请求调用远端微服务。体验像本地，实际走网络。

dintal-ontology 是"表里如一"——不仅提供类似 OSDK 的开发者接口（Registry、Validator），底层计算引擎和数据库驱动也一并在本地进程内。接口是本地的，实现也是本地的。

### 为什么嵌入式架构是 AI Agent 场景的最优解

- **延迟敏感**：LLM 思考循环（ReAct / Plan & Execute）需要极其频繁地查阅 Schema 和实体状态。网络 RPC 会严重拖慢 Agent 思考链路，进程内函数调用是 AI 原生架构的当前最佳实践。
- **运维成本**：嵌入式架构不承担微服务运维税（服务发现、负载均衡、分布式追踪），用 interface 隔离存储实现即可享受 DDD 红利。
- **演进路径**：当规模增长到需要水平扩容时，interface 层天然是拆分边界——从嵌入式升级为独立服务只需替换 Store 实现，上层代码零改动。

**一句话总结**：Palantir 是"胖服务端 + 薄客户端 (OSDK)"；dintal-ontology 是"胖客户端（把服务端揉进运行时）"。哲学相同，物理形态为 AI Agent 场景量身定制。

## 1. 定位与边界

```
┌─────────────────────────────────────────────────────────┐
│  dintal-harvest (Layer 1 — 意图编排)                      │
│  Intent Routing / Query Planning / Skill Orchestration   │
│  依赖: DinTalClaw runtime + dintal-ontology              │
├─────────────────────────────────────────────────────────┤
│  dintal-ontology (Layer 0 — 知识平台)                     │
│  Schema / Registry / Validation / Provenance / Storage   │
│  依赖: Go stdlib only, 零框架依赖                         │
├─────────────────────────────────────────────────────────┤
│  DinTalClaw (Layer 2 — 运行时)                           │
│  LLM / Tool Dispatch / Skill Execution / Agent Loop      │
└─────────────────────────────────────────────────────────┘
```

**dintal-ontology 是什么：**
- 纯 Go library（`go get dintal.io/ontology`）
- 本体模型的定义、加载、校验、投影
- 实体的存储、去重、溯源、状态机
- 冲突仲裁策略
- 不含任何 LLM 调用、不含网络爬取、不含调度逻辑

**dintal-ontology 不是什么：**
- 不是服务（无 HTTP server、无 gRPC）
- 不依赖 DinTalClaw（可独立编译、独立测试）
- 不做数据采集（那是上层编排引擎的事）
- 不做意图理解（那是上层编排 + Agent 运行时的事）

### 1.1 术语表

| 术语 | 含义 | 举例 |
|------|------|------|
| 本体 (Ontology) | 事理 — 对某个行业领域"世界的结构和规律"的形式化描述。定义有哪些实体类型、属性、关系、规则、约束。本体描述的是"事物应该是什么样"，不是"事物现在是什么" | 汽车零售本体定义了 VehicleTrim 有 price 属性、price 是 number 类型、price 范围 0~200万 |
| 实例 (Instance) | 事实 — 本体框架下的具体数据。描述世界中实际存在的对象和它们的当前状态 | "比亚迪汉 2024 款，指导价 20.98 万，来源：官网 API" |
| 元模型 (Meta-model) | 描述本体自身结构的模型——"本体的 Schema"。定义在 YAML 中，运行时加载为内存结构 | EntityTypeMetaSchema 规定一个实体类型必须有 identity_fields、properties、lifecycle |
| 物理表 (Physical Table) | MySQL 中实际存储数据的表。元模型的**运行时实例**落盘到物理表 | `entity` 表存储 VehicleTrim 的具体实例（比亚迪汉 2024 款） |
| 模型包 (Model Pack) | 一个行业本体的完整交付单元——YAML 文件集合，包含该行业所有元模型声明 | `model_packs/auto_retail/` 包含汽车零售的实体、属性、关系、规则定义 |
| 溯源 (Provenance) | 回答"这条数据从哪来"——记录数据的来源、提取方式、置信度 | entity_provenance 记录"比亚迪汉指导价来自官网 API，2024-03-01 采集" |
| 变更 (Mutation) | 回答"这条数据被谁改过"——溯源之上的事件流，记录每次值变更的原因和证据 | provenance_mutation 记录"指导价从 21.98w 改为 20.98w，原因：官方降价，审核人：张三" |
| 投影 (Projection) | 从完整本体中裁剪出某个消费者需要的视图，避免暴露无关信息 | Scheduler 只需要 freshness 声明，不需要 validation 规则 |
| 注册表 (Registry) | 运行时的插件查找机制——通过类型名找到对应的处理器 | PipelineRegistry 通过 "api_extract" 找到 API 采集处理器 |
| 数据分层 D0/D1/D2 | 数据存储的三层分层。D0=本体定义（极低频）、D1=实体实例（高频采集写入）、D2=运行时执行状态 | schema_version 是 D0 表，entity 是 D1 表，跨层不建物理 FK |
| 系统分层 | 系统模块的依赖分层。Ontology Kernel（知识平台）→ Harvest Orchestration（意图编排）→ Agent Runtime（DinTalClaw 运行时） | ontology 不依赖 harvest，harvest 不依赖 DinTalClaw 内部实现 |

### 1.2 架构设计哲学

**哲学零：本体是事理，数据是事实 — 知识的价值独立于消费者**

这是整个架构的认识论基础，所有后续设计均建立于此：

| | 本体（Ontology） | 数据（Instance） |
|---|---|---|
| 本质 | **事理** — 世界的结构、规律、约束 | **事实** — 世界中具体存在的东西 |
| 回答 | "车型有哪些属性？价格的合理范围是什么？" | "比亚迪汉 2024 款指导价 20.98 万" |
| 变化频率 | 低频演化（行业规律不会天天变） | 高频更新（每天有新数据进入） |
| 变更方式 | Schema Evolution（需审批或 Plasticity 裁决） | CRUD（采集写入、冲突仲裁） |
| 存储层 | D0（schema_version 表、YAML 模型包） | D1（entity 表、provenance 表） |
| 消费方式 | 任何计算过程读取事理以理解世界结构 | 任何计算过程读取事实以获取具体信息 |

**类比**：事理是"物理定律"，事实是"实验观测值"。观测值可能挑战定律（如仰望U9 售价 168 万冲破了 max=50 万的旧规则），但修改定律需要经过严格的验证流程（Schema Evolution），而不是直接改数据库。

**dintal-ontology 的使命是使事理可计算。** 事实层的 CRUD 由消费方通过 ontology 提供的 Store 接口完成。本体的价值不依赖于谁来消费——无论是 2024 年的 ReAct Agent、2026 年的 reasoning model、还是未来的计算范式，结构化的行业事理都有价值。

**护城河不是代码，是知识飞轮**：事理驱动事实采集 → 事实反馈修正事理 → 更精确的事理驱动更高质量的事实。飞轮转得越久，积累的已验证事理和已溯源事实越不可复制。

**哲学一：本体即契约 (Ontology-as-Contract)**

本体 YAML 是系统中所有模块的唯一真相源。采集什么字段、怎么校验、存到哪里、多久刷新——全部由本体声明驱动，代码不硬编码业务规则。新增一个行业只需要新增一份模型包 YAML，不改代码。

**哲学二：元模型 ≠ 物理表（1:N 映射）**

一个元模型可以映射为多张物理表。拆表的唯一合法理由：

| 拆表理由 | 解释 |
|---------|------|
| 生命周期不同 | entity 可软删，provenance 不可删 → 必须分表 |
| 读写频率差异 | entity 高频更新，mutation 只追加 → 分表避免锁竞争 |
| 跨层隔离 | L0 表（schema_version）不应被 L1 表（entity）物理 FK 锁定 |

反过来：如果两张表生命周期相同、读写模式相同、属于同一层——合并为一张表，不允许无理由拆分。

**哲学三：接口定义在 L0，实现注入在 L1**

dintal-ontology 只定义 Go interface（如 `RegistryStore`、`ProvenanceTracker`），不包含任何数据库驱动。消费方在启动时注入 MySQL/MinIO 等具体实现。这保证 L0 零外部依赖、可独立测试。

**哲学四：溯源是一等公民，不是附属日志**

溯源不是"可选的审计日志"，而是与实体同等重要的核心数据。每条属性值必须能回答四个问题：从哪来（origin）、怎么来的（derivation）、被谁改过（mutation）、影响了谁（downstream）。溯源记录 append-only、不可删除、跟随实体终身。

**哲学五：状态显式声明，不靠推断**

实体有三条独立状态线（quality_state / sync_state / business_state），每条都有明确的状态机和转换条件。不存在"根据某些字段推断当前状态"的隐式逻辑。

**哲学六：消费者无关性 — Projection 模式保证本体不被锁死在单一范式**

dintal-ontology 通过 Projection 模式服务任意消费者。每个消费者只看到它需要的视图，本体核心不因消费者变化而变化。

当前第一消费者是 AI Agent 认知循环，其消费映射如下（示例，非设计约束）：

| Agent 阶段 | Ontology 提供什么 |
|---|---|
| Observe | 将外部数据映射为 Entity / Event（Schema + Loader） |
| Understand | 通过 Property.semantic_kind / Interface 理解对象语义 |
| Plan | 基于 Rule / CapabilityType 形成可行动方案 |
| Act | 在 CapabilityType 声明的边界内调用工具 |
| Verify | 用 Hypothesis/Verification 检查行动结果 |
| Learn | 将 Provenance / Mutation / ReasoningTrace 写回经验层 |

其他消费者同样可通过 Projection 获取所需视图：规则引擎消费 ValidatorView，调度器消费 SchedulerView，训练管线消费 Schema + Instance 导出，人类分析师消费 StorageView + Provenance。本体的价值不随任何单一消费范式的兴衰而消失。

**哲学七：认知失调优于沉默拒绝**

当数据冲破本体约束时，系统不应沉默丢弃（致盲），也不应无条件接受（失控）。校验结果是三值逻辑：

| 结果 | 含义 | 触发条件 | 后续动作 |
|---|---|---|---|
| pass | 符合事理 | 所有约束通过 | 正常写入 |
| error | 硬约束违反 | rigid plasticity 规则失败 | 拒绝写入 |
| anomaly | 认知失调 | elastic/firm 规则失败 | 写入但标记，触发调查 |

anomaly 是系统对消费者说："这个事实与当前事理矛盾，可能是数据错了，也可能是事理过时了——需要你去判断。" 这比 ValidationError 更诚实，比无校验更安全。

**哲学八：信念叠加态 — 事实在坍缩前是概率分布**

多个来源对同一属性给出不同值时，不强行选一个赢家丢弃其余。属性值的底层表达是 BeliefSet（信念集合）：

```
BeliefSet{
  Beliefs: [
    {Value: 209800, Confidence: 0.9, Source: "官网API"},
    {Value: 199800, Confidence: 0.6, Source: "经销商报价"},
  ]
  Collapsed: 209800   // 当前最佳估计（最高置信度）
  Entropy:   0.5      // 分歧度（0=一致，1=完全矛盾）
}
```

消费者按需选择精度：
- 需要确定值 → 读 `Collapsed`（传统标量语义，向后兼容）
- 需要判断不确定性 → 读 `Entropy`（决定是否需要进一步验证）
- 需要完整证据链 → 读 `Beliefs`（审计、冲突分析）

这使得"冲突仲裁"从"选一个赢家"变为"维护信念场，让证据自然坍缩"。

**哲学九：Affordance 优于 Action — 可行动性是上下文相关的**

传统系统问："有哪些 Action？" AI-native 系统问："此刻对此对象，Agent 能做什么？为什么？"

Affordance = Capability + Context。同一个能力，在不同实体状态下可用性不同：

```
Lead（未验证手机号）→ 不能发营销短信（缺前置条件）
Lead（已确认意向）→ 可以创建跟进任务（条件满足）
Lead（高风险客户）→ 需要人工审批（风险约束）
```

Affordance 声明在 EntityType 中，由 AffordanceView 投影给 Agent。Agent 不需要自己判断"我能不能做这件事"——本体直接告诉它。

**哲学十：Cognitive Rule — Agent 的刹车系统**

业务规则治理数据（validation/calculation/inference）。认知规则治理 Agent 行为：

| 触发条件 | 认知规则动作 |
|---|---|
| 两个高信任来源冲突 | escalate（升级人工） |
| 信念分歧度 > 0.7 | stop（停止行动，先验证） |
| 工具调用连续失败 | retry_different（换策略） |
| 证据不足以支撑结论 | ask（追问用户） |
| 风险超出容忍度 | escalate（不自主决策） |

认知规则不是"数据对不对"，而是"Agent 该不该继续"。这是 Agent 安全运行的最后防线——知道什么时候不做，比知道怎么做更重要。

## 2. 能力域

| 能力域 | 职责 | 对应模块 |
|--------|------|---------|
| 模型定义 | 定义实体类型、属性、关系、规则的 Schema 结构 | `schema/` |
| 模型加载 | 读取 YAML 模型包 → 校验 → 生成内存结构 | `loader/` |
| 视图投影 | 为不同消费者裁剪只读视图（调度、校验、存储路由） | `projection/` |
| 实体注册 | 实体唯一标识、去重、CRUD 接口 | `registry/` |
| 溯源管理 | 记录实体来源、变更历史、审核证据 | `provenance/` |
| 来源注册 | 数据来源的配置、健康状态、信任等级 | `source/` |
| 校验引擎 | 根据本体声明校验属性值（必填、范围、枚举、正则） | `validation/` |
| 冲突仲裁 | 多源同属性冲突时的裁决策略 | `conflict/` |
| 质量状态 | quality_state / sync_state 状态机定义与转换规则 | `quality/` |

## 3. 模块结构

```
dintal-ontology/
├── go.mod                          # module dintal.io/ontology
├── schema/                         # 本体模型定义
│   ├── types.go                    # EntityTypeDef, PropertyDef, ValidationDef
│   ├── ontology.go                 # OntologyModel (顶层容器)
│   └── source.go                   # SourceDef, FreshnessDef, StorageDef
├── loader/                         # 本体加载
│   ├── yaml_loader.go              # YAML → OntologyModel
│   └── validator.go                # 模型包自身的合法性校验
├── projection/                     # 视图投影
│   ├── projector.go                # Projector 接口
│   ├── scheduler_view.go           # → SchedulerView (freshness + sources)
│   ├── validator_view.go           # → ValidatorView (required + rules)
│   └── storage_view.go            # → StorageRouterView (where to store)
├── registry/                       # 实体注册表
│   ├── entity.go                   # Entity 结构体 + CRUD 接口
│   ├── identity.go                 # ComputeEntityID (identity_fields → stable ID)
│   ├── dedup.go                    # ContentHash + 去重判定
│   └── store.go                    # RegistryStore 接口 (MySQL 实现在外部)
├── provenance/                     # 溯源
│   ├── types.go                    # Provenance, Mutation, Origin, Derivation
│   ├── tracker.go                  # ProvenanceTracker 接口
│   └── store.go                    # ProvenanceStore 接口
├── source/                         # 来源注册
│   ├── types.go                    # Source, HealthState
│   └── store.go                    # SourceStore 接口
├── quality/                        # 质量状态机
│   ├── state.go                    # QualityState enum + 转换规则
│   └── sync.go                     # SyncState enum + 转换规则
├── conflict/                       # 冲突仲裁
│   ├── strategy.go                 # ConflictStrategy 接口
│   ├── latest_wins.go              # 最新覆盖
│   └── highest_trust.go           # 最高信任度优先
├── validation/                     # 实体校验引擎
│   ├── engine.go                   # ValidateEntity (本体规则驱动)
│   ├── rules.go                    # Required, Range, Pattern, Enum 规则
│   └── result.go                   # ValidationResult (pass/fail + errors)
└── modelpack/                      # 模型包管理
    ├── pack.go                     # ModelPack 结构 (metadata + ontology ref)
    └── discovery.go                # 发现和枚举本地模型包
```

## 4. 核心接口定义

### 4.1 OntologyModel — 本体顶层容器

```go
// schema/ontology.go
type OntologyModel struct {
    Version     string                    `yaml:"version"`
    Domain      string                    `yaml:"domain"`
    Description string                    `yaml:"description"`
    EntityTypes map[string]EntityTypeDef  `yaml:"entity_types"`
}

type EntityTypeDef struct {
    IdentityFields   []string                `yaml:"identity_fields"`
    Properties       map[string]PropertyDef  `yaml:"properties"`
    Sources          []SourceDef             `yaml:"sources"`
    Freshness        map[string]FreshnessDef `yaml:"freshness"`
    Storage          StorageDef              `yaml:"storage"`
    ConflictStrategy string                  `yaml:"conflict_strategy"`
}

type PropertyDef struct {
    Type       string         `yaml:"type"`
    Required   bool           `yaml:"required"`
    Validation *ValidationDef `yaml:"validation,omitempty"`
}

type ValidationDef struct {
    Min     *float64 `yaml:"min,omitempty"`
    Max     *float64 `yaml:"max,omitempty"`
    Pattern string   `yaml:"pattern,omitempty"`
    Enum    []string `yaml:"enum,omitempty"`
}
```

### 4.2 Entity Registry — 实体存储接口

```go
// registry/entity.go
type Entity struct {
    ID             string          // stable ID = hash(entity_type + identity_fields)
    EntityType     string
    TenantID       string
    ContentHash    string          // SHA256(props) 用于去重
    IdentityFields map[string]any
    Props          map[string]any
    SyncState      SyncState
    QualityState   QualityState
    OSSRefs        []string
    CreatedAt      time.Time
    UpdatedAt      time.Time
}

// registry/store.go
type RegistryStore interface {
    Get(ctx context.Context, id string) (*Entity, error)
    Put(ctx context.Context, entity *Entity) error
    FindByIdentity(ctx context.Context, entityType string, identity map[string]any) (*Entity, error)
    Query(ctx context.Context, filter EntityFilter) ([]*Entity, error)
    Delete(ctx context.Context, id string) error
}
```

### 4.3 Provenance — 溯源接口

```go
// provenance/types.go
type Provenance struct {
    ID           int64
    EntityID     string
    PropertyName string     // 空 = 实体级溯源; 非空 = 属性级溯源
    Origin       Origin
    Derivation   Derivation
    CreatedAt    time.Time
}

type Origin struct {
    SourceID        string `json:"source_id"`
    RawItemID       string `json:"raw_item_id"`
    OSSPath         string `json:"oss_path"`
    EvidenceLocator string `json:"evidence_location"`
    CollectedAt     time.Time `json:"collected_at"`
}

type Derivation struct {
    Pipeline         string  `json:"pipeline"`
    ExtractorVersion string  `json:"extractor_version"`
    ModelID          string  `json:"model_id"`
    PromptHash       string  `json:"prompt_hash"`
    Confidence       float64 `json:"confidence"`
    TraceID          string  `json:"trace_id"`
    DerivedAt        time.Time `json:"derived_at"`
}

type Mutation struct {
    ID           int64
    ProvenanceID int64      // FK → Provenance.ID（不是直接挂 entity）
    MutationType string     // conflict_override|manual_review|re_extraction|
                            // inference|correction|restore
    Actor        string     // system:{strategy} | user:{user_id}
    PreviousValue any
    NewValue      any
    Reason       string
    Evidence     string     // 审核依据截图路径
    MutatedAt    time.Time
}

// provenance/tracker.go
type ProvenanceTracker interface {
    Record(ctx context.Context, p *Provenance) error
    RecordMutation(ctx context.Context, m *Mutation) error
    GetByEntity(ctx context.Context, entityID string) ([]*Provenance, error)
    GetByProperty(ctx context.Context, entityID, propertyName string) (*Provenance, error)
    ListMutations(ctx context.Context, provenanceID int64) ([]*Mutation, error)
}
```

### 4.4 Validation Engine — 本体驱动校验

```go
// validation/engine.go
type ValidationResult struct {
    Passed bool
    Errors []ValidationError
}

type ValidationError struct {
    Field   string
    Rule    string // "required" | "range" | "pattern" | "enum"
    Message string
}

// ValidateEntity 根据本体定义校验实体属性
func ValidateEntity(
    entityType *schema.EntityTypeDef,
    props map[string]any,
) *ValidationResult
```

### 4.5 Conflict Strategy — 冲突仲裁

```go
// conflict/strategy.go
type ConflictStrategy interface {
    Resolve(existing *registry.Entity, incoming map[string]any) map[string]any
}

// 内置策略
// latest_wins: 新值直接覆盖
// highest_trust: 比较 confidence, 高者胜出
```

### 4.6 Projection — 视图投影

```go
// projection/projector.go
type Projector struct {
    ontology *schema.OntologyModel
}

func (p *Projector) SchedulerView(entityType string) *SchedulerView
func (p *Projector) ValidatorView(entityType string) *ValidatorView
func (p *Projector) StorageView(entityType string)   *StorageRouterView

// SchedulerView — 调度器消费
type SchedulerView struct {
    EntityType     string
    Sources        []schema.SourceDef
    FreshnessRules map[string]schema.FreshnessDef
}

// ValidatorView — 校验引擎消费
type ValidatorView struct {
    EntityType     string
    RequiredFields []string
    ValidationRules map[string]schema.ValidationDef
}

// StorageRouterView — indexer 消费
type StorageRouterView struct {
    EntityType       string
    Primary          string   // "registry" | "graph"
    Attachments      string   // "obs"
    ConflictStrategy string
}
```

### 4.7 ObjectSet — 可组合查询语义

Agent 的信息需求不是简单 CRUD，而是可组合的对象集合操作。ObjectSet 让 Agent 能表达"满足条件 X 的所有实体，沿关系 Y 遍历，聚合属性 Z"。

```go
// query/objectset.go

type ObjectSet struct {
    EntityType  string
    Filters     []Filter
    Traversals  []Traversal
    Sort        []SortField
    Limit       int
    Offset      int
    Projection  []string        // 只返回指定属性（空 = 全部可见属性）
}

type Filter struct {
    Property string
    Operator string             // eq, neq, gt, lt, gte, lte, in, between, contains
    Value    any
}

type Traversal struct {
    RelationType string         // 沿哪种关系遍历
    Direction    string         // outgoing | incoming
    TargetType   string         // 目标实体类型（可选，不填则不限）
    Depth        int            // 遍历深度（默认 1）
}

type SortField struct {
    Property  string
    Direction string            // asc | desc
}

// ObjectSetResult — 查询结果
type ObjectSetResult struct {
    Entities   []*registry.Entity
    Total      int
    Aggregates map[string]any   // 聚合结果（可选）
}

// ObjectSetQuerier — 查询接口
type ObjectSetQuerier interface {
    Execute(ctx context.Context, set *ObjectSet) (*ObjectSetResult, error)
    Count(ctx context.Context, set *ObjectSet) (int, error)
    Aggregate(ctx context.Context, set *ObjectSet, aggs []Aggregation) (map[string]any, error)
}

type Aggregation struct {
    Property string
    Function string             // count, sum, avg, min, max, distinct
    Alias    string
}
```

## 5. 核心能力详解

### 5.1 本体加载与校验（loader/）

**职责**：读取 YAML 模型包 → 解析为内存结构 → 校验合法性

核心能力：
- 加载单个模型包目录
- 校验 identity_fields 引用的属性存在
- 校验 sources 中声明的 connector 类型合法
- 校验 freshness 的 interval 格式
- 模型包版本兼容性检查
- 多模型包合并加载（跨行业）
- 热重载支持（文件变更 → 重新投影）

### 5.2 视图投影（projection/）

**职责**：从本体定义生成面向不同消费者的只读视图

视图类型：
- SchedulerView → 调度器消费（哪些实体需要采集、周期多长、从哪里采）
- ValidatorView → 校验引擎消费（哪些字段必填、什么范围合法）
- StorageRouterView → 写入层消费（写到哪个存储、冲突怎么处理）

设计要点：
- 投影是**只读快照**，不持有对 OntologyModel 的引用
- 投影在 Load 时一次性生成，运行时零开销
- 消费方不直接访问 OntologyModel，只通过 View 消费

### 5.3 实体注册表（registry/）

**职责**：实体的唯一标识、去重、CRUD

核心能力：
- Entity 结构体定义
- `ComputeEntityID(entityType, identityFields)` → MD5 stable ID
- `ComputeContentHash(props)` → SHA256 变更检测
- 去重判定：same ID + same content_hash = skip

接口设计（Store 抽象）：
- `RegistryStore` 是接口，具体实现（MySQL/PostgreSQL/TiDB）由消费方注入
- ontology 不依赖任何数据库驱动
- 替换存储后端无需改 ontology 代码

### 5.4 溯源系统（provenance/）

**职责**：记录实体的来源和变更历史

核心能力：
- EntityProvenance：每条实体从哪来（source, oss_path, pipeline, confidence）
- ProvenanceMutation：每次变更的 before/after 快照 + actor + reason
- 审核（manual_review）产生的 mutation 也在这里记录

### 5.5 校验引擎（validation/）

**职责**：根据本体定义校验实体属性值

校验规则（由本体 YAML 声明驱动）：
- Required 检查：必填字段不为空
- Range 检查：数值在 min/max 范围内
- Pattern 检查：字符串匹配正则
- Enum 检查：值在枚举列表中

**不属于 ontology 的部分**（属于上层编排）：
- 采集上下文传递（trace_id, source_id）
- 校验失败后的重试/告警逻辑
- 与任务队列的绑定

### 5.6 冲突仲裁（conflict/）

**职责**：当同一实体从多来源获得不同值时，决定谁胜出

内置策略：
- `latest_wins`：最新采集值覆盖旧值
- `highest_trust`：比较来源信任度，高者胜出
- 策略由本体 YAML 中 `conflict_strategy` 字段声明

## 6. 元模型完整定义

> dintal-ontology 的核心知识资产——定义"世界长什么样"的形式化模型。

### 6.1 实体类型元模型 (EntityTypeMetaSchema)

```yaml
EntityTypeMetaSchema:

  # ─── 基础标识 ───
  name: string                   # [必填] 实体类型名（英文 snake_case）
  alias: string                  # [必填] 中文别名（展示 + LLM 理解）
  natural_language_definition: text  # [必填] 自然语言定义（注入 LLM prompt）

  # ─── 意图识别向量（§11.6）───
  embedding_vec: blob            # [派生] 由 name+alias+natural_language_definition 自动计算
                                 # 引擎启动时加载到内存，用于 L2 语义匹配

  # ─── 身份规则 ───
  identity:
    fields: list[string]         # [必填] 构成唯一身份的属性组合
    match_strategy: enum         # [exact, fuzzy, composite] 默认 exact
    dedup_window: string         # 去重时间窗口（如 24h）

  # ─── 生命周期状态机 ───
  lifecycle:
    sync_state: list[enum]       # [pending, active, stale, expired]
    quality_state: list[enum]    # [draft, pending_review, approved, rejected]
    business_state: list[enum]   # 业务状态轨（行业自定义）
    transitions: list[object]    # 状态转换规则
      # - { from: "quality:draft", to: "quality:approved", trigger: validator_pass }

  # ─── 实体级不变式 ───
  invariants:
    - name: string               # 不变式名称
      expression: string         # 布尔表达式（引用属性名）
      severity: enum             # [error, warning] error=拒绝入库

  # ─── 属性声明 ───
  properties:
    type: map[string, PropertyMetaSchema]   # 见 §6.2

  # ─── 关系声明 ───
  relations:
    - target: string             # 目标实体类型名
      type: string               # 关系类型名（has_sku, eligible_for）
      cardinality: enum          # [one_to_one, one_to_many, many_to_many]
      properties: list[string]   # 关系上的属性

  # ─── 关联规则 ───
  rules:
    - id: string                 # 规则 ID
      execution_mode: enum       # [engine_only, llm_only, llm_with_verify]
      expression: string         # 引擎可执行的条件表达式
      ai_assert_template: text   # LLM 推理时的判断模板
      on_conflict: enum          # [engine_wins, llm_wins, engine_wins_and_flag]
```

### 6.2 属性元模型 (PropertyMetaSchema)

每个属性是一个自描述单元，携带语义分类、供给链路和消费规则：

```yaml
PropertyMetaSchema:

  # ─── 基础类型 ───
  type: enum                     # [必填] int|float|string|text|enum|bool|date|datetime|json|file|url|list

  # ─── 意图识别向量（§11.6）───
  embedding_vec: blob            # [派生] 由 display.label+属性名+语义描述 自动计算
                                 # 用于 L2 语义匹配（"给多少钱"→"薪资范围"）

  # ─── 语义分类（驱动引擎自动行为）───
  semantic_kind: enum            # [必填] structural|stateful|relational|derived|temporal
    # structural — 实体固有属性，极少变化（品牌、轴距）
    # stateful   — 业务状态，有限变化（在售/停售、指导价）
    # relational — 指向其他实体的引用（所属品牌、适用政策）
    # derived    — 由规则计算得出（综合评分、性价比指数）
    # temporal   — 高频时序数据（库存、成交价、浏览量）

  # ─── 派生属性专用 ───
  derived_by: string             # [semantic_kind=derived 时必填] 计算规则 ID

  # ─── 关系属性专用 ───
  relates_to: string             # [semantic_kind=relational 时必填] 目标实体类型

  # ─── 供给链路（从哪来、怎么采）───
  source: string                 # [必填*] 数据来源 ID (derived/relational 除外)
  pipeline: enum                 # [必填*] api_extract|playwright_extract|doc_parse_extract|video_process|rss_poll|manual
  freshness: enum                # [必填*] 1h|6h|24h|7d|30d|on_demand

  # ─── 存储路由（存哪里）───
  storage: enum                  # [必填] registry|ragflow|obs|graphstore

  # ─── 校验规则（怎么验）───
  validation:
    min: number
    max: number
    lte_field: string            # 小于等于另一字段
    gte_field: string            # 大于等于另一字段
    regex: string
    enum_values: list
    required: bool
    custom: string               # 自定义校验函数名

  # ─── 生命周期 ───
  lifecycle:
    ttl: string                  # 过期时间（30d, 180d, permanent）
    archive_policy: enum         # [delete, cold_storage, keep_metadata]

  # ─── 信任与冲突（信谁的）───
  trust:
    level: enum                  # [official, industry, ugc, computed]
    auto_approve: bool           # 是否自动通过审核
    conflict_strategy: enum      # [trust_then_recency, latest_wins, manual_review]

  # ─── 展示与消费 ───
  display:
    label: string                # 中文显示名
    unit: string                 # 单位（元, km, %）
    format: string               # 格式化模板（"¥{value}"）
    visibility: enum             # [public, internal, agent_only]

  # ─── 枚举类型专用 ───
  values: list[string]           # [type=enum 时必填] 枚举值列表

  # ─── 推理标注 ───
  inference:
    queryable: bool              # 是否可被 Agent 直接查询（默认 true）
    comparable: bool             # 是否可用于对比分析（默认 false）
    aggregatable: bool           # 是否可聚合统计（默认 false）

  # ─── 索引与投影 ───
  index_hint: enum               # [none|virtual_column|range|fulltext]
    # none           — 不建索引（默认，仅存 MySQL JSON）
    # virtual_column — 同步到 ClickHouse 宽表列（高频等值过滤）
    # range          — ClickHouse 宽表列 + 范围索引
    # fulltext       — ClickHouse 宽表列 + 全文索引

  graph_projection:              # [可选] 是否复制到 GraphStore 节点属性
    enabled: bool
    sync_on: enum                # [write, periodic]

  # ─── 溯源粒度 ───
  provenance: enum               # [full|origin_only|none]
    # full        — origin + derivation + 完整 mutation 历史（高价值属性）
    # origin_only — 只记来源和提取方式（默认）
    # none        — 不溯源（低价值长文本）
```

**属性字段分类总结**：

| 分类 | 字段 | 必填 | 决定什么 |
|------|------|------|---------|
| 类型 | `type` | Yes | 数据类型、校验基线 |
| 语义 | `semantic_kind` | Yes | 引擎自动行为（冲突策略、缓存、异常检测） |
| 供给 | `source`, `pipeline`, `freshness` | Yes* | 从哪采、怎么采、多久采（derived/relational 除外） |
| 存储 | `storage` | Yes | 写入哪个存储系统 |
| 派生 | `derived_by` | Yes* | 计算规则 ID（derived 时必填） |
| 关联 | `relates_to` | Yes* | 目标实体类型（relational 时必填） |
| 校验 | `validation` | No | 入库前数据质量门控 |
| 生命周期 | `lifecycle` | No | 过期策略、归档策略 |
| 信任 | `trust` | No | 冲突解决、审核策略 |
| 展示 | `display` | No | Agent 回答时的格式化 |
| 推理 | `inference` | No | 是否参与推理引擎 |
| 索引 | `index_hint` | No | 声明式索引策略 |
| 图投影 | `graph_projection` | No | 是否复制到 GraphStore |
| 溯源 | `provenance` | No | 溯源深度控制 |

### 6.3 关系元模型 (RelationMetaSchema)

关系定义实体之间的连接，每条关系是 GraphStore 中的一条边：

```yaml
RelationMetaSchema:

  # ─── 基础定义 ───
  type: string                   # [必填] 关系类型名（has_sku, eligible_for, competes_with）
  alias: string                  # [可选] 中文别名（意图识别词表）
  natural_language_definition: text  # [可选] 自然语言描述（注入 LLM prompt）

  # ─── 意图识别向量（§11.6）───
  embedding_vec: blob            # [派生] 由 type+alias+natural_language_definition 自动计算
                                 # 用于 L2 语义匹配（"谁带的他"→"汇报关系"）

  # ─── 拓扑约束 ───
  source_entity: string          # [必填] 起点实体类型
  target_entity: string          # [必填] 终点实体类型
  cardinality: enum              # [必填] one_to_one|one_to_many|many_to_one|many_to_many
  direction: enum                # [可选] outgoing|incoming|bidirectional (默认 outgoing)

  # ─── 关系属性 ───
  properties:
    - name: string
      type: enum                 # [int, float, string, date]
      description: string

  # ─── 发现机制 ───
  discovery:
    mode: enum                   # [explicit, rule_based, llm_inferred]
      # explicit     — 数据源直接提供（如 API 返回 spu_id）
      # rule_based   — 引擎按规则自动发现（同品牌+同级别=竞品）
      # llm_inferred — LLM 从文本中推断
    rule: string                 # mode=rule_based 时的匹配表达式
    confidence_threshold: float  # mode=llm_inferred 时的最低置信度

  # ─── 同步策略 ───
  sync:
    on_source_delete: enum       # [cascade, orphan, block]
    on_target_delete: enum       # [cascade, orphan, block]
    pending_edge_ttl: string     # 悬挂边最大等待时间（如 1h）
```

### 6.4 规则元模型 (RuleMetaSchema)

规则定义系统的决策逻辑，声明执行模式（引擎硬执行 / LLM 柔性判断 / 混合）：

```yaml
RuleMetaSchema:

  # ─── 基础定义 ───
  id: string                     # [必填] 规则唯一 ID
  name: string                   # [必填] 规则名称
  description: text              # [可选] 规则说明

  # ─── 规则类型 ───
  rule_type: enum                # [必填] validation|calculation|inference|risk|trigger
    # validation  — 入库前校验（invariant 的运行时形态）
    # calculation — 派生属性计算（derived_by 指向的规则）
    # inference   — 推理判定（资格判定、分类判断）
    # risk        — 风险评估（异常检测、告警）
    # trigger     — 触发动作（采集调度、通知）

  # ─── 执行模式（核心：软硬分离）───
  execution_mode: enum           # [必填] engine_only|llm_only|llm_with_verify
    # engine_only    — 引擎直接求值，LLM 不参与（硬约束）
    # llm_only       — 完全交给 LLM 判断（模糊场景）
    # llm_with_verify — LLM 先判断，引擎校验，冲突时引擎否决

  # ─── 引擎可执行表达式 ───
  condition_expression: string   # [execution_mode != llm_only 时必填]
    # 支持: =, !=, >, <, >=, <=, IN, BETWEEN, AND, OR, NOT
    # 函数: ABS, DELTA, AVG, SUM, MAX, MIN, COUNT, EXISTS

  # ─── LLM 推理模板 ───
  ai_assert_template: text       # [execution_mode != engine_only 时必填]

  # ─── 计算表达式 ───
  expression: string             # [rule_type=calculation 时必填]

  # ─── 冲突处理 ───
  on_conflict: enum              # [engine_wins, llm_wins, engine_wins_and_flag, manual_review]

  # ─── 作用域 ───
  applies_to: string|list        # [必填] 规则作用的实体类型
  trigger_on: enum               # [on_write, on_query, on_schedule, manual] 默认 on_write

  # ─── 异常检测专用（rule_type=risk）───
  anomaly:
    threshold: float             # 百分比变动阈值
    threshold_abs: number        # 绝对值变动阈值
    min_base: number             # 最小基数
    action: enum                 # [flag, reject, notify]
```

**LLM 规则执行约束（Agent 安全边界）**：

| execution_mode | 可否自动写入实体 | 是否需要人工确认 | 输出要求 |
|---|---|---|---|
| engine_only | 可以直接写入 | 否 | 无额外要求 |
| llm_with_verify | 引擎校验通过后可写入 | 视置信度（< 0.8 需确认） | evidence + confidence |
| llm_only | 只能进入 draft / pending_review | 是 | evidence + confidence + review_state |

规则：**LLM 判断永远不能直接变成业务事实。** llm_only 的输出必须经过 quality_state 状态机（draft → pending_review → verified），不得跳过。

### 6.5 溯源元模型 (ProvenanceMetaSchema)

> 核心原则：每条数据的每个属性值都必须能回答"从哪来、怎么来的、被谁改过、影响了谁"。

溯源是持久化的知识证据链，跟随实体生命周期，不可删除。与 Pipeline Tracing（运维排障日志）不同：

| | Pipeline Tracing | Provenance |
|---|---|---|
| 记录什么 | 每次任务执行的 span/event | 最终属性值的来源证据 |
| 生命周期 | 运维日志，可按 TTL 清理 | 跟随实体，不可删除 |
| 粒度 | 一次任务执行 | 一个属性值 |
| 关联方式 | `trace_id` 串联 span | `provenance_id` 挂载到 entity/property |

```yaml
ProvenanceMetaSchema:

  # ─── 来源：谁产生的 ───
  origin:
    source_id: string            # 数据来源 (关联 SOURCE_REGISTRY)
    raw_item_id: string          # 原始采集记录 ID
    oss_path: string             # 原始文件 OBS 路径
    evidence_location: string    # 原始文件中的定位
                                 # (页码/时间戳/CSS selector/JSON path/视频帧号)
    collected_at: datetime       # 采集时间

  # ─── 派生：怎么产生的 ───
  derivation:
    pipeline: string             # 处理管道名称
    extractor_version: string    # 提取器版本号
    model_id: string             # LLM 模型 ID（LLM 提取时）
    prompt_hash: string          # prompt 模板指纹（可复现提取过程）
    confidence: float            # 提取置信度 [0, 1]
    trace_id: string             # 关联 Pipeline Tracing
    derived_at: datetime         # 派生时间

  # ─── 变更：被谁改过 ───
  mutations: list
    - type: enum                 # conflict_override|manual_review|
                                 # re_extraction|inference|correction|restore
      timestamp: datetime
      actor: string              # system:{strategy_name} | user:{user_id}
      previous_value: any
      new_value: any
      reason: string             # 冲突策略名 / 审核备注 / 重采原因
      evidence: string           # 审核时参考的依据或截图路径
```

**溯源粒度声明**（在属性元模型中通过 `provenance` 字段控制）：

| 级别 | 记录内容 | 适用场景 |
|------|---------|---------|
| `full` | origin + derivation + 所有 mutations | 高价值、易争议属性（价格、政策金额） |
| `origin_only` | origin + derivation（不记变更历史） | 大部分普通属性（默认） |
| `none` | 不记录 | 低价值长文本、频繁变化的描述性字段 |

**溯源存储设计（DDL）**：

```sql
CREATE TABLE entity_provenance (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    entity_id VARCHAR(64) NOT NULL,
    property_name VARCHAR(128),          -- NULL = entity 级溯源
    origin JSON NOT NULL,
    derivation JSON NOT NULL,
    created_at DATETIME NOT NULL,
    INDEX idx_entity (entity_id),
    INDEX idx_source (origin->>'$.source_id')
);

CREATE TABLE provenance_mutation (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    provenance_id BIGINT NOT NULL,
    mutation_type ENUM('conflict_override','manual_review',
                       're_extraction','inference','correction','restore'),
    actor VARCHAR(128) NOT NULL,
    previous_value JSON,
    new_value JSON,
    reason TEXT,
    evidence TEXT,
    mutated_at DATETIME NOT NULL,
    INDEX idx_provenance (provenance_id),
    INDEX idx_actor (actor)
);
```

### 6.6 四种元模型的关系

```
┌─────────────────────────────────────────────────────────────┐
│  EntityTypeMetaSchema                                        │
│  （实体是什么：身份、生命周期、不变式）                         │
│                                                              │
│  ├── properties: PropertyMetaSchema[]                        │
│  │   （实体有什么属性：类型、语义、供给、存储、溯源）           │
│  │                                                           │
│  ├── relations: RelationMetaSchema[]                         │
│  │   （实体和谁有关系：拓扑、发现机制、同步策略）              │
│  │                                                           │
│  └── rules: RuleMetaSchema[]                                 │
│      （实体受什么规则约束：校验、计算、推理、风险、触发）       │
│                                                              │
│  每个属性独立声明 provenance 粒度 → ProvenanceMetaSchema      │
└─────────────────────────────────────────────────────────────┘
```

引擎加载本体时，各元模型分别投影到不同组件：

| 元模型 | 投影目标 | 驱动什么 |
|--------|---------|---------|
| EntityTypeMetaSchema | Identity Matcher, Lifecycle Manager | 去重、状态转换 |
| PropertyMetaSchema | Scheduler, Extractor, Validator, Indexer, QueryRouter | 采集、校验、存储、查询 |
| RelationMetaSchema | GraphSyncer, GraphQuerier, Planner | 建边、遍历、路径规划 |
| RuleMetaSchema | RuleEngine, Validator, GapDetector, Anomaly Detector | 校验、计算、推理、告警 |
| ProvenanceMetaSchema | ProvenanceTracker, AuditLog | 溯源记录、审计查询 |
| ActionTypeMetaSchema | Agent ToolRegistry, PreconditionChecker | 动作契约、前置校验、效果声明 |
| EventTypeMetaSchema | EventBus, TimelineQuerier, RuleTrigger | 业务事件、状态投影、规则触发 |

### 6.7 能力元模型 (CapabilityTypeMetaSchema)

> Agent 需要知道"我能做什么、在什么条件下能做、做了会产生什么效果、如何验证结果"。CapabilityType 是 Agent 可执行能力的契约声明。

ontology 只定义能力的 Schema（前置条件、参数、效果、验证条件），不执行能力。执行由 DinTalClaw 运行时负责。

```yaml
CapabilityTypeMetaSchema:

  # ─── 基础定义 ───
  id: string                     # [必填] 能力唯一 ID
  name: string                   # [必填] 能力名称（英文 snake_case）
  alias: string                  # [必填] 中文别名（Agent prompt 可读）
  description: text              # [必填] 自然语言描述（注入 Agent 上下文）
  tool_name: string              # [必填] 对应的 DinTalClaw Tool 名称

  # ─── 作用目标 ───
  target_entity: string          # [必填] 作用的实体类型
  target_scope: enum             # [single, batch, filtered] 单个/批量/过滤集

  # ─── 参数声明 ───
  parameters:
    - name: string               # 参数名
      type: string               # 数据类型
      required: bool
      source: enum               # [user_input, entity_property, computed, default, inferred]
      default: any               # source=default 时的默认值
      validation: object         # 复用 PropertyMetaSchema.validation

  # ─── 前置条件（Agent 调用前必须满足）───
  preconditions:
    - rule_id: string            # 引用 RuleMetaSchema.id
      description: string        # 自然语言描述（Agent 可读）

  # ─── 效果声明（执行后会发生什么）───
  effects:
    - effect_type: enum          # [update_property, transition_state,
                                 #  create_entity, emit_event, call_tool]
      target: string             # 目标属性/状态/实体类型/事件类型/工具名
      expression: string         # 效果表达式

  # ─── 验证条件（执行后如何确认成功）───
  verification:
    success_condition: string    # 成功判定表达式
    failure_condition: string    # 失败判定表达式
    method: enum                 # [rule_check, query_check, tool_result, human_review]
    timeout: string              # 验证超时时间（如 30s, 5m）

  # ─── 产出事件 ───
  emits:
    - event_type: string         # 引用 EventTypeMetaSchema.name

  # ─── 权限与审计 ───
  governance:
    required_role: string        # 最低角色要求
    requires_approval: bool      # 是否需要人工审批
    reason_required: bool        # 是否必须提供执行理由
    evidence_required: bool      # 是否必须提供证据
    audit_level: enum            # [none, basic, full]
    creates_mutation: bool       # 是否产生 provenance mutation
```

**CapabilityType 与 Rule 的关系**：
- Rule 定义"什么条件下什么事实成立"（被动判定）
- CapabilityType 定义"Agent 可以主动做什么"（主动行为）
- CapabilityType.preconditions 引用 Rule 作为执行门控
- CapabilityType.verification 定义执行后如何确认结果

**CapabilityType 不做什么**：
- 不包含执行逻辑（那是 DinTalClaw Tool 的事）
- 不调用 LLM（ontology 不持有 LLM）
- 不管理执行状态（那是运行时的事）

### 6.8 事件元模型 (EventTypeMetaSchema)

> 区分"数据变更"（Provenance Mutation）和"世界发生了什么"（Business Event）。Agent 需要事件来理解世界状态的变化和自身认知过程。

事件不只是业务世界发生了什么，还包括 Agent 的认知过程发生了什么。

```yaml
EventTypeMetaSchema:

  # ─── 基础定义 ───
  name: string                   # [必填] 事件类型名（PriceChanged, CampaignStarted）
  alias: string                  # [必填] 中文别名
  description: text              # [必填] 自然语言描述（Agent 可读）
  category: enum                 # [必填] world|data|tool|reasoning|review|learning
    # world     — 业务世界事件（官方降价、门店开业）
    # data      — 数据变化事件（新实体入库、属性更新）
    # tool      — 工具调用事件（Agent 调用了某个 Capability）
    # reasoning — 推理过程事件（Agent 形成假设、做出判断）
    # review    — 人工审核事件（审核通过/拒绝）
    # learning  — 经验沉淀事件（规则修正、模型更新）

  # ─── 时间语义 ───
  temporal:
    occurred_at: string          # [必填] 事件发生时间字段名
    detected_at: string          # 事件被系统感知的时间
    effective_from: string       # 生效起始时间（可选）
    effective_until: string      # 生效截止时间（可选）

  # ─── 关联实体 ───
  related_entities:
    - role: string               # 实体在事件中的角色（subject, target, context）
      entity_type: string        # 实体类型
      cardinality: enum          # [one, many]
      required: bool

  # ─── 事件属性 ───
  properties:
    - name: string
      type: string
      required: bool
      description: string

  # ─── 来源声明 ───
  source:
    discovery_mode: enum         # [explicit, rule_detected, llm_inferred, action_emitted]
    confidence_threshold: float  # llm_inferred 时的最低置信度

  # ─── 状态投影（事件发生后对实体状态的影响）───
  state_projections:
    - target_entity: string      # 受影响的实体类型
      property: string           # 受影响的属性
      expression: string         # 状态变更表达式

  # ─── 触发规则 ───
  triggers:
    - rule_id: string            # 事件触发的规则
    - action_id: string          # 事件触发的动作（可选）

  # ─── 溯源 ───
  provenance: enum               # [full, origin_only, none]
```

**Event 与 Mutation 的区别**：

| | Provenance Mutation | Business Event |
|---|---|---|
| 回答什么 | "这个属性值如何变化" | "业务世界发生了什么" |
| 粒度 | 属性级 | 业务语义级 |
| 示例 | guide_price 从 20w 变为 22w | 官方宣布降价（PriceChanged） |
| 消费者 | ProvenanceTracker、AuditLog | Agent 推理、Timeline、RuleTrigger |
| 可查询 | 通过 provenance 链回溯 | 直接作为一等对象查询 |

**事件存储**（Phase 2 实现）：

```sql
CREATE TABLE business_event (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    event_type      VARCHAR(64) NOT NULL,
    occurred_at     DATETIME NOT NULL,
    detected_at     DATETIME NOT NULL,
    source_mode     ENUM('explicit','rule_detected','llm_inferred','action_emitted'),
    confidence      FLOAT,
    properties      JSON NOT NULL,
    related_entities JSON NOT NULL,
    provenance_id   BIGINT,
    created_at      DATETIME NOT NULL,

    INDEX idx_type_time (event_type, occurred_at),
    INDEX idx_occurred (occurred_at)
);
```

### 6.9 接口元模型 (InterfaceMetaSchema)

> Agent 跨行业泛化的语义锚点。不同行业的同一语义能力（定位、评分、审批），字段名完全不同。Interface 让 Agent 面向稳定语义能力推理，而非记忆每个行业的字段名。

```yaml
InterfaceMetaSchema:

  # ─── 基础定义 ───
  name: string                   # [必填] 接口名（Locatable, RiskScored, Approvable）
  alias: string                  # [必填] 中文别名
  description: text              # [必填] 自然语言描述（Agent 可读）

  # ─── 共享属性声明 ───
  shared_properties:
    - name: string               # 语义属性名（latitude, risk_score, status）
      type: string               # 数据类型
      semantic_role: string      # 语义角色描述
      required: bool

  # ─── 关联能力 ───
  capabilities:
    - capability_id: string      # 实现此接口的实体应支持的能力

# 接口实现声明（在模型包中，每个实体类型声明实现了哪些接口）
InterfaceImplementation:
  entity_type: string            # 实体类型名
  interface: string              # 接口名
  property_bindings:             # 共享属性 → 实体属性的映射
    shared_property: entity_property
```

**示例**：

```yaml
# 接口定义
interfaces:
  Locatable:
    alias: 可定位
    description: 具有地理位置的实体
    shared_properties:
      - { name: latitude, type: float, semantic_role: 纬度, required: true }
      - { name: longitude, type: float, semantic_role: 经度, required: true }

# 实体实现声明
entity_types:
  Dealer:
    implements:
      - interface: Locatable
        property_bindings:
          latitude: geo_lat
          longitude: geo_lng
  Hospital:
    implements:
      - interface: Locatable
        property_bindings:
          latitude: position.lat
          longitude: position.lng
```

Agent 查询"所有 Locatable 实体的位置"时，ontology 自动解析绑定关系，无需 Agent 记忆每个行业的字段名。

### 6.10 假设与验证元模型 (HypothesisMetaSchema)

> Agent 在不确定性中工作的核心模式：我认为 X 成立 → 我用 Y 方式验证 → 结果支持/不支持 → 记录。这是轻量认知闭环，不是重型仿真。

```yaml
HypothesisMetaSchema:

  id: string                     # [必填] 假设 ID
  statement: string              # [必填] 假设陈述（自然语言）
  based_on:                      # 假设依据
    - evidence_type: enum        # [entity_value, provenance, event, rule_result]
      reference_id: string       # 引用的实体/溯源/事件 ID
      confidence: float          # 依据的置信度
  status: enum                   # [draft, testing, verified, rejected, inconclusive]

VerificationMetaSchema:

  id: string                     # [必填] 验证 ID
  hypothesis_id: string          # [必填] 关联的假设
  method: enum                   # [rule_check, query_check, tool_result, human_review]
  capability_id: string          # 使用哪个 Capability 验证（可选）
  expected: string               # 预期结果
  actual: string                 # 实际结果
  result: enum                   # [pass, fail, inconclusive]
  evidence_id: string            # 验证证据（关联 Provenance）
  verified_at: datetime
```

**认知闭环示例**：

```
Agent 观察到：比亚迪汉 guide_price = 25.98w（来源：autohome API）
Agent 假设：该价格可能已过期（距上次采集 > 7d）
Agent 验证：调用 Capability "check_price_freshness"
验证结果：fail（官网当前价格 = 23.98w）
Agent 行动：触发重新采集，产生 Mutation
Agent 学习：记录 ReasoningTrace（category=reasoning）
```

### 6.11 模型提供者元模型 (ModelProviderMetaSchema)

> LLM/Embedding 模型本身是一种"能力资源"。将模型元数据纳入本体管理，使得模型升级时能力边界自动扩展，任务路由从硬编码变为本体驱动。

ontology 只管模型的元数据（是什么、擅长什么、限制是什么），不管怎么调用它。调用协议（API key、endpoint、retry）属于 DinTalClaw 运行时。

```yaml
ModelProviderMetaSchema:

  # ─── 基础定义 ───
  id: string                     # [必填] 模型唯一 ID（如 "claude-opus-4"）
  name: string                   # [必填] 模型名称
  alias: string                  # 中文别名（Agent prompt 可读）
  provider: string               # [必填] 提供商（anthropic, openai, local）
  model_type: enum               # [必填] [llm, embedding, reranker, vision, tts, stt]
  version: string                # 模型版本

  # ─── 能力边界 ───
  capabilities:
    - domain: enum               # [architecture, code_gen, review, extraction,
                                 #  reasoning, summarization, translation, embedding]
      proficiency: enum          # [expert, good, basic] 该领域的熟练度
      description: string        # 能力描述

  # ─── 技术参数 ───
  specs:
    context_window: int          # 上下文窗口（tokens）
    max_output_tokens: int       # 最大输出长度
    supports_vision: bool        # 是否支持图片输入
    supports_tools: bool         # 是否支持 tool use
    supports_streaming: bool     # 是否支持流式输出
    embedding_dimensions: int    # embedding 维度（仅 embedding 类型）
    languages: [string]          # 支持的语言列表

  # ─── 成本与性能 ───
  pricing:
    input_per_1k: float          # 每 1k input tokens 成本（USD）
    output_per_1k: float         # 每 1k output tokens 成本（USD）
    latency_p50_ms: int          # P50 延迟（ms）
    latency_p95_ms: int          # P95 延迟（ms）
    rate_limit_rpm: int          # 每分钟请求限制

  # ─── 路由策略 ───
  routing:
    preferred_for: [string]      # 优先用于哪些任务类型
    fallback_to: string          # 降级模型 ID
    min_confidence: float        # 低于此置信度时升级到更强模型

  # ─── 生命周期 ───
  status: enum                   # [active, preview, deprecated, disabled]
  deprecated_at: datetime        # 废弃时间
  sunset_at: datetime            # 下线时间
  replaced_by: string            # 替代模型 ID
```

**ModelProvider 与模型能力治理的关系**：
- `ModelProviderMetaSchema` 是模型资源目录，描述模型类型、技术规格、成本、路由偏好和粗粒度能力边界。
- `ModelVersion` 登记外部微调/评测平台产出的具体模型版本或 artifact。
- `ModelCapabilityProfile` 描述某个模型版本在本体语义下被证明支持的任务、实体、属性或场景。
- `EvaluationEvidence` 记录支撑能力画像的评测报告、AgentOps trace batch、review sample 或 shadow run。
- `CapabilityInsight` 再把 verified 模型能力画像、本体、数据、Skill/SOP 和证据组织成面向人的业务能力洞察。

**ModelProvider 与 LegacyScenarioPolicyDef 的关系**：
- LegacyScenarioPolicyDef 声明"做什么"（如 refresh_price），ModelProvider 声明"谁来做"（如用 GPT-4o 做 extraction）
- 关系：`LegacyScenarioPolicyDef --requires_model--> ModelProvider`
- 路由逻辑：task 特征 → 匹配 ModelProvider.capabilities.domain → 选择 cost/latency 最优的模型

**ModelProvider 不做什么**：
- 不存储 API key / endpoint（那是运行时配置）
- 不执行模型调用（那是 DinTalClaw 的事）
- 不做模型训练/微调管理
- 不替代 `ModelCapabilityProfile` / `EvaluationEvidence`，不能仅凭 provider metadata 判断业务能力已验证

**模型升级的飞轮效应**：
```
模型升级（context_window 128k→200k）
  → 更新 ModelProvider.specs
    → 原来需要拆分的长文档任务现在可以一次完成
      → LegacyScenarioPolicyDef 的 preconditions 自动放宽
        → Agent 可执行更复杂的任务
```

## 7. 依赖关系与消费方式

### 7.1 依赖方向（单向不可逆）

```
消费方（L1/L2） ──imports──→ dintal-ontology ──imports──→ Go stdlib
                                   ↑
                                   │ (禁止反向依赖)
                                   ✗ ontology 不知道消费方的存在
```

规则：ontology 是纯 library，不感知谁在调用它。任何上层系统（采集引擎、Agent 运行时、管理后台）都可以 import ontology，ontology 不 import 任何上层。

### 7.2 消费方如何使用 ontology

```go
// 消费方的 main.go 中
import (
    "dintal.io/ontology/loader"
    "dintal.io/ontology/projection"
    "dintal.io/ontology/registry"
    "dintal.io/ontology/validation"
    "dintal.io/ontology/conflict"
    "dintal.io/ontology/provenance"
)

func main() {
    // 1. 加载本体
    ont, _ := loader.LoadYAML("model_packs/auto_retail/ontology.yaml")

    // 2. 生成投影
    proj := projection.NewProjector(ont)
    schedView := proj.SchedulerView("VehicleTrim")
    validView := proj.ValidatorView("VehicleTrim")

    // 3. 注入存储实现
    store := mysql.NewRegistryStore(db)
    provStore := mysql.NewProvenanceStore(db)

    // 4. 使用 ontology 能力
    result := validation.ValidateEntity(validView, props)
    resolved := conflict.Resolve("latest_wins", existing, incoming)
    registry.Put(store, entity)
    provenance.Record(provStore, prov)
}
```

### 7.3 Store 接口注入模式

ontology 定义接口，消费方提供实现：

| ontology 接口 | 实现示例 | 存储后端 |
|--------------|---------|---------|
| `RegistryStore` | `mysql.RegistryStore` | MySQL 8 |
| `ProvenanceStore` | `mysql.ProvenanceStore` | MySQL 8 |
| `SourceStore` | `mysql.SourceStore` | MySQL 8 |
| `ObjectStore` | `minio.ObjectStore` | MinIO/OBS |

## 8. 设计原则

### P1: 零框架依赖

ontology 只依赖 Go stdlib + `gopkg.in/yaml.v3`。不引入 ORM、HTTP 框架、消息队列客户端。这确保：
- 可被任何 Go 项目 import
- 编译快、测试快、无 side effect
- DinTalClaw 等运行时也可直接 import ontology

### P2: 接口定义，实现外置

所有 Store 接口在 ontology 内定义，具体实现（MySQL、MinIO）由调用方注入。ontology 的单元测试使用内存 mock，不需要数据库。

### P3: 本体即 Schema，Schema 即契约

YAML 模型包是系统行为的唯一真相来源：
- 采集什么 → sources 声明
- 多久刷新 → freshness 声明
- 怎么校验 → validation 声明
- 存在哪里 → storage 声明
- 冲突怎么办 → conflict_strategy 声明

任何行为变更 = 修改 YAML，不改代码。

### P4: 投影隔离消费者

不同消费者（scheduler, validator, indexer）通过各自的 View 访问本体，互不干扰。新增消费者 = 新增一个 View 类型，不影响已有代码。

### P5: 实体 ID 可确定性计算

`EntityID = hash(entity_type + sorted(identity_fields))`

- 同一实体无论从哪个来源采集，ID 相同
- 无需中心化分配 ID
- 支持分布式去重

## 9. 反模式（禁止）

| 反模式 | 为什么禁止 |
|--------|-----------|
| ontology 引入 `net/http` | 它是 library 不是 service |
| ontology 依赖 DinTalClaw | 打破分层，制造循环 |
| ontology 内写 SQL | Store 接口存在的意义就是隔离 |
| 消费方直接读 OntologyModel | 必须通过 View，否则耦合 |
| 在 ontology 中处理采集上下文 | trace_id/source_id 是上层编排的概念 |
| 把 LLM 调用放进 validation | 校验是确定性的，LLM 属于上层 |

## 10. 与 Palantir OSDK 的对标

| Palantir OSDK | dintal-ontology | 说明 |
|---------------|----------------|------|
| Object Type | EntityTypeDef | 实体类型定义 |
| Property | PropertyDef | 属性定义 + 校验规则 |
| Link Type | (Phase 2) | 实体间关系，FalkorDB 承载 |
| Action | (上层编排) | 意图 → 动作映射 |
| Query | projection.ValidatorView | 查询约束投影 |
| Ontology SDK | `go get dintal.io/ontology` | 编程接入 |
| Object Set | EntityFilter + RegistryStore.Query | 实体集合查询 |

## 11. 实施路径

### 成功标准：一个闭环，不是模块齐全

首期成功不是"包结构完整"，而是以下闭环跑通：

```
一个模型包（auto_retail）
→ 加载成功（loader 解析 YAML）
→ 投影生成（SchedulerView + ValidatorView）
→ 校验一个实体（ValidationResult.Passed = true）
→ 计算 stable EntityID
→ 写入 RegistryStore（memory mock 或 MySQL）
→ 写入 Provenance（origin + derivation）
→ 冲突时产生 Mutation（latest_wins 策略）
→ 查询时按 quality_state 过滤
→ Agent 能通过 ObjectSet 读取投影结果
```

验证方式：一个端到端集成测试跑通整个链路。

### 周计划

```
Week 1: schema/ + loader/ + modelpack/
        → 能加载 YAML，能通过 go test 校验

Week 2: projection/ + validation/ + conflict/
        → 能投影视图，能校验实体，能仲裁冲突

Week 3: registry/ + provenance/ + quality/ + source/
        → 接口定义完整，内存 mock 测试通过

Week 4: 消费方集成
        → 消费方 import ontology，注入 MySQL 实现，端到端闭环跑通
```

ontology 先于消费方编码，因为消费方依赖 ontology。

## 11.5 动态性：运行时本体演化

### 问题陈述

dintal-ontology 是静态 Go 库，模型包编译期加载。但现实世界要求：
- 采集到的数据冲破现有 Schema 边界（如新车型售价超出 validation.max）
- Agent 在运行中发现本体规则过时，需提议修改
- 模型包迭代后，已有实体需平滑迁移到新版本
- 多 Agent 实例滚动更新期间，新旧 Schema 共存

### 设计原则

**本体是 Agent 当前对世界的"暂定信仰"，不是永恒法则。**

但"可变"不等于"无序"。通过 Plasticity（可塑性）分级，区分：
- `rigid` — 法规/安全约束，Agent 无权挑战（如 VIN 格式）
- `firm` — 业务规则，需人工审批方可变更（默认值）
- `elastic` — 经验性阈值，Agent 可提议并自动生效（如价格范围）

### 架构方案：runtime.Kernel

```
┌─────────────────────────────────────────┐
│            DinTalClaw 进程                │
│                                          │
│  ┌──────────────────────────────────┐   │
│  │         runtime.Kernel            │   │
│  │  ┌────────────────────────────┐  │   │
│  │  │  atomic.Pointer[Snapshot]  │  │   │
│  │  │  ├── OntologyModel v2.1   │  │   │
│  │  │  ├── Projector            │  │   │
│  │  │  └── LoadedAt             │  │   │
│  │  └────────────────────────────┘  │   │
│  │                                    │  │
│  │  Reload(path) → 原子替换快照      │  │
│  │  Apply(model) → Agent 演化后写入  │  │
│  │  OnReload(hook) → 通知消费方      │  │
│  │  History() → 版本演化轨迹        │  │
│  └──────────────────────────────────┘   │
│                                          │
│  ┌──────────────────────────────────┐   │
│  │         runtime.Evolver           │   │
│  │  Evaluate(req) → 检查 Plasticity │   │
│  │  ApplyApproved(result) → 热生效  │   │
│  └──────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

### 热加载机制

1. **调用方驱动**：宿主进程（DinTalClaw）决定何时触发 reload（文件变更、API 指令、定时轮询）
2. **原子快照替换**：`atomic.Pointer[Snapshot]` 保证读操作无锁、写操作原子
3. **旧快照安全**：已持有旧 Snapshot 引用的 goroutine 不受影响，自然 GC
4. **回调通知**：消费方通过 `OnReload` 注册 hook，收到新旧快照对比

### Schema 演化协议

Agent 通过 `EvolutionRequest` 提议本体变更：

```go
EvolutionRequest{
    EntityType: "car_model",
    Field:      "price",
    Reason:     "仰望U9售价168万，当前max=50万不合理",
    Evidence:   []string{"https://..."},
    Proposed:   ProposedChange{Type: ChangeValidationRange, NewValue: ...},
}
```

Evolver 根据字段的 Plasticity 自动裁决：
- `elastic` → 自动批准，立即 Apply 新模型
- `firm` → 返回 Pending，等待人工审批
- `rigid` → 直接拒绝

### 版本兼容

Entity 已内建 `SchemaVersion` 字段。当 Kernel 加载新版本后：
- 新写入实体携带新版本号
- 旧实体查询时按其 SchemaVersion 匹配历史规则
- 消费方可注册 migration hook 处理跨版本转换

## 11.6 意图识别向量化（Semantic MatchIndex）

### 问题陈述

L1 规则匹配依赖本体中的 alias/keyword 精确命中，覆盖率约 60-70%。剩余 30-40% 的口语化、错别字、缩写表达需要语义级匹配。传统方案是全部交给 LLM（L3），但延迟高（1-3s）、成本线性增长。

### 设计决策

在 L1（规则）和 L3（LLM）之间引入 L2 语义匹配层：**本体定义预计算 embedding 向量，运行时做内存向量检索。** 本质是一条 RAG 管线上的两个出口——检索后置信度高直接出，置信度低才调 LLM。

### 向量化范围

| 本体类型 | 是否向量化 | embedding 输入文本 | 理由 |
|---------|:-:|------|------|
| EntityType（§6.1） | ✅ | name + alias + natural_language_definition | 用户表达最发散，核心匹配目标 |
| Property（§6.2） | ✅ | display.label + name + 语义描述 | "给多少钱"→"薪资范围" |
| Relation（§6.3） | ✅ | type + alias + natural_language_definition | "谁带的他"→"汇报关系" |
| Rule（§6.4） | ❌ | — | 内部逻辑，用户不直接引用 |
| Capability（§6.7） | ❌ | — | 系统能力声明，非查询目标 |
| Event（§6.8） | ❌ | — | 系统事件，非用户意图目标 |

### 存储方案

向量是本体的**派生属性**，不是独立资源。存在本体表中，随本体生命周期管理：

```sql
-- 本体表增加 embedding 列
ALTER TABLE ontology_entity_types ADD COLUMN embedding_vec BLOB;
ALTER TABLE ontology_properties  ADD COLUMN embedding_vec BLOB;
ALTER TABLE ontology_relations   ADD COLUMN embedding_vec BLOB;
```

不使用独立向量数据库（Milvus/RAGFlow）。原因：
- 数据量极小（几百到几千条），内存矩阵乘法 < 1ms
- 与本体生命周期完全一致，无需独立运维
- RAGFlow 留给实例数据（文档 chunk 检索）

### 热加载机制

向量刷新复用 §11.5 的 `runtime.Kernel` 热加载通道：

```
本体变更（新增/修改实体、属性、关系）
    │
    ▼ OnReload hook
    │
    ├─ 1. 对变更条目调用 embedding 服务（DinTalClaw 框架提供，非 ontology 直接调用）
    ├─ 2. 写回 ontology 表的 embedding_vec 列
    └─ 3. 原子替换内存中的向量矩阵（同 Snapshot 机制）
```

约束：
- **ontology 模块不持有 embedding 模型/SDK**（遵循 §LLM 归属原则）
- embedding 计算由 DinTalClaw 框架通过回调注入
- ontology 只负责存储和加载 `[]float32`

### 运行时匹配流程

```
┌─────────────────────────────────────────────────────────┐
│ 内存中的 SemanticMatchIndex                              │
│                                                          │
│  entity_vecs:   float32[N][dim]   // N = 实体类型数       │
│  property_vecs: map[entity_type_id → float32[M][dim]]   │
│  relation_vecs: float32[R][dim]   // R = 关系类型数       │
│                                                          │
│  Match(query_vec []float32) → []MatchResult:            │
│    1. entity_scores = entity_vecs @ query_vec           │
│    2. top entity = argmax(entity_scores)                │
│    3. if score > threshold_high → 直接出（不调 LLM）     │
│    4. if score > threshold_low  → 在该 entity 下匹配属性 │
│    5. if score < threshold_low  → 交给 L3 LLM 兜底      │
└─────────────────────────────────────────────────────────┘
```

### 运行时优化：减少 embedding 调用的飞轮

目标：让更多 query 在 L1 规则层直接命中，减少 L2 embedding 计算和 L3 LLM 调用。

```
┌─────────────────────────────────────────────────────────┐
│ 飞轮闭环                                                 │
│                                                          │
│  L3 LLM 产出标注对: ("萝卜坑", entity=招聘需求)           │
│       │                                                  │
│       ▼ 标注对积累                                       │
│       │                                                  │
│       ├─ 高频标注 → 自动/人工审核 → 写入 alias 表         │
│       │    → 下次 L1 规则直接命中，不再走 L2/L3           │
│       │                                                  │
│       ├─ 中频标注 → 微调 embedding 模型（定期批量）        │
│       │    → L2 匹配精度提升，更多 query 在 L2 出口解决   │
│       │                                                  │
│       └─ 低频/长尾 → 保留 L3 兜底                        │
│                                                          │
│  效果指标：                                               │
│    L1 命中率 ↑ → embedding 调用次数 ↓ → LLM 调用次数 ↓   │
│    目标：L1 覆盖 80%+，L2 覆盖 15%，L3 < 5%             │
└─────────────────────────────────────────────────────────┘
```

优化手段：

| 手段 | 触发条件 | 效果 |
|------|---------|------|
| 别名反哺 | L3 标注对累计 > 阈值且人工确认 | L1 覆盖率提升 |
| embedding 缓存 | 相同 query 重复出现 | 跳过 embedding 计算 |
| 结果缓存 | (query_hash, intent) 对 TTL 缓存 | 跳过整个 L2 匹配 |
| 模型微调 | 标注对积累 > 1000 条 | L2 精度提升，阈值可调高 |

## 12. 数据模型（ER）

> 每张表必须声明：实现了哪个元模型、和谁有关系、为什么独立存在。
> 参见约束文档：`principle-model-traceability.md`

### 12.1 实体关系总览

```
┌──────────────┐     ┌──────────────┐     ┌───────────────────┐
│ schema_version│     │  model_pack  │     │  source_registry  │
│   (L0)       │     │   (L0)       │     │     (L1)          │
└──────┬───────┘     └──────────────┘     └────────┬──────────┘
       │ 1:N (逻辑)                                │ 1:N
       ▼                                           ▼
┌──────────────────────────────────────────────────────────────┐
│                         entity (L1)                            │
└───┬──────────────────┬───────────────────┬───────────────────┘
    │ 1:N              │ 1:N               │ 1:N
    ▼                  ▼                   ▼
┌────────────┐  ┌────────────────┐  ┌──────────────────┐
│entity_     │  │entity_         │  │entity_relation   │
│provenance  │  │provenance      │  │    (L1)          │
│  (L1)      │  │  (L1)          │  └──────────────────┘
└─────┬──────┘  └────────────────┘
      │ 1:N
      ▼
┌────────────────┐
│provenance_     │
│mutation (L1)   │
└────────────────┘
```

### 12.2 元模型 → 物理表映射

一个元模型不一定对应一张表。拆表的唯一理由是**生命周期不同**或**读写频率差异极大**。

| 元模型（§6） | 物理表 | 为什么这样映射 |
|-------------|--------|--------------|
| EntityTypeMetaSchema（§6.1） | `entity` | 1:1 — 元模型定义实体结构，物理表存实例 |
| PropertyMetaSchema.source（§6.2） | `source_registry` | 属性声明"数据从哪来"，物理表存运行时来源配置 |
| RelationMetaSchema（§6.3） | `entity_relation` | 1:1 — 元模型定义关系类型，物理表存关系实例 |
| ProvenanceMetaSchema.origin + derivation（§6.5） | `entity_provenance` | 溯源**拆出** entity 的原因：append-only 不可删，而 entity 可软删；一个 entity 多条溯源（多源 + 属性级） |
| ProvenanceMetaSchema.mutations（§6.5） | `provenance_mutation` | 变更事件流**拆出** provenance 的原因：一条 provenance 可有 0~N 条 mutation，合并会导致 JSON 无限膨胀 |
| EntityTypeMetaSchema 版本演进 | `schema_version` | 记录本体定义如何演进（L0 层，跨层不建 FK） |
| 模型包管理（§3） | `model_pack` | 模型包安装/卸载的注册表 |
| ModelProviderMetaSchema（§6.11） | `model_provider` | LLM/Embedding 模型元数据，能力边界与路由策略 |

> **阅读指引**：下方每张表的模型卡片第一行"实现元模型"指向上表对应关系。如果你在问"这张表为什么存在"，答案在这张映射表的第三列。

### 12.3 各表模型卡片

#### entity

| 维度 | 说明 |
|------|------|
| 实现元模型 | EntityTypeMetaSchema（§6.1）的实例化存储 |
| 存储分层 | L1（实体实例层） |
| 关系 | entity.source_id → source_registry.id (N:1)；被 entity_provenance、provenance_mutation、entity_relation 引用 |
| 写入方 | Indexer（上层编排，通过 ontology RegistryStore 接口） |
| 读取方 | QueryRouter、Review API、ProvenanceTracker |

```sql
CREATE TABLE entity (
    id              VARCHAR(64) PRIMARY KEY,  -- MD5(entity_type + identity_fields)
    entity_type     VARCHAR(64) NOT NULL,
    tenant_id       VARCHAR(64) NOT NULL,
    source_id       VARCHAR(64),              -- FK → source_registry.id
    identity_fields JSON NOT NULL,
    props           JSON NOT NULL,
    content_hash    VARCHAR(64) NOT NULL,     -- SHA256(props)
    seq             BIGINT NOT NULL DEFAULT 0,-- 乐观锁 + 版本号
    quality_state   ENUM('unverified','verified','rejected','conflict') DEFAULT 'unverified',
    sync_state      ENUM('pending','synced','stale') DEFAULT 'pending',
    business_state  VARCHAR(32),              -- 行业自定义（由本体 lifecycle 声明）
    schema_version  VARCHAR(20) NOT NULL,     -- 写入时的本体版本
    graph_node_id   VARCHAR(64),             -- GraphStore 节点 ID (Phase 2)
    rag_refs        JSON,                     -- RAGFlow 文档引用 (Phase 2)
    oss_refs        JSON,                     -- OBS 文件引用
    fetched_at      DATETIME,                 -- 最近采集时间
    expires_at      DATETIME,                 -- 过期时间（由 freshness 计算）
    created_at      DATETIME NOT NULL,
    updated_at      DATETIME NOT NULL,

    INDEX idx_type_tenant (entity_type, tenant_id),
    INDEX idx_type_quality (entity_type, quality_state),
    INDEX idx_content_hash (content_hash),
    INDEX idx_schema_ver (schema_version),
    INDEX idx_source (source_id),
    INDEX idx_expires (expires_at)
);
```

#### source_registry

| 维度 | 说明 |
|------|------|
| 实现元模型 | PropertyMetaSchema.source（§6.2）的运行时实例 |
| 存储分层 | L1（实体实例层）— 来源是运行时配置，不是本体定义 |
| 关系 | 被 entity.source_id 引用 (1:N)；被 entity_provenance.origin.source_id 引用 |
| 写入方 | Source API（上层编排） |
| 读取方 | Scheduler（读取采集配置）、Indexer（写入时关联）、ProvenanceTracker |

```sql
CREATE TABLE source_registry (
    id              VARCHAR(64) PRIMARY KEY,
    name            VARCHAR(128) NOT NULL,
    url             VARCHAR(512),
    source_type     ENUM('web_static','api','dynamic','social','video','doc') NOT NULL,
    trust_level     ENUM('official','industry','ugc') NOT NULL,
    freshness_class ENUM('1h','6h','24h','7d','30d') NOT NULL,
    connector_type  VARCHAR(32) NOT NULL,     -- api_extract|playwright_extract|...
    target_entity   VARCHAR(64) NOT NULL,     -- 采集目标实体类型
    site_config     JSON,                     -- 连接器配置（URL模板、认证等）
    rules_override  JSON,                     -- 来源级规则覆盖
    health_state    ENUM('healthy','degraded','down') DEFAULT 'healthy',
    fail_count      INT DEFAULT 0,
    state           ENUM('active','paused','disabled') DEFAULT 'active',
    created_at      DATETIME NOT NULL,
    updated_at      DATETIME NOT NULL,

    INDEX idx_type_state (source_type, state),
    INDEX idx_target (target_entity)
);
```

#### entity_provenance

| 维度 | 说明 |
|------|------|
| 实现元模型 | ProvenanceMetaSchema.origin + derivation（§6.5） |
| 存储分层 | L1（实体实例层） |
| 关系 | entity_provenance.entity_id → entity.id (N:1)；origin.source_id → source_registry.id (N:1)；被 provenance_mutation.provenance_id 引用 (1:N) |
| 孤岛理由 | 不是孤岛——有明确 FK。独立于 entity 表的原因：生命周期不同（provenance append-only 不可删，entity 可软删）；一个 entity 可有多条 provenance（多源融合 + 属性级） |
| 写入方 | Indexer（采集入库时同事务写入） |
| 读取方 | ProvenanceTracker、AuditLog、Review API |
| 引入影响 | Indexer 写入从单表变为双表事务（entity + entity_provenance 同事务） |

```sql
CREATE TABLE entity_provenance (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    entity_id       VARCHAR(64) NOT NULL,     -- FK → entity.id
    property_name   VARCHAR(128),             -- NULL = 实体级; 非空 = 属性级
    origin          JSON NOT NULL,
    derivation      JSON NOT NULL,
    created_at      DATETIME NOT NULL,

    INDEX idx_entity (entity_id),
    INDEX idx_entity_prop (entity_id, property_name),
    INDEX idx_source (origin->>'$.source_id')
);
```

#### provenance_mutation

| 维度 | 说明 |
|------|------|
| 实现元模型 | ProvenanceMetaSchema.mutations（§6.5） |
| 存储分层 | L1（实体实例层） |
| 关系 | provenance_mutation.provenance_id → entity_provenance.id (N:1) |
| 孤岛理由 | 不是孤岛——通过 provenance_id 关联。独立于 entity_provenance 的原因：一条 provenance 可有 0~N 条 mutation（append-only 事件流），合并会导致 JSON 无限膨胀 |
| 写入方 | Indexer（冲突仲裁时）、Review API（人工审核时）、Restore 操作 |
| 读取方 | ProvenanceTracker.ListMutations、AuditLog、还原操作 |
| 引入影响 | entity 每次 UPDATE 如果触发冲突或审核，需额外写入 mutation（非同事务，允许最终一致） |

```sql
CREATE TABLE provenance_mutation (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    provenance_id   BIGINT NOT NULL,          -- FK → entity_provenance.id
    mutation_type   ENUM('conflict_override','manual_review',
                        're_extraction','inference','correction','restore') NOT NULL,
    actor           VARCHAR(128) NOT NULL,    -- system:{strategy} | user:{user_id}
    previous_value  JSON,
    new_value       JSON,
    reason          TEXT,
    evidence        TEXT,                     -- 审核依据截图路径
    mutated_at      DATETIME NOT NULL,

    INDEX idx_provenance (provenance_id),
    INDEX idx_actor (actor),
    INDEX idx_time (mutated_at)
);
```

#### entity_relation

| 维度 | 说明 |
|------|------|
| 实现元模型 | RelationMetaSchema（§6.3）的实例化存储 |
| 存储分层 | L1（实体实例层）— 同时同步到 GraphStore 作为边 |
| 关系 | from_entity_id → entity.id (N:1)；to_entity_id → entity.id (N:1) |
| 写入方 | GraphSyncer（上层编排，关系发现后写入） |
| 读取方 | GraphQuerier、QueryRouter（关系类查询） |
| 引入影响 | 关系写入独立于 entity 写入事务（最终一致），因为关系发现可能滞后于实体入库 |

```sql
CREATE TABLE entity_relation (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    from_entity_id  VARCHAR(64) NOT NULL,     -- FK → entity.id
    relation_type   VARCHAR(64) NOT NULL,     -- has_sku|competes_with|eligible_for
    to_entity_id    VARCHAR(64) NOT NULL,     -- FK → entity.id
    properties      JSON,                     -- 关系属性（overlap_score 等）
    discovery_mode  ENUM('explicit','rule_based','llm_inferred') NOT NULL,
    confidence      FLOAT,                    -- llm_inferred 时的置信度
    created_at      DATETIME NOT NULL,

    INDEX idx_from (from_entity_id, relation_type),
    INDEX idx_to (to_entity_id, relation_type),
    UNIQUE idx_unique_rel (from_entity_id, relation_type, to_entity_id)
);
```

#### schema_version

| 维度 | 说明 |
|------|------|
| 实现元模型 | EntityTypeMetaSchema 的版本演进记录（§6.1 整体的版本管理） |
| 存储分层 | L0（本体定义层）— 记录"世界的定义如何演进"，不是实例 |
| 关系 | 与 entity.schema_version 逻辑关联（非物理 FK） |
| 孤岛理由 | **跨层不建 FK**。schema_version 属于 L0（平台管理员维护，极低频写入），entity 属于 L1（采集引擎高频写入）。物理 FK 会导致 L0 表变更时锁定 L1 写入。逻辑关联通过 entity.schema_version VARCHAR 字段实现，查询时 JOIN 即可 |
| 写入方 | OntologyLoader（本体加载时记录当前版本） |
| 读取方 | CompatCheck（schema 升级后找出需要重新校验的实体） |

```sql
CREATE TABLE schema_version (
    version         VARCHAR(20) PRIMARY KEY,  -- 语义化版本 "2.1.0"
    domain          VARCHAR(64) NOT NULL,
    ontology_hash   VARCHAR(64) NOT NULL,     -- YAML 文件 SHA256
    compatible_from VARCHAR(20),              -- 向后兼容的最低版本
    loaded_at       DATETIME NOT NULL,
    changes_summary JSON                      -- 本次变更摘要
);
```

#### model_pack（设计决策：纯文件系统 + 注册表）

| 维度 | 说明 |
|------|------|
| 实现元模型 | 模型包管理（§3 modelpack/ 包） |
| 存储分层 | L0（本体定义层） |
| 关系 | model_pack.id 被 source_registry.target_entity 间接引用（来源声明采集哪个模型包的实体） |
| 写入方 | ModelPack installer（安装/卸载模型包时） |
| 读取方 | OntologyLoader（启动时枚举已安装模型包） |

```sql
CREATE TABLE model_pack (
    id              VARCHAR(64) PRIMARY KEY,
    name            VARCHAR(128) NOT NULL,
    domain          VARCHAR(64) NOT NULL,     -- auto_retail|pharma|...
    version         VARCHAR(20) NOT NULL,
    status          ENUM('installed','disabled') DEFAULT 'installed',
    installed_at    DATETIME NOT NULL,

    INDEX idx_domain (domain)
);
```

### 12.4 表关系总览

```
source_registry   1 ──── N  entity              一个来源采集多个实体
source_registry   1 ──── N  entity_provenance   一个来源产出多条溯源（通过 origin.source_id）
entity            1 ──── N  entity_provenance   一个实体可有多条溯源（多源 + 属性级）
entity_provenance 1 ──── N  provenance_mutation 一条溯源可有多次变更
entity            1 ──── N  entity_relation     一个实体可有多条出边
entity            N ──── 1  entity_relation     一个实体可有多条入边
schema_version    1 ──── N  entity              逻辑关联（非物理 FK，跨层隔离）
model_pack        1 ──── N  source_registry     一个模型包声明多个来源（通过 target_entity）
```

### 12.5 版本策略

**实体实例版本 — Seq + Mutation 链**

```sql
-- 写入时乐观锁（CAS）
UPDATE entity SET props=?, content_hash=?, seq=seq+1, updated_at=NOW()
WHERE id=? AND seq=?;
-- affected_rows=0 → 并发冲突，进入 merge 流程
```

**还原操作 — 通过 provenance 链回溯**

```sql
-- 找到目标时刻的属性值（通过 provenance_mutation）
SELECT new_value FROM provenance_mutation
WHERE provenance_id IN (SELECT id FROM entity_provenance WHERE entity_id=?)
ORDER BY mutated_at DESC;
-- 还原后写入新 mutation(type='restore')，entity.seq+1
```

**本体 Schema 版本 — 语义化版本 + 兼容性检查**

```sql
-- Schema 升级后，找出需要重新校验的实体
SELECT id FROM entity
WHERE schema_version < '2.1.0' AND quality_state != 'rejected';
```

### 12.6 协同与还原机制

**还原（Restore）**：不删除历史，追加 type=restore 的 mutation

```
溯源链示例（属性级：guide_price）:
  provenance_id=7, entity_id=xxx, property_name='guide_price'
    mutation#1  conflict_override  {20万 → 22万}   actor=system:latest_wins
    mutation#2  manual_review      {22万 → 999万}  actor=user:reviewer_01
    mutation#3  restore            {999万 → 22万}  actor=user:admin (回滚到 mutation#1 后)
```

**协同合并（Multi-Actor Merge）**：

```
1. 检查 entity.seq（乐观锁 CAS）
   匹配 → 无并发，直接写入
   不匹配 → 进入合并流程

2. 字段级 diff
   incoming 只改了 price, existing 只改了 brand → auto merge
   同一字段被两个 Actor 改了 → 按 ActorPriority 决定

3. 无法自动解决 → quality_state='conflict', 等待人工裁决
   产出 provenance_mutation(type='conflict_override', reason='...')
```

**Actor 优先级（在本体 YAML 中声明）**：

```yaml
conflict_strategy: field_merge
actor_priority:
  - manual_review    # 人工修正最高
  - verified_source  # 已验证来源
  - crawler          # 自动采集最低
```

### 12.7 状态机

```
quality_state:
  ┌──────────┐    verify     ┌──────────┐
  │unverified├──────────────►│ verified │
  └────┬─────┘               └────┬─────┘
       │                          │
       │ reject                   │ invalidate
       ▼                          ▼
  ┌──────────┐               ┌──────────┐
  │ rejected │               │unverified│
  └──────────┘               └──────────┘
       
  任意状态 ──conflict──► ┌──────────┐
                         │ conflict │ (等待人工裁决)
                         └──────────┘

sync_state:
  pending ──写入成功──► synced ──schema升级/来源更新──► stale
    ▲                                                    │
    └────────────────── 重新采集 ◄───────────────────────┘

business_state（行业自定义，示例：汽车）:
  pre_sale ──上市──► on_sale ──停产──► discontinued
```

## 13. 权限模型（Phase 2 — 设计先行）

> 实现计划在 Phase 2，但接口和元模型现在定义，确保 Phase 1 的数据结构不需要破坏性变更。

### 13.1 设计哲学

**权限即投影（Permission-as-Projection）**：权限不是独立的"鉴权服务"，而是本体投影的一个维度。就像 SchedulerView 裁剪出调度需要的信息，PermissionView 裁剪出某个 Actor 可见的实体和属性。

**声明式、本体驱动**：权限规则声明在 YAML 模型包中，与业务规则同源管理。新增角色 = 修改 YAML，不改代码。

**嵌入式执行**：权限校验在进程内完成（函数调用），不引入外部鉴权服务。与 §0 的"嵌入式架构"哲学一致。

### 13.2 核心概念

```
┌─────────────────────────────────────────────────────────┐
│  Actor（谁）                                              │
│  ├── identity: tenant_id + role + actor_id              │
│  └── 示例: tenant:acme / role:agent / id:claw-01       │
├─────────────────────────────────────────────────────────┤
│  Scope（能看什么）                                        │
│  ├── entity_types: [VehicleTrim, Dealer]                │
│  ├── properties: { VehicleTrim: [brand, price, *] }     │
│  └── quality_states: [verified]  (只看已审核数据)        │
├─────────────────────────────────────────────────────────┤
│  Operations（能做什么）                                    │
│  └── read | write | delete | review | admin             │
└─────────────────────────────────────────────────────────┘
```

### 13.3 权限元模型 (PermissionMetaSchema)

```yaml
# model_packs/auto_retail/permissions.yaml
version: "1.0"
domain: auto_retail

roles:
  agent:
    description: AI Agent（DinTalClaw 运行时）
    operations: [read]
    scope:
      entity_types: ["*"]
      quality_filter: [verified]
      property_visibility: [public, agent_only]
    constraints:
      max_query_size: 100
      rate_limit: 1000/min

  crawler:
    description: 采集引擎（harvest）
    operations: [read, write]
    scope:
      entity_types: ["*"]
      quality_filter: ["*"]
      property_visibility: [public, internal, agent_only]
    constraints:
      write_requires_provenance: true

  reviewer:
    description: 人工审核员
    operations: [read, write, review]
    scope:
      entity_types: ["*"]
      quality_filter: ["*"]
      property_visibility: ["*"]
    constraints:
      review_creates_mutation: true

  admin:
    description: 平台管理员
    operations: [read, write, delete, review, admin]
    scope:
      entity_types: ["*"]
      quality_filter: ["*"]
      property_visibility: ["*"]

# 租户级覆盖（可选）
tenant_overrides:
  acme_corp:
    agent:
      scope:
        entity_types: [VehicleTrim]  # 只能看车型，不能看 Dealer
```

### 13.4 接口设计

```go
// permission/types.go

type Actor struct {
    TenantID string
    Role     string   // agent|crawler|reviewer|admin
    ActorID  string   // 具体身份标识
}

type Permission struct {
    Operations         []Operation
    AllowedEntityTypes []string          // "*" = all
    QualityFilter      []string          // 只能看哪些 quality_state
    PropertyVisibility []string          // public|internal|agent_only
    Constraints        map[string]any    // 扩展约束
}

type Operation string
const (
    OpRead   Operation = "read"
    OpWrite  Operation = "write"
    OpDelete Operation = "delete"
    OpReview Operation = "review"
    OpAdmin  Operation = "admin"
)
```

```go
// permission/guard.go

// Guard 是权限校验的核心接口
type Guard interface {
    // Check 校验 Actor 是否有权对目标执行操作
    Check(ctx context.Context, actor *Actor, op Operation, target Target) error

    // Filter 对查询结果做属性级裁剪（不可见属性置空）
    Filter(ctx context.Context, actor *Actor, entities []*registry.Entity) []*registry.Entity

    // Scope 返回 Actor 的完整权限描述（用于投影生成）
    Scope(ctx context.Context, actor *Actor) (*Permission, error)
}

// Target 描述操作目标
type Target struct {
    EntityType string
    EntityID   string   // 空 = 类型级操作（如 Query）
    Properties []string // 空 = 实体级操作
}
```

### 13.5 执行模型：Guard 嵌入 Registry

```go
// 消费方注入示例（Phase 2 启用后）
func main() {
    store := mysql.NewRegistryStore(db)
    guard := permission.NewYAMLGuard("model_packs/auto_retail/permissions.yaml")

    // GuardedRegistry 包装原始 Store，透明拦截
    guarded := permission.NewGuardedRegistry(store, guard)

    // 上层代码无感知，接口不变
    entity, err := guarded.Get(ctx, id)  // 内部自动校验 + 属性裁剪
}
```

```
调用链路（Phase 2）:

Agent 调用 Registry.Query(ctx, filter)
    │
    ├── 1. Guard.Check(actor, OpRead, target)     → 拒绝则返回 ErrForbidden
    ├── 2. Store.Query(ctx, filter)               → 原始查询
    └── 3. Guard.Filter(actor, results)           → 属性级裁剪后返回
```

### 13.6 与现有设计的衔接点

| 现有机制 | Phase 2 权限如何衔接 |
|---------|-------------------|
| `entity.tenant_id` | Guard 强制 Actor.TenantID == entity.tenant_id，硬隔离 |
| `PropertyMetaSchema.display.visibility` | 作为权限声明的数据源，Guard 读取本体中的 visibility 声明 |
| `quality_state` | Guard 按角色过滤可见状态（agent 只看 verified） |
| `RegistryStore` interface | GuardedRegistry 装饰器包装，上层零改动 |
| `ProvenanceTracker` | crawler 写入时 Guard 校验 write_requires_provenance |
| `Projection` | 新增 PermissionView，与 SchedulerView 同级 |

### 13.7 Phase 1 预埋

Phase 1 不实现权限逻辑，但预埋以下设计确保 Phase 2 无破坏性变更：

1. **Context 传递 Actor**：所有 Store 接口方法已有 `ctx context.Context`，Phase 2 通过 `ctx` 传递 Actor 信息
2. **tenant_id 必填**：entity 表已有 tenant_id 字段且 NOT NULL
3. **visibility 已声明**：PropertyMetaSchema 已有 `display.visibility` 字段
4. **Store 是接口**：GuardedRegistry 装饰器可透明包装，不改接口签名

### 13.8 反模式（权限相关）

| 反模式 | 为什么禁止 |
|--------|-----------|
| 在 ontology 内引入 JWT/OAuth | 认证是上层运行时的事，ontology 只做授权判定 |
| 权限硬编码在 Go 代码中 | 必须声明在 YAML，与本体同源 |
| 跨租户查询 | tenant_id 是硬隔离边界，无 super-tenant 概念 |
| Guard 调用外部服务 | 嵌入式架构，权限判定必须进程内完成 |
| 绕过 GuardedRegistry 直接访问 Store | Phase 2 后消费方只能拿到 Guarded 实例 |
