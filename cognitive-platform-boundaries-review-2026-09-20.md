# Cognitive 工程职责调整建议

日期：2026-09-20。状态：基于本地代码的架构评审建议，尚未迁移代码、改目录或修改启动配置。

## 结论

采用 Ontology（业务语义和事实底座）、AIP（构建与验证）、ADP（持续执行）的能力划分；保留 cognitive-app 作为统一前端。产品模块、源码仓库和部署进程不必一一对应。

这里沿用会话中的 ADP 含义：后台定期事务、事件唤醒、持续任务执行。若 ADP 指应用开发平台，则需要另行统一名称，不能把两种职责混用。

## 现状与目标对照

| 当前工程 | 代码中观察到的职责 | 建议定位 |
|---|---|---|
| cognitive-ontology | schema、loader、registry、validation、oag、projection、provenance、store；runtime 为本体快照热加载 | 保留名称；对象类型、属性关系、业务规则契约、实例事实、来源与查询能力 |
| cognitive-backend | cognitive-server 装配 HTTP API、意图路由、规则执行、SOP 发现、技能、采集流水线、作业与定时调度 | 可逐步以 cognitive-aip 为服务端产品名称；内部区分构建与 ADP 运行模块，不能宣称现有后端已是完整 Journey 生成器 |
| cognitive-app | Vue Web 前端；对象、本体、知识、规则、AI 工作台、采集调度等页面 | 保留统一前端；按“业务底座 / 构建应用 / 运行管理”组织入口 |
| CognitiveFactory | Python Context Engine、Journey 模型、评测/发布、DeepSeek Harness 参考适配、HTML 原型 | 作为 AIP/运行能力的已有实现与验证来源，逐项选择复用，不再另起重复的生成或执行引擎 |

建议初期形态：两个 Go module（ontology + 后台）、一个统一 Web 前端；后台内部有构建和运行边界。无需因为产品名称不同就立即拆多个服务。

## 职责归属

### Ontology：业务对象及其可信事实

- 定义客户、事项、订单、合同等对象类型及属性、关联、业务状态语义。
- 管理实例身份、事实、来源、数据校验、查询和存储适配。
- 管理 Logic 的声明、版本和可确定校验的对象不变量。
- 保持框架无关，不依赖 Journey 构建器或模型厂商。
- 目前主要是 Go 库。已有 OAG 不代表已有独立的完整 HTTP 对象服务；对外 API 当前主要在后台装配。初期保持这个方式。

Logic 要区分定义和执行。schema/meta_models.go 已有 LogicDef；cognitive-backend/cognitive/logic_engine.go 与 logic_dryrun.go 实现规则运行，并包含 reasoning/hybrid。不能把含 LLM 调用和业务编排的全部 Logic 直接搬到底座。可复用、无模型依赖的确定性求值再按实际需要下沉。

### AIP：把材料变成可审查、可发布的应用定义

- 读取企业已有对象模型、工具能力和政策。
- 从 SOP、讨论稿、转写等材料发现候选 Journey、条件化上下文和业务规则。
- 模型缺口以变更提案提出，经确认后进入 Ontology；不直接猜字段、创建事实。
- 澄清业务歧义，展示来源和业务 Diff，运行案例评测，发布固定版本。
- 运行反馈可生成改进提案；不得绕过重新验证和审查。

sopdiscovery 已实现带来源证据的 Procedure 候选发现，确认后仍为草稿。它是可复用起点，不等于已经实现完整 Journey 生命周期、Context Blocks 和部署闭环。

### ADP：让已发布应用持续履责

- 接收业务事件、到期唤醒和人工恢复请求。
- 定位客户及具体事项，恢复对应执行记录。
- 调用 Context Engine 形成当前上下文，接入 Harness 产生下一步提案。
- 经 Action Guard 和执行网关校验后调用工具，保存回执与进展。
- 负责等待、重试、取消、人工接管、超时处理及运行审计。

Context Engine 是被运行模块调用的能力；AIP 沙箱也可使用相同版本做评测，不建设两套不同的上下文逻辑。Action Guard 是运行执行边界，硬约束需在实际写入/工具网关处强制落实，前端和构建助手不能自行放行。

## 事件处理：独立模块，暂不独立服务

先分清两种职责：

| 职责 | 归属 |
|---|---|
| 事件类型、关联对象、来源、历史查询 | Ontology 契约与存储 |
| 消费事件、选择实例、唤醒任务、重试和记录处理结果 | ADP 运行模块 |

已有 store/sqlite/event.go 和 store/mysql/event.go 可记录业务事件和查询时间线，但不能据此认定已具备可靠投递、消费者确认或重放能力。

初期复用现有数据库和 Go 调度能力：持久化待处理任务、处理状态、到期时间与去重键；处理失败可重试，进程重启可恢复。同库的对象更新与待处理通知需有事务性保证；外部来源用稳定事件 ID 和可恢复游标接入。任务至少一次处理，副作用按业务幂等键避免重复执行，不能只靠内存 channel。

无需立即增加 Kafka/Redis 或事件微服务。出现多个独立消费者、明显吞吐压力或必须隔离故障时，再评估拆进程或独立事件基础设施。

## 已观察到的运行缺口

1. cmd/cognitive-server/main.go 将 jobcenter 绑定到 NewMemStore，作业运行记录没有在这个装配路径持久化；harvestschedule 的计划有 SQL 存储，但初始化失败会退回内存。二者不能混称为完整的持久任务执行平台。
2. jobcenter/center.go 的 Trigger 同步运行 executor，保存运行记录的错误被忽略。需要补齐可靠记录、恢复和幂等，才能支撑长期客户事项。
3. intent/router.go 的 Route(query string) 面向意图/能力检索，结果缓存以 query 为键。Journey 路由还需租户、客户、事项、当前进展和发布版本等上下文，不能把同一句话的路由结果跨情境复用。
4. README 与实际代码存在差异：后端 README 声称无内存 demo、不持有 LLM provider，但入口中仍有内存 store 和模型客户端装配。本轮按代码描述现状；重构前应先统一运行时所有权及文档。

## 最小改造顺序

1. 保持目录与启动方式，先明确以上模块职责、当前数据来源和模型版本。
2. 复用 sopdiscovery 构建一个客户跟进 Journey，业务专家只审查对象含义、目标、推进方式与约束。
3. 对照 CognitiveFactory 的 Journey、Context Engine 和 Harness 适配，确定一种实际可执行制品契约；选取可复用实现，以一个场景完成联调，不先重写整套代码。
4. 从 jobcenter/harvestschedule 扩展 ADP 内部模块，补齐持久执行记录、事件去重、恢复、Guard 与回执。采集调度与客户业务唤醒仍使用不同任务类型。
5. cognitive-app 增加构建和运行入口，保持一个前端；不把前端改名充当执行平台。
6. 边界稳定后再将 cognitive-backend 目录/产品名迁移为 cognitive-aip。同步检查 go module/import、脚本、部署挂载、静态资源路径、文档引用；产品改名不要求立即变更全部协议和模块路径。

首个验收场景：客户约定稍后联系 → 关联客户及本次事项 → 记录约定 → 重启后仍能到期恢复 → 读取最新联系状态 → 产生受控提案 → 回执推进状态；撤回后阻断，重复事件不重复执行。

## 代码证据

- cognitive-ontology/go.mod：独立 module dintal.io/ontology。
- cognitive-ontology/runtime/kernel.go：本体快照加载与热更新，不是 Agent 长任务 Harness。
- cognitive-ontology/schema/meta_models.go：LogicDef 和 EventTypeDef。
- cognitive-ontology/store/sqlite/event.go：BusinessEvent 记录与时间线查询。
- cognitive-backend/go.mod：依赖 ontology，本地 replace 指向 ../cognitive-ontology。
- cognitive-backend/cmd/cognitive-server/main.go：真实服务装配、SOP handler、模型接入、作业中心及计划存储。
- cognitive-backend/sopdiscovery/README.md：Procedure 候选、证据验证、人工确认和发布边界。
- cognitive-backend/cognitive/logic_engine.go：运行态规则执行器，止于动作引用，不负责动作授权。
- cognitive-backend/cognitive/logic_dryrun.go：确定性、reasoning、hybrid 规则求值。
- cognitive-backend/jobcenter/center.go：同步任务执行、重试和运行记录接口。
- cognitive-backend/harvestschedule/cron_runner.go：进程内计时器恢复和触发。
- cognitive-backend/intent/router.go：当前意图匹配与缓存边界。
- cognitive-app/README.md、apps/web-pc/src/features/cognitive/views/：统一认知中心前端。
- CognitiveFactory/context_engine/journey/model.py：已有 Journey 模板表示。
- CognitiveFactory/context_engine/adapters/deepseek_harness/server.py：已有 MCP 参考适配入口，不代表本轮验证了生产运行。

本轮只读核查并输出建议；未启动服务、未运行工程测试，也未验证所有模块的生产成熟度。
