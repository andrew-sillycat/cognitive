## §06 数据供给 Skill 运行时 (Data Supply Skill Runtime)

> §06 是 Harvest 面向数据供给 Skill 的运行时编排层。它不生产 Skill，也不定义 datasource 与本体如何绑定；它只负责调度已发布的 Skill、把 Skill 与具体 datasource instance 绑定成一次运行、注入运行上下文、保存原始证据、管理增量状态、记录运行追溯，并把标准候选交给 §07 事实入库域裁决。
>
> **核心边界**：Skill / Capability Pack 负责“从哪里取、怎么处理、如何映射本体候选”；§06 负责“什么时候跑、用哪个 datasource instance 跑、怎么存证、如何追溯、如何交接”。事实裁决见 [§07 业务事实入库架构](07-fact-ingestion.md)，OAG 消费与投影见 [§08 OAG 可信业务事实消费图层](08-oag-consumption.md)。

---

### 6.1 模块定位

§06 位于应用编排层与运行时基础设施层之间，不是本体领域层、不是 Skill 构建层、也不是事实裁决层。

```text
DataDemand / GapSignal / Schedule / Manual Trigger
        │
        ▼
§06 Data Supply Skill Runtime
  - select published DataSupplySkill
  - inject runtime context
  - run skill via DinTalClaw Runtime
  - persist RawItem / RawEvidence
  - manage cursor / etag / content_hash
  - emit EntityCandidate / RelationCandidate
        │
        ▼
§07 Fact Ingestion
  - Candidate Ledger
  - TrustGate / Identity / Conflict
  - Review Queue
  - Registry / RelationInstance / FactProvenance
```

一句话定位：

> **§06 = 调度器 + 证据保险箱 + Skill 执行入口 + 候选标准化出口。**

边界补充：

> **Skill 负责 datasource 与 ontology 的语义绑定；§06 负责 SkillRun 与 datasource instance 的运行态绑定。**

§06 不理解数据字段语义，不设计 selector / json_path / ontology mapping，也不决定候选如何合并成业务事实。它只把已发布 Skill、具体 datasource instance、secret ref、cursor 和 trigger 组合成可执行的 CollectionTask / SupplyRun。

### 6.2 与 DinTalClaw Skill 调度的关系

§06 不是 DinTalClaw 之外的第二套 Skill Runtime，而是运行在 DinTalClaw Skill 体系之上的数据供给领域 Controller / Operator。

```text
DinTalClaw Runtime
  ├── Generic Skill Runner
  ├── Generic Scheduler
  ├── Tool Registry / Memory / LLM Router
  │
  └── §06 Data Supply Runtime
        - uses Generic Skill Runner
        - adds data-supply invariants
        - persists Raw Evidence
        - hands candidates to §07
```

一句话区分：

> **DinTalClaw 解决“如何运行 Skill”；§06 解决“如何把 DataSupplySkill 运行成可追溯、可增量、可审核、可交接的事实供给链路”。**

| 维度 | DinTalClaw 通用 Skill 调度 | §06 Data Supply Runtime |
|------|----------------------------|--------------------------|
| 调度对象 | 任意 Skill：聊天、工具、分析、生成 | 只调度已发布的 `DataSupplySkill` |
| 状态管理 | 无状态或通用 memory | `cursor` / `etag` / `content_hash` 等增量采集状态 |
| 执行后动作 | 返回结果给调用方 | 先存证 RawItem，再交接候选到 §07 |
| 契约校验 | 通用输入 / 输出 schema | DataSupplySkill 的 evidence、candidate、provenance contract |
| 失败处理 | 通用 retry / fallback | 保留已采 RawItem、不推进 cursor、不丢证据 |
| 观测关注点 | latency / token / cost | 来源健康、产出率、候选质量、增量进度 |
| 下游交接 | 无固定下游 | 必须交接到 §07 Fact Ingestion |

实现关系：

| §06 自己负责 | 委托 DinTalClaw 负责 |
|--------------|----------------------|
| 触发决策、CollectionTask / SupplyRun 管理 | Skill 实际执行 |
| manifest / capability / contract 检查 | LLM / Tool / Browser / Parser 能力调用 |
| cursor / etag / content_hash 管理 | Credential runtime 注入真实凭据 |
| RawItem / RawEvidenceRef 持久化 | 通用运行 trace、token、cost 观测 |
| candidate / evidence / provenance contract 校验 | 通用 retry / timeout 能力 |
| `provenance_context` 组装 | Skill 沙箱 / runner 生命周期 |
| §07 durable handoff 与 cursor 推进 | |

没有 §06，DinTalClaw 也能执行 DataSupplySkill，但只能得到一次运行结果；§06 负责把这次运行纳入数据供给域的不变式：先存证、再交接、可回放、可追溯、可审核、可增量。

#### 6.2.1 Phase 1 最小落地：不改 DinTalClaw Core

Phase 1 不要求改造 DinTalClaw 内核，也不新增 typed SkillRunner 接口。§06 以 Sidecar Agent 方式调用现有 DinTalClaw CLI / HTTP Runtime，并用文件协议承接结构化输入输出。

```text
§06 Supply Runtime
  -> create run workspace
  -> write request.json
  -> call DinTalClaw CLI / HTTP non-interactive run
  -> wait for result.json
  -> validate result contract
  -> persist Raw Evidence
  -> assemble provenance_context
  -> handoff to §07
  -> advance cursor after durable ack
```

每次 `SupplyRun` 使用独立工作目录：

```text
runs/{run_id}/
├── request.json       # §06 写入的 SkillRunContext
├── result.json        # DataSupplySkill 必须写出的结构化结果
├── stdout.log         # DinTalClaw 执行日志
├── stderr.log
└── artifacts/         # Skill 产出的原始证据与解析产物
```

`request.json` 只包含运行上下文和引用：

```json
{
  "run_id": "sr_123",
  "skill_id": "auto_retail.samr_recall_collect",
  "skill_version": "1.2.0",
  "datasource_instance_ref": "samr-recall-prod",
  "secret_refs": ["secret://samr-recall-prod"],
  "cursor": {"type": "datetime", "value": "2026-05-20T00:00:00Z"},
  "ontology_binding": {
    "model_pack": "auto-retail",
    "ontology_version": "1.3.0",
    "entity_targets": ["VehicleRecall"],
    "relation_targets": ["VehicleTrimHasRecall"]
  },
  "output_contract": {
    "must_write_result_json": true,
    "evidence_required_for_each_candidate": true
  }
}
```

`result.json` 是 §06 唯一信任的 Skill 输出；DinTalClaw 的聊天回复只作为执行日志。

```json
{
  "run_id": "sr_123",
  "status": "succeeded",
  "raw_items": [
    {
      "raw_item_id": "raw_001",
      "media_type": "html",
      "original_uri": "https://...",
      "artifact_path": "artifacts/raw_001.html",
      "content_hash": "sha256:..."
    }
  ],
  "entity_candidates": [
    {
      "candidate_id": "cand_001",
      "entity_type": "VehicleRecall",
      "props": {"title": "某车型召回公告", "reason": "制动系统隐患"},
      "confidence": 0.87,
      "raw_item_id": "raw_001",
      "evidence_refs": [
        {
          "field_path": "props.reason",
          "raw_item_id": "raw_001",
          "evidence_location": {
            "media_type": "html",
            "css_selector": "#content .reason",
            "text_span": [120, 180]
          }
        }
      ]
    }
  ],
  "relation_candidates": [],
  "next_cursor": {"type": "datetime", "value": "2026-05-27T00:00:00Z"},
  "trace": {
    "model_id": "claude-opus-4-7",
    "prompt_hash": "sha256:...",
    "input_hash": "sha256:...",
    "output_hash": "sha256:..."
  }
}
```

Phase 1 的硬规则：

- §06 只信 `result.json`，不从自然语言回复中解析候选。
- `result.json` 必须通过 §06 contract validator；不通过则标记 `contract_violation`。
- 真实凭据不能进入 `request.json`、`result.json`、manifest 或 prompt，只能通过 secret ref 和运行环境注入。
- DinTalClaw 写出的 `artifacts/` 只是临时产物；最终 Raw Evidence 由 §06 持久化到 OBS / S3 / MinIO 并生成 `object_uri`。
- cursor 只能在 Raw Evidence 持久化、候选校验通过、§07 durable ack 后推进。
- 后续如果 DinTalClaw 增加 typed SkillRunner，替换 Sidecar 调用层即可，§06 的领域不变式和接口不变。

#### 6.2.2 与 DinTalClaw Runtime 的端到端执行步骤

```text
Trigger
  -> §06 creates SupplyRun
  -> §06 loads DataSupplySkill manifest
  -> §06 prechecks capability / datasource instance / cursor / contract
  -> §06 writes request.json
  -> §06 calls DinTalClaw Sidecar
  -> DinTalClaw executes Skill and writes result.json + artifacts
  -> §06 validates result.json
  -> §06 persists Raw Evidence
  -> §06 normalizes candidates
  -> §06 assembles provenance_context
  -> §06 hands off to §07
  -> §07 durably stores candidate
  -> §06 advances cursor
  -> §06 finalizes run trace
```

| 步骤 | 阶段 | §06 做什么 | DinTalClaw Runtime 做什么 | 输出 / 状态 |
|------|------|------------|---------------------------|-------------|
| 1 | 触发进入 | 接收 cron / gap / webhook / manual trigger，选择可运行的 `CollectionTask` | 不参与 | `CollectionTask` selected |
| 2 | 任务锁定 | 创建 `SupplyRun`，生成 `run_id`，标记 `pending` / `running` | 不参与 | `SupplyRun` |
| 3 | 加载 Skill | 从 Skill Registry 读取已发布 `DataSupplySkill` manifest | 不参与 | `SkillManifest` |
| 4 | 运行前检查 | 检查 Skill status、version、required capabilities、datasource instance、secret ref、cursor state、output contract | 可提供 capability / runtime 信息 | precheck passed / failed |
| 5 | 构造上下文 | 组装 `SkillRunContext`，写入 `runs/{run_id}/request.json` | 不参与 | `request.json` |
| 6 | 凭据准备 | 只传 `secret_ref`，准备运行环境或 credential injection 配置 | 执行时读取被注入的 env / credential runtime | secret 不进入 request / manifest / prompt |
| 7 | 启动执行 | 调用 DinTalClaw CLI / HTTP Sidecar，传入 run workspace 与非交互执行 prompt | 接收非交互任务 | DinTalClaw run started |
| 8 | Skill 执行 | 不处理数据内容，只等待结果并收集日志 | 调用 LLM / tools / browser / parser / HTTP fetch 等能力执行 Skill | `artifacts/`、stdout/stderr、runtrace |
| 9 | 结构化输出 | 等待 `result.json`，不信自然语言回复 | 按 Skill contract 写出 `result.json` | `SkillRunResult` |
| 10 | 结果接管 | 读取 `result.json`、`artifacts/`、stdout/stderr、trace ref | 不参与 | captured run output |
| 11 | 合同校验 | 校验 `run_id`、`skill_id` / `skill_version`、raw_items、candidate schema、evidence_refs、禁止字段、next_cursor | 不参与 | passed / `contract_violation` |
| 12 | Raw Evidence 持久化 | 把 `artifacts/` 中原始证据写入 OBS / S3 / MinIO，生成 `object_uri`、`content_hash` | 不参与 | `RawItem` / `RawEvidenceRef` |
| 13 | 候选标准化 | 将 Skill 输出候选标准化为 `EntityCandidate` / `RelationCandidate` | 不参与 | normalized candidates |
| 14 | 溯源上下文组装 | 组装 `provenance_context.origin` / `derivation`，绑定 raw_item、evidence_location、skill_version、run_id | 不参与 | candidate + `provenance_context` |
| 15 | 交接 §07 | 构造 `PutEntityRequest` / `PutRelationRequest` 或 batch handoff | 不参与 | handoff request |
| 16 | durable ack | 等待 §07 Candidate Ledger 持久化回执 | 不参与 | `handoff_id` / durable receipt |
| 17 | 推进增量状态 | 收到 durable ack 后推进 cursor / etag / last_seen | 不参与 | updated `CursorState` |
| 18 | 收尾追溯 | 写 `SupplyRunTrace` / `SkillRunTrace`，记录 raw_item_ids、candidate_ids、handoff_id、错误摘要 | 提供 runtrace / audit ref | succeeded / partial / failed |
| 19 | 异常处理 | 对 DinTalClaw 超时、result 缺失、contract violation、§07 ack 失败：保留证据、不推进 cursor、标记 failed / partial | 提供执行错误与日志 | retryable failed run |

阶段性职责汇总：

| 阶段 | 负责模块 | 说明 |
|------|----------|------|
| 前置编排 | §06 | 选任务、建 run、检查 Skill、构造上下文、准备 request |
| 中段执行 | DinTalClaw Runtime | 运行 Skill、调用工具 / 模型 / 浏览器 / 解析器、产出 `artifacts` / `result.json` |
| 后置接管 | §06 | 校验合同、存 Raw Evidence、组装溯源、交接 §07、推进 cursor |
| 事实裁决 | §07 | Candidate Ledger、TrustGate、Review、FactProvenance、Registry 写入 |

### 6.3 模块边界

#### 6.3.1 该做什么

| 职责 | 说明 | 主要对象 |
|------|------|----------|
| 接收供给触发 | 接收定时、Gap、Webhook、人工触发，生成可执行供给任务 | `DataDemand`、`CollectionTask`、`SupplyRun` |
| 选择已发布 Skill | 从 Skill Registry 加载已审核发布的 DataSupplySkill manifest | `skill_id`、`skill_version`、`SkillManifest` |
| 绑定运行实例 | 将已发布 Skill 与具体 datasource instance、secret ref、cursor、trigger 绑定成一次运行 | `CollectionTask`、`SkillRunContext` |
| 注入运行上下文 | 注入 datasource instance、ontology binding、cursor、secret ref、run_id、租户上下文 | `SkillRunContext` |
| 执行 Skill | 通过 DinTalClaw Runtime / Skill Runner 调用 Skill | `SkillRun`、`SkillRunResult` |
| 接管运行产物 | 读取 `result.json` 与 `artifacts/`，把临时产物转成平台 Raw Evidence | `RawItem`、`RawEvidenceRef` |
| 保存原始证据 | 保存原始 URL、文件、HTML、JSON、PDF、音视频转写等证据锚点 | `RawItem`、`RawEvidenceRef` |
| 管理增量状态 | 维护 cursor、etag、last_seen、content_hash，避免重复处理 | `CursorState`、`IncrementalState` |
| 契约与能力检查 | 检查 Skill manifest、required capabilities、candidate/evidence/provenance contract，运行后校验 `result.json` | `SkillManifest`、`output_contract`、`SkillRunResult` |
| 记录运行追溯 | 记录 run、skill version、ontology version、datasource、raw_item、candidate 关联 | `SupplyRunTrace`、`SkillRunTrace` |
| 组装溯源上下文 | 将 RawItem、EvidenceRef、SkillRunTrace 组装成候选级 `provenance_context` | `origin`、`derivation` |
| 交接 §07 | 构造 `PutEntityRequest` / `PutRelationRequest`，进入事实裁决链路 | `FactIngestionRequest` |
| 健康观测 | 统一记录成功率、产出率、延迟、失败原因和来源健康 | OpenTelemetry、agentops、traces |

#### 6.3.2 不做什么

| 不做 | 原因 | 应由谁做 |
|------|------|----------|
| 不生成 Skill | Skill 生产、测试、审核、发布是能力治理问题，不是运行时问题 | Skill Factory / Skill Governance |
| 不定义 datasource 与本体绑定 | 绑定关系应在 Skill manifest / Capability Pack 中声明并审核 | DataSupplySkill / Skill Registry |
| 不实现媒体处理逻辑 | 视频、音频、PDF、HTML、API JSON 的处理差异属于能力包内部 | Media Skill / DataSupplySkill |
| 不做网页爬取框架 | 爬取、浏览器、代理、反爬不是 Harvest 领域职责 | DinTalClaw Skill / 外部合法工具 |
| 不决定 `quality_state` | `verified` / `unverified` / `conflicted` / `rejected` 是事实裁决 | §07 TrustGate / Review |
| 不做最终 identity merge | 候选可带 identity hints，但不能合并成业务事实 | §07 Identity Resolution |
| 不写 Registry / RelationInstance | §06 只能交候选，不能绕过 Registry interface | §07 Fact Ingestion |
| 不写 RAG / Graph / Search / Warehouse | 这些是消费投影，不是供给运行时主链路 | §08 Projection Jobs |
| 不持有 LLM / embedding SDK | 模型能力由 DinTalClaw Runtime 注入和观测 | DinTalClaw Runtime |
| 不保存真实凭据 | 凭据不能进入 manifest、消息对象或模型包 | Secret Store / Credential Runtime |

---

#### 6.3.3 语义绑定与运行态绑定

§06 不做 datasource 与 ontology 的语义绑定，但它必须管理运行态绑定，否则无法调度具体数据源实例。

| 绑定类型 | 含义 | 归属 |
|----------|------|------|
| 语义绑定 | datasource schema、媒体处理逻辑、ontology target、字段映射、candidate 生成规则 | DataSupplySkill Manifest / Capability Pack |
| 运行态绑定 | `skill_id`、`skill_version`、`datasource_instance_id`、`secret_ref`、`cursor`、`trigger`、`run_id` | §06 CollectionTask / SupplyRun |

`CollectionTask` 示例：

```yaml
kind: CollectionTask
task_id: samr-recall-daily
skill_id: auto_retail.samr_recall_collect
skill_version: 1.2.0
datasource_instance_id: samr-recall-prod
secret_ref: secret://samr-recall-prod
trigger:
  type: cron
  schedule: "0 2 * * *"
cursor_policy:
  type: datetime
  state_ref: cursor/samr-recall-prod
enabled: true
```

三类对象的边界：

| 对象 | 回答的问题 | 主要归属 |
|------|------------|----------|
| `DataSupplySkill` | 会处理什么数据源类型，产出什么本体候选 | Skill Registry / Governance |
| `CollectionTask` | 什么时候用哪个 datasource instance 跑哪个 Skill | §06 |
| `SupplyRun` | 这一次实际跑了什么，产出什么，交给了谁 | §06 |

---

### 6.4 DataSupplySkill 范式

DataSupplySkill 是数据供给能力的产品化单元。它可以由人工编写、工具生成或半自动生成，但必须经过测试、审核和发布后，§06 才能执行。

```text
DataSupplySkill
├── Manifest              # 元信息、版本、owner、状态
├── Datasource Binding    # 已绑定的数据源声明，不含真实凭据
├── Ontology Binding      # 已绑定的 entity/relation/property target
├── Runtime Contract      # 输入参数、runner、能力依赖、超时
├── Media Contract        # 输入媒介、证据产物、溯源粒度
├── Evidence Contract     # RawItem / evidence_ref 产出要求
├── Candidate Contract    # EntityCandidate / RelationCandidate 输出格式
├── Provenance Contract   # run_id、skill_version、ontology_version 等追溯字段
├── Test Contract         # 样例输入、期望候选、回放样本
└── Governance            # draft / approved / deprecated / revoked
```

Skill manifest 示例：

```yaml
kind: DataSupplySkill
name: auto_retail.samr_recall_collect
version: 1.2.0
status: approved
owner: data-platform

datasource_binding:
  datasource_id: samr-recall
  type: gov_portal
  auth:
    mode: none

ontology_binding:
  model_pack: auto-retail
  ontology_version: 1.3.0
  entity_targets:
    - VehicleRecall
  relation_targets:
    - VehicleTrimHasRecall

runtime_contract:
  runner: dintalclaw-skill
  required_capabilities:
    - http.fetch
    - html.parse
    - llm.extract.optional
  timeout_seconds: 120
  retry_policy: standard_io_retry

input_contract:
  parameters:
    - name: since
      type: datetime
      required: false
    - name: cursor
      type: string
      required: false

media_contract:
  input_media:
    - type: html
      source: external_url
      preserve_original_url: true
      snapshot_required: true
  evidence_outputs:
    - kind: raw_html
    - kind: normalized_text
  provenance_granularity:
    - url
    - css_selector
    - text_span

candidate_contract:
  entities:
    - entity_type: VehicleRecall
      required_fields: [title, recall_date, affected_count, reason]
  relations:
    - relation_type: VehicleTrimHasRecall
  evidence_required_for_each_candidate: true

provenance_contract:
  required_fields:
    - skill_name
    - skill_version
    - datasource_id
    - ontology_version
    - run_id
    - raw_item_id
    - content_hash

test_contract:
  replay_samples:
    - raw_item_fixture: samples/samr_recall_001.html
      expected_candidates: samples/samr_recall_001.expected.json
```

约束：

- manifest 可以声明 `auth.mode` 和 `secret_ref`，但不能包含 API token、Cookie、账号密码。
- `ontology_binding` 是 Skill 发布时的目标绑定；§06 运行时只加载并记录，不重新设计映射规则。
- Skill 输出必须满足 `candidate_contract`，否则 §06 标记本次 `SkillRun` 失败，不进入 §07。
- Skill 版本升级不会自动覆盖已 pin 的任务；回放必须记录新旧版本差异。

---

### 6.5 媒介处理归属

不同数据形态的处理逻辑归 Skill / Capability Pack；§06 只统一存证、追溯和交接。

| 数据类型 | 处理逻辑归属 | §06 统一保存什么 | §07 接收什么 | §08 可能生成什么投影 |
|---|---|---|---|---|
| 视频 | Video Skill | 原始 URL、下载对象、关键帧、转写文本、时间戳 | 从视频中抽取的实体/关系候选 + evidence_ref | RAG chunk、媒体索引、Search |
| 音频 | Audio Skill | 音频 URI、对象存储引用、转写文本、时间段 | 转写内容抽出的候选事实 | RAG / Search |
| HTML / 文本网页 | Web/Text Skill | raw HTML、normalized text、URL、selector、content_hash | 文本抽取候选 | RAG / Search |
| PDF / 文档 | Document Skill / MinerU | 原文件、解析文本、页码、坐标、表格结构 | 文档抽取候选 | RAG chunk、Search |
| API JSON | API Skill | endpoint、response hash、raw JSON、json_path | 结构化候选 | BI / Search，通常不进 RAG |
| Excel / 表格 | Table Skill | 原文件、sheet、row、column、cell range | 表格字段候选 | BI / Warehouse |
| 人工输入 | Manual Input Skill / UI | 输入记录、操作者、时间、附件 | 人工候选或修正请求 | 通常不直接投影，先走 §07 |

原则：

> **Skill 处理媒介，§06 保存证据，§07 裁决事实，§08 生成消费投影。**

所有影响事实的数据都需要溯源；是否进入 RAG / Graph / BI 是 §08 的投影策略，不是 §06 或 Skill 的决定。

---

### 6.6 核心对象

#### 6.6.1 SupplyRun

一次供给任务的顶层运行记录。

| 字段 | 含义 |
|------|------|
| `run_id` | 本次运行 ID |
| `tenant_id` | 租户 |
| `trigger_type` | cron / gap / webhook / manual |
| `skill_id` | 执行的 DataSupplySkill |
| `skill_version` | 实际执行版本 |
| `datasource_id` | 数据源 ID |
| `ontology_version` | 绑定本体版本 |
| `status` | pending / running / succeeded / failed / partial |
| `started_at` / `finished_at` | 运行时间 |
| `raw_item_count` | 产出 RawItem 数 |
| `candidate_count` | 产出候选数 |
| `error_summary` | 失败摘要 |

#### 6.6.2 SkillRunContext

§06 注入给 Skill Runner 的运行上下文。

```text
SkillRunContext = {
  run_id,
  tenant_id,
  skill_id,
  skill_version,
  datasource_id,
  datasource_instance_ref,
  datasource_config_ref,
  secret_refs,
  ontology_binding,
  cursor,
  freshness_window,
  trace_context,
  output_contract
}
```

约束：

- `datasource_id` 来自 Skill manifest 的逻辑数据源声明；`datasource_instance_ref` 指向本次运行使用的具体数据源实例。
- `secret_refs` 只包含引用，不包含真实密钥值。
- `ontology_binding` 来自 Skill manifest，只包含目标本体与字段契约；§06 不允许 Skill 在运行时修改本体定义。
- `cursor` / `freshness_window` 由 §06 根据 CollectionTask 和 CursorState 注入。
- `output_contract` 用于校验 Skill 输出，不用于事实裁决。

#### 6.6.3 RawItem / RawEvidenceRef

RawItem 是可回放的原始证据外壳，不是业务事实。

| 字段 | 含义 |
|------|------|
| `raw_item_id` | 原始证据 ID |
| `run_id` | 来源 SupplyRun |
| `skill_id` / `skill_version` | 生成它的 Skill |
| `datasource_id` | 数据源 |
| `media_type` | html / json / pdf / video / audio / excel / manual |
| `original_uri` | 原始来源链接或业务 URI |
| `object_uri` | 对象存储地址 |
| `content_hash` | 内容 hash |
| `captured_at` | 捕获时间 |
| `parser_outputs` | 转写、解析文本、页码/时间戳等派生产物引用 |
| `evidence_refs` | 可绑定到候选字段的证据锚点 |

#### 6.6.4 EntityCandidate / RelationCandidate

Candidate 是候选事实，不是事实。

| 对象 | 必带字段 | 禁止包含 |
|------|----------|----------|
| `EntityCandidate` | `candidate_id`、`entity_type`、`props`、`confidence`、`identity_hints`、`evidence_refs`、`run_id`、`raw_item_id` | `quality_state`、最终 `entity_id`、审核结论 |
| `RelationCandidate` | `candidate_id`、`relation_type`、`from_ref`、`to_ref`、`props`、`confidence`、`evidence_refs`、`run_id`、`raw_item_id` | `quality_state`、最终 `relation_instance_id`、审核结论 |

---

### 6.7 运行流程

```mermaid
sequenceDiagram
    participant T as Trigger<br/>Schedule / Gap / Webhook / Manual
    participant SR as §06 Supply Runtime
    participant SKR as Skill Registry
    participant DCR as DinTalClaw Skill Runner
    participant RAW as Raw Evidence Store
    participant F as §07 Fact Ingestion
    participant OBS as Observability

    T->>SR: Create CollectionTask / SupplyRun
    SR->>SKR: Load DataSupplySkill manifest
    SKR-->>SR: manifest + contracts
    SR->>SR: Build SkillRunContext<br/>cursor / datasource instance / ontology binding / secret refs
    SR->>DCR: Execute skill(context)
    DCR-->>SR: Raw outputs + candidates + traces
    SR->>RAW: Persist RawItem / RawEvidenceRef
    RAW-->>SR: raw_item_id / object_uri / content_hash
    SR->>SR: Validate candidate contract<br/>attach evidence_refs
    SR->>F: PutEntityRequest / PutRelationRequest
    SR->>OBS: Emit spans / metrics / run trace
    F-->>SR: accepted / queued / rejected receipt
    SR->>SR: Update cursor only after durable handoff
```

关键规则：

- Raw Evidence 必须先持久化，再交接候选。
- cursor 只能在 RawItem 与候选交接成功后推进。
- Skill 失败不删除已保存 RawItem；可用于重试和回放。
- §06 只接收 §07 的交接回执，不解释 `quality_state`。

---

### 6.8 与周边模块的集成关系

```mermaid
graph LR
    Trigger[Schedule / Gap / Webhook / Manual] --> Runtime[§06 Supply Runtime]
    Registry[Skill Registry<br/>DataSupplySkill Manifest] --> Runtime
    Runtime --> Runner[DinTalClaw Skill Runner]
    Runner --> Runtime

    Runtime --> Raw[(Raw Evidence Store<br/>OBS / S3 / MinIO)]
    Runtime -->|PutEntityRequest / PutRelationRequest| Fact[§07 Fact Ingestion]

    Fact --> Ledger[(Candidate Ledger)]
    Fact --> Reg[(Registry / RelationInstance / FactProvenance)]
    Fact --> Review[Review Queue]

    Reg --> Projection[§08 Projection Jobs<br/>RAG / Search / Graph / Warehouse]
    Raw --> Projection

    Runtime -. traces .-> Observe[agentops / traces]
```

| 周边模块 | §06 输入 | §06 输出 | 边界 |
|----------|----------|----------|------|
| Skill Registry | 已发布 Skill manifest、版本、契约 | 无写回 | §06 不生产 Skill，只读已发布能力 |
| DinTalClaw Runtime | Skill Runner、LLM/Browser/Parser 能力、Credential 注入 | SkillRunResult、trace | §06 不持有 LLM / browser / parser SDK |
| Secret Store | secret ref | runtime 注入后的执行能力 | 消息对象与 manifest 不保存真实凭据 |
| Raw Evidence Store | Raw content、parser output、metadata | object_uri、content_hash | 证据源，不是事实源 |
| §07 Fact Ingestion | Put 请求、候选、证据引用 | handoff receipt | §07 才能决定 identity、conflict、quality_state |
| §08 Projection | 无直接输入 | 通过 Raw / Registry 被读取 | §06 不决定 RAG / Graph / BI 投影 |
| agentops / traces | run span、skill trace、错误、产出率 | 观测报告 | 观测不参与事实裁决 |

---

### 6.9 增量、幂等与阻塞控制

| 问题 | §06 机制 | 边界 |
|------|----------|------|
| 重复采集 | `content_hash`、`source_key`、`etag`、`cursor` | 只避免重复 RawItem，不做实体合并 |
| 大批量数据 | RawItem 与 Candidate 先持久化，异步交给 §07 | 不等待人工审核 |
| Skill 超时 | run 状态标记 failed / partial，保留已完成 RawItem | 不自动改事实 |
| 下游 §07 积压 | queue / backpressure / 暂停 cursor 推进 | 不丢弃已存证数据 |
| 来源异常 | source health 降级、暂停调度、告警 | 不修改 source trust 或 quality_state |
| 回放 | 用 RawItem + Skill version + ontology version 重跑 | 新结果作为新候选进入 §07，不自动覆盖事实 |

人工审核积压不会阻塞 §06。§06 的完成条件是：Raw Evidence 已保存，候选已持久交接到 §07。后续是否审核、何时生效、是否进入投影由 §07 / §08 决定。

---

### 6.10 运行追溯模型

§06 维护数据运行追溯的前半段：

```text
SupplyRun
  -> SkillRun
  -> RawItem / RawEvidenceRef
  -> EntityCandidate / RelationCandidate
  -> PutEntityRequest / PutRelationRequest
```

§07 接续后半段：

```text
PutEntityRequest / PutRelationRequest
  -> Candidate Ledger
  -> TrustGate / ReviewDecision
  -> Entity / RelationInstance
  -> FactProvenance
```

SkillRunTrace 最小字段：

| 字段 | 含义 |
|------|------|
| `run_id` | 本次供给运行 |
| `skill_id` / `skill_version` | 实际执行能力版本 |
| `datasource_id` | 数据源 |
| `ontology_version` | 本体绑定版本 |
| `input_hash` / `output_hash` | 可回放校验 |
| `raw_item_ids` | 产出的原始证据 |
| `candidate_ids` | 产出的候选 |
| `model_id` / `prompt_hash` | LLM 类 Skill 需要记录 |
| `duration_ms` | 执行耗时 |
| `error_code` / `error_message` | 失败信息 |

约束：

- trace 记录 hash、版本、引用和摘要，不保存完整密钥或大段原文。
- LLM 类 Skill 必须记录 `model_id` 和 `prompt_hash`，但 prompt 原文按安全策略存放。
- Skill trace append-only；回放产生新的 run，不覆盖旧 run。

---

### 6.11 对溯源链的贡献

§06 不裁决事实，也不把溯源直接写到 Entity / RelationInstance / Property 上。它只为 §07 提供候选级 `provenance_context`：说明候选“从哪来、怎么来的、由哪次运行产生”。§07 在候选被 TrustGate / Review 接受后，才把这些上下文固化成最终 `FactProvenance`。

```text
§06 Supply Runtime
  -> RawItem / EvidenceRef
  -> EntityCandidate / RelationCandidate
  -> provenance_context
        │
        ▼
§07 Fact Ingestion
  -> Candidate Ledger
  -> TrustGate / ReviewDecision
  -> Entity / RelationInstance / Property
  -> FactProvenance
        │
        ▼
§11 Tracing / Provenance
  -> 查询、审核、回放和解释
```

对应本体 Provenance Meta-Schema，§06 主要贡献 `origin` 与 `derivation`，不写 `mutations`。

```yaml
provenance_context:
  origin:
    source_id: datasource_id
    raw_item_id: raw_item_id
    oss_path: object_uri
    evidence_location:
      media_type: html | json | pdf | video | audio | excel | manual
      anchor: selector | json_path | page_bbox | timestamp_range | cell_ref
    collected_at: captured_at

  derivation:
    pipeline: data_supply_skill
    extractor_version: skill_id@skill_version
    ontology_version: ontology_version
    model_id: model_id
    prompt_hash: prompt_hash
    confidence: confidence
    trace_id: run_id
    input_hash: input_hash
    output_hash: output_hash
```

字段映射：

| §06 字段 | Ontology Provenance 字段 | 说明 |
|----------|--------------------------|------|
| `datasource_id` | `origin.source_id` | 来源系统 / 数据源 |
| `raw_item_id` | `origin.raw_item_id` | 原始证据 |
| `object_uri` | `origin.oss_path` | OBS / S3 / MinIO 对象地址 |
| `evidence_anchor` | `origin.evidence_location` | 字段级证据定位 |
| `captured_at` | `origin.collected_at` | 采集时间 |
| `skill_id` / `skill_version` | `derivation.pipeline` / `derivation.extractor_version` | 产生候选的 Skill 版本 |
| `ontology_version` | `derivation.ontology_version` | Skill 绑定的本体版本 |
| `model_id` | `derivation.model_id` | LLM 类 Skill 使用的模型 |
| `prompt_hash` | `derivation.prompt_hash` | Prompt 版本 |
| `confidence` | `derivation.confidence` | 抽取置信度 |
| `run_id` / `handoff_id` | `derivation.trace_id` / handoff context | 串联运行与交接链路 |
| `input_hash` / `output_hash` | `derivation.input_hash` / `derivation.output_hash` | 回放与一致性校验 |
| `candidate_id` | Candidate Ledger / handoff context | 候选处理链路 ID，不是最终事实 ID |
| `candidate_field_path` | §07 字段级 `property_name` / relation field | 候选字段到最终事实字段的映射由 §07 固化 |

不同媒介的 `evidence_location` 示例：

| 媒介 | evidence_location anchor | 示例 |
|------|--------------------------|------|
| HTML | `url + css_selector + text_span` | `https://...`, `#price`, chars 10-18 |
| JSON API | `endpoint + json_path + response_hash` | `/recalls`, `$.items[0].reason` |
| PDF | `object_uri + page + bbox + text_span` | page 3, bbox `[10,20,300,80]` |
| 视频 | `original_uri + transcript_segment + timestamp_range` | `00:03:20-00:03:45` |
| 音频 | `object_uri + transcript_segment + timestamp_range` | `segment_12`, `12.4s-18.9s` |
| Excel | `object_uri + sheet + row + column` | `Sheet1!B12` |
| 人工输入 | `actor + input_record_id + field_path` | `reviewer_01`, `manual_123.price` |

约束：

- §06 只提供“证据从哪来、如何处理、候选如何产生”的 `provenance_context`，不写最终 `FactProvenance`。
- §06 不写 `mutations`；人工修正、审核通过、驳回、覆盖旧值属于 §07 / Review。
- §06 的 trace 不保存真实凭据、Cookie、API token 或完整密钥上下文。
- 大段原文、文件、图片、音视频必须放 Raw Evidence Store；trace 只保存引用、hash 和锚点。
- 如果 Candidate 缺少 `evidence_ref` 或字段级 anchor，§06 应标记 contract violation，默认不交给 §07 自动入库。
- §07 写 FactProvenance 时必须保留 §06 的 `origin`、`derivation`、`raw_item_id`、`evidence_location` 和 `trace_id`，否则事实无法回放。

### 6.12 技术栈

Phase 1 技术栈保持薄运行时：

| 能力 | 选型 | 说明 |
|------|------|------|
| API / Tool 入口 | Go HTTP + DinTalClaw Tool | 手动触发、调度配置、Gap 触发入口 |
| 调度 | cron / lightweight queue | Phase 1 不引入复杂 workflow engine |
| Skill 执行 | DinTalClaw Runtime / Skill Runner | §06 调用 Skill，不内置采集处理逻辑 |
| 状态存储 | MySQL | `supply_run`、`skill_run`、`cursor_state`、`raw_item_index` |
| Raw Evidence | OBS / S3 / MinIO | 保存原始证据和解析产物 |
| 幂等去重 | content_hash / source_key / etag | 供给侧去重，不做业务身份合并 |
| 观测 | OpenTelemetry + agentops / traces | skill run、raw evidence、handoff trace |
| Secret 注入 | Secret Store / DinTalClaw credential runtime | 凭据不进 manifest、消息对象或模型包 |

不进入 §06 技术栈：

| 不需要 | 原因 |
|--------|------|
| 独立 Connector Framework | 连接 datasource 的能力属于 Skill / Capability Pack |
| LLM SDK / embedding SDK | 由 DinTalClaw Runtime 和投影层负责 |
| RAGFlow client | §06 不写 RAG，RAG 通过 §08 / dintal-km 投影 |
| Graph DB client | §06 不写图，Graph 是 §08 投影 |
| ClickHouse writer | §06 不写数仓，BI 是 §08 投影 |
| Validator / Indexer | 事实校验与写入属于 §07 |
| 本体 DSL 解释器 | §06 只消费 Skill manifest 和输出契约 |

---

### 6.13 Phase 1 范围与升级条件

Phase 1 做：

- 读取已发布 DataSupplySkill manifest。
- 支持 cron / manual / gap 三类触发。
- 调用 DinTalClaw Skill Runner。
- 保存 RawItem / RawEvidenceRef。
- 维护 cursor / etag / content_hash。
- 校验候选输出契约。
- 构造 `PutEntityRequest` / `PutRelationRequest` 交给 §07。
- 记录 SupplyRun / SkillRun / RawItem / Candidate 的追溯链。

Phase 1 不做：

- Skill Factory。
- 可视化 Skill 编排器。
- 多租户 Skill 市场。
- 复杂 workflow DAG。
- 媒体处理算法。
- RAG / Graph / Warehouse 投影。

升级触发条件：

| 触发 | 升级方向 |
|------|----------|
| Skill 数量快速增长、人工维护困难 | 建设 Skill Factory / Capability Builder |
| Skill 发布质量不稳定 | 引入 Skill Governance、自动回放测试、审批流 |
| 单次运行 RawItem 超过百万级 | 引入分片 SupplyRun、批量 handoff、流式队列 |
| §07 长期积压 | 增加 Candidate Ledger 分区、TrustGate 批处理、Review 优先级 |
| 多媒体处理成为主路径 | 建设专门 Media Skill Pack 和转写/解析服务池 |
| 投影需求变多 | 在 §08 建 ProjectionPolicy 和 Projection Rebuild |

---

### 6.14 验收标准

- 文档明确区分 Skill 生产层、§06 运行层、§07 事实裁决层、§08 投影消费层。
- 文档明确区分 datasource / ontology 的语义绑定与 datasource instance 的运行态绑定。
- §06 不再承担 datasource + ontology 绑定设计，只消费已发布 Skill manifest。
- §06 的 `provenance_context` 能映射到 ontology provenance 的 `origin` / `derivation`。
- 最终 `FactProvenance` 由 §07 写入，§06 只提供候选级溯源上下文。
- §06 不决定 `quality_state`，不做最终 identity merge，不写 Registry / RAG / Graph / Warehouse。
- RawItem 能独立回放，且包含 `run_id`、`skill_version`、`datasource_id`、`ontology_version`、`content_hash`。
- Candidate 必须携带 evidence_ref，但不得携带审核结论。
- 大批量采集不等待人工审核；审核阻塞事实生效，不阻塞供给存证。
- 凭据只以 secret ref 传递，不进入 manifest、消息对象或模型包。
- 所有图表使用 Mermaid / Markdown 可渲染格式。
