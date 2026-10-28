# CognitiveFactory Harness-first 建设目标

## 目标

CognitiveFactory 建成一个 **AI 驱动的设计态语义工程控制面**：业务人员从项目目标和材料开始，通过 Codex、DeepSeek、Claude、Gemini 等可替换的 Authoring Harness 生成候选语义；CognitiveFactory 负责元模型约束、证据追溯、评测、语义 Diff、版本提交和交付包发布。

CognitiveFactory 不承担通用代码编辑器或通用聊天机器人的职责，也不让模型直接修改已发布业务定义。模型负责理解、抽取、生成和解释；平台负责确定性校验、审批边界和可回放发布。

## 统一闭环

```text
项目工作区
  → 目标与材料
  → 证据抽取与来源绑定
  → Builder Harness / Builder Copilot
  → Object / Property / Relation / Event / Function / Logic / Policy / Action / Journey 候选
  → ChangeSet（待确认变更集）
  → 元模型校验与依赖影响分析
  → 数据集评测 / 模拟 / What-if
  → 语义 Diff 与人工确认
  → Git/Gitea 提交与不可变 Release
  → Harness / Agent 平台交付
  → 外部执行反馈回流下一轮 ChangeSet
```

每一步都带有 `workspace_id`、来源证据、操作者、模型/编译器版本和输入摘要。对话、候选和发布版本可以回放，但对话本身不是本体定义。

## 产品边界

### CognitiveFactory 负责

- 项目工作区、目标、材料和证据上下文。
- 元模型和业务 DSL 的结构约束。
- AI 生成候选的规范化、引用校验、置信度和证据绑定。
- ChangeSet、语义 Diff、依赖影响分析和评测门禁。
- 版本提交、Release 清单和 Harness 交付包发布。
- Builder Copilot 的项目级对话审计和下一步建议。

### Authoring Harness 负责

- 读取任务和项目材料。
- 处理复杂多模态材料、代码、连接器和测试文件。
- 调用模型生成或修改工作区中的草稿文件。
- 按 CognitiveFactory 提供的契约提交候选或 ChangeSet。

### 外部 Harness / Runtime 负责

- 读取已发布 Release。
- 按 Journey、Logic、Policy、Action 和证据执行任务。
- 记录事实、事件、行动回执、结果和反馈。

## 用户主路径

1. 创建或选择一个项目工作区，填写业务目标。
2. 上传材料、连接数据源或选择已有证据。
3. 在构建页使用 Builder Harness，或打开项目级 Builder Copilot 提问。
4. 查看候选对象、关系、规则、动作和 Journey，并查看每项的来源证据。
5. 运行结构校验、数据集评测和 What-if 模拟。
6. 查看语义 Diff 与影响范围，接受、拒绝或修改 ChangeSet。
7. 提交到 Gitea/Git，形成可追溯版本。
8. 将交付包交给外部 Harness / Agent 平台；执行反馈进入新的工作区变更，不直接覆盖已发布版本。

## 核心对象

| 对象 | 作用 |
| --- | --- |
| `Workspace` | 一次业务建设的隔离边界，承载目标、材料、证据、草稿和对话审计。 |
| `Material` | 原始文档、表格、接口说明、代码或外部链接。 |
| `Evidence` | 从材料定位出的可引用片段，带来源、定位、摘要和摘要哈希。 |
| `Candidate` | AI 或人工提出的待确认语义项，不等于已发布定义。 |
| `ChangeSet` | 一组可审查、可评测、可提交的语义变更。 |
| `EvalRun` | 在数据集、模拟场景或 What-if 条件下的评测记录。 |
| `Release` | 绑定提交、元模型、依赖、评测和编译器信息的不可变发布包。 |
| `CopilotTurn` | 项目范围内的对话审计记录，记录问题、回答、意图、下一步和证据引用。 |

## 关键约束

- 模型输出只能进入 Candidate/ChangeSet，不能直接写入已发布定义。
- 没有来源证据的高风险规则、权限和 Action 不能自动通过发布门禁。
- `JourneyInstance`、执行计划、回执和运行状态属于 Runtime，不放进 TBox 定义。
- `CapabilityView` 只作为从可执行 Function、Action、Journey 派生的展示视图，不作为独立权威模型。
- 是否调用 MCP、连接器或工具由 Runtime/工具注册表决定，工具绑定不污染本体定义。
- 所有发布都要能回答：由谁、基于哪些材料、使用哪个模型和规则、通过哪些评测、生成了什么版本。

## 分阶段建设目标

### G1：项目级 Builder Copilot（当前阶段）

- 工程页提供项目级对话入口。
- 对话自动带入工作区、目标、材料和证据。
- 后端提供 `/api/workspace/{id}/copilot`，记录有界、可审计的对话轮次。
- 返回回答、意图、下一步和证据引用；不直接修改发布定义。

验收：选择工作区后发送问题，得到项目相关回答；刷新后可读取历史轮次；无模型、空消息和越权路径有明确错误。

### G2：Harness 契约与 ChangeSet

- 为 Codex/CLI/外部 Harness 提供统一任务文件和 MCP/HTTP 契约。
- 把 Copilot 的下一步转成 Candidate/ChangeSet 草稿。
- 增加候选的证据、来源、模型版本、操作者和修改范围。
- Authoring MCP 只做协议适配，调用 CognitiveFactory API；不在 Harness 内复制本体规则。
- `factory_save_draft` 只能写项目草稿，`factory_commit_checkpoint` 必须显式 `confirm=true`，且不等于生产发布。

验收：同一个任务既能由网页 Copilot 发起，也能由 CLI/Harness 提交；结果进入同一 ChangeSet，不能绕过校验。

### G3：确定性校验与评测门禁

- 接入元模型 Validator、引用完整性、关系闭包、权限和危险度校验。
- 统一数据集评测、模拟和 What-if 记录。
- 对高风险 Action 强制人工确认或双人审批。

验收：无效引用、缺证据、高风险未确认的 ChangeSet 无法提交或发布；评测结果可回放。

### G4：语义版本与 Harness 交付

- 生成规范化 JSON/YAML 语义文件并提交 Git/Gitea。
- 生成 Release Manifest，记录依赖、评测、编译器和材料摘要。
- 发布、灰度、回滚和运行反馈形成闭环。

验收：可以查看任意版本的语义 Diff；从指定 Release 重建 Runtime；失败发布可以回滚。

### G5：多模态和持续演进

- Authoring Harness 处理 PDF、表格、图片、音频、视频和代码材料。
- 运行反馈自动形成待审查的候选变更。
- 通过模型网关替换模型，不改变 CognitiveFactory 的元模型和治理契约。

验收：不同模型对同一任务产生的候选都经过同一校验、评测、Diff 和发布链路。

## 当前实现状态

- 已有项目工作区、候选构建、证据、校验、评测、Diff、提交和发布服务。
- 已增加 `FactoryCopilotService` 与 `/api/workspace/{id}/copilot`。
- Factory Workbench 已增加 Builder Copilot 抽屉，直接调用项目级接口。
- 对话轮次以 `copilot_turn` 形式保存在工作区认知存储中。
- 前端和后端测试、类型检查及开发构建已通过。

Authoring MCP 参考启动方式：

```bash
cd /Users/andredw/workspace/cognitive/CognitiveFactory
PYTHONPATH=. python3 -m context_engine.adapters.authoring_harness.server \
  --base-url http://127.0.0.1:9902 \
  --workspace-id <workspace-id>
```

下一步优先实现 G2 的剩余部分：把 Copilot 的 `next_actions` 和 Harness 任务统一转换为可审查的 ChangeSet，而不是继续堆叠页面 CRUD。
