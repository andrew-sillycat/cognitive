# Workspace API

> Module: Dintal Semantic Layer
> Server: `dintal-harvest/cmd/cognitive-server`
> Base URL: `http://<host>:9902`
> Base path: `/api/` (workspace 为跨上下文的治理单元,不在 `/api/cognitive/` 语义资源下)
> Context: Workspace — 治理/认知隔离单元
> Owns: Workspace 注册表、创建/生命周期、成员与 scope 派生、源引用、治理认知
> Code: `cognitive/workspace_service.go`, `cognitive/transport/handlers_workspace.go`, `dintal-ontology/store/workspace`
> Status: draft — 本文件为本能力的事实源,实现需向此对齐

## Purpose

Workspace 是认知平台的**治理/认知隔离单元**:一个用户可创建多个空间(预算空间、项目空间、合同空间…),每个空间独立承载源引用、实体治理认知与后续应用。它是一个独立的 bounded context,聚合根为 `Workspace`,不隶属 Ontology Model / Entity Registry 等既有上下文。

注意区分两个同名概念,二者正交:

- **本 Workspace**(本文件)= ontology 侧的一等实体,多条、可 CRUD,带 owner/scope。
- dintalclaw(nexus)的 "workspace" = 本地文件系统运行根目录,单个,只是 `stats.db` 的锚点,**不是**本实体。多空间 + scope 的数据模型只属于 ontology 侧,statsdb 不涉及。

## Principles

- **身份不由前端传**:`owner_id` / `org_id` 一律从上游注入的请求 header(`X-User-Id` / `X-Org-Id`)派生,请求体里出现同名字段一律忽略。前端无法伪造归属。鉴权/错误/分页通用约定见 `governance.md`。
- **scope 是相对当前用户算出来的,不是空间的固有字段**:`owner_id == 当前用户` → `created`;命中成员表 → `joined`;组织默认空间 → `organization`。因此单个 Workspace 记录本身不存 scope,scope 在 overview 投影时按当前用户计算。
- **创建即归属**:创建者自动成为 owner;`status` 服务端默认 `active`,不接受前端指定。
- 空列表返回 `[]` 而非 `null`。

## Data Model

| 字段 | 中文 | 类型 | 来源 | 必填 | 说明 |
|------|------|------|------|:---:|------|
| `id` | 空间 ID | string | 服务端生成 | — | `ws-<unixMilli>`,创建时返回 |
| `name` | 空间名称 | string | 请求体 | ✅ | 非空,建议去重校验(同 owner 下不重名) |
| `goal` | 目标 | string | 请求体 | ❌ | 该空间要达成什么(如"编制 2026 年度预算") |
| `purpose` | 用途 | string | 请求体 | ❌ | 使用场景/用法(如"归集各部门预算草案并复核") |
| `description` | 补充说明 | string | 请求体 | ❌ | 自由备注,兼容既有实现 |
| `owner_id` | 所有者 | string | **header 派生** | — | 取自 `X-User-Id`,请求体不可覆盖 |
| `org_id` | 组织 | string | **header 派生** | — | 取自 `X-Org-Id`,用于 organization scope |
| `status` | 状态 | string | 服务端 | — | `active` \| `archived`,创建默认 `active` |
| `created_at` | 创建时间 | RFC3339 | 服务端 | — | |
| `updated_at` | 更新时间 | RFC3339 | 服务端 | — | |

**建议但暂不进 v1**(需要时再加,避免过度设计):

- `model_pack` / `domain` — 空间绑定的本体模型包(harvest 是本体驱动,未来可能需要;当前不绑)。
- `visibility` — `private` \| `org`(是否对组织可见),成员机制落地时一并定。
- `tags` — 空间标签,检索用。
- 外观类(icon/color)属前端关切,**不进后端**。

## POST /api/workspaces

创建一个 Workspace。当前用户自动成为 owner。

**Headers**

| Header | 必需 | 说明 |
|--------|:---:|------|
| `X-User-Id` | ✅ | 上游(nexus bridge)注入的当前用户;缺失时创建应拒绝(无法确定 owner) |
| `X-Org-Id` | ❌ | 当前组织,写入 `org_id` |

**Request Body**

```json
{
  "name": "2026 预算空间",
  "goal": "完成 2026 年度部门预算编制与复核",
  "purpose": "归集各部门预算草案,统一口径后进入复核流程",
  "description": "财务牵头,Q3 启动"
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|:---:|------|
| `name` | string | ✅ | 空间名称,非空 |
| `goal` | string | ❌ | 目标 |
| `purpose` | string | ❌ | 用途 |
| `description` | string | ❌ | 补充说明 |

> 请求体中若出现 `id` / `owner_id` / `org_id` / `status` / `created_at` / `updated_at`,一律忽略(服务端权威)。

**Response 201**

```json
{
  "id": "ws-1720240000000",
  "name": "2026 预算空间",
  "goal": "完成 2026 年度部门预算编制与复核",
  "purpose": "归集各部门预算草案,统一口径后进入复核流程",
  "description": "财务牵头,Q3 启动",
  "owner_id": "u-123",
  "org_id": "org-9",
  "status": "active",
  "created_at": "2026-07-06T12:30:00+08:00",
  "updated_at": "2026-07-06T12:30:00+08:00"
}
```

**Errors**

| 状态码 | 场景 |
|--------|------|
| `400` | `name` 为空 / body 非法 JSON |
| `401` | 缺 `X-User-Id`,无法确定 owner |
| `409` | (可选)同 owner 下 `name` 重复 |

## 关联端点(概览)

| 端点 | 用途 |
|------|------|
| `GET /api/workspaces/overview` | 返回当前用户可见的全部空间 + scope(created/joined/organization),不传 workspace_id,从 header 推导用户。 |
| `GET /api/workspaces/{id}` | 单个空间详情 |
| `PUT /api/workspaces/{id}` | 更新 name/goal/purpose/description/status(不可改 owner_id) |
| `POST /api/workspaces/{id}/archive` | 归档(status → archived),软删除,不物理删 |
| `GET /api/workspaces/{id}/sources` · `/cognition` | 空间内源引用与治理认知(已实现) |

## Implementation Status / Backend Gaps

对照当前实现,以下为需补齐项:

1. **路由命名**:当前实现是单数 `POST /api/workspace`(`handlers_workspace.go`)。本契约按集合语义用复数 `/api/workspaces`,与 overview 对齐。实现需重命名或加别名。
2. **数据模型缺字段**:`dintal-ontology/store/workspace.Workspace` 现有 `id/name/description/status/created_at/updated_at`,**缺 `goal` / `purpose` / `owner_id` / `org_id`**。需加列并迁移(sqlite + mysql 两套 store)。
3. **身份接入**:`WorkspaceService.Create` 现为 `Create(ctx, name, description)`,未取身份。需从 `X-User-Id` 派生 owner 写入(transport 侧已具备 `UserID(ctx)` / `OrgID(ctx)` 读取,见身份中间件)。
4. **scope 派生 + 成员表**:`joined` / `organization` scope 依赖成员关系表(`workspace_member`),当前无。overview 落地时补,不在本创建契约范围。
