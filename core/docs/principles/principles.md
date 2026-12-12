# dintal-harvest 架构原则

> 本文档定义 dintal-harvest 的核心架构约束，所有设计和编码决策必须遵循。

## 定位

dintal-harvest 是 DinTalClaw 平台的**意图编排与采集推理引擎**。它依赖 DinTalClaw 运行时，并依赖 dintal-ontology 作为知识访问层。

## 核心约束总纲

除本文 P1-P12 外，Harvest 设计和代码生成还必须遵循以下强约束文档：

| 约束 | 级别 | 作用 |
|------|------|------|
| [AI-native 原生设计原则](principle-ai-native-design.md) | P0 / MUST | 全新 AI-native 设计、面向 OPC 一人公司原生智能；智能推理是一等公民与基线、确定性逻辑是可结晶子集；命名按 AI-native 角色、借词不借包袱、忘记 Palantir 等历史包袱（与其他原则冲突时本原则优先） |
| [数据模型可追溯性原则](principle-model-traceability.md) | MUST | 新增任何表/集合/节点必须说明元模型、关系、分层、孤岛理由和影响 |
| [知识运行学习飞轮原则](principle-knowledge-learning-flywheel.md) | MUST | 新增能力必须服务“运行信号 → 能力缺口 → 本体调整/模型提升 → 业务验证”闭环 |
| [本体属性边界原则](principle-property-boundary.md) | MUST | 新增属性必须过六问决策树，区分进本体语义层 vs 走桥链接到原始数据源 |
| [属性来历声明原则](principle-property-resolution.md) | MUST | 被撰写的知识单元（事实载体 property + 事理载体 rule）都携带来历轴 `supply`(declared/sourced/derived/relational/stateful/none；rule 侧 declared/expert/learned/sourced)，来历的本质是变更权威；descriptor 持指针不内联；semantic_kind 退役、引擎行为由 supply×shape×type 派生；本体声明、引擎执行、值不入本体 |
| [事实与事理边界原则](principle-fact-vs-reasoning.md) | MUST | 本体存事理（规则），事实库存事实（值），推理机读两者止于触发；先判事实/事理再谈承载 |

## 系统分层

```
                    ┌─────────────────────┐
                    │     DinTalClaw      │  Layer 2: 运行时
                    │  (LLM/Tool/Skill/UI)│
                    └──────────┬──────────┘
                               │ imports
              ┌────────────────┼────────────────┐
              │                │                │
    ┌─────────▼──────┐  ┌─────▼──────┐  ┌──────▼───────┐
    │ dintal-harvest  │  │ RnDMaster  │  │ 未来 Master   │  Layer 1: 应用
    │ (采集编排/推理) │  │ (研发管理) │  │              │
    └────────┬────────┘  └─────┬──────┘  └──────┬───────┘
             │                 │                 │
             └─────────────────┼─────────────────┘
                               │ imports
                    ┌──────────▼──────────┐
                    │   dintal-ontology   │  Layer 0: 知识平台
                    │  (本体/实体/溯源)   │
                    └─────────────────────┘
```

| 层 | 模块 | 类比 Palantir | 职责 |
|---|---|---|---|
| Layer 0 | dintal-ontology | OSDK | 本体定义、类型化知识访问、数据治理 |
| Layer 1 | dintal-harvest | AIP | 意图编排、推理、采集行动 |
| Layer 2 | DinTalClaw | Foundry Runtime | LLM、工具调度、UI、消息通道 |

## 模块拆分：dintal-ontology vs dintal-harvest

### dintal-ontology（知识平台，对标 Palantir OSDK）

**独立 Go module，零框架依赖。**

职责：
- Model pack schema 定义与加载（YAML → typed model）
- Entity 模型（类型、属性、identity、content hash）
- Entity Registry（CRUD、去重、identity resolution）
- Provenance 模型与记录（origin + derivation）
- Validation 规则引擎（schema-driven）
- Conflict resolution 策略（latest_wins, highest_trust）
- Storage routing（哪个字段存哪里）
- Quality state 状态机（unverified → verified / rejected）
- 查询原语（按 identity/props 过滤）

```
github.com/dintal/ontology
├── model.go          # OntologyModel, EntityTypeDef, PropertyDef
├── entity.go         # Entity, Query, QualityState
├── provenance.go     # Provenance, ProvenanceMutation
├── registry.go       # Registry interface + MySQL impl
├── validator.go      # schema-driven validation
├── conflict.go       # ConflictStrategy interface + impls
├── loader.go         # YAML model pack loader
└── projector.go      # 投影器（SchedulerView, ValidatorView）
```

### dintal-harvest（编排引擎，对标 Palantir AIP）

**独立 Go module，依赖 ontology + DinTalClaw interfaces。**

职责：
- Crawler 实现（rod、HTTP 采集）
- Scheduler（基于 ontology freshness 声明调度）
- Extraction 编排（调 DinTalClaw LLM tool 做结构化提取）
- Gap detection（知识缺口识别与建议）
- Tool 注册（接入 DinTalClaw tool registry）
- Soul / Skill 定义（声明层）
- UI bundle

```
dintal-harvest/                      # github.com/dintal/harvest
├── go.mod                           # require ontology + dintalclaw interfaces
├── engine.go                        # Engine interface + impl
├── crawler/                         # rod + HTTP 采集器
│   ├── crawler.go                   # Crawler interface
│   ├── http.go                      # HTTP 采集
│   └── rod.go                       # 浏览器采集
├── scheduler/                       # cron 调度
│   ├── scheduler.go                 # 读 ontology SchedulerView
│   └── pool.go                      # goroutine pool
├── gap/                             # Gap detection
│   └── gap.go
├── tools/                           # DinTalClaw tool 包装器
│   └── tools.go                     # 将 Engine 方法包装为 tools.Tool
├── master/                          # Master 包声明层
│   ├── master.json
│   ├── roles/
│   ├── common-skills/
│   ├── model_packs/
│   └── ui/
└── cmd/                             # 可选：独立调试模式
    └── harvest-debug/main.go
```

---

## 架构原则

### P1: 依赖方向单向

```
dintal-harvest → dintal-ontology → 标准库 + DB driver
                                    (零框架依赖)
```

- ontology **不 import** DinTalClaw 任何包
- ontology **不 import** harvest 任何包
- harvest import ontology（单向）
- harvest import DinTalClaw interfaces（单向）

### P2: ontology 是纯库

**dintal-ontology 不知道谁在调用它。**

- 不知道 DinTalClaw 的存在
- 不知道 LLM 的存在
- 不知道采集/调度的存在
- 它只管：模型定义 → 数据存取 → 校验 → 溯源

### P3: 语言选择

**Go，与 DinTalClaw 同语言同工程体系。**

- 纯 Go，无 CGo 依赖（符合 DinTalClaw 跨平台约束）
- ontology: 独立 Go module (`github.com/dintal/ontology`)
- harvest: 独立 Go module (`github.com/dintal/harvest`)，import ontology + DinTalClaw interfaces
- DinTalClaw 通过 `require github.com/dintal/harvest` 引入，bootstrap 中注册 tools
- 共享 CI、lint（gofmt + go vet）、测试体系

### P4: LLM 归属

**所有 LLM 调用由 DinTalClaw 框架完成，harvest 和 ontology 均不持有 LLM provider。**

- Soul 对话：DinTalClaw dispatcher 驱动
- LLM 提取：注册为 DinTalClaw tool，框架调 LLM 后结果传给 harvest → ontology 入库
- 意图路由：由 DinTalClaw 的 skill 触发机制替代

### P5: 接口契约

**harvest 通过 ontology 接口访问数据，通过 DinTalClaw 接口注册能力。**

ontology 暴露：
```go
package ontology

type Registry interface {
    PutEntity(ctx context.Context, e Entity) error
    GetEntity(ctx context.Context, id string) (*Entity, error)
    QueryEntities(ctx context.Context, q Query) ([]Entity, error)
    DeleteEntity(ctx context.Context, id string) error
}

type ProvenanceTracker interface {
    Record(ctx context.Context, p Provenance) error
    GetChain(ctx context.Context, entityID string) ([]Provenance, error)
}

type Validator interface {
    Validate(entity Entity, schema EntityTypeDef) []ValidationError
}

type ModelLoader interface {
    Load(dir string) (*OntologyModel, error)
    Project(model *OntologyModel) (*ProjectedViews, error)
}
```

harvest 向 DinTalClaw 暴露：
```go
package harvest

type Engine interface {
    QueryEntities(ctx context.Context, query string) ([]Entity, error)
    TriggerCrawl(ctx context.Context, sourceID, entityType string) (string, error)
    SubmitExtraction(ctx context.Context, result ExtractionResult) error
    ReviewVerdict(ctx context.Context, entityID, verdict, reason string) error
    ListSources(ctx context.Context) ([]Source, error)
    GetSchedule(ctx context.Context) ([]ScheduleEntry, error)
}
```

### P6: 本体驱动

**领域拥有语义，代码是通用引擎，模型包只负责交付。**

- `domains/<domain>/` 定义该领域的对象、关系、Logic、Policy、Action 和语义契约
- 引擎代码不含任何行业硬编码
- 每个语义资产必须有且只有一个 `domain_ref` owner
- 跨领域通过 `SemanticContract + CrossDomainLink` 引用、对齐和翻译，不复制对象
- `SolutionRelease / ModelPack` 只固定一个或多个 `DomainRelease` 及配套流水线、UI、overlay 和测试，用于声明发现、环境激活、导出与回退；不通过运行时上传导入
- 本体领域版本是所有子系统的唯一语义输入

### P7: 存储归 ontology 管

**harvest 通过 Registry 接口读写，不直接碰数据库。**

- MySQL 连接、表结构、migration 都在 ontology
- harvest 不持有 DB 连接
- 未来加 ClickHouse / FalkorDB，在 ontology 层加 adapter，harvest 零改动
- DinTalClaw 的 statsdb 不存 ontology/harvest 数据

### P8: 调度内化

**用 goroutine + cron 替代外部任务队列。**

- 采集调度：Go cron library（robfig/cron）
- 并发采集：goroutine pool + context 取消
- 不需要 Redis / Celery / 外部队列
- 调度参数从 ontology 的 freshness 投影读取

### P9: 浏览器采集

**用 rod（Chrome DevTools Protocol）替代 Playwright。**

- rod 是纯 Go，无 CGo
- 可复用 DinTalClaw 的 CDP relay（`gateway.CDPRelay`）

### P10: 代码位置

**三个独立仓库，通过 Go module 依赖连接。**

```
dintal-ontology/                     # github.com/dintal/ontology
└── 独立 Go module，零框架依赖

dintal-harvest/                      # github.com/dintal/harvest
├── go.mod                           # require ontology + dintalclaw interfaces
├── engine + crawler + scheduler + tools + master 包
└── 独立开发、独立测试、独立版本

dintalclaw-masters/                  # github.com/dintalclaw/dintalclaw
├── go.mod                           # require github.com/dintal/harvest
└── bootstrap 中注册 harvest tools（几行代码）
```

**dintal-harvest 不放进 dintalclaw-masters。** 原因：
- 独立开发生命周期，不受 DinTalClaw 发版节奏约束
- `go test ./...` 只跑自己的测试，不触发全量 DinTalClaw 门禁
- 干净的 git 历史，不与 RnDMaster 代码混杂
- 其他 DinTalClaw fork 可独立引入

DinTalClaw 侧集成只需：
```go
import "github.com/dintal/harvest"

harvestEngine := harvest.NewEngine(ontologyStore, cfg)
harvest.RegisterTools(toolRegistry, harvestEngine)
```

### P11: Master 包随引擎仓库

**`dintal-harvest/master/` 放声明文件，不放引擎逻辑。**

```
dintal-harvest/master/
├── master.json              # 清单
├── roles/                   # Soul 定义
├── common-skills/           # Skill 声明
├── model_packs/             # 本体 YAML
└── ui/                      # 前端 bundle
```

DinTalClaw 安装时从 dintal-harvest/master/ 复制到 `~/.dintalclaw/masters/HarvestMaster/`。
引擎逻辑在 `dintal-harvest/*.go`，本体逻辑在 `dintal-ontology/`。

### P12: 渐进式构建

优先级：
1. dintal-ontology — 本体加载 + Registry + Validator + Provenance
2. dintal-harvest — Engine 接口 + Crawler + Scheduler
3. dintal-harvest/tools — 接入 DinTalClaw tool registry
4. dintal-harvest/master — souls/skills/UI
5. dintalclaw-masters 集成 — bootstrap 注册

### P13: 知识运行学习飞轮

**Harvest 的核心目标是让企业知识运行产生价值数据，持续服务业务本体调整和模型能力提升。**

```text
业务运行 → OperationalSignal → CapabilityGap → OntologyChange / ValueDataCandidate → ModelVersion / ModelCapabilityProfile(verified) / CapabilityInsightSnapshot → 业务验证
```

- 任何新增能力必须说明它服务哪个 `Capability`、发生在哪个 `ProcessNode`、产生或消费什么运行信号。
- 缺口归因必须显式区分 `OntologyGap`、`DataGap`、`ReasoningGap`、`ModelSkillGap`、`ProcessGap`、`ToolGap`、`PolicyGap`。
- 运行数据必须判断是否进入 `ValueDataCandidate`，并标明用途：本体调整、模型微调、评测集、Prompt/Skill 改进、流程规则优化或工具改进。
- 元模型扩展必须满足“可采集、可执行、可验证”，禁止大而空概念。
- 当前阶段优先实现最短闭环：从现有 trace/review/task failure 产生信号，归因为 gap，再复用 refinement / collection / review 流程闭环。
- AgentOps 只作为技术观测事实来源；其 latency、token、cost、error rate、trace span 等指标必须先转化为 `EvaluationEvidence` 并绑定本体语义，不能直接作为模型能力或业务能力结论。

详见：[知识运行学习飞轮原则](principle-knowledge-learning-flywheel.md)。

### P14: 落地可行性强约束

**架构设计不能只做概念对齐，必须补齐实施边界和验证方式。**

任何架构方案、模块设计、技术评审必须包含：

- **数据量估算**：当前规模和一年内预期规模
- **实现边界**：与现有代码/项目的关系、接入方式
- **Phase 1 范围**：最小闭环包含哪些能力，明确标注不做哪些
- **规模约束**：并发、吞吐、存储上限及瓶颈点
- **验证方式**：如何证明设计成立（压测指标、集成测试、灰度策略）
- **升级路径**：何时需要从简化方案升级到投影/分布式等下一阶段

若方案缺少以上要素，应先补齐再认为设计成立。

### P15: EntityType 契约版本

**EntityType 使用 `MM.NNNN` 单轨契约版本，版本从内容派生，不兼容时删除重建。**

- `MM`（2 位）：平台语义纪元，仅在存储、索引、投影或推理的语义变化时递增
- `NNNN`（4 位）：业务契约序号，字段结构、identity rule、关系、索引提示、推理规则等影响契约的变更发生时单调递增
- Entity 实例数据打标 `created_contract_version`，实例本身无独立版本
- 不兼容变更直接删除重建/重采/重投影，不维护多版本兼容迁移矩阵
- 版本是内容本身的属性，与解决方案包版本解耦

**Why:** 业务本体变更是修正而非并存，元模型变更极低频；复杂双轨解耦和兼容性矩阵是过度设计。

---

## 解耦验证标准

| 测试场景 | 预期结果 |
|----------|---------|
| 只 import ontology，不 import harvest/DinTalClaw | 能独立编译、运行单测 |
| ontology 的 go.mod 不出现 dintalclaw | ✅ 零框架依赖 |
| 写一个 CLI 工具直接用 ontology 做 CRUD | 能跑，不需要 DinTalClaw |
| harvest 换一个本体模型包 | 零代码修改，只换 YAML |
| 新 master 想读 Entity Registry | 直接 import ontology，不经过 harvest |

---

## 反模式（禁止）

| 禁止 | 原因 |
|------|------|
| harvest 或 ontology 自己调 LLM | LLM 归框架管 |
| ontology import DinTalClaw | 知识平台必须框架无关 |
| harvest 直接操作数据库 | 必须通过 ontology Registry 接口 |
| 启动独立 HTTP 服务 | 函数调用，不走网络 |
| 引入 CGo 依赖 | DinTalClaw 跨平台约束 |
| 引擎代码放 master 包里 | 声明与实现分离 |
| 行业逻辑硬编码 | 必须走本体模型包 |
| Redis/Celery 做调度 | goroutine + cron 内化 |
| harvest 读写 DinTalClaw statsdb | 存储边界隔离 |
| ontology 反向依赖 harvest | 依赖方向必须单向 |
| 新增一次性功能孤岛 | 必须进入知识运行学习飞轮，产生或消费可复用信号 |
| 大而空元模型 | 元模型必须可采集、可执行、可验证 |
| 未分流本体调整和模型提升 | OntologyGap 与 ModelSkillGap 的审核、数据和生命周期不同 |
| 未审核运行数据进入训练集 | 会污染模型能力，必须经过价值数据质量门控 |
| 方案只做概念对齐无落地边界 | 必须补齐数据量/Phase 1 范围/规模约束/验证方式 |
| 大而全版本兼容迁移矩阵 | 不兼容就删除重建，拒绝过度设计 |
| EntityType 版本耦合解决方案包 | 版本从内容派生，与交付渠道解耦 |
| 双轨版本治理 | 只用 MM.NNNN 单轨，拒绝复杂解耦 |
