# Harvest MCP Server

`architecture/30-interface/mcp/` 定义 Harvest 作为 **MCP Server** 对外暴露本体能力的契约。

## 定位

> **Harvest 提供 MCP Server，把本体能力（查询/推理/摄入/推演）暴露成标准 MCP 原语。Claw（及任何 MCP host：LangGraph/Cursor 等）作为 MCP client 接入。** 这取代 [harvest-claw-integration] A6 的"Claw 手工注册 HTTP tool"模式——改造原因：架构红线"运行底座可替换"要求 Harvest 不绑 Claw，MCP 是标准答案。

依赖方向不变：`MCP client(Claw) → MCP Server(Harvest) → Ontology`。MCP Server 是 Harvest 的对外接口层，随 cognitive-server 部署；不持有 LLM、不持有会话 UI。

## 子规格

- [Tool Catalog](./tool-catalog.md)：暴露哪些 MCP tool/resource；通用 tool + model_pack 动态 tool。
- [Stateful Sessions](./stateful-sessions.md)：沙箱 / changeflow 等有状态流程在无状态 MCP 上的会话模型。
- [Auth & Tenancy](#认证与多租户三层模型)：见本 README（公共约定，子规格不重复）。

## 打包部署

| 件 | 谁打包 | 谁部署 |
|---|---|---|
| MCP Server 程序（把 `/api/*` 映射成 MCP 原语） | **Harvest 团队**（它是 Harvest 接口层）| 随 Harvest cognitive-server 部署 |
| 暴露哪些 tool 的配置 | 随 **model_pack**（[方案市场] 发布）| 装 model_pack 时动态生效 |
| MCP client 接入 | Claw 侧 | Claw 配 MCP Server endpoint + 凭证 |

Claw 不打包 Harvest。换 model_pack → tool 清单变（见 [Tool Catalog]）。

## 认证与多租户：三层模型

> MCP 化最易做错的安全地基。**keycloak 只解决"认证"，租户与权限是另两层。**

```
① 认证(你是谁)        keycloak 管。Claw 带 Bearer token,MCP Server 验签
② 租户(你属哪个租户)   tenant_id 从 token 的 claim 解出,server 端注入——不信 client 传参
③ 数据权限(能看哪些行) [数据权限] 模块:权限轴 + claim,OAG 层过滤,claim 缺失 fail-closed
```

### 红线（地基，违反即越权）

| # | 红线 | 理由 |
|---|------|------|
| AUTH-1 | MCP Server 必须验 keycloak token（验签 + 过期 + 受众），无 token 一律拒 | 无认证则任意调用 |
| AUTH-2 | **`tenant_id` 从 token claim 解出、server 端注入；MCP tool 参数不接受 tenant_id** | A6 把 tenant_id 当入参（§3.4），client 可伪造越权读他租户 |
| AUTH-3 | 权限范围（permission_scope）从 claim 取，OAG 查询层按权限轴过滤 | 同租户内行级隔离 |
| AUTH-4 | **claim 缺失 fail-closed**：解不出 tenant/权限就拒绝，不默认放行 | 对齐 [数据权限] fail-closed |
| AUTH-5 | 写类 tool（handoff/changeflow/sandbox commit）须带 provenance + 操作者身份 | 可追溯、可审计 |

### 调用上下文流

```
Claw 用户登录 ──────────────────────────────────▶ keycloak 发 token
Claw 调 MCP tool + Bearer token
   │
   ▼ MCP Server 入口中间件
   ① 验 token（找 keycloak 公钥验签）         失败 → 拒(AUTH-1)
   ② 解 claim → tenant_id + permission_scope  解不出 → fail-closed 拒(AUTH-4)
   ③ tenant_id 注入查询上下文（忽略 tool 参数里任何 tenant_id）(AUTH-2)
   ④ tool 执行 → OAG 层按 permission_scope 过滤(AUTH-3)
   ⑤ 写类 tool 记 provenance + 操作者(AUTH-5)
```

## 现状坑（MCP 化前必须填）

| 坑 | 出处 | 整改 |
|---|---|---|
| `tenant_id` 硬编码 `"default"`、无权限检查 | dintal-harvest-fc.md:294 | MCP Server 上线前，tenant 必须从 claim 取，移除硬编码 default |
| A6 `/api/ask` 把 tenant_id 当普通入参 | A6 §3.4 | MCP tool schema 不暴露 tenant_id 字段 |

## 公共约定

- **传输**：MCP over HTTP（SSE / streamable）。endpoint 由 Harvest 部署给出，Claw 配置接入。
- **错误**：MCP 标准错误 + Harvest 业务错误码（鉴权失败 / 租户缺失 / 权限不足分别可辨）。
- **版本**：MCP Server 版本 + 本体 model_version 双标；tool 清单随 model_pack 版本变。
- **依赖模块**：[数据权限]（权限轴/claim/fail-closed）、[方案市场]（model_pack→tool）、[harvest-claw-integration]（被本规格取代的 HTTP tool 模式，保留作背景）。

## 变更流程

1. 改对应子模块文件，PR 标题 `interface(mcp): <变更描述>`。
2. 新增 tool → 在 [Tool Catalog] 加条目；涉及 model_pack 动态 tool 的同步标注归属包。
