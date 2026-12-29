# 企业本体模块

[架构目录](../README.md) · [业务术语](../../../GLOSSARY.md) · [AIP Logic](../technical/aip-logic.md)

## 模块定位

本体描述业务对象、关系、可用状态和办理条件。以一座厂房对应两笔授信为例，两案分别记录补件进展。厂房只保留自身事实。助手停止跟进后，复核人仍可在相应案卷继续办理。

| 业务问题 | 建模和执行责任 |
|---|---|
| 哪笔业务处于什么状态 | Entity 定义状态，实例或已有案卷服务保存当前值 |
| 谁能改变它 | Action 声明允许的转换，业务服务按权限和 Rule 检查并记录 Event |
| 谁负责下一步，人员变动怎么办 | [企业组织、岗位与工作项](18-企业组织、岗位与工作项.md)提议按岗位选人，按当前授权办理，交接保留原记录 |
| 哪些变化需要留下历史 | [日志对象类型](16-日志对象类型.md)声明来源与跟踪属性；办理历史按已生效的记录计算 |
| 怎样得到可核实的结论 | Function 提供查询与计算，AIP Logic 负责函数内的步骤 |
| 用户委托了什么 | Skill 定义目标，Harness 持久化每次委托及其进度 |

以上为 v2.0 评审方案。Journey 方向已于 2026-12-26 采纳 [长期业务执行协议](15-Journey长期业务执行协议与JourneyDef差距.md)。保留旧定义、目录与接口，长期目标进度由实例管理，业务事实仍归案卷服务。

## 模块组成

### 本模块文档

| 文档 | 职责 | 状态 |
|------|------|------|
| [本体元模型设计基线](10-最终元模型-设计基线.md) | v2.0 评审入口，实体状态、行动、事件与运行责任 | Draft |
| [企业组织、岗位与工作项](18-企业组织、岗位与工作项.md) | Business Runtime 的责任分配、跨人续办、业务流程与回执边界 | Draft |
| [Ontology Core 职责与公共接口](17-Ontology-Core职责与公共接口.md) | 本体执行内核、宿主应用与设计工具的分工，现有接口和拟新增的行动检查 | Approved |
| [日志对象类型](16-日志对象类型.md) | 正式行动留痕、合成宿主采信和改判验证、案卷试点 | Approved |
| [业务蓝图驱动本体注入与供数对账规格](14-业务蓝图驱动本体注入与供数对账规格.md) | 面向人的「阶段 × 人·Agent·系统」权责画布、零对象冷启动、四源供数 `DataGap` 门禁与按需认领防膨胀编译（独立于 `Journey`） | Draft |
| [Journey 长期业务执行协议与 JourneyDef 差距](15-Journey长期业务执行协议与JourneyDef差距.md) | 长期业务目标、条件引用、最小执行包与可核验结果；首期为同押品双案 | Approved |
| [Journey 退役与业务状态迁移](13-Journey退役与业务状态迁移.md) | 只保留第 4 节双案反例 | Superseded by 15 |
| [本体契约总览](02-本体契约-总览.md) | 类型、关系、属性与事理契约索引 | 参考 |
| [02-对象建模](02-对象建模.md) | ObjectDef 结构、对象类型、属性定义 | Draft |
| [03-关系建模](03-关系建模.md) | RelationDef 结构、方向性、基数 | Draft |
| [04-trait机制](04-trait机制.md) | 后绑定标注、四层正交、消费者注册表 | Active |
| [11-Struct复合值修改方案](11-Struct复合值修改方案-评审稿.md) | Struct 整值替换、证据与核验规则 | Draft |
| [12-类型系统正交化与术语弱关联规格](12-类型系统正交化与术语弱关联规格.md) | A⁺ 无独立 ValueType 定稿：封闭 `TypeRef`、内置国标标量、`term_ref` 贯标直连与目标同构 `TargetBindings` | Active |
| [对象工作台规格（历史）](../_archived/20260813-141458/05-本体/对象工作台规格.md) | 工作台 UX 与数据绑定 | Draft |
| [专家知识（历史）](../_archived/20260813-141458/05-本体/专家知识.md) | 专家经验形态与准入 | Draft |
| [业务版图规格（历史）](../_archived/20260813-141458/05-本体/业务版图规格.md) | 版图六维度检索与入口 | Draft |

### 相邻模块

| 模块 | 关系 |
|------|------|
| [06-业务逻辑/](../06-业务逻辑/README.md) | 引用对象类型与行动契约，实现函数和助手任务 |
| [07-数据服务/](../07-数据服务) | 执行本模块声明的视图与投影 |
| [04-词汇/](../04-词汇) | 术语与口径治理，是本模块建模的输入建议 |

### 待补充

| 文档 | 说明 |
|------|------|
| 05-视图与投影声明.md | ObjectViewDef / AnswerViewDef / ProjectionDef |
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
关系：MANAGED_BY   →     Function 查询关联对象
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
- [本体元模型设计基线](10-最终元模型-设计基线.md)
- [平台不变式](../00-纲领/附录/不变式.md)
