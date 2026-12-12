---
title: 数据形态、类型与存储形式
version: v1.0
status: Draft
author: DinTal 架构组
date: 2026-06-16
last_updated: 2026-06-16
---

# 数据形态、类型与存储形式

> 本文档定义 Dintal 平台中所有数据的形态分类、类型属性和对应存储形式。目的是统一各模块对"数据在哪、长什么样、怎么存"的理解，避免跨模块设计时出现形态混淆或存储错位。

---

## 1. 数据形态分层

Dintal 的数据按来源和治理程度分为五个形态层：

```text
L0  Raw Source          原始来源数据
L1  Managed State       平台管理状态数据
L2  Evidence / Artifact 证据与产物
L3  Semantic Registry   语义注册表（本体实例）
L4  Expression / View   表达与视图层
```

各层职责：

| 层 | 名称 | 职责 | 可变性 |
|----|------|------|--------|
| L0 | Raw Source | 原始输入，证据锚点 | 只读，不可修改 |
| L1 | Managed State | 平台运行状态、流程记录、映射关系 | 平台写，业务只读 |
| L2 | Evidence / Artifact | 提取片段、hash、样本、trace 证据 | 只追加，不修改 |
| L3 | Semantic Registry | 可治理的本体对象实例和关系实例 | FDE/业务可修正，有版本 |
| L4 | Expression / View | 派生视图、图投影、聚合缓存 | 可重建，不是事实源 |

---

## 2. 各层数据类型

### L0 Raw Source

原始来源数据，不经平台处理，保持原貌。

| 数据类型 | 示例 | 说明 |
|---------|------|------|
| 原始文件 | Excel 职责清单、PDF 制度文件、txt 提示词、DOCX SOP | 客户提供的原件 |
| 数据库快照 | MySQL dump、PostgreSQL 表导出 | 外部系统的数据快照 |
| API 响应 | REST/GraphQL 原始 JSON | 外部系统接口返回 |
| 消息流记录 | Kafka topic 原始消息 | 实时数据流 |
| 目录结构 | OBS/本地文件系统目录树 | 文件系统原始结构 |

**存储形式：**

```text
客户现场文件  → 保留在客户侧存储（OBS/本地目录/NFS）
              不迁移到平台，只记录路径 + sha256 + 访问凭据引用

平台开发样本  → Git 仓库（行业包 raw/ 目录，脱敏后的示例数据）
              用于开发测试，不含真实业务数据

文件元数据   → MySQL（DataSource / DataSourceObject / source_document）
              记录路径、格式、sha256、采集时间，不存文件内容
```

**重要边界：**

```text
客户真实原始数据不进 Git
客户真实原始数据不进平台 MySQL（只存元数据引用）
原件永远是 L0，不被平台"消费掉"
```

---

### L1 Managed State

平台运行过程中产生的管理状态数据，由平台写入和维护。

| 数据类型 | 示例 | 说明 |
|---------|------|------|
| DataSource 注册 | DataSource / DataSourceObject / DataSourceField | 数据源元数据注册表 |
| Pipeline 运行记录 | PipelineRun / PipelineStep | Pipeline 执行状态和结果 |
| 能力调用记录 | CapabilityInvocation / CapabilityInvocationItem | 平台能力执行记录 |
| 采纳决策记录 | CapabilityInvocationDecision | 候选是否被采纳的决策 |
| 字段映射关系 | FieldMapping / IdentityMapping | 源字段到本体属性的映射 |
| ModelingSession | 建模会话上下文 | FDE 建模过程的会话状态 |
| ChangeProposal | 变更提案 | 本体变更的提案和确认记录 |
| 图投影元数据 | GraphProjection / GraphProjectionRun | 图投影的定义和运行记录 |

**存储形式：**

```text
MySQL 长期保存：
  DataSource / DataSourceObject / DataSourceField
  PipelineRun（主表 + item + decision）
  CapabilityInvocation（主表 + item + decision）
  FieldMapping / IdentityMapping
  ChangeProposal（confirmed 后长期保存）
  GraphProjection 元数据

MySQL 短期保存或压缩：
  CapabilityInvocationEvent（诊断事件，保留 N 天后压缩）
  ModelingSession（活跃会话，关闭后归档摘要）
```

---

### L2 Evidence / Artifact

提取过程产生的证据材料和产物，用于溯源、审计和 RAG。

| 数据类型 | 示例 | 说明 |
|---------|------|------|
| 解析文本块 | 职责清单每行文本、提示词段落 | L0 文件解析后的文本单元 |
| 字段样本 | 扫描到的字段前 N 行值 | Schema 推断的证据 |
| 文件 hash | sha256 | 原件完整性证明 |
| 提取片段 | source_span | 事理命中的原文引用 |
| LLM 判断摘要 | 置信度 + 理由 + 引用片段 | AI 判断的可解释证据 |
| RuleTrace | 事理命中记录 | 规则执行留痕 |
| 导入报告 | 批次结果、错误列表 | Pipeline 执行的证据 |
| 测试用例结果 | case 执行输出 | 建模验证的证据 |

**存储形式：**

```text
文本块（RAG 基础单元）
  → MySQL（document_chunk 表，带 source_ref）
  → 向量数据库（pgvector / Milvus，embedding 向量）
  → 向量索引可重建，文本块必须持久化

大型证据（全量目录扫描结果、LLM 原始 token 日志）
  → 不进 MySQL
  → 存对象存储，MySQL 只存路径 + hash + 摘要引用

RuleTrace
  → MySQL 独立表，长期保存主要字段
  → 大 payload 存对象存储引用

文件 hash / 字段样本
  → MySQL JSON 字段（evidence_json / schema_sample_json）
```

**重要边界：**

```text
L2 只追加，不修改
大文本不进 MySQL 行，只存引用
向量索引是 L2 的派生，可重建
```

---

### L3 Semantic Registry

经过治理确认的本体对象实例和关系实例，是认知世界的事实主账本。

| 数据类型 | 示例 | 说明 |
|---------|------|------|
| 对象实例 | Organization / Department / Person / Task / Feedback | EntityType 的实例数据 |
| 关系实例 | HANDLES / BELONGS_TO / ASSIGNED_TO | RelationType 的实例数据 |
| 属性值 | 对象的每个属性字段值 | 可编辑，有来历（supply） |
| 质量状态 | quality_state（active/incomplete/deprecated） | 实例的治理状态 |
| 生命周期状态 | lifecycle_state | 平台生命周期标记 |
| 来历记录 | FactProvenance | 每个属性值的来源证明 |
| 术语定义 | BusinessTerm / MetricDefinition | 业务语义资产 |

**存储形式：**

```text
MySQL（Registry 主存储）
  entity 表：对象实例主表
  relation 表：关系实例主表
  property_value 表 或 JSON 列：属性值
  fact_provenance 表：来历记录

Memgraph（图投影，L4 边界）
  L3 实例投影后的图节点和边
  可重建，不是事实源
  查询必须带 projection_id 隔离
```

**重要边界：**

```text
L3 是可编辑的（FDE 和业务用户可以修正实例）
每次修改必须记录 FactProvenance
L3 不是只读的，但修改有治理约束
Memgraph 里的节点/边是 L3 的投影，不是 L3 本身
```

---

### L4 Expression / View

为查询、展示、加速计算生成的派生数据，不是事实源。

| 数据类型 | 示例 | 说明 |
|---------|------|------|
| 图投影 | 督查闭环图、口径血缘图 | L3 实例投影到 Memgraph |
| 聚合视图 | 单位反馈质量统计、风险趋势 | 预聚合的分析指标 |
| 搜索索引 | 全文检索索引 | 快速检索用的派生结构 |
| 实例剖面缓存 | 对象详情页缓存 | 前端展示加速 |
| Dashboard 数据 | 驾驶舱指标卡片 | 业务看板的聚合数据 |

**存储形式：**

```text
Memgraph
  图投影节点和边
  带 tenant_id / graph_space / projection_id 隔离

MySQL / PostgreSQL
  预聚合指标表（supervision_task_daily_metric 等）
  可定期重建

Redis / 应用缓存
  实例剖面缓存、热点查询结果
  可丢弃，TTL 管理

Elasticsearch（可选）
  全文检索索引
```

**重要边界：**

```text
L4 全部可重建
L4 不是事实源，修改必须回到 L3
L4 用于加速，不用于审计
图投影查询必须带 scope，禁止裸全图扫描
```

---

## 3. 行业包数据的特殊性

行业包数据跨越多个形态层，需要特别说明：

```text
行业包 Git 仓库存放：
  → 认知模型 schema（YAML）         归属：L3 的定义层
  → 脱敏样本数据（CSV，几十行）      归属：L0 开发样本
  → 测试用例（虚构数据）             归属：L2 测试证据
  → 数据接入模板（连接参数 schema）  归属：L1 配置模板

行业包 Git 仓库不存放：
  → 客户真实业务数据（L0 原件）
  → 生产凭据（密钥/token）
  → 大型二进制文件（用 git-lfs 或对象存储引用）
```

行业包部署后的数据流：

```text
Git 仓库（schema + 样本）
  ↓ 部署
L3 Registry（schema 加载，样本实例写入）
  ↓ 客户现场数据接入
L0 Raw（客户原件，留在客户侧）
  ↓ Pipeline 处理
L1 Managed State（Pipeline 运行记录）
L2 Evidence（文本块 + 向量索引）
L3 Registry（实例写入，来历锚定到 L0 路径）
  ↓ 图投影
L4 Expression（Memgraph 图、聚合视图）
```

---

## 4. RAG 数据的存储决策

RAG 所需的数据分布在 L0/L2/L3 三层：

| RAG 用途 | 数据来源 | 存储形式 |
|---------|---------|---------|
| 文档语义检索 | L2 文本块（职责清单/SOP/提示词） | 向量数据库 + MySQL 文本块表 |
| 实例语义检索 | L3 对象实例属性 | 向量数据库（按需 embed） |
| 历史建模检索 | L1 ChangeProposal / ModelingSession | MySQL + 向量索引 |
| 术语语义检索 | L3 BusinessTerm / MetricDefinition | 向量数据库 |

RAG 三层持久化：

```text
L0 原件    → 客户侧存储，不迁移
L2 文本块  → MySQL（必须持久化，带 source_ref）
L2 向量    → 向量数据库（可重建，但建议持久化避免重复计算）
```

---

## 5. 客户数据边界

```text
客户真实数据（L0 原件）
  → 永远不进 Git
  → 不进平台 MySQL 内容列（只存元数据引用）
  → 按客户数据治理策略处理
  → 平台只持有：路径引用 + sha256 + 访问凭据引用

平台持有的客户数据
  → L1 Pipeline/Invocation 记录（无原文内容）
  → L2 文本块（提取片段，非完整原件）
  → L3 实例数据（结构化后的事实，非原始文件）
  → L4 派生视图（聚合结果，无原文）
```

---

## 6. 存储选型汇总

| 存储 | 用途 | 对应形态层 |
|------|------|-----------|
| MySQL | 元数据、状态、实例、来历、文本块 | L1 / L2 / L3 |
| 向量数据库（pgvector/Milvus） | 语义检索 embedding | L2 |
| Memgraph | 图投影、关系探索 | L4 |
| 对象存储（OBS/S3/本地） | 原始文件、大型证据、artifact | L0 / L2 |
| Git 仓库 | 行业包 schema + 样本 + 测试用例 | 行业包专属 |
| Redis / 应用缓存 | 热点查询、实例剖面缓存 | L4 |

---

## 7. 核心原则

```text
1. L0 只读，不消费掉原件
2. L2 只追加，不修改已有证据
3. L3 可编辑，但每次修改必须有 FactProvenance
4. L4 全部可重建，不是事实源
5. 客户真实数据不进 Git，不进平台内容列
6. 行业包 Git 只存 schema + 脱敏样本 + 测试用例
7. 大文本/大文件不进 MySQL 行，只存引用
8. 向量索引可重建，文本块（L2）必须持久化
```
