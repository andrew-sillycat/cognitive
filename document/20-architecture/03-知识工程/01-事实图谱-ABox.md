# 事实图谱 ABox

> Status: Draft
> Version: v0.1
> Designed_at: 2026-08-12

---

## 定位

**ABox（Assertion Box）记录"现实世界当前有哪些事实"。**

与 TBox（Type Box，定义"世界允许长什么样"）相对，ABox 是实例态知识，包含：
- 对象实例：某个具体的采购项目、某家企业
- 属性观测：该项目的预算在 2026-07-15 被观测为 2.3 亿元
- 权威属性值：经裁决后的当前值
- 关系实例：该项目由企业 E-017 建设
- 时间有效性：该事实的有效期（ValidFrom / ValidTo）
- 证据溯源：该事实来自哪个数据源、采集批次、置信度

---

## 与 TBox 的关系

```
TBox（05-本体/）         定义类型、约束、视图声明
       │
       ├──────────────┐
       ▼              ▼
  SourceBinding   Logic / Function
  字段映射          判断方法
       │              │
       ▼              ▼
   数据管道  ←─── 按 TBox 约束运行
       │
       ▼
   候选事实 ──裁决──→ ABox 事实图谱  ← 本模块
                          │
                          ▼
                     数据服务 OAG
                  统一访问接口（读）
                          │
                          ▼
                      推理治理
              消费 TBox + ABox + Logic
                          │
                    ┌─────┴─────┐
                    ▼           ▼
                推理结果    候选知识 ──审核──┐
                                           │
                          ┌────────────────┘
                          ▼
                   修正 TBox / 补充 ABox
```

**TBox 在前、ABox 在后。** TBox 定义"项目有预算属性"，ABox 记录"P-2026-001 的预算是 2.3 亿"。

---

## ABox 的五个维度

### 1. ObjectInstance（对象实例）

某个具体的业务事物。

```yaml
object_instance:
  object_type: Project
  identity: P-2026-001
  lifecycle_state: active
  created_at: 2026-01-15T10:00:00Z
  last_updated: 2026-07-20T14:30:00Z
```

**存储：**Registry `entity` 表（MySQL）或 Graph 节点（取决于 `object_kind`）。

### 2. PropertyObservation（属性观测）

对对象属性的一次观测，包含时间、来源、置信度。

```yaml
property_observation:
  object_instance: P-2026-001
  property: budget
  observed_value: 230000000
  observed_at: 2026-07-15T09:00:00Z
  source: erp_project_table
  batch_id: batch-20260715-001
  confidence: 0.95
  provenance:
    - source_ref: erp://project/table/row-1234
      collected_at: 2026-07-15T08:30:00Z
```

**当前状态：** ❌ 未显式建模。属性值直接存在 entity 表字段，没有"观测"这一层。

**需要补充：**
- Go struct: `PropertyObservation`
- 存储策略：是否所有观测都保留历史，还是只保留最近 N 条
- 裁决策略：多次观测冲突时如何选择权威值

### 3. AuthoritativeValue（权威属性值）

经裁决后的当前值，唯一、权威、可信。

```yaml
authoritative_value:
  object_instance: P-2026-001
  property: budget
  value: 230000000
  valid_from: 2026-07-15T09:00:00Z
  valid_to: null                    # null 表示当前有效
  decided_by: TrustGate
  decided_at: 2026-07-15T09:05:00Z
  supersedes: [obs-001, obs-002]    # 替代了哪些观测
```

**当前状态：** ❌ 未显式建模。entity 表字段就是权威值，但没有"裁决记录"和"被替代的观测"。

**需要补充：**
- 裁决策略（latest_wins / highest_confidence / human_review）
- 权威值变更历史（谁在什么时候改了预算）
- 观测 → 权威值的审计链

### 4. RelationInstance（关系实例）

两个对象实例之间的具体连接。

```yaml
relation_instance:
  relation_type: PROJECT_BUILT_BY
  source_instance: P-2026-001
  target_instance: E-017
  valid_from: 2026-01-20T00:00:00Z
  valid_to: null
  provenance:
    - source_ref: contract://2026/C001
      collected_at: 2026-01-20T10:00:00Z
```

**存储：**Graph 边，或 Registry `relation` 表（取决于查询模式）。

### 5. TemporalValidity & Provenance（时间有效性与证据溯源）

每个事实都有时间范围和来源证据。

```yaml
temporal_validity:
  valid_from: 2026-01-15T00:00:00Z
  valid_to: 2027-01-15T00:00:00Z    # 该项目预算批复的有效期

provenance:
  source_ref: erp://project/table/row-1234
  collector: dintal-harvest-v1.2.3
  collected_at: 2026-07-15T08:30:00Z
  batch_id: batch-20260715-001
  confidence: 0.95
  review_status: approved            # draft | approved | rejected
```

**当前状态：** ✅ `ProvenanceEntry` 已定义，但只用于 Logic/Action，未系统化用于所有属性观测。

---

## 分布式存储

ABox 在**逻辑上**是一个统一的事实图谱，但在**物理上**分布存储：

| 存储引擎 | 存什么 | 为什么 |
|---------|--------|--------|
| **Registry（MySQL）** | 对象身份、稳定属性、关系索引 | 结构化查询、事务、索引 |
| **Graph（Neo4j/...）** | 关系图谱、多跳遍历 | 图查询、社区发现、PageRank |
| **ObjectStore（S3/OSS）** | 文档、图片、大文件 | Blob 存储、版本管理 |
| **Search（ES）** | 长文本、全文检索 | 分词、相似度、混合召回 |
| **TSDB** | 时间序列、指标观测 | 时间窗口聚合、降采样 |
| **Spatial（PostGIS）** | 空间对象、时空轨迹 | 地理查询、空间索引 |

**OAG（Object Access Gateway）的职责：**
- 将这些分布式存储重新组合成统一的"对象视图"
- 按 ObjectViewDef 裁剪字段
- 按 security 字段脱敏
- 按时间切片返回某个时间点的快照

---

## 候选事实 → 权威 ABox

数据管道产出的是**候选事实**，不直接进 ABox。必须经过裁决（TrustGate）：

```
数据管道输出
    ↓
KnowledgeCandidateBatch
    ├─ 对象实例候选
    ├─ 属性观测候选
    └─ 关系实例候选
    ↓
裁决（TrustGate）
    ├─ 身份解析（多源去重）
    ├─ 冲突检测（同一属性多个值）
    ├─ 置信度判断（latest_wins / highest_confidence）
    └─ 人工复核（高风险字段）
    ↓
写入 ABox
    ├─ ObjectInstance → Registry / Graph
    ├─ PropertyObservation → 观测表（历史）
    ├─ AuthoritativeValue → entity 字段（当前值）
    └─ RelationInstance → Graph 边
```

**当前缺口：**PropertyObservation 和 AuthoritativeValue 两层未显式建模，entity 表字段直接是权威值，没有"观测历史"和"裁决记录"。

---

## 不变式

### I-ABOX-1: 对象实例必须引用已定义的对象类型
ObjectInstance.object_type 必须是已发布的 ObjectDef.key。

**理由：**ABox 是 TBox 的实例化，不能先于 TBox 存在。

### I-ABOX-2: 关系实例的两端必须存在
RelationInstance 的 source_instance 和 target_instance 必须是已创建的 ObjectInstance。

**理由：**悬空边是数据完整性错误。

### I-ABOX-3: 属性观测必须附带证据溯源
每个 PropertyObservation 必须有 provenance（来源、采集时间、批次ID）。

**理由：**无来源的观测不可信，也无法在冲突时判断优先级。

### I-ABOX-4: 权威值变更必须留审计
AuthoritativeValue 的每次变更必须记录：谁、什么时候、为什么、替代了哪些观测。

**理由：**业务数据的变更历史是合规要求。

---

## 实施路径

| 阶段 | 工作 | 产出 |
|------|------|------|
| 1 | 补全 ABox 元模型 | PropertyObservation / AuthoritativeValue Go struct |
| 2 | 实现观测历史存储 | 观测表 schema + 写入逻辑 |
| 3 | 实现裁决策略 | TrustGate 三种策略（latest / confidence / human） |
| 4 | 实现权威值变更审计 | 审计表 + 查询 API |
| 5 | OAG 支持时间切片 | `?asOf=2026-07-01` 返回历史快照 |

---

## 与其他模块的关系

| 模块 | 关系 |
|------|------|
| 05-本体/ | TBox 定义对象类型，ABox 是 TBox 的实例化 |
| 02-数据管道/ | 产出候选事实，经裁决后进 ABox |
| 03-知识工程/ | 知识入图是 ABox 的一个生产通路（文档 → 实体/关系） |
| 07-数据服务/ | OAG 统一访问 ABox，支持时间切片、脱敏、投影 |
| 08-推理治理/ | 消费 TBox + ABox + Logic，产出推理结果与候选知识 |

---

**Bottom line: ABox 记录"现实世界有哪些事实"，包含对象实例 + 属性观测 + 权威值 + 关系实例 + 证据溯源，物理上分布存储，逻辑上由 OAG 统一访问。**
