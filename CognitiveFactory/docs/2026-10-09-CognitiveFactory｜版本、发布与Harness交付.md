# CognitiveFactory｜版本、发布与 Harness 交付

## 7. 版本与交付窗口：Repository / Release / Harness

本窗口负责把企业本体和 Journey 的设计变更，经过可审计的版本链，交付为可运行的 Runtime Package，并由 Claude Code、Codex 或企业自有 Harness 消费。它连接设计态与生产运行态，但不把两者混成同一个状态空间。

### 7.1 资源仓：保存语义历史，不承载运行状态

CognitiveFactory 的资源仓采用类 GitHub 模型：

- **Workspace** 是项目级语义工作区，保存当前草稿、候选原语和验证证据。
- **Branch** 是设计变更的命名分支；分支头通过 `branch:<name>` 指向最近的 Commit。
- **Commit** 是设计态的不可变语义快照，包含候选原语、目标、Revision、Digest、父提交、操作者和时间戳。
- **Diff** 比较两个版本中的语义原语，呈现新增、修改和移除，而不是只比较 JSON 文本。
- **Merge** 使用 Base/Ours/Theirs 三方合并。对同一语义原语的不同修改产生冲突，人工裁决后只更新设计草稿。

Commit 不等于 Release，也不能单独部署。Merge 不会修改已经发布的 Release。

仓库适配器保持最小接口：CognitiveFactory 负责语义内容和发布决策，Gitea 或本地 Git 负责保存历史和返回 Repository SHA。仓库凭据只存在于适配器配置中，控制面只暴露 provider、仓库、分支等非敏感状态。

### 7.2 TBox / ABox 版本策略

版本对象分为两层：

| 层 | 内容 | 版本方式 | 兼容要求 |
|---|---|---|---|
| TBox | 类、关系、约束、Journey 定义、动作契约 | 随语义 Commit 和 Release 固化 | 需要声明 breaking / additive 变化 |
| ABox | 企业对象实例、事实、证据、运行轨迹 | 按数据集或快照版本引用 | 必须记录 dataset revision 和 digest |

TBox Release 的 Digest 固定定义和契约；ABox 不被复制进每个运行包，而是通过数据集标识、版本和摘要绑定。这样既能复现一次运行，又能避免把生产实例误当作设计版本。

### 7.3 Release：从设计快照到交付清单

Release 是唯一可进入运行态的版本对象。发布清单至少包含：

- `release_id`、Workspace、Environment、Revision、Digest；
- 候选原语数量、Owner、Acceptance Criteria；
- Review Revision / Digest 和 Validation Revision；
- Runtime Binding：`release_id`、环境、`pack_id`、`pack_version`；
- Repository Commit / Path；
- Builder Invocation ID，用于追踪构建来源。

发布流程为：

```text
Draft → Commit → Review → Validation → Release Manifest → Runtime Package → Deploy → Delivery Receipt
```

发布清单不可变；部署记录是它的投影，部署、回滚和运行反馈不能反向修改清单。回滚选择既有 Release，不生成“覆盖式修改”的版本。

### 7.4 Delivery Manifest 与运行包

Delivery Manifest 是跨工具交付的唯一入口，建议包含：

```json
{
  "schema_version": "cognitive-factory-delivery/1.0",
  "release_id": "release-…",
  "revision": "…",
  "digest": "sha256:…",
  "environment": "production",
  "runtime_binding": {"pack_id": "…", "pack_version": "…"},
  "tbox": {"revision": "…", "digest": "…"},
  "abox": [{"dataset_id": "…", "revision": "…", "digest": "…"}],
  "capabilities": ["context_query", "journey_step", "evidence_write"],
  "tool_contracts": [],
  "acceptance_criteria": [],
  "repository": {"commit": "…", "path": "…"}
}
```

运行包必须能离线校验 Manifest、Digest、Schema 和能力声明。交付完成后由目标 Harness 回传回执，至少包括 `release_id`、`environment`、`pack_id/version`、接收时间、执行状态、失败原因和目标侧 trace / receipt ID。

### 7.5 Harness 适配边界

Claude Code、Codex、企业 Harness 都是交付物的消费者，不是本体版本的来源。适配器只负责：

1. 读取并校验 Delivery Manifest；
2. 建立受信身份、权限和环境绑定；
3. 将 Runtime Package 的 Journey、上下文查询和工具契约映射到宿主协议；
4. 处理等待、重试、幂等、超时和错误；
5. 回传可验证的执行回执与业务结果。

Harness 不得自行改写 TBox/ABox 定义，不得绕过 Release 直接执行设计草稿，也不得以会话状态替代持久化回执。不同 Harness 可以有不同的会话、工具和通知实现，但必须消费同一份 Manifest，并保留相同的 Release / Digest 追踪关系。

### 7.6 设计态与生产运行态边界

设计态允许创建候选、编辑草稿、Commit、Diff、Merge 和 Review；生产运行态只接受经过 Validation 的 Release 和其 Runtime Package。两态之间唯一的授权边界是 Release Manifest + Runtime Binding。

因此：

- 草稿可以失败、重写和合并；Release 不可变。
- Commit 可以被仓库镜像失败而暂缓交付；不能因此伪造已发布状态。
- Deploy 失败写入部署/交付回执，不污染 Release 内容。
- 回滚切换到已验证的旧 Release，并保留新的回执记录。

### 7.7 代码与界面证据

- `backend/cognitive/factory_commit.go`：Commit 清单、父提交、Digest、Branch head 和仓库镜像。
- `backend/cognitive/factory_merge.go`：三方语义合并、冲突检测，以及 Apply 只更新草稿的边界。
- `backend/cognitive/factory_release.go`：Release Manifest、RuntimeBinding、部署、回滚、Artifact 和交付投影。
- `backend/cognitive/factory_repository_gitea.go`：Gitea Contents API 适配、Repository SHA 和非敏感连接状态。
- `cognitive-app/.../EnterpriseOntologyLibraryView.vue`：资产快照、版本历史、版本比较和来源提交入口。
- `cognitive-app/.../FactoryWorkbenchView.vue`：项目工作台中的草稿、构建、验证和发布前操作。

这套边界使 Repository、Release 和 Harness 可以独立演进：仓库可替换，运行宿主可替换，而语义版本、发布证据和回执链保持稳定。
