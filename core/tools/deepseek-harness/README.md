# DeepSeek Harness 模型调用的离线验证

本目录由 Cognitive 维护。使用 DSH 现有的 Cordis 和 LLM 运行时。测试只注册内存模型适配器，使用合成文字，既不读个人账号也不访问模型服务。

## 运行

使用已安装工作区依赖的 DeepSeek Harness 源码。验证基线为 `841f76d3c5`，其 Node 版本要求为 `^24.22.3 || >=26.13.1`。在 Cognitive 根目录执行以下命令。

```sh
make test-dsh DSH_ROOT=/path/to/deepseek-harness
go test ./ontology/loader -run '^TestParseRequiresDeclaredModelVersion$' -count=1
go test ./aip/logic -run '^TestDryRunModelNeverFallsBackToDefaultChat$' -count=1
```

`DSH_ROOT` 默认 `../../harness/deepseek-harness`（以 core 为起点）。如需指定 Node，可传 `DSH_NODE=/absolute/path/to/node`。测试在 DSH 根目录加载 `tsx/esm` 和源码路径映射。此目标独立于 Go 构建和测试。

## 已验证的边界

- [调用模块](reasoning.mts)接受 DSH 的 `ctx.llm`、单次请求获准的绑定、任务和取消信号。授权方负责校验身份、租户、案卷和材料，在撤权或停用时中止信号。测试直接传入合成绑定，生产环境禁止用模型参数或浏览器输入创建授权。
- 请求只引用任务、发布版本与模型版本。宿主从绑定取得供应商和模型，检查目录后使用 `prepareCall` 返回的一次性调用。缺失、错配、未列入目录的路由都不能发起推理。DSH 的目录本身不执行此限制。
- 只接收明确正常结束的单个 JSON 对象。取消、异常、工具请求和不完整响应转人工。返回的 `requestedRoute` 仅记录请求路由，`candidate` 仍需经过业务结构、实际执行版本和原件核验。调用模块没有采信或写入接口。
- [Go 试跑](../../aip/logic/dryrun.go)尚未接入指定版本执行器。规则声明 `resolution.kind=model` 时，缺失引用、未登记或执行器不可用均转人工，不允许默认 Chat 代调。
- [模型包检查](../../ontology/modelcheck/checks.go)要求此类规则的 `model_ref` 指向当前快照中唯一声明的版本 ID。空白、悬空引用、仅登记为别名的标识和重复版本 ID 在加载时被拒绝。

本轮未启动完整 Agent 会话。Go 与 DSH 之间的授权协议、上游身份与版本回执、Pangu 在线适配、原件校验和全局停用时限仍在[工程计划](../../docs/engineering/2026-12-12-llm-capability-and-kernel-plan.md)内。
