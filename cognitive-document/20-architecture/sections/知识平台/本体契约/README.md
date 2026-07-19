## 1. 本体模型设计 (Ontology Model)

### 1.1 导读：本模块定义什么

本模块是整条[数据生命线](../dintal-harvest-architecture.md)的**对象化站**——回答"业务知识用哪几类对象表达、每类对象声明什么"。生命线的其余站（采集、入库、消费、推理、治理）都按本模块定义的契约工作，所以这里是**唯一契约源**。

本模块按**六类一等对象**组织，这也是阅读主线。每类对象回答一个问题，其中值/连接/判断三类都携带 `supply`（来历轴）——来历的本质是"谁有变更权威"：

```mermaid
flowchart TB
    ET["实体 Entity<br/>业务对象 · 这是谁？"]
    SB["供给者 SourceBinding<br/>翻译对象 · 值从哪来、怎么对上？"]

    ET -->|有什么值| PROP["属性 Property<br/>值对象 · supply/carrier/shape"]
    ET -->|连向谁| REL["关系 Relation<br/>连接对象"]
    ET -->|受什么约束| LOG["事理 Logic<br/>判断对象 · intent/resolution"]

    PROP -. "supply=sourced → source_ref" .-> SB
    LOG  -. "supply=expert 复用归属字段" .-> SB

    PROP -. "supply=derived → logic_ref" .-> LOG
    PROP -. "supply=relational → relates_to" .-> REL
```

> 核心设计：**引擎不含业务知识**。Entity/Property/Relation/Logic/SourceBinding 都是声明，引擎只是这套 DSL 的解释器——存储路由、冲突裁决、缓存、校验全部由 `type × supply.kind × carrier × shape` **派生**，领域作者不手填行为枚举。

> 领域边界裁决：**Domain 是语义所有权与发布边界，ModelPack 是交付载体**。所有定义使用 `domain_ref` 归属领域；跨领域通过 SemanticContract 与 CrossDomainLink 交换，不通过包合并复制对象。详见[领域边界与本体语义交换](领域边界与语义交换.md)。

**阅读地图**（五部分，按对象主线展开）：

| 部分 | 讲什么 | 对应对象 |
|---|---|---|
| **四层架构与 DSL 引擎** | 引擎为什么是解释器、L0/L1/L2/L3 怎么分层加载 | 全局机制 |
| **实体 · 业务对象** | 身份、生命周期、不变式、认知域；属性的承载与物化决策 | Entity + Property |
| **关系与事理 · 连接对象 / 判断对象** | 关系拓扑、事理的 intent/resolution、五类对象如何咬合 | Relation + Logic |
| **供给者与变更 · 翻译对象 / 演进** | SourceBinding 单对象绑定、本体变更版本溯源、模型能力治理 | SourceBinding + 演进 |
| **运行机制 · 溯源/投影/状态/落库** | 溯源元模型、引擎投影、三轨状态、Entity 表最终设计 | 跨对象运行支撑 |

> 命名约定：本模块内的小节用对象语义名标识（如"实体 · 业务对象"），不用 §数字编号——引用时写 `[本体契约]` 加小节语义名即可。

### 1.2 四层本体架构与 DSL 驱动引擎

#### 1.2.1 核心思想：引擎 = DSL 解释器

平台的核心设计原则是**引擎不包含任何行业知识**。引擎是一个 DSL 解释器——它只理解 L0 定义的语法和执行语义，L1/L2 的任何变化都不需要改引擎代码。

```
┌─────────────────────────────────────────────────────────────────┐
│ L3: 实例数据 (Instance Data)                                     │
│     运行时采集的具体记录，存储在 Registry/GraphStore/RAGFlow/OBS  │
├─────────────────────────────────────────────────────────────────┤
│ L2: 客户增量包 (Tenant Overlay)                                  │
│     租户级定制：追加属性、覆盖规则、注册私有数据源/管道           │
├─────────────────────────────────────────────────────────────────┤
│ L1: 领域发布层 (Domain Releases)                                 │
│     领域语义骨架：对象、关系、Logic、Policy、Action、契约         │
├══════════════════════════════════════════════════════════════════╡
│ L0: 平台 DSL (Ontology DSL Specification)                        │
│     引擎唯一理解的语言 — 定义语法 + 执行语义 + 扩展点            │
│     引擎 = L0 DSL 的解释器/运行时                                │
└─────────────────────────────────────────────────────────────────┘
```

**关键区别**：L0 不是"字段清单"，而是一套**可执行的 DSL 规范**——定义了语法（怎么写）、语义（什么意思）、和执行模型（引擎怎么跑）。

#### 1.2.2 各层职责

| 层级 | 谁定义 | 变更频率 | 形态 | 核心作用 |
|------|--------|---------|------|---------|
| **L0 平台 DSL** | 平台架构师 | 极低（大版本） | 引擎代码 = DSL 解释器 | 定义语法 + 执行语义 + 扩展注册机制 |
| **L1 领域发布层** | 领域架构师/FDE | 低至中 | YAML/Registry（符合 L0 语法） | 领域语义骨架 + 对外语义契约；模型包仅引用发布版本 |
| **L2 客户增量包** | 客户/数据运营 | 中（周级） | YAML overlay 或 DB 配置 | 租户定制 + 注册私有数据源 |
| **L3 实例数据** | 引擎自动采集 | 高（分钟级） | Registry/GraphStore/RAGFlow/OBS | 具体业务记录 |

#### 1.2.3 各层设计原则

##### 1.2.3.1 L0 设计原则 — 通用本体元模型

L0 是引擎唯一理解的语言规范。它定义"怎么写、什么意思、怎么跑"，但绝不包含任何行业知识。

| # | 原则 | 说明 |
|---|------|------|
| L0-1 | **来历驱动，行为派生** | 属性首先声明来历 `supply.kind`（declared/sourced/derived/relational/stateful/none），引擎的冲突/缓存/存储路由行为由 `[type × supply.kind × carrier × shape]` 派生，不再要 pack 手填行为枚举。物理供给链路下沉 SourceBinding |
| L0-1b | **属性携带来历，人/系统对称** | 属性是一等对象，必须声明 `supply`（来历轴）。declared 是 pack 写死的主力来历；`sourced` 把专家经验与 data API 统一为 SourceBinding 供给者，property 只持 source_ref。MUST 级见 [属性来历声明原则] |
| L0-1c | **事理携带来历，与事实对称** | 事理（LogicDef）也是携带 `supply` 的一等对象（declared/expert/learned/sourced）。来历的本质是变更权威：契约不变式 = declared、专家 SOP 启发式 = expert（如纠偏规则，复用 SourceBinding 的归属字段）、飞轮学出的事理 = learned（先过 review 才可信）。事理首先声明 `intent`（判断意图），`expression` 只是 intent 稳定后的结晶，supply 只承载来历 |
| L0-2 | **实体自描述** | 每个实体类型必须携带 `natural_language_definition`，使 LLM 无需行业预训练即可理解实体语义。引擎组装 prompt 时直接注入 |
| L0-3 | **认知域单值归属** | 每个实体类型必须通过 `cognitive_domain` 声明唯一认知域，用于业务版图分区、角色视角和治理路由；认知域不是本体节点，不参与实例化 |
| L0-4 | **不变式优先于散落校验** | 跨属性约束通过实体级 `invariants` 声明，Validator 统一执行。单属性校验是 invariants 的退化形式 |
| L0-5 | **智能是基线，确定性是结晶** | 事理必须声明 `resolution.kind`（reasoning / deterministic / hybrid / model / orchestrated），默认 `reasoning`。智能推理是 AI-native 基线，确定性表达式是事理稳定后可结晶出的廉价子集——不让确定性领跑（见 [AI-native 原生设计原则]） |
| L0-6 | **注册制扩展** | 类型、管道、存储、校验操作符、冲突策略均通过注册表扩展。L0 定义注册接口，L1 填充注册内容，L2 只能配置参数 |
| L0-7 | **派生属性本体化** | 计算属性通过 `supply.descriptor.logic_ref` 指向一等事理，引擎自动计算并缓存。不允许在应用层硬编码派生逻辑，也不允许在属性内联表达式 |
| L0-8 | **生命周期形式化，状态归属实体** | 实体状态迁移通过 `lifecycle.transitions` 声明，引擎强制校验状态转换合法性，非法转换拒绝执行。状态是实体的生命周期切面（`supply.kind=stateful` 的属性 + `lifecycle` 三轨），**不建独立状态节点**——状态归属它所描述的业务实体，不被顶层名义接管。状态转移由事件驱动（`trigger` 事理判定），转移记录进溯源（append-only），使"哪个事件触发了哪次转移"可回溯，而状态不膨胀成节点 |
| L0-9 | **元模型稳定性** | L0 变更（新增元字段、新增 supply.kind 枚举）是平台大版本升级，一年不超过两次。向后兼容 |

##### 1.2.3.2 L1 设计原则 — 领域发布

L1 使用 L0 语法描述领域知识骨架。它是领域架构师和 FDE 的语义发布物，不是开发者代码，也不等同于模型包交付文件。

| # | 原则 | 说明 |
|---|------|------|
| L1-1 | **纯声明式** | L1 只包含 YAML 声明（实体、属性、关系、规则、连接器配置），不包含任何可执行代码。handler 引用白名单 type，不引用 import path |
| L1-2 | **依赖显式可验证** | 一个领域版本必须通过 L0 Schema 校验；领域内引用闭合，跨领域引用必须指向已发布 SemanticContract，不允许悬空引用 |
| L1-3 | **语义完整性** | 每个实体必须有 `natural_language_definition`；每个 `supply.kind=relational` 属性必须有 `relates_to`；每个 `supply.kind=derived` 属性必须有 `logic_ref` |
| L1-4 | **不变式覆盖核心业务约束** | 行业核心业务规则必须表达为 invariants（如"成交价≤指导价"），不能只靠 LLM 推理。invariants 是引擎硬执行的底线 |
| L1-5 | **扩展注册白名单** | L1 可注册行业特有的管道、校验操作符、冲突策略，但必须引用平台代码已发布的白名单 type。新 handler 需走代码发布流程 |
| L1-6 | **版本化与迁移** | DomainRelease 有语义版本号。破坏性升级必须附 migration plan 和消费方影响分析；模型包只固定兼容领域版本组合 |
| L1-7 | **行业无关的引擎行为** | L1 不能假设引擎有行业特定行为。"汽车行业需要 VIN 校验"不是引擎内置能力，而是 L1 注册 `vin_format` 操作符后引擎按注册表执行 |

##### 1.2.3.3 L2 设计原则 — 租户增量包

L2 是租户级定制层。它在 L1 基础上做增量，不能破坏 L1 的结构完整性。

| # | 原则 | 说明 |
|---|------|------|
| L2-1 | **只增不删** | L2 只能追加属性、追加关系、追加数据源、覆盖规则参数。不能删除 L1 定义的实体或属性 |
| L2-2 | **配置不扩展** | L2 禁止注册新 handler、新管道类型、新冲突策略。只能配置 L1 已注册的扩展的参数 |
| L2-3 | **租户隔离** | L2 定制的属性、数据源、规则参数只对该租户可见。不影响其他租户的 L1 基线行为 |
| L2-4 | **两种形态** | 结构性定制（新属性/新关系）走 YAML overlay + 热加载；运营性定制（阈值/开关/策略参数）走 DB 配置 + 实时生效 |
| L2-5 | **合并后校验** | L2 overlay 合并到 L1 后，必须重新通过 L0 Schema 校验。不合法的 overlay 拒绝加载 |
| L2-6 | **可回退** | L2 overlay 支持版本回退。回退时引擎重新投影，已采集的 L2 扩展属性数据保留但不再参与推理 |

#### 1.2.4 L0 平台 DSL — 语法、语义、执行模型

L0 的本质是：**引擎唯一理解的语言规范**。它定义三件事：

```
L0 = 语法（怎么写） + 语义（什么意思） + 执行模型（引擎怎么跑）
```

##### 1.2.4.1 注册制扩展 — 引擎只认注册表，不认业务

引擎不硬编码任何业务行为（"int 怎么校验"、"playwright_extract 调哪个函数"、"数据写哪个底座"）。所有可扩展点都是同一个模式：**一张注册表 + register/lookup**。L0 内置一批，L1 按白名单追加，引擎只按名字查表执行：

```python
# 所有扩展点共用这一个模式（以管道注册为代表）
class PipelineRegistry:
    _handlers: dict[str, PipelineHandler] = {}

    @classmethod
    def register(cls, name: str, handler: PipelineHandler):
        cls._handlers[name] = handler

    @classmethod
    def execute(cls, name: str, task: AcquisitionTask) -> ExtractionResult:
        return cls._handlers[name].run(task)        # 引擎只按名字查表，不懂业务

# L0 内置
PipelineRegistry.register("api_extract",        ApiExtractHandler())
PipelineRegistry.register("playwright_extract", PlaywrightExtractHandler())
# L1 行业包按白名单追加（引擎代码不改）
PipelineRegistry.register("video_process",      VideoProcessHandler())   # 汽车
PipelineRegistry.register("dicom_parse",        DicomParseHandler())     # 医药
```

类型系统（TypeRegistry）、存储适配器（StorageRegistry）、冲突策略（ConflictStrategyRegistry）都是同一个形状，只是查表后调用的方法名不同（`validate` / `write` / `resolve`）。完整扩展点清单见下方 扩展点总览。

> 类型系统略有不同：它注册的不是 handler，而是每种类型的**行为包**（校验器 / 比较器 / 聚合器），引擎据此对 `int`/`text`/`file` 等做类型相关处理。但注册—查表的骨架一致。

##### 1.2.4.2 规则求值器 — validation/trust/conflict 是表达式 DSL

引擎不硬编码"min/max 怎么校验"，而是把 validation 当作表达式求值：

```python
# L0 规则表达式求值器
class RuleEvaluator:
    """将 YAML 中的规则声明求值为布尔结果"""

    def evaluate_validation(self, value: Any, rules: dict, context: dict) -> bool:
        """
        rules 来自本体 YAML 的 validation 字段：
          { min: 50000, max: 5000000, lte_field: "msrp" }

        引擎不需要知道"50000 是什么意思"，只需要执行：
          value >= rules.min AND value <= rules.max AND value <= context[rules.lte_field]
        """
        for op, operand in rules.items():
            if not self._ops[op](value, operand, context):
                return False
        return True

    # 内置操作符（L0 自带）
    _ops = {
        "min":        lambda v, o, _: v >= o,
        "max":        lambda v, o, _: v <= o,
        "lte_field":  lambda v, o, ctx: v <= ctx.get(o, float('inf')),
        "gte_field":  lambda v, o, ctx: v >= ctx.get(o, float('-inf')),
        "regex":      lambda v, o, _: bool(re.match(o, str(v))),
        "enum_values": lambda v, o, _: v in o,
        "required":   lambda v, o, _: v is not None if o else True,
        # L1 可注册新操作符
    }

    @classmethod
    def register_op(cls, name: str, fn: Callable):
        """L1/L2 注册自定义校验操作符"""
        cls._ops[name] = fn

# L1 注册行业特有校验操作符（引擎代码不改）
RuleEvaluator.register_op("vin_format", lambda v, _, __: is_valid_vin(v))  # 汽车行业
RuleEvaluator.register_op("ndc_format", lambda v, _, __: is_valid_ndc(v))  # 医药行业
```

##### 1.2.4.3 脚本沙箱 — 复杂规则的受限 Python 执行环境

当 YAML 表达式 DSL 无法表达复杂的跨属性推理、全文文本判断、时间计算等逻辑时，L1/L2 可以声明受限 Python 脚本。引擎通过 RestrictedPython 编译并在沙箱中执行。

**设计原则**：
- 沙箱隔离：RestrictedPython 编译，禁止 import/exec/eval/open/网络
- 超时熔断：单次执行上限 100ms，超时即 kill
- 白名单内置函数：只暴露 math/datetime/re/json 的安全子集
- 不可变上下文：脚本只能读取 entity context，不能写入任何状态
- 审计日志：每次脚本执行记录输入/输出/耗时，供 Trace 系统消费

```python
# L0 脚本沙箱求值器
from RestrictedPython import compile_restricted, safe_globals

class ScriptEvaluator:
    """复杂规则的受限 Python 沙箱 — 覆盖表达式 DSL 无法处理的 20% 场景"""

    SAFE_BUILTINS = {
        "len", "range", "enumerate", "zip", "sorted", "min", "max",
        "abs", "round", "sum", "any", "all", "isinstance", "str",
        "int", "float", "bool", "list", "dict", "set", "tuple",
    }

    def compile(self, source: str, rule_id: str) -> CompiledScript:
        """编译受限 Python，引擎启动时执行一次"""
        code = compile_restricted(source, filename=f"<rule:{rule_id}>", mode="exec")
        return CompiledScript(code=code, rule_id=rule_id)

    def execute(self, compiled: CompiledScript, context: dict,
                timeout_ms: int = 100) -> ScriptResult:
        """在沙箱中执行，超时熔断"""
        restricted_globals = safe_globals.copy()
        restricted_globals["entity"] = FrozenEntityProxy(context)
        restricted_globals["date"] = datetime.date
        restricted_globals["datetime"] = datetime.datetime

        with timeout(timeout_ms):
            exec(compiled.code, restricted_globals)
            return ScriptResult(
                passed=restricted_globals.get("_result", True),
                rule_id=compiled.rule_id,
                elapsed_ms=elapsed,
            )
```

**安全边界**：

| 禁止操作 | 实现方式 |
|---------|---------|
| import 任意模块 | RestrictedPython 编译期拦截 |
| 文件/网络 I/O | safe_globals 不包含 open/socket |
| exec/eval/compile | 从 builtins 中移除 |
| 无限循环 | signal.SIGALRM 超时 kill |
| 修改全局状态 | FrozenEntityProxy 只读代理 |
| 访问 `__dunder__` | RestrictedPython 默认禁止 |

**L1 YAML 声明方式**：

```yaml
# 简单规则 → RuleEvaluator（不变，覆盖 80% 场景）
guide_price_yuan:
  validation: { min: 50000, max: 5000000, lte_field: "msrp" }

# 复杂规则 → ScriptEvaluator（新增，覆盖剩余 20%）
subsidy_eligibility:
  validation:
    script: |
      if entity.props.get("ingredient_a_mg", 0) > 10:
          if "禁忌" in entity.props.get("contraindication_text", ""):
              if entity.props.get("approval_date") < date(2020, 1, 1):
                  return False
      return True
    timeout_ms: 50
    resolution: { kind: deterministic }
```

**InvariantEngine 集成**：Validator 执行校验时自动选择求值器：
- `validation` 字段为 dict（不含 `script` key）→ RuleEvaluator
- `validation` 字段含 `script` key → ScriptEvaluator

##### 1.2.4.4 扩展点总览

冲突仲裁（ConflictStrategyRegistry）、连接器类型等其余扩展点都复用 注册制扩展 的同一模式（注册表 + register/lookup），不再单独展开。L0 内置一批、L1 按白名单追加，引擎只按名字查表执行：

| 扩展点 | L0 内置 | L1 可引用（白名单） | 注册方式 |
|--------|---------|-------------------|---------|
| 属性类型 | int/float/string/text/enum/bool/date/json/file/list | 自定义类型 | 平台代码发布 → `TypeRegistry` |
| 采集管道 | api_extract/playwright_extract/doc_parse/manual | video_process/dicom_parse/... | 平台代码发布 → `PIPELINE_WHITELIST` |
| 存储适配器 | registry/ragflow/obs/graphstore | customer_es/custom_db/... | 平台代码发布 → `StorageRegistry` |
| 校验操作符 | min/max/regex/enum_values/required/lte_field | vin_format/ndc_format/... | 平台代码发布 → `VALIDATOR_WHITELIST` |
| 冲突策略 | trust_then_recency/latest_wins/manual_review/majority_vote | price_band_check/... | 平台代码发布 → `STRATEGY_WHITELIST` |
| 连接器类型 | RestApi/Playwright/RSS/... | 配置参数（不可注册新类型） | L2 只能配置，不能扩展 |

#### 1.2.5 引擎作为 DSL 解释器的执行模型

```mermaid
graph TD
    subgraph L0 引擎内核 [引擎 = DSL 解释器]
        Parser[YAML Parser<br/>解析 L1/L2 声明]
        Validator[Schema Validator<br/>校验是否符合 L0 语法]
        Projector[Projector<br/>投影为各组件视图]
        Registries[注册表<br/>Type/Pipeline/Storage/Rule/Conflict]
        Executor[Executor<br/>按注册表执行]
    end

    subgraph 输入
        L1[L1 行业预制包 YAML]
        L2[L2 客户增量包]
        L1_Ext[L1 扩展注册<br/>新管道/新类型/新策略]
    end

    subgraph 输出
        Schedule[采集调度]
        Extract[数据提取]
        Validate2[数据校验]
        Route[存储路由]
        Reason[推理查询]
    end

    L1 --> Parser
    L2 --> Parser
    Parser --> Validator
    Validator --> Projector
    L1_Ext --> Registries
    Projector --> Executor
    Registries --> Executor
    Executor --> Schedule & Extract & Validate2 & Route & Reason
```

**引擎的执行循环**：

```
1. 启动 → 加载 L0 内置注册表
2. 加载 L1 → 解析 YAML → 校验语法 → 执行 L1 的扩展注册（新管道/新类型）
3. 加载 L2 → 合并到 L1 → 校验合并结果
4. 投影 → 生成各组件的运行时视图
5. 运行 → 每个组件按注册表执行，不理解业务语义

引擎在步骤 5 中做的事情：
  - 看到 storage=ragflow → 调 StorageRegistry["ragflow"].write()
  - 看到 pipeline=video_process → 调 PipelineRegistry["video_process"].run()
  - 看到 validation.min=50000 → 调 RuleEvaluator.evaluate("min", value, 50000)
  - 看到 conflict_strategy=trust_then_recency → 调 ConflictStrategyRegistry["trust_then_recency"].resolve()

引擎永远不需要知道：
  ✗ "50000 是汽车最低价"
  ✗ "video_process 是处理试驾视频"
  ✗ "trust_then_recency 是因为官方数据更可信"
```

#### 1.2.6 这个设计解决了什么问题

| 场景 | 没有 L0 DSL | 有 L0 DSL |
|------|------------|-----------|
| 医药行业需要 DICOM 解析管道 | 改引擎代码，加 if-else | L1 注册 `dicom_parse` handler，引擎不改 |
| 客户要求接入自有 ES | 改 Storage Router 代码 | L2 注册 `customer_es` adapter，引擎不改 |
| 新行业需要"竞价排名"冲突策略 | 改 Validator 代码 | L1 注册 `auction_priority` strategy，引擎不改 |
| 汽车行业需要 VIN 码校验 | 改 Validator 加 VIN 正则 | L1 注册 `vin_format` 操作符，引擎不改 |
| 新增 `compliance_level` 属性元字段 | 改引擎解析器 + 所有组件 | ❌ 这个确实需要改 L0（大版本升级） |

**最后一行是关键**：L0 本身的变更（新增元字段）仍然需要改引擎代码，但这是**平台大版本升级**（一年一次），而不是每次接新行业/新客户都改。

#### 1.2.7 L1/L2 的扩展注册方式

> **安全约束**：L1 行业包只能引用平台预注册白名单中的 handler，不允许任意 import path。L2 租户包完全禁止注册 handler，只能配置参数。新 handler 必须通过代码发布 + 白名单注册，不允许 YAML 动态加载。

```yaml
# L1 行业预制包中的扩展注册声明
# model-pack-auto-retail/extensions.yaml

extensions:
  pipelines:
    - name: video_process
      type: video_process                # 引用白名单中的 pipeline type（非 import path）
      description: "视频下载 + 转写 + 摘要提取"
      config:
        whisper_model: "large-v3"
        max_duration_sec: 3600

  validators:
    - name: vin_format
      type: vin_format                   # 引用白名单中的 validator type
      description: "17位VIN码格式校验"

  conflict_strategies:
    - name: price_band_check
      type: price_band_check             # 引用白名单中的 strategy type
      description: "价格在历史波动区间内才接受，否则进审核"
      config:
        band_width: 0.3

  connectors:
    - name: AutohomeConnector
      type: playwright                   # 引用白名单中的 connector base type
      config:
        base_url: "https://www.autohome.com.cn"
        wait_for: "div.model-list"
```

**白名单注册机制**（平台代码中，非 YAML）：

```python
# 平台启动时注册白名单（只有平台代码发布才能新增）
PIPELINE_WHITELIST = {
    "api_extract":        ApiExtractHandler,
    "playwright_extract": PlaywrightExtractHandler,
    "doc_parse_extract":  DocParseHandler,
    "manual":             ManualInputHandler,
    "video_process":      VideoProcessHandler,      # 需要平台代码发布
    "dicom_parse":        DicomParseHandler,         # 需要平台代码发布
}

VALIDATOR_WHITELIST = {
    "vin_format": validate_vin,
    "ndc_format": validate_ndc,
}

# L1 YAML 中的 type 必须在白名单中，否则加载失败
def load_extension(ext_type: str, ext_name: str, whitelist: dict):
    if ext_name not in whitelist:
        raise SecurityError(f"Extension '{ext_name}' not in platform whitelist. "
                           f"New handlers must be added via code release.")
    return whitelist[ext_name]
```

#### 1.2.8 L2 的两种实现形态

| 形态 | 适用场景 | 变更方式 | 生效时机 |
|------|---------|---------|---------|
| **YAML overlay** | 结构性定制（新实体、新属性、新关系） | 文件变更 + 热加载 | 秒级（watch + reload） |
| **DB 配置** | 运营性定制（规则参数、告警阈值、数据源开关） | API/管理界面修改 | 实时 |

```yaml
# L2 结构性定制 — YAML overlay（需要热加载）
extends: model-pack-auto-retail-v1.2
entity_overlays:
  VehicleSKU:
    add_properties:
      dealer_cost: { type: int, source: dealer-erp-api, ... }
```

```sql
-- L2 运营性定制 — DB 配置（实时生效）
INSERT INTO tenant_config (tenant_id, entity_type, config_key, config_value)
VALUES ('dealer-group-a', 'VehicleSKU', 'conflict_strategy', '"manual_review"');

INSERT INTO tenant_config (tenant_id, entity_type, config_key, config_value)
VALUES ('dealer-group-a', 'VehicleSKU', 'alerting.gap_threshold', '"1h"');
```

#### 1.2.9 L1 行业预制包 — 用 DSL 描述行业知识

L1 使用 L0 定义的 DSL 语法，声明行业实体/属性/规则，并注册行业特有的管道和策略：

```yaml
# L1: model-pack-auto-retail/ontology/entities/vehicle_spu.yaml
entity: VehicleSPU
alias: 车型SPU
cognitive_domain: business_operation
natural_language_definition: |
  一款车型的标准产品单元，由品牌+车系+年款唯一确定。
  是价格区间、动力类型、评测、政策的挂载主体。

identity:
  fields: [brand, series, year]
  match_strategy: exact

invariants:
  - { name: 在售必须有价格, expression: "business_state='on_sale' implies price_range IS NOT NULL", severity: error }

properties:
  brand:            { type: string, supply: { kind: sourced, descriptor: { source_ref: brand-official-binding } }, carrier: inline, shape: point }
  series:           { type: string, supply: { kind: sourced, descriptor: { source_ref: brand-official-binding } }, carrier: inline, shape: point }
  price_range:      { type: json,   supply: { kind: sourced, descriptor: { source_ref: industry-platform-binding } }, carrier: inline, shape: point }
  powertrain_types: { type: list,   supply: { kind: sourced, descriptor: { source_ref: brand-official-binding } }, carrier: inline, shape: point }
  value_score:      { type: float,  supply: { kind: derived,  descriptor: { logic_ref: RULE-CALC-SPU-VALUE } }, carrier: inline, shape: point }

bound_sources:
  - { key: brand-official-binding, provider_type: system, binds_entity: VehicleSPU, descriptor: { connector_ref: brand-official-api, timing: materialized }, field_map: { brand_name: brand, series_name: series, powertrains: powertrain_types }, identity_map: { brand_name: brand, series_name: series, model_year: year } }
  - { key: industry-platform-binding, provider_type: system, binds_entity: VehicleSPU, descriptor: { connector_ref: industry-platform-api, timing: materialized }, field_map: { price_band: price_range }, identity_map: { brand_name: brand, series_name: series, model_year: year } }

relations:
  - { type: has_sku, target: VehicleSKU, cardinality: one_to_many }
  - { type: competes_with, target: VehicleSPU, cardinality: many_to_many }

logic:
  - id: RULE-CALC-SPU-VALUE
    intent: 按续航与价格综合评估车型价值
    logic_type: calculation
    resolution: { kind: deterministic }
    expression: "AVG(skus.range_km) * 0.3 + (500000 - price_range.min) / 10000 * 0.4"
  conflict: { strategy: trust_then_recency }
```

```yaml
# L1: model-pack-auto-retail/extensions.yaml — 注册行业扩展（引用白名单 type）
extensions:
  pipelines:
    - name: video_process
      type: video_process                # 白名单引用，非 import path
  validators:
    - name: vin_format
      type: vin_format
  conflict_strategies:
    - name: price_band_check
      type: price_band_check
```

#### 1.2.10 L2 客户增量包 — 租户定制（不改 L1）

```yaml
# L2: tenant-overlays/dealer-group-a/overlay.yaml
extends: model-pack-auto-retail-v1.2

entity_overlays:
  VehicleSKU:
    add_properties:
      dealer_cost: { type: int, supply: { kind: sourced, descriptor: { source_ref: dealer-erp-binding, timing: materialized } }, carrier: inline, shape: point, display: { visibility: internal } }
    add_relations:
      - { type: sold_by, target: Dealer, cardinality: many_to_many }
    add_bound_sources:
      - { key: dealer-erp-binding, provider_type: system, binds_entity: VehicleSKU, descriptor: { connector_ref: dealer-erp-api, timing: materialized }, field_map: { cost_price: dealer_cost }, identity_map: { spu_ref: spu_id, config_code: sku_code } }

rule_overlays:
  VehicleSKU:
    conflict: { strategy: manual_review }
    alerting: { gap_threshold: 1h }

add_sources:
  - { id: dealer-erp-api, type: api, trust_level: official, connector_type: RestApiConnector }

add_entities:
  Dealer:
    alias: 经销商
    cognitive_domain: business_operation
    natural_language_definition: 汽车经销商门店，是 SKU 的销售渠道
    identity:
      fields: [dealer_code]
    properties:
      dealer_code: { type: string, supply: { kind: declared, descriptor: { declared_value: null } }, carrier: inline, shape: point }
      dealer_name: { type: string, supply: { kind: sourced, descriptor: { source_ref: dealer-erp-binding } }, carrier: inline, shape: point }
```

#### 1.2.11 L3 实例数据 — 运行时记录

引擎按 L1+L2 合并后的 Schema 采集数据，存入各底座：

```
Registry:  entity{id:"SPU_BYD_HAN_2025", type:"VehicleSPU", props:{brand:"比亚迪", series:"汉", ...}}
GraphStore: (VehicleSPU:SPU_BYD_HAN_2025) --has_sku--> (VehicleSKU:SKU_HAN_25_EV_506)
RAGFlow:   doc{id:"doc_byd_han_brochure", content:"官方宣传册全文..."}
OBS:       file{path:"raw/brand-official/byd-han-2025-brochure.pdf"}
```

#### 1.2.12 四层加载流程

```mermaid
graph LR
    subgraph 启动
        Boot[引擎启动] --> LoadL0[① 初始化 L0 内置注册表<br/>Type/Pipeline/Storage/Rule]
        LoadL0 --> LoadL1[② 加载 L1 行业包<br/>解析 YAML + 执行扩展注册]
        LoadL1 --> LoadL2[③ 加载 L2 客户包<br/>合并 overlay + 校验]
        LoadL2 --> Project[④ 投影运行时视图<br/>Scheduler/Validator/Router/Reasoner]
    end

    subgraph 运行
        Project --> Run[⑤ 各组件按注册表执行<br/>不理解业务语义]
    end
```

### 1.3 实体 · 业务对象 (Entity Type Meta-Schema)

本体采用**语义驱动 + 引擎投影**设计。每个实体类型是一个自描述单元，携带自然语言定义（供 LLM 理解）、身份规则、生命周期状态机、不变式约束、属性声明和关系声明。引擎按需投影出调度视图、校验视图、存储路由视图。

#### 1.3.1 实体类型定义规范

```yaml
# ═══════════════════════════════════════════════════════════════
# L0 实体类型元模型 — 每个 entity_type 的完整 Schema
# ═══════════════════════════════════════════════════════════════
EntityTypeMetaSchema:

  # ─── 基础标识 ───
  name:                        # [必填] 实体类型名（英文 snake_case）
    type: string
  alias:                       # [必填] 中文别名（用于展示和 LLM 理解）
    type: string
  natural_language_definition: # [必填] 自然语言定义（注入 LLM prompt）
    type: text
    description: |
      用自然语言描述该实体"是什么、用来干什么、和其他实体什么关系"。
      引擎组装推理 prompt 时直接注入此字段，使 LLM 无需行业预训练即可理解实体语义。
  cognitive_domain:             # [必填] 认知域单值归属
    type: enum
    values: [management_architecture, business_operation, shared_foundation]
    description: |
      标识该实体类型在业务版图中的默认认知域，用于认知中心投影"管理架构 / 业务运营 / 共用基础"分区、角色默认视角和治理路由。
      cognitive_domain 是分类元数据，不是 EntityType、Entity、父子层级或关系边；不参与实例化，不表达跨域引用。
      跨域协同必须通过 relations 表达，不能用多个 cognitive_domain 或手工顶层节点表达。

  # ─── 身份规则 ───
  identity:
    type: object
    properties:
      fields: list[string]     # [必填] 构成唯一身份的属性组合
      match_strategy: enum     # [exact, fuzzy, composite] 默认 exact
      dedup_window: string     # 去重时间窗口（如 24h）

  # ─── 生命周期状态机 ───
  lifecycle:
    type: object
    description: |
      状态归属实体：状态是本实体的生命周期切面，不建独立状态节点（与对象自带 lifecycle 的做法一致）。
      transitions 的 trigger 通常是事件（见 [事件实体]）——状态转移由事件驱动，转移留痕进溯源，
      使"哪个事件触发了哪次转移"可回溯，而状态不被抬成顶层节点。
    properties:
      sync_state: list[enum]       # 同步状态轨 [pending, active, stale, expired]
      quality_state: list[enum]    # 质量状态轨 [draft, pending_review, approved, rejected]
      business_state: list[enum]   # 业务状态轨（行业自定义）
      transitions: list[object]    # 状态转换规则
        # - { from: "quality:draft", to: "quality:approved", trigger: validator_pass }
        # - { from: "business:submitted", to: "business:approved", trigger: event:ExpenseApproved }

  # ─── 实体级不变式 ───
  invariants:
    type: list[object]
    description: |
      跨属性约束，Validator 入库前强制校验。
      单属性 validation 是 invariants 的退化形式。
    item_schema:
      name: string             # 不变式名称
      expression: string       # 布尔表达式（引用属性名）
      severity: enum           # [error, warning] error=拒绝入库, warning=标记审核

  # ─── 属性声明 ───
  properties:
    type: map[string, PropertyMetaSchema]   # 见 PropertyMetaSchema 定义

  # ─── 供给者绑定（SourceBinding 的容器，承载 sourced 属性的供给者）───
  bound_sources:
    type: list[SourceBindingMetaSchema]      # 见 供给者元模型
    description: |
      本实体类型可用的供给者集合。属性 supply.kind=sourced 时，其 descriptor.source_ref
      指向本列表里的一个 SourceBinding（且该 binding 的 binds_entity = 本实体，见 I1/I2）。
      一个实体可挂多个供给者，但每个供给者不跨对象；跨对象的聚合装配映射不在此处，
      下沉到 [采集适配] 的装配脚本层。

  # ─── 关系声明 ───
  relations:
    type: list[object]
    item_schema:
      target: string           # 目标实体类型名
      type: string             # 关系类型名（如 belongs_to, has_sku, eligible_for）
      cardinality: enum        # [one_to_one, one_to_many, many_to_one, many_to_many]
      properties: list[string] # 关系上的属性（如 overlap_score）

  # ─── 关联事理 ───
  logic:
    type: list[object]
    item_schema:
      id: string               # 事理 ID
      intent: text             # [必填] 自然语言判断意图（一等真相）
      logic_type: enum         # [validation, calculation, inference, risk, trigger]
      resolution:              # 裁决方式：reasoning 基线 / deterministic 结晶
        kind: enum             # [reasoning, deterministic, hybrid, model, orchestrated]
      expression: string       # intent 结晶后的确定性表达式（可选）
      on_conflict: enum        # [reasoning_wins, deterministic_wins, deterministic_wins_and_flag, manual_review]
```

#### 1.3.2 属性承载与物化决策

属性声明面向业务语义，不直接暴露底层存储选择。pack 作者只声明这个值的**类型、来历、形态**（type × supply × carrier × shape）；引擎据此派生承载谱系、落地底座、刷新时钟和读写策略。这样 mapping 只负责把外部字段映射到目标属性，不需要理解 MySQL、OBS、RAGFlow、向量库或读时穿透细节。

业务侧不声明 `storage`、`property_cell`、底层存储种类（registry/ragflow/obs/tsdb/graphstore）等物理分类——这些是引擎由四轴派生的结果（见 落地底座由四轴派生）。

**物化程度也默认派生**：`carrier=inline → snapshot_with_passthrough`（cell 存快照 + SourceBinding 保留源系统直达）；`carrier=ref → passthrough`（只存定位器，读时穿透）。常规读取走快照以保证稳定、可解释、可推理；用户核对实时源值时再穿透；后台刷新把源值同步回快照。

只有一种情况要**显式覆盖** `materialization`：四轴推不出的治理意图。两个四轴完全相同的属性，仍可能因合规或实时要求需要不同物化——这一位信息四轴里没有，必须显式声明：

| 物化策略 | 含义 | 何时需要显式声明 |
|---|---|---|
| `snapshot_with_passthrough` | 快照 + 源系统直达 | carrier=inline 的默认，通常不写 |
| `passthrough` | 只存绑定，读时穿透 | 合规/隐私禁止复制存储；或必须看到源系统实时态、不接受快照 |
| `snapshot` | 只保留平台快照 | 源系统不可实时访问、只需留存历史判断依据 |

```yaml
properties:
  # 合规禁止复制存储 → 显式覆盖 passthrough（四轴推不出这个意图）
  crm_owner_name:
    type: string
    supply: { kind: sourced, descriptor: { source_ref: crm-binding } }
    carrier: inline
    shape: point
    materialization: passthrough

  # carrier=inline 默认就是 snapshot_with_passthrough，无需声明 materialization
  customer_risk_level:
    type: enum
    supply: { kind: sourced, descriptor: { source_ref: risk-binding } }
    carrier: inline
    shape: point
```

#### 1.3.3 完整实体示例（汽车 SPU）

以下展示改造后的实体定义，体现 supply（来历）、bound_sources（供给者绑定）、natural_language_definition、invariants、resolution（裁决方式）五大新模式：

```yaml
entity: VehicleSPU
alias: 车型SPU
cognitive_domain: business_operation
natural_language_definition: |
  一款车型的标准产品单元（Standard Product Unit），代表同一车系下的特定年款。
  由品牌+车系+年款唯一确定。
  SPU 是价格区间、动力类型、评测、政策的挂载主体，是用户问答的核心对象。
  一个 SPU 下有多个 SKU（具体配置的可购买单元）。

identity:
  fields: [brand, series, year]
  match_strategy: exact
  dedup_window: 24h

lifecycle:
  sync_state: [pending, active, stale, expired]
  quality_state: [draft, pending_review, approved, rejected]
  business_state: [pre_sale, on_sale, discontinued]
  transitions:
    - { from: "quality:draft", to: "quality:approved", trigger: validator_pass }
    - { from: "quality:draft", to: "quality:pending_review", trigger: anomaly_detected }
    - { from: "business:on_sale", to: "business:discontinued", trigger: official_announce }

invariants:
  - name: 在售车必须有价格
    expression: "business_state = 'on_sale' implies price_range IS NOT NULL"
    severity: error
  - name: SKU数量一致性
    expression: "sku_count = COUNT(relations.has_sku)"
    severity: warning

properties:
  # --- sourced + point（来自品牌官方系统的低频结构值）→ 引擎派生落 Registry ---
  brand:
    type: string
    supply: { kind: sourced, descriptor: { source_ref: brand-official-binding } }
    carrier: inline
    shape: point
    display: { label: 品牌, visibility: public }
  series:
    type: string
    supply: { kind: sourced, descriptor: { source_ref: brand-official-binding } }
    carrier: inline
    shape: point
    display: { label: 车系, visibility: public }
  year:
    type: int
    supply: { kind: sourced, descriptor: { source_ref: brand-official-binding } }
    carrier: inline
    shape: point
    validation: { min: 2000, max: 2030 }
    display: { label: 年款 }
  powertrain_types:
    type: list
    supply: { kind: sourced, descriptor: { source_ref: brand-official-binding } }
    carrier: inline
    shape: point
    display: { label: 动力类型 }

  # --- sourced + point（行业平台供给的价格区间）---
  price_range:
    type: json
    supply: { kind: sourced, descriptor: { source_ref: industry-platform-binding } }
    carrier: inline
    shape: point
    inference: { queryable: true, comparable: true }
    display: { label: 价格区间, format: "{min/10000}~{max/10000}万" }
  sku_count:
    type: int
    supply: { kind: sourced, descriptor: { source_ref: brand-official-binding } }
    carrier: inline
    shape: point
    display: { label: 在售配置数 }

  # --- stateful（状态机随事件转移，转移定义在实体 lifecycle）---
  sale_status:
    type: enum
    supply: { kind: stateful, descriptor: { state_machine_ref: vehicle_spu_business } }
    carrier: inline
    shape: point
    values: [pre_sale, on_sale, discontinued]
    index_hint: virtual_column
    graph_projection: { enabled: true, sync_on: write }
    display: { label: 销售状态, visibility: public }

  # --- relational（投影自他对象，不持独立值）→ 引擎派生落 GraphStore ---
  brand_id:
    type: string
    supply: { kind: relational, descriptor: { relates_to: vehicle_brand, projection: id } }
    carrier: inline
    shape: point
    display: { label: 所属品牌 }

  # --- derived（引擎按一等事理计算，property 只持 logic_ref）---
  value_score:
    type: float
    supply: { kind: derived, descriptor: { logic_ref: RULE-CALC-SPU-VALUE } }
    carrier: inline
    shape: point
    display: { label: 综合评分, format: "{value}分" }
    inference: { queryable: true, comparable: true, aggregatable: true }

  # --- 长文本（UGC 评测，sourced）→ type=text 引擎派生落 RAGFlow ---
  series_review_summary:
    type: text
    supply: { kind: sourced, descriptor: { source_ref: ugc-social-binding } }
    carrier: inline
    shape: point
    trust: { level: ugc, auto_approve: false }
    display: { label: 车系评测摘要 }

  # --- 文件（采集时已物化进 OBS，object_ref）→ 引擎派生落 OBS ---
  official_brochure:
    type: file
    supply: { kind: sourced, descriptor: { source_ref: brand-official-binding, timing: materialized } }
    carrier: ref
    shape: object_ref
    lifecycle: { ttl: permanent }
    display: { label: 官方宣传册 }

# 供给者绑定：本实体可用的 SourceBinding 集合（property.supply.descriptor.source_ref 指向这里）
bound_sources:
  - key: brand-official-binding
    provider_type: system
    binds_entity: vehicle_spu
    descriptor: { connector_ref: brand-official-api, timing: materialized }
    field_map:
      brand_name:      brand
      series_name:     series
      model_year:      year
      powertrains:     powertrain_types
      active_sku_num:  sku_count
      brochure_url:    official_brochure
    identity_map: { brand_name: brand, series_name: series, model_year: year }
  - key: industry-platform-binding
    provider_type: system
    binds_entity: vehicle_spu
    descriptor: { connector_ref: industry-platform-api, timing: materialized }
    field_map: { price_band: price_range }
    identity_map: { brand_name: brand, series_name: series, model_year: year }
  - key: ugc-social-binding
    provider_type: system
    binds_entity: vehicle_spu
    descriptor: { connector_ref: ugc-social-crawler, timing: materialized }
    field_map: { review_digest: series_review_summary }
    identity_map: { brand_name: brand, series_name: series, model_year: year }

relations:
  - { target: vehicle_brand, type: belongs_to, cardinality: many_to_one }
  - { target: vehicle_sku, type: has_sku, cardinality: one_to_many }
  - { target: vehicle_spu, type: competes_with, cardinality: many_to_many, properties: [overlap_score, segment] }
  - { target: subsidy_policy, type: eligible_for, cardinality: many_to_many }

logic:
  - id: RULE-CALC-SPU-VALUE
    intent: 按续航、价格与配置数量综合评估车型价值
    logic_type: calculation
    resolution: { kind: deterministic }
    expression: "AVG(skus.range_km) * 0.3 + (500000 - price_range.min) / 10000 * 0.4 + sku_count * 0.3"

  - id: RULE-SPU-SUBSIDY-CHECK
    logic_type: inference
    resolution: { kind: hybrid }
    intent: |
      判断该车型是否符合新能源补贴条件：
      1. 动力类型包含纯电或插混
      2. 至少一个 SKU 纯电续航 >= 300km
      3. 最低配置指导价 <= 33.8万元
      4. 在工信部推荐目录中
    expression: |
      ('纯电' IN powertrain_types OR '插混' IN powertrain_types)
      AND EXISTS(skus WHERE range_km >= 300)
      AND price_range.min <= 338000
    on_conflict: reasoning_wins

  conflict: { strategy: trust_then_recency, priority: [official, industry, ugc] }
  alerting: { gap_threshold: 3d, channel: feishu }
```

```yaml
# ═══════════════════════════════════════════════════════════════
# SKU — 具体配置（Stock Keeping Unit）
# ═══════════════════════════════════════════════════════════════
entity: VehicleSKU
alias: 车型SKU
natural_language_definition: |
  一款车型的具体可购买配置单元。由 SPU + 配置编码唯一确定。
  SKU 承载精确价格、库存、续航等差异化属性。
  用户问"汉EV 506公里版多少钱"命中的是 SKU。

identity:
  fields: [spu_id, sku_code]
  match_strategy: exact

lifecycle:
  sync_state: [pending, active, stale, expired]
  quality_state: [draft, pending_review, approved, rejected]
  business_state: [on_sale, sold_out, discontinued]

invariants:
  - name: 成交价不超过指导价
    expression: "actual_price_yuan <= guide_price_yuan"
    severity: warning
  - name: 纯电必须有续航
    expression: "powertrain = 'EV' implies range_km IS NOT NULL"
    severity: error
  - name: 库存非负
    expression: "inventory >= 0"
    severity: error

properties:
  # --- sourced + point（品牌官方系统供给的结构值）→ 引擎派生落 Registry ---
  sku_code:
    type: string
    supply: { kind: sourced, descriptor: { source_ref: brand-official-binding } }
    carrier: inline
    shape: point
    display: { label: SKU编码 }
  sku_name:
    type: string
    supply: { kind: sourced, descriptor: { source_ref: brand-official-binding } }
    carrier: inline
    shape: point
    display: { label: 配置名称 }
  powertrain:
    type: enum
    supply: { kind: sourced, descriptor: { source_ref: brand-official-binding } }
    carrier: inline
    shape: point
    values: [EV, DM-i, DM-p, PHEV, ICE]
    index_hint: virtual_column
    display: { label: 动力类型 }
  range_km:
    type: int
    supply: { kind: sourced, descriptor: { source_ref: brand-official-binding } }
    carrier: inline
    shape: point
    validation: { min: 50, max: 2000 }
    index_hint: range
    display: { label: 续航里程, unit: km }
    inference: { queryable: true, comparable: true, aggregatable: true }
  trim_level:
    type: enum
    supply: { kind: sourced, descriptor: { source_ref: brand-official-binding } }
    carrier: inline
    shape: point
    values: [舒适型, 豪华型, 尊贵型, 旗舰型, 智驾型]
    display: { label: 配置等级 }

  # --- sourced + point（官方指导价，低频但有上游）---
  guide_price_yuan:
    type: int
    supply: { kind: sourced, descriptor: { source_ref: brand-official-binding } }
    carrier: inline
    shape: point
    validation: { min: 50000, max: 5000000 }
    trust: { level: official, auto_approve: true }
    anomaly:
      threshold: 0.15
      threshold_abs: 30000
      min_base: 50000
    index_hint: range
    display: { label: 指导价, unit: 元, format: "¥{value}" }
    inference: { queryable: true, comparable: true, aggregatable: true }

  # --- sourced + point（高频快照值：成交价/库存/颜色，由行业/经销商系统频繁刷新）---
  actual_price_yuan:
    type: int
    supply: { kind: sourced, descriptor: { source_ref: industry-platform-binding, timing: materialized } }
    carrier: inline
    shape: point
    trust: { level: industry, conflict_strategy: latest_wins }
    display: { label: 成交价, unit: 元, format: "¥{value}" }
    inference: { queryable: true, comparable: true, aggregatable: true }
  inventory:
    type: int
    supply: { kind: sourced, descriptor: { source_ref: dealer-system-binding, timing: materialized } }
    carrier: inline
    shape: point
    trust: { level: industry, conflict_strategy: latest_wins }
    validation: { min: 0 }
    display: { label: 库存, unit: 辆 }
  available_colors:
    type: list
    supply: { kind: sourced, descriptor: { source_ref: dealer-system-binding, timing: materialized } }
    carrier: inline
    shape: point
    display: { label: 可选颜色 }

  # --- relational ---
  spu_id:
    type: string
    supply: { kind: relational, descriptor: { relates_to: vehicle_spu, projection: id } }
    carrier: inline
    shape: point
    display: { label: 所属SPU }

bound_sources:
  - key: brand-official-binding
    provider_type: system
    binds_entity: vehicle_sku
    descriptor: { connector_ref: brand-official-api, timing: materialized }
    field_map:
      config_code:   sku_code
      config_name:   sku_name
      powertrain:    powertrain
      nedc_range:    range_km
      trim:          trim_level
      msrp:          guide_price_yuan
    identity_map: { spu_ref: spu_id, config_code: sku_code }
  - key: industry-platform-binding
    provider_type: system
    binds_entity: vehicle_sku
    descriptor: { connector_ref: industry-platform-api, timing: materialized }
    field_map: { deal_price: actual_price_yuan }
    identity_map: { spu_ref: spu_id, config_code: sku_code }
  - key: dealer-system-binding
    provider_type: system
    binds_entity: vehicle_sku
    descriptor: { connector_ref: dealer-erp-api, timing: materialized }
    field_map: { stock_qty: inventory, colors: available_colors }
    identity_map: { spu_ref: spu_id, config_code: sku_code }

relations:
  - { target: vehicle_spu, type: belongs_to, cardinality: many_to_one }
  - { target: vehicle_recall, type: has_recall, cardinality: one_to_many }

logic:
  conflict: { strategy: latest_wins }
  alerting: { gap_threshold: 2h, channel: feishu }
```

#### 1.3.4 引擎行为由 type × supply × carrier × shape 派生

`semantic_kind` 已退役（见 [属性来历声明原则]）。引擎需要的冲突 / 缓存 / 异常检测 / 存储路由行为，不再要 pack 作者手填一根与 `supply` 打架的冗余枚举，而是由 `[ type × supply.kind × carrier × shape ]` 的复合签名联合推导：

| supply.kind × shape | 冲突策略 | 缓存策略 | 异常检测 | 派生底座 |
|---------------------|---------|---------|---------|---------|
| **declared**（值写死 pack） | manual_review（变化即异常） | 长缓存（随 pack 版本） | 任何变化都告警 | registry |
| **sourced + point**（低频结构值） | trust_then_recency | 中缓存（按 type 控） | 按 anomaly 配置 | registry |
| **sourced + series_ref**（高频时序） | latest_wins（短路） | 不缓存原值（读时桥接） | 宽松阈值 | TSDB（仅存定位器） |
| **sourced + object_ref**（不可变文件） | 不冲突（物化即定版） | 按 ref_id（不可变） | 不适用 | OBS（仅存定位器） |
| **derived** | 不冲突（引擎计算） | 按依赖属性失效 | 不适用 | registry |
| **relational** | 跟随目标实体 | 跟随目标实体 | 不适用 | graphstore |
| **stateful** | 只合法事件转移 | 中缓存（1h~24h） | 按 anomaly 配置 | registry + graph_projection |

```python
# 引擎按复合签名自动选择冲突策略（L0 内置逻辑，不再读 semantic_kind）
def resolve_conflict_strategy(prop: PropertyDef) -> str:
    # 属性显式声明优先
    if prop.trust and prop.trust.conflict_strategy:
        return prop.trust.conflict_strategy
    # 否则按 supply.kind × shape 派生
    kind, shape = prop.supply.kind, prop.shape
    if kind == "declared":               return "manual_review"
    if kind == "derived":                return "no_conflict"
    if kind == "relational":             return "follow_target"
    if kind == "stateful":               return "state_machine_only"
    if kind == "sourced":
        if shape == "series_ref":        return "latest_wins"
        if shape == "object_ref":        return "no_conflict"
        return "trust_then_recency"      # sourced + point
    return "manual_review"               # none：缺口，不产事实
```

#### 1.3.5 查询场景验证

| 用户问题 | 命中实体 | 查询路径 |
|---------|---------|---------|
| "比亚迪汉多少钱" | VehicleSPU | → price_range: 16.58~22.58万 |
| "比亚迪汉纯电版有哪些" | VehicleSKU | → WHERE spu_id=SPU_BYD_HAN_2025 AND powertrain='EV' → 2条 |
| "续航700以上的汉" | VehicleSKU | → WHERE range_km >= 700 → SKU_HAN_25_EV_701 |
| "比亚迪汉有现车吗" | VehicleSKU | → SUM(inventory) WHERE spu_id=... → 46台 |
| "汉EV和Model 3哪个好" | VehicleSPU | → competes_with 关系 + SKU 属性聚合对比 |
| "汉DM-i 200公里版多少钱" | VehicleSKU | → 精确命中 SKU_HAN_25_DMI_200 → 225,800 |

#### 1.3.6 GraphStore 关系拓扑

```
VehicleBrand(比亚迪)
    └── belongs_to ←── VehicleSPU(SPU_BYD_HAN_2025)
                            ├── has_sku ──→ VehicleSKU(SKU_HAN_25_EV_506)
                            ├── has_sku ──→ VehicleSKU(SKU_HAN_25_EV_701)
                            ├── has_sku ──→ VehicleSKU(SKU_HAN_25_DMI_125)
                            ├── has_sku ──→ VehicleSKU(SKU_HAN_25_DMI_200)
                            ├── competes_with ──→ VehicleSPU(SPU_TESLA_MODEL3_2025)
                            └── eligible_for ──→ SubsidyPolicy(广东新能源补贴)
```

### 1.4 属性 · 值对象 (Property Meta-Schema)

每个属性是一个自描述单元，携带语义身份、来历（supply）和消费规则。以下是属性元模型的形式化定义：

```yaml
# 属性元模型定义 — 每个 property 的完整 Schema
PropertyMetaSchema:
  # ─── 基础类型 ───
  type:                    # [必填] 数据类型
    enum: [int, float, string, text, enum, bool, date, datetime, json, file, url, list]

  # ─── 来历（supply · 一等轴，由 [属性来历声明原则] 约束）───
  supply:                  # [必填] 值由谁供给。按 kind 判别的联合，meta-schema 固定六支
    kind:
      enum: [declared, sourced, derived, relational, stateful, none]
      description: |
        declared   — 值直接写在 pack，无上游供给者（主力：SOP 文本、权重、编码、序号）
        sourced    — 由一个供给者（人或系统）供给，descriptor 持 source_ref 指向 SourceBinding
        derived    — 引擎按一等事理计算，descriptor 持 logic_ref 指向 LogicDef
        relational — 投影自他对象，descriptor 持 relates_to
        stateful   — 状态机随事件转移，descriptor 持 state_machine_ref 指向实体级状态机
        none       — 已识别但来历未接的缺口；不得产 verified 事实（知识飞轮 gap）
    descriptor:            # 按 kind 取一支，一律是指针/值，严禁内联 expr/transitions/field
      when declared:   { declared_value: <value> }         # 值即在 pack，pack 即变更权威
      when sourced:    { source_ref: <SourceBinding key>, timing?: [materialized, on_demand] }
      when derived:    { logic_ref: <LogicDef id> }          # 计算逻辑/依赖/窗口在 LogicDef，不内联
      when relational: { relates_to: <EntityType>, projection: string }
      when stateful:   { state_machine_ref: <实体级状态机 id> }  # 转移在实体级状态机，不内联
      when none:       { }
    note: |
      supply 是属性定义层的来历轴，与实例值运行期的 entity_provenance（事实溯源记录）分属两层。
      semantic_kind 已退役：引擎的冲突/缓存/异常/路由行为由 [type × supply.kind × carrier × shape] 派生，
      不再要 pack 作者手填行为枚举。declared 是值写死 pack、无供给者的主力来历，不要并进 sourced；
      `sourced` 才把专家经验与 data API 统一为供给者——property 只持 source_ref，
      碳基/硅基下沉为 SourceBinding.provider_type。字段映射的单一真相在 SourceBinding.field_map。

  carrier:                 # [必填] inline=进语义层是事实；ref=只回钻，永不直接成事实
    enum: [inline, ref]

  shape:                   # [必填] 值的形状（与 supply.kind 强耦合）
    enum: [point, windowed, series_ref, object_ref]
    description: |
      point      → 单个当前值，任意 kind
      windowed   → 锁定 kind=derived，其 logic_ref 事理带 window 声明
      series_ref → 锁定 kind=sourced + provider_type=system + timing=on_demand + carrier=ref（TSDB）
      object_ref → 锁定 kind=sourced + provider_type=system + timing=materialized + carrier=ref（OBS 不可变文件）

  # ─── 物化策略（可选覆盖，存哪里由引擎派生）───
  # 属性不声明 storage。落地底座（registry/ragflow/obs/graphstore/tsdb）是引擎
  # 由 [type × supply.kind × carrier × shape] 派生的结果，不是 pack 作者手填的字段。
  # 详见 存储路由 — 引擎派生。
  materialization:         # [可选] 物化程度覆盖；默认由 carrier 派生
    enum: [snapshot, passthrough, snapshot_with_passthrough]
    description: |
      默认值由 carrier 派生：carrier=inline → snapshot_with_passthrough；carrier=ref → passthrough。
      只在四轴派生不出的治理意图下才显式覆盖（这两种意图四轴里没有这一位信息）：
        - 合规/隐私禁止复制存储 → passthrough（只留 SourceBinding 直达，不落快照）
        - 必须看到源系统实时态、不接受快照 → passthrough
      其余情况留空，让引擎按 carrier 取默认。

  # ─── 校验规则（怎么验）───
  validation:              # [可选] 入库前校验
    type: object
    properties:
      min: number          # 最小值
      max: number          # 最大值
      lte_field: string    # 小于等于另一字段
      gte_field: string    # 大于等于另一字段
      regex: string        # 正则匹配
      enum_values: list    # 枚举白名单
      required: bool       # 是否必填（默认 false）
      custom: string       # 自定义校验函数名

  # ─── 生命周期（活多久）───
  lifecycle:               # [可选] 属性级生命周期
    type: object
    properties:
      ttl: string          # 过期时间（30d, 180d, permanent）
      archive_policy: enum # [delete, cold_storage, keep_metadata]

  # ─── 信任与冲突（信谁的）───
  trust:                   # [可选] 属性级信任覆盖（默认继承实体级规则）
    type: object
    properties:
      level: enum          # [official, industry, ugc, computed]
      auto_approve: bool   # 是否自动通过审核
      conflict_strategy: enum  # [trust_then_recency, latest_wins, manual_review]

  # ─── 展示与消费（怎么用）───
  display:                 # [可选] 前端展示提示
    type: object
    properties:
      label: string        # 中文显示名
      unit: string         # 单位（元, km, %, 天）
      format: string       # 格式化模板（如 "¥{value}"）
      visibility: enum     # [public, internal, agent_only]

  # ─── 枚举类型专用 ───
  values:                  # [type=enum 时必填] 枚举值列表
    type: list[string]

  # ─── 推理标注 ───
  inference:               # [可选] 该属性是否参与推理
    type: object
    properties:
      queryable: bool      # 是否可被 Agent 直接查询（默认 true）
      comparable: bool     # 是否可用于对比分析（默认 false）
      aggregatable: bool   # 是否可聚合统计（默认 false）

  # ─── 索引与投影 ───
  index_hint:              # [可选] 声明式索引策略，引擎自动同步到 ClickHouse 宽表
    type: enum             # [none, virtual_column, range, fulltext]
    description: |
      none           — 不建索引（默认，低频查询属性，仅存 MySQL JSON）
      virtual_column — 同步到 ClickHouse 宽表列（高频等值过滤）
      range          — 同步到 ClickHouse 宽表列 + 范围索引（数值型范围查询）
      fulltext       — 同步到 ClickHouse 宽表列 + 全文索引（中文分词搜索）

  graph_projection:        # [可选] 是否复制到 GraphStore 节点属性
    type: object
    properties:
      enabled: bool        # 是否投影到图节点（默认 false）
      sync_on: enum        # [write, periodic] 同步时机
      consistency: enum    # [eventual] 一致性级别（当前仅支持最终一致）
```

#### 1.4.1 属性字段分类

| 分类 | 字段 | 必填 | 决定什么 |
|------|------|------|---------|
| **类型** | `type` | ✅ | 数据类型、校验基线 |
| **来历** | `supply.kind` + `descriptor` | ✅ | 值由谁供给、谁有变更权威；引擎行为由 type×supply×carrier×shape 派生 |
| **形态** | `carrier`, `shape` | ✅ | 是否成事实（inline/ref）、值是点/窗/序列/文件 |
| **物化** | `materialization` | ❌ | 物化程度覆盖（默认按 carrier 派生）；落地底座由引擎派生，**不声明** |
| **校验** | `validation` | ❌ | 入库前数据质量门控 |
| **生命周期** | `lifecycle` | ❌ | 过期策略、归档策略 |
| **信任** | `trust` | ❌ | 冲突解决、审核策略 |
| **展示** | `display` | ❌ | Agent 回答时的格式化 |
| **推理** | `inference` | ❌ | 是否参与推理引擎 |
| **索引** | `index_hint` | ❌ | 声明式索引策略（虚拟列/范围/全文） |
| **图投影** | `graph_projection` | ❌ | 是否复制到 GraphStore 节点属性 |

> 属性**不声明 storage**——存哪个底座是引擎由 `type × supply.kind × carrier × shape` 派生的结果（见 存储路由 — 引擎派生）。物理供给链路（连接器、采集管道、刷新频率）不在 property，归 `SourceBinding` → `Connector`；字段映射的单一真相在 `SourceBinding.field_map`。`derived` 的计算事理在 `LogicDef`、`stateful` 的转移在实体级状态机——property 只持 `logic_ref` / `state_machine_ref` 指针。

#### 1.4.2 落地底座由四轴派生

属性不声明 `storage`。落地底座是引擎读 `type × supply.kind × carrier × shape` 派生的结果——pack 作者声明语义，引擎决定物理。这里有**两层、三段**，分清就不复杂：

```mermaid
graph LR
    subgraph 声明的四轴 [声明的四轴 · 语义]
        A1["type=标量<br/>+ carrier=inline + shape=point"]
        A2["type=text + carrier=inline"]
        A3["type=file 或 shape=object_ref"]
        A4["shape=series_ref"]
        A5["supply.kind=relational"]
    end

    subgraph 逻辑底座种类 [引擎派生的逻辑底座种类 · 稳定枚举]
        K1[registry]
        K2[ragflow]
        K3[obs]
        K4[tsdb]
        K5[graphstore]
    end

    subgraph 物理实现 [StorageRegistry 绑定的 adapter · 按规格可换]
        P1[(MySQL / TiDB ...)]
        P2[(RAGFlow / 向量库 ...)]
        P3[(MinIO / S3 ...)]
        P4[(MySQL时序表 / VictoriaMetrics ...)]
        P5[(MySQL邻接表 / FalkorDB ...)]
    end

    A1 --> K1 -->|adapter| P1
    A2 --> K2 -->|adapter| P2
    A3 --> K3 -->|adapter| P3
    A4 --> K4 -->|adapter| P4
    A5 --> K5 -->|adapter| P5
```

**两层的分工**：

- **派生层**（四轴 → 逻辑底座种类）：纯语义，跨规格永不变。`type=text` 永远派生到 `ragflow` 这个**种类**，与它背后跑什么无关。
- **adapter 层**（逻辑种类 → 物理实现）：就是 L0 的 `StorageRegistry`（见 注册制扩展）。`StorageRegistry.register("ragflow", XxxAdapter())` 决定 `ragflow` 这个种类实际落到哪。换存储 = 换这里注册的 adapter，**派生规则与本体契约一行不动**。

**小 / 中 / 大规格 = 换 adapter 注册，不动声明**：

| 逻辑种类 | 小规格（当前） | 中规格 | 大规格 |
|---|---|---|---|
| registry（实例/点值） | SQLite（JSON-first） | MySQL 读写分离 | TiDB / 分库分表 |
| tsdb（时序） | SQLite 时序表 | VictoriaMetrics | InfluxDB / TDengine 集群 |
| graphstore（关系实例） | SQLite 邻接表（递归 CTE） | FalkorDB | Neo4j 集群 |
| ragflow（RAG/语义） | RAGFlow（经 dintal-km） | RAGFlow | 分布式向量库 |
| obs（文件） | OBS / 数据湖 | OBS / MinIO | S3 / 对象存储集群 |

> 为什么不复杂：**规格是部署/ops 配置，绝不进四轴、绝不进本体契约**——这是"业务不声明物理"原则的延伸，pack 作者和业务方永远看不到规格。守住一条纪律即可：adapter 接口用语义操作（写事实 / 按 ID 取 / 邻居查询 / 范围查询 / 全文检索）定义，不泄漏存储方言。能力差异（如小规格无原生图遍历）由对应 adapter 在内部降级模拟（邻接表上跑 1–2 跳邻居），这点复杂度关在 adapter 内，不外泄到契约。

##### 1.4.2.1 小规格选型（当前阶段）

小规格**不是把一切塞进一个库**，而是按"该用什么底座做什么"切分——结构化的本体实例数据进 SQLite，RAG 和文件仍走专门的库（假装它们也能塞进 SQLite，等于假装做了语义检索和对象存储，是错的）：

- **SQLite ← 结构化本体实例数据**：普通点值（registry）、时序（tsdb）、关系实例（graphstore，邻接表 + 递归 CTE 跑 1–2 跳）。纯 Go、零 CGo（`modernc.org/sqlite`）、零独立 server。
- **RAGFlow ← RAG / 语义检索**：经 dintal-km 接入（平台约束：RAG 走 dintal-km，禁直连 RAGFlow）。小规格也不降级成全文关键词。
- **OBS / 数据湖 ← 文件**：原始证据、宣传册、音视频等大对象进对象存储或湖，ref 存回 SQLite 实例 JSON。

物理底座：**SQLite 文件 + RAGFlow(经 dintal-km) + OBS/湖**，约 3 个，而非 1 个。

**SQLite 用 JSON-first**：实体不拆固定列，props 整坨存 JSON（`json1`），新增属性零迁移；要查某属性时按 JSON path 建表达式索引，不改表结构。

```sql
CREATE TABLE entity (
  id            TEXT PRIMARY KEY,
  entity_type   TEXT NOT NULL,
  body          TEXT NOT NULL,        -- 整个实体(含 props)的 JSON 文档，不拆列
  quality_state TEXT,
  updated_at    INTEGER
);
-- 按需对某属性建表达式索引，新增属性无需 migration
CREATE INDEX idx_entity_brand ON entity(json_extract(body,'$.props.brand'));
```

**架构切分（这是对"未来全部"的承诺）**：SQLite / RAGFlow / OBS 都只是各逻辑种类在小规格的 **adapter 实现**，活在 ontology Registry 接口之下。切分纪律——

- 逻辑种类（registry/graphstore/ragflow/tsdb/obs）是稳定枚举，跨规格不变；换中大规格只换 adapter 注册（如 registry 从 SQLite 换 MySQL），**本体契约与派生规则零改动**。
- Registry 接口用语义操作定义，引擎层**禁止出现 `json_extract` / FTS5 等存储方言**——一旦泄漏，切分即破。

**JSON-first ≠ 不做强校验**：`type` / `required` / `validation`（min/max/regex/lte_field）/ 跨属性 `invariants` 一条不少，全部在本体引擎 Validator 写入前执行——校验归**契约层常驻能力**，与底层是 JSON 还是列正交。未来要在存储层再加一道（SQLite JSON Schema check、或中大规格 MySQL 列约束兜底），是某个 adapter 的自增强，接口与契约不动。


#### 1.4.3 完整属性示例（带全部元数据）

```yaml
properties:
  guide_price_yuan:
    # 基础
    type: int
    # 来历
    supply: { kind: sourced, descriptor: { source_ref: brand-official-binding } }
    carrier: inline
    shape: point
    # 校验
    validation:
      min: 50000
      max: 5000000
      required: true
    # 信任
    trust:
      level: official
      auto_approve: true
    # 展示
    display:
      label: 指导价
      unit: 元
      format: "¥{value}"
      visibility: public
    # 推理
    inference:
      queryable: true
      comparable: true
      aggregatable: true

  policy_full_text:
    # type=text → 引擎派生落 RAGFlow
    type: text
    supply: { kind: sourced, descriptor: { source_ref: gov-portal-binding } }
    carrier: inline
    shape: point
    validation:
      required: true
    trust:
      level: official
      auto_approve: true
    lifecycle:
      ttl: permanent
    display:
      label: 政策全文
      visibility: agent_only
    inference:
      queryable: true
      comparable: false

  video_raw:
    # type=file + shape=object_ref → 引擎派生落 OBS（采集时物化的不可变文件）
    type: file
    supply: { kind: sourced, descriptor: { source_ref: video-platform-binding, timing: materialized } }
    carrier: ref
    shape: object_ref
    lifecycle:
      ttl: 30d
      archive_policy: delete
    trust:
      level: ugc
      auto_approve: false
    display:
      label: 原始视频
      visibility: internal
    inference:
      queryable: false
```

#### 1.4.4 属性继承与默认值

为减少 YAML 冗余，支持实体级默认值 + 属性级覆盖：

```yaml
entity: VehicleTrim
identity: [brand, model, year, trim_name]

# 实体级默认值（所有属性继承）
defaults:
  supply: { kind: sourced, descriptor: { source_ref: brand-official-binding } }
  carrier: inline
  shape: point
  trust: { level: official, auto_approve: true }
  inference: { queryable: true }

bound_sources:
  - { key: brand-official-binding, provider_type: system, binds_entity: VehicleTrim, descriptor: { connector_ref: brand-official-api, timing: materialized }, field_map: { msrp: guide_price_yuan }, identity_map: { brand_name: brand, model_name: model, model_year: year, trim: trim_name } }
  - { key: industry-platform-binding, provider_type: system, binds_entity: VehicleTrim, descriptor: { connector_ref: industry-platform-api, timing: materialized }, field_map: { deal_price: actual_price_yuan }, identity_map: { brand_name: brand, model_name: model, model_year: year, trim: trim_name } }
  - { key: gov-portal-binding, provider_type: system, binds_entity: VehicleTrim, descriptor: { connector_ref: gov-portal-crawler, timing: materialized }, field_map: { policy_doc: policy_full_text }, identity_map: { brand_name: brand, model_name: model, model_year: year, trim: trim_name } }

properties:
  guide_price_yuan:
    type: int
    validation: { min: 50000, max: 5000000 }
    # 其余继承 defaults

  actual_price_yuan:
    type: int
    supply: { kind: sourced, descriptor: { source_ref: industry-platform-binding } }  # 覆盖 defaults.supply
    trust: { level: industry, auto_approve: false }  # 覆盖
    validation: { lte_field: guide_price_yuan }

  policy_full_text:
    type: text
    supply: { kind: sourced, descriptor: { source_ref: gov-portal-binding } }  # 覆盖；type=text 引擎派生落 RAGFlow
```

#### 1.4.5 引擎如何消费属性元数据

| 引擎组件 | 读取哪些字段 | 用途 |
|---------|------------|------|
| **Scheduler** | `bound_sources[].connector_ref` + Connector 的刷新调度 | 按 SourceBinding 聚合采集任务（不再扫属性的 source/pipeline/freshness） |
| **Crawler** | `SourceBinding.descriptor.connector_ref` → Connector | 选择连接器和采集方式 |
| **Extractor** | `type` + `validation` + `SourceBinding.field_map` | 指导 LLM 提取目标 Schema，字段按 field_map 落属性 |
| **Validator** | `validation` + `trust` | 入库前校验 + 冲突解决 |
| **Indexer** | 派生底座（`type×supply×carrier×shape`）+ `carrier` + `lifecycle` | 路由写入目标系统（carrier=ref 只存定位器）+ 设置 TTL |
| **Query Router** | 派生底座 + `type` | 查询时路由到正确存储 |
| **Reasoning Engine** | `inference` + `trust` + `supply.kind` | 判断属性是否参与推理（carrier=ref 不入）+ 置信度 |
| **Agent** | `display` + `inference` | 格式化回答 + 决定是否展示 |

#### 1.4.6 存储路由决策：引擎如何派生落地底座

属性**不声明** `storage`。一条数据该落哪个底座，是引擎读属性四轴 `type × supply.kind × carrier × shape` 派生的——pack 作者声明语义，引擎决定物理。判定规则：

| 四轴特征 | 派生底座 | 理由 |
|---------|---------|------|
| `type ∈ {int,float,string,enum,bool,date}` + `carrier=inline` + `shape=point` | Registry props JSON | 可索引、可查询、可对比 |
| `type=json`（< 16KB） | Registry props JSON | 嵌套属性，SQL JSON 查询 |
| `type=text`（长文本） + `carrier=inline` | RAGFlow | 需要分块 + 向量检索 |
| `type=file` 或 `shape=object_ref` | OBS（carrier=ref 只存定位器） | 不可变存储 + 溯源 |
| `shape=series_ref` | TSDB 虚拟视图（carrier=ref） | 时序回钻，不物化原值 |
| `supply.kind=relational` | GraphStore | 图遍历 + 路径推理 |

> 关键：上表是**派生规则**，不是声明项。`type=text` 自然落 RAGFlow，`type=file` 自然落 OBS，无需也不允许在属性上写 `storage:`。这避免了 pack 作者写出 `type=file, storage=registry` 这种绕过四轴、自相矛盾的组合。

**混合产出的拆分路由**：当一次提取同时产出多种形态（如一份政策 PDF 同时含结构化字段、全文、原始文件、关系），Indexer 按各部分的四轴特征分别路由，互不干扰：

```yaml
# 一份政策 PDF 的提取产出，按形态拆分到不同底座
extraction_result:
  structured_fields:                   # type=标量 → Registry
    policy_name: "广东省新能源汽车补贴办法"
    effective_date: "2024-01-01"
    subsidy_amount: 20000
  full_text:                           # type=text → RAGFlow
    content: "第一条 为促进新能源汽车推广应用..."   # 3000字
  raw_file:                            # type=file → OBS
    path: "raw/gov/guangdong-subsidy-2024.pdf"
  relations:                           # supply.kind=relational → GraphStore
    - { type: applies_to, target: { entity_type: VehicleTrim, filter: { energy_type: "纯电" } } }
    - { type: issued_by,  target: { entity_type: GovAgency, id: "guangdong-finance-bureau" } }
```

```mermaid
sequenceDiagram
    participant E as Extractor
    participant I as Indexer (按四轴派生底座)
    participant R as Registry
    participant RAG as RAGFlow
    participant OBS as OBS
    participant GS as GraphStore

    E->>I: 混合产出 {structured, full_text, raw_file, relations}
    I->>I: 按各部分四轴特征派生底座
    par 并行写入
        I->>R: ① structured_fields → entity.props
    and
        I->>RAG: ② full_text → 文档上传 + 分块
    and
        I->>OBS: ③ raw_file → 不可变存储
    and
        I->>GS: ④ relations → 创建边
    end
    I->>R: ⑤ 回写引用指针
    Note over R: entity.rag_refs / oss_refs / graph_node_id
```

> SourceBinding 级别可配置内容路由（如某连接器产出的 PDF 默认走 RAGFlow），但那是**采集适配层**对原始内容的处理策略，归 [采集适配]，不是属性契约。属性契约只认四轴。

### 1.5 关系 · 连接对象 (Relation Meta-Schema)

关系定义实体之间的连接。每条关系是 GraphStore 中的一条边，同时可以携带属性。

```yaml
# 关系元模型定义 — 每个 relation 的完整 Schema
RelationMetaSchema:

  # ─── 基础定义 ───
  type:                        # [必填] 关系类型名（如 has_sku, eligible_for, competes_with）
    type: string
  alias:                       # [可选] 中文别名（用于意图识别词表）
    type: string
  natural_language_definition: # [可选] 自然语言描述（注入 LLM prompt）
    type: text

  # ─── 拓扑约束 ───
  source_entity:               # [必填] 起点实体类型
    type: string
  target_entity:               # [必填] 终点实体类型
    type: string
  cardinality:                 # [必填] 基数约束
    enum: [one_to_one, one_to_many, many_to_one, many_to_many]
  direction:                   # [可选] 遍历方向语义
    enum: [outgoing, incoming, bidirectional]
    default: outgoing

  # ─── 关系属性 ───
  properties:                  # [可选] 关系上的属性（如 overlap_score, weight）
    type: list[object]
    item_schema:
      name: string
      type: enum               # [int, float, string, date]
      description: string

  # ─── 发现机制 ───
  discovery:                   # [必填] 关系如何建立
    type: object
    properties:
      mode: enum               # [explicit, rule_based, llm_inferred]
        # explicit     — 数据源直接提供（如 API 返回 spu_id）
        # rule_based   — 引擎按规则自动发现（如同品牌+同级别=竞品）
        # llm_inferred — LLM 从文本中推断
      rule: string             # mode=rule_based 时的匹配表达式
      confidence_threshold: float  # mode=llm_inferred 时的最低置信度

  # ─── 同步策略 ───
  sync:                        # [可选] 与 Registry 的同步
    type: object
    properties:
      on_source_delete: enum   # [cascade, orphan, block] 源实体删除时
      on_target_delete: enum   # [cascade, orphan, block] 目标实体删除时
      pending_edge_ttl: string # 悬挂边最大等待时间（如 1h），超时则丢弃
```

#### 1.5.1 关系示例

```yaml
relations:
  - type: has_sku
    alias: 包含配置
    source_entity: vehicle_spu
    target_entity: vehicle_sku
    cardinality: one_to_many
    discovery:
      mode: explicit           # SKU 数据中直接携带 spu_id
    sync:
      on_source_delete: cascade
      on_target_delete: orphan

  - type: competes_with
    alias: 竞品
    natural_language_definition: 同级别、同价位区间、同动力类型的竞争车型
    source_entity: vehicle_spu
    target_entity: vehicle_spu
    cardinality: many_to_many
    direction: bidirectional
    properties:
      - { name: overlap_score, type: float, description: 用户群重叠度 }
      - { name: segment, type: string, description: 竞争细分市场 }
    discovery:
      mode: rule_based
      rule: "same(energy_type) AND abs(price_range.min - target.price_range.min) < 50000"

  - type: eligible_for
    alias: 适用补贴
    source_entity: vehicle_spu
    target_entity: subsidy_policy
    cardinality: many_to_many
    discovery:
      mode: llm_inferred
      confidence_threshold: 0.8
    sync:
      on_target_delete: orphan
      pending_edge_ttl: 1h
```

### 1.6 事理 · 判断对象 (Logic Meta-Schema)

事理（logic）是本体里"做判断"的知识单元——相对于属性承载的"被判断的事实"。每条事理首先声明它的**判断意图**（intent，自然语言，可被智能直接理解执行），再声明它**如何被裁决**（resolution）：默认由智能推理作出，确定性表达式只是它稳定后可结晶出的廉价子集。

> **AI-native 命名（见 [AI-native 原生设计原则]）**：这个构件不叫 `rule`。`rule` 是确定性/规则引擎时代的退化词，会诱导作者先写 if-then、把 AI 推理当成挂在旁边的特例。我们借业界已普及的 `logic` 一词（省认知普及成本），但重灌其默认：**logic 默认是智能裁决的事理，reasoning 是基线，deterministic 是结晶态。**

```yaml
# 事理元模型定义 — 每个 logic 单元的完整 Schema
LogicMetaSchema:

  # ─── 基础定义 ───
  id:                          # [必填] 事理唯一 ID（如 LOGIC-SUBSIDY-ELIGIBILITY）
    type: string
  name:                        # [必填] 事理名称
    type: string
  description:                 # [可选] 事理说明
    type: text

  # ─── 判断意图（AI-native 一等字段：事理首先是可被智能理解执行的意图）───
  intent:                      # [必填] 用自然语言描述"要判断什么"，是事理的本体；表达式是它的可选结晶产物
    type: text
    description: |
      事理的第一性表达。智能裁决（resolution.kind=reasoning）直接执行此意图；
      确定性裁决（deterministic）是把此意图固化成 expression 后的优化态，意图仍是真相源。

  # ─── 来历（supply · 事理也是携带来历的一等对象，对称于属性 supply）───
  supply:                      # [必填] 这条事理由谁供给、谁有变更权威。只承载来历/归属，规则体仍在下面的 expression/template
    kind:
      enum: [declared, expert, learned, sourced]
      description: |
        declared — 架构师写死在 pack 的契约级硬约束 / 不变式（主力，如「成交价≤指导价」）。无具名上游，pack 即权威
        expert   — 具名领域专家口述的 SOP 启发式（如纠偏规则）。可追溯是谁、可被标记后来被证伪
        learned  — 知识飞轮从运行信号里学出的新规则。必须先过 review 才可信（对称于候选事实过 TrustGate）
        sourced  — 从监管 / 合规系统同步的规则（少数），descriptor 持 source_ref 指向 SourceBinding
    descriptor:                # 按 kind 取一支，只放来历/归属，不放规则体
      when declared: { }                                                          # pack 即权威，改 = pack 版本升级
      when expert:   { expert_identity, confidence: experiential, captured_by_fde, captured_at }  # 复用 SourceBinding.expert 归属字段，改 = FDE 重授权 + 版本升级
      when learned:  { learned_from: <GapSignal / 飞轮闭环 ref>, review_status, approved_by }      # 改 = 飞轮闭环重新验证
      when sourced:  { source_ref: <SourceBinding key> }                          # 改 = 供给系统重新供给
    note: |
      事理（LogicDef）与事实承载者（PropertyDef）对称：都是携带来历声明的厚对象，来历的本质都是变更权威。
      declared 与 expert 的边界 = 要不要追溯供给者并把事理当可证伪判断——契约级不变式无具名上游 → declared；
      某位销售专家的 SOP 启发式 → expert（纠偏事理属此）。存量无 supply 的事理由 loader 归一为 declared。

  # ─── 事理形态 ───
  logic_type:                  # [必填] 事理分类（描述这条 logic 在做哪种判断）
    enum: [validation, calculation, inference, risk, trigger]
    description: |
      validation  — 入库前校验（invariant 的运行时形态）
      calculation — 派生属性计算（supply.kind=derived 的 logic_ref 指向的事理；本质是函数，值→值）
      inference   — 推理判定（资格判定、分类判断）
      risk        — 风险评估（异常检测、告警）
      trigger     — 触发判断（止于触发，连到 action）

  # ─── 裁决方式（核心：智能是基线，确定性是结晶）───
  resolution:                  # [必填] 这条事理如何被裁决
    kind:
      enum: [reasoning, deterministic, hybrid, model, orchestrated]
      default: reasoning
      description: |
        reasoning     — 智能裁决：智能直接执行 intent 作判断。AI-native 基线形态
        deterministic — 确定性裁决：intent 已稳定到可固化为 expression，引擎求值。是 reasoning 的可结晶子集（更快更省，非默认）
        hybrid        — 智能裁决为主 + 确定性校验兜底（智能先判，expression 兜底核验；冲突走 on_conflict）
        model         — foundation model 裁决：model_ref 指向 ModelVersionDef（已存在的模型元模型）
        orchestrated  — 多步编排裁决：logic_ref 指向运行时 Workflow，走 [A5-元模接缝] 同构接缝（编排细节不入本体）
    note: |
      不叫 execution_mode（那个词把"engine 执行"设成隐含主角）。这里 reasoning 是基线、deterministic 是
      "这条事理已稳定到值得固化"的优化结晶——命名上不让确定性领跑。model / orchestrated 是可换裁决器，
      经 ref 在接缝后解析，消费方只持 logic_ref，新增裁决器零重构（见 [AI-native 原生设计原则] N2）。

  # ─── 确定性表达式（resolution.kind ∈ {deterministic, hybrid} 时存在，是 intent 的结晶）───
  expression:                  # 引擎可直接求值的布尔/计算表达式，是 intent 固化后的优化态
    type: string
    description: |
      支持的操作符：比较 =, !=, >, <, >=, <=, IN, NOT IN, BETWEEN；逻辑 AND, OR, NOT, implies；
      集合 EXISTS, ALL, ANY, COUNT；引用 $self.field, $target.field；函数 ABS, DELTA, AVG, SUM, MAX, MIN。
      calculation 类事理用它写数值计算（值→值，纯函数）。intent 仍是真相源，expression 是其结晶。
      reasoning 裁决下 expression 可缺省——智能直接读 intent 作判断，不必先有表达式。

  # ─── 规则集文档（intent 的 ref 承载态，承载一坨并行无依赖的规则）───
  rule_set_ref:                # [可选] resolution.kind=reasoning 时，intent 体量大或为一坨并行标准时使用
    type: string
    description: |
      指向一份 MD 规则集文档（如各类报销标准：酒店/交通/话费各一段，彼此并行无依赖）。
      语义对称于属性的 carrier=ref：规则体在外部 MD，事理只持定位器，智能读整份 MD 裁决。
      判据（并行规则沉淀 MD）：规则之间有依赖/串行/结构关系 → 拆成多条 LogicDef 进图；
      并行无关的一坨标准 → 一条 logic + rule_set_ref 指向 MD，不逐条建节点、不灌爆图结构。
      用了 rule_set_ref 的事理仍是一条一等 logic（intent 是它的自然语言摘要），规则非一等公民的判据不变。

  # ─── foundation model 裁决（resolution.kind=model 时必填）───
  model_ref:                   # 指向 ModelVersionDef
    type: string

  # ─── 编排裁决（resolution.kind=orchestrated 时必填）───
  workflow_ref:                # 指向运行时 Workflow（A5 接缝，编排执行归运行时）
    type: string

  # ─── 冲突处理 ───
  on_conflict:                 # [resolution.kind=hybrid 时可选]
    enum: [reasoning_wins, deterministic_wins, deterministic_wins_and_flag, manual_review]
    default: deterministic_wins_and_flag
    description: 当智能判断与确定性表达式结果矛盾时的处理策略

  # ─── 作用域 ───
  applies_to:                  # [必填] 规则作用的实体类型
    type: string | list[string]
  trigger_on:                  # [可选] 触发时机
    enum: [on_write, on_query, on_schedule, manual]
    default: on_write

  # ─── 异常检测专用（logic_type=risk）───
  anomaly:                     # [logic_type=risk 时可选]
    type: object
    properties:
      threshold: float         # 百分比变动阈值
      threshold_abs: number    # 绝对值变动阈值
      min_base: number         # 最小基数（低于此值不触发百分比告警）
      action: enum             # [flag, reject, notify]
```

#### 1.6.1 事理示例

```yaml
logic:
  # ─── validation: 硬约束（declared：架构师写死的契约不变式）───
  - id: RULE-PRICE-INVARIANT
    name: 成交价不超过指导价
    supply: { kind: declared }
    intent: 成交价不得高于厂商指导价
    logic_type: validation
    resolution: { kind: deterministic }   # 已稳定到可固化，引擎直接求值
    applies_to: vehicle_sku
    trigger_on: on_write
    expression: "actual_price_yuan <= guide_price_yuan"

  # ─── calculation: 派生计算（declared）───
  - id: RULE-CALC-SPU-VALUE
    name: SPU综合评分
    supply: { kind: declared }
    intent: 按续航与价格综合评估车型价值
    logic_type: calculation
    resolution: { kind: deterministic }
    applies_to: vehicle_spu
    expression: "AVG(skus.range_km) * 0.3 + (500000 - price_range.min) / 10000 * 0.4"

  # ─── trigger: 专家 SOP 启发式（expert：具名销售专家口述的纠偏规则，可追溯可证伪）───
  - id: RULE-SALES-APPOINTMENT-CHECK
    name: 进店预约确认纠偏
    supply:
      kind: expert
      descriptor:
        expert_identity: 区域金牌销售教练-王敏
        confidence: experiential
        captured_by_fde: fde-zhang
        captured_at: 2026-05-20
    intent: |
      判断销售开场接待是否已确认客户预约、专属销售或意向车型；
      若超过四轮或一分钟仍未探寻，则输出纠偏原因。
    logic_type: trigger
    resolution: { kind: hybrid }          # 智能裁决为主，expression 兜底核验
    applies_to: SpeechEvidence
    trigger_on: on_write
    expression: "greeting_detected = true AND dialog_turns > 4 AND NOT keyword_hit(['预约','专属销售','看哪款车'])"
    on_conflict: reasoning_wins

  # ─── inference: 混合推理（declared）───
  - id: RULE-SUBSIDY-ELIGIBILITY
    name: 新能源补贴资格判定
    supply: { kind: declared }
    intent: |
      判断该车型是否符合新能源补贴条件：
      1. 能源类型为纯电或插混
      2. 至少一个 SKU 纯电续航 >= 300km
      3. 最低配置指导价 <= 33.8万元
      4. 在工信部推荐目录中（需查询 gov-portal 数据）
    logic_type: inference
    resolution: { kind: hybrid }
    applies_to: vehicle_spu
    expression: |
      energy_type IN ('纯电', '插混')
      AND EXISTS(skus WHERE range_km >= 300)
      AND price_range.min <= 338000
    on_conflict: reasoning_wins

  # ─── risk: 异常检测（declared）───
  - id: RULE-PRICE-ANOMALY
    name: 指导价异常波动
    supply: { kind: declared }
    intent: 指导价短期内异常波动需告警
    logic_type: risk
    resolution: { kind: deterministic }
    applies_to: vehicle_sku
    trigger_on: on_write
    expression: "DELTA(guide_price_yuan) > threshold"
    anomaly:
      threshold: 0.15
      threshold_abs: 30000
      min_base: 50000
      action: flag

  # ─── trigger: 采集触发（declared）───
  - id: RULE-GAP-TRIGGER
    name: 数据缺口触发采集
    supply: { kind: declared }
    intent: 数据过期或未定稿时触发重新采集
    logic_type: trigger
    resolution: { kind: deterministic }
    applies_to: vehicle_sku
    trigger_on: on_query
    expression: "expires_at < NOW() OR quality_state = 'draft'"

  # ─── inference: 一坨并行规则沉淀 MD（reasoning + rule_set_ref，不逐条建节点）───
  - id: RULE-EXPENSE-STANDARD
    name: 费用报销标准
    supply: { kind: declared }
    intent: 按费用类型判断报销金额是否合规（酒店/交通/话费等并行标准，互不依赖）
    logic_type: inference
    resolution: { kind: reasoning }       # 智能直接读 MD 裁决，无确定性 expression
    applies_to: ExpenseClaim
    trigger_on: on_write
    rule_set_ref: packs/finance/expense-standards.md   # 一份 MD 装全部并行标准
```

> 最后一条 `RULE-EXPENSE-STANDARD` 是 MD 承载态：酒店、交通、话费等报销标准彼此并行、无依赖，不值得拆成几十条 LogicDef 灌进图——沉淀成一份 MD，事理只持 `rule_set_ref` 指向它（对称属性的 `carrier=ref`），`resolution.kind=reasoning` 让智能读整份 MD 裁决。判据是：有依赖/串行/结构关系才拆成多条进图，并行无关的一坨标准用一条 logic + MD。它仍是一条一等 logic，规则非一等公民的判据不变。

> 上例里 `RULE-PRICE-INVARIANT`（契约不变式）是 `declared`、`RULE-SALES-APPOINTMENT-CHECK`（销售专家口述的纠偏 SOP）是 `expert`——同样一条可裁决的事理，来历轴把「架构师定的硬约束」与「某位专家的可证伪经验」区分开，变更权威随之不同：前者改 = pack 版本升级，后者改 = FDE 重新授权 + 版本升级。expert 事理的归属字段与 [供给者元模型] 的 expert 分支同构。每条事理都先声明 `intent`（自然语言判断意图，一等真相），`expression` 仅是 intent 稳定后的确定性结晶；`resolution.kind` 决定由智能推理还是确定性求值裁决。

#### 1.6.2 五种元模型的关系

```
┌─────────────────────────────────────────────────────────────┐
│  EntityTypeMetaSchema                                        │
│  （实体是什么：身份、生命周期、不变式）                         │
│                                                              │
│  ├── properties: PropertyMetaSchema[]                        │
│  │   （实体有什么属性：类型、来历、形状、存储）                 │
│  │      └─ supply.kind=sourced → source_ref ─────┐          │
│  │                                                │          │
│  ├── relations: RelationMetaSchema[]              │          │
│  │   （实体和谁有关系：拓扑、发现机制、同步策略）  │          │
│  │                                                │          │
│  └── logic: LogicMetaSchema[]                     │          │
│      （实体受什么事理约束 + 事理来历 supply）      │          │
│         declared / expert / learned / sourced     │          │
│         expert → 复用 SourceBinding 归属字段 ─────┤          │
│                                                   ▼          │
│  bound_sources: SourceBindingMetaSchema[]  ◄──────┘          │
│  （值由谁供给：单对象绑定，provider=人或系统）                  │
└─────────────────────────────────────────────────────────────┘
```

引擎加载本体时，五种元模型分别投影到不同组件：

| 元模型 | 投影目标 | 驱动什么 |
|--------|---------|---------|
| EntityTypeMetaSchema | Identity Matcher, Lifecycle Manager | 去重、状态转换 |
| PropertyMetaSchema | Scheduler, Extractor, Validator, Indexer, QueryRouter | 采集、校验、存储、查询 |
| RelationMetaSchema | GraphSyncer, GraphQuerier, Planner | 建边、遍历、路径规划 |
| LogicMetaSchema | LogicEngine, Validator, GapDetector, Anomaly Detector | 校验、计算、推理、告警；`resolution.kind` 决定智能裁决/确定性求值；`supply` 驱动事理治理（expert 改需 FDE 授权、learned 需先过 review） |
| SourceBindingMetaSchema | Connector Resolver, Assembly Mapper | 字段→属性装配、实例认领、连接运行时 |

#### 1.6.3 事件实体：驱动业务往下走的入口

事件不是新增的第七类元对象——它是 **EntityType 的一个本体角色**：一类有身份、有属性、有溯源的一等实体，专门表达"发生了什么、由此驱动业务往下走"。把它单列，是因为业务回到最纯粹形态时，骨架就是**事件触发行动**：事件来 → `trigger` 事理判定 → 输出 ActionRequest（动作外置）→ 闭环。事件是这条链的入口。

**事件实体长什么样**：和别的 EntityType 同构，无新元字段。典型形态——`identity_fields` 标识一次具体发生；属性多为 `declared`（录入值）或 `sourced`（从外部系统/上传文件供给）；它通过 `relations` 关联被它驱动的业务实体；它触发的状态转移落在目标实体的 `lifecycle.transitions`（`trigger: event:XxxHappened`，状态归属目标实体、不独立建节点，见 L0-8）。

**事件怎么产生**（两条来历，对称于 supply 的人/系统二分）：

| 来历 | 怎么来 | 溯源记什么 |
|---|---|---|
| 人触发 | 用户在业务作业入口上传文件 / 录入，关联到一个已定义的事件类型 | 谁上传、传了什么、何时、关联哪个事件实例 |
| 系统产生 | 采集 / 定时 / 上游系统回调自动生成事件实例 | 哪个源/调度产生、触发条件 |

> 上传文件关联事件的入口属于**业务作业运行时**，**不在认知中心做**。认知中心是"理/问/事/转"的治理工作台（看版图、治飞轮），不是运行时录入口；把作业录入塞进认知中心会污染它的定位。上传带来的体验增量（多了一个"传数据"动作、"谁传的"溯源）落在业务入口侧。

**低代码红线（硬边界）**：管理事件**不等于**把平台做成低代码。区别只在一条线——

| | 本体驱动（我们） | 低代码 |
|---|---|---|
| 事件 | 一等本体实体，有类型定义、身份、溯源 | 流程图上的触发节点 |
| 事件→行动 | 由 `trigger` 事理判定，事理是可治理的知识 | 用户在画布上连线编排 |
| 用户能配什么 | 喂数据（上传文件、触发事件实例） | 自由编排流程、配节点、写分支 |
| 谁定义行为 | 本体契约（走版本治理） | 用户在 GUI 拖拽 |

判据一句话：**用户只能喂数据，不能编排事理**。事件之后走哪、怎么判，是 `trigger` 事理表达的知识，走契约治理，不是用户在界面连的线。一旦把"事件之后做什么"开放给用户在界面编排，就滑向低代码、丢掉"本体是认知层不是编排画布"的立场（要事件驱动的知识，不要事件编排的画布）。流程里的审批、SoD、内控等管理叠加层是后续单独讨论的话题，不混进这条纯粹的事件→行动骨架。

### 1.7 供给者 · 翻译对象 (SourceBinding Meta-Schema)

属性 `supply.kind=sourced` 时，`descriptor.source_ref` 指向一个 **SourceBinding**——值的供给者。它把**专家经验与 data API 统一成同一类对象**（详见 [属性来历声明原则]）：二者都会变更、有来历、被多属性共享、需单一处回答「是否可信」，故同构。SourceBinding 住在 `EntityType.bound_sources[]` 列表里。

```yaml
SourceBindingMetaSchema:
  key:                     # [必填] 供给者标识，property.supply.descriptor.source_ref 引用它
    type: string
  provider_type:           # [必填] 碳基/硅基的区别下沉于此，property 层不感知
    enum: [system, expert]
  binds_entity:            # [必填] 绑定到恰好一个实体（单对象集成约束 I1/I2，不跨对象）
    type: string
  descriptor:
    when system:           # 系统源：接工作区 Connector（[A5-元模接缝] 同构的接缝）
      connector_ref: string         # → 运行时 Connector，本体不持有 endpoint/认证/routing
      timing: [materialized, on_demand]
    when expert:           # 专家源：值即经验，无连接，来历是人
      expert_identity: string       # [必填] 谁的经验（I6）
      confidence: experiential
      captured_by_fde: string
      captured_at: date
  field_map:               # [必填] 单一真相在此：源字段 → 本实体属性 key（不得跨实体）
    type: map
  identity_map:            # [必填] 用哪些源字段认领本实体的实例（一把钥匙开一把锁）
    type: map
```

三条约束（与 [属性来历声明原则] I1/I2/I6 对齐）：

- **单对象绑定**：一个 SourceBinding 只 `binds_entity` 一个实体；其 `field_map` 不得落到别的实体。一个 data API 的字段被装配映射拆解、分发到**同一实体**的多个属性。
- **一对象多源允许**：`EntityType.bound_sources[]` 是列表，一个实体可接多个供给者；但每个供给者不跨对象。宽表 = 同一物理源声明成多个逻辑 SourceBinding，各绑一对象。跨对象的聚合装配（一次物理查询同时填聚合根 + 子实体 + 嵌入值对象）不在 SourceBinding 内表达，下沉到 [采集适配] 的装配脚本层——本体侧只保留单对象语义映射，保持「简单好用」。
- **两段式**：SourceBinding（本体侧，L1，随 pack 走，声明语义映射）与 Connector（工作区侧，运行时，随环境走，管物理连接）分离，靠 `connector_ref` 接缝——这条接缝与 [A5-元模接缝] 的 `ActionDef.SkillRef → 运行时 Skill` 同构：本体只声明「从哪个供给者取」，endpoint / 认证 / routing 归运行时 Connector。

#### 1.7.1 供给的四层定位：需求 / 出厂绑定 / 配方 / 实例

「值从哪来」这件事在系统里分四层落点，**职责与生命周期各不相同，混用会制造重复对象**。SourceBinding（上面的 `bound_sources`）只是其中一层——本体侧的「出厂建议绑定」。完整四层：

| 层 | 载体 | 回答 | 性质 | 归属 |
|---|---|---|---|---|
| **需求** | `PropertyDef.supply.kind=sourced` | 这个属性**要不要**外部供给？ | 稳定、跨租户、不说谁供给 | 本契约（L0/L1） |
| **出厂建议绑定** | `EntityType.bound_sources[]`（本节 SourceBinding） | 标准源**默认**怎么连、字段怎么映？ | 跟契约出厂、单对象、安装即基线 | 本契约（L1） |
| **跨租户配方** | `SourceMappingTemplate`（[本体封装] mappings/） | 这一**类**源（archetype）通常怎么映？ | 横向复用、按 archetype 索引、安装时复制、会复利增厚 | 方案包 |
| **租户实例** | `source_field_binding`（[采集适配]） | 这家租户**实际**接的源、签字定版的映射 | 租户私有、会漂移、运行期执行的就是它 | 采集侧（L2） |

读法：**契约只管前两层**——「要不要供给」（需求）和「标准源的出厂直连建议」（绑定）。后两层不进契约：配方是方案包随包交付的横向资产（这一类源的可复用 field_map），实例是租户现场 FDE 签字的私有映射。需求稳定不变，绑定随契约版本走，配方随安装次数增厚，实例随租户漂移——这正是[护城湖讨论]里「纵深之水 + 横向之水」在元模型上的落点：契约层留稳定需求，方案包层攒可复用配方，采集层落会蒸发的租户实例。

> 为什么 `bound_sources` 不直接当模板用：它粘在**单个 EntityType** 上、且是契约的一部分（跟版本治理），只适合表达「标准源的出厂建议」；长尾源的可复用配方要按 `source_archetype` 跨实体跨租户检索、要能随租户贡献增厚 confidence——那是方案包资产 `SourceMappingTemplate`，不进契约。二者分工不重叠：标准化源走 `bound_sources` 出厂直连，长尾/非标源走模板预填 + FDE 微调。

### 1.8 本体变更与版本溯源 (Ontology Change & Version Provenance)

> **核心原则：导师、Agent 或运营人员只能提交本体变更草案；正式本体版本只能由已审核的 `OntologyChange` 应用产生。**

本体变更不是普通业务数据，也不应复用实体 `entity_provenance`。它属于 L0/L1/L2 模型定义层的版本事件，必须单独记录：谁提议、谁审核、从哪个版本变到哪个版本、影响哪些实体/字段、后续需要补哪些数据。

#### 1.8.1 与 Harvest Refinement 的边界

```mermaid
graph LR
    M[Mentor / Agent] -->|create draft| H[Harvest refinement.Service]
    H -->|submit ontology review| DA[DataArchitect]
    DA -->|approved verdict| H
    H -->|SaveApprovedChange| OC[Ontology ChangeStore]
    OC -->|ApplyChange| K[Ontology Kernel]
    K -->|new snapshot| SV[(schema_version)]
    OC -->|change audit| CL[(ontology_change)]
    H -->|AppliedChangeID| CT[CollectionTask]
```

边界约束：

| 层 | 负责什么 | 不负责什么 |
|----|----------|------------|
| Harvest refinement | 草案、规划、审核流转、采集补齐、数据审核闭环 | 不直接改正式本体、不直接写 DB |
| dintal-ontology | 校验并应用已批准变更、生成版本、记录变更溯源 | 不决定 DataArchitect 审核结果、不调用 LLM/Skill |
| DinTalClaw | Skill/Playbook、工具调用、调度触发 | 不持有本体数据模型 |

#### 1.8.2 稳定接口

```go
type ChangeStore interface {
    SaveApprovedChange(ctx context.Context, change *OntologyChange) error
    ApplyChange(ctx context.Context, changeID string) (*ApplyResult, error)
    GetChange(ctx context.Context, changeID string) (*OntologyChange, error)
    ListChangesByVersion(ctx context.Context, version string) ([]*OntologyChange, error)
}
```

`ApplyChange` 只接受已批准变更。审批动作来自 Harvest refinement 的 `DataArchitect` verdict；Ontology 层只做合法性校验、版本应用和审计记录。

#### 1.8.3 领域模型

```go
type OntologyChange struct {
    ID               string
    RefinementFlowID string
    DraftID          string
    EntityType       string
    Field            string
    ChangeType       string
    OldValue         any
    NewValue         any
    ApprovedBy       string
    AppliedBy        string
    VersionFrom      string
    VersionTo        string
    Reason           string
    Evidence         []string
    CreatedAt        time.Time
    AppliedAt        *time.Time
}

type ApplyResult struct {
    ChangeID    string
    VersionFrom string
    VersionTo   string
    AppliedAt   time.Time
}
```

#### 1.8.4 存储设计

```sql
CREATE TABLE ontology_change (
    id                  VARCHAR(64) PRIMARY KEY,
    refinement_flow_id  VARCHAR(64) NOT NULL,
    draft_id            VARCHAR(64) NOT NULL,
    entity_type         VARCHAR(64) NOT NULL,
    field_name          VARCHAR(128) NOT NULL,
    change_type         ENUM('add_property','update_property','add_entity_type','update_validation','deprecate_property') NOT NULL,
    old_value           JSON,
    new_value           JSON NOT NULL,
    approved_by         VARCHAR(128) NOT NULL,
    applied_by          VARCHAR(128),
    version_from        VARCHAR(20) NOT NULL,
    version_to          VARCHAR(20),
    reason              TEXT,
    evidence            JSON,
    status              ENUM('approved','applied','failed') NOT NULL DEFAULT 'approved',
    created_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    applied_at          DATETIME,
    INDEX idx_flow (refinement_flow_id),
    INDEX idx_entity_field (entity_type, field_name),
    INDEX idx_version_to (version_to)
);

CREATE TABLE ontology_change_item (
    id                  BIGINT PRIMARY KEY AUTO_INCREMENT,
    change_id           VARCHAR(64) NOT NULL,
    path                VARCHAR(255) NOT NULL,
    operation           ENUM('add','replace','remove') NOT NULL,
    old_value           JSON,
    new_value           JSON,
    INDEX idx_change (change_id)
);
```

`schema_version` 仍然记录版本快照；`ontology_change` 记录版本为什么产生。二者关系是：一个 `schema_version.version` 可以对应多个 `ontology_change.version_to`。

#### 1.8.5 状态与失败补偿

```mermaid
stateDiagram-v2
    [*] --> Approved: DataArchitect approved
    Approved --> Applied: ApplyChange success
    Approved --> Failed: ApplyChange validation/storage failed
    Applied --> [*]
    Failed --> Approved: fix and resubmit
```

采集失败不能回滚已应用本体版本。若 Harvest 后续采集补齐失败，`ontology_change.status` 仍保持 `applied`，Harvest refinement flow 进入 `blocked/data_incomplete`，查询侧解释为“本体已支持该字段，但暂无可信数据”。

#### 1.8.6 declared 自建定义的直接编辑（建模平台写回）

上面的 `Approved → Applied` 三态机服务的是 **`learned`** 来历——飞轮从运行信号学出的定义提议，需要 DataArchitect 审批 gate 才可信（对称于候选事实过 TrustGate）。

但 **`declared`** 来历不同：FDE 在建模平台（[认知中心] 骨架视图）亲手建的 EntityType / Property / Relation / Logic，**FDE 自己就是 pack 变更权威**（见 [属性来历声明原则] 的 supply 轴）。让他"提候选给自己批"是纯官僚开销。因此 declared 自建定义的编辑走**作者自审批的坍缩流**——不是绕过审计，而是把三态压成一次原子写入：

- 仍写一条 `ontology_change`，但 `approved_by = applied_by = 该 FDE`，`status` 直接落 `applied`，`refinement_flow_id` 标记为直编来源（非 Harvest refinement flow）。
- 审计、版本派生、变更溯源**照常留痕**——去掉的只是审批 gate，不是审计。
- 与 `learned` 流共用同一张 `ontology_change` 表和 `ApplyChange` 落库逻辑，只是入口不经过 DataArchitect verdict。

契约版本语义由写 API 强制（对齐架构原则 P15 `MM.NNNN`）：

| 变更性质 | 例子 | 版本动作 | 实例影响 |
|---|---|---|---|
| 兼容 | 加属性、加关系、加事理 | `NNNN` 递增 | 实例原地保留 |
| 不兼容 | 删属性、改 identity、改 cardinality、改类型 | 删除重建 + 重采 + 重投影（P15，不做在线 migration） | 受影响实例重建，编辑器须预览影响面并显式确认 |

> **稳定接口缺口（待实现，不在本轮）**：当前 `ChangeStore.ApplyChange` 只接受**已批准**变更，没有 declared 直编入口；`runtime/evolution.go` 仅有提议数据结构（`EvolutionRequest` / `ProposedChange` / `ChangeAddProperty`…）**无 ApplyChange 落库实现**；`store/mysql/schema_store.go` 对定义表**全只读**（只有 `List*` 与 `UpdateEmbedding`）。建模平台落地需在 OSDK Core 侧补一个 declared 定义写 API：事务内对 `entity_type_def / property_def / relation_type_def / rule_def` 做 C/U/D + 内容派生版本号 + 写 `ontology_change` 审计 + 触发不兼容变更的重建。认知中心调它，不自己写表（P7）。

> 落地时需顺带调和 `ontology_change` 表的两处约束（当前为 learned 流设计）：① `refinement_flow_id` / `draft_id` 为 `NOT NULL`，直编无 Harvest flow，需放宽为可空或引入 `source` 区分 `refinement` / `direct_edit`；② `change_type` ENUM 缺破坏性与关系/事理类型（`add_relation` / `add_logic` / `delete_*` / `change_identity` / `change_cardinality` / `change_type`），需补齐以承载上表的不兼容变更。

#### 1.8.7 与实体溯源的区别

| 类型 | 绑定对象 | 回答的问题 | 存储 |
|------|----------|------------|------|
| `ontology_change` | 本体版本 / EntityType / Field | “这个字段为什么进入正式本体？” | L0/L1 schema store |
| `entity_provenance` | Entity / Property value | “这个值从哪里来、怎么抽取？” | L1 entity provenance store |
| `provenance_mutation` | 具体属性值变更 | “这个值被谁修正过？” | entity provenance mutation |

> **约束：Harvest refinement 的 `AppliedChangeID` 必须最终指向 `ontology_change.id`，不能长期停留在内存里的 `change-001`。**

### 1.9 模型能力治理 (Model Capability Governance)

> **核心原则：Harvest / ontology 不构建模型微调平台，也不管理模型访问密钥；只登记模型版本、能力画像和评测证据，并把 verified 能力画像作为业务能力洞察的 Logic 支撑事实。**

模型能力治理解决的问题不是“怎么训练模型”，而是“某个模型版本被证明能稳定完成什么任务、证据在哪里、是否可以支撑业务运行”。模型微调、数据标注、训练任务、部署发布由外部平台负责，例如 LlamaFactory、Easy Dataset、ModelScope 或企业训练平台；Harvest 只接收这些平台产出的 artifact / report / evaluation 结果，并进入证据门控。

#### 1.9.1 与 AgentOps 的边界

AgentOps 是模型和 Agent 调用链的技术观测底座，提供 latency、token、cost、error rate、prompt / completion、span trace、provider health 等运行事实。它回答“这次模型调用在技术上跑得怎么样”。

`ModelCapabilityProfile` 不复刻 AgentOps 的监控面板，也不以技术指标直接代表业务能力。它基于 AgentOps 观测事实、Harvest QueryTrace、Review、EvaluationEvidence 和本体语义，回答“这个模型版本在某个业务本体边界内被证明会做什么”。

```mermaid
graph LR
    AgentOps[AgentOps<br/>技术观测事实] --> Evidence[EvaluationEvidence<br/>评测/运行证据]
    QueryTrace[Harvest QueryTrace<br/>业务查询溯源] --> Evidence
    Review[Review / 人工修正] --> Evidence
    Ontology[Ontology<br/>EntityType / Property / Scenario] --> Profile[ModelCapabilityProfile<br/>模型能力画像]
    Evidence --> Profile
    Profile --> Insight[CapabilityInsight<br/>业务能力洞察]
```

边界关系：

| 层次 | 视角 | 典型问题 | 产出 |
|------|------|----------|------|
| AgentOps | 技术观测 | 模型调用是否慢、贵、失败、超限？ | span、日志、指标、调用样本 |
| ModelCapabilityProfile | 本体语义下的模型能力 | 某模型版本是否能稳定抽取/推理某类 EntityType、Property 或 Scenario？ | candidate / verified 能力画像 |
| CapabilityInsight | 业务能力洞察 | 当前系统能帮业务完成什么，靠什么做到，证据和缺口是什么？ | 面向人的知识总结 |

AgentOps 可以成为 `EvaluationEvidence` 的事实来源之一，但不能直接替代 `ModelCapabilityProfile`。只有当技术观测事实被本体语义绑定、指标解释和证据门控处理后，才能成为模型能力画像的支撑证据。

#### 1.9.2 与已有 ModelProviderMetaSchema 的关系

| 对象 | 回答的问题 | 生命周期 | 所属边界 |
|------|------------|----------|----------|
| `ModelProviderMetaSchema` | 有哪些模型资源？模型类型、规格、路由偏好是什么？ | 资源目录，低频变更 | ontology 元数据，不含 access secret |
| `ModelVersion` | 当前登记的是哪个具体模型版本或外部 artifact？ | 随外部训练/发布产生 | Harvest/ontology 登记外部引用 |
| `ModelCapabilityProfile` | 这个模型版本被证明支持哪些任务、实体、属性或推理场景？ | AI 分析生成候选，审核后生效 | 能力事实，不是人工 Capability Map |
| `EvaluationEvidence` | 凭什么相信这个能力画像？ | 评测、shadow run、人工抽检、生产 trace 产生 | 证据链，可审计 |
| `CapabilityInsight` | 这些模型能力如何支撑业务场景？ | AI 面向人生成报告 | [认知中心] 工作台视图 |

`ModelProviderMetaSchema` 管“模型资源是什么”；`ModelVersion` 管“哪个版本被登记”；`ModelCapabilityProfile` 管“这个版本被证明会做什么”；`EvaluationEvidence` 管“凭什么相信”；`CapabilityInsight` 管“人如何看懂它对业务能力的支撑”。

#### 1.9.3 边界约束

| 允许 | 禁止 |
|------|------|
| 记录外部模型 artifact、版本号、训练来源摘要和评测报告引用 | 在 Harvest / ontology 内构建训练任务编排、GPU 调度、模型部署平台 |
| 从 QueryTrace、Review、EvaluationEvidence 中由 AI 分析生成能力候选 | 让 AI 生成的能力候选直接成为 verified 事实 |
| 通过规则门控或人工审核确认能力画像 | 用训练平台的“任务成功”自动代表业务能力有效 |
| 在 CapabilityInsight 中引用 verified 能力画像和证据 | 把业务能力洞察当成模型能力的唯一真实来源 |
| 管理模型能力边界、证据、状态和回归影响 | 管理 API key、endpoint、retry、限流等运行时 access 配置 |

#### 1.9.4 领域模型

```go
type ModelVersion struct {
    ID                 string
    ProviderModelID    string
    ProviderMetaID      string
    Version             string
    ExternalArtifactURI string
    SourcePlatform      string
    BaseModelVersionID  string
    TrainingDataRefs    []string
    Status              ModelVersionStatus
    RegisteredAt        time.Time
}

type ModelCapabilityProfile struct {
    ID                   string
    ModelVersionID       string
    GeneratedBy          string // ai, human, rule
    GenerationSourceRefs []string
    TaskType             string
    SupportedEntityTypes []string
    SupportedProperties  []string
    SupportedScenarios   []string
    Confidence           float64
    EvidenceRefs         []string
    Status               CapabilityProfileStatus
    ReviewedBy           string
    ReviewedAt           *time.Time
    ReviewNote           string
}

type EvaluationEvidence struct {
    ID             string
    ModelVersionID string
    ProfileID      string
    EvidenceType   string // eval_report, query_trace_batch, review_sample, shadow_run
    DatasetRef     string
    Metrics        map[string]float64
    SampleRefs     []string
    Verdict        string // passed, failed, inconclusive
    ProducedBy     string
    ProducedAt     time.Time
}
```

`ModelCapabilityProfile` 的默认来源应是 AI 分析，而不是人工手填。AI 可以基于运行事实和评测报告生成 `candidate`，但只有通过证据门控后才能成为 `verified`，并被 [认知中心] 的 `CapabilityInsight` 当作可信 Logic 支撑。

#### 1.9.5 状态模型

```mermaid
stateDiagram-v2
    [*] --> Registered: external model artifact registered
    Registered --> CandidateGenerated: AI analyzes traces/evidence
    CandidateGenerated --> Verified: evidence gate or human review passed
    CandidateGenerated --> Rejected: evidence contradicts profile
    CandidateGenerated --> CandidateGenerated: evidence insufficient, keep pending
    Verified --> Deprecated: replaced by newer model version
    Rejected --> [*]
    Deprecated --> [*]
```

状态语义：

| 状态 | 含义 | 是否可支撑 CapabilityInsight |
|------|------|------------------------------|
| `registered` | 只登记了模型版本，还没有能力画像 | 否 |
| `candidate` | AI 从事实中分析出的能力候选 | 可展示但必须标记“未确认” |
| `verified` | 已通过评测证据或人工/规则门控 | 是 |
| `rejected` | 候选能力被证据否定 | 否 |
| `deprecated` | 被新模型版本替代 | 仅用于历史回放 |

#### 1.9.6 AI 生成与证据门控流程

```mermaid
graph LR
    Facts[运行事实 / 评测报告<br/>QueryTrace / Review / Eval] --> AI[AI 分析]
    AI --> Candidate[ModelCapabilityProfile<br/>candidate]
    Candidate --> Gate{证据门控 / 人工审核}
    Gate -->|通过| Verified[ModelCapabilityProfile<br/>verified]
    Gate -->|证据不足| Pending[candidate 保留]
    Gate -->|错误| Rejected[rejected]
    Verified --> Insight[CapabilityInsight<br/>业务能力洞察]
```

门控最低要求：

| 门控项 | 要求 |
|--------|------|
| 证据完整性 | `evidence_refs` 至少指向一类可回放证据，如评测报告、query trace batch、review sample 或 shadow run |
| 指标可解释 | 指标必须能说明任务边界，例如准确率、召回率、人工抽检通过率、低置信度比例 |
| 业务语义绑定 | 必须绑定到 EntityType、Property、Scenario、TaskType 中至少一种，不能只写“推理能力强” |
| 质量状态 | `candidate` 不得默认进入正式查询路由；`verified` 才能作为能力洞察的可信支撑 |
| 回归影响 | 新 `ModelVersion` 替代旧版本时，必须保留旧 profile 与 evidence 以便回放对比 |

#### 1.9.7 外部平台集成方式

Harvest 只接收外部平台产物的引用，不接管训练流程：

```text
External Fine-tune / Eval Platform
  → artifact_uri / report_uri / dataset_ref / metrics
  → ModelVersion
  → AI analyzes facts
  → ModelCapabilityProfile(candidate)
  → EvaluationEvidence + review gate
  → ModelCapabilityProfile(verified)
  → CapabilityInsight / Query routing / Gap closure
```

因此，外部平台失败不会让 Harvest 状态机复杂化。Harvest 只记录“没有可用的新 ModelVersion / EvaluationEvidence”，并保持 `ModelSkillGap` 或 `ValueDataCandidate` 未关闭。

#### 1.9.8 存储与可追溯性

| 模型 | 归属层 | 关键关系 |
|------|--------|----------|
| `model_version` | L1/L2 runtime metadata | `provider_meta_id` → `ModelProviderMetaSchema.id`，`base_model_version_id` → `model_version.id` |
| `model_capability_profile` | L1/L2 capability evidence | `model_version_id` → `model_version.id` |
| `evaluation_evidence` | L1/L2 evidence store | `model_version_id` / `profile_id` → 模型版本与能力画像 |
| `capability_insight_snapshot` | 视图快照，可选 | 引用 verified profile / evidence / ontology version / skill version |

这三个治理模型不是业务对象本体，也不是企业架构 Capability Map。它们是知识运行学习飞轮的 Logic / Evidence 支撑事实，服务于模型能力提升闭环。

### 1.10 溯源 (Provenance Meta-Schema)

> **核心原则：每条数据的每个属性值都必须能回答"从哪来、怎么来的、被谁改过、影响了谁"。**

溯源元模型定义每个阶段应产出的证据记录，支撑业务溯源、审计合规、错误回溯三大场景。与 Pipeline Tracing（运维排障日志）不同，Provenance 是持久化的知识证据链，跟随实体生命周期，不可删除。

#### 1.10.1 溯源与 Pipeline Tracing 的区别

| | Pipeline Tracing | Provenance |
|---|---|---|
| 记录什么 | 每次任务执行的 span/event | 最终属性值的来源证据 |
| 生命周期 | 运维日志，可按 TTL 清理 | 跟随实体，不可删除 |
| 查询场景 | "这次采集为什么失败" | "这个价格数据来源是哪里" |
| 粒度 | 一次任务执行 | 一个属性值 |
| 关联方式 | `trace_id` 串联 span | `provenance_id` 挂载到 entity/property |

#### 1.10.2 元模型结构

```yaml
provenance:
  # ─── 来源：谁产生的 ───
  origin:
    source_id: string              # 数据来源 (关联 SOURCE_REGISTRY)
    raw_item_id: string            # 原始采集记录 ID
    oss_path: string               # 原始文件 OBS 路径
    evidence_location: string      # 原始文件中的定位
                                   # (页码/时间戳/CSS selector/JSON path/视频帧号)
    collected_at: datetime         # 采集时间

  # ─── 派生：怎么产生的 ───
  derivation:
    pipeline: string               # 处理管道名称
    extractor_version: string      # 提取器版本号
    model_id: string               # LLM 模型 ID（LLM 提取时）
    prompt_hash: string            # prompt 模板指纹（可复现提取过程）
    confidence: float              # 提取置信度 [0, 1]
    trace_id: string               # 关联 Pipeline Tracing
    derived_at: datetime           # 派生时间

  # ─── 变更：被谁改过 ───
  mutations: list
    - type: enum                   # conflict_override | manual_review |
                                   # re_extraction | inference | correction
      timestamp: datetime
      actor: string                # system:{strategy_name} | user:{user_id}
      previous_value: any
      new_value: any
      reason: string               # 冲突策略名 / 审核备注 / 重采原因
      evidence: string             # 审核时参考的依据或截图路径
```

> **注**：`downstream`（影响范围）不在溯源表维护，查询时从 GraphStore 实时反向遍历，避免双写一致性问题。

#### 1.10.3 溯源粒度声明

通过本体 property 声明控制溯源深度，避免无差别全量追踪：

```yaml
properties:
  guide_price:
    type: decimal
    provenance: full          # origin + derivation + 完整 mutation 历史
  color_options:
    type: list[string]
    provenance: origin_only   # 只记来源和提取方式，不记变更历史
  description:
    type: text
    provenance: none          # 不溯源（低价值长文本，节省存储）
```

| 级别 | 记录内容 | 适用场景 |
|------|---------|---------|
| `full` | origin + derivation + 所有 mutations | 高价值、易争议属性（价格、政策金额） |
| `origin_only` | origin + derivation（不记变更历史） | 大部分普通属性（默认） |
| `none` | 不记录 | 低价值长文本、频繁变化的描述性字段 |

#### 1.10.4 存储设计

溯源数据独立于 entity 主表，避免 `props` JSON 膨胀：

```sql
CREATE TABLE entity_provenance (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    entity_id VARCHAR(64) NOT NULL,
    property_name VARCHAR(128),          -- NULL = entity 级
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
                       're_extraction','inference','correction'),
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

#### 1.10.5 各阶段溯源产出

```mermaid
sequenceDiagram
    participant C as Crawler
    participant E as Extractor
    participant V as Validator
    participant I as Indexer
    participant P as Provenance Store

    C->>P: ① origin (source_id, raw_item_id, oss_path, evidence_location)
    E->>P: ② derivation (pipeline, model_id, confidence, trace_id)
    V->>P: ③ mutation[conflict_override] (如有冲突仲裁)
    I->>P: ④ 写入 entity_provenance 记录
    Note over P: 后续人工审核 / 重采 → 追加 mutation 记录
```

#### 1.10.6 溯源查询场景

| 查询 | 路径 | 示例 |
|------|------|------|
| 值从哪来 | entity_id → provenance.origin | "这个价格数据来源是哪个网站" |
| 怎么提取的 | entity_id → provenance.derivation | "用的什么模型提取的，置信度多少" |
| 被改过吗 | provenance_id → mutations | "这个值被人工修正过吗" |
| 影响范围 | GraphStore 反向遍历（实时，不在溯源表维护） | "如果这条数据错了，哪些推理结果受影响" |
| 批量审计 | 按 source_id / model_id 聚合 | "这个来源的数据整体可信度如何" |

#### 1.10.7 存储成本与分层策略

> **核心约束：溯源是 append-only 事件流，具备情景还原能力，但必须通过粒度控制和存储分层避免成本失控。**

**存储量估算（Phase 1 汽车零售）**：

| 指标 | 估算 |
|------|------|
| 实体数 | 10 万 |
| property 级溯源属性 | 3~5 个/实体 |
| 平均 mutation 次数/属性 | 1.5 |
| 单条 provenance 记录 | ~1KB |
| 单条 mutation 记录 | ~0.5KB |
| **Phase 1 总量** | **< 1GB（MySQL 单表可承载）** |

**规模增长后的存储分层**：

| 数据 | 访问模式 | Phase 1 | 规模化后 | 理由 |
|------|---------|---------|---------|------|
| origin + derivation | 点查（entity_id） | MySQL | MySQL | 量可控，强一致 |
| mutations | 追加写 + 按 provenance_id 查 | MySQL | ClickHouse | 追加写是列存强项 |
| downstream (反向引用) | 图遍历 | 不存储 | 不存储 | GraphStore 实时反查 |
| 批量审计聚合 | OLAP 分析 | MySQL | ClickHouse CDC | 不影响主库 |

**成本控制约束**：

| # | 约束 | 说明 |
|---|------|------|
| 1 | **mutation 合并窗口** | 同一属性 24h 内被同一 actor 多次修改，只保留首尾两条，减少 60%+ 记录 |
| 2 | **溯源深度分级** | ontology 声明 `provenance: full / origin_only / none`，大部分属性只需 origin_only |
| 3 | **downstream 不主动维护** | 影响范围走 GraphStore 实时反查 |
| 4 | **mutation 冷归档** | 超过 180 天未查询的 mutation 迁移到 OBS JSON 归档 |

**Phase 1 → 规模化迁移路径**：

```
Phase 1 (< 10万实体)
└── 全部 MySQL，单表搞定

Phase 2 (10~100万实体)
├── origin/derivation 留 MySQL
├── mutations 迁移到 ClickHouse（CDC 同步）
└── 批量审计查询走 ClickHouse

Phase 3 (> 100万实体)
├── 冷 mutation 归档 OBS
├── ClickHouse 只保留近 180 天活跃数据
└── 按需从 OBS 回溯历史
```

### 1.11 引擎投影机制

引擎从同一份本体 YAML 中，按需投影出不同视图：

```mermaid
graph TD
    YAML[本体 YAML<br/>属性自描述] --> S[Scheduler 视图<br/>按 SourceBinding 自动聚合]
    YAML --> V[Validator 视图<br/>按 validation 规则校验]
    YAML --> SR[Storage Router 视图<br/>按四轴派生底座路由写入]
    YAML --> QR[Query Router 视图<br/>按属性类型路由查询]

    S --> |"brand-official + api_extract + 24h"| Task1[采集任务: price + sale_status]
    S --> |"industry-platform + playwright + 7d"| Task2[采集任务: specs]
    S --> |"video-platform + video_process + on_demand"| Task3[采集任务: video]

    SR --> |"type=标量 → registry"| MySQL[(Registry)]
    SR --> |"type=text → ragflow"| RAG[(RAGFlow)]
    SR --> |"type=file/object_ref → obs"| OBS[(OBS)]
    SR --> |"relational → graphstore"| Graph[(GraphStore)]
```

**调度聚合规则**：同一 `SourceBinding`（及其 `connector_ref` 指向的 Connector 刷新调度）下的属性自动合并为一个采集任务，无需手动分组。

#### 1.11.1 多 RAGFlow 属性的调度与写入场景

当一个实体有多个 `type=text`（引擎派生落 RAGFlow）的属性时，调度、写入、查询三层各取所需：

```yaml
# 示例：VehicleTrim 有 3 个 type=text 属性（引擎派生落 RAGFlow），但供给者各不相同
entity: VehicleTrim
bound_sources:
  - { key: gov-portal-binding, provider_type: system, binds_entity: VehicleTrim, descriptor: { connector_ref: gov-portal-crawler, timing: materialized }, field_map: { policy_doc: policy_full_text } }
  - { key: video-platform-binding, provider_type: system, binds_entity: VehicleTrim, descriptor: { connector_ref: video-platform-api, timing: on_demand }, field_map: { clip_summary: video_summary } }
  - { key: ugc-social-binding, provider_type: system, binds_entity: VehicleTrim, descriptor: { connector_ref: ugc-social-crawler, timing: materialized }, field_map: { review_digest: user_review_digest } }
properties:
  policy_full_text:
    type: text
    supply: { kind: sourced, descriptor: { source_ref: gov-portal-binding } }
    carrier: inline
    shape: point

  video_summary:
    type: text
    supply: { kind: sourced, descriptor: { source_ref: video-platform-binding } }
    carrier: inline
    shape: point

  user_review_digest:
    type: text
    supply: { kind: sourced, descriptor: { source_ref: ugc-social-binding } }
    carrier: inline
    shape: point
```

**Step 1: Scheduler 投影 — 按 SourceBinding 聚合，不按底座**

```mermaid
graph TD
    subgraph 本体声明
        P1[policy_full_text<br/>→ gov-portal-binding]
        P2[video_summary<br/>→ video-platform-binding]
        P3[user_review_digest<br/>→ ugc-social-binding]
    end

    subgraph Scheduler 投影结果
        T1[任务1: gov-portal-binding<br/>Connector 调度<br/>目标: policy_full_text]
        T2[任务2: video-platform-binding<br/>按需触发<br/>目标: video_summary]
        T3[任务3: ugc-social-binding<br/>Connector 调度<br/>目标: user_review_digest]
    end

    P1 --> T1
    P2 --> T2
    P3 --> T3
```

调度器不关心落地底座——它从 `bound_sources[]` 里取每个 SourceBinding，按其 `connector_ref` 指向的 Connector 调度（什么时候去哪个供给者用什么方式采）。三个属性虽然都派生落 RAGFlow，但各自绑不同 SourceBinding，采集节奏完全独立。属性层不再持有 source/pipeline/freshness 三元组。

**Step 2: Indexer 写入 — 按派生底座路由，每属性独立文档**

```mermaid
sequenceDiagram
    participant E as Extractor
    participant I as Indexer
    participant R as Registry
    participant RAG as RAGFlow

    E->>I: 提取结果 {policy_full_text: "广东省...", guide_price: 209800}

    I->>R: ① 写入 entity 主记录<br/>props={guide_price: 209800}<br/>（仅派生落 registry 的属性进 props）

    I->>RAG: ② 上传 policy_full_text 为独立文档
    RAG-->>I: 返回 doc_id=doc_policy_001

    I->>R: ③ 更新 rag_refs 追加引用
    Note over R: rag_refs: [{kb_id, doc_id: "doc_policy_001", relation: "policy_full_text"}]

    Note over I: ... 后续 video_summary 采集完成 ...
    I->>RAG: ④ 上传 video_summary 为独立文档
    RAG-->>I: 返回 doc_id=doc_video_001
    I->>R: ⑤ rag_refs 追加 {doc_id: "doc_video_001", relation: "video_summary"}
```

**每个 ragflow 属性独立一个文档**，理由：

| 设计 | 优势 | 劣势 |
|------|------|------|
| 每属性独立文档 ✅ | 独立更新（不影响其他）、独立 TTL、检索精准 | rag_refs 数组稍长 |
| 合并为一个文档 ❌ | rag_refs 简单 | 更新一个属性需重建整个文档、chunk 混杂 |

**Step 3: Query Router 读取 — 按 relation 字段精确路由**

```mermaid
graph TD
    Query["Agent: 比亚迪汉的补贴政策和用户评价"] --> Router[Query Router]

    Router --> R1[Registry 查 entity<br/>获取 rag_refs 数组]
    R1 --> Filter[按 relation 筛选]

    Filter -->|relation=policy_full_text| RAG1[RAGFlow 检索 doc_policy_001]
    Filter -->|relation=user_review_digest| RAG2[RAGFlow 检索 doc_review_001]

    RAG1 --> Merge[结果融合]
    RAG2 --> Merge
    Merge --> Response[返回 Agent]
```

```python
# Query Router 伪代码
async def query_ragflow_properties(entity_id: str, needed_props: list[str]):
    entity = await registry.get(entity_id)

    # 从 rag_refs 中按 relation 筛选需要的文档
    target_docs = [
        ref for ref in entity.rag_refs
        if ref["relation"] in needed_props
    ]

    # 并行检索多个文档
    results = await asyncio.gather(*[
        ragflow.search(doc["kb_id"], doc["doc_id"], query=user_query)
        for doc in target_docs
    ])

    return merge_results(results)
```

#### 1.11.2 三层职责分离总结

| 层 | 关心什么 | 不关心什么 | 操作 |
|----|---------|-----------|------|
| **Scheduler** | `bound_sources[]` → `connector_ref` 调度 | 落地底座是什么 | 按 SourceBinding 聚合为采集任务 |
| **Indexer** | 派生底座（`type×supply×carrier×shape`）+ 属性值 | 供给者、连接细节 | 按派生底座路由写入目标系统 |
| **Query Router** | 派生底座 + `rag_refs.relation` | 供给者、连接细节 | 按 relation 精确检索对应文档 |

这就是"单层属性自描述"的核心价值——每个属性自带全部元数据，不同引擎组件各取所需，互不干扰。新增一个长文本属性只需声明 `type: text`，引擎自动派生落 RAGFlow，无需修改调度器、写入器或查询路由的代码。

### 1.12 三轨状态模型

实体具有三种独立演进的状态，各司其职：

```mermaid
graph LR
    subgraph 管理状态 [lifecycle_state — 引擎控制]
        L1[active] --> L2[expired]
        L1 --> L3[superseded]
        L1 --> L4[archived]
    end

    subgraph 质量状态 [quality_state — 事实状态维护]
        Q1[unverified] --> Q2[verified]
        Q1 --> Q3[conflict]
        Q3 --> Q2
        Q1 --> Q5[rejected]
        Q3 --> Q5
        Q2 --> Q3
    end

    subgraph 业务状态 [business_state — 本体定义]
        B1[props.sale_status<br/>pre_sale / on_sale / discontinued]
    end
```

#### 1.12.1 三轨状态职责

| 状态轨 | 控制者 | 决定什么 | 对外开放 |
|--------|--------|---------|---------|
| **lifecycle_state** | 引擎自动 | 数据是否可见、是否触发级联清理 | ❌ 不开放（引擎硬逻辑） |
| **quality_state** | 引擎 + 人工审核 | Agent 引用时的置信度标注 | ❌ 枚举不开放，✅ 行为可配置 |
| **business_state** | 采集数据驱动 | 业务语义（在售/停售/召回中） | ✅ 完全开放（本体 YAML 定义） |

#### 1.12.2 管理状态（lifecycle_state）

```mermaid
stateDiagram-v2
    [*] --> active: 入库
    active --> expired: expires_at 到期
    active --> superseded: 新版本覆盖（content_hash 变化）
    active --> archived: 手动归档
    expired --> active: 重新采集成功
    superseded --> [*]: 级联清理（Graph + RAG + OBS）
    archived --> [*]: 级联清理
```

引擎硬逻辑：
- 只有 `active` 的实体参与查询
- `superseded` / `archived` 触发跨系统级联清理
- `expired` 触发重新采集调度

#### 1.12.3 质量状态（quality_state）与事实状态维护

`quality_state` 是 Harvest 的 Truth Maintenance（事实状态维护）最小实现。这里的 Truth 不是哲学上的绝对真理，而是系统当前承认哪些事实、拒绝哪些事实、哪些事实仍有冲突的运行状态。

第一阶段只维护四个事实承认状态：

```mermaid
stateDiagram-v2
    [*] --> unverified: 首次入库 / 新候选
    unverified --> verified: 规则通过 / 人工确认 / 可信来源胜出
    unverified --> conflict: 多来源数据冲突
    conflict --> verified: 审核或规则选出当前值
    conflict --> rejected: 候选被拒绝
    verified --> conflict: 新证据挑战当前值
    unverified --> rejected: 审核拒绝 / 规则判定无效
    rejected --> [*]: 退出正式查询路径，保留审计
```

质量状态对 Agent 回答和 Action 门控的影响：

| quality_state | Agent / Action 行为 |
|--------------|---------------------|
| verified | 可作为正式查询、规则推理和 Action 门控依据 |
| unverified | 不进入正式门控；如展示必须标注“数据待验证” |
| conflict | 不作为单一事实引用；可展示多来源对比并触发审核/缺口归因 |
| rejected | 不可见于正式查询；仅保留审计和负样本价值 |

`pending_review` 是 Review Workbench 的流程队列状态，不是事实承认状态；`stale`、`expired`、`superseded` 属于 lifecycle / freshness / sync，不混入 quality_state。

同一字段采用 `1 个 current value + N 个 candidate assertions`：正式查询只读 verified current value，候选断言保留各自的 Provenance、ReviewDecision 和质量状态。

#### 1.12.4 业务状态（business_state）

业务状态是**普通属性**，存在 `props` JSON 中，由本体 YAML 定义。每种实体的业务状态不同：

```yaml
# 不同实体的业务状态定义
VehicleTrim.sale_status: [pre_sale, on_sale, discontinued, limited]
SubsidyPolicy.policy_status: [draft, effective, expired, revoked]
VehicleRecall.recall_progress: [announced, in_progress, completed]
Complaint.resolution_status: [pending, processing, resolved, rejected]
```

引擎不理解业务状态的语义，只负责采集和存储。Agent 导师通过回答边界规则决定如何使用业务状态。

### 1.13 Entity 表最终设计

```sql
CREATE TABLE entity (
    -- 身份
    id VARCHAR(64) PRIMARY KEY,
    entity_type VARCHAR(50) NOT NULL,
    source_id VARCHAR(64) NOT NULL,
    content_hash VARCHAR(64) NOT NULL,

    -- 三轨状态
    lifecycle_state ENUM('active','expired','superseded','archived') DEFAULT 'active',
    quality_state ENUM('unverified','verified','rejected','conflict') DEFAULT 'unverified',
    quality_score FLOAT,
    quality_note TEXT,
    reviewed_at DATETIME,
    reviewed_by VARCHAR(64),

    -- 结构化维度（不再使用 MySQL 虚拟列，改由 ClickHouse 宽表承载查询加速）
    -- MySQL 只存 props JSON，ClickHouse 通过 CDC 同步并展开为原生列
    -- 本体 index_hint 声明的属性自动同步到 ClickHouse entity_analytics 表

    -- 全部属性（含业务状态）
    props JSON NOT NULL,

    -- 跨系统引用
    graph_node_id VARCHAR(128),
    rag_refs JSON,
    oss_refs JSON,          -- shape=object_ref 属性的物化文件定位器（OBS ref_id，不可变，采集时落库）

    -- 时间戳
    fetched_at DATETIME NOT NULL,
    expires_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    -- 溯源
    canonical_url VARCHAR(1000),

    -- 索引（固定索引，查询加速由 ClickHouse 承担）
    INDEX idx_lifecycle (entity_type, lifecycle_state),
    INDEX idx_quality (entity_type, quality_state),
    INDEX idx_expires (lifecycle_state, expires_at),
    UNIQUE KEY uk_dedup (entity_type, source_id, content_hash)
    -- 动态索引由引擎根据本体 index_hint 声明自动生成：
    -- INDEX idx_dim_xxx (entity_type, dim_xxx, lifecycle_state)
);
```

### 1.14 三轨状态协同查询示例

```
Agent 问："比亚迪汉多少钱"

Query Router:
  1. WHERE lifecycle_state = 'active'           → 过滤已过期/已归档
  2. WHERE entity_type = 'VehicleSPU'
     AND JSON_UNQUOTE(props->'$.brand') = '比亚迪'
     AND JSON_UNQUOTE(props->'$.series') = '汉'
     （MySQL JSON 存储 + ClickHouse 宽表查询加速）
  3. 读取 quality_state → 决定置信度标注
  4. 读取 props.sale_status → 决定业务上下文

Agent 回答（quality=verified, sale_status=on_sale）：
  "比亚迪汉 EV 旗舰型指导价 20.98 万元（在售，数据更新于 3 小时前）"

Agent 回答（quality=unverified, sale_status=discontinued）：
  "比亚迪汉 EV 旗舰型指导价 20.98 万元（已停售，数据待验证，仅供参考）"
```

---
