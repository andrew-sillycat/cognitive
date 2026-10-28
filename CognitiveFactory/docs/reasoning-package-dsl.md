# Reasoning Package DSL 与 Harness 协议

## 结论

`CognitiveFactory` 不应绑定某一个 Agent Harness。应先定义一份与
Harness 无关的 Reasoning Package DSL，并将它编译为带摘要、版本和发布门禁的
`ReasoningPackage`。每一种 Harness 只需要实现一个薄适配器；DeepSeek Harness
可以作为第一个参考适配器，但不是 Factory 的运行时依赖。

EventRouting 的既有模式可以直接作为第一个行业包的业务内核：

```text
事实抽取 → ActionClaim → ResponsibilityMatter / WorkItem
        → AuthorityFunction / RoleClaim 候选
        → ResponsibilityProof → 主办/协办裁决
        → EvidenceRef 门禁 → 路由或文书投影
```

这条链已经足够解决“政务责任路由”本身；当前实现把它放进
`pca-context-engine`，让上述对象和规则遵守通用的 Package/Runtime/Trace 契约。
不必为了支持第一个行业再发明一门通用脚本语言。

```text
DSL（定义要知道什么、如何证明、何时允许动作）
                  ↓ compile / validate / test / verify / release
ReasoningPackage（不可变、可装载、内容寻址）
                  ↓ protocol adapter
DeepSeek Harness / 其他 Harness
                  ↓
CognitiveRuntime（Python 确定性执行）
```

## 核心封装：平台能力 + 推理模式

Factory 的核心产物不是一段 Python，也不是一个 Skill，而是一个组合包：

```text
ReasoningPackage
├─ PlatformProfile       # 平台提供的通用推理能力
├─ ReasoningMode         # 注册的行业/场景增量模式
├─ OntologyBundle        # Object / Property / Link / Event
├─ LogicBundle           # 声明式规则、约束、证据门禁
├─ FunctionManifest      # 可调用的确定性 Function
├─ PolicyBundle           # 权限、准入、审批、复核
├─ ActionSchemas          # 只生成 ActionProposal 的契约
├─ SourceMappings         # Source → ABox 的映射
├─ EvalSuite              # 契约测试、回放、仿真
└─ ReleaseManifest        # parent digest、版本、摘要、回滚信息
```

`ReasoningMode` 应采用显式的增量注册，而不是复制一份完整平台：

```yaml
mode:
  id: eventrouting.responsibility
  revision: 2026.08.28
  extends: cognitive.base
  delta:
    ontology: [...]
    logic: [...]
    policies: [...]
    actions: [...]
  tests: [...]
```

增量发布必须记录 `parent_package_digest`。同 ID 的关系、规则或 Policy 被修改时
必须产生新 revision，并经过冲突检查和门禁；不允许在运行中的包上原地覆盖。

## 三层边界

### 1. Package DSL：声明业务语义

DSL 只描述可治理的定义，不描述 Agent Loop，也不让模型直接编写 Python。下面用
YAML 表达字段形状；当前仓库的 `pack.json`、TBox、knowledge 和 mapping JSON
构成同一份 JSON-based DSL：

```yaml
schema: cognitive-reasoning-package/2.0
package:
  id: auto_retail
  revision: 2026.08.28
ontology:
  classes: [...]
  relations: [...]
execution_model:
  journeys: [...]          # 长目标型引擎可选
  case_workflows: [...]    # 有界案件型引擎可选；PCA 使用此项
logic:
  relation_rules: [...]
  evidence_gates: [...]
context:
  blocks: [...]
  conditions: [...]
  progressive_disclosure: {...}
sources:
  mappings: {...}
  manifests: [...]
policy:
  guardrails: [...]
actions:
  schemas: [...]
tests:
  suites: [...]
release:
  required_gates: [validation, contract, simulation]
```

TBox、规则、证据门禁、Context Block、Source mapping、动作 schema 和测试套件
属于包定义；ABox 事实、会话状态、Memory、凭据和工具句柄不进入 DSL 产物。
它们由受信任的运行时或宿主在请求时提供。

### 2. Python Runtime：执行并守住红线

Python 代码不等于全部 `Logic`。建议明确分成三类：

- `Logic`：可审计、可比较、可版本化的声明式规则和约束，描述“什么条件下推出什么结论”；
- `Function`：对外声明输入、输出、证据要求和副作用级别的确定性能力，例如查询、计算、
  校验、聚合；其具体实现可以是 Python，但必须注册到 `FunctionManifest`；
- `Runtime / Adapter`：图查询、规则解释器、ABox 存储、Source 接入、Trace、SQLite 和
  sqlite-vec 等基础设施。

只有无法用声明式规则表达、且确实需要算法或系统接入的部分才写领域 Python；领域事实、
责任口径和发布规则不能藏在任意 Python 分支里。

Python 运行时负责：

- 从已发布包重建 TBox/ABox 投影、Journey 或 RoutingCase Workflow，以及 Context assembler；
- 执行可审计的规则、类型闭包、证据门禁和上下文选择；
- 返回 proof、evidence references、版本和 trace；
- 只生成 `ActionProposal`，不直接执行外部写操作。

SQLite 是事实、关系、Journey/RoutingCase 状态、提案和审计索引的持久化适配器；
`sqlite-vec` 只用于相似度召回和候选排序。向量结果不能单独成为事实、权限、
责任归属或动作授权的依据。当前仓库的默认运行时仍是进程内 ABox 和本地
`ReleaseRegistry`，接入 SQLite/sqlite-vec 后才能宣称具备持久化生产运行时。

PCA 的第一版候选排序采用不需要训练数据的 `rrf_evidence`：把图谱精确路径、
FTS5/BM25、source FTS、向量距离和影子证明回执分别转成通道名次，再用 Reciprocal
Rank Fusion 合并；随后只用候选自身的证据等级、当前责任明示、对象/交付物闭合、
角色资格和来源引用做一个有界的展示分数。这个分数只决定提示压缩和人工复核的先后，
不产生资格、不关闭证明，也不写入 Gold。排序回执带 `training_required=false` 和
`ranking_only=true`，因此可以在没有标注训练集的阶段先做可重放验证；未来若加入学习
排序器，也必须与该模式做同一候选集、同一隐藏参考的 A/B 对比。

### 3. Harness Adapter：适配调用方式

适配器只做协议转换、身份注入、超时、重试和 trace 关联，不复制业务规则：

```text
context_get       → 运行时上下文投影
reasoning_run     → 结论、证明链和证据引用
reasoning_explain → 可审计解释和裁决轨迹
action_propose    → 受门禁的动作提案（proposal only）
trace_submit      → 幂等、追加式轨迹写入
```

协议请求至少携带：`protocol_version`、`request_id`、`artifact_id`、
`artifact_digest`、`session_id`、受理主体（`journey_id` 或 `case_id`）、`knowledge_release`、
`permission_context`。其中 `session_id`、操作者和权限应由受信任适配器注入，
不能接受模型在参数中自报身份。

DeepSeek Harness 当前适合通过 MCP stdio/HTTP sidecar 接入；如果需要生产级
身份和调用元数据，应再实现其原生 plugin，而不是把自定义 `reasoning.run`
方法塞进 Harness 的 JSON-RPC SDK。其他 Harness 复用同一协议即可。

## Skill 的位置

Skill 是 Harness 的操作说明和工具选择策略，例如何时调用
`reasoning_explain`、如何处理 `review_required`。Skill 可以随 Harness 变化，
但不得承载权威业务事实、权限判断或证据门禁；这些必须留在 DSL、SQLite
事实层和 Python Runtime 中。

## 推荐落地顺序

1. 固化 DSL、artifact digest 和请求/结果协议；Factory 先完成 validate、build、
   test、verify、release。
2. 已实现 DeepSeek Harness 的受限 MCP reference adapter（动作保持 proposal-only），
   并用真实 dsh-mcp-client 验证工具发现、`reasoning_run`、`action_propose` 和 trace 调用链；生产环境仍需
   原生 plugin 注入受信任的 session/actor/permission 元数据。
3. 接入 SQLite 持久化和 sqlite-vec 候选召回；补齐快照、幂等、恢复和审计测试。
4. 增加原生 Harness plugin 以注入可信 session/actor/call metadata，并把动作保持
   在 proposal-only，交给外部执行网关。
5. 为其他 Harness 实现适配器；它们共享同一个 Reasoning Package，不共享源码。

因此，交付物不是“一个带 Harness 的 Python 项目”，而是：

```text
CognitiveFactory
  = DSL 编译器 + 推理包生成器 + 测试/验证/发布门禁
CognitiveRuntime
  = Python + SQLite/sqlite-vec 的确定性推理运行时
Harness Adapter
  = 每个 Agent 宿主的一层协议适配
Skill
  = 宿主侧操作说明，不是权威推理实现
```
