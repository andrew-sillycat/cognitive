---
title: 共享推演 v0.4 发版、承载边界闭环与只读解释转交规格
status: Draft
version: v0.2
designed_at: 2026-12-23
last_updated: 2026-12-23
approved_at: null
parent: derivation-and-scenario.md
---

# 共享推演 v0.4 发版、承载边界闭环与只读解释转交规格

[业务结果的推导链与情景复算](derivation-and-scenario.md) · [只读基线与评测契约](overlay-eval-scenario-spec.md) · [情景推演交互设计](../业务探索/关系探索/04-情景推演交互设计.md) · [AI Skill 设计](../业务探索/关系探索/02-AI-Skill设计.md)

本规格限定在 `cognitive` 本仓内实施与验收，承接 `G0–G2`、`D0–D1` 与共享推演引擎落地后的收口建设，按 **S1（本仓清场与 `core/ontology` `v0.4.0` 就绪校验）→ S2（`backing_object` 承载边界证明与三阶段互保环拓扑差分）→ S3（只读解释 Skill `K05/K06` 与正式办理预检转交）** 三批顺序推进。明确**暂不启动**持久化事实图（`G3/G4`）与独立 CypherLite 计算区域（`G5`），历史归档与原条件复算（`D3`）后置至 S3 稳定后再评审；下游外部消费仓（如独立尽调应用）的版本升级与报告段落接入不在本仓执行范围。

**2026-12-23 本仓实施进展**：已在 `cognitive` 完成 **S1（`core/ontology` 独立 `GOWORK=off` 校验与本仓忽略边界核查）**、**S2.1（`BackingRelationBoundary` 承载关系画布与冻结快照边界证明）**、**S2.2（三阶段互保环检测与 `cycle_detection` 拓扑推导差分）**、**S3.1（`K05 解释规则命中` 与 `K06 核查关系依据` 五态只读技能）** 及 **S3.2（情景推演拟行动剥离假设转交场景视图实时预检）**，并通过隔离 Supabase、评测套件、前端生产构建与浏览器回归验证，同时经 `Pangu_505B_ultra`、`deepseek-v4-pro` 与 `glm-5.4` 交叉审视加固。

---

## 1. 批次总览与依赖顺序（本仓范围）

| 批次 | 目标与核心改动 | 前置条件 | 本仓放行门槛 |
|---|---|---|---|
| **S1** 本仓清场与 `core/ontology` `v0.4.0` 就绪 | 确认 `.gitignore` 排除本地二进制与构建缓存，保持 `core/ontology` 零跨层依赖，把 `S2.1` 的 `ontology/query` 承载边界查询一并纳入 `core/ontology` 待发版基线 | 现有 `G0–G2`、`D0–D1` 测试通过 | `core/ontology` 在 `GOWORK=off` 下 `go vet` 与 `go test` 全绿；`cognitive` 本仓 `make check`、`make eval`、`make web-check`、`make web-build` 全绿 |
| **S2** 推演承载边界与三阶段拓扑差分 | **S2.1** 补齐 `backing_object` 限定画布/冻结分支边界证明；**S2.2** 互保环纳入三阶段快照与 `DerivationStep` 自动差分 | S1 | 承载式缓释关系在完整画布可正常判定、越界缺边时精确停判；解保断环与押品贬值同屏三列差分，截断时严禁输出 `cycleCount: 0` |
| **S3** 只读查证 Skill 与正式提案转交 | **S3.1** 开放 `K05 解释规则命中` 与 `K06 核查关系依据` 只读确定性技能；**S3.2** 情景推演第三列拟行动按契约 `C2` 剥离假设冲击、转交 [场景视图预检与异人复核](../../../foundry/sceneview/action_commit.go) | S1、S2 | 助手与页面引用同一份服务端重算验证的 `DerivationRecord`，零写库、零原件全文外发；转交后必须按实时账本重跑 `validate` 并经人工确认才生成 `202` 待审提案 |

> **仓外边界说明**：共享模块 `core/ontology` 对外提供 `derivation`、`overlay`、`query` 与 `scenario` 稳定契约；外部业务应用仓自行按正式版本升级依赖并记录其报告段落消费推导记录，本仓不跨仓改动或耦合外部工程构建。

---

## 2. S1　本仓工作区清场固化与 `core/ontology` `v0.4.0` 就绪

### 2.1 当前工程状态

1. `cognitive` 的 `dev` 分支停在 `1bcec11a`（Batch 0 & 1A），而 `core/ontology/v0.1.0`（`037b85fa`）→ `v0.2.0`（`f3d42880`）→ `v0.3.0`（`93a37c7c`）发布在独立提交链上，工作区已落地 `Batch 1B`、`Batch 2`、`G0–G2`、`D0–D1`、[ontology/scenario](../../../ontology/scenario/run.go)、`S2.1–S2.2` 与 `S3.1–S3.2`。
2. `core/ontology/v0.3.0` 仅包含 [ontology/derivation](../../../ontology/derivation/record.go)，尚未包含 `ontology/scenario`（`run.go`、`compare.go`、`run_test.go`）及 `v0.3.0` 之后 `ontology/{operational,overlay,query,schema}` 的增量修订（含 `BackingRelationBoundary`）。

### 2.2 清场与发版校验约束

1. **严禁入库清单**：提交前必须确认 `.gitignore` 排除 `core/bin/cognitive-server`、各级 `.DS_Store`、`*.tsbuildinfo`、`core/ontology/store/cypherlite/native/*`（原生静态库与头文件继续由 `scripts/ensure-cypherlite.sh` 构建）、本地 SQLite/配置凭据与受限材料。
2. **层向与独立模块校验**：`core/ontology` 严禁导入任何 `dintal.io/harvest/*` 包。发版前必须在 `core/ontology` 下执行 `GOWORK=off go vet ./...` 与 `GOWORK=off go test -count=1 ./...`。
3. **合并 `S2.1` 底层边界函数后一次性打签 `core/ontology/v0.4.0`**：将第 3.1 节位于 [ontology/query/relations.go](../../../ontology/query/relations.go) 的承载关系边界查询一并合入 `core/ontology` 后再发布 `core/ontology/v0.4.0`，避免为单个查询函数连发补丁版。

---

## 3. S2　图推演承载边界闭环与三阶段互保环差分

### 3.1 S2.1 承载对象（`backing_object`）的画布与快照边界证明

#### 问题定位

[graph_view.go](../../../foundry/graphreasoning/graph_view.go) 的 `captureBoundary` 当前对 `r.Mapping.Mode == "backing_object"` 直接跳过，导致 `state.Boundary[kind]` 未登记该缓释关系；随后 [simulation.go](../../../foundry/graphreasoning/simulation.go) 的 `simulationScope` 因 `!checked` 一律将限定画布（`scopeNodeIds`）与冻结分支（`QueryBranch`）置为 `truncated = true` 并触发 [withholdSimulation](../../../foundry/graphreasoning/completeness.go)。一旦押品或担保关系采用对象承载建模，画布推演即无法给出确定判定。

#### 接口与实现契约

1. **查询层边界检测**：在 [ontology/query/relations.go](../../../ontology/query/relations.go) 新增 `BackingRelationBoundary`（与现有 `RelationBoundary` 并列，不引入 `foundry` 依赖）：

```go
type BackingBoundarySpec struct {
	BridgeEntity  string
	SourceLink    string
	TargetLink    string
	EntityTypes   []string
	SourceTypes   []string
	TargetTypes   []string
	ExcludeStates []string
}

func BackingRelationBoundary(
	ctx context.Context,
	db sqlutil.Executor,
	tenant string,
	spec BackingBoundarySpec,
	ids []string,
	at time.Time,
) ([]string, error)
```

2. **有效性谓词严格同源**：
   - 必须与 [backing_projection.go](../../../foundry/graphreasoning/backing_projection.go) 的 `loadBacking / scanBacking` 使用完全一致的资格条件：同租户、`b.lifecycle_state = 'active'`、承载对象在业务时点 `at` 未处于终止/排除状态且未过 `expires_at`、左右连接关系 `l (SourceLink)` 与 `r (TargetLink)` 均满足 `sqlutil.EligibleRelation(..., at)`、两端实体 `src` 与 `dst` 均 `lifecycle_state = 'active'` 且满足 `SourceTypes / TargetTypes` 约束。
   - **越界判定条件**：当存在符合上述有效条件的承载连接，使得 `((src.id = ANY(ids)) <> (dst.id = ANY(ids)))`（一端在选区 `ids` 内，另一端在选区 `ids` 外）时，返回选区内那一端锚点 ID 的去重升序切片；若选区内所有相关端点均无选区外有效承载合同，返回空切片 `[]string{}`（此时 `state.Boundary[kind]` 标记为已核验且无越界缺口）。
   - **零越权泄露**：SQL 只投影并去重已在 `ids` 内的锚点 ID，严禁把选区外对手方 ID、承载对象 ID 或合同金额读入内存或写入冻结快照。
3. **接入 `captureBoundary`**：在 [graph_view.go](../../../foundry/graphreasoning/graph_view.go) 中对 `backing_object` 模式的 `MitigationRelation` 调用 `BackingRelationBoundary` 并写入 `state.Boundary[kind]`。保留 [overlay.go](../../../ontology/overlay/overlay.go) 对缺少边界证明的旧快照及子选区裁剪的拒绝保护。
4. **必测反例**：
   - 完整覆盖 `FIN-A` 所有有效承载合同的画布：实时 `仅画布` 与 `FreezeGraphAt -> QueryBranch` 均返回 `evaluated` 及准确规则编号；
   - 画布剔除共担押品或画布外另有一份指向 `FIN-A` 的有效承载合同时：`state.Boundary[kind]` 含 `FIN-A`，三阶段均精确返回 `unevaluated`；
   - 画布外那份承载合同在 `as_of` 前已到期或已受控解除时：不触发越界阻断，画布内推演正常完成。

### 3.2 S2.2 三阶段互保环检测与 `DerivationStep` 对齐差分

#### 问题定位

[simulation.go](../../../foundry/graphreasoning/simulation.go) 当前仅在末尾计算 `report.CycleAmplified = finalScenario.cycleWithin(affected, cycleRelation)`，既未给出 `Baseline → Shocked → Remediated` 各阶段的环状态，也未生成推导步骤，无法在「解除一笔 3,000 万对外担保 + 厂房贬值 25%」组合情景中与抵押率同表输出阶段差分。

#### 接口与实现契约

1. **分阶段拓扑求值**：当 `cycleRelation != ""` 且 `!incomplete` 时，分别在 `base.View`、`shocked`、`finalScenario` 三个阶段的视图上，对同一受影响节点集合 `affected` 执行有向环检测（复用 `ontology/query/graphwalk.Cycles` 或同口径去重环枚举，同一有向环从不同成员出发只计 1 次，折叠承载边仅在最后一份有效合同退出后才断开）。
2. **阶段快照字段与截断保护**：
   - 在 `SimulationStageSnapshot` 增加 `CycleAmplified bool`（`json:"cycleAmplified"`）与 `CycleCount int`（`json:"cycleCount"`）；顶层 `SimulationReport.CycleAmplified` 取最终生效阶段的值以保持向后兼容。
   - 在 [completeness.go](../../../foundry/graphreasoning/completeness.go) 中，当 `State == unevaluated` 时，`SimulationStageSnapshot.MarshalJSON()` 继续省略 `cycleAmplified` 与 `cycleCount`，**严禁在依赖截断时输出 `cycleCount: 0` 或暗示“未检出互保环”**。
3. **推导步骤对齐键规范（防差分断配）**：
   - 在 [derivation.go](../../../foundry/graphreasoning/derivation.go) 的 `recordSimulation` 中，当 `cycleRelation != ""` 时为每阶段写入一条拓扑推导步骤：
     - `AlignmentKey`: `{Site: "topology", OperatorID: "cycle_detection", TargetID: scopeAnchorID, Item: cycleRelation}`。**注意**：`AlignmentKey.RelationIDs` 与 `ContractIDs` 必须留空，不得把本阶段存活成环边放进 `AlignmentKey`——因为排除担保后成环边集合本身会变化，若放入 `AlignmentKey` 会导致相邻阶段键不一致而使 [scenario/compare.go](../../../ontology/scenario/compare.go) 跳过配对。
     - 本阶段实际参与成环的边与承载合同应作为 `Inputs`（及 `EvidenceIDs`）记录在该步内；`Outputs` 固定输出 `cycle_amplified`（`boolean`）与 `cycle_count`（`integer`）。
   - 由此 `scenario.compare` 自动产出 `cycle_amplified: "true" -> "false"` 与 `cycle_count: "1" -> "0"` 的精确 `Change`，前端结果对照表直接统一渲染。

> **注（消费侧契约留存）**：[ontology/derivation](../../../ontology/derivation/record.go) 已预留 `AlignmentKey{Site: "report_slot", ...}` 等跨宿主消费记录能力，供外部报告宿主在各自仓库记录实际消费的核实事实版本；本仓不直接维护外部应用的报告模板代码。

---

## 4. S3　只读查证 Skill（`K05 / K06`）与试算拟行动转交正式办理

### 4.1 S3.1 只读查证 Skill：`K05` 与 `K06`

#### 总体安全边界

1. 在 [aip/copilot/graph.go](../../../aip/copilot/graph.go) 注册 `graph.explain_rule`（`K05 解释规则命中`）与 `graph.verify_link_basis`（`K06 核查关系依据`），治理模式固定为 `read_only`，不开放任何数据库写操作，也不开放由助手发起模拟的 `K08 / K09`。
2. **上下文与防伪造原则**：`GraphPage` 仅传递页面对象选择、分析模板、范围（`canvasOnly` + `canvas`）、阶段选择与服务端短期缓存的会话运行引用（或重算所需的确定性请求参数），**严禁接收客户端直接上传的 `DerivationRecord` JSON 作为可信依据**。服务端每次执行必须按当前会话身份重新鉴权并取得或复核推导记录；切案、撤权或模型版本变化后旧引用立即拒绝。
3. **情景推演态的技能门控微调**：进入情景推演时，继续暂停会改动画布范围的 `K01–K04`，但允许对当前推演结果调用只读解释技能 `K05` 与 `K06`。凡阶段为 `shocked` 或 `remediated` 的回答，结构化卡片与文本首行必须显式标记 **「试算假设阶段 · 未写入正式账本」**。
4. **无模型确定性降级与脱敏**：两个技能的核心解释均由服务端从 `DerivationRecord` 确定性组装；无大模型可用时，手选技能仍能直接返回完整数字、阈值差距与证据编号列表。送交大模型润色时仅传脱敏摘要、整数换算文本、缺失标记与引用 ID，严禁传原件全文。

#### `K05`（`graph.explain_rule` · 为什么标红？）输入输出契约

- **输入**：`targetId`（必填，缺省取画布单选对象；多选或重名先补问消歧）、可选 `ruleId`（缺省取该对象当前 `violation` 或发生阶段跳变的规则）、`stage`（`formal | baseline | shocked | remediated`）。
- **确定性核验与返回**：
  1. 定位目标对象在该阶段的规则 `DerivationStep`（`Site == "rule"`）及其上游聚合步（`Site == "rule.inputs"`，`distinct_neighbor_sum` / `max_rank`）与假设步（`Site == "assumption"` / `"action_preview"`）。
  2. 明确区分并展示：**原有风险**（`baseline` 已 `violation`）与 **本次假设新增风险**（`baseline` 为 `pass`、`shocked` 变为 `violation`）。
  3. 精确列出所有实际输入值、单位、算子/规则版本与阈值差额（例如 `-25.49%` 组精确输出：冲击后估值 `4,470.60 万元`、拟调敞口 `3,150.00 万元`、顺位 `1`、计算抵押率 `70.46%`、规则阈值 `70.00%`、超出 `0.46 个百分点（46 bps）`）。
  4. 若步骤状态为 `missing_input`、`short_circuited` 或 `unevaluated`（含 `DependencyIncomplete`），如实返回停止判定的具体缺失项或截断告警，严禁回退调用新版规则或算术公式代答。

#### `K06`（`graph.verify_link_basis` · 这笔担保算进去了吗？）输入输出契约

- **输入**：`edgeId` 或 `contractId`（必填；若用户点中 `backing_count > 1` 的折叠逻辑边且未指定合同，先返回该边下当前可见的承载合同清单供用户选择）、可选计算目标 `targetId`（授信节点或互保环锚点）及 `stage`。
- **五态确定性归类**：服务端在当前授权与 `as_of` 下核对关系/承载对象资格及目标步骤的 `AlignmentKey.{RelationIDs, ContractIDs}` 与 `Inputs`，严格输出以下五类结论之一及对应可见 `EvidenceIDs`：
  1. `included`：已计入本次计算或互保环，列出该笔有效金额、有效区间及原件引用定位（原件打开仍走页面独立鉴权）；
  2. `deduplicated`：同一主体存在多条连接，按对象级属性聚合规则只计一次主体属性，但本关系已保留在溯源关系集合中；
  3. `excluded_by_assumption`：仅在试算阶段出现，因本次情景显式排除了该边或该承载合同而未计入，并同时说明同对主体下其余平行合同是否仍在生效；
  4. `ineligible`：未计入，精确给出原因（`review_state` 未核准、在 `as_of` 已到期解除、尚未到生效时刻或一端主体非活跃）；
  5. `unverifiable_incomplete`：因扫描上限或画布边界截断，无法查证完整贡献，不作肯定或否定断言。

### 4.2 S3.2 情景推演拟行动转交 `Batch 1B` 正式办理预检（契约 `C2`）

#### 业务流程与四条安全红线

用户在 [GraphReasoningView.vue](../../../web/src/fde/views/GraphReasoningView.vue) 第三列查看已模拟的 `ActionProposal`（例如对 `FIN-A` 模拟 `confirm_collateral_ltv_margin`：敞口调至 `3,150 万元`、保证金比例调至 `37%`）后，可点击 **「转交正式办理预检」** 进入已发布场景视图工作台。必须严格遵守 [只读基线契约 C2](overlay-eval-scenario-spec.md#c2只转交动作提案正式写入必须可核验)：

1. **准入守卫**：仅当 `!response.dependencyIncomplete`、`proposal.sceneViewId != ""`、目标对象存在且动作在当前模型已发布时才启用转交按钮；纯假设冲击（如厂房估值下跌、临时排除担保）本身不是业务可执行 Action，永不提供“转正”入口。
2. **彻底剥离试算假设**：转交路由参数或草稿上下文仅携带 `{sceneViewId, recordId: proposal.targetId, actionId: proposal.actionId, suggestedParameters: proposal.suggestedParameters, sourceGraphId, sourceRevision}`。试算中的估值冲击（`-25%`）与关系排除假设在跨出推演页时立即丢弃，**严禁进入预检请求、待审提案或正式账本**。
3. **强制基于实时权威账本重跑 `validate`**：
   - 目标场景视图加载后，必须按当前经办人身份、机构与关联未封卷案卷 `caseId`，对**当前实时权威账本**调用 `/api/cognitive/scene-views/{viewId}/records/{recordId}/actions/{actionId}/validate?base=...&revision=...`；
   - 页面显著区分并提示：**「以下为基于当前实时账本事实的正式变更预检（不包含情景推演中的估值/解保假设）」**（例如一号厂房实时估值仍为 `6,000 万元` 时，预检展示敞口调整为 `3,150 万元` 后的实时抵押率为 `52.50%`），并校验全部实体、关系、案卷与规则的 `instance_rev` 及材料哈希（复用 [action_commit.go](../../../foundry/sceneview/action_commit.go) 的 `actionFacts` 签名）。
4. **严禁自动提交 `apply`**：转交只停在预检确认态；必须由经办人核对实时 `PlannedEdits` 后手动点击提交，凭 `5 分钟` 有效期的 `preflightToken` 与独立 `Idempotency-Key` 调用 `apply` 生成 `HTTP 202` 待复核提案，继续由异人复核人（`maker != checker`）审批落账。

---

## 5. 本仓分批验收命令与回归要求

### S1 验收

```sh
# 1. 独立验证 ontology 模块无跨层依赖且全量测试通过
cd /Users/andredw/workspace/cognitive/core/ontology && GOWORK=off go vet ./... && GOWORK=off go test -count=1 ./...

# 2. Cognitive 本仓布局、全量单测集成、评测门禁与前端生产构建
cd /Users/andredw/workspace/cognitive && make check && make eval && make web-check && make web-build

# 3. 关系探索与情景推演浏览器端到端回归
cd /Users/andredw/workspace/cognitive/core && node scripts/verify-graph-reasoning.mjs --scenario-precision && node scripts/verify-graph-reasoning.mjs
```

### S2 验收

- **S2.1 承载关系画布边界**：在 [backing_projection_test.go](../../../foundry/graphreasoning/backing_projection_test.go) 验证承载式缓释关系的「完整画布通过 / 画布外存在有效承载合同停判 / 画布外承载合同已到期解除正常通过」三组隔离库对照测试（同时覆盖实时 `ScopeNodeIDs` 与冻结快照 `FreezeGraphAt -> QueryBranch`）。
- **S2.2 三阶段互保环差分**：在 [graph_reasoning_test.go](../../../cmd/cognitive/graph_reasoning_test.go) 与 [verify-graph-reasoning.mjs](../../../scripts/verify-graph-reasoning.mjs) 验证「排除一笔 3,000 万对外担保 + 一号厂房贬值 25%」端到端用例，断言 `Stages[0..2]` 的 `cycleAmplified / cycleCount` 及 `Stages[1].Changes` 中同时出现 `cycle_amplified: true -> false` 与抵押率 `7500 -> 10000`；另断言截断时 JSON 不输出 `cycleCount: 0`。

### S3 验收

- **S3.1 `K05 / K06` 只读查证**：在 `core/cmd/cognitive/graph_skills_test.go` 覆盖：
  - `K05` 对 `-2500 bps`（70.00% 通过）与 `-2549 bps`（70.46% 超限 46 bps）及缺输入 `missing_input` 的确定性解释、无模型手选降级、伪造客户端推导载荷拒绝、撤权拒绝；
  - `K06` 对 `included / deduplicated / excluded_by_assumption / ineligible（待审或已过期） / unverifiable_incomplete` 五态判定，以及多份平行承载合同未指定时的消歧提示；
  - 执行前后核对实体、关系、提案、行动日志与外发队列零新增写入。
- **S3.2 拟行动转交正式预检**：在 `core/cmd/cognitive/batch1b_test.go` 与浏览器验收脚本中验证：从 `-25%` 冲击推演第三列转交 `confirm_collateral_ltv_margin`（`3,150 万元 / 37%`）至场景视图后，`validate` 读取实时 `6,000 万元` 估值算出实时 `52.50%` 预检差分，未点提交前 `action_proposal` 零新增；经办提交 `202`、异人复核通过后仅 `FIN-A` 更新，一号厂房 `ASSET-A` 估值仍为 `6,000 万元` 且修订号不变。
