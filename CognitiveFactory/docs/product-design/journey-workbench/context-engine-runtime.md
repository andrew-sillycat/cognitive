# Journey Studio → Context Engine：第一阶段运行说明

2026-09-17 · profile `journey-studio-goal/1.0`

用户确认的顺序：先完成 Context Engine 的构建与 Journey 本地运行，再接 Deep Harness。此阶段不启动或修改 Harness。

## 已接通的链路

工作台 Journey 草稿 → Studio 编译适配器 → IndustryPack → CognitiveFactory.build → 不可变推理制品 → CognitiveRuntime → JourneyStateMachine + ContextAssembler → 实例状态 / Context Bundle / Trace。

不是重新实现一套销售引擎。行业名称、对象、启动事件、完成事件、政策条件、Block 都取自工作台定义。当前最小运行配置统一表达“一个独立目标”，不把销售、开户或设备服务写进条件分支。

实现位于 context_engine/adapters/journey_studio.py；HTTP 接口与静态页面服务位于 journey_studio_server.py。原有 Factory、ContextEngine 和通用条件库未改动。

## 启动

在 CognitiveFactory 项目根目录执行，使用 Python 3.10+：

```sh
python3 -m context_engine.adapters.journey_studio_server --port 8789
```

页面：http://127.0.0.1:8789/docs/product-design/journey-workbench/people/

普通 python http.server 只能显示页面，无法执行 Context Engine API。当前机器使用 /opt/homebrew/bin/python3 启动该服务。

顶部入口“04 Context Engine”；Journey 编辑页也有“构建并运行引擎”。“05 Harness”显示下一阶段。

## 操作顺序

1. 完善 Journey：目标、对象、角色、启动/完成事件、完成证据、失败/取消出口、来源与行动规则。自然语言规则需明确转换为受支持的 JSON 条件，并在本地设计中确认。
2. 添加至少一个自定义条件用例，并指定预期结果。构建时后端重新执行规则检查，不信任页面的成功标志。
3. 构建引擎。后端调用真实 Factory，生成带摘要的定义制品，并执行 Factory contract 检查和当前定义用例。检查未通过时禁止创建实例。
4. 填写业务对象 ID 和运行键。相同制品 + 对象 + 运行键返回同一实例；不同运行键可并行测试。
5. 提交定义的启动事件与事实，再提交事实更新或完成事件。查看实际状态、选择/排除的 Context Blocks 与原因。
6. 导出构建报告或实例事件轨迹。关闭、刷新页面或重启服务后可恢复已存的实例。

## 生命周期与运行语义

| 状态 | 进入依据 |
|---|---|
| waiting_start | 未收到启动事件，或启动准入条件不满足/未知 |
| waiting_evidence | 已启动，但行动条件所需事实未知 |
| blocked | 已启动，行动条件明确不满足 |
| ready | 条件满足，仍缺完成事件或定义要求的证据 |
| succeeded | 本地测试完成事件和证据标识齐备，且条件满足 |
| failed | engine.failed，或已激活实例在下一事件到达时发现超时 |
| cancelled | engine.cancelled |

终态不再接受新事件；同一事件 ID 的相同请求返回原记录，不重复推进。相同 ID 携带不同内容会拒绝。事件 subject_id 必须与实例对象一致。

`engine.context_updated` 用于重新计算当前事实下的条件；`engine.*` 是保留命名空间，不能作为业务定义的启动或完成事件。启动与完成事件需不同。

每次提交的 facts / evidence 都是本次完整快照，不隐式合并历史值。缺少完成证据时仍为 ready；补齐后需要用新事件 ID 再提交完成事件。启动条件未知时仍需补齐事实并重新提交启动事件。

状态机负责验证允许迁移；Studio 适配器在调用状态机前检查触发、三值条件与完成证据。上游通用 Condition 对 not(missing) 的行为与工作台不同，因此此适配器保留工作台的真/假/未知逻辑，并将确定的匹配标志交给已有 ContextAssembler；未知条件不会通过否定运算变为允许披露。

## 存储与接口

- SQLite 默认位置：runtime/state/journey-studio.sqlite，可通过 --db 指定。
- engines：带摘要的定义制品、契约报告与条件用例检查结果；不包含业务运行事实和测试输入。
- instances：独立实例身份、对象、状态与启动时间。
- events：原始测试输入、收到时间、状态变化、上下文与选择原因。同一实例的事件事务与状态更新原子提交。
- 浏览器 cf.journey.engine.v1 只保存最后使用的引擎/实例指针及构建输入签名；Journey 草稿仍在 cf.journey.studio.v03。

API 前缀 /api/journey-engine：GET health / engine?id= / instance?id=；POST build / start / event。服务绑定 127.0.0.1，写接口要求同源 JSON，拒绝跨站来源。数据库文件不允许作为静态文件下载。

## 已实现范围与剩余边界

这是**本地确定性测试运行**。事件 source、事实和证据由操作者作为 fixture 输入，不能被描述为经过业务系统认证的回执；`succeeded` 只证明该测试输入满足当前结果契约。

- 单个目标、固定有界生命周期、条件化上下文、事件去重、对象绑定、终态封闭、SQLite 保存与恢复已接通。
- 元数据设计中的任意自定义状态图、多个独立子 Journey 调度尚未接通。包含 relations 的草稿明确拒绝构建，不会被静默降级。
- timeout_hours 在下一次事件输入时检查；没有后台唤醒器。retry_limit 暂不驱动外部重试，因为本阶段没有外部动作执行。
- 原型条件支持 all / any / not / 标量 equals / 标量数组 in。对象/数组相等比较拒绝，不进行模糊转换。
- 工具 Block 是上下文说明，不能调用真实 API。真实身份、审批、动作执行与回执认证留给后续受信任适配器及 Harness。
- 本地构建检查不是发布批准。Deep Harness / MCP 接入、模型对话、生产发布仍未执行。

## 验证

```sh
python3 -m unittest tests.test_journey_studio tests.test_journey_context tests.test_sierra_context_runtime -v
```

测试覆盖两个领域构建、字段/条件拒绝、未启动不完成、未知和否定未知、规则阻断、缺证据、完成、上下文披露、重复/冲突事件、对象隔离、终态、存储恢复与失败用例门禁。

浏览器检查：先以临时 DB 在 8791 启动测试服务，再执行 tests/journey_studio_browser.cjs。可用 PLAYWRIGHT_MODULE 与 PYTHON_BIN 指定本机运行时。覆盖真实 API 构建和运行、轨迹下载、刷新恢复、桌面/手机显示。验证不向真实业务系统写入数据。
