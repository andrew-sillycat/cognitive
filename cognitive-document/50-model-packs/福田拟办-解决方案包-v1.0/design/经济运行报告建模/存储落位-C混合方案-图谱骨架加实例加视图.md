# 经济运行报告 · 存储落位方案（C 混合分层） —— 图谱骨架 + 实例事实 + JSON 视图

> 归属：认知中心 / 数据建模 · 存储落位
> 配对：`月度报告-报告组-指标即属性-设计.md`（对象模型）
> 主题：这个小域**存到哪**——图谱、结构化实例、时序、JSON 视图各存什么，怎么分工
> 状态：draft（设计思路稿，未落地实现）
> 决策：采用 **C 混合方案**（事实留实例层 + JSON 物化视图 + 只把锚点投影进图谱）

---

## 0. 一句话结论

> **图谱当骨架/索引，实例表当事实真源，时序当数值，JSON 当读视图。**
> 一个东西进图谱，当且仅当「簇外的某个查询需要顺着它的边走进来」。

- **进图谱**：地区、报告组、指标概念、子领域（可选：周期节点，喂 Timeline+Evidence 演示）——少而稳的**把手**
- **不进图谱**：每条指标数值、原文证据片段、分析明细——**叶子事实**，留结构化表/时序
- **真源**：instance 层（结构化记录），图谱是**从它投影同步**的，不是真源
- **读**：`GroupMetricMatrix` + 整簇 JSON bundle，物化快照，前端/分析直接读

---

## 1. 为什么是 C（不是全图谱、不是纯 JSON）

| 方案 | 好 | 坏 | 结论 |
|---|---|---|---|
| A 全塞图谱 | 与大孪生统一、可跨域连、利于关系发现 | 本域主体是「包含+矩阵」，把数百条观测/证据做成节点 → 查矩阵要遍历，**破坏「平表 pivot、零遍历」** | 杀鸡用牛刀 |
| B 纯 JSON 域块 | 极简、贴合访问模式、可移植、适合模型包 | **脱离图谱**：指标/观测无法连其它实体；跨组/跨年查要扫 blob | 只当视图/包产物，不当唯一真源 |
| **C 混合** | 图谱只放锚点接大孪生；数值走平表/时序保持廉价；JSON 当读视图兼包产物 | 需维护「投影同步」一条链路 | **采用** |

核心矛盾：本域**既要接入知识图谱**（指标↔术语↔部门↔领域），**又要保持矩阵查询廉价**（平表 pivot）。A 牺牲后者，B 牺牲前者，C 两者兼得，代价是一条投影同步链路。

---

## 2. 分层落位总览

对齐既有分层 `raw → instance → graph → view` 与 harvest 存储逻辑种类（registry / graphstore / tsdb / obs / view）：

```
┌─ raw ─────────────────────────────────────────────────────────┐
│ Asset：DOCX 原文             存储种类 = obs / 数据湖            │
│   （冷数据，重抽/证据用，平时不碰）                            │
└────────────────────────────────────────────────────────────────┘
                     │ 抽取（LLM+规则，一次性，写时）
                     ▼
┌─ instance（真源）─────────────────────────────────────────────┐
│ ReportGroup（含 metrics[] 内嵌指标集）  registry              │
│ MonthlyReport                            registry              │
│ EvidenceSpan（含 raw_text 快照）         registry              │
│ AnalysisSignal                           registry              │
│ MetricObservation（指标×周期 点值）      tsdb（时序形状）      │
└────────────────────────────────────────────────────────────────┘
          │ 投影同步（只锚点）        │ 物化（写时聚合）
          ▼                           ▼
┌─ graph（骨架/索引）──────┐   ┌─ view（读）──────────────────┐
│ 锚点节点 + 边            │   │ GroupMetricMatrix（矩阵快照） │
│ graphstore（Memgraph）  │   │ 组 JSON bundle（整簇视图/包） │
└──────────────────────────┘   └───────────────────────────────┘
```

**读路径永不碰图谱去拼矩阵**：矩阵来自 view/tsdb 的 pivot；图谱只用于「导航/跨域连接/Timeline」。

---

## 3. 图谱层：只放锚点骨架

### 3.1 进图谱的节点（少而稳）

```
(Region        {name:"福田区", level:"district"})
(ReportGroup   {group_id:"rg-futian-economic-2025", year:2025, domain:"经济运行"})
(Metric        {metric_key:"retail_sales_total", name:"社会消费品零售总额"})   ← 概念级，一指标一节点
(Metric        {metric_key:"fixed_asset_investment", name:"固定资产投资"})
(Metric        {metric_key:"budget_revenue", name:"一般公共预算收入"})
(SubDomain     {name:"消费"}) (SubDomain {name:"投资"}) (SubDomain {name:"财政"})
```

**可选（专为 Timeline + Evidence 演示）**：把周期也做成节点

```
(PeriodReport  {report_id:"mr-futian-2025-1-7", period_label:"2025年1-7月", period_type:"cumulative_month"})
```

### 3.2 进图谱的边

```
(ReportGroup)  -OF_REGION->     (Region)
(ReportGroup)  -COVERS_METRIC-> (Metric)          // 组关心哪些指标
(Metric)       -IN_SUBDOMAIN->  (SubDomain)
(Metric)       -SAME_AS->       (Term)            // 连「术语指标谱系」，跨域复用
(Metric)       -REPORTED_BY->   (Dept)            // 可选：指标归口部门
(ReportGroup)  -HAS_PERIOD->    (PeriodReport)    // 可选：时间轴
(PeriodReport) -NEXT->          (PeriodReport)    // 可选：时间轴串联
```

### 3.3 图谱**不**放的（明确排除）

```
✗ MetricObservation 的数值（yoy/mom/rank/value）  → tsdb/registry 平表
✗ EvidenceSpan 原文片段                            → registry 记录，按 id 取
✗ AnalysisSignal 明细                              → registry 记录
```

理由：这些是**叶子事实，没有簇外要遍历的边**；做成节点只增节点数、不增查询价值，还会诱使查询走图遍历。

### 3.4 判定规则（写进红线）

> **进图谱 ⟺ 簇外查询需要顺着它的边走进来。**
> 把手（Metric/Region/Group/Period）进图；内容（数值/证据/明细）留表。

---

## 4. instance 层：事实真源

图谱节点是**投影**，真源在这里。每个图谱锚点都能回指 instance：

- `graph:Metric{metric_key}` ⟶ `ReportGroup.metrics[]` 中的定义 + 该 key 的所有 `MetricObservation`
- `graph:PeriodReport{report_id}` ⟶ `instance:MonthlyReport`
- `graph:ReportGroup{group_id}` ⟶ `instance:ReportGroup`

`MetricObservation` 因为是「指标×周期」点值，形状即时序，落 **tsdb** 逻辑种类；检索键 `(group_id, metric_key, period_label)`。（对象字段见配对文档 §4，此处不复述。）

---

## 5. view 层：JSON 物化视图（读 + 包产物）

### 5.1 两种 view

- **GroupMetricMatrix**：矩阵快照（配对文档 §6.3）
- **组 JSON bundle**：整簇自包含视图（配对文档「附」的完整实例），可作**模型包/演示种子**（自包含、可移植、每包各带一份，符合「就简」）

### 5.2 可治理

view 是冗余的、可重建的，记来源与时间：

```json
{
  "view_type": "GroupMetricMatrix",
  "group_id": "rg-futian-economic-2025",
  "derived_from_observation_ids": ["obs-...", "obs-..."],
  "rebuilt_at": "2025-08-15T10:30:00Z",
  "source_instance_version": "..."
}
```

---

## 6. 投影同步链路（C 方案唯一的额外成本）

写时触发，不在读时做：

```
observation 确认（verified）
   │
   ├─▶ upsert 图谱锚点：确保 (Metric)、(ReportGroup)-COVERS_METRIC->(Metric)、
   │                    (PeriodReport) 等锚点存在（幂等）
   │      —— 只同步"结构/骨架"，不同步数值
   │
   └─▶ 重建/增量更新 GroupMetricMatrix + 组 bundle（物化数值）
```

要点：
- 图谱同步**只搬骨架**（新指标 → 新 Metric 节点 + COVERS_METRIC 边），**数值永不进图**。
- 复用 harvest 既有 `graphsync`（MySQL→Memgraph 投影）的模式，不新造机制。
- 幂等：同一 metric_key/period 反复同步不产生重复节点。

---

## 7. 查询落位（各走各层，互不拖累）

| 查询 | 走哪层 | 代价 |
|---|---|---|
| 某月属性面板 | instance/tsdb：`where report_id` + 对齐 group.metrics | 索引过滤 |
| 全年矩阵 | view：读 GroupMetricMatrix 快照 | 单次读 |
| 指标时间序列 | tsdb：`where (group_id, metric_key) order by period` | 索引过滤 |
| 原文溯源 | registry：`EvidenceSpan by id`（含 raw_text 快照） | 主键取 |
| **「经济运行涉及哪些指标/归口哪些部门」** | **graph：从 (ReportGroup)/(Domain) 遍历锚点** | 图遍历（浅） |
| **「这个指标在别的域也用到吗」** | **graph：Metric -SAME_AS-> Term 跨域** | 图遍历（浅） |
| **Timeline + Evidence 演示** | **graph：PeriodReport 时间轴 + 回指 evidence** | 图遍历（浅） |

分工原则：**矩阵/数值/序列不走图**（保持廉价）；**跨域连接/导航/时间轴才走图**（图的强项）。

---

## 8. 与采集器 / 模型包的衔接

- 采集器：DOCX → Asset + 抽取候选（`/api/harvest/collector` 上游），产物进 instance 候选区。
- 校验后：verified observation → 触发 §6 投影同步。
- 模型包：组 JSON bundle 可整份纳入行业包/演示种子（不含真源治理逻辑，只是视图快照）。

---

## 9. 边界与非目标（YAGNI）

- ❌ 不把数值/证据/明细做成图谱节点（只放锚点）
- ❌ 不以图谱为真源（图谱是投影，可从 instance 重建）
- ❌ 不以 JSON bundle 为唯一存储（它是 view/包产物）
- ❌ 读矩阵不走图遍历
- ✅ 图谱放骨架、instance 放事实、tsdb 放时序、view 放读快照
- ✅ 只维护一条「写时投影同步」链路

---

## 10. 开放问题

1. 周期节点（PeriodReport）是否默认进图？——若近期要做 Timeline+Evidence 演示则进，否则可延后。
2. `Metric -SAME_AS-> Term` 的跨域对齐由谁维护：抽取时自动挂，还是术语库人工确认？
3. tsdb 逻辑种类当前落 SQLite/MySQL 平表即可，还是需要独立时序 adapter？（小规格先平表）
4. 投影同步失败时的补偿：图谱与 instance 不一致的对账机制。
5. 跨年（2024↔2025）指标对比：靠 Metric 概念节点复用（同一 metric_key 跨 group）还是靠 Term 层对齐？

---

## 附：C 方案一句话记忆

> **原文进湖，事实进表，数值进时序，骨架进图，读走视图。**
> 图谱只认「把手」，内容各归其位；投影只搬骨架，数值永不上图。
