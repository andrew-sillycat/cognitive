# MCP Tool Catalog

> Base path: MCP Server（非 REST，映射自 `/api/*`）
> 实现状态: planned
> 公共约定（认证/租户/部署）见 [mcp/README.md](./README.md)，本文件不重复。

定义 Harvest MCP Server 暴露哪些 MCP 原语。原则：**用对原语**——只读上下文做 resource，有副作用动作做 tool；通用能力固定暴露，业务能力随 model_pack 动态生成。

## 原语三分（不要全做成 tool）

| MCP 原语 | 用途 | Harvest 归属 |
|---|---|---|
| **resource**（只读上下文，可订阅） | 本体结构自省、元模型拓扑 | meta-models、schema、topology |
| **tool**（有副作用/要执行） | 查询、推理、摄入、推演、变更 | ask / oag_query / handoff / sandbox / changeflow |
| **prompt** | 预设提示模板 | 暂不需要（Phase 2 视需要） |

> 改造点：A6 §3.2 把 meta-models 自省当 HTTP 端点；MCP 化应做成 **resource**——Claw Setup 时拉取当上下文缓存（A6 §4.1 的"元模型缓存"正是 resource 用法），不是每次 tool call。

## 通用 tool（所有 model_pack 都有，固定暴露）

| MCP tool | 映射 | 类别 | 副作用 | 说明 |
|---|---|---|---|---|
| `harvest_ask` | `POST /api/ask` | reasoning | 无 | 自然语言→带溯源结构化回答；`needs_llm` 见下 |
| `harvest_oag_query` | `POST /api/cognitive/oag/query` | data_access | 无 | object_lookup/search/neighborhood/evidence_lookup |
| `harvest_handoff` | `POST /api/factingestion/handoff` | data_write | **有** | 候选事实摄入；须带 provenance + 操作者(AUTH-5) |

通用 tool 的 inputSchema **不含 tenant_id**（AUTH-2：从 token claim 注入）。

### `harvest_ask` 的 needs_llm 回调（MCP 表达）

A6 §3.4：reasoning 遇 `resolution=reasoning` 的 Logic 返回 `needs_llm`，client LLM 补裁决后回注。MCP 化用**两 tool + trace_id 串联**表达，不靠会话：

```
harvest_ask → 返回 { partial: true, needs_llm: [{logic_id, context}], trace_id }
   client LLM 裁决
harvest_ask_supplement(trace_id, logic_id, llm_verdict) → 续算 → 最终 answer
```

trace_id 是显式串联键（同 [Stateful Sessions] 的显式 ID 思路）。

## 只读 resource

| MCP resource | 映射 | 说明 |
|---|---|---|
| `meta-models` | `GET /api/cognitive/meta-models` | 元模型清单 + 各自实例数 |
| `meta-models/{name}` | `GET /api/cognitive/meta-models/{name}` | 单个元模型结构定义 |
| `meta-models-topology` | `GET /api/cognitive/meta-models-topology` | 元模型引用拓扑 |

resource 同样受租户隔离：不同租户看到自己 model_pack 的结构（AUTH-3）。

## model_pack 动态 tool（清单随安装的包变）

> 改造点：A6 §6.2「ActionDef → tool」做成**动态注册**——MCP `tools/list` 不写死，根据当前租户装了哪个 model_pack 生成。

```
裸 MCP Server          通用 tool: ask / oag_query / handoff
                       通用 resource: meta-models*
   + 政务 model_pack    每个 ActionDef → 一个 MCP tool（督办相关）
   + 财税 model_pack    每个 ActionDef → 一个 MCP tool（合同相关）
```

### ActionDef → MCP tool 映射

```
ActionDef {                          MCP tool {
  id: "contract_risk_check"            name: "contract_risk_check"
  target_entity: "Contract"            description: <ActionDef.description>
  skill_ref: { runtime_owner }         inputSchema: { entity_id, entity_type }  # 不含 tenant_id
  preconditions / effects              annotations: { destructive: <由 effects 判定> }
}                                    }
```

- 动态 tool 的 `name` 取 ActionDef.id，`description` 取其描述，`inputSchema` 由 target_entity + 参数推导。
- Harvest 执行确定性部分（preconditions + deterministic 规则）；`resolution=reasoning` 走 needs_llm 回调由 client LLM 补。
- 装/卸 model_pack → MCP Server 发 `tools/list_changed` 通知 client 刷新清单。

### 租户隔离

`tools/list` 按调用者 claim 的 tenant 返回——租户只看到自己装的包暴露的 tool，看不到他租户的（AUTH-2/3）。

## 有状态 tool

`harvest_sandbox_*`、`harvest_changeflow_*` 是有状态流程，会话模型见 [Stateful Sessions](./stateful-sessions.md)，本文件不展开。

## 红线

1. 所有 tool inputSchema 不暴露 `tenant_id`——server 从 claim 注入（AUTH-2）。
2. 自省类做 resource 不做 tool；写类 tool 标 `destructive` annotation。
3. 动态 tool 清单按租户 model_pack 生成，跨租户不可见。
4. 装卸包发 `tools/list_changed`，不要求 client 重连。
5. `needs_llm` 用 trace_id 显式串联，不依赖隐式会话。
