# 语义中间层

本体定义、事实和证据最终进入同一张企业本体图。平台不为“定义”和“知识”建立两套模型；它们都是基于元模型产生的语义断言。

## 统一表达

`fact.Statement`（兼容名仍为 `fact.Assertion`）表达一条断言：

```text
(subject, predicate, object, graph)
```

其中：

- `ObjectRef` 是 subject；
- `PropertyRef` 是 predicate；
- `Value` 是 object；
- `GraphRef` 表示企业、项目或领域图；
- `Layer` 区分 `tbox` 和 `abox`；
- `ValueKind` 区分引用、字面值和 JSON；
- `SourceRefs`、`EvidenceRefs`、时间和版本字段提供溯源与时态。

示例：

```yaml
# TBox：企业对业务语义的定义
object_ref: Customer
property_ref: hasProperty
value: CreditLevel
value_kind: ref
graph_ref: enterprise-sales
layer: tbox

# ABox：当前知道的事实
object_ref: customer-001
property_ref: creditLevel
value: A
value_kind: literal
graph_ref: enterprise-sales
layer: abox
```

## 存储边界

`ontology/fact` 提供存储中立的 Statement、查询端口、快照和溯源契约。SQLite/MySQL 只是适配器，不能被 FDE 或 AIP 直接依赖。

- Git/Gitea：保存 JSON/YAML 资产、变更集、分支和评审记录；
- SQLite/PostgreSQL/MySQL：保存规范化断言、事实、版本索引和查询投影；
- 对象存储：保存原始文档、图片、音频和表格；
- 搜索/向量索引：由本体图派生，不作为语义真相；
- 图数据库：可选查询投影，不是业务模型依赖。

发布版本是变更集的不可变快照。运行时只消费已发布快照，不读取 FDE 正在编辑的工作区。

