# CognitiveFactory 能力补齐审计

本清单把平台能力和当前工程实现逐项对照。状态含义：

- **已具备**：有服务、接口、页面或测试证据；
- **部分具备**：主链路存在，但仍有明显运行边界；
- **待补齐**：当前只有设计或占位，尚未形成可验收闭环。

## 能力状态

| 编号 | 能力 | 当前状态 | 当前证据 | 下一步验收 |
|---|---|---|---|---|
| C1 | 业务目标与项目上下文 | 已具备 | 项目、目标、Journey、构建任务和项目页签；草稿保存负责人和验收标准，production 发布由服务端强制校验 | 继续把目标/验收结果与运行反馈、交付产物关联 |
| C2 | 来源与数据接入 | 部分具备 | 数据集目录、CSV/JSON 导入、项目数据集版本引用、源字段映射、Workspace 证据锚点持久化；文本材料可通过 `/evidence/extract` 按非空行自动生成 `line:n` 锚点；`/evidence/parse` 已把基础 PDF/PPTX/XLSX 解析块投影为页码/幻灯片/工作表行证据；本地解析器对无文本 PDF 会渲染带页码的 OCR 图像块，Go 证据服务只在标记 `_ocr_required` 时调用 OCR 并保持来源摘要；AI 构建会按用户选中的材料过滤证据上下文，并可读取项目绑定的不可变数据集 revision/digest 和有界样例 | 在部署环境安装中文 OCR 语言包/生产 OCR Provider，并继续补齐复杂表格结构和版面级定位；把解析器产出的证据片段接入批量语义抽取 |
| C3 | AI 语义构建 | 部分具备 | `SemanticBuilder`、候选生成、来源约束、人工接受/拒绝、自动读取项目证据、已知 `evidence_refs` 校验；当前服务已用真实 Chat 模型实测生成 Object、Action、Journey 候选并回指 PPT/PDF/文本锚点；调用失败最多重试一次，候选数量有上限；工作区默认按小时限制模型调用数和并发数，失败调用也写入脱敏审计并消耗额度；构建阶段会对关系、Action、Journey 的引用生成待确认警告，验证/发布阶段执行端点闭包校验；构建页支持按证据锚点勾选上下文；绑定数据集时服务端校验 ID、revision、digest，只把最多 20 行/16 KiB 的样例送入模型，并把绑定摘要写入调用审计 | 继续接入租户/模型级集中配额和更细的字段/类型约束；候选仍必须经过人工接受和验证 |
| C4 | 企业语义管理 | 已具备 | 企业语义浏览、对象/关系/规则/Journey 统一定义库、语义地图 | 正式企业本体和项目子图的合并、冲突处理继续加强 |
| C5 | 项目语义子图 | 已具备 | 项目语义投影、候选变更、语义 Diff、提交草稿；验证/发布会把关系和 Journey/Action 引用闭包到项目候选或当前企业快照，阻止悬空语义进入 Release | 支持从企业语义引用已有定义并显示影响范围 |
| C6 | Agent 与 Action 装配 | 部分具备 | Action 候选、Agent Profile、Journey/Action 白名单、对象类型范围、模型与风险上限、ResourceBinding 接缝；运行时可读取已验签 Principal 的 Action/Object scope 做二次执行授权 | 将 Keycloak scope claim 与企业实例授权目录正式配置并完成多租户策略演练 |
| C7 | 验证与推演 | 部分具备 | 结构校验、来源校验、规则案例、模拟、What-if；评测即使由人工案例提供，也会验证声明的数据集 revision/digest；`shadow-runs` 对两个 Release 做只读双跑并记录 Journey/Action 差异；新增 `shadow-runs/batch`，可用最多 100 个外部样本批量双跑并保存每个样本的子运行和差异汇总；批量结果可按差异比例/数量阈值评估，超阈值自动回灌为反馈候选 | 将批量接口接入真实输入流，增加采样率和持续调度 |
| C8 | 版本协作与发布 | 部分具备 | Commit、语义 Diff、评审、Release、部署、HTML 产物；可选 Gitea Contents API 已能写入固定 Release manifest 并返回 commit SHA；`rollback` 可把环境重新绑定到历史不可变 Release 并记录前后版本 | 补齐远端分支/评审同步和跨环境回滚演练 |
| C9 | 运行与交付 | 部分具备 | 固定 Release 运行、Journey 事件、Action 提案、人工批准/拒绝、ResourceBinding 执行接缝、带运行级幂等键的执行回执；可选重试/超时包装器会把尝试次数写入回执；新增 allowlist 约束的 HTTP ResourceBinding，可由宿主把 Action 显式绑定到 BPM/CRM HTTP 接口并读取外部引用；报告 | 在宿主装配真实 BPM/CRM/MCP 绑定配置、认证 Transport 和跨系统幂等存储 |
| C10 | 证据与全链路追溯 | 部分具备 | Workspace 来源证据锚点、数据版本、运行证据、Action/Execution 回执已投影为 `action_decision` / `action_execution` Evidence、HTML 回放；AI 构建会保存不含原文的 `semantic_builder_invocation` 审计摘要，Release 会钉住该调用 ID，运行时再投影为 `model_invocation` Evidence；HTML/PPT 产物登记时生成 `output_artifact` Evidence | 将规则命中、工具调用和输出段落继续统一关联到 Evidence |
| C11 | 反馈与持续进化 | 已具备 | 运行反馈、BuildTask、回到项目空间 | 增加 badcase 分类、资产复用率、交付周期和过期资产统计 |
| C12 | 平台治理与安全 | 部分具备 | 角色/权限页面、模型和 Gitea 配置、Agent 风险上限、Agent 对象类型范围、已验证身份写入配置/证据/运行审计、人工审批边界；Factory 根工作区、来源、认知存储和关键运行路由已按已验证 Principal 强制区分 `factory:read`、`factory:write`、`factory:validate`、`factory:run`、`factory:publish`、`factory:action:approve` 和 `factory:action:execute`；运行实例钉住 `tenant_id/org_id`，执行时由 `FactoryPrincipalActionAuthorizer` 校验 Principal 的 Action/Object scopes | 将 Keycloak 对象实例授权目录和委托审计事件接入正式权限服务 |

## 本轮已补齐

### 文档材料到证据锚点

本地解析 Provider 已形成稳定命令契约：

- PDF：保留页码和块号；无可提取文字时明确失败，等待 OCR；
- PPTX：保留幻灯片号、段落块号；
- XLSX：保留工作表号、行号，并把行内容作为证据摘录；
- Go 适配器测试验证 Provider 输出会重新绑定不可变 `source_path` 和 `document_digest`，Provider 不能伪造来源。

Factory 新增 `POST /api/workspace/{workspace_id}/evidence/parse`。它接收有大小上限的文件内容，调用同一解析器，把非空解析块写成 `page:...#slide:...#row:...#block:...` 证据锚点；前端“材料与证据”区可以直接选择 PDF、PPTX 或 XLSX 解析。无文本 PDF 会进入 `doc-providers/paddleocr/run` 的 OCR 接缝；当前仓库内 Provider 使用 Tesseract 开发回退，并在缺少 `chi_sim` 等语言数据时失败关闭，生产可替换为 PaddleOCR 命令。

构建页的证据列表支持逐条勾选；不勾选时使用已选材料下的全部锚点，勾选后只把这些不可变证据 ID 发送给语义构建器，避免同一材料中无关段落进入模型上下文。

### 生产发布责任门禁

草稿现在可以记录 `owner` 与 `acceptance_criteria`。发布到 `qa` 或 `staging` 允许先迭代；发布到 `production` 时服务端强制要求两者非空，并把它们写入不可变 Release manifest。前端发布卡提供环境选择、责任人和逐行验收标准输入，避免只在 UI 做软提示。

### Release 影子双跑与回滚

`POST /api/workspace/{workspace_id}/shadow-runs` 对两个已发布 Release 使用同一输入做只读运行，记录各自的运行 ID、Release digest，以及 Journey 状态、阶段和 Action Guard/状态差异；不会批准或执行外部 Action。`POST /api/workspace/{workspace_id}/rollback` 只重新绑定环境到历史 Release，不修改任何 manifest，并保存前后 Release ID。

验证中心还支持 `POST /api/workspace/{workspace_id}/shadow-runs/batch`：对同一批输入逐条执行基线/候选只读双跑，最多 100 条、总输入不超过 512 KiB，记录 `shadow_batch_manifest`、每条样本的 `shadow_run_id` 和变化样本数。批量入口仍不批准或执行 Action，后续可由事件采样器或外部 Harness 调用。

批量结果支持 `POST /api/workspace/{workspace_id}/shadow-runs/batch/{batch_id}/assess`：默认以 5% 差异比例作为质量阈值，也可声明最大差异样本数。通过则只保存评估记录；超阈值则创建 `shadow_regression` 反馈和 BuildTask，绑定候选 Release，后续仍回到项目空间、验证和人工发布流程。重复评估同一批次返回原评估记录，不重复创建反馈。

### 运行回执进入证据链

人工 Action 决策和 ResourceBinding 执行回执现在同时追加到运行 `Evidence`：

```text
ActionProposal
  → action_decision Evidence
  → ResourceBinding
  → action_execution Evidence
```

这样 HTML 回放、运行详情和后续反馈可以用同一个 Evidence 引用回到具体批准或执行结果。

### AI 构建调用可审计

每次真实模型生成候选后，Factory 会保存一个 `audit/semantic_builder_invocation` 摘要，包含目标摘要、材料引用、证据 ID、候选数量、告警和时间，不保存完整 Prompt 或原文。接口响应同时返回 `invocation_id`，构建页会显示该 ID，便于从工作区认知接口回查。

模型调用还受 `FactorySemanticBuilderPolicy` 约束：默认每个工作区每小时最多 60 次、同时最多 2 次；失败的模型调用同样写入不含原文的脱敏摘要并消耗窗口额度。达到并发或窗口上限时，在模型调用前拒绝请求，避免重试和大材料输入造成不可控成本。集中式租户/模型配额仍应在网关层继续接入。

### 版本化数据集进入语义构建

构建请求可同时携带 `dataset_id`、`dataset_revision` 和 `dataset_digest`。服务端从数据中心读取
对应数据集，要求 revision 精确匹配，并在 digest 提供时再次校验；未绑定不可变 revision 的数据集
会在模型调用前失败。模型上下文只包含字段名和最多 20 行、16 KiB 的有界样例，并明确标记为
不可信数据输入，不能把样例值直接生成永久事实。数据集会以
`dataset:<id>@<revision>` 作为合法来源引用，调用审计只保存 ID、revision、digest，不保存完整数据。
这样“材料用于解释语义、数据集用于观察样例”仍然分离，且构建结果可以按同一版本重放。

### 候选语义引用闭包

AI 候选不能只通过 JSON 语法检查。Factory 现在构建一份候选引用闭包：关系的
`source_ref`/`target_ref`、Action 的对象目标，以及 Journey 的对象、Action、Event、Logic
和 Policy 引用，必须解析到同一草稿中的候选，或当前企业本体快照中的已知定义。构建阶段把
未解析引用作为可见告警交给业务人员修正；验证和发布阶段将其作为失败门禁，并把具体字段和
引用值写入检查结果，避免“看起来完整”的悬空定义进入运行时。

验证与设计态推演之前只能展示 Action 提案。本轮增加：

```text
ActionProposal
  → 人工批准 / 拒绝
  → ActionReceipt（approval_recorded / rejection_recorded）
  → runtime event
  → HTML 回放更新
```

接口：

```text
POST /api/workspace/{workspace_id}/runs/{run_id}/actions/{action_id}
```

批准只记录人工许可，不代表外部系统已经写入；真正执行仍必须经过 ResourceBinding 执行器并生成独立的执行回执。

### Agent 运行控制面

新增 `FactoryAgentProfile`，保存于 Workspace 的 `agent` 控制面，不进入企业本体 TBox。一个配置包含：

- 绑定的 Journey 引用；
- Action 白名单；
- 风险上限；
- 模型标识、启用状态和配置修订号。

运行请求可带 `agent_id`。运行时会要求 Agent 为 `active`，将 `agent_id` 与 `agent_revision` 写入运行记录，并把不在白名单的 Action 标记为 `blocked_by_agent_profile`。因此 Agent 的边界由可审计配置控制，不依赖 Prompt 自觉。

Agent Profile 还可以声明 `object_scopes`。Action 候选携带 `payload.target_object_ref` 时，运行时会把不在范围内的提案标记为 `blocked_by_object_scope`；真正执行前还会重新读取当前 Profile，防止批准后权限收窄被绕过。范围为空保持兼容的宽松行为。当前粒度是对象类型或命名空间，实例级范围仍由宿主 Keycloak/ABAC 适配器提供。

接口：`GET/POST /api/workspace/{workspace_id}/agents`、`GET/PUT /api/workspace/{workspace_id}/agents/{agent_id}`，运行接口通过 `agent_id` 选择配置。

### ResourceBinding 执行接缝

`FactoryResourceBindingExecutor` 是唯一允许产生外部副作用的宿主扩展点。批准后的提案必须通过 `ExecuteApprovedAction`，成功或失败都会追加独立的 `execution_receipt` 和运行事件；未装配绑定器时返回 `501`，不会把批准伪装成执行成功。

平台同时提供 `FactoryHTTPResourceBindingExecutor`：Action 只能命中宿主声明的 URL、HTTP 方法和状态码白名单，模型不能通过 payload 改写目标地址；认证头由宿主注入，幂等键默认写入 `Idempotency-Key`，响应中的 `X-External-Ref`、`Location` 或 JSON `external_ref/id` 会进入执行回执。它是通用 HTTP 适配层，MCP 或有特殊协议的系统仍应使用专用绑定器。

### Factory 权限边界

当请求上下文带有经过 OIDC 验签的 `authn.Principal` 时，Factory 不再接受请求体里的角色或操作者字段作为授权依据。项目构建、证据和 Agent 配置写入需要 `factory:write`；验证需要 `factory:validate`；固定 Release 运行需要 `factory:run`；发布和部署需要 `factory:publish`；Action 的人工批准和外部执行分别需要 `factory:action:approve` 与 `factory:action:execute`。读取使用 `factory:read`。`ROLE_ADMIN`、`ROLE_COGNITIVE_ADMIN` 和 `factory:*` 可作为显式管理员通配。旧的 `X-User-Id` trusted-header 模式仍只用于本地开发，不被当作 Keycloak 授权凭证。

运行实例在 OIDC 请求中同时钉住 `tenant_id` 和 `org_id`。真正执行 Action 时，`FactoryPrincipalActionAuthorizer` 重新读取已验签 Principal，并要求租户/组织一致，再检查 Keycloak 可映射的 `action_scopes` 与 `object_scopes` claim。未验签的本地 trusted-header 请求保持开发兼容；一旦存在 Principal，缺少运行边界或 scope 不匹配会失败关闭。

## 后续实现顺序

### P0：让首个垂直切片真正可用

1. 在部署环境安装 `chi_sim` 等中文 OCR 语言包或替换生产 OCR Provider，继续完善复杂表格和版面级材料定位；
2. 将解析产生的证据片段继续接入批量语义抽取（`/evidence/parse` 已完成单文件投影，构建页已有材料/锚点选择器）；
3. 将 Agent Profile 的白名单和对象类型范围继续绑定到真实 ResourceBinding、Keycloak 对象实例权限（路由级 Factory 权限已完成）；
4. 在宿主配置 HTTP/BPM/CRM/MCP ResourceBinding，演练受控 Action 执行器和失败回执；
5. 将批量影子入口接入事件采样和持续调度。

### P1：让平台能够规模化复用

1. Gitea 远端分支和评审同步；
2. 影子运行的双版本差异记录和跨系统回放；
3. badcase、复用率、周期压缩率和资产过期率；
4. 多租户范围权限和 Agent 委托审计；
5. PPT 报告渲染器接入 artifacts。

## 明确不补成独立模块的内容

以下内容继续作为项目配置或交付记录，不新增一级目录，也不进入企业本体原语：

- FDE 小队、RACI、会议节奏；
- SOP、培训和移交清单；
- RAG 索引本身；
- MCP 工具本身；
- 报告模板的渲染实现；
- 行业外部资料的原文内容。
