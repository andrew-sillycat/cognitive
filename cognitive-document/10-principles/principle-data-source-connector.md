# 数据源接入原则（Data Source Connector）

## 定位

本原则定义数据源接入的分层设计。平台预置 Connector 类型，行业包选用并声明映射，部署时注入连接参数。

## 分层

```
平台层（预置能力）       行业包层（设计时声明）        部署层（运行时配置）
┌──────────────┐      ┌─────────────────────┐    ┌──────────────────┐
│ Connector 类型│      │ data_sources:        │    │ 连接参数          │
│ mysql         │ ←选用─│   connector: mysql  │    │ host/port/密码    │
│ api_rest      │      │   binds: [...]      │    │ token/证书        │
│ file_csv      │      │   field_map: {...}  │    │ 环境变量/页面配置  │
│ webhook       │      │   refresh: {...}    │    │                  │
│ ...           │      └─────────────────────┘    └──────────────────┘
└──────────────┘
```

## 平台预置 Connector 类型

```yaml
connectors:
  mysql:           # 关系型数据库（MySQL / PostgreSQL）
  api_rest:        # REST API 拉取
  api_graphql:     # GraphQL API
  file_csv:        # CSV / Excel 文件导入
  file_json:       # JSON / JSONL 文件导入
  message_kafka:   # Kafka 消息订阅
  message_mq:      # RabbitMQ / RocketMQ 消息订阅
  webhook:         # 被动接收外部推送
```

行业包只能从此目录选用，不能发明新的 Connector 类型。新增 Connector 类型是平台能力演进。

## 行业包 YAML 声明格式

```yaml
data_sources:
  - key: ds-ducha-01                    # 唯一标识
    name: 督查编码系统                    # 展示名
    connector: mysql                     # 选用平台 Connector 类型
    category: 业务系统                   # 分类（业务系统/基础平台/AI服务/外部数据）
    description: 督查编码系统主库
    refresh:
      frequency: realtime               # realtime/hourly/daily/weekly/manual
      mode: incremental                 # incremental/full
    health:
      timeout: 300s                     # 超时判异常
    binds:
      - entity_type: Task
        object: DC_THIRD_SPECIALITEMTASK # 源端对象名（表名/接口名）
        identity_map:
          GUID0: GUID0                  # 源端主键 → 本体 identity_field
        field_map:
          TASK_NAME: TASK_NAME          # 本体属性 ← 源端字段
          STATUS0: STATUS0
          ITEM_GUID: ITEM_GUID
          SEND_DATE: SEND_DATE

      - entity_type: UnitHolder
        object: DC_THIRD_ADDITION_UNITHOLDER
        identity_map:
          GUID0: TASK_GUID
        field_map:
          TASK_GUID: TASK_GUID
          HOLDER_TYPE: AIWARNING_ATTENTION

  - key: ds-ducha-02
    name: 组织人事系统
    connector: api_rest
    category: 基础平台
    description: 提供单位名称、领导信息
    refresh:
      frequency: daily
      mode: full
    health:
      timeout: 86400s
    binds:
      - entity_type: UnitHolder
        object: ORG_UNIT
        identity_map:
          GUID0: GUID0
        field_map:
          UNIT_NAME: UNIT_NAME

  - key: ds-ducha-04
    name: AI 审核服务
    connector: api_rest
    category: AI 服务
    description: AI 进度分析和审核结果
    refresh:
      frequency: manual
      mode: incremental
    health:
      timeout: 0
    binds:
      - entity_type: Task
        object: AI_TASK_ANALYSIS
        identity_map:
          GUID0: GUID0
        field_map:
          JINDU_STATUS_REASON: JINDU_STATUS_REASON
```

## 什么在 YAML，什么不在 YAML

| 内容 | 在 YAML（设计时） | 在数据供给页面（部署时） |
|------|:---:|:---:|
| 数据源标识（key/name） | ✅ | 展示 |
| Connector 类型 | ✅ | 展示 |
| 映射关系（binds/field_map） | ✅ | 可覆盖（L2 增量） |
| 刷新策略（frequency/mode） | ✅ | 可覆盖 |
| 连接参数（host/port/密码） | ❌ | ✅ |
| 认证信息（token/证书） | ❌ | ✅ |
| 同步状态（最近成功/失败） | ❌ | ✅（运行时数据） |

## 与 EntityTypeDef 的关系

之前 `bound_sources` 写在 EntityTypeDef 里（从对象视角）。现在改为 `data_sources` 独立声明（从数据源视角）：

- **旧**：对象说"我的数据从哪来"
- **新**：数据源说"我供给哪些对象"

两种视角能互推。选数据源视角作为 source of truth，因为：
1. 一个数据源通常供多个对象，集中声明更清晰
2. 数据工程师的心智模型是"一个系统对接了哪些对象"
3. 避免同一个数据源的信息散落在多个 EntityTypeDef 里

EntityTypeDef 里的 `bound_sources` 字段废弃，由 `data_sources[].binds` 替代。

## 约束

1. **行业包不能发明 Connector 类型** — 只能从平台目录选用
2. **连接参数不进 YAML** — 密码、token 等绝对不能进版本控制
3. **一个 bind 只映射到一个 EntityType** — 不允许一个 bind 写多个对象
4. **field_map 方向固定**：左边是本体属性 key，右边是源端字段名
5. **identity_map 必填** — 没有 identity 映射就不知道怎么做去重和更新
6. **同一属性可以被多个数据源供给** — 冲突解决走 conflict_strategy
