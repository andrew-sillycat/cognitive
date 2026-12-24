---
title: 关系时空下线、对象承载折叠投影与业务评测规格
status: Draft
version: v0.1
designed_at: 2026-12-20
last_updated: 2026-12-20
approved_at: null
parent: overlay-eval-scenario-spec.md
---

# 关系时空下线、对象承载折叠投影与业务评测规格

[只读基线、情景推演与业务评测契约](overlay-eval-scenario-spec.md) · [事实账本与图同步](action-log-and-graph-sync.md) · [工程架构](engineering-architecture.md) · [对公授信尽调领域草案](../../../../solutions/domains/credit-due-diligence/README.md)

## 1. 设计目标与工程基线衔接

本规格在 `dev` 已落地的 Batch 0 / 1A（`1bcec11a`：`core/ontology/changeset`、`core/ontology/overlay`、`core/foundry/graphreasoning/overlay.go`）以及正在实施的 Batch 1B（`action_schema_migration`、`action_watermark`、`instance_rev` 行级修订触发器、`Coordinator.AcceptAction`）之上，定义三项待编码能力：

1. **关系受控时空下线（Temporal Relation Offlining）**：解决 Batch 1B 初版仅支持 `ProposalTargetEntity`、尚未开放关系解除（如担保解除、退股、卸任、出表）的缺口，确保下线后**当期自动排除、历史基准日（`as_of`）精准回放、上下线双端五锚点证据可查**。
2. **对象承载关系（`mode: "backing_object"`）运行态贯通**：在不废弃现有二元带属性关系（`RelationDef.Properties` + `IdentityProps`）的前提下，打通多方单据关系（如连接担保人、被担保人、债权银行、主融资、反担保押品的【担保业务】）的**多态端点校验**与**图查询/360° 实时折叠投影**。
3. **Batch 2 确定性业务评测引擎（`core/aip/eval` + `core/cmd/cog-eval`）**：基于同一只读基线与分支/事务能力，对预演分支、正式事务提交（含关系下线、双案隔离、异人复核）和模型工具轨迹执行分组硬断言。

---

## 2. 关系的两种承载模式与「时空上下线」铁律

### 2.1 不拆毁存量二元边，按第一性分工

| 模式 | 适用场景（授信尽调 12 类关系划分） | 属性与连接物理存储位置 |
|---|---|---|
| **模式 A：带时空信封的二元有向边**<br>(`entity_relation` + `Properties` + `IdentityProps`) | 仅涉及两个端点、无需向外连接第 3 方的二元事实：`equity_ownership`（股权出资）、`governance_role`（治理任职）、`actual_control`（实际控制）、`consolidation`（合并并表）、`kinship`（亲属配偶）、`asset_ownership`（押品归属）、`supply_trade`（上下游购销） | 存储在 `entity_relation` 表；同一对主体多期/多角色记录由 `IdentityProps`（`ComputeScopedRelationID`）区分，保持 1 跳图遍历 |
| **模式 B：业务对象承载关系**<br>(`Mapping.Mode == "backing_object"`) | 连接 **3 方及以上主体**或自身具有独立合同/审批生命周期的单据型关系：典型如【对外担保业务 `GuaranteeCommitment`】（同时连接担保人、被担保人、债权机构、关联融资 `CreditFacility`、反担保押品 `CollateralAsset`），以及已复用 `CreditFacility` / `BusinessContract` 的融资与合同关系 | **所有业务属性（合同号、金额 `money_fen`、方式、生效日、到期/解除日、履行状态）仅存一份在 `entity` 表的承载对象上**；连向各方主体的腿均为无业务属性指针；审计报告等原件挂五锚点 `entity_provenance`；两端主体的图谱连线由查询层实时折叠生成，不落冗余物理副本 |

### 2.2 关系下线（Offlining）与伪证撤销（Revocation）的严格区分

在尽调与金融审计中，**严禁使用物理 `DELETE` 或将 `review_state` 改为 `rejected` 来表达业务关系正常解除**：

1. **业务到期或凭证解除下线（Offlining / Termination）**
   - **语义**：该关系在 `[effective_from, effective_to)` 期间真实合法存续，自 UTC 业务时点 `effective_to` 起终止（例如 `2024-01-01` 签订担保，于 `2026-06-01` 凭《担保解除函》正式解除）。
   - **存储不变量**：
     - 保持 `lifecycle_state = 'active'` 且 `review_state = 'approved'`；
     - 闭合区间上界 `effective_to = t_off`（必须满足 `!effective_from.IsZero() && effective_from < effective_to`）；
     - 保留原上线 `provenance_refs`，追加本次解除凭证的五锚点溯源 ID，并在同一事务写入 `action_log`（含解除原因、五锚点依据及前后时间区间差分）。
   - **跨期查询效果**：复用 `RelationInstance.EligibleAt(asOf)`（`effective_from <= asOf < effective_to`）：
     - 当 `asOf = 2026-12-20`（当期）时，`EligibleAt` 为 `false`，`K04` 互保闭环与关联展开自动排除该边；
     - 当 `asOf = 2025-12-31`（回放去年底历史底稿）时，`EligibleAt` 为 `true`，精准还原当时的有效关系与互保环。
2. **伪证或录入错误自始无效（Revocation / Annulment）**
   - **语义**：经复核认定该关系从未真实成立。
   - **存储不变量**：置 `review_state = 'rejected'`（或 `lifecycle_state = 'deprecated'`），全时段 `asOf` 均不得再作为已核准关系参与业务计算。

---

## 3. 代码落位与模块接口规格

严格遵守 `core/scripts/check_layout.py` 分层方向：`ontology → foundry → aip`，零 `fde` 反向依赖。

```text
cognitive/
├── core/
│   ├── ontology/
│   │   ├── operational/
│   │   │   └── action.go                  # [扩展] AcceptAction 支持 ProposalTargetRelation 受控下线与五锚点复验
│   │   └── store/
│   │       └── actionlog/migrate.go       # [已就绪/扩展] 复用 entity_relation.instance_rev；按需补 entity_relation_provenance
│   ├── foundry/
│   │   ├── gateway/
│   │   │   ├── action.go                  # [扩展] GatewayProposalApplier 支持在同事务内按 instance_rev 闭合 entity_relation.effective_to
│   │   │   └── object_gateway.go          # [修正] RelationWriteRequest 显式支持 EffectiveFrom / EffectiveTo 传递，禁止静默丢弃区间
│   │   ├── snapshot/
│   │   │   └── relation_source.go         # [扩展] ValidateBackingObject 支持多态接口（InterfaceDef）与联合端点类型
│   │   └── graphreasoning/
│   │       ├── backing_projection.go      # [新增] 将满足 as_of 的 backing_object 实例折叠投影为逻辑边（含笔数、金额汇总与明细 ID）
│   │       └── service.go / overlay.go    # [接入] 实时查询与 FreezeGraph 统一合并物理有效边与 backing_object 折叠边
│   ├── aip/
│   │   └── eval/                          # [新增 · Batch 2] 确定性业务评测引擎
│   │       ├── spec.go                    # Suite / Case / Target / Verifier 契约
│   │       ├── runner.go                  # 预演分支组(Overlay) / 正式事务组(一次性隔离库) / 模型轨迹组执行器
│   │       └── verifiers.go               # 应改项精确匹配、邻案零误伤(blast radius)、预期拒绝零写入、完整性截断拒判通过
│   ├── cmd/
│   │   └── cog-eval/main.go               # [新增 · Batch 2] CLI 评测运行器（支持本地回归、CI 与仓外受限真题路径）
│   └── testing/
│       └── evals/                         # [新增 · Batch 2] 平台通用红线考卷（关系跨期下线、双案隔离、异人复核、幂等与并发）
└── solutions/
    └── domains/credit-due-diligence/
        └── evals/                         # [新增 · Batch 3/4] 授信尽调基准考卷（互保解除、多笔担保对象承载折叠、十进制财务算子）
```

---

### 3.1 受控关系下线事务契约（Batch 1B 扩展：`operational` + `foundry/gateway`）

1. **提案与动作目标扩展**
   - 在 `operational.Coordinator.AcceptAction` 与 `GatewayProposalApplier.ApplyAction` 中，除 `ProposalTargetEntity` 外，正式支持 `ProposalTargetRelation`（以及针对 `GuaranteeCommitment` 等关系承载实体的状态与有效期下线动作）。
2. **事务内锁定与校验步骤（必须在同一 `*sqlutil.Tx` 内完成）**
   - **案卷与职责分离校验**：锁定未封卷的 `op_dd_case`，核对 `BranchOrgID` 与 `verifyAssignedReviewerSoD`（经办人 `ProposedByID` 与审批人 `cmd.Actor` 严禁同人自审）。
   - **关系范围与版本锁校验**：
     - 按 `(tenant_id, relation_id, relation_type, expected_instance_rev)` 查询 `entity_relation`，要求当前 `lifecycle_state = 'active'` 且 `review_state = 'approved'`；
     - 校验关系至少一端属于当前案卷主体或本案已授权关联范围，严禁借甲案提案越界修改无关主体的全局关系；
     - 校验下线时间 `effective_to`：必须解析为精确 UTC 时点，满足 `existing.effective_from < effective_to`；若现有记录已有 `effective_to` 且 `existing.effective_to <= effective_to`，返回状态冲突（`409`）。
   - **五锚点证据强校验**：复用 `checkDecisionEvidence`，核实《解除函》或变更凭证属于本案有效、未过期且经复核人验签的 `DocumentArtifact`（SHA-256、页码、摘录完整）。
   - **原子更新与四格账本写入**：
     - 写入关系解除溯源记录并追加至 `entity_relation.provenance_refs`；
     - 执行带 `AND instance_rev = ?` 条件更新 `effective_to`，验证 `RETURNING instance_rev` 恰好等于 `expected_rev + 1`；
     - 递增租户级 `action_watermark(tx_seq)`，写入 `action_log`、`action_receipt` 与 `action_outbox`：
       - `decision_basis` 冻结原件摘要、页段锚点、原 `effective_from` 及适用规则版本；
       - `atomic_changeset` 记录标准化的关系区间闭合差分：`{"kind":"relation","id":"...","before":{"effective_to":null,"instance_rev":r},"after":{"effective_to":"2026-06-01T00:00:00Z","instance_rev":r+1}}`。

---

### 3.2 `Object-backed Link`（`mode: "backing_object"`）多态校验与图折叠规格

#### A. 放宽 `ValidateBackingObject` 的多态限制（`core/foundry/snapshot/relation_source.go`）

此前 `ValidateBackingObject` 要求 `len(leg.SourceTypes)+len(leg.TargetTypes) == 0`，导致担保人无法同时覆盖 `Organization` 与 `NaturalPerson`。修改校验契约为：
- `BridgeEntity` 必须是已声明的单一 `EntityType`（如 `GuaranteeCommitment`）；
- `SourceLink` 与 `TargetLink` 必须是两条不同的已声明关系，其起点均为 `BridgeEntity`，基数均为 `N:1`（或支持共同担保人的 `M:N`）；
- `SourceLink` 的终点类型集合（展开 `InterfaceDef` 实现者或 `TargetTypes` 后）必须与外层 `RelationDef` 的起点类型集合严格相等；`TargetLink` 的终点类型集合必须与外层 `RelationDef` 的终点类型集合严格相等。

#### B. 运行态折叠投影规则（`core/foundry/graphreasoning/backing_projection.go`）

当图查询（`K01–K04`、画布加载、`FreezeGraph`）在给定 UTC 时点 `asOf` 扫描关系定义 `r` 且 `r.Mapping != nil && r.Mapping.Mode == "backing_object"` 时：

1. **筛选当期有效承载对象**：
   - 在当前 `DataTenant` 与授权范围内读取 `entity_type = r.Mapping.BridgeEntity` 且 `lifecycle_state = 'active'` 的实例；
   - 若承载对象定义了有效起止属性（或系统有效期）与受控 `business_state`，仅保留在 `asOf` 处于有效期内且未在 `asOf` 前进入终止态的实例。
2. **配对两端主体并聚合**：
   - 沿在 `asOf` 同样满足 `EligibleAt(asOf)` 的 `SourceLink`（取起点主体 `fromID`）与 `TargetLink`（取终点主体 `toID`）连接；两端主体均须存活且在当前可见范围内（画布内模式仅限画布节点）。
   - 同一 `(r.Type, fromID, toID)` 下的多笔有效承载对象（如赵建立对南京沃天的 5 笔担保业务），按承载对象 ID 字典序稳定排序，折叠为一条逻辑边：
     - `ID`: `fmt.Sprintf("rel_backed:%s:%s:%s", r.Type, fromID, toID)`
     - `RelationType`: `r.Type`
     - `From`: `fromID`, `To`: `toID`
     - `Properties`: 包含 `backing_entity_type`、`backing_count`（有效笔数）、`backing_entity_ids`（供前端点击连线展开单笔详情及关联债权行/押品），以及数值型度量字段的精确 `int64` 求和（如 `amount_fen` 防溢出饱和/校验加总）。
3. **Overlay 预演协同**：
   - 在 `overlay.Branch` 中若排除了某笔承载实体（或将其状态/金额在分支中修改），折叠边按分支叠加后的承载对象集合实时重算笔数与总额（当有效笔数降为 `0` 时，该折叠边在分支中自动消失）。

---

### 3.3 Batch 2 业务评测引擎规格（`core/aip/eval` + `core/cmd/cog-eval`）

对齐 `overlay-eval-scenario-spec.md` 第 `C4` 契约，禁止把空题、漏跑、前置错误或截断计为通过：

1. **输入考卷结构（`aip/eval/spec.go`）**
   - 复用或对齐 `schema.EvaluationSuite` / `EvaluationCase`，锁定 `package_digest`、`suite_digest`、固定业务时钟 `as_of`、调用者身份（`Tenant / Org / User / Role`）与隔离种子数据 `fixture`。
   - 分三类执行组（`group: preview | commit | model`）：
     - `preview` 组：在冻结 `overlay.Branch` 上运行假设编辑与 `K01–K04` / 规则函数，校验原库 `total_changes == 0`、零出站投递、精确 `Delta` 列表及父子/兄弟分支零串扰；
     - `commit` 组：在每次用例独占的临时 Supabase 数据库服务中运行真实事务（`AcceptAction` / 网关写入），校验目标对象/关系的 `instance_rev`、属性值、`effective_to`、`action_log` 四格内容、`action_receipt` 幂等重放与 `action_outbox`；
     - `model` 组：连接指定模型配置执行 Skill 工具调用，记录完整工具 `Trace`（校验关键数值必须来自注册函数/查询回执，禁止无调用编造）。
2. **四类硬断言器（`aip/eval/verifiers.go`）**
   - `MustChange`: 指定 `(kind, id, field)` 的前后精确值（整数分 `int64` / 基点 `bps` / RFC3339 时点精确相等）；
   - `MustNotTouch`（爆破半径保护）: 指定相邻案卷（如共用厂房的 `CASE-B`）、共享资产或其他主体的 `instance_rev` 与内容哈希前后逐字节不变；
   - `MustReject`: 越权、同人自批、过期 `instance_rev`、缺五锚点证据、倒置时间区间必须返回预期错误码，且 `action_watermark`、`action_log(applied)`、实体与关系表 **零新增、零修改**；
   - `CompletenessCheck`: 凡断言“0 环 / 无路径 / 风险通过”的用例，若返回结果 `truncated == true` 或 `verificationState == "incomplete"`，一律判为 **FAIL**。
3. **CLI 与构建目标（`core/cmd/cog-eval` & `Makefile`）**
   - 支持 `cog-eval run --suite <dir-or-file> [--group preview,commit] [--json-out <receipt.json>]`；
   - 失败或漏跑返回非零退出码；输出结构化报告（`total / executed / passed / failed / skipped_error` 及逐题失败差异明细）；
   - 根目录与 `core/Makefile` 增加 `eval` 目标（默认运行 `core/testing/evals` 全部 `preview` + `commit` 确定性红线考卷）。

---

## 4. 首批必过验收考题（交给编码实现的红线清单）

编码完成后，以下 5 组自动化评测用例必须在隔离库中 100% 实跑通过：

| 用例编号 | 场景描述 | 关键通过判据 |
|---|---|---|
| **`EV-REL-01`**<br>二元关系凭证下线与跨期回放 | 青川三方互保环在 `2024-01-01` 生效；复核人凭五锚点《解除函》对其中一条担保边提交 `effective_to = 2026-06-01` 下线动作 | ① `as_of = 2026-12-20` 查询 `K04` 为 `0` 环且 `truncated = false`<br>② **同一库**用 `as_of = 2025-12-31` 回放查询 `K04` 仍为 `1` 环，原证据引用保留且新增解除证据可查<br>③ `entity_relation.instance_rev` 加 1，`action_log`、`action_receipt` 同事务闭合 |
| **`EV-REL-02`**<br>关系下线护栏反例 | ① 经办人本人自批解除提案；② 传入 `effective_to <= effective_from`；③ 缺少五锚点验签原件；④ 旧 `instance_rev` 并发提交 | 四种情况分别精确拒绝（`403 / 422 / 409`），原关系区间、`instance_rev` 与 `action_watermark` 均无变化 |
| **`EV-REL-03`**<br>双案共享资产零误伤 | 一号厂房同时关联未封卷的甲案（`CASE-A`）与乙案（`CASE-B`），对甲案执行关系下线或主体修订 | 甲案回执生效；乙案记录、乙案提案及未授权关系 `instance_rev` 与内容哈希 **0 变化** |
| **`EV-OBJLINK-01`**<br>`backing_object` 多方担保折叠与部分下线 | 建立 2 笔 `GuaranteeCommitment`（赵建立 → 南京沃天，债权行南京银行，关联专利押品，各 3,000 万与 5,000 万）并通过 `backing_object` 映射为 `external_guarantee` | ① `as_of = 2026-01-01` 图查询折叠为 1 条有向边（`backing_count = 2`，合计 `8,000 万`），参与互保查环<br>② 将第 1 笔在 `2026-06-01` 解除后，`as_of = 2026-12-20` 折叠边变为 `1 笔 · 5,000 万`<br>③ 第 2 笔亦解除后，当期折叠边消失（`0` 环），`as_of = 2026-01-01` 仍还原 `2 笔 · 8,000 万` |
| **`EV-EVAL-01`**<br>评测裁判防伪自检 | 故意向 `cog-eval` 喂入：① 空考卷；② 超 10,000 边导致 `truncated = true` 的零环结果；③ 篡改了 `snapshot_id` 的基线文件 | 三者均必须被 `cog-eval` 判定为失败并输出明确错误码，严禁静默算作通过 |

## 5. 当前实现与复跑

### 5.1 谁能解除担保

经办人发起解除，指派给该案的另一位复核人查验原件后决定是否接受。系统保留关系、原审核结论与既有证据，按业务时间关闭区间。核定押品增信沿用现有案卷页面。解除目前只开放[试点 HTTP 接口](../../../platform/transport/handlers_operational.go)，没有新增页面按钮，也没有授权 Copilot 代替经办人或复核人。

| 办理步骤 | 输入与结果 |
|---|---|
| 准备 | 服务端通过 `-pilot-tenant` 指定租户。当前本体须有已发布、要求复核、允许人工发起的单一效果行动 `terminate_relation` 或 `terminate_entity`，不接受附带其他执行逻辑的定义。评测定义只在隔离库加载 |
| 提交 | 经办人向 `POST /api/operational/terminations` 提交下例字段。服务端从案卷和事实中查出主体、关联端点和版本，签名绑定提案。返回 202 和 `proposal_id`，此时事实尚未变化 |
| 验签 | 复核人向 `POST /api/operational/artifacts/{id}/verify` 提交 `case_id`、`content_hash`。试点支持可逐字回读的 UTF-8 单行原件。服务端核对原件标识、页码、行位置、原文摘录、SHA-256 与有效期 |
| 复核 | 复核人向 `POST /api/operational/proposals/{id}/accept` 提交意见并带 `Idempotency-Key`。复核成功返回版本、日志号和 `tx_seq`。同一命令重试需重新鉴权，原样重试返回同一回执，更改意见返回 409 |

```json
{
  "case_id": "CASE-A",
  "action_id": "release_relation",
  "kind": "relation",
  "type": "external_guarantee",
  "id": "AB",
  "expected_instance_rev": 1,
  "effective_to": "2026-06-01T00:00:00Z",
  "reason": "合同解除",
  "artifact_id": "letter"
}
```

[Supabase HTTP 验收](../../../cmd/cognitive/termination_test.go)使用的原文为「案卷 CASE-A 解除 external_guarantee AB 生效于 2026-06-01T00:00:00Z，原因 合同解除」。提交与审批要求同租户、同机构、人工身份、案卷职责及读取和执行权限。自批或跨案越权返回 403，原件未验或时间倒置返回 422，过期版本、重复延长有效期返回 409。

[案卷服务](../../../foundry/sceneview/termination.go)在复核时重读行动定义、案卷、关联和原件。[事务协调器](../../../ontology/operational/action.go)与[写网关](../../../foundry/gateway/termination.go)共用数据库事务，追加来源、关闭区间、记录前后差异、账本、回执与待投递任务。任一步失败，版本和租户序号一并回滚。此处验证到 `action_outbox` 的 `pending` 记录，未向外部系统投递。

### 5.2 页面与助手如何查询

关系探索和 K01 查找路径、K02 展开关联、K03 股权穿透、K04 互保查环共用[图查询](../../../foundry/graphreasoning/query.go)和[折叠投影](../../../foundry/graphreasoning/backing_projection.go)。图查询请求体及画布加载查询参数支持 `as_of`，未指定时按当前业务时点查询。解除时刻起该笔担保退出计算。历史查询仍校验调用者当下可见范围，回放依赖保留的有效区间，不承诺重建任意历史字段。

画布内只展示范围内两端之间的逻辑边，详情可用 `backing_entity_ids` 定位贡献记录。金额以整数分加总，溢出报错。预演在冻结分支内重算，正式行保持不变。查询结果若被截断，即使返回零环也无法据此认定风险解除。

### 5.3 评测方法与边界

**尽调接入验收**使用 `make eval-supabase`。在隔离的 Supabase 数据库服务上先验证对象集，再执行下列五题。工作台另用原生 CypherLite 对照核实底稿和图回执，完整命令和金额口径见[共享查询与尽调验收](../业务探索/关系探索/03-共享查询与尽调验收.md)。

**确定性验收**在仓库根目录执行 `make eval`，固定三题二元关系、一题对象承载及一题裁判自检。每题使用隔离数据库。缺少必要组件、失败或缺题都不能作为通过。真实模型验收需另选 `model` 分组。

```sh
make eval ARGS="--json-out /tmp/cognitive-eval-$(date +%s).json"
cd core
go run ./cmd/cog-eval run --suite testing/evals/binary.yaml --group commit
go test -race -count=3 -timeout=180s ./cmd/cognitive ./foundry/graphreasoning ./aip/eval
```

- [二元关系](../../../testing/evals/binary.yaml)和[承载对象](../../../testing/evals/backed.yaml)仅包含合成案例，使用真实文件、规则、写事务和数据库。测试从已认证身份开始，未接入外部登录或银行生产数据。
- 预演按每个业务时点冻结一次，内容存入本题私有临时目录，可信摘要单独保存。重复读取会重新鉴权并检查摘要，文件丢失或被替换直接失败。关系来源的起止时间在计算摘要前统一为 UTC。[回放测试](../../../aip/eval/runner_test.go)核对冻结文件与独立摘要。
- [考卷装载](../../../aip/eval/spec.go)复用 `schema.EvaluationCase` 标识，用可执行步骤声明断言。加载时校验首行 `suite_digest` 所指的其余原始字节及 `package_digest` 所指的同目录本体文件。维护者需评审考卷与摘要的变动。摘要用于固定内容，发布者身份仍需发布流程保证。
- [评测引擎](../../../aip/eval/runner.go)对 `preview` 组核验冻结分支、四项图查询与规则，`commit` 组核验真实写入、独立读回及相邻案卷不变。命令行可用 `--require` 逐组声明必跑题号。`make eval` 已配置清单，删除整份考卷也会报出缺项。
- `make eval ARGS="--group model"` 单独评测 K04 的工具调用和最终回执。预先设置 `COGNITIVE_EVAL_MODEL_URL` 为 HTTPS 或本机回环地址的完整聊天接口，`COGNITIVE_EVAL_MODEL` 为模型名，鉴权按需使用 `COGNITIVE_EVAL_MODEL_KEY`。缺配置报错，模型分数单列。当前模型题只覆盖 K04。
