---
title: 60-支撑面 · 不变式与运行契约
status: Active
version: v2.0
designed_at: 2026-08-05
last_updated: 2026-08-05
role: 自包含正文 — 八条不变式与运行契约三件套的唯一定义处
---

# 60 · 支撑面

横切每一格的东西：不变式、运行契约、身份与租户、溯源。**这一格出问题不会让某个功能坏掉，会让所有功能同时不可信。**

---

## 第一部分 · 八条不变式

本节定义「同一平台」的具体含义。五格共同遵守全部条款。**换场景不改、换客户不改；改了就不是一个平台。**

### 0. 什么算不变式

四条准入，缺一不入：

1. **跨层适用** —— 至少两格必须遵守。只对一格成立的，写进那一格的约束条款。
2. **有机械判据** —— 能写成一条检查。「要重视数据质量」不是不变式，「删除任一索引后可从权威层重建且逐条哈希一致」是。
3. **违反后果不可逆** —— 违反了能靠事后修复挽回的，是规范不是不变式。
4. **与场景无关** —— 会随场景变的，属于领域包。

不满足的各有去处：只约束一个引擎 → 该格的约束条款；有目标值无判据 → 演进格的路线图；随场景变 → 领域包。

### 强制状态必须逐条标注

**不变式 ≠ 已强制。** 一份声称八条铁律但实际只拦得住三条的文档，比没有文档更危险 —— 它让读者以为边界已经存在。

| 级 | 含义 | 判断标准 |
|---|---|---|
| **E3** | 代码强制 | 写入口/执行口拦截，绕不过 |
| **E2** | 流程强制 | 有自动检查，可人工绕过但留痕 |
| **E1** | 规范约定 | 写进文档，靠评审保障 |
| **E0** | 未强制 | 已声明，尚无强制点 |

E 分级与成熟度 L 分级是两个维度，不要混用：**L 回答「建到哪一步」，E 回答「拦不拦得住」。** 一个能力可以 L4（有实测数据）而 E1（没有强制点）。

### 1. 八条总表（含 2026-08-05 核定后的实际强制等级）

| # | 不变式 | 一句话 | 原记 E | **核定后** |
|---|---|---|---|---|
| I-1 | 统一信封 | 任何源接入后形态一致，连接器可替换 | E2 | **E1**（交接协议无 tenant_id） |
| I-2 | 引用不复制 / 结论必带证据 | 大二进制只进账不进库；结论必须可回溯到证据 | E3 | **采集侧 E2**，研判侧 E1 |
| I-3 | 接入即纳管 | 四件套是接入的副作用，非后补；L0 必达 | E3 | **E1**（仅登记可核实） |
| I-4 | 观测 ≠ 实体 | 观测不可变带来源，实体是可推翻的归一结论 | E1 | **E0**（观测不持久） |
| I-5 | 权威层不可变、检索层可重建 | 投影永不回写源 | E1 | E1 |
| I-6 | 写只经 Action | 大模型永不直接写库；未声明即拒绝 | E3 | **E1→E2 可切**（已有 Enforce 实现） |
| I-7 | 人一票 | 高风险动作暂存待批，审批记人 | E3 | **E1** |
| I-8 | 模态契约 | 每个资产声明支持模态与缺失降级语义 | E0 | **采集侧 E2**（六模态锚点） |

**核定后无一条达 E3。** 原因见本格第三部分「为什么 E3 是零条」。

---

### I-1 统一信封

**条款**：任何数据经任一接入路径落地后，必须携带同一组信封字段（事件时间 / 采集时间 / 来源标识 / 序号 / 内容哈希 / schema 版本 / **租户**）。业务载荷可异构，信封不可。

**违反后果**：连接器不可替换。下游每加一个源就要改一次解析，「新增源类型 = 注册插件不改框架」失效 —— 这条一破，接入成本重新变成项目工期的函数。

**判据**：
- 任取两个不同源类型的落盘记录，信封字段集合完全一致；
- 新增一个源类型，框架代码零改动（只增插件与配置）。

**强制点与现状**：接入引擎落盘前的信封封装。**E1** —— 有统一封装路径，但信封字段集合无 schema 级校验，插件可以少填；且核定发现 `HandoffRequest`（`supplyruntime/types.go:211`）只有 `RunID` / `TaskID` / `Candidates` 三个字段，**没有 tenant_id** —— 交接协议层面无租户概念，与本条红线「tenant_id 不得为空、不得兜底 default」直接冲突。

**已知张力**：与 I-3 的 L0 必达冲突。解析失败时信封可能不完整（拿不到事件时间），但 L0 要求先入账。裁决见本部分第 2 节。

**适用**：10 数据工程 · 40 领域包

---

### I-2 引用不复制 / 结论必带证据

**条款**：图像、视频、点云、音频等大二进制**不进本体存储**，本体只存 URI + 内容哈希 + 元数据 + 特征向量。任何对外结论必须可回溯到具体证据位置。

**违反后果**：PB 级媒体不可治理，本体库体积随媒体线性膨胀，备份迁移版本化全部失效。结论无证据则整个平台的可信度归零 —— 无法区分「系统推断」与「模型编造」。

**判据**：
- 本体存储中不存在二进制大字段（BLOB / bytea / 内嵌 base64）；
- 媒体类属性的值形态只能是 `{uri, content_hash, meta, vector?}`；
- 每个候选事实必须携带至少一个可解析的证据锚点。

**强制点与现状**：**采集侧 E2** —— `ContractValidator.Validate`（`supplyruntime/validator.go:7`）+ `hasAnchor`（`:119`）在交接前拦下无锚点候选，六种模态锚点各有独立字段。这是**结构强制而非流程约定**，是全平台目前最接近 E3 的一处。**研判侧仍 E1** —— 查询面的 `Evidence` 字段是可选输出，未强制。

**同一条不变式在不同单元强制等级不同，按条目记单一 E 级会掩盖差异。**

**适用**：10 数据工程 · 20 知识工程 · 30 智能体工程

---

### I-3 接入即纳管

**条款**：登记 / 血缘 / 权限 / 质量四件套是接入动作的**副作用**，不是后续补办的治理任务。L0 登记必达、永不阻塞 —— 识别失败也先入账再补。

**违反后果**：数据变成「一堆文件」而不是资产。四件套一旦允许后补，就永远有一批数据没有 —— 而没登记的数据在盘点里查不到，账实相符无从谈起。

**判据**：
- 接入路径上任一环节解析失败，档案仍然产生 L0 记录；
- 每次盘点后五数守恒等式自动核算成立：**发现 = 入账 + 待确认 + 失败 + 无变更**；
- 源侧删除后档案标记「失联」而非消失。

**强制点与现状**：接入引擎的登记必达路径 + 盘点收口的守恒核算。**E1** —— 登记侧有实现（`collector/service.go:184` `writeDataset`），但血缘 / 权限 / 质量三项未逐项核实。

**覆盖缺口（必须写明，否则这条会被过度信任）**：

五数守恒只证**账内一致**，不证**账实相符**。等式左边的「发现」本身可能不全 —— 权限不足、分页截断、超时都会导致漏发现，而**漏掉的东西不在任何一个数里**。要真正做到账实相符，需要再加一道发现完整性校验（与源侧总数对账）。当前无此校验。

**另一处需定义**：L0 必达与「纳管完成」是两件事。档案分级 L0 找得到 → L1 看得懂 → L2 筛得准 → L3 搜得深，但「L2 以上才可进入生产消费」这类准入线尚未定义。

**虚拟化例外**：联邦直查拿不到完整四件套 —— 血缘只到「查了哪个源」，质量无法离线分析，权限依赖源系统 ACL。**它的治理强度实际更弱，不得按同等强度承诺。**

**适用**：10 数据工程 · 40 领域包

---

### I-4 观测 ≠ 实体

**条款**：观测（Observation）不可变、各自携带来源与可信度；实体（Entity）是归一结论、**可推翻**。任何模态的观测都不得直接覆盖写入实体属性。

**违反后果**：这是八条里唯一**一旦违反就无法回退**的条款。观测被覆盖写进实体后原始证据丢失，之后无论发现误合并还是想换归一算法，都回不去 —— 因为重算所需的输入已经不存在。其余七条违反了都还有补救路径，这条没有。

**判据**：
- 观测表只追加，无 UPDATE 权限；
- 任一实体可枚举其全部支撑观测，每条带来源与可信度；
- 存在「拆分实体」操作：执行后观测集不变、实体重算。

**强制点与现状**：**E0** —— 这是核定后从 E1 下调的一条，且成因与原记录不同。

原记「观测表是否只追加、有无拆分操作未核实」。核实结果：**表结构完全正确。** `property_observation`（`cognitive-ontology/store/sqlite/migrate.go:391`）是 `id AUTOINCREMENT` 追加式，带 `(entity_id, prop, observed_at)` 时序索引，与持权威值的 `property_cell`（`:373`，主键 `(entity_id, prop)`，带 `revision`）严格分离。**设计层面 I-4 是成立的。**

真实缺口是两条：

1. **观测表建了但没人写。** 全仓 grep `property_observation` 只命中建表语句，**无任何 INSERT 路径**。入库侧走 `ObservationStore` 接口，而唯一实现是 `MemoryObservationStore`（`factingestion/ledger.go:128`）—— 进程重启即全部丢失。这意味着生产环境**没有任何持久化的支撑观测**，因此「实体可拆分」不成立：拆分需要原始观测，而原始观测只在内存里活过一次。
2. **拆分操作本身不存在。** 全仓无拆分实体的入口。候选状态里的 `superseded` 只表达「候选被取代」，不表达「已合并的实体被拆回两个」。

**这两条合起来的后果是不可逆的**：在补上持久化之前，每一次自动合并都在产生无法回溯的既成事实。这是 I-4 被列为唯一不可逆条款的实际含义，也是全平台唯一「越晚做代价越大」的缺口。

**升级到 E3 的条件**：观测持久化到 `property_observation` + 观测存储收回 UPDATE 权限 + 实现并测试拆分实体操作。

**实测边界必须分清两类归一**：

| | 确定性配对 | 概率裁决 |
|---|---|---|
| 判据 | 同源标识 + 时间戳可唯一确定 | 需多证据加权，存在阈值 |
| 例 | 同一文档的多个抽取片段归到同一事项 | 跨来源的同名主体是否同一实体 |
| 误合并风险 | 低（判据确定） | **高（阈值敏感）** |

**确定性配对的高对齐率不能为概率裁决背书** —— 两者难度差一个量级。**跨来源实体归一的误关联率是本条最关键的缺口**，且因后果不可逆，应是全平台最优先要拿到的实测数字。当前无此数字。

**适用**：10 数据工程 · 20 知识工程

---

### I-5 权威层不可变、检索层可重建

**条款**：权威层存对象最新态（不可变 changelog + merge）；检索层是**投影** —— 按查询模式建的多套索引。投影可推倒重建，**永不反向回写源**。

**违反后果**：失去「可控」。**如果你不能推倒任一索引并从权威层重建，你就不可控**，不管架构图画得多干净。反向回写更糟 —— 投影一旦成为事实来源，权威层就不再权威，两者分叉后无法判定谁对。

**判据**：
- 删除任一检索索引，可从权威层完整重建，逐条哈希一致；
- 任何进程对索引层的写入都不会修改权威层（权限层面隔离）。

**强制点与现状**：存储层的权限隔离（索引连接串无权限访问权威层写接口）。**E1** —— 权威层设计正确（`property_cell` 带 `revision`、`entity` 带 `content_hash` 与 `seq`），但**多引擎重建路径未实测**。

**同源条款**：本条适用范围不止检索索引。**任何从权威源编译出的派生物都遵守同一条** —— 包括投影出的知识图谱、Agent 工具集、视图绑定。判据统一：能否删掉重建、有没有反向回写路径。

**升级到 E3 的条件**：任一生产索引完成一次全量重建演练 + 哈希比对通过。

**适用**：20 知识工程 · 30 智能体工程（工具集是投影）

---

### I-6 写只经 Action

**条款**：一切写动作只能经本体 Action 漏斗（校验 → 权限 → 事务 → 审计）。大模型永不直接写库。**未在白名单声明的写动作，默认拒绝。**

**违反后果**：治理后门。自动化一旦能绕过漏斗，所有审计、权限、事务保证同时失效 —— 而且失效是静默的，事后无法从数据判断某条记录是否走过漏斗。

**判据**：
- 库写权限只授予 Action 执行器一个身份；LLM 调用链、Agent、Logic、Pipeline 均无直接写权限；
- 未声明的动作返回**拒绝**，不是允许。

**强制点与现状**：`CapabilityEngine.EvaluateAction`（`cognitive-backend/cognitive/capability_runtime.go:265`）。**E1，可切 E2。**

历史实现是开放边界 —— 未声明动作返回 `Allowed:true, Verdict:"not_declared"`，注释写明「默认允许」。**这是「有能力、无约束条款」最典型的失效形态**：契约里写着默认拒绝，代码里默认放行，且放行结果与正常放行无法区分。

已改为分级强制（`UndeclaredActionMode`，`capability_runtime.go:26-32`）：

| 模式 | 行为 | 用途 |
|---|---|---|
| `UndeclaredObserve`（`iota` 首值，**当前默认**） | 放行，但 `verdict=not_declared_observed`，回调 observer 采集 | 过渡期，**不得长期停留** |
| `UndeclaredEnforce` | `Allowed:false`，`verdict=denied_not_declared` | **I-6 目标态** |

**这是核定后需要上调的一条。** 旧记「默认值未知、P0」不准确 —— 默认值明确（Observe），且已有分级机制与双向测试（`capability_undeclared_action_test.go:80` 断言 Observe 得 `not_declared_observed`，`:104` 断言 Enforce 得 `denied_not_declared`）。这是全平台目前唯一一处「不变式强制点已按分级方案落地」的实现。

**但真实待决问题换成了三个更具体的**：

1. 生产环境当前跑在哪个 mode？无配置证据，启动日志不打印。
2. Observe 模式是否配了 observer？`undeclaredObserver` 为 nil 时不采集（`:355` 条件判断）—— **未配即纯放行且无记录**，是过渡期最差状态。
3. 「不得长期停留」**没有任何机制保证**：无超时、无告警、无 `action_contracts` 覆盖率门禁。**过渡态若无退出机制，它就是终态。**

**另一半尚未闭合**：写权限收口的身份侧。`ActionRequest`（`:448`）只有 `RunID` / `Action` / `Context` 三个字段，`CapabilityEngine` 无身份字段 —— **动作侧已有门，身份侧还没有**。当前所有裁决都是「这个动作在这个能力的契约里允许吗」，不是「这个人此刻有权做这个动作吗」。

**升级条件**：切 E2 需 Observe 采集出白名单 → 补齐 `action_contracts` → 调 `SetUndeclaredActionMode(UndeclaredEnforce)`。切 E3 需把强制落在类型系统上（执行器只接受携带 verdict 的入参）。

**适用**：20 知识工程 · 30 智能体工程 · 40 领域包

---

### I-7 人一票

**条款**：高风险动作自动推进到「建议已生成 / 暂存待批」即停，由人确认后生效。**审批记人** —— 审批记录中的身份必须是自然人，不得是系统或 Agent 身份。

**违反后果**：AI 自批自审。高风险动作若能自动生效，责任链断裂 —— 事后无法回答「谁批准了这件事」。对不可逆动作（对外发文、资金相关、数据删除）尤其致命。

**判据**：
- 每个动作类型声明风险级；
- 高风险执行路径必须先落「暂存待批」状态，无直达执行分支；
- 审批留痕含自然人身份。

**强制点与现状**：Action 闸门的 `approval_required` 裁决 + 审批留痕。**E1。**

已有：闸门支持 `hard_block` / `approval_required` / `precondition_unmet` 三类裁决，`ActionVerdict.Approver` 字段可声明审批人。

**未闭合的两处**：

1. `ActionVerdict.Approver` 只是**声明谁该审批**，不校验实际操作者是不是那个人 —— 因为 `ActionRequest` 里没有操作者身份。
2. 执行链只到意图记录，**没有执行回执与业务写回**，「已批准」与「已执行」之间是断开的。这导致 UI 容易把「意图已记录」显示成「已执行」，且审批的实际效力无法验证（批准了但没执行，系统看起来一样）。

**升级到 E3 的条件**：Action 真状态机（proposed → gated → approved → dispatched → executed → verified）+ 执行回执回流 + 审批留痕绑定已验证的自然人身份。

**共同缺口：人签门的吞吐从未被估算。**

平台内多处人签设计（高风险动作暂存、映射签字、发布审批、模型体检采纳）没有一处给出预计审批量。**门禁的有效性上限是它的吞吐能否匹配发生频率。** 量超过人能消化的水平时，实践中的结局是两种：阈值被调松，或签字变成橡皮章。**而橡皮章比没有签字更糟，因为它给错误提供了合法性背书。**

这一点在入库侧有具体数字支撑：信任分是三个因子的**乘积**，三个各自 0.8 的「良好」因子相乘得 0.512，落在待复核区间 —— 意味着复核队列会成为吞吐瓶颈。

因此本条附加一项强制要求：**任何新增人签门，必须在设计时给出预计审批量与超限时的降级策略。** 没有这两个数字的人签门不予通过评审。

**适用**：20 知识工程 · 30 智能体工程 · 40 领域包

---

### I-8 模态契约

**条款**：每个资产必须声明它支持的模态、以及**模态缺失时的降级语义**。评测集必须按模态域分桶。

**违反后果**：平台的输入形态是异构的 —— 结构化库表、长文档、图像、时序、地理、向量。这条不成立时有两个后果：

1. **Logic 在模态缺失时行为未定义** —— 某类来源当期没有数据（附件缺失、某系统未接通），条件求值是报错还是走降级分支？未声明就是运行时开盲盒。
2. **飞轮失去定位能力** —— 缺口分析要能定位「哪一类数据不足」，**前提是评测按模态域拆分**。评测不分域，域间落差算不出来，缺口就只能是一句话而不是可执行的补数指令。

**判据**：
- 每个资产的包元数据含 `modalities` 与 `degradation` 两字段，非空；
- 评测集报告按模态域分列，可输出域间落差；
- Logic 条件在模态缺失时走已声明分支，不抛未捕获异常。

**强制点与现状**：**采集侧 E2** —— 这是核定后从 E0 上调的一条。`EvidenceLocation`（`supplyruntime/types.go:162`）为六种模态各设独立锚点字段：

| 模态 | 锚点字段 |
|---|---|
| 网页 | `CSSSelector` |
| 结构化 API | `JSONPath` |
| PDF / 图像版面 | `PageBBox` |
| 音视频 | `TimestampRange` |
| 表格 | `CellRef` |
| 纯文本 | `TextSpan []int` |

且 `hasAnchor`（`validator.go:119`）强制至少命中一种，否则候选无法交接。**模态在证据层面已是契约，不是约定。**

**仍缺的是降级语义**：`degradation` 字段在领域包格式中不存在，装载期无校验。评测按模态域分桶亦未统一要求。

**升级到 E3 的条件**：包格式加 `modalities` 与 `degradation` 字段 + 装载期校验非空 + 存量领域包回填。

**适用**：全部五格（本条是横切轴，不是某一格的条款）

---

## 2. 冲突裁决

不变式之间会打架。**冲突必须预先裁决并写死，否则实现时各自解释，等于没有不变式。**

### 2.1 I-1 统一信封 vs I-3 L0 必达

**冲突**：解析失败时拿不到完整信封（无事件时间），但 L0 要求先入账。

**裁决：I-3 优先。** 信封字段分两级 —— **身份级**（来源标识、内容哈希、采集时间、租户）任何情况必须有；**语义级**（事件时间、序号、schema 版本）允许缺失，缺失时档案标 L0 并记 `envelope_incomplete`。

**理由**：找不到的数据无法补救，信封不全的数据可以事后补。

**注意**：租户被划入身份级，因此「解析失败」不构成 tenant_id 缺失的正当理由。

### 2.2 I-2 引用不复制 vs I-5 可重建

**冲突**：媒体只存引用，那么源侧媒体被删除后，本体里的引用悬空 —— 重建时拿不回内容。

**裁决：引用完整性不由本体保证，由资产档案保证。** 接续 I-3 的「源侧删除标失联不删账」：档案保留记录并标失联，本体侧引用同步标记失效但不删除。**重建的定义是「重建索引」，不含「重建媒体内容」。**

**遗留**：媒体保留策略（多久、谁负责）当前未定义。

### 2.3 I-6 写只经 Action vs 数据管道吞吐

**冲突**：实例化管道每秒可能写入大量对象，逐条过 Action 漏斗（校验 + 权限 + 事务 + 审计）会成为瓶颈。

**裁决：管道走 Action 的批量形态，不豁免漏斗。** 批量动作类型单独声明、单独授权，审计粒度可以是批而非条，**但不允许存在绕过漏斗的直写路径**。

**理由**：一旦为性能开一个旁路，这个旁路会成为所有后续例外的先例。

### 2.4 I-7 人一票 vs 信任闸门自动放行

**冲突（本轮核定新增）**：入库侧信任闸门在 `trustScore ≥ 0.85` 时直接把实体置为 `LifecycleActive`（`factingestion/trustgate.go:41`）—— 一条自动抽取的事实可以在无人参与的情况下进入 active 态。这与「置信度只作裁决输入，不作准入阈值」存在张力：此处置信度事实上成了准入阈值。

**裁决：待产品决策，不得默认沿用。** 两个方向二选一：接受这一设计并修改条款表述，或保持条款并要求 active 必须经人工。**当前状态是条款与实现不一致，必须显式收口。**

---

## 第二部分 · 运行契约三件套

平台的五层能力 —— Context / Query / Logic / Action / Governance —— 构件都有，但**没有一条契约把它们串成一轮可审计的运行**。本节定义那条契约。

### 0. 为什么这是多个断点的共同根因

三项能力紧邻排列，它们不是三个独立缺口，而是同一件事的三个层面：

```
AuthorizationSnapshot  ← 谁在运行（身份·租户·角色·权限），一次冻结
        ↓ 注入
RuntimeEnvelope        ← 本轮运行的可见范围·作用域·预算·trace_id
        ↓ 装填
Context Profile        ← 系统确定性装填的上下文（必须由此来，不得由 Prompt 来）
        ↓ 供给
Query / Logic / Action 层的每一步共享同一份约束
```

**缺这三件，已有的构件无法形成治理边界**，只是功能点。具体到本轮核定出的三处：

- `EvaluateAction`（`capability_runtime.go:265`）收不到「这个请求的调用方是谁」—— 动作侧的权限检查靠契约声明，而不是运行时身份
- `Engine.Ask(ctx, query string)`（`reasoning/engine.go:71`）不接租户 —— 查询约束的 `TenantID` 永远是空值，而空值被放行
- `CapContextViewDef.Exclude` / `PIIPolicy`（`schema/capability.go:38-42`）声明在 schema 里，但投影函数只处理 `Include` / `Computed` —— 脱敏未执行

三个断点的修法各自不同，但**它们有同一个前提**：必须有一个在 HTTP 请求进入时就冻结的、贯穿全程的身份与可见范围对象。这就是 AuthorizationSnapshot。

### 1.1 AuthorizationSnapshot

**一次 Agent 运行开始时冻结，不可变，贯穿五层共享。**

```yaml
# 伪 schema，非实际 Go struct
authorization_snapshot:
  snapshot_id: string           # 与 trace_id 绑定，可审计
  principal:
    identity_ref: string        # 已验证的身份标识（来自 token，不接受请求正文覆盖）
    tenant_id: string           # 租户（不允许空值，不允许 default 兜底）
    org_id: string
    roles: [string]
    permissions: [string]
  context_visibility:           # 本次运行可见的范围
    entity_types: [string]      # 可查的对象类型（空=全部可见）
    property_excludes:          # 属性级排除（接 ContextView.Exclude）
      EntityType: [property]
    pii_policy: masked|redacted|omit
  action_scope: [string]        # 可执行的动作类型列表（空=按能力契约裁决）
  tool_scope: [string]
  query_scope:
    max_depth: int
    limit: int
    reject_empty_tenant: true   # 空租户直接拒绝，不兜底
  model_release: string         # 当前激活的 ontology/domain release
  captured_at: timestamp        # 冻结时间
```

**三条红线，不可妥协：**

1. `tenant_id` / `roles` / `permissions` / `model_release` **只能来自服务端验证后的 token**，不接受 Prompt 正文、请求 body 字段、或 LLM tool 参数传入的值 —— 这些路径均不可信
2. **Agent 不得自己扩大 query_scope** —— 范围由 Snapshot 在运行前冻结
3. **空 tenant 直接报错**，不兜底为 `default`

关于第 3 条，本轮核定有一处需要修正旧记录：**代码不做 `default` 兜底，是保持空串。** 区别有意义 —— 兜底 `default` 会让查询命中一个名为 default 的租户（大概率无数据，症状明显易发现）；保持空串则触发放行分支，**返回全部租户数据**。后者更危险，因为它不报错，症状是「查得到」而不是「查不到」。

### 1.2 RuntimeEnvelope

**包裹 Snapshot + 本次运行的技术元数据。**

```yaml
runtime_envelope:
  trace_id: string              # 系统生成，本轮所有 trace 共享
  run_id: string
  snapshot: AuthorizationSnapshot
  scenario_ref: string          # 当前场景/能力引用
  focus_objects: [ObjectRef]    # 本轮关注的业务对象（页面/任务上下文）
  budget:
    max_tokens: int
    max_depth: int
  started_at: timestamp
```

每次 Agent 运行都必须有这个 Envelope，且**必须由系统注入，不由调用方提供**。

### 1.3 Context Profile

**系统在每轮运行开始时确定性装填的上下文层，不由 LLM 决定。**

Context 不是「多塞一些 Prompt」，而是**可编译、可审计的上下文切片**：

| 层 | 内容 | 来源 | 确定性 |
|---|---|---|---|
| 身份 Context | principal / tenant / role | Snapshot（已验证 token） | 是 |
| 对象 Context | focus_objects 的当前属性 | 查询面（受 query_scope 约束） | 是 |
| 场景 Context | 能力声明的必需知识摘要 | 领域包 | 是 |
| 证据 Context | 检索到的相关片段（带证据引用） | 查询面 + 检索引擎 | 受限 |
| 推理 Context | LLM 主动探索 | Agent 自主 | 否（范围受 Envelope 限制） |

**Context 与 Query 必须分开。** Context 是「系统替你准备好的」，每条消息都一致触发，不需要 LLM 判断要不要取；Query 是「Agent 主动去探索的」，只能在 Envelope 允许的范围内。把两者混在 Prompt 里就等于把确定性部分委托给了 LLM。

### 2. 它如何修掉已确证的三个断点

#### 断点 A：租户不进查询计划

**当前路径**（三段代码合起来构成一条完整的越界路径）：

```
HTTP handler → AskRequest{TenantID: "t1"}     ← cognitive/ask.go:53  有租户
  → AskService.Ask
  → Engine.Ask(ctx, req.Query)                ← reasoning/engine.go:71  签名只接 query，身份被丢弃
  → oag.Constraints{PermissionScope, LifecycleStates, Limit}
                                              ← planner.go:202 / engine.go:406  两处都不填 TenantID
  → tenantAllowed(entityTenant, "")           ← oag/service.go:235  空租户无条件 true
  → 全部租户实体可见
```

三段的确证行号：

```go
// cognitive-backend/cognitive/ask.go:52
type AskRequest struct {
    TenantID string `json:"tenant_id"`
    UserID   string `json:"user_id,omitempty"`
    Query    string `json:"query"`
}

// cognitive-backend/reasoning/planner.go:202
constraints := oag.Constraints{
    PermissionScope: oag.ScopeAgentDefault,
    LifecycleStates: []registry.LifecycleState{registry.LifecycleActive},
    Limit:           20,
}
// reasoning/engine.go:406 —— 同样三个字段，同样无 TenantID

// cognitive-ontology/oag/service.go:235
func tenantAllowed(entityTenant, requestTenant string) bool {
    return requestTenant == "" || entityTenant == requestTenant
}
```

并且 `validateQueryConstraints`（`oag/service.go:51`）只校验 `PartialResultPolicy` 与 `Consistency` 两项枚举，**不校验 TenantID**；`normalizeRequest`（`:65`）对 TenantID **无默认值处理**（保持空串）。因此没有任何一层会对空租户报错。

**后果**：经 AskService 发起的每一次本体查询，都在跨全部租户检索。这不是「缺少一个字段」，是**多租户隔离在读路径上事实上不存在**。

**修复后路径**：

```
HTTP handler → 验证 token → AuthorizationSnapshot{TenantID: "t1"}
  → RuntimeEnvelope → Engine.Ask(ctx, query, envelope)
  → 查询计划从 envelope.Snapshot 取 TenantID
  → oag.Constraints.TenantID = "t1"（非空才继续）
  → tenantAllowed 空租户直接拒绝
```

`Engine.Ask` 签名从 `(ctx, query string)` 改为 `(ctx, query string, envelope RuntimeEnvelope)`。**过滤链路的下游已经就绪**：`registry.EntityFilter.TenantID` 是租户隔离的唯一入口，且 `entity` 表已有 `idx_entity_type_tenant`（`migrate.go:354`）—— **索引层面已准备好，缺的只是把值传下去。**

#### 断点 B：Context exclude / pii_policy 未执行

**当前**：`CapContextViewDef` 声明了 `Exclude` 与 `PIIPolicy`（`cognitive-ontology/schema/capability.go:38-42`），投影函数 `projectContext`（`cognitive-backend/cognitive/capability_runtime.go:223-260`）逐行只读 `Include`、`Computed`、`Policy` 三段，**两个字段被完整忽略**。全仓 grep `PIIPolicy` 仅命中 schema 一处声明。

**后果分三层，逐层加重**：

- 声明了 `Exclude` 的属性，只要不在 `Include` 里，事实上也不会进上下文（投影是白名单驱动）—— 多数情况下不会真的泄露；
- 但若某属性**同时**出现在 `Include` 与 `Exclude`（作者用 Include 声明大类、Exclude 剔除敏感项），该属性会被投进上下文 —— 这是真实泄露路径；
- `PIIPolicy` 完全无执行，**声明 masked 不产生任何掩码行为**。上层会按已脱敏的假设使用数据。

**这比「未声明」更危险，因为它通过了 schema review。**

**修复**：投影函数从 `Snapshot.ContextVisibility` 取 `PropertyExcludes` 与 `PIIPolicy`，在投影时过滤并脱敏。**验证手段**：加自动测试，证明声明了 exclude 的属性字段在 LLM 输入中不存在；`masked` / `redacted` / `omit` 三态各有断言。

#### 断点 C：审批身份无法绑定

**当前**：`ActionRequest`（`capability_runtime.go:448`）只有 `RunID` / `Action` / `Context` 三个字段，执行链只到意图记录，没有执行回执。即使闸门裁决 `approval_required`，批准记录里也没有绑定「哪次 Snapshot 的 principal 批准了」。

**修复**：Action 执行链引用 `envelope.trace_id` + `snapshot.snapshot_id`；审批留痕写入 `principal.identity_ref`，不写 `system` 或 Agent 身份。

### 3. 当前状态与迁移顺序

| 组件 | L | E | 说明 |
|---|---|---|---|
| AuthorizationSnapshot | **L0** | E0 | 类型不存在；这是其余断点的前置依赖 |
| RuntimeEnvelope | **L0** | E0 | 类型不存在 |
| Context Profile（分层） | **L0** | E0 | 概念存在，无实现 |
| 租户传入查询计划 | **L2a** | E0 | `Constraints.TenantID` 通道在，未接通 |
| Context exclude / pii 执行 | **L2a** | E0 | schema 有字段，投影未处理 |
| 空租户拒绝（非兜底） | **L2a** | E0 | 当前保持空串并放行 |

**迁移顺序**（每步可独立验证）：

1. **定义 AuthorizationSnapshot 类型** —— 其余所有改动的前置，本身不改任何行为
2. **HTTP handler 构造 Snapshot** —— 从 token 解析，空 tenant 报 401，不兜底
3. **`Engine.Ask` 接收 Envelope** —— 把 TenantID 传进查询约束；查询面对空 TenantID 返回拒绝
4. **投影函数实现 exclude / pii** —— 加自动测试（脱敏字段不出现在 LLM 输入中）
5. **Action 执行链绑定 Snapshot** —— 审批留痕写自然人身份；执行状态机接到 executed + 回执

**第 3 步内部有一个原子约束**：「传租户」与「拒绝空租户」必须同批上线。单独改后者会让所有现有查询立即失败（因为没人传租户），单独改前者则漏洞仍在。

### 4. 红线：不得从外部注入的字段

**这是运行契约最重要的安全边界，必须在第一步就设计进去，否则后面每加一个新功能都是潜在绕过路径。**

禁止任何外部来源（请求正文、Prompt、LLM tool 参数、URL 参数）提供以下值：

| 字段 | 原因 |
|---|---|
| `tenant_id` | 调用方不可自称租户；必须由服务端从 token 解出 |
| `roles` / `permissions` | 同上 |
| `model_release` | 客户端不可选择激活哪个版本的本体；这是服务端部署决策 |
| `action_scope` 扩大 | Agent 不能给自己授予额外能力 |
| `query_scope` 扩大 | Agent 不能绕过深度 / 数量限制 |
| `pii_policy: omit` | 脱敏策略必须来自能力声明，不由请求决定 |

**检测方式**：如果这些字段出现在任何对外的 API request body schema 中，**那条 API 就是一个绕过路径**。

### 5. 运行契约与不变式的关系

| 不变式 | 运行契约的支撑 |
|---|---|
| I-1 统一信封 | Envelope 里的 `trace_id` 是信封的顶层标识 |
| I-3 接入即纳管 | Snapshot 里的 `tenant_id` 决定「谁的资产」，是四件套的前提 |
| I-4 观测≠实体 | Snapshot 版本锁定使「哪个版本的本体」有唯一答案 |
| **I-6 写只经 Action** | Action 侧从 Snapshot 取 principal，才能判断「有权写」—— **这是动作强制点的身份前提** |
| **I-7 人一票** | 审批记录必须绑定 `principal.identity_ref` 才是「记人」 |
| I-8 模态契约 | 模态降级语义从 Snapshot 的 `ContextVisibility` 决定 |

**运行契约不是一个独立模块，是不变式能达到 E3 的前提。** I-6 当前无法到 E3 的原因正在这里：身份侧的 Snapshot 不存在，闸门裁决时拿不到可信的调用方身份。

---

## 第三部分 · 强制等级现状与本格缺口

### 1. 不变式强制等级按单元记，不按条目记

**同一条不变式在不同单元的强制程度不同，按条目记单一 E 级会掩盖差异。** 逐单元核定结果：

| 不变式 | 采集 | 入库 | 本体 | 能力 | 查询 |
|---|---|---|---|---|---|
| I-1 统一信封 | E1（无 tenant） | — | — | — | — |
| **I-2 结论必带证据** | **E2（校验器强制）** | E1 | — | — | E1（Evidence 可选） |
| I-3 接入即纳管 | E1（仅登记可核实） | — | — | — | — |
| **I-4 观测≠实体** | — | **E0（观测不持久）** | — | — | — |
| I-5 权威层不可变 | — | E1 | E1 | — | — |
| **I-6 未声明即拒绝** | — | — | — | **E1→E2 可切** | — |
| I-7 人一票 | E1（confidence 字段） | E0（信任分自动置 active） | — | E1（Missing 显式） | E1 |
| **I-8 模态契约** | **E2（六模态锚点）** | — | — | — | — |

### 2. 为什么 E3 是零条

**所有强制点都是「调用约定」，不是「结构强制」。**

| 强制点 | 绕过方式 |
|---|---|
| 证据锚点校验（`validator.go:7`） | 不走采集控制器的 `Run` 流程 |
| Action 闸门（`capability_runtime.go:265`） | 新增执行路径时不调 `EvaluateAction` |
| 租户过滤（`oag/service.go:235`） | 绕过查询面直接调存储层 |

**要达 E3，强制必须落在类型系统上，而非落在流程顺序上。** 具体形态：

- 执行器只接受携带 verdict 的入参类型 —— 拿不到 verdict 就编译不过，而不是「忘了调闸门」
- 存储写接口只接受携带 `AuthorizationSnapshot` 的上下文类型
- 候选类型的构造函数强制要求证据锚点，无锚点无法构造出合法候选

这是 I-6 从 E1 升到 E3 的真正含义 —— **比切 Enforce 模式更根本**。切 Enforce 只是让「已经走到闸门的请求」被拒绝，不解决「根本没走到闸门」的路径。

**配套的 CI 检查**（结构强制的最低成本替代）：

- `reasoning` 与 `cognitive` 包不得直接 import 存储实现 —— 所有读必须经查询面，否则绕过租户与生命周期过滤
- 采集包不得直接 import 入库包的内部类型，只经接口交互
- 本体内核不得 import 任何业务框架包 —— 这条当前真实成立（直接依赖仅 `yaml.v3`）

### 3. 本格缺口清单

本格集中了两个 P0，且它们与 30 格的 P0 是同一个根因。

| 优先 | # | 现状 | 目标 | 机械判据 |
|---|---|---|---|---|
| **P0** | G4-2 | `tenantAllowed` 空租户无条件放行（`oag/service.go:235`） | 空租户拒绝 | 空 `TenantID` 时查询返回 `ErrInvalidConstraint`；两租户各一实体，A 查询不得返回 B 的实体 |
| **P0** | G4-1 | `Engine.Ask(ctx, query string)` 丢弃身份（`reasoning/engine.go:71`） | 身份贯穿查询链 | 签名接 Snapshot；`planner.go:202` 与 `engine.go:406` 均填 `TenantID` |
| P1 | G4-4 | 无 `AuthorizationSnapshot` 类型 | 入口一次冻结身份 | 类型定义 + 中间件测试；能力侧与查询面共用同一份 |
| P1 | G5-1 | 交接协议无 tenant_id（`supplyruntime/types.go:211`） | 写侧协议携带租户 | 加字段并设为必填；空租户交接返回 error |
| P1 | G3-3 | 动作请求无调用方身份（`capability_runtime.go:448`） | 裁决基于运行时身份 | 增加 `Principal` 字段；`Approver` 与实际操作者不符时拒绝 |
| P3 | G4-3 | `validateQueryConstraints` 不校验租户（`:51`） | 租户为必填约束 | 加入校验，四个测试文件补例 |
| P3 | G4-5 | `PermissionScope` 仅归一不校验（`:65`） | scope 与身份匹配 | 越权 scope 请求被拒 |

### 4. 三条必须知道的判断

**一、读侧无边界比写侧无边界更难发现。** 写侧越界留下脏数据，迟早被发现；读侧越界不留痕迹，**表现为「查得到」，而查得到从不被当成 bug 上报**。这是 G4-2 优先级应高于其表面复杂度（一行判断）的理由。

**二、`tenant_id` 保持空串比兜底 `default` 更危险。** 兜底会命中一个大概率无数据的租户，症状明显；保持空串则触发放行分支，返回全部租户数据且不报错。**红线在写侧被声明，读侧无人执行。**

**三、三处症状共同前提只有一个。** PII 未脱敏、Action 无身份、租户不下传 —— 症状不同，缺的都是「在请求入口冻结、贯穿全程的身份与可见范围对象」。**分头修补三处会得到三套不一致的实现。**

### 5. 一处侧信道

`matchesText`（`oag/service.go:239`）对实体的**全部属性值**做小写子串匹配：

```go
func matchesText(entity *registry.Entity, text string) bool {
    text = strings.ToLower(text)
    for _, value := range entity.Props {
        if strings.Contains(strings.ToLower(toString(value)), text) {
            return true
        }
    }
    return false
}
```

意味着敏感属性（身份证号、手机号）也参与文本命中。即使这些属性不在投影白名单里，攻击者仍可通过「查得到 / 查不到」推断其内容存在与否。**这是一条侧信道**，与 30 格的 `Exclude` 缺口性质不同但同源。

### 6. 本格的变更程序

不变式的变更走与本体变更同一套程序：**提案 → 影响分析（列出受影响的格与资产）→ 人审合并 → version+1，旧版本保留可查可回滚。**

理由与本体相同：它是依赖根。八条被全部五格引用，改一条的影响面是全平台 —— 所以它必须比普通文档更难改，且改动必须可追溯、可回退。

**新增不变式**须同时提交四条准入的逐条论证 + 强制点设计 + 五格责任矩阵的增列。论证不全的提案不予受理。

### 7. 五格 × 八条 责任矩阵

`●` 必须遵守并有强制点 · `○` 必须遵守，强制点在别处 · `—` 不适用

| | I-1 | I-2 | I-3 | I-4 | I-5 | I-6 | I-7 | I-8 |
|---|---|---|---|---|---|---|---|---|
| **10 数据工程** | ● | ● | ● | ● | — | — | ○ | ● |
| **20 知识工程** | ○ | ● | ○ | ○ | ● | ● | ● | ○ |
| **30 智能体工程** | — | ○ | — | ○ | ○ | ● | ● | ○ |
| **40 领域包** | ○ | ○ | ○ | ○ | ○ | ○ | ● | ● |

**读法**：每格必须为本行所有 `●` 写出强制点位置，为 `○` 写出它依赖哪一格的强制点。**空着即视为未遵守。**
