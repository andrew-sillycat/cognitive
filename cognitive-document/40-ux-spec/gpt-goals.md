# GPT 目标：用真实本体数据证明产品核心竞争力

## 全局约束

你正在为 cognitive 平台构建 UX 页面。以下规则适用于全部目标：

1. **不 mock 数据**。所有列表、卡片、详情面板的内容必须从 `cognitive-solutions/` 仓库中的 YAML/CSV/SQLite 文件解析渲染。
2. **路径基准**：所有相对路径以 `cognitive-solutions/` 为根。
3. **YAML 解析**：使用 `js-yaml` 或等效库在运行时 fetch 并解析 YAML 文件。如果浏览器无法直接 fetch 本地文件，生成一个 `build-data.js` 脚本在构建时将 YAML 转为 JSON 并内联。
4. **不虚构 ID**：页面中出现的每一个 Logic/Policy/Action/Object ID 必须来自 `contracts/public.yaml` 的 exports 列表。
5. **分页**：遵循 UX 设计原则——列表必须分页（默认 10 条）。
6. **validate.rb 兼容**：你产出的任何 YAML 必须通过 `ruby scripts/validate.rb` 验证。

---

## Goal 1: 企业 KOS — 领域发布视图

### 要证明的能力

本体能将对象、关系、Logic、Policy、Action 组织在一个 bounded_context 中，并发布为不可变版本，供消费方通过语义契约锁定。

### 输入材料（全部真实存在，直接读取）

| 文件 | 用途 |
|---|---|
| `domains/economic-monitoring/domain.yaml` | 领域边界：owns/excludes、aggregate_roots |
| `domains/economic-monitoring/objects/definition-objects.yaml` | 9 个定义对象 |
| `domains/economic-monitoring/objects/fact-objects.yaml` | 3 个事实对象 |
| `domains/economic-monitoring/objects/analysis-objects.yaml` | 8 个分析对象（实为 7 + report-version） |
| `domains/economic-monitoring/logic/economic-analysis-logic.yaml` | 6 条 Logic |
| `domains/economic-monitoring/contracts/public.yaml` | 语义契约 exports |
| `domains/economic-monitoring/releases/0.1.0/release.yaml` | 不可变发布（includes + guarantees） |

### 必须行使的契约

在视图中完整呈现以下 ID（全部来自 public.yaml）：

- **Objects** (19): economic-monitoring-series, economic-analysis-year-edition, methodology-revision, indicator-set-edition, indicator-concept, indicator-definition-version, industry-definition, period, comparability-bridge, monitoring-release, indicator-fact, industry-performance, trend-segment, contribution-result, benchmark-result, assessment, analysis-claim, risk-signal, recommendation, report-version
- **Logic** (6): period-growth-delta, comparability-gate, trend-segment-builder, contributor-ranking, movement-assessment, indicator-contribution-score
- **Policy** (3): published-release-immutability, cross-edition-comparability, analysis-evidence-required
- **Action** (5): publish-methodology-revision, confirm-indicator-facts, publish-monitoring-release, restate-comparable-series, publish-analysis-report

### 交付物

更新 `domain-modeling.html`（对应页面入口"企业 KOS"）：

1. 领域卡片：显示 domain name、version、bounded_context.owns（3 句话）
2. 对象列表（分页）：从 3 个 objects YAML 解析，按 definition / fact / analysis 分 tab
3. Logic/Policy/Action 列表：从 logic YAML + contract 解析，显示 ID、form（expression/decision_table/pipeline）、输入输出对象
4. 契约面板：显示 public.yaml 的 exports 计数和版本
5. 发布时间线：显示 release 0.1.0 的 includes 和 guarantees

### 禁止

- 不要硬编码对象名称、Logic 名称或数量——全部从 YAML 动态解析
- 不要在 HTML 中写死 mock 数据数组
- 不要新增不存在的 objects 或 logic

### 验收标准

1. 页面加载后，对象列表 = YAML 中实际条目数（20）
2. Logic 列表 = 6 条，每条显示 form 类型
3. 修改 `definition-objects.yaml` 增加一个 object 后，刷新页面自动出现第 21 条
4. 发布面板显示 `version: 0.1.0` 和 `status: released`

---

## Goal 2: 规则中心 — 上架 Shelf

### 要证明的能力

规则中心的 Logic/Policy/Action 来自领域发布的语义契约，不是手工录入。每条规则携带版本、依赖对象、表达式摘要和发布来源。

### 输入材料

| 文件 | 用途 |
|---|---|
| `domains/economic-monitoring/contracts/public.yaml` | 哪些 Logic/Policy/Action 被导出 |
| `domains/economic-monitoring/releases/0.1.0/release.yaml` | 版本号和发布状态 |
| `domains/economic-monitoring/logic/economic-analysis-logic.yaml` | Logic 的表达式细节 |
| `solutions/futian-economic-analysis/domains.lock.yaml` | 消费方锁（谁在用） |

### 必须行使的契约

规则中心 shelf 分三区渲染：

**Logic 区（6 条）**：
| ID | 要展示的字段 |
|---|---|
| period-growth-delta | form: expression, inputs: [indicator-fact], output: growth delta 数值 |
| comparability-gate | form: decision_table, inputs: [indicator-definition-version × 2], output: comparability verdict |
| trend-segment-builder | form: pipeline, inputs: [indicator-fact sequence], output: trend-segment |
| contributor-ranking | form: expression, inputs: [contribution-result[]], output: ranked list |
| movement-assessment | form: decision_table, inputs: [trend-segment, threshold], output: assessment |
| indicator-contribution-score | form: expression, inputs: [indicator-fact, industry-performance], output: contribution-result |

**Policy 区（3 条）**：
| ID | 语义 |
|---|---|
| published-release-immutability | 已发布 release 不可修改 |
| cross-edition-comparability | 跨版跨年比较必须经 comparability-gate |
| analysis-evidence-required | 分析结论必须关联证据 |

**Action 区（5 条）**：
| ID | 语义 |
|---|---|
| publish-methodology-revision | 发布方法论修订 |
| confirm-indicator-facts | 确认指标事实 |
| publish-monitoring-release | 发布监测期刊 |
| restate-comparable-series | 重述可比序列 |
| publish-analysis-report | 发布分析报告 |

### 交付物

更新 `rule-center.html`（对应页面入口"规则中心"）：

1. 三个 tab：Logic / Policy / Action
2. 每条卡片显示：ID、来源领域（economic-monitoring）、来源版本（0.1.0）、form 类型、输入对象列表、输出对象
3. 卡片右上角"来源"badge 指向 domain + release 版本
4. 底部消费方区域：从 domains.lock.yaml 解析，显示哪个 solution 锁定了该领域的哪个版本

### 禁止

- 不要手工录入 Logic 表达式——从 YAML 中 `spec.rules[].form` 字段解析
- 不要新增 contract 中未 export 的规则
- 不要在 Policy/Action 区重复 Logic 的规则

### 验收标准

1. Logic tab 恰好 6 条，Policy tab 恰好 3 条，Action tab 恰好 5 条
2. 每条卡片的"来源版本"= `0.1.0`（来自 release.yaml）
3. 消费方区域显示 `futian-economic-analysis` 方案锁定 `economic-monitoring@0.1.0`
4. 如果从 public.yaml 删除一条 Logic export，刷新后 shelf 少一条

---

## Goal 3: 知识发现 — 本体驱动 AI 发现

### 要证明的能力

AI 知识发现受已有本体约束：只能发现已定义 concept 的增量版本或退化关系（same_as / replaced_by / bridged），不能凭空造新 concept。未匹配本体的候选只能进入 propose_only 待确认区。

### 输入材料

| 文件 | 用途 |
|---|---|
| `domains/economic-monitoring/indicator-sets/standard-2025-39.yaml` | 当前本体：39 个已定义 indicator concepts |
| `solutions/futian-economic-analysis/mappings/indicator-lineage.yaml` | 5 条已记录的指标演化关系 |
| `solutions/futian-economic-analysis/mappings/year-editions.yaml` | 2021-2026 年度版本链（指标数量变化：40→41→41→39→39→39） |
| `solutions/futian-economic-analysis/samples/extracted/analysis/latest-indicator-candidates.csv` | 从 2026 证据提取的候选指标（真实 CSV） |
| `domains/knowledge-engineering/capabilities/discover-sop-from-evidence/capability.yaml` | 发现流程规范：governance.mode = propose_only |
| `domains/economic-monitoring/logic/economic-analysis-logic.yaml` → comparability-gate | 门控逻辑：判定 same_as / bridged / broken |

### 必须行使的契约

发现流程必须体现三条路径：

1. **匹配已有 concept + comparability = direct/bridged**
   → 候选进入"已匹配"区，显示 lineage 关系类型，可直接确认入库
   
2. **匹配已有 concept + comparability = broken**
   → 候选进入"需审核"区，显示 broken 原因，必须人工确认

3. **不匹配任何已有 concept**
   → 候选进入"待提案"区，状态 = `awaiting_confirmation`（来自 capability.yaml governance）
   → 不能直接写入本体，只能 propose

4. **已 retired 的 concept**
   → 如 `resident-services-wage-growth`（lineage 中 relation: retired）
   → 不出现在候选匹配目标中

### 交付物

更新 `ai-workbench.html`（对应页面入口"知识发现"）：

1. 数据源：fetch 并解析 `latest-indicator-candidates.csv`
2. 本体参照：fetch 并解析 `standard-2025-39.yaml` 得到全部已定义 concept ID
3. 演化参照：fetch 并解析 `indicator-lineage.yaml` 得到 retired 列表和已有 transitions
4. 三分区渲染：
   - 已匹配区（绿）：candidate.concept_id ∈ 本体 concepts 且未 retired
   - 需审核区（黄）：candidate.concept_id ∈ 本体 concepts 但 comparability = broken
   - 待提案区（灰）：candidate.concept_id ∉ 本体 concepts
5. 每条候选卡片显示：指标名称、匹配的 concept ID（或"未匹配"）、comparability 判定、lineage 类型
6. 底部统计：已匹配 N 条 / 需审核 N 条 / 待提案 N 条 / 已 retired 排除 N 条

### 禁止

- 不要 mock 候选列表——必须从 CSV 文件解析
- 不要让"待提案"区的候选有"确认入库"按钮（只有 propose 按钮）
- 不要在本体参照中包含已 retired 的 concept
- 不要虚构 comparability 判定结果——如果 CSV 中没有 comparability 字段，则基于是否在 lineage 中有记录来判定

### 验收标准

1. 三分区的候选总数 = CSV 文件行数（去 header）
2. 已 retired 的 `resident-services-wage-growth` 不出现在匹配目标中
3. "待提案"区只有 "Propose" 按钮，没有 "Confirm" 按钮
4. 向 CSV 新增一行已有 concept 的候选后刷新，该行出现在"已匹配"区
5. 向 CSV 新增一行全新 concept_id 的候选后刷新，该行出现在"待提案"区
