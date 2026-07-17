## §09 推理引擎架构 (Reasoning Engine)

### 9.1 定位与职责

推理引擎是 dintal-harvest 的“推理与规划层”——它不存储数据，也不直接访问底层 RAG / Graph / BI / MySQL，而是通过 [§08 OAG 可信业务事实消费图层](08-oag-consumption.md) 暴露的 `business_graph_query`、QueryView、RelationView、RAG / Graph / Warehouse 投影能力来获取事实和证据，并负责意图理解、查询规划、规则推理、缺口检测和回答组织。

```mermaid
graph TD
    subgraph 推理引擎 [Reasoning Engine]
        Planner[推理规划器<br/>分解问题为子任务]
        Aggregator[属性聚合器<br/>跨通道拼装实体全貌]
        Reasoner[推理执行器<br/>规则推理 + LLM 推理]
        GapDetector[缺口检测器<br/>发现缺失属性]
    end

    Query[Agent 查询] --> Planner
    Planner --> Aggregator
    Planner --> Reasoner
    Reasoner --> GapDetector

    Aggregator --> Registry[(Registry)]
    Aggregator --> GraphStore[(GraphStore)]
    Aggregator --> RAGFlow[(RAGFlow)]
    Aggregator --> OBS[(OBS)]

    GapDetector -->|触发按需采集| Scheduler[Scheduler]
    Reasoner --> Response[推理结果 + 置信度 + 溯源链]
```

**核心原则**：

| 原则 | 说明 |
|------|------|
| 通道透明 | 推理引擎不关心数据在哪个存储，通过 Aggregator 统一获取 |
| 规则优先 | 能用本体规则推理的不调 LLM，降低延迟和成本 |
| 可解释 | 每个推理步骤产出溯源链（哪个实体、哪个属性、来自哪个来源） |
| 缺口驱动 | 推理过程中发现的知识缺口自动触发按需采集 |

### 5.2 推理模式分类

```mermaid
graph LR
    subgraph 推理模式
        P1[单实体聚合<br/>Single-Entity Aggregation]
        P2[关系遍历<br/>Relation Traversal]
        P3[规则推理<br/>Rule-based Inference]
        P4[语义推理<br/>Semantic Reasoning]
        P5[多跳组合<br/>Multi-hop Composition]
        P6[缺口检测<br/>Gap Detection]
    end
```

#### 模式一：单实体聚合 (Single-Entity Aggregation)

从多个通道拼装一个实体的完整画像。

```
问题："比亚迪汉 EV 旗舰版的完整信息"

推理链：
  ① Registry → 结构化属性 (price, range_km, sale_status)
  ② GraphStore → 关系 (belongs_to: 比亚迪汉系列, has_recall: 无)
  ③ RAGFlow → 语义内容 (政策全文摘要, 视频评测总结)
  ④ OBS → 溯源文件 (原始 PDF 链接)

输出：聚合实体视图 + 各属性来源标注
```

#### 模式二：关系遍历 (Relation Traversal)

沿知识图谱的边进行多跳遍历。

```
问题："比亚迪有哪些车被召回过，影响了哪些地区"

推理链：
  ① Registry → 定位 brand=比亚迪 的所有 VehicleTrim
  ② GraphStore → 遍历 has_recall 关系 → 获取 VehicleRecall 实体
  ③ GraphStore → 遍历 affects_region 关系 → 获取地区列表
  ④ Registry → 补充每个召回的结构化属性 (date, count, severity)

输出：召回列表 + 关联地区 + 时间线
```

#### 模式三：规则推理 (Rule-based Inference)

基于本体中声明的规则，不调 LLM 即可推导结论。

```yaml
# 本体规则示例
rules:
  eligibility:
    - if: { entity_type: VehicleTrim, props.energy_type: "纯电" }
      and: { exists: SubsidyPolicy, where: { region: "$entity.props.region", status: "effective" } }
      then: { infer: "eligible_for_subsidy", confidence: 0.9 }

  price_anomaly:
    - if: { delta: "props.actual_price_yuan", threshold: "30%", window: "7d" }
      then: { flag: "price_anomaly", action: "pending_review" }
```

```
问题："比亚迪汉在广东能拿补贴吗"

推理链：
  ① Registry → 确认 VehicleTrim(比亚迪汉).energy_type = "纯电"
  ② Registry → 查找 SubsidyPolicy(region=广东, status=effective)
  ③ 规则匹配 → eligibility 规则命中
  ④ RAGFlow → 检索补贴政策全文获取具体金额

输出：eligible=true, 补贴金额=X万, 来源=粤财工[2024]XX号
```

#### 模式四：语义推理 (Semantic Reasoning)

问题无法结构化，需要 LLM 基于检索内容进行推理。

```
问题："比亚迪汉和特斯拉 Model 3 哪个更适合家用"

推理链：
  ① Registry → 聚合两车结构化属性 (空间/续航/价格/安全评级)
  ② RAGFlow → 检索 UGC 评测内容 (家用场景相关)
  ③ LLM → 基于结构化对比 + 语义内容生成推理结论

输出：对比分析 + 推荐理由 + 引用来源
```

#### 模式五：多跳组合 (Multi-hop Composition)

需要串联多个推理步骤，前一步的输出是后一步的输入。

```
问题："广东地区在售的纯电车型中，哪些有未完成的召回"

推理链：
  ① Registry → WHERE props.region=广东 AND lifecycle_state=active
                AND props.energy_type=纯电 AND props.sale_status=on_sale
  ② GraphStore → 对结果集遍历 has_recall 关系
  ③ Registry → 过滤 recall_progress != 'completed'
  ④ Aggregator → 拼装最终结果 (车型 + 召回详情 + 影响范围)

输出：命中车型列表 + 各自召回详情
```

#### 模式六：缺口检测 (Gap Detection)

推理过程中发现知识不完整，触发按需采集。

```
问题："比亚迪海豹 2025 款的补贴政策"

推理链：
  ① Registry → 查找 VehicleTrim(比亚迪, 海豹, 2025)
  ② 结果：entity 存在，但 expires_at 已过期 → lifecycle_state=expired
  ③ GapDetector → 检测到知识缺口：
     - 实体过期，需要刷新
     - 关联的 SubsidyPolicy 无 2025 年版本
  ④ 触发动作：
     - 立即返回过期数据 + 标注"数据可能已过时"
     - 异步触发 Scheduler 按需采集任务
     - 采集完成后通知 Agent（如支持 push）

输出：过期数据(标注) + 缺口报告 + 采集任务 ID
```

### 5.3 推理引擎内部架构

```mermaid
graph TD
    subgraph 推理规划层 [Reasoning Planner]
        Intent[意图解析<br/>问题 → 推理模式]
        Decompose[任务分解<br/>复杂问题 → 子任务 DAG]
        Strategy[策略选择<br/>规则优先 / LLM 兜底]
    end

    subgraph 属性聚合层 [Property Aggregator]
        EntityResolver[实体解析<br/>自然语言 → entity_id]
        ChannelFetcher[通道获取器<br/>并行拉取多通道数据]
        Merger[属性合并器<br/>冲突解决 + 置信度计算]
    end

    subgraph 推理执行层 [Reasoning Executor]
        RuleEngine[规则引擎<br/>本体规则 → 确定性推理]
        GraphEngine[图推理引擎<br/>路径搜索 + 子图匹配]
        LLMEngine[LLM 推理引擎<br/>语义理解 + 生成]
    end

    subgraph 质量保障层 [Quality Assurance]
        Confidence[置信度计算<br/>三轨状态 → 可信度]
        Provenance[溯源链构建<br/>每步骤记录来源]
        GapReport[缺口报告<br/>缺失属性 → 采集建议]
    end

    Intent --> Decompose --> Strategy
    Strategy --> EntityResolver --> ChannelFetcher --> Merger
    Merger --> RuleEngine
    Merger --> GraphEngine
    Merger --> LLMEngine
    RuleEngine --> Confidence
    GraphEngine --> Confidence
    LLMEngine --> Confidence
    Confidence --> Provenance --> GapReport
```

### 5.4 属性聚合器：跨通道拼装

属性聚合器是推理引擎的"手"——它知道每个属性存在哪个通道，并行拉取后合并为统一视图。

```mermaid
sequenceDiagram
    participant P as Planner
    participant A as Aggregator
    participant R as Registry
    participant G as GraphStore
    participant RAG as RAGFlow
    participant O as OBS

    P->>A: 聚合 entity_id=xxx 的全部属性
    A->>R: ① 读取 entity 记录 (props + refs)
    R-->>A: 结构化属性 + graph_node_id + rag_refs + oss_refs

    par 并行拉取
        A->>G: ② 读取图谱节点 + 关系
        G-->>A: 关系列表 + 邻居节点
    and
        A->>RAG: ③ 读取关联文档摘要
        RAG-->>A: 文档 chunks + 相关度分数
    and
        A->>O: ④ 获取文件元信息 (不下载内容)
        O-->>A: 文件列表 + 大小 + 类型
    end

    A->>A: ⑤ 合并为统一实体视图
    A-->>P: EntityView { structured, relations, semantic, files }
```

**统一实体视图 (EntityView)**：

```python
@dataclass
class EntityView:
    entity_id: str
    entity_type: str
    lifecycle_state: str
    quality_state: str
    confidence: float

    structured: dict          # Registry props (精确属性)
    relations: list[Relation] # GraphStore 关系
    semantic: list[Chunk]     # RAGFlow 文档片段
    files: list[FileRef]      # OBS 文件引用

    provenance: list[Source]  # 每个属性的来源追踪
    gaps: list[GapInfo]       # 缺失的属性列表
```

### 5.5 多源冲突仲裁 (Multi-Source Conflict Arbitration)

当同一实体的同一属性从不同数据源采集到不同值时，系统需要决定"信谁的"。这是数据入库的核心判定逻辑。

#### 冲突产生场景

```
数据源 A（官方网站）：比亚迪汉 EV 指导价 = 209,800 元
数据源 B（汽车之家）：比亚迪汉 EV 指导价 = 199,800 元
数据源 C（懂车帝）  ：比亚迪汉 EV 指导价 = 209,800 元

→ A 和 C 一致，B 不同。系统如何判定？
```

#### 仲裁决策树

```mermaid
graph TD
    Entry[同一属性收到多源数据] --> SameValue{值是否一致?}

    SameValue -->|全部一致| Accept[直接入库<br/>quality_state=verified<br/>confidence=1.0]

    SameValue -->|存在差异| ReadStrategy[读取本体声明的<br/>conflict_strategy]

    ReadStrategy --> S1{strategy=?}

    S1 -->|trust_then_recency| TrustCheck[比较 trust_level]
    S1 -->|latest_wins| LatestWins[取 fetched_at 最新的值<br/>quality_state=unverified]
    S1 -->|manual_review| ManualReview[全部标记 pending_review<br/>推入审核队列]
    S1 -->|majority_vote| MajorityVote[多数一致的值胜出<br/>少数标记 conflicted]

    TrustCheck --> TrustDiff{trust_level<br/>是否不同?}
    TrustDiff -->|是| HigherTrust[高信任源胜出<br/>official > industry > ugc]
    TrustDiff -->|否，同级| RecencyCheck[同信任级别<br/>取 fetched_at 最新]

    HigherTrust --> DeltaCheck
    RecencyCheck --> DeltaCheck

    DeltaCheck{值差异幅度<br/>超过阈值?}
    DeltaCheck -->|否，差异小| SilentUpdate[静默更新<br/>quality_state=unverified]
    DeltaCheck -->|是，差异大| AnomalyFlag[标记异常<br/>quality_state=conflicted<br/>推入审核队列]
```

#### 仲裁策略详解

| 策略 | 适用场景 | 判定逻辑 | 结果状态 |
|------|---------|---------|---------|
| **trust_then_recency** | 默认策略，大多数属性 | ① 高信任源优先 ② 同级取最新 ③ 大幅差异触发审核 | verified / unverified / conflicted |
| **latest_wins** | 时效性强的属性（库存、价格） | 无论来源，取最新采集时间的值 | unverified |
| **manual_review** | 高敏感属性（合规信息、安全数据） | 任何差异都进审核队列 | pending_review |
| **majority_vote** | 多源覆盖的属性（基础参数） | 多数一致的值胜出，少数标记冲突 | verified / conflicted |

**latest_wins 短路优化**：高频时序属性（库存、实时价格，freshness=1h~6h）不需要完整仲裁流程。Validator 对 `latest_wins` 策略走短路——直接覆盖主值，不写 `entity_candidates`，不计算 delta。仅当值变化超过 `anomaly_threshold` 时才走完整仲裁并触发审核。

```python
class LatestWinsShortCircuit:
    """latest_wins 策略短路 — 跳过深度仲裁，防止高频属性撑爆 candidates 表"""

    async def validate(self, new_value, existing_value, ontology_config) -> ValidateResult:
        # 短路条件：strategy=latest_wins 且新值比现有值更新
        if new_value.fetched_at <= existing_value.fetched_at:
            return ValidateResult(action="skip", reason="not newer")

        # 异常检测（仅在超阈值时触发完整仲裁）
        if ontology_config.anomaly_threshold:
            delta = abs(new_value.value - existing_value.value) / max(abs(existing_value.value), 1)
            if delta > ontology_config.anomaly_threshold:
                # 超阈值 → 走完整仲裁流程
                return ValidateResult(action="full_arbitration", reason=f"delta={delta:.1%}")

        # 短路：直接覆盖，不写 candidates
        return ValidateResult(action="overwrite", reason="latest_wins_shortcircuit")
```

#### 完整仲裁流程（Validator 内部）

```mermaid
sequenceDiagram
    participant E as Extractor
    participant V as Validator
    participant R as Registry
    participant O as Ontology
    participant Q as 审核队列

    E->>V: 新数据 {entity_id, field, value, source_id, fetched_at}

    V->>R: ① 查询该实体该字段的现有值
    R-->>V: existing = {value: 209800, source: "official", fetched_at: T1, trust: "official"}

    V->>O: ② 读取该属性的 conflict_strategy + validation 规则
    O-->>V: strategy=trust_then_recency, validation={min:50000, max:5000000}

    V->>V: ③ Schema 校验（新值是否合法）
    Note over V: 新值 199800 ∈ [50000, 5000000] → 校验通过

    alt 新值 == 现有值
        V->>R: ④a 更新 fetched_at（刷新时间戳）
        Note over V: 无冲突，仅刷新新鲜度
    else 新值 != 现有值
        V->>V: ④b 执行仲裁策略
        Note over V: 新源 trust=industry (0.8)<br/>现有源 trust=official (1.0)<br/>→ official 优先，保留现有值

        V->>V: ⑤ 计算差异幅度
        Note over V: delta = |209800-199800|/209800 = 4.8%<br/>阈值 = 30% (本体声明)<br/>4.8% < 30% → 非异常

        V->>R: ⑥ 记录候选值（不覆盖主值）
        Note over R: candidates 表追加：<br/>{value:199800, source:"autohome",<br/>trust:"industry", fetched_at:T2,<br/>arbitration:"lost_by_trust"}
    end

    alt 差异幅度 > 阈值 OR strategy=manual_review
        V->>R: ⑦ 更新 quality_state = conflicted
        V->>Q: ⑧ 推入审核队列
        Note over Q: 审核员看到：<br/>当前值: 209800 (official)<br/>候选值: 199800 (industry)<br/>差异: -4.8%<br/>建议: 保留 official
    end
```

#### 候选值存储（candidates 表）

```sql
CREATE TABLE entity_candidates (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    entity_id       VARCHAR(64) NOT NULL,
    field_name      VARCHAR(128) NOT NULL,
    candidate_value JSON NOT NULL,
    source_id       VARCHAR(64) NOT NULL,
    trust_level     ENUM('official','industry','ugc','computed') NOT NULL,
    fetched_at      DATETIME NOT NULL,
    arbitration     ENUM('won','lost_by_trust','lost_by_recency','lost_by_vote','pending_review') NOT NULL,
    reviewed_at     DATETIME NULL,
    reviewed_by     VARCHAR(64) NULL,
    INDEX idx_entity_field (entity_id, field_name),
    INDEX idx_pending (arbitration, fetched_at)
);
```

#### 信任等级体系

```yaml
# 本体中的来源信任等级声明
source_trust_levels:
  official:           # 品牌官方、政府公告
    weight: 1.0
    auto_approve: true
    description: "品牌官网、政府门户、官方公告"

  industry:           # 行业平台（汽车之家、懂车帝）
    weight: 0.8
    auto_approve: false
    description: "行业垂直平台、专业媒体"

  ugc:                # 用户生成内容（论坛、社交媒体）
    weight: 0.5
    auto_approve: false
    description: "用户评论、社交媒体、论坛帖子"

  computed:           # 系统推算（规则引擎、LLM 推理）
    weight: 0.6
    auto_approve: false
    description: "引擎基于规则或 LLM 推理得出"
```

#### 异常检测阈值（本体声明）

```yaml
# 每个属性可声明自己的异常阈值
properties:
  guide_price_yuan:
    trust:
      conflict_strategy: trust_then_recency
      anomaly_threshold: 0.30        # 百分比：价格变动 >30% 视为异常
      anomaly_threshold_abs: 50000   # 绝对值：变动 >5万 视为异常（二者取 OR）
      min_sources_for_vote: 3        # majority_vote 至少需要 3 个源

  range_km:
    trust:
      conflict_strategy: majority_vote
      anomaly_threshold: 0.10        # 续航变动 >10% 视为异常
      min_sources_for_vote: 2

  inventory:
    trust:
      conflict_strategy: latest_wins
      anomaly_threshold: null        # 库存不做百分比异常检测（小基数误报）
      anomaly_threshold_abs: 100     # 仅当绝对变动 >100 才告警
      min_base: 10                   # 基数 <10 时跳过异常检测

  sale_status:
    trust:
      conflict_strategy: trust_then_recency
      anomaly_threshold: null        # 枚举类型，任何不一致都是冲突
```

**增强的异常检测操作符**：

| 操作符 | 含义 | 适用场景 | 示例 |
|--------|------|---------|------|
| `anomaly_threshold` | 百分比变动阈值 | 大基数数值属性（价格、续航） | 0.30 = 变动>30%告警 |
| `anomaly_threshold_abs` | 绝对值变动阈值 | 需要绝对值兜底的属性 | 50000 = 变动>5万告警 |
| `min_base` | 基数敏感阈值 | 小数值属性（库存、评分） | 10 = 基数<10时跳过百分比检测 |

```python
def is_anomaly(old_value, new_value, config) -> bool:
    """增强的异常检测 — 支持百分比、绝对值、基数敏感"""
    if old_value is None:
        return False

    # 基数敏感：小基数跳过百分比检测
    if config.min_base and abs(old_value) < config.min_base:
        # 仅检查绝对值阈值
        if config.anomaly_threshold_abs:
            return abs(new_value - old_value) > config.anomaly_threshold_abs
        return False  # 小基数且无绝对值阈值 → 不检测

    # 百分比检测
    pct_anomaly = False
    if config.anomaly_threshold and old_value != 0:
        delta_pct = abs(new_value - old_value) / abs(old_value)
        pct_anomaly = delta_pct > config.anomaly_threshold

    # 绝对值检测
    abs_anomaly = False
    if config.anomaly_threshold_abs:
        abs_anomaly = abs(new_value - old_value) > config.anomaly_threshold_abs

    # 二者取 OR（任一触发即为异常）
    return pct_anomaly or abs_anomaly
```

#### 仲裁结果与下游影响

```
┌─────────────────────────────────────────────────────────────────┐
│                    仲裁结果 → 下游影响                            │
├─────────────────────────────────────────────────────────────────┤
│                                                                   │
│  仲裁结果          quality_state    Agent 行为         存储动作   │
│  ─────────────    ─────────────    ──────────────    ──────────  │
│  全源一致          verified         直接引用           覆盖写入   │
│  高信任源胜出      unverified       引用+标注来源      覆盖写入   │
│  同级取最新        unverified       引用+标注待验证    覆盖写入   │
│  多数投票胜出      verified         直接引用           覆盖写入   │
│  大幅异常          conflicted       不引用/展示对比    不覆盖     │
│  人工审核          pending_review   不引用             不覆盖     │
│                                                                   │
│  GraphStore 同步规则：                                            │
│    - won → 同步到 GraphStore 节点属性                            │
│    - conflicted → GraphStore 节点标记 _conflicted=true           │
│    - pending_review → 不同步（等审核结果）                       │
│                                                                   │
│  数据飞轮产出：                                                   │
│    - 每次仲裁记录 → conflict_resolution.jsonl（训练数据）        │
│    - 人工覆盖记录 → 高质量标注样本                               │
│                                                                   │
└─────────────────────────────────────────────────────────────────┘
```

#### 跨行业适配

| 行业 | 典型冲突场景 | 推荐默认策略 | 异常阈值 |
|------|------------|-------------|---------|
| 汽车零售 | 价格（官方 vs 经销商 vs 平台） | trust_then_recency | 30% |
| 医药 | 适应症（说明书 vs 临床指南 vs 论文） | manual_review | 任何差异 |
| 零售 | 库存/价格（实时波动大） | latest_wins | 50% |
| 房地产 | 面积/价格（开发商 vs 中介 vs 政府备案） | trust_then_recency | 20% |

本体模型包中通过 `rules.conflict` 声明行业默认策略，属性级 `trust.conflict_strategy` 可覆盖。

### 5.6 置信度计算模型

推理结果的置信度由三轨状态 + 数据新鲜度 + 来源信任度综合决定：

```mermaid
graph LR
    subgraph 输入因子
        QS[quality_state<br/>verified=1.0 / unverified=0.7 / conflicted=0.3]
        TL[trust_level<br/>official=1.0 / industry=0.8 / ugc=0.5]
        FR[freshness<br/>新鲜度衰减函数]
        RC[rule_confidence<br/>规则推理=0.9 / LLM推理=0.7]
    end

    subgraph 计算
        Calc[confidence = min(QS, TL) × FR × RC]
    end

    subgraph 输出
        High[高置信 ≥0.8<br/>直接引用]
        Medium[中置信 0.5~0.8<br/>引用+标注]
        Low[低置信 <0.5<br/>不引用/展示对比]
    end

    QS --> Calc
    TL --> Calc
    FR --> Calc
    RC --> Calc
    Calc --> High
    Calc --> Medium
    Calc --> Low
```

**新鲜度衰减函数**：

```
freshness_score = max(0.3, 1.0 - (now - fetched_at) / freshness_window)

示例：freshness=24h 的属性
  - 采集后 1h：score = 0.96
  - 采集后 12h：score = 0.50
  - 采集后 24h：score = 0.30（下限）
  - 超过 expires_at：lifecycle_state → expired，不参与推理
```

### 5.7 推理场景矩阵

| 场景 | 推理模式 | 涉及通道 | 规则/LLM | 典型延迟 | 示例 |
|------|---------|---------|---------|---------|------|
| 属性查询 | 单实体聚合 | Registry | 规则 | <100ms | "比亚迪汉续航多少" |
| 关系查询 | 关系遍历 | Registry + GraphStore | 规则 | <200ms | "比亚迪有哪些子品牌" |
| 资格判定 | 规则推理 | Registry + GraphStore | 规则 | <300ms | "这车能拿补贴吗" |
| 对比分析 | 多实体聚合 + 语义 | Registry + RAGFlow | LLM | 1~3s | "汉和 Model 3 怎么选" |
| 趋势分析 | 多跳组合 | Registry (时序) | LLM | 1~3s | "今年召回趋势如何" |
| 政策解读 | 语义推理 | RAGFlow + Registry | LLM | 2~5s | "广东补贴怎么申请" |
| 缺口填补 | 缺口检测 | 全通道 | 规则 | <100ms + 异步采集 | "2025 款数据呢" |
| 溯源验证 | 单实体聚合 | Registry + OBS | 规则 | <500ms | "这个价格数据来源" |

### 5.8 缺口检测与按需采集闭环

```mermaid
graph TD
    subgraph 推理过程
        R1[推理引擎执行查询]
        R2{属性完整?}
        R3[返回完整结果]
        R4[返回部分结果 + 缺口标注]
    end

    subgraph 缺口类型
        G1[属性缺失<br/>entity 存在但属性为 null]
        G2[实体过期<br/>lifecycle_state = expired]
        G3[实体不存在<br/>本体定义了但无实例]
        G4[关系断裂<br/>图谱中缺少预期边]
    end

    subgraph 按需采集
        S1[Scheduler 创建高优先级任务]
        S2[Crawler 立即执行]
        S3[Extractor + Indexer 入库]
        S4[通知推理引擎数据就绪]
    end

    R1 --> R2
    R2 -->|是| R3
    R2 -->|否| R4
    R4 --> G1 & G2 & G3 & G4
    G1 & G2 & G3 & G4 --> S1
    S1 --> S2 --> S3 --> S4
    S4 -.->|下次查询| R1
```

**缺口响应策略**：

| 缺口类型 | 即时响应 | 异步动作 | 超时策略 |
|---------|---------|---------|---------|
| 属性缺失 | 返回已有属性 + 标注缺失 | 触发定向采集 | 30s 内无结果则放弃 |
| 实体过期 | 返回过期数据 + 标注"可能已过时" | 触发刷新采集 | 使用过期数据兜底 |
| 实体不存在 | 返回"暂无数据" | 触发全量采集 | 告知预计可用时间 |
| 关系断裂 | 跳过该推理路径 | 触发关系补全 | 降级为非关系查询 |

### 5.9 推理引擎与本体规则的关系

推理引擎从本体 YAML 中读取规则，投影为推理规则视图：

```yaml
# 本体中的推理规则声明
entity: VehicleTrim
rules:
  inference:
    # 资格推理
    - name: subsidy_eligibility
      when:
        - props.energy_type IN ["纯电", "插混"]
        - EXISTS SubsidyPolicy WHERE region = $self.region AND status = "effective"
      then:
        infer: eligible_for_subsidy
        confidence: 0.9
        explain: "该车型为新能源车，所在地区有生效补贴政策"

    # 异常推理
    - name: price_drop_alert
      when:
        - DELTA(props.actual_price_yuan, 7d) < -15%
      then:
        infer: significant_price_drop
        action: notify_subscribers
        explain: "近 7 天实际成交价下降超过 15%"

    # 关系推理
    - name: recall_risk
      when:
        - COUNT(relations.has_recall WHERE recall_progress != 'completed') > 0
      then:
        infer: has_active_recall
        confidence: 1.0
        explain: "该车型存在未完成的召回"
```

引擎投影为推理规则索引：

```mermaid
graph TD
    YAML[本体 YAML] --> Projection[推理规则投影]
    Projection --> RuleIndex[规则索引<br/>entity_type → rules[]]

    RuleIndex --> Match{规则匹配}
    Match -->|命中| Deterministic[确定性推理<br/>confidence=规则声明值]
    Match -->|未命中| Fallback[LLM 兜底推理<br/>confidence=0.7×来源置信度]
```

### 5.9.1 推理引擎如何不感知业务却能推理

#### 核心矛盾

```
引擎声称：我不理解"比亚迪汉能不能拿补贴"
但引擎做到了：
  ① 识别出"资格判定"意图
  ② 知道先定位实体 → 再匹配规则 → 再检索金额
  ③ 知道 subsidy_eligibility 规则需要 energy_type 和 SubsidyPolicy
  ④ 最终给出"可以拿补贴，金额1万"的结论

它是怎么做到的？
```

#### 答案：引擎执行的每一步都来自本体声明，不是硬编码

引擎的推理过程可以拆解为 5 个阶段，每个阶段的"智能"都来自本体 DSL 声明，引擎只是**按声明执行**：

```
┌─────────────────────────────────────────────────────────────────┐
│  用户问："比亚迪汉在广东能拿多少补贴"                            │
├─────────────────────────────────────────────────────────────────┤
│                                                                   │
│  阶段 1: 意图识别 — 谁告诉引擎这是"资格判定"？                   │
│  ─────────────────────────────────────────────                   │
│  不是引擎硬编码的。是本体中的 intent_patterns 声明：              │
│                                                                   │
│    intent_patterns:                                               │
│      - pattern: "{entity}.*能.*拿.*补贴|{entity}.*有.*补贴"      │
│        mode: rule_inference                                       │
│        target_rule: subsidy_eligibility                           │
│                                                                   │
│  引擎只做正则匹配 → 命中 → 知道用 rule_inference 模式            │
│  引擎不知道"补贴"是什么，只知道这个 pattern 对应这个 rule        │
│                                                                   │
├─────────────────────────────────────────────────────────────────┤
│                                                                   │
│  阶段 2: 任务分解 — 谁告诉引擎要"先定位实体再匹配规则"？        │
│  ─────────────────────────────────────────────                   │
│  不是引擎硬编码的。是 CompiledRule 的 requires_channels 声明：   │
│                                                                   │
│    CompiledRule(subsidy_eligibility):                             │
│      conditions:                                                  │
│        - field: props.energy_type  → channel: registry           │
│        - field: EXISTS SubsidyPolicy → channel: registry         │
│      requires_channels: [registry]                                │
│                                                                   │
│  引擎看到 requires_channels=[registry] → 自动生成 DAG：          │
│    T1: 定位实体(registry) → T2: 求值规则条件 → T3: 输出结论     │
│                                                                   │
│  引擎不知道"为什么要先定位实体"，只知道规则的条件依赖 registry   │
│                                                                   │
├─────────────────────────────────────────────────────────────────┤
│                                                                   │
│  阶段 3: 条件求值 — 谁告诉引擎 energy_type=纯电 就符合条件？    │
│  ─────────────────────────────────────────────                   │
│  不是引擎硬编码的。是规则的 when 表达式：                         │
│                                                                   │
│    when:                                                          │
│      - props.energy_type IN ["纯电", "插混"]                     │
│                                                                   │
│  引擎只做：取出 props.energy_type 的值 → 执行 IN 操作符          │
│  引擎不知道"纯电"意味着什么，只知道 IN 操作符返回 true/false    │
│                                                                   │
├─────────────────────────────────────────────────────────────────┤
│                                                                   │
│  阶段 4: 结论生成 — 谁告诉引擎"可以拿补贴"？                    │
│  ─────────────────────────────────────────────                   │
│  不是引擎硬编码的。是规则的 then 声明：                           │
│                                                                   │
│    then:                                                          │
│      infer: eligible_for_subsidy                                  │
│      confidence: 0.9                                              │
│      explain: "该车型为新能源车，所在地区有生效补贴政策"          │
│                                                                   │
│  引擎只做：条件全部 true → 输出 then 中声明的结论 + 置信度       │
│  引擎不知道"eligible_for_subsidy"对用户意味着什么                │
│                                                                   │
├─────────────────────────────────────────────────────────────────┤
│                                                                   │
│  阶段 5: 回答组装 — 谁告诉引擎怎么回答用户？                     │
│  ─────────────────────────────────────────────                   │
│  不是引擎硬编码的。是 LLM 基于结构化推理结果生成自然语言：       │
│                                                                   │
│  引擎输出给 LLM 的是结构化数据：                                  │
│    { infer: "eligible_for_subsidy",                               │
│      confidence: 0.9,                                             │
│      evidence: [energy_type=纯电, policy=粤财工2024-15号],        │
│      explain: "该车型为新能源车..." }                             │
│                                                                   │
│  LLM 负责把结构化结果转为自然语言回答                             │
│  引擎不生成任何自然语言                                           │
│                                                                   │
└─────────────────────────────────────────────────────────────────┘
```

#### 引擎的"智能"全部来自声明

| 看起来需要"理解业务"的能力 | 实际来源 | 引擎做的事 |
|--------------------------|---------|-----------|
| 知道"能拿补贴吗"是资格判定 | 本体 `intent_patterns` | 正则匹配 |
| 知道要先查 energy_type | 规则 `conditions[0].field` | 读取字段路径 |
| 知道纯电符合条件 | 规则 `when: IN ["纯电","插混"]` | 执行 IN 操作符 |
| 知道要查 SubsidyPolicy | 规则 `when: EXISTS SubsidyPolicy` | 执行 EXISTS 子查询 |
| 知道结论是"可以拿补贴" | 规则 `then.infer` | 输出声明的标签 |
| 知道置信度是 0.9 | 规则 `then.confidence` | 输出声明的数值 |
| 知道怎么解释给用户 | 规则 `then.explain` + LLM | 传递模板给 LLM |

**引擎是一个规则求值器，不是一个业务专家。**

#### 与 L0 DSL 的关系

推理引擎是 L0 DSL 中**规则子语言**的解释器：

```python
# L0 规则 DSL 的执行模型
class RuleInterpreter:
    """引擎的推理核心 — 纯粹的规则求值器"""

    def evaluate(self, rule: CompiledRule, context: EntityView) -> RuleResult:
        """
        引擎不知道 rule 是关于"补贴"还是"召回"还是"药品适应症"。
        它只做：遍历 conditions → 逐个求值 → 全部 true 则输出 then。
        """
        for condition in rule.conditions:
            value = self._resolve_field(condition.field, context)
            result = self._evaluate_op(condition.operator, value, condition.value, context)
            if not result:
                return RuleResult(matched=False)

        return RuleResult(
            matched=True,
            conclusion=rule.conclusion,
            confidence=rule.confidence,
            explain=rule.explain_template,
            evidence=self._collect_evidence(rule.conditions, context)
        )

    def _resolve_field(self, field_path: str, context: EntityView) -> Any:
        """解析字段路径 — 纯机械操作，不理解语义"""
        # "props.energy_type" → context.structured["energy_type"]
        # "relations.has_recall" → context.relations.filter(type="has_recall")
        # "COUNT(relations.has_recall)" → len(above)
        ...

    def _evaluate_op(self, op: str, value: Any, operand: Any, context: EntityView) -> bool:
        """执行操作符 — 从 L0 注册表获取"""
        return RuleEvaluator._ops[op](value, operand, context)
```

#### Planner 的"智能"也来自声明

Planner 看起来最"聪明"——它能把自然语言问题分解为子任务 DAG。但它的智能来自三个来源：

```
Planner 的决策依据：

1. intent_patterns（本体声明）
   → 正则/模板匹配，确定推理模式
   → 引擎不理解语义，只做 pattern matching

2. CompiledRule.requires_channels（规则声明）
   → 规则条件引用了哪些通道，自动生成数据获取 DAG
   → 引擎不理解"为什么需要这些数据"，只知道条件依赖它们

3. LLM 意图分类（兜底）
   → 当 pattern 未命中时，用 LLM 做意图分类
   → 但 LLM 的选项也是本体声明的 reasoning_modes 枚举
   → LLM 只是从有限选项中选一个，不是自由发挥
```

```yaml
# 本体中的 Planner 配置（L1 声明）
planner:
  intent_patterns:
    # 精确属性查询
    - pattern: "{entity}.*多少钱|{entity}.*价格|{entity}.*售价"
      mode: single_entity_aggregate
      target_fields: [guide_price_yuan, actual_price_yuan]

    # 关系遍历
    - pattern: "{brand}.*有哪些.*召回|{entity}.*召回.*记录"
      mode: relation_traversal
      relation: has_recall

    # 资格判定
    - pattern: "{entity}.*能.*拿.*补贴|{entity}.*有.*补贴|{entity}.*补贴.*资格"
      mode: rule_inference
      target_rule: subsidy_eligibility

    # 对比分析
    - pattern: "{entity}.*和.*{entity}.*哪个好|{entity}.*对比.*{entity}"
      mode: comparison
      compare_rules: [numeric_compare, enum_compare]

  # LLM 兜底时的可选模式（不是自由发挥）
  reasoning_modes:
    - single_entity_aggregate    # 单实体属性聚合
    - relation_traversal         # 关系遍历
    - rule_inference             # 规则推理
    - semantic_reasoning         # 语义推理（需要 LLM）
    - multi_hop_composition      # 多跳组合
    - gap_detection              # 缺口检测
    - comparison                 # 对比分析
```

#### 完整推理执行：引擎视角 vs 业务视角

以"比亚迪汉在广东能拿多少补贴"为例，对比引擎看到的和业务含义：

| 步骤 | 引擎看到的（纯机械） | 业务含义（引擎不知道） |
|------|---------------------|---------------------|
| 1 | pattern `"{entity}.*能.*拿.*补贴"` 命中 | 用户在问补贴资格 |
| 2 | mode=rule_inference, target_rule=subsidy_eligibility | 需要做资格判定 |
| 3 | rule.conditions[0].field = "props.energy_type" | 补贴和动力类型有关 |
| 4 | resolve("props.energy_type") → "纯电" | 这是一辆纯电车 |
| 5 | evaluate(IN, "纯电", ["纯电","插混"]) → true | 纯电车符合补贴条件 |
| 6 | rule.conditions[1] = EXISTS SubsidyPolicy WHERE... | 还需要有生效的政策 |
| 7 | query(SubsidyPolicy, region=广东, status=effective) → 3条 | 广东有补贴政策 |
| 8 | all conditions true → output rule.then | 资格判定通过 |
| 9 | then.infer = "eligible_for_subsidy", confidence=0.9 | 可以拿补贴 |
| 10 | 传递给 LLM 组装自然语言回答 | 告诉用户结果 |

**引擎在每一步都只做了一个机械操作**：正则匹配、字段解析、操作符求值、子查询执行、输出声明值。它从头到尾不知道"补贴"是什么。

#### 那 LLM 在推理中的角色是什么？

```
┌─────────────────────────────────────────────────────────────────┐
│                    LLM 在推理中的三个角色                         │
├─────────────────────────────────────────────────────────────────┤
│                                                                   │
│  角色 1: 意图分类器（当 pattern 未命中时）                        │
│  ─────────────────────────────────────────                       │
│  输入: 用户问题 + reasoning_modes 枚举列表                       │
│  输出: 选择一个 mode（从有限选项中选，不是自由发挥）             │
│  引擎控制: LLM 只能选本体声明的 mode，不能发明新 mode            │
│                                                                   │
│  角色 2: 语义推理器（当规则无法覆盖时）                           │
│  ─────────────────────────────────────────                       │
│  输入: 结构化实体数据 + RAGFlow 检索结果 + 推理指令              │
│  输出: 推理结论 + 理由                                           │
│  引擎控制: LLM 的 prompt 由本体的 inference 配置动态组装         │
│  置信度: 固定为 0.7 × 来源置信度（低于规则推理的 0.9）          │
│                                                                   │
│  角色 3: 回答生成器（最后一步）                                   │
│  ─────────────────────────────────────────                       │
│  输入: 结构化推理结果 { conclusion, evidence, confidence }        │
│  输出: 自然语言回答                                              │
│  引擎控制: LLM 不能编造数据，只能基于 evidence 生成文本          │
│                                                                   │
│  关键原则：                                                       │
│    规则能解决的 → 不调 LLM（确定性、快、便宜）                   │
│    规则不能解决的 → LLM 兜底（但输出受本体约束）                 │
│    LLM 永远不能绕过规则（规则优先级 > LLM）                      │
│                                                                   │
└─────────────────────────────────────────────────────────────────┘
```

#### 跨行业验证：同一引擎，不同本体，不同推理

```yaml
# 汽车行业本体 — 引擎执行补贴资格推理
rules:
  inference:
    - name: subsidy_eligibility
      when:
        - props.energy_type IN ["纯电", "插混"]
        - EXISTS SubsidyPolicy WHERE region = $self.region
      then: { infer: eligible_for_subsidy, confidence: 0.9 }

# 医药行业本体 — 同一引擎执行适应症匹配推理
rules:
  inference:
    - name: indication_match
      when:
        - props.drug_category IN ["处方药", "OTC"]
        - EXISTS Indication WHERE disease = $query.disease AND drug_id = $self.id
      then: { infer: indication_matched, confidence: 0.95 }

# 零售行业本体 — 同一引擎执行促销资格推理
rules:
  inference:
    - name: promotion_eligible
      when:
        - props.inventory > 0
        - props.price <= $query.budget
        - EXISTS Promotion WHERE category = $self.category AND status = "active"
      then: { infer: promotion_available, confidence: 0.85 }
```

**三个行业，三套完全不同的业务规则，但引擎代码完全相同。** 引擎只做：
1. 解析 `when` 条件中的字段路径
2. 执行操作符（IN / EXISTS / GT / LT）
3. 输出 `then` 中声明的结论

它不知道"补贴"、"适应症"、"促销"是什么。

推理引擎不是一次性部署的静态系统，而是随模型包加载动态构建的运行时。构建分为**冷启动**和**热更新**两个阶段。

#### 冷启动构建（服务启动时）

```mermaid
sequenceDiagram
    participant Boot as 服务启动
    participant Reg as Registry
    participant RI as Rule Index
    participant GI as Graph Index
    participant Cache as Redis Cache

    Boot->>Reg: ① 加载模型包 manifest.yaml
    Reg->>Reg: ② 解析 ontology/*.yaml（实体+关系+规则）

    par 并行构建索引
        Reg->>RI: ③ 投影推理规则 → 规则索引
        Note over RI: entity_type → inference_rules[]<br/>按 when 条件预编译为可执行表达式
    and
        Reg->>GI: ④ 投影关系声明 → 图遍历模板
        Note over GI: relation_type → traversal_template<br/>预定义遍历深度和方向
    and
        Reg->>Cache: ⑤ 预热实体维度统计
        Note over Cache: entity_type → count/dim分布<br/>用于 Planner 估算查询代价
    end

    Boot->>Boot: ⑥ 注册推理模式路由表
    Note over Boot: intent_pattern → reasoning_mode<br/>正则 + 关键词 → 模式映射
```

#### 构建产物

| 产物 | 数据结构 | 存储位置 | 更新频率 |
|------|---------|---------|---------|
| 规则索引 (RuleIndex) | `dict[entity_type, list[CompiledRule]]` | 进程内存 | 模型包变更时 |
| 图遍历模板 (GraphTemplate) | `dict[relation_type, TraversalConfig]` | 进程内存 | 模型包变更时 |
| 意图路由表 (IntentRouter) | `list[IntentPattern → ReasoningMode]` | 进程内存 | 模型包变更时 |
| 实体统计缓存 | `dict[entity_type, DimStats]` | Redis | 每小时刷新 |
| 置信度参数 | `dict[source_id, TrustConfig]` | 进程内存 | 模型包变更时 |

#### 热更新构建（模型包变更时）

```mermaid
graph TD
    Trigger[模型包更新触发] --> Validate[① 校验新 YAML 语法+语义]
    Validate -->|失败| Reject[拒绝，保持旧版本]
    Validate -->|成功| Build[② 构建新索引（影子副本）]
    Build --> Swap[③ 原子切换（指针替换）]
    Swap --> Notify[④ 广播其他实例刷新]
    Notify --> Log[⑤ 记录版本变更日志]
```

热更新保证：
- 构建新索引期间，旧索引继续服务查询（零停机）
- 原子切换通过 Python 引用替换实现，无锁
- 多实例通过 Redis Pub/Sub 广播刷新信号

#### 模型包迁移策略 (Model Pack Migration)

热更新只处理"索引重建"，但模型包变更可能涉及 schema 变更（删属性、改 identity、改 storage_hint），需要数据迁移。

**变更分类与处理策略**：

| 变更类型 | 风险等级 | 处理方式 | 是否需要 migration |
|---------|---------|---------|-------------------|
| 新增属性 | 低 | 热加载即可，旧实例该字段为 null | 否 |
| 新增实体类型 | 低 | 热加载即可，无历史数据 | 否 |
| 新增/修改规则 | 低 | 热加载重建 RuleIndex | 否 |
| 修改属性 validation | 中 | 热加载，旧数据不追溯校验 | 否 |
| 修改 storage_hint | 高 | 需要数据迁移（registry→ragflow） | **是** |
| 删除属性 | 高 | 需要确认无下游依赖 | **是** |
| 修改 identity 规则 | 高 | 可能导致实体合并/分裂 | **是** |
| 修改 relation cardinality | 高 | 需要图谱重建 | **是** |
| 修改 enum 值 | 中 | 需要旧值映射 | **是** |

**Migration Plan 结构**：

```yaml
# model-pack-auto-retail/migrations/v1.2_to_v1.3.yaml
migration:
  from_version: "1.2"
  to_version: "1.3"
  
  schema_changes:
    - type: rename_property
      entity: VehicleTrim
      old_name: guide_price
      new_name: guide_price_yuan
      backfill: "UPDATE entity SET props = JSON_SET(props, '$.guide_price_yuan', JSON_EXTRACT(props, '$.guide_price'))"

    - type: change_storage
      entity: VehicleTrim
      property: detailed_specs
      from_storage: registry
      to_storage: ragflow
      backfill_task: migrate_specs_to_ragflow

    - type: delete_property
      entity: VehicleTrim
      property: deprecated_field
      confirm_no_dependents: true

  compatibility_window: "7d"       # 新旧版本并行运行窗口
  rollback_supported: true         # 是否支持回滚
  dry_run_required: true           # 必须先 dry-run 验证
```

**迁移执行流程**：

```
① dry-run: 在影子环境执行 migration，验证无报错
② 灰度发布: 新模型包 10% 流量，观察 24h
③ 数据迁移: 执行 backfill 任务（异步，不阻塞线上）
④ 兼容窗口: 新旧版本并行 7 天，旧字段保留可读
⑤ 全量切换: 100% 流量切到新版本
⑥ 清理: 兼容窗口结束后删除旧字段/旧数据
```

#### CompiledRule 结构

```python
@dataclass
class CompiledRule:
    name: str
    entity_type: str
    conditions: list[Condition]      # 预编译的条件表达式
    conclusion: str                   # 推理结论标识
    confidence: float                 # 规则声明的置信度
    explain_template: str             # 解释模板
    requires_channels: list[str]      # 需要哪些通道数据

@dataclass
class Condition:
    field: str                        # "props.energy_type" / "relations.has_recall"
    operator: str                     # IN / EXISTS / GT / LT / DELTA / COUNT
    value: Any                        # 比较值或子查询
    channel: str                      # registry / graphstore / ragflow
```

### 5.10 三层意图路由 (Three-Layer Intent Extraction)

#### 设计目标

用户对话进入推理引擎前，必须先提取结构化意图（Intent）。意图路由解决"用户想干什么"，Planner 解决"怎么执行"。

三层设计的核心原则：**逐层补全，不重建**——每层只填充上一层未解析的部分，共享同一个 Intent 结构。

#### 统一 Intent 结构

```python
@dataclass
class Intent:
    entities: list[EntityRef]         # 涉及的实体 [{type, name, id?}]
    operation: str                    # lookup / compare / aggregate / traverse / recommend / search
    properties: list[str]            # 目标属性
    constraints: dict                # 过滤条件 {budget: "≤20万", region: "广东"}
    confidence: float                # 整体置信度 0.0 ~ 1.0
    resolved_by: str                 # "rule" / "embedding" / "llm"
    unresolved_spans: list[str]      # 未能匹配的文本片段（传递给下一层）

    def is_complete(self) -> bool:
        return bool(self.entities and self.operation) and self.confidence >= 0.7
```

#### 三层架构总览

```mermaid
graph TD
    Q[用户问题] --> L1[第一层：规则匹配<br/>＜10ms]
    L1 -->|confidence ≥ 0.7| Done[输出 Intent → Planner]
    L1 -->|confidence ＜ 0.7| L2[第二层：Embedding 语义匹配<br/>＜100ms]
    L2 -->|confidence ≥ 0.7| Done
    L2 -->|confidence ＜ 0.7| L3[第三层：LLM 提取<br/>1-3s]
    L3 --> Done

    subgraph 数据来源
        Onto[(本体库)] -->|实体名/别名/属性名| L1
        EmbCache[(实体向量缓存)] -->|预计算 embedding| L2
        Schema[本体 schema 摘要] -->|prompt 注入| L3
    end

    subgraph 飞轮反馈
        L3 -->|"(query, intent) 标注对"| FW[训练数据积累]
        FW -->|微调| EmbCache
    end
```

#### 第一层：规则匹配 (Rule Matching)

##### 构建：从本体编译匹配索引

引擎启动时（或本体变更时），从本体库编译运行时匹配结构：

```python
@dataclass
class MatchIndex:
    entity_trie: Trie                    # 前缀树：支持 "比亚迪汉" 前缀命中
    entity_aliases: dict[str, str]       # {"汉EV": "比亚迪汉EV", "M3": "Model 3长续航版"}
    entity_pinyin: dict[str, str]        # 拼音索引：处理输入法模糊
    property_keywords: dict[str, list]   # {"续航": ["range_km"], "价格": ["guide_price"]}
    relation_keywords: dict[str, str]    # {"召回": "has_recall", "竞品": "competes_with"}
    operation_keywords: dict[str, str]   # {"多少": "lookup", "对比": "compare", "哪些": "list"}
    constraint_patterns: list[re.Pattern]  # [r"(\d+)万以内", r"(\d{4})年", ...]


def build_match_index(ontology_db) -> MatchIndex:
    """从本体库编译匹配索引 — 本体变更时重建"""
    entities = ontology_db.query("SELECT name, aliases, pinyin FROM ontology_entity_types")
    properties = ontology_db.query("SELECT name, display_name, aliases FROM ontology_properties")
    relations = ontology_db.query("SELECT name, display_name FROM ontology_relations")

    return MatchIndex(
        entity_trie=build_trie([e.name for e in entities] + flatten(e.aliases for e in entities)),
        entity_aliases=build_alias_map(entities),
        entity_pinyin=build_pinyin_map(entities),
        property_keywords=build_keyword_map(properties),
        relation_keywords=build_keyword_map(relations),
        operation_keywords=OPERATION_KEYWORDS,  # 固定词表
        constraint_patterns=CONSTRAINT_PATTERNS,  # 固定正则库
    )
```

数据来源全部是本体库，不需要额外标注数据。**本体越完善（别名越多）→ 规则匹配覆盖率越高 → LLM 调用越少 → 成本越低**。

##### 执行：四步匹配

```python
def rule_match(query: str, index: MatchIndex) -> MatchResult:
    result = MatchResult()

    # Step 1: 实体识别 — 最长匹配优先
    result.entities = trie_match(query, index.entity_trie, index.entity_aliases)

    # Step 2: 属性识别 — 关键词命中
    result.properties = keyword_match(query, index.property_keywords)

    # Step 3: 操作识别 — 操作词命中
    result.operation = keyword_match_single(query, index.operation_keywords)

    # Step 4: 约束提取 — 正则抽取
    result.constraints = regex_extract(query, index.constraint_patterns)

    # 计算置信度
    result.confidence = (
        0.4 * bool(result.entities) +
        0.3 * bool(result.operation) +
        0.2 * bool(result.properties) +
        0.1 * bool(result.constraints)
    )
    result.unresolved_spans = get_unmatched_spans(query, result)
    return result
```

##### 规则匹配的架构价值

规则匹配不只是"快"——它是**本体在对话链路上的价值变现通道**：

| 闭环关系 | 说明 |
|---------|------|
| 本体 → 规则匹配 | 实体名/别名/属性名直接编译为匹配词典 |
| 规则匹配 → 成本控制 | 覆盖率越高，LLM 调用越少 |
| 运营维护本体 → 对话体验提升 | 加一个别名 = 多覆盖一类用户表达 |

如果没有规则匹配层，本体的别名、同义词字段无消费方，无人维护，本体质量退化。

#### 第二层：Embedding 语义匹配

##### 定位：处理规则层无法精确命中的模糊表达

- "汉那个电动的" → 比亚迪汉EV
- "M3" → 特斯拉Model 3
- "比亚迪汗"（错别字）→ 比亚迪汉

##### 实现：复用 RAGFlow Embedding 服务

不引入额外模型。系统已有 RAGFlow 部署的 embedding 服务（BGE/M3E），直接复用：

```python
class EmbeddingMatcher:
    def __init__(self, embedding_service, ontology_db):
        self.embedding_service = embedding_service  # 复用 RAGFlow 的 embedding API
        self.entity_vectors: dict[str, ndarray] = {}
        self._rebuild_cache(ontology_db)

    def _rebuild_cache(self, ontology_db):
        """本体变更时重建实体向量缓存"""
        entities = ontology_db.query("SELECT name, aliases FROM ontology_entity_types")
        all_names = []
        self._name_to_entity = {}
        for e in entities:
            names = [e.name] + (e.aliases or [])
            for n in names:
                all_names.append(n)
                self._name_to_entity[n] = e.name

        vectors = self.embedding_service.encode_batch(all_names)
        self.entity_vectors = dict(zip(all_names, vectors))

    def match(self, unresolved_spans: list[str]) -> list[EntityRef]:
        """对规则层未解析的文本片段做语义最近邻匹配"""
        results = []
        for span in unresolved_spans:
            query_vec = self.embedding_service.encode(span)
            best_name, score = cosine_nearest(query_vec, self.entity_vectors)
            if score >= 0.75:  # 相似度阈值
                results.append(EntityRef(name=self._name_to_entity[best_name], score=score))
        return results
```

##### 关键设计点

| 设计点 | 决策 | 理由 |
|--------|------|------|
| 模型来源 | 复用 RAGFlow 已部署的 embedding 服务 | 零额外部署成本 |
| 向量缓存 | 内存矩阵（实体/属性/关系量 < 10K） | 本体数据量小，无需向量数据库 |
| 刷新机制 | 本体变更事件触发增量 rebuild | 与规则层 MatchIndex 同步刷新 |
| 匹配范围 | 实体→属性→关系分层检索 | 先确定实体缩小范围，再在实体内匹配属性，精度更高 |
| 向量来源 | 本体表 embedding_vec 列（预计算） | 启动时直接加载，无需重复计算 |

#### 第三层：LLM 兜底提取

##### 定位：处理前两层无法解决的复杂意图

- 无明确实体名："我预算20万想买个能跑长途的"
- 指代消解："那它的价格呢"（多轮上下文）
- 隐含意图："最近有什么值得关注的"

##### 实现：结构化 Prompt + Partial Intent 传入

```python
def llm_extract(query: str, context: ConversationContext, partial_intent: Intent, schema: str) -> Intent:
    """LLM 兜底提取 — 带上前两层已有结果，减少 LLM 工作量"""
    prompt = f"""你是意图提取器。根据用户问题和对话上下文，输出结构化 Intent。

## 本体 Schema（可用的实体类型和属性）
{schema}

## 前序解析结果（已确认，无需重复提取）
- 已识别实体：{partial_intent.entities or '无'}
- 已识别操作：{partial_intent.operation or '无'}
- 已提取约束：{partial_intent.constraints or '无'}

## 对话上下文（最近3轮）
{format_context(context)}

## 当前用户问题
{query}

## 输出格式（JSON）
{{"entities": [...], "operation": "...", "properties": [...], "constraints": {{...}}}}
"""
    response = llm_call(prompt, response_format="json")
    return merge_intent(partial_intent, parse_intent_json(response))
```

##### LLM 层的飞轮价值

每次 LLM 提取都产出一条 `(query, intent)` 标注对：

```python
def llm_extract_with_logging(query, context, partial_intent, schema) -> Intent:
    intent = llm_extract(query, context, partial_intent, schema)

    # 副产物：记录标注对，喂给数据飞轮
    log_training_pair(
        query=query,
        intent=intent,
        source="llm_fallback",
        timestamp=now()
    )
    return intent
```

标注对积累后：
1. 用于微调 embedding 模型 → 第二层覆盖率提升
2. 用于扩充本体别名表 → 第一层覆盖率提升
3. 通过 Easy Dataset 加工 → 微调行业 LLM → 第三层质量提升

#### 三层流转：完整执行流程

```python
def extract_intent(query: str, context: ConversationContext) -> Intent:
    """三层意图路由 — 逐层补全"""

    # === 第一层：规则匹配 ===
    match_result = rule_match(query, match_index)
    intent = match_to_intent(match_result)

    if intent.is_complete():
        intent.resolved_by = "rule"
        return intent

    # === 第二层：Embedding 分层匹配（实体→属性→关系）===
    if match_result.unresolved_spans:
        emb_entities = embedding_matcher.match(match_result.unresolved_spans)
        if emb_entities:
            intent.entities = emb_entities
            intent.confidence = recalc_confidence(intent)

    if intent.is_complete():
        intent.resolved_by = "embedding"
        return intent

    # === 第三层：LLM 兜底 ===
    intent = llm_extract_with_logging(
        query=query,
        context=context,
        partial_intent=intent,
        schema=ontology_schema_cache
    )
    intent.resolved_by = "llm"
    return intent
```

#### 本体驱动的意图识别详细流程（对象→字段级）

上述三层流转描述了宏观控制流。本节详细展开**每一层如何利用本体元模型的具体字段**完成从自然语言到结构化 Intent 的映射。

##### 本体元模型中参与意图识别的字段

```
EntityTypeMetaSchema:
  name                          → L1 Trie 精确匹配
  alias                         → L1 别名表匹配
  natural_language_definition   → L2 embedding 输入文本
  embedding_vec                 → L2 预计算向量（内存加载）
  properties[].display.label    → L1 属性关键词匹配
  properties[].name             → L1 属性关键词匹配

PropertyMetaSchema:
  name                          → L1 关键词匹配
  display.label                 → L1 关键词匹配（中文显示名）
  semantic_kind                 → 路由决策（structural/stateful/relational/derived/temporal）
  storage                       → 路由决策（registry/ragflow/obs/graphstore）
  inference.queryable           → 是否可被查询（false 则跳过）
  embedding_vec                 → L2 属性级语义匹配

RelationMetaSchema:
  type                          → L1 关系关键词匹配
  alias                         → L1 关系别名匹配
  natural_language_definition   → L2 embedding 输入文本
  embedding_vec                 → L2 关系级语义匹配
  source_entity / target_entity → 约束关系方向
```

##### 完整识别流程：从 query 到 Intent 各字段的映射

以 query = `"帮我看看张三投了哪些萝卜坑的薪资待遇"` 为例：

```
┌─────────────────────────────────────────────────────────────────────────┐
│ Phase 1: 分词与 Span 标注                                                │
│                                                                          │
│  "帮我看看 / 张三 / 投了 / 哪些 / 萝卜坑 / 的 / 薪资待遇"               │
│   ──────    ───    ───    ───    ─────       ────────                    │
│   操作词    人名   关系词  操作词  实体?       属性?                       │
└─────────────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────────────┐
│ Phase 2: L1 规则匹配 — 逐字段填充 Intent                                 │
│                                                                          │
│  ① 实体识别:                                                             │
│     "张三" → entity_trie 未命中（非本体实体，是实例名）                    │
│           → 标记为 filter 候选: {candidate_name: "张三"}                  │
│     "萝卜坑" → entity_trie 未命中 → 加入 unresolved_spans               │
│                                                                          │
│  ② 关系识别:                                                             │
│     "投了" → relation_keywords 查找                                      │
│           → 本体 RelationMetaSchema 中:                                  │
│             type: "application"                                          │
│             alias: "投递"                                                │
│           → "投了" 模糊命中 "投递" → relation = "application"            │
│                                                                          │
│  ③ 操作识别:                                                             │
│     "看看" → operation_keywords["看看"] = "lookup"                       │
│     "哪些" → operation_keywords["哪些"] = "list"                         │
│     → 合并: operation = "list"（"哪些"优先级高于"看看"）                  │
│                                                                          │
│  ④ 属性识别:                                                             │
│     "薪资待遇" → property_keywords 查找                                  │
│              → 本体 PropertyMetaSchema 中:                               │
│                name: "salary_range"                                      │
│                display.label: "薪资范围"                                  │
│              → "薪资待遇" 未精确命中 → 加入 unresolved_spans             │
│                                                                          │
│  ⑤ 约束提取:                                                             │
│     无数字/日期模式命中 → constraints = {}                                │
│                                                                          │
│  L1 产出:                                                                │
│  Intent {                                                                │
│    entities: []                    ← 未解析                              │
│    operation: "list"               ← 已确认                             │
│    properties: []                  ← 未解析                              │
│    constraints: {candidate_name: "张三"}  ← 实例级过滤                   │
│    relation: "application"         ← 已确认                             │
│    confidence: 0.3 + 0.0 + 0.0 = 0.3  ← 不足 0.7，进入 L2              │
│    unresolved_spans: ["萝卜坑", "薪资待遇"]                              │
│  }                                                                       │
└─────────────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────────────┐
│ Phase 3: L2 Embedding 语义匹配 — 分层检索                                │
│                                                                          │
│  输入: unresolved_spans = ["萝卜坑", "薪资待遇"]                         │
│                                                                          │
│  ① 实体级匹配（entity_vecs 矩阵）:                                       │
│     embed("萝卜坑") → query_vec                                          │
│     cosine(query_vec, entity_vecs) →                                     │
│       "招聘需求" (name: "job_requirement", embedding来源:                 │
│         name + alias["HC","招人需求","坑位"] +                            │
│         natural_language_definition["企业发布的岗位招聘计划..."])          │
│       → score = 0.91 > threshold_high(0.85)                             │
│     → entity = {type: "job_requirement", resolved_by: "embedding"}       │
│                                                                          │
│  ② 属性级匹配（property_vecs[entity_type_id] 矩阵）:                     │
│     已确定 entity = "job_requirement"                                    │
│     → 在该实体下的属性向量中检索                                          │
│     embed("薪资待遇") → query_vec                                        │
│     cosine(query_vec, property_vecs["job_requirement"]) →                │
│       "salary_range" (embedding来源:                                     │
│         display.label["薪资范围"] + name["salary_range"])                 │
│       → score = 0.93 > threshold_high(0.85)                             │
│     → property = "salary_range"                                          │
│                                                                          │
│  ③ 关系级匹配（本例 L1 已解析，跳过）:                                    │
│     若 L1 未解析关系，则:                                                 │
│     embed(关系词) → cosine(query_vec, relation_vecs) →                   │
│       匹配 RelationMetaSchema.embedding_vec                              │
│                                                                          │
│  L2 产出:                                                                │
│  Intent {                                                                │
│    entities: [{type: "job_requirement", score: 0.91}]  ← L2 补全        │
│    operation: "list"                                                     │
│    properties: ["salary_range"]    ← L2 补全                             │
│    constraints: {candidate_name: "张三"}                                 │
│    relation: "application"                                               │
│    confidence: 0.4 + 0.3 + 0.2 = 0.9  ← ≥ 0.7，完成！                  │
│    resolved_by: "embedding"                                              │
│  }                                                                       │
└─────────────────────────────────────────────────────────────────────────┘
```

##### L2 分层检索的代码实现

```python
@dataclass
class SemanticMatchIndex:
    """本体向量索引 — 引擎启动时从 ontology DB 加载"""
    entity_vecs: ndarray              # shape: [N_entities, dim]
    entity_ids: list[str]             # 实体类型 ID，与 entity_vecs 行对齐
    property_vecs: dict[str, ndarray] # entity_type_id → [M_props, dim]
    property_ids: dict[str, list[str]]# entity_type_id → 属性名列表
    relation_vecs: ndarray            # shape: [R_relations, dim]
    relation_ids: list[str]           # 关系类型名

    THRESHOLD_HIGH = 0.85  # 直接确认
    THRESHOLD_LOW = 0.60   # 低于此值放弃，交给 L3

    def match(self, unresolved_spans: list[str], partial_intent: Intent) -> Intent:
        """分层语义匹配：实体 → 属性 → 关系"""

        # ── Step 1: 实体匹配 ──
        if not partial_intent.entities:
            for span in unresolved_spans:
                query_vec = self.embedding_service.encode(span)
                scores = self.entity_vecs @ query_vec
                best_idx = scores.argmax()
                if scores[best_idx] >= self.THRESHOLD_HIGH:
                    partial_intent.entities = [EntityRef(
                        type=self.entity_ids[best_idx],
                        score=float(scores[best_idx])
                    )]
                    unresolved_spans.remove(span)
                    break

        # ── Step 2: 属性匹配（在已确定的实体范围内）──
        if partial_intent.entities and not partial_intent.properties:
            entity_id = partial_intent.entities[0].type
            if entity_id in self.property_vecs:
                prop_matrix = self.property_vecs[entity_id]
                for span in unresolved_spans:
                    query_vec = self.embedding_service.encode(span)
                    scores = prop_matrix @ query_vec
                    best_idx = scores.argmax()
                    if scores[best_idx] >= self.THRESHOLD_HIGH:
                        partial_intent.properties.append(
                            self.property_ids[entity_id][best_idx]
                        )
                        unresolved_spans.remove(span)

        # ── Step 3: 关系匹配 ──
        if not partial_intent.relation:
            for span in unresolved_spans:
                query_vec = self.embedding_service.encode(span)
                scores = self.relation_vecs @ query_vec
                best_idx = scores.argmax()
                if scores[best_idx] >= self.THRESHOLD_HIGH:
                    partial_intent.relation = self.relation_ids[best_idx]
                    unresolved_spans.remove(span)
                    break

        partial_intent.confidence = recalc_confidence(partial_intent)
        partial_intent.unresolved_spans = unresolved_spans
        return partial_intent
```

##### 向量索引构建：从本体元模型字段到 embedding

```python
def build_semantic_index(ontology_db, embedding_service) -> SemanticMatchIndex:
    """从本体库构建语义向量索引 — 启动时执行，本体变更时热刷新"""

    # ── 实体向量：name + alias + definition 拼接后 embed ──
    entities = ontology_db.query("""
        SELECT id, name, alias, natural_language_definition, embedding_vec
        FROM ontology_entity_types
    """)
    entity_ids = []
    entity_vecs = []
    for e in entities:
        if e.embedding_vec:
            # 优先使用预计算向量（避免启动时重复计算）
            vec = deserialize_vec(e.embedding_vec)
        else:
            # 首次构建或字段变更后重新计算
            text = f"{e.name} {e.alias} {e.natural_language_definition}"
            vec = embedding_service.encode(text)
            ontology_db.update_embedding(e.id, "entity_type", vec)
        entity_ids.append(e.id)
        entity_vecs.append(vec)

    # ── 属性向量：按实体分组，label + name 拼接后 embed ──
    properties = ontology_db.query("""
        SELECT entity_type_id, name, display_label, embedding_vec
        FROM ontology_properties
        WHERE queryable = true
    """)
    property_vecs = {}   # entity_type_id → ndarray
    property_ids = {}    # entity_type_id → [prop_name, ...]
    for entity_id, props in group_by(properties, "entity_type_id"):
        vecs = []
        names = []
        for p in props:
            if p.embedding_vec:
                vec = deserialize_vec(p.embedding_vec)
            else:
                text = f"{p.display_label} {p.name}"
                vec = embedding_service.encode(text)
                ontology_db.update_embedding(p.id, "property", vec)
            vecs.append(vec)
            names.append(p.name)
        property_vecs[entity_id] = np.stack(vecs)
        property_ids[entity_id] = names

    # ── 关系向量：type + alias + definition 拼接后 embed ──
    relations = ontology_db.query("""
        SELECT id, type, alias, natural_language_definition, embedding_vec
        FROM ontology_relations
    """)
    relation_ids = []
    relation_vecs = []
    for r in relations:
        if r.embedding_vec:
            vec = deserialize_vec(r.embedding_vec)
        else:
            text = f"{r.type} {r.alias or ''} {r.natural_language_definition or ''}"
            vec = embedding_service.encode(text)
            ontology_db.update_embedding(r.id, "relation", vec)
        relation_ids.append(r.type)
        relation_vecs.append(vec)

    return SemanticMatchIndex(
        entity_vecs=np.stack(entity_vecs),
        entity_ids=entity_ids,
        property_vecs=property_vecs,
        property_ids=property_ids,
        relation_vecs=np.stack(relation_vecs),
        relation_ids=relation_ids,
    )
```

##### 热刷新：本体变更时增量更新向量

```python
def on_ontology_change(change_event, semantic_index: SemanticMatchIndex):
    """本体变更回调 — 只重算变更条目的向量，不全量重建"""
    for change in change_event.changes:
        if change.table == "ontology_entity_types":
            text = f"{change.new.name} {change.new.alias} {change.new.natural_language_definition}"
            new_vec = embedding_service.encode(text)
            # 原子更新内存索引对应行
            idx = semantic_index.entity_ids.index(change.id)
            semantic_index.entity_vecs[idx] = new_vec
            # 持久化到 DB
            ontology_db.update_embedding(change.id, "entity_type", new_vec)

        elif change.table == "ontology_properties":
            text = f"{change.new.display_label} {change.new.name}"
            new_vec = embedding_service.encode(text)
            entity_id = change.new.entity_type_id
            idx = semantic_index.property_ids[entity_id].index(change.new.name)
            semantic_index.property_vecs[entity_id][idx] = new_vec
            ontology_db.update_embedding(change.id, "property", new_vec)

        elif change.table == "ontology_relations":
            text = f"{change.new.type} {change.new.alias or ''} {change.new.natural_language_definition or ''}"
            new_vec = embedding_service.encode(text)
            idx = semantic_index.relation_ids.index(change.new.type)
            semantic_index.relation_vecs[idx] = new_vec
            ontology_db.update_embedding(change.id, "relation", new_vec)
```

##### 运行时优化：减少 embedding 调用

```
┌─────────────────────────────────────────────────────────────────────────┐
│ 三级缓存减少 embedding 计算                                               │
│                                                                          │
│  Level 1: Query 结果缓存（LRU, TTL=1h）                                  │
│    key = hash(query + context_hash)                                      │
│    hit → 直接返回 Intent，跳过全部三层                                    │
│                                                                          │
│  Level 2: Span embedding 缓存（LRU, TTL=24h）                            │
│    key = hash(span_text)                                                 │
│    hit → 跳过 embedding_service.encode()，直接用缓存向量做矩阵乘法        │
│                                                                          │
│  Level 3: 别名反哺（持久化）                                              │
│    L3 标注对累计 N 次相同映射 → 写入本体 alias 字段                       │
│    → 下次 L1 规则直接命中，不再进入 L2/L3                                 │
│                                                                          │
│  效果：                                                                   │
│    冷启动: L1=60% / L2=25% / L3=15%                                     │
│    运行1月: L1=80% / L2=15% / L3=5%（别名反哺 + 缓存命中）               │
└─────────────────────────────────────────────────────────────────────────┘
```

##### 更新后的三层流转代码（含分层 L2）

```python
def extract_intent(query: str, context: ConversationContext) -> Intent:
    """三层意图路由 — 实体/属性/关系全级别识别"""

    # === Level 1 缓存 ===
    cache_key = hash_intent_cache(query, context)
    if cached := intent_cache.get(cache_key):
        return cached

    # === 第一层：规则匹配 ===
    match_result = rule_match(query, match_index)
    intent = match_to_intent(match_result)

    if intent.is_complete():
        intent.resolved_by = "rule"
        intent_cache.set(cache_key, intent)
        return intent

    # === 第二层：Embedding 分层匹配（实体→属性→关系）===
    if match_result.unresolved_spans:
        intent = semantic_index.match(match_result.unresolved_spans, intent)

    if intent.is_complete():
        intent.resolved_by = "embedding"
        intent_cache.set(cache_key, intent)
        return intent

    # === 第三层：LLM 兜底 ===
    intent = llm_extract_with_logging(
        query=query,
        context=context,
        partial_intent=intent,
        schema=ontology_schema_cache
    )
    intent.resolved_by = "llm"
    intent_cache.set(cache_key, intent)
    return intent
```

#### 多轮对话：指代消解

多轮场景中，指代消解只在出现代词/省略时触发 LLM：

```python
def extract_intent_multiturn(query: str, context: ConversationContext) -> Intent:
    # 检测是否有指代/省略
    has_reference = detect_reference(query)  # "它"、"那个"、"呢"、省略主语

    if has_reference:
        # 用上一轮 Intent 补全当前轮
        prev_intent = context.last_intent
        resolved_query = llm_resolve_reference(query, context)  # LLM 消解指代
        return extract_intent(resolved_query, context)
    else:
        return extract_intent(query, context)
```

#### Intent → 存储路由决策 (Query Routing)

Intent 提取完成后，进入路由决策阶段。路由器根据 `operation` + 目标属性的 `semantic_kind` 和 `storage` 字段，生成跨存储执行计划。

##### 六种查询场景路由表

| 场景 | Intent.operation | 识别特征 | 路由路径 | 示例 |
|------|-----------------|---------|---------|------|
| 精确属性查询 | `lookup` | 实体+属性明确 | 按属性 `storage` 字段直接路由 | "比亚迪汉续航多少" |
| 关系推理 | `traverse` | 涉及实体间关系 | GraphStore 遍历 → Registry 补属性 | "比亚迪有哪些车被召回过" |
| 语义检索 | `search` | 无法结构化、需要理解 | RAGFlow 向量检索 + 状态过滤 | "广东补贴申请流程" |
| 混合查询 | `lookup` + `traverse` | 先定位实体再检索细节 | Registry → GraphStore → RAGFlow | "比亚迪汉在广东能拿多少补贴" |
| 聚合统计 | `aggregate` | 涉及 count/sum/avg/rank | Registry SQL（依赖 index_hint） | "今年召回最多的品牌" |
| 溯源取证 | `trace` | 要求原文/出处 | Registry provenance → OBS 原文 | "这个价格数据来源是哪里" |

##### 路由决策引擎

```python
class QueryRouter:
    """根据 Intent + 本体属性定义，生成跨存储执行计划"""

    def __init__(self, ontology: OntologyRuntime):
        self.ontology = ontology

    def route(self, intent: Intent) -> ExecutionPlan:
        steps = []

        if intent.operation == "lookup":
            steps = self._route_lookup(intent)

        elif intent.operation == "traverse":
            steps = self._route_traverse(intent)

        elif intent.operation == "search":
            steps = self._route_search(intent)

        elif intent.operation == "aggregate":
            steps = self._route_aggregate(intent)

        elif intent.operation == "compare":
            steps = self._route_compare(intent)

        elif intent.operation == "trace":
            steps = self._route_trace(intent)

        # 混合查询：Planner 分解为多个子 Intent，各自路由后合并
        return ExecutionPlan(steps=steps, requires_merge=len(steps) > 1)

    def _route_lookup(self, intent: Intent) -> list[QueryStep]:
        """精确属性查询 — 按属性的 storage 字段分组路由"""
        steps_by_storage = defaultdict(list)
        for prop_name in intent.properties:
            prop_def = self.ontology.get_property(intent.entities[0].type, prop_name)
            steps_by_storage[prop_def.storage].append(prop_name)

        steps = []
        for storage, fields in steps_by_storage.items():
            steps.append(QueryStep(
                storage=storage,
                operation="get",
                entity=intent.entities[0],
                fields=fields
            ))

        if intent.requires_source:
            steps.append(QueryStep(storage="registry", operation="get_provenance"))
        return steps

    def _route_traverse(self, intent: Intent) -> list[QueryStep]:
        """关系推理 — GraphStore 遍历 + Registry 属性补全"""
        # Step 1: 图遍历找关联实体
        relation = self.ontology.resolve_relation(intent.entities[0].type, intent.relation_hint)
        steps = [QueryStep(
            storage="graphstore",
            operation="traverse",
            entity=intent.entities[0],
            relation=relation.type,
            direction=relation.direction,
            depth=intent.depth or 1
        )]
        # Step 2: 对遍历结果回 Registry 补全属性
        steps.append(QueryStep(
            storage="registry",
            operation="hydrate",
            fields=intent.properties,
            depends_on=steps[0].id
        ))
        return steps

    def _route_search(self, intent: Intent) -> list[QueryStep]:
        """语义检索 — RAGFlow 向量检索 + 状态过滤"""
        return [QueryStep(
            storage="ragflow",
            operation="semantic_search",
            query_text=intent.raw_query,
            filters={
                "entity_type": intent.entities[0].type if intent.entities else None,
                "quality_state": "approved"  # 防脏数据泄漏
            },
            top_k=5
        )]

    def _route_aggregate(self, intent: Intent) -> list[QueryStep]:
        """聚合统计 — Registry SQL（依赖 index_hint 保证性能）"""
        return [QueryStep(
            storage="registry",
            operation="aggregate",
            entity_type=intent.entities[0].type if intent.entities else None,
            agg_func=intent.agg_type,       # count / sum / avg / max / min
            group_by=intent.group_fields,
            filters=intent.constraints,
            order_by=intent.order_by,
            limit=intent.limit or 10
        )]

    def _route_compare(self, intent: Intent) -> list[QueryStep]:
        """对比查询 — 多次 Registry 查询 + 规则引擎对比"""
        steps = []
        for entity in intent.entities:
            steps.append(QueryStep(
                storage="registry",
                operation="get",
                entity=entity,
                fields=intent.properties
            ))
        # 对比规则执行
        steps.append(QueryStep(
            storage="rule_engine",
            operation="compare",
            fields=intent.properties,
            depends_on=[s.id for s in steps]
        ))
        return steps

    def _route_trace(self, intent: Intent) -> list[QueryStep]:
        """溯源取证 — Registry 拿 provenance → OBS 拿原文"""
        steps = [QueryStep(
            storage="registry",
            operation="get_provenance",
            entity=intent.entities[0],
            fields=intent.properties
        )]
        steps.append(QueryStep(
            storage="obs",
            operation="get_raw_file",
            depends_on=steps[0].id
        ))
        return steps
```

##### semantic_kind 对路由的影响

路由器不只看 `storage` 字段，还根据 `semantic_kind` 优化执行策略：

```python
def optimize_step(self, step: QueryStep, prop_def: PropertyDef) -> QueryStep:
    """根据 semantic_kind 优化查询步骤"""

    if prop_def.semantic_kind == "temporal":
        # 时序属性：优先读缓存，缓存未命中才查 DB
        step.cache_strategy = "read_through"
        step.cache_ttl = 300  # 5分钟缓存

    elif prop_def.semantic_kind == "structural":
        # 结构属性：长缓存，几乎不变
        step.cache_strategy = "read_through"
        step.cache_ttl = 86400  # 24小时缓存

    elif prop_def.semantic_kind == "derived":
        # 派生属性：检查依赖属性是否过期，过期则重算
        step.operation = "compute_if_stale"
        step.rule_id = prop_def.derived_by

    elif prop_def.semantic_kind == "relational":
        # 关系属性：路由到 GraphStore 而非 Registry
        step.storage = "graphstore"
        step.operation = "get_neighbors"

    return step
```

##### 执行计划编排

```python
class QueryExecutor:
    """执行路由器生成的 ExecutionPlan"""

    async def execute(self, plan: ExecutionPlan) -> QueryResult:
        results = {}
        # 按依赖关系拓扑排序，无依赖的步骤并行执行
        for batch in plan.topological_batches():
            batch_results = await asyncio.gather(*[
                self._execute_step(step, results) for step in batch
            ])
            for step, result in zip(batch, batch_results):
                results[step.id] = result

        return self._merge_results(results, plan)

    async def _execute_step(self, step: QueryStep, prior_results: dict) -> StepResult:
        # 解析依赖
        if step.depends_on:
            step = self._inject_dependencies(step, prior_results)

        # 执行
        adapter = StorageRegistry.get(step.storage)
        result = await adapter.query(step)

        # RAGFlow 结果必须回调 Registry 校验状态（防脏数据泄漏）
        if step.storage == "ragflow":
            result = await self._post_filter_by_state(result)

        return result

    async def _post_filter_by_state(self, rag_result: StepResult) -> StepResult:
        """RAGFlow 检索结果回调 Registry 校验 quality_state"""
        doc_ids = [chunk.doc_id for chunk in rag_result.chunks]
        states = await RegistryAdapter.batch_get_states(doc_ids)
        rag_result.chunks = [
            chunk for chunk, state in zip(rag_result.chunks, states)
            if state.quality_state == "approved" and state.lifecycle_state != "expired"
        ]
        return rag_result
```

##### 六种场景完整路由示例

```
场景 1: "比亚迪汉续航多少"
─────────────────────────────────────────────
Intent: {entities: [vehicle_spu:比亚迪汉], operation: lookup, properties: [range_km]}
路由:   range_km.storage = registry → QueryStep(registry, get, [range_km])
结果:   直接返回 Registry 中的 range_km 值

场景 2: "比亚迪有哪些车被召回过"
─────────────────────────────────────────────
Intent: {entities: [vehicle_brand:比亚迪], operation: traverse, relation: has_recall}
路由:   Step1: GraphStore traverse (vehicle_brand)-[has_spu]->(vehicle_spu)-[has_recall]->(recall)
        Step2: Registry hydrate (补全召回详情属性)
结果:   返回关联的 VehicleRecall 实体列表 + 属性

场景 3: "广东补贴申请流程"
─────────────────────────────────────────────
Intent: {entities: [subsidy_policy], operation: search, raw_query: "广东补贴申请流程"}
路由:   RAGFlow semantic_search + quality_state=approved 过滤
结果:   返回匹配的文档 chunk + 来源引用

场景 4: "比亚迪汉在广东能拿多少补贴"
─────────────────────────────────────────────
Intent: 混合 → Planner 分解为 3 个子 Intent
  Sub1: {operation: lookup, entity: vehicle_spu:比亚迪汉} → Registry 获取 energy_type
  Sub2: {operation: traverse, relation: eligible_for, filter: region=广东} → GraphStore
  Sub3: {operation: search, query: "补贴金额"} → RAGFlow
路由:   Registry → GraphStore → RAGFlow（串行依赖）
结果:   组装：实体属性 + 关系 + 语义检索 → 结构化回答

场景 5: "今年召回最多的品牌"
─────────────────────────────────────────────
Intent: {operation: aggregate, agg: count, group_by: brand, order: desc, limit: 1}
路由:   Registry SQL: SELECT brand, COUNT(*) FROM entity WHERE type='vehicle_recall'
        AND year=2025 GROUP BY brand ORDER BY count DESC LIMIT 1
        (依赖 entity_type + props.brand 的 index_hint)
结果:   直接返回聚合结果

场景 6: "这个价格数据来源是哪里"
─────────────────────────────────────────────
Intent: {entities: [上下文实体], operation: trace, properties: [guide_price_yuan]}
路由:   Step1: Registry get_provenance → {source: brand-official, crawled_at: ..., raw_url: ...}
        Step2: OBS get_raw_file → 原始采集页面快照
结果:   返回数据来源 + 采集时间 + 原始文件链接
```

##### 本体驱动路由的闭环

```
本体提供什么                              路由怎么用
──────────────────────────────────────────────────────────────────
entity.alias / property.display.label  →  Layer 1 规则匹配（识别实体和属性）
entity.natural_language_definition     →  Layer 3 LLM prompt（理解实体语义）
property.semantic_kind                 →  路由优化（缓存策略、计算策略）
property.storage                       →  直接决定查哪个存储系统
property.index_hint                    →  聚合查询性能保障
relation.type / relates_to             →  图遍历路径规划
rules.execution_mode                   →  是否需要 LLM 参与推理
invariants                             →  规则推理的硬约束边界
```

**核心闭环**：本体越完整 → 规则匹配覆盖率越高 → LLM 调用越少 → 成本越低；路由错误 → 标注修正 → 本体完善 → 路由更准。

#### 性能与成本预估

| 指标 | 第一层(规则) | 第二层(Embedding) | 第三层(LLM) |
|------|------------|------------------|------------|
| 延迟 | < 10ms | < 100ms | 1-3s |
| 成本/次 | 0 | ~0.001 元 | ~0.02-0.1 元 |
| 预估覆盖率(初期) | 50-60% | 20-25% | 15-20% |
| 预估覆盖率(成熟期) | 70%+ | 20% | < 10% |

成熟期目标：90%+ 的查询在 100ms 内完成意图提取，LLM 调用率降至 10% 以下。

### 5.11 推理查询流程 (Query Execution Flow)

#### 完整查询生命周期

```mermaid
sequenceDiagram
    participant Agent as Agent (dintal-claw)
    participant API as Source API
    participant P as Planner
    participant A as Aggregator
    participant RE as Rule Engine
    participant GE as Graph Engine
    participant LE as LLM Engine
    participant GD as Gap Detector
    participant S as Scheduler

    Agent->>API: POST /reason {"query": "比亚迪汉在广东能拿多少补贴"}
    API->>P: ① 意图解析

    Note over P: 识别：实体定位 + 资格判定 + 金额检索<br/>模式：规则推理 + 语义检索（多跳组合）

    P->>P: ② 分解为子任务 DAG
    Note over P: T1: 定位实体(Registry)<br/>T2: 判定资格(Rule) [依赖T1]<br/>T3: 检索金额(RAGFlow) [依赖T2]

    P->>A: ③ 执行 T1：聚合 VehicleTrim(比亚迪,汉)
    A->>A: Registry查询 → 获取实体 + props + refs

    A-->>P: EntityView {energy_type=纯电, region=广东, ...}

    P->>RE: ④ 执行 T2：规则推理(subsidy_eligibility)
    RE->>RE: 匹配条件：energy_type IN [纯电,插混] ✓
    RE->>A: 查找 SubsidyPolicy(region=广东, status=effective)
    A-->>RE: 找到 3 条有效政策
    RE-->>P: infer=eligible, confidence=0.9

    P->>LE: ⑤ 执行 T3：语义检索补贴金额
    LE->>LE: 构造 RAGFlow 查询：广东 + 纯电 + 补贴金额
    LE-->>P: 金额=1万元, 来源=粤财工[2024]15号

    P->>GD: ⑥ 缺口检测
    GD-->>P: 无缺口（数据完整且未过期）

    P->>P: ⑦ 组装最终结果 + 溯源链
    P-->>API: ReasoningResult
    API-->>Agent: 结构化响应
```

#### 查询流程分阶段详解

**Phase 1: 意图解析与任务分解**

```mermaid
graph TD
    Query[原始查询] --> NLU[意图识别]

    NLU --> EntityExtract[实体抽取<br/>品牌/车型/地区/时间]
    NLU --> IntentClassify[意图分类<br/>查询/对比/判定/趋势]
    NLU --> ModeSelect[模式选择<br/>规则/图/语义/组合]

    EntityExtract --> DAG[子任务 DAG 构建]
    IntentClassify --> DAG
    ModeSelect --> DAG

    DAG --> T1[T1: 实体定位]
    DAG --> T2[T2: 属性聚合]
    DAG --> T3[T3: 推理执行]
    DAG --> T4[T4: 结果组装]

    T1 --> T2 --> T3 --> T4
```

意图识别策略（规则优先，LLM 兜底）：

| 识别方式 | 触发条件 | 延迟 | 示例 |
|---------|---------|------|------|
| 关键词匹配 | 命中预定义 pattern | <5ms | "XX多少钱" → 属性查询 |
| 模板匹配 | 命中 `{entity}+{relation}+{entity}` 结构 | <10ms | "比亚迪有哪些召回" → 关系遍历 |
| LLM 意图分类 | 上述未命中 | 200~500ms | 复杂自然语言 → 多跳组合 |

**Phase 2: 属性聚合（并行拉取）**

```python
async def aggregate(entity_id: str, required_channels: list[str]) -> EntityView:
    entity = await registry.get(entity_id)

    tasks = []
    if "graphstore" in required_channels:
        tasks.append(graphstore.get_node(entity.graph_node_id))
    if "ragflow" in required_channels:
        tasks.append(ragflow.get_chunks(entity.rag_refs))
    if "obs" in required_channels:
        tasks.append(obs.get_meta(entity.oss_refs))

    results = await asyncio.gather(*tasks, return_exceptions=True)

    return EntityView(
        structured=entity.props,
        relations=results[0] if "graphstore" in required_channels else [],
        semantic=results[1] if "ragflow" in required_channels else [],
        files=results[2] if "obs" in required_channels else [],
        gaps=detect_gaps(entity, results),
    )
```

**Phase 3: 推理执行（规则 → 图 → LLM 逐级升级）**

```mermaid
graph TD
    Start[子任务到达] --> RuleCheck{规则索引有匹配?}
    RuleCheck -->|是| RuleExec[规则引擎执行<br/>确定性推理]
    RuleCheck -->|否| GraphCheck{需要关系遍历?}

    GraphCheck -->|是| GraphExec[图引擎执行<br/>GraphStore 遍历]
    GraphCheck -->|否| LLMExec[LLM 引擎执行<br/>语义推理]

    RuleExec --> Confidence[置信度计算]
    GraphExec --> Confidence
    LLMExec --> Confidence

    Confidence --> Provenance[溯源链记录]
    Provenance --> Result[子任务结果]
```

**Phase 4: 结果组装与响应**

```python
@dataclass
class ReasoningResult:
    answer: str                       # 自然语言回答
    confidence: float                 # 综合置信度
    reasoning_mode: str               # 使用的推理模式
    steps: list[ReasoningStep]        # 推理步骤链
    sources: list[SourceRef]          # 溯源引用
    gaps: list[GapInfo]               # 缺口报告（如有）
    latency_ms: int                   # 总耗时

@dataclass
class ReasoningStep:
    step_id: int
    action: str                       # "entity_lookup" / "rule_match" / "graph_traverse" / "llm_infer"
    channel: str                      # "registry" / "graphstore" / "ragflow"
    input_summary: str
    output_summary: str
    confidence: float
    latency_ms: int
```

### 5.12 Use Cases

#### UC-1: 单实体属性查询 — 多变体与默认投影

```
用户问：「比亚迪汉 EV 续航多少公里」
```

**问题**：汉 EV 有多个 Trim（506km 豪华型、605km 尊贵型、715km 旗舰型），`WHERE props.model='汉EV'` 命中的是一个列表，不是单值。

**解法**：Planner 在实体解析阶段引入 **默认投影规则（Default Projection）**，由本体声明当命中多变体时的聚合策略。

##### 本体中的默认投影声明

```yaml
entity: VehicleTrim
identity: [brand, model, year, trim_name]

# 当查询未指定 trim_name 时的默认投影规则
default_projection:
  # 策略优先级：按顺序尝试，第一个命中即返回
  strategies:
    - name: flagship          # 取旗舰款（最高配）
      condition: { sort: guide_price_yuan DESC, limit: 1 }
      label: "旗舰版"

    - name: best_seller       # 取最热销款
      condition: { sort: props.sales_rank ASC, limit: 1 }
      label: "热销款"

    - name: range_display     # 聚合展示（MIN~MAX）
      condition: { aggregate: true }
      template: "{min}~{max}"
      label: "全系"

  # 默认策略（未配置时的兜底）
  default: range_display
```

##### 完整查询流程

```mermaid
sequenceDiagram
    participant A as Agent
    participant P as Planner
    participant Reg as Registry

    A->>P: "比亚迪汉 EV 续航多少公里"
    P->>P: 意图=属性查询, 实体解析: brand=比亚迪, model=汉EV

    P->>Reg: SELECT * FROM entity<br/>WHERE entity_type='VehicleTrim'<br/>AND props.brand='比亚迪' AND props.series='汉EV'<br/>AND lifecycle_state='active'
    Reg-->>P: 命中 3 条 Trim:<br/>① 506km豪华型 (price=169800)<br/>② 605km尊贵型 (price=199800)<br/>③ 715km旗舰型 (price=229800)

    P->>P: 检测：用户未指定 trim_name → 触发默认投影
    P->>P: 读取本体 default_projection.default = range_display

    alt 策略: range_display（聚合展示）
        P->>P: range_km: MIN=506, MAX=715<br/>guide_price: MIN=169800, MAX=229800
        P-->>A: "比亚迪汉 EV 纯电续航 506~715 公里（共3款在售）<br/>指导价 16.98~22.98 万元"
    else 策略: flagship（取旗舰款）
        P->>P: 取 guide_price DESC → 715km旗舰型
        P-->>A: "比亚迪汉 EV 旗舰版纯电续航 715 公里<br/>指导价 22.98 万元"
    else 策略: best_seller（取热销款）
        P->>P: 取 sales_rank ASC → 605km尊贵型
        P-->>A: "比亚迪汉 EV 热销款纯电续航 605 公里<br/>指导价 19.98 万元"
    end
```

##### 默认投影决策流

```mermaid
graph TD
    Query[查询命中多个 Trim] --> Check{用户指定了 trim_name?}
    Check -->|是| Single[直接返回指定 Trim]
    Check -->|否| ReadRule[读取本体 default_projection]

    ReadRule --> Strategy{配置的默认策略?}
    Strategy -->|flagship| S1[按价格/配置排序取最高]
    Strategy -->|best_seller| S2[按销量排序取第一]
    Strategy -->|latest| S3[按 year DESC 取最新款]
    Strategy -->|range_display| S4[聚合 MIN~MAX 范围展示]
    Strategy -->|ask_user| S5[反问用户选择具体配置]

    S1 & S2 & S3 --> SingleResult[返回单实体 + 标注版本]
    S4 --> RangeResult[返回范围 + 标注"共N款"]
    S5 --> Clarify[返回选项列表让用户选]
```

##### 默认投影策略清单

| 策略 | 适用场景 | 返回形式 | 示例 |
|------|---------|---------|------|
| `flagship` | 用户问性能/参数（续航、马力） | 单实体（最高配） | "旗舰版续航 715km" |
| `best_seller` | 用户问价格/购买建议 | 单实体（最热销） | "热销款 19.98 万" |
| `latest` | 用户问"最新款" | 单实体（最新年份） | "2025 款..." |
| `range_display` | 用户问泛化问题 | 聚合范围 | "506~715km（共3款）" |
| `ask_user` | 无法判断意图 | 反问 | "汉EV有3款，您问的是哪款？" |
| `cheapest` | 用户问"最便宜/入门" | 单实体（最低价） | "豪华版 16.98 万" |

##### Planner 策略选择逻辑

```python
async def resolve_default_projection(
    entity_type: str,
    query_intent: str,
    matched_entities: list[Entity],
) -> ProjectionResult:
    """当查询命中多个同类实体时，决定如何投影"""

    if len(matched_entities) == 1:
        return ProjectionResult(mode="single", entities=matched_entities)

    # 读取本体默认投影规则
    projection_config = registry.get_default_projection(entity_type)

    # 根据查询意图动态选择策略
    strategy = select_strategy(query_intent, projection_config)

    match strategy:
        case "flagship":
            sorted_entities = sorted(matched_entities, key=lambda e: e.props.get("guide_price_yuan", 0), reverse=True)
            return ProjectionResult(mode="single", entities=[sorted_entities[0]], label="旗舰版")

        case "best_seller":
            sorted_entities = sorted(matched_entities, key=lambda e: e.props.get("sales_rank", 999))
            return ProjectionResult(mode="single", entities=[sorted_entities[0]], label="热销款")

        case "range_display":
            return ProjectionResult(mode="aggregate", entities=matched_entities, agg_fields=["range_km", "guide_price_yuan"])

        case "ask_user":
            options = [f"{e.props.get('trim_name')} ({e.props.get('range_km')}km)" for e in matched_entities]
            return ProjectionResult(mode="clarify", options=options)


def select_strategy(query_intent: str, config: dict) -> str:
    """根据查询意图选择投影策略"""
    intent_strategy_map = {
        "performance_query": "flagship",      # 问性能 → 取最高配
        "price_query": "best_seller",         # 问价格 → 取热销款
        "purchase_advice": "best_seller",     # 问购买建议 → 取热销款
        "latest_query": "latest",             # 问最新 → 取最新款
        "general_query": config.get("default", "range_display"),  # 泛化 → 聚合
    }
    return intent_strategy_map.get(query_intent, config.get("default", "range_display"))
```

**特征**：多变体感知、本体声明投影策略、意图驱动策略选择、<100ms

---

#### UC-2: 跨实体关系遍历 — Scoped RAG（精确定位检索范围）

```
用户问：「比亚迪旗下有哪些车型被召回过，召回原因是什么」
```

**问题**：如果对 12 条车型直接丢给 RAGFlow 全局盲搜"召回原因"，会导致：
- 检索文本碎片化（12 个召回事件混在一起）
- LLM 在单次 Context 中难以对齐"车型A→原因1，车型B→原因2"
- 产生错位幻觉（把 A 的原因归到 B 上）

**解法**：利用本体关联性实现 **Scoped RAG** —— 通过图谱关系精确定位每个 Recall 实体的 `rag_refs`，按实体粒度检索，而非全局语义盲搜。

##### 本体设计：Recall 实体自带 RAG 指针

```yaml
entity: VehicleRecall
identity: [recall_number]
properties:
  recall_number:
    type: string
    source: gov-bulletin
    storage: registry
  recall_date:
    type: date
    source: gov-bulletin
    storage: registry
  affected_count:
    type: int
    source: gov-bulletin
    storage: registry
  severity:
    type: enum
    values: [critical, major, minor]
    source: gov-bulletin
    storage: registry
  recall_progress:
    type: enum
    values: [announced, in_progress, completed]
    source: gov-bulletin
    storage: registry
  reason_summary:
    type: string
    source: gov-bulletin
    pipeline: doc_parse_extract
    storage: registry          # 摘要存 Registry（短文本）
  reason_full_text:
    type: text
    source: gov-bulletin
    pipeline: doc_parse_extract
    storage: ragflow           # 全文存 RAGFlow（长文本）

relations:
  affects_model: { target: VehicleTrim, cardinality: many }
  issued_by: { target: GovernmentAgency }
```

关键：每个 Recall 实体的 `rag_refs` 精确指向**该召回事件自己的文档**，不是全局知识库。

##### 修正后的查询流程

```mermaid
sequenceDiagram
    participant A as Agent
    participant P as Planner
    participant Reg as Registry
    participant G as GraphStore
    participant RAG as RAGFlow

    A->>P: "比亚迪旗下有哪些车型被召回过，召回原因是什么"
    P->>P: 意图=关系遍历+属性补充, 模式=Scoped RAG

    P->>Reg: ① 定位 brand=比亚迪 的所有 VehicleTrim (active)
    Reg-->>P: [汉EV, 秦Plus, 海豹, 宋Pro, ...] (12条)

    P->>G: ② 批量遍历 has_recall 关系
    G-->>P: 汉EV→Recall_001, 秦Plus→Recall_002, Recall_003

    P->>Reg: ③ 获取 Recall 实体（含结构化属性 + rag_refs）
    Reg-->>P: Recall_001{date, severity, reason_summary, rag_refs=[{doc_id: "doc_recall_001"}]}<br/>Recall_002{date, severity, reason_summary, rag_refs=[{doc_id: "doc_recall_002"}]}

    Note over P: ④ 判断：reason_summary 已有摘要，是否需要全文？
    P->>P: 用户问"原因是什么" → reason_summary 足够回答

    alt 摘要足够（大多数情况）
        P->>P: 直接使用 reason_summary 组装回答
        Note over P: 无需调用 RAGFlow，延迟 <200ms
    else 需要全文详情（用户追问"具体原因"）
        P->>RAG: ⑤ Scoped RAG：按 doc_id 精确检索
        Note over RAG: 不是全局搜索"召回原因"<br/>而是精确读取 doc_recall_001 的内容
        RAG-->>P: Recall_001 的全文片段（精确命中）
    end

    P->>P: ⑥ 按实体粒度组装：每个车型×对应召回×对应原因
    P-->>A: 结构化表格 + 原因（一一对应，无错位）
```

##### Scoped RAG vs 全局盲搜对比

```mermaid
graph LR
    subgraph 全局盲搜 [❌ 全局 RAG 盲搜]
        Q1[query: 比亚迪召回原因] --> Search1[RAGFlow 全局检索]
        Search1 --> Mixed[混合结果<br/>12个召回事件的片段混在一起]
        Mixed --> LLM1[LLM 尝试对齐<br/>容易错位幻觉]
    end

    subgraph Scoped [✅ Scoped RAG 精确定位]
        Q2[Recall_001.rag_refs.doc_id] --> Search2[RAGFlow 按 doc_id 读取]
        Q3[Recall_002.rag_refs.doc_id] --> Search3[RAGFlow 按 doc_id 读取]
        Search2 --> Result1[Recall_001 的原因片段]
        Search3 --> Result2[Recall_002 的原因片段]
        Result1 & Result2 --> Assemble[按实体粒度组装<br/>一一对应，零错位]
    end
```

| 维度 | 全局盲搜 | Scoped RAG |
|------|---------|-----------|
| 检索范围 | 全知识库 | 精确到 doc_id |
| 结果对齐 | LLM 猜测对应关系 | 实体→文档一一映射 |
| 幻觉风险 | 高（错位归因） | 极低（精确命中） |
| 延迟 | 高（全局检索 + LLM 对齐） | 低（按 ID 读取） |
| 适用场景 | 开放式语义问题 | 实体关联的结构化问题 |

##### Scoped RAG 实现逻辑

```python
async def scoped_rag_fetch(entities: list[Entity], needed_field: str) -> dict[str, str]:
    """按实体粒度精确检索 RAGFlow，避免全局盲搜"""

    results = {}
    for entity in entities:
        # 从 rag_refs 中找到对应字段的文档
        target_ref = next(
            (ref for ref in entity.rag_refs if ref["relation"] == needed_field),
            None
        )
        if target_ref:
            # 精确按 doc_id 检索，不是全局搜索
            chunks = await ragflow.get_document_content(
                kb_id=target_ref["kb_id"],
                doc_id=target_ref["doc_id"],
            )
            results[entity.id] = chunks
        else:
            results[entity.id] = None  # 标记缺失，可触发缺口检测

    return results
```

##### 何时用 Scoped RAG vs 全局 RAG

| 场景 | 选择 | 理由 |
|------|------|------|
| 实体已定位 + 需要该实体的关联文档 | **Scoped RAG** | 通过 rag_refs 精确命中 |
| 用户问开放式问题（无明确实体） | 全局 RAG | 无法预先定位文档 |
| 多实体各自需要各自的文档 | **Scoped RAG** | 避免混合检索错位 |
| 用户问"关于XX的所有信息" | Scoped + 全局补充 | 先精确后兜底 |

**特征**：图谱定位→Scoped RAG 精确检索、实体粒度组装零错位、<200ms（摘要直出）/ <500ms（需全文）

---

#### UC-3: 规则推理 — 资格判定

```
用户问：「我在深圳，想买比亚迪海豹，能享受什么补贴」
```

```mermaid
sequenceDiagram
    participant A as Agent
    participant P as Planner
    participant Reg as Registry
    participant RE as Rule Engine
    participant RAG as RAGFlow

    A->>P: "我在深圳，想买比亚迪海豹，能享受什么补贴"
    P->>P: 意图=资格判定+金额检索, 模式=规则推理+语义检索

    P->>Reg: ① 定位 VehicleTrim(比亚迪, 海豹, active)
    Reg-->>P: entity{energy_type=纯电, guide_price=189800}

    P->>RE: ② 执行规则 subsidy_eligibility
    Note over RE: WHEN energy_type IN [纯电,插混] → ✓<br/>WHEN EXISTS SubsidyPolicy(region=深圳, status=effective)
    RE->>Reg: 查找深圳有效补贴政策
    Reg-->>RE: SubsidyPolicy_shenzhen_2024{status=effective}
    RE-->>P: eligible=true, confidence=0.9

    P->>RE: ③ 执行规则 price_threshold_check
    Note over RE: WHEN guide_price <= 300000 → ✓ (符合补贴价格上限)
    RE-->>P: price_eligible=true

    P->>RAG: ④ 检索具体补贴金额和申请条件
    RAG-->>P: "深圳市2024年新能源汽车购置补贴：纯电≤30万元车型补贴1万元..."

    P->>P: ⑤ 组装结果
    P-->>A: "比亚迪海豹（纯电，18.98万）符合深圳补贴条件，可享受1万元购置补贴。<br/>来源：深财规[2024]8号，数据更新于1天前"
```

**特征**：规则推理确定资格 → RAGFlow 补充细节、confidence=0.9、<1s

---

#### UC-4: 语义推理 — 对比分析

```
用户问：「比亚迪汉和特斯拉 Model 3 哪个更适合跑网约车」
```

```mermaid
sequenceDiagram
    participant A as Agent
    participant P as Planner
    participant Agg as Aggregator
    participant RAG as RAGFlow
    participant LLM as LLM Engine

    A->>P: "比亚迪汉和特斯拉Model3哪个更适合跑网约车"
    P->>P: 意图=对比分析, 模式=多实体聚合+语义推理

    P->>Agg: ① 并行聚合两个实体
    par
        Agg->>Agg: VehicleTrim(比亚迪,汉) → props{price, range, space, maintenance}
    and
        Agg->>Agg: VehicleTrim(特斯拉,Model3) → props{price, range, space, maintenance}
    end
    Agg-->>P: EntityView × 2

    P->>RAG: ② 检索网约车相关 UGC 评测
    RAG-->>P: chunks[网约车司机评测、运营成本分析、空间体验]

    P->>LLM: ③ 语义推理（结构化数据 + UGC 内容 → 对比结论）
    Note over LLM: Prompt: 基于以下数据对比两车的网约车适用性<br/>维度：续航/空间/维保成本/乘客体验/充电便利性<br/>结构化数据：{...}<br/>用户评测：{...}
    LLM-->>P: 对比分析结论

    P->>P: ④ confidence = 0.7(LLM) × 0.85(数据新鲜度) = 0.60
    P-->>A: 对比表格 + 推荐结论 + "基于AI分析，仅供参考" 标注
```

**特征**：多实体聚合 + RAGFlow + LLM、confidence 较低需标注、2~4s

---

#### UC-5: 缺口检测 — 防并发雪崩的按需采集

```
用户问：「比亚迪海豹 2025 款现在什么价格」
```

**问题**：当海豹 2025 款数据过期时，如果 1000 个用户同时查询，Gap Detector 会瞬间向 Scheduler 发送 1000 个重复采集任务（Thundering Herd），导致爬虫队列雪崩、来源被封。

**解法**：引入 **幂等锁（Idempotency Lock）** —— Scheduler 在创建任务前校验是否已有相同实体的活跃任务，存在则合并请求，返回既有 task_id。

##### 防雪崩机制设计

```yaml
# 按需采集的幂等控制规则
on_demand_task:
  dedup_key: "{entity_type}:{entity_id}:{source_id}"  # 去重键
  lock_backend: redis                                   # 分布式锁
  lock_ttl: 600s                                        # 锁超时（10分钟）
  coalesce_window: 5s                                   # 合并窗口（5秒内相同请求合并）
  max_waiters: 100                                      # 最大等待者数（超出直接降级）
```

##### 完整流程（含防雪崩）

```mermaid
sequenceDiagram
    participant A1 as Agent (用户1)
    participant A2 as Agent (用户2...1000)
    participant P as Planner
    participant GD as Gap Detector
    participant Lock as Redis Lock
    participant S as Scheduler
    participant Reg as Registry
    participant C as Crawler

    A1->>P: "比亚迪海豹2025款现在什么价格"
    P->>Reg: ① 查找 VehicleTrim(比亚迪, 海豹, 2025)
    Reg-->>P: entity 存在，fetched_at=15天前，lifecycle_state=expired

    P->>GD: ② 缺口检测
    GD->>GD: 缺口类型=实体过期

    GD->>Lock: ③ 尝试获取幂等锁<br/>key="VehicleTrim:byd_seal_2025:brand-official"
    Lock-->>GD: 锁获取成功（首次请求）

    GD->>S: ④ 创建采集任务 task_abc123
    S->>C: priority=HIGH, 异步执行
    GD-->>P: gap_report + task_id=task_abc123

    P-->>A1: "海豹2025款指导价18.98万（15天前数据，已触发刷新）<br/>任务ID: task_abc123"

    Note over A2: 5秒内，999个相同查询涌入

    A2->>P: "比亚迪海豹2025款价格"（×999）
    P->>GD: 缺口检测（相同实体）
    GD->>Lock: 尝试获取幂等锁（相同 key）
    Lock-->>GD: 锁已存在！返回既有 task_id=task_abc123

    Note over GD: 不创建新任务，直接复用

    GD-->>P: gap_report + task_id=task_abc123（复用）
    P-->>A2: "海豹2025款指导价18.98万（15天前数据，刷新中）<br/>任务ID: task_abc123"

    Note over C: 只执行 1 次采集（不是 1000 次）
    C->>Reg: ⑤ 新数据入库
    Reg->>Lock: ⑥ 释放幂等锁
    Note over A1,A2: 后续查询获得最新数据
```

##### 幂等锁状态机

```mermaid
stateDiagram-v2
    [*] --> idle: 无活跃任务

    idle --> locked: 首次缺口请求<br/>获取锁 + 创建任务
    locked --> locked: 后续相同请求<br/>返回既有 task_id（合并）
    locked --> idle: 任务完成<br/>释放锁
    locked --> idle: 锁超时（TTL 到期）<br/>允许重新创建

    state locked {
        [*] --> fetching: 采集中
        fetching --> succeeded: 采集成功
        fetching --> failed: 采集失败
        failed --> retry: 重试（≤3次）
        retry --> fetching
        failed --> dead: 超过重试上限
    }
```

##### 实现代码

```python
class IdempotentTaskScheduler:
    """幂等任务调度器 — 防止并发雪崩"""

    def __init__(self, redis: Redis):
        self.redis = redis
        self.coalesce_window = 5  # 秒
        self.lock_ttl = 600       # 秒
        self.max_waiters = 100

    async def request_on_demand_task(
        self, entity_type: str, entity_id: str, source_id: str
    ) -> TaskResult:
        dedup_key = f"ondemand:{entity_type}:{entity_id}:{source_id}"

        # ① 尝试获取幂等锁
        existing_task_id = await self.redis.get(dedup_key)

        if existing_task_id:
            # 锁已存在 → 任务已在执行，直接返回既有 task_id
            waiter_count = await self.redis.incr(f"{dedup_key}:waiters")
            if waiter_count > self.max_waiters:
                # 超过最大等待者，直接降级（不再追踪）
                return TaskResult(task_id=existing_task_id, coalesced=True, degraded=True)
            return TaskResult(task_id=existing_task_id, coalesced=True)

        # ② 首次请求 → 获取锁 + 创建任务
        acquired = await self.redis.set(dedup_key, "", nx=True, ex=self.lock_ttl)
        if not acquired:
            # 竞争失败（极小窗口内另一个请求先获取了锁）
            existing_task_id = await self.redis.get(dedup_key)
            return TaskResult(task_id=existing_task_id, coalesced=True)

        # ③ 创建采集任务
        task_id = await self.scheduler.create_task(
            entity_type=entity_type,
            entity_id=entity_id,
            source_id=source_id,
            priority="HIGH",
            trigger="on_demand_gap",
        )

        # ④ 写入 task_id 到锁（供后续请求读取）
        await self.redis.set(dedup_key, task_id, ex=self.lock_ttl)
        return TaskResult(task_id=task_id, coalesced=False)

    async def on_task_complete(self, entity_type: str, entity_id: str, source_id: str):
        """任务完成时释放锁"""
        dedup_key = f"ondemand:{entity_type}:{entity_id}:{source_id}"
        await self.redis.delete(dedup_key)
        await self.redis.delete(f"{dedup_key}:waiters")
```

##### 防雪崩策略矩阵

| 并发量 | 系统行为 | 采集任务数 | 用户体验 |
|--------|---------|-----------|---------|
| 1 请求 | 正常创建任务 | 1 | 降级响应 + 任务 ID |
| 2~100 请求 (5s 内) | 合并到同一任务 | 1 | 降级响应 + 相同任务 ID |
| 101~1000 请求 | 合并 + 超限降级 | 1 | 降级响应（不再追踪任务） |
| 锁超时后新请求 | 重新创建任务 | 1 (新) | 正常流程 |

##### 与缺口响应策略的协同

| 缺口类型 | 即时响应 | 幂等控制 | 锁 TTL |
|---------|---------|---------|--------|
| 实体过期 | 返回过期数据 + 标注 | `entity_type:entity_id:source_id` | 10 min |
| 属性缺失 | 返回已有属性 + 标注缺失 | `entity_type:entity_id:field_name` | 5 min |
| 实体不存在 | 返回"暂无数据" | `entity_type:identity_hash` | 30 min |
| 关系断裂 | 跳过该推理路径 | `relation_type:from_id:to_type` | 15 min |

**特征**：幂等锁防雪崩、请求合并、1000 并发只触发 1 次采集、降级响应不阻塞用户

##### 毒药查询防护 (Poison Pill Query Defense)

幂等锁防住了"并发雪崩"，但没有防住"死循环"：

```
风险场景：
  用户查询"比亚迪海豹 2025 款价格"
  → 系统检测到过期，触发按需采集
  → 但源站已彻底删除该车型页面（数据在物理世界上已消失）
  → Crawler 采集失败或返回空数据
  → 任务失败，释放锁
  → 下一个用户再查 → 再次触发缺口检测 → 再次拿锁 → 再次失败
  → 形成"毒药查询"：永远消耗爬虫资源，用户永远得不到正确响应
```

**解法**：引入 **负向缓存 (Negative Cache)** 与 **指数退避**。

```mermaid
stateDiagram-v2
    [*] --> gap_detected: 缺口检测命中
    gap_detected --> task_created: 首次触发采集
    task_created --> success: 采集成功
    task_created --> fail_1: 采集失败(第1次)
    success --> [*]: 数据入库，缺口消除

    fail_1 --> cooldown_1h: 标记 unacquirable(TTL=1h)
    cooldown_1h --> retry_2: TTL 过期后再次触发
    retry_2 --> success: 采集成功
    retry_2 --> fail_2: 采集失败(第2次)

    fail_2 --> cooldown_24h: 升级 TTL=24h
    cooldown_24h --> retry_3: TTL 过期后再次触发
    retry_3 --> success: 采集成功
    retry_3 --> fail_3: 采集失败(第3次)

    fail_3 --> cooldown_7d: 升级 TTL=7d，标记 permanently_unacquirable
    cooldown_7d --> manual_review: 进入人工审核队列
```

**负向缓存数据结构**：

```python
@dataclass
class NegativeCache:
    """记录采集失败历史，防止毒药查询无限重试"""

    key: str                    # "gap_neg:{entity_type}:{entity_id}:{source_id}"
    fail_count: int             # 连续失败次数
    last_fail_at: datetime      # 最近一次失败时间
    last_fail_reason: str       # 失败原因（404/timeout/empty/parse_error）
    cooldown_until: datetime    # 冷却截止时间（在此之前不再触发）
    ttl_seconds: int            # 当前 TTL（指数退避）

# 退避策略
BACKOFF_SCHEDULE = {
    1: 3600,       # 第1次失败: 冷却 1 小时
    2: 86400,      # 第2次失败: 冷却 24 小时
    3: 604800,     # 第3次失败: 冷却 7 天，标记 permanently_unacquirable
}
MAX_RETRIES = 3    # 超过此次数进入人工审核
```

**GapDetector 集成负向缓存**：

```python
class GapDetector:
    async def should_trigger_acquisition(
        self, entity_type: str, entity_id: str, source_id: str
    ) -> tuple[bool, str]:
        """判断是否应该触发按需采集"""

        neg_key = f"gap_neg:{entity_type}:{entity_id}:{source_id}"
        neg_cache = await self.redis.hgetall(neg_key)

        if neg_cache:
            cooldown_until = datetime.fromisoformat(neg_cache["cooldown_until"])
            if datetime.utcnow() < cooldown_until:
                # 仍在冷却期 → 直接降级，不触发采集
                return False, f"unacquirable(fail_count={neg_cache['fail_count']}, retry_after={cooldown_until})"

            # 冷却期已过 → 允许重试
            return True, "retry_after_cooldown"

        # 无负向缓存 → 正常触发
        return True, "first_attempt"

    async def on_acquisition_failed(
        self, entity_type: str, entity_id: str, source_id: str, reason: str
    ):
        """采集失败时更新负向缓存"""

        neg_key = f"gap_neg:{entity_type}:{entity_id}:{source_id}"
        neg_cache = await self.redis.hgetall(neg_key)

        fail_count = int(neg_cache.get("fail_count", 0)) + 1
        ttl = BACKOFF_SCHEDULE.get(fail_count, BACKOFF_SCHEDULE[MAX_RETRIES])
        cooldown_until = datetime.utcnow() + timedelta(seconds=ttl)

        await self.redis.hset(neg_key, mapping={
            "fail_count": str(fail_count),
            "last_fail_at": datetime.utcnow().isoformat(),
            "last_fail_reason": reason,
            "cooldown_until": cooldown_until.isoformat(),
            "ttl_seconds": str(ttl),
        })
        # 设置 Redis key 过期时间（比 cooldown 多 1 天，保留审计记录）
        await self.redis.expire(neg_key, ttl + 86400)

        if fail_count >= MAX_RETRIES:
            # 超过最大重试 → 推入人工审核队列
            await self.review_queue.push(ReviewTask(
                entity_id=entity_id,
                trigger_rule="poison_pill_detected",
                priority="p2",
                reason=f"按需采集连续失败{fail_count}次: {reason}",
            ))

    async def on_acquisition_success(
        self, entity_type: str, entity_id: str, source_id: str
    ):
        """采集成功时清除负向缓存"""
        neg_key = f"gap_neg:{entity_type}:{entity_id}:{source_id}"
        await self.redis.delete(neg_key)
```

**用户侧响应策略**：

| 负向缓存状态 | 用户看到的响应 | 系统行为 |
|-------------|--------------|---------|
| 无缓存（首次） | 降级响应 + "正在获取最新数据" | 正常触发采集 |
| fail_count=1, 冷却中 | 过期数据 + "该数据源暂时不可达，1小时后重试" | 不触发采集 |
| fail_count=2, 冷却中 | 过期数据 + "该数据源持续不可达" | 不触发采集 |
| fail_count≥3 | "该数据已无法从原始来源获取" + 建议替代来源 | 进入人工审核 |
| 冷却期过后 | 降级响应 + "正在重试获取" | 允许重试 |

**与幂等锁的协同**：

```
请求到达 → GapDetector.should_trigger_acquisition()
  ├── 负向缓存命中且冷却中 → 直接降级返回（不进入幂等锁流程）
  ├── 负向缓存命中但冷却已过 → 进入幂等锁流程（允许重试）
  └── 无负向缓存 → 进入幂等锁流程（正常首次触发）

幂等锁流程:
  ├── 采集成功 → on_acquisition_success() → 清除负向缓存
  └── 采集失败 → on_acquisition_failed() → 更新负向缓存 + 指数退避
```

**监控指标**：

| 指标 | 含义 | 告警阈值 |
|------|------|---------|
| `gap_neg_cache_hit_rate` | 负向缓存命中率 | >20% 需排查来源健康 |
| `gap_poison_pill_count` | 毒药查询数量（fail≥3） | >10/天 需人工介入 |
| `gap_retry_success_rate` | 冷却后重试成功率 | <30% 说明退避策略过于激进 |
| `gap_crawler_waste_ratio` | 无效采集占比 | >5% 需优化来源健康检查 |

---

#### UC-6: 多跳组合 — 复杂业务问题（防止"内存全表扫描"）

```
用户问：「广东地区在售的纯电车中，哪些有未完成召回且补贴即将到期」
```

**问题识别**：

原始设计中 T1（Registry 筛选）→ T2（GraphStore 遍历）是跨组件内存批量传递：
- 汽车行业：T1 命中 23 个车型 → 传给 GraphStore 遍历，无压力
- 医药行业：T1 可能命中 30,000+ 药品 → 逐个传给 GraphStore，内存爆炸 + 网络 IO 瓶颈
- 零售行业：T1 可能命中 50,000+ SKU → 系统不可用

**根因**：引擎做"多次跨库内存胶水拼接"，每一步的结果集在引擎内存中膨胀。

**修正方案：图文混合查询下推（Query Pushdown）**

Planner 不再逐步拆解为多个独立查询，而是生成一个**图文混合查询 DSL**，让支持图索引的底层数据库一次性处理。

```mermaid
sequenceDiagram
    participant A as Agent
    participant P as Planner
    participant QE as Query Engine
    participant GS as GraphStore

    A->>P: "广东地区在售的纯电车中，哪些有未完成召回且补贴即将到期"
    P->>P: 意图=多条件筛选+关系遍历+时间判定<br/>模式=多跳组合

    alt 小基础集路径（<1000 条）
        Note over P: 基础集预估 < 阈值 → 传统分步执行
        P->>QE: T1: Registry 筛选 → T2: GraphStore 遍历 → T3: 规则判定
        QE-->>P: 结果集
    else 大基础集路径（≥1000 条）— Query Pushdown
        Note over P: 基础集预估 ≥ 阈值 → 生成图文混合查询
        P->>P: 生成 Hybrid Query DSL
        P->>GS: 下推整个查询（条件筛选 + 关系遍历 + 规则判定一次完成）
        Note over GS: openCypher 联合查询：<br/>MATCH (t:VehicleTrim)-[:HAS_RECALL]->(r:VehicleRecall)<br/>WHERE t.region='广东'<br/>AND t.energy_type='纯电'<br/>AND t.sale_status='on_sale'<br/>AND r.progress != 'completed'<br/>WITH t, r<br/>MATCH (t)-[:ELIGIBLE_FOR]->(s:SubsidyPolicy)<br/>WHERE s.expires_at < datetime() + duration('P30D')<br/>RETURN t, r, s
        GS-->>P: 最终结果（2 条）
    end

    P->>P: 组装结果 + 溯源
    P-->>A: "广东在售纯电车中，以下2款有未完成召回且补贴即将到期：<br/>1. XX - 召回原因:... 补贴截止:2024-06-30<br/>2. YY - 召回原因:... 补贴截止:2024-07-15"
```

**Hybrid Query DSL 设计**：

```yaml
# Planner 生成的图文混合查询（引擎内部 DSL，非用户可见）
query:
  type: hybrid_pushdown
  base_filter:                          # 属性筛选条件（原 T1）
    entity_type: VehicleTrim
    conditions:
      - field: region
        op: eq
        value: "广东"
      - field: props.energy_type
        op: eq
        value: "纯电"
      - field: props.sale_status
        op: eq
        value: "on_sale"
      - field: lifecycle_state
        op: eq
        value: "active"
  graph_traversal:                      # 关系遍历条件（原 T2）
    - edge_type: HAS_RECALL
      direction: outgoing
      target_filter:
        - field: progress
          op: neq
          value: "completed"
  rule_evaluation:                      # 规则判定条件（原 T4）
    - rule: subsidy_expiring_soon
      params:
        threshold_days: 30
  execution_strategy: pushdown          # 执行策略：下推到 GraphStore
  fallback_strategy: chunked_batch      # 降级策略：分批执行（batch_size=500）
```

**执行策略选择器**：

```
┌─────────────────────────────────────────────────────────────────┐
│                    Planner — 执行策略选择                         │
├─────────────────────────────────────────────────────────────────┤
│                                                                   │
│  基础集规模预估（基于 Registry 统计信息）：                        │
│                                                                   │
│  ┌─────────────┐    ┌──────────────┐    ┌──────────────────┐    │
│  │ < 100 条    │    │ 100~1000 条  │    │ ≥ 1000 条        │    │
│  │ 逐步执行    │    │ 批量执行     │    │ Query Pushdown   │    │
│  │ (当前设计)  │    │ (batch=100)  │    │ (图文混合下推)   │    │
│  └─────────────┘    └──────────────┘    └──────────────────┘    │
│                                                                   │
│  Pushdown 前提条件：                                              │
│    ① GraphStore 支持属性索引（FalkorDB/NebulaGraph 均支持）      │
│    ② 所有筛选条件可表达为 Cypher/nGQL WHERE 子句                 │
│    ③ 关系遍历深度 ≤ 3（超过则降级为分批执行）                    │
│                                                                   │
│  降级策略（Pushdown 不可用时）：                                   │
│    → chunked_batch: 基础集分批（500条/批）传给 GraphStore         │
│    → 并行执行 + 流式合并，避免内存一次性膨胀                     │
│                                                                   │
└─────────────────────────────────────────────────────────────────┘
```

**与 GraphStore 选型的关系**：

| GraphStore | Pushdown 支持度 | 说明 |
|-----------|----------------|------|
| **FalkorDB** | ✅ 完全支持 | openCypher MATCH + WHERE 属性过滤 + 多跳遍历，单次查询完成 |
| **NebulaGraph** | ✅ 完全支持 | nGQL `GO ... WHERE ...` + `LOOKUP` 索引查询，原生支持 |
| **Neo4j** | ✅ 完全支持 | Cypher MATCH + WHERE，但 License 问题已排除 |
| **纯 Registry (MySQL)** | ❌ 不支持 | 无图遍历能力，只能做属性筛选后传给 GraphStore |

**性能对比**：

| 场景 | 基础集规模 | 原方案（跨库拼接） | 新方案（Pushdown） |
|------|-----------|-------------------|-------------------|
| 汽车行业 | ~23 条 | <500ms ✅ | <200ms ✅ |
| 医药行业 | ~30,000 条 | >10s ❌ OOM 风险 | <800ms ✅ |
| 零售行业 | ~50,000 条 | 不可用 ❌ | <1.5s ✅ |

**特征**：图文混合查询下推、自适应执行策略、大基础集零内存膨胀、<1.5s（万级实体）

---

#### UC-7: 溯源验证 — 数据可信度追踪

```
用户问：「你说比亚迪汉降价了3万，数据来源是哪里，可信吗」
```

```mermaid
sequenceDiagram
    participant A as Agent
    participant P as Planner
    participant Reg as Registry
    participant OBS as OBS

    A->>P: "比亚迪汉降价3万的数据来源是哪里，可信吗"
    P->>P: 意图=溯源验证, 模式=单实体聚合(溯源路径)

    P->>Reg: ① 查找实体 + 历史版本
    Reg-->>P: entity{source_id=src_autohome_price, quality_state=unverified}<br/>前版本: actual_price=209800<br/>当前版本: actual_price=179800<br/>delta = -30000

    P->>Reg: ② 查找来源信息
    Reg-->>P: source{name="汽车之家-报价", trust_level=industry, url=...}

    P->>OBS: ③ 获取原始采集文件
    OBS-->>P: file{path="raw/autohome/byd-han-price-20240518.html", size=128KB}

    P->>P: ④ 置信度评估
    Note over P: quality_state=unverified (0.7)<br/>trust_level=industry (0.8)<br/>单一来源，未交叉验证<br/>综合 confidence = 0.56 (中等)

    P-->>A: "该降价数据来源：汽车之家报价页<br/>采集时间：2024-05-18<br/>信任等级：行业平台（非官方）<br/>验证状态：未验证（仅单一来源）<br/>置信度：中等(0.56) — 建议等待官方确认<br/>原始页面：[可查看存档]"
```

**特征**：溯源链完整暴露、置信度透明、引导用户理解数据可信度

---

#### Use Case 汇总矩阵

| UC | 场景 | 推理步骤 | 通道组合 | 规则/LLM | 延迟 | 置信度 |
|----|------|---------|---------|---------|------|--------|
| UC-1 | 属性查询 | 1 | Registry | 规则 | <100ms | 高 |
| UC-2 | 关系遍历 | 4 | Reg+Graph+RAG | 规则+语义 | <500ms | 高 |
| UC-3 | 资格判定 | 5 | Reg+Rule+RAG | 规则+语义 | <1s | 高(0.9) |
| UC-4 | 对比分析 | 4 | Reg+RAG+LLM | LLM | 2~4s | 中(0.6) |
| UC-5 | 缺口填补 | 3+异步 | Reg+Scheduler | 规则 | <100ms+异步 | 低(过期) |
| UC-6 | 多跳组合 | 1~4 | Graph Pushdown | 规则 | <1.5s | 高 |
| UC-7 | 溯源验证 | 4 | Reg+OBS | 规则 | <500ms | 透明展示 |
| UC-8 | 规则矩阵对比 | 2 | Reg+Rule | 规则 | <80ms | 1.0（确定性） |

---

#### UC-8: 规则驱动的实体矩阵对比（零 LLM）

```
用户问：「比亚迪汉和特斯拉 Model 3 哪个轴距大，大多少」
```

**问题**：UC-4 的对比分析走 LLM 语义推理（2~4s），但"轴距谁大"是纯确定性计算——两个数字比大小。走 LLM 既浪费算力，又增加幻觉风险，还慢 50 倍。

**解法**：Planner 识别"确定性属性对比"意图时，走 **规则矩阵对比（Compare Rule Matrix）**，零 LLM 参与，纯计算。

##### 本体中的对比规则声明

```yaml
entity: VehicleTrim
properties:
  wheelbase_mm:
    type: int
    source: brand-official
    storage: registry
    display:
      label: 轴距
      unit: mm
    inference:
      queryable: true
      comparable: true       # 标记为可对比属性
      aggregatable: true

rules:
  compare:
    # 确定性对比规则：当属性标记 comparable=true 且类型为数值时
    - name: numeric_compare
      when:
        - field.inference.comparable = true
        - field.type IN [int, float]
      then:
        mode: deterministic   # 确定性计算，不调 LLM
        operations: [gt, lt, eq, diff, ratio]
        template: "{winner}的{field_label}更{direction}。{entity_a}{field_label}{value_a}{unit}，{entity_b}{field_label}{value_b}{unit}，{winner}比{loser}{direction}{diff}{unit}。"

    # 枚举对比规则
    - name: enum_compare
      when:
        - field.inference.comparable = true
        - field.type = enum
      then:
        mode: deterministic
        operations: [eq, neq]
        template: "{entity_a}的{field_label}为{value_a}，{entity_b}的{field_label}为{value_b}。"

    # 多属性矩阵对比
    - name: matrix_compare
      when:
        - entities.count >= 2
        - fields.count >= 2
        - ALL fields.inference.comparable = true
      then:
        mode: deterministic
        output: comparison_table
```

##### 完整查询流程

```mermaid
sequenceDiagram
    participant A as Agent
    participant P as Planner
    participant Agg as Aggregator
    participant RE as Rule Engine

    A->>P: "汉和Model 3哪个轴距大，大多少"
    P->>P: 意图识别：确定性属性对比<br/>实体: [汉, Model 3]<br/>属性: wheelbase_mm<br/>操作: gt + diff

    P->>P: 检查：wheelbase_mm.inference.comparable = true<br/>且 type = int → 走规则矩阵，不走 LLM

    P->>Agg: ① 并行获取两车属性
    par
        Agg->>Agg: Registry: VehicleTrim(比亚迪, 汉) → wheelbase_mm
    and
        Agg->>Agg: Registry: VehicleTrim(特斯拉, Model 3) → wheelbase_mm
    end
    Agg-->>P: 汉{wheelbase_mm: 2920}, Model3{wheelbase_mm: 2875}

    P->>RE: ② 执行对比规则 numeric_compare
    Note over RE: operation: gt<br/>2920 > 2875 → winner=汉<br/>diff = 2920 - 2875 = 45<br/>direction = "大"

    RE-->>P: CompareResult{<br/>  winner: "比亚迪汉",<br/>  loser: "特斯拉Model 3",<br/>  field: "轴距",<br/>  value_a: 2920, value_b: 2875,<br/>  diff: 45, unit: "mm",<br/>  direction: "大"<br/>}

    P->>P: confidence = 1.0（纯确定性计算）
    P-->>A: "比亚迪汉的轴距更大。汉轴距2920mm，Model 3轴距2875mm，汉比Model 3大45毫米。"
```

**特征**：零 LLM、100% 准确、confidence=1.0、<80ms

##### 意图分流：确定性对比 vs 语义对比

```mermaid
graph TD
    Query[对比类查询] --> Parse[解析对比要素<br/>实体×属性×操作]

    Parse --> Check{所有属性都满足<br/>comparable=true<br/>且类型为数值/枚举?}

    Check -->|是| RuleCompare[UC-8: 规则矩阵对比<br/>零LLM, <80ms, confidence=1.0]
    Check -->|否| HybridCheck{部分属性可确定性对比?}

    HybridCheck -->|是| Hybrid[混合模式<br/>确定性部分走规则<br/>语义部分走LLM]
    HybridCheck -->|否| LLMCompare[UC-4: LLM 语义对比<br/>2~4s, confidence=0.6]
```

##### 对比类型矩阵

| 对比类型 | 示例 | 走规则/LLM | 延迟 | 置信度 |
|---------|------|-----------|------|--------|
| 单属性数值对比 | "哪个轴距大" | 规则 | <80ms | 1.0 |
| 单属性枚举对比 | "哪个是纯电" | 规则 | <80ms | 1.0 |
| 多属性矩阵对比 | "对比两车参数" | 规则（生成表格） | <100ms | 1.0 |
| 主观评价对比 | "哪个更适合家用" | LLM | 2~4s | 0.6 |
| 混合对比 | "哪个性价比高" | 规则(价格/参数) + LLM(评价) | 1~2s | 0.8 |

##### 多属性矩阵对比示例

```
用户问：「比亚迪汉和 Model 3 参数对比」
```

Planner 识别为多属性矩阵对比，自动选取所有 `comparable=true` 的属性：

```python
# 规则引擎生成对比矩阵
comparison_matrix = {
    "entities": ["比亚迪汉EV旗舰", "特斯拉Model 3长续航"],
    "fields": [
        {"label": "指导价", "values": [229800, 231900], "winner": "比亚迪汉", "diff": 2100, "unit": "元"},
        {"label": "续航", "values": [715, 713], "winner": "比亚迪汉", "diff": 2, "unit": "km"},
        {"label": "轴距", "values": [2920, 2875], "winner": "比亚迪汉", "diff": 45, "unit": "mm"},
        {"label": "零百加速", "values": [3.9, 4.4], "winner": "比亚迪汉", "diff": 0.5, "unit": "s"},
        {"label": "整备质量", "values": [2100, 1836], "winner": "特斯拉Model 3", "diff": 264, "unit": "kg"},
    ],
    "summary": "比亚迪汉在4项参数上领先，特斯拉Model 3在1项上领先。"
}
```

Agent 输出：

```
| 参数 | 比亚迪汉 EV 旗舰 | 特斯拉 Model 3 长续航 | 优势方 |
|------|-----------------|---------------------|--------|
| 指导价 | 22.98 万 | 23.19 万 | 汉（便宜 2100 元） |
| 续航 | 715 km | 713 km | 汉（多 2km） |
| 轴距 | 2920 mm | 2875 mm | 汉（大 45mm） |
| 零百加速 | 3.9 s | 4.4 s | 汉（快 0.5s） |
| 整备质量 | 2100 kg | 1836 kg | Model 3（轻 264kg） |

比亚迪汉在 4 项参数上领先，特斯拉 Model 3 在 1 项上领先。
```

**零 LLM、纯规则计算、<100ms、confidence=1.0**

### 5.13 数据飞轮与数据集构建 (Data Flywheel)

#### 飞轮模型

系统运行本身持续产出高质量标注数据，反哺行业模型微调，微调后的模型又提升采集和推理质量——形成自增强闭环。

```mermaid
graph TD
    subgraph 数据飞轮 [Data Flywheel — 自增强闭环]
        Acquire[① 数据采集<br/>Crawler + Extractor] --> Knowledge[② 知识沉淀<br/>Entity + Relation + Rule]
        Knowledge --> Reasoning[③ 推理服务<br/>Agent 查询 + 推理链]
        Reasoning --> Feedback[④ 反馈信号<br/>人工审核 + Agent 评分 + 用户纠错]
        Feedback --> Dataset[⑤ 数据集构建<br/>自动标注 + 质量筛选]
        Dataset --> FineTune[⑥ 模型微调<br/>行业 LLM / 提取模型 / 意图模型]
        FineTune --> Acquire
        FineTune --> Reasoning
    end

    subgraph 飞轮加速因子
        Volume[数据量增长<br/>更多实体实例]
        Quality[质量提升<br/>verified 比例上升]
        Coverage[覆盖度扩展<br/>更多来源接入]
    end

    Acquire --> Volume
    Feedback --> Quality
    Knowledge --> Coverage
```

#### 数据集来源：系统运行的副产物

系统在正常运行中，每个环节都在产出可用于训练的数据：

| 环节 | 产出数据 | 数据集类型 | 用途 |
|------|---------|-----------|------|
| Extractor | (原始HTML/PDF, 结构化JSON) 对 | 提取训练集 | 微调提取模型，减少 LLM 调用 |
| Validator | (实体A, 实体B, 冲突解决结果) | 冲突解决训练集 | 微调冲突判定模型 |
| 人工审核 | (实体, quality_state=verified/rejected, 审核理由) | 质量判定训练集 | 微调自动审核模型 |
| 推理引擎 | (query, reasoning_steps, answer) | 推理链训练集 | 微调行业推理模型 |
| Agent 交互 | (用户问题, 回答, 用户反馈) | QA 训练集 | 微调行业问答模型 |
| 缺口检测 | (query, gap_type, 补全后数据) | 意图理解训练集 | 微调意图分类模型 |
| 规则匹配 | (实体属性, 规则, 推理结论) | 规则推理训练集 | 蒸馏规则到小模型 |

#### 数据集构建 Pipeline

```mermaid
graph TD
    subgraph 原始信号采集
        S1[Extractor 日志<br/>input→output 对]
        S2[审核记录<br/>entity + verdict]
        S3[推理 trace<br/>query→steps→answer]
        S4[Agent 反馈<br/>thumbs_up/down + 纠错]
        S5[规则匹配日志<br/>conditions→conclusion]
    end

    subgraph 数据集工厂 [Dataset Factory]
        Collect[信号收集器<br/>异步写入 ClickHouse]
        Filter[质量筛选<br/>去噪 + 去重 + 置信度过滤]
        Format[格式化<br/>转为训练格式 (JSONL/Parquet)]
        Split[数据划分<br/>train/val/test]
        Version[版本管理<br/>DVC / MLflow]
    end

    subgraph 数据集产出
        DS1[extraction_pairs.jsonl<br/>提取模型训练集]
        DS2[qa_pairs.jsonl<br/>行业问答训练集]
        DS3[reasoning_chains.jsonl<br/>推理链训练集]
        DS4[intent_classification.jsonl<br/>意图分类训练集]
        DS5[conflict_resolution.jsonl<br/>冲突解决训练集]
    end

    S1 & S2 & S3 & S4 & S5 --> Collect
    Collect --> Filter --> Format --> Split --> Version
    Version --> DS1 & DS2 & DS3 & DS4 & DS5
```

#### 五类核心数据集

**DS-1: 提取训练集 (Extraction Pairs)**

```jsonl
{"input": {"url": "https://gov.gd/subsidy-2024.html", "raw_html": "...(truncated)...", "target_schema": {"entity": "SubsidyPolicy", "fields": ["region","amount","conditions","effective_date"]}}, "output": {"region": "广东", "amount": 10000, "conditions": "纯电≤30万", "effective_date": "2024-03-01"}, "metadata": {"source_trust": "official", "quality_state": "verified", "reviewed_by": "human"}}
```

来源：Extractor 产出 + 人工审核确认 = 高质量提取样本
筛选条件：`quality_state = 'verified'` 且 `reviewed_by IS NOT NULL`
规模预估：日产 500~2000 对（取决于审核速度）

**DS-2: 行业问答训练集 (QA Pairs)**

```jsonl
{"instruction": "比亚迪汉EV旗舰版在广东能享受什么补贴", "input": "", "output": "比亚迪汉EV旗舰版（纯电，20.98万元）符合广东省新能源汽车购置补贴条件，可享受1万元补贴。依据：粤财工[2024]15号文件。", "metadata": {"reasoning_mode": "rule+semantic", "confidence": 0.9, "user_feedback": "thumbs_up", "sources": ["entity_xxx", "policy_yyy"]}}
```

来源：Agent 交互 + 用户正向反馈
筛选条件：`user_feedback = 'thumbs_up'` 或 `confidence >= 0.8`
规模预估：日产 100~500 对

**DS-3: 推理链训练集 (Reasoning Chains)**

```jsonl
{"query": "广东在售纯电车中哪些有未完成召回", "chain": [{"step": 1, "action": "registry_query", "params": {"region": "广东", "energy_type": "纯电", "sale_status": "on_sale"}, "result_count": 23}, {"step": 2, "action": "graph_traverse", "params": {"relation": "has_recall", "entity_ids": ["..."]}, "result_count": 5}, {"step": 3, "action": "registry_filter", "params": {"recall_progress": "!= completed"}, "result_count": 3}], "answer": "...", "metadata": {"total_latency_ms": 380, "confidence": 0.95}}
```

来源：推理引擎 trace 日志
筛选条件：`confidence >= 0.8` 且 `latency_ms < 5000`（排除超时/低质量推理）
用途：训练小模型直接生成推理计划，跳过 Planner 的逐步分解

**DS-4: 意图分类训练集 (Intent Classification)**

```jsonl
{"text": "比亚迪汉续航多少", "intent": "attribute_query", "entities": [{"text": "比亚迪汉", "type": "VehicleTrim"}], "reasoning_mode": "single_entity_aggregation"}
{"text": "广东补贴怎么申请", "intent": "semantic_search", "entities": [{"text": "广东", "type": "Region"}], "reasoning_mode": "semantic_reasoning"}
{"text": "汉和Model3哪个好", "intent": "comparison", "entities": [{"text": "汉", "type": "VehicleTrim"}, {"text": "Model3", "type": "VehicleTrim"}], "reasoning_mode": "multi_entity_semantic"}
```

来源：Planner 意图识别日志 + 人工标注修正
用途：训练轻量意图分类模型，替代 LLM 做意图识别（<5ms）

**DS-5: 冲突解决训练集 (Conflict Resolution)**

```jsonl
{"entity_type": "VehicleTrim", "field": "actual_price_yuan", "candidates": [{"value": 179800, "source": "autohome", "trust": "industry", "fetched_at": "2024-05-18"}, {"value": 189800, "source": "dongchedi", "trust": "industry", "fetched_at": "2024-05-17"}], "resolution": {"winner": 179800, "strategy": "trust_then_recency", "reason": "同信任等级取最新"}, "human_override": null}
```

来源：Validator 冲突解决日志 + 人工覆盖记录
用途：微调冲突判定模型，处理规则无法覆盖的边界情况

#### 实例数据的角色：是否需要用于微调

**需要。实例数据是微调的核心燃料。**

```mermaid
graph LR
    subgraph 本体层 [Ontology — 结构定义]
        Schema[实体 Schema<br/>VehicleTrim.properties]
        Rules[推理规则<br/>eligibility / anomaly]
        Relations[关系定义<br/>belongs_to / has_recall]
    end

    subgraph 实例层 [Instances — 真实数据]
        Entities[实体实例<br/>比亚迪汉EV 2024 旗舰]
        Facts[属性事实<br/>price=209800, range=610]
        Links[关系实例<br/>汉EV → Recall_001]
    end

    subgraph 数据集层 [Datasets — 训练数据]
        Pairs[输入输出对<br/>HTML → JSON]
        QA[问答对<br/>问题 → 回答]
        Chains[推理链<br/>query → steps → answer]
    end

    Schema -->|定义结构| Entities
    Entities -->|填充内容| Pairs
    Entities -->|构成上下文| QA
    Rules -->|指导推理| Chains
    Links -->|提供关系| Chains
```

本体 vs 实例 vs 数据集的关系：

| 层级 | 内容 | 微调作用 | 示例 |
|------|------|---------|------|
| **本体 (Schema)** | 实体类型、属性定义、规则声明 | 定义提取目标 Schema | `VehicleTrim.guide_price_yuan: int` |
| **实例 (Instance)** | 具体实体的真实属性值 | 提供训练样本的 ground truth | `比亚迪汉EV.guide_price_yuan = 209800` |
| **数据集 (Dataset)** | 输入→输出对、推理链、QA 对 | 直接用于模型训练 | `(HTML片段, {price: 209800})` |

**没有实例数据，数据集无法构建**——本体只告诉模型"要提取什么字段"，实例告诉模型"正确答案长什么样"。

#### 微调目标模型矩阵

```mermaid
graph TD
    subgraph 微调目标
        M1[提取模型<br/>Extract LLM]
        M2[意图模型<br/>Intent Classifier]
        M3[推理模型<br/>Reasoning LLM]
        M4[审核模型<br/>Quality Judge]
        M5[行业问答模型<br/>Industry QA LLM]
    end

    subgraph 训练数据
        DS1[extraction_pairs] --> M1
        DS4[intent_classification] --> M2
        DS3[reasoning_chains] --> M3
        DS5[conflict_resolution] --> M4
        DS2[qa_pairs] --> M5
    end

    subgraph 部署位置
        M1 -->|替代通用LLM| Extractor[Extractor Worker]
        M2 -->|替代LLM意图识别| Planner[Reasoning Planner]
        M3 -->|增强推理能力| ReasoningEngine[Reasoning Executor]
        M4 -->|自动审核| Validator[Validator Worker]
        M5 -->|行业专属回答| Agent[dintal-claw Agent]
    end
```

| 模型 | 基座 | 训练数据量门槛 | 微调方式 | 预期收益 |
|------|------|--------------|---------|---------|
| 提取模型 | Qwen2.5-7B | 5000+ 对 | LoRA | LLM 调用减少 70%，提取延迟从 2s→200ms |
| 意图模型 | BERT-base | 2000+ 条 | 全量微调 | 意图识别从 200ms→5ms |
| 推理模型 | Qwen2.5-14B | 3000+ 链 | LoRA | 复杂推理准确率提升 20% |
| 审核模型 | Qwen2.5-7B | 1000+ 条 | LoRA | 人工审核量减少 60% |
| 行业问答 | Qwen2.5-14B | 5000+ 对 | LoRA + DPO | 行业问答准确率从 70%→90% |

#### 飞轮阶段演进

```mermaid
graph LR
    subgraph Phase1 [Phase 1: 冷启动<br/>0~3个月]
        P1A[通用 LLM 提取]
        P1B[人工审核为主]
        P1C[积累训练数据]
    end

    subgraph Phase2 [Phase 2: 首次微调<br/>3~6个月]
        P2A[微调提取模型上线]
        P2B[微调意图模型上线]
        P2C[人工审核量下降 50%]
    end

    subgraph Phase3 [Phase 3: 飞轮转动<br/>6~12个月]
        P3A[微调推理模型上线]
        P3B[微调行业问答上线]
        P3C[自动审核覆盖 80%]
    end

    subgraph Phase4 [Phase 4: 行业复制<br/>12个月+]
        P4A[模型包 + 微调模型打包]
        P4B[新行业冷启动周期缩短]
        P4C[跨行业迁移学习]
    end

    Phase1 -->|数据量达标| Phase2
    Phase2 -->|质量提升| Phase3
    Phase3 -->|模式成熟| Phase4
```

**各阶段关键指标**：

| 阶段 | 实例数据量 | 数据集规模 | LLM 调用占比 | 人工审核占比 | 行业问答准确率 |
|------|-----------|-----------|-------------|-------------|--------------|
| Phase 1 | <10万 | <5000 | 100% (通用LLM) | 80% | 60~70% |
| Phase 2 | 10~50万 | 5000~2万 | 30% (微调模型接管提取) | 40% | 75~80% |
| Phase 3 | 50~200万 | 2~10万 | 10% (仅复杂场景) | 15% | 85~90% |
| Phase 4 | 200万+ | 10万+ | 5% | 5% | 90%+ |

#### 数据集质量保障

```mermaid
graph TD
    Raw[原始信号] --> Dedup[去重<br/>content_hash 去重]
    Dedup --> Noise[去噪<br/>过滤 rejected/低置信度]
    Noise --> Balance[平衡<br/>实体类型/来源/难度均衡采样]
    Balance --> Validate[验证<br/>交叉验证 + 人工抽检]
    Validate --> Version[版本化<br/>dataset_v1.2_20240518]

    subgraph 质量门控
        Gate1[置信度 ≥ 0.8]
        Gate2[quality_state = verified]
        Gate3[无人工覆盖冲突]
        Gate4[来源多样性 ≥ 2]
    end

    Noise --> Gate1 & Gate2 & Gate3 & Gate4
```

#### 数据集存储与版本管理

```
datasets/
├── extraction/
│   ├── v1.0/
│   │   ├── train.jsonl          # 训练集 (80%)
│   │   ├── val.jsonl            # 验证集 (10%)
│   │   ├── test.jsonl           # 测试集 (10%)
│   │   └── metadata.yaml        # 数据集元信息
│   └── v1.1/
├── qa/
│   ├── v1.0/
│   └── ...
├── reasoning_chains/
├── intent/
└── conflict/

# metadata.yaml
name: extraction_automotive_v1.0
industry: automotive-retail
created_at: 2024-05-18
sample_count: 8432
entity_types: [VehicleTrim, SubsidyPolicy, VehicleRecall]
source_distribution: {official: 35%, industry: 45%, ugc: 20%}
quality_gate: {min_confidence: 0.8, require_verified: true}
base_model: qwen2.5-7b
```

### 5.14 审核体系架构 (Review & Audit System)

审核是数据质量和数据集质量的双重守门人——实体审核保障线上数据可信，数据集审核保障训练数据可用。两者共享同一套审核基础设施，但目标和流程不同。

#### 审核体系全景

```mermaid
graph TD
    subgraph 数据入库审核 [实体审核 — 保障线上质量]
        Trigger[审核触发器<br/>规则自动触发]
        Queue[审核队列<br/>优先级排序]
        Review[审核执行<br/>人工 / AI 辅助]
        Verdict[审核裁决<br/>通过/拒绝/修正]
    end

    subgraph 数据集审核 [数据集审核 — 保障训练质量]
        Sample[抽样检查<br/>分层随机抽样]
        Annotate[标注校验<br/>交叉验证]
        Gate[质量门控<br/>准确率达标才发布]
        Release[数据集发布<br/>版本化]
    end

    subgraph 共享基础设施
        UI[审核工作台<br/>Web UI]
        API[审核 API<br/>状态流转]
        Metrics[审核指标<br/>SLA/通过率/一致性]
        Log[审核日志<br/>ClickHouse]
    end

    Trigger --> Queue --> Review --> Verdict
    Verdict -->|verified 实体| Sample
    Sample --> Annotate --> Gate --> Release

    UI --> Queue & Sample
    API --> Verdict & Gate
    Metrics --> UI
    Log --> Metrics
```

#### 一、实体入库审核

##### 审核触发规则

不是所有实体都需要人工审核——引擎根据规则自动判定哪些需要进审核队列：

```yaml
# 审核触发规则（本体 YAML 中声明）
review_triggers:
  # 价格异常
  - name: price_anomaly
    when: DELTA(props.actual_price_yuan, 7d) > 30%
    priority: high
    reason: "价格变动超过30%"

  # 新来源首次入库
  - name: new_source_first_batch
    when: source.total_entities < 10
    priority: medium
    reason: "新来源首批数据需验证提取质量"

  # 多来源冲突
  - name: multi_source_conflict
    when: quality_state = 'conflicted'
    priority: high
    reason: "多来源数据冲突，需人工裁决"

  # UGC 内容
  - name: ugc_content
    when: source.trust_level = 'ugc'
    priority: low
    reason: "UGC 来源需抽检"
    sample_rate: 0.1  # 10% 抽检

  # 关键实体变更
  - name: critical_entity_change
    when: entity_type IN ['SubsidyPolicy', 'VehicleRecall'] AND is_update = true
    priority: high
    reason: "政策/召回变更影响面大"

  # LLM 提取低置信度
  - name: low_extraction_confidence
    when: extraction_confidence < 0.7
    priority: medium
    reason: "LLM 提取置信度低，可能有错误"
```

##### 审核触发决策流

```mermaid
graph TD
    Entity[实体入库] --> AutoCheck{自动校验通过?}
    AutoCheck -->|Schema 校验失败| Reject[直接拒绝<br/>quality_state=rejected]
    AutoCheck -->|通过| TrustCheck{来源信任等级?}

    TrustCheck -->|official + 无异常| AutoApprove[自动通过<br/>quality_state=verified]
    TrustCheck -->|industry| RuleCheck{触发审核规则?}
    TrustCheck -->|ugc| SampleCheck{命中抽检?}

    RuleCheck -->|是| EnqueueHigh[进入审核队列<br/>priority=high/medium]
    RuleCheck -->|否| AutoVerify[自动通过<br/>quality_state=verified]

    SampleCheck -->|是| EnqueueLow[进入审核队列<br/>priority=low]
    SampleCheck -->|否| MarkUnverified[标记未验证<br/>quality_state=unverified]
```

**自动通过率目标**：70~80% 的实体自动通过（official 来源 + 无异常），仅 20~30% 进入审核队列。

##### 审核队列设计

```mermaid
erDiagram
    REVIEW_TASK {
        string id PK
        string entity_id FK
        string trigger_rule "触发规则名"
        enum priority "high|medium|low"
        enum status "pending|assigned|completed|expired"
        string assigned_to "审核员 ID"
        datetime created_at
        datetime assigned_at
        datetime completed_at
        datetime sla_deadline "SLA 截止时间"
    }

    REVIEW_VERDICT {
        string id PK
        string review_task_id FK
        string reviewer_id
        enum action "approve|reject|modify|escalate"
        json modifications "修正内容（如有）"
        string reason "审核理由"
        int time_spent_seconds "耗时"
        datetime created_at
    }

    REVIEW_TASK ||--o| REVIEW_VERDICT : "产出"
```

##### 审核队列优先级与 SLA

| 优先级 | 触发场景 | SLA | 队列策略 |
|--------|---------|-----|---------|
| **P0 (紧急)** | 政策/召回变更、数据安全 | 2 小时 | 即时推送审核员 |
| **P1 (高)** | 价格异常、多来源冲突 | 8 小时 | 优先分配 |
| **P2 (中)** | 新来源首批、LLM 低置信度 | 24 小时 | 正常排队 |
| **P3 (低)** | UGC 抽检、常规抽样 | 72 小时 | 空闲时处理 |

##### 审核执行流程

```mermaid
sequenceDiagram
    participant Q as 审核队列
    participant R as 审核员
    participant AI as AI 辅助
    participant Reg as Registry
    participant DS as Dataset Factory

    Q->>R: ① 分配审核任务（按优先级+专长）
    R->>R: ② 查看实体详情 + 原始数据 + 对比

    opt AI 辅助预判
        R->>AI: ③ 请求 AI 预判建议
        AI-->>R: 建议：通过/拒绝 + 理由 + 置信度
        Note over AI: AI 预判不做最终决定<br/>仅辅助审核员提效
    end

    alt 通过
        R->>Reg: ④a 标记 quality_state=verified
        R->>DS: 同时写入审核日志（正样本）
    else 拒绝
        R->>Reg: ④b 标记 quality_state=rejected + reason
        R->>DS: 同时写入审核日志（负样本）
    else 修正后通过
        R->>Reg: ④c 修正字段值 + quality_state=verified
        R->>DS: 写入修正对（原始→修正，高价值训练数据）
    else 升级
        R->>Q: ④d 升级到高级审核员
    end

    Note over DS: 每条审核记录都是训练数据：<br/>(entity, verdict, reason) → 审核模型训练集
```

##### 审核工作台核心功能

```mermaid
graph TD
    subgraph 审核工作台 [Review Workbench — Web UI]
        Dashboard[仪表盘<br/>待审数量/SLA状态/通过率]
        Queue[队列视图<br/>按优先级/实体类型/来源筛选]
        Detail[详情视图<br/>实体属性 + 原始页面 + 历史版本]
        Compare[对比视图<br/>多来源数据并排对比]
        Batch[批量操作<br/>同类型批量通过/拒绝]
    end

    subgraph 辅助工具
        OriginalPage[原始页面快照<br/>OBS 存档 iframe 展示]
        DiffView[变更对比<br/>新旧版本 diff]
        AIAssist[AI 建议<br/>预判结果 + 理由]
        SimilarEntities[相似实体<br/>辅助判断一致性]
    end

    Dashboard --> Queue --> Detail
    Detail --> Compare & OriginalPage & DiffView & AIAssist
    Queue --> Batch
```

##### 审核产出 → 训练数据的转化

```mermaid
graph LR
    subgraph 审核动作
        Approve[通过]
        Reject[拒绝]
        Modify[修正]
    end

    subgraph 训练数据产出
        Approve -->|entity + verified| POS[正样本<br/>提取正确]
        Reject -->|entity + reason| NEG[负样本<br/>提取错误/数据无效]
        Modify -->|原始→修正| PAIR[修正对<br/>最高价值训练数据]
    end

    subgraph 数据集去向
        POS --> DS1[extraction_pairs ✓]
        POS --> DS2[qa_pairs ✓]
        NEG --> DS3[quality_judge 训练集]
        PAIR --> DS4[extraction_pairs（修正版）]
        PAIR --> DS5[conflict_resolution 训练集]
    end
```

**修正操作是最高价值的训练数据**——它同时提供了"错误输出"和"正确输出"，是提取模型微调的黄金样本。

#### 二、数据集审核

数据集审核发生在训练数据发布之前，确保喂给模型的数据本身是高质量的。

##### 数据集审核 Pipeline

```mermaid
graph TD
    subgraph 自动审核 [自动质量检查]
        A1[格式校验<br/>Schema 合规性]
        A2[去重检查<br/>训练/测试集无泄漏]
        A3[分布检查<br/>实体类型/来源/难度均衡]
        A4[一致性检查<br/>同实体多条记录不矛盾]
        A5[异常检测<br/>统计离群值]
    end

    subgraph 人工抽检 [分层抽样审核]
        H1[随机抽样<br/>每类 5% 样本]
        H2[边界抽样<br/>置信度 0.8~0.85 的边界样本]
        H3[新来源抽样<br/>新接入来源 20% 抽检]
        H4[标注校验<br/>双人交叉标注]
    end

    subgraph 质量门控 [发布门控]
        G1{自动检查<br/>全部通过?}
        G2{人工抽检<br/>准确率 ≥ 95%?}
        G3{标注一致性<br/>Cohen's κ ≥ 0.85?}
    end

    A1 & A2 & A3 & A4 & A5 --> G1
    G1 -->|通过| H1 & H2 & H3
    G1 -->|失败| Fix[修复后重新提交]
    H1 & H2 & H3 --> H4 --> G2
    H4 --> G3
    G2 -->|通过| G3
    G2 -->|失败| Rework[扩大抽检范围/回溯问题来源]
    G3 -->|通过| Publish[发布数据集版本]
    G3 -->|失败| Calibrate[标注标准校准]
```

##### 数据集审核指标

| 指标 | 计算方式 | 门槛 | 不达标动作 |
|------|---------|------|-----------|
| **格式合规率** | 通过 Schema 校验的样本 / 总样本 | 100% | 修复格式错误 |
| **训练/测试泄漏率** | 训练集与测试集重叠样本 / 测试集总量 | 0% | 去重 |
| **类别均衡度** | min(类别占比) / max(类别占比) | ≥ 0.3 | 过采样/欠采样 |
| **人工抽检准确率** | 抽检正确样本 / 抽检总量 | ≥ 95% | 回溯错误来源 |
| **标注一致性 (κ)** | Cohen's Kappa 双人标注 | ≥ 0.85 | 校准标注标准 |
| **时效性** | 样本中过期数据占比 | ≤ 5% | 过滤过期样本 |

##### 数据集审核工作流

```mermaid
stateDiagram-v2
    [*] --> building: Dataset Factory 构建
    building --> auto_check: 提交审核
    auto_check --> human_review: 自动检查通过
    auto_check --> fix: 自动检查失败
    fix --> auto_check: 修复后重新提交

    human_review --> calibration: 一致性不达标
    calibration --> human_review: 校准后重新标注
    human_review --> approved: 准确率+一致性达标
    human_review --> rework: 准确率不达标

    rework --> building: 回溯修复后重新构建
    approved --> published: 发布
    published --> [*]

    published --> deprecated: 发现质量问题/新版本替代
    deprecated --> [*]
```

##### 数据集版本审核记录

```yaml
# datasets/extraction/v1.2/audit_report.yaml
dataset: extraction_automotive
version: v1.2
audit_date: 2024-06-15
auditor: [reviewer_001, reviewer_002]

auto_checks:
  schema_compliance: { passed: 8432, failed: 0, rate: 100% }
  dedup_check: { train_test_overlap: 0, rate: 0% }
  distribution:
    entity_types: { VehicleTrim: 45%, SubsidyPolicy: 30%, Recall: 25% }
    sources: { official: 35%, industry: 45%, ugc: 20% }
    balance_ratio: 0.56  # ≥ 0.3 ✓
  anomaly_detection: { outliers_found: 12, removed: 12 }

human_review:
  sample_size: 422  # 5% of 8432
  accuracy: 96.2%   # ≥ 95% ✓
  cohens_kappa: 0.88  # ≥ 0.85 ✓
  common_errors:
    - { type: "date_format", count: 8, action: "auto_fix" }
    - { type: "price_unit_mismatch", count: 4, action: "manual_fix" }

verdict: approved
notes: "v1.1→v1.2 新增 1200 条政策类样本，质量稳定"
```

#### 三、审核体系与飞轮的协同

```mermaid
graph TD
    subgraph 正向循环 [审核驱动飞轮加速]
        R1[人工审核实体] -->|产出标注数据| D1[审核模型训练集]
        D1 -->|微调| M1[AI 审核模型]
        M1 -->|辅助预判| R1
        M1 -->|自动审核覆盖率↑| Less[人工审核量↓]
        Less -->|审核员聚焦难例| Quality[审核质量↑]
        Quality -->|高质量标注| D1
    end

    subgraph 指标演进
        Month1[第1月<br/>人工审核100%<br/>AI辅助0%]
        Month3[第3月<br/>人工审核60%<br/>AI辅助预判]
        Month6[第6月<br/>人工审核30%<br/>AI自动审核70%]
        Month12[第12月<br/>人工审核10%<br/>AI自动审核90%]
    end

    Month1 --> Month3 --> Month6 --> Month12
```

**审核量演进预估**（日采集 5 万条）：

| 阶段 | 进入审核队列 | AI 自动处理 | 人工处理 | 人工耗时/天 |
|------|------------|-----------|---------|-----------|
| Phase 1 (0~3月) | 15000 条/天 (30%) | 0 | 15000 | ~50 人时 |
| Phase 2 (3~6月) | 15000 条/天 | 9000 (60%) | 6000 | ~20 人时 |
| Phase 3 (6~12月) | 10000 条/天 (规则优化) | 8500 (85%) | 1500 | ~5 人时 |
| Phase 4 (12月+) | 5000 条/天 | 4500 (90%) | 500 | ~2 人时 |

#### 四、审核 API 设计

```python
# 审核队列 API
POST   /api/review/tasks                    # 创建审核任务（引擎自动调用）
GET    /api/review/tasks?status=pending&priority=high  # 查询队列
PATCH  /api/review/tasks/{id}/assign        # 分配给审核员
POST   /api/review/tasks/{id}/verdict       # 提交裁决

# 审核裁决 payload
{
    "action": "approve | reject | modify | escalate",
    "reason": "审核理由（必填）",
    "modifications": {                       # action=modify 时必填
        "props.actual_price_yuan": 189800,   # 修正值
        "_original": 289800                  # 原始值（自动记录）
    },
    "confidence": 0.95,                      # 审核员自评置信度
    "time_spent_seconds": 45                 # 耗时（自动计算）
}

# 数据集审核 API
POST   /api/datasets/{name}/versions/{ver}/submit-audit   # 提交数据集审核
GET    /api/datasets/{name}/versions/{ver}/audit-status    # 审核状态
POST   /api/datasets/{name}/versions/{ver}/sample         # 生成抽检样本
POST   /api/datasets/{name}/versions/{ver}/annotate       # 提交标注结果
POST   /api/datasets/{name}/versions/{ver}/publish        # 发布（需审核通过）
```

#### 五、审核相关表设计

```sql
CREATE TABLE review_task (
    id VARCHAR(64) PRIMARY KEY,
    entity_id VARCHAR(64) NOT NULL,
    trigger_rule VARCHAR(50) NOT NULL,
    priority ENUM('p0','p1','p2','p3') NOT NULL,
    status ENUM('pending','assigned','completed','expired') DEFAULT 'pending',
    assigned_to VARCHAR(64),
    ai_suggestion ENUM('approve','reject','modify'),
    ai_confidence FLOAT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    assigned_at DATETIME,
    completed_at DATETIME,
    sla_deadline DATETIME NOT NULL,
    INDEX idx_status_priority (status, priority),
    INDEX idx_assigned (assigned_to, status),
    INDEX idx_sla (status, sla_deadline)
);

CREATE TABLE review_verdict (
    id VARCHAR(64) PRIMARY KEY,
    review_task_id VARCHAR(64) NOT NULL,
    reviewer_id VARCHAR(64) NOT NULL,
    action ENUM('approve','reject','modify','escalate') NOT NULL,
    reason TEXT NOT NULL,
    modifications JSON,
    confidence FLOAT,
    time_spent_seconds INT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_task (review_task_id),
    INDEX idx_reviewer (reviewer_id, created_at)
);

CREATE TABLE dataset_audit (
    id VARCHAR(64) PRIMARY KEY,
    dataset_name VARCHAR(100) NOT NULL,
    version VARCHAR(20) NOT NULL,
    status ENUM('submitted','auto_checking','human_review','approved','rejected','published') DEFAULT 'submitted',
    auto_check_result JSON,
    sample_size INT,
    accuracy FLOAT,
    cohens_kappa FLOAT,
    auditor_ids JSON,
    verdict_notes TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    completed_at DATETIME,
    UNIQUE KEY uk_dataset_version (dataset_name, version)
);
```

### 5.15 Easy Dataset 集成架构 (Dataset Workbench)

#### 定位

Easy Dataset 作为**独立数据集工作台**部署，承担从"原始信号"到"可训练数据集"的全部加工流程。dintal-harvest 引擎专注采集和推理，Easy Dataset 专注数据集制造和质量管控。

```mermaid
graph LR
    subgraph 数据产出层 [数据来源]
        Engine[dintal-harvest 引擎<br/>提取日志/审核记录/推理trace]
        Langfuse[dintal-agentops<br/>Agent QA 交互/trace]
        Docs[本体文档<br/>模型包 prompts/*.md<br/>政策 PDF/行业报告]
    end

    subgraph Easy Dataset [Easy Dataset 工作台 :1717]
        Upload[文档上传<br/>MD/PDF/TXT]
        Chunk[智能分块<br/>按标题/段落/自定义]
        QAGen[问答生成<br/>Persona 驱动 × LLM]
        Label[人工标注<br/>确认/修正/拒绝/打标签]
        Eval[质量评估<br/>AI 评分 + 盲测对比]
        Export[多格式导出<br/>Alpaca/ShareGPT/LlamaFactory]
    end

    subgraph 微调层 [模型微调]
        LlamaF[LlamaFactory<br/>LoRA/全量微调]
        Models[行业微调模型<br/>提取/意图/推理/问答]
    end

    Engine -->|API 推送| Upload
    Langfuse -->|导出 trace| Upload
    Docs -->|手动上传| Upload

    Upload --> Chunk --> QAGen --> Label --> Eval --> Export
    Export -->|dataset_info.json<br/>+ alpaca.json<br/>+ sharegpt.json| LlamaF
    LlamaF --> Models
    Models -->|部署| Engine
```

#### Easy Dataset 核心能力映射

| Easy Dataset 功能 | 在 dintal-harvest 飞轮中的角色 | 对应数据集类型 |
|------------------|------------------------|--------------|
| 文档上传 + 智能分块 | 本体文档/政策 PDF → 训练语料 | 提取训练集、QA 训练集 |
| LLM 问答生成 (Persona 驱动) | 从文档自动生成行业 QA 对 | 行业问答训练集 |
| 人工确认/修正 | 数据集质量审核（替代自建审核工作台） | 所有类型 |
| 标签树管理 | 按实体类型/来源/难度分类 | 所有类型 |
| AI 质量评分 | 自动评估数据集质量 | 所有类型 |
| 盲测对比 | 对比不同模型在同一数据集上的表现 | 评估数据集 |
| 多轮对话数据集 | Agent 多轮交互训练数据 | 推理链训练集 |
| LlamaFactory 导出 | 直接生成微调配置 + 训练数据 | 所有类型 |
| 评估数据集 (选择题/问答题) | 微调后模型的自动化评测 | 评估数据集 |

#### 三条数据入口

```mermaid
graph TD
    subgraph 入口1 [引擎副产物推送]
        Pusher[Dataset Pusher<br/>定时任务 每小时]
        Pusher -->|筛选 quality_state=verified| Filter[质量过滤]
        Filter -->|POST /api/projects/.../datasets/import| ED1[Easy Dataset 项目<br/>extraction-pairs]
    end

    subgraph 入口2 [本体文档上传]
        ModelPack[模型包 prompts/*.md] -->|POST /api/projects/.../files| ED2[Easy Dataset 项目<br/>ontology-docs]
        PolicyPDF[政策 PDF] -->|POST /api/projects/.../files| ED2
        ED2 --> AutoChunk[自动分块 + QA 生成]
    end

    subgraph 入口3 [Langfuse trace 导入]
        AgentOps[dintal-agentops] -->|导出高分 trace| Transform[格式转换<br/>trace → QA 对]
        Transform -->|POST /api/projects/.../datasets/import| ED3[Easy Dataset 项目<br/>agent-qa]
    end
```

#### 与 dintal-harvest 的 API 集成

```python
class DatasetPusher:
    """定时将引擎高质量样本推送到 Easy Dataset"""

    def __init__(self, easy_dataset_url: str, project_id: str):
        self.base_url = f"{easy_dataset_url}/api/projects/{project_id}"

    async def push_extraction_pairs(self, pairs: list[ExtractionPair]):
        """推送提取训练对 (HTML→JSON)"""
        datasets = [
            {
                "question": f"从以下网页内容中提取{pair.entity_type}的结构化信息：\n{pair.raw_text[:2000]}",
                "answer": json.dumps(pair.extracted_json, ensure_ascii=False),
                "chunkName": pair.source_url,
                "questionLabel": f"extraction/{pair.entity_type}",
                "confirmed": pair.quality_state == "verified",
            }
            for pair in pairs
        ]
        await self._post("/datasets/import", {"datasets": datasets})

    async def push_qa_pairs(self, pairs: list[QAPair]):
        """推送问答训练对 (来自 Agent 交互)"""
        datasets = [
            {
                "question": pair.question,
                "answer": pair.answer,
                "chunkName": pair.context_entity_id,
                "questionLabel": f"qa/{pair.reasoning_mode}",
                "confirmed": pair.user_feedback == "thumbs_up",
            }
            for pair in pairs
        ]
        await self._post("/datasets/import", {"datasets": datasets})

    async def push_documents(self, file_path: str):
        """推送本体文档/政策 PDF 供分块+QA 生成"""
        with open(file_path, "rb") as f:
            await self._upload("/files", f)

    async def export_for_training(self, format_type: str = "sharegpt") -> dict:
        """从 Easy Dataset 导出训练数据集"""
        resp = await self._post("/llamaFactory/generate", {
            "formatType": format_type,
            "confirmedOnly": True,
            "systemPrompt": "你是一个专业的汽车零售行业顾问。",
        })
        return resp
```

#### Easy Dataset 项目规划

每个模型包对应一组 Easy Dataset 项目：

| Easy Dataset 项目 | 数据来源 | 产出 | 用途 |
|------------------|---------|------|------|
| `{industry}-extraction` | 引擎提取日志 (verified) | Alpaca JSON | 微调提取模型 |
| `{industry}-qa` | Agent 交互 (thumbs_up) | ShareGPT JSON | 微调行业问答模型 |
| `{industry}-reasoning` | 推理 trace (high confidence) | ShareGPT JSON | 微调推理模型 |
| `{industry}-ontology-docs` | 模型包文档 + 政策 PDF | Alpaca JSON | 微调领域知识模型 |
| `{industry}-eval` | 人工编写 + 自动生成 | 评估数据集 | 模型评测 |

#### 部署配置

```yaml
# docker-compose.yml 新增
services:
  easy-dataset:
    image: ghcr.io/conardli/easy-dataset
    container_name: easy-dataset
    ports:
      - '${EASY_DATASET_PORT:-1717}:1717'
    volumes:
      - ./data/easy-dataset/local-db:/app/local-db
      - ./data/easy-dataset/prisma:/app/prisma
    environment:
      - DATABASE_URL=file:./local-db/easy-dataset.db
    restart: unless-stopped
    depends_on:
      - mysql
```

#### 飞轮闭环（更新后）

```mermaid
graph TD
    subgraph 采集与推理
        A1[dintal-harvest 采集] --> A2[实体入库 + 审核]
        A2 --> A3[推理引擎服务 Agent]
        A3 --> A4[Agent 交互产出 QA]
    end

    subgraph 数据集加工 [Easy Dataset 工作台]
        B1[引擎副产物推送]
        B2[本体文档分块 + QA 生成]
        B3[人工标注确认]
        B4[AI 质量评分]
        B5[多格式导出]
    end

    subgraph 模型微调
        C1[LlamaFactory 训练]
        C2[行业微调模型]
        C3[模型评测 盲测对比]
    end

    A2 -->|verified 样本| B1
    A4 -->|高分 QA| B1
    B1 --> B3 --> B4 --> B5
    B2 --> B3
    B5 -->|Alpaca/ShareGPT| C1
    C1 --> C2
    C2 -->|部署| A1
    C2 -->|部署| A3

    B5 -->|评估数据集| C3
    C3 -->|评测报告| B4
```

---

### 5.16 推理场景全链路分析 (UC Scenario Full-Stack Analysis)

#### 场景矩阵

| UC | 场景 | 推理步骤 | 通道组合 | 规则/LLM | 延迟 | 置信度 |
|----|------|---------|---------|---------|------|--------|
| UC-1 | 属性查询 | 1 | Registry | 规则 | <100ms | 高 |
| UC-2 | 关系遍历 | 4 | Reg+Graph+RAG | 规则+语义 | <500ms | 高 |
| UC-3 | 资格判定 | 5 | Reg+Rule+RAG | 规则+语义 | <1s | 高(0.9) |
| UC-4 | 对比分析 | 4 | Reg+RAG+LLM | LLM | 2~4s | 中(0.6) |
| UC-5 | 缺口填补 | 3+异步 | Reg+Scheduler | 规则 | <100ms+异步 | 低(过期) |
| UC-6 | 多跳组合 | 1~4 | Graph Pushdown | 规则 | <1.5s | 高 |
| UC-7 | 溯源验证 | 4 | Reg+OBS | 规则 | <500ms | 透明展示 |
| UC-8 | 规则矩阵对比 | 2 | Reg+Rule | 规则 | <80ms | 1.0（确定性） |

#### 三者在架构中的位置

```mermaid
graph TD
    subgraph 本体层 [本体 Ontology]
        L0[L0 DSL 规范]
        L1[L1 行业预制包]
        L2[L2 租户增量包]
    end

    subgraph LLM模型群 [LLM 模型群]
        M1[M1 提取模型<br/>Qwen2.5-7B]
        M2[M2 意图模型<br/>BERT-base]
        M3[M3 推理模型<br/>Qwen2.5-14B]
        M4[M4 审核模型<br/>Qwen2.5-7B]
        M5[M5 问答模型<br/>Qwen2.5-14B]
    end

    subgraph 实例数据 [实例数据 Instance Data]
        Reg[(Registry MySQL)]
        Graph[(GraphStore FalkorDB)]
        RAG[(RAGFlow)]
        OBS[(OBS)]
    end

    subgraph 引擎运行时 [Engine Runtime]
        IR[意图路由]
        PL[Planner]
        AG[Aggregator]
        EX[Executor]
        RS[Response]
    end

    L0 & L1 & L2 -->|启动加载/热刷新| IR & PL & EX
    M2 -->|L3 兜底| IR
    M3 -->|语义推理| EX
    M5 -->|回答生成| RS
    Reg & Graph & RAG & OBS -->|数据读取| AG
    IR --> PL --> AG --> EX --> RS
```

#### UC-1: 属性查询

**场景**: "比亚迪汉续航多少"

| 组件 | 位置/角色 | 架构实现 |
|------|----------|---------|
| **本体** | MatchIndex 提供实体名 Trie + 属性关键词映射 + `storage_hint=registry` | OntologyLoader 构建 MatchIndex（Trie + 别名 + 拼音） |
| **LLM** | 不参与 | — |
| **实例数据** | Registry 单表 `props->>'range_km'` | 按 entity_id 索引单行读取 |

```mermaid
sequenceDiagram
    participant U as 用户
    participant IR as IntentRouter
    participant MI as MatchIndex
    participant R as Registry

    U->>IR: "比亚迪汉续航多少"
    IR->>MI: rule_match(query)
    Note over MI: Trie 命中"比亚迪汉"<br/>property_keywords["续航"]→range_km<br/>operation_keywords["多少"]→lookup
    MI-->>IR: Intent{entity=比亚迪汉, op=lookup, props=[range_km], confidence=0.95}
    IR->>R: StorageRegistry["registry"].read(entity_id, ["range_km"])
    R-->>IR: {range_km: 605}
    IR-->>U: "比亚迪汉 EV 续航 605km"
```

**本体流**: `ontology.properties[range_km].storage_hint = "registry"` → 引擎知道去 Registry 读

**数据流**: `Intent → Registry.read → 结构化值 → 直接返回`

#### UC-2: 关系遍历

**场景**: "比亚迪有哪些车被召回过，影响了哪些地区"

| 组件 | 位置/角色 | 架构实现 |
|------|----------|---------|
| **本体** | `relation: has_recall {from: VehicleTrim, to: VehicleRecall}` + GraphTemplate 声明遍历深度/方向 | GraphSyncer 注册 Schema + GraphTemplate 投影为遍历配置 |
| **LLM** | M5 回答生成（可选）— 子图结果转自然语言 | Prompt 模板：结构化子图 → 自然语言 |
| **实例数据** | Registry(定位) → GraphStore(TRAVERSE depth=2) → Registry(补属性) | GraphQuerier 封装 Cypher + 批量属性回填 |

```mermaid
sequenceDiagram
    participant IR as IntentRouter
    participant PL as Planner
    participant R as Registry
    participant GQ as GraphQuerier
    participant G as GraphStore
    participant LLM as M5 回答生成

    IR->>PL: Intent{entity=比亚迪, op=traverse, relation=has_recall}
    PL->>PL: 生成 DAG: T1(定位brand)→T2(图遍历)→T3(补属性)
    PL->>R: T1: find(brand=比亚迪) → entity_ids[]
    PL->>GQ: T2: traverse(node_ids, has_recall, depth=2)
    GQ->>G: TRAVERSE(start_nodes, edge_type=has_recall, depth=2)
    G-->>GQ: 子图{VehicleRecall nodes + affects_region edges}
    PL->>R: T3: batch_read(recall_ids, [date, count, severity])
    R-->>PL: 实体详情列表
    PL->>LLM: 结构化子图 → 自然语言
    LLM-->>PL: 自然语言回答
```

**本体流**: `ontology.relations[has_recall] → GraphTemplate{direction: outgoing, depth: 2}` → Planner 自动生成多跳 DAG

**数据流**: `Registry.find → GraphStore.traverse → Registry.batch_read → LLM.format → Response`

#### UC-3: 资格判定

**场景**: "比亚迪汉在广东能拿补贴吗"

| 组件 | 位置/角色 | 架构实现 |
|------|----------|---------|
| **本体** | `intent_patterns` 映射 target_rule + `rules.inference[subsidy_eligibility]` when/then | IntentPattern 编译 + CompiledRule 构建 + requires_channels 推导 |
| **LLM** | M5 回答生成 — `{eligible, evidence}` 转自然语言 | RAGFlow 检索补充金额后注入 prompt |
| **实例数据** | Registry(读 energy_type) → Registry(EXISTS SubsidyPolicy) → RAGFlow(政策全文) | Registry.read + Registry.exists_query + RAGFlow.search |

```mermaid
sequenceDiagram
    participant IR as IntentRouter
    participant PL as Planner
    participant RE as RuleEngine
    participant R as Registry
    participant RAG as RAGFlow
    participant LLM as M5

    IR->>PL: Intent{mode=rule_inference, target_rule=subsidy_eligibility}
    PL->>PL: 读 CompiledRule.requires_channels=[registry]
    PL->>R: read(比亚迪汉, [energy_type])
    R-->>PL: {energy_type: "纯电"}
    PL->>RE: evaluate(subsidy_eligibility, context)
    RE->>RE: condition[0]: "纯电" IN ["纯电","插混"] → true
    RE->>R: EXISTS SubsidyPolicy WHERE region=广东, status=effective
    R-->>RE: 3 条命中
    RE-->>PL: RuleResult{matched=true, confidence=0.9}
    PL->>RAG: search("广东 新能源 补贴 金额")
    RAG-->>PL: 政策摘要 + 金额
    PL->>LLM: {eligible, evidence, policy_detail} → 自然语言
    LLM-->>PL: "可以拿补贴，金额约1万元，依据：粤财工[2024]15号"
```

**本体流**: `intent_patterns → mode` → `CompiledRule.conditions → 通道依赖` → `then → 结论+置信度`

**数据流**: `Registry.read → RuleEngine.evaluate → RAGFlow.search → LLM.format → Response`

#### UC-4: 对比分析

**场景**: "比亚迪汉和特斯拉 Model 3 哪个更适合家用"

| 组件 | 位置/角色 | 架构实现 |
|------|----------|---------|
| **本体** | `properties[*].inference.comparable=true` 标记对比维度 + `TypeDefinition.comparator` | 类型系统注册 comparator（numeric_compare / enum_compare） |
| **LLM** | **M3 语义推理** — 结构化对比+UGC 生成综合推荐；**M5 回答生成** — 最终输出 | Prompt 组装 + 输出约束 JSON schema + 置信度 0.7×来源置信度 |
| **实例数据** | Registry(两车结构化属性) + RAGFlow(UGC 评测内容) | Aggregator.parallel_read + RAGFlow.search |

```mermaid
sequenceDiagram
    participant PL as Planner
    participant R as Registry
    participant RAG as RAGFlow
    participant RE as RuleEngine
    participant LLM as M3 语义推理

    PL->>R: parallel_read([比亚迪汉, Model 3], comparable_fields)
    R-->>PL: {汉: {range:605, price:20.98万}, M3: {range:567, price:24.59万}}
    PL->>RE: numeric_compare(range_km: 605 vs 567), numeric_compare(price: 20.98 vs 24.59)
    RE-->>PL: 结构化对比表
    PL->>RAG: search("比亚迪汉 Model 3 家用 评测")
    RAG-->>PL: UGC chunks
    PL->>LLM: {comparison_table + rag_chunks + instruction:"家用场景推荐"}
    LLM-->>PL: {recommendation:"比亚迪汉", reasons:[...], caveats:[...], confidence:0.6}
```

**本体流**: `properties[*].comparable=true → 对比维度` + `TypeRegistry[type].comparator → 对比逻辑`

**数据流**: `Registry.parallel_read → RuleEngine.compare → RAGFlow.search → LLM.reason → Response`

#### UC-5: 缺口填补

**场景**: "比亚迪海豹 2025 款的补贴政策"

| 组件 | 位置/角色 | 架构实现 |
|------|----------|---------|
| **本体** | `lifecycle_rules`(过期判定) + `gap_detection`(缺口→采集映射) + `sources[*].connector_type` | 生命周期状态机 + 缺口类型枚举 + 来源→连接器映射 |
| **LLM** | 查询路径不参与；异步采集路径 M1 提取模型参与 Extractor | Extractor 调用提取模型解析新数据 |
| **实例数据** | Registry(读到 expired) → 返回过期数据 → 异步 Indexer 写入新实例 | Registry.read + Scheduler.create_task + 采集链 |

```mermaid
sequenceDiagram
    participant PL as Planner
    participant R as Registry
    participant GD as GapDetector
    participant S as Scheduler
    participant C as Connector
    participant E as Extractor(M1)
    participant I as Indexer

    PL->>R: read(比亚迪海豹2025)
    R-->>PL: {lifecycle_state: expired, fetched_at: 2024-08}
    PL->>GD: detect_gaps(entity_view)
    GD-->>PL: [entity_expired, missing_SubsidyPolicy_2025]
    PL-->>PL: 即时返回过期数据 + 标注"可能已过时"

    par 异步采集
        GD->>S: create_task(priority=high, targets=[海豹2025刷新, 2025补贴政策])
        S->>C: dispatch(brand-official + gov-portal)
        C->>E: raw_content
        E->>I: extracted_entities
        I->>R: 写入新实例
    end

    Note over R: 下次查询命中新鲜数据
```

**本体流**: `lifecycle_rules → 过期判定` → `gap_detection → 采集动作` → `sources.connector_type → 连接器选择`

**数据流**: `Registry.read(expired) → 即时返回 + 异步: Scheduler → Connector → Extractor(M1) → Indexer → Registry`

#### UC-6: 多跳组合 (Graph Pushdown)

**场景**: "广东地区在售的纯电车型中，哪些有未完成的召回"

| 组件 | 位置/角色 | 架构实现 |
|------|----------|---------|
| **本体** | `properties[*].storage_hint` 决定每跳通道 + `relations[*]` 声明图遍历路径 | storage_hint → 通道路由表 + 关系声明 → 可遍历路径 |
| **LLM** | M2 意图分类（如 L1 未命中）+ M5 回答生成 | 意图分类从 reasoning_modes 选 multi_hop |
| **实例数据** | Registry(SQL 过滤) → GraphStore(批量遍历) → Registry(二次过滤) | DAGExecutor 按拓扑序执行 |

```mermaid
sequenceDiagram
    participant PL as MultiHopPlanner
    participant R as Registry
    participant GQ as GraphQuerier
    participant G as GraphStore

    PL->>PL: 生成 DAG: T1→T2→T3→T4
    PL->>R: T1: query(VehicleTrim, region=广东, energy=纯电, sale=on_sale)
    R-->>PL: 50 entity_ids
    PL->>GQ: T2: batch_traverse(50 nodes, "has_recall")
    GQ->>G: MATCH (n)-[:has_recall]->(r) WHERE n.id IN [...]
    G-->>GQ: 12 recall nodes
    PL->>R: T3: batch_read(12 recall_ids, [recall_progress]).filter(!=completed)
    R-->>PL: 3 active recalls
    PL->>PL: T4: Aggregator.join(vehicle_info + recall_details)
```

**本体流**: `storage_hint → 每跳通道选择` + `relations → 图遍历路径`

**数据流**: `Registry.query → GraphStore.batch_traverse → Registry.batch_filter → Aggregate → Response`

#### UC-7: 溯源验证

**场景**: "这个价格数据来源是哪里"

| 组件 | 位置/角色 | 架构实现 |
|------|----------|---------|
| **本体** | `property.trust` 声明冲突策略 + provenance 是 L0 内置机制 | trust 元字段 + Indexer 写入时自动记录 source_id/fetched_at |
| **LLM** | 不参与 — 纯数据展示 | — |
| **实例数据** | Registry(主值+provenance) + entity_candidates(历史候选) + OBS(原始文件) | read_with_provenance + candidates 查询 + OBS.get_meta |

```mermaid
sequenceDiagram
    participant PL as Planner
    participant R as Registry
    participant C as CandidateStore
    participant O as OBS

    PL->>R: read_with_provenance(比亚迪汉, guide_price_yuan)
    R-->>PL: {value:209800, source:"byd-official", trust:"official", fetched_at:"2024-12-01", oss_path:"raw/byd/..."}
    PL->>C: query(entity_id, field=guide_price_yuan)
    C-->>PL: [{value:199800, source:"autohome", arbitration:"lost_by_trust"}, ...]
    PL->>O: get_meta(oss_path)
    O-->>PL: {size, type, download_url}
    PL-->>PL: 组装溯源视图（当前值 + 历史候选 + 原始文件链接）
```

**本体流**: `property.trust → 冲突策略声明` + `provenance = L0 内置（每次写入自动记录）`

**数据流**: `Registry.read_with_provenance → CandidateStore.query → OBS.get_meta → 透明展示`

#### UC-8: 规则矩阵对比

**场景**: "20万以内纯电SUV有哪些补贴政策适用"

| 组件 | 位置/角色 | 架构实现 |
|------|----------|---------|
| **本体** | `rules.inference[*]` 作为矩阵列维度 + `TypeDefinition.comparator` + `properties[*].queryable=true` | 规则索引 entity_type→rules[] + queryable 标记支持 WHERE |
| **LLM** | 不参与 — 纯规则批量求值 | — |
| **实例数据** | Registry(SQL 过滤候选集) → 批量规则求值 | Registry.query + BatchRuleEvaluator |

```mermaid
sequenceDiagram
    participant PL as Planner
    participant R as Registry
    participant RI as RuleIndex
    participant BRE as BatchRuleEvaluator

    PL->>R: query(VehicleTrim, price≤20万, energy=纯电, body=SUV)
    R-->>PL: N candidate entities
    PL->>RI: get_applicable_rules(VehicleTrim)
    RI-->>PL: [subsidy_eligibility, ...]
    PL->>BRE: evaluate_matrix(entities[], rules[])
    BRE->>BRE: for each entity × rule: evaluate(conditions)
    BRE-->>PL: matrix[entity × rule] = {matched, evidence, confidence=1.0}
    PL-->>PL: 输出规则命中矩阵（表格形式）
```

**本体流**: `properties[*].queryable → 支持 SQL 过滤` + `RuleIndex[entity_type] → 适用规则列表`

**数据流**: `Registry.query(filters) → BatchRuleEvaluator.matrix(entities, rules) → 确定性矩阵输出`

#### LLM 模型在各 UC 中的角色矩阵

| UC | 意图分类器(M2) | 语义推理器(M3) | 回答生成器(M5) | LLM 总调用 |
|----|:---:|:---:|:---:|:---:|
| UC-1 属性查询 | 通常不需要 | ✗ | 可选 | 0~1 |
| UC-2 关系遍历 | 通常不需要 | ✗ | ✓ | 0~1 |
| UC-3 资格判定 | 通常不需要 | ✗ | ✓ | 0~1 |
| UC-4 对比分析 | 通常不需要 | **✓** | ✓ | 1~2 |
| UC-5 缺口填补 | 通常不需要 | ✗ | 可选 | 0~1 |
| UC-6 多跳组合 | 可能需要 | ✗ | ✓ | 0~1 |
| UC-7 溯源验证 | 通常不需要 | ✗ | ✗ | 0 |
| UC-8 规则矩阵 | 通常不需要 | ✗ | ✗ | 0 |

**LLM 三角色详解**：

```
┌─────────────────────────────────────────────────────────────────┐
│  角色 1: 意图分类器 (M2, 三层意图路由第三层)                     │
│  ─────────────────────────────────────────                      │
│  触发: L1 规则 + L2 Embedding 都 confidence < 0.7               │
│  输入: 用户问题 + 对话上下文 + reasoning_modes 枚举              │
│  输出: 从有限选项中选一个 mode（不自由发挥）                     │
│  约束: 只能选本体声明的 reasoning_modes                          │
│                                                                  │
│  角色 2: 语义推理器 (M3, Reasoning Executor)                     │
│  ─────────────────────────────────────────                      │
│  触发: 规则引擎无法覆盖（需要"理解"而非"求值"）                 │
│  输入: 结构化实体数据 + RAGFlow 检索结果 + 本体配置的 prompt     │
│  输出: 推理结论 + 理由（结构化 JSON）                            │
│  约束: 置信度 = 0.7 × 来源置信度，不能编造数据                   │
│                                                                  │
│  角色 3: 回答生成器 (M5, 最后一步)                               │
│  ─────────────────────────────────────────                      │
│  触发: 推理完成，结构化结果需转为自然语言                        │
│  输入: { conclusion, evidence, confidence, explain_template }    │
│  输出: 自然语言回答                                              │
│  约束: 不能编造数据，只能基于 evidence 生成文本                   │
│                                                                  │
│  核心原则:                                                       │
│    规则能解决的 → 不调 LLM（确定性、快、便宜、可解释）           │
│    规则不能解决的 → LLM 兜底（输出受本体约束）                   │
│    LLM 永远不能绕过规则（规则优先级 > LLM）                      │
│    LLM 置信度天花板 = 0.7（规则 = 0.9~1.0）                     │
└─────────────────────────────────────────────────────────────────┘
```

#### 架构实现模块总览

| 模块 | 职责 | 服务于 UC |
|------|------|----------|
| **OntologyLoader** | 启动加载 YAML → 构建内存索引 | 全部 |
| **IntentRouter** | 三层意图路由（L1 规则→L2 Embedding→L3 LLM） | 全部（入口） |
| **Planner** | 意图→推理模式→执行 DAG | UC-2,3,4,5,6 |
| **RuleCompiler + RuleInterpreter** | YAML 规则→CompiledRule→求值 | UC-3,5,6,8 |
| **Aggregator** | 跨通道并行拉取→合并 EntityView | UC-2,3,4,6,7 |
| **GraphSyncer + GraphQuerier** | 图谱写入同步 + 遍历/路径查询 | UC-2,6 |
| **GapDetector** | 推理中检测缺口→触发按需采集 | UC-5 |
| **LLMEngine** | 意图分类/语义推理/回答生成 | UC-2,3,4,6 |
| **StorageRegistry** | 统一存储适配 | 全部 |
| **BatchRuleEvaluator** | 批量规则矩阵求值 | UC-8 |
| **ProvenanceTracker** | 写入时记录来源 + 查询时返回溯源链 | UC-7 |
| **ConflictArbitrator** | 多源冲突仲裁 | 采集路径 |
| **Scheduler + Connector** | 定时/按需采集调度 + 外部数据源适配 | UC-5 |
| **DatasetFactory** | 运行副产物→训练数据集 | 飞轮 |

### 5.16.1 数据集沉淀、微调与集成架构 (Dataset Flywheel Architecture)

#### 全链路架构总览

```mermaid
graph TD
    subgraph 信号产出层 [信号产出层 — 引擎运行副产物]
        S1[Extractor 日志<br/>HTML→JSON 对]
        S2[审核记录<br/>entity + verdict + 修正]
        S3[推理 trace<br/>query→steps→answer]
        S4[Agent 反馈<br/>thumbs_up/down + 纠错]
        S5[规则匹配日志<br/>conditions→conclusion]
        S6[冲突仲裁日志<br/>candidates→resolution]
    end

    subgraph 数据集加工层 [数据集加工层 — Easy Dataset 工作台 :1717]
        Upload[文档上传/API 推送]
        Chunk[智能分块]
        QAGen[QA 生成<br/>Persona 驱动×LLM]
        Label[人工标注<br/>确认/修正/拒绝]
        Eval[质量评估<br/>AI 评分 + 门控]
        Export[多格式导出<br/>Alpaca/ShareGPT]
    end

    subgraph 模型微调层 [模型微调层 — LlamaFactory]
        Train[LoRA/全量微调]
        Evaluate[盲测对比评估]
        Deploy[模型部署]
    end

    subgraph 模型部署层 [模型部署层 — 替换通用 LLM]
        DM1[M1→Extractor Worker]
        DM2[M2→IntentRouter L3]
        DM3[M3→Reasoning Executor]
        DM4[M4→Validator Worker]
        DM5[M5→Agent dintal-claw]
    end

    S1 & S2 & S3 & S4 & S5 & S6 -->|ClickHouse 异步写入| Upload
    Upload --> Chunk --> QAGen --> Label --> Eval --> Export
    Export -->|dataset_info.json| Train
    Train --> Evaluate --> Deploy
    Deploy --> DM1 & DM2 & DM3 & DM4 & DM5

    DM1 & DM2 & DM3 & DM4 & DM5 -->|更高质量副产物| S1
```

#### 信号产出：数据从哪来

系统正常运行中每个环节都在产出可训练数据，不需要额外标注工作：

| 产出环节 | 信号内容 | 数据集类型 | 存储 |
|---------|---------|-----------|------|
| Extractor | (原始 HTML/PDF, 结构化 JSON) 对 | DS-1 提取训练集 | ClickHouse |
| Validator | (实体A值, 实体B值, 仲裁结果) | DS-5 冲突解决训练集 | ClickHouse |
| 人工审核 | (实体, verdict, 修正内容, 理由) | DS-1 + DS-5 | review_verdict 表 |
| 推理引擎 | (query, reasoning_steps[], answer) | DS-3 推理链训练集 | AgentOps trace |
| Agent 交互 | (用户问题, 回答, thumbs_up/down) | DS-2 QA 训练集 | AgentOps trace |
| 缺口检测 | (query, gap_type, 补全后数据) | DS-4 意图分类训练集 | ClickHouse |
| 规则匹配 | (实体属性, 规则, 推理结论) | DS-3 规则蒸馏训练集 | ClickHouse |

**审核员的"修正"操作是最高价值数据** — 同时提供错误输出和正确输出，是提取模型微调的黄金样本。

#### Easy Dataset 三条数据入口

```mermaid
graph TD
    subgraph 入口1 [入口1: 引擎副产物推送 — 自动/每小时]
        Pusher[DatasetPusher 定时任务]
        Pusher -->|筛选 quality_state=verified| Filter[质量过滤]
        Filter -->|POST /api/projects/.../datasets/import| ED1[Easy Dataset<br/>extraction-pairs 项目]
    end

    subgraph 入口2 [入口2: 本体文档上传 — 手动/CI]
        ModelPack[模型包 prompts/*.md]
        PolicyPDF[政策 PDF / 行业报告]
        ModelPack & PolicyPDF -->|POST /api/projects/.../files| ED2[Easy Dataset<br/>ontology-docs 项目]
        ED2 --> AutoChunk[自动分块 + Persona QA 生成]
    end

    subgraph 入口3 [入口3: AgentOps trace 导入 — 自动/每日]
        AgentOps[dintal-agentops]
        AgentOps -->|导出候选 trace| Transform[格式转换 trace→QA 对]
        Transform -->|生成 ValueDataCandidate| ReviewGate[Dataset Review / EvaluationEvidence 门控]
        ReviewGate -->|通过后 POST /api/projects/.../datasets/import| ED3[Easy Dataset<br/>agent-qa 项目]
    end
```

#### Easy Dataset 项目规划（每个行业一组）

| Easy Dataset 项目 | 数据来源 | 导出格式 | 微调目标 |
|------------------|---------|---------|---------|
| `{industry}-extraction` | 引擎提取日志 (verified) | Alpaca JSON | M1 提取模型 |
| `{industry}-qa` | Agent 交互 (thumbs_up) | ShareGPT JSON | M5 行业问答模型 |
| `{industry}-reasoning` | 推理 trace (high confidence) | ShareGPT JSON | M3 推理模型 |
| `{industry}-ontology-docs` | 模型包文档 + 政策 PDF | Alpaca JSON | M5 领域知识补充 |
| `{industry}-eval` | 人工编写 + 自动生成 | 评估数据集 | 模型评测（不训练） |

#### 数据集质量门控

```mermaid
graph TD
    subgraph 自动检查 [自动检查 — 全部必须通过]
        A1[Schema 合规率 = 100%]
        A2[训练/测试集泄漏率 = 0%]
        A3[类别均衡度 ≥ 0.3]
        A4[异常值检测 + 移除]
        A5[时效性: 过期数据 ≤ 5%]
    end

    subgraph 人工抽检 [人工抽检 — 分层抽样]
        H1[随机抽样: 每类 5%]
        H2[边界抽样: 置信度 0.8~0.85]
        H3[新来源抽样: 20%]
        H4[双人交叉标注: Cohen κ ≥ 0.85]
    end

    subgraph 发布门控 [发布门控]
        G1{自动检查全部通过?}
        G2{人工抽检准确率 ≥ 95%?}
        G3{标注一致性 κ ≥ 0.85?}
        Publish[发布数据集版本]
    end

    A1 & A2 & A3 & A4 & A5 --> G1
    G1 -->|通过| H1 & H2 & H3 & H4
    H4 --> G2
    G2 -->|通过| G3
    G3 -->|通过| Publish
```

#### 微调目标模型矩阵

| 模型 | 基座 | 训练数据 | 微调方式 | 数据量门槛 | 部署位置 | 预期收益 |
|------|------|---------|---------|-----------|---------|---------|
| **M1 提取** | Qwen2.5-7B | extraction_pairs.jsonl | LoRA | 5000+ 对 | Extractor Worker | LLM 调用减少 70%，延迟 2s→200ms |
| **M2 意图** | BERT-base | intent_classification.jsonl | 全量微调 | 2000+ 条 | IntentRouter L3 | 意图识别 200ms→5ms |
| **M3 推理** | Qwen2.5-14B | reasoning_chains.jsonl | LoRA | 3000+ 链 | Reasoning Executor | 复杂推理准确率 +20% |
| **M4 审核** | Qwen2.5-7B | conflict_resolution.jsonl | LoRA | 1000+ 条 | Validator Worker | 人工审核量减少 60% |
| **M5 问答** | Qwen2.5-14B | qa_pairs.jsonl | LoRA + DPO | 5000+ 对 | Agent (dintal-claw) | 行业问答准确率 70%→90% |

#### 微调与部署流程

```mermaid
sequenceDiagram
    participant EDS as Easy Dataset
    participant LF as LlamaFactory
    participant Eval as 评测框架
    participant Arch as 平台架构师
    participant Deploy as 模型部署

    EDS->>LF: ① 导出 dataset_info.json + 训练数据
    LF->>LF: ② 配置: base_model + lora_rank + epochs + lr
    LF->>LF: ③ 训练 (GPU) → 产出 adapter 权重
    LF->>Eval: ④ 加载 eval 数据集盲测
    Eval-->>Arch: ⑤ 盲测报告: 基座 68% / v1.2 89% / v1.3 91%
    Arch->>Arch: ⑥ 决策: v1.3 上线
    Arch->>Deploy: ⑦ 部署到对应 Worker（灰度 10%→100%）
    Deploy-->>Deploy: ⑧ 持续监控 1 周: 准确率/审核通过率/回答质量
```

#### 系统集成拓扑

```
┌──────────────────────────────────────────────────────────────────────────┐
│                          系统集成关系                                      │
│                                                                          │
│  dintal-harvest 引擎                                                     │
│  ├── DatasetPusher ──(HTTP API)──→ Easy Dataset :1717                   │
│  ├── AgentOps trace ──(候选导出)──→ ValueDataCandidate ──(审核/评测通过)──→ Easy Dataset │
│  └── 本体文档 ──(文件上传)──→ Easy Dataset                              │
│                                                                          │
│  Easy Dataset :1717                                                      │
│  ├── 内部: SQLite (项目/数据集/标注)                                     │
│  ├── 导出: dataset_info.json + 训练数据 ──→ LlamaFactory                │
│  └── 评估: eval 数据集 ──→ 盲测报告                                     │
│                                                                          │
│  LlamaFactory                                                            │
│  ├── 输入: Easy Dataset 导出的训练数据                                   │
│  ├── 训练: GPU 集群 (LoRA / 全量)                                       │
│  ├── 输出: 模型权重 (adapter / merged)                                   │
│  └── 部署: → Extractor / IntentRouter / Executor / Validator / Agent    │
│                                                                          │
│  dintal-agentops (Langfuse)                                              │
│  ├── 收集: 推理 trace + Agent 交互 trace                                │
│  ├── 导出: 高分 trace → Easy Dataset                                    │
│  └── 监控: 模型上线后效果追踪                                            │
│                                                                          │
└──────────────────────────────────────────────────────────────────────────┘
```

#### API 集成点

| 调用方 | 被调方 | API | 频率 | 内容 |
|--------|--------|-----|------|------|
| DatasetPusher | Easy Dataset | `POST /api/projects/{id}/datasets/import` | 每小时 | verified 提取对 / 高分 QA |
| 本体 CI | Easy Dataset | `POST /api/projects/{id}/files` | 模型包发布时 | prompts/*.md + PDF |
| AgentOps 导出 | Easy Dataset | `POST /api/projects/{id}/datasets/import` | 每日 | 候选 trace → QA 对 → ValueDataCandidate → Dataset Review / EvaluationEvidence 通过后导入 |
| Easy Dataset | LlamaFactory | 导出 dataset_info.json | 手动触发 | 训练配置 + 数据 |
| LlamaFactory | 模型部署 | 文件系统/模型仓库 | 训练完成后 | adapter 权重 |
| 模型部署 | 引擎 Workers | 配置热更新 | 上线时 | 切换模型端点 |

#### 数据集格式标准

**DS-1: 提取训练集 (Alpaca 格式)**

```jsonl
{"instruction": "从以下网页提取 VehicleTrim 的结构化信息", "input": "<html>...</html>", "output": "{\"name\":\"比亚迪汉EV\",\"price\":209800,...}", "metadata": {"source_trust":"official","quality_state":"verified"}}
```

**DS-2: QA 训练集 (ShareGPT 格式)**

```jsonl
{"conversations": [{"from":"human","value":"比亚迪汉在广东能拿补贴吗"},{"from":"gpt","value":"可以。比亚迪汉EV为纯电车型..."}], "metadata": {"confidence":0.9,"reasoning_mode":"rule_inference"}}
```

**DS-3: 推理链训练集 (ShareGPT 格式)**

```jsonl
{"conversations": [{"from":"human","value":"广东在售纯电车中哪些有未完成召回"},{"from":"gpt","value":"<think>步骤1: Registry过滤...</think>\n结果: ..."}], "metadata": {"chain_length":3,"latency_ms":380}}
```

**DS-4: 意图分类训练集 (Alpaca 格式)**

```jsonl
{"instruction": "分类以下查询的意图", "input": "最近新能源政策风向怎么样", "output": "semantic_reasoning", "metadata": {"resolved_by":"llm"}}
```

**DS-5: 冲突解决训练集 (Alpaca 格式)**

```jsonl
{"instruction": "判断以下多源数据的正确值", "input": "{\"field\":\"price\",\"candidates\":[{\"value\":209800,\"source\":\"official\"},{\"value\":199800,\"source\":\"autohome\"}]}", "output": "{\"winner\":209800,\"reason\":\"official higher trust\"}", "metadata": {"strategy":"trust_then_recency"}}
```

#### 飞轮阶段演进

```mermaid
graph LR
    subgraph Phase1 [Phase 1: 冷启动 0~3月]
        P1[通用 LLM 100%<br/>人工审核 80%<br/>准确率 60~70%]
    end
    subgraph Phase2 [Phase 2: 首次微调 3~6月]
        P2[M1+M2 上线<br/>LLM 调用 30%<br/>人工审核 40%<br/>准确率 75~80%]
    end
    subgraph Phase3 [Phase 3: 飞轮转动 6~12月]
        P3[M3+M4+M5 上线<br/>LLM 调用 10%<br/>人工审核 15%<br/>准确率 85~90%]
    end
    subgraph Phase4 [Phase 4: 行业复制 12月+]
        P4[LLM 调用 5%<br/>人工审核 5%<br/>准确率 90%+<br/>跨行业迁移]
    end
    Phase1 -->|数据量达标| Phase2 -->|质量提升| Phase3 -->|模式成熟| Phase4
```

| 阶段 | 实例数据量 | 数据集规模 | LLM 调用占比 | 人工审核占比 | 行业问答准确率 |
|------|-----------|-----------|-------------|-------------|--------------|
| Phase 1 | <10万 | <5000 | 100% (通用LLM) | 80% | 60~70% |
| Phase 2 | 10~50万 | 5000~2万 | 30% (M1接管提取) | 40% | 75~80% |
| Phase 3 | 50~200万 | 2~10万 | 10% (仅复杂场景) | 15% | 85~90% |
| Phase 4 | 200万+ | 10万+ | 5% | 5% | 90%+ |

#### 本体 / LLM / 实例数据在数据集链路中的角色

```
┌─────────────────────────────────────────────────────────────────────┐
│                                                                     │
│  本体的角色:                                                        │
│  ① 定义提取目标 Schema → 告诉模型"要提取什么字段"                  │
│  ② 声明审核触发规则 → 决定哪些样本进入审核（高价值标注来源）       │
│  ③ 提供 intent_patterns → 意图分类训练集的标签体系                 │
│  ④ 提供 inference rules → 推理链训练集的"正确推理路径"参考         │
│  ⑤ 模型包文档 → Easy Dataset 分块+QA 生成的原始语料               │
│                                                                     │
│  LLM 模型的角色:                                                    │
│  Phase1: 通用 LLM 做提取/推理 → 产出初始训练数据（质量一般）       │
│  Phase2: 微调模型替代通用 LLM → 产出更高质量数据（正反馈）         │
│  Phase3: 微调模型覆盖 90% 场景 → 通用 LLM 仅处理 10% 长尾         │
│  评测: Easy Dataset eval 数据集 → 盲测对比 → 决定是否上线          │
│                                                                     │
│  实例数据的角色:                                                    │
│  ① 提供 ground truth → 告诉模型"正确答案长什么样"                  │
│  ② verified 实例 = 正样本，rejected 实例 = 负样本                  │
│  ③ 审核修正 = 最高价值样本（同时有错误和正确）                     │
│  ④ 实例量决定飞轮阶段（<10万=Phase1, 10~50万=Phase2, ...）        │
│  ⑤ 没有实例数据，数据集无法构建                                    │
│                                                                     │
│  三者闭环:                                                          │
│  本体定义结构 → 实例填充内容 → 副产物训练模型 → 模型提升质量       │
│       ↑                                                    │        │
│       └────────────── 更多高质量实例 ←────────────────────┘        │
│                                                                     │
└─────────────────────────────────────────────────────────────────────┘
```

#### 架构实现清单

| 模块 | 要做什么 | 优先级 | 依赖 |
|------|---------|--------|------|
| **ClickHouse 信号表** | extraction_log / review_log / reasoning_trace / agent_feedback 表设计 | P0 | 无 |
| **DatasetPusher** | 定时任务，筛选 verified 样本，格式化推送 Easy Dataset API | P0 | Easy Dataset |
| **Easy Dataset 部署** | Docker 部署 :1717，配置项目结构（per industry） | P0 | 无 |
| **审核 API** | review_task CRUD + verdict 提交 + SLA 管理 | P0 | MySQL |
| **审核工作台** | Web UI: 队列/详情/对比/批量操作/AI 辅助预判 | P1 | 审核 API |
| **AgentOps 导出适配** | Langfuse trace → QA 对格式转换 + 推送 | P1 | AgentOps |
| **Dataset Factory** | ClickHouse 聚合→质量筛选→格式化→版本管理 | P1 | ClickHouse |
| **质量门控 Pipeline** | 自动检查 + 人工抽检流程 | P1 | Easy Dataset |
| **LlamaFactory 对接** | Easy Dataset 导出→训练配置自动生成 | P1 | Easy Dataset |
| **模型评测框架** | eval 数据集管理 + 盲测对比 + 报告生成 | P2 | LlamaFactory |
| **模型部署管线** | 训练产出→模型仓库→Worker 热切换（灰度） | P2 | LlamaFactory |
| **飞轮监控看板** | 数据集增长/LLM 调用占比/审核通过率/模型准确率 | P2 | AgentOps |

---

