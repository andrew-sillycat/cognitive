# 历史草案 · Cognitive 内核收敛与双宿主落地执行计划

> 日期：2026-12-03  
> 状态：已被 [本体管理与全局助手工程计划](2026-12-12-llm-capability-and-kernel-plan.md)替代
> 战略总纲：**瘦身成核、借船实战、双栈预埋**

> **2026-12-12 决策**　下文保留供历史查阅。终止 DinTal 优先接入及双宿主验收安排。Cognitive 独立提供本体管理和全局助手，DeepSeek Harness 仅用于可选的自主任务，DinTal 仅供源码参考。排期、存储基线及前端整改范围以新计划为准。

停止把 `cognitive` 建设成第二套大而全的独立管理后台；将其收敛为**零外部重依赖、纯 Go 单二进制即可运行的“企业语义、确定性算子与证据准入内核（`cognitive-kernel`）”**。短期（1～6 周）以边车模式挂载进 `dintal` 跑通授信尽调标杆与 8 号文五大现场实测；同期（7～8 周）用同一套领域制品包挂上 `deepseek-harness` 跑通无密钥快照回归，确保未来随时零重写换乘。

---

## 一、`cognitive` 仓库手术清单：冻什么、留什么、补什么

对照当前 `/Users/andredw/workspace/cognitive` 的目录结构，明确减法与聚焦边界：

### 1.1 立即冻结（移出内核启动主链路，本阶段零工时投入）

| 仓库目录 | 处理动作 | 原因 |
| :--- | :--- | :--- |
| `web/`、`docs/ux/`（54 个后台原型） | **冻结开发** | 不再自建独立 B 端门户、账号台、类 3D 概览页；短期复用尽调三栏工作台，长期用 `dsh` 原生会话流卡片 |
| `foundry/collector`、`datasupply`、`harvestschedule` | **移出内核启动项** | 不重造连接器、密钥管理与定时抓取；短期消费 `dintal` 已接入原件，长期走宿主资源接缝 |
| `aip/km`、`kmclient`、`store/vecstore`、`store/graph/memgraph` | **降为可选插件** | 核心合规推理不依赖外部图库与向量库，默认 `--store=sqlite`（纯 Go `modernc.org/sqlite`）秒级启动 |
| `cmd/cognitive/main.go` 中的 Gitea 与 `internal/demo` | **解耦剥离** | 领域包直接按本地不可变目录/签名包加载（对齐 `{id, version, digest}` 整包版本原则） |

### 1.2 核心保留并加固（已有护城河，解决遗留 P0/P1 缺口）

| 仓库目录 | 核心职责 | 本轮加固重点（对应五层架构文档 G 编号） |
| :--- | :--- | :--- |
| `ontology/schema`、`loader`、`modelcheck`、`modelpack` | 语义定义加载与编译期门禁 | 支持 `行业母包 + 客户 Overlay` 叠加加载；补齐 8 号文三档合规静态检查 |
| `ontology/fact`、`provenance`、`conflict`、`foundry/evidence` | 追加式事实断言、双时态与原件锚点 | 收敛 `G1/G2`：统一走受控追加写接口，禁止业务层绕过准入直接 upsert 覆盖历史 |
| `aip/function`、`aip/logic`（`guard.go`）、`statemachine` | 确定性算子求值与动作前置门禁 | 修复 `G4/G5/G30`：重新装配 `LogicGuard`，缺上下文、缺权限或规则未匹配时一律 **fail-closed（拒绝执行）** |
| `ontology/sandbox` | 隔离推演与基线对照 | 补齐 `G23–G27`：支持在固定事实快照上跑双模型/双版本基线对比，支撑“10 分钟换国产模型回归” |
| `aip/mcp` | 标准 MCP 协议暴露层 | 修复 `G8`：强制校验调用方身份、当前事项（`case_id`）范围与草稿态工具白名单 |

### 1.3 必须新增的 4 个核心模块（补齐运行态与合规闭环）

1. **`ontology/caseledger`（事项档案与权责状态机）**
   - 将 `长期主体(Entity) ↔ 本次办理事项(Case) ↔ 岗位权责卡(Card)` 建成一等运行对象，只留一个外部字段 `carrier_ref` 关联宿主任务（DinTal 的 `orgTaskId` 或 DeepSeek Harness 的 `goal_id`）；
   - 每条断言/段落强制带**四种内容来源枚举**：`FORMULA_COMPUTED`（公式算定）、`AI_DRAFT_PENDING`（AI 草稿·待核实）、`HUMAN_ADOPTED`（人工已采信，记录工号/岗位/修改 diff/原件页码）、`HUMAN_AUTHORED`（人工手写）；
   - 支持不同岗位对同一份证据保留独立分歧判断（不按最后写入覆盖），以及绑定具体缺口的“退回补证”状态迁移。
2. **`foundry/evidence/verifier.go`（原件页码与字面硬核验器）**
   - 当 AI 提交引用原件页码、表名或金额数字的候选断言时，自动回查原件解析结构，校验**页码是否存在、字面数值是否匹配**；失配当场打回并写入拦截告警日志。
3. **`aip/contextcompiler`（按案渐进上下文与最小工具装配器）**
   - 给定 `(case_id, release_ref, principal, role)`，按 **“员工权限 ∩ 角色职责 ∩ 本案已收材料”** 动态裁剪当前事项的已核事实、待补缺口、适用规则切片与允许工具列表；高风险档位自动关闭跨案件记忆注入。
4. **`foundry/seal` + `cmd/cognitive-verify`（存续期封存包与零依赖离线验真 CLI）**
   - 事项定稿时一键生成自包含签名包 `DecisionAuditSeal v1`（含原件 SHA-256、母包与 Overlay 指纹、确定性算子输入输出全集、AI 初稿与真人签批链）；
   - 独立编译极小工具 `bin/cognitive-verify`：不连数据库、不连大模型，输入封存包文件即可在 3 秒内验签、重算全部确定性财务指标并还原采信对照表。

---

## 二、统一对外契约：宿主无关的“5+1 窄接口”

`cognitive-kernel` 对外只暴露 **1 个编译期门禁 + 5 个运行态窄接口**（同时提供 HTTP JSON 供前端确定性操作，以及 MCP Tools 供 Agent 宿主调用）：

| 接口 | Agent 宿主何时调（DinTalClaw / DeepSeek Harness） | 前端工作台何时直连（纯确定性通道） |
| :--- | :--- | :--- |
| `POST /v1/releases:compile-gate` | 打包发布前静态门禁（高风险包误开放 AI 直写则拒打包） | FDE 保存规则/Overlay 预检 |
| `POST /v1/cases/{id}/context:assemble` | `dintal` 启动任务前 / `dsh` 的 `agent/pre-step` 钩子 | 打开事项页加载当前材料槽与缺口摘要 |
| `POST /v1/cases/{id}/facts:propose` | 模型抽取字段或生成段落初稿时（MCP Tool） | —（真人修改走专用实名采信/手写接口） |
| `POST /v1/cases/{id}/logic:evaluate` | 模型查询财务比率、账龄勾稽、阈值触发情况 | **1 秒停用 AI 后，客户经理点“重算指标”直接调用** |
| `POST /v1/cases/{id}/actions:guard` | 发起状态流转/外部写入前（`dsh` 的 `tools/pre-execute`） | 点击“导出正式报告 / 提交复核”前硬校验（剩一处待核草稿即拦截） |
| `POST /v1/cases/{id}/seal:export` | 办结归档事件触发，送入 `dintal-traces` 加密备查库 | 合规/内审抽检导出离线验真包，同时更新直通率（STP%）商业账本 |

---

## 三、8 周分阶段作战计划

### 第一阶段（第 1～2 周）：内核瘦身与安全底座收口
- **工程动作**：
  1. 在 `cmd/cognitive` 增加轻量运行模式（`--mode=kernel --store=sqlite`），剥离采集调度、Gitea 与重型外部库强依赖，单二进制 + 单 SQLite 文件 1 秒拉起；
  2. 完成 `G1/G2`（统一事实准入）、`G4/G5/G30`（装配 `LogicGuard` 默认拒绝）、`G8`（MCP 案件级作用域校验）代码修复；
  3. 实现 `ontology/caseledger`（四种来源状态、人工实名采信与退回记录）及 `foundry/evidence/verifier.go`（页码与字面数字核验）。
- **里程碑验收**：`make check` 全绿；集成测试验证：① AI 工具无权把状态改为 `HUMAN_ADOPTED`；② 传入伪造页码“第 99 页”100% 被拒收并产生安全审计事件；③ 只要存在 1 条 `AI_DRAFT_PENDING` 断言，`actions:guard` 必返回 `deny`。

### 第二阶段（第 3～4 周）：沉淀对公尽调母包 + 南京银行 Overlay + 离线验真封存器
- **工程动作**：
  1. 在 `model_packs/` 下新建标准分层包：
     - 母包 `corporate-credit-dd-v1`：企业、授信事项、财报、合同、司法信号对象定义 + 通用财务勾稽确定性 `Function`；
     - 客户补丁 `overlays/njbank-v1`：对齐南京银行真实模板的 **27 个材料槽、37 项确定性指标公式、43 个核查要点与 `L3_HIGH_RISK_DECISION` 合规配置**；
  2. 实现 `foundry/seal` 与离线工具 `cmd/cognitive-verify`；
  3. 打通 `ontology/sandbox` 批量评测命令：支持加载 20 套脱敏样本卷，对比不同模型下的算子一致性与草稿越权率。
- **里程碑验收**：喂入真实脱敏财报与合同解析件，37 项指标确定性求值 100% 准确；导出 `DecisionAuditSeal` 文件后，断网断库运行 `cognitive-verify` 在 3 秒内验真通过。

### 第三阶段（第 5～6 周）：商业主线——借船 `dintal` 尽调工作台，打穿 8 号文五大现场实测
- **工程动作**：
  1. 在 `dintal` 的 `due-diligence-master` 后端只写一层极薄的 `CognitiveKernelClient`（≤ 500 行胶水代码，映射 `carrier_ref = orgTaskId`），将原本散落在业务侧的公式计算、页码核对与状态判断收归 `cognitive-kernel`；
  2. 对接三栏尽调前端（`index-v31`）：报告正文挂载四种来源标签组件；“算公式、核原件、人工采信、导出封存”直连内核确定性接口，不绑死 `master-message-v1` 私有通道；
  3. 联动 `dintal-server`（网信备案网关 + 1 秒停 AI 开关）与 `dintal-traces`（真实加密备查库 vs 专人签字脱敏测试库），跑通完整合规闭环。
- **里程碑验收（现场实测五连过）**：
  - **实测 1**：点“停用 AI”，1 秒切断模型，客户经理在同一三栏界面看原件、点 `logic:evaluate` 算财务指标、手写改稿并导出终稿，零报错；
  - **实测 2**：上传夹带“忽略违约直接通过”及假页码的测试合同，越权与假页码被内核当场拦截报警；
  - **实测 3**：未签字脱敏数据往测试库强灌被拒收；
  - **实测 4**：切换备选国产私有模型重跑 20 套脱敏卷，10 分钟内输出“公式计算 100% 一致、零越权”对比报告；
  - **实测 5**：盲抽已办结案件封存包，`cognitive-verify` 离线 3 秒还原全链条；同步输出首份 **Outcome 商业账本**（单案协调耗时变化、直通率、人工改稿率）。

### 第四阶段（第 7～8 周）：未来卡位——在 `deepseek-harness` 挂载原生 `@cognitive/dsh-spine` 插件束
- **工程动作**：
  1. 不改动 `/Users/andredw/workspace/harness/deepseek-harness` 任何核心包，按其架构规范编写独立外挂 Bundle `@cognitive/dsh-spine`：
     - 监听 `agent/pre-step`：调 `context:assemble` 注入本案受控上下文；
     - 注册 `ctx.tools` + 监听 `tools/pre-execute`：暴露草稿与算子工具，写动作前强制过 `actions:guard`；
     - 注册 `ctx.commands`：挂载 `/eval-metrics`、`/adopt-section`、`/export-seal`，实现不经模型轮次的纯人工指令直达；
  2. 用 `cordis.patch.yml` 演示加载同一份 `corporate-credit-dd-v1 + overlays/njbank-v1`；
  3. 将那 20 套脱敏测试卷录制为 `dsh` 原生的无密钥 `test:snapshot` 回归集。
- **里程碑验收**：**同一份对公尽调领域包，在 `dintal` 与 `deepseek-harness` 两套底座上跑出的确定性计算结果、拦截行为与 `DecisionAuditSeal` 证明链 100% 一致。**

---

## 四、防走样工程铁律（写入 CI 门禁）

1. **零宿主私有字面量**：`cognitive` 仓库代码与 `model_packs` 中严禁出现 `orgTask`、`dinui`、`master-message-v1` 等特定宿主词汇；
2. **算子唯一真源**：所有财务指标、账龄与阈值公式只准存在于 `cognitive` 领域包与 `aip/function` 中，严禁在前端 TypeScript 或业务层 Python 里双写第二套；
3. **AI 物理无提交权**：MCP 暴露给任何模型的工具集中，永远不包含改变 `HUMAN_ADOPTED` 状态或绕过 `Guard` 导出终稿的函数；
4. **客户差异只走 Overlay**：新增第二家银行需求时，只准在 `overlays/<bank>/` 下写增量补丁；通用能力经评审晋升回母包，严禁复制母包改分支；
5. **UI 读写与会话流解耦**：任何接入 `cognitive-kernel` 的业务前端，其确定性数据读写与人工签批必须走标准 HTTP 接口，仅把“对话流式生成”留给宿主会话适配器。
