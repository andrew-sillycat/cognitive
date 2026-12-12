# Cognitive 工程计划 · 本体管理、服务端全局助手与模型能力治理

2026-12-12 · **已启动 P0**。工程起点 `main@b6849a90`。本计划取代 [12 月 3 日草案](2026-12-03-cognitive-kernel-execution-plan.md)中的宿主选择、实施顺序和双宿主验收要求。

## 当前交付优先级

首个可演示版本围绕[授信尽调小本体](../../ontology/testdata/model_packs/njcb_credit_dd_sample/README.md)、[结构体管理](../../foundry/ontologydesign/README.md)、[场景视图](../../foundry/sceneview/README.md)和[全局助手](../../aip/copilot/README.md)展开。用同一笔押品验证租赁核查和估值复核。视图发布只影响消费字段和顺序，本体草稿另行管理。验证依据见[跨层测试](../../platform/transport/handlers_copilot_scene_test.go)与[视觉方案](../ux/spec/2026-12-12-cognitive-visual-system.md)。

下一步优先把脱敏记录和原文回查接入这两套视图，验证记录权限、核对准确性与缺证处理。随后复用现有工具配置合同履约视图。下文旧「工作」入口的流程、通用网关与 Harness 扩展作为独立待办，不阻塞场景演示。

## 一、已确认的工程边界

**先完成传统本体增删改查，再由 Cognitive 服务端提供跨页面的只读助手。** 两项功能均可独立于 DeepSeek Harness（DSH）部署。DSH 仅作为自主规划、受限工具调度和长任务恢复的可选执行器。DinTal 仅供阅读源码，编译、运行、测试和验收均不需要它的仓库、账号、网关、代理、工作台或部署服务。已有 `dintal.io/*` 模块名和前端包名保留，避免无关改名。Cognitive 的确定性计算和人工办理由 Go 内核独立提供，停用 DSH 后仍可运行。

首阶段入口为[本体管理](../../web/src/fde/views/OntologyDesignView.vue)（`#/cognitive/ontology/design`）。在租户草稿上增删改查实体、属性和关系，保存时核对基线和修订号，重新打开可回读。草稿保存与生效发布分开。

[全局助手](../../web/src/fde/components/GlobalCopilot.vue)常驻平台布局，调用[服务端会话接口](../../aip/copilot/README.md)。个人历史按身份隔离，无需项目或本地工程。无模型时支持本体摘要和操作帮助。已配置模型时复用服务端 [OpenAI 兼容客户端](../../aip/reasoning/chat.go)。选中的草稿由服务端直接读取，草稿内容与该轮问答均不进入模型请求。助手没有修改本体、删除定义、审批或发布权限。

下表为后续治理分工。统一生产模型网关、集中配额、计量及 Pangu 服务身份仍待验证和建设。

| 需要回答的问题 | 负责人 | 维护内容 |
| --- | --- | --- |
| 能连到什么模型，谁可以调用，调用多少次 | Cognitive 服务端与供应商适配器 | 服务身份、连接、密钥轮换、协议适配、上游授权、限流、预算和调用回执 |
| 这个端点能否按指定格式返回结果 | 服务端模型适配器 | 按端点和版本分别记录声明与实测结果，如文本、图像、工具、严格 JSON Schema、向量编码 |
| 哪个版本可以为哪类任务提供候选结果 | Cognitive 平台与内核 | 任务范围、版本和评测证据、发布绑定、数据范围、原件回查、停用 AI 和转人工 |
| 谁能把候选写成正式事实 | 岗位工作台与内核 | 展示差异和证据，服务端验证独立复核人、对象版本及状态，具名采信后才走对象写入 |

后续拟由平台管理模型版本、任务能力、发布绑定和评测证据。`DSH → Pangu 适配器 → CANNBOT` 仅作为可选 Agent 扩展的候选验证路径，不影响普通服务端模型调用。

### 首批进度

| 状态 | 工作与证据 |
| --- | --- |
| 已通过离线测试 | [个人会话与身份隔离](../../platform/transport/handlers_copilot_test.go)覆盖 SQLite 回读、跨租户隔离、歧义引用拒绝和草稿保护。[模型调用测试](../../aip/copilot/service_test.go)覆盖多轮上下文和并发回复 |
| 已通过离线测试 | [静态检查](../../ontology/modelcheck/checks.go)按版本 ID 校验模型引用。[加载测试](../../ontology/loader/yaml_loader_test.go)覆盖有效 ID、空引用、悬空引用、别名与重复 ID。已声明的别名不能代替版本 ID |
| 已通过离线测试 | [Go 试跑](../../aip/logic/dryrun.go)显式处理 `resolution.kind=model`。引用缺失、版本未知或没有指定版本的执行器时转人工，拒绝静默改用默认 Chat |
| 可选扩展离线测试通过 | [DSH 调用模块](../../tools/deepseek-harness/reasoning.mts)使用原生 `LlmRuntime`、目录、单次调用和 `BlockAssembler`。[测试](../../tools/deepseek-harness/reasoning.test.mts)加载真实运行时和内存供应商，覆盖绑定、选模、取消、异常和 JSON 对象输出 |
| 后续治理 | 接通可信绑定来源，另行验证可选的 Go 与 DSH 委派协议。上线前校验实际部署版本、任务输出结构与原文锚点。手工传入测试绑定只适用于离线验证 |
| 同期推进 | 下文 P0 的作业台阻断问题、财税规则、探测状态分类和分支基线仍待整改。首批模型调用测试不代表这些项目已验收 |

### 对照 Palantir

- [注册外部 REST 模型](https://www.palantir.com/docs/foundry/aip/rest-api-backed-models)时，连接和认证由 Data Connection 管，管理员按端点声明能力、设置数据策略、限额和使用范围。[注册模型的使用权限](https://www.palantir.com/docs/foundry/aip/bring-your-own-model)可以与底层连接权限分开。
- [兼容供应商协议的代理](https://www.palantir.com/docs/foundry/aip/llm-provider-compatible-apis)负责受控转发与计量。有特别的脱敏或多供应商路由需求时，客户可以[用 Compute Module 实现代理](https://www.palantir.com/docs/foundry/aip/build-a-proxy-or-federation-layer)。
- [AIP Evals](https://www.palantir.com/docs/foundry/aip-evals/overview)比较任务实现和版本，涉及[本体修改的用例在模拟环境执行](https://www.palantir.com/docs/foundry/aip-evals/ontology-edits)。Cognitive 应测字段、出处和拟写入后果。完整来源与适用限制见[调研笔记](../../../insight/reports/2026-12-12-Palantir-LLM接入与能力治理.md)。

## 二、工程复审

### 1. Pangu 与可选 DSH 扩展

本地 `Backup/Pangu/opencode-pangu-provider.js` 第 18–50、90–143、166–198、245–257 行是 OpenCode 的供应商插件。`pangu` 是接入名称，CANNBOT 提供兼容接口。`pangu/glm-5.4` 表示经此通道请求 `glm-5.4`，实际部署和版本要看服务端回执。目录还含 DeepSeek、Qwen 等选项，`auto` 委托上游选模。DeepSeek 模型与 DeepSeek Harness 宿主是两个独立选项。

- 插件以 CLI 设备身份换取令牌，请求携带两种认证信息。先向服务提供方核实无人值守服务身份、授权范围、数据处理与留存、版本标识、配额和计费。未确认时只用合成样本做隔离验证。禁止复用个人登录缓存、复制设备身份或在浏览器保存上游密钥。
- 按当前授权主体拉取模型清单。插件的离线清单、共用的能力标志和零价格占位值均不能证明当前授权、结构化输出能力或实际收费。按租户、连接及凭据版本隔离缓存，换凭据后旧令牌、旧清单一起失效，刷新失败时不沿用旧授权。
- DSH 源码基线 `841f76d3c5`，版本 `0.2.3-alpha.3`。`packages/llm/llm/src/index.ts` 中的 `registerAdapter` 注册路由，`listModels` 只返回目录，`prepareCall` 锁定一次调用的适配器。绑定校验应在访问目录前完成，调用前还要核对当前目录。路由名不充当上游部署证明。
- CANNBOT 需要异步认证和独立目录刷新。`llm-pi-ai/request-headers` 在 `packages/llm/llm-pi-ai/src/index.ts` 中是同步钩子，且不覆盖目录发现。拟在 DSH 扩展中实现 `LlmAdapter` 的发现、授权和请求生命周期，使用宿主凭据引用。未取得服务授权时只支持离线验证。
- 委派给 DSH 时，由它负责该 Agent 的目标、工具调用与执行记录。Cognitive 提供受限 HTTP/MCP 能力，按案重新鉴权。先接只读元模型和确定性计算，再开放带原件的候选提案。当前 `harvest_ask` 和 `hybrid` 仍可能调用旧 Chat，首批工具清单排除这两条路径。实名采信、豁免、封签和发布操作不注册为 Agent 工具。

复验命令为 `make test-dsh DSH_ROOT=/path/to/deepseek-harness`，详见[测试环境与限制](../../tools/deepseek-harness/README.md)。在相同宿主上分别切换模型版本和发布版本，单独测量模型质量与确定性结论。

### 2. 主线起点的实际行为（整改前）

| 范围 | 已核对的实现 | 下一步 |
| --- | --- | --- |
| 模型登记 | [元模型](../../ontology/schema/meta_models.go#L431)已有 `ModelVersionDef`、`ModelCapabilityProfileDef`、`EvaluationEvidenceDef`，[PostgreSQL 初始化](../../ontology/store/postgres/bootstrap.go#L185)会写入版本与证据。[检查器](../../ontology/modelcheck/checks.go#L58)对空 `model_ref` 发出告警 | 复用现有类型。补引用解析、证据门禁和发布验证，覆盖实际模型包安装路径 |
| 运行时与目录 | [启动入口](../../cmd/cognitive/main.go#L268)从启动配置构建客户端。[平台目录](../../platform/modelcatalog/service.go#L154)用预置数据和主备绑定，[接口](../../platform/transport/handlers_ai_foundation.go)只读和探测 | 目录展示服务端授权快照与有效绑定，调用时以同一份发布决议校验，移除生产种子和固定统计 |
| 模型调用 | [通用 Chat](../../aip/reasoning/chat.go)、[L3 意图识别](../../internal/demo/provider/llm.go)、[L2 向量编码](../../internal/demo/provider/embedding.go)、[独立探测](../../platform/modelcatalog/service.go#L429)各自构造 HTTP 请求 | 四条路径都要走受控通道。生成与向量保留各自的类型契约，探测走独立管理权限。移除硬编码代理 |
| 事理与证据 | [试跑分派](../../aip/logic/dryrun.go#L146)将 `model` 交给通用 Chat，`hybrid` 也可回退。[结果解析](../../aip/logic/dryrun.go#L417)使用文本判断、固定置信度并在 trace 留下完整提示和原始响应 | 明确指定版本必须匹配。输出按任务契约和原件核验，通用观测仅留摘要与受控引用 |
| 间接调用 | [意图路由](../../aip/intent/router.go)、[语义索引](../../aip/intent/semantic_index.go)、[FDE Builder](../../fde/factory/builder.go)、[文档抽取](../../foundry/pipeline/ingest_document_runtime.go)有各自的缓存、重试或调用条件，MCP 与问答也可间接触发 | 附带调用身份和取消信号。先授权再查缓存，覆盖启动建索引。拒绝或熔断后停止后续回退，重试预算只计算一次 |
| 产品界面 | [工厂设置](../../web/src/fde/views/FactorySettingsView.vue#L25)的“已绑定”指向本体包。[设计页](../../web/src/fde/views/OntologyAiDesignView.vue#L300)保存本地选择。[智能底座](../../web/src/fde/views/AiFoundationView.vue)与[类型](../../web/src/fde/types.ts#L1881)使用的字段与后端有差异，如 `total_models/model_total` 和 `scene/scenario` | 修正入口与接口契约，清楚区分演示、已发布绑定、实际执行。目录同步失败、未知用量应如实显示 |

**整改前离线复现**　在 `b6849a90` 用 Go 测试覆盖文件注入内存 Chat 和 HTTP Transport，未发出模型网络请求。下表保留整改前结果，当前进度见第一节。

| 输入 | 基线观察 | 回归目标 |
| --- | --- | --- |
| `resolution.kind=model`，`model_ref=never-registered`，模拟 Chat 返回“命中” | 调用了默认 Chat，返回 `reasoning / matched / 0.8` | 发布拒绝悬空引用，运行时转人工，模型调用次数为零 |
| 探测无地址，或响应为 401、403、429、500 | 前四项一律 `online`，仅 500 为 `offline` | 分开显示未探测、认证失败、无权限、限流、服务异常。连通性不能直接授予任务资格 |
| 刚初始化目录，尚无业务调用 | 5 个模型、8 条绑定，汇总 `13,500` 次，追踪 `12,438` 次 | 统计来自同一批调用事件并标明时间窗口。没有接入计量时显示未知 |

### 3. 合并前先对齐基线

- [P4 原则](../principles/principles.md#L129)将平台模型调用与可选 Agent 执行分开。内核只依赖语义接口和业务数据，DSH 的 SDK 和会话循环留在扩展内。
- `docs/specs/cognitive-kernel/` 的规格在分支 `claude/cognitive-kernel-sdd-baseline-06f775` 有基线 `4932edc2`，该分支另有 `09e769c7` 的 T01 工作。它们尚未并入本次核对的主线。以 `54cbbe3b` 为共同祖先，对照主线 PostgreSQL、核验协调器与前端改动，先核对表、迁移、签名与现有封签兼容性，明确唯一集成分支。12 月 3 日的 SQLite 默认启动假设需要随之复审。
- 下文 T 编号引用该分支 `04-tasks.md`。沿用语义门禁、原件核验、回放及签发要求。其涉及其他宿主和外置工作台的部分按本计划收敛。协议由本仓维护，在 Go、DSH 扩展与本仓工作台消费同一组测试样本。T12 治理台与岗位应用保留职责区分。

## 三、后续模型治理与受控业务调用

按[知识飞轮 C8、C9](../principles/principle-knowledge-learning-flywheel.md#L198)，一个版本可以在多个任务上有不同结论。“识别年度营业收入”通过评测，不能据此授权其裁定风险、认定担保人或批准授信。业务能力视图由规则、模型画像、人工步骤和实际证据汇总，首期无需再建一份人工维护的能力台账。

| 阶段 | 建议的最小契约与判定 |
| --- | --- |
| 登记 | 服务端提供无密钥的连接引用、端点、模型标识、版本和授权快照。平台目录区分供应商声明、合成探测结果和任务验证。只把版本信息与证据引用登记到本体 |
| 评测 | 以 `模型版本 × 任务 × 实体属性 × 场景` 建立 `ModelCapabilityProfileDef`，初始 `candidate`。记录样本集版本、提示与输出契约摘要、指标、失败用例和报告引用。按 C8 审核证据后才成为 `verified` |
| 发布 | 扩展现有 `AICapabilityBinding`。每个发布版本关联任务、获准画像、模型部署引用、数据范围和策略版本。`LogicDef.model_ref` 仍引用具体 `ModelVersionDef`，与绑定冲突就拒绝发布。对高风险任务禁用 `auto`、无法追溯的浮动别名和隐式备选 |
| 调用前 | 按身份、租户、项目、岗位、案卷、材料授权与有效期裁剪输入，再检查发布绑定、服务端实时授权、预算和熔断状态。未获授权时零外呼。平台指定允许范围，所有执行器只能在范围内执行。缓存键覆盖业务范围、策略、模型与发布版本 |
| 调用中 | `ReasoningSPI` 传任务、批准的模型引用、最小上下文、输出契约、超时与跟踪号。向量索引另走可取消的编码接口。保留现有调用方的小接口，逐个替换实现。授权失败、停用、版本不符时禁止改走聊天兜底 |
| 返回与审计 | 核对实际部署、版本、结构和原件。记录请求与实际模型、绑定、策略、发布版本、运行 ID、耗时、用量、错误分类和证据引用。通用日志不写原文或密钥，需复核的输入输出留在受控案卷。实际版本不明或不符时隔离结果，撤销该绑定的可用状态并重新验证 |
| 变更与回退 | 模型、部署映射、提示、输出契约或数据范围有变动时重测受影响任务，旧报告按原版本保留。回退只能激活仍获授权且已评测的版本。没有合格版本时返回 `needs_human_review`，禁止自动采信或写入 |

### 后续候选提取验收场景

用[对公授信尽调样例包](../../ontology/testdata/model_packs/corporate_credit_dd/ontology.yaml#L267)的 M09 与 M20 开始，初期只给模型 M09 的获准片段，M20 使用人工核实的测试值。

1. 在合成 M09 上要求返回主体、财年、金额、币种、单位及出处。内核按[原件五锚点](../../ontology/operational/types.go#L185)回查原件 ID、页或表、区域或单元格、原文、内容哈希，再验证数值、单位换算和财年。原文不可回查时交人工补证，模型和客户端都不能自行证明 `readback_matched`。
2. 工作台显示候选值、目标 `FinancialSnapshot` 实例、原文位置、旧值、新值和实际模型。经独立复核人具名采信后，按唯一字段映射提供 `audited_revenue_cny`，避免 `operating_revenue` 与数值字段出现两个来源。模型无权采信、豁免、发布或封签。
3. `L_REVENUE_TAX_CROSSCHECK` 只用已核实的同主体、同年、同单位数据。收入 100、应税销售额 95 和 90 时通过，80 和 120 时触发差异复核，收入为零或缺值时要求补证。停用模型后，以相同已核数据重算应完全一致。
4. 在同一批样本上比较模型。先记录金额及单位正确率、原文定位准确率、应转人工样本召回率、人工改稿率、延迟和单案用量。业务负责人在评测前确定质量门槛，未定义门槛的画像保留候选状态。错引原件被采信、越权外发或未经复核正式写入，出现任一例即阻断发布。

## 四、下一轮按什么顺序做

| 顺序与负责方 | 交付 | 必须能复验的结果 |
| --- | --- | --- |
| **P0 首阶段 · 本体管理** | [草稿服务](../../foundry/ontologydesign/service.go)与实体、属性、关系编辑器 | 不配置模型也能保存与回读，过期版本和有依赖的删除被拒绝，生效快照不变 |
| **P0 首阶段 · 全局助手** | [个人会话](../../platform/transport/handlers_copilot.go)、跨页侧栏与按需引用当前定义 | 不安装 DSH 可提问和恢复历史。跨租户、组织和用户隔离，引用草稿不调用模型 |
| **P0 后续 · 核验后端与工作台** | [协调器](../../ontology/operational/coordinator.go)回查原件，换件清空旧锚点和确认。事务内阻止复核人发起待自己审的提案、指派已有提案发起人为复核人，提供留痕撤回或转办 | 旧引文换新哈希无法采信。与复核人身份冲突的提案不能进入死锁，存量待审单能恢复且不能自审 |
| **P0 同步 · UX 与规则** | [作业台](../../web/src/fde/views/OperationalVerificationView.vue)绑定席位、案卷、请求版本，展示实际目标 ID。修正财税规则的 `condition` 与表达式执行路径。开发探测改只读，生产移除播种和探测代码 | A 写入迟返回不覆盖 B，403 后不残留卷宗，弹窗与目标一致。上述阈值用例能运行，停用 AI 仍可人工办理。构建产物无开发动作 |
| **P0 后续 · 模型治理** | 修复默认 Chat 代调。继续对齐分支、探测分类、绑定授权和服务身份条件 | 已测指定路由与取消。继续验证跨租户、撤权、无授权零外呼和 401/403/429 正确分类 |
| **P1 · 内核与模型治理** | T03/T04 校验版本引用、表达式与原件。T06 后接 T07/T08 的 `ReasoningSPI`、门禁与权限，覆盖四条出口及所有间接调用。获准后用合成样本试跑 M09，单独评估 CANNBOT 接入 | 1 秒内停止新调用，取消在途请求并丢弃迟到结果。跨租户缓存隔离，禁用后建索引、Chat、探测不能绕过。伪页码、指令注入、错版本、非结构化输出均不能产生正式事实 |
| **P2 · 评测、协议与界面** | T09/T10 固定快照回放，生成 Go/TS 共享契约。T11/T12 复用尽调卷与治理台。对照新旧绑定的输出差异、用量和影响范围，保留人工发布和回退回执 | 按原计划用 20 套获准脱敏卷比较版本，目标 10 分钟内出报告。任何模拟修改不落真实图谱。页面能从任务追溯到实际版本和报告 |
| **P3 · 可选 DSH 回放与 CI** | T13 在同一宿主以相同发布包、授权、输入和已录制候选回放。升级 DSH、变更模型或变更规则时分别对照基线，在线模型质量另测 | 确定性结果、拒绝原因和验签结论一致。脱离其他宿主和个人凭据也能运行 CI，无模型时人工流程可用 |

### 页面整改范围

- **管理员**在现有“智能底座”查看服务端授权、端点实测、限流和真实用量，管理模型连接。工厂设置分开“本体运行包”和“模型服务”。后续治理台接管发布、回放、停用和审计，不重复建设密钥管理。
- **FDE**选择任务、输入范围、输出结构及获准画像，查看评测报告和换模型影响。草稿、本地模拟与已生效发布分开展示。
- **经办与复核人员**在核验作业台看“本案可用性、候选结果、原文和人工处置”，模型详情可展开。先修身份与案卷错位，再做日夜主题、材料复用选择、豁免率刷新、状态提示和接口透视。样例标明当前六项材料，连续 52 项目录需另行核定。

**当前限制**　全局助手已用模拟模型和 SQLite 验证。Go 试跑与可选 DSH 调用模块已分别验证，两端尚未通过正式协议联通。Pangu 生产服务身份、实际授权、严格结构化输出、真实版本、用量和样本质量均待验证。没有发送真实案卷，也没有调用上游模型。
