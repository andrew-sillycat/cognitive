# AI FDE

面向项目的 AI 交付工作台：项目、调研、候选语义、变更集、审查和交付。

当前包：

- `changeflow/`：变更状态和提交流；
- `workspace/`：项目空间、来源引用、治理草稿和项目 Journey；
- `factory/`：Agent 配置、候选语义生成、项目 Copilot、评审门禁和运行反馈回流；
- `refinement/`：候选语义细化；
- `review/`：人工评审；
- `schema_plan/`：语义变更计划；
- `sopdiscovery/`：从材料发现可复用业务步骤。
- `runtime/`：可选的设计态模拟/宿主适配器，承载运行记录与 Shadow Run；不构成 CognitiveFactory 的产品运行中心，生产 Journey、Action 和运行状态由外部 Harness 承载。

Factory 的其余 ChangeSet、项目构建和交付服务仍在根 `cognitive/` 兼容包内，按垂直切片继续迁入本层。根包只保留旧 HTTP 装配和测试兼容，不是新的领域边界。
