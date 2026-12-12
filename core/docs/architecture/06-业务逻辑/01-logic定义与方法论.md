# Logic 定义与方法论

> 日期：2026-07-04
> 范围：dintal-harvest `cognitive` + dintal-ontology `schema.LogicDef` — Logic 的定义、与对象/关系的联系、与 Skill 的分层、使用方法论、产品设计建议
> 状态：定义草案（脊柱已定，schema 缺口待落地）

---

## 0. 为什么写这篇

"Logic" 是当前产品最迷惑的概念。困惑的根源是：**Logic 同时被当成四种东西——规则、计算、决策、流程。** 在四者之间来回，就永远定义不清。

这篇文档立一根脊柱，把这四种统一起来，并回答三个连带问题：

1. **Logic 是什么**（契约 + 实现分离）
2. **Logic 与对象/关系什么关系**（跑在本体上）
3. **Logic 与 Skill 什么关系**（分层，不替代）
4. **怎么用 Logic**（识别 → 拆解 → 编码 → 触发 → 管理）

参照系是 Palantir——它的 Functions（代码）+ AIP Logic（编排）统一为"本体上的类型化可调用单元"，这正是我们要对齐的模式。但我们不照搬：Palantir 代码优先、AIP Logic 后补；**我们意图优先、代码是结晶产物**，对 AI 时代更顺。

---

## 1. Logic 是什么

### 1.1 一句话定义

> **Logic = dintal-harvest 层、跑在 Ontology 之上的「治理契约」：以业务决策为颗粒度（Intent），契约与实现分离，参数外置，可人工覆盖，有生命周期与全链路溯源。它的实现（resolution）可以是智能推理 / 确定性表达式 / 模型，也可以下沉调用 DinTalClaw 的 Skill——但 Logic 始终在实现外包一层治理壳。**

拒绝把规则、计算、决策、流程当成四种 Logic。它们是**同一个 Logic 契约的四种 resolution**。

### 1.2 脊柱：契约优先于实现

一条 Logic 分两半：

```
契约（声明式，稳定，可被任何地方引用）
  Intent        —— 业务问题，一等真相，定义颗粒度
  Reads/Writes  —— 本体上的类型化 IO（EntityType.Property / RelationType）
  ParamsRef     —— 参数外置到配置表（结构≠参数）        ← 待补
  Strength      —— 约束刚性/出错代价（hard/firm/soft/advisory）
  Trigger       —— 触发声明（事件/定时/人工/AI）         ← 待扩
  Override      —— 人工覆盖口 + 审计                     ← 待补
  Scope         —— 适用边界（domain/unit/scenario）

实现（可变，可演进，引用方不感知）
  Resolution    —— reasoning / deterministic / hybrid / model / orchestrated / code
```

两条原则：

- **契约优先于实现**：先声明"判断什么"（Intent + 类型化 IO），再挑"怎么算"（resolution）。引用方只依赖契约。
- **渐进结晶**：同一条 Logic 从 `reasoning`（LLM 按 Intent 裁决，零门槛起步）→ `hybrid` → `deterministic`（稳定后结晶成廉价代码）。起步低门槛，成熟高性能。这就是 AI-native。

### 1.3 四层正交：形式逻辑性质是涌现属性

学术形式逻辑（命题/一阶/描述/道义/时态/模糊/概率…）不是要你二选一的枚举，而是四层正交轴组合后的涌现属性：

```
① 表达层 (你能说什么)
   Intent(NL) → Condition(命题:与/或/非) → Predicate over EntityType.Property(一阶) → orchestrated(高阶组合)

② 真值层 (真假怎么算)          ← 模糊/概率
   crisp(二值) | fuzzy(0-1 阈值) | probabilistic(置信度)

③ 情态层 (义务/时间/可能)       ← 道义/时态/模态
   deontic: Strength(hard/firm/soft/advisory)   ← 这就是道义逻辑
   temporal: Trigger + 时序算子
   modal: (认知模态，暂缺)

④ 裁决层 (谁来求值)
   reasoning | deterministic | hybrid | model | orchestrated | code
```

举例（同一契约，不同坐标）：

- **内控红线** = 命题结构 + crisp 真值 + deontic:hard + deterministic 裁决 → 落在道义逻辑
- **情报可信度研判** = 一阶谓词 + probabilistic 真值 + reasoning 裁决 → 落在概率逻辑
- **事件时序合规** = 谓词 + crisp + temporal 触发 + hybrid → 落在时态逻辑

我们不枚举 14 种学术逻辑，我们提供这四条轴。

### 1.4 现有 schema 对照

`schema.LogicDef`（dintal-ontology）已埋了大半脊柱：

| 脊柱字段 | 现有 LogicDef | 状态 |
|---|---|---|
| Intent | `Intent`（自然语言判断意图，一等真相） | ✅ |
| 类型化 IO | `Reads` / `Writes`（EntityType.Property / RelationType） | ✅ |
| Strength（道义） | `Strength`（hard/firm/soft/advisory） | ✅ |
| Resolution | `Resolution.Kind`（reasoning/deterministic/hybrid/model/orchestrated） | ✅ 缺 code |
| 命题结构 | `Condition.All/Any/Not` + `Predicate` | ✅ |
| Scope | `Scope`（domain/unit_ref/scenario） | ✅ |
| Supply（来历） | `Supply`（declared/expert/learned/sourced） | ✅ |
| 参数外置 | — | ❌ 缺 ParamsRef |
| 人工覆盖 | — | ❌ 缺 Override |
| 触发轴 | `TriggerOn`（仅事件） | ⚠️ 不完整 |
| 生命周期 | model_pack version | ⚠️ 无监控/回放/退役 |

`LogicType`（validation/calculation/inference/risk/trigger/constraint）是**功能分类**，降级为挂在脊柱上的一个属性，不是并列概念。

---

## 2. Logic 与对象/关系的联系

这是 Logic 区别于普通规则引擎的根本：**Logic 不在真空里判断，它跑在本体（Ontology）之上。** 输入输出都是对象和关系，不是文件和字符串。

### 2.1 OntologyModel 里 Logic 的位置

```
OntologyModel
├── EntityTypes   —— 对象类型（客户/订单/供应商/督查任务）
├── Relations     —— 关系类型（承办/隶属/派生）
├── Logic         —— 事理（判断单元）      ← 本篇主角
├── Actions       —— 行动（写回 + 副作用，SkillRef 指向 Skill）
└── EventTypes    —— 事件类型（触发源）
```

Logic 与其他四者全都有显式引用，不靠读者猜。

### 2.2 六种引用（全部有 schema 支撑）

| Logic 字段 | 指向 | 语义 | schema 证据 |
|---|---|---|---|
| `AppliesTo` | EntityType | 该事理作用于哪个对象类型 | `meta_registry_defs.go`：RefTarget=entity_type, N:1 |
| `Reads` | EntityType.Property / RelationType | 读哪些对象属性/关系 | `LogicDef.Reads []string` |
| `Writes` | EntityType.Property / RelationType | 写哪些对象属性/关系 | `LogicDef.Writes []string` |
| `Predicate.Fact` | EntityType.Property / RelationType | 命题谓词的事实来源 | `LogicPredicateDef.Fact` |
| `TriggerOn` | EventType | 何时触发评估（对象事件） | `trigger_on` |
| `ActionRef` | Action → SkillRef | 裁决后触发的行动（1:1） | RefTarget=action；`ActionDef.SkillRef` |
| `Scope.UnitRef` | Unit 实例 | 适用边界绑到具体单位实例 | `LogicScopeDef.UnitRef` |

一条 Logic 的完整生命：**被某对象的事件触发（TriggerOn）→ 作用于该对象类型（AppliesTo）→ 读对象属性和关系（Reads）→ 按 Intent 裁决 → 写回对象属性或关系（Writes）→ 触发行动（ActionRef → Skill）。**

### 2.3 Logic 也能生成关系

关系不只是 Logic 的读写对象，关系本身可以由 Logic 推导。`RelationDef` 有两个入口：

- `Discovery.Rule` + `ConfidenceThreshold` —— 按规则/置信度**发现**关系（概率真值，对应 §1.3 真值层）
- `Derivation.Rule` —— 按规则**派生**关系（确定性）

即：**"A 供应商 highly_coupled_with B 供应商" 这条关系边，可以是一条 Logic 的输出。** 这把 §上一轮讨论的 workspace 知识图谱和 Logic 打通了——图里的边可以是 Logic 算出来的，带 confidence，人确认后固化。

### 2.4 一张图

```
        EventType ──触发──▶ Logic ──作用于──▶ EntityType
                             │                    │
                    读 Reads │                    │ 实例
                   写 Writes ▼                    ▼
              EntityType.Property          Entity(实例) ──关系──▶ Entity
                  RelationType                    ▲
                             │                    │ Discovery/Derivation
                       裁决  ▼                    │ (Logic 生成关系边)
                          Action ──SkillRef──▶ Skill(DinTalClaw)
                             │
                         Effects(写回本体) + provenance(溯源)
```

---

## 3. Logic 与 Skill：分层，不替代

### 3.1 结论先行

Skill 和 Logic 不在同一层竞争。**Skill 是能力实现（怎么做，个人级，无治理），Logic 是决策契约（做什么，企业级，有治理）。治理，是二者的分界线。**

- Skill 像**个人工作习惯**：低摩擦、灵活、开放生态、概率性（LLM 驱动）、操作本地文件
- Logic 像**企业 SOP**：治理、审计、审批、确定性混合、跑在本体上

### 3.2 映射到我们的三层架构（非巧合）

```
DinTalClaw (Layer 2: 运行时)   ←—— Skill 活在这里
    · LLM/Tool/Skill/UI，低摩擦，概率性，能力实现载体
    │
dintal-harvest (Layer 1: 编排)  ←—— Logic 活在这里
    · 推理/调度/Gap，本体上做决策，有治理壳
    │
dintal-ontology (Layer 0: 知识平台) ←—— Ontology：Logic 的语义基座
    · 对象/关系/溯源
```

"Skill 操作本地文件，Logic 跑在 Ontology 上"——我们的分层逐字对上。这不是巧合，是架构本来的样子。

### 3.3 治理壳：Logic 如何包住 Skill

同一个能力，看它有没有那层治理壳：

- **裸 Skill**（DinTalClaw）：怎么处理一份 PDF，个人级，无审计、无审批、无参数治理、无血缘
- **Logic 调 Skill**（harvest）：同样处理 PDF，外面包了 Intent + Reads/Writes（本体 IO）+ Strength + Override + provenance

接缝就是 `ActionDef.SkillRef`：Logic 的 `ActionRef` → Action → `SkillRef` → DinTalClaw Skill。**Logic 的 `resolution=code/orchestrated` 实现体下沉到 Skill 层，但契约、治理、溯源留在 harvest。**

关键澄清：**治理是分界线，不是确定性。** 一条 `resolution=reasoning` 的 Logic 也是概率性的，它和裸 Skill 的区别不在"是否概率"，而在"外面有没有治理壳"。harvest + ontology 已提供这层壳（provenance、quality_state、审核不阻塞入库、action-ledger）。

### 3.4 我们已站在收敛点

行业趋势是"Skill 长出治理，Logic 长出生态"。对我们：

- **不需要让 Skill 长治理**——治理由 Logic 层提供，Skill 保持轻。比往 Skill 里塞权限控制更干净：治理不污染实现层。
- **Logic 长易用性我们已做**——`Intent`（自然语言）+ `resolution=reasoning` 就是"自然语言描述转 Logic"，业务人员一句话起步。

### 3.5 路由规则：能力该落哪层

| 判断问题 | 落点 |
|---|---|
| 决策后果是否可逆？ | 不可逆 → Logic（Strength=hard + provenance）；可逆 → 裸 Skill |
| 是否跨人/跨部门协作？ | 是 → Logic（workspace + 未来 RBAC）；否 → Skill |
| 数据是否需要统一语义？ | 本体数据 → Logic（跑在 Ontology 上）；本地文件 → Skill |

一句话：**在 Ontology 上做有后果的决策 = Logic；在本地帮人干活 = Skill。**

### 3.6 中间地带：个人规则（Workspace）与晋升路径

Skill 和 Logic 之间不是断崖，中间有一档现实存在的东西——**个人规则**。

Workspace 侧栏那个"规则（N）"，本质就是 **Skill 级的个人规则**：用户给自己的 Agent 定的行为偏好 / 自动化规则，workspace 私有、低摩擦、涌现式、自己用，**不进入组织治理体系**。它不是 Logic——没有 Intent 契约、没有 Strength、没有 provenance。

但它有一条**晋升路径**：当一条个人规则的业务价值够高（按 §4.1 四标准判断：变更频繁、要业务部门共同维护、出错代价大、和别的规则耦合），就值得给它"包一层治理壳"，升格为 Logic。这个动作对应产品上的 **Workspace 提案 → 治理台**：个人规则在 workspace 里被反复用、被验证，然后提案上升为全员约束的组织 Logic。

**这条晋升路径不是规则专属，是一个统一模式。** 我们在 workspace 存储层已经反复见到它：

| workspace 私有（本地、低摩擦、涌现） | → 晋升 → | 全局治理（约束、审计、全员） |
|---|---|---|
| 个人规则 | | 组织 Logic |
| 临时同义词（字段定义上顺手加的） | | 本体同义词 |
| workspace 认知标注（biz/分类/描述） | | 本体级语义 |

三者走的是同一条路：**本地涌现 → 提案 → 全局固化。** 这也和知识分层模型同构：

- **个人规则 ≈ 个人图谱**——涌现式、轻确认、自己用
- **组织 Logic ≈ 组织知识**——FDE 裁决、全员约束、有治理

所以 Workspace 是"产生地"，治理台是"固化地"。个人规则、同义词、认知，都在 workspace 里低成本涌现，够格的再包治理壳、晋升到全局。**低摩擦的涌现和高治理的约束，靠这条晋升路径衔接，不必二选一。**

---

## 4. 怎么用 Logic（方法论）

知道 Logic 是什么，和知道怎么用 Logic，是两回事。这一章是"怎么用"：识别 → 拆解 → 编码 → 触发 → 管理。不绑定行业。

### 4.1 识别：不是所有规则都值得变成 Logic

规则的抽象阶梯（低→高）：人脑经验 → 纸面 SOP → Excel 公式 → 工作流自动化 → **Logic 引擎** → AI + Logic。不是每条规则都要爬到 Logic 层。

四个判断标准：

| 标准 | 用 Logic 的信号 |
|---|---|
| **变更频率** | 一月改好几次 → 外化成可配置 Logic；一季度一次 → 代码/Excel 够 |
| **维护者是谁** | 业务部门要参与调整 → Logic 语义化才有意义；只有开发者改 → 代码 |
| **出错代价** | 涉及合规/资金/安全 → 需要 Logic 的审计治理（Strength=hard）；可逆 → 轻量 |
| **规则间耦合** | A 输出是 B 输入、C 可覆盖 A → 需统一 Logic 框架管理；彼此独立 → 散着无妨 |

**关键：不在于规则"重不重要"，在于"复不复杂"和"变不变"。**

### 4.2 拆解：颗粒度 = 一个业务决策

颗粒度是最关键的设计决策。两个反模式：

- **上帝函数**：整个流程一个巨型 Logic，改一个阈值怕崩全流程
- **逻辑粉尘**：每条 if-then 一个 Logic，组合一个决策要串几十个调用

**黄金标准（Decision Service 模式）：一个 Logic 对应一个业务决策 = 一个 Intent。** Intent 就是业务人员能命名的一个判断——"这个批次该不该接收？""这个供应商什么等级？"。**命不出一句 Intent，就是拆错了。**

两个检验法：

- **修改检验**：改一个阈值要动多个 Logic → 拆太细，该聚合
- **理由检验**：一个 Logic 有两个以上不相关的修改理由 → 该拆

**结构与参数分离**：Logic 定义决策**结构**（怎么决定），配置表存**参数值**（阈值/权重）。业务人员改参数不碰 Logic，开发者改结构不怕参数被覆盖。→ 对应 §5 的 ParamsRef 缺口。

### 4.3 编码：从业务语言到 Logic（四步）

1. **标注决策点**：流程图里每个菱形判断节点是候选 Logic。区分决策（要查资料、权衡多因素）vs 状态检查（看一眼就知道）。只有决策值得编码。
2. **定义输入输出**：对应 `Reads`（输入对象/属性）和 `Writes`（输出）。能说出"接收一个供应商对象和 90 天绩效，返回评分和等级"，编码就完成一半。
3. **归类规则性质**：
   - 约束规则（什么不可以）→ `constraint`/`validation` + Strength=hard，放 Action 前置校验
   - 推理规则（推导新信息）→ `calculation`，结构写代码、参数存配置表
   - 决策规则（选择行动）→ `inference` + 决策表 + resolution=deterministic
   - ECA（事件-条件-动作）→ `trigger` + TriggerOn + ActionRef
4. **处理例外和覆盖**：例外走优先级链（`Priority` + `on_conflict`），覆盖留审计（→ §5 Override 缺口）。**永远留人工覆盖口**，但覆盖必须记录：谁、何时、覆盖了什么、理由——既是治理要求，也是优化 Logic 的数据来源。

### 4.4 触发：什么时候让 Logic 跑

四种触发模式：

| 模式 | 语义 | 注意 |
|---|---|---|
| 事件驱动 | 对象属性变更即触发（TriggerOn） | 防级联循环：设级联深度上限 + 防抖 |
| 定时调度 | 按节奏批量（jobcenter/cron，全局层） | 输出写"建议类"对象，不直接改操作类对象 |
| 人工发起 | 人点按钮 | **评估与执行分离**：先算建议→展示→二次确认→才执行 |
| AI 发起 | LLM 理解意图后调用 | **继承用户权限**，不能调用户无权的 Logic |

实际是**混合模式**：录入（事件）→ 夜间汇总（定时）→ AI 检测异常生成研判（AI）→ 人审批（人工）。

选择原则：**越紧急越不可逆 → 越靠前触发（事件+人工确认）；越需沉淀汇总 → 越靠后（定时+AI）。**

注意：这里的"评估与执行分离""建议先入不直接改"和我们已有的**拟办"推荐不确认不保存"**、**"审核不阻塞入库（先 unverified）"** 是同一个原则，可直接复用。

### 4.5 管理：Logic 上线才是开始

- **版本控制**（语义化）：大版本（决策逻辑重构）/ 小版本（新增分支）/ 补丁（参数调整）。结构参数分离后，补丁不动代码。
- **历史场景回放**：拿上季度真实案例批量喂 Logic，对比人工判断。不一致的逐条分析：是 Logic 更合理（以前人判错），还是 Logic 遗漏条件（规则要补）。比抽象测试用例更能让业务信任。→ 扩展现有 `LogicDryRunService`（单条）为批量回放。
- **四维监控**：
  - 执行健康度（有没有跑、报错、超时）
  - 决策分布（输出结果分布突变 = 输入或规则出问题）
  - 人工覆盖率（持续 >30% = Logic 与实践脱节，要修订而非加规则）
  - 业务影响（实际效果）
- **退役审查**（每季度）：从不触发的、频率骤降的、覆盖率极高的僵尸规则，确认后清理。

---

## 5. 对产品的设计建议

方法论暴露了 6 个 schema/机制缺口。分两层落地。

### 5.1 契约层（先做，改 LogicDef）

| # | 缺口 | 建议实现 | 连带 |
|---|---|---|---|
| 1 | **结构参数分离** | LogicDef 加 `ParamsRef` → 指向参数配置表（**可以是 workspace 层可编辑数据**） | 补丁版本不动代码；业务人员在 workspace 改参数 |
| 2 | **人工覆盖 + 审计** | 加 `Override` 口，覆盖写 action-ledger（谁/何时/为何） | 复用现有 provenance/ledger |
| 3 | **触发轴显式化** | `TriggerOn` 扩为 `Trigger{mode: event/schedule/manual/ai}` + 评估执行分离标记 + 级联深度上限 | 复用拟办"推荐不确认不保存" |
| 4 | **补 code resolution** | `resolution.kind=code` → 指向 DinTalClaw Skill（经 ActionDef.SkillRef） | 完成实现谱系，对齐 Palantir Functions |

### 5.2 生命周期层（后做，随场景增量）

| # | 缺口 | 建议实现 |
|---|---|---|
| 5 | **历史场景回放** | 扩 `LogicDryRunService` 为批量回放 + 对比人工判断 |
| 6 | **四维监控 + 退役** | Logic 执行埋点（健康/分布/覆盖率/影响）+ 季度退役审查 |

### 5.3 与对象/关系的产品联动

- **Logic 编辑器以 Intent 起步**：业务人员先写一句 Intent（"这个批次该不该接收"），系统默认 `resolution=reasoning` 立刻可跑，稳定后引导结晶为 deterministic。降低门槛 + 渐进硬化。
- **Reads/Writes 用对象选择器**：不让用户手打 `EntityType.Property`，从本体对象/关系列表里选。类型化 IO 靠本体保证。
- **Logic 生成关系可视化**：`RelationDiscovery`/`Derivation` 产出的关系边（带 confidence）在 workspace 知识图谱里以虚线/低透明度展示，人确认后转实线（confidence→1.0）。打通 Logic 与 workspace 图。
- **颗粒度 lint**：编辑时提示"这个 Logic 有 2 个以上修改理由，建议拆分"（理由检验），做成 design-time 治理。

### 5.4 定位红线

- Logic 属 harvest 层，**禁止**在 harvest/ontology 里直接调 LLM——`resolution=reasoning` 的实际 LLM 调用由 DinTalClaw 框架完成，Logic 只持 Intent 与契约。
- Logic 的 `code`/`orchestrated` 实现体落 DinTalClaw Skill，harvest 只持 ref，不内嵌实现。
- Logic 参数外置到配置表/workspace，**禁止**把行业阈值硬编码进 Logic 结构。

---

## 6. 创建 Logic 的体验架构

前几章定义了 Logic 是什么、怎么用。这一章回答一个独立但关键的问题：**用户怎么把一条 Logic 造出来、养大、管起来**——即创建与治理的交互模型。

### 6.1 不做"Word 式填表"，做"渐进浮现"

一次摆满所有字段的静态表单是反模式：门槛劝退、早期没有 deterministic 结构可填、破坏结构参数分离、决策逻辑本是矩阵而非线性文档。正确的模型是**字段随成熟度长出来**：

```
起步：只有 intent 一行 + 选作用对象     ← reasoning 兜底,立刻能跑(建议态)
收紧：系统反向建议 reads/writes,补 strength/trigger
结晶：切决策表编辑器 + 参数表分离(resolution=deterministic)
上线：引擎接管 回放/监控/退役(定义之外)
```

门槛低在起点，结构长在过程。

### 6.2 一个入口，多个视图 —— 按 resolution 分化，不按 type 分

Logic 构建**不是一个大工具，也不是多个独立工具入口**，而是"统一入口 + 按实现形态分化的编辑器"：

- **入口按意图统一**：用户永远从"写一句判断"开始，不预选"我要建规则还是指标"（type 由意图推断，不该让用户先选）。
- **编辑器按 resolution 分化**：reasoning→会话、deterministic→决策表、orchestrated→编排画布、code→代码/Skill、model→模型绑定。它们是同一条 Logic 的"实现视图"，不是不同 App。

**硬原则：工具数量跟着 resolution 走，不跟着 type 走。** 按 type 分工具（规则/指标/分类各一个）会把统一契约切碎、重复造意图录入、让用户不知进哪个。

### 6.3 Logic 空间：Catalog 是家，创造就地长

现状风险：Catalog（浏览/治理）是统一的，创造（行动坊/决策表/画布）是分散的——两个世界断裂。根因是把"创造"当成离开 Catalog 去别处。修法是合成一个空间：

> **Catalog 是家。创造不是去别处，是在家里长出一条 draft，就地养大。** "新建"不传送到另一个世界，而是往 Catalog 加一条草稿态对象，原地打开编辑视图。创造和已有，是同一批对象的不同成熟度。

三个支点把分散缝成一体：

1. **契约头恒定**——Logic 详情页顶部永远显示"判断什么/读写什么/多硬/何时触发"。不管在哪个编辑器里，这根线始终在，把分散的实现视图缝成一页。
2. **编辑器是视图切换，不是切 App**——reasoning 会话/决策表/画布/代码是同一详情页的几个 tab，结晶=换视图，不离开这条 Logic 的页面。
3. **生命周期统一"新建"与"已有"**——Catalog 按成熟度着色（草稿 reasoning → 收紧 hybrid → 结晶 deterministic → 上线 live），新 Logic 就是一条草稿态条目，和老 Logic 同列，只是阶段不同。

信息架构：

```
Logic Catalog（唯一的家）
├── 过滤：域 / type / 成熟度 / strength
├── 每条 = 一个活对象，标着停在哪个阶段
├── [+ 新建] → 加一条 draft，打开详情页
└── 点任意一条 → Logic 详情页
        ├── 契约头（恒定：intent/reads/writes/strength/trigger）
        ├── 实现体（随 resolution 切视图：会话/决策表/画布/代码）
        └── 生命周期（上线后浮现：版本/回放/覆盖记录）
```

### 6.4 行动坊的定位：产房，不是户口本

AI 行动坊的体验本质就是"意图起步 + 建议态 + 人工确认写回"——它已解决了创建 UX 最难的一段。所以**不另造"Logic 编辑器"，复用行动坊当产房**：

- 行动坊 = 早期 Logic（reasoning 态）的编辑视图，从 Catalog 的"+ 新建"进，不是独立目的地。
- 但要划清：**行动坊是会话（一次性），Logic 是持久契约。** 现有 `confirmAiForgeProposal` 写回的是一次性候选，需扩成**写回一条 `resolution=reasoning` 的持久 LogicDef**——从"会话产物"升级为"治理资产"。
- 行动坊只覆盖阶段 0-1（起步+收紧）；阶段 2（结晶：决策表/参数表）和阶段 3（上线监控）在别的视图，不塞进会话。
- 命名建议：**界面名保留"行动坊"（对业务人员友好），Logic 作为它产出的统一概念**。不急着整体改名 "AI Logic"——界面（产房）与产物（Logic）是两层，且名字应跟着能力落地走，等 `logic_design` 场景做实再议。

### 6.5 支撑这套体验的后端契约

具体页面/交互是前端职责，本节只定后端必须暴露的能力：

| 体验需求 | 后端契约 |
|---|---|
| 新建即 draft | 支持"只有 intent 的半成品 Logic"落库（reasoning 态，不要求填满） |
| 意图即跑 | Intent 一存即可触发 reasoning（建议态），需"意图即跑"端点 |
| 契约头恒定 | 把契约字段（intent/reads/writes/strength/trigger）作为稳定投影暴露 |
| 视图切换不改契约 | 换 resolution 时契约字段不动，resolution 独立演进 |
| Catalog 按成熟度过滤 | LogicDef 记录 resolution 成熟度状态（draft/hybrid/deterministic/live） |
| Reads/Writes 对象选择器 | 暴露本体对象/属性/关系列表供前端选择 |
| 行动坊写回 Logic | `confirmAiForgeProposal` 扩出写回 LogicDef 的路径 |

---

## 7. 实战案例：华胜天成经营分析数字员工

前面都是定义和方法论。这一章拿一个**真实项目**验证——华胜天成的"经营分析数字员工"。它是一个 agent：读 12 份 Excel → 算 KPI → 按 5 板块生成 22 页经营分析 PPT。看似简单，恰好是判定"什么是 Logic、什么不是"的好靶子。

### 7.1 逐构件判定：不是所有东西都是 Logic

把这个 agent 拆开，用 §1 的定义硬套一遍：

| 构件 | 是不是 Logic | 判定理由 |
|---|---|---|
| **KPI 指标计算**（费毛比、同比变动、预算达成率） | ✅ **是**（最标准的一种） | calculation 型 Logic；读本体属性（合同额/毛利/费用），按公式算派生值；resolution=deterministic；参数外置在 `metrics_meta.json` |
| **费用报销审批**（同租户另一 agent：4 维分析 + 决策规则 → 审批建议） | ✅ **典型 Logic** | inference/decision 型；读业绩/预算/损益，出有后果的决策；Strength 偏 firm |
| **分析结论生成**（客户健康度、风险预警） | ⚠️ **弱 Logic** | 做判断的部分是 reasoning 型 Logic；纯叙述文字不算 |
| **PPT 模板**（配色/布局/22 页结构，`template.json`） | ❌ **不是** | 格式/渲染规格，不判断任何东西；是输出层，不是决策层 |
| **读 Excel / pandas 预处理**（`preprocess.py`） | ❌ **不是** | 数据搬运与执行引擎，是 Skill/工具，不是判断单元 |
| **整个数字员工 agent** | ❌ 不是单条 Logic | 是**编排（orchestration）**，见 §7.2 |

两个要点落地：

- **指标是 Logic**——读本体属性、按公式算、公式是结构、阈值口径是参数。这是 calculation 型 Logic 的教科书形态。
- **PPT 模板不是 Logic**——它是"怎么呈现"，不是"怎么判断"。agent 里不是什么都叫 Logic，格式、渲染、数据搬运都不是。

### 7.2 整个 agent = 编排，里面才分出 Logic / Skill / reasoning

对应 §1.2 的边界："流程不是 Logic 本身，流程里的判断节点才是 Logic。" 这个 agent 正是一条编排，串起三类东西：

```
读 12 份 Excel(Skill/工具) → 算 KPI(Logic·deterministic) →
    生成分析结论(reasoning·弱Logic) → 套模板出 PPT(Skill/渲染)
```

- **数据提炼层** = Skill（pandas 读算，零判断）
- **指标层** = Logic（deterministic，参数外置）
- **分析层** = reasoning（LLM 只读精简 JSON 生成结论）
- **渲染层** = 模板（格式，非 Logic）

这印证了 §3：一个 agent 是编排，Logic 是其中"做判断"的节点，Skill 是"干活"的实现，两者分层协作。

### 7.3 它已经独立收敛到"结构与参数分离"

最有说服力的一点：华胜天成的 `metrics_meta.json` 开头写着——

> `"_rule": "脚本只读本文件执行，不含业务知识；改映射/口径/BG 改本文件，不改代码"`

这**逐字就是 §4.2 / §5.1 的"结构与参数分离"**：

- `calculations` 里的 formula（费毛比 = 费用/毛利×100，带 guard）= **决策结构**
- `field_mappings` / `unit_conversion` / `bg_mapping` = **可变参数**
- `preprocess.py`（只读元数据执行）= **确定性 resolution 引擎**

华胜天成团队不是照着本定义做的，是被"结论与数据相反、上下文爆炸"的痛逼出来的，却一字不差走到了同一个原则上。**这说明 Logic 的定义不是书斋理论——真实项目在没有这套词汇时，已经自己长出了它的核心。**

### 7.4 同一个租户内，Strength 是分档的

这个案例还证明了 §3.6 的判断：治理强度是 per-Logic 的，不是 per-租户 的。同一个华胜天成租户里：

- **KPI 指标** → 后果软，算错了改个数，Strength≈soft
- **费用报销审批** → 动钱、要留痕、可审批覆盖，Strength≈firm

所以"个人轻 / 租户重"是错的粒度。**决定治理轻重的是每条 Logic 的后果（Strength），不是它属于个人还是租户。** 一个租户里轻重 Logic 并存，各按后果定治理强度。

### 7.5 这个案例教了什么

1. **agent ≠ Logic**：agent 是编排，Logic 是它里面做判断的节点。
2. **不是什么都是 Logic**：指标是（calculation），审批是（decision），PPT 模板不是（格式），读 Excel 不是（工具）。
3. **结构参数分离是真需求**：真实项目被痛逼着自己做到了，验证了定义。
4. **Strength 按后果分档**：同租户内轻重 Logic 并存，不按个人/租户一刀切。

---

## 8. 不做 / 边界

- **不枚举 14 种学术逻辑**——提供四层正交轴，形式逻辑性质是组合的涌现属性。
- **不做 LTL/CTL 工程时序验证**——非当前场景（政务/督查/制造决策），避免过度设计。
- **不让 Skill 长治理**——治理由 Logic 层提供，Skill 保持轻。
- **不把规则全爬到 Logic 层**——按 §4.1 四标准判断，简单/稳定/可逆的规则留在 Excel/代码。
- **不做上帝函数、不做逻辑粉尘**——颗粒度 = 一个业务决策 = 一个 Intent。

---

## 附：一句话记忆

> **Logic 是本体上一个「以业务决策为颗粒度、契约与实现分离、参数外置、可覆盖、有生命周期与溯源」的治理契约。Intent 定义它判断什么（也定义它多大），Resolution 决定它怎么算，参数表存它用什么阈值，Trigger 声明它何时跑，治理壳让它区别于裸 Skill。在本体上做有后果的决策就是 Logic；在本地帮人干活就是 Skill。**
