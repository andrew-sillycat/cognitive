# MCP Stateful Sessions

> Base path: MCP Server（映射自 `/api/sandbox/*`、`/api/changeflow/*`）
> 实现状态: planned
> 公共约定（认证/租户）见 [mcp/README.md](./README.md)。

解决 MCP 化最硬的问题：**MCP tool call 是无状态的，但沙箱和 changeflow 是跨多次调用的有状态流程。**

## 问题

```
沙箱:      fork → hypothesize → deduce → (diff) → commit/discard   sandbox_id 跨调用
changeflow: draft → approve → apply/reject                         flow_id 跨调用
```

MCP 没有内建会话。两条路：
- **A. 显式 ID 传参**：每次 tool call 带 `sandbox_id`/`flow_id`，状态在 server 端（Sandbox Manager / ChangeFlow StateMachine），tool 无状态、靠 ID 寻址。
- B. MCP session/进度机制：依赖 client 支持，claw 支不支持未知。

**选 A（显式 ID）**——理由：server 端本来就有状态管理器（A6 §5.1 Sandbox Manager、§3.6 ChangeFlow StateMachine），tool 只是带 ID 操作它，不需要 MCP 层引入会话。简单、不依赖 client 能力。

## 会话模型：显式 ID + server 持状态

```
harvest_sandbox_fork()         → 返回 { sandbox_id }      ← server 创建会话,返回句柄
harvest_sandbox_hypothesize(sandbox_id, ...)              ← 后续调用带句柄
harvest_sandbox_deduce(sandbox_id, ...)
harvest_sandbox_diff(sandbox_id)
harvest_sandbox_commit(sandbox_id)   /  _discard(sandbox_id)
```

- `sandbox_id`/`flow_id` 是会话句柄，client（Agent）负责在多次 tool call 间携带它。
- 状态（overlay、推演轨迹、flow 状态机位置）全在 server 端，tool call 无状态。
- Agent 编排顺序由 Agent 自己负责（fork 必须先于 deduce）；server 对非法顺序返回明确错误（如对未 fork 的 id deduce）。

## 沙箱 tool 清单

| MCP tool | 映射 | 副作用 | 说明 |
|---|---|---|---|
| `harvest_sandbox_fork` | `POST /api/sandbox/fork` | 创建会话 | 返回 sandbox_id + base_version |
| `harvest_sandbox_hypothesize` | `POST /api/sandbox/{id}/hypothesize` | 改沙箱 | 加假设（add_property/add_logic 等）|
| `harvest_sandbox_deduce` | `POST /api/sandbox/{id}/deduce` | 无（沙箱内）| 跑规则演绎 |
| `harvest_sandbox_simulate` | `POST /api/sandbox/{id}/simulate` | 无（沙箱内）| 模拟事件连锁 |
| `harvest_sandbox_diff` | `GET /api/sandbox/{id}/diff` | 无 | 看变更 |
| `harvest_sandbox_commit` | `POST /api/sandbox/{id}/commit` | **生产** | 生成 EvolutionRequest 走审批，不直写 |
| `harvest_sandbox_discard` | `DELETE /api/sandbox/{id}` | 销毁会话 | 丢弃 |

## changeflow tool 清单

| MCP tool | 映射 | 副作用 | 说明 |
|---|---|---|---|
| `harvest_changeflow_draft` | `POST /api/changeflow/draft` | 创建会话 | 返回 flow_id + plan |
| `harvest_changeflow_approve` | `POST /api/changeflow/{id}/approve` | 改状态 | 审批 |
| `harvest_changeflow_apply` | `POST /api/changeflow/{id}/apply` | **生产** | 应用变更到本体 |
| `harvest_changeflow_reject` | `POST /api/changeflow/{id}/reject` | 改状态 | 驳回 |

## 会话生命周期与回收

- **TTL / GC**：sandbox 会话超时由 server 端 GC 回收（A6 §5.1 GC()）。MCP client 断开不立即销毁会话——句柄仍可被后续调用复用，直到 TTL。
- **孤儿会话**：client 永不 commit/discard 的会话，到期被 GC，不污染生产（沙箱本就不写生产 Registry，红线）。
- **租户隔离**：sandbox_id/flow_id 绑定创建者的 tenant；他租户拿到 id 也操作不了（server 校验 claim tenant == 会话 tenant）。

## 红线

1. **沙箱不写生产 Registry**；commit 只生成 EvolutionRequest 走审批（对齐 A6 红线 5/6）。
2. **会话句柄绑租户**：跨租户用 id 操作会话一律拒（AUTH-2/3）。
3. **server 维持状态，tool 无状态**：不在 MCP 层引入会话协议，靠显式 id + server 状态管理器。
4. **非法顺序明确报错**：对未 fork 的 id 调 deduce、对已 commit 的 flow 再 apply，返回可辨错误，不静默。
5. **commit/apply 是生产写**：须带操作者身份 + provenance，可审计（AUTH-5）。
6. **会话有 TTL**：孤儿会话 GC 回收，client 断开不依赖即时清理。
