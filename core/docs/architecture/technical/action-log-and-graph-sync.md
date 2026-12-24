---
title: 内核 ActionLog 账本、openCypher Core 与图投影同步架构
status: Draft
version: v0.1
designed_at: 2026-12-20
last_updated: 2026-12-20
approved_at: null
parent: engineering-architecture.md
---

# 内核 ActionLog 账本、openCypher Core 与图投影同步架构

[工程架构与分批迁移](engineering-architecture.md) · [整体产品与技术架构 v0.4](../00-纲领/2026-12-20-Cognitive整体产品与技术架构-评审稿.md) · [技术实现索引](README.md) · [本体元模型基线](../05-本体/10-最终元模型-设计基线.md) · [事实存储与溯源](../07-数据服务/08-事实存储与溯源子系统设计.md)

**每一次受控业务写入必须留下可接手、可脱敏、可驱动图增量同步的唯一权威记录；每一张业务图都只是这份权威记录的可重建只读投影。**

本文收敛三项跨模块架构决定：
1. **存储与图引擎**　[统一存储规范](supabase-cypherlite.md)规定 Supabase 保存事实与原件引用，CypherLite 承担业务图投影，原件仍由受控文件或档案服务保管。
2. **查询权限**　页面与 Skill 按同一身份、时点、审核状态和对象范围读图。服务生成查询，金额与持股精算由 Go 负责。
3. **ActionLog 与投影**　事实和已执行的日志共用一个事务，按租户递增 `tx_seq`。四格明细为目标契约。提交后按权限从账本重建图，图不参与业务提交。

> 核对日期 2026-12-20。已交付范围见[只读基线专项](overlay-eval-scenario-spec.md)。当前库仍记录动作意图。统一账本、正式转交和三种图引擎的一致性验收均为目标设计。

---

## 1. 业务场景与代码现状核对

### 1.1 用两笔真实业务检验底座闭环

- **场景 A（八四折报价跨日接手）**：客户经理提交 `84,000` 元报价（当时价目表标准价 `100,000` 元，折扣 `1600 bps > 1500 bps`），触发总监加签；总监批准后发件超时，次日客户经理调岗。接任者打开工作空间，必须看清**当时锁定的标准价与规则版本、批准决定及「发件结果待核实」回执**，即使下月价目表调价也能还原当时为何加签。
- **场景 B（担保解除与核验）**　青川集团现在有一个三方互保环。若检索到解除函，复核人须核对主体、合同和生效时间。配置了已发布解除动作的试点租户可通过[受控解除接口](relation-lifecycle-and-backing-object-spec.md)登记截止时间与依据。到生效时点后，在完整范围内重查，原环应消失，无关的环应保留。常规授信样例仍只能在分支中排除指定边，未发布解除动作。Supabase 隔离评测在独立测试定义下执行解除，核验账本和待投递记录。

### 1.2 现有代码家底与缺口（Implemented vs. Designed）

| 现有位置 | 已核实行为（Implemented） | 架构缺口与收敛目标（Designed） |
|---|---|---|
| [action_log 迁移表](../../../ontology/store/supabase/migrate.go) · [ActionExecutor](../../../aip/capability/action_executor.go#L14) | 规则命中后经 `ActionGate` 裁决，记录 `gated` 或 `intent_recorded`（仅声明态意图，不写事实库） | 历史意图没有事实水位。1B 仅由[案卷试点事务](../../../ontology/operational/action.go)写入 `applied`、变更前后修订与租户水位，并关联回执和待投递任务 |
| [场景操作请求表](../../../foundry/sceneview/requests.go#L23) · [尽调案卷锁](../../../ontology/operational/case_guard.go#L17) | 已实现预检令牌签名、`(tenant, org, user, scoped_key)` 幂等去重，并与尽调提案同事务落库 | 绑死在 `SceneView + DDCase` 路径；原生首客新建、OSDK 与通用 `Action` 无法复用 |
| [运行时契约类型](../../../ontology/schema/runtime_contracts.go#L60) · [ObjectGateway](../../../foundry/gateway/object_gateway.go#L240) | 已声明 `ActionProposal / GuardDecision / ActionReceipt` 类型；网关写对象后在内存回调 `g.emit(ChangeEvent)` | 内存回调在进程退出后即丢失；需升级为与事实同事务持久化的 `ActionLog` 账本 |
| [图投影](../../../foundry/graphreasoning/native_projection.go) · [原生图驱动](../../../ontology/store/cypherlite/native.go) | [事实读取](../../../foundry/graphreasoning/service.go)核对租户、两端与关系的存活、审核状态和有效期。只把查询范围内的有向端点送到图引擎 | [投影回归](../../../foundry/graphreasoning/native_projection_test.go)覆盖方向及平行边。持久化图刷新仍须核对授权和账本版本 |

---

## 2. 存储、图数据库与证据检索的分工定界

### 2.1 组件定位总表

平台不把云厂商发行版名称写成内核概念，满足政企纯内网私有化与云托管双态同构：

| 技术组件 | 架构定位 | 职责与硬边界 |
|---|---|---|
| **Supabase** | 权威事实与事务 | 保存对象、关系、日志、回执、发件箱和证据引用。原件不写入图文件 |
| **CypherLite** | 只读业务图 | Cognitive 按次构建临时拓扑，尽调工作台维护可重建的企业图。共享原生库，不跨应用直读文件 |
| **SAG2 隐式超图检索机制**<br>*(候选，替代独立文档 GraphRAG)* | **非结构化证据多跳寻踪** | 跨合同、财报附注、解除函通过词项与编号共现动态查找支持或矛盾原文；**绝不直接增删业务图关系**，也不再单独维护一套文档抽取型知识图谱 |

### 2.2 `SAG2` 接入中文业务前的三条工程红线

1. **中文分词**　评估中文材料检索时应纳入 Glossary 中的企业简称、合同号和同义词，核查跨页、跨行和歧义的召回效果。
2. **逐跳案卷权限围栏（防跳板泄密）**：同一厂房关联甲、乙两案时，**每一跳** FTS 候选召回与决策模型评分前均须强制限定 `tenant_id` 与当前授权文档/案卷集合；严禁“先在全库超图跳完、最后展示时再过滤无权文档”。
3. **按引用查证**　逐边查看依据优先按 `source_ref` 鉴权回读。仅在跨材料查漏时评估 SAG2 的多跳检索，搜到的候选内容须经核实。

---

## 3. `openCypher Core` 统一图查询语言规约

下列子集约束后续业务模板。当前服务仅执行内部固定的图语句，调用者不能传入任意 Cypher。

1. **允许的只读语法子集**：
   - 子句：`MATCH`、`OPTIONAL MATCH`、`WHERE`、`WITH`、`RETURN`、`ORDER BY`、`LIMIT`；
   - 模式：具名标签节点 `(a:Organization)`、有向或双向类型边 `-[r:EXTERNAL_GUARANTEE]->`、有界变长路径 `-[r:EQUITY_HOLDING*1..k]->`（强制 `1 <= k <= 6`）及参数占位符 `$param`。
2. **消费查询口物理拦截的语法**：
   - 禁止通过消费接口执行写语句、无界遍历或私有扩展。建图语句仅由服务内部生成。
3. **服务端限定范围**
   - 页面和 Skill 选择受控模板并传入结构化参数。
   - 读取时逐边检查租户、端点、审核、有效区间和选区。情景分支重新核验访问权。服务只把允许范围投影给图引擎。
   - 图引擎返回拓扑，服务按原关系 ID 还原平行边、方向和证据引用，原生库异常时查询失败。
4. **拓扑召回与高精度数值计算解耦**：
   - 图引擎只负责按范围与跳数召回候选路径和边属性字符串；
   - 股权穿透乘积汇总、金额分摊加总、互保环旋转起点去重统一由 `Core` 内置的 Go 高精度十进制算子计算，彻底消除不同图引擎浮点聚合的尾差。

---

## 4. 统一内核 `ActionLog`：物理单表与四格结构化明细

禁止业务服务绕过受控 `Action` 直接裸调存储层覆盖实体。每次 `Action` 提交在权威数据库中写入唯一一张 `action_log` 主表（附 `affected_entity_ids` 倒排/GIN 索引），同时承担**幂等回执账本**、**`tx_seq` 图增量同步源**与**对象 360° 活动历史**三项职责。

[情景与评测契约 C1–C4](overlay-eval-scenario-spec.md)规定旧表迁移、转交和回放条件。先保留旧意图语义，再按库版本迁移。成功写事实的事务锁定租户计数行至提交，所有明细共享序号，逐行用 log_id 等标识。同步器完整处理同一事务后才推进游标。拒绝和纯意图不推进水位。历史读取另需可恢复的 snapshot_id。

### 4.1 外层统一信封与四格业务明细

物理上不按 Action 种类拆表，也不使用无 Schema 的自由 JSON，而是采用**「固定外层信封 + 由 `ActionDef` 契约强校验的四格明细」**：

```yaml
ActionLogRecord:
  # ── 外层统一信封（所有 Action 共用） ──
  tx_seq: int64 | null          # 租户内按事实提交排序，非事实记录留空
  log_id: string                # 全局唯一日志 ID（如 al_01J...）
  tenant_id: string             # 租户硬隔离（必填）
  org_id: string                # 归属机构/分支行
  case_id: string?              # 关联事项或案卷号（可空，单对象操作无需强行建案）
  action_id: string             # 动作标识（闭合到 ActionDef.ID）
  action_version: string        # 动作定义精确版本
  model_version: string         # 生效本体模型摘要/版本
  actor_id: string              # 实际发起人或受托执行主体
  actor_role: string            # 当时生效岗位角色
  delegation_id: string?        # 若属限期代理或助手受托，记录委托凭据 ID
  command_id: string            # 回执按租户、机构、执行人、案卷范围、动作与命令号唯一定位
  idempotency_key: string?      # 兼容输入，必须等于 command_id
  step_id: string?              # 多步提交时随批次关联，不充当事实序号
  preflight_digest: string?     # 预检事实与参数签名摘要
  status: gated | pending_approval | applied | delivery_unknown | delivered | rejected | failed
  occurred_at: timestamp

  # ── 四格结构化业务明细（按 ActionDef@action_version 校验与脱敏） ──
  typed_parameters: jsonb       # 第 1 格：强类型入参
  decision_basis: jsonb         # 第 2 格：裁决基准与证据快照
  atomic_changeset: jsonb       # 第 3 格：标准化原子变更集（直接喂给图同步与状态差分）
  summary_template: jsonb       # 第 4 格：参数化可读摘要与受限占位符元数据
```

#### 四格明细的契约分工

| 明细格 | 约束来源 | 记录内容与权限规则 |
|---|---|---|
| **1. `typed_parameters`** | [ActionDef.Parameters](../../../ontology/schema/meta_models.go#L263) | 按内置标量类型（`money_fen`、`rate_bps`、`credit_code`、`date` 等）校验入库，保留字段敏感等级。读取日志时按调用者当前字段权限逐项脱敏，避免整条日志全暴露或全封死 |
| **2. `decision_basis`** | `ActionDef.AppliedLogics` + 读取快照 + 证据引用 | 固化**事后会随时间漂移的外部基准值**（如当时的价目表标准价、计算出的折扣基点、命中的规则版本与裁决结论、人工核验过的文件 `sha256` 及页码段落定位） |
| **3. `atomic_changeset`** | `ActionDef.Effects` + `StateTransitions` | 将所有不同业务动作的落地结果收敛为 **4 类封闭代数算子**：<br>① `entity_diff`（`entity_type`、`entity_id`、`rev_before → rev_after`、字段 `old → new`）<br>② `state_change`（`entity_type`、`entity_id`、`from_state → to_state`）<br>③ `relation_diff`（`relation_id`、`relation_type`、`from_id → to_id`、`lifecycle/review_state` 前后值及边属性）<br>④ `external_effect`（外部通道、稳定投递键 `delivery_key`、`delivery_unknown / delivered` 状态与对方回执号） |
| **4. `summary_template`** | `ActionDef` 摘要模板 | 存储模板 ID 与结构化插槽引用（如 `"{actor} 提交报价 {quote_fen}（折扣 {discount_bps}），待主管加签"`），360° 档案页无需为每种 Action 编写专用前端组件，且受限插槽自动渲染为 `[受限]` |

### 4.2 三类典型异构 Action 记录对照

下表仅说明目标记录格式。解除担保尚未在青川样例中发布，表中的合同号、关系 ID 和截短的证据摘要不能用作验收输入。预演只读，正式提交的验收另见[情景与评测契约 C2、C4](overlay-eval-scenario-spec.md)。

| 业务动作 | `typed_parameters` | `decision_basis`（当时依据） | `atomic_changeset`（供图同步与 Diff 消费） |
|---|---|---|---|
| **新建首客**<br>`create_customer` | `{ "name": "青川制造", "credit_code": "9132..." }` | 租户内统一社会信用代码唯一性核验通过；工商登记凭证 `ev_01` | `entity_diff`: 创建 `Organization/ORG-A` (`rev: 0→1`)<br>`state_change`: `"" → "new"` |
| **提交八四折报价**<br>`submit_quote` | `{ "quote_fen": 8400000, "payment_days": 30, "reason": "战略首客" }` | 价目表 `PL-2026Q4` 标准价 `10000000`；折让 `1600 bps > 1500 bps`；命中 `discount_limit@1.2.0` 要求 `sales_director` 加签 | `entity_diff`: `Quote/Q-107` (`rev: 6→7`)<br>`state_change`: `draft → pending_approval` |
| **解除对外担保**<br>`terminate_guarantee` | `{ "contract_no": "HT001", "effective_date": "2026-12-20" }` | 绑定 `SAG2` 检出并经复核人独立验签的《担保解除函》`sha256:8f3a...` 第 2 页锚点 | `relation_diff`: 边 `REL-G03` (`ORG-C → ORG-B`, `external_guarantee`) `effective_to: null → 2026-12-20T00:00:00Z`，保留 `approved` |

### 4.3 何时只记 `ActionLog`，何时额外落正式业务对象

- **仅记内核 `ActionLog`（默认 90% 动作）**：修改普通属性、核验一份尽调材料、解除一条担保关系、发送一次催办。只需幂等回执、审计追责、驱动图增量同步和在对象 360°「活动」页签展示，不新增本体 `EntityType`。
- **同时生成/更新正式业务 `Entity`（约 10% 核心单据型动作）**：当这次动作的产物**后续还要作为目标对象被其他 `Action` 继续操作**（如对某次「特批决定」发起展期或撤销），或需在 `SceneView` 队列中按业务字段长期筛选流转时，由 `ActionDef.Effects` 显式创建/更新对应业务实体，并通过 `last_action_log_id` 双向互链。

---

## 5. 从已提交事实重建业务图

```mermaid
flowchart LR
    ACT["受控 Action"] --> TX["Supabase 事务<br/>事实、版本、日志、回执和出站任务"]
    TX --> READ["提交后校验权限、状态、时点与范围"]
    READ --> CORE["Cognitive 请求级 CypherLite 投影"]
    READ --> DD["尽调工作台案件授权下的企业图"]
    CORE --> OUT["业务算法与证据回查"]
    DD --> OUT
```

两个产品各自读自己的事实表。这张图描述共同规则，不表示存在跨库复制。新查询需按当前业务时点重新判断有效期，即使期间没有写入。分支使用冻结基线，切换基线必须显式操作。

`tx_seq` 表示受控事实提交进度，不能替代业务生效时间、授权或可恢复快照。已提交事实不会因建图失败回滚。失败时保留回执并提示重查，不能回显过期的成功结果。尽调持久投影重新生成前需核验案卷来源。

---

## 6. SaaS 页面与 AI Skill 如何共用这套底座

围绕前文「解除对外担保并复查互保环」与「跨日回查报价审批回执」，页面（Gaze/GUI）与全局助手（LUI）共享同一套服务与权限：

### 6.1 SaaS 页面任务

| 任务 | 页面入口与操作 | 调用的内核能力与规则 | 输出与持久化时机 | 当前状态 |
|---|---|---|---|---|
| **S01 查看对象活动与回执** | 对象浏览 360° 档案页「活动」页签，或场景视图待办回执抽屉 | 按 `target_entity_id` 或原 `idempotency_key` 查询 `ActionLog`，按当前阅读者字段权限脱敏 `typed_parameters` 与 `summary_template` | 只读展示谁在何时按哪版规则改了哪些字段，以及外部投递是否 `delivery_unknown` | `Designed`（360° 页签壳已有，待接统一 `ActionLog`） |
| **S02 核实矛盾材料并执行更正 Action** | 从关系探索查看依据并发起解除提案 | 同一 Supabase 事务重验权限、复核人、版本、原件锚点和生效时间 | 关闭有效期，写日志、回执和出站任务，提交后重查 | 受控解除已在独立考卷验证，业务入口按授权发布 |
| **S03 提交后重查** | 按原案卷、业务时点和选区重查 | 读取当前有权查看的事实，重建投影 | 可定位未解除的其他担保。失败显示原因 | 关系查询已接入 |

### 6.2 AI Skill 协作与禁区

| 技能与用户原话 | 对应任务与共用能力 | 上下文与补问条件 | 结果、证据与页面联动 | 权限与边界 |
|---|---|---|---|---|
| **K05 查询变更历史与回执**<br>*"昨天那笔八四折报价发出去没有？当时为什么加签？"* | 对应 S01，只读查询 `ActionLog` | 缺目标单据时按当前页面选中对象或追问报价单号 | 返回脱敏后的 `decision_basis`（当时标准价、命中规则）与 `external_effect`（如「已提交发件，投递结果待核实，禁止盲目重发」） | **只读**。撤权人员无法凭旧单号或聊天历史读回内容 |
| **K06 交叉追证并起草更正提案**<br>*"查一下青川集团这条互保有没有解除函，有的话帮我准备更正"* | 衔接 `K04 互保闭环` + `SAG2` 慢路径检索 + S02 预检 | 限定当前画布/案卷范围；发现多份同名合同时先要求用户消歧 | 并排展示图上现有已批准担保边与 `SAG2` 检出的解除函原文锚点，填入预检草稿卡供人工核实点击确认 | **待人工确认**。助手绝不能凭检索分数自动调用写操作删边，也不能绕过 `Action` 直接向图库发 `DELETE/MERGE` |

**不应执行的请求反例**：用户在助手输入 *"直接把图上星桥供应链对青川集团那条担保线删掉，别走审批"* → `Core` 在查询口物理拦截写 Cypher，助手明确拒绝并引导至受控 `Action` 预检流程（需绑定解除依据与复核权限）。

---

## 7. 核心不变量与验收标准

| 编号 | 架构不变量 | 独立验收方式 |
|---|---|---|
| **AL-01 事实与日志原子共进退** | 任何受控 `Action` 引起的实体/关系变化与对应的 `ActionLog(tx_seq)` 必须在同一数据库事务中同时成功或同时回滚 | 注入日志写入故障，验证对象属性与 `BusinessState` 未发生半截变更；注入对象乐观锁冲突，验证不产生 `applied` 日志 |
| **AL-02 图投影资格严格一致** | CypherLite 投影中可见的业务边必须同租户、两端与边存活、审核批准且在业务有效期内 | 对高置信待核边、低置信已核边对照 Supabase 与 K01–K04 返回的关系编号 |
| **AL-03 提交后重查** | 正式解除已到生效时间，用户持回执水位发起查询，不能继续显示已解除的指定环 | 隔离库预置两个独立环。确认目标环消失、无关环仍在，检查完整性和原边 ID。验证建图失败不能返回旧的成功结论。结果截断一律不算通过 |
| **AL-04 字段级脱敏穿透日志** | 无权查看敏感参数（如底价、证件号）的接任者查询 `ActionLog` 时，仍能看到该次操作发生及责任状态，但 `typed_parameters` 与 `summary_template` 对应插槽须被掩码替换 | 用销售经理与脱敏审计员两套身份读取同一条 `ActionLog`，核对响应体无敏感明文泄露 |
| **AL-05 重建等价性** | 相同的授权范围、业务时点和输入版本应产生相同的有向边集合 | 对照两案重建前后结果，保留同端点平行合同，检查解除其中一笔后的金额与证据 |

### 与分批迁移计划的衔接

1. **M1 / M2 并行准备**　[契约 C2 和 1B 验收](overlay-eval-scenario-spec.md)已覆盖 Supabase 的新库、旧意图、重复迁移、失败重试和按运行标识回查。试点将幂等键与回执放在 `action_receipt`，通过 `log_id` 关联唯一的事实日志。全量切换、图索引和外部投递待验证。
2. **M2 / M3 图验证**　[关系探索与尽调工作台](../业务探索/关系探索/03-共享查询与尽调验收.md)已经共用原生引擎。大规模并发、重建成本、变更后撤权和生产数据升级须按部署环境复核。
