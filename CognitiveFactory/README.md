# Cognitive Factory (CEF)

平台目标产品架构见
[`CognitiveFactory 平台产品架构设计`](docs/2026-09-28-CognitiveFactory-平台产品架构设计.md)。
完整 UX 设计基线见
[`CognitiveFactory UX 设计思路`](docs/2026-09-29-CognitiveFactory-UX设计思路.md)。
该文档以 `Solution` 为交付单元，定义本体工程、知识工程、Dataset / Eval、
RuntimeRelease 和 IndustrySolutionPackage 的完整生产闭环；本 README 以下内容描述
当前已实现的 Factory 内核与使用方式。

`CognitiveFactory` 是 Context Engine 的生成与测试控制面：把一个有版本的
`ContextEngineSpec` 编译成可装载的推理机产物，管理数据集、执行回放/回归测试、验证
并发布。它不是 Agent Loop，也不执行外部动作。

```text
Cognitive 控制面
  └─ CognitiveFactory
       validate → build → test / simulate → verify → release
                                      ↓
                    ReasoningPackage / InferenceMachineArtifact
                                      ↓
             CognitiveRuntime（兼容名：ContextEngine）
                                      ↓
                    DeepSeek Harness 或其他 Agent 宿主
```

这里的 `ReasoningPackage` 是不可变的定义包，包含本体、执行模型（Journey 或
RoutingCase Workflow）、规则、Context Block、映射和内容摘要；不会把 ABox、
案件/会话状态、凭据或外部工具句柄写进产物。
`ContextEngine` 仍然保留，保证迁移期间的旧调用可以运行；新代码优先使用
`CognitiveRuntime` 表达“这是运行时，而不是构建器”。

## Factory 用法

```python
from cognitive_factory import CognitiveFactory

factory = CognitiveFactory()
build = factory.build("auto_retail")
contract = factory.test(build, suite="contract")
gate = factory.verify(build, {"test": contract})
release = factory.release(build, environment="staging", verification=gate)

# 需要在本地回放时才创建一个新的、空状态运行时
runtime = factory.load_runtime(build)
```

## AI 原语作者工作流

业务开发不需要先手工创建十类模型。把目标和材料交给 `generate_primitives`，Factory
会得到一份带来源、理由和置信度的草稿；草稿必须经过结构检查和人工批准，才能写入
工程工作区。人工 CRUD 使用同一个 `PrimitiveChange`，因此不会产生第二套编辑格式。

```python
from cognitive_factory import CognitiveFactory, PrimitiveWorkspace

factory = CognitiveFactory()
draft = factory.generate_primitives(
    "建立拟办事项模型",
    materials=[{"id": "doc:futian-duty", "title": "职责文件"}],
    model=model_adapter,  # 接收 JSON-safe prompt，返回 {"changes": [...]}
)
report = factory.validate_primitive_draft(draft)
if report.valid:
    approved = factory.review_primitive_draft(
        draft, approved=True, reviewer="user:alice", note="确认候选定义"
    )
    workspace = factory.apply_primitive_draft(
        PrimitiveWorkspace("solution:futian"), approved
    )
```

这条链路只生成和保存定义草稿，不执行外部 Action。工作区快照之后仍须进入既有的
`validate → build → test / simulate → verify → release` 控制面，运行时绑定和发布门禁
保持不变。

数据集先登记版本和内容摘要，再用于回放或回归测试：

```python
from cognitive_factory import CognitiveFactory

factory = CognitiveFactory()
dataset = factory.register_dataset(
    {
        "dataset_id": "context.smoke",
        "revision": "2026.08.28",
        "kind": "simulation",
        "splits": {"test": 1},
    },
    content=[{"case_id": "c1", "journey_id": "j1"}],
)
factory.transition_dataset(dataset.dataset_id, dataset.revision, "validated")
```

也可以让 Factory 执行完整控制面流水线：

```python
result = factory.build_and_release("auto_retail", environment="staging")
assert result["verification"]["eligible"]
```

同一行业包的两个 revision 可以用同一组 sealed cases 做 artifact-level A/B shadow
比较；报告会绑定两侧的 artifact digest，不会把线上流量或生产回执混入构建结果：

```python
control = factory.build("pca-context-engine", revision="2026-09-01.1")
variant = factory.build("pca-context-engine", revision="2026-09-01.2")
ab = factory.ab_test(control, variant, cases)
assert ab["schema_version"] == "contextengine-ab-test/1.0"
```

发布快照会保存 `artifact_digest`、校验报告摘要、测试报告摘要和仿真报告摘要，
因此可以从环境中的版本回溯到具体构建，而不是只记录一个业务版本字符串。

## 运行样例

```bash
cd /Users/andredw/workspace/CognitiveFactory
PYTHONPATH=. python3 -m examples.replay_retail_journey
```

样例演示四类输入来源：CDC、业务主动拉取、对话分析和导购手工跟踪卡；输出包含
事实、关系、Journey 转移、有限子图、路径追踪和上下文装配结果。

## 行业包入口

```python
from cognitive_factory import CognitiveFactory

factory = CognitiveFactory()
pack = factory.load_pack("auto_retail")
report = factory.validate(pack)
```

新增行业时只需提供 `runtime/data/industries/<pack_id>/pack.json`、行业 TBox、
Journey 模板或 RoutingCase Workflow、知识规则和数据映射，不需要复制通用 Factory
或运行时代码。
EventRouting 的事实抽取、对象/动作归一、职责证明等业务语义应放在行业包和适配器
中，不写死在通用 Factory。

南京银行企业账户开户尽调的业务线方案见
[`docs/2026-09-03-南京银行企业开户尽调-Journey-ContextEngine业务线方案.md`](/Users/andredw/workspace/CognitiveFactory/docs/2026-09-03-南京银行企业开户尽调-Journey-ContextEngine业务线方案.md)，
其中区分了公开可确认事实、CognitiveFactory 设计推断和待本行确认的接口/制度信息。

PCA 的 SOP Skill 已迁移到
[`pca_runtime/skills`](/Users/andredw/workspace/CognitiveFactory/pca_runtime/skills)，
由 [`manifest.json`](/Users/andredw/workspace/CognitiveFactory/pca_runtime/skills/manifest.json)
登记 Skill、阶段和契约；Python 实现仍位于 `pca_runtime/scripts`。

当前 PCA 迁移包是 `pca-context-engine`：它位于
[`runtime/data/industries/pca-context-engine`](/Users/andredw/workspace/CognitiveFactory/runtime/data/industries/pca-context-engine)，
可以直接执行 `load_pack → validate → build → test → verify → release`。完整的
EventRouting 当前运行能力已经迁移到仓库根目录
[`pca_runtime`](/Users/andredw/workspace/CognitiveFactory/pca_runtime)，由
[`PCAContextEngine`](/Users/andredw/workspace/CognitiveFactory/context_engine/adapters/pca/instance.py)
绑定；artifact 的 `runtime_binding` 记录运行包版本和 SHA-256。历史验证集与
provisional Gold 仍在源仓库外部注册，原文和 Gold 不进入生产 artifact。

直接执行一次 PCA 迁移评测并发布到 staging：

```bash
cd /Users/andredw/workspace/CognitiveFactory
PYTHONPATH=. python3 eval/run_pca_eval.py \
  --env-path /Users/andredw/workspace/EventRouting/eval/.env \
  --limit 3 --environment staging
```

结果写入 `eval/reports/pca-context-engine-latest.json`；通过发布门禁后，运行时制品写入
`/Users/andredw/workspace/CognitiveSolution/福田拟办/package`。根目录的
`runtime/` 只作为 Factory 构建和治理工作区。`evaluation_gate` 同时要求所有案例执行
成功且整套 `business_exact` 达到 `--accuracy-target`（默认 90%）；模型建议与外部
provisional Gold 的 exact-match 仍不能误读为官方准确率。

接入 OA/督办/交办/会签的当前分派事件时，可提供一个按 `case_id` 命名的目录，或
一个带 `case_id` 列的 JSON/CSV/SQLite 导出。事件只进入运行时责任数据平面，不进入
Factory artifact，也不会被当作评测 Gold：

```bash
PYTHONPATH=. python3 eval/run_pca_eval.py \
  --suite 300 \
  --assignment-events /path/to/assignment-events \
  --env-path /Users/andredw/workspace/EventRouting/eval/.env \
  --accuracy-target 0.90 --environment staging

# 同一制品、同一数据集切换到责任证明闸
PYTHONPATH=. python3 eval/run_pca_eval.py \
  --suite 300 \
  --assignment-events /path/to/assignment-events \
  --responsibility-data-plane-mode active \
  --answer-requires-closed-proof \
  --env-path /Users/andredw/workspace/EventRouting/eval/.env \
  --accuracy-target 0.90 --environment staging
```

默认责任数据平面为 `shadow`；要启用“没有闭合权威证明就不确认主协办”的闸，可在
单次评测中传入 `--responsibility-data-plane-mode active --answer-requires-closed-proof`
（也可配置 `pca_runtime/data/config/runtime.json`），然后用同一输入做 A/B 对比。

如果当前来文自身明确写出 E1“牵头/主办”关系、但暂时没有 OA 分派导出，可单独打开
源文 lead 证明通道做受控 A/B（默认仍为 `shadow`，不会改变结果）：

```bash
PYTHONPATH=. python3 eval/run_pca_eval.py \
  --suite 102 \
  --source-document-proof-mode on \
  --responsibility-data-plane-mode active \
  --answer-requires-closed-proof \
  --env-path /Users/andredw/workspace/EventRouting/eval/.env \
  --accuracy-target 0.90
```

该通道只投影绑定到同一 WorkItem 且可回指原文的 E1 lead 事实；“会同/配合”名单、
静态职责和模型提及不能通过它闭合协办证明，受信 OA 分派仍优先。

如果 OA 只能导出 OCR/Markdown 处理表，可先调用
[`official_form_adapter.py`](/Users/andredw/workspace/CognitiveFactory/pca_runtime/scripts/official_form_adapter.py)
抽取表单明确写出的责任候选。事件已经有 `work_item_id` 时直接使用；如果上游尚未
分配 ID，也可以携带唯一的 `quote`、`locator`、`action` 或 `deliverable`，责任数据平面
会以精确源字段绑定到一个当前 WorkItem。绑定无候选或有歧义时拒绝闭合证明，避免把
历史表单或隐含答案广播到其他事项。

## 目录说明

- `context_engine/factory.py`：Factory 门面、产物契约、校验/测试/仿真/发布门禁；
- `context_engine/core`：跨行业事实、关系、ID、来源证据和异常契约；
- `context_engine/ontology`：TBox 加载、注册、校验和 ABox 存储；
- `context_engine/graph`：图谱投影、子图查询和路径追踪；
- `context_engine/reasoning`：类型闭包、关系规则、执行模型推理和证据门禁；
- `context_engine/routing`：PCA 等有界责任决策的 RoutingCase 状态和事件存储；
- `context_engine/journey`：行业 Journey 模板、状态机和模板校验；
- `context_engine/context`：8 类语义上下文装配和渐进披露策略；
- `context_engine/ingestion`：CDC、业务拉取、对话和手工卡 Source Adapter；
- `context_engine/packs`：`IndustryPack` 契约、加载器和行业入口；
- `context_engine/runtime`：`CognitiveRuntime`/`ContextEngine` 本地运行时；
- `context_engine/governance`：审计轨迹、发布快照和回滚登记；
- `runtime/data`：本体、知识、Source 映射和行业包配置；
- `eval`：数据集、仿真、指标和报告；
- `tests`：Factory、运行时和跨模块契约测试。

## CognitiveSolution 解决方案目录

多个项目共用一个解决方案工作区时，用根目录的
[`solution-catalog.yaml`](/Users/andredw/workspace/CognitiveSolution/solution-catalog.yaml)
登记项目路径、定义/数据集/运行包边界和评估画像。目录只做发现与校验，不扫描海量原始
数据，也不把客户实例、凭据或 Gold 搬进 Factory。

```bash
cd /Users/andredw/workspace/CognitiveFactory
PYTHONPATH=. python3 -m cognitive_factory.solution_catalog \
  --catalog /Users/andredw/workspace/CognitiveSolution/solution-catalog.yaml \
  --json
```

`CognitiveSolution/common` 保存跨项目公共本体、评估维度和交换格式；行业专有内容仍
留在各自项目的 `definition/`、`dataset/`、`package/` 中。当前目录已登记福田拟办、
福田智库、销售大师、零售大师、鸿多投标和 UAV 实验数据；其中鸿多投标作为完整行业包
模板，福田拟办作为已有运行包，其他项目按 `status` 标记其接入阶段。

鸿多投标和福田拟办已经增加项目级
[`solution-manifest.yaml`](/Users/andredw/workspace/CognitiveSolution/鸿多投标/solution-manifest.yaml:1)
和
[`solution-manifest.yaml`](/Users/andredw/workspace/CognitiveSolution/福田拟办/solution-manifest.yaml:1)。
它们分别指向可加载的定义快照、数据集根目录和不可变 artifact；通过
`SolutionManifest.load_pack(factory)` 可进入现有 Factory 的 `validate → build` 链路，
通过 `load_artifact()` 可对已有运行包执行 digest、版本和 artifact id 校验。

清单也可直接驱动一次控制面发布（默认只使用 contract 套件，发布登记仍由 Factory
治理，不执行外部业务动作）：

```python
from cognitive_factory import CognitiveFactory, load_solution_manifest

manifest = load_solution_manifest(
    "/Users/andredw/workspace/CognitiveSolution/鸿多投标/solution-manifest.yaml"
)
result = manifest.build_and_release(CognitiveFactory(), environment="staging")
assert result["verification"]["eligible"]
```

当前范围和数据集管理契约见
[`docs/context-engine-factory-scope.md`](/Users/andredw/workspace/CognitiveFactory/docs/context-engine-factory-scope.md)。

## 与 Harness 的边界

Harness 不属于 Context Engine 的生成与测试内核。不要把 `deepseek-harness` 的源码
复制进本目录。Harness 是独立的 Agent 执行底座，负责 Session、Goal、Agent Loop、
Memory、Tool、Approval 和 Replay；Factory 只生成它可以加载的推理包。两者通过版本化
协议/适配器连接，部署时可以同机或同一发布编排，但保留独立的源码、依赖和发布边界。

仓库现在提供一个可运行的 DeepSeek Harness MCP reference adapter：

```bash
cd /Users/andredw/workspace/CognitiveFactory
PYTHONPATH=. python3 - <<'PY'
from pathlib import Path
from cognitive_factory import CognitiveFactory

factory = CognitiveFactory()
factory.write_artifact(
    factory.build("pca-context-engine"),
    Path("/tmp/pca-context-engine.json"),
)
PY

PYTHONPATH=. python3 -m context_engine.adapters.deepseek_harness.server \
  --artifact /tmp/pca-context-engine.json
```

在 DeepSeek Harness 的 `cordis.yml` 中以 MCP stdio server 配置它：

```yaml
- id: cognitivefactory-runtime
  name: '@deepseek-ai/dsh-mcp-client'
  config:
    serverName: cef
    transport: stdio
    command: python3
    args: ['-m', 'context_engine.adapters.deepseek_harness.server', '--artifact', '/tmp/pca-context-engine.json']
    cwd: /Users/andredw/workspace/CognitiveFactory
    env:
      PYTHONPATH: /Users/andredw/workspace/CognitiveFactory
    failOnStartupError: true
```

Harness 会看到 `mcp__cef__context_get`、`mcp__cef__reasoning_run`、
`mcp__cef__reasoning_explain`、`mcp__cef__action_propose` 和
`mcp__cef__trace_submit`。reference adapter 已通过真实 `dsh-mcp-client` 的发现和
调用 smoke；它仍是开发/联调适配器，生产环境还需要由受信任的 Harness plugin 注入
session、actor、权限声明，并接入 SQLite/sqlite-vec 和持久化 trace sink。

PCA artifact 使用同一个 MCP 入口；启动时传入模型配置，`reasoning_run` 的参数改为
`source_case`（完整 EventRouting source JSON）、`source_case_path` 或
`document_text`，adapter 会调用迁移后的 PCA 全链路并返回 RoutingResult：

```bash
PYTHONPATH=/Users/andredw/workspace/CognitiveFactory python3 -m \
  context_engine.adapters.deepseek_harness.server \
  --artifact /Users/andredw/workspace/CognitiveFactory/runtime/artifacts/pca-context-engine.json \
  --case-db-path /var/lib/cognitivefactory/pca-routing-cases.sqlite \
  --env-path /Users/andredw/workspace/EventRouting/eval/.env \
  --provider sensenova --model deepseek-v4-flash
```

DSL、Python Runtime、SQLite/sqlite-vec 和 Harness Adapter 的完整边界见
[`docs/reasoning-package-dsl.md`](/Users/andredw/workspace/CognitiveFactory/docs/reasoning-package-dsl.md)。
本体权限、变更审批、签名和运行时只读加载见
[`docs/ontology-governance-and-tamper-resistance.md`](/Users/andredw/workspace/CognitiveFactory/docs/ontology-governance-and-tamper-resistance.md)。
当前仓库的默认 ABox 和发布登记仍是进程内实现；SQLite/sqlite-vec 持久化与
DeepSeek reference adapter 的受信任身份注入和持久化运行属于下一阶段的生产化工作。

## 运行 smoke 评测

```bash
cd /Users/andredw/workspace/CognitiveFactory
PYTHONPATH=. python3 -m eval.run_smoke \
  --out eval/reports/smoke-latest.json
```

这是本地确定性回放，不等于真实模型、真实渠道或生产准确率证明。
