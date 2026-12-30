# Lauren Tan (@poteto)「软件工厂」与七大开源仓库一手拆解：从上下文免疫、实证验收到 Cognitive 双域对标

> 日期：2026-12-30
> 架构与代码映射：
> - 研发工程门禁（Harness）：[测试规格资产与质量门禁规范.md](../../core/docs/architecture/10-工程方法/测试规格资产与质量门禁规范.md)、[core/scripts/check_layout.py](../../core/scripts/check_layout.py)、[core/scripts/check_test_specs.py](../../core/scripts/check_test_specs.py)、[core/scripts/verify-logic-review.mjs](../../core/scripts/verify-logic-review.mjs)、[功能台账规范](../../core/docs/engineering/progress/README.md)
> - 协作与业务委托架构：[评测中心与发布门禁（AI.15）](../../core/docs/architecture/平台/交付/04-评测与发布门禁.md)、[企业组织、岗位与工作项（OP.09）](../../core/docs/architecture/05-本体/18-企业组织、岗位与工作项.md)、[CognitiveFactory 多窗口协作协议](../../core/docs/handoff/multi-window/README.md)、[当 AI 能办业务，企业还要自己掌握什么](2026-12-20-enterprise-agent-os/README.md)
> - 研究口径：基于截至 2026-12-30 的 Lauren Tan（`@poteto`）公开演讲、个人技术手册（`poteto.fyi`）及 7 个开源仓库的一手文档与源码结构核查；严格区分**【公开契约 / 一手可观测事实】**、**【传播失真与去水分】**、**【技术推断与失效边界】**及**【对 Cognitive 的双向建议】**。本轮只读对照 `core/` 与 `solutions/`，不修改产品代码与功能台账。
>
> **核心结论**：社交网络热传的“土豆姐通宵软件工厂（月合 10,926 PR、个人月合 3,127 PR、回滚率 ~0.5%）”，其真正壁垒**根本不是“夜班无人值守跑 Agent”**，而是把资深工程师的精力从“逐行写码/审码”整体上移到了三件事：**① 上下文免疫工程（清剿 98% 陈旧注释 + 167 条自定义静态 Lint 斩断 Agent 错误模式自我复制）；② 不写代码的主管切片调度（`Matcha` / `noodle` 将意图对齐、无冲突文件切片与 Git Worktree 执行物理隔离）；③ 用户视角实证与时序属性对抗验收（`verification-skill-example` 功能地图 + Playwright 录屏存证 + Antithesis `Bombadil` 线性时序逻辑状态探索）**。对 Cognitive 而言，这套体系在**研发工程侧（Engineering Harness / `Forge`）**极具选择性吸收价值；但在**企业业务运行态（`Workspace` / `Business Runtime`）**绝不可照搬“乐观并发落栈 + 0.5% 事后 Revert 兜底”——因为代码跑在可无损丢弃的 Git 分支上，而授信审批与客户报价跑在不可逆的法律承诺、具名任职移交与时点封签账本上。

---

## 1. 要做的决策与研究问题

当多 Agent 编码流水线把单团队月度 PR 吞吐推到万级规模时，Cognitive 同时作为**重度使用 Coding Agent 自举研发的复杂内核团队**与**构建 Enterprise Agent OS 的产品团队**，必须回答两个具体决策问题：

1. **决策 A（研发工程侧 · Cognitive Engineering Harness）**：
   - **现状基线**：Cognitive 已建立 `make check` 硬门禁（925 行 [check_layout.py](../../core/scripts/check_layout.py) 退役边界拦截、680 行 [check_test_specs.py](../../core/scripts/check_test_specs.py) 强制 `T01–T12` 正反成对测试与 `INV-01–INV-11` 实码锚点追溯、[ledger.json](../../core/docs/engineering/progress/ledger.json) 功能台账，以及 `core/scripts/verify-*.mjs` 23 套拉起真实 Go 服务与隔离数据库的 Playwright 脚本）。
   - **待决选择**：我们应当从 Poteto 公开的 7 个仓库（尤其是官方插件 [`cursor/plugins/tree/main/pstack`](https://github.com/cursor/plugins/tree/main/pstack)、[`poteto/verification-skill-example`](https://github.com/poteto/verification-skill-example) 与 [`antithesishq/bombadil`](https://github.com/antithesishq/bombadil)）中引入哪些机制来解决“浏览器回归触发成本高、复杂前端状态机竞态漏检、跨会话排障经验流失”，又必须拒绝哪些会稀释现有工程纪律的做法？
2. **决策 B（产品架构侧 · Enterprise Agent OS）**：
   - **现状基线**：Cognitive 将企业委托拆为 `Studio`（制度与本体设计）、`Workspace / Business Runtime`（具名岗位办理、交接与受控 Action）、`Evolution / Evaluation Center`（逐层取证评测与经验提炼）与 `Forge`（受控研发变更）。
   - **待决选择与推翻条件**：能否把“主管 Bot 切片派活 + 自动验证过关即合并 + 0.5% 回滚率兜底”的自治工厂模式直接复制到企业日常业务办理中？**推翻条件**：只要任一业务动作产生不可靠 `git revert` 撤销的外部副作用（如对外发送降价报价单、核准授信放款、人员调岗后沿用旧复核人资格），即禁止采用乐观自治落栈，必须维持权威业务宿主的前置资格重判与具名审批。

---

## 2. 一手溯源与传播链去水分：还原五处关键失真

核查传播链路可知，中文热帖经由三层转述合成：

1. **一手源头**：**Lauren Tan（`@poteto`）**——前 Meta React Compiler 核心团队成员、Netflix 工程师，曾主导 SpaceX/xAI 旗下 **Grok Bot** 工程体系并任 Cursor 工程师——于 2026 年 11 月在 AI Engineer CODE Summit 发表的主题演讲 ***"All Code Is Slop (Except Mine)"***，以及她在个人知识库 [`poteto.fyi`](https://poteto.fyi) 整理的系列实战笔记（*Loops You Can Trust*、*How I Use Cursor* 等）与名下开源仓库。演讲标题中的包袱正是：**“所有 AI 裸写的代码都是猪食（Slop）——除非它跑在我精心布防的规则、架构与自动化验证环境里（Except Mine）。”**
2. **二手英文综述**：X 创作者 `@0xCodez` 将演讲披露的 **Grok Bot 内部闭源软件工厂战绩** 与 Lauren Tan 陆续开源的 **7 个外部仓库** 整合为“7 步搭建指南”。
3. **三手中文编译**：在搬运过程中引入了 **URL 截断造词、闭源/开源基建混同与夜间指令语义偏移**。

| 编号 | 热帖表述 | 一手溯源核查事实 | 真实工程含义与误读风险 |
|---|---|---|---|
| **失真 1** | 推荐配套工具 **`Verific`**（列出用户能执行的操作），附链接 `github.com/poteto/verific…` | **世界上不存在名为 `Verific` 的工具。** X 网页端对长 URL 做 ~31 字符显示截断，搬运者把截断文本当成了项目名。真实仓库是 **[`poteto/verification-skill-example`](https://github.com/poteto/verification-skill-example)** | 该仓不是自动化扫描器二进制，而是一套针对虚构桌面应用 *Atlas* 编写的**项目本地验证技能样板（`SKILL.md` + ~30 份按模块切分的 `references/features/*.md` 功能地图）**。其余 4 处截断链接还原见 §3 总表 |
| **失真 2** | 装上这 7 个开源仓库即可直接复刻“月合 10,926 PR + 主管 Bot `Matcha`”全套流水线 | `809 → 10,926 PR/月` 及 `Matcha` / `Poteto` / `Sandy` 多专职 Bot 产自 **SpaceX/xAI Grok Bot 内部深度定制的 Webhook、ChatOps 与 CI/合并队列基建**；开源的 `noodle` 与 `pstack` 是其调度与技能方法论的**通用抽离版** | 把方法论抽离件当成“一键开箱企业产线”，忽略了底层必须先为目标仓库自建**秒级隔离环境拉起、167 条领域专属 Lint 与本地功能地图**这三项最苦的脏活 |
| **失真 3** | “参与开发人数从 `15` 涨到 `227` 人”、“个人单月合并 `3,127` 个 PR” | `227` 指单月至少合入 `≥1` 个 PR 的独立贡献者（含大量非核心组的 PM、运营、支持工程师等 **Drive-by Contributors 路过式贡献者**）；且团队严格推行 **1 Bug / 1 极小文件切片 = 1 Stacked PR** | 单 PR 粒度极细，**不可与传统“一个 PR 开发两周”按 1:1 折算代码含金量**。这组数据真正惊人的含金量在于两头：**① 强门禁让外围非全职开发者也能零事故提 PR；② 吞吐放大 13.5 倍的同时，回滚率死死压在 `~0.5%`（约 `1/200`）** |
| **失真 4** | “Lint 从 `7` 条增至 `167` 条，代码注释从 `65,824` 条砍到 `1,227` 条” | 演讲披露的真实事故：某次用 `setTimeout` 绕过 UI 时序问题的临时补丁合入后，**短短 38 天内被 Coding Agent 当作仓库标准范式模仿复制到了 `183` 处** | 砍掉 98% 注释不是代码洁癖，而是**针对大模型的“破窗免疫学”**：Agent 高度依赖检索邻近代码与注释做少样本模仿（In-Context Pattern Copying），过期注释与坏味道样本会呈指数级传染。**“修 Bug → 全仓清剿坏样本与死注释 → 固化 AST/Lint 硬规则”**才是正循环 |
| **失真 5** | 夜班指令 `"land the stack even if ci flakes"` 译为“即使 CI 偶尔失败也要尽可能在早上前合并” | 原语境指在**前置实证验收已通过**的 Stacked PR（堆叠分支）落栈阶段，自动识别并重跑基础设施瞬态抖动（Flaky CI）与串行变基，**绝非跳过红灯强行 Merge** | 若读者误以为可以放宽 CI 失败门禁，通宵运行只会制造雪崩式回归。她的硬前提恰恰是：**无实证录屏不合、单 Bug 单 PR 限流、登录与支付（Auth & Billing）物理锁死人工审批** |

---

## 3. 七大开源仓库一手机制、公开契约与深度拆解

### 3.1 七大仓库全景还原矩阵

| 证据编号 | 热帖截断链接 | 还原后完整公开仓库 | 载体与语言 | 许可证 | 在软件工厂中的精确职责 |
|---|---|---|---|---|---|
| **E01** | `poteto/noodle` | [`github.com/poteto/noodle`](https://github.com/poteto/noodle) | Go 编排引擎 + 本地 Web UI | MIT | **外循环自治调度器**：后厨编制（Head Chef 读 `mise` 快照排单 → 独立 Git Worktree 拉起 Line Cooks 执行 Stage → 串行归并） |
| **E02** | `cursor/plugins…` | [`github.com/cursor/plugins/tree/main/pstack`](https://github.com/cursor/plugins/tree/main/pstack) | Cursor / Claude Code 官方插件（Markdown Skills & Rules） | MIT | **内循环工程纪律大脑**：~60 个模块化技能 + **22 套任务 Playbook** + 24 条工程原则 + 分角色多模型预算路由 |
| **E03** | `poteto/how` | [`github.com/poteto/how`](https://github.com/poteto/how) | Agent 架构解析技能插件 | MIT | **改前只读探路器**：复杂跨模块问题自动拆为 2–4 个正交视角，并行派生只读 Explorer Subagents 汇总或对抗挑刺 |
| **E04** | `poteto/verific…`（误作 Verific） | [`github.com/poteto/verification-skill-example`](https://github.com/poteto/verification-skill-example) | 参考样板仓库（`SKILL.md` + ~30 份 Feature Markdown） | 公开示例 | **用户视角验证地图样板**：`Launch & Doctor → Drive → Prove → Clean Up` 四步闭环 + 按需读取的单功能操作卡 |
| **E05** | `microsoft/play…` | [`github.com/microsoft/playwright`](https://github.com/microsoft/playwright) | TypeScript / Node 浏览器自动化引擎 | Apache-2.0 | **运行时驱动与视觉存证底座**：驱动真实浏览器交互、捕获 DOM/网络断言并生成视频与 Trace 供人类秒级终审 |
| **E06** | `antithesishq/b…` | [`github.com/antithesishq/bombadil`](https://github.com/antithesishq/bombadil) | Rust 核心引擎（~96%）+ TS 规格包 `@antithesishq/bombadil` | MIT | **基于线性时序逻辑（LTL）的 UI 属性模糊测试**：脱离固定脚本，自主探索状态空间，校验 `always`/`eventually` 并收缩最小反例 |
| **E07** | `poteto/brainma…` | [`github.com/poteto/brainmaxxing`](https://github.com/poteto/brainmaxxing) | Markdown / Obsidian Vault + 会话 Hooks | MIT | **跨会话软经验持久层**：无法写成静态 Lint 的工程教训，经 `SessionStart`/`PostToolUse` 钩子与 `/reflect → /ruminate → /meditate` 持续蒸馏 |

---

### 3.2 核心组件深度剖析

#### （1）[`cursor/plugins/tree/main/pstack`](https://github.com/cursor/plugins/tree/main/pstack)：把“资深工程师肌肉记忆”编译为确定性路由表

`pstack` 是整套工作流在单次 Agent 会话内部（Inner Loop）的核心载体，可同时安装在 Cursor（`/add-plugin pstack`）与 Claude Code（`/plugin marketplace add cursor/plugins` + `/plugin install pstack@cursor-plugins`）中。其设计彻底抛弃了“给一段长长的通用 System Prompt 祈祷模型听话”的初级做法，转而采用 **“分级预算配置 + 意图状态机路由 + 细粒度原子技能”** 三层结构：

1. **多模型角色与算力预算分层（`/setup-pstack`）**：
   - **【公开契约】**：运行 `/setup-pstack` 会探测当前环境可用模型标识，并将模型与推理强度（Reasoning Effort）持久化写入 `~/.cursor/rules/pstack-models.mdc`（或 `~/.claude/rules/pstack-models.md`）。
   - **三大职能分离**：
     - **`Judgment`（规划、架构裁决、方案取舍）**：绑定最强推理档位；
     - **`Implementation`（代码委派 / Swarm Workers）**：执行切片明确的编码实现；
     - **`Review Panels / Interrogate`（独立评审团 / 对抗挑刺）**：调用独立子代理甚至跨模型视角审查 Diff 与测试实证，打破“同一个上下文自己写码自己夸”的确认偏误。
   - **四档预算（`Large/Unlimited`、`Medium`、`Small`、`Auto/Inherit`）**：例如 `Large` 档将核心判断与编码设为 `xhigh`，评审团与并行 Worker 设为 `high`；`Medium` 档整体下调一级以平衡海量任务下的 Token 成本。
2. **总路由状态机（`/poteto-mode`）与 22+ 套结构化 Playbook**：
   - **【公开契约】**：`/poteto-mode` 本身不直接糊代码，而是充当**工作流路由器**。它将用户任务匹配到 22 套标准 Playbook 之一，**把命中 Playbook 的步骤逐字复制进会话 Todo 列表**，强制按序调用子技能并阻塞未验交付：
     - **`bug` Playbook**：铁律为 **Reproduce First（先复现见证失败）** → 定位根因（禁止症状掩盖式 Patch） → 最小爆炸半径修复（Laziness Protocol） → 实证同一复现路径转绿。
     - **`feature` Playbook**：意图对齐 → `/architect` 先定模块边界与类型签名 → 拆分子代理切片实施 → 用户路径行为验证。
     - **`refactor` Playbook**：锁定 **Zero Behavior Change（零外部行为改变）** 前置基线，确保结构演进不夹带隐性语义漂移。
     - **`investigate` Playbook**：**强制只读隔离**，在诊断清楚并获批转入 `bug`/`feature` 前严禁触碰写文件工具。
     - **`perf` Playbook**：强制先拿 Profiling / 基准测量数据，禁止无度量的猜测式“优化”。
     - **兜底动态编排 `/figure-it-out`**：当遇到跨系统大迁移或无现成窄 Playbook 匹配的模糊任务时，强制先写出可审计的专属执行计划、假设验证循环（Hypothesis Loop）与明确完成定义（DoD）。
3. **四个极具代表性的高杠杆原子技能**：
   - **`/in-your-own-words`（低成本前置对齐）**：在改任何一行代码前，强制 Agent 用直白自然语言重述“真实问题是什么、目标是什么、不改什么”，在消耗 1% Token 时就拦住 80% 的方向性误读。
   - **`/interrogate`（对抗式审讯）**：在自认写完准备交差前，拉起对抗评审专门寻找边界竞态、静默吞错与运行时隐患。
   - **`/make-bot-ui`（唤醒后台 Bot 的安全触发面板）**：用于快速生成带操作按钮的本地/内部 Web 界面以通过 Webhook 唤醒后台 Agent（源自 Grok Bot 工程实践），**内置硬安全红线：Webhook 发送端密钥与凭据必须严格驻留后端服务，严禁暴露在浏览器前端代码或对话记录中**。
   - **`/unslop`（去 AI 腔与冗余清洗）**：专门擦除 PR 描述、文档与注释中的典型 AI 套话（如 *"delve"*, *"crucial"*, *"testament"* 等）、被动语态水分与无效格式噪音，只留可核对的技术事实。

#### （2）[`poteto/noodle`](https://github.com/poteto/noodle) 与主管 Bot `Matcha`：为什么“派活的人绝不能写代码”

`noodle`（Go 编写，MIT 协议）将她在 Grok Bot 内部验证成熟的 **`Matcha` 主管模式** 抽象成了“后厨编制（Kitchen Brigade）”自治循环：

- **【公开契约】核心运行闭环**：
  1. **`Backlog` 与 `mise`（备菜快照 *mise en place*）**：系统把当前项目待办（Issues / 本地队列）、活跃任务摘要与历史执行记录编译为一份结构化快照 JSON（`mise`）。
  2. **`Head Chef / Scheduler`（主厨调度代理，对应 `Matcha`）**：主厨技能只读消费 `mise`，重述目标、划定验收标准、**按互不冲突的文件边界切分任务切片**，并将工单写入 `.noodle/orders.json`——**主厨自身写零行产品代码**。
  3. **`Line Cooks`（灶台厨师代理）+ `Git Worktree` 物理隔离**：Noodle 主循环按工单在独立的 `git worktree` 中拉起隔离的编码会话，按 Stage（规划 → 实现 → 验证 → 评审）依次执行 Markdown 技能。
  4. **`Merge`（串行归并）**：只有通过全部验证 Stage 的 Worktree 才进入串行变基与主干归并队列，配合本地 Web UI 实时观测各灶台状态。
- **【技术推断】为什么要严禁主管 Bot 写代码？**
  - 一旦同一个 Agent 既管全局拆单又下场改某一个子模块的细节，其上下文窗口会迅速被局部编译报错与栈追踪塞满（Context Pollution），丧失全局依赖视野；同时两个并行 Worker 若未在派单期划清文件所有权，合并冲突率会随并发度呈平方级恶化。

#### （3）[`poteto/how`](https://github.com/poteto/how)：用并行只读子代理隔离“读懂老代码”的上下文税

- **【公开契约】**：针对陌生或大型代码库，`how` 会先判断问题复杂度：单点问题单轮直答；跨多文件/多服务的架构问题则自动拆解为 **2–4 个正交探索维度**，**并行派生只读 Explorer Subagents** 各自检索源码后，交由 Synthesis 节点交叉对账输出资深工程师级别的架构说明（另支持 `Critique` 多模型独立挑刺模式）。
- **工程收益**：把“翻箱倒柜读 40 个文件”的数万 Token 噪音锁死在一次性子代理上下文中，主编码会话只拿到提炼后的百行精确调用链与不变量。

#### （4）[`poteto/verification-skill-example`](https://github.com/poteto/verification-skill-example) + `Playwright` + [`antithesishq/bombadil`](https://github.com/antithesishq/bombadil)：三层实证验收栈

这是整套分享中**工程价值最高、也是绝大多数团队最薄弱的环节**。为什么传统“让 Agent 补单元测试”在大规模自治下必然失灵？因为 **Agent 极擅长写出“测试逻辑与错误实现同构”的自嗨测试（单测全绿，真机按钮点不动或接口参数错位）**。Poteto 用三层互补机制封死了这条退路：

1. **第一层：项目本地验证地图（`poteto/verification-skill-example`）**
   - **【公开契约】**以 `.cursor/skills/verify-atlas/SKILL.md` 定义统一四步法：**`Launch & Doctor`（拉起全新干净实例并探活）→ `Drive`（按真实入口驱动成功、取消、报错、空状态、重启持久化五类路径）→ `Prove`（采集截图、DOM 状态、剪贴板、网络请求证据）→ `Clean Up`（清理现场）**。
   - **Token 极简切片**：不写几千行没人看的大百科，而是在 `references/features/` 下拆成 `README.md`（全量回归扫描序）+ **约 30 份短小的单模块文件**。每份文件严格只回答用户视角的 4 个问题：① 有哪些子功能；② 用户从哪点进去；③ 用 Harness 怎么驱动；④ 常见坑点与伪阳性是什么。**改哪个功能就只加载哪份文件，且 UI 变更必须在同一 PR 内同步更新对应 Feature 文件。**
2. **第二层：确定性操作与录屏存证（`microsoft/playwright`）**
   - 解决人类审批吞吐瓶颈：月合万级 PR 时，人类不可能逐行审完几十万行生成的样板代码，但**看一段 15 秒的真实操作录屏 + 关键状态断言回执**，几秒钟就能判定交互是否真的闭环。
3. **第三层：时序逻辑属性模糊测试（`antithesishq/bombadil`）**
   - **【公开契约】**：由确定性仿真测试领域的标杆公司 **Antithesis** 开源（MIT 协议，~96% Rust 高速探索内核 + TypeScript 规格层 `@antithesishq/bombadil`）。
   - **核心突破**：Playwright 脚本只能测开发者想得到的固定线性路径；Bombadil 则通过 CDP / WebDriver BiDi 连接真实页面，由 `Extractors` 提取当前 DOM/应用状态，由 `Action Generators` 自主随机/智能点击、输入、跳转以探索可达状态空间，并在每一步同步展开 **线性时序逻辑（Linear Temporal Logic, LTL）** 公式：
     - **`always(P)`（安全性不变量）**：例如“任何时刻页面不得出现未捕获异常、空白崩溃页、非法金额 `NaN` 或跨租户数据标识”；
     - **`eventually(Q)`（活性保证）**：例如“点击提交并进入 Loading 态后，有限步内必须收敛为成功回执或可恢复的显式报错，绝不永久卡死”。
   - 一旦随机动作序列撞破任一时序性质，Bombadil 自动执行 **Trace Shrinking（轨迹收缩）**，把几百步随机乱点压缩为最短可复现反例序列交给 Agent 修复。

#### （5）[`poteto/brainmaxxing`](https://github.com/poteto/brainmaxxing)：静态 Lint 管不住的“软经验”怎么防失忆、防腐烂

- **【公开契约】**：MIT 协议，用本地 Markdown 目录 `brain/`（天然兼容 Obsidian 双链图谱 `[[section/file-name]]`）充当跨会话持久记忆：
  - **严格防膨胀约束**：根目录 `brain/index.md` 规定为**纯链接路由表**；每篇笔记严格单一主题、控制在 ~50 行以内的要点列表，杜绝上千行“垃圾桶式 MEMORY.md”挤占上下文。
  - **双 Hook 自动化管道**：`SessionStart Hook` 在新会话启动瞬间自动注入 `brain/index.md`；`PostToolUse Hook` 在 `brain/` 内文件增删改后自动重建路由索引。
  - **三级认知蒸馏循环**：`/reflect`（单次会话结束提炼教训）→ `/ruminate`（跨历史对话日志挖掘单次复盘漏掉的重复挫败模式）→ **`/meditate`（定期审计整个知识库：修剪过期笔记、消解前后矛盾、提炼隐性架构原则）**。

---

## 4. 六个视角追问同一个失败与双循环架构图

按[洞察研究指南](../洞察研究指南.md) §4，我们以演讲中的真实经典事故——**“Agent 用 `setTimeout` 掩盖状态同步瑕疵，单测全绿合入，38 天内在代码库繁殖出 183 个克隆体并在并发下暴雷”**——作为贯穿反例，对照 Poteto 软件工厂与 Cognitive 的六层防线：

### 4.1 Poteto 软件工厂内/外双循环架构图（含证据锚点）

```mermaid
flowchart TD
    HUMAN["人类工程师 / 领域负责人<br/>定架构边界 · 审录屏实证 · 批高危域"]
    LEAD["外循环调度脑 · Matcha / poteto/noodle (E01)<br/>只读 mise 快照 -> 拆无冲突切片 orders.json<br/>铁律：主管写零行产品代码"]
    WT["隔离执行沙箱 · Git Worktree Line Cooks (E01)"]
    ROUTER["内循环路由 · pstack /poteto-mode (E02)<br/>22 套 Playbook + /in-your-own-words + 分级模型预算"]
    HOW["架构探路 · poteto/how (E03)<br/>2-4 路并行只读 Explorer Subagents"]
    VERIFY["实证验收层 (E04 + E05 + E06)<br/>1. verification-skill-example 模块功能卡<br/>2. Playwright 真实驱动与操作录屏<br/>3. Antithesis Bombadil LTL 时序属性探索"]
    LINT["环境免疫层 · 167 条自定义静态 Lint + 删死注释"]
    BRAIN["跨会话记忆 · poteto/brainmaxxing (E07)<br/>brain/index.md + /reflect /ruminate /meditate"]
    GATE{"安全与合并门禁<br/>1. 无实证录屏禁合<br/>2. 单 Bug 单 PR<br/>3. Auth/Billing 强制人审"}
    MAIN["主干分支串行归并 · Land the Stack"]

    HUMAN -->|"目标与高危审批"| LEAD
    LEAD -->|"派发隔离工单"| WT
    BRAIN -.->|"SessionStart 注入索引"| ROUTER
    WT --> ROUTER
    ROUTER -->|"陌生模块只读探索"| HOW
    HOW -->|"合成架构上下文"| ROUTER
    ROUTER -->|"编码完成后强制触发"| LINT
    LINT -->|"通过静态约束"| VERIFY
    VERIFY -->|"输出录屏 + 最小反例归零"| GATE
    GATE -->|"低风险且实证齐全"| MAIN
    GATE -->|"触碰 Auth/Billing 或异常"| HUMAN
    VERIFY -.->|"发现新型错误模式"| LINT
    VERIFY -.->|"非静态经验蒸馏"| BRAIN
```

### 4.2 六视角追问同一失败

| 视角 | 核心追问 | Poteto 软件工厂的拦截产物 | Cognitive 现有体系的对应防线与产物 |
|---|---|---|---|
| **1. 元模型**<br>（定义与版本） | 系统如何声明“什么是合法工作流、什么是被禁止的代码/模型结构”？ | `pstack` 的 22 套 Playbook 步骤模板、`pstack-models.mdc` 角色模型映射，以及 167 条 AST 级 Lint 规则定义 | [schema/types.go](../../core/ontology/schema/types.go) 元模型类型系统、[check_layout.py](../../core/scripts/check_layout.py) 退役包与标识符黑名单、[testing/specs/invariants.yaml](../../core/testing/specs/invariants.yaml) 规格元模型 |
| **2. 数据集成**<br>（上下文来源与保鲜） | Agent 读取的上下文从哪来，何时过期成为误导源？ | **砍掉 98% 陈旧注释（`65,824 → 1,227`）**，`noodle` 每次重新编译 `mise` 实时快照，`brainmaxxing` 用 `/meditate` 定期修剪过期笔记 | 代码/契约/测试与已采纳 ADR 为唯一事实源；`old_argue/` 物理隔离封存并禁止跨界导入；运行态严格区分 `as_of` 有效期与实时源 |
| **3. 本体**<br>（对象与切片关系） | 任务、功能模块、代码文件与验证资产之间是什么映射关系？ | `verification-skill-example` 建立 **`Feature 卡 ↔ 用户入口 ↔ 驱动命令 ↔ 常见坑点`** 的模块化映射，随 PR 同生共死 | `功能架构设计 ↔ AC 验收标准 ↔ T01-T12 / INV-01-INV-11 ↔ 正反测试代码锚点 ↔ ledger.json 功能编号与依赖图` 五级强绑定 |
| **4. DDD 领域驱动设计**<br>（状态变更裁决权） | 谁有权拆单、谁有权改工作区、谁有权批准高风险域合并？ | `Matcha`/`Head Chef` 只拆单不写码；`Line Cook` 只改独占 Worktree；**登录与支付（Auth & Billing）合并权物理锁死给人类** | 研发侧：主检出保留脏工作区保护，`make check` 统一门禁；产品侧（`OP.09`/`RT.12`）：**AI 零直写（`INV-04`）**，权威业务宿主核验当前任职与 `Checker ≠ Maker` 异人终审 |
| **5. LLM 边界**<br>（模型能做什么、不能做什么） | 模型在哪里发挥创造力，在哪里必须让位于确定性程序？ | 模型负责意图复述、假设推演、探索子代理汇总与写实现；**风格约束交由静态 Lint，时序不变量交由 Rust 引擎 Bombadil，绝不靠 Prompt 祈祷“别写 `setTimeout`”** | **模型可替换（`INV-08`）与断 AI 可用（`INV-09`）**：金额分（`money_fen`）、互保环检测、抵质押率核定 100% 由确定性 Go/CypherLite 内核完成，模型仅产出候选提案与证据摘要 |
| **6. Harness 运行控制**<br>（如何复现、对抗与追查） | 当单测全绿但交互隐藏竞态时，如何主动炸出故障并留痕？ | `bug` Playbook 强制先复现红灯；Playwright 录屏留存视觉证据；**Bombadil 用 LTL `always`/`eventually` 随机遍历 UI 状态空间并做 Trace Shrinking** | 23 套 `verify-*.mjs` 零前端模拟拉起真 Go 服务 + 真 Postgres 跑 Chromium；`make eval` 确定性评测套件防缩水门禁（`TestLostSuiteCannotShrinkTheGate`） |

---

## 5. 双向深度对标 Cognitive：研发 Harness 吸收什么，企业 Agent OS 警惕什么？

### 5.1 维度一：对标 Cognitive 研发工程底座（`core/` Engineering Harness）

将 Poteto 七件套与 Cognitive 当前工程基线逐项比对，结论非常清晰——**我们在“静态边界封杀”和“后端/契约不变量追溯”上已经走在同一条高标准路线上，甚至在领域不变量（`INV-01–INV-11`）和正反成对测试强制门禁（`T02`）上比通用互联网团队更严密；但在“前端交互验证地图化”、“UI 时序状态空间探索”和“多模型对抗审校标准化”上存在三个可直接提效的缺口。**

| 对照维度 | Cognitive 当前基线（已实现） | 对标 Poteto 七件套的诊断 | 建议决策（采用 / 试点 / 拒绝） |
|---|---|---|---|
| **防止 Agent 模仿旧脏代码** | [check_layout.py](../../core/scripts/check_layout.py) 已封杀 `old_argue`、`fde/runtime`、`aip/action` 等退役包及数十个前后端退役 DTO/API 标识符，配 3 万字节自测 `test_check_layout.py` | 与 Poteto “清剿错误样本 + 167 条自定义 Lint”完全同构；但仓库部分老视图与历史文档过渡期注释仍可能干扰 Agent | **采用（强化）**：每次修补具有传染性的反模式（如裸 `float64` 金额、绕过统一导航栏、静默 `catch {}` 吞错），同步在 `check_layout.py` 或前端 Lint 增加静态阻断，并顺手删净废弃过渡注释 |
| **面向 Agent 的浏览器实证验证地图** | `core/scripts/verify-*.mjs` 已有 **23 套高含金量真后端 Playwright 脚本**（如 [verify-logic-review.mjs](../../core/scripts/verify-logic-review.mjs)），但散落在脚本目录中，缺少按页面/业务域切分的轻量操作索引 | 每次改前端页面时，Agent 要么不知道该跑哪套 `verify-*.mjs`，要么直接通读上百行 `.mjs` 脚本浪费上下文，且缺少统一录屏/截图归档约定 | **优先试点（借鉴 E04 `verification-skill-example`）**：不为全仓建臃肿大文档，而是围绕核心工作台（本体管理、数据与连接、场景传导画布、评测中心、授信尽调）整理轻量模块化验证卡（入口路由、对应 `verify-*.mjs` 命令、必测正反交互路径、截图/Trace 输出路径） |
| **复杂画布与异步 UI 的竞态检测** | 现有 `verify-*.mjs` 均为预设固定步骤的线性脚本（Happy Path + 少量指定拒绝路径） | Cognitive 前端包含大量复杂有状态交互（如四阶场景传导设计画布 `SceneConductionDesigner`、本体版本 AST Diff 回滚、关系图展开），固定脚本极难穷举连续快速点击与异步请求交错下的 UI 状态死锁 | **局部试点（借鉴 E06 `antithesishq/bombadil`）**：在独立开发验证任务中试用 `@antithesishq/bombadil`，为高复杂度视图编写 3–5 条核心 LTL 不变量（如 `always` 无控制台未捕获错误、无 `NaN`/`undefined` 渲染、切换租户/案件后面包屑与详情 ID 严格一致；`eventually` 加载骨架屏有限时间内必消退），**不阻塞日常秒级 `make check`，作为夜间/发版前深度探索门禁** |
| **工作流技能包（`pstack` 60 Skills）** | 仓库已有强约束 `AGENTS.md`（分层工程规则 + 台账同步 + `make progress-check`），且本地环境已配置 `codex-subagent`、`pangu-gateway` 等多模型评审能力 | 若将 `pstack` 60 个通用 Skill 整包塞进工作区，会与 `cognitive` 特有的台账规范、不变量规格（`T01–T12`）及提交策略产生规则冲突与注意力稀释 | **拒绝整包照搬，精选 3 项原语内化**：① 动刀前先做 `/in-your-own-words`（意图与不改边界复述）；② Bug 修复强制 **先写/跑出失败复现再改代码**（对齐 `T10`）；③ 复杂架构变更在提交前用独立模型子代理做 `/interrogate` 对抗挑刺 |
| **跨会话经验记忆（`brainmaxxing`）** | 正式决策入 `core/docs/adr/` 与架构文档，跨窗交接入 `core/docs/handoff/` | `brainmaxxing` 的 `/reflect` + `/meditate` 适合开发者**个人本地环境**防踩重复环境坑，但若未经人工复核自动写进团队共享规则，会把某次偶发 Debug 错觉固化成伪定律 | **严格划界**：个人草稿记忆可留本地非入库目录；**凡进入仓库影响全体 Agent 的规则，必须经人工审定后转化为可执行脚本（`check_*.py` / Go Test）或正式架构文档** |

---

### 5.2 维度二：对标 Cognitive 产品架构（Enterprise Agent OS 为什么不能照搬代码工厂的“乐观落栈”）

把 Poteto 软件工厂放到 Cognitive 的 **[Enterprise Agent OS](2026-12-20-enterprise-agent-os/README.md)**、**[评测中心与发布门禁（`AI.15`）](../../core/docs/architecture/平台/交付/04-评测与发布门禁.md)** 与 **[企业组织、岗位与工作项（`OP.09`）](../../core/docs/architecture/05-本体/18-企业组织、岗位与工作项.md)** 坐标系下审视，可以得到一条极其重要的产品边界结论：

**Poteto 软件工厂的组织拓扑与 Cognitive 高度同构，但它作用的物理介质是“可随时分支与回滚的 Git 代码树”；而企业业务运行态作用的物理介质是“带外部法律效力、资金敞口与人事权责交接的真实业务账本”。**

| 核心机制对比 | Poteto 代码软件工厂（Git 介质） | Cognitive 企业业务操作系统（Operational Ontology 介质） | 对 Cognitive 产品设计的启示 |
|---|---|---|---|
| **协调与执行分离** | `Matcha` / `noodle` 主厨只读 `mise` 拆单，Line Cooks 在临时 `git worktree` 写码，死掉重开零成本 | `OP.09` 区分 **`Business Runtime`（谁负责、等什么）**、**`Logic Runtime`（确定性计算）** 与 **`Agent Runtime`（受控工具探索）** | **高度同构，验证了分层正确性**：不能让探索型 Agent 兼任流程状态机裁判；但业务工作项（如押品复核 `W17`）绑定具名在岗责任人，**复核人老周调岗换小陈时，绝不能像重启 Line Cook 一样沿用旧提案 `P1`，必须封存旧依据、重验重送 `P2`** |
| **容错定律与回滚代价** | 允许夜间自动合入低风险 PR，靠 **`~0.5%`（`1/200`）事后 `git revert`** 兜底，无外部客户损失 | 已发给客户的八折报价单、已放款的授信批复、已向外部系统发出的 `Writeback Webhook` **无法靠 `git revert` 抹除法律承诺** | **物理鸿沟（严禁跨界照搬）**：代码工厂的自治落栈模式在 Cognitive 产品版图中**只能放进 `Forge`（研发态沙箱改软件/改规则草稿）**；进入 `Workspace` 办真实业务时，必须经过权威业务宿主的实时资格重判、幂等回执与具名审批 |
| **验收取证颗粒度** | 不信单测“200 OK”，强制要求 Playwright 真实交互录屏 + Bombadil 状态空间属性检验 | `AI.15` 评测中心明确划分 **L1 函数规则 → L2 AIP Logic → L3 技能/智能体 → L4 应用/Journey** 四级独立取证，拒绝只看最终报告总分 | **方法论相通**：评测中心后续演进 L3/L4 应用级验收时，同样应支持保留“工具实际请求回执 + 关键页面状态快照/轨迹回放”，并引入针对业务状态机的反例属性检验（如串案、撤权泄露、截断误判） |
| **经验向制度的晋升** | `setTimeout` 事故后人工提炼为 167 条静态 Lint；模糊经验先放 `brainmaxxing` 经 `/meditate` 修剪 | `Enterprise Agent OS` 明确规定**“把经验和制度分开管理”**：一次成功只是样本 → `Evolution` 限时对照试验 → 有权负责人批准后才在 `Studio` 发布为受管规则版本 | **完全一致**：严禁企业业务 Agent 在夜间“自我学习、自动修改授信或折扣规则上线”——Agent 只能沉淀候选改进提案并附分母、时段与反例证据，制度发布权永远归属 `Studio` + 发布服务具名批准 |

---

## 6. 最小对照实验设计与一页研究卡

### 6.1 研发 Harness 最小验证实验（待在独立研发分支执行）

为客观检验引入 **“模块化功能验证卡（借鉴 `verification-skill-example`）+ Bombadil 时序不变量探索”** 是否真能比现有“跑 `vue-tsc` + 单元测试”多拦住真实交互缺陷，设计如下最小对照实验（两组共用同一批前端视图改动，只改变验收门禁条件）：

| 实验注入故障（模拟 Agent 典型伪完成） | 对照组：仅运行 `make web-check`（`vue-tsc` + TS 单测） | 实验组：`make web-check` + 模块功能验证卡驱动 Playwright + Bombadil 3 分钟 LTL 探索 | 核验依据 |
|---|---|---|---|
| **样例 1（正常改动）**：在场景视图画布新增合法字段筛选按钮并正确绑定后端 API | 通过 | 通过，自动产出 15 秒操作录屏/截图与零违规报告 | 确认新门禁不对合法改动制造误报阻塞 |
| **样例 2（按钮假死/事件未挂载）**：组件编译类型全对、Composable 单测全绿，但模板层弹窗遮罩拦截点击导致提交按钮实际点不动 | **漏检放行**（类型与纯函数单测均无感知） | **阻断**：验证卡 `Drive & Prove` 阶段真实点击超时并截获遮罩现场 | 核对阻断退出码非零及失败截图定位耗时 |
| **样例 3（快速连续切换竞态）**：在两个授信案件/本体版本间连续快速来回点击切换 5 次，早发晚到的异步响应覆盖当前视图导致“标题是 B 案、明细显示 A 案” | **漏检放行**（固定线性慢速脚本只点一次，难以撞出异步交错） | **阻断**：Bombadil 随机快速点击序列触发 `always(headerCaseId === detailCaseId)` LTL 违规，并收缩出 3 步最小复现路径 | 核对 Bombadil 输出的最小反例动作序列能否 100% 稳定复现串案渲染 |
| **样例 4（传染性坏味道）**：Agent 为等待 DOM 渲染硬编码 `setTimeout(..., 500)` | **漏检放行** | **阻断**：自定义静态规则检出未登记的硬编码延迟魔法数并提示改用显式状态信号 | 核对静态检查报错信息是否直接给出合法替代写法 |

**采用判据**：若实验组能稳定拦截样例 2–4、对样例 1 零误报，且单模块增量验证总耗时控制在本地可接受窗口（如增量功能卡 `< 60s`，发版前 Bombadil 探索 `< 3min`），则正式将核心工作台“模块化验证卡”纳入 `core/scripts/` 研发手册；若维护功能卡的漂移返工耗时超过其拦截的 UI 返工收益，则退回仅保留现有 23 套核心 `verify-*.mjs`。

---

### 6.2 可复制的一页研究卡

~~~text
主题 / 日期 / 研究者 / 复核人：
  Lauren Tan (@poteto)「软件工厂」与七大开源仓库一手拆解及 Cognitive 双域对标 / 2026-12-30 / Antigravity & Andrew / 待团队交叉复核

要做的决定 / 可选方案 / 当前基线：
  1. 研发侧：在现有 make check + 23 套 verify-*.mjs 基础上，选择性吸收模块化验证地图、Bombadil LTL UI 属性探索与 pstack 核心路由原语，拒绝整包导入 60 个通用 Skill。
  2. 产品侧：明确将“Git Worktree 自治并发 + 事后回滚兜底”严格限定在 Forge 研发沙箱，禁止跨界套用到 Workspace / Business Runtime 的真实业务承诺执行。

使用者 / 场景 / 失败代价：
  - 研发者使用多 Agent 高频迭代 Cognitive 前后端：若缺上下文免疫与实证验收，坏模式（如 setTimeout / 吞错 / 伪测试）会在数周内跨模块繁殖，或出现“单测全绿、页面点不动/异步串案”。
  - 企业客户使用 Cognitive 委托 AI 协办尽调与审批：若错把代码工厂的“乐观先合、0.5% 事后回滚”搬进业务运行态，将造成不可撤回的越权承诺与责任链断裂。

一手证据索引（采集时间：2026-12-30）：
  - E00（一手演讲与手册）：Lauren Tan, "All Code Is Slop (Except Mine)", AI Engineer CODE Summit (2026-11) & https://poteto.fyi —— 披露 SpaceX/xAI Grok Bot 团队 6–10 月月合 PR 809→10,926、独立月贡献者 15→227、个人月合 685→3,127、回滚率 ~0.5%、setTimeout 38 天繁殖 183 处、注释 65,824→1,227、自定义 Lint 7→167。
  - E01（外循环编排）：https://github.com/poteto/noodle （Go, MIT）—— Head Chef 读 mise 快照派单 orders.json + Git Worktree 隔离 Line Cooks + 串行归并。
  - E02（内循环技能栈）：https://github.com/cursor/plugins/tree/main/pstack （Markdown Skills/Rules, MIT）—— ~60 技能、/poteto-mode 22 套 Playbook、/setup-pstack 多模型角色预算分层、/in-your-own-words、/interrogate、/make-bot-ui（强制密钥驻留服务端）、/unslop。
  - E03（并行架构探路）：https://github.com/poteto/how （MIT）—— 复杂问题拆 2–4 个视角并行跑只读 Explorer Subagents 汇总与挑刺。
  - E04（验证地图样板，纠偏热帖伪造词“Verific”）：https://github.com/poteto/verification-skill-example —— Launch & Doctor -> Drive -> Prove -> Clean Up 四步法 + references/features/ 按需读取功能卡。
  - E05（浏览器驱动与录屏）：https://github.com/microsoft/playwright （Apache-2.0）—— 真实 UI 交互驱动与视频/Trace 视觉审批凭证。
  - E06（UI 时序属性测试）：https://github.com/antithesishq/bombadil （Rust + TypeScript, MIT）—— 基于 LTL（always / eventually）自主探索 Web/TUI 状态空间并执行 Trace Shrinking 收缩最小反例。
  - E07（跨会话持久记忆）：https://github.com/poteto/brainmaxxing （Markdown/Obsidian + Hooks, MIT）—— SessionStart/PostToolUse 自动维护 brain/index.md 路由表，配 /reflect、/ruminate、/meditate 防腐烂蒸馏。

公开契约与适用条件：
  - E01/E02/E03/E06/E07 均为 MIT 许可，E05 为 Apache-2.0，无商业传染条款限制；但万级 PR 战绩高度依赖短切片 Stacked PR 口径、内部定制 CI/部署底座及 167 条针对自身代码库打磨的专属 Lint。

推断 / 替代解释 / 还缺的证据：
  - 推断：软件工厂吞吐暴增的真正杠杆是“低认知负担的人类终审（15 秒录屏替代千行代码走查）+ 零冲突切片派单 + 坏样本零容忍清剿”。
  - 替代解释：10,926 PR/月中有相当比例属于极细粒度 UI/文案/机器人规则微调，在强一致性内核（如分布式存储或金融账本内核）中单变更天然不可无限切碎，PR 绝对数不会同比例放大。
  - 还缺的证据：Bombadil 在大型复杂 Canvas/Vue3 组件树（如 Cognitive 场景传导画布）上的状态提取器编写成本与 3 分钟探索覆盖率，需经 §6.1 本地实测确认。

六个视角摘要：
  元模型（Playbook + AST Lint 禁令） / 数据来源（清剿 98% 死注释防模仿污染） / 对象关系（Feature 卡与代码同 PR 绑定） / 决策权（主厨不写码、Auth & Billing 锁死人审） / 模型边界（模型探索与编码，静态规则与 LTL 引擎守不变量） / 失败验证（先复现红灯 + 录屏存证 + Bombadil 反例收缩）。

结论：
  - 研发侧【选择性试点】：吸收“模块化功能验证卡 + 坏味道转静态检查并清剿旧样本 + 动刀前复述与跨模型对抗审校”，在复杂前端视图小范围试用 Bombadil；不整包引入 pstack 60 技能，不将未经人审的 Agent 自省笔记自动入库。
  - 产品侧【严守边界】：软件工厂自治范式归入 Forge 研发态；Workspace / Business Runtime 坚持权威业务宿主实时资格重判、具名交接重验与异人终审。

什么结果会推翻结论：
  1. 若 §6.1 实测表明模块化验证卡维护成本高于漏检返工成本，或 Bombadil 对复杂 Vue3 工作台误报率过高，则放弃引入额外前端探索层；
  2. 任何声称可在无幂等补偿、无实时资格重判条件下将“事后 Revert 自治循环”用于对外金融/商务承诺的方案，一旦在双案隔离或撤权交接反例中产生越权外部回执即予否决。

负责人 / 下次复查日期：
  Cognitive 架构与工程组 / 完成前端核心工作台验证卡与 Bombadil 最小对照实验后复查
~~~
