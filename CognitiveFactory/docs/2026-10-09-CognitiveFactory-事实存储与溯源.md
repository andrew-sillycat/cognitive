# CognitiveFactory｜事实存储与溯源

## 目标

把“事实是什么、何时有效、从哪里来、为什么可信、如何回放”作为一条完整数据链管理。ABox 只承载已规范化的事实和关系；原始载荷、证据片段、事件日志和历史版本分别保留，任何投影都能回到来源。

## 当前实现基线

- `context_engine/core/contracts.py` 定义不可变的 `Fact` 和 `Relation`。两者都有稳定 ID、类型、属性、`status` 和 `Provenance`。
- `context_engine/core/provenance.py` 要求 `source_id`、`source_kind`、`observed_at`，可选 `locator`、`quote`、`version`，并限制证据状态为 `asserted`、`candidate`、`quarantined`；来源类型目前为 `cdc`、`business_pull`、`dialogue`、`manual_card`。
- `context_engine/ontology/abox.py` 的 `ABoxGraph` 目前是内存存储，按 ID 去重，使用 TBox 校验事实类别和关系端点，并能生成确定性快照。
- `context_engine/graph/projector.py` 在投影前拒绝答案侧字段；没有来源 ID 和观测时间的候选只能进入 `review_only`。

这些约束应成为持久化层的输入契约，而不是由数据库重新解释。

## 核心对象

### Fact（事实）

表示某个业务对象在某个时间范围内拥有某个属性。事实的身份由 `fact_id` 稳定标识，修订不覆盖旧记录，而是产生新版本或新断言。

建议字段：

```json
{
  "fact_id": "fact:customer:123:name:2026-01-01",
  "class_id": "CustomerName",
  "attributes": {"value": "示例公司"},
  "valid_from": "2026-01-01T00:00:00Z",
  "valid_to": null,
  "recorded_at": "2026-10-09T08:00:00Z",
  "status": "asserted",
  "provenance_ids": ["prov:abc"]
}
```

### Relation（关系）

表示两个事实/对象之间的有类型连接。关系也有自己的有效时间、记录时间、状态和来源，不把来源隐含在边的属性里。

### Event（事件）

表示“发生过一次变化”或“系统接收过一次输入”，例如 CDC 变更、人工修订、证据裁决、冲突关闭。事件是追加写入的事实来源，不等同于当前事实。

### Evidence（证据）

表示支持某条断言的可定位材料：文本摘录、页码、字段路径、API 响应片段、人工卡片或对象存储中的二进制文件。证据可以支持多条事实，也可以被标记为候选、已断言或隔离。

### Provenance（来源）

表示证据的来源身份与采集上下文。`source_id` 标识来源系统/文档/对话，`version` 标识来源版本，`observed_at` 表示来源观察时间；`recorded_at` 属于事实版本，表示平台何时接收并登记该断言。

## 双时间模型

所有可查询事实和关系使用两组时间：

| 时间 | 含义 | 典型问题 |
|---|---|---|
| `valid_from` / `valid_to` | 业务世界中事实成立的时间 | “客户在 2025 年 6 月的负责人是谁？” |
| `recorded_at` / `superseded_at` | 平台知道并采用该断言的时间 | “截至昨晚系统知道什么？” |

事件时间 `occurred_at` 单独存在，用于描述输入或动作发生时间；它不能替代 `valid_from`。未知的结束时间用 `NULL`，未知的开始时间不得伪造为导入时间，应标记精度或缺失原因。

查询默认采用 `recorded_at <= as_of` 的知识快照，再按有效时间切片。当前视图只返回未被更正、撤销或隔离的版本。

## 存储边界

| 存储 | 负责 | 不负责 |
|---|---|---|
| MySQL | 生产事实、关系、来源索引、事件索引、冲突状态、约束和事务 | 大文件正文、向量检索、不可变归档 |
| SQLite | 单机/测试/导出快照；复现 ABox 和离线评估 | 多写入并发、跨实例权威状态 |
| 图数据库 | 需要多跳遍历的投影图、邻居查询、路径解释 | 权威版本账、原始事件、证据正文 |
| 对象存储 | 原始文件、API 原文、OCR、快照包、哈希寻址的证据载荷 | 细粒度事务查询和关系约束 |

MySQL 是权威事实账和事件账；图数据库是可重建的查询投影；SQLite 是可携带快照；对象存储保存不可变原件。任何投影丢失都应能从 MySQL 事件和对象存储重建。

## 建议关系模型

- `fact_assertion(fact_id, class_id, subject_id, attributes_json, valid_from, valid_to, recorded_at, superseded_at, status, content_hash)`
- `relation_assertion(relation_id, relation_type, source_id, target_id, attributes_json, valid_from, valid_to, recorded_at, superseded_at, status, content_hash)`
- `source(source_id, source_kind, uri_or_key, version, observed_at, content_hash, collector, metadata_json)`
- `evidence(evidence_id, source_id, locator, quote, object_key, evidence_status, confidence, extracted_at)`
- `assertion_evidence(assertion_id, evidence_id, role)`
- `event(event_id, event_type, occurred_at, recorded_at, actor, payload_json, idempotency_key)`
- `conflict(conflict_id, subject_key, competing_assertion_ids, detected_at, resolution_status, resolution_event_id)`

`content_hash` 用于幂等和篡改检测；业务主键冲突不能靠最后写入覆盖解决。

## Git 与数据库的边界

Git 保存 TBox、关系定义、校验规则、迁移脚本、导入映射、脱敏样例和可审查的快照清单。Git 不保存生产 ABox、个人/客户原文、持续增长的事件日志或对象存储二进制。

数据库保存运行时事实、关系、事件、冲突裁决和来源索引。每次发布可生成带 schema 版本、数据截止时间和哈希的 SQLite/JSON 快照，并把快照清单提交到 Git 或对象存储，形成可复现锚点。

## 冲突、质量与历史

1. 同一业务键出现不同值时，保留全部断言，创建 `conflict`，不得静默覆盖。
2. 证据缺失、时间倒置、未知类型、关系端点不存在、来源哈希变化进入 `quarantined` 或质量队列。
3. 质量检查至少覆盖：必填来源、时间区间合法性、TBox 类型、唯一性、引用完整性、重复内容哈希、冲突未决时的查询标记。
4. 裁决是事件：记录裁决人/规则、采用的断言、被拒绝的断言和证据；历史版本保持可查询。
5. 删除采用逻辑撤销或保留期策略，原始证据按合规要求做不可逆删除，但保留删除事件和哈希占位。

## 最小读取接口

- `get_fact(fact_id, as_of_recorded=None, valid_at=None)`：返回单一时间切片中的事实及证据摘要。
- `list_assertions(subject_id, include_history=False)`：返回当前断言或完整版本链。
- `explain(assertion_id)`：返回事实、关系、事件、证据、来源和哈希链。
- `snapshot(as_of_recorded)`：生成确定性 ABox 快照，供 SQLite、图投影和评估使用。
- `rebuild_projection(snapshot_id)`：从权威账重建图数据库或搜索索引。

## 落地顺序

1. 扩展现有 `Fact`/`Relation` 合约，加入双时间、事件引用和证据引用，同时保持旧 JSON 可读。
2. 先实现 SQLite 版权威账和迁移脚本，复用 `ABoxGraph.snapshot()` 做确定性快照。
3. 将 MySQL 作为生产适配器；写入路径统一经过事件账和幂等键。
4. 增加冲突/质量队列和 `explain()`，再接入图数据库投影。
5. 最后接入对象存储原件与哈希校验，补齐恢复演练和历史回放测试。

