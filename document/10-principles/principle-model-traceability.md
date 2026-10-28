# 架构设计强约束：数据模型可追溯性原则

> 适用范围：dintal 全平台所有架构设计文档、ER 设计、表结构变更
> 约束级别：MUST（违反即打回）

## 原则声明

**每一个数据模型（表/集合/节点）的引入，必须在全局上下文中声明其位置、来源和关系。禁止"凭空出现"的孤岛模型。**

## 强制检查清单

新增任何数据模型时，必须回答以下 5 个问题：

### Q1: 它实现了哪个元模型？

每张物理表必须能追溯到一个概念层元模型。

```
❌ 错误：ER 图中突然出现 provenance_mutation 表，没有说明来源
✅ 正确：provenance_mutation 是 ProvenanceMetaSchema.mutations 的物理实现
         （见 §6.5 溯源元模型 → mutations 列表的持久化形态）
```

### Q2: 它和哪些模型有关系？关系是什么？

必须显式声明 FK/引用/依赖关系，不能让读者自己猜。

```
❌ 错误：entity_provenance 表有 entity_id 字段，但 ER 图中没画关系线
✅ 正确：entity_provenance.entity_id → entity.id (N:1)
         entity_provenance.origin.source_id → source_registry.id (N:1)
         provenance_mutation.provenance_id → entity_provenance.id (N:1)
```

### Q3: 它在全局存储分层中的位置？

必须声明属于哪一层（L0/L1/L2），以及为什么在这一层。

```
❌ 错误：新增 schema_version 表，没说它属于哪层
✅ 正确：schema_version 属于 L0（本体定义层），因为它记录的是
         "世界的定义如何演进"，不是"世界的实例"
```

### Q4: 如果是独立表（无 FK），为什么不合并到已有模型？

孤岛模型必须有存在理由。

合法的孤岛理由：
- **生命周期不同**：溯源记录 append-only 不可删，实体可软删 → 必须物理隔离
- **访问模式不同**：审计日志只追加不查询，实体高频读写 → 分表避免锁竞争
- **所有权不同**：schema_version 由平台管理员维护，entity 由采集引擎写入
- **规模差异**：一个实体可能有 100 条 mutation，合并会导致 JSON 膨胀

不合法的孤岛理由：
- "我觉得分开比较清晰" → 主观感受不是架构理由
- "以后可能会用到" → YAGNI
- "别的系统也是这么设计的" → 需要说明为什么适用于我们的场景

### Q5: 引入后对已有模型的影响？

新模型可能改变已有模型的查询模式、一致性保障、或生命周期管理。

```
❌ 错误：新增 provenance_mutation 表，没说明对 entity 表写入流程的影响
✅ 正确：引入 provenance_mutation 后，entity 的每次 UPDATE 必须同时写入
         一条 mutation 记录（同事务），这改变了 Indexer 的写入逻辑：
         原来是单表写入，现在是双表事务写入
```

## 文档格式要求

在 ER 设计章节中，每张表必须附带一个"模型卡片"：

```markdown
#### [表名]

| 维度 | 说明 |
|------|------|
| 实现元模型 | ProvenanceMetaSchema.mutations |
| 存储分层 | L1（实体实例层） |
| 关系 | provenance_id → entity_provenance.id (N:1) |
| 孤岛理由 | 生命周期不同：mutation append-only，entity 可软删 |
| 写入方 | Indexer（同 entity 写入事务） |
| 读取方 | ProvenanceTracker、AuditLog、Review API |
| 引入影响 | Indexer 写入从单表变为双表事务 |
```

## 违反后果

- 架构评审不通过
- PR 中出现未声明来源的新表 → 打回要求补充模型卡片
- AI 辅助设计时出现孤岛模型 → 必须自查并补充关系声明

## 为什么需要这条原则

数据模型是系统的骨架。一个"凭空出现"的表意味着：
1. 设计者脑中有隐含关系但没有外化 → 后续维护者无法理解
2. 可能遗漏了事务边界 → 一致性风险
3. 可能遗漏了级联删除/归档策略 → 数据泄漏或孤儿数据
4. 可能重复了已有模型的职责 → 双写不一致

**一句话：如果你不能用一句话说清楚一张表和其他表的关系，这张表就不该存在。**
