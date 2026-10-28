# CognitiveFactory：Context Engine 生成与测试控制面

## 产品边界

`CognitiveFactory` 当前只聚焦 Context Engine 的生成、测试、数据集管理、验证和
发布。它不是 Agent Harness、长周期 Runner 或外部 Action Gateway。

```text
Context Engine Source
  = Ontology + Context Blocks + Conditions + Policies + Journeys + Source Mappings
                         ↓
                  CognitiveFactory
       validate → build → dataset test → replay → verify → release
                         ↓
                 ContextEngineArtifact
                         ↓
                  Context Runtime / Agent Host
```

这与 Sierra 报告中已确认的 Context Engine、Context Blocks、Checks、Simulation、
Trace 和 Release Governance 对齐；不对齐 Sierra 未公开的 Horizon 规划算法、Agency
内部 Runner 或存储选型。

## 核心组合

```text
ContextEngineSpec
├─ OntologyBundle        # Object / Property / Link / Event
├─ ContextBlockRegistry  # Journey / Tool / Rule / Workflow / Knowledge / Memory / Glossary / Response
├─ ConditionSet          # 条件、Scope、优先级、渐进披露
├─ PolicyBundle          # 可用上下文、数据暴露和动作提案约束
├─ JourneyDefinitions    # 阶段、步骤、等待条件和状态迁移
├─ SourceMappings        # Source → Fact / Relation / Provenance
├─ FunctionManifest      # 查询、校验、聚合等确定性 Function
└─ TestProfile           # 需要运行的数据集和门禁
```

Factory 生成的 artifact 是定义包，不包含在线 ABox、会话状态、模型上下文、凭据或
评测 Gold 原文。运行时事实通过受信任的 Source/Storage 适配器注入。

## 数据集是一等对象

数据集不再只是 `eval/` 下的散落 JSON，而是有身份、版本、来源和摘要的受治理对象：

```yaml
dataset:
  id: eventrouting.responsibility.regression
  revision: 2026.08.28
  kind: regression              # fixture / replay / gold / boundary / simulation
  status: sealed
  source_refs:
    - eventrouting:knowledge-release:2026.08.27
  splits:
    train: 0
    validation: 20
    test: 80
  schema: cognitive-dataset/1.0
  content_digest: sha256:...
  redaction: deidentified
  labels:
    - work_item
    - responsibility_proof
    - context_selection
```

Dataset revision 必须不可变。内容变化生成新 revision，并保留 `parent_revision`、
`source_refs`、`content_digest` 和生成工具版本。Gold 与运行时知识分离，防止测试答案
泄漏到 Context Engine。

## 测试与验证

```text
DatasetManifest
      ↓
Schema / provenance / leakage check
      ↓
Context selection test
      ↓
Reasoning / proof test
      ↓
Journey replay / simulation
      ↓
Regression and boundary cases
      ↓
Trace + metrics + verification report
```

至少管理以下测试类型：

- **Contract**：TBox、Context Block、Condition、Journey 和 source mapping 是否有效；
- **Context**：应披露/应隐藏的 block、原因和预算行为；
- **Reasoning**：规则、证据门禁、Proof 和不确定性处理；
- **Replay / Simulation**：用固定数据集重放完整上下文装配；
- **Regression / Boundary**：已修复案例、泄漏案例、冲突和缺证据案例；
- **Release gate**：把 artifact、dataset revision、代码版本和报告摘要绑定起来。

报告必须区分候选召回、条件资格、裁决、上下文覆盖和最终结果，不能只输出一个总分。

## Python 的角色

Python 在本阶段主要实现：

```text
Factory / Compiler
Context Assembler
Condition Evaluator
Rule / Evidence Evaluator
Dataset Loader / Registry
Replay / Simulation Runner
Trace / Report / Release Verifier
```

业务 Logic 仍应优先使用声明式规则和受治理的配置；需要查询、计算、校验或文件解析
时，才以注册过的 Python Function/Adapter 实现。Skill、LLM 和 Harness 只负责调用和
候选生成，不是本阶段的权威测试依据。

## 存储边界

- 数据集文件可以放在受控文件存储，Manifest、版本、摘要、运行记录放在 SQLite；
- SQLite 是数据集目录和测试结果的事实索引，不允许运行时直接修改 sealed dataset；
- `sqlite-vec` 仅用于数据集搜索、相似案例召回和边界样本发现；
- 向量召回不能改变 Gold、权限、证据或测试结论。

## 当前交付与后续边界

当前交付优先完成：

1. `ContextEngineSpec` / `ReasoningPackage` 生成；
2. Dataset Manifest、版本、摘要和注册管理；
3. Context、Reasoning、Replay、Regression 测试；
4. Trace、Verification、Release gate；
5. EventRouting 作为第一个 `ReasoningMode` 数据集和规则来源。

暂不纳入 Factory 核心：

- Agent Session、Goal Loop、长期唤醒和 Runner 沙箱；
- MCP/REST Action Gateway 和外部业务写操作；
- Sierra 的 Agency、Horizon 内部算法或具体基础设施复刻。
