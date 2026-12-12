# Cognitive 全局助手服务

浏览器使用 `/api/copilot/conversations`。助手独立于项目工作区和 Agent 进程。服务只提供建议、定义查询和个人会话记录，无权变更本体、提交审批或调用业务写入工具。

| 请求 | 行为 |
|---|---|
| `GET /api/copilot/conversations` | 返回模型配置状态与最近 100 个个人会话的摘要。配置状态不代表端点健康状况 |
| `GET /api/copilot/conversations/{id}` | 最近 50 轮，按提交顺序显示 |
| `POST /api/copilot/conversations` | 传入 `message`。省略 `conversation_id` 创建会话，带上它可继续。普通定义用 `context.kind` 和 `context.id`。场景引用另需基线、发布修订号和记录标识 |

请求体示例

```json
{
  "message": "这个实体有哪些标识字段？",
  "context": { "kind": "entity", "id": "Organization" }
}
```

- **身份与持久化**　服务端按认证方式、租户、组织、用户分区。每次请求要求本体读取权限。SQLite 与 PostgreSQL 共用 `cognitive_copilot_turn`，其中包含问题和回答正文，按个人业务数据管理。并发追加同一版会话时，迟到的请求返回 409，客户端需重新加载。
- **生效定义**　`entity`、`relation` 从当前本体快照取数。已配置服务端 LLM 时，将问题、有限的生效定义摘要和最近四轮中同一领域、同一版本的模型问答交给服务端配置的模型。无模型时返回本体摘要、字段说明或基础操作帮助。上游异常返回 502，不保存失败轮次。
- **设计草稿**　`draft_entity`、`draft_relation` 查询当前租户有权访问的草稿，仅在服务端生成字段或关系摘要。这类问答不作为后续模型历史。请勿在普通模型问题中粘贴敏感材料。
- **本地演示**　仅在显式关闭认证、监听地址和请求来源均为回环地址时启用隔离的浏览器会话。演示禁用助手模型调用。正常部署要求 OIDC 或受信任身份代理，缺少身份时返回 401。

## 消费已发布场景视图

从[场景目录](../../foundry/sceneview/README.md)读取 `base`、视图 ID 和 `published_revision`，从该视图的记录列表选择 `record_id`。请求中使用实际基线替换占位值。

```json
{
  "message": "列出当前视图中需要核对的事项和证据。",
  "context": {
    "kind": "scene_view",
    "base": "<base>",
    "id": "collateral-lease",
    "revision": 1,
    "record_id": "DD-001"
  }
}
```

服务端校验租户、组织、权限、基线及发布修订，再取选定记录。消息的 `source` 为 `scene`，`scene.findings` 为本地规则提示，`scene.facts` 保留字段路径、值和材料提示。版本过期返回 409。保存视图草稿不影响核对。历史消息保留当时的字段及修订，重新发布不会清除个人历史。

默认仅在服务器本地核对，可按租赁、顺位、金额或履约等关键词缩小范围。只有会话列表返回 `scene_model_available: true` 且本轮显式传入 `use_scene_model: true` 时，才向启用的服务端模型发送本轮问题、视图名称、记录名称、已发布字段、证据和规则提示。单独显示 `scene.explanation`。场景请求不带对话历史，后续普通模型对话也不引用场景轮次。当前仅提供合成记录。接入真实数据前须落实数据授权、发送范围、历史保留和撤权处理。
