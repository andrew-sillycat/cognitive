---
title: 知识落锚 — 非结构化知识到本体的接入管线
version: v0.1
status: Draft
author: DinTal 架构组
date: 2026-06-29
designed_at: 2026-06-29
last_updated: 2026-07-17
---

# 知识落锚：把"读懂的文档"焊到本体骨架上

> 结构化数据走 [采集适配] → [本体入图]，把记录写成图上的实例。
> 非结构化文档（准则 / 制度 / 手册 / 合同）走**知识落锚**：把文本里的概念锚到本体类型，把条文编译成可执行规则，再经准入闸门进入三中心。
> 两条线最终汇入同一套本体 + 图谱。这条线补的是前者不覆盖的那一段。

> 上游已由[文档知识流水线](../文档知识流水线/README.md)正式定义：原始媒体 → 原生提取/OCR/Layout OCR/VLM → DocumentArtifact → SemanticUnit/知识候选。本文从“候选已经带有页码、bbox 与策略版本”开始，不再把 OCR、版面恢复和模型评估当作未定义的外部黑盒。

---

## 1. 核心主张

外部一篇 PDF/Word 准则，要变成 Dintal 能用的知识，必须跨过两道鸿沟：

```
   非结构化文档                         可执行的业务认知
   ┌──────────┐                       ┌──────────────────┐
   │ PDF/Word │  ① 提取（读懂）        │ 本体类型 + 属性    │
   │ 自然语言  │ ─────────────▶ 文本知识 │ 可执行规则         │
   │ 条文段落  │  ② 落锚（焊接）  ─────▶ │ scope / 版本边界   │
   └──────────┘                       │ 三中心入库 + 溯源  │
                                       └──────────────────┘
```

**① 提取**这一段，enterprise-kb 管线（Phase 1–5）已经验证：OCR → 文档结构（DOC/SEC/CLA/SEN）→ KOS 打标 → SU 装配 → 规则/概念/定义候选。产物是带 KOS 标签、可溯源到原文的**文本知识单元**。

**② 落锚**这一段，当前架构是**空的**。enterprise-kb 靠人工闸门替我们扛着：专家手工把概念对到科目、把条文读成规则、判断冲突和适用范围。Dintal 要产品化，缺的就是这一段的引擎。

一句话定调：**知识落锚不是"再写一个抽取器"，而是把抽取出来的文本知识，锚定到 [本体契约] 的类型骨架上、编译成 [本体引擎] 可执行的 Rule，并交 [认知中心] 准入闸门裁决。** 文本知识不落锚，就只是 RAG 语料（[知识上下文] 管），永远进不了可推理的图。

### 1.1 与"本体入图"的分界

| | [本体入图] | 知识落锚（本 section） |
|---|---|---|
| 输入 | 结构化记录（Delta 文件，已对齐字段） | 非结构化文档 + enterprise-kb 文本知识单元 |
| 处理 | identity 解析 + TrustGate 裁决 + 写图 | 概念锚定 + 规则编译 + scope + 冲突 + 闸门 |
| 产出 | 图上的 **实例**（Entity/Relation/Property 节点） | 本体 **类型 + 规则**（EntityType/Rule 候选）+ 知识/经验入库 |
| 落在哪层 | L1 实例 / L3 证据 | L0 元模型候选 / 知识中心 / 规则中心 / 经验中心 |
| 谁裁决 | TrustGate（事实可信度） | 准入闸门（规则是否适用、是否冲突、是否可执行） |

两者都不发明事实：本体入图裁的是"这条记录可不可信"，知识落锚裁的是"这条规则该不该进、对谁生效"。

### 1.2 上游边界：构建期管线的两支入口 + KOS 回路

> 本节据 enterprise-kb `D01_流水线设计_v5`（11 Stage）回填，修正初版把上游当成"一句话"的偏差。详见对账报告 `agent-collab/reports/2026-06-29-ekb-pipeline-对账.md`。

把"非结构化文档变成本体"当成一跳是错的。enterprise-kb 证明这一跳本身是一条 8 段子管线（采集→画像→结构化→KOS→标注→规则→数据要素→本体）。落锚要认两件事：

**(1) 本体的上游有两支入口，机制完全不同：**

| 入口 | 起点 | 机制 | 落锚消费的产物 |
|------|------|------|----------------|
| 结构化数据入口 | 数据库字段 + 语义标注 | 字段画像 → 对象草案（[采集适配] / T-027） | 字段级对象草案 |
| 非结构化文档入口 | PDF / 准则 / 制度 | OCR → 结构化 → KOS → SU → 规则提取（enterprise-kb 管线） | SU / 规则候选 / 概念 / KOS 标签 |

知识落锚主要接**非结构化文档入口**的出口。结构化入口走 [本体入图]，不重复。

**(2) KOS 不是一次性输入标签，是带迭代回路的工程步骤。** enterprise-kb v5 把 KOS 提为独立 Stage，并设 **KOS↔标注↔规则提取的迭代回路**：规则提取后检查标签分布，不收敛就回去局部修 KOS 框架，螺旋收敛（粗→细）。

因此落锚的输入**不能默认"KOS 已收敛完成"**。落锚要么消费一个已标 `kos_converged: true` 的批次，要么在概念落锚/规则编译阶段发现 KOS 标签分布异常（大量 SU 落不进格子、规则提取覆盖率低）时，把信号回流给上游 KOS 修正回路，而不是硬着头皮锚定一批分类还没站稳的知识。

```text
上游构建期（enterprise-kb 管线）          知识落锚（本 section）
  采集→画像→结构化                          ① 概念落锚
        ↓                                   ② 规则编译
  KOS 设计 ⇄ 语义标注 ⇄ 规则提取  ──收敛──▶  ③ Schema 反补
   （4↔5↔6 迭代回路，标签不收敛则回修）       ④ scope ⑤ 冲突 ⑥ 闸门 ⑦ 溯源
        ▲                                          │
        └──────── KOS 不收敛信号回流 ◀──────────────┘
```

---

## 2. 输入契约：enterprise-kb 管线产物

知识落锚不重做提取，它消费 enterprise-kb 构建期管线的产物。约定输入契约如下（字段名对齐 enterprise-kb `04_深度处理` 现有 JSONL）：

| 产物 | 文件 | 落锚用途 |
|------|------|----------|
| 收敛标记 | 批次级 `kos_converged` | 落锚准入前置：未收敛批次不进锚定，回流上游修 KOS |
| 文档结构 | `nodes.jsonl`（DOC/SEC/CLA/SEN）+ `relationships.jsonl` | 溯源链的叶子节点（SEN → 原文片段） |
| 语义单元 | `semantic_units.jsonl`（SU，带 core/supplement 边界） | 落锚的基本单位；一个 SU = 一次锚定决策 |
| KOS 标签 | `sen_kos_tags.jsonl`（P 维流程环节 / N 维规则性质） | 路由：RULE/PROHIBITION→规则中心，DEFINITION→知识中心，OPERATION→经验中心 |
| 规则候选 | `R01_规则定义.jsonl` + `R02_输入输出映射.jsonl` | 规则编译的源（自然语言 IF-THEN + 输入输出） |
| 核心概念 | `R03_核心概念.jsonl` | 概念落锚的源（待对齐本体类型/属性） |

> **红线**：这些是**候选**，不是事实。落锚管线的任何一步都不得把候选当成已生效知识直接对外应答（违反 R-05 / R-07）。

---

## 3. 七步落锚链路（总图）

```mermaid
flowchart TB
    IN["enterprise-kb 产物<br/>SU / 规则候选 / 概念 / KOS"]
    G1["① 概念落锚<br/>概念 → 本体类型/属性"]
    G2["② 规则编译<br/>NL IF-THEN → 可执行 Rule"]
    G3["③ Schema 反补<br/>缺字段 → 本体变更提案"]
    G4["④ Scope 标定<br/>租户/类型/时间窗/可否Agent执行"]
    G5["⑤ 冲突检测<br/>新规则 vs 规则中心存量"]
    G6["⑥ 准入闸门<br/>专家裁决 approve/reject"]
    G7["⑦ 溯源 + 回流<br/>结论→规则→SU→原文 / 使用信号反哺"]

    IN --> G1 --> G2 --> G3 --> G4 --> G5 --> G6 --> G7
    G3 -. 缺类型/属性 .-> ENG["[本体引擎] 影响分析 + 审批"]
    G2 -. 可执行 Rule 定义 .-> CON["[本体契约] Rule"]
    G6 -. 入库 .-> KC["知识中心 / 规则中心 / 经验中心"]
    G7 -. 回链 .-> LIN["[溯源治理] Lineage"]
    G7 -. 使用/纠错信号 .-> FW["知识飞轮"]
```

每一步对应一项当前缺口。下面逐步定义产出契约、落在哪个既有模块、Phase 归属。

---

## 4. ① 概念落锚（实体链接）— 最硬的缺口

**问题**：`R03_核心概念.jsonl` 里的"合同""履约义务""收入"是悬空文本，没有任何一步把它对齐到 [本体契约] 已存在的 EntityType / Property，缺失时也不提案新建。不落锚，后续规则引用的概念无处绑定。

**产出契约**：每个概念产出一条 `GroundingDecision`。

```yaml
grounding:
  concept_id: "C-contract"
  surface: "合同"
  candidates:                       # 解析器给出，按相似度排序
    - target: {kind: entity_type, ref: "Contract", score: 0.91}
    - target: {kind: entity_type, ref: "Agreement", score: 0.44}
  decision:
    status: anchored                # anchored | new_type_proposed | merged | rejected
    target: {kind: entity_type, ref: "Contract"}
    decided_by: expert | auto       # auto 仅当 score 高于阈值且无歧义
  evidence:
    su_ids: ["SU-0412"]
    sen_range: ["SEN-04-12-003"]
```

**解析方式**：L1/L2 用 [意图映射] 同款的本体索引（entity alias / property display label / semantic aliases）做候选召回——意图映射已经把本体编译成可匹配索引，落锚复用它，不另起一套。L3 只对候选窗口用 LLM 消歧，不让 LLM 看全本体。

**落在哪**：锚定结果写 [本体契约] 的 semantic.aliases（把"合同"登记为 Contract 的别名）；新建提案走第 6 步。

**Phase 1**：必做。这是入图的前提。

---

## 5. ② 规则编译 + 干跑验证

**问题**：`R01_规则定义.jsonl` 是自然语言 IF-THEN。[reasoning-semantics] 契约明确"executable rule evaluation，RAG 不定义/裁决规则"（R-07）。没人把"复核结果=通过 且 复核原因非空"编译成绑定 `CHECK_RESULT / CHECK_REASON` 的可求值表达式。

**关键约束**：规则编译的产物**就是 [本体契约] 的 Rule 定义**，由 [本体引擎] 的规则执行器执行。本 section 不造新规则引擎，只造"自然语言规则候选 → 本体契约 Rule"的编译器。

**产出契约**：

```yaml
rule_compiled:
  rule_id: "R-rev-001"
  source_candidate: "R01#23"        # 回指 enterprise-kb 规则候选
  bind:
    entity_type: "Contract"         # 已由第 4 步落锚
    when: "props.IDENTIFIABLE == true && props.COLLECTIBLE == true"
    then: {conclusion: "contract_recognized", value: true}
  execution: engine_only            # 对齐本体引擎 engine_only rules
  unresolved_refs:                  # 引用了本体还没有的属性 → 触发第 6 步 Schema 反补
    - "props.IDENTIFIABLE"
```

**干跑验证**：编译后不直接上线，先拿样本实例 dry-run——这正是 memory 里"孪生推演做规则验证对比工具"那条路线的落点。dry-run 输出"命中/未命中/求值报错"，报错（如引用了不存在的属性）回流到第 3 步。

**落在哪**：可执行 Rule → [本体契约]；执行与 dry-run → [本体引擎] 规则执行器；验证 UI → 孪生推演（T 系列规则验证工具）。

**Phase 1**：必做（先支持 `==/!=/&&/|| + 属性引用` 这一档表达式；复杂时序/聚合规则 Phase 2）。

---

## 6. ③ Schema 反向补齐（pipeline → 熔炉坊提案）

**问题**：规则引用了本体没有的属性（合同"是否可识别"`IDENTIFIABLE`），现在熔炉坊靠人手造骨架，pipeline 不会反向提议。落锚因此卡住。

**关键约束**：落锚管线**不直接改 L0 本体**（违反数据分层隔离：认知中心只产信号和建议，不直接改 L0/L1）。它只产出**本体变更提案**，交 [本体引擎] 做影响分析 + 审批门控，再由本体引擎执行写入。

**产出契约**：

```yaml
schema_proposal:
  kind: add_property
  entity_type: "Contract"
  property:
    name: "IDENTIFIABLE"
    type: boolean
    display_label: "是否可识别"
    supply_kind: derived            # 由规则推导，非采集
  reason: "规则 R-rev-001 引用但本体缺此属性"
  triggered_by: ["R-rev-001"]
```

**接缝**：提案进 [本体引擎] 影响分析（结构兼容性 / 身份影响 / 风险等级）→ "只新增属性、不影响 identity" 判为 `allow` → 进熔炉坊「知识建模」确认 → 本体引擎执行结构增量。整条链 [本体引擎] 已有，落锚只负责生成提案并回填 `unresolved_refs`。

**Phase 1**：做 `add_property` / `add_entity_type` 两类提案生成；级联改 identity 的提案 Phase 2（高风险，需 DataArchitect）。

---

## 7. ④ Scope / 版本边界标定

**问题**：规则带"生效时间、适用范围、是否允许 Agent 执行"，现在闸门手填、无结构。没有结构化 scope，CAS14 2017 版和 2024 版无法共存，reasoning 也无法只在边界内点火。

**产出契约**：

```yaml
scope:
  tenant: ["*"]                     # 或具体租户
  entity_types: ["Contract"]
  effective_from: "2018-01-01"
  effective_to: null                # null = 仍生效
  supersedes: "R-rev-001@2017"      # 版本替代链
  agent_executable: false           # 是否允许 Agent 自动执行（vs 仅人工参考）
```

**接缝**：[业务推理] 在规则求值前按 scope 过滤——只点火"租户匹配 + 类型匹配 + 在生效窗口内"的规则。`agent_executable=false` 的规则只作建议，不自动触发 [Action]。版本替代靠 `supersedes` 链，旧版规则不删除（保留供历史溯源），但默认不点火。

**Phase 1**：必做（scope 是"不敢点火"的根因；没有它整条线不能上线）。

---

## 8. ⑤ 冲突检测

**问题**：准入闸门要问"是否和现有规则冲突"，但这需要引擎能力：新规则候选 vs 规则中心存量，做**适用范围重叠 + 结论矛盾**检测。冲突中心现在是个 tab，引擎是空的。

**检测逻辑**：

| 维度 | 判定 |
|------|------|
| scope 重叠 | 两规则的 (tenant × entity_type × 时间窗) 是否相交 |
| 触发条件相交 | `when` 表达式是否存在同时为真的输入 |
| 结论矛盾 | 相交输入下 `then` 是否给出互斥结论 |

scope 不重叠 → 不冲突（天然分区，如不同租户）。scope 重叠且结论矛盾 → 进冲突中心，闸门必须裁决。

**落在哪**：检测引擎产出 `ConflictSignal` → 认知中心「知识治理 / 冲突中心」tab 呈现 → 闸门裁决（保留哪条 / 加 scope 区分 / 标记版本替代）。

**Phase 1**：做 scope 重叠 + 结论矛盾的确定性检测；语义近似冲突（措辞不同但实质矛盾）Phase 2。

---

## 9. ⑥ 准入闸门

这是 enterprise-kb Phase 5 那道闸门的产品化。落锚管线把前五步的产物聚成一个**裁决包**，专家在认知中心一次性裁决。

```yaml
admission_package:
  rule: {ref: "R-rev-001", compiled: true, dry_run: pass}
  grounding: [{concept: "合同", target: "Contract", status: anchored}]
  schema_proposals: [{kind: add_property, ...}]
  scope: {effective_from: "2018-01-01", agent_executable: false}
  conflicts: []                     # 第 5 步结果
  evidence: {su_ids: [...], sen_range: [...], doc: "CAS14"}
```

**裁决出口**：
- approve → 规则进规则中心、定义进知识中心、操作经验进经验中心，正式生效；schema 提案转交本体引擎执行。
- reject → 归档原因，写 `RejectedKnowledge`（供回流分析），不入库。

**接缝**：闸门 UI 与角色复用 [事实入库] 的审核流程 + [认知中心] 的角色定义，落锚不另造审批系统。

**Phase 1**：必做（裁决包组装 + approve/reject 出口）。

---

## 10. ⑦ 溯源贯通 + 回流进化

**溯源**（缺口 6）：运行时一条结论 → 命中规则 → SU → 原文段落 的回链要打通。落锚在入库时就把 `rule_id → su_ids → sen_range → doc` 这条链写进 [溯源治理] Lineage，使 [business reasoning] 给出的每条规则结论都能一路回钻到准则原文。这是闸门审计和"可信"的根。

```
结论(reasoning trace) → 命中 Rule(R-rev-001) → SU(SU-0412) → SEN(原文片段) → DOC(CAS14)
```

**回流**（缺口 7）：规则上线被用之后，使用/纠错信号反哺。对齐核心约束里的"知识运行学习飞轮"：

```
规则被引用/被纠错 → OperationalSignal → 调整规则置信度 / 标记待复审 → 进知识飞轮
```

低置信或高频被纠错的规则，自动回到准入闸门复审。这是"声明式事理 + 自进化"那半截的落点。

**Phase 1**：溯源回链必做（无回链则闸门无法审计）；回流进化 Phase 2（先让规则能上线、能溯源，再谈自进化）。

---

## 10A. 产物双层：原子规则（L1）+ 流程能力（L2）

> 据 enterprise-kb Stage 10「流程推导」回填：构建期管线在规则之上还有一层产物，落锚此前只写了 L1。

落锚的产出不止"单条规则"。enterprise-kb 把它分两层：

| 层 | 来源 Stage | 本质 | 落锚产物 | 入库去向 |
|----|-----------|------|----------|----------|
| **L1 原子规则** | S6 规则提取 | IF 条件 THEN 结论（单点判断） | 可执行 Rule（§5） | 规则中心 |
| **L2 流程能力** | S10 流程推导 | 为达成业务目标，多个判断/动作怎么串 | Capability 骨架草案 | [业务能力运行时] |

S10 的机制：从判断规则（KOS-N-01）推 **Gateway 网关**、从操作规则（KOS-N-04）推 **Activity 活动**，编排成序列流。enterprise-kb 要求"BPMN 层与 KG 层对齐"——即流程图每个节点都对应图谱上一条显式规则边。

**L2 复用 L1 的全套落锚机制**（概念锚定、scope、冲突、闸门、溯源），区别只在产物是**一组相互依赖的 Logic + 一个 Capability 定义**，而不是单条 Rule；闸门裁决也升一级——不是"这条规则进不进"，而是"这套业务能力骨架认不认"。

**硬约束（见 ADR-KG-004）**：L2 推荐**不出 BPMN 编辑画布**。按既定路线（孪生推演不做编排器、走声明式事理），把执行路径**降解成声明式 Logic 网络**——网关条件 = Logic 的 `when`，步骤顺序由 Logic 间的前置事实依赖**自动串**出，不是人画 if-goto。只读流程视图（展示用、非编辑）可作为图谱的投影留口子。

**Phase 1**：只做 L1。L2 流程能力推荐 Phase 2（依赖 L1 规则已稳定 + [业务能力运行时] 接口就位）。

---

## 11. Phase 范围

**Phase 1（让一条规则真正入图并可执行）：**

- 输入契约对接 enterprise-kb 产物（SU / 规则候选 / 概念 / KOS）
- ① 概念落锚（复用意图映射索引召回 + LLM 消歧 + 人审锚定）
- ② 规则编译（`==/!=/&&/|| + 属性引用` 档）+ dry-run 验证
- ③ Schema 反补提案（add_property / add_entity_type）
- ④ Scope 结构化 + 推理按 scope 点火
- ⑤ 冲突检测（scope 重叠 + 结论矛盾，确定性）
- ⑥ 准入闸门裁决包 + approve/reject
- ⑦ 溯源回链（rule → su → sen → doc）

**Phase 2（质量、治理、自进化）：**

- 复杂规则表达式（时序 / 聚合 / 跨实体）
- 语义近似冲突检测
- 改 identity 的高风险 schema 提案
- 回流进化（置信度调整 + 自动复审触发）
- 落锚批次的作业编排（对接作业中心 Job Center）

---

## 12. 核心决策记录

### [ADR-KG-001] 落锚产物是候选，不直接改 L0/L1

- **Status**: Accepted
- **Context**: 落锚需要新建本体类型/属性、写入规则。直接改本体最快，但违反数据分层隔离（认知中心只产信号和建议）。
- **Decision**: 落锚只产出提案/候选，结构变更交 [本体引擎] 影响分析 + 审批后执行，规则入库经准入闸门。落锚自身不持有 L0/L1 写权限。
- **Consequences**: 多一道闸门，但保住了"任何本体变更先成候选、审核后由对应模块执行"的核心约束。

### [ADR-KG-002] 规则编译目标是本体契约 Rule，不另起引擎

- **Status**: Accepted
- **Context**: [本体引擎] 已有 invariants/validation/lifecycle/engine_only rules 的运行时执行器。
- **Decision**: 规则编译产物就是 [本体契约] 的 Rule 定义，由本体引擎执行；落锚只负责"自然语言 → Rule"的编译与 dry-run。
- **Consequences**: 不产生第二套规则执行语义；reasoning / 孪生推演直接复用本体引擎的求值结果。

### [ADR-KG-003] 落锚复用意图映射的本体索引做概念召回

- **Status**: Accepted
- **Context**: 概念 → 本体类型的召回，与意图映射"自然语言 → 本体目标"是同一种匹配问题。
- **Decision**: 复用 [意图映射] 的 L1/L2 本体索引（alias / display label / semantic aliases）做候选召回，L3 LLM 只消歧候选窗口。
- **Consequences**: 概念落锚的锚点（aliases）写回本体后，又反过来增强意图映射索引——两者共用一份语义元数据，互相喂养。

### [ADR-KG-004] L2 流程能力推荐降解为声明式 Logic 网络，不出 BPMN 编辑画布

- **Status**: Accepted
- **Context**: enterprise-kb Stage 10 用 BPMN（网关+活动+序列流）表达流程。但 Dintal 既定路线是"孪生推演不做编排器画布、走声明式事理不驯服 LLM 推理链"。直接照搬 BPMN 画布会退回编排器。
- **Decision**: L2 推荐产物是一组相互依赖的声明式 Logic（网关=`when` 表达式，顺序由前置事实依赖自动串），不是人画的流程图。只读流程视图作为图谱投影可保留，编辑入口不做。
- **Consequences**: 流程能力与规则共用同一套声明式事理语义，孪生推演能直接验证；代价是放弃 BPMN 那种直观拖拽，靠"声明事理 + 系统自动串顺序"替代。

### [ADR-KG-005] 落锚输入不默认 KOS 已收敛

- **Status**: Accepted
- **Context**: enterprise-kb v5 把 KOS 做成 Stage 4 + 4↔5↔6 迭代回路，标签分布不收敛会回修。初版落锚把 KOS 当成已完成的一次性输入标签。
- **Decision**: 落锚以批次级 `kos_converged` 为准入前置；锚定/编译阶段发现 KOS 分布异常时回流上游修正回路，不锚定分类未站稳的批次。
- **Consequences**: 落锚质量不被上游半成品 KOS 拖累；代价是多一个收敛门，未收敛批次阻塞在落锚入口（符合"源头治理优于后治理"）。

---

## 13. 与既有模块的接缝

| 落锚步骤 | 依赖 / 产出去向 | 既有模块 |
|----------|------------------|----------|
| 上游构建期 | 消费 SU/规则/概念/KOS，KOS 不收敛信号回流 | enterprise-kb 11-Stage 管线（[知识上下文] 语料源） |
| 输入提取 | 消费 SU / 规则候选 / 概念 | enterprise-kb 管线（外部，[知识上下文] 语料源） |
| ① 概念落锚 | 召回索引 ← / 别名写回 → | [意图映射]、[本体契约] |
| ② 规则编译 | Rule 定义 → / 执行 + dry-run ← | [本体契约]、[本体引擎]、孪生推演 |
| ③ Schema 反补 | 变更提案 → 影响分析 + 审批 | [本体引擎]、熔炉坊知识建模 |
| ④ Scope | 按 scope 点火 → | [业务推理] |
| ⑤ 冲突检测 | ConflictSignal → | 认知中心 · 冲突中心 |
| ⑥ 准入闸门 | 裁决 + 入库 → | [事实入库] 审核流程、认知中心角色、三中心 |
| L2 流程能力 | Capability 骨架 → | [业务能力运行时]、孪生推演（声明式 Logic 网络） |
| ⑦ 溯源回流 | Lineage 回链 → / 飞轮信号 → | [溯源治理]、知识飞轮 |

---

## 14. 未决问题

- 概念落锚的 auto 阈值定多高？过高全靠人审（慢），过低误锚（脏本体）。需要 enterprise-kb 真实数据标定。
- 规则 dry-run 的样本实例从哪来？图里已有实例 vs 专家构造测试样例——影响孪生推演工具的输入设计。
- 三中心（知识/规则/经验）的边界在 KOS N 维（DEFINITION/RULE/OPERATION）上是否一一对应，还是存在跨中心的知识单元？需对账 enterprise-kb 的 SU 实际分布。
