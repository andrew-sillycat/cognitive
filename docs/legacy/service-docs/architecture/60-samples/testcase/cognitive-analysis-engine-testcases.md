# 认知中心分析引擎测试用例

## 1. 测试目标

验证认知中心分析引擎能够稳定把本体、事实、关系、来源、证据、质量和场景输入聚合为页面级 ViewModel，并在空数据、缺口、冲突和依赖异常时给出确定输出。

测试边界：

- 测试分析引擎的确定性聚合、统计、评分和缺口归因。
- 不测试事实抽取、TrustGate 裁决、LLM 生成、数据库写入和 Agent Runtime。
- 所有输入使用 fake reader 或固定 fixture。

## 2. 通用测试夹具

### 2.1 上汽销售场景 modelpack

```yaml
model_pack:
  id: saic-sales
  name: 上汽销售场景包

entity_types:
  - id: Customer
    label: 客户
    cognitive_domain: business_operation
  - id: VehicleModel
    label: 车型
    cognitive_domain: business_operation
  - id: Dealer
    label: 经销商
    cognitive_domain: management_architecture
  - id: SalesLead
    label: 销售线索
    cognitive_domain: business_operation
  - id: SalesOwner
    label: 销售顾问
    cognitive_domain: management_architecture

relation_types:
  - id: CustomerInterestedInVehicleModel
    label: 客户关注车型
    source: Customer
    target: VehicleModel
  - id: DealerOwnsSalesLead
    label: 经销商负责线索
    source: Dealer
    target: SalesLead
  - id: CustomerCreatesSalesLead
    label: 客户产生线索
    source: Customer
    target: SalesLead
  - id: SalesOwnerOwnsSalesLead
    label: 销售顾问跟进线索
    source: SalesOwner
    target: SalesLead

scenarios:
  - id: lead-followup
    name: 线索跟进提醒
    required_entity_types:
      - Customer
      - SalesLead
      - Dealer
      - SalesOwner
    required_relation_types:
      - CustomerCreatesSalesLead
      - DealerOwnsSalesLead
      - SalesOwnerOwnsSalesLead
    required_sources:
      - crm
      - dealer-system
```

### 2.2 默认事实统计

```yaml
entity_counts:
  Customer: 100
  VehicleModel: 20
  Dealer: 10
  SalesLead: 300
  SalesOwner: 30

relation_counts:
  CustomerInterestedInVehicleModel: 180
  DealerOwnsSalesLead: 300
  CustomerCreatesSalesLead: 300
  SalesOwnerOwnsSalesLead: 280
```

### 2.3 默认数据源覆盖

```yaml
sources:
  - id: crm
    name: CRM
    covered_entity_types: [Customer, SalesLead, SalesOwner]
    covered_relation_types: [CustomerCreatesSalesLead, SalesOwnerOwnsSalesLead]
    last_run_status: success
  - id: dealer-system
    name: 经销商系统
    covered_entity_types: [Dealer, SalesLead]
    covered_relation_types: [DealerOwnsSalesLead]
    last_run_status: success
  - id: official-site
    name: 官网
    covered_entity_types: [VehicleModel]
    covered_relation_types: [CustomerInterestedInVehicleModel]
    last_run_status: success
```

## 3. HomeTwin 首页总览测试

### TC-HOME-001 正常生成首页总览

输入：

- 使用通用 modelpack。
- 使用默认事实统计。
- 使用默认数据源覆盖。

预期：

```text
HomeTwinView.nodes 数量 = 5
HomeTwinView.edges 数量 = 4
stats.entity_type_count = 5
stats.relation_type_count = 4
stats.entity_instance_count = 460
stats.relation_instance_count = 1060
stats.datasource_count = 3
SalesLead node.instance_count = 300
Dealer node.domain = management_architecture
SalesLead node.domain = business_operation
```

### TC-HOME-002 空事实但有本体

输入：

```yaml
entity_counts: {}
relation_counts: {}
sources: []
```

预期：

```text
nodes 数量 = EntityType 数量
edges 数量 = RelationType 数量
stats.entity_instance_count = 0
stats.relation_instance_count = 0
所有 node.instance_count = 0
所有 node.quality_state = unknown
不报错
```

### TC-HOME-003 非法关系不生成边

输入：

```yaml
relation_types:
  - id: InvalidRelation
    source: Customer
    target: MissingType
```

预期：

```text
InvalidRelation 不进入 HomeTwinView.edges
生成 model_gap 或 quality finding
接口不返回 500
```

### TC-HOME-004 认知域统计正确

输入：

- Customer、VehicleModel、SalesLead 为 business_operation。
- Dealer、SalesOwner 为 management_architecture。

预期：

```text
domains[business_operation].entity_type_count = 3
domains[management_architecture].entity_type_count = 2
domains[shared_foundation].entity_type_count = 0 或不返回空项
```

## 4. 场景分析测试

### TC-SCENARIO-001 场景完全就绪

输入：

- Scenario = lead-followup。
- 所有 required_entity_types 存在且实例数大于 0。
- 所有 required_relation_types 存在且关系实例数大于 0。
- required_sources 均存在且最近采集成功。
- 证据覆盖充分。
- verified_ratio >= 0.9。

预期：

```text
readiness.state = ready
readiness.score >= 0.85
gaps 为空
```

### TC-SCENARIO-002 缺少关系实例

输入：

```yaml
relation_counts:
  SalesOwnerOwnsSalesLead: 0
```

预期：

```text
readiness.state = partial 或 blocked
gaps 包含 relation_gap
gap.anchor.id = SalesOwnerOwnsSalesLead
gap.suggested_action.action_type = backfill_relation
```

### TC-SCENARIO-003 缺少数据源

输入：

```yaml
required_sources: [crm]
sources: []
```

预期：

```text
gaps 包含 source_gap
readiness.source_coverage = 0
gap.suggested_action.owner_role = DataOps
```

### TC-SCENARIO-004 事实存在但证据缺失

输入：

```yaml
entity_counts:
  SalesLead: 300
evidence_counts:
  SalesLead: 0
```

预期：

```text
gaps 包含 evidence_gap
readiness.evidence_coverage = 0
```

### TC-SCENARIO-005 模型缺口优先于数据缺口

输入：

```yaml
scenario.required_entity_types: [TestDrive]
ontology.entity_types 不包含 TestDrive
```

预期：

```text
gaps 包含 model_gap
不生成 TestDrive 的 data_gap
原因: EntityType 不存在时不能判断实例缺失
```

### TC-SCENARIO-006 数据缺口

输入：

```yaml
ontology.entity_types 包含 TestDrive
entity_counts:
  TestDrive: 0
```

预期：

```text
gaps 包含 data_gap
gap.suggested_action.action_type = configure_collection_skill 或 backfill_data
```

### TC-SCENARIO-007 消费缺口

输入：

```yaml
oag_query_failures:
  - scenario_id: lead-followup
    query: 查线索最近跟进记录
    reason: missing_relation
```

预期：

```text
gaps 包含 consumption_gap
gap.anchor 指向 QueryView 或 Scenario
gap.description 包含 missing_relation 语义
```

## 5. 实体详情测试

### TC-ENTITY-001 实体详情包含属性和溯源

输入：

```yaml
entity:
  entity_type: SalesLead
  entity_id: lead-001
facts:
  state: 已看车
  entered_at: 2026-05-25
  owner: 张三
evidence:
  - CRM record
  - call transcript
```

预期：

```text
EntityDetailView.entity_type = SalesLead
EntityDetailView.entity_id = lead-001
attributes 数量 = 3
provenance 数量 = 2
quality_state = verified
```

### TC-ENTITY-002 实体不存在

输入：

```yaml
entity_type: SalesLead
entity_id: missing
```

预期：

```text
返回 CognitiveErrorNotFound
HTTP handler 映射为 404
不返回空的 verified 实体
```

### TC-ENTITY-003 属性级质量状态保留

输入：

```yaml
facts:
  phone:
    value: "138****0000"
    quality_state: verified
  budget:
    value: "20-30万"
    quality_state: candidate
  owner:
    value: "张三"
    quality_state: conflict
```

预期：

```text
attributes.phone.quality_state = verified
attributes.budget.quality_state = candidate
attributes.owner.quality_state = conflict
EntityDetailView.quality_state 按聚合规则计算
```

## 6. 关系邻域测试

### TC-NEIGHBOR-001 一跳邻域

输入：

```yaml
center:
  entity_type: SalesLead
  entity_id: lead-001
relations:
  - SalesOwnerOwnsSalesLead: owner-001 -> lead-001
  - CustomerCreatesSalesLead: customer-001 -> lead-001
```

预期：

```text
nodes 包含 SalesLead、SalesOwner、Customer
edges 数量 = 2
center.distance = 0
其他节点 distance = 1
```

### TC-NEIGHBOR-002 depth 限制

输入：

```yaml
depth: 1
底层存在二跳关系
```

预期：

```text
不返回二跳节点
不返回二跳边
```

### TC-NEIGHBOR-003 冲突关系

输入：

```yaml
同一个 SalesLead 有两个 conflict owner 关系
```

预期：

```text
stats.conflict_edge_count > 0
相关 edge.quality_state = conflict
```

## 7. 数据源覆盖测试

### TC-SOURCE-001 来源覆盖多个实体类型

输入：

```yaml
source: crm
covered_entity_types: [Customer, SalesLead, SalesOwner]
covered_relation_types: [CustomerCreatesSalesLead, SalesOwnerOwnsSalesLead]
```

预期：

```text
SourceCoverageView.covered_entity_types 数量 = 3
SourceCoverageView.covered_relation_types 数量 = 2
coverage_rate 根据总 EntityType / RelationType 数计算
health = healthy
```

### TC-SOURCE-002 最近采集失败

输入：

```yaml
source: crm
latest_supply_run_status: failed
```

预期：

```text
SourceCoverageView.health = warning 或 broken
场景依赖 crm 时可生成 source_gap
```

## 8. 质量分测试

### TC-QUALITY-001 质量分计算

输入：

```yaml
verified: 80
candidate: 10
conflict: 5
rejected: 5
total: 100
```

预期：

```text
quality_score = 0.86
quality_state = verified
```

### TC-QUALITY-002 冲突比例过高

输入：

```yaml
verified: 30
candidate: 20
conflict: 40
rejected: 10
total: 100
```

预期：

```text
quality_score = 0.48
quality_state = conflict
生成 quality_gap
```

## 9. HTTP 集成测试

### TC-HTTP-001 首页 API

请求：

```http
GET /api/home/twin?tenantId=default
```

预期：

```text
HTTP 200
body.tenant_id = default
body.nodes 字段存在
body.edges 字段存在
body.stats 字段存在
body.scenarios 字段存在
body.sources 字段存在
```

### TC-HTTP-002 场景详情 API

请求：

```http
GET /api/cognitive/scenarios/lead-followup?tenantId=default
```

预期：

```text
HTTP 200
body.scenario_id = lead-followup
body.readiness 字段存在
body.gaps 字段存在
```

### TC-HTTP-003 实体不存在映射 404

请求：

```http
GET /api/cognitive/entities/SalesLead/missing?tenantId=default
```

预期：

```text
HTTP 404
body.error.code = not_found
```

## 10. 非功能测试

### TC-NFR-001 Handler 薄封装

检查点：

```text
handlers.go 不直接计算 readiness_score
handlers.go 不直接计算 quality_score
handlers.go 不遍历底层 EntityType / RelationType 做图谱投影
```

### TC-NFR-002 不直接调用 LLM

检查点：

```text
cognitive/ 内不 import LLM SDK
cognitive/ 内不直接调用 LLM API
```

### TC-NFR-003 不直接操作数据库

检查点：

```text
cognitive/ 内不直接持有 MySQL client
cognitive/ 内不直接持有 MinIO client
cognitive/ 通过 reader port 获取数据
```

### TC-NFR-004 不引入 Agent 状态运行时

检查点：

```text
cognitive/ 不定义 Agent task queue
cognitive/ 不定义 Agent session state
cognitive/ 不定义 ontology to agent runtime compiler
cognitive/ 只输出 OAG consumption view 和 GapSignal
```
