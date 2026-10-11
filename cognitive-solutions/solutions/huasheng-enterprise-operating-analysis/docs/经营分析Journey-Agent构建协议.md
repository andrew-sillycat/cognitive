# 经营分析 Journey：引导 Agent 分段生成 PPT

## 1. 设计原则

经营分析 Journey 不是固定的 PPT 页目录，也不是“每页一个 Journey”。它是一套自适应的生产协议：

```text
汇报目标
  → 内容骨架
  → 章节预算
  → 数据检查
  → 按证据密度调整章节
  → 生成页面任务
  → 每页独立上下文生成
  → 全稿一致性检查
  → 发布 PPT
```

Journey 预先规定目标、输入、约束、阶段和质量门禁；每次运行时由 Agent 根据实际数据决定章节展开程度和最终页数。

## 2. Journey Definition

```yaml
id: operating-review
name: 经营分析 Journey
name_en: OperatingReviewJourney
subject_ref: 企业 Enterprise
tracked_object_ref: 经营复盘 BusinessReview
goal: >
  围绕一个管理问题，使用已确认的数据和证据，生成经审阅、可重放的经营分析 PPT。
completion:
  - 主线已经确认
  - 每页都有明确问题和证据范围
  - 关键数字通过一致性检查
  - PPT 已渲染并完成全稿审阅
  - 报告版本和数据快照已经冻结
```

## 3. 运行时输入

每次启动 Journey 时，先形成 `DeckBrief`，而不是直接让 Agent 写页面。

```yaml
DeckBrief:
  audience: 集团管理层
  objective: 确认下半年经营重点和需要协调的事项
  period: 2026-H1 actual + 2026-Q3 outlook
  scope:
    objects:
      - 企业 Enterprise
      - 业务群 BusinessGroup
      - 战略赛道 BusinessTrack
      - 项目 Project
      - 应收账款 Receivable
  required_questions:
    - H1 经营差距在哪里？
    - Q3 哪些赛道值得优先关注？
    - 哪些项目和应收需要管理层协调？
  page_budget:
    mode: range
    main_min: 10
    main_max: 14
    appendix_max: 6
    cover_included: true
  visual_template: executive-standard-v1
  data_cutoff: 2026-06-30
```

页数是预算，不是固定目录。`main_max` 是硬门禁，`main_min` 是提醒；超过上限必须压缩、合并或移动到附录。

## 4. Journey 状态

```text
brief_created
  → evidence_inventory_ready
  → evidence_conflict_resolution?
  → narrative_skeleton_ready
  → section_budget_confirmed
  → slide_tasks_created
  → slides_drafted
  → deck_consistency_checked
  → human_review
  → published
```

### 4.1 `brief_created`

Agent 将自然语言要求整理为 `DeckBrief`，并列出不确定项。汇报负责人确认目标、听众、范围和页数预算后才能继续。

### 4.2 `evidence_inventory_ready`

Agent 检查每个必答问题是否有数据和证据：

```text
管理问题 → 所需对象 → 所需指标 → 可用数据集 → 证据位置 → 数据缺口
```

没有证据的问题进入 `blocked` 或 `needs_more_data`，不能提前生成肯定性结论。

如果同一指标或同一对象出现多个口径，不能继续向下游传播未决数字，进入 `evidence_conflict_resolution`。

### 4.2.1 `evidence_conflict_resolution`

这是一个条件状态，只在存在冲突时出现。冲突必须结构化记录：

```yaml
EvidenceConflict:
  id: conflict-h1-revenue-001
  metric: revenue_amount
  subject: 企业 Enterprise
  period: 2026-H1
  candidates:
    - source: finance_system
      value: 520000000
      scope: 含未开票收入
      evidence_ref: evidence:finance-2026-h1
    - source: business_system
      value: 480000000
      scope: 已签约合同额
      evidence_ref: evidence:business-2026-h1
  resolution_options:
    - use_primary_source
    - use_both_with_scope_labels
    - define_separate_metric
    - block_claim
  decided_by: reviewer_id
  decision: use_both_with_scope_labels
  decided_at: timestamp
```

冲突处理结果只有在负责人确认后才会进入页面任务。未解决的冲突可以让不相关章节继续，但会锁住引用该指标的页面。

### 4.3 `narrative_skeleton_ready`

Agent 先生成整份 PPT 的叙事骨架，只到章节级：

```text
开场结论 → 集团经营 → 赛道机会 → 项目与回款 → 现金流费用 → 决策行动
```

每个章节包含目标、必答问题、候选对象和候选指标，但不预先确定页数。

### 4.4 `section_budget_confirmed`

Agent 根据数据密度为章节分配页数，再由汇报负责人确认：

| 数据情况 | 页面策略 |
|---|---|
| 只有一个稳定结论 | 1 页结论卡或图表页 |
| 有两个相互独立的发现 | 拆成 2 页 |
| 有趋势、结构和明细三个层次 | 主文 2–3 页，明细放附录 |
| 数据不足或口径冲突 | 生成待确认页，或暂不展开 |
| 结论重要但材料过密 | 主文讲结论，细节放附录 |

拆页依据是问题和证据的独立性，不是对象数量。

为避免 Agent 凭感觉压缩页面，先执行可计算的拆页启发式，再让汇报负责人确认：

```yaml
split_heuristics:
  - when:
      independent_conclusions: ">= 2"
    action: split_by_conclusion
  - when:
      metric_count: ">= 3"
      each_has_distinct_trend_or_comparison: true
    action: split_by_metric_family
  - when:
      data_rows: "> 20"
      visualization: table
    action: top_items_in_main_full_table_in_appendix
  - when:
      unresolved_conflicts: "> 0"
    action: create_evidence_pending_page_or_block_claim
  - when:
      section_pages_exceed_budget: true
    action: compress_or_move_detail_to_appendix
```

启发式只产生建议，不自动改变汇报主线。系统要展示“建议拆成几页、每页回答什么、依据哪些数据”，由汇报负责人确认后才生成 `SlideTask`。

### 4.5 `slide_tasks_created`

将章节转成 `SlideTask`。每个页面任务都必须有清晰边界：

```yaml
SlideTask:
  id: slide-08-collection-risk
  section: 回款与资金
  question: 哪些重点范围需要优先协调回款？
  subject_objects:
    - 项目 Project
    - 应收账款 Receivable
  metrics:
    - 回款率 collection_rate
    - 逾期金额 overdue_amount
    - 资金占用 fund_occupation_amount
  evidence_refs:
    - evidence:ppt-page-17
    - evidence:ppt-page-21
  page_role: conclusion_plus_detail
  allowed_claims:
    - 只使用已确认范围内的金额
    - 保留回款率口径冲突
  forbidden_claims:
    - 不把汇总金额归属于未确认的单一客户
  output:
    visual: risk_table_and_bar
    speaker_notes: true
```

### 4.6 `slides_drafted`

每个 `SlideTask` 独立生成，生成后写入页面摘要、使用的证据和图表数据，供后续页面使用。下一个页面不读取前一页的完整上下文，只读取必要的摘要和共享约束。

### 4.7 `deck_consistency_checked`

全稿检查数字、期间、单位、结论、标题、页码和摘要的一致性。冲突先分类，再按路由修复：

```yaml
conflict_routes:
  - type: formatting_inconsistency
    action: auto_fix
    rule: use_deck_unit_and_number_format
  - type: data_source_conflict
    action: block_affected_claim
    route_to: data_owner_and_topic_approver
  - type: logical_contradiction
    action: rerun_dependency_check
    route_to: analysis_agent_and_topic_approver
  - type: temporal_scope_difference
    action: require_explicit_scope_label
    route_to: slide_agent
  - type: unsupported_claim
    action: remove_or_mark_unknown
    route_to: evidence_reviewer
```

格式冲突可以自动修复；数据口径冲突和逻辑矛盾必须保留决策记录，不能由 Agent 静默改值。

### 4.8 `human_review`

汇报人可以修改主线、增删页面、调整结论表达或要求补充数据。修改目录后，只重新生成受影响的章节和页面；修改原因要写入审阅记录。

### 4.9 `published`

冻结 PPT、HTML、页面计划、数据快照、逻辑版本和证据索引，形成可重放的 `ReportArtifact`。

## 5. 页面独立上下文

每页使用一个 `SlideContext`，而不是把整份 PPT 塞进同一个上下文。

```yaml
SlideContext:
  global:
    deck_goal: string
    audience: string
    period: string
    page_budget: object
    visual_system: object
    terminology: object
  section:
    section_goal: string
    section_summary: string
    neighboring_slide_summaries: [string]
  task:
    question: string
    allowed_objects: [object_ref]
    allowed_metrics: [metric_ref]
    evidence_refs: [evidence_ref]
    forbidden_claims: [string]
    claim_schema:
      conclusions: [claim_atom]
      amount_attributions: [attribution_atom]
  source_data:
    snapshot_id: string
    rows: [structured_rows]
  output_contract:
    title: string
    conclusion: string
    visuals: [visual_spec]
    notes: string
```

一页 Agent 的工作顺序：

```text
读取 SlideContext
→ 生成页面结构草稿
→ 绑定指标和证据
→ 生成图表规格
→ 写标题、结论和讲稿
→ 运行页面校验
→ 渲染 PPT 页面
→ 输出 SlideSummary
```

`SlideSummary` 只保存：

- 页面标题；
- 一句话结论；
- 使用的指标和证据；
- 未解决问题；
- 与其他页的依赖。

页面输出必须同时包含可检查的事实结构，不能只输出自然语言：

```yaml
claim_atom:
  statement: string
  claim_type: observed|calculated|inferred|proposed
  evidence_refs: [evidence_ref]
  scope: string
  period: string

attribution_atom:
  subject_ref: confirmed_object_id?
  subject_label: string
  amount: number
  unit: string
  attribution_status: confirmed|aggregate|unknown
  evidence_refs: [evidence_ref]
```

金额归属、客户身份和范围判断先通过结构化校验；高风险页面再进入人工审阅。语义审阅 Agent 可以提供提示，但不能代替发布门禁。

这样可以避免上下文膨胀，也能防止后一页重新解释前一页的全部材料。

## 6. Agent 的逻辑角色

这些是同一 Journey 内的工作角色，不需要建成新的业务 Journey：

| Agent 角色 | 工作内容 |
|---|---|
| 规划 Agent | 将汇报目标变成章节、问题和页数预算。 |
| 数据 Agent | 找到数据源、生成快照、检查缺失和冲突。 |
| 分析 Agent | 按确定性公式计算指标，提出异常和候选结论。 |
| 页面 Agent | 在独立上下文中生成单页内容和图表规格。 |
| 审阅 Agent | 检查证据、数字、口径、重复和叙事连续性。 |
| 发布 Agent | 生成 PPT/HTML，冻结版本并写入溯源信息。 |

Agent 可以由一个模型串行执行，也可以由多个运行单元执行；Journey 只约束它们之间的输入、输出和门禁。

## 7. 页面质量门禁

单页必须通过：

1. 标题能回答页面问题。
2. 核心结论能追溯到指标或证据。
3. 每个数字都有期间、单位和范围。
4. 图表只使用该页面允许的数据。
5. 页面不重复已经完成的结论。
6. 数据不足时明确写出 `unknown` 或“待确认”。
7. 页面信息量适合演示，不把明细表全部塞进正文。

全稿必须通过：

1. 页数不超过预算。
2. 目录、标题、页码和摘要一致。
3. 同一指标在不同页面的数值和口径一致。
4. 正文结论都能追溯到页面证据。
5. 决策页引用的风险和指标已在前文出现。
6. 附录与正文的数字一致。
7. PPT、HTML 和数据快照版本对应一致。

## 8. 模板与动态性的边界

Journey 中可以预定义：

- 章节候选和常见页面角色；
- 页数预算规则；
- 指标、证据和风险的最低要求；
- 页面结构和视觉系统；
- 审阅、发布和重放规则。

Journey 中不能写死：

- 每次必然出现的页码；
- 每页固定结论；
- 具体异常和风险等级；
- 没有证据的管理建议；
- 某个来源永远是唯一数据源。

因此，它本质上是**经验化的汇报编排规则 + 证据约束 + 自适应页面生成**，不是固定 PPT 文件模板。

## 9. 问题依赖图

章节骨架除了线性顺序，还要保存问题之间的依赖：

```yaml
narrative_dependencies:
  - question: h1_profit_gap
    depends_on: [revenue_gap, cost_pressure]
  - question: revenue_gap
    depends_on: [track_opportunity_change, project_delivery_delay]
  - question: cash_pressure
    depends_on: [collection_gap, operating_cash_flow]
```

页面任务引用依赖图中的上游摘要，而不是依赖前一页的全文上下文。这样可以明确“本页是在解释哪个问题”，也可以在上游结论修订后只重做受影响页面。

## 10. 关键页面的候选分支

普通页面默认单候选生成。涉及重要决策、敏感结论或多种合理叙事时，允许有限分支：

```yaml
SlideTask:
  generation_mode: multi_candidate
  max_candidates: 2
  candidates:
    - emphasis: 赛道差异
      visual: waterfall_chart
    - emphasis: 时间趋势
      visual: trend_chart
  selection: human_review
```

只对关键页面启用，最多生成两个候选版本；选择结果写入审阅记录，避免所有页面都增加生成成本。

## 11. 人工修改的持久化

人工删页、改主题或限制信息范围时，记录修改原因和适用范围：

```yaml
ReviewAction:
  action: delete_slide
  target: slide-05
  reason: confidential_information
  applies_to: current_run|future_runs
  reviewer: reviewer_id
  created_at: timestamp
```

`future_runs` 的限制写入 Journey 实例的 `persistent_constraints`，下次规划时自动过滤；`current_run` 只影响当前报告。

## 12. 生成预算和重试边界

每次运行需要记录并限制：

- 最大正文页数和附录页数；
- 每页最大生成尝试次数；
- 全稿最大修订轮次；
- 多候选页面数量；
- 语义审阅调用上限；
- 需要人工处理的冲突数量。

达到上限时进入 `needs_human_decision`，不能无限自动重试。成本和延迟也应作为 Journey 的运行指标记录。
