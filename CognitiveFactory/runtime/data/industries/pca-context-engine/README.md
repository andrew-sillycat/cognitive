# PCA ContextEngine（EventRouting 迁移）行业推理包

这是 CognitiveFactory 的第一个政务责任路由行业包。它把 EventRouting 的领域语义
收敛为可发布的 TBox、RoutingCase Workflow、Context Block、规则、Source 映射和函数绑定清单：

```text
ActionClaim
  → ResponsibilityMatter / WorkItem
  → ResponsibilityProof
  → RoleDecision（主办 / 协办 / 复核）
  → ActionProposal
```

`functions/runtime-functions.json` 声明拟办路由阶段，统一绑定到
`PCAContextEngine.run_case` 的入口；实际代码和 L1-L4 数据快照位于仓库根目录
`pca_runtime/`，并由 `pack.json.runtime_binding` 的版本和 SHA-256 绑定。缺少闭合证据
时，推理机必须保留 `review` 状态，而不是用模型置信度代替责任证明。

EventRouting 原仓库的 source cases 和 provisional Gold 仍是外部评测输入，通过
`eval/run_pca_eval.py` 注册内容寻址数据集；它们不属于生产制品。当前迁移包已经可以
独立加载、执行真实模型链路、生成带证据/轨迹的 RoutingResult。发布还必须同时满足：
完整套件范围、每个案例都有当前 OA/督办/交办/会签或等价源文权威来源，以及完整盲评
分母的 `business_exact` 准确率闸（默认 90%）。局部运行只能诊断；production 另外要求
完整分母具备 official Gold。当前 102/300 数据都不满足这些条件，因而不会误发布。

## PCA 边界

PCA 只负责来文的责任事项抽取、主办/协办建议、人工修正和分派发布，终态是
`released`。承办执行、反馈、督办、整改和 Outcome 不属于本包；它们由后续业务
系统或独立 Runtime 接管。八种 `processing_mode` 只提供上下文抽取提示，拟办输出
使用六种 `routing_profile`：阅处、征求意见回复、分办落实、议定事项落实、商请报送、
转报上级。证据不足时进入 `review-required`。

## 标准业务模型

PCA 保留内部 `RoutingResult` 作为详细审计载荷，对外统一增加 `pca_model` 投影：

```text
DocumentReceived Event
  → RoutingCase       本次拟办的状态所有者
  → EntityMention     原文中出现的项目、材料、设施、人群等素材
  → HandlingObject    与当前动作、WorkItem 和证据绑定后提升的办理对象
  → ResponsibilityMatter / WorkItem
  → OrganizationUnit  部门、街道和机构等责任主体
  → RoleAssignment    主办、协办或复核角色
  → PCAProposal       本次拟办的可审计提案
```

PCA 以 `RoutingCase` 为短生命周期路由载体，不等待承办反馈。八种
`processing_mode` 是上下文场景；它们通过治理数据投影到六种 `routing_profile`，
再由 `WorkItem`、`ResponsibilityProof` 和 `RoleAssignment` 形成主办/协办建议。
R1–R5 仍是职责证据召回路径，不能直接当作业务路由。

## 运行资源

`runtime/resources.json` 只声明运行时依赖，不保存凭证或活连接：SQLite 保存权威事实、
`RoutingCase` 和真实事件历史；sqlite-vec 只做语义候选召回；主 LLM 负责推理/裁决，
辅助 LLM 负责候选抽取，Embedding 模型负责向量索引；外部 MCP 负责系统适配，所有
有副作用的动作仍必须经过 ActionGuard。运行包不携带业务 Case 状态；SQLite 路径由
运行环境在实例化 `PCAContextEngine` 时注入。

当前任务分派由 `pca_runtime.scripts.assignment_event_adapter` 接入 JSON、CSV/TSV 或
SQLite 的 OA/督办/交办/会签导出，并按 `case_id` 注入 `PCAContextEngine.run_case`。
适配器只负责字段归一；只有受信来源、来源定位和角色所需的动作/交付物闭合时，责任
数据平面才会生成 proof，Gold 或向量召回永远不能关闭证明。
