# 推理溯源标准输出规范（RuleTrace / CapabilityTrace）

> Status: draft（供 PLM 设计 UX）
> Owner: Backend → PLM
> 关联洞察: `70-research/2026-06-16-dual-traceability-knowledge-reasoning.md`
> 关联接口: `POST /api/cognitive/capabilities/{id}/dry-run`
> 真实样例: 福田拟办「大力发展电子信息产业」任务，已在 9902 实测跑通

---

## 0. 这份文档解决什么

把"一次拟办/路由决策怎么来的"变成**可重放、可审计、可向下钻取**的标准结构，让 PLM 据此设计"推理溯源" UX。

核心命题（来自双追溯洞察）：**可解释 = 推理追溯（决策怎么来）+ 知识追溯（事实从哪来），两条链在"决策读取的事实"这个点交汇**。本规范定义推理追溯这一端的标准输出，并约定它与知识追溯的交汇锚点。

---

## 1. 一句话理解

```
输入：一段来文/任务 + 已知事实(责任单位/领导)
输出：CapabilityTrace —— 这次决策读了什么事实、命中哪些规则、为什么没命中别的、
      冲突怎么裁、最终投递给谁、拟办意见是什么、整体多有把握
```

每一个结论都能往下钻取到它依赖的事实和规则。这就是"溯源"。

---

## 2. 顶层结构 CapabilityTrace

| 字段 | 类型 | 说明 | UX 用途 | 状态 |
|---|---|---|---|---|
| `trace_id` | string | 本次推理唯一标识 | 溯源详情页的 URL 锚点、"重放这次决策"入口 | ⚠️ 待补 |
| `occurred_at` | datetime | 推理发生时间 | 时间线、审计列表排序 | ⚠️ 待补 |
| `capability_id` / `capability_name` | string | 命中的业务能力 | 标题区"由【拟办意见生成】能力处理" | ✅ |
| `matched` | bool | 能力是否被激活 | 顶部状态徽章（已处理/未匹配） | ✅ |
| `input` | string | 原始来文/任务正文 | 顶部输入卡，可高亮被引用为证据的片段 | ✅ |
| `projected_facts` | object[] | 这次决策读取的事实（**交汇锚点**） | "读取的事实"区，每条可点击下钻知识追溯 | ⚠️ 需升级 |
| `rule_evaluations` | entry[] | 逐条规则评估（命中+未命中+原因） | 推理链主体，命中链 + 折叠的未命中 | ✅ 最强项 |
| `conflict_resolution` | entry[] | 冲突裁决记录 | "规则冲突时如何取舍"区 | ✅ |
| `routing` | object | 投递结果（部门/人/顺序） | 结论区"建议交办给谁" | ✅ |
| `opinion` | string | 拟办意见文本 | 结论区主输出，可复制 | 🐛 展示逻辑有 bug |
| `confidence` | float | 整体置信度 0~1 | 结论区置信度条/环 | ✅ |
| `review_flags` | string[] | 需人工复核的标记 | 结论区警示条 | ✅ |

---

## 3. projected_facts —— 双追溯的交汇点（最关键）

这是让"推理溯源"和"知识溯源"接上缝的字段。**标准要求每条事实不是裸值，而是带锚点**：

**当前（不达标）：**
```json
"projected_facts": { "responsible_unit": "区科技和工业信息化局", "leader": "余枫" }
```
裸值，点不进去——用户看到"区科工局"，但无法追问"这个值从哪来"。

**标准（目标）：**
```json
"projected_facts": [
  {
    "fact_key": "responsible_unit",
    "value": "区科技和工业信息化局",
    "entity_id": "unit_kegongju",        // 知识追溯锚点
    "property": "Unit.name",             // 知识追溯锚点
    "provenance_ref": "PROV-...",        // 可跳台账
    "source": "context"                  // context / ontology / input
  }
]
```

**UX 要求**：每条读取的事实是一个**可点击节点**，点击 → 跳知识追溯（"区科工局这个值来自哪个数据源、哪条 pipeline、谁确认的"）。这是"向下钻取"交互的命脉。

---

## 4. rule_evaluations —— 推理链主体

每条规则一个 entry。**标准的精髓：不只记"命中了什么"，还要记"为什么没命中别的"**（来自洞察 §4.3）。

| 字段 | 说明 | UX 用途 |
|---|---|---|
| `rule_id` / `rule_name` | 规则标识 | 链条节点标题 |
| `matched` / `status` | matched / unmatched / skipped | 节点图标（✓ 命中 / ✗ 未命中 / ⊘ 跳过） |
| `reason` | 命中或未命中的理由（LLM 给出） | 节点展开后的解释正文 |
| `reads` | 这条规则读了哪些事实（entity.property） | 节点 →"它读了什么"→ 再跳知识追溯 | ⚠️ 待填实 |
| `output` | 这条规则写了什么（如 RoutingPlan.departments=区科工局） | 节点"它得出什么" | 🐛 当前是占位符 |
| `evidence_refs` | 命中所依据的原文片段 | 在 input 卡里高亮这些片段 | ✅ |
| `priority` / `strength` | 优先级 / 刚性(hard/firm/soft) | 节点角标，排序依据 | ✅ |
| `confidence` | 单条置信度 | 节点置信度小标 | ✅ |
| `overridden_by` | 被哪条更高优先级规则覆盖 | 节点标"被X覆盖"，连线到 winner | ✅ |

<!-- SECTION_BREAK -->

## 5. 真实样例（9902 实测，节选）

输入：
```json
{ "input": "大力发展电子信息产业，加大政策支持和资源投入力度，主动对接电子信息产业企业发展需求，支持企业增资扩产，推动形成更多工业投资新增量。",
  "context": { "responsible_unit": "区科技和工业信息化局", "leader": "余枫" } }
```

输出（节选真实字段）：
```json
{
  "capability_name": "政务公文拟办",
  "matched": true,
  "rule_evaluations": [
    { "rule_name": "职责匹配规则", "matched": true, "priority": 85, "strength": "hard",
      "reason": "输入明确涉及电子信息产业发展、企业增资扩产…符合区科工局产业促进职责",
      "evidence_refs": ["大力发展电子信息产业","支持企业增资扩产"],
      "overridden_by": "rule_content_truthfulness" },
    { "rule_name": "业务关键词匹配科室规则", "matched": true, "priority": 80,
      "reason": "原文包含'电子信息产业''工业投资'等关键词，路由到区科工局" },
    { "rule_name": "全局性工作转所有科室规则", "matched": false,
      "reason": "该事项聚焦电子信息产业，由特定单位推进，不是全员路由" },
    { "rule_name": "来文单位真实性规则", "matched": false, "priority": 100, "strength": "hard",
      "reason": "正文未出现可支撑 sender 的原文证据，context 里的责任单位不能替代原始来文证据" }
  ],
  "conflict_resolution": [
    { "conflict_rules": ["…8条命中…"], "strategy": "higher_priority_wins",
      "winner": "rule_content_truthfulness" } ],
  "routing": { "departments": ["区科技和工业信息化局"], "persons": ["余枫"] },
  "opinion": "拟请区科技和工业信息化局余枫同志阅处。",
  "confidence": 0.8
}
```

实测：19 条规则，9 命中 / 10 未命中，未命中全部带原因。

---

## 6. 建议的 UX 布局

```text
┌─ 推理溯源 · trace_xxx ───────────────────────  2026-06-08 10:00  [重放]┐
│ 由【政务公文拟办】能力处理   状态：已处理   整体置信度 ●●●●○ 0.8        │
├──────────────────────────────────────────────────────────────────────┤
│ 来文输入                                                              │
│ 「大力发展电子信息产业，加大政策支持…」 ← 命中证据片段高亮             │
├──────────────────────────────────────────────────────────────────────┤
│ 读取的事实（点击钻取来源）                                            │
│  • 责任单位 = 区科技和工业信息化局  ⟶ 知识溯源                         │
│  • 牵头领导 = 余枫                   ⟶ 知识溯源                         │
├──────────────────────────────────────────────────────────────────────┤
│ 推理链                                                                │
│  ✓ 职责匹配规则        firm  P85   "涉及电子信息产业…符合科工局职责"   │
│       读取: Task.content   产出: RoutingPlan.departments=区科工局      │
│       └ 被「内容真实性规则」覆盖                                        │
│  ✓ 业务关键词匹配科室   firm  P80   "关键词→区科工局"                  │
│  ✓ 无明确日历日期不生成deadline                                        │
│  ▸ 展开未命中的 10 条 ↓                                                │
│     ✗ 来文单位真实性  hard P100  "正文无 sender 原文证据"             │
│     ✗ 全局性工作转所有科室         "聚焦特定产业，非全员路由"          │
├──────────────────────────────────────────────────────────────────────┤
│ 冲突裁决                                                              │
│  8 条命中规则 → 策略 higher_priority_wins → 胜出: 内容真实性规则      │
├──────────────────────────────────────────────────────────────────────┤
│ 结论                                                                  │
│  投递：区科技和工业信息化局 / 余枫                                     │
│  拟办意见：拟请区科技和工业信息化局余枫同志阅处。        [复制]        │
│  ⚠ 复核提示：…                                                        │
└──────────────────────────────────────────────────────────────────────┘
```

设计要点：
1. **命中链默认展开，未命中默认折叠**——但未命中可一键展开，因为"为什么不是别的结论"是溯源的关键价值，不能藏死。
2. **三种钻取入口**：① 读取的事实 → 知识溯源；② 推理链节点的 evidence_refs → 高亮 input 原文；③ 规则节点 → 跳该 logic 的详情/provenance（已有 `GET /api/cognitive/logic/{id}`）。
3. **冲突用连线表达**：被覆盖的规则连到 winner，让"取舍"可视。
4. **置信度双层**：顶部整体置信 + 每条规则单条置信。

---

## 7. 与知识溯源的交汇（双追溯闭环）

```
推理溯源（本规范）                          知识溯源（已有 logic provenance + entity evidence）
─────────────                              ─────────────
"投给区科工局"
  ↓ 凭什么？
命中「业务关键词匹配科室规则」
读取事实 responsible_unit=区科工局  ───→  点击 → 这个值来自哪个数据源/pipeline/谁确认
                                          （projected_facts[].entity_id + property + provenance_ref）
证据片段「电子信息产业」(高亮 input)
规则详情 → GET /api/cognitive/logic/{id}  ───→  这条规则由哪些提示词文件支撑（PROVENANCE）
```

交汇点就是 `projected_facts[].entity_id + property`——推理溯源到这里，知识溯源从这里继续往下。**这是 PLM 设计"向下钻取"的接缝，必须打通。**

---

## 8. 已知问题（PLM 设计时需知，Backend 待修）

| # | 问题 | 对 UX 的影响 | 处理 |
|---|---|---|---|
| 1 | `trace_id` / `occurred_at` 缺失 | 无法做"重放"入口和审计时间线 | Backend 补字段（立标准第一步） |
| 2 | `projected_facts` 是裸值，无 entity_id/property 锚点 | "读取的事实"点不进知识溯源——交汇断裂 | Backend 升级结构（立标准第一步） |
| 3 | `reads`/`output` 是 `(由reasoning推导)` 占位 | 推理链节点"读了什么/得出什么"显示占位符 | Backend 填实 |
| 4 | `opinion` 把校验规则当投递依据展示 | 结论区显示错误的"命中规则" | Backend 修拼装逻辑 |
| 5 | 规则间矛盾（deadline 两条规则打架） | 推理链出现自相矛盾的命中 | 打磨规则 condition |

**建议节奏**：PLM 可基于本规范的目标 schema（含 #1#2 升级后形态）设计 UX；Backend 并行补齐 #1#2（立标准），再填 #3 修 #4#5。UX 不必等 bug 修完——按标准 schema 设计，Backend 向标准对齐。

---

## 9. 交付边界

- 本规范定义**推理溯源**输出。知识溯源已有接口（logic provenance、entity evidence/timeline），本规范只约定交汇锚点，不重复定义。
- dry-run 为只读（设计态 Simulation），不落库；运行态的 trace 持久化是后续 CapabilityRun 的事，schema 复用本规范。
- 当前未覆盖：docx/ofd 解析、正文自动抽取责任单位（输入仍需结构化），见端到端验证报告。
