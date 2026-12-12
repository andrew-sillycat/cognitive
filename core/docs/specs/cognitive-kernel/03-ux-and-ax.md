# 03 · Cognitive 双面交互规格书：Agent AX 与独立轻量 Web 治理台 UX

> **SDD 阶段**：Stage 3 / 4（Agent 体验与人类治理交互基线 · v1.2 已合入三轨状态、版本 CAS 信封、时空查询协议与双时态/围栏治理视图）  
> **状态**：Baseline Locked  
> **上游依据**：[`01-requirements.md`](01-requirements.md) · [`02-architecture.md`](02-architecture.md)

---

## 1. 设计总纲：主操作者是 Agent，终审担责者是人类

在 AI-Native 认知底座中，传统 SaaS“人在表单里录入一切”的交互假设已失效。本系统严格切分为两套互补交互面：

1. **Agent UX（AX · 智能体体验面）**：面向构建/飞轮 Agent 与业务岗位 Agent。通过 **MCP Tools + CLI + Typed JSON 中间态** 提供低 Token 损耗、零三元组裸露、可自愈报错提示与诚实截断标记的机器交互协议。
2. **Human UX（`cognitive-console` · 独立轻量 Web 治理台）**：与 `fde-workbench` 独立部署的轻量单页控制台，专供人类架构师、风控终审人与内审员完成 **目录检视、类 GitHub PR 语义评审与沙箱账单签批、拦截与飞轮缺口巡检、封存验真及 1 秒停 AI 应急熔断**——明确禁止做逐字段手填的传统本体 CRUD 表单。

---

## 2. Agent UX（AX）规格：面向智能体的协议人机工学

### 2.1 AX 四条硬设计准则

1. **纯 Typed JSON 业务对象信封（`ObjectEnvelope` · 屏蔽内部三元组与物理库包装）**
   - Agent 与 `fde-workbench` 调 `oag:query` 或 `context:assemble` 拿到的永远是遵循 `@cognitive/protocol` 的标准富属性对象与关联路径 JSON（内聚 **双轴 `version`、三轨 `state`、RFC 7946 `GeoJSON + H3` 时空特征**），绝不返回底层 `fact_assertions` 三元组碎片、`PostGIS` 二进制 `WKB` 或 `Apache AGE` 原始 `agtype` 文本：
     ```json
     {
       "entity_type": "Enterprise",
       "entity_id": "ent_9527",
       "version": {
         "instance_rev": 12,
         "last_tx_seq": 88412,
         "schema_digest": "jcs-sha256:4f8c...",
         "governed_release_ref": "overlay-bank-dd-v1@1.0.0"
       },
       "state": {
         "business_state": "ONBOARDED",
         "state_entered_at": "2026-10-01T09:00:00Z",
         "dwell_duration_hours": 1632.5,
         "epistemic_state": "ADOPTED",
         "supply_state": "ACTIVE"
       },
       "features": {
         "office_location": {
           "type": "geo_point",
           "geojson": { "type": "Point", "coordinates": [121.5015, 31.2397] },
           "h3_r9": "89309a52c67ffff",
           "valid_from": "2026-03-01T00:00:00Z",
           "valid_to": null
         }
       }
     }
     ```
2. **可自愈的结构化错误回执（Actionable Error Envelope）**
   - 任何 `403 / 409 / 422` 响应（含原件字面失配、并发 `instance_rev` 乐观锁冲突、非法业务状态跃迁或供给特征过期）必须包含 `error_code`、`offending_path`、`observed_evidence` 与 `recovery_hint`，让 Agent 能在下一轮精准刷新或修正而非盲目重试：
     ```json
     {
       "error_code": "LITERAL_VALUE_MISMATCH",
       "offending_path": "proposals[0].object_value",
       "submitted_value": "125000000",
       "observed_evidence": { "doc_id": "fin-2025", "page": 14, "matched_cell": "营业收入：11,850.00 万元" },
       "recovery_hint": "原件第 14 页字面值为 118500000（注意单位换算），请核对报表期间与金额后重新调用 facts:propose，或改标缺口。"
     }
     ```
     ```json
     {
       "error_code": "CONFLICT_STALE_REVISION",
       "offending_path": "expected_instance_rev",
       "submitted_value": 11,
       "observed_evidence": { "subject_ref": "CreditCase:case_102", "current_instance_rev": 12, "changed_fields": ["business_state", "credit_report"] },
       "recovery_hint": "目标对象已被并发提交推进至 instance_rev=12，请先调用 query_oag 或 assemble_case_context 读取最新状态后再决定是否重新提交。"
     }
     ```
     ```json
     {
       "error_code": "STATE_TRANSITION_DENIED",
       "offending_path": "event",
       "submitted_value": "SUBMIT_FINAL_UNDERWRITING",
       "observed_evidence": { "current_business_state": "DUE_DILIGENCE", "expired_features": ["pbc_credit_report"], "failed_guards": ["LOGIC-DD-FRESHNESS-01"] },
       "recovery_hint": "当前状态 DUE_DILIGENCE 不满足跃迁至 UNDERWRITING 的前置门禁：特征 pbc_credit_report 供给态为 EXPIRED（超 30 天有效期），请先发起补件刷新后再触发迁移事件。"
     }
     ```
3. **能力枚举诚实收窄与截断强提示（Honest Schema & `partial` Flag）**
   - MCP 动态生成的岗位工具 Schema 中，**自动剔除**未绑定供给源（`executable: false`）的关系类型与超出当前岗位 `ViewSpec` 的属性名，不给模型展示“看见却调不通”的诱饵选项；
   - 凡触发 `max_hops`、`fan_out` 或 `limit` 截断的图查询与窗口聚合，响应顶层置 `"partial": true` 并附 `"partial_warning": "窗口上限 100 条已截断，禁止将本聚合值作为全量精确指标写入正式结论"`。
4. **人类专属权限的“物理不可见”**
   - MCP `tools/list` 永远不向任何 Agent 暴露 `releases` 签发、`channels:activate`、`facts:adopt`（真人采信）与 `ai-circuit` 开关；当 `actions:guard` 因残留 `AI_DRAFT_PENDING` 返回 `deny` 时，`recovery_hint` 明确指示 Agent 挂起任务并请求人类责任人审阅采信清单。

### 2.2 核心 Agent 交互流规格

#### 流 A：构建与飞轮结晶 Agent（Builder / Flywheel AX）
```mermaid
sequenceDiagram
  participant BA as 构建/飞轮 Agent
  participant MCP as cognitive-kernel (MCP/CLI)
  participant CON as cognitive-console (人类终审人)

  BA->>MCP: 1. inspect_capability_gaps / get_release_catalog (JSON)
  MCP-->>BA: 返回高频人工改稿/退回缺口聚类 + 当前母包/Overlay 构件摘要
  BA->>MCP: 2. propose_semantic_commit (提交新增属性 / 语义门限 / CEL 结晶公式 JSON)
  BA->>MCP: 3. run_compile_gate (静态闭包、Shape一致性、CEL AST 类型与写传染检查)
  MCP-->>BA: 返回结构化违规项（若有）→ BA 自愈修正并重新提交 commit
  BA->>MCP: 4. run_sandbox_replay (指定 20 套尽调快照卷对比 base vs candidate)
  MCP-->>BA: 返回 JSON 回测账单（一致率、门限翻转案件列表、负例拦截率 100%）
  Note over BA,CON: Semantic PR 就绪，等待具名人类终审
  CON->>MCP: 5. 人类终审人核看 Diff + 爆炸半径 + 回测账单，实名签批 Release & CAS 切流
```

#### 流 B：岗位与感知 Agent（Role / Perception AX · 端云双模同构）
1. **步骤启动（`assemble_case_context`）**：一次调用拿回受控预算（默认 ≤ 4KB JSON）的本案三要素：`adopted_facts_summary`（已采信核心事实）、`missing_slots`（如对公尽调 27 个材料槽中尚未齐备的 3 项）、`applicable_logics`（当前阶段需满足的门限摘要）。
2. **材料感知入图（`propose_facts`）**：提交 JSON 候选观测数组（每项必填 `evidence_anchors: [{doc_sha256, page, locator, literal_quote}]`）；通过硬核验后同事务写入三元组账本并投射进 `Apache AGE` 的 `case:<id>` 草稿图空间，返回新 `assertion_id` 列表。
3. **图谱穿透、双时态切片与空间邻近探查（`query_oag` · 端云协议同构）**：
   - 常规查询传结构化 JSON（`get_object / traverse / penetration_compute / cycle_detect`），可直接附带**端云统一时空过滤器**：
     - `temporal_filter: { "as_of_valid_time": "...", "as_of_recorded_at": "..." }`（平台映射双时态切片，端侧映射 `CypherLite` `AT TIME`）；
     - `spatial_filter: { "feature": "office_location", "op": "within_distance", "center": [121.5015, 31.2397], "meters": 100 }` 或 `"within_polygon"`（平台执行 `Apache AGE ⋈ PostGIS ST_DWithin/ST_Contains`，端侧执行 `H3` 网格邻域 + 球面精算）；
   - 复杂拓扑模式传受控 `openCypher Core`（在浅 Copy 平台 `Apache AGE` 的 `global ∪ case:<id>` 图空间执行；在深 Copy 离线模式下，同一查询模板直接在端侧 `CypherLite` 本地 `.cyl` 图上执行）。
4. **状态跃迁、算子求值与门禁预检（`transition_state` → `evaluate_logic` → `guard_action`）**：
   - 推进业务阶段必须显式调用 `transition_state`（必传 `expected_instance_rev` 与触发 `event`，严禁把 `business_state` 当普通属性调 `propose_facts` 覆盖）；
   - 定稿前调 `guard_action`，若返回 `pending_draft_count > 0`、`supply_state == "EXPIRED"` 或 `missing_evidence_slots` 非空，Agent 按返回的具体待核条目列表生成结构化人工复核请求。

---

## 3. Human UX 规格：独立轻量 Web 治理台（`cognitive-console`）

### 3.1 全局导航壳与视觉秩序

- **产品形态**：独立轻量单页 Web 应用（不嵌入 `fde-workbench` iframe，可独立部署于企业治理域名或由 `cognitive-kernel --serve-console` 静态托管）。
- **视觉基调**：高信息密度、低装饰噪点的专业工程与金融审计台风格（浅色高对比纸感底色，等宽字体呈现哈希/Decimal 数值/CEL 表达式，语义四色严格保留给权责与门禁状态，不用无意义渐变装饰）。
- **顶栏固定结构（Global Header）**：
  ```text
  [Cognitive Console]   ① 知识包与图谱  |  ② 语义 PR 评审 (待审 2)  |  ③ 拦截与飞轮  |  ④ 事项与封存验真      [环境: prod-bank] [🟢 AI 推理正常 ▾] [工号: 终审人]
  ```
- **【1 秒停用 AI 应急熔断开关】交互契约**：
  - 点击顶栏右上角 `[🟢 AI 推理正常]` 弹出确认抽屉，实时显示当前激活包的影响预估（例：*“熔断后：37 项已结晶确定性财务与图穿透算子保持自动直通；6 项未结晶 `reasoning` 语义门限将自动转为人工岗位卡复核”*）；
  - 输入熔断原因并确认后调用 `POST /v1/system/ai-circuit`，顶栏在 1 秒内切换为醒目的琥珀色通栏提示条 `[🟠 AI 推理已熔断 · 纯确定性算子 + 人工复核模式运行中]`，直至管理员显式恢复。

---

### 3.2 四个一级视图交互规格（严禁滑向传统表单 CRUD）

#### 视图 1：知识包与属性图总览（Pack & Graph Catalog）
- **核心目标**：回答“企业底座现在有哪些知识包版本、属性图长什么样、事理结晶到了什么程度、下游哪些岗位员工在引用它”。
- **三栏布局**：
  1. **左栏（包与版本谱系树）**：展示行业母包（如 `corporate-credit-dd-v1`）及其派生的客户 Overlay（如 `overlays/bank-dd-v1`），标注当前各生产/测试 `Channel` 指向的 `ReleaseRef` 与 `root_digest` 短哈希。
  2. **中栏上区（事理结晶光谱条 Crystallization Meter）**：直观显示当前 Release 中事理的演进比例（例：`Deterministic 结晶态 37 条 [78%]` · `Hybrid 混合态 4 条 [9%]` · `Reasoning 智能基线 6 条 [13%]`），点击任一分段过滤下方事理清单。
  3. **中栏主区（属性图 Schema 与样例拓扑画布）**：渲染当前包在 `Apache AGE` 中的实体节点类型与有向关系边；节点卡片上直接标注属性来历分布（`declared / sourced / derived / stateful / none缺口`），未绑定供给源的边以虚线标识。
  4. **右栏（下游岗位 View 与 `@cognitive/protocol` 引用矩阵）**：列出所有消费该底座的 `ViewSpec`（如 `fde-workbench` 编译的“对公客户经理初审 View”、“风险平行尽调 View”），标明交付模式（`浅 Copy 在线通道` vs `深 Copy .cogslice.json + CypherLite`）、绑定的 `@cognitive/protocol` 协议版本、当前锁定 `ReleaseRef` 及是否存在版本落后。

#### 视图 2：语义 PR 评审台（Semantic PR & Sandbox Review —— 人类改动准入唯一主战场）
- **核心目标**：像审阅 GitHub Pull Request 一样审阅 Builder/Flywheel Agent（或架构师通过 CLI）提交的本体变更与算子结晶提案。
- **三区联动评审布局**：
  1. **左区（构件级变更树）**：按 `[新增]`、`[修改]`、`[结晶演进 reasoning → CEL]`、`[废弃]` 列出发生哈希变化的构件（未变构件利用 Merkle 树自动折叠隐藏）。
  2. **中区（结构化语义 Diff + AST 爆炸半径）**：
     - **结构化语义对照**：左右对比变更前后的业务语义字段（如 `Intent`、负向约束 `Prohibitions`、新结晶的 `CEL + Decimal` 公式、阈值变化），而非杂乱的全文件行号 Diff；
     - **爆炸半径面板（Impact Radius）**：基于 `semantic_blobs.dep_refs` 反向展开受影响的派生指标、受控动作门禁，以及**下游正在浅 Copy 引用的岗位 View 清单**（若删改了某活跃浅 Copy View 依赖的字段，直接红框锁定“破坏性变更，需先升级下游 View 或新建大版本通道”）。
  3. **右区（编译门禁与沙箱样本卷回测账单 Scorecard）**：
     - `compile-gate` 静态证明状态（闭包检查、Shape/一致性、写能力传染检查、`openCypher Core` 兼容性全绿徽标）；
     - **沙箱回测对比表**（如 `20 套脱敏授信尽调基准卷`）：展示 `确定性指标一致率`、`门限裁决翻转单据（点击即展开具体哪笔案件由 allow 变为 deny 及触发条款）`、`假页码/越权负例 100% 拦截证明`。
- **签批与切流操作栏**：
  - 校验当前会话必须为具名 `PrincipalHuman`；
  - 操作按钮：`[驳回并附修改意见退回 Agent]` · `[实名签批发布不可变 Release]` · `[原子切流至 Channel（CAS）]` · `[1 秒回滚通道至上一版本]`。

#### 视图 3：门禁拦截与飞轮缺口巡检台（Guard & Flywheel Inspector）
- **核心目标**：把运行态暴露的幻觉拦截与人工纠偏转化为下一轮知识包进化的燃料。
- **上下双区结构**：
  1. **上区（实时硬拦截审计流）**：展示 `audit_events` 中的高价值拦截记录（假页码 `LOCATOR_PAGE_NOT_FOUND`、数值失配 `LITERAL_VALUE_MISMATCH`、跨案未读 `SOURCE_NOT_IN_READ_CLOSURE`、含未核草稿强提 `GUARD_DENIED_PENDING_DRAFT`）。点开任一条，左侧显示 Agent 提交的 JSON 断言，右侧高亮显示原件对应页解析切片，证据一目了然。
  2. **下区（知识飞轮缺口聚类卡 `CapabilityGap`）**：自动统计“人类责任人在 `facts:adopt` 时高频大幅改写的字段”与“审查岗在 `cards:return` 时高频退回补证的原因”，归因分类为 `OntologyGap / RuleThresholdGap / CrystallizationCandidate`，提供 **`[复制/派发飞轮任务上下文给 Builder Agent]`** 一键入口。

#### 视图 4：事项权责账本、时空态势与封存验真台（Case Ledger, Spatiotemporal Graph & Seal Verifier）
- **核心目标**：面向风控复核与内审抽检，穿透查看单笔事项的三轨状态、四态权责链条、双时态历史演进、空间共现风险与离线封存真伪。
- **双栏 + 时空控制条 + 独立验真抽屉**：
  1. **左栏（三轨状态头、岗位权责卡与四态事实台账）**：
     - 顶部卡片清晰分列对象**三轨状态与实例修订号**（例：`instance_rev: #12` · 业务阶段 `[DUE_DILIGENCE · 已停留 8.2 天 ⚠️ 超阈值]` · 认知轨 `[待核草稿 2 项]` · 供给鲜度 `[人行征信 EXPIRED ❌]`），一眼区分主体长期状态与本笔事项流转状态；
     - 按事项下的岗位卡（如客户经理调查卡、风险审查卡）展示断言列表，强制挂载四色权责徽标：
       - `[公式算定 FORMULA]`（蓝，可点开看 CEL 公式与输入快照）
       - `[AI草稿·待核 PENDING]`（琥珀色，阻断定稿放行）
       - `[人工已采信 ADOPTED · 工号/时间]`（绿，可展开查看 **AI 初稿 → 真人采信修改 Diff** 与原件页码定位）
       - `[人工手写 AUTHORED]`（深灰蓝）及 `[退回补证缺口]`（红，绑定具体待补材料槽）。
  2. **右栏（`Apache AGE` `global ∪ case` 叠加关系子图 + 双时态滑块 + 空间围栏微视口）**：
     - **关系图模式**：以实线渲染全行已采信正式边（`global`），以高亮虚线渲染本案新感知的待核草稿边（`case:<id>`），直观标出穿透控制链比例与检测到的互保闭环；
     - **双时态时间轴控制条（Bitemporal Scrubber）**：支持切换 `当前最新` 或回拨 `业务有效时点（Valid Time）` / `历史认知时点（Recorded Time / tx_seq）`，重现终审签批当刻系统所见图景；
     - **空间邻近与围栏叠加层（GeoJSON Spatial Overlay）**：当检出空间风险信号（如 `100m` 同楼宇隐性关联企业共址、押品越出监管多边形围栏）时，可一键切换/分屏渲染标准 `GeoJSON` 空间落位卡片与距离标注。
  3. **封存验真器（Seal Verifier 抽屉）**：支持对已办结事项直接点 `[导出 .seal.json]`，或**拖入任意外部 `.seal.json` 文件**在浏览器/服务端执行三步独立核验（① `Ed25519` 签名、防回滚头与锁定 `instance_rev` 核验 → ② 零待核草稿与原件哈希闭合核验 → ③ 全部结晶指标重算逐项对账表），展示口径与离线 CLI `bin/cognitive-verify` 完全一致。
