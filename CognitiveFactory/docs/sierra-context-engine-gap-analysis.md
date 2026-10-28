# ContextEngine 对标 Sierra Context Engine

## 基线

本文件以 [`cognitive/cognitive-document/80-articles/2026-08-25-Sierra的整体架构-从上下文工程到长期业务执行.md`](../../cognitive/cognitive-document/80-articles/2026-08-25-Sierra的整体架构-从上下文工程到长期业务执行.md) 为架构基线。当前仓库不是 Sierra 的复刻，也不声称实现了 Sierra 的内部组件；目标是把可验证的业务语义转成可测试、可审计的本地契约。

当前已从 EventRouting 移植并验证的底座包括：

- `Fact`、`Relation`、`Provenance` 和四类来源适配器；
- TBOX/ABOX 类型校验、稳定 ID、来源证据和状态；
- 最多两跳、关系白名单的子图投影和机械 trace；
- Journey 模板、确定性状态转移和 8 类 Context key；
- 行业包和 `runtime/data` 配置边界。

这些能力解决的是“事实能否被可靠投影和追溯”，还不是 Sierra 意义上的上下文引擎。

## 对标矩阵

| 文章中的能力 | 当前状态 | 本仓库的目标契约 | 证据边界 |
|---|---|---|---|
| Journey 是带触发、目标、结果的长期业务目标 | 部分：只有 `Journey` 和模板步骤 | Journey 实例补充 `trigger`、`goal`、`outcome`、`suppression`、等待条件 | 业务建模，不宣称 Sierra 内部表结构 |
| 8 类 Context Type | 已有 8 个 key 和资源事实 | `ContextBlock` 作为最小发布单元，类型、版本、状态、来源可独立治理 | Sierra 官方公开 8 类类型 |
| Context Block + Condition | 缺失 | 确定性 Condition DSL，支持 state/observation，保留 verdict 和原因 | Sierra 官方公开组合模型；DSL 是本项目实现 |
| Progressive Disclosure | 缺失：目前按邻接全量收集 | 先判定条件，再按优先级、渠道和 token/item 预算选择最小相关集 | Sierra 官方公开原则；排名算法为本项目实现 |
| Memory / continuity | 只有一个通用 `ContextResource` | 跨事件、会话和渠道的可追溯 memory 投影；身份合并仍需真实连接器 | Sierra 官方公开能力；持久化实现尚未完成 |
| Signals / continuous reasoning | 缺失 | `Signal` 契约保留来源、派生事实和时间；先做确定性录入，再接派生规则 | Sierra 官方公开能力；在线学习不是本阶段承诺 |
| Next-best action | 缺失 | `DecisionRecord` → `ActionProposal` → `OutcomeRecord`，只允许提案，不直接写外部系统 | 业务闭环推断与安全契约 |
| Guardrails | 只有 evidence gate | policy/supervisor 结果与 deterministic action gate 分开记录 | Sierra 官方公开分层；具体模型未实现 |
| Audit / trace | 有图遍历 trace | 追加 context selection、guardrail、decision、action、outcome trace | Sierra 官方公开可观测性；本项目先做本地 JSON trace |
| Horizon 长周期执行 | 进程内状态机 | checkpoint/restore 和等待条件先落地；队列、唤醒、休眠为后续执行平面 | Sierra 公开产品语义；不推断内部 Runner 调用链 |
| Release / simulation gate | smoke 评测 בלבד | 发布快照契约与 shadow/simulation 入口，不能代替生产验收 | Sierra 公开生命周期能力；本地实现不等于 Sierra |

## 目标分层

```text
业务平面
  Journey / Goal / Outcome / Signal / Memory / 8 Context Types
          ↓
编排平面
  ContextBlock + Condition + Progressive Disclosure
  Policy / Guardrail / Decision / ActionProposal
          ↓
执行平面（本阶段只留接口）
  ToolGateway / Approval / Idempotency / Result read-back
  Checkpoint / Wake condition / Queue adapter
```

边界规则：

1. LLM 或对话抽取只能产生 candidate；正式事实、关系、权限和外部写入仍由确定性组件控制。
2. `ContextResource` 是兼容旧数据的 ABOX 表示；`ContextBlock` 是运行时选择和发布的语义表示，两者可以互相投影但不混淆。
3. 未满足 Condition 的内容必须进入 omission trace，而不是静默丢弃。
4. 预算不足时按稳定优先级和 ID 截断；不能用模型分数覆盖业务红线。
5. 本项目不复制 EventRouting 的政务实体、规则、案例或评测答案。

## 最小可验收切片

对同一个汽车零售 Journey，给出两种运行时观察：

- 初次接触：只披露通用 Journey、品牌表达和需求识别工具；
- 客户已表达竞品比较且已完成需求识别：再披露竞品知识、比较 Workflow 和对应 Policy。

两次装配都应返回 8 个类型的容器，但只有满足条件的 Block 进入容器；trace 必须说明每个 Block 是 `included`、`condition_not_met`、`budget_exceeded` 还是 `status_filtered`。

## 不在本阶段声称

- 没有真实 CRM、订单、库存或对话服务连接器；
- 没有生产级向量库、跨客户数据隔离、Kubernetes Runner 或消息队列；
- 没有把 Sierra 的 ADP、Horizon、Agency 具体内部调用、存储结构或规划算法写成事实；
- smoke/单元测试通过不等于真实业务准确率、利益相关方验收或生产可用性。

## 公开参考

- [Sierra Context engineering](https://sierra.ai/blog/context-engineering-the-key-to-great-agents)
- [Sierra Context Engine](https://sierra.ai/product/context-engine)
- [Sierra Horizon](https://sierra.ai/product/horizon)
- [Sierra defense in depth](https://sierra.ai/uk/blog/defense-in-depth-in-the-age-of-agents)
- [Sierra Agent SDK](https://sierra.ai/product/agent-sdk)

