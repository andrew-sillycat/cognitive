---
title: 术语、指标谱系与图化
version: v1.0
status: Draft
author: DinTal 架构组
date: 2026-06-18
last_updated: 2026-06-18
---

# 术语、指标谱系与图化

> 本文档定义业务术语（Term）在本体中的位置、指标（Metric）的四层计算谱系、维度（Dimension）的本质，以及术语图在关系库 / 向量库 / 知识图谱三存储中的同源表达。
>
> 核心命题：**术语是图的一部分，不是图的补充。指标是主实体的 type-scoped 派生属性。术语层只命名与连接，不持有口径内容。**

---

## 1. 三个判断（先立边界）

本文档所有结论由三条已有红线推导，先列出以备对照：

| 红线 | 出处 | 对本文的约束 |
|---|---|---|
| 本体存事理不存事实 | [principle-fact-vs-reasoning] | 指标的算法进本体，算出的值进 Derived 层 |
| 指针不内联 | [principle-property-resolution] | 术语持 `_ref` 指针，不内联口径/分组逻辑 |
| 派生层不反写事实 | [principle-data-integration-layering] D4 | 推断结果只存 Derived，不回写 Integrated |

---

## 2. 术语三层结构

术语图不是一张独立的词表，它分三层，每层职责不同：

```text
层一  指标属性    挂在主实体上（instance / type 两个 scope）  —— 真正的家
层二  Term 节点   命名入口 + 语义关系                          —— 只命名、只连接
层三  查询层      维度、过滤，运行时动态拼                      —— 不固化
```

关键：**Term 不拥有指标，指标住在主实体的属性上。** Term 只是指标的命名入口，外加术语之间的语义边（可下钻 / 上卷 / 相关）。

---

## 3. 指标四层谱系

指标按"吃什么、吐什么、怎么算"分四层，每层 `over` 上一层。

```text
原子   取已发生的单值          1 条 → 1 值    deterministic   类比 API 单值
  │
  ▼
聚合   把一组值坍缩成一个        N 条 → 1 值    deterministic   类比 SQL COUNT/AVG
  │
  ▼
对比   拿两个聚合值算关系        2 值 → 1 值    deterministic   类比 SQL 窗口函数
  │
  ▼
推断   从历史外推未发生的值      序列 → 值+概率  model           类比 ML 预测
```

### 3.1 四层定义

| 层 | 输入 | 输出 | 算子 | scope | resolution | 溯源终点 |
|---|---|---|---|---|---|---|
| 原子 | 单条实例 | 1 值 | 取值 / 单条派生 | instance | deterministic | raw |
| 聚合 | 一组实例 | 1 值 | count/sum/avg/max/percentile | type | deterministic | raw |
| 对比 | 两个聚合值 | 1 值 | 同比/环比/占比 | type | deterministic | raw |
| 推断 | 历史聚合序列 | 值 + 置信度 | 外推/回归/概率模型 | type | model/reasoning | 模型 + 历史 |

### 3.2 判别口诀

```text
原子   只算这一条，不跨记录
聚合   over 实例，坍缩成标量
对比   over 聚合，比两个标量的关系
推断   over 序列，生成数据里不存在的值
```

看 `over` 指向哪一层，就知道它是哪一类。

### 3.3 事实 vs 推断的分界

前三层（原子/聚合/对比）共享三个性质：**可溯源到 raw、确定性、可重算**。它们都是对"已发生事实"的不同投影，再多跳也能回溯到原始数据。

推断层单独划出，因为它**生成事实里不存在的值**：

```text
逾期数环比 -12%      → 真实发生过，可溯源    → 事实的计算
月底预计逾期 8 个     → 世界上还没发生        → 对未来的推断
```

这正是 resolution.kind 从 `deterministic` 跳到 `model` 的地方。

---

## 4. 指标挂在主实体（scope=type）

指标都挂在一个主实体上，依据 `PropertyDef.Scope`（`types.go` 已有字段）：

```go
const (
    ScopeInstance = "instance" // 每个实例有独立值（默认）
    ScopeType     = "type"     // 对该类型所有实例通用的知识
)
```

同一个主实体 Task，挂两个 scope 的属性：

```text
Task
├── deadline / status        (scope=instance)              单条事实
├── is_overdue               (scope=instance, derived)     单条判定（原子）
├── 处置时长                  (scope=instance, derived)     单条派生（原子）
│
├── 逾期任务数               (scope=type, derived)          集合统计（聚合）
├── 平均处置时长             (scope=type, derived)          集合统计（聚合）
└── 逾期数环比               (scope=type, derived)          聚合关系（对比）
```

**"算在 Task 上"和"挂在 Task 上"是同一件事**：原子逐条算挂 instance 级，聚合跨条算挂 type 级，全在主实体身上。`scope=type` 让集合级指标也能正经挂主实体，不需要独立的"指标节点类型"。

### 4.1 基础实体 vs 结果实体

容易混的两个概念：

| 概念 | 是什么 | 谁定 |
|---|---|---|
| 基础实体（算谁） | 遍历哪个集合 | 指标固有，固定（如 Task） |
| 结果实体（挂谁） | 聚合后落在哪个桶 | 查询维度决定，动态 |

"市住建局的逾期任务数"——基础实体仍是 Task，按 Unit 切只是查询维度，归属不变。

### 4.2 唯一的例外

真正逃出单主实体的，只有**两个不相关集合相除**（如"任务数 ÷ 在编人数"，跨 Task 和 Person）。这是 derived-of-derived，少见，单独处理，不影响"绝大多数指标挂主实体"的结论。

---

## 5. 维度的本质

**维度不是实体，是一条分组轴（属性或关系）。** 有的轴终点是实体，有的没有。

```text
责任单位维度  = 沿 Task --[responsible_unit]--> Unit 分组   → 轴是关系，终点是实体
时间维度      = 按 Task.deadline 的值分组（按月/季）        → 轴是属性，无实体
状态维度      = 按 Task.status 枚举分组                     → 轴是属性，无实体
```

"维度 = 实体"只在实体引用型维度看起来成立，属性型维度直接证伪。维度的共性是"可分组的轴"，不是"实体"。

### 5.1 维度不进 Logic

维度在查询层动态传，**绝不固化进 LogicDef**。正因如此，一条 LogicDef 服务所有维度组合：

```text
rule_overdue_task（判定单条逾期，维度无关）
  ├── 不分组          → 全区逾期数
  ├── group by Unit   → 各单位逾期数
  ├── where Unit=市住建局 → 市住建局逾期数
  └── group by 月     → 各月逾期数
```

四个问法，同一条 Logic，零修改。维度焊进 Logic 就退化成报表 SQL 仓库。

### 5.2 维度层级（上卷）

"责任单位 → 区域"不是实体套实体，是两条关系串联：

```text
责任单位维度: Task --[responsible_unit]--> Unit
区域维度:     Task --[responsible_unit]--> Unit --[region]--> Region
上卷 = 区域维度的路径包含责任单位维度的路径（前缀关系）
```

---

## 6. 术语图：节点与边

### 6.1 节点（只有一种 Term）

不新增"度量节点/维度节点"作独立类型。**Term 只有一种**，它的"度量性/维度性"由连出去的边决定。

| Term 型 | 持什么指针 | 指向 |
|---|---|---|
| 普通术语 | 无 | 纯概念节点 |
| 度量术语 | `logic_ref` | 主实体的 type-scoped derived property |
| 维度术语 | `axis_ref` | Relation 或 Property |

### 6.2 边（指针边 + 语义边）

| 边 | 从 | 到 | 含义 | 性质 |
|---|---|---|---|---|
| `口径` | 度量Term | 主实体属性 / LogicDef | 这个指标怎么算 | 指针，单一真相在被指方 |
| `分组轴` | 维度Term | Relation / Property | 这个维度按什么分组 | 指针 |
| `可下钻` | 度量Term | 维度Term | 常按哪些维度看 | 语义，**推荐提示非约束** |
| `上卷` | 维度Term | 维度Term | 维度层级 | 语义，自动汇总建议 |
| `语义相关` | 度量Term | 度量Term | 关联指标 | 语义，问数联想 |

### 6.3 示例图

```text
                  ┌──[口径]──────→ Task.逾期任务数 (type derived) ──→ rule_overdue (Logic)
(逾期任务数:度量)──┤
                  ├──[可下钻]────→ (责任单位:维度)──[分组轴]→ Task→Unit (Relation)
                  ├──[可下钻]────→ (时间:维度)─────[分组轴]→ Task.deadline (Property)
                  └──[语义相关]──→ (反馈达标率:度量)

(责任单位:维度)──[上卷]──→ (区域:维度)──[分组轴]→ Unit→Region (Relation)
```

---

## 7. 三存储同源

术语图在三种存储里同源表达，一次写入扇出三边：

| 存储 | 存术语图的什么 | 服务什么 |
|---|---|---|
| 关系库 | Term 定义 + 指针（logic_ref/axis_ref） | 问数生成 SQL，精确查口径 |
| 向量库（RAG） | Term 名 + 别名 + 定义文本 | 意图理解，自然语言映射到指标 |
| 知识图谱 | Term 节点 + 语义边（可下钻/上卷/相关） | 关联推荐、维度联动、口径追溯 |

同步触发点：Term 增删改时，三边一起更新。三者同源，避免口径漂移。

### 7.1 进图后的四个能力

| 能力 | 用到的边 | 场景 |
|---|---|---|
| 关联指标推荐 | 语义相关 | 问逾期数 → 追问"要看达标率吗" |
| 维度联动 | 上卷 | 按责任单位看 → 提供"按区域汇总" |
| 口径追溯 | 口径 + 分组轴 | "这数怎么算的" → 链路可视化到 raw |
| 意图理解 | 向量库 + 全部边 | "市住建局表现" → 命中哪几个指标 |

---

## 8. 知识获取：多源炼丹 + 演练闭环

前七节描述术语图的**结构**（目标形态）。本节回答 AI-native 的核心问题：**这套结构怎么被填满——不是人手声明，是模型从多源材料炼出来。**

### 8.1 反模式：手工声明

第 9 节给出的 `GlossaryTerm` 指针字段，**不应由 FDE 逐条手填**。一个行业几百张表、上千个口径，手工声明不可规模化，也不 AI-native。手工声明是过渡形态，目标是模型生成 + 人确认。

### 8.2 三源融合，各炼不同的东西

炼丹炉吃三类输入，缺一不可。数据给骨架（怎么算），文档黑话给血肉（算的业务约定），query 给校准（用得对不对）：

| 输入源 | 炼出的候选 | 进术语图的哪层 | supply.kind |
|---|---|---|---|
| 原始数据表 | 表间关系 / 候选聚合口径 / join 路径 / 字段语义 | 指标四层 + 维度轴 | derived |
| 黑话 / 行话 | 别名 / 同义映射（"黄了"→逾期） | Term aliases + 向量库 | — |
| 制度 / 文档 | 业务约定（宽限期/工作日口径）/ 官方口径定义 | 口径的 condition / window | expert |
| 历史 query | 常用维度组合 / 用户纠错 | 可下钻边 + 飞轮校准 | learned |

### 8.3 模型能炼 vs 不能炼

这条边界决定炼丹炉的设计——左列模型自动跑，右列必须靠文档/黑话/使用信号补：

| 模型能从数据炼出 | 数据里没有，需文档/黑话/使用信号 |
|---|---|
| join 关系（外键、共现） | 业务约定（宽限期、工作日口径） |
| 候选聚合模式（count/avg） | 哪个口径是"官方"的 |
| 字段语义类型 | 同名指标的口径差异（财务 vs 业务） |
| 常用维度组合（历史 group by） | 合规边界、责任归属 |

纯数据炼丹的准确率天花板约 60–70%（业界 NL2SQL 同水位），死在 edge case。**文档与黑话正是捅破天花板的那块缺失输入**——它们承载数据里不存在的业务约定。

### 8.4 炼丹一遍 ≠ 准确：演练验证闭环

模型炼出的是**看起来合理的候选**，不是正确的口径。准确性产生在闭环的反馈，不在单次炼丹：

```text
1. 炼丹    三源材料 → 模型提议 实体关系 / 候选口径 / 别名映射
2. 演练    模型拿候选口径在真实数据上跑 → 生成样例问答 + 结果
3. 验证    对比 ground truth / 人工确认 / 使用信号 → 对不对
4. 沉淀    确认的口径入图，带出处（descriptor.source_ref → 哪份文档/哪句黑话）
5. 飞轮    用户问数纠错 → 信号回流 → 修口径
```

炼丹只把人的工作从**写**降成**审**；准确性来自第 3–5 步。少了演练闭环，炼丹炉产的是"高置信度的错"，比人手填更危险——因为它看起来对。

### 8.5 候选必须带出处、可证伪

文档/黑话写的口径也不能直接当真相——可能过期、矛盾、含糊、多义。所以沉淀时口径的 supply 标 `expert`（来自具名文档）或 `learned`（模型抽的），`descriptor.source_ref` 挂出处。这对齐 [principle-property-resolution] §九事理来历轴与 [principle-knowledge-learning-flywheel]：

> learned 未过 review 不可信，对称于候选事实过 TrustGate。

口径知识必须可追溯到哪份文档、哪句黑话，将来能在它被证伪时下线。**炼丹炉不绕过治理，它是治理的生成引擎。**

### 8.6 准确性公式

```text
准确性 = 数据炼骨架 × 文档黑话补业务约定 × 演练验证过滤 × query 信号校准
        └ 8.2 数据 ┘  └─── 8.2 文档/黑话 ───┘  └ 8.4 闭环 ┘  └ 8.5 飞轮 ┘
```

四项缺一，准确性都上不了业务可用线。

---

## 9. 落地缺口与顺序

现状 `GlossaryTerm`（`vocabulary_types.go`）是纯平表，无关系字段。最小增量：

```go
type GlossaryTerm struct {
    // 现有：ID/Term/Definition/Tags/Status/UpdatedAt
    Kind         string   // plain | metric | dimension
    LogicRef     string   // metric → type-scoped derived property / LogicDef
    AxisRef      string   // dimension → "Task.responsible_unit" 或 "Task.deadline"
    RelatedTerms []string // 语义相关
    DrillDims    []string // 度量可下钻的维度 Term
    RollupTo     string   // 维度上卷目标 Term
    Aliases      []string // 黑话/行话 → 标准指标名（喂向量库）
    Supply       SupplyDef // 口径来历：expert（文档）/learned（模型抽），descriptor.source_ref 挂出处
}
```

全是指针，零内联。落地四步，互相独立、可单独验收：

| 步 | 做什么 | 产出 |
|---|---|---|
| P1 | 元模型：`GlossaryTerm` 加指针/别名/来历字段 + `scope=type` derived 的 loader/投影支持 | 术语可声明指标/维度/出处 |
| P2 | 三存储同步：Term 写入扇出关系库/向量库/图库 | 同源治理 |
| P3 | 炼丹炉：三源（数据/黑话/文档）→ 模型提议候选 → 演练验证 → 沉淀带 source_ref | 知识自动获取（§8） |
| P4 | 查询联动：可下钻/上卷边驱动问数追问 + query 纠错回流飞轮 | 交互推荐 + 持续校准 |

---

## 10. 一句话

**术语进图，指标分四层，维度是查询轴，知识靠多源炼丹。** 指标是主实体的 type-scoped 派生属性（`scope=type` 是机制）；术语层只命名与连接，口径单一真相永远在最底层的原子属性 + LogicDef；维度运行时动态切，绝不固化。前三层是事实的计算、可溯源、确定性，推断层单独划出、吃模型、不回写。术语图不靠人手声明，靠**数据 + 黑话 + 文档**三源炼丹产候选、演练验证过滤、带出处沉淀、query 信号校准——这才是问数准确性的 AI-native 来源。

## 关联文档

- [principle-fact-vs-reasoning] 事实与事理边界 — 指标算法进本体、值进事实库的依据
- [principle-property-resolution] 属性来历声明 — derived 持 logic_ref、指针不内联、§九事理来历轴
- [principle-knowledge-learning-flywheel] 知识飞轮 — learned 候选过 review 才可信、query 纠错回流
- [principle-data-integration-layering] 数据集成分层 — 推断结果只存 Derived 不反写
- [知识平台/数据形态与存储/README.md] — 五形态层与本文 Derived 层的对应
- [数据管道/事实消费/README.md] — OAG 查询投影，维度查询的执行层

