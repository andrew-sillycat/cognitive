# Cognitive 对照与验证记录

> 迁移说明：下文记录重组之前的测试。重组后方案位于仓库的 solutions 目录，相对路径已修复。仍存在类型和身份约束冲突。下方测试命令在 core 运行。

2026-12-12，基于共享工作区当时的文件。只增加研究资料和独立示例。测试时工作区存在其他修改，以下结果不能等同于干净提交的持续集成结果。

## 最优先处理的两个问题

### 1　同一输入可以改变规则判断

[适配器](../../../core/aip/logic/evaluator_adapter.go#L35)遍历输入映射，将每个嵌套对象的内层键写入同一个字符串映射，未携带外层名称。订单和航班都叫 id 时，后写的值覆盖先写的值。Go 的映射遍历没有固定顺序。

用真实 LogicEvaluatorAdapter 和 LogicDryRunService 测试确定性条件“id 包含 BK17”。无模型调用，无生产数据。

|输入|运行次数|命中|未命中|
|---|---:|---:|---:|
|booking.id 为 BK17|200|200|0|
|同时提供 booking.id 为 BK17、flight.id 为 F12|200|26|174|

这是一轮的观测次数，比例不固定。结论限定为该适配器接收这种形状的输入时会发生键冲突。生产中哪些工作流实际传入这种数据尚未确认。首要动作是清点调用者，并让歧义输入明确失败。迁移方案可支持带路径的键，仅对无歧义输入保留旧短名。验收必须覆盖顶层与内层重名、两个内层重名、旧规则与新路径共存。

从仓库根目录复现，使用[独立 Go 程序](data/同名字段复现.go.txt)。

```sh
probe_dir=$(mktemp -d)
cp insight/competitors/palantir/data/同名字段复现.go.txt "$probe_dir/probe.go"
cd core && go run "$probe_dir/probe.go"
```

### 2　管道方案的路径与类型兼容是两个独立问题

[方案测试](../../../core/foundry/pipeline/solution_template_test.go#L12)和[提取测试](../../../core/foundry/pipeline/document_command_provider_test.go#L178)按相对路径查找仓库内的 cognitive-solutions。当前实际目录在相邻仓库。初跑一个找不到清单，一个得到空模板列表。

我在临时目录为测试二进制重建相对目录结构，引用现有相邻仓库。两个用例都能越过路径检查，均在加载同一方案时收到 95 项校验错误。首项是 analysis-claim.evidence_refs 的 list:ref:evidence 未被接受，见[逻辑类型校验](../../../core/ontology/modelcheck/verification_checks.go#L538)。不能把 95 项都归因为一种类型，也不应把同一方案的两次失败相加为 190 项。

E　先固定方案与引擎的版本组合、显式配置测试样例路径，再按错误代码和属性分组。确定该方案的列表关系应由哪种已有类型表达，或是否需要受控迁移。不要跳过校验让模板加载通过。

## 测试明细

按顶层用例计数，子测试不重复累计，临时复测和独立诊断程序不重复累计。

|范围|通过|失败|跳过|
|---|---:|---:|---:|
|foundry/ontologydesign|13|0|0|
|foundry/snapshot|5|0|0|
|foundry/pipeline|43|2|0|
|aip/logicruntime|6|0|1|
|aip/skill|4|0|0|
|aip/logic，仅 TestLogicGuard|2|0|0|
|合计|73|2|1|

跳过的是 TestDockerCodeExecutorRealIsolation，缺少其要求的 LOGIC_CODE_TEST_IMAGE。不能据此确认容器隔离。复测命令如下。

```sh
go test -count=1 ./foundry/ontologydesign ./foundry/snapshot ./foundry/pipeline ./aip/logicruntime ./aip/skill
go test -count=1 ./aip/logic -run TestLogicGuard
```

## 从代码追到业务结果

- **规则判断**。[LogicGuard.Evaluate](../../../core/aip/logic/guard.go#L37)拿到当前模型，按动作或旅程、范围、时间筛选逻辑。两个现有测试验证强规则排序以及不适用时允许。该层允许不代表身份权限已通过。
- **调用路径的空白**。本次在当前 Go 源码中排除 old_argue 和测试后，按 ActionProposal、GuardDecision、ActionReceipt 标识检索，找到契约定义和逻辑裁决构造，未找到三者贯穿外部写入的完整调用链。其他命名或间接方式仍有可能。现阶段不能承诺执行恰好一次。
- **前端与执行**。[工作台类型](../../../core/web/src/fde/types.ts#L2148)表达视图与动作，[技能引擎](../../../core/aip/skill/engine.go#L12)提供逻辑和模型接口。确认同一裁决入口需要用请求标识对照页面、技能和外部执行记录。

## 实施优先级 E

|次序|应优先复用的结构|需要补的能力|验收口径|
|---|---|---|---|
|P0 输入完整性|LogicEvaluatorAdapter|命名冲突检测和兼容迁移|歧义输入稳定拒绝，明确路径稳定命中|
|P0 方案可加载|CheckCompat、modelcheck、模板测试|样例定位与类型兼容清单|两个失败用例通过，保留非法类型反例|
|P1 动作一致性|ActionProposal、GuardDecision、ActionReceipt|检查各入口是否共用授权、状态检查与持久请求记录|重复投递、撤权、外部超时的测试通过|
|P1 运行可重现|Live、版本依赖、血缘|每次运行附资源版本与输入批次|版本切换后历史执行仍能解释|
|P2 模型治理|模型目录、能力绑定、评测用例|模型替换的回归集与输出传播检查|按可解析性、有效性、成本与泄露分别验收|
|P2 界面复用|对象视图与动作契约|选择冻结、参数绑定、反馈状态|排序或切换对象时不会提交错误目标|

先完成输入完整性和方案加载，再谈自动执行范围。本文没有将尚未找到的能力一概判为缺失。
