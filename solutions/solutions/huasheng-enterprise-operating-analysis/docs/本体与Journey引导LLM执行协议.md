# 本体与 Journey 如何引导 LLM 执行

## 1. 两者的分工

```text
本体 Ontology：定义业务世界
Journey：定义当前任务和推进过程
LLM：在约束内提出下一步工作方案
引擎：校验、执行、记录和推进状态
```

本体回答：

- 业务里有哪些对象，例如企业 `Enterprise`、项目 `Project`、应收账款 `Receivable`；
- 对象有哪些属性、指标和关系；
- 什么是事实、什么是推导、什么是证据；
- 哪些函数、策略和行动可以使用；
- 哪些数据源和权限可以访问。

Journey 回答：

- 这次要完成什么目标；
- 当前跟踪哪个对象；
- 当前处于哪个状态；
- 下一步允许做什么；
- 进入下一状态需要什么事件和证据；
- 失败、冲突、缺失数据和人工确认如何处理。

因此，本体不是给 LLM 的百科全书，Journey 也不是给 LLM 的长篇提示词。二者要编译成当前任务所需的最小执行上下文。

## 2. LLM 的运行链路

```text
自然语言目标
  → 识别 Journey
  → 读取 Ontology Slice
  → 读取当前 Journey State
  → 生成结构化 TaskProposal
  → 本体类型校验
  → Journey 转移校验
  → Policy / Guard 校验
  → 执行查询、计算或工具调用
  → 写入 Receipt / Evidence / Event
  → 更新事实和 Journey 状态
  → 生成下一步任务
```

LLM 每次只处理一个明确任务，不直接读取整套企业本体，也不直接修改权威数据。

## 3. 运行时上下文

每一轮给 LLM 的上下文由四部分组成：

```yaml
ExecutionContext:
  journey:
    id: operating-review
    instance_id: review-2026-h1
    state: topic_confirmed
    goal: 确认下半年经营重点和管理层待决事项
    allowed_transitions:
      - topic_confirmed -> analysis_ready
  ontology_slice:
    objects:
      - 企业 Enterprise
      - 战略赛道 BusinessTrack
      - 指标事实 MetricObservation
      - 证据 Evidence
    relations:
      - observed_by
      - for_period
      - supported_by
    metrics:
      - contract_amount
      - revenue_amount
      - collection_rate
    functions:
      - achievement_rate
      - contribution_ranking
    policies:
      - scope_required
      - evidence_required
  task:
    question: Q3 哪些赛道值得优先关注？
    output_contract: section_plan
  evidence:
    snapshot_id: snapshot-h1-2026
    available_refs: [evidence:ppt-page-13, evidence:ppt-page-25]
```

这叫 `Ontology Slice`，只包含当前页面或当前任务需要的对象、指标、关系、函数和策略。

## 4. LLM 输出什么

LLM 不直接输出“我认为应该这样做”，而是输出结构化提案：

```yaml
TaskProposal:
  task_type: analyze|retrieve|plan_section|write_slide|request_data|ask_human
  journey_instance: review-2026-h1
  current_state: topic_confirmed
  subject_ref: enterprise:huasheng
  object_refs:
    - business-track:overseas
    - business-track:compute
  metric_refs:
    - track_opportunity_amount
    - track_opportunity_share
  question: 哪些赛道值得优先关注？
  operation:
    type: compare_metric
    period: 2026-Q3
    scope: confirmed_track_opportunities
  expected_output:
    type: section_plan
    page_range: 1-2
  evidence_refs:
    - evidence:ppt-page-13
  unknowns:
    - 算力商机左右两处金额口径不一致
  proposed_next_state: analysis_ready
```

## 5. 四层校验

### 5.1 本体校验

- `object_refs` 是否存在；
- `metric_refs` 是否属于这些对象；
- 关系方向是否正确；
- 指标期间、单位和范围是否完整；
- 证据是否能解析到来源。

### 5.2 Journey 校验

- 当前状态是否允许这个任务；
- `proposed_next_state` 是否是允许的下一状态；
- 是否满足状态进入条件；
- 是否需要先解决数据冲突或人工确认。

### 5.3 Policy / Guard 校验

- 是否有权限访问数据；
- 是否允许使用该数据范围；
- 是否属于高风险结论；
- 是否需要人工审批；
- 是否允许调用外部工具或写入系统。

### 5.4 输出校验

- 是否满足页面或章节输出结构；
- 是否所有结论都有证据；
- 是否区分观察、计算、推断和建议；
- 是否把汇总数据错误归因给具体客户或项目；
- 是否产生超出页数预算的内容。

任一校验失败，LLM 不能绕过校验继续执行，只能进入补数据、冲突处理、人工确认或重写任务。

## 6. 以生成 PPT 为例

经营分析 Journey 进入 `topic_confirmed` 后：

1. Planner LLM 读取管理问题、页数预算和章节候选。
2. Ontology Slice 提供可用对象、指标、证据和计算函数。
3. LLM 生成章节计划和 `SlideTask`。
4. 引擎校验页面使用的对象、指标和证据。
5. Slide LLM 只读取该页的 `SlideContext`，生成页面结构、图表和讲稿。
6. 页面校验器检查数字、范围、单位和禁止归因。
7. 页面写入 `SlideSummary`，供全稿审阅使用。
8. 全稿检查通过后，Journey 进入 `human_review` 和 `published`。

页面 Agent 不需要知道整份 PPT，也不需要读取全部本体；它只需要知道：

```text
本页要回答什么
本页可以使用哪些对象和指标
本页可以引用哪些证据
本页不能做哪些推断
本页输出必须符合什么结构
```

## 7. 缺失、冲突和失败如何引导 LLM

| 情况 | 引导动作 | Journey 结果 |
|---|---|---|
| 没有数据 | 生成 `request_data` | `needs_more_data` |
| 数据口径冲突 | 生成 `conflict_resolution` | 锁定受影响页面 |
| 对象身份不确定 | 标记 `unknown`，不能归因 | `blocked` 或待人工确认 |
| 公式输入不足 | 不计算，列出缺失字段 | 保持当前状态 |
| 页面超出预算 | 提议拆页、合并或移入附录 | 等待负责人确认 |
| 结论需要管理判断 | 生成候选，不直接发布 | `human_review` |
| 外部工具失败 | 重试或转人工 | 写入失败 Receipt |

## 8. Prompt 不是主契约

可以给 LLM 一个很短的系统指令：

```text
你是 Ontology-bound Journey Agent。
只能使用 ExecutionContext 中提供的对象、指标、关系和证据。
只能提出当前 Journey 状态允许的任务。
不得创造未定义对象、未经证实的关系或无证据结论。
缺数据时请求数据，数据冲突时请求解决，无法判断时返回 unknown。
输出必须严格符合 TaskProposal schema。
```

真正的约束来自：

```text
Ontology Schema
+ Journey State Contract
+ Policy / Guard
+ Output Schema
+ Evidence Ledger
```

Prompt 只是告诉 LLM 如何配合这些契约，不能代替契约本身。

## 9. 最终责任边界

```text
Ontology：定义能说什么
Journey：定义现在做什么
LLM：提出怎么做
Deterministic Engine：决定能不能做
Tool / Data Source：实际执行
Evidence Ledger：记录凭什么做
Human Reviewer：确认关键业务结论
```

这套分工让 LLM 具备生成能力，同时把对象身份、指标口径、状态推进、权限和证据留在可验证的系统契约中。
