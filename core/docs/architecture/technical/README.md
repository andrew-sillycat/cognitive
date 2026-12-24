---
title: 技术实现索引
status: Active
version: v1.10
designed_at: 2026-07-17
last_updated: 2026-12-23
---

# 技术实现索引

从 [Cognitive 整体产品与技术架构 v0.4](../00-纲领/2026-12-20-Cognitive整体产品与技术架构-评审稿.md) 查看模块分工、16 个项目的采用判断、审批与投递故障恢复和分批验收。以下专题保留具体机制与实验。

本目录保存跨 section 可复用的算法与技术机制。每篇技术设计必须标明它服务的上位架构，不单独创造领域对象。

| 技术设计 | 上位架构 | 状态 |
|---|---|---|
| [单机与中心的存储及图查询](supabase-cypherlite.md) | [工程架构](engineering-architecture.md) · [尽调接入](../业务探索/关系探索/03-共享查询与尽调验收.md) | Active |
| [Cognitive 工程架构与分批迁移](engineering-architecture.md) · [基线与反例复现](engineering-architecture-evidence.md) | [整体产品与技术架构 v0.4](../00-纲领/2026-12-20-Cognitive整体产品与技术架构-评审稿.md) | Draft |
| [只读基线、情景推演与业务评测](overlay-eval-scenario-spec.md) | [关系探索](../业务探索/关系探索/README.md) · [事实账本](action-log-and-graph-sync.md) | Draft |
| [业务结果的推导链与情景复算](derivation-and-scenario.md) · [图读取与计算方式](derivation-and-scenario.md#5-推演怎样读图和计算) · [分批实施](derivation-and-scenario.md#7-分批实施与验收) | [只读基线与评测](overlay-eval-scenario-spec.md) · [共享查询与尽调验收](../业务探索/关系探索/03-共享查询与尽调验收.md) | Active |
| [共享推演 v0.4 发版、承载边界闭环与只读解释转交规格](scenario-v04-and-handoff-spec.md) | [推导链与情景复算](derivation-and-scenario.md) · [只读基线与评测](overlay-eval-scenario-spec.md) | Draft |
| [关系时空下线、对象承载折叠投影与业务评测规格](relation-lifecycle-and-backing-object-spec.md) | [只读基线、情景推演与业务评测](overlay-eval-scenario-spec.md) · [事实账本](action-log-and-graph-sync.md) | Draft |
| [内核 ActionLog 账本、openCypher Core 与图投影同步架构](action-log-and-graph-sync.md) | [Cognitive 工程架构与分批迁移](engineering-architecture.md) · [事实存储与溯源](../07-数据服务/08-事实存储与溯源子系统设计.md) | Draft |
| [企业智能体操作系统 · 数据、任务与执行边界](enterprise-agent-os.md) | [Cognitive 产品架构评审](../00-纲领/2026-12-19-Cognitive企业智能体操作系统-评审稿.md) | Draft |
| [Cognitive Evolution · 认知演化架构与分批实施](cognitive-evolution.md) | [企业智能体操作系统](enterprise-agent-os.md) · [关系探索](../业务探索/关系探索/README.md) | Draft |
| [L0 同义词索引](synonym-index.md) | 意图路由 / 本体术语解析 | Draft |
| [AIP Logic · 函数、技能与持续委托](aip-logic.md) | [业务逻辑](../06-业务逻辑/README.md) · [方案运行时](../09-方案运行时/09-Harness底座与Skill统一管理和发布.md) | Draft |
