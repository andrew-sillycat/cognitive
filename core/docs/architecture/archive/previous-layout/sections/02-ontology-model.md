## 4. 本体模型设计 (Ontology Model)

### 4.0 四层本体架构与 DSL 驱动引擎

#### 核心思想：引擎 = DSL 解释器

平台的核心设计原则是**引擎不包含任何行业知识**。引擎是一个 DSL 解释器——它只理解 L0 定义的语法和执行语义，L1/L2 的任何变化都不需要改引擎代码。

```
┌─────────────────────────────────────────────────────────────────┐
│ L3: 实例数据 (Instance Data)                                     │
│     运行时采集的具体记录，存储在 Registry/GraphStore/RAGFlow/OBS  │
├─────────────────────────────────────────────────────────────────┤
│ L2: 客户增量包 (Tenant Overlay)                                  │
│     租户级定制：追加属性、覆盖规则、注册私有数据源/管道           │
├─────────────────────────────────────────────────────────────────┤
│ L1: 行业预制包 (Industry Model Pack)                             │
│     行业知识骨架：实体、关系、属性、规则、连接器                  │
├══════════════════════════════════════════════════════════════════╡
│ L0: 平台 DSL (Ontology DSL Specification)                        │
│     引擎唯一理解的语言 — 定义语法 + 执行语义 + 扩展点            │
│     引擎 = L0 DSL 的解释器/运行时                                │
└─────────────────────────────────────────────────────────────────┘
```

**关键区别**：L0 不是"字段清单"，而是一套**可执行的 DSL 规范**——定义了语法（怎么写）、语义（什么意思）、和执行模型（引擎怎么跑）。

#### 各层职责

| 层级 | 谁定义 | 变更频率 | 形态 | 核心作用 |
|------|--------|---------|------|---------|
| **L0 平台 DSL** | 平台架构师 | 极低（大版本） | 引擎代码 = DSL 解释器 | 定义语法 + 执行语义 + 扩展注册机制 |
| **L1 行业预制包** | 行业架构师 | 低（季度级） | YAML（符合 L0 语法） | 行业知识骨架 + 注册行业管道/连接器 |
| **L2 客户增量包** | 客户/数据运营 | 中（周级） | YAML overlay 或 DB 配置 | 租户定制 + 注册私有数据源 |
| **L3 实例数据** | 引擎自动采集 | 高（分钟级） | Registry/GraphStore/RAGFlow/OBS | 具体业务记录 |

#### 各层设计原则

##### L0 设计原则 — 通用本体元模型

L0 是引擎唯一理解的语言规范。它定义"怎么写、什么意思、怎么跑"，但绝不包含任何行业知识。

| # | 原则 | 说明 |
|---|------|------|
| L0-1 | **语义驱动而非供给驱动** | 属性首先按语义本质分类（semantic_kind: structural/stateful/relational/derived/temporal），引擎据此自动决定冲突策略、缓存策略、存储路由。供给链路（source/pipeline/freshness）是第二维度 |
| L0-2 | **实体自描述** | 每个实体类型必须携带 `natural_language_definition`，使 LLM 无需行业预训练即可理解实体语义。引擎组装 prompt 时直接注入 |
| L0-3 | **不变式优先于散落校验** | 跨属性约束通过实体级 `invariants` 声明，Validator 统一执行。单属性校验是 invariants 的退化形式 |
| L0-4 | **软硬分离** | 规则必须声明 `execution_mode`（engine_only / llm_only / llm_with_verify）。引擎能确定性判断的不调 LLM，模糊场景才走推理 |
| L0-5 | **注册制扩展** | 类型、管道、存储、校验操作符、冲突策略均通过注册表扩展。L0 定义注册接口，L1 填充注册内容，L2 只能配置参数 |
| L0-6 | **派生属性本体化** | 计算属性通过 `derived_by` 指向规则 ID，引擎自动计算并缓存。不允许在应用层硬编码派生逻辑 |
| L0-7 | **生命周期形式化** | 实体状态迁移通过 `lifecycle.transitions` 声明，引擎强制校验状态转换合法性。非法转换拒绝执行 |
| L0-8 | **元模型稳定性** | L0 变更（新增元字段、新增 semantic_kind 枚举）是平台大版本升级，一年不超过两次。向后兼容 |

##### L1 设计原则 — 行业预制包

L1 使用 L0 语法描述行业知识骨架。它是"行业架构师的交付物"，不是"开发者的代码"。

| # | 原则 | 说明 |
|---|------|------|
| L1-1 | **纯声明式** | L1 只包含 YAML 声明（实体、属性、关系、规则、连接器配置），不包含任何可执行代码。handler 引用白名单 type，不引用 import path |
| L1-2 | **自包含可验证** | 一个 L1 包必须能独立通过 L0 Schema 校验。包内实体间的关系引用、规则引用必须闭合，不允许悬空引用 |
| L1-3 | **语义完整性** | 每个实体必须有 `natural_language_definition`；每个 relational 属性必须有 `relates_to`；每个 derived 属性必须有 `derived_by` |
| L1-4 | **不变式覆盖核心业务约束** | 行业核心业务规则必须表达为 invariants（如"成交价≤指导价"），不能只靠 LLM 推理。invariants 是引擎硬执行的底线 |
| L1-5 | **扩展注册白名单** | L1 可注册行业特有的管道、校验操作符、冲突策略，但必须引用平台代码已发布的白名单 type。新 handler 需走代码发布流程 |
| L1-6 | **版本化与迁移** | L1 包有语义版本号。大版本升级（删属性、改 identity、改 relation cardinality）必须附带 migration plan，引擎执行 ClickHouse 宽表重建 + MySQL props 数据清洗 |
| L1-7 | **行业无关的引擎行为** | L1 不能假设引擎有行业特定行为。"汽车行业需要 VIN 校验"不是引擎内置能力，而是 L1 注册 `vin_format` 操作符后引擎按注册表执行 |

##### L2 设计原则 — 租户增量包

L2 是租户级定制层。它在 L1 基础上做增量，不能破坏 L1 的结构完整性。

| # | 原则 | 说明 |
|---|------|------|
| L2-1 | **只增不删** | L2 只能追加属性、追加关系、追加数据源、覆盖规则参数。不能删除 L1 定义的实体或属性 |
| L2-2 | **配置不扩展** | L2 禁止注册新 handler、新管道类型、新冲突策略。只能配置 L1 已注册的扩展的参数 |
| L2-3 | **租户隔离** | L2 定制的属性、数据源、规则参数只对该租户可见。不影响其他租户的 L1 基线行为 |
| L2-4 | **两种形态** | 结构性定制（新属性/新关系）走 YAML overlay + 热加载；运营性定制（阈值/开关/策略参数）走 DB 配置 + 实时生效 |
| L2-5 | **合并后校验** | L2 overlay 合并到 L1 后，必须重新通过 L0 Schema 校验。不合法的 overlay 拒绝加载 |
| L2-6 | **可回退** | L2 overlay 支持版本回退。回退时引擎重新投影，已采集的 L2 扩展属性数据保留但不再参与推理 |

#### L0 平台 DSL — 语法、语义、执行模型

L0 的本质是：**引擎唯一理解的语言规范**。它定义三件事：

```
L0 = 语法（怎么写） + 语义（什么意思） + 执行模型（引擎怎么跑）
```

##### 1. 类型系统 — 属性值的行为定义

引擎不硬编码"int 怎么校验"，而是通过类型系统注册每种类型的行为：

```python
# L0 类型系统 — 每种类型注册自己的行为
@dataclass
class TypeDefinition:
    name: str                          # "int", "text", "enum", "file"...
    validator: Callable                 # 校验函数
    storage_hint: str                   # 默认存储建议
    comparator: Callable | None         # 对比函数（用于 UC-8 规则对比）
    aggregator: Callable | None         # 聚合函数（用于 SPU 聚合 SKU）

# 内置类型注册表
TYPE_REGISTRY = {
    "int":    TypeDefinition("int",    validate_int,    "registry", compare_numeric, agg_range),
    "float":  TypeDefinition("float",  validate_float,  "registry", compare_numeric, agg_range),
    "string": TypeDefinition("string", validate_string, "registry", compare_exact,   None),
    "text":   TypeDefinition("text",   validate_text,   "ragflow",  None,            None),
    "enum":   TypeDefinition("enum",   validate_enum,   "registry", compare_enum,    agg_distinct),
    "file":   TypeDefinition("file",   validate_file,   "obs",      None,            None),
    "json":   TypeDefinition("json",   validate_json,   "registry", None,            None),
    "list":   TypeDefinition("list",   validate_list,   "registry", None,            agg_union),
    # ... L1 可以注册新类型（见扩展点）
}
```

##### 2. 管道注册 — pipeline 不是硬编码枚举

引擎不硬编码"playwright_extract 调哪个函数"，而是通过注册机制：

```python
# L0 管道注册机制
class PipelineRegistry:
    _handlers: dict[str, PipelineHandler] = {}

    @classmethod
    def register(cls, name: str, handler: PipelineHandler):
        cls._handlers[name] = handler

    @classmethod
    def execute(cls, name: str, task: AcquisitionTask) -> ExtractionResult:
        return cls._handlers[name].run(task)

# 引擎内置管道（L0 自带）
PipelineRegistry.register("api_extract",        ApiExtractHandler())
PipelineRegistry.register("playwright_extract", PlaywrightExtractHandler())
PipelineRegistry.register("doc_parse_extract",  DocParseHandler())
PipelineRegistry.register("manual",             ManualInputHandler())

# L1 行业包可注册新管道（引擎代码不改）
PipelineRegistry.register("video_process",      VideoProcessHandler())    # 汽车行业需要
PipelineRegistry.register("dicom_parse",        DicomParseHandler())      # 医药行业需要
```

##### 3. 存储路由注册 — storage 不是硬编码 if-else

```python
# L0 存储适配器注册
class StorageRegistry:
    _adapters: dict[str, StorageAdapter] = {}

    @classmethod
    def register(cls, name: str, adapter: StorageAdapter):
        cls._adapters[name] = adapter

    @classmethod
    def write(cls, name: str, entity_id: str, data: dict):
        return cls._adapters[name].write(entity_id, data)

    @classmethod
    def read(cls, name: str, entity_id: str, fields: list[str]):
        return cls._adapters[name].read(entity_id, fields)

# 引擎内置存储（L0 自带）
StorageRegistry.register("registry",   RegistryAdapter(mysql_pool))
StorageRegistry.register("ragflow",    RAGFlowAdapter(ragflow_client))
StorageRegistry.register("obs",        OBSAdapter(obs_client))
StorageRegistry.register("graphstore", GraphStoreAdapter(falkordb_client))

# L1/L2 可注册新存储（如客户自有 ES）
StorageRegistry.register("customer_es", ElasticsearchAdapter(es_config))
```

##### 4. 规则求值器 — validation/trust/conflict 是表达式 DSL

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

##### 4.1 脚本沙箱 — 复杂规则的受限 Python 执行环境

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
    execution_mode: engine_only
```

**InvariantEngine 集成**：Validator 执行校验时自动选择求值器：
- `validation` 字段为 dict（不含 `script` key）→ RuleEvaluator
- `validation` 字段含 `script` key → ScriptEvaluator

##### 5. 冲突仲裁注册 — strategy 是可扩展的

```python
# L0 冲突策略注册
class ConflictStrategyRegistry:
    _strategies: dict[str, ConflictStrategy] = {}

    @classmethod
    def register(cls, name: str, strategy: ConflictStrategy):
        cls._strategies[name] = strategy

    @classmethod
    def resolve(cls, name: str, candidates: list[CandidateValue]) -> Resolution:
        return cls._strategies[name].resolve(candidates)

# 引擎内置策略（L0 自带）
ConflictStrategyRegistry.register("trust_then_recency", TrustThenRecencyStrategy())
ConflictStrategyRegistry.register("latest_wins",        LatestWinsStrategy())
ConflictStrategyRegistry.register("manual_review",      ManualReviewStrategy())
ConflictStrategyRegistry.register("majority_vote",      MajorityVoteStrategy())

# L1 注册行业特有策略（引擎代码不改）
ConflictStrategyRegistry.register("price_band_check",   PriceBandStrategy())  # 汽车：价格在合理区间内才接受
```

##### 6. 扩展点总览

| 扩展点 | L0 内置 | L1 可引用（白名单） | 注册方式 |
|--------|---------|-------------------|---------|
| 属性类型 | int/float/string/text/enum/bool/date/json/file/list | 自定义类型 | 平台代码发布 → `TypeRegistry` |
| 采集管道 | api_extract/playwright_extract/doc_parse/manual | video_process/dicom_parse/... | 平台代码发布 → `PIPELINE_WHITELIST` |
| 存储适配器 | registry/ragflow/obs/graphstore | customer_es/custom_db/... | 平台代码发布 → `StorageRegistry` |
| 校验操作符 | min/max/regex/enum_values/required/lte_field | vin_format/ndc_format/... | 平台代码发布 → `VALIDATOR_WHITELIST` |
| 冲突策略 | trust_then_recency/latest_wins/manual_review/majority_vote | price_band_check/... | 平台代码发布 → `STRATEGY_WHITELIST` |
| 连接器类型 | RestApi/Playwright/RSS/... | 配置参数（不可注册新类型） | L2 只能配置，不能扩展 |

#### 引擎作为 DSL 解释器的执行模型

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

#### 这个设计解决了什么问题

| 场景 | 没有 L0 DSL | 有 L0 DSL |
|------|------------|-----------|
| 医药行业需要 DICOM 解析管道 | 改引擎代码，加 if-else | L1 注册 `dicom_parse` handler，引擎不改 |
| 客户要求接入自有 ES | 改 Storage Router 代码 | L2 注册 `customer_es` adapter，引擎不改 |
| 新行业需要"竞价排名"冲突策略 | 改 Validator 代码 | L1 注册 `auction_priority` strategy，引擎不改 |
| 汽车行业需要 VIN 码校验 | 改 Validator 加 VIN 正则 | L1 注册 `vin_format` 操作符，引擎不改 |
| 新增 `compliance_level` 属性元字段 | 改引擎解析器 + 所有组件 | ❌ 这个确实需要改 L0（大版本升级） |

**最后一行是关键**：L0 本身的变更（新增元字段）仍然需要改引擎代码，但这是**平台大版本升级**（一年一次），而不是每次接新行业/新客户都改。

#### L1/L2 的扩展注册方式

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

#### L2 的两种实现形态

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

#### L1 行业预制包 — 用 DSL 描述行业知识

L1 使用 L0 定义的 DSL 语法，声明行业实体/属性/规则，并注册行业特有的管道和策略：

```yaml
# L1: model-pack-auto-retail/ontology/entities/vehicle_spu.yaml
entity: VehicleSPU
alias: 车型SPU
natural_language_definition: |
  一款车型的标准产品单元，由品牌+车系+年款唯一确定。
  是价格区间、动力类型、评测、政策的挂载主体。

identity:
  fields: [brand, series, year]
  match_strategy: exact

invariants:
  - { name: 在售必须有价格, expression: "business_state='on_sale' implies price_range IS NOT NULL", severity: error }

properties:
  brand:            { type: string, semantic_kind: structural, source: brand-official, pipeline: api_extract, freshness: 30d, storage: registry }
  series:           { type: string, semantic_kind: structural, source: brand-official, pipeline: api_extract, freshness: 30d, storage: registry }
  price_range:      { type: json,   semantic_kind: stateful,   source: industry-platform, pipeline: api_extract, freshness: 6h, storage: registry }
  powertrain_types: { type: list,   semantic_kind: structural, source: brand-official, pipeline: api_extract, freshness: 7d, storage: registry }
  value_score:      { type: float,  semantic_kind: derived,    derived_by: RULE-CALC-SPU-VALUE, storage: registry }

relations:
  - { type: has_sku, target: VehicleSKU, cardinality: one_to_many }
  - { type: competes_with, target: VehicleSPU, cardinality: many_to_many }

rules:
  - id: RULE-CALC-SPU-VALUE
    execution_mode: engine_only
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

#### L2 客户增量包 — 租户定制（不改 L1）

```yaml
# L2: tenant-overlays/dealer-group-a/overlay.yaml
extends: model-pack-auto-retail-v1.2

entity_overlays:
  VehicleSKU:
    add_properties:
      dealer_cost: { type: int, semantic_kind: stateful, source: dealer-erp-api, pipeline: api_extract, freshness: 24h, storage: registry, display: { visibility: internal } }
    add_relations:
      - { type: sold_by, target: Dealer, cardinality: many_to_many }

rule_overlays:
  VehicleSKU:
    conflict: { strategy: manual_review }
    alerting: { gap_threshold: 1h }

add_sources:
  - { id: dealer-erp-api, type: api, trust_level: official, connector_type: RestApiConnector }

add_entities:
  Dealer:
    alias: 经销商
    natural_language_definition: 汽车经销商门店，是 SKU 的销售渠道
    identity:
      fields: [dealer_code]
    properties:
      dealer_code: { type: string, semantic_kind: structural, storage: registry }
      dealer_name: { type: string, semantic_kind: structural, storage: registry }
```

#### L3 实例数据 — 运行时记录

引擎按 L1+L2 合并后的 Schema 采集数据，存入各底座：

```
Registry:  entity{id:"SPU_BYD_HAN_2025", type:"VehicleSPU", props:{brand:"比亚迪", series:"汉", ...}}
GraphStore: (VehicleSPU:SPU_BYD_HAN_2025) --has_sku--> (VehicleSKU:SKU_HAN_25_EV_506)
RAGFlow:   doc{id:"doc_byd_han_brochure", content:"官方宣传册全文..."}
OBS:       file{path:"raw/brand-official/byd-han-2025-brochure.pdf"}
```

#### 四层加载流程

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

### 4.1 实体类型元模型 (Entity Type Meta-Schema)

本体采用**语义驱动 + 引擎投影**设计。每个实体类型是一个自描述单元，携带自然语言定义（供 LLM 理解）、身份规则、生命周期状态机、不变式约束、属性声明和关系声明。引擎按需投影出调度视图、校验视图、存储路由视图。

#### 实体类型定义规范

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
    properties:
      sync_state: list[enum]       # 同步状态轨 [pending, active, stale, expired]
      quality_state: list[enum]    # 质量状态轨 [draft, pending_review, approved, rejected]
      business_state: list[enum]   # 业务状态轨（行业自定义）
      transitions: list[object]    # 状态转换规则
        # - { from: "quality:draft", to: "quality:approved", trigger: validator_pass }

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
    type: map[string, PropertyMetaSchema]   # 见 §4.2

  # ─── 关系声明 ───
  relations:
    type: list[object]
    item_schema:
      target: string           # 目标实体类型名
      type: string             # 关系类型名（如 belongs_to, has_sku, eligible_for）
      cardinality: enum        # [one_to_one, one_to_many, many_to_one, many_to_many]
      properties: list[string] # 关系上的属性（如 overlap_score）

  # ─── 关联规则 ───
  rules:
    type: list[object]
    item_schema:
      id: string               # 规则 ID
      execution_mode: enum     # [engine_only, llm_only, llm_with_verify]
      expression: string       # 引擎可执行的条件表达式
      ai_assert_template: text # LLM 推理时的判断模板
      on_conflict: enum        # [engine_wins, llm_wins, engine_wins_and_flag]
```

#### 完整实体示例（汽车 SPU）

以下展示改造后的实体定义，体现 semantic_kind、natural_language_definition、invariants、execution_mode 四大新模式：

```yaml
entity: VehicleSPU
alias: 车型SPU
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
  # --- structural（极少变化的固有属性）---
  brand:
    type: string
    semantic_kind: structural
    source: brand-official
    pipeline: api_extract
    freshness: 30d
    storage: registry
    display: { label: 品牌, visibility: public }
  series:
    type: string
    semantic_kind: structural
    source: brand-official
    pipeline: api_extract
    freshness: 30d
    storage: registry
    display: { label: 车系, visibility: public }
  year:
    type: int
    semantic_kind: structural
    source: brand-official
    pipeline: api_extract
    freshness: 30d
    storage: registry
    validation: { min: 2000, max: 2030 }
    display: { label: 年款 }
  powertrain_types:
    type: list
    semantic_kind: structural
    source: brand-official
    pipeline: api_extract
    freshness: 7d
    storage: registry
    display: { label: 动力类型 }

  # --- stateful（有限变化的业务状态）---
  sale_status:
    type: enum
    semantic_kind: stateful
    values: [pre_sale, on_sale, discontinued]
    source: brand-official
    pipeline: api_extract
    freshness: 24h
    storage: registry
    index_hint: virtual_column
    graph_projection: { enabled: true, sync_on: write }
    display: { label: 销售状态, visibility: public }
  price_range:
    type: json
    semantic_kind: stateful
    source: industry-platform
    pipeline: api_extract
    freshness: 6h
    storage: registry
    inference: { queryable: true, comparable: true }
    display: { label: 价格区间, format: "{min/10000}~{max/10000}万" }
  sku_count:
    type: int
    semantic_kind: stateful
    source: brand-official
    pipeline: api_extract
    freshness: 24h
    storage: registry
    display: { label: 在售配置数 }

  # --- relational（指向其他实体）---
  brand_id:
    type: string
    semantic_kind: relational
    relates_to: vehicle_brand
    storage: graphstore
    display: { label: 所属品牌 }

  # --- derived（规则计算）---
  value_score:
    type: float
    semantic_kind: derived
    derived_by: RULE-CALC-SPU-VALUE
    storage: registry
    display: { label: 综合评分, format: "{value}分" }
    inference: { queryable: true, comparable: true, aggregatable: true }

  # --- 长文本 ---
  series_review_summary:
    type: text
    semantic_kind: structural
    source: ugc-social
    pipeline: doc_parse_extract
    freshness: 30d
    storage: ragflow
    trust: { level: ugc, auto_approve: false }
    display: { label: 车系评测摘要 }
  official_brochure:
    type: file
    semantic_kind: structural
    source: brand-official
    pipeline: doc_parse_extract
    freshness: 30d
    storage: obs
    lifecycle: { ttl: permanent }

relations:
  - { target: vehicle_brand, type: belongs_to, cardinality: many_to_one }
  - { target: vehicle_sku, type: has_sku, cardinality: one_to_many }
  - { target: vehicle_spu, type: competes_with, cardinality: many_to_many, properties: [overlap_score, segment] }
  - { target: subsidy_policy, type: eligible_for, cardinality: many_to_many }

rules:
  - id: RULE-CALC-SPU-VALUE
    execution_mode: engine_only
    expression: "AVG(skus.range_km) * 0.3 + (500000 - price_range.min) / 10000 * 0.4 + sku_count * 0.3"

  - id: RULE-SPU-SUBSIDY-CHECK
    execution_mode: llm_with_verify
    ai_assert_template: |
      判断该车型是否符合新能源补贴条件：
      1. 动力类型包含纯电或插混
      2. 至少一个 SKU 纯电续航 >= 300km
      3. 最低配置指导价 <= 33.8万元
      4. 在工信部推荐目录中
    condition_expression: |
      ('纯电' IN powertrain_types OR '插混' IN powertrain_types)
      AND EXISTS(skus WHERE range_km >= 300)
      AND price_range.min <= 338000
    on_conflict: engine_wins_and_flag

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
  # --- structural ---
  sku_code:
    type: string
    semantic_kind: structural
    source: brand-official
    pipeline: api_extract
    freshness: 30d
    storage: registry
    display: { label: SKU编码 }
  sku_name:
    type: string
    semantic_kind: structural
    source: brand-official
    pipeline: api_extract
    freshness: 30d
    storage: registry
    display: { label: 配置名称 }
  powertrain:
    type: enum
    semantic_kind: structural
    values: [EV, DM-i, DM-p, PHEV, ICE]
    source: brand-official
    pipeline: api_extract
    freshness: 30d
    storage: registry
    index_hint: virtual_column
    display: { label: 动力类型 }
  range_km:
    type: int
    semantic_kind: structural
    source: brand-official
    pipeline: api_extract
    freshness: 7d
    storage: registry
    validation: { min: 50, max: 2000 }
    index_hint: range
    display: { label: 续航里程, unit: km }
    inference: { queryable: true, comparable: true, aggregatable: true }
  trim_level:
    type: enum
    semantic_kind: structural
    values: [舒适型, 豪华型, 尊贵型, 旗舰型, 智驾型]
    source: brand-official
    pipeline: api_extract
    freshness: 30d
    storage: registry
    display: { label: 配置等级 }

  # --- stateful ---
  guide_price_yuan:
    type: int
    semantic_kind: stateful
    source: brand-official
    pipeline: api_extract
    freshness: 7d
    storage: registry
    validation: { min: 50000, max: 5000000 }
    trust: { level: official, auto_approve: true }
    anomaly:
      threshold: 0.15
      threshold_abs: 30000
      min_base: 50000
    index_hint: range
    display: { label: 指导价, unit: 元, format: "¥{value}" }
    inference: { queryable: true, comparable: true, aggregatable: true }

  # --- temporal（高频时序）---
  actual_price_yuan:
    type: int
    semantic_kind: temporal
    source: industry-platform
    pipeline: playwright_extract
    freshness: 6h
    storage: registry
    trust: { level: industry, conflict_strategy: latest_wins }
    display: { label: 成交价, unit: 元, format: "¥{value}" }
    inference: { queryable: true, comparable: true, aggregatable: true }
  inventory:
    type: int
    semantic_kind: temporal
    source: dealer-system
    pipeline: api_extract
    freshness: 1h
    storage: registry
    trust: { level: industry, conflict_strategy: latest_wins }
    validation: { min: 0 }
    display: { label: 库存, unit: 辆 }
  available_colors:
    type: list
    semantic_kind: temporal
    source: dealer-system
    pipeline: api_extract
    freshness: 6h
    storage: registry
    display: { label: 可选颜色 }

  # --- relational ---
  spu_id:
    type: string
    semantic_kind: relational
    relates_to: vehicle_spu
    storage: registry
    display: { label: 所属SPU }

relations:
  - { target: vehicle_spu, type: belongs_to, cardinality: many_to_one }
  - { target: vehicle_recall, type: has_recall, cardinality: one_to_many }

rules:
  conflict: { strategy: latest_wins }
  alerting: { gap_threshold: 2h, channel: feishu }
```

#### semantic_kind 驱动引擎自动行为

引擎根据 `semantic_kind` 自动决定处理策略，无需行业硬编码：

| semantic_kind | 冲突策略 | 缓存策略 | 异常检测 | 存储倾向 |
|---------------|---------|---------|---------|---------|
| **structural** | manual_review（变化即异常） | 长缓存（7d+） | 任何变化都告警 | registry |
| **stateful** | trust_then_recency | 中缓存（1h~24h） | 按 anomaly 配置 | registry + graph_projection |
| **relational** | 跟随目标实体 | 跟随目标实体 | 不适用 | graphstore |
| **derived** | 不冲突（引擎计算） | 按依赖属性失效 | 不适用 | registry |
| **temporal** | latest_wins（短路） | 短缓存（≤1h） | 宽松阈值 | registry（高频可路由时序库） |

```python
# 引擎根据 semantic_kind 自动选择冲突策略（L0 内置逻辑）
DEFAULT_CONFLICT_BY_KIND = {
    "structural": "manual_review",
    "stateful":   "trust_then_recency",
    "relational": "follow_target",
    "derived":    "no_conflict",
    "temporal":   "latest_wins",
}

def resolve_conflict_strategy(prop: PropertyDef) -> str:
    # 属性显式声明优先
    if prop.trust and prop.trust.conflict_strategy:
        return prop.trust.conflict_strategy
    # 否则按 semantic_kind 自动决定
    return DEFAULT_CONFLICT_BY_KIND[prop.semantic_kind]
```

#### 查询场景验证

| 用户问题 | 命中实体 | 查询路径 |
|---------|---------|---------|
| "比亚迪汉多少钱" | VehicleSPU | → price_range: 16.58~22.58万 |
| "比亚迪汉纯电版有哪些" | VehicleSKU | → WHERE spu_id=SPU_BYD_HAN_2025 AND powertrain='EV' → 2条 |
| "续航700以上的汉" | VehicleSKU | → WHERE range_km >= 700 → SKU_HAN_25_EV_701 |
| "比亚迪汉有现车吗" | VehicleSKU | → SUM(inventory) WHERE spu_id=... → 46台 |
| "汉EV和Model 3哪个好" | VehicleSPU | → competes_with 关系 + SKU 属性聚合对比 |
| "汉DM-i 200公里版多少钱" | VehicleSKU | → 精确命中 SKU_HAN_25_DMI_200 → 225,800 |

#### GraphStore 关系拓扑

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

### 4.2 属性元模型 (Property Meta-Schema)

每个属性是一个自描述单元，携带语义分类、供给链路和消费规则。以下是属性元模型的形式化定义：

```yaml
# 属性元模型定义 — 每个 property 的完整 Schema
PropertyMetaSchema:
  # ─── 基础类型 ───
  type:                    # [必填] 数据类型
    enum: [int, float, string, text, enum, bool, date, datetime, json, file, url, list]

  # ─── 语义分类（驱动引擎自动行为）───
  semantic_kind:           # [必填] 属性语义本质
    enum: [structural, stateful, relational, derived, temporal]
    description: |
      structural — 实体固有属性，极少变化（品牌、轴距、车系名）
      stateful   — 业务状态，有限变化（在售/停售、指导价、审核状态）
      relational — 指向其他实体的引用（所属品牌、适用政策）
      derived    — 由规则计算得出（综合评分、性价比指数、完成率）
      temporal   — 高频时序数据（库存、成交价、浏览量）
    engine_behavior: |
      引擎根据 semantic_kind 自动决定：
        冲突策略默认值、缓存 TTL、异常检测灵敏度、存储路由建议

  # ─── 派生属性专用 ───
  derived_by:              # [semantic_kind=derived 时必填] 计算规则 ID
    type: string
    description: 指向 rules 中的规则 ID，引擎自动计算并缓存

  # ─── 关系属性专用 ───
  relates_to:              # [semantic_kind=relational 时必填] 目标实体类型
    type: string
    description: 指向目标实体类型名，引擎据此建立图谱边

  # ─── 供给链路（从哪来、怎么采）───
  source:                  # [必填，derived/relational 除外] 数据来源 ID
    type: string
    examples: [brand-official, gov-portal, industry-platform, video-platform, ugc-social]

  pipeline:                # [必填，derived/relational 除外] 采集管道类型
    enum: [api_extract, playwright_extract, doc_parse_extract, video_process, rss_poll, manual]

  freshness:               # [必填，derived/relational 除外] 数据新鲜度要求
    enum: [1h, 6h, 24h, 7d, 30d, on_demand]

  # ─── 存储路由（存哪里）───
  storage:                 # [必填] 目标存储系统
    enum: [registry, ragflow, obs, graphstore]
    description: |
      registry  → Entity Registry MySQL (props JSON)
      ragflow   → RAGFlow 文档检索（全文/向量）
      obs       → OBS 对象存储（文件）
      graphstore  → GraphStore 知识图谱（关系属性）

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

#### 属性字段分类

| 分类 | 字段 | 必填 | 决定什么 |
|------|------|------|---------|
| **类型** | `type` | ✅ | 数据类型、校验基线 |
| **语义** | `semantic_kind` | ✅ | 引擎自动行为（冲突策略、缓存、异常检测） |
| **供给** | `source`, `pipeline`, `freshness` | ✅* | 从哪采、怎么采、多久采一次（derived/relational 除外） |
| **存储** | `storage` | ✅ | 写入哪个存储系统 |
| **派生** | `derived_by` | ✅* | 计算规则 ID（semantic_kind=derived 时必填） |
| **关联** | `relates_to` | ✅* | 目标实体类型（semantic_kind=relational 时必填） |
| **校验** | `validation` | ❌ | 入库前数据质量门控 |
| **异常** | `anomaly` | ❌ | 异常检测阈值（threshold/threshold_abs/min_base） |
| **生命周期** | `lifecycle` | ❌ | 过期策略、归档策略 |
| **信任** | `trust` | ❌ | 冲突解决、审核策略 |
| **展示** | `display` | ❌ | Agent 回答时的格式化 |
| **推理** | `inference` | ❌ | 是否参与推理引擎 |
| **索引** | `index_hint` | ❌ | 声明式索引策略（虚拟列/范围/全文） |
| **图投影** | `graph_projection` | ❌ | 是否复制到 GraphStore 节点属性 |

#### 属性类型与存储映射

```mermaid
graph LR
    subgraph 属性类型
        T1[int / float / string / enum / bool / date]
        T2[text — 长文本]
        T3[file — 文件]
        T4[json — 结构化对象]
        T5[list — 列表]
    end

    subgraph 默认存储路由
        S1[(Registry<br/>props JSON)]
        S2[(RAGFlow<br/>文档检索)]
        S3[(OBS<br/>对象存储)]
        S4[(Registry<br/>props JSON)]
    end

    T1 -->|storage: registry| S1
    T2 -->|storage: ragflow| S2
    T3 -->|storage: obs| S3
    T4 -->|storage: registry| S4
    T5 -->|storage: registry| S4
```

#### 完整属性示例（带全部元数据）

```yaml
properties:
  guide_price_yuan:
    # 基础
    type: int
    # 供给
    source: brand-official
    pipeline: api_extract
    freshness: 24h
    # 存储
    storage: registry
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
    type: text
    source: gov-portal
    pipeline: doc_parse_extract
    freshness: 7d
    storage: ragflow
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
    type: file
    source: video-platform
    pipeline: video_process
    freshness: on_demand
    storage: obs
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

#### 属性继承与默认值

为减少 YAML 冗余，支持实体级默认值 + 属性级覆盖：

```yaml
entity: VehicleTrim
identity: [brand, model, year, trim_name]

# 实体级默认值（所有属性继承）
defaults:
  source: brand-official
  pipeline: api_extract
  freshness: 24h
  storage: registry
  trust: { level: official, auto_approve: true }
  inference: { queryable: true }

properties:
  guide_price_yuan:
    type: int
    validation: { min: 50000, max: 5000000 }
    # 其余继承 defaults

  actual_price_yuan:
    type: int
    source: industry-platform          # 覆盖 defaults.source
    pipeline: playwright_extract       # 覆盖 defaults.pipeline
    freshness: 6h                      # 覆盖 defaults.freshness
    trust: { level: industry, auto_approve: false }  # 覆盖
    validation: { lte_field: guide_price_yuan }

  policy_full_text:
    type: text
    source: gov-portal                 # 覆盖
    pipeline: doc_parse_extract        # 覆盖
    freshness: 7d                      # 覆盖
    storage: ragflow                   # 覆盖（长文本存 RAGFlow）
```

#### 引擎如何消费属性元数据

| 引擎组件 | 读取哪些字段 | 用途 |
|---------|------------|------|
| **Scheduler** | `source` + `pipeline` + `freshness` | 相同三元组聚合为一个采集任务 |
| **Crawler** | `source` + `pipeline` | 选择连接器和采集方式 |
| **Extractor** | `type` + `validation` | 指导 LLM 提取目标 Schema |
| **Validator** | `validation` + `trust` | 入库前校验 + 冲突解决 |
| **Indexer** | `storage` + `lifecycle` | 路由写入目标系统 + 设置 TTL |
| **Query Router** | `storage` + `type` | 查询时路由到正确存储 |
| **Reasoning Engine** | `inference` + `trust` | 判断属性是否参与推理 + 置信度 |
| **Agent** | `display` + `inference` | 格式化回答 + 决定是否展示 |

#### 存储路由决策：数据源 → 存储形态的判定规则

当一个外部数据源接入系统时，其产出的数据应该存到哪个存储系统？这个决策由**三层规则**共同决定：

```
┌─────────────────────────────────────────────────────────────────┐
│              存储路由决策 — 三层规则体系                          │
├─────────────────────────────────────────────────────────────────┤
│                                                                   │
│  Layer 1: 本体声明（静态，优先级最高）                            │
│  ─────────────────────────────────────                           │
│  本体 YAML 中属性的 storage 字段明确指定存储目标。               │
│  如果声明了，Indexer 直接遵循，不做推断。                        │
│                                                                   │
│  Layer 2: 数据源注册规则（半静态）                                │
│  ─────────────────────────────────                               │
│  SOURCE_REGISTRY 中的 storage_rules 字段，按 content_type        │
│  声明该数据源产出的默认存储路由。                                 │
│  当本体未声明 storage 时，使用数据源级规则。                     │
│                                                                   │
│  Layer 3: 运行时推断（动态，兜底）                                │
│  ─────────────────────────────────                               │
│  Extractor 产出数据后，Indexer 根据实际数据形态自动推断。        │
│  当 Layer 1 和 Layer 2 都未声明时，使用推断规则。                │
│                                                                   │
└─────────────────────────────────────────────────────────────────┘
```

**Layer 1: 本体声明（属性级）**

```yaml
# 本体 YAML — 属性明确声明存储目标
properties:
  guide_price_yuan:
    storage: registry          # 明确：存 Registry
  policy_full_text:
    storage: ragflow           # 明确：存 RAGFlow
  video_raw:
    storage: obs               # 明确：存 OBS
  belongs_to_brand:
    storage: graphstore          # 明确：存 GraphStore（关系属性）
```

**Layer 2: 数据源注册规则**

```yaml
# SOURCE_REGISTRY 中的 storage_rules 字段
source_registry:
  - id: brand-official
    name: "品牌官网"
    type: web-static
    storage_rules:                    # 数据源级存储路由规则
      default: registry              # 默认存 Registry
      by_content_type:
        html: registry               # HTML 提取结构化字段 → Registry
        pdf: ragflow                  # PDF 全文 → RAGFlow
        json: registry               # API JSON → Registry
        video: obs                    # 视频文件 → OBS
        audio: obs                    # 音频文件 → OBS
        image: obs                    # 图片 → OBS

  - id: gov-portal
    name: "政府门户"
    type: web-static
    storage_rules:
      default: ragflow               # 政策文档默认存 RAGFlow（长文本为主）
      by_content_type:
        html: ragflow                # 政策网页 → RAGFlow
        pdf: ragflow                 # 政策 PDF → RAGFlow
        json: registry               # 结构化数据 → Registry

  - id: industry-platform
    name: "行业平台"
    type: dynamic
    storage_rules:
      default: registry
      by_content_type:
        html: registry
        pdf: ragflow
      by_field_type:                 # 按提取字段类型路由
        structured: registry         # 结构化字段 → Registry
        text_gt_500: ragflow         # 长文本(>500字) → RAGFlow
        relation: graphstore           # 关系数据 → GraphStore
```

**Layer 3: 运行时推断规则（Indexer 内置）**

```mermaid
graph TD
    Data[Extractor 产出数据] --> HasOntology{本体声明了<br/>storage?}

    HasOntology -->|是| UseOntology[使用本体声明<br/>Layer 1]

    HasOntology -->|否| HasSourceRule{数据源声明了<br/>storage_rules?}

    HasSourceRule -->|是| UseSourceRule[使用数据源规则<br/>Layer 2]

    HasSourceRule -->|否| Infer[运行时推断<br/>Layer 3]

    Infer --> TypeCheck{数据形态?}

    TypeCheck -->|"结构化字段<br/>(int/float/string/enum/bool/date)"| ToRegistry[(Registry)]
    TypeCheck -->|"长文本 > 500 字"| ToRAGFlow[(RAGFlow)]
    TypeCheck -->|"文件 (pdf/video/audio/image)"| ToOBS[(OBS)]
    TypeCheck -->|"实体间关系"| ToGraph[(GraphStore)]
    TypeCheck -->|"JSON 对象 < 16KB"| ToRegistry2[(Registry props)]
    TypeCheck -->|"JSON 对象 ≥ 16KB"| ToRAGFlow2[(RAGFlow)]
```

**运行时推断的具体规则**：

| 数据形态 | 判定条件 | 路由目标 | 理由 |
|---------|---------|---------|------|
| 结构化标量 | type ∈ {int, float, string, enum, bool, date} | Registry | 可索引、可查询、可对比 |
| 短文本 | type=string, len ≤ 500 | Registry | 存 props JSON，查询快 |
| 长文本 | type=text, len > 500 | RAGFlow | 需要分块+向量检索 |
| 文件 | type=file, 或 content_type ∈ {pdf,video,audio,image} | OBS | 不可变存储+溯源 |
| 关系数据 | 包含 source_entity + target_entity + relation_type | GraphStore | 图遍历+路径推理 |
| 小 JSON | type=json, size < 16KB | Registry | 嵌套属性，SQL JSON 查询 |
| 大 JSON | type=json, size ≥ 16KB | RAGFlow | 当文档处理，语义检索 |
| 混合产出 | 一次提取同时产出多种形态 | 拆分路由 | 各部分按上述规则分别路由 |

**混合产出的拆分路由示例**：

```yaml
# 一个 PDF 数据源产出混合数据
# Extractor 从一份政策 PDF 中提取出：
extraction_result:
  structured_fields:                   # → Registry
    policy_name: "广东省新能源汽车补贴办法"
    effective_date: "2024-01-01"
    subsidy_amount: 20000
    status: "effective"

  full_text:                           # → RAGFlow
    content: "第一条 为促进新能源汽车推广应用..."  # 3000字
    
  raw_file:                            # → OBS
    path: "raw/gov/guangdong-subsidy-2024.pdf"
    size: 2.3MB

  relations:                           # → GraphStore
    - type: applies_to
      target: { entity_type: VehicleTrim, filter: { energy_type: "纯电" } }
    - type: issued_by
      target: { entity_type: GovAgency, id: "guangdong-finance-bureau" }
```

```mermaid
sequenceDiagram
    participant E as Extractor
    participant I as Indexer (Storage Router)
    participant R as Registry
    participant RAG as RAGFlow
    participant OBS as OBS
    participant GS as GraphStore

    E->>I: 混合产出 {structured, full_text, raw_file, relations}

    I->>I: 按形态拆分路由

    par 并行写入
        I->>R: ① structured_fields → entity.props
        Note over R: policy_name, effective_date,<br/>subsidy_amount, status
    and
        I->>RAG: ② full_text → 文档上传 + 分块
        Note over RAG: 3000字政策全文<br/>→ 自动分块 + embedding
    and
        I->>OBS: ③ raw_file → 不可变存储
        Note over OBS: guangdong-subsidy-2024.pdf
    and
        I->>GS: ④ relations → 创建边
        Note over GS: SubsidyPolicy --applies_to--> VehicleTrim<br/>SubsidyPolicy --issued_by--> GovAgency
    end

    I->>R: ⑤ 回写引用指针
    Note over R: entity.rag_refs = [kb_id, doc_id]<br/>entity.oss_refs = ["raw/gov/...pdf"]<br/>entity.graph_node_id = "node_sp_xxx"
```

**数据源接入 Checklist**：

当一个新数据源接入时，按以下顺序确定存储路由：

```
1. 检查本体 YAML 中目标实体的属性是否已声明 storage
   → 如果全部声明了 → 直接使用，无需额外配置

2. 如果有属性未声明 storage → 在 SOURCE_REGISTRY 中配置 storage_rules
   → 按 content_type 和 field_type 声明路由规则

3. 如果连 storage_rules 也不想配 → 依赖 Indexer 运行时推断
   → 系统根据数据形态自动路由（兜底，但可能不精确）

4. 验证：首次采集后检查数据分布
   → 确认结构化数据在 Registry、长文本在 RAGFlow、文件在 OBS、关系在 GraphStore
```

### 4.3 关系元模型 (Relation Meta-Schema)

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

#### 关系示例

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

### 4.4 规则元模型 (Rule Meta-Schema)

规则定义系统的决策逻辑。每条规则声明自己的执行模式（引擎硬执行 / LLM 柔性判断 / 混合），引擎据此决定调用路径。

```yaml
# 规则元模型定义 — 每个 rule 的完整 Schema
RuleMetaSchema:

  # ─── 基础定义 ───
  id:                          # [必填] 规则唯一 ID（如 RULE-SUBSIDY-ELIGIBILITY）
    type: string
  name:                        # [必填] 规则名称
    type: string
  description:                 # [可选] 规则说明
    type: text

  # ─── 规则类型 ───
  rule_type:                   # [必填] 规则分类
    enum: [validation, calculation, inference, risk, trigger]
    description: |
      validation  — 入库前校验（invariant 的运行时形态）
      calculation — 派生属性计算（derived_by 指向的规则）
      inference   — 推理判定（资格判定、分类判断）
      risk        — 风险评估（异常检测、告警）
      trigger     — 触发动作（采集调度、通知）

  # ─── 执行模式（核心：软硬分离）───
  execution_mode:              # [必填] 谁来执行
    enum: [engine_only, llm_only, llm_with_verify]
    description: |
      engine_only    — 引擎直接求值，LLM 不参与。用于硬约束。
      llm_only       — 完全交给 LLM 判断，本体只提供 prompt 模板。用于模糊场景。
      llm_with_verify — LLM 先判断，引擎用 condition_expression 校验。冲突时引擎有否决权。

  # ─── 引擎可执行表达式 ───
  condition_expression:        # [execution_mode != llm_only 时必填]
    type: string
    description: |
      引擎可直接求值的布尔表达式。支持的操作符：
      比较: =, !=, >, <, >=, <=, IN, NOT IN, BETWEEN
      逻辑: AND, OR, NOT, implies
      集合: EXISTS, ALL, ANY, COUNT
      引用: $self.field, $target.field
      函数: ABS, DELTA, AVG, SUM, MAX, MIN

  # ─── LLM 推理模板 ───
  ai_assert_template:          # [execution_mode != engine_only 时必填]
    type: text
    description: |
      注入 LLM prompt 的判断模板。用自然语言描述规则的判断逻辑，
      让 LLM 在无法结构化求值时做柔性判断。

  # ─── 计算表达式（calculation 类型专用）───
  expression:                  # [rule_type=calculation 时必填]
    type: string
    description: 数值计算表达式，引擎求值后写入 derived 属性

  # ─── 冲突处理 ───
  on_conflict:                 # [execution_mode=llm_with_verify 时可选]
    enum: [engine_wins, llm_wins, engine_wins_and_flag, manual_review]
    default: engine_wins_and_flag
    description: 当 LLM 判断与引擎表达式结果矛盾时的处理策略

  # ─── 作用域 ───
  applies_to:                  # [必填] 规则作用的实体类型
    type: string | list[string]
  trigger_on:                  # [可选] 触发时机
    enum: [on_write, on_query, on_schedule, manual]
    default: on_write

  # ─── 异常检测专用（rule_type=risk）───
  anomaly:                     # [rule_type=risk 时可选]
    type: object
    properties:
      threshold: float         # 百分比变动阈值
      threshold_abs: number    # 绝对值变动阈值
      min_base: number         # 最小基数（低于此值不触发百分比告警）
      action: enum             # [flag, reject, notify]
```

#### 规则示例

```yaml
rules:
  # ─── validation: 硬约束 ───
  - id: RULE-PRICE-INVARIANT
    name: 成交价不超过指导价
    rule_type: validation
    execution_mode: engine_only
    applies_to: vehicle_sku
    trigger_on: on_write
    condition_expression: "actual_price_yuan <= guide_price_yuan"

  # ─── calculation: 派生计算 ───
  - id: RULE-CALC-SPU-VALUE
    name: SPU综合评分
    rule_type: calculation
    execution_mode: engine_only
    applies_to: vehicle_spu
    expression: "AVG(skus.range_km) * 0.3 + (500000 - price_range.min) / 10000 * 0.4"

  # ─── inference: 混合推理 ───
  - id: RULE-SUBSIDY-ELIGIBILITY
    name: 新能源补贴资格判定
    rule_type: inference
    execution_mode: llm_with_verify
    applies_to: vehicle_spu
    condition_expression: |
      energy_type IN ('纯电', '插混')
      AND EXISTS(skus WHERE range_km >= 300)
      AND price_range.min <= 338000
    ai_assert_template: |
      判断该车型是否符合新能源补贴条件：
      1. 能源类型为纯电或插混
      2. 至少一个 SKU 纯电续航 >= 300km
      3. 最低配置指导价 <= 33.8万元
      4. 在工信部推荐目录中（需查询 gov-portal 数据）
    on_conflict: engine_wins_and_flag

  # ─── risk: 异常检测 ───
  - id: RULE-PRICE-ANOMALY
    name: 指导价异常波动
    rule_type: risk
    execution_mode: engine_only
    applies_to: vehicle_sku
    trigger_on: on_write
    condition_expression: "DELTA(guide_price_yuan) > threshold"
    anomaly:
      threshold: 0.15
      threshold_abs: 30000
      min_base: 50000
      action: flag

  # ─── trigger: 采集触发 ───
  - id: RULE-GAP-TRIGGER
    name: 数据缺口触发采集
    rule_type: trigger
    execution_mode: engine_only
    applies_to: vehicle_sku
    trigger_on: on_query
    condition_expression: "expires_at < NOW() OR quality_state = 'draft'"
```

#### 四种元模型的关系

```
┌─────────────────────────────────────────────────────────────┐
│  EntityTypeMetaSchema                                        │
│  （实体是什么：身份、生命周期、不变式）                         │
│                                                              │
│  ├── properties: PropertyMetaSchema[]                        │
│  │   （实体有什么属性：类型、语义、供给、存储）                 │
│  │                                                           │
│  ├── relations: RelationMetaSchema[]                         │
│  │   （实体和谁有关系：拓扑、发现机制、同步策略）              │
│  │                                                           │
│  └── rules: RuleMetaSchema[]                                 │
│      （实体受什么规则约束：校验、计算、推理、风险、触发）       │
└─────────────────────────────────────────────────────────────┘
```

引擎加载本体时，四种元模型分别投影到不同组件：

| 元模型 | 投影目标 | 驱动什么 |
|--------|---------|---------|
| EntityTypeMetaSchema | Identity Matcher, Lifecycle Manager | 去重、状态转换 |
| PropertyMetaSchema | Scheduler, Extractor, Validator, Indexer, QueryRouter | 采集、校验、存储、查询 |
| RelationMetaSchema | GraphSyncer, GraphQuerier, Planner | 建边、遍历、路径规划 |
| RuleMetaSchema | RuleEngine, Validator, GapDetector, Anomaly Detector | 校验、计算、推理、告警 |

### 4.5 本体变更与版本溯源元模型 (Ontology Change & Version Provenance)

> **核心原则：导师、Agent 或运营人员只能提交本体变更草案；正式本体版本只能由已审核的 `OntologyChange` 应用产生。**

本体变更不是普通业务数据，也不应复用实体 `entity_provenance`。它属于 L0/L1/L2 模型定义层的版本事件，必须单独记录：谁提议、谁审核、从哪个版本变到哪个版本、影响哪些实体/字段、后续需要补哪些数据。

#### 与 Harvest Refinement 的边界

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

#### 稳定接口

```go
type ChangeStore interface {
    SaveApprovedChange(ctx context.Context, change *OntologyChange) error
    ApplyChange(ctx context.Context, changeID string) (*ApplyResult, error)
    GetChange(ctx context.Context, changeID string) (*OntologyChange, error)
    ListChangesByVersion(ctx context.Context, version string) ([]*OntologyChange, error)
}
```

`ApplyChange` 只接受已批准变更。审批动作来自 Harvest refinement 的 `DataArchitect` verdict；Ontology 层只做合法性校验、版本应用和审计记录。

#### 领域模型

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

#### 存储设计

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

#### 状态与失败补偿

```mermaid
stateDiagram-v2
    [*] --> Approved: DataArchitect approved
    Approved --> Applied: ApplyChange success
    Approved --> Failed: ApplyChange validation/storage failed
    Applied --> [*]
    Failed --> Approved: fix and resubmit
```

采集失败不能回滚已应用本体版本。若 Harvest 后续采集补齐失败，`ontology_change.status` 仍保持 `applied`，Harvest refinement flow 进入 `blocked/data_incomplete`，查询侧解释为“本体已支持该字段，但暂无可信数据”。

#### 与实体溯源的区别

| 类型 | 绑定对象 | 回答的问题 | 存储 |
|------|----------|------------|------|
| `ontology_change` | 本体版本 / EntityType / Field | “这个字段为什么进入正式本体？” | L0/L1 schema store |
| `entity_provenance` | Entity / Property value | “这个值从哪里来、怎么抽取？” | L1 entity provenance store |
| `provenance_mutation` | 具体属性值变更 | “这个值被谁修正过？” | entity provenance mutation |

> **约束：Harvest refinement 的 `AppliedChangeID` 必须最终指向 `ontology_change.id`，不能长期停留在内存里的 `change-001`。**

### 4.5.1 模型能力治理元模型 (Model Capability Governance)

> **核心原则：Harvest / ontology 不构建模型微调平台，也不管理模型访问密钥；只登记模型版本、能力画像和评测证据，并把 verified 能力画像作为业务能力洞察的 Logic 支撑事实。**

模型能力治理解决的问题不是“怎么训练模型”，而是“某个模型版本被证明能稳定完成什么任务、证据在哪里、是否可以支撑业务运行”。模型微调、数据标注、训练任务、部署发布由外部平台负责，例如 LlamaFactory、Easy Dataset、ModelScope 或企业训练平台；Harvest 只接收这些平台产出的 artifact / report / evaluation 结果，并进入证据门控。

#### 与 AgentOps 的边界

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

#### 与已有 ModelProviderMetaSchema 的关系

| 对象 | 回答的问题 | 生命周期 | 所属边界 |
|------|------------|----------|----------|
| `ModelProviderMetaSchema` | 有哪些模型资源？模型类型、规格、路由偏好是什么？ | 资源目录，低频变更 | ontology 元数据，不含 access secret |
| `ModelVersion` | 当前登记的是哪个具体模型版本或外部 artifact？ | 随外部训练/发布产生 | Harvest/ontology 登记外部引用 |
| `ModelCapabilityProfile` | 这个模型版本被证明支持哪些任务、实体、属性或推理场景？ | AI 分析生成候选，审核后生效 | 能力事实，不是人工 Capability Map |
| `EvaluationEvidence` | 凭什么相信这个能力画像？ | 评测、shadow run、人工抽检、生产 trace 产生 | 证据链，可审计 |
| `CapabilityInsight` | 这些模型能力如何支撑业务场景？ | AI 面向人生成报告 | §12 工作台视图 |

`ModelProviderMetaSchema` 管“模型资源是什么”；`ModelVersion` 管“哪个版本被登记”；`ModelCapabilityProfile` 管“这个版本被证明会做什么”；`EvaluationEvidence` 管“凭什么相信”；`CapabilityInsight` 管“人如何看懂它对业务能力的支撑”。

#### 边界约束

| 允许 | 禁止 |
|------|------|
| 记录外部模型 artifact、版本号、训练来源摘要和评测报告引用 | 在 Harvest / ontology 内构建训练任务编排、GPU 调度、模型部署平台 |
| 从 QueryTrace、Review、EvaluationEvidence 中由 AI 分析生成能力候选 | 让 AI 生成的能力候选直接成为 verified 事实 |
| 通过规则门控或人工审核确认能力画像 | 用训练平台的“任务成功”自动代表业务能力有效 |
| 在 CapabilityInsight 中引用 verified 能力画像和证据 | 把业务能力洞察当成模型能力的唯一真实来源 |
| 管理模型能力边界、证据、状态和回归影响 | 管理 API key、endpoint、retry、限流等运行时 access 配置 |

#### 领域模型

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

`ModelCapabilityProfile` 的默认来源应是 AI 分析，而不是人工手填。AI 可以基于运行事实和评测报告生成 `candidate`，但只有通过证据门控后才能成为 `verified`，并被 §12 的 `CapabilityInsight` 当作可信 Logic 支撑。

#### 状态模型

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

#### AI 生成与证据门控流程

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

#### 外部平台集成方式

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

#### 存储与可追溯性

| 模型 | 归属层 | 关键关系 |
|------|--------|----------|
| `model_version` | L1/L2 runtime metadata | `provider_meta_id` → `ModelProviderMetaSchema.id`，`base_model_version_id` → `model_version.id` |
| `model_capability_profile` | L1/L2 capability evidence | `model_version_id` → `model_version.id` |
| `evaluation_evidence` | L1/L2 evidence store | `model_version_id` / `profile_id` → 模型版本与能力画像 |
| `capability_insight_snapshot` | 视图快照，可选 | 引用 verified profile / evidence / ontology version / skill version |

这三个治理模型不是业务对象本体，也不是企业架构 Capability Map。它们是知识运行学习飞轮的 Logic / Evidence 支撑事实，服务于模型能力提升闭环。

### 4.6 溯源元模型 (Provenance Meta-Schema)

> **核心原则：每条数据的每个属性值都必须能回答"从哪来、怎么来的、被谁改过、影响了谁"。**

溯源元模型定义每个阶段应产出的证据记录，支撑业务溯源、审计合规、错误回溯三大场景。与 Pipeline Tracing（运维排障日志）不同，Provenance 是持久化的知识证据链，跟随实体生命周期，不可删除。

#### 溯源与 Pipeline Tracing 的区别

| | Pipeline Tracing | Provenance |
|---|---|---|
| 记录什么 | 每次任务执行的 span/event | 最终属性值的来源证据 |
| 生命周期 | 运维日志，可按 TTL 清理 | 跟随实体，不可删除 |
| 查询场景 | "这次采集为什么失败" | "这个价格数据来源是哪里" |
| 粒度 | 一次任务执行 | 一个属性值 |
| 关联方式 | `trace_id` 串联 span | `provenance_id` 挂载到 entity/property |

#### 元模型结构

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

#### 溯源粒度声明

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

#### 存储设计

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

#### 各阶段溯源产出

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

#### 溯源查询场景

| 查询 | 路径 | 示例 |
|------|------|------|
| 值从哪来 | entity_id → provenance.origin | "这个价格数据来源是哪个网站" |
| 怎么提取的 | entity_id → provenance.derivation | "用的什么模型提取的，置信度多少" |
| 被改过吗 | provenance_id → mutations | "这个值被人工修正过吗" |
| 影响范围 | GraphStore 反向遍历（实时，不在溯源表维护） | "如果这条数据错了，哪些推理结果受影响" |
| 批量审计 | 按 source_id / model_id 聚合 | "这个来源的数据整体可信度如何" |

#### 存储成本与分层策略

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

### 4.7 引擎投影机制

引擎从同一份本体 YAML 中，按需投影出不同视图：

```mermaid
graph TD
    YAML[本体 YAML<br/>属性自描述] --> S[Scheduler 视图<br/>按 source×pipeline×freshness 自动聚合]
    YAML --> V[Validator 视图<br/>按 validation 规则校验]
    YAML --> SR[Storage Router 视图<br/>按 storage 字段路由写入]
    YAML --> QR[Query Router 视图<br/>按属性类型路由查询]

    S --> |"brand-official + api_extract + 24h"| Task1[采集任务: price + sale_status]
    S --> |"industry-platform + playwright + 7d"| Task2[采集任务: specs]
    S --> |"video-platform + video_process + on_demand"| Task3[采集任务: video]

    SR --> |"storage: registry"| MySQL[(Registry)]
    SR --> |"storage: ragflow"| RAG[(RAGFlow)]
    SR --> |"storage: obs"| OBS[(OBS)]
    SR --> |"relations"| Graph[(GraphStore)]
```

**调度聚合规则**：相同 `(source, pipeline, freshness)` 三元组的属性自动合并为一个采集任务，无需手动分组。

#### 多 RAGFlow 属性的调度与写入场景

当一个实体有多个 `storage: ragflow` 的属性时，调度、写入、查询三层各取所需：

```yaml
# 示例：VehicleTrim 有 3 个属性存 RAGFlow，但来源和频率各不相同
entity: VehicleTrim
properties:
  policy_full_text:
    type: text
    source: gov-portal
    pipeline: doc_parse_extract
    freshness: 7d
    storage: ragflow

  video_summary:
    type: text
    source: video-platform
    pipeline: video_process
    freshness: on_demand
    storage: ragflow

  user_review_digest:
    type: text
    source: ugc-social
    pipeline: playwright_extract
    freshness: 24h
    storage: ragflow
```

**Step 1: Scheduler 投影 — 按三元组聚合，不按 storage**

```mermaid
graph TD
    subgraph 本体声明
        P1[policy_full_text<br/>gov-portal × doc_parse × 7d]
        P2[video_summary<br/>video-platform × video_process × on_demand]
        P3[user_review_digest<br/>ugc-social × playwright × 24h]
    end

    subgraph Scheduler 投影结果
        T1[任务1: gov-portal<br/>每 7 天采集一次<br/>目标: policy_full_text]
        T2[任务2: video-platform<br/>按需触发<br/>目标: video_summary]
        T3[任务3: ugc-social<br/>每 24 小时采集<br/>目标: user_review_digest]
    end

    P1 --> T1
    P2 --> T2
    P3 --> T3
```

调度器不关心 `storage=ragflow`——它只看 `(source, pipeline, freshness)` 决定"什么时候去哪个来源用什么方式采"。三个属性虽然都存 RAGFlow，但采集节奏完全独立。

**Step 2: Indexer 写入 — 按 storage 路由，每属性独立文档**

```mermaid
sequenceDiagram
    participant E as Extractor
    participant I as Indexer
    participant R as Registry
    participant RAG as RAGFlow

    E->>I: 提取结果 {policy_full_text: "广东省...", guide_price: 209800}

    I->>R: ① 写入 entity 主记录<br/>props={guide_price: 209800}<br/>（仅 storage=registry 的属性进 props）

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

#### 三层职责分离总结

| 层 | 关心什么 | 不关心什么 | 操作 |
|----|---------|-----------|------|
| **Scheduler** | `source × pipeline × freshness` | storage 是什么 | 按三元组聚合为采集任务 |
| **Indexer** | `storage` + 属性值 | freshness、source | 按 storage 路由写入目标系统 |
| **Query Router** | `storage` + `rag_refs.relation` | source、pipeline | 按 relation 精确检索对应文档 |

这就是"单层属性自描述"的核心价值——每个属性自带全部元数据，不同引擎组件各取所需，互不干扰。新增一个 ragflow 属性只需声明 `storage: ragflow`，无需修改调度器、写入器或查询路由的代码。

### 4.8 三轨状态模型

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

#### 三轨状态职责

| 状态轨 | 控制者 | 决定什么 | 对外开放 |
|--------|--------|---------|---------|
| **lifecycle_state** | 引擎自动 | 数据是否可见、是否触发级联清理 | ❌ 不开放（引擎硬逻辑） |
| **quality_state** | 引擎 + 人工审核 | Agent 引用时的置信度标注 | ❌ 枚举不开放，✅ 行为可配置 |
| **business_state** | 采集数据驱动 | 业务语义（在售/停售/召回中） | ✅ 完全开放（本体 YAML 定义） |

#### 管理状态（lifecycle_state）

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

#### 质量状态（quality_state）与事实状态维护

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

#### 业务状态（business_state）

业务状态是**普通属性**，存在 `props` JSON 中，由本体 YAML 定义。每种实体的业务状态不同：

```yaml
# 不同实体的业务状态定义
VehicleTrim.sale_status: [pre_sale, on_sale, discontinued, limited]
SubsidyPolicy.policy_status: [draft, effective, expired, revoked]
VehicleRecall.recall_progress: [announced, in_progress, completed]
Complaint.resolution_status: [pending, processing, resolved, rejected]
```

引擎不理解业务状态的语义，只负责采集和存储。Agent 导师通过回答边界规则决定如何使用业务状态。

### 4.9 Entity 表最终设计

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
    oss_refs JSON,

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

### 4.10 三轨状态协同查询示例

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

