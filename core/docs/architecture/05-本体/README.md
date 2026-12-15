# 企业本体模块

> 认知平台的业务语义层，定义"业务世界是什么样的"

## 模块定位

企业本体模块承载业务语义的**静态结构定义**，与业务逻辑模块（动态行为）共同构成完整的业务能力层。

```
┌────────────────────────────────────────────────────┐
│ 企业本体（Ontology）                                │
│ 静态结构：业务事物、连接关系、语义标准              │
├────────────────────────────────────────────────────┤
│ • 对象（Object）    业务事物的类型定义              │
│ • 关系（Relation）  事物之间的连接模式              │
│ • 术语（Term）      业务语言的语义标准              │
│ • Trait 机制        后绑定的开放标注                │
└────────────────────────────────────────────────────┘
                      ↓ 引用
┌────────────────────────────────────────────────────┐
│ 业务逻辑（Business Logic）                          │
│ 动态行为：计算、操作、编排                          │
├────────────────────────────────────────────────────┤
│ • Function   纯计算（引用对象类型作为参数）         │
│ • Action     副作用操作（作用于对象实例）           │
│ • Skill      流程编排（查询对象 + 调用 Function/Action）│
└────────────────────────────────────────────────────┘
```

**关键边界：**
- **本体层**：定义"是什么"（对象/关系/术语）
- **业务逻辑层**：定义"怎么做"（Function/Action/Skill）
- 本体层不包含执行逻辑，业务逻辑层不定义新对象

---

## 模块组成

### 本模块文档

| 文档 | 职责 | 状态 |
|------|------|------|
| [01-本体总览](01-本体总览.md) | 架构分层、元模型、生命周期、不变式 | Active |
| [本体契约/](本体契约/) | 元模型 L0 权威：实体/关系/属性/事理四个元模型、统一分类骨架、语义检索、引擎投影、变更溯源 | Active |
| [02-对象建模](02-对象建模.md) | ObjectDef 结构、对象类型、属性定义 | Draft |
| [03-关系建模](03-关系建模.md) | RelationDef 结构、方向性、基数 | Draft |
| [04-trait机制](04-trait机制.md) | 后绑定标注、四层正交、消费者注册表 | Active |
| [11-Struct复合值修改方案](11-Struct复合值修改方案-评审稿.md) | Struct 整值替换、证据与核验规则 | Draft |
| [12-类型系统正交化与术语弱关联规格](12-类型系统正交化与术语弱关联规格.md) | A⁺ 无独立 ValueType 定稿：封闭 `TypeRef`、内置国标标量、`term_ref` 贯标直连与目标同构 `TargetBindings` | Active |
| [对象工作台规格](对象工作台规格.md) | 工作台 UX 与数据绑定 | Draft |
| [专家知识](专家知识.md) | 专家经验形态与准入 | Draft |
| [业务版图规格](业务版图规格.md) | 版图六维度检索与入口 | Draft |

### 相邻模块

| 模块 | 关系 |
|------|------|
| [06-业务逻辑/](../06-业务逻辑/README.md) | 引用本模块的对象类型，定义 Function/Action/Skill |
| [07-数据服务/](../07-数据服务) | 执行本模块声明的视图与投影 |
| [04-词汇/](../04-词汇) | 术语与口径治理，是本模块建模的输入建议 |

### 待补充

| 文档 | 说明 |
|------|------|
| 05-视图与投影声明.md | ObjectViewDef / AnswerViewDef / ProjectionDef |
| examples/指标按对象建模.md | Metric + MetricObservation 两个 ObjectType |
| examples/事件建模.md | kind:event + role:start_time/end_time |

---

## 核心概念

### 对象（Object）

业务事物的类型定义，包含属性、标识规则、生命周期。

```yaml
entities:
  Project:
    alias: 采购项目
    object_kind: entity        # entity | domain | dict
    properties:
      project_name: {type: string}
      budget: {type: number}
      due_date: {type: date}
    traits:
      - {namespace: kind, key: entity}
```

**三种对象类型：**
- **entity**：有独立生命周期的业务实体（如采购项目）
- **domain**：领域对象，可进推理图（如指标定义）
- **dict**：惰性受控值，纯枚举（如行政区划）

### 关系（Relation）

对象之间的连接模式，定义方向、基数、发现规则。

```yaml
relations:
  PROJECT_MANAGED_BY:
    source_entity: Project
    target_entity: Organization
    cardinality: N:1
    direction: outbound
    discovery_mode: explicit
```

### 术语（Term）

业务语言的语义标准，包含释义、同义词、分类编码。

```yaml
terms:
  采购项目:
    definition: "..."
    synonyms: [项目, 采购任务]
    category: 业务对象
    code: T-PRJ-001
```

### Trait 机制

后绑定的开放标注，使业务概念无需修改元模型即可扩展。

```yaml
properties:
  created_at:
    type: datetime
    traits:
      - {namespace: audit, key: created_at}  # 标注为审计属性
```

**设计原则：**
- Trait 本身无行为，行为由消费方决定
- fail-open 降级：未知 Trait 降级成默认，不阻断系统
- 消费者注册表：记录"谁消费这个标签"，解决隐式契约

---

## 与其他模块的关系

### 与业务逻辑模块

```
企业本体                  业务逻辑
────────────────────────────────────────
对象：Project      →     Function 输入参数类型
关系：MANAGED_BY   →     Skill 查询关联对象
术语：采购项目     →     AI 生成时的语义理解
Trait：role        →     Function 引擎按角色取字段
```

### 与知识工程模块

```
企业本体                  知识工程
────────────────────────────────────────
对象定义          →     文档知识落锚目标
关系定义          →     知识图谱构建 schema
术语定义          →     实体识别与链接
```

### 与应用层

```
企业本体                  应用层（UX）
────────────────────────────────────────
对象类型          →     对象列表与详情页
Trait: kind       →     图标与颜色选择
Trait: format     →     属性值格式化
```

---

## 不变式

### I-OBJ-1: 对象唯一性
每个对象在其 object_kind 范围内有唯一的 key。

### I-OBJ-2: 属性类型强约束
属性的 base_type 必须是闭合枚举（string/number/date/...），不支持任意类型。

### I-REL-1: 关系两端必须存在
RelationDef 的 source_entity 和 target_entity 必须是已定义的 ObjectDef。

### I-TRAIT-1: 安全字段不走 Trait
security/compliance 必须是 PropertyDef 的独立强类型字段，不能通过 Trait 标注。

### I-TRAIT-2: 引擎派发键不走 Trait
carrier/modality/temporality/projections 必须是 PropertyDef 的固定字段，不能通过 Trait 标注。

---

## 文档状态约定

| 状态 | 说明 |
|------|------|
| Draft | 设计中，未评审通过 |
| Active | 已评审，正在使用 |
| Deprecated | 已废弃，待删除 |
| Planned | 计划编写 |

---

## 参考

- [Palantir Foundry Ontology](https://www.palantir.com/docs/foundry/ontology/)
- [元模型施工蓝图](本体契约/元模型施工蓝图.md)
- [平台不变式](../00-纲领/附录/不变式.md)
