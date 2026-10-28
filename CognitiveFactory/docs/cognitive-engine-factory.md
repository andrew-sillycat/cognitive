# CognitiveFactory 边界与产物契约

## 定位

`CognitiveFactory` 是 Cognitive 控制面的本地实现，职责是生成、测试、验证和
发布可装载的推理机包。它不负责持久化在线 ABox，不负责 Agent Loop，也不直接调用
外部 CRM、消息、审批或执行工具。

当前交付优先级是 Context Engine 生成、数据集管理、回放/回归测试、Trace 和发布门禁；
完整的 Agent Runtime、Horizon/长周期执行和 Action Gateway 暂不进入 Factory 核心。
详细范围见 [`context-engine-factory-scope.md`](/Users/andredw/workspace/CognitiveFactory/docs/context-engine-factory-scope.md)。

这一定位与 Cognitive 控制面文档中的分层一致：

```text
Cognitive（设计 / 编译 / 治理 / 发布）
        ↓
Reasoning Package（可装载推理机定义）
        ↓
Harness（Session / Goal / Loop / Tool / Approval / Replay）
```

参考基线：
`/Users/andredw/workspace/cognitive/cognitive-document/20-architecture/09-方案运行时/07-DeepSeek-Harness集成-生产推理机.md`

## 控制面流水线

```text
IndustryPack
    ↓
validate        TBox、Journey、规则、Context Block、映射
    ↓
build           生成确定性 InferenceMachineArtifact
    ↓
test/simulate   契约测试和确定性上下文回放
    ↓
verify          汇总摘要并执行发布门禁
    ↓
release         登记环境、版本、摘要和回滚引用
```

任何门禁失败都不能改变目标环境的 active release。`release()` 返回的是登记快照，
不是外部动作执行结果；实际动作由 Harness/Adapter 产生回执后再回到 Cognitive。

EventRouting 的事实抽取、`ActionClaim`、原子 `WorkItem`、职责证明、主办/协办裁决
和证据门禁可以原样作为第一个行业推理包。这里的“原样”指业务语义和评测资产，
不是把 EventRouting 的应用后台、页面接口或 Agent Loop 一起搬进 Factory。

## 产物边界

`InferenceMachineArtifact`（别名 `CognitiveEngineArtifact`、`ReasoningPackage`）
至少包含：

- `pack_id`、`pack_revision`、`ontology_revision`、`knowledge_release`、`logic_revision`；
- TBox、Journey、规则、Context Block、Source mapping 的内容摘要；
- `protocol_version`、`compiler_version`、`build_digest`；
- Context Block 和 guardrail 的稳定 ID。

以下内容明确排除：

- ABox 事实和在线图谱快照；
- Journey 会话状态、Signal/Memory 实例；
- 凭据、网络连接、工具句柄和未完成的外部调用；
- 未封存的评测 Gold 或运行时临时文件。

## 命名

| 层 | 新的推荐名称 | 旧名称/说明 |
| --- | --- | --- |
| 控制面门面 | `CognitiveFactory` | 无兼容门面 |
| 生成产物 | `ReasoningPackage` / `InferenceMachineArtifact` | `CognitiveEngineArtifact` 是别名 |
| 运行时 | `CognitiveRuntime` | `ContextEngine` 保留为兼容别名 |
| 内部阶段 | `EngineBuilder`、`PackValidator`、`SimulationRunner`、`ReleasePublisher` | 当前先由 Factory 门面编排 |

因此推荐对外使用产品名 `Cognitive Factory`，简称 `CEF`；Python 类名使用
`CognitiveFactory`，包入口使用 `cognitive_factory`。这样 CEF 是产品
品牌，而不是把一个容易产生歧义的全大写缩写当作 Python 主类名。

项目初期直接使用新名称，避免同时维护两套 Factory 入口。`CognitiveFactory` 表达
“生成器/控制面”，而非“在线推理运行时”。

## Harness 集成原则

`deepseek-harness` 保持独立仓库和 Node 依赖。逻辑操作通过版本化协议暴露；在
MCP 传输层使用下划线名称，避免宿主对点号名称做重写：

```text
context_get
reasoning_run
reasoning_explain
action_propose
trace_submit
```

部署编排可以让两个组件同机运行，甚至由同一个 release pipeline 管理；这不等于把
Harness 源码放进 `CognitiveFactory`，也不等于让 Factory 持有 Agent Loop。

DSL、Skill、SQLite/sqlite-vec 和不同 Harness 的职责边界，以及 reference adapter
的落地顺序，见
[`reasoning-package-dsl.md`](/Users/andredw/workspace/CognitiveFactory/docs/reasoning-package-dsl.md)。
