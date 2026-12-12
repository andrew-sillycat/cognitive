# Context Lake：以数据库为中心的上下文层，与 Harvest 的能力哲学对撞

> 主题：把 Tacnode / 蒋晓伟提出的 Context Lake（决策一致性法则 + 组合不可能性定理 + 三层记忆 + 语义算子 + 双时间 + 信念修正）逐条对到 Harvest 的**实际架构对象**上，给出具体的改进意见、值得引进但需审慎的外部思路，以及 Harvest 已经超过它、不该盲目抄的地方。落点不是"我们也做一个 Context Lake"，而是"哪些纪律该借、哪条赌注该押、哪里世界观分野"。

## 一、Context Lake 的可借硬核（去掉营销）

```text
决策一致性法则      相互作用的不可逆决策，必须在决策那一刻针对"现实的连贯表示"评估
组合不可能性定理    持续突变下，拼装多个独立推进的系统无法保证决策一致性
三层记忆 + 可变性契约 Episodic 不可变/追加；Semantic 可治理/版本化；State 可变/事务
语义算子原生        语义条件在库内求值，不把数据拖到外部模型
双时间模型(Zep)     event time vs transaction time，边带有效性窗口，不覆盖旧值
信念修正(AGM)       新事实与旧信念矛盾时，可追溯地 retract/introduce
操作包络线          声明 P99/QPS 边界，保证只在包络内成立
自构建              AI 自动发现关系、建议建模、从使用反馈学习
```

## 二、三层记忆 vs Harvest 实际对象的精确映射

不是泛泛对应，是落到 Harvest 真实结构上：

| Context Lake 层 | 可变性契约 | Harvest 实际对象 | 状态 |
|---|---|---|---|
| Episodic | 不可变 / append-only | RawEvidence Store + Candidate Ledger（`candidate_state`）+ FactProvenance/`mutations`（"跟随实体、不可删除"） | **已有，且更强**（带证据锚点、裁决链） |
| Semantic | 可治理 / 版本化 | Registry `Entity`/`RelationInstance` + `quality_state` + 本体契约（`ontology_change`/`schema_version`） | **已有，且更强**（TrustGate + Review + 字段级 provenance） |
| State | 可变 / 事务性 | —— | **缺位**（仅在"语义运行时/心跳"未来方向里规划） |

一句关键判断：

> Harvest 的 Episodic 和 Semantic 层比 Context Lake 更成熟（它有承诺门控和审计链，Context Lake 只有数据库一致性）。Harvest 真正缺的是 State 层——而那正是"汽车销售提醒/心跳"在补的洞。所以 Context Lake 对我们最大的价值，不是教我们做前两层，是给我们补第三层时的纪律和警告。

注意 Harvest 现有的"三轨状态"（`lifecycle_state`/`quality_state`/`business_state`）**不是** Context Lake 的 State 层——它们是事实的治理/同步/业务语义状态，不是"会被 Action 实时读取并改写的运行现实"。`OpportunityWindow.openedAt/expiresAt` 那种才是 State 层，目前只活在运行时设想里。

## 三、可以引进的具体思路（超出我们当前设计的）

### 引进 1：组合不可能性定理 → "心跳"必须和 Registry 同源，不能旁挂一个 State Store

这是最该认真对待的一条。我们设想的"语义运行时 / 心跳 + State Store"，最容易的实现是：旁边起一个独立的状态库，事件驱动它，定时器扫它。组合不可能性定理正中这个命门——**State Store 和 Registry 一旦是两个独立推进、异步同步的系统，Agent 读到的"当前现实"就会和已承认的事实漂移**，提醒/动作建议会基于过时余额式的状态发出。

具体改进意见（落到 `01-本体契约` 与运行时方向）：
- State 层不要设计成独立数据库，而是 **Registry 的一个视图投影 + 事件日志重放**。`OpportunityWindow` 实例的 `status/expiresAt` 由 Candidate→TrustGate 那条既有事件流派生，而不是另起炉灶写一份。
- 心跳触发的"dwell 判断"读取的状态，必须和 OAG 查询读取的事实走**同一个一致性快照**，不能一个读 State Store、一个读 Registry。
- 但**不要**因此上 Serializable 数据库内核（见第四节）——Harvest 是人在回路、可回滚的慢变场景，要的是"同源派生"而非"毫秒级强事务"。定理给的是方向（别拆成两个独立系统），不是强度（不必要分布式强一致）。

### 引进 2：双时间模型 → 给"心跳/有效性窗口"一个干净的时间语义

Zep 的 bi-temporal（event time vs transaction time）和 Context Graph 的"有效性窗口"，正好补 Harvest 当前的一个空白：我们的 FactProvenance 有 `collected_at`/`derived_at`（transaction 侧），但**没有 event time 这一维**——事实"在现实中何时成立/失效"没有一等公民地位。

具体改进意见：
- 在本体契约里给 `temporal` 语义类、以及未来的 `OpportunityWindow` 这类状态语义，增加一对 **`valid_from` / `valid_to`（event time）**，与现有的 `collected_at`/`derived_at`（transaction time）正交。
- 事实变化时**不覆盖**旧值，而是给旧边写 `valid_to`、新边写 `valid_from`——这让"3 个月前这台车的报价是多少"和"我们何时采到这个报价"成为两个可独立回答的问题。这对汽车报价 observation、政策有效期、召回状态等都直接受益。
- 这是对现有 `bounded observation`（最多 5 条）的语义升级：从"保留最近 N 条"升级为"保留带有效期的时间线"，且仍受成本约束（冷归档）。

### 引进 3：信念修正（AGM retract/introduce）→ 比我们现在的 conflict→Review 更细的"矛盾消解语义"

我们现在处理矛盾的方式是：`conflicted` → Review Queue → 人选一个。这是"二选一"。AGM 信念修正提供的是更结构化的语义：当新事实与既有信念矛盾时，系统应能**可追溯地撤回受影响的派生信念**，而不只是替换一个字段值。

具体改进意见（落到 `08-溯源治理` 的 lineage + `05-事实入库` 的 conflict）：
- 当一条 canonical 事实被 Review 改写时，沿 GraphStore 反向遍历找出**依赖它的 derived 属性和推理结论**，把它们标记为"需重新求值"——这正是 LineageEdge 的 `superseded_by` 应该触发的级联，目前文档里 `superseded_by` 只是一条边，没有"触发下游重算"的语义。
- 这能把"事实被修正"从"改一个值"升级为"一次可审计的信念修正"，与 Harvest"可解释、可回放"的哲学高度一致，且不需要引入新系统，只是给既有的 lineage 边加执行语义。

### 引进 4：语义算子原生 → 但要反过来用（库内确定性，库外才模糊）

Context Lake 的"语义算子"（在库内跑"找到所有与'客户投诉'相关的日志"）很诱人，但直接抄会破坏 Harvest 的软硬分离。Harvest 已有的 `execution_mode`（engine_only / llm_only / llm_with_verify）其实是比它**更克制、更对**的设计。

可借的那一点：把"语义检索"作为一种 **engine 侧可声明的算子**纳入 RuleEvaluator 的注册表（像 `vin_format` 那样注册一个 `semantic_match` 算子，底层走 RAGFlow），而不是让 Agent 每次把数据拖出来用 LLM 过滤。这样既得到"库内语义条件"的效率，又保留 Harvest 的"确定性优先、模糊兜底"纪律。

## 四、Harvest 已经超过它、不该盲目抄的地方

| 维度 | Context Lake | Harvest | 结论 |
|---|---|---|---|
| 一致性强度 | 毫秒级 Serializable，为高并发不可逆决策 | 人在回路、可回滚、慢变结晶 | **不抄**强事务内核；过度工程 |
| 事实可信 | 数据库一致即可消费 | 必须过 TrustGate + Review，`quality_state` 门控 | **Harvest 更强**，别退化 |
| 审计 | 时间旅行调试（黑匣子） | 字段级 FactProvenance + mutations + LineageHealthFinding | **Harvest 更强** |
| 承诺 | Self-Building 自动建模，**无人确认环节** | AI 提议 → FDE/DataArchitect 确认 → `ontology_change` | **Harvest 的灵魂**，是护城河所在 |
| 世界观 | 数据库是主语，语义是其中一层 | 本体是主语，数据/状态/事件是本体的投影 | **分野**，不是同一产品 |

**世界观分野是根本**：Context Lake 把"语义"当成数据库三层里的一层（由引擎托管）；Harvest 把数据库当成本体的投影底座。Context Lake 的护城河叙事是"统一/实时/事务"——这条赛道正面撞上所有数据库厂商和云厂商，而基座模型 + 云厂商正在把它商品化。Harvest 不该跳进这条赛道。

**Self-Building 缺的那一环最值得警惕**：Context Lake 把"上下文供给"自动化了，却没有"谁的定义算数、由谁确认"。Harvest 的 `ontology_change`（"只能由已审核的变更产生正式版本"）恰恰守住了这一环。这反向印证了我们前面的判断——**抽取/建模/供给会被 AI 商品化，承诺/权威不会**。所以引进它的 Self-Building 时，必须保留确认闸门：AI 可以发现关系、建议建模（生成 candidate），但 verified 必须过 FDE。

## 五、改进意见汇总（可执行清单）

```text
[改进-必做] State 层与 Registry 同源派生，不旁挂独立状态库（防组合不可能性命门）
[改进-必做] State 层读取与 OAG 读取走同一致性快照，不分裂
[引进-高价值] 给 temporal/状态语义增加 valid_from/valid_to（event time），与 collected_at 正交
[引进-高价值] bounded observation 从"最近5条"升级为"带有效期的时间线"+冷归档
[引进-中价值] LineageEdge.superseded_by 增加"触发下游 derived 重算"的执行语义（AGM 信念修正）
[引进-中价值] RuleEvaluator 注册 semantic_match 算子（库内语义检索，走 RAGFlow），保留软硬分离
[不抄] Serializable 强事务内核 / 毫秒级 P99 — 非结晶场景需求，过度工程
[不抄] "数据库为中心"的世界观和"统一/实时/事务"护城河叙事 — 会被云厂商平推
[守住] Self-Building 可引进，但 verified 必须过 FDE 确认闸门，不能 AI 直接成事实
```

## 六、一句话结论

Context Lake 问"多个 Agent 能否共享一份毫秒级一致的现实"；Harvest 问"这份现实里，哪些意义被承认为事实"。

> Context Lake 把本体做成数据库的一层；Harvest 把数据库做成本体的投影。它的前两层（Episodic/Semantic）我们已经做得更深，真正该借的是它补第三层（State）时的纪律——**同源、双时间、信念修正**；真正该拒绝的是它的强事务内核和"数据库为中心"的赌注。能商品化的（抽取、供给、一致性）让给它和云厂商，不能商品化的（被承认的行业本体）才是 Harvest 死守的地方。

