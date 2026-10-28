# Journey Context Block 制品定义与设计工作台

版本：0.1.0 · 状态：设计草稿 · 日期：2026-09-15

## 目标

将“达成一项业务结果”定义为可版本化、可审查、可按条件披露的 Journey，并用工作台检验阶段、证据、迁移和上下文之间的关系。业务设计者应能回答：服务谁、围绕哪个业务对象、为何启动、当前缺什么证据、何时允许推进、什么才算完成。

本文以用户提供的 Sierra 文章为概念输入，以 CognitiveFactory 当前代码为实现基线。下文的制品协议属于本项目设计提案，不代表 Sierra 内部实现。订单履约恢复为虚构案例。

## Ghostwriter 对标定位

本工作台的产品目标是对标 Ghostwriter 的“上下文工程”能力：从自然语言业务意图生成并维护一份可审查的 Agent Configuration Package。该包由 JourneyDefinition、八类 Context Block、工具与权限声明、护栏、仿真用例、来源证据和变更集组成。Journey 编辑器只是其中的核心子工作台，不是最终交付物。

目标闭环：`自然语言意图 → 配置包生成 → 业务逻辑审查 → 仿真与校验 → Factory 构建 / 验证 / 发布 → 运行反馈 → 新版本变更集`。

这里的 Ghostwriter 是产品对标目标；公开材料不足以证明其内部 DSL、TypeScript 编译器或自动发布实现，因此本项目把这些作为待验证的架构假设，不写成既成事实。

## 1. 三个对象的边界

| 对象 | 职责 | 存放内容 | 不应存放 |
|---|---|---|---|
| JourneyDefinition | 完整业务旅程定义 | 目标、客体类型、准入、阶段、事件迁移、证据要求、成功标准、去重、未知及超时策略 | 客户事实、当前状态、会话日志、凭据 |
| Journey Context Block | 将定义投影为条件化可发现的业务上下文 | 规范 Block 外壳、定义 ID/版本引用、简短引导文本 | 复制整份定义、运行实例、授权凭据 |
| JourneyInstance / ContextEnvelope | 保存一次业务进展 / 生成本轮模型可见切片 | 实例绑定的定义版本、当前状态、证据引用、事件游标、待办与唤醒 / 经过范围和条件筛选的内容 | 对定义的隐式改写 |

交付单位 `journey-design/0.1` 是 Agent Configuration Package 的 Journey 子包：一份 JourneyDefinition 的字段加上 `blocks` 列表。完整 Ghostwriter 对标包还应包含 integrations、guardrails、simulation_cases、provenance 和 change_set；当前页面先实现 Journey + Context Blocks + 模拟校验。发布集成时应拆出定义与 Block 注册项，并固定依赖版本。它不是当前 Python 运行时可以直接加载的 ReasoningPackage。

Journey Block 必须保留稳定引用：

```json
{
  "id": "journey.order-recovery",
  "type": "journey",
  "content": {
    "title": "订单履约恢复",
    "text": "根据当前阶段，完成证据核验并推进业务结果。",
    "definition_ref": {"id": "journey.order-recovery", "version": "0.1.0"}
  },
  "condition": null,
  "scope": {"channel": ["web", "sms"]},
  "provenance": [{"source_id": "SRC-SIERRA", "basis": "design_inference"}],
  "version": "0.1.0",
  "priority": 50,
  "disclosure": {"level": 0, "mode": "on_match", "max_chars": 800},
  "metadata": {"enabled": true},
  "status": "draft"
}
```

## 2. JourneyDefinition 字段契约

| 字段 | 定义与约束 |
|---|---|
| schema_version | 当前仅支持 `journey-design/0.1`，升级需要显式迁移 |
| id / version / status | 稳定业务身份、定义版本、生命周期状态；当前工作台只导出 draft |
| name / owner / goal | 人可理解的名称、业务责任人和结果目标 |
| subject_type | 业务客体类型，例如 Order；实例运行时再绑定实际 subject_id |
| trigger | 允许启动的事件类型与准入条件；设计声明，页面不接收真实事件 |
| scope | 应用范围，例如渠道；应在实例准入和上下文披露两处执行 |
| suppression | 去重键、活动实例复用、冷却时间；避免同一业务目标被反复启动 |
| states | 有限业务状态；当前约定列表首项为起点，`terminal=true` 为成功终态 |
| outcome | 全局成功事件和必须确认的结果证据；不能由模型自报完成 |
| unknown_policy | 事实缺失时转入的状态和补证行为 |
| timeout_policy | 等待时限、事件、出口、重试上限；必须由运行时调度器兑现 |
| relationships | 父 Journey、并行 Journey 引用和每轮焦点策略；当前仅定义保留 |
| source_refs | 需求或业务知识的来源标识 |
| blocks | 该设计包引用/携带的八类上下文定义；不是全部同时拼入 Prompt |

阶段字段：`id`、`name`、`objective`、`required_evidence`、`terminal`、`entry_condition`、`transitions`、`timeout_hours`、`unknown_target`、`guidance`。

迁移字段：`event`、`target`、`evidence_refs`。允许推进必须同时满足：当前状态接受此事件、阶段证据齐备、迁移证据齐备；进入成功终态还必须匹配全局成功事件，并具备全局结果证据。已消费事件 ID 不重复推进。当前示例每状态一条主迁移，页面编辑和发送该主迁移；多分支图形编辑及 entry_condition 的执行不在本版范围，不能据此认定完整状态机已实现。

失败、取消等多种终态应在后续版本引入 outcome_kind，本版的 terminal 只表达成功完成。审批/执行等状态名称来自案例，校验器不把这些名称写死为通用流程。

## 3. Context Block 通用外壳

| 字段 | 意义 |
|---|---|
| id / type / version | 稳定身份、上下文类型和版本 |
| content | 类型专属内容；Journey 使用 definition_ref，其他案例使用 title/text |
| condition | 此刻是否相关；不等于执行授权 |
| scope | 租户、渠道等适用范围；本版预览只提供渠道输入 |
| provenance | 来源、定位与证据性质，区分事实和设计推断 |
| priority | 组装优先级；本版保留但未实现预算竞争排序 |
| disclosure | 最低披露层级、匹配模式、单块预览字符上限 |
| metadata.enabled | 设计预览开关，本项目扩展字段 |
| status | 草稿状态，不能直接激活到生产运行 |

八类语义分别为：Journey（目标与路径）、Tool（能力说明）、Rule/Policy（业务约束）、Workflow（固定程序）、Knowledge（事实与指引）、Memory（记忆引用）、Glossary（术语）、Response（表达约定）。工具描述可见不等于有权执行；记忆块不能携带真实客户记忆进入发布包。

条件预览支持 `all / any / not / path+equals / path+in`。缺失事实返回 unknown，否定 unknown 仍是 unknown；仅 true 可披露。先检查启用状态和 scope，再检查级别与条件。当前采用字符截取演示，不是生产 token 预算策略。

## 4. 实例与本轮上下文

建议实例运行字段：instance_id、definition_ref、subject_ref、actor_ref、current_state、evidence_refs、processed_event_ids、pending_actions、wake_at、checkpoint、parent_instance_ref、child_instance_refs、status。它们属于运行时存储，不进入此页面的设计导出。

建议 ContextEnvelope 携带 instance_ref、observed_at、disclosed_block_refs、unknown_facts、evidence_refs 与预算信息。模型可以提出 action proposal；独立 Guard 检查权限、政策与幂等性后，适配器执行并回读真实结果。业务回执成为下一次迁移证据。页面的勾选证据只是模拟输入。

## 5. 工作台与验收

页面入口：`index.html`。页面顶部明确标注 Ghostwriter 对标。设计流程为：目标与准入 → 业务阶段 → 上下文编排 → 披露与迁移预览 → 校验 → 保存/导出草稿。

| 需求 | 页面位置 | 验收 |
|---|---|---|
| FR-JRN-001 | 目标与准入 | 修改名称、目标、负责人、客体和事件；保存后刷新保留 |
| FR-JRN-002 | 业务生命周期 | 选择、修改、新增阶段；有引用的阶段不可直接删除；不可达阶段阻止保存 |
| FR-JRN-003 | 上下文编排 | 搜索、类型筛选、内容/条件/披露层级/开关编辑；错误条件不覆盖原值 |
| FR-JRN-004 | 试验台 | 阶段、身份、渠道、证据及层级变化影响披露；证据不足拦截迁移；模拟超时进入未知出口 |
| FR-JRN-005 | 保存/导入/导出 | 非法制品不覆盖当前草稿；导出包含定义而无模拟实例；草稿存当前浏览器 |
| FR-JRN-006 | 制品契约/评审 | 实时 JSON 与三个对象边界可查；编号标记映射需求 |

页面存储键：`cf.journey-workbench.v1`，位于当前网页 origin 的 localStorage；同一浏览器不同端口不共享。导出的 JSON 保存至浏览器下载目录。无服务端持久化、协作锁或自动保存。

## 6. 与现有仓库的关系

- `context_engine/context/blocks.py` 已定义规范 Block 外壳，支持 condition/scope/provenance/disclosure 等；此页面采用相同主要字段。
- `context_engine/context/conditions.py` 的 DSL 更广；页面只演示明确列出的子集。
- 现有 `_scope_matches` 对缺失维度会跳过；此页面预览将缺失范围视为未知而不披露。需要单独修订运行时契约与测试后才能统一，当前未修改生产逻辑。
- `context_engine/journey/model.py` 是 JourneyTemplate / StageDefinition / Step 的已有结构，与这里的事件/证据驱动定义不是同一协议；尚未实现转换器和新定义加载器。
- Factory 继续负责 validate → build → test/simulate → verify → release。生产发布应固定定义、依赖和来源版本，验证引用、策略和权限，形成签名/审计记录；页面导出不构成发布。
- 当前仅做浏览器隔离预览；没有接通真实客户、模型、工具、长期调度、并行子旅程、事件存储、审批或回读系统。

## 7. 来源

1. 用户附件《Sierra 的整体架构：从客户上下文到长期业务执行》，2026-08-25：提供八类上下文、条件披露、长期业务执行的讨论。仅作为用户提供材料，不对其中产品时效性作额外背书。
2. 仓库 `README.md` 与 `docs/2026-09-05-CognitiveFactory-Journey-ContextEngine-完整设计方案.md`：Factory 控制面、定义/实例分离和 Journey 设计基线。
3. 上述 Python 模块：当前代码能力及兼容边界。

完整示例见 [example.json](./example.json)，可执行结构检查见 [model.mjs](./model.mjs)，需求与评审映射见 [requirements.json](./requirements.json) 和 [review-annotations.json](./review-annotations.json)。该校验器是原型结构检查，不等同完整 JSON Schema、生产策略或敏感数据扫描。
