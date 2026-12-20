# Cognitive 全局助手服务

浏览器使用 `/api/copilot/conversations`。助手独立于项目工作区和 Agent 进程。服务提供建议、定义查询、场景核对、关系探索只读查询和个人会话记录，无权变更本体、提交审批或调用业务写入工具。

| 请求 | 行为 |
|---|---|
| `GET /api/copilot/conversations` | 返回模型配置状态、默认模型 `model_name`、可选模型 `models` 和最近 100 个个人会话的摘要。配置状态不代表端点健康状况 |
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
- **生效定义**　`entity`、`relation` 从当前本体快照取数。已配置服务端 LLM 时，将问题、有限的生效定义摘要和最近四轮中同一领域、同一版本、同一模型标识的问答交给模型。每轮模型回复保留当时配置的 `model_name`。无模型时返回本体摘要、字段说明或基础操作帮助。上游异常返回 502，不保存失败轮次。
- **设计草稿**　`draft_entity`、`draft_relation` 查询当前租户有权访问的草稿，仅在服务端生成字段或关系摘要。这类问答不作为后续模型历史。请勿在普通模型问题中粘贴敏感材料。
- **本地演示**　仅在显式关闭认证、监听地址和请求来源均为回环地址时启用隔离的浏览器会话。演示默认禁用模型。正常部署要求 OIDC 或受信任身份代理，缺少身份时返回 401。

## 关系探索技能

`GET /api/cognitive/graph-reasoning/overview` 的 `skills` 只列可用任务。`graph.find_paths` 和 `graph.expand` 是通用查询。`graph.penetrate` 和 `graph.cycles` 沿用当前已发布模板，需在分析模板管理勾选「允许全局助手调用」并发布。模板的 YAML 字段为 `allow_copilot`，未声明时默认关闭。情景推演不在本批范围内。

在关系探索页面发送问题时，客户端附加 `graph`，与定义或场景的 `context` 互斥。下例使用授信合成样例，实际客户端从总览读取领域和版本。

```json
{
  "message": "查看样例·林甲到样例·一号厂房的路径",
  "graph": {
    "domain": "njcb_corporate_credit_dd",
    "version": "2.1.0",
    "canvasOnly": false,
    "paths": { "direction": "both", "maxHops": 3 }
  }
}
```

- **上下文**　`selected` 是有序选区，`graphId` 和 `revision` 引用底稿。仅画布查询须提供非空 `canvas` 节点列表。向外展开需要用户切换到全库。`paths`、`expand`、`analysis` 保存查询条件，`objectSet` 引用对象集修订。
- **选择**　自动识别省略 `skill`。手选指定 `skill` 和相应的 `preset`，可用 `objects` 提供名称或编号。手选路径按起点、终点排序。服务端根据登录身份重取模板、权限与事实，过期引用或已撤销技能不能执行。
- **模型**　手选与明确指令不调用模型。自由表达的关系问题可由用户选择的模型分类。输入限本轮原文和候选清单，用户写在原文中的对象名会随问题发送。模型无权指定租户、查询范围或接口。手选查询在无模型时仍可用。
- **响应**　`turns[].source=skill`，`skill.status` 为 `clarify` 或 `complete`。缺少一个端点时 `skill.endpoints` 可预填已找到的对象。成功时顶层 `preview` 含查询请求、结果和可选筛选对象。画布使用同一次响应，展开需手工确认并入。换页、切底稿或进入沙箱时清理活动技能。
- **历史**　个人会话存问题、摘要、条件、警告及最多 24 个关系记录标识。预览图不写入会话，普通模型历史排除技能轮次。详见[关系探索设计](../../docs/architecture/业务探索/关系探索/02-AI-Skill设计.md)与[接口测试](../../cmd/cognitive/graph_skills_test.go)。

## 为全局助手选择模型

在服务端的 `config.yaml` 中填写 `copilot`，或将这一节单独保存到 `var/copilot-models.yaml`，启动后端时指定 `-llm-config=var/copilot-models.yaml`。下面以局域网中的 llama.cpp 服务为例，请替换为自己的内网 IP。配置变更后重启后端。

```yaml
copilot:
  base_url: http://192.168.1.20:18080/v1
  model: qwen4-35b-a3b
  max_tokens: 1024
  context_window: 262144
  tokenizer: llama.cpp
  enable_thinking: false
  allow_private_network: true
  timeout_seconds: 7200
  allow_local_demo: true
  alternatives:
    - base_url: http://127.0.0.1:8787/v1
      model: Pangu_505B_ultra
      max_tokens: 2048
```

在全局助手的输入框底部，点击「发送」左侧的模型名称即可切换模型。新对话默认使用 `copilot.model`，打开历史会话时优先选中上次使用的模型。场景默认在本地核对，切换模型后需重新勾选本轮解读。引用草稿时，列表保留可见，问题和草稿都留在服务端。

同一个代理可以提供多个模型。先用 `GET /v1/models` 查看名称，再用 `POST /v1/chat/completions` 验证能收到非空回答。为每个验证过的名称各加一条 `alternatives`，分别指定地址和生成参数。助手只接受已配置的 `model_name`，不会自动启用代理后续新增的模型。

服务端按配置的模型名隔离对话历史。调用失败时不会改投其他模型。如果代理支持 `auto`，可将它作为独立选项。选择「自动选择（本机代理）」时，实际模型由代理决定，历史记录标注的是该路由名。

Qwen 的 256K 窗口由输入和输出共享。服务端先调用同一台 llama.cpp 的 `/apply-template` 和 `/tokenize`，按完整提示计数。为输出预留 1,024 个 token 后，系统提示、定义、历史和本轮问题一共可用 261,120 个 token。超出时依次移除最早的历史轮次，仍然过长则返回 413，保留输入供修改。本轮问题不会被截断。长文本请求的 JSON 上限为 4 MiB，未配置长上下文的模型和本地查询仍限 2,000 字符。长文本等待时间可能较长，可在助手中停止生成。

`copilot` 独立于 `llm` 和 `embedding`，不继承它们的地址或密钥。没有 `copilot` 时，认证模式沿用通用 `llm`。免密调用和本地演示默认只允许回环 IP。每个内网端点都要单独配置 `allow_private_network: true`，仅接受指定的私有 IP，直连且不跟随重定向。示例使用明文 HTTP，限可信局域网和合成测试数据。本地演示还需显式开启 `allow_local_demo`，勿将开发代理暴露到外网。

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
