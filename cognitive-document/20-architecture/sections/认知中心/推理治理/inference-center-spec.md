# T-012 — 推理中心 · 平台能力观测

**状态：** draft  
**负责人：** PLM  
**来源：** 2026-06-15 设计会话  
**Mock：** `inference-center.html`

## 1. 背景与目标

推理中心是 Dintal「数字世界」里的平台能力运行观测台，用来让用户理解平台有哪些推理/发现/解析能力、这些能力当前如何运行、最近执行效果如何、有哪些证据与拒绝原因。

推理中心不是模型配置后台，不提供模型下拉切换，不允许用户在页面编排执行器。模型切换、执行器绑定、运行参数变更由外部运行配置或运维命令完成，推理中心只展示当前运行态和历史观测。

目标：

> 让 DataArchitect、架构师和管理员快速看懂平台会什么、当前怎么跑、效果怎么样、最近做过什么，并能从业务流程入口跳回推理中心查看能力说明和执行证据。

## 2. 核心概念

| 概念 | 含义 | 是否可在 UI 配置 |
|------|------|------------------|
| PlatformCapability | 平台能力模板，定义能力能做什么、输入输出、红线和证据契约 | 否 |
| CapabilityPolicy | 行业包提供的能力规则，例如目录结构规范、拒绝规则 | 否 |
| ExecutorBinding | 当前运行绑定，说明能力现在由什么执行策略/模型/规则引擎执行 | 否，只读 |
| CapabilityBenchmark | 同一能力在不同模型/执行器上的评测结果 | 否，只读 |
| CapabilityInvocation | 某次能力执行记录，包含输入、输出、证据、人工确认结果 | 否，只读 |

推理中心展示的是平台能力，不是业务能力。

```text
业务能力：反馈复核、滞后识别、任务推进研判
平台能力：文件目录发现、Schema 自动解析、分区规则识别、字段语义映射
```

## 3. Scope In

- 平台能力目录：按数据接入推理、本体建模推理、语义映射推理、运行治理推理分组展示。
- 能力卡片：展示能力状态、当前执行策略、当前模型/规则绑定、最近执行摘要。
- 能力详情：展示输入契约、输出契约、行业包规则、红线、证据类型。
- 当前运行态：展示执行策略、模型选择器结果、fallback、配置来源、最近加载时间。
- 效果观测：展示调用量、成功率、耗时、accepted/rejected/unsupported、人工确认率。
- 评测对比：只读展示不同模型/执行器在同一能力上的准确率、延迟、成本、样本集版本。
- 执行记录：展示每次调用的输入、候选、拒绝原因、证据、确认结果。
- 业务入口回链：数据供给等页面调用平台能力时，可跳转查看能力说明/运行记录。

## 4. Scope Out

- 不提供模型切换按钮。
- 不提供执行器编排界面。
- 不允许用户编辑行业包 policy。
- 不创建/删除平台能力。
- 不替代智能底座的模型注册表。
- 不替代孪生推演的实验沙箱。
- 不把平台能力放到业务版图的业务能力列表里。

## 5. 页面结构

### 5.1 首页总览

```text
┌──────────────────────────────────────────────────────────────────────────────┐
│ 推理中心                                                                      │
│ 平台能力运行观测台 · 12 项能力 · 8 启用 · 3 有评测 · 1 异常                  │
└──────────────────────────────────────────────────────────────────────────────┘

[数据接入推理] [本体建模推理] [语义映射推理] [运行治理推理]

┌─ 文件目录发现 ───────────────────────────────────────────────┐
│ 数据接入推理 · 已启用 · 健康                                  │
│ 给一个数据源根目录，按行业包目录规范发现 DataSourceObject 候选 │
│ 当前运行：rule_first + semantic_fill                           │
│ 当前绑定：directory_discovery_engine · model_selector=best     │
│ 最近执行：accepted 2 · rejected 4 · unsupported 1 · 2.8s        │
│ [查看详情] [执行记录]                                           │
└────────────────────────────────────────────────────────────────┘

┌─ Schema 自动解析 ──────────────────────────────────────────────┐
│ 数据接入推理 · 已启用 · 健康                                  │
│ 从样本文件/接口响应推断字段、类型、可空性                       │
│ 当前运行：parser + model_semantic_label                         │
│ 最近执行：48 字段 · 人工确认率 91%                              │
│ [查看详情] [执行记录]                                           │
└────────────────────────────────────────────────────────────────┘
```

### 5.2 能力详情页

```text
文件目录发现
数据接入推理 · 已启用 · 当前行业包：ducha@1.1

[能力说明] [当前运行态] [效果观测] [评测对比] [执行记录]
```

#### 能力说明

```text
能力目标
给定 DataSource root，扫描目录结构、文件名模式和样本文件，发现对象候选。

输入契约
- data_source_root: string
- source_type: local_fs | obs | s3 | oss | ftp

输出契约
- accepted_candidates[]: DataSourceObjectCandidate
- rejected_entries[]: RejectedDirectoryEntry
- unsupported_entries[]: UnsupportedDirectoryEntry
- evidence: scanned files, matched policies, sampled headers

行业包规则
- ducha_daily_csv_object
  path: {object_name}/{yyyy}/{object_name}_{yyyymmdd}.csv
  partition: day
  supported_formats: csv

红线
- 不得把每天/每月分区文件注册成独立 DataSourceObject
- 不合格目录不能进入 accepted_candidates
- tmp/cache/backup/_SUCCESS/隐藏文件必须忽略或拒绝
- PDF/图片/附件集合只能作为 raw_file_collection，Phase 1 不强制字段化
- 所有候选对象必须人工确认后才能落库
```

#### 当前运行态

```text
执行策略：rule_first + model_semantic_fill + human_confirm
执行器：directory_discovery_engine
配置来源：external runtime config
当前模型选择器：best_available
当前模型：gpt-5.5
Fallback：rule_only
最近加载：2026-06-15 13:14
```

运行态只读。页面可以展示“由外部运行配置管理”，但不提供切换按钮。

#### 效果观测

```text
最近 7 天
- 调用：23 次
- 成功：22 次
- 平均耗时：2.8s
- accepted：41
- rejected：97
- unsupported：12
- 人工确认率：86%
- 失败：1 次
```

#### 评测对比

```text
Benchmark: directory_discovery.ducha.v1
样本：80-samples-fixtures@20260615

| 执行绑定 | 准确率 | 拒绝准确率 | 平均耗时 | 成本 | 结论 |
|----------|--------|------------|----------|------|------|
| rule_only | 86% | 98% | 0.4s | 低 | 适合严格目录规范 |
| rule + gpt-5.5 | 94% | 97% | 2.8s | 高 | 当前生产绑定 |
| rule + qwen | 90% | 96% | 2.1s | 中 | 可作为备选 |
```

评测页只展示结果，不提供“切换为推荐配置”。切换由外部命令/运维流程完成。

#### 执行记录

```text
2026-06-15 13:42 · 文件目录发现
Input: /Users/andredw/workspace/dintal-document/architecture/80-samples
Policy: ducha_daily_csv_object

Accepted
✓ industry_info
  label: 产业资讯
  path: industry_info/{yyyy}/industry_info_{yyyymmdd}.csv
  fields: id, title, category, industry, pub_date...
  partition: day by pub_date

Rejected
✕ industry_info/tmp/test.csv
  reason: ignored_pattern
✕ foo/2026/bar_20260615.csv
  reason: filename_not_matching_object_name

Confirmed
- industry_info → DataSourceObject
```

## 6. 嵌入式能力执行面板

推理中心是观测台；具体能力仍从业务流程入口触发。例如数据供给注册文件目录数据源时：

```text
注册文件目录数据源
Root: /architecture/80-samples

[文件目录发现 · 由推理中心提供]  当前运行：rule_first + gpt-5.5  [查看能力说明]

[AI 扫描目录]

AI 发现对象候选：
┌────────────────────────────────────────────────────────────┐
│ ✓ 产业资讯        directory_dataset                         │
│   Path: industry_info/{yyyy}/industry_info_{yyyymmdd}.csv   │
│   Fields: id, title, category, industry, pub_date...        │
│   Partition: day by pub_date                                │
├────────────────────────────────────────────────────────────┤
│ ○ 原始附件        raw_file_collection                        │
│   Path: attachments/**/*.pdf                                │
│   Fields: 未结构化，仅登记文件集合                           │
└────────────────────────────────────────────────────────────┘

[编辑候选显示名] [重新扫描] [确认注册 1 个对象]
```

结果区域必须分三类：

```text
Accepted：符合当前行业包规则，可确认注册
Rejected：违反当前行业包规则，只展示原因，不允许注册
Unsupported：平台/行业包尚未声明支持，可提示需要更新行业包规则
```

## 7. 元模型

### 7.1 PlatformCapability

```yaml
platform_capabilities:
  - id: directory_discovery
    name: 文件目录发现
    category: data_access_reasoning
    description: 给定数据源根目录，按行业包目录规范发现 DataSourceObject 候选
    status: active
    executor_ref: directory_discovery_engine
    input_schema_ref: builtin.directory_discovery.input.v1
    output_schema_ref: builtin.directory_discovery.output.v1
    evidence_schema_ref: builtin.directory_discovery.evidence.v1
    policies:
      - ducha_daily_csv_object
```

### 7.2 CapabilityPolicy

能力规则跟随行业包，不在 UI 自由配置。

```yaml
directory_layout_policies:
  - id: ducha_daily_csv_object
    label: 督办按日 CSV 对象
    object_kind: directory_dataset
    path_expr: "{object_name}/{yyyy}/{object_name}_{yyyymmdd}.csv"
    supported_formats: [csv]
    partition_rule:
      type: date_path
      grain: day
      tokens:
        yyyy: year
        yyyymmdd: date
    reject_on:
      - missing_year_directory
      - filename_not_matching_object_name
      - inconsistent_header
      - unsupported_format
```

### 7.3 ExecutorBinding

```yaml
executor_bindings:
  - capability_id: directory_discovery
    strategy: rule_first_semantic_fill
    executor: directory_discovery_engine
    model_selector: best_available
    current_model: gpt-5.5
    fallback: rule_only
    config_source: external_runtime_config
    loaded_at: "2026-06-15T13:14:30+08:00"
```

### 7.4 CapabilityInvocation

```yaml
capability_invocations:
  - id: run_20260615_001
    capability_id: directory_discovery
    status: completed
    input:
      data_source_root: /architecture/80-samples
      source_type: local_fs
    output:
      accepted_count: 2
      rejected_count: 4
      unsupported_count: 1
      confirmed_count: 1
    evidence:
      sampled_files:
        - industry_info/2026/industry_info_20260615.csv
      matched_policies:
        - ducha_daily_csv_object
```

### 7.5 Invocation Persistence Model

推理中心不存非结构化大段文本日志；后端按 invocation / item / decision / event 分层保存，便于列表查询、详情追溯、采纳统计和容量控制。

```yaml
capability_invocation:
  purpose: 执行记录主表，用于列表、指标和能力卡片聚合
  retention: long_term
  fields:
    id: run_20260615_001
    capability_id: directory_discovery
    status: completed
    input_summary_json:
      root: /architecture/80-samples
      source_type: local_fs
    output_summary_json:
      accepted_count: 2
      rejected_count: 4
      unsupported_count: 1
      adopted_count: 1
    runtime_json:
      executor: directory_discovery_engine
      model_selector: best_available
      policy_pack: ducha
    started_at: "2026-06-15T13:14:00+08:00"
    finished_at: "2026-06-15T13:14:10+08:00"
    latency_ms: 10000

capability_invocation_item:
  purpose: 候选/拒绝/不支持条目明细，用于执行记录详情
  retention: long_term
  fields:
    invocation_id: run_20260615_001
    candidate_id: cand_industry_info
    item_type: accepted_candidate
    object_name: industry_info
    object_label: 产业资讯
    object_kind: directory_dataset
    locator_json:
      path_expr: industry_info/{yyyy}/industry_info_{yyyymmdd}.csv
    schema_sample_json:
      fields: [id, title, category, industry, pub_date]
    partition_rule_json:
      grain: day
      time_field: pub_date
    reason_code: matched_policy
    confidence: 0.92
    evidence_json:
      sampled_files:
        - industry_info/2026/industry_info_20260615.csv
      file_hashes:
        - sha256:...

capability_invocation_decision:
  purpose: 采纳/不采纳决策记录，用于判断 candidate 是否真正 adopted
  retention: long_term
  fields:
    invocation_id: run_20260615_001
    candidate_id: cand_industry_info
    action: adopted
    target_data_source_id: ds_industry_info_obs_20260615
    target_object_id: dso_industry_info
    diff_json: {}
    decided_by: user_or_service_id
    decided_at: "2026-06-15T13:16:00+08:00"

capability_invocation_event:
  purpose: 调试/排障事件流，只存短摘要，不作为主查询来源
  retention: short_term_or_compacted
  fields:
    invocation_id: run_20260615_001
    level: info
    event_type: policy_matched
    message: directory object matched daily CSV policy
    payload_json:
      policy_id: ducha_daily_csv_object
    created_at: "2026-06-15T13:14:03+08:00"
```

采纳状态不得由推理中心猜测，必须由后续业务动作回写：`accepted_candidate` 只是可确认候选；只有 `capability_invocation_decision.action in (adopted, adopted_with_edit)` 且 `target_object_id` 指向正式 `DataSourceObject` 时，才计入 `adopted_count`。

MySQL 可承载 Phase 1 规模，但必须遵守容量边界：主表、item、decision 长期保存；event 按短保留或压缩汇总；样本文件全文、全量目录扫描结果、大模型原始 token 日志不进 MySQL，只保存路径、hash、摘要、字段样本和 artifact 引用。

## 8. 数据绑定

| 区域 | 合约来源 | 阶段 |
|------|---------|------|
| 能力目录 | `GET /api/cognitive/reasoning-center/capabilities` | Phase 1 |
| 能力详情 | `GET /api/cognitive/reasoning-center/capabilities/{id}` | Phase 1 |
| 当前运行态 | `GET /api/cognitive/reasoning-center/capabilities/{id}/runtime` | Phase 1 |
| 效果观测 | `GET /api/cognitive/reasoning-center/capabilities/{id}/metrics` | Phase 1 |
| 评测对比 | `GET /api/cognitive/reasoning-center/capabilities/{id}/benchmarks` | Phase 1 |
| 执行记录 | `GET /api/cognitive/reasoning-center/capabilities/{id}/invocations` | Phase 1 |
| 目录发现执行 | `POST /api/cognitive/datasources/discover-directory` | Phase 1 |
| 确认注册对象 | `POST /api/cognitive/datasources/{id}/objects/confirm` | Phase 1 |

## 9. 交互规则

### 9.1 能力目录

**Given** 用户进入推理中心  
**When** 页面加载完成  
**Then** 展示平台能力卡片，默认选中「数据接入推理」分类  
**And** 每张卡片展示当前运行态和最近执行摘要

### 9.2 能力详情

**Given** 用户点击「文件目录发现」能力  
**When** 进入详情页  
**Then** 默认展示「能力说明」Tab  
**And** 页面展示输入/输出契约、行业包规则和红线

### 9.3 运行态只读

**Given** 用户查看「当前运行态」  
**Then** 页面只展示执行策略、当前模型、fallback、配置来源和最近加载时间  
**And** 不显示模型切换按钮  
**And** 不允许编辑执行器绑定

### 9.4 目录发现结果

**Given** 用户在数据供给页触发「AI 扫描目录」  
**When** 能力执行完成  
**Then** 结果分为 Accepted / Rejected / Unsupported  
**And** 只有 Accepted 可以被勾选确认注册  
**And** Rejected 只展示拒绝原因，不允许强行注册

## 10. Red Lines

1. **推理中心不是配置中心** — 不提供模型切换、执行器编排、policy 编辑。
2. **平台能力不是业务能力** — 不放入业务版图的业务能力清单。
3. **能力规则跟随行业包** — UI 不允许用户自由配置目录规则。
4. **运行绑定只读展示** — 当前模型/执行器来自外部运行配置或运维命令。
5. **评测只读** — 不提供“采纳/切换为推荐模型”按钮。
6. **不合规目录不得注册** — Rejected 结果不可被用户强行确认。
7. **分区实例不是对象** — 每天/每月文件不注册为独立 DataSourceObject。
8. **候选必须人工确认** — Accepted candidate 不自动落正式对象。
9. **证据必须可追溯** — 每次 invocation 必须记录输入、规则命中、样本文件、拒绝原因。
10. **不伪造指标** — 无真实运行/评测数据时显示暂无，不用 mock 指标冒充生产观测。

## 11. UI Copy Translation

| Contract Term | UI Copy | 说明 |
|---------------|---------|------|
| `PlatformCapability` | 平台能力 | 推理中心展示的平台可复用推理/发现/解析能力，不是业务版图里的业务能力 |
| `CapabilityPolicy` | 行业包规则 | 行业包声明的目录结构、拒绝规则、支持格式；UI 只读 |
| `ExecutorBinding` | 当前运行态 | 当前执行策略、执行器、模型选择器、fallback 和配置来源；UI 只读 |
| `CapabilityInvocation` | 执行记录 | 某次能力调用的输入、输出、证据、确认结果 |
| `accepted_candidates[]` | Accepted · 可确认注册 | 符合规则的对象候选，可回到数据供给确认注册 |
| `rejected_entries[]` | Rejected · 不允许注册 | 违反规则或不可信，展示原因，不提供强制注册 |
| `unsupported_entries[]` | Unsupported · 后续能力 | 当前平台/行业包不支持，进入 Phase 2 或行业包扩展 |
| `raw_file_collection` | 原始附件集合 | 非结构化文件集合，Phase 2，不作为 Phase 1 字段表 |

## 12. State Matrix

| 区域 | Normal | Loading | Empty | Error |
|------|--------|---------|-------|-------|
| 能力目录 | 展示平台能力卡片 | 骨架卡片 | 暂无平台能力 | 能力目录加载失败 |
| 文件目录发现详情 | 输入/输出契约 + 运行态 + 指标 + 最近执行 | 骨架 | 暂无真实运行记录 | 能力详情加载失败 |
| 执行记录 | Accepted / Rejected / Unsupported 三栏 | 骨架 | 暂无执行记录 | 执行记录加载失败 |
| 评测对比 | 只读 benchmark 表 | 骨架 | 暂无评测数据 | 评测数据加载失败 |
| 数据供给嵌入面板 | 能力说明回链 + 本次执行记录回链 | 能力执行中 | 尚未扫描目录 | 扫描失败，回到数据供给展示错误 |

## 13. Web Tasks

- 重构 `inference-center.html` 对应页面为“平台能力运行观测台”，不要继续使用旧的“模型节点/技能节点切换后台”表达。
- 能力目录默认选中 `文件目录发现`，展示 category、phase、status、当前执行器、近 7 天调用、人工确认率。
- 能力详情展示五类信息：能力说明、输入契约、输出契约、当前运行态、执行记录。
- 文件目录发现执行记录必须分为 Accepted / Rejected / Unsupported；Rejected 不提供确认按钮。
- 在执行记录中展示 `path_expr`、`partition_rule`、sampled fields、reject reason、unsupported reason。
- 对 `Schema 自动解析`、`分区规则识别` 先保留能力位；没有真实数据时显示暂无，不伪造运行指标。
- 数据供给页的 `AI 扫描目录` 可展示“由推理中心提供”的嵌入式能力说明与回链，但确认注册仍属于数据供给流程。

## 14. Backend Tasks

- `GET /api/cognitive/reasoning-center/capabilities` — 返回平台能力目录，首批至少包含 `directory_discovery`。
- `GET /api/cognitive/reasoning-center/capabilities/{id}` — 返回能力说明、输入/输出契约、policy refs、red lines、evidence schema。
- `GET /api/cognitive/reasoning-center/capabilities/{id}/runtime` — 返回只读 `ExecutorBinding`，包括 strategy、executor、model_selector、fallback、config_source、loaded_at。
- `GET /api/cognitive/reasoning-center/capabilities/{id}/metrics` — 返回真实运行指标；无数据返回 empty state，不要返回伪造指标。
- `GET /api/cognitive/reasoning-center/capabilities/{id}/benchmarks` — 返回只读 benchmark；Phase 1 可为空。
- `GET /api/cognitive/reasoning-center/capabilities/{id}/invocations` — 返回执行记录，目录发现记录需包含 input、accepted/rejected/unsupported、evidence、adoption summary。
- 持久化 `CapabilityInvocation`、`CapabilityInvocationItem`、`CapabilityInvocationDecision`；采纳状态只能由确认注册成功后的 decision + `target_object_id` 判断。
- `CapabilityInvocationEvent` 仅保存短摘要或压缩后的排障事件；大证据以 artifact/ref/hash 形式关联，不把全量原始日志写入 MySQL。
- `POST /api/cognitive/datasources/discover-directory` — 仍由数据供给触发目录扫描；推理中心只观察和解释该能力。
- `POST /api/cognitive/datasources/confirm-directory-objects` — 仍由数据供给确认注册对象；推理中心不直接创建 `DataSourceObject`。

## 15. Acceptance

### 场景 1：推理中心默认展示文件目录发现

**Given** 用户进入推理中心  
**When** 页面加载完成  
**Then** 默认展示平台能力目录  
**And** 默认选中 `文件目录发现` 能力  
**And** 页面不出现模型切换、执行器编辑或 policy 编辑入口

### 场景 2：文件目录发现能力详情

**Given** 用户查看 `文件目录发现`  
**Then** 页面展示输入契约、输出契约、行业包规则、当前运行态和执行记录  
**And** 当前运行态明确为只读  
**And** 配置来源展示为 external runtime config 或等价只读来源

### 场景 3：目录解析结果分流

**Given** 数据供给触发 `AI 扫描目录`  
**When** 推理中心展示本次 invocation  
**Then** 结果必须分为 Accepted / Rejected / Unsupported  
**And** Accepted 可作为数据供给确认注册候选  
**And** Rejected 不允许强制注册  
**And** Unsupported 不进入 Phase 1 必需 UI

### 场景 4：文件目录对象边界

**Given** Accepted candidate 包含按日或按月文件  
**Then** 每天/月文件只能作为 partition instance 记录  
**And** 不得注册为独立 `DataSourceObject`  
**And** 一个 DataSource root 可以发现多个 `DataSourceObject` 候选

### 场景 5：采纳状态可追溯

**Given** Accepted candidate 被用户确认注册  
**When** 后端成功创建 `DataSourceObject`  
**Then** 写入 `CapabilityInvocationDecision`  
**And** `target_object_id` 指向正式对象  
**And** 推理中心按 decision 聚合 adopted/adopted_with_edit/adoption_failed，不自行猜测采纳状态

### 场景 6：无真实指标

**Given** 某平台能力尚无真实调用或评测数据  
**Then** 页面显示暂无真实运行记录或暂无评测数据  
**And** 不使用 mock 指标冒充生产观测
