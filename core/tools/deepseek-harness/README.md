# DeepSeek Harness 本体智能体运行时与受控模型调用

本目录由 Cognitive 维护，复用已安装工作区依赖的官方 DeepSeek Harness（`@deepseek-ai/dsh` / Cordis）作为平台唯一的智能体运行时载体。企业本体知识、函数公式、规则逻辑与执业技能 100% 沉淀在 Cognitive 本体平台，经确定性编译为 `SKILL.md` 与受控 Ontology MCP 服务后交由 DSH 执行。

## 模块职责

- [`dsh-loader.mjs`](dsh-loader.mjs)：Node ESM 钩子，在不改动 `DSH_ROOT` 源码树的前提下解析其 `.pnpm` 工作区传递依赖。
- [`openai-adapter.mts`](openai-adapter.mts)：实现 `@deepseek-ai/dsh-llm` `LlmAdapter`，对接服务端显式批准的非浮动模型网关（拒绝 `auto` / `latest`），保留 `attributionHeaders()`、工具调用、推理块与 Token 计量。
- [`ontology-agent.mts`](ontology-agent.mts)：装配真实 `@deepseek-ai/dsh` Agent Spine（`AgentLoop` + `SessionStore` + `SkillRegistry` + `SkillFileSystem` + `toolSkill` + `ToolRuntime`），通过 Streamable HTTP JSON-RPC 2.0 挂载 Cognitive `/api/cognitive/dsh/mcp` 只读与候选提案工具（`mcp__cognitive__*`）。**显式排除 `dsh-tool-bash` 与一切文件写入/数据库直写工具**，并从 `Session.snapshotEvents()` 折叠完整 Cordis 执行轨迹。
- [`server.mts`](server.mts)：仅供本机 Go `aip/dshbridge` 调用的 `127.0.0.1` 回环驻留桥接服务（`X-DSH-Bridge-Secret` 双向鉴权，凭据经 `0600` 临时文件传递且启动后即刻销毁）。
- [`reasoning.mts`](reasoning.mts)：单次受控模型候选推理与结构化输出核验模块，异常或截断一律返回 `needs_human_review`。

## 运行测试

```sh
make test-dsh DSH_ROOT=/path/to/deepseek-harness
go test -count=1 ./aip/dshcompiler ./aip/dshbridge ./platform/transport -run 'Test(Compile|Supervisor|DSHOntologyAgent)'
```

## 已验证的边界

- [调用模块](reasoning.mts)接受 DSH 的 `ctx.llm`、单次请求获准的绑定、任务和取消信号。授权方负责校验身份、租户、案卷和材料，在撤权或停用时中止信号。测试直接传入合成绑定，生产环境禁止用模型参数或浏览器输入创建授权。
- 请求只引用任务、发布版本与模型版本。宿主从绑定取得供应商和模型，检查目录后使用 `prepareCall` 返回的一次性调用。缺失、错配、未列入目录的路由都不能发起推理。DSH 的目录本身不执行此限制。
- 只接收明确正常结束的单个 JSON 对象。取消、异常、工具请求和不完整响应转人工。返回的 `requestedRoute` 仅记录请求路由，`candidate` 仍需经过业务结构、实际执行版本和原件核验。调用模块没有采信或写入接口。
- [Go 试跑](../../aip/logic/dryrun.go)尚未接入指定版本执行器。规则声明 `resolution.kind=model` 时，缺失引用、未登记或执行器不可用均转人工，不允许默认 Chat 代调。
- [模型包检查](../../ontology/modelcheck/checks.go)要求此类规则的 `model_ref` 指向当前快照中唯一声明的版本 ID。空白、悬空引用、仅登记为别名的标识和重复版本 ID 在加载时被拒绝。

本轮未启动完整 Agent 会话。Go 与 DSH 之间的授权协议、上游身份与版本回执、Pangu 在线适配、原件校验和全局停用时限仍在[工程计划](../../docs/engineering/2026-12-12-llm-capability-and-kernel-plan.md)内。
