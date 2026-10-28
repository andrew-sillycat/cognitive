# T-007 — 数据供给

**状态：** draft
**负责人：** PLM → Web + Backend
**来源：** `architecture/` + 2026-06-11 设计会话
**Mock：** `metadata-base.html`
**Evidence：** —

## 1. 背景与目标

数据供给是 Dintal「数字世界」的 RAW 接入页面，负责登记外部来源、发现来源对象、查看 Schema / 分区 / 少量样本，并提供接入链路的轻量观测。

目标：

> 让 DataArchitect 注册和管理 RAW 来源（数据库、API、消息、文件目录），让 FDE 在接入阶段确认来源结构、字段样本和 source reference 是否可信。

数据供给不是数据底座，不是实例数据工作台，不是知识图谱查看页，不是 ETL 编排器，也不是权限决策页。它只关心：**外部 RAW 来源是什么、结构是什么、样本长什么样、接入链路是否正常。**

## 2. 用户角色

| 角色 | 核心场景 |
|------|---------|
| DataArchitect | 注册 RAW 来源、配置连接、刷新 Schema |
| FDE | 查看可用来源、来源对象、字段样本和接入链路状态 |
| 管理员 | 查看来源接入状态和平台运行状态 |
| Agent | 执行 Action 时按授权策略读取/写回数据（不在此页操作） |

## 3. Scope In

- 紧凑总览行：数据源数 / 正常 / 异常 / 待接入 + 字段总量 / 关联率（非大横框）
- 始终分栏布局：左侧数据源列表 + 右侧详情面板，默认选中第一个数据源
- 数据源卡片：类型 badge + 名称 + 对象数/字段数 + 关联进度条 + 连接状态，所有卡片高度一致
- 发现数据源（取代"注册"）：三种触发方式统一为扫描 → 候选确认 → 入库
  - 连接扫描：填连接信息，系统自动扫描库表/端点/Topic
  - 目录扫描：给目录根路径，AI 扫描子目录生成对象候选
  - 文件解析：上传表结构文档/DDL/Excel，AI 解析出数据源、对象和字段
- 编辑连接：每个数据源详情头部提供「编辑连接」入口，可修改名称、地址、数据库/根路径、凭证
  - 核心场景：模型包在外网/测试环境验证后导入目标环境，通过编辑连接直接挂载到真实数据源
- 数据库详情：对象 Tab 切换 → 字段列表（名称 + 类型 + 关联状态 + 样本值）
- API 详情：端点 Tab 切换 → 字段列表 + 样本值
- 消息详情：Topic 列表 + Schema 类型 + 字段 + Consumer Group + Lag 监控
- 文件目录详情：对象清单 + 对象定位规则 + 分区实例 + 字段列表 + 样本值
- 文件目录 AI 发现：AI 扫描并提出多个 `DataSourceObject` 候选，人工确认后入库
- 搜索和按类型过滤数据源
- 删除保护（有关联时阻止）

## 4. Scope Out

- ETL 管道编排
- 数据搬运 / 同步调度配置
- 字段关联操作（关联在业务版图执行，此处只读展示关联结果）
- 消费者启停管理
- 文件内容编辑
- 数据质量规则配置
- Agent 动作执行界面
- 平台运行时内部存储展示（不是给业务用户看的产品页面）
- 知识图谱 / 实例数据 / view 聚合层的展示

## 5. 页面结构

### 5.1 总览行（紧凑，非大横框）

```text
6 RAW 来源 · 5 正常 · 1 异常  │  270 字段  ████░░ 61%         [⊕ 发现数据源]
```

### 5.2 始终分栏布局

```text
┌─ 数据源列表 ──────────┬─ 详情面板 ──────────────────────────────────────────┐
│ [搜索...]              │                                                      │
│ [全部] [数据库] [API]  │  督查编码系统                                        │
│ [消息] [文件]          │  Oracle · extcloud.internal:1521                     │
│                        │  [编辑连接] [刷新Schema] [测试连接]                   │
│ ┌─ 督查编码系统 ●────┐ │  ────────────────────────────────────────────────    │
│ │ Oracle             │ │  [督查任务表] [督查专项表] [责任单位表] [反馈记录表]   │
│ │ 20表 · 180字段     │ │                                                      │
│ │ ████░░ 67%         │ │  字段        中文名     类型          关联    样本    │
│ │ ● 正常 · 30min前   │ │  GUID0      主键       varchar(64)   → ...  a1b2... │
│ └────────────────────┘ │  TASK_NAME  任务名称   varchar(200)  → ...  优化...  │
│                        │  ...                                                 │
│ ┌─ 组织人事系统 ─────┐ │                                                      │
│ │ REST               │ │  样本预览（前 5 字段）                                │
│ │ 3端点 · 15字段     │ │  GUID0: a1b2c3d4...                                 │
│ │ ████░░ 53%         │ │  TASK_NAME: 优化政务服务平台                         │
│ │ ● 正常 · 6h前      │ │                                                      │
│ └────────────────────┘ │                                                      │
│ ...                    │                                                      │
└────────────────────────┴──────────────────────────────────────────────────────┘
```

- 进入页面默认选中第一个数据源，右侧立即展示其详情
- 无数据源时右侧展示空状态引导：”尚无数据源，点击「发现数据源」开始接入”
- 所有数据源卡片高度一致，不因类型不同而变化
- 不存在 Tab 切换（无「平台运行时」Tab）

### 5.3 编辑连接

数据源详情头部提供「编辑连接」按钮，点击打开编辑弹窗：

```text
编辑连接 · 督查编码系统
──────────────────────────────
数据源名称:  [督查编码系统_______]
类型:        Oracle (不可改)
连接地址:    [extcloud.internal:1521____]
数据库:      [NEW_EXTCLOUD_______________]
Connector:   [extcloud_dba ▾]

                    [取消] [测试连接] [保存]
```

核心场景：模型包在外网/测试环境跑通后，导入目标环境时通过「编辑连接」直接修改地址和凭证，即可挂载到真实数据源，无需重新发现 Schema。

### 5.4 发现数据源（取代”注册”）

发现弹窗提供三种扫描模式，统一流程：触发 → AI 扫描 → 候选确认 → 入库。

```text
发现数据源
──────────────────────────────
[连接扫描●] [目录扫描] [文件解析]

（连接扫描模式）
类型:     [Oracle ▾]
连接地址: [Host____] [Port]
数据库:   [Database________]
Connector: [选择已有... ▾]

              [取消] [测试连接] [扫描结构]
```

扫描完成后展示候选列表：

```text
✓ 扫描完成 · 发现 5 张表 · 47 个字段

☑ DC_THIRD_SPECIALITEMTASK   督查任务表 · 15 字段      Phase 1
☑ DC_THIRD_SPECIALITEM       督查专项表 · 8 字段       Phase 1
☑ DC_THIRD_UNITHOLDER        责任单位表 · 6 字段       Phase 1
☑ DC_THIRD_FEEDBACK          反馈记录表 · 8 字段       Phase 1
☐ DC_SYS_LOG                 系统日志表 · 10 字段      低置信

                      [← 重新扫描]  [确认接入 4 个对象]
```

### 5.5 详情面板（点击卡片展开）

#### 数据库

```text
┌─────────────────────────────────────────────────────────────────────────┐
│ ERP 订单库                                                               │
│ MySQL · erp.internal:3306 · erp_prod · 刷新: 2h 前                    │
│ [编辑] [测试连接] [刷新Schema] [删除]                                   │
├─────────────────────────────────────────────────────────────────────────┤
│ [orders●] [order_items] [payments]                                       │
│                                                                          │
│ 字段           类型              映射                                    │
│ customer_id    varchar(32)       → Customer.identity                     │
│ order_no       varchar(64)       → Order.order_no                        │
│ amount         decimal(12,2)     → Order.amount                          │
│ status         enum              → Order.status                          │
│ created_at     datetime          ○ 未映射                                │
│ payment_terms  varchar(32)       ○ 未映射                                │
│                                                                          │
│ 已映射 4/6                                                               │
└─────────────────────────────────────────────────────────────────────────┘
```

#### API

```text
┌─────────────────────────────────────────────────────────────────────────┐
│ CRM 系统                                                                 │
│ REST · api.crm.corp.com · 刷新: 6h 前                                  │
│ [编辑] [测试连接] [刷新Schema] [删除]                                   │
├─────────────────────────────────────────────────────────────────────────┤
│ [GET /customers●] [GET /leads]                                           │
│ 提取路径: $.data.items[*]                                                │
│                                                                          │
│ 字段           类型        映射                                          │
│ $.id           string      → Customer.identity                           │
│ $.name         string      → Customer.name                               │
│ $.region       string      → Customer.region                             │
│ $.industry     string      ○ 未映射                                      │
│ $.contact.phone string     ○ 未映射                                      │
│                                                                          │
│ 已映射 3/5                                                               │
└─────────────────────────────────────────────────────────────────────────┘
```

#### 消息（Kafka）

```text
┌─────────────────────────────────────────────────────────────────────────┐
│ 订单事件流                                                               │
│ Kafka · kafka.internal:9092 · 实时                                      │
│ [编辑] [测试连接] [刷新Schema] [删除]                                   │
├─────────────────────────────────────────────────────────────────────────┤
│ order-events                                                             │
│ Schema: Avro · 5 字段 · 映射 3/5                                        │
│ [order-processor ✓] [analytics-sink · lag 120]                           │
│ ⚠ 消费延迟 > 50，可能影响实时性                                          │
│                                                                          │
│ 字段           类型        映射                                          │
│ order_id       string      → Order.order_no                              │
│ event_type     enum        ○ 未映射                                      │
│ amount         double      → Order.amount                                │
│ customer_id    string      → Customer.identity                           │
│ timestamp      long        ○ 未映射                                      │
├─────────────────────────────────────────────────────────────────────────┤
│ payment-events                                                           │
│ Schema: JSON · 3 字段 · 映射 1/3                                        │
│ [ledger-writer ✓]                                                        │
└─────────────────────────────────────────────────────────────────────────┘
```

#### 文件目录（S3）

```text
┌─────────────────────────────────────────────────────────────────────────┐
│ 供应商数据湖                                                             │
│ S3 · s3://data-lake/suppliers/ · 刷新: 10m前                            │
│ 3对象 27字段 · [AI扫描目录] [刷新Schema]                                │
├─────────────────────────────────────────────────────────────────────────┤
│ 对象列表                                                                 │
│ ✓ supplier_profile     directory_dataset  supplier_profile/             │
│   12字段 · 7已映射 · 按月分区 snapshot_date                             │
│ ✓ supplier_risk_event  directory_dataset  risk_event/                   │
│   9字段 · 4已映射 · 按日分区 event_date                                 │
│ ○ raw_certificates     raw_file_collection certificates/**/*.pdf         │
│   Phase 2 · 非结构化附件集合，仅登记文件集合                             │
├─────────────────────────────────────────────────────────────────────────┤
│ 当前对象：supplier_risk_event                                            │
│ root_relative_path: risk_event                                           │
│ path_expr: risk_event/{yyyy}/{mm}/risk_event_{yyyymmdd}.csv             │
│ partition_rule: date_path / day / event_date                             │
├─────────────────────────────────────────────────────────────────────────┤
│ 分区实例                                                                 │
│ 2026/06/risk_event_20260615.csv   1,420 rows   最新                     │
│ 2026/06/risk_event_20260614.csv   1,388 rows                            │
├─────────────────────────────────────────────────────────────────────────┤
│ 字段                  类型          映射                                  │
│ supplier_id           string        → Supplier.identity                  │
│ event_type            string        → RiskEvent.category                 │
│ event_date            date          → RiskEvent.occurred_at              │
│ severity              string        ○ 未映射                             │
└─────────────────────────────────────────────────────────────────────────┘
```

#### 文件目录 AI 发现

```text
注册文件目录数据源
Root: /architecture/80-samples
[AI 扫描目录]

AI 发现对象候选：
┌────────────────────────────────────────────────────────────┐
│ ✓ 产业资讯        directory_dataset                         │
│   Path: industry_info/{yyyy}/industry_info_{yyyymmdd}.csv   │
│   Fields: id, title, category, industry, pub_date...        │
│   Partition: day by pub_date                                │
├────────────────────────────────────────────────────────────┤
│ ✓ 工商主体快照    directory_dataset                         │
│   Path: company_snapshot/{yyyy}/{mm}/company_*.csv          │
│   Fields: unified_code, company_name, status...             │
│   Partition: month by snapshot_date                         │
├────────────────────────────────────────────────────────────┤
│ ○ 原始附件        raw_file_collection                        │
│   Path: attachments/**/*.pdf                                │
│   Phase 2 · 非结构化文件集合，不作为 Phase 1 字段表          │
└────────────────────────────────────────────────────────────┘

[编辑规则] [重新扫描] [确认注册 2 个对象]
```

AI 目录发现只产出候选：高/中置信度的结构化目录数据集可默认勾选，低置信度或非结构化集合默认不勾选。用户确认后才创建 `DataSourceObject`；每天/每月文件仍只是 partition instance。

## 6. 注册 RAW 来源

### 6.0 职责澄清：接入 = 扫描并对元数据建 profile（本轮敲定）

**接入数据源这个动作的本质，不是"配采集调度"，而是连上去 → 扫描 → 对元数据建 profile。** 一条数据源接进来，平台要产出的是：catalog/schema 结构 + **每个字段的画像**（类型、空值率、唯一度、高频值分布、PK 候选、样例值）。profile 是接入的产物，调度不是。

**三件事必须分清，不能混在接入流程里（混则退化成 Airflow/kettle）：**

| 阶段 | 在哪 | 本质 | 产出 |
|------|------|------|------|
| **接入 = 扫描建 profile** | 数据供给 `metadata-base.html` | 连接 → 扫 schema → 建字段 profile | 数据集 + 字段画像（空值率/唯一度/分布/PK候选/样例） |
| **元数据治理** | 元数据治理 `metadata-governance.html` | 在 profile 之上命名实体、整理同义词、定指标口径 | 命名后的语义层 |
| **采集调度** | （独立，非接入流程内）数据集详情 · 调度设置 | 配多久拉一次、全量/增量/CDC、游标列、容错 | 调度策略，决定"行怎么进数据集" |

**入口链路：**
```
侧栏「数据供给」(源域) → metadata-base.html
  ├─ 接入数据源 / 上传文件 → 连接 → 扫描 → 字段 Profile（空值率/唯一度/高频值/PK候选）
  └─ 页头「元数据治理 →」 → metadata-governance.html（在 profile 上命名/整理同义词）
```

- profile 展示组件（`.profile-card`：空值率/唯一值/高频值分布条）**当前已存在于元数据治理页**；接入流程目前扫完只 alert 一句、直接跳字段映射，**没把 profile 呈现出来**——这是断点。
- **采集调度（cron/增量/CDC）不属于接入流程**。接入只管"扫描建 profile"，调度是数据集接入后、在数据集详情里单独配的事，或由成图任务的触发方式承载。

> 纠偏记录：曾在接入流程里加过「采集设置」步（cron/增量/CDC），方向错了——那是调度不是 profile。接入流程该补的是「字段 Profile」呈现，不是调度。该误加步骤应回退。

### 6.1（旧 §6 起）注册弹窗顶部有两种模式切换：

```text
┌──────────────────────────────────────────────┐
│  [连接数据源●]  [AI 文件解析]                 │
└──────────────────────────────────────────────┘
```

### 6.1 模式 A — 连接数据源

步骤指示器：● ○ ○ ○ → ● ● ○ ○ → ...

1. **名称 + 类型选择**
2. **连接信息**（根据类型动态表单）
3. **Connector（认证凭证）** — 选择已有或创建
4. **测试连接 + 注册 + 自动发现 Schema**

### 6.2 模式 B — AI 文件解析

用户上传数据源说明文件（CSV / Excel / Word / PDF / SQL DDL / JSON Schema），系统调用 AI 解析文件内容，自动发现数据源、库表、API、Topic、目录对象和字段结构。该模式只生成 RAW 来源与对象结构，不做推荐真实源、不做自动绑定。

步骤指示器：● ○ ○ → ...

**Step 1 — 上传文件**

```text
┌─────────────────────────────────────────────────────────────────┐
│                                                                   │
│                    📄                                             │
│         拖拽文件到此处，或点击上传                                 │
│    支持上传数据源说明文件，系统将 AI 解析并生成 RAW 来源结构       │
│    ─────────────────────────────────────────                      │
│    CSV · Excel(.xlsx) · Word(.docx) · PDF · SQL DDL · JSON Schema │
│                                                                   │
└─────────────────────────────────────────────────────────────────┘

已上传:
┌─ 📝 督查编码系统业务表结构0610.docx        128KB  ×  ┐
├─ 📊 公文流转表数据0610.xlsx                 45KB  ×  ┤
└──────────────────────────────────────────────────────┘
                                          [开始解析]
```

- 支持拖拽或点击上传
- 最多 5 个文件
- 允许格式：`.csv`, `.xlsx`, `.xls`, `.docx`, `.doc`, `.pdf`, `.sql`, `.json`

**Step 2 — AI 解析 + 字段确认**

```text
┌ AI 正在解析文件结构...  ◐                   qwen-vl-max ┐
└─────────────────────────────────────────────────────────┘

（解析完成后：）

┌─ 已发现 ─ DC_THIRD_SPECIALITEMTASK ──────── 38 字段（展示前 7）─┐
│ ☑ GUID0             varchar(64)    a1b2c3d4...                   │
│ ☑ TASK_NAME         varchar(200)   优化政务服务"一网通办"平台     │
│ ☑ BIANMA_NUMBER     varchar(32)    DCBM-2026-001                 │
│ ☑ STATUS0           number(1)      2                             │
│ ☑ TASK_SOURCE       varchar(32)    年度重点工作任务               │
│ ☑ JJCD              varchar(8)     紧急                          │
│ ☑ SEND_DATE         date           2026-01-15                    │
└──────────────────────────────────────────────────────────────────┘

┌─ 已发现 ─ DC_THIRD_SPECIALITEM ──────────── 32 字段（展示前 5）─┐
│ ☑ GUID0             varchar(64)    item-001...                   │
│ ☑ ITEM_NAME         varchar(200)   2026年区政府重点工作推进       │
│ ...                                                               │
└──────────────────────────────────────────────────────────────────┘

                          [← 重新上传]    [确认 Schema →]
```

- AI 模型选择：docx/pdf → `qwen-vl-max`（OCR），csv/xlsx/sql/json → `deepseek-v3`（结构解析）
- 每个发现的字段前有 checkbox，默认全选
- 用户可取消不需要的字段
- 必须人工确认后才能进入下一步（不自动跳过）

**Step 3 — 命名 + 注册**

```text
数据源名称:  [督查编码系统业务表结构_____]  ← 从文件名自动推断
数据源类型:  [文档定义（表结构文档） ▾]
关联到已有数据源（可选）:  [督查编码系统（Oracle） ▾]
  └─ 关联后，解析出的 Schema 将补充到目标数据源的表/字段列表中

                            [← 返回]    [注册来源]
```

- 数据源名称从文件名自动推断，可手动修改
- 数据源类型：文档定义 / CSV / Excel / SQL DDL
- 可选"关联到已有数据源"：将解析结果合并到该数据源的 Schema 中，不单独创建新条目
- 文件导入只产生来源/Schema 草稿，不声明读写能力；读写由后续 Action 执行时决策

### 6.3 类型动态表单（模式 A）

| 类型 | 连接字段 |
|------|---------|
| 数据库（MySQL/PgSQL/Oracle/ClickHouse） | Host + Port + Database |
| API（REST/GraphQL） | Base URL + OpenAPI Spec URL |
| API（gRPC） | Base URL + OpenAPI Spec URL + Proto 路径 |
| 消息（Kafka） | Broker 地址 + Schema Registry URL + Topic 前缀过滤 |
| 消息（RabbitMQ/Pulsar） | Broker 地址 + Topic 前缀过滤 |
| 文件目录（S3/OSS） | Bucket + 路径 + 格式 + 编码 + 分隔符 + 增量策略 |
| 文件目录（FTP） | Host + Port + 远程路径 + 格式 + 编码 + 分隔符 + 增量策略 |
| 文件目录（本地） | 本地路径 + 格式 + 编码 + 分隔符 + 增量策略 |

### 6.4 DataSourceObject 元模型与注册填写规则

数据源注册分两层：`DataSource` 表示一个物理/逻辑数据源根，`DataSourceObject` 表示该数据源下一个可建模、可映射的对象。一个 `DataSource` 可以包含多个 `DataSourceObject`，不要把每个分区文件或每天文件注册成独立数据源。

```json
{
  "data_source": {
    "name": "样本 OBS 数据源",
    "category": "file",
    "type": "OBS",
    "level": "read",
    "connection": {
      "root_path": "/Users/andredw/workspace/dintal-document/architecture/80-samples"
    }
  },
  "objects": [
    {
      "name": "industry_info",
      "label": "产业资讯",
      "object_kind": "directory_dataset",
      "locator": {
        "root_relative_path": "industry_info",
        "path_expr": "industry_info/{yyyy}/industry_info_{yyyymmdd}.csv",
        "partition_rule": {
          "type": "date_path",
          "grain": "day",
          "tokens": {
            "yyyy": "year",
            "yyyymmdd": "date"
          },
          "time_field": "pub_date"
        }
      },
      "schema_format": "csv",
      "fields": [
        { "name": "id", "type": "integer" },
        { "name": "title", "type": "string" },
        { "name": "category", "type": "string" },
        { "name": "industry", "type": "string" },
        { "name": "entity", "type": "string" },
        { "name": "pub_date", "type": "date" },
        { "name": "importance", "type": "string" },
        { "name": "summary", "type": "string" },
        { "name": "source_url", "type": "string" },
        { "name": "source_site", "type": "string" },
        { "name": "crawled_at", "type": "datetime" }
      ]
    }
  ]
}
```

`DataSourceObject` 统一覆盖数据库表、API 端点、消息 Topic、文件目录数据集。前端根据 `object_kind` 渲染不同的定位字段，但字段 Schema、映射状态、权限继承、详情页对象列表使用同一对象模型。

| 来源类型 | `object_kind` | `locator` 关键字段 | 示例 |
|----------|---------------|--------------------|------|
| 数据库 | `table` | `schema`, `table` | `dc_task` |
| API | `endpoint` | `method`, `path`, `extract_expr` | `GET /customers`, `$.data.items[*]` |
| 消息 | `topic` | `topic`, `schema_subject`, `consumer_group` | `order-events` |
| 文件/OBS | `directory_dataset` | `root_relative_path`, `path_expr`, `partition_rule` | `industry_info/{yyyy}/industry_info_{yyyymmdd}.csv` |

目录数据集规则：

- `DataSource.connection.root_path` 指向数据源根，例如 `/Users/andredw/workspace/dintal-document/architecture/80-samples`。
- `DataSourceObject.locator.root_relative_path` 指向对象目录，例如 `industry_info`。
- `DataSourceObject.locator.path_expr` 表示该对象下分区文件路径，例如 `industry_info/{yyyy}/industry_info_{yyyymmdd}.csv`。
- `partition_rule` 描述如何从表达式生成/识别分区；第一阶段支持 `type=date_path`，`grain=day|month|year`。
- 每天文件是该对象的 partition instance，不是新的 `DataSourceObject`。

### 6.5 Action 授权边界

读写不是数据源属性，不在数据供给页配置。数据源只声明来源与结构；当 Action / Agent 需要读取或写回时，由执行上下文、策略和审批流决定是否允许。

```text
RAW 来源：声明连接、对象、字段、分区
Action：声明要读什么、写什么、为什么写
授权策略：在 Action 执行时判断是否允许
```

## 7. 数据绑定

| 区域 | 字段 | 合约来源 | 阶段 |
|------|------|---------|------|
| 总览条 | 数据源总数/正常/异常/待接入 | `GET /api/cognitive/datasources/summary` | Phase 1 |
| 总览条 | 字段总量/已映射/映射率 | `summary.fields_total / fields_mapped` | Phase 1 |
| 卡片 | 数据源名称/类型 | `GET /api/cognitive/datasources` | Phase 1 |
| 卡片 | 对象数/字段数/映射数 | `datasources[].stats` | Phase 1 |
| 卡片 | 连接状态 | `datasources[].connection_status` | Phase 1 |
| 卡片 | 最近刷新时间 | `datasources[].last_refreshed` | Phase 1 |
| 详情-数据库 | 表列表 + 字段列表 | `GET /api/cognitive/datasources/{id}/schema` | Phase 1 |
| 详情-API | 端点列表 + 提取路径 + 字段 | `schema.endpoints[]` | Phase 1 |
| 详情-消息 | Topic + Schema + Consumer Group + Lag | `schema.topics[]` | Phase 1 |
| 详情-文件 | 对象清单 + 对象定位 + 分区实例 + 抽样字段 | `schema.objects[]`, `objects[].locator`, `objects[].partitions[]` | Phase 1 |
| 文件目录-AI发现 | 目录根扫描 + 对象候选 + path_expr/partition_rule 建议 | `POST /api/cognitive/datasources/discover-directory` | Phase 1 |
| 文件目录-确认对象 | 勾选候选对象 + 编辑规则 + 确认入库 | `POST /api/cognitive/datasources/confirm-directory-objects` | Phase 1 |
| 字段映射 | 映射目标（EntityType.property） | `GET /api/cognitive/datasources/{id}/mappings` | Phase 1（只读） |
| 平台运行时 | Metadata / Artifact / Semantic Registry / RAW Source Ref | `GET /api/cognitive/datasources/runtime-sources` | Phase 1（只读） |
| 文件导入-解析 | AI 解析结果（表+字段+类型+样本） | `POST /api/cognitive/datasources/discover-from-file` | Phase 1 |
| 文件导入-确认 | 勾选字段 + 命名 + 关联 | `POST /api/cognitive/datasources/confirm-file-schema` | Phase 1 |

## 9. 交互规则

### 9.1 顶层 Tab

**Given** 用户进入数据供给页
**When** 页面加载完成
**Then** 默认选中「RAW」Tab
**And** 页面展示外部来源列表和注册入口

**Given** 用户点击「平台运行时」
**When** Tab 切换
**Then** 页面只读展示平台内置数据源：Managed Metadata、Managed Artifact、Semantic Registry、RAW Source Ref

### 9.2 卡片选中展开详情

**Given** 用户点击某个数据源卡片
**When** 卡片被选中
**Then** 卡片高亮选中态
**And** 卡片网格下方展开该数据源的详情面板
**And** 详情面板按数据源类型渲染不同内容

### 9.3 注册流程 — 连接模式

**Given** 用户点击「+ 注册数据源」
**When** 弹窗打开
**Then** 默认选中「连接数据源」模式
**And** 显示数据库类型的连接表单

**Given** 用户切换类型下拉
**When** 类型变为 API / 消息 / 文件目录
**Then** 连接信息表单动态切换为对应类型的字段

### 9.4 注册流程 — 文件发现模式

**Given** 用户在注册弹窗点击「从文件发现 Schema」
**When** 模式切换
**Then** 界面切换为文件上传区（Step 1）

**Given** 用户上传了 1-5 个允许格式的文件
**When** 点击「开始解析」
**Then** 进入 Step 2，显示 AI 解析 loading
**And** loading 中显示正在使用的 AI 模型名称

**Given** AI 解析完成
**When** 结果展示
**Then** 每个发现的表以卡片形式展示
**And** 每个字段有 checkbox + 字段名 + 类型 + 样本值
**And** checkbox 默认全部勾选

**Given** 用户取消部分字段勾选并点击「确认 Schema」
**When** 进入 Step 3
**Then** 只有被勾选的字段进入最终注册

**Given** 用户在 Step 3 点击「注册数据源」
**When** 注册完成
**Then** 弹窗关闭
**And** 数据源（新建或合并）反映在卡片网格中

### 9.4 注册流程 — 文件目录 AI 发现

**Given** 用户选择文件目录类型并填写 Root 路径
**When** 用户点击「注册 + 发现 Schema」或「AI 扫描目录」
**Then** 后端扫描 Root 下的子目录、文件名模式、样本表头和日期规律
**And** 返回多个对象候选，而不是只返回一个目录对象

**Given** AI 返回对象候选
**When** 候选包含结构化 CSV/Excel/Parquet 目录
**Then** 以 `directory_dataset` 展示 path_expr、partition_rule、字段样本和置信度

**Given** AI 返回 PDF/图片/附件集合
**When** 该集合无法形成字段 Schema
**Then** 以 `raw_file_collection` 标记为 Phase 2，默认不勾选，不进入 Phase 1 必需 UI

**Given** 用户确认候选对象
**When** 点击「确认注册对象」
**Then** 只为勾选对象创建 `DataSourceObject`
**And** 每天/每月文件只作为 partition instance 挂在对象详情里

### 9.5 平台运行时只读

**Given** 用户进入「平台运行时」Tab
**When** 页面加载完成
**Then** 展示 Managed Metadata、Managed Artifact、Semantic Registry、RAW Source Ref
**And** 只提供查看入口，不提供注册、编辑、删除或权限配置入口

### 9.5 删除保护

**Given** 数据源存在已映射字段
**When** 用户点击 [删除]
**Then** 系统阻止删除
**And** 提示「该数据源有 N 个字段已映射到业务对象，请先解除映射」

**Given** 数据源无映射
**When** 用户点击 [删除]
**Then** 弹出确认对话框
**And** 确认后删除

### 9.6 消息 Lag 告警

**Given** 某 Topic 的 Consumer Group lag > 50
**When** 详情渲染
**Then** 展示黄色告警「⚠ 消费延迟 > 50，可能影响实时性」

### 9.7 连接异常

**Given** 数据源 connection_status = 'err'
**When** 卡片渲染
**Then** 状态点显示红色 ⚠ 异常
**And** 详情区展示「连接异常」+ 提供「测试连接」操作

## 10. 状态矩阵

| 区域 | 默认 | Loading | Empty | Error |
|------|------|---------|-------|-------|
| 总览条 | 统计 + 进度 | 数字骨架 | 0 数据源 | 加载失败 + 重试 |
| 卡片网格 | 全部卡片 | 卡片骨架 | 尚无数据源 · 点击注册 | 加载失败 |
| 详情-数据库 | 表Tab + 字段表 | 字段骨架 | 尚无 Schema · 点击刷新 | Schema 获取失败 |
| 详情-API | 端点Tab + 字段 | 骨架 | 尚无端点 | 获取失败 |
| 详情-消息 | Topic + CG + Lag | 骨架 | 尚无 Topic | 获取失败 |
| 详情-文件 | 对象清单 + 分区实例 + 字段 | 骨架 | 尚无对象 · 点击 AI 扫描目录 | 目录扫描失败 |
| 平台运行时 | 四类内置数据源只读卡片 | 骨架 | 暂无运行时沉淀 | 加载失败 |

## 11. Red Lines

1. **不做 ETL 编排** — 只管"有什么数据源"，不管"怎么搬数据"
2. **连接凭证不明文展示** — Connector 只显示名称和状态，不暴露密码/token
3. **字段映射操作不在此页面** — 映射在业务版图执行，此处只读展示映射结果
4. **删除有映射的数据源必须阻止** — 提示先解除映射
5. **读写由 Action 决策** — 数据源页不配置读写能力，不展示权限配置入口
6. **消息 Topic 不做消费者管理** — 只展示消费组状态，不做启停操作
7. **文件目录不做文件编辑** — 只做目录挂载、AI Schema 发现、对象确认和分区实例展示
8. **文件目录源可包含多个对象** — 一个 `DataSource` 下允许多个 `DataSourceObject`，不能把目录源等同于单一对象
9. **分区文件不是对象** — 每天/每月文件只作为 partition instance 展示，不创建独立 `DataSourceObject`
10. **AI 目录发现必须人工确认** — AI 只产出对象候选，用户确认后才入正式对象模型；低置信度和非结构化集合默认不勾选
11. **不伪造数据源状态** — connection_status 必须来自真实探测
12. **映射率来自实际 binding** — 不伪造映射数字
13. **注册表单按类型动态切换** — 不允许用一套表单糊弄所有类型
14. **文件导入必须人工确认** — AI 解析结果展示 checkbox 列表，用户逐字段勾选确认后才创建数据源，不允许自动跳过确认步骤
15. **文件导入不声明读写能力** — 文件导入只产生来源/Schema 草稿，不提供访问级别选择

## 12. Web 任务

- 实现总览条：数据源统计 + 字段映射进度条
- 实现两个顶层 Tab：RAW / 平台运行时
- RAW Tab 实现外部来源卡片网格：动态渲染各数据源卡片
- RAW Tab 实现卡片点击展开详情面板
- 平台运行时 Tab 实现只读数据源清单：Managed Metadata、Managed Artifact、Semantic Registry、RAW Source Ref
- 详情-数据库：表 Tab 切换 + 字段表
- 详情-API：端点 Tab 切换 + 提取路径 + 字段表
- 详情-消息：Topic 列表 + Schema 字段 + Consumer Group badge + Lag 告警
- 详情-文件目录：对象清单 + 对象定位规则 + 分区实例 + 抽样字段表；目录树仅作为发现证据，不作为主对象模型
- 注册弹窗-模式切换：顶部「连接数据源 / 从文件发现 Schema」Tab
- 注册弹窗-连接模式：步骤化 + 类型动态表单（数据库/API/消息/文件目录各自表单）
- 注册弹窗-文件目录：Root 路径提交后展示 AI 扫描目录提示，生成多个 `DataSourceObject` 候选
- 文件目录候选确认：展示 `directory_dataset` / `raw_file_collection`、path_expr、partition_rule、字段样本、置信度和 Phase 标记
- 注册弹窗-文件模式 Step 1：拖拽/点击上传区 + 已上传文件列表（图标+名称+大小+删除）
- 注册弹窗-文件模式 Step 2：AI 解析 loading 态 + 解析结果展示（表×字段列表，每字段带 checkbox）
- 注册弹窗-文件模式 Step 3：数据源命名（自动推断）+ 类型选择 + 关联已有数据源（可选）
- 删除保护：有映射时阻止，无映射时二次确认
- 连接异常态：红色状态 + 测试连接入口
- 映射状态只读展示
- 搜索数据源

## 13. Backend 任务

- `GET /api/cognitive/datasources/summary` — 返回总数/正常/异常/待接入/字段总量/已映射
- `GET /api/cognitive/datasources` — 返回数据源列表（含 stats + connection_status）
- `GET /api/cognitive/datasources/{id}/schema` — 按类型返回 tables/endpoints/topics/objects；文件类型返回 `objects[]` + `locator` + `partitions[]`
- `GET /api/cognitive/datasources/{id}/mappings` — 返回字段映射结果（只读）
- `GET /api/cognitive/datasources/runtime-sources` — 返回平台运行时只读数据源清单（Managed Metadata / Artifact / Semantic Registry / RAW Source Ref）
- `POST /api/cognitive/datasources` — 注册数据源（含类型动态校验）
- `POST /api/cognitive/datasources/discover-from-file` — 文件上传 + AI Schema 发现
  - 入参：multipart/form-data（文件列表，最多 5 个）
  - 返回：`{tables: [{name, field_count, fields: [{name, type, sample, selected}]}]}`
  - 后端调用 AI 模型：docx/pdf → qwen-vl-max，csv/xlsx/sql/json → deepseek-v3
- `POST /api/cognitive/datasources/discover-directory` — 文件目录 Root AI 扫描 + 对象候选发现
  - 入参：`{data_source_id?, root_path, include_globs?, exclude_globs?}`
  - 返回：`{candidates: [{name, label, object_kind, locator, schema_format?, fields?, confidence, phase, selected}]}`
  - 结构化目录候选使用 `object_kind=directory_dataset`；非结构化附件集合使用 `object_kind=raw_file_collection` 且 `phase=phase-2`
- `POST /api/cognitive/datasources/confirm-directory-objects` — 确认目录对象候选
  - 入参：`{data_source_id, objects: [{name, label, object_kind, locator, selected_fields?}]}`
  - 只为确认对象创建 `DataSourceObject`；分区文件写入 partition 元数据，不创建对象记录
- `POST /api/cognitive/datasources/confirm-file-schema` — 确认文件导入的 Schema
  - 入参：`{name, type, link_source_id?, tables: [{name, fields: [checked field names]}]}`
  - 当 link_source_id 非空时，将 Schema 合并到目标数据源
  - 当 link_source_id 为空时，创建新的数据源条目
- `POST /api/cognitive/datasources/{id}/test-connection` — 测试连接
- `POST /api/cognitive/datasources/{id}/refresh-schema` — 刷新 Schema 发现
- `DELETE /api/cognitive/datasources/{id}` — 删除（有映射时 400 阻止）
- 消息类型需额外返回 consumer_groups + lag 数据
- 文件类型需返回 `objects[]` + `directory_tree` + `locator` + `partitions[]` + format/strategy 元信息

## 14. 验收标准

### 场景 1：总览条展示全局统计

**Given** 用户进入数据供给页
**When** 页面加载完成
**Then** 总览条显示数据源数、正常/异常/待接入、字段总量、映射率进度条

### 场景 2：Tab 过滤

**Given** 用户点击「消息」Tab
**When** Tab 切换
**Then** 卡片网格只展示消息类型的数据源

### 场景 3：数据库详情

**Given** 用户点击 ERP 订单库卡片
**When** 详情展开
**Then** 展示表 Tab（orders / order_items / payments）+ 字段表 + 映射状态

### 场景 4：API 详情

**Given** 用户点击 CRM 系统卡片
**When** 详情展开
**Then** 展示端点 Tab（GET /customers / GET /leads）+ 提取路径 + 字段表

### 场景 5：消息详情含 Lag 监控

**Given** 用户点击订单事件流卡片
**When** 详情展开
**Then** 展示 Topic 列表 + Consumer Group + Lag 数值
**And** lag > 50 时展示黄色告警

### 场景 6：文件目录详情

**Given** 用户点击样本 OBS 数据源卡片
**When** 详情展开
**Then** 展示 Root、对象清单、当前对象 locator、分区实例和字段表
**And** 对象清单包含多个 `DataSourceObject`，而不是把整个目录源当成单一对象
**And** `raw_file_collection` 标记为 Phase 2，不要求 Phase 1 字段映射

### 场景 7：文件目录 AI 发现

**Given** 用户注册文件目录数据源并填写 Root
**When** 点击 AI 扫描目录
**Then** 返回多个对象候选，包含 `object_kind`、`path_expr`、`partition_rule`、字段样本和置信度
**And** 用户必须确认候选后才创建 `DataSourceObject`
**And** 每天/每月文件只出现在分区实例，不出现在对象清单

### 场景 8：注册动态表单

**Given** 用户打开注册弹窗
**And** 选择类型为 Kafka
**Then** 连接信息变为 Broker 地址 + Schema Registry + Topic 前缀

**Given** 用户选择类型为 S3
**Then** 连接信息变为 Bucket 路径 + 格式 + 编码 + 分隔符 + 增量策略

### 场景 8：删除保护

**Given** 数据源有 3 个字段已映射
**When** 用户点击删除
**Then** 系统阻止并提示先解除映射

### 场景 9：平台运行时只读

**Given** 用户点击「平台运行时」
**When** 页面加载完成
**Then** 展示平台内置数据源清单
**And** 每项只提供查看入口
**And** 不出现注册、编辑、删除或权限配置入口

### 场景 10：mock 可见页面不包含设计说明

**Given** 设计人员打开 `metadata-base.html`
**When** 查看页面可见内容
**Then** 页面呈现正式产品样式
**And** 可见区域不出现设计说明或实现注解

### 场景 11：文件导入模式切换

**Given** 用户打开注册弹窗
**When** 点击「从文件发现 Schema」Tab
**Then** 弹窗内容切换为文件上传区
**And** 原连接模式表单隐藏

### 场景 12：文件上传

**Given** 用户在文件模式 Step 1
**When** 拖拽/选择 CSV/DOCX/PDF/XLSX/SQL 文件
**Then** 文件出现在已上传列表（图标+名称+大小）
**And** 可点击 × 移除单个文件
**And** 最多 5 个文件

### 场景 13：AI 解析 + 字段确认

**Given** 用户点击「开始解析」
**When** 进入 Step 2
**Then** 显示 AI 解析 loading 态（spinner + 使用模型名称）
**And** 解析完成后展示发现的表和字段
**And** 每个字段前有 checkbox（默认勾选）
**And** 用户可取消不需要的字段
**And** 必须点击「确认 Schema」才进入下一步

### 场景 14：关联已有数据源

**Given** 用户在 Step 3 选择「关联到已有数据源 → 督查编码系统（Oracle）」
**When** 点击注册
**Then** 解析出的表/字段合并到督查编码系统的 Schema 中
**And** 不创建独立的新数据源条目

### 场景 15：独立创建数据源

**Given** 用户在 Step 3 选择「不关联 — 创建独立数据源」
**When** 点击注册
**Then** 以文件名推断的名称创建新的数据源
**And** 新数据源出现在卡片网格中
