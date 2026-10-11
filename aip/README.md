# AIP

基于 Foundry 已发布快照的判断、Journey、Action、Agent、评测和推演层。

当前包：

- `ask/`：问答入口、推理结果和 QA 反查索引；
- `recall/`：词法、语义和受约束仲裁的混合召回；
- `engine/`、`reasoning/`：Logic/Function 和受约束推理；
- `logic/`：Logic dry-run、Guard、运行态 LogicEngine、Logic 列表、Skill 适配和无副作用表达式求值；
- `capability/`：事件路由、Action 门禁、能力运行实例、dry-run 和结构化执行结果；
- `action/`：按 ActionDef 执行确定性或 LLM block，只产出结构化结果，不执行副作用；
- `function/`：按已发布本体 `FunctionSpec` 执行确定性函数；
- `statemachine/`：按事件和 Guard 解释 Journey 生命周期状态；
- `graph/`：受权限约束的业务图遍历消费；
- `intent/`：意图识别与候选 Journey 路由；
- `recommend/`：从本体结构、实例画像和已有术语生成候选指标；
- `cluster/`：语义聚类和确定性分类算法；
- `km/`、`kmclient/`：上下文记忆与知识检索适配；
- `mcp/`、`skill/`：工具协议和可执行能力；
- `supplyruntime/`：运行工作区；
- `runtime/`：可选的设计态模拟/宿主适配器。它不构成 CognitiveFactory 的产品运行中心，生产 Journey、Action 和运行状态由外部 Harness 承载；
- `trace/`、`observability/`：决策、行动和运行留痕。

运行服务只读取明确的 `release_ref`，不得读取 FDE 草稿。

`mcp/` 只定义协议和最小函数契约，不依赖 `cognitive/` 业务兼容包；具体服务由
`cmd/cognitive` 在装配时适配进来。
