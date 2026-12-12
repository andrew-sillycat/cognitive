# DataSource / Dataset 数据供给上下文设计文档

**日期**：2026-06-21
**状态**：草稿，待 Review
**方法**：DDD（限界上下文 / 聚合根 / 值对象 / 端口与适配器）
**关联**：`metadata-base-spec.md`(T-007)、`ai-workbench.md §5`、`recommendation-engine-spec.md`(L0-7)、`T-007-data-supply/evidence.md`(5 个 404)

---

## 1. 背景与动机

当前"文件 / 表 / 数据"在系统里三处打架，且"单文件上传该归 datasource 还是 dataset"没有定论：

| 现有概念 | 是什么 | 问题 |
|---|---|---|
| `DataSource` category=`file` | 文件**目录源**（可反复扫描、内嵌多对象） | "源"和"数据集"压在一层 |
| `data_source_object`（表/端点/topic/文件模式） | 源内的对象 | 事实上就是 dataset，没这么叫 |
| `WorkbenchDocument`（熔炉坊 §5） | 会话临时文档 | 与上面两者关系不清 |
| `asset_set`（督办附件等） | 文件作为**实体属性的值** | 实例数据，另一上下文，不混入 |

核心洞察：**"连接"和"数据集"是两个职责，被错误地压在 DataSource 一层**。问数、字段映射、元数据中心都想以"一份数据"为操作单位，却被迫穿透到连接细节。

本设计用 DDD 把它切成一个清晰的限界上下文：**数据供给上下文（Data Supply Context）**，内含两个聚合根 `DataSource`（连接）与 `Dataset`（数据集），职责分离。

---

## 2. 设计目标

1. **两层职责分离**：`DataSource` 只管"往哪连、用什么凭证、能否 refresh"；`Dataset` 只管"结构是什么、字段是什么、从哪来"。
2. **Dataset 是统一抽象**：表 / 端点 / topic / 文件 / 分区 / 上传文件，全部是 dataset。
3. **下游只认 Dataset**：字段映射 / 问数绑定 / 指标探查以 dataset 为操作单位，不关心父 datasource。
4. **不变量护城河**：`Dataset.datasourceID` 恒非空——单文件上传挂内置虚拟源 `本地上传`，杜绝 null 分支污染全链路。
5. **守 CLAUDE.md 边界**：harvest 不直接操作 DB，经 ontology Registry/Store；存储是逻辑种类 + adapter。

---

## 3. 整体架构

```
┌─────────────────────────────────────────────────────────────┐
│  Presentation — transport HTTP (/api/cognitive/...)          │
│   datasource 接入/监控   |   dataset 列表/上传/映射/导入       │
└───────────────────────────┬─────────────────────────────────┘
                            │
┌───────────────────────────▼─────────────────────────────────┐
│  Data Supply Context（限界上下文，cognitive/datasupply/）     │
│                                                              │
│  Application（用例）                                          │
│    RegisterDataSource / TestConnection / RefreshSchema       │
│    UploadFile→CreateDataset / ParseDatasetSchema             │
│    MapDatasetField / ConfirmImport / ListDatasets            │
│                                                              │
│  Domain（聚合根 + 值对象 + 领域服务 + 不变量）                 │
│    DataSource(AR)   Dataset(AR)                              │
│    Schema / DatasetField / Provenance(VO)                    │
│    SchemaInferenceService（文件→schema，确定性）              │
│                                                              │
│  Ports（接口）  IDataSourceRepo / IDatasetRepo / IFileParser  │
│                 IBlobStore（原始文件落数据湖）                 │
└───────────────────────────┬─────────────────────────────────┘
                            │ 适配器
        ┌───────────────────┼───────────────────────┐
        ▼                   ▼                       ▼
  ontology MySQL       OBS/数据湖              ontology Registry
  (datasource/         (原始文件 blob)         (records 入库,
   dataset 元数据)                              经 ChangeProposal)
```

新增一个限界上下文 `cognitive/datasupply/`（重构现有散落的 `data_supply*`），不侵入本体引擎与推荐引擎。

---

## 4. 领域模型（Domain）

### 4.1 聚合根：DataSource（连接源）

判定标准：**它能不能再拉一次？**（库能、API 能、文件目录能重扫 → 是源）。

```go
// DataSource 连接源聚合根。管"往哪连"，不管"数据长什么样"。
type DataSource struct {
    ID         DataSourceID
    Name       string
    Category   SourceCategory   // db | api | mq | file | upload
    Connection ConnectionInfo   // VO：host/port/credentials 或 base_url；upload 为空
    Status     ConnectionStatus // ok | err | pending
    Level      AccessLevel      // readwrite | read | schema
}

type SourceCategory string
const (
    CategoryDB     SourceCategory = "db"
    CategoryAPI    SourceCategory = "api"
    CategoryMQ     SourceCategory = "mq"
    CategoryFile   SourceCategory = "file"   // 文件目录（可重扫）
    CategoryUpload SourceCategory = "upload" // 新增：虚拟上传容器
)
```

**领域不变量：**
- 系统内置且唯一的虚拟源 `ds_local_upload`（`Category=upload`）：seed 于初始化，**不可删**，`Connection` 为空，`Status=ok`。
- `Category=upload` 的源不支持 `TestConnection`/`RefreshSchema`（领域层拒绝，返回"上传源无连接"，非错误）。

### 4.2 聚合根：Dataset（数据集）

判定标准：**它是某时点的一份具体数据**（一张表、一个分区批次、一个上传文件）。

```go
// Dataset 数据集聚合根。管"数据长什么样、从哪来"。
type Dataset struct {
    ID           DatasetID
    DataSourceID DataSourceID   // 不变量：恒非空
    Name         string
    Kind         DatasetKind    // table | endpoint | topic | file | partition
    Schema       Schema         // VO：字段集合
    RowCount     int
    Status       DatasetStatus  // parsing | parsed | failed | imported
    Provenance   Provenance     // VO：来源锚点
}

type DatasetKind string
const (
    KindTable     DatasetKind = "table"
    KindEndpoint  DatasetKind = "endpoint"
    KindTopic     DatasetKind = "topic"
    KindFile      DatasetKind = "file"      // 上传文件 / 单文件
    KindPartition DatasetKind = "partition" // 数据湖按时间分区批次
)
```

**领域不变量（聚合根保证）：**
- `DataSourceID` 恒非空——构造 Dataset 必须给定父源（上传场景传 `ds_local_upload`）。
- `Status=failed` 必带 `Schema.ErrorReason`，不静默丢失（呼应 §5 契约）。
- 一次上传产出**恰好一个** Dataset（多文件 = 多 Dataset 同批 import）。

### 4.3 值对象

```go
// Schema 数据集结构（值对象，不可变，随每次解析整体替换）。
type Schema struct {
    Fields      []DatasetField
    ErrorReason string // 解析失败原因
}

// DatasetField 字段（值对象）。
type DatasetField struct {
    Name          string
    Type          string // 数据类型
    SuggestedRole string // dimension_time | dimension | measure_basis（启发式推断）
    MappedTo      string // 本体 EntityType.property（确认后填，知识侧）
    Sample        string
}

// Provenance 来源锚点（值对象）。records 入库时引用它作 origin。
type Provenance struct {
    DataSourceID DataSourceID
    Kind         DatasetKind
    AcquiredAt   string // 采集/上传时点 RFC3339
    BlobRef      string // 原始文件在数据湖的引用（upload/file 类有）
}
```

> **DDD 取舍**：`DatasetField` 是 `Dataset` 聚合内的值对象，不独立成聚合——它没有脱离 dataset 的生命周期。物理表 `dataset_field` 仅是持久化拆分，不代表它是独立实体。

### 4.4 领域服务

```go
// SchemaInferenceService 文件 → Schema 的确定性推断（无 LLM）。
// CSV/TSV 用 stdlib encoding/csv 解析表头+样本，按列名规则推断 SuggestedRole。
type SchemaInferenceService interface {
    Infer(filename string, body io.Reader) (Schema, int, error) // 返回 schema + 行数
}
```

---

## 5. 各子系统设计（Application 用例）

### 5.1 RegisterDataSource / TestConnection / RefreshSchema
**职责**：连接源接入与监控。
- `Category=upload` 时，TestConnection/RefreshSchema 由领域层短路返回 N/A。

### 5.2 UploadFile → CreateDataset
**职责**：单文件上传的入口用例（取代前端 `draft-assets` 概念）。
- 输入：file（multipart）、可选 datasourceID（默认 `ds_local_upload`）。
- 流程：① 原始文件经 `IBlobStore` 落数据湖，得 `BlobRef`；② 在父源下创建 `Dataset{Kind=file, Status=parsing}`；③ 调 `SchemaInferenceService` 解析 → `Status=parsed` + Schema；解析失败 → `Status=failed` + ErrorReason（422）。
- 产出：`Dataset`（即前端 draft-asset 的真身）。

### 5.3 ParseDatasetSchema
**职责**：对已存在 dataset 重新解析/刷新 schema（数据库表用 RefreshSchema 经连接，文件用已存 blob）。

### 5.4 MapDatasetField
**职责**：把 dataset 字段映射到本体 `EntityType.property`（知识侧）。
- 映射规则**跨上传通用**（知识），与 dataset 行数据（随上传变）解耦——呼应 data-vs-knowledge。

### 5.5 ConfirmImport
**职责**：确认导入，dataset 的 records 落本体 Registry。
- 写操作经 **ChangeProposal**（守红线，不直接落库）。
- records 引用 `Dataset.Provenance` 作 origin（满足"每条入库实体必有 origin"）。
- 成功后 `Dataset.Status=imported`。

### 5.6 ListDatasets
**职责**：以 dataset 为单位的列表查询，遵循分页规范。
- `GET /api/cognitive/datasets?datasource_id=&kind=&page=&page_size=`
- 源详情**不再内嵌** objects；改为按 datasource_id 查 datasets。

---

## 6. 用户交互流程

### 6.1 单文件上传（默认用户）
```
拖入 Q2预算执行.xlsx
  → UploadFile（默认归 ds_local_upload）
  → 数据湖存原文件 + 创建 Dataset{kind=file, status=parsing}
  → SchemaInferenceService 解析 → status=parsed, schema=[字段+suggested_role]
  → 前端展示字段标注卡（= dataset.schema）
  → MapDatasetField（用户确认字段→本体属性）
  → ConfirmImport → ChangeProposal → records 落库
```

### 6.2 数据库接入（FDE）
```
RegisterDataSource（Oracle 连接）
  → TestConnection
  → RefreshSchema → 在该源下发现多个 Dataset{kind=table}
  → 各表独立做 MapDatasetField / 问数绑定
```

### 6.3 问数绑定（只认 dataset）
```
问数 "Task 逾期率"
  → 本体属性 Task.is_overdue 的字段绑定
  → 绑定到 dataset: DC_THIRD_SPECIALITEMTASK
  → 不需要知道它来自哪个 Oracle 连接
```

---

## 7. 限界上下文结构（Go 落点）

遵循 harvest 分层（service 在包内、transport 导出 handler、存储经 ontology）：

```
dintal-harvest/cognitive/datasupply/        # 数据供给限界上下文
├── domain/
│   ├── datasource.go      # DataSource 聚合根 + SourceCategory/ConnectionInfo
│   ├── dataset.go         # Dataset 聚合根 + DatasetKind/DatasetStatus + 不变量
│   ├── schema.go          # Schema / DatasetField 值对象
│   ├── provenance.go      # Provenance 值对象
│   └── schema_inference.go# SchemaInferenceService 领域服务接口
├── application/
│   ├── register_datasource.go
│   ├── upload_file.go     # UploadFile→CreateDataset 用例
│   ├── map_field.go
│   ├── confirm_import.go
│   └── list_datasets.go
├── ports/
│   ├── datasource_repo.go # IDataSourceRepository
│   ├── dataset_repo.go    # IDatasetRepository
│   ├── blob_store.go      # IBlobStore（数据湖原始文件）
│   └── file_parser.go     # IFileParser（CSV 等，适配 SchemaInferenceService）
└── infrastructure/
    ├── mysql_datasource_repo.go  # 经 ontology MySQL（datasource 表）
    ├── mysql_dataset_repo.go     # 经 ontology MySQL（dataset/dataset_field 表）
    ├── csv_parser.go             # stdlib encoding/csv
    └── obs_blob_store.go         # OBS/数据湖适配器（首版可 local FS 占位）

dintal-harvest/cognitive/transport/
    handlers_datasupply.go        # /api/cognitive/datasources + /datasets
```

> ontology 侧 `store/mysql/migrate.go`：`data_source_object`→`dataset`（加 kind/row_count/provenance/status），`data_source_field` 外键 `object_id`→`dataset_id`，`data_source.category` ENUM 增 `upload`，seed `ds_local_upload`。连接与 migration 归 ontology 管（守 CLAUDE.md）。

---

## 8. 与现状迁移

| 现状 | 目标 | 动作 |
|---|---|---|
| `data_source_object`(source_id,name,schema_format) | `dataset` 聚合根 | 升格：加 kind/row_count/provenance/status；`source_id`→`datasource_id`(NOT NULL) |
| `data_source_field`(object_id,...) | Dataset 内值对象 | `object_id`→`dataset_id` |
| `data_source.category ENUM(db,api,mq,file)` | 同 + `upload` | ENUM 加 upload；seed ds_local_upload |
| `DataSource.Objects []`（内嵌） | 独立 dataset 查询 | DTO 解耦：`GET /datasets?datasource_id=` |
| 前端 `draft-assets`（T-007 5 个 404） | `ds_local_upload` 下的 dataset | UploadFile 用例 = draft-asset 创建；接口按 dataset 命名 |
| `WorkbenchDocument`（熔炉坊 §5） | 会话引用的 dataset | 收敛：上传产 dataset，会话持 datasetID |
| 现有 `cognitive/data_supply*.go` | `cognitive/datasupply/` 限界上下文 | 按 DDD 分层重构 |

---

## 9. 依赖与风险

| 风险 | 描述 | 缓解 |
|------|------|------|
| 破坏性 migration | `data_source_object`→`dataset` 改表名/外键，已有数据需迁移 | 提供 migration 脚本；或先 DTO/API 层叫 dataset、物理表分步改名（见 §10 待拍板 1） |
| 数据湖未接 | `IBlobStore` 的 OBS 适配器当前不存在 | 首版用 local FS 占位实现，标 unconfigured；OBS 单独排期 |
| ConfirmImport 写路径 | records 落库经 ChangeProposal，当前熔炉坊 confirm 仅内存 | 复用既有 proposal 机制；owning context 真实写入 Phase 2 |
| 多上下文协作 | data_supply 重构影响熔炉坊/问数绑定 | 用例接口稳定后分阶段切（§11 D 阶段） |

---

## 10. 待 PLM 拍板

1. **migration 策略**：物理表 `data_source_object`→`dataset` 破坏性改名，还是先只在 domain/API 叫 dataset、物理表暂留旧名做映射？
2. **dataset.kind 是否够**：table/endpoint/topic/file/partition，缺不缺 view/stream？
3. **上传文件留存**：原始文件落数据湖后的清理策略（多久清，还是永久留作 provenance）？
4. **draft-assets 接口**：直接重命名为 dataset 接口，还是保旧名做兼容层给 Web 缓冲？

---

## 11. 落地阶段（确认后）

| 阶段 | 范围 | 验证 |
|------|------|------|
| D1 | ontology migration：dataset 表 + ENUM upload + seed ds_local_upload（兼容旧 object 读取） | go test ontology store |
| D2 | `cognitive/datasupply/` domain + ports + mysql repo；DataSource/Dataset 聚合根 + 不变量 | 单测：dataset 必带 datasourceID；upload 源拒连接操作 |
| D3 | UploadFile 用例 + SchemaInferenceService（CSV）+ local FS BlobStore；§5 文档上传产 dataset | 单测：上传→dataset→schema 推断 |
| D4 | ListDatasets / MapDatasetField / ConfirmImport；transport 路由 | HTTP 闭环测试 |
| D5 | 熔炉坊 WorkbenchDocument 收敛为 dataset；问数绑定切 dataset 单位；前端 draft-assets→dataset 接线（解 T-007 上传相关 404） | 端到端 |

---

## 12. 不在本期范围内

- `asset_set`（实体属性的文件值）——另一上下文，不并入。
- 数据湖 OBS 真实适配器——首版 local FS 占位，单独排期。
- 数据库表的增量同步 / CDC——dataset 当前是快照粒度，流式另议。
- dataset 版本化（同一表多次快照的历史）——先单版本，版本化后续。
