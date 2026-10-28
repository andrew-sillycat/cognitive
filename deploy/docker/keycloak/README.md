# Cognitive × Keycloak 本地身份服务

这套配置把“人是谁”与“这个人能读写哪条知识”分成两层：

- Keycloak 管用户、组、登录、会话、服务账号和粗粒度 Realm Role。
- Cognitive 管对象、属性、事实行、关系、证据、查询视图和行动的细粒度授权。
- `tenant_id`、`org_id`、`sub` 只能来自后端验签后的 Access Token。请求参数和浏览器 Header 不能覆盖它们。

## 启动

在 `cognitive-backend` 目录执行：

```bash
docker compose --profile identity up -d keycloak
docker compose logs -f keycloak
```

入口：

- Realm：`http://localhost:18080/realms/cognitive`
- 管理台：`http://localhost:18080/admin/`
- 健康与指标管理端口：`http://localhost:19090`

Compose 默认管理账号是 `admin / admin`。Realm 还包含一个仅供本机端到端联调的技术身份：

- 用户：`cognitive-dev`
- 密码：`cognitive-dev`
- 标记：`DEV ONLY - NEVER IMPORT INTO PRODUCTION`

这些口令不是生产配置。正式环境应使用 Secret 管理、TLS、受限管理网络和独立 Realm 初始化流程，并删除开发身份。

## 启动后端 OIDC 模式

将 `.env.keycloak.example` 中的 `COGNITIVE_*` 变量注入进程，再启动 `cognitive-server`。关键配置为：

```text
COGNITIVE_AUTH_MODE=oidc
COGNITIVE_OIDC_ISSUER=http://localhost:18080/realms/cognitive
COGNITIVE_OIDC_AUDIENCE=cognitive-api
COGNITIVE_AUTH_COOKIE_NAME=Authorization
```

OIDC 模式下：

- `/api/**` 必须携带有效 Access Token；缺少 `sub`、`tenant_id` 或 `org_id` 一律拒绝。
- `/healthz` 保持公开。
- `/mcp` 暂时保留现有 Agent 静态 Bearer，不与浏览器认证混用。
- `GET /api/auth/me` 返回后端实际信任的身份和角色，便于联调。

`COGNITIVE_AUTH_COOKIE_NAME` 是现有 Web Cookie 的过渡兼容。新客户端统一发送 `Authorization: Bearer <access-token>`；不需要 Cookie 时将它留空。

## Web PC

本地 `dev` 环境使用：

```text
VITE_KEYCLOAK_URL=http://localhost:18080
VITE_KEYCLOAK_REALM=cognitive
VITE_KEYCLOAK_CLIENT_ID=cognitive-web
VITE_WEB_PC_MOCK_AUTH=0
```

浏览器走 Authorization Code + PKCE S256。`cognitive-web` 的 Access Token 通过 Audience Mapper 包含 `cognitive-api`，前端请求封装自动加入 Bearer Token。

可重复执行以下无头冒烟脚本。它走的仍是登录表单、Authorization Code 和 PKCE S256，不会为测试打开 Password Grant，也不会输出原始 Token：

```bash
node docker/keycloak/smoke.mjs
```

后端同时运行时，可让脚本继续验证资源服务器验签和可信身份投影：

```bash
COGNITIVE_API_URL=http://localhost:9902 node docker/keycloak/smoke.mjs
```

## 人员与组织配置

在 Keycloak 管理台中：

1. 创建或导入用户。
2. 给用户设置单值属性 `tenant_id` 和 `org_id`；任一缺失都会 fail-closed。
3. 用 Group 表达组织层级，用 Realm Role 表达平台职责。
4. Realm 已提供 `ROLE_USER`、`ROLE_DESIGN_USER`、`ROLE_DATA_ARCHITECT`、`ROLE_REVIEWER`、`ROLE_DATA_OPS`、`ROLE_PERMISSION_ADMIN`、`ROLE_AUDITOR`。

不要为每个对象、字段或事实行创建 Keycloak Role。那部分策略应由 Cognitive 权限治理仓库维护，并以 Token 中的主体、租户、组织、组和角色作为策略输入。

Realm Import 只会在 Realm 尚不存在时生效。修改 JSON 后，已有数据库不会被自动覆盖；重建身份库会删除本地人员与配置，应先确认无保留数据再操作。
