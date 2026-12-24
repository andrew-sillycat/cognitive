# Cognitive 架构原则

> 2026-12-12 · [模型能力治理与实施计划](../engineering/2026-12-12-llm-capability-and-kernel-plan.md)以本体管理和服务端全局助手为首版目标，DeepSeek Harness（DSH）用于可选的自主任务。DinTal 代码只供借鉴，构建、运行与验收均不依赖其仓库、服务、账号或网关。原 DinTalClaw 集成方案保留在 Git 历史中。

## 定位

Cognitive 负责企业语义、事实、规则、证据和业务准入。Harvest 负责采集与推理编排，Ontology 提供知识访问。Cognitive 服务端维护个人会话并接入模型。DSH 可按授权执行 Agent 任务。`dintal.io/harvest` 与 `github.com/andrew-sillycat/cognitive/core/ontology` 是现有 Go 模块名。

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

| 层 | 模块 | 职责 |
|---|---|---|
| Layer 0 | Ontology | 本体定义、类型化知识访问、溯源与数据治理 |
| Layer 1 | Harvest | 本体管理、全局助手、模型接入、采集、推理、证据核验和业务准入 |
| 可选扩展 | DeepSeek Harness | 长期目标、自主任务、受限工具调用和运行记录 |

DSH 通过获准的 HTTP/MCP 接口消费 Cognitive 能力。工作台通过具名用户的 HTTP 接口办理人工操作，停用 AI 后仍能查阅原件和重算确定性规则。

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
github.com/andrew-sillycat/cognitive/core/ontology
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

**独立 Go module，单向依赖 ontology，通过接口注入外部能力。**

职责：
- Crawler 实现（rod、HTTP 采集）
- Scheduler（基于 ontology freshness 声明调度）
- Extraction 编排（由抽取算子生成候选，Cognitive 核验结构与出处）
- Gap detection（知识缺口识别与建议）
- 通过 MCP 注册受限工具
- Soul / Skill 定义（声明层）
- UI bundle

```
dintal-harvest/                      # 历史目录示意，当前模块名为 dintal.io/harvest
├── go.mod                           # require github.com/andrew-sillycat/cognitive/core/ontology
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
├── tools/                           # 工具包装器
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

- ontology **不 import** Agent 宿主的任何包
- ontology **不 import** harvest 任何包
- harvest import ontology（单向）
- harvest 定义业务所需的接口，宿主适配器在边界上实现协议转换。内核不导入宿主 SDK

### P2: ontology 是纯库

**dintal-ontology 不知道谁在调用它。**

- 不感知 Agent 宿主
- 不知道 LLM 的存在
- 不知道采集/调度的存在
- 它只管：模型定义 → 数据存取 → 校验 → 溯源

### P3: 语言选择

- Ontology 与 Harvest 使用 Go，独立编译和测试，保留纯 Go、无 CGo 约束。
- DSH 扩展与 Go 内核分开构建。用协议和样例验证双方一致性，Go 侧继续使用 gofmt、go vet 和单元测试。

### P4: LLM 归属

**Cognitive 服务端独立提供全局助手与模型调用。** [Copilot](../../aip/copilot/README.md) 复用 OpenAI 兼容客户端，供应商凭据留在服务端。用户无需安装本地 Agent 或创建工作区。

- 首版助手只读。未配置模型时提供本体摘要和操作帮助。所选设计草稿由服务端直接说明，草稿问答不进入模型历史。DSH 可另行承接受限的自主任务。
- Cognitive 核验返回结构、版本和原件。模型仅产生候选。采信、豁免、发布、封签由具名人员通过业务门禁办理。
- 停用 AI、未授权、引用无法解析时不得发起模型请求。需要智能判断的任务交人工，确定性计算独立运行。
- **规划中**　通用 Chat、意图识别、向量编码及目录探测仍有各自的 HTTP 调用。统一模型网关、限流和计量尚待实施，范围见[工程计划](../engineering/2026-12-12-llm-capability-and-kernel-plan.md)。

### P5: 接口契约

**Harvest 通过 Ontology 接口访问数据。DSH 通过受限协议调用业务能力。** 工具是否可见、是否有权执行以及业务操作是否获批分别校验。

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

以下是 Harvest 内部引擎接口示例。对外只暴露获准的能力，人工审定方法不得注册成 Agent 工具。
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
- 宿主会话存储不承担 ontology/harvest 的权威业务存储职责

### P8: 调度内化

**用 goroutine + cron 替代外部任务队列。**

- 采集调度：Go cron library（robfig/cron）
- 并发采集：goroutine pool + context 取消
- 不需要 Redis / Celery / 外部队列
- 调度参数从 ontology 的 freshness 投影读取

### P9: 浏览器采集

**用 rod（Chrome DevTools Protocol）替代 Playwright。**

- rod 是纯 Go，无 CGo
- 浏览器连接按授权配置，不依赖外部桌面客户端中继。

### P10: 代码位置

Cognitive 的 Go 服务与 `ontology/` 在本仓库独立开发、测试和发布。DSH 适配层隔离宿主协议，内核、数据库和领域包只保存通用业务引用。

### P11: 交付包边界

推理包随领域资产维护，包含发布清单、角色与技能声明、模型包引用、输入输出契约和验证样例。引擎逻辑留在代码中，宿主连接、账号和私有配置不进入推理包。

### P12: 渐进式构建

1. 先验证无模型的实体、属性及关系草稿增删改查，再验证服务端只读助手与会话隔离。
2. 验证规则、证据门禁及授权模型的调用和回放。
3. 验证候选提取、人工复核和受控写入。
4. 比较模型版本，检验停用 AI 和回退。可选的 DSH 扩展单独验收。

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
| 只 import ontology，不 import harvest 或宿主实现 | 能独立编译、运行单测 |
| ontology 的 go.mod 不出现宿主 SDK | 零框架依赖 |
| 写一个 CLI 工具直接用 ontology 做 CRUD | 无需启动 Agent 宿主 |
| harvest 换一个本体模型包 | 零代码修改，只换 YAML |
| DSH 工具申请读取业务对象 | 只通过已授权的业务接口读，不能直连 Registry |

---

## 反模式（禁止）

| 禁止 | 原因 |
|------|------|
| 浏览器或 Ontology 内核直接请求供应商 | 供应商认证与访问控制由服务端负责 |
| ontology import 宿主 SDK | 知识平台必须框架无关 |
| 服务绕过 Registry 修改正式业务事实 | 个人会话、设计草稿与正式事实分别存储，事实写入需经业务接口 |
| 绕开业务授权暴露 HTTP 或 MCP 能力 | 接口必须执行同一套权限与证据校验 |
| 引入 CGo 依赖 | Go 内核跨平台约束 |
| 引擎代码放声明包里 | 声明与实现分离 |
| 行业逻辑硬编码 | 必须走本体模型包 |
| Redis/Celery 做调度 | goroutine + cron 内化 |
| harvest 直接写入宿主内部数据库 | 存储边界隔离 |
| ontology 反向依赖 harvest | 依赖方向必须单向 |
| 新增一次性功能孤岛 | 必须进入知识运行学习飞轮，产生或消费可复用信号 |
| 大而空元模型 | 元模型必须可采集、可执行、可验证 |
| 未分流本体调整和模型提升 | OntologyGap 与 ModelSkillGap 的审核、数据和生命周期不同 |
| 未审核运行数据进入训练集 | 会污染模型能力，必须经过价值数据质量门控 |
| 方案只做概念对齐无落地边界 | 必须补齐数据量/Phase 1 范围/规模约束/验证方式 |
| 大而全版本兼容迁移矩阵 | 不兼容就删除重建，拒绝过度设计 |
| EntityType 版本耦合解决方案包 | 版本从内容派生，与交付渠道解耦 |
| 双轨版本治理 | 只用 MM.NNNN 单轨，拒绝复杂解耦 |
