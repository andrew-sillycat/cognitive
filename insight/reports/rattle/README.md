# Rattle 如何保证受检逻辑与执行逻辑一致，Cognitive 可以借鉴什么

**决策建议**　先给高影响的确定性 Logic 增加独立的业务验收，再让一次实际执行说明它读了哪些证据。暂缓跨请求缓存、通用证明语言和执行引擎替换。

一名客户经理提交尽调，业务约定“金额超过 100 才追加复核”。如果把大于写成大于等于，输入仍是整数，输出仍是布尔值，规则可以正常发布和运行。到了 100，客户却多走一道流程。反过来把阈值写成 101，恰好在 101 漏掉复核。这里的数字是合成示例，不代表银行制度。

在 Cognitive 实际运行时测试了四个实现、每个 201 个输入。四个版本全部激活，804 次执行全部完成。两个故意写错的版本分别只在 100 和 101 偏离独立标准。另一个分支实验里，两个结果同为真，版本依赖相同，却只有一次调用了金额规则。**发布时要问“这个实现遵守哪条业务约定”，运行后要问“这次结果依据什么”。两者需要不同的证据。**

研究位置与边界：Rattle 固定在 [3237c1496](https://github.com/anthropics/rattle/tree/3237c1496bb7566637d2bacf51c67d8c984d4e56)，下文 Rattle 源码链接固定到该版本。Cognitive 基于 20642124 的本地工作树。LogicRuntime 与 logicassets 对照文件没有本地差异。案件封存与部分模型检查包含本地未提交变更，单独标注。本文是研究提案，未修改产品行为。

## 1　顺着一个真实程序理解架构

Rattle 是带证明的系统编程语言。AnTT 是书写和检查约定、证明的系统。x86-model 描述处理器和 Linux 进程行为。三者分别解决“程序做什么”“为什么可以相信这个结论”“可执行文件运行在哪个世界”。源码入口见 [项目总览](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/README.md) 和 [Rattle 构建说明](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/README.md)。

### 1.1　先定义可观察的结果

看 [exprc 的入口](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/examples/exprc/src/lib.rt#L24-L37)。这个例子本身就是一个小编译器，有两条路径。

- 解释器求表达式的值，转成文本并追加换行，结果必须等于规格中的解释函数。
- 编译器调用 evaluate 和 link 生成一串字节。约定要求运行这些字节后打印的文本等于同一解释函数的结果。两条路径不必逐条执行相同指令。

这里容易漏看两处。第一，[Prints 定义](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/examples/exprc/specs/Process.antt#L96-L109)要求启动配置有效、允许写和退出、标准输出可用，并以写操作成功为前提，检查输出轨迹和退出码 0。第二，[顶层证明](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/examples/exprc/proofs/Compile.antt#L11-L18)组合求值、解引用和链接已有的结论，复杂性留在各子模块。顶层证明短，不代表系统假设少。

**对 Cognitive 的启发**　即使规则、表达式、Python、编排图都返回了 true，也要先定义 true 的含义。建议将“需要追加复核”“已提交复核请求”“外部系统已受理”分成三个可观察结果，各自有独立的检查条件。运行成功只说明执行过程完成。

### 1.2　从源码走到最终字节

| 阶段 | 源码中做了什么 | 审查时不能省略的部分 |
| --- | --- | --- |
| 前端 | [query.rt](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/compiler/driver/src/query.rt#L298-L315) 将批次组织成查询。请求 MIR 时进入 [front.rt](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/compiler/driver/src/front.rt#L31-L119)，[passes.rt](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/compiler/driver/src/passes.rt#L90-L133) 处理函数体细化和借用检查 | MIR 是供后续处理的中间程序。表层源码到 MIR 的翻译正确性属于信任假设，证明了错误翻译的程序也可能答非所问 |
| 契约 | [Contracts](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/compiler/proving/prover/src/contracts.rt) 读取函数头、规格及下游契约，形成其他编译单元可引用的接口 | 调用方依赖公开承诺。接口不变可以减少跨模块重检，本模块实现仍要重新验收 |
| 局部证明 | [Theorem](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/compiler/proving/prover/src/theorem.rt#L171) 在被调用方满足契约的条件下证明本模块的函数。借用检查可生成部分证明，其余交给策略或手写证明 | 生成过程可以复杂。检查程序负责拒绝空缺和未经允许的假设，见 [AnTT 项目检查](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/compiler/antt/src/project.rt#L592-L610) |
| 类型与组合 | [四阶段说明](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/compiler/proving/prover/src/lib.rt#L4-L15) 将 MIR 类型与静态数据装载单列。[check_program](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/compiler/proving/prover/src/verdict.rt#L64-L126) 核对定义归属、缺失项、层级和处理器条件，生成全程序命题并检查 | 单个模块分别通过不能替代组合检查。重复定义、依赖缺失和目标环境不符仍要拒绝 |
| 最终裁决 | [CLI](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/compiler/cli/rattle/src/proofs.rt#L511-L545) 检查汇编引用、列出接受的公理和限制。[proved.rt](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/compiler/cli/rattle/src/proved.rt#L100-L169) 使用裁决里的 MIR、入口、汇编和运行配置构造执行程序 | 最值得移植的一点是构建直接消费裁决所指的对象。若验收后重新读取可编辑草稿，就丢失这项保证 |

[后端](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/compiler/backend/README.md) 有开发模式的快速生成器、O3 优化生成器，以及能接手部分函数的基线生成器。三者共享调用约定、链接器和同一个正确性目标。允许放弃一次优化，不代表可以放弃行为约定。严格模式还可拒绝优化回退。对 Cognitive，只有另一个实现已经通过同一业务验收、且权限和副作用相同，才有资格做替代执行。模型超时绝不能自动变成“规则未命中”。

### 1.3　信任边界决定哪些话可以说

[后端定理](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/compiler/backend/refinement/README.md)关心目标机器的公平执行与 MIR 执行的对应，包含线程发出的系统调用、请求和响应顺序以及结束方式。前提包括 MIR 无故障，并排除外部代码等情况。它不证明时延、资源充足、现实磁盘状态或业务意图。栈溢出在模型中有特殊处理，仍需实际运行确认程序能取得进展。

[威胁模型](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/docs/THREAT_MODEL.md)还列出了前端、语义定义、AnTT、缓存、编译驱动和构建过程。编译器用自身语言实现，借助 AnTT 自举，并对最终两次优化构建做字节比对。实际使用的编译器二进制仍属于需要信任的部分。上游声明项目是未维护的研究预览，目标为 x86-64 Linux。本研究不建议将其引入线上依赖。

对应到业务，源文件到结构化事实就是一处需要独立核对的翻译。年报写“万元”，抽取时漏掉单位，下游即使逐步计算正确也可能给出错误结论。应保留原文位置、主体、期间、币种、单位、规范化值和核验状态。大模型可以提出候选事实，不能靠再输出一段解释取得批准。

## 2　两个层次的依赖记录

### 2.1　AnTT 判断过程中究竟读了什么

[Judge](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/antt/docs/kernel/judge.md) 检查已经构造完成的项，结果可区分通过、不通过、超过资源限制。[check.rs](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/antt/kernels/judge/src/check.rs#L577) 分开推断类型和在给定类型下检查。[reads.rs](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/antt/kernels/judge/src/reads.rs#L16-L32) 区分接口、定义体、原生运算等读取。这里讨论的是独立内核组件，不能据此断定所有构建配置都只使用这一个内核。

实际运行的 [door.rs 测试](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/antt/kernels/judge/tests/door.rs#L679-L697) 给出了有用的反例。一个函数只选第一个参数。判断结果时，第二个参数的类型被看过，但它的定义体没有展开。测试明确检查这个差别。类比尽调，流程可能检查“财报字段的格式”，却没有用某张财报的金额作出判断。审计时不能把格式检查写成采用了这张财报。

### 2.2　Rattle 编译器如何决定重算

这是另一套机制。[查询引擎](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/compiler/engine/src/lib.rt#L4-L20)按需构建结果。[Reader](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/compiler/engine/src/reader.rt#L20-L45) 记录读取顺序。缺少上游结果时返回 Pending，待依赖就绪再执行，避免沿调用栈无限嵌套。绕过 Reader 的读取不会自然进入日志。

1. [Memo](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/compiler/engine/src/memo.rt#L22-L65) 分开记录值最后变化的版本 changed_at 和上次验证有效的版本 verified_at。
2. [check_reads](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/compiler/engine/src/update.rt#L105-L150) 按旧读取顺序检查。依赖尚未就绪时按预取情况等待或重跑。发现较新的依赖变化就重跑，旧路径后面的依赖可能已不需要。
3. 重跑后，只有 [is_unchanged 的契约](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/compiler/engine/src/rules.rt#L29-L38) 允许旧值继续代表新值时，才停止向下游传播。[编译器自己的实现](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/compiler/driver/src/query.rt#L282-L292) 只对部分键识别相同，其他情况保守返回 false。

[规范](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/compiler/engine/specs/Build.antt#L4-L26)要求结果属于从头构建允许的结果集合。存在多个合法答案时，这比逐字相等弱。[表格测试](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/compiler/engine/tests/spreadsheet/src/tests.rt#L57-L137)覆盖值未变停止传播、切换间接引用、局部环等。源码明确把重算量、进度和环的局部性列为测试性质。本次只读了这些 Rattle 测试，未执行它们。

**业务应用的关键差异**　同一张年报重新上传，金额没变，计算可以沿用。文件版本或复核人变化时，旧核验结论不能自动沿用。至少分开“计算值是否等价”和“当前证据是否仍获授权”。如果无法可靠区分，就重新计算和复核。

## 3　Cognitive 已经有多少基础

以下沿 Logic 资产的实际入口，不把所有叫 Logic 的服务当作同一条路径。

| 现有机制 | 已核实的行为 | 能回答和不能回答的问题 |
| --- | --- | --- |
| [激活入口](../../../core/platform/transport/handlers_logic_execution.go#L83-L108) → [Activate](../../../core/aip/logicruntime/runtime.go#L257-L266) → [SetActive](../../../core/foundry/logicassets/runs.go#L19-L46) | 按空间、标识、版本取不可变定义，prepare 通过后以期望修订号更新活动指针。竞争失败返回冲突 | 能拦过时更新。本路径没有将一套独立的业务样例与候选版本比对 |
| [compile](../../../core/aip/logicruntime/runtime.go#L84-L180) 和 [端口校验](../../../core/aip/logicruntime/value_bindings.go) | 检查端口、标量、表达式引用、规则运算符、输出约束等。对未接入执行器的证据约束会拒绝 | 已有类型和局部约束，无需另建一套类型系统。单看输入和输出各自合法无法推出二者关系符合制度 |
| [prepare](../../../core/aip/logicruntime/graph.go#L73-L121) 和 [子调用](../../../core/aip/logicruntime/graph.go#L172-L244) | 递归准备固定版本的子逻辑，检查循环、深度、分支出口、调用参数和依赖。代码执行器还检查镜像摘要和校验调用 | 现有 plan 是合适的检查位置。没有理由先设计一门通用中间语言 |
| [RunPinned](../../../core/aip/logicruntime/runtime.go#L272-L332) 和 [OSDK 调用](../../../core/aip/osdk/runtime.go#L291-L310) | 根版本必须仍处于活动状态，指定版本不符返回冲突。再次准备计划后执行。OSDK 核对完成状态、版本和布尔输出 | 指定版本是对当前活动版本的要求。它不等于任意历史版本回放，也不保证同版本看到同一批外部事实 |
| [Impact](../../../core/aip/logicruntime/impact.go#L22-L35)、[Run 结构](../../../core/foundry/logicassets/runs.go#L48-L71)、[执行轨迹](../../../core/aip/logicruntime/graph.go#L341-L425) | 影响分析涵盖草稿和历史引用。Run.Dependencies 是准备时的依赖。Trace 记录实际节点，子调用细节放在 Detail 字符串中 | 已能区分计划和执行。缺少的是供机器稳定读取的字段级来源、分支选择及数据快照，不应解析展示字符串充当证据 |
| [对象集合解析](../../../core/foundry/objectset/service.go#L101-L115) 和 [countMembers](../../../core/aip/logicruntime/objectsets.go#L17-L42) | 按修订找到定义，再调用当前读取器 Count。上下文中的计数缓存以集合和修订为键 | 定义版本只说明怎样取数。若未另行固定读取快照，不能凭它重建过去的成员数，也不能直接扩展为跨请求缓存 |

还有两条边界需要保留。

- [推理试跑](../../../core/aip/logic/dryrun.go#L429-L475)在本地工作树中有从回答取判断、记录复核标记，并在特定条件下截取输入片段的逻辑。它和上表的 LogicRuntime 是不同路径。片段便于阅读，无法单独证明结论来自被授权文件的指定位置。
- 本地未提交的 ontology/operational/case_guard.go 第 54 行起已核对案件、材料类型、有效期、复核人和内容摘要。[封存协调器](../../../core/ontology/operational/coordinator.go#L299-L340)的本地版本在 SealCaseAtomic 内再次核对当前模型和材料。此处是可复用的设计先例，不代表远端已经上线，也没有证据表明该封存流程已经自动消费 Logic 运行记录。

## 4　两组实测

[实验源码](threshold_test.go.txt)用 Go overlay 将临时测试文件映射到现有包。每组新建独立 SQLite，直接调用 SaveDraft、SaveVersion、Activate 和运行接口。没有写产品数据库，没有调用模型或客户服务。

### 实验 A　给同一业务规格换实现

独立标准为整数 n 满足 n > 100。范围为 0 到 200，全量枚举。调用 RunPinned，persist 为 false。所有版本声明相同的必填 Integer 输入和 Boolean 输出。

| 实现 | 激活 | 完成 | 与标准不同的输入 | 业务影响 |
| --- | --- | ---: | --- | --- |
| 规则 gt 100 | 成功 | 201 | 无 | 对照 |
| 表达式 n > 100 | 成功 | 201 | 无 | 对照 |
| 表达式 n >= 100 | 成功 | 201 | 100 | 多复核一次 |
| 规则 gt 101 | 成功 | 201 | 101 | 少复核一次 |

只测试 99 和 102，四个实现都会通过。即使把前两个实现相互比较，也可能漏掉两者都误读制度的情况。因此边界样例应由业务负责人确认，不能从待测条件自动生成期望值。这验证的是验收覆盖范围，不能把两个刻意写错的版本当作已发现的线上事故。实验 PASS 表示成功复现预期差异。

### 实验 B　相同的答案来自不同路径

父图的真分支调用 limitcheck@1.0.0，假分支直接使用 fallback。固定 amount=101、fallback=true，使用持久化的 Run。

| enabled | 输出 | Run.Dependencies | Trace 中 logic 调用数 |
| --- | --- | --- | ---: |
| true | true | limitcheck@1.0.0 | 1 |
| false | true | limitcheck@1.0.0 | 0 |

准备两个分支是正确行为，哪怕未选分支也要能执行。要回答“本次是否依据该规则”，就得看运行证据。即使事后两个分支都返回 true，解释、责任主体和变更影响也可能不同。特别注意，实验 B 证明的是子调用路径不同，没有测量底层数据库读了哪些列。

## 5　最小实施方案

### 第一步　先让高影响规则带着验收结果激活

以金额阈值为试点。只处理无外部副作用的简单条件和表达式。沿用已有 Definition、不可变版本和 plan。把以下内容放在版本外的独立验收记录，避免修改已发布版本。

| 责任方 | 维护内容 | 拒绝或转人工的情况 |
| --- | --- | --- |
| 业务负责人 | 制度条款标识、适用客户和期间、字段单位、正例、反例、边界及缺失值处理 | 来源过期、单位不明、未批准 |
| 验收执行器 | 读取指定候选版本，通过 prepare 后用 executeTrace 在隔离输入上运行。记录期望、实际、失败步骤和最小反例 | 输出不符、异常、缺少必要样例、执行超限 |
| 激活服务 | 校对空间、版本、依赖版本集合、业务规范版本、执行器版本、检查结果及有效期，再使用原有修订号并发检查 | 任一绑定变化或检查已撤销，需要重新验收 |
| 运行与复核 | Run 引用验收记录并保存当次事实依据。封存时按最新权限和材料状态重新检查 | 事实不可复现、材料过期或复核人变更时暂停自动动作 |

**实现上容易走错的一步**　候选版本未激活时，不能调用 RunPinned 检查它，也不能临时切换生产活动指针。建议在 runtime 包内新增只读候选检查入口，复用 prepare、输入规范化和 executeTrace。只用 persist=false 不能消除 Python、网络或外部工具的副作用。第一版递归排除这些节点。测试完毕后，激活事务应同时核对批准记录仍有效和期望修订号，避免检查后被撤销仍能切换。

业务标准由有权限的复核者独立维护。执行端输出“符合”“反例”“未能判断”和原因。缺少事实、超时、检查器故障都不能折算成业务 false。旧的调用方可以继续消费原布尔接口，但只有已完成且结论明确时才返回布尔值。其余情况沿用现有错误通道或转人工，不能默默批准。这里的凭据只能说明某批样例在给定版本和环境下通过，绝不能命名为形式化证明。

### 第二步　让每次判断能追到实际证据

保留 Dependencies 做静态影响分析。在 RunStep 增加可选结构化记录，至少含节点路径、循环序号、选择的分支、实际调用的逻辑版本、读到的字段引用、来源版本、观察时间和有效截止时间。证件和原文保留在授权数据源中，轨迹只放受控引用。嵌套调用用父路径区分相同节点 ID。对对象集合，记录查询定义版本和数据快照标识；只有计数时可记录当次观测值并明确“不支持成员级回放”。

建议在门槛判断前验证原件位置、单位和授权。拿不到可靠定位时让模型建议进入人工核查。发起外部复核时，区分本地已决定、请求已发出、外部已受理，保存幂等标识与回执。只有回执或权威查询可以说明外部状态。重放时读取历史回执，不能重新触发操作。

### 第三步　先对照全量执行，再决定是否加缓存

沿用原计划解析。先只给确定性计算做旁路对照，同一快照跑增量和完整两条路径，对照输出、状态、来源和必需复核。所有触发条件独立验证。

| 变化 | 可复用 | 必须重新做 |
| --- | --- | --- |
| 只改展示文字 | 不依赖文案的计算 | 渲染。若文字进入模型提示则重新推理 |
| 换年报，规范化金额相同 | 输入、单位和口径一致时的纯算术 | 证据定位、材料核验、是否可封存 |
| 开关从 false 改成 true | 与开关无关的上游事实 | 选择新路径、登记新读集，丢弃本次不再依赖的旧路径 |
| 集合定义不变但新增一条记录 | 已编译的查询定义 | 重新获取计数或固定原快照 |
| 时间跨过有效期、权限撤回、复核人变更 | 不含授权含义的纯计算 | 重新授权、复核和判断是否准许动作 |
| 执行超时、缺少快照、依赖成环 | 不受影响的独立节点 | 给受影响节点标出具体原因，禁止沿用过期批准 |

先测每次重建计划耗时、外部读取耗时、实际命中率和失效原因。只有在确定性节点重复计算占用显著且对照无偏差时才开启复用。一次权限误复用或错误放行就关闭缓存，保留全量路径。若主要时间消耗在模型和外部请求，优先改读取和批处理。

## 6　交付判断和复现

推荐先用实验 A 的两条正确实现和两条反例做上线前演练。合格条件为正确版本通过，错误版本分别报告 100、101，失败不改变当前线上版本。再测旧版本并发激活、审批撤销、材料过期和分支切换。若已有外部发布平台强制执行独立的版本化验收，应复用其结果并验证绑定关系，避免重复开发。

| 检查 | 本轮结论 |
| --- | --- |
| AnTT Judge | 在 Apple Silicon 上用本机 stable 工具链及锁定依赖运行，六组共 86 个测试通过。仓库指定 nightly-2026-08-15，本次没有运行全部 AnTT 或完整 Rattle 自举 |
| Cognitive | Go 1.26.4，logicruntime、modelcheck、operational 三个包通过。两个附加实验共 806 次顶层调用，均得到了预期的观察结果 |
| 未验证 | 编译器自举、exprc 二进制、Rattle 表格用例、线上客户数据、外部副作用、缓存性能和实际业务误判率。以上均不纳入实测结论 |

在 Cognitive 根目录运行以下命令。附加实验依赖 Go、Python 3 和当前工程依赖。测试中使用合成数据。

```sh
sh insight/reports/rattle/run.sh
(cd core && go test -count=1 ./aip/logicruntime ./ontology/modelcheck ./ontology/operational)
```

在上述 Rattle 提交的仓库根目录运行内核测试。

```sh
cargo +stable test --locked --manifest-path antt/Cargo.toml -p antt-judge --tests
```
