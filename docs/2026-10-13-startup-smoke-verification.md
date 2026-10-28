# Cognitive 当前工作区启动烟测

请求日期：2026-10-13（America/Los_Angeles）；宿主日志时间使用本机时区。  
基线 HEAD：`9b6f161`；实测对象：含未提交旧 Action/Orchestration 下线改动的当前工作区。  
范围：本地开发启动与基本请求，不是生产认证、完整业务或五层架构端到端验收。

## 结果

当前工作区能构建并实际启动 Go API 与 Vite 前端；前端渲染且读取到了烟测创建的临时 Workspace。已退休的 FDE 本地运行、Shadow 和旧编排路由返回 404。

| 实际验证 | 结果 |
|---|---|
| `go build -o /tmp/cognitive-startup-smoke ./cmd/cognitive` | exit 0 |
| 服务启动：SQLite、`127.0.0.1:19902`、独立临时库 | 成功，实际监听 |
| `GET /healthz` | 200，`ok` |
| `GET /api/cognitive/business-map/summary` | 200，模型摘要 JSON |
| `GET /api/cognitive/meta-models` | 200，元模型列表 JSON |
| `GET /api/workspace` | 200，独立库初始空列表 |
| `POST /api/workspace` 创建 `startup-smoke-isolated` | 201 |
| `GET /api/workspace/{新建id}` | 200，名称与描述一致 |
| `GET /api/cognitive/orchestrations` | 404 |
| `GET /api/cognitive/orchestrations/retired/run` | 404 |
| `GET /api/workspace/{新建id}/runs` | 404 |
| `GET /api/workspace/{新建id}/shadow-runs` | 404 |
| Vite `127.0.0.1:15175` | 成功，HTTP index 200 |
| Vite `/api/cognitive/business-map/summary` → 本地 API 代理 | 200 |
| 隔离 Chrome 实际渲染前端 | 成功，截图显示临时 Workspace |
| 39 条当前归档来源记录 | `archive_helper verify` exit 0 |
| 测试结束后端口 19902／15175 | 均关闭，无烟测服务遗留 |

## 隔离及配置边界

- 临时二进制与数据均位于 `/tmp`；库和产物根为 `/tmp/cognitive-startup-smoke.Oo5DB6/`，未访问或写入现有业务数据库。
- Go 服务使用 SQLite。图库功能按已有逻辑禁用；该环境不能证明 MySQL、Memgraph 等生产依赖可用。
- 通过指定不存在的 `--llm-config` 禁用模型调用；Gitea 与 agentops 外部上传参数为空，document model extraction disabled。未实际调用模型、文档 Provider 或外部业务系统。
- 后端为现有 `trusted_header` 开发模式，且仅监听 loopback；前端现有 `.env.dev` 使用 `VITE_WEB_PC_MOCK_AUTH=1`。本次没有验证 Keycloak/OIDC 登录、生产桥拓扑或跨租户授权。
- 前端能呈现真实 Workspace，不代表页面中的其他示例卡片、依赖版本、待审数字或发布状态已经端到端验证。
- 当前默认模型仍是旧福田 v0.2。剩余 Capability、Logic/MCP 等争议能力还在后续退役范围，本次启动成功不证明这些功能已合规或已完整下线。
- 预览工具仍错误绑定旧项目目录。烟测使用可见终端启动，再通过真实 HTTP 与隔离 headless Chrome 检查，不修改旧项目。测试终端已关闭。

## 证据

`/tmp/cognitive-startup-smoke.Oo5DB6/` 保存独立 SQLite、前端 HTML／代理响应、截图 `frontend.png` 和浏览器日志。临时路径是本次运行证据，不是制品或架构文档依赖。

## 下一步

对未提交的旧 Action/Orchestration 归档进行规格与质量审查，通过后重新跑门禁并提交。继续完整退役 Capability 半成品、争议 Logic/MCP/自动演化链；新确定性包验证通过后再切换默认模型。不会从启动烟测通过推导出“五层目标已实现”。
