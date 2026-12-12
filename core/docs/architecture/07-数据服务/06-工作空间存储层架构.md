# Workspace 存储层架构

> 日期：2026-07-03  
> 范围：`dintal-ontology/store/workspace` + `dintal-harvest/cognitive/workspace_service.go` + HTTP 端点  
> 状态：已实现

## 1. 动机

引入 Workspace 机制后，harvest 架构分两层：

- **全局层**：本体 schema、模型包、数据源注册（连接/表结构/字段）、聚类算法——跨 workspace 共享，所有 workspace 可见
- **Workspace 层**：对全局对象的治理认知（字段中文名、分类、描述、标签、临时同义词）——workspace 隔离

设计原则：

- Workspace 不做采集调度（手动刷新）
- Workspace 不做独立同义词管理（撑死在字段定义上附加临时同义词）
- 全局同义词留 ontology 层（`property_def.semantic.aliases`）
- 通用一张 `workspace_cognition` 表覆盖所有对象类型的治理标注
- 现有全局层表不改，API 不 copy，只加 workspace 路由 + 过滤

## 2. 表设计

### 2.1 新增表（3 张，ontology store 层 Migrate 加入）

```sql
-- workspace 注册表
workspace (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    description TEXT,
    status      TEXT NOT NULL DEFAULT 'active',  -- active | archived
    created_at, updated_at
)

-- workspace 引用全局数据源
workspace_source_ref (
    workspace_id TEXT NOT NULL,
    source_id    TEXT NOT NULL,
    added_at,
    PRIMARY KEY (workspace_id, source_id)
)

-- workspace 对全局对象的治理认知（通用附加表）
workspace_cognition (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    workspace_id TEXT NOT NULL,
    target_kind  TEXT NOT NULL,   -- 'source' | 'object' | 'field' | 'entity' | 'relation'
    target_id    TEXT NOT NULL,   -- 指向全局层对象 ID
    key          TEXT NOT NULL,   -- 'biz' | 'category' | 'description' | 'tags' | 'synonyms'
    value        TEXT NOT NULL,   -- JSON encoded
    updated_at,
    UNIQUE (workspace_id, target_kind, target_id, key)
)
```

### 2.2 现有表（全局层，不动）

- `data_source` / `data_source_object` / `data_source_field` — raw 事实
- `entity_type_def` / `property_def` — 本体 schema
- `cognition_overlay` — 全局默认 overlay（workspace 未覆盖时的 fallback）

## 3. 数据归属

| 数据 | 归属 | 存储位置 |
|------|------|----------|
| 数据源连接/schema | 全局 | data_source + objects + fields |
| 模型包/CategoryDef | 全局 | model_pack + entity_type_def |
| 全局同义词 | 全局(ontology) | property_def.semantic.aliases |
| 字段中文名(biz) | workspace | workspace_cognition key='biz' |
| 字段分类 | workspace | workspace_cognition key='category' |
| 字段描述 | workspace | workspace_cognition key='description' |
| 字段标签 | workspace | workspace_cognition key='tags' |
| 临时同义词 | workspace | workspace_cognition key='synonyms' |
| 聚类算法/spec | 全局 | cluster 包常量 |

临时同义词只是字段定义的附属（`key='synonyms'`，value 是 JSON 数组 `["类别","分类"]`），不是独立管理对象。无晋升机制、无审核流、无独立 CRUD。

## 4. Go 层实现

### 4.1 ontology store 层

```
dintal-ontology/store/workspace/
├── workspace.go       // Workspace, Cognition 类型 + Store interface
├── sqlite_store.go    // SQLite 实现（INSERT OR IGNORE / ON CONFLICT UPSERT）
└── mysql_store.go     // MySQL 实现（INSERT IGNORE / ON DUPLICATE KEY UPDATE）
```

Store interface：
```go
type Store interface {
    Migrate(ctx context.Context) error
    CreateWorkspace / GetWorkspace / ListWorkspaces / UpdateWorkspace
    AddSourceRef / RemoveSourceRef / ListSourceRefs
    PutCognition / GetCognitions / ListCognitionsByWorkspace / DeleteCognition
}
```

### 4.2 harvest service 层

`dintal-harvest/cognitive/workspace_service.go`：

```go
type WorkspaceService struct {
    store workspace.Store
}
```

- CRUD workspace
- 源引用管理
- 治理认知 put/get/list/delete

### 4.3 HTTP 端点

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/workspace | 列 workspace |
| POST | /api/workspace | 创建 workspace |
| GET | /api/workspace/{wid} | 获取单个 |
| PUT | /api/workspace/{wid} | 更新（name/desc/status） |
| POST | /api/workspace/{wid}/sources | 添加源引用 |
| DELETE | /api/workspace/{wid}/sources/{sid} | 移除源引用 |
| GET | /api/workspace/{wid}/sources | 列该 workspace 关联的源 |
| PUT | /api/workspace/{wid}/cognition | 写入认知（upsert） |
| GET | /api/workspace/{wid}/cognition?target_kind=&target_id= | 获取认知 |
| DELETE | /api/workspace/{wid}/cognition?target_kind=&target_id=&key= | 删除认知 |

### 4.4 装配

`cmd/cognitive-server/workspace_adapter.go`：按 storeKind 构造 SQLite/MySQL store → Migrate → 注入 WorkspaceService → 传入 transport.Deps。

## 5. Merge 优先级

workspace 字段视图读取时的合并规则：

```
workspace_cognition > CognitionOverlay(全局) > schema default(property_def)
```

全局 governance projection（`/api/cognitive/projections/metadata-governance/`）保持不变（向后兼容），不感知 workspace。workspace 路由下的查询走 merge。

## 6. 不做

- 不做 workspace 级采集调度（手动刷）
- 不做独立同义词管理
- 不做 workspace 权限/多租户隔离（后续需求再加）
- 不改现有全局 governance projection API
- 现有 CognitionOverlay 表暂保留
