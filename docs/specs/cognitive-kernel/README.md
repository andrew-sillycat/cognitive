# Cognitive 统一认知底座 · SDD 规格基线（Spec-Driven Development）

本目录是 `cognitive` 统一底座在进入代码实现前的**唯一 SDD（规格驱动开发）权威基线**。任何源码实现、PR 审查与验收均以以下四份规格为准：

| 序号 | 规格文档 | 锁死边界 |
| :---: | :--- | :--- |
| **01** | [`01-requirements.md`](01-requirements.md) | 三态分离原则（JSON 交互态 / 三元组溯源态 / 属性图消费态）、四方系统分工与双仓 `@cognitive/protocol` 协同机制、Agent-First 权责模型、FR-01～FR-07（含 TBox×ABox 双轴版本 CAS、对象三轨正交状态机与端云同构时空能力）、对公授信尽调 AC-01～AC-07 验收标准与 Non-Goals |
| **02** | [`02-architecture.md`](02-architecture.md) | 纯 Go（`CGO_ENABLED=0`）+ 重型 `PostgreSQL 16+ (JSONB + Apache AGE + pgvector + PostGIS + btree_gist)` 一体化底座、10 张 PG 表与 `onto_graph` 同事务时空/双轴投射契约、`CypherLite ∩ Apache AGE` 公共 `openCypher Core` 公约、`contracts/` 单向生成 `@cognitive/protocol` TS 协议包、浅/深 Copy（`.cogslice.json` 含 `GeoJSON+H3`）契约及六大 CI 门禁 |
| **03** | [`03-ux-and-ax.md`](03-ux-and-ax.md) | **Agent UX（AX）**（`ObjectEnvelope` 标准视图、`CONFLICT_STALE_REVISION` / `STATE_TRANSITION_DENIED` 可自愈报错信封、端云同构双时态与空间过滤器）+ **Human UX**（独立轻量 Web 治理台 `cognitive-console` 四视图、三轨状态/停留时长徽标、双时态滑块、GeoJSON 空间层与 1 秒停 AI 熔断台） |
| **04** | [`04-tasks.md`](04-tasks.md) | 4 个里程碑（M1～M4）× 13 张原子子功能任务卡（`T01`～`T13`，含跨仓 `@cognitive/protocol` TS 协议包生成与黄金一致性测试卷），绑定存量符号锚点（零源码行号硬编码）与正负双向验收门禁 |
