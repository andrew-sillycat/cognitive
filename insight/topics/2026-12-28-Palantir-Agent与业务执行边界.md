# Palantir Agent 与业务执行边界

> 2026-12-28 · 对照 Palantir Foundry 当日公开文档及 12 月发布公告，未在厂商租户实测。Cognitive 使用本地 `dev` 的 `9fae0797` 和隔离样例。下文区分已验证的实现与建议，不改变产品设计和台账。

**谁能说这件事已经办完？** 假设一份申报材料还缺关键原件，智能体已经列出缺口、发出补件建议，随后会话结束。它完成了本轮调查，申报仍不能定稿或导出。即使更换智能体、人员接手，或者两周后补件，系统都得说得清楚：还缺什么、由谁采信、能否导出，以及依据哪一版材料。

Palantir 同时提供[自有 Agent Stack](https://www.palantir.com/docs/foundry/aip/agent-stack) 和[外部 Agent 接入本体的参考架构](https://www.palantir.com/docs/foundry/ontology-mcp/sample-architecture)。后者展示了在 Foundry 外运行智能体，经 Ontology MCP 调用限定的对象查询、函数和动作。**业务记录放在本体、智能体可以替换**是一条可实现的路径。该示例也允许执行预定义写动作；Cognitive 授信试点只给智能体预检权，是我们额外选择的约束。

## 1. Agent Harness：下一步查什么？

[Agent Builder](https://www.palantir.com/docs/foundry/agent-builder/core-concepts) 允许模型在已配置的工具中选择并填写参数。可以让会话持续接收消息，也可以在产生第一个符合输出类型的结果后结束。[Agent Stack](https://www.palantir.com/docs/foundry/aip/agent-stack) 的会话可长期保存状态、上下文和事件，等待其他人或系统输入；开发者能在 SDK 中自定义事件处理和状态转换。

自主选工具有依据；“所有任务都先自我反思、失败后自主反复重试”并非上述文档承诺。建议区分三种情况：查询超时可按预算重试，材料缺失要等业务事件，写入结果未知要先查回执。后两者都不靠模型反复调用解决。

## 2. Ontology 状态机：什么情况下允许推进？

官方在 [Agent Stack](https://www.palantir.com/docs/foundry/aip/agent-stack) 中明确描述的是智能体的会话状态机。业务侧可用[对象、关系和操作者参与的 Action 提交条件](https://www.palantir.com/docs/foundry/action-types/submission-criteria)限制状态变更。例如 [Foundry Rules](https://www.palantir.com/docs/foundry/foundry-rules/object-model) 用对象与动作实现规则提案和审核。这支持一种业务建模方式，不足以认定存在一台预装各行业合法迁移路径的通用 Ontology 状态机。

六项之外还有一个实际责任：**谁发现补件已核验，谁重新启动办理？** [Automate](https://www.palantir.com/docs/foundry/aip/agent-stack) 可在条件成立时启动工作或向会话发送事件。业务服务仍需核实事件属于本案、原件有效、此前未处理。调度负责送达，不能代替准入判断。

## 3. Action：提交时能保证什么？

[提交条件](https://www.palantir.com/docs/foundry/action-types/submission-criteria)能限制谁在什么状态下操作。[Action Log](https://www.palantir.com/docs/foundry/action-types/action-log) 可以按动作启用，也能由对象类型要求；直接改底层数据源不产生这种日志。不能仅从存在 Action 推断所有变更均已审计。

根据[事务隔离与重试说明](https://www.palantir.com/docs/foundry/action-types/consistency-guarantees)，快照隔离下仅读、不写的对象不参加动作间的写冲突检查。本体编辑的原子性不覆盖外部调用，含外部调用的动作默认不自动重试。对象写冲突、审批材料版本、同一命令重放是三个不同的问题。

**反例与建议。** 如果导出动作只读缺口清单、只写导出记录，另一人同时重开一项缺口，两次写入可能没有冲突。可让影响定稿的操作和签批都更新同一份案卷版本，签批绑定材料清单摘要，生成文件前核验对应版本。测试两个请求并发时旧签批不能覆盖新事实。这是申报场景的设计建议，未在 Palantir 租户中复现。

## 4. Functions 与 AIP Logic：固定流程是否保证固定结果？

[Logic 的步骤](https://www.palantir.com/docs/foundry/logic/blocks)可以执行函数、判断条件、循环，也能调用模型或申请执行 Action。封装成可复用函数，只固定了调用方式，不能保证大模型每次得出相同结论。建议区分三类输出：

| 输出 | 例子 | 后续如何使用 |
|---|---|---|
| 确定性计算 | 按原始金额计算抵质押率，判断是否超过 70% | 在同样的输入和规则版本下，应能复算 |
| 候选判断 | 从两份报告抽取两个估值，列出出处及冲突 | 保留候选及证据，不替人选择采信值 |
| 业务变更 | 确认采信值或签发导出件 | 以当前权限、业务版本与审批结果执行，留下回执 |

## 5. 评测与监控：能回看失败，能否原样重跑？

**会话监控。** [12 月 15 日公告](https://www.palantir.com/docs/foundry/announcements/2026-12)确认 Agent Manager 正式可用，需管理员启用。[Agent Manager](https://www.palantir.com/docs/foundry/agent-manager/overview) 跨应用监控已发布的 Agent Stack 智能体，可按版本或来源筛选会话。能访问智能体，不代表能查看每个会话。

**失败回看。** 假设智能体把工单分错类，在[会话时间线](https://www.palantir.com/docs/foundry/agent-manager/session-debugging)上选中事件，就能查当时的上下文、工具结果和智能体状态；有记录时还能看执行轨迹（trace）和日志。[AIP Observability](https://www.palantir.com/docs/foundry/aip/aip-observability) 属于 Workflow Lineage，可查函数、动作和自动化任务[近 30 天的执行历史](https://www.palantir.com/docs/foundry/aip-observability/run-history)。[Automate](https://www.palantir.com/docs/foundry/automate/retries) 可以重试失败的自动化操作，但未见文档说明 Agent Manager 能恢复生产会话并从失败点原样重跑。

**开发时重试。** [Agent Builder](https://www.palantir.com/docs/foundry/agent-builder/getting-started) 用于配置和发布。改配置后要新开预览会话，动作仍会执行，但不会写入真实本体。旧称 AIP Agent Studio 的是 [AIP Chatbot Studio](https://www.palantir.com/docs/foundry/chatbot-studio/overview)，其聊天机器人须先发布为函数才能[参加评测](https://www.palantir.com/docs/foundry/aip-evals/create-suite)。

**重新执行与版本对比。** [AIP Evals](https://www.palantir.com/docs/foundry/aip-evals/run-suite) 可对不同版本运行同一套用例，并排比较两次运行的指标和输出差异。Logic 函数可测最新保存版或发布版，其他函数测发布版。模型输出有随机性，官方建议每例至少运行三次。Agent Stack 用例可从[评测结果](https://www.palantir.com/docs/foundry/aip-evals/analyze-run-results)打开对应的 Manager 会话，查看这次测试的消息和工具调用。

**对象级模拟回归。** 对已发布的代码智能体和 Agent Stack 智能体，官方建议[让智能体把结果写入本体对象](https://www.palantir.com/docs/foundry/aip-evals/create-suite)，再评估变更。[每个用例独立模拟](https://www.palantir.com/docs/foundry/aip-evals/ontology-edits)，增删改不影响真实本体。比如先用[准备动作](https://www.palantir.com/docs/foundry/aip-evals/create-suite)创建待分类工单，运行智能体后用自定义函数核对分类字段，或让模型按条件评判对象和关联的变更。文档保证隔离的是本体编辑，不能据此断言外部调用也被模拟。另有 [Ontology scenarios（Beta）](https://www.palantir.com/docs/foundry/ontology/overview-ontology-scenario) 用于比较假设方案，每 10 分钟自动同步基础数据，不能充当故障时刻的历史快照。

## 6. 人工决策：谁有资格让结果生效？

[AIP Logic 与 Automate](https://www.palantir.com/docs/foundry/logic/aip-logic-integration-automate)既支持自动执行，也能将动作暂存为待审提案，审核人接受后才执行。暂停询问、审核提案和签批定稿是三件事。哪些数字必须人工采信、谁能认定实控人、谁能核销风险、申报定稿和导出是否分岗，由客户制度决定。不能把产品支持人工审核解释成平台已强制这些岗位分工。

建议把“批准”写成一条可以核实的决定：谁、以何权限、对哪一版材料、接受或拒绝什么、依据是什么。材料变化后按规则重新确认。外部交付还需另记签发或接收回执。

## Cognitive 的三个状态

以下为 `9fae0797` 代码核对。文件路径以该版本的仓库根目录为起点。

| 业务问题 | 记录归属 | 授信演示中的证据 |
|---|---|---|
| 这轮调查返回了什么？ | Harness 执行本轮任务，Cognitive 保存本轮执行包、结果和引用 | `core/platform/transport/handlers_journey.go` 的 `journeyTurn` 不沿用全局聊天历史；`core/aip/dshcompiler/activation.go` 按阶段、事实和授权上限筛选工具。 |
| 这项核验还欠什么？ | Journey 跨会话跟踪目标，保存等待原因、事件进度和结果 | `core/foundry/journeyruntime/runtime.go` 的 `advance` 从可信事实推导阶段；当前只支持单后继。`outcome.go` 核对提案、审批回执和结果，不能用模型回复置为完成。 |
| 案卷现在允许做什么？ | 业务对象和服务记录事实、校验写入；具名人员作出裁决 | `core/ontology/operational/coordinator.go` 的 `AdvanceCaseStatus` 禁止直接跳到封签，`SealCase` 单独检查。`core/aip/creditjourney/decision.go` 核对授信回读。押品核验完成不代表整个案卷已封签。 |

**同一笔授信，两份案卷。** 样例 `CASE-FIN-A-01` 与 `CASE-FIN-A-02` 都用 `FIN-A` 和 `ASSET-A`。01 核验有效的 M56 押品评估报告后，权威对象上的敞口 4500 万元、估值 6000 万元，抵质押率 75%，超过 70%。主办送审、独立复核后回读敞口 3150 万元、保证金比例 37%。02 仍缺自己的 M56，不能复用 01 的报告或回执。该路径已由 `core/cmd/cognitive/journey_test.go` 验证。

**尚待裁决的反例。** 假设 02 后续独立补齐材料，估值未变，当前抵质押率已降至 52.5%。`core/aip/creditjourney/adapter.go` 的 `Call` 在规则未命中时不生成补足提案；`core/scripts/testdata/credit/main.go` 的 `collateralGoal` 却以补足动作的审批回执作为成功条件。当前仅产生核验发现，未定义“无需补足”如何结束。这是按代码和《15-Journey 长期业务执行协议》§11.2 推导的后续情形，并非已经跑过的第二条成功路径。

## 建议与验收

1. **业务负责人先定结案标准。** 将“押品风险已核验”作为目标。超限分支要求补足回执和回读；未超限分支建议以独立复核的“无需补足”决定结束，不得制造一次虚假金额变更；缺证或冲突仍阻断。能否免复核由业务负责人决定。
2. **产品与后端先补案卷入口和事件投递。** `core/web/src/fde/components/JourneyInspector.vue` 已可展示核验记录、手动核验和送审。先把等待原因、责任人、补件、复核、已审批待核对放到案卷页。收到有效核验事件后重新读取业务事实，按案号和事件去重；重复、乱序、权限撤销都不能错误推进。现有接口可补投事件，不等于已部署自动投递和定时恢复。
3. **评测按业务结果比较。** `core/aip/eval/preview.go` 与 `verifiers.go` 已有隔离运行、检查必须变更及禁止变更的能力，未见通用 Journey 用例入口。建议固定两案、证据和版本，分别跑确定性核验与不同 Agent，比较对象差异、谁被阻断、批准次数、有效回执数和未决事项。把“该改的改对、不能改的没动”作为发布条件，模型措辞另评。

### 本轮实测

在 `core` 执行：

```sh
go test -count=1 ./cmd/cognitive ./foundry/journeyruntime ./aip/dshcompiler -run 'TestJourney|TestActivationProgressiveDisclosure' -v
```

13 个顶层测试通过（9 + 3 + 1）。覆盖双案不串证、缺件和冲突、金额精度、分阶段工具范围、运行中撤权、驳回补投、审批后同步中断的恢复等。对应 `core/testing/specs/journey-runtime.yaml`。未跑线上模型、未实测申报导出、未验证跨供应商替换。仅研究对照，不调整功能状态或计划。
