# 本体契约 · Agent Brief

## 定位
L1 唯一契约源。定义六类一等对象（Entity/Property/Relation/Logic/Action/SourceBinding），下层按 Snapshot 工作，不允许私造 schema。

## 六类对象
| 对象 | 问题 | 携带 supply | 关键约束 |
|---|---|---|---|
| Entity | 这是谁？ | — | 必须有 natural_language_definition 和 cognitive_domain |
| Property | 有什么值？ | ✅ | supply.kind ∈ {declared,sourced,derived,relational,stateful,none} |
| Relation | 连向谁？ | ✅ | 连接对象，不是外键 |
| Logic | 这些说明了什么？ | ✅ | 首先声明 intent，resolution.kind 默认 reasoning |
| Action | 该做什么？ | — | 改变对象 |
| SourceBinding | 值从哪来？ | — | 翻译对象，单对象绑定 |

## 引擎核心原则
- **引擎 = DSL 解释器**，不含行业知识。行为由 `type × supply.kind × carrier × shape` 派生
- **来历驱动**：Property/Relation/Logic 都携带 supply，变更有权威归属
- **派生属性本体化**：计算属性通过 logic_ref 指向一等事理，不内联表达式
- **生命周期形式化**：状态归属实体，不建独立状态节点

## 四层加载
L0 平台 DSL（语法+语义）→ L1 行业预制包（YAML 声明）→ L2 客户增量包（只增不删）→ L3 实例数据（运行时采集）

## 硬约束
- L0 变更一年不超过两次
- L1 必须纯声明式，不含可执行代码
- L2 只能追加，不能删除 L1 定义
- 属性必须声明 supply，derived 属性必须有 logic_ref，relational 属性必须有 relates_to

## 写入边界
- declared 定义由 FDE 直接编辑写回（pack 权威无需候选）
- learned 定义经飞轮治理 → 本体审批 → ApplyChange
- 修改走 ImpactAnalysis + ApplyChange，下层按 Snapshot 工作

## 子篇
- [文件资产集合](文件资产集合.md) — type=asset_set 的资产建模
- [语义检索与混合召回](语义检索与混合召回.md) — 属性 `semantic_role` 声明（lexical/embedding）；L1 实例向量分层存储；混合召回三层归属（OAG 精确 / Router 语义 / 行业包裁决）
