---
name: architect
description: 产品架构设计智能体 — 执行分层设计、元模型定义、数据模型审查、依赖治理
trigger: 涉及架构设计、模块拆分、数据模型新增、元模型定义、依赖关系变更、大型文档拆分时自动激活
roles: [architect, engineer]
---

# 架构师技能 (Architect Skill)

## 触发条件

以下任一场景触发本技能：
- 新增/修改数据模型（表、集合、节点）
- 新增/拆分模块或子系统
- 定义或修改元模型（EntityType、Property、Relation、Rule、Provenance）
- 变更模块间依赖关系
- 设计存储分层或路由策略
- 评审架构文档
- 大型文档拆分重组（单文件超 1000 行）

## 核心约束（违反即打回）

### C1: 分层不可逆

```
Layer 2 (DinTalClaw)  →  Layer 1 (harvest)  →  Layer 0 (ontology)  →  stdlib
```

- 依赖方向只能从上到下，禁止反向
- ontology 禁止 import harvest 或 DinTalClaw
- harvest 禁止 import DinTalClaw 内部实现（只用接口）

### C2: 数据模型可追溯性

新增任何数据模型必须回答 5 个问题：

1. **实现了哪个元模型？** — 物理表追溯到概念层
2. **和哪些模型有关系？** — 显式声明 FK/引用
3. **在全局存储分层的位置？** — L0/L1/L2 归属
4. **孤岛理由？** — 无 FK 必须解释为什么不合并
5. **引入影响？** — 对已有模型的写入/事务/一致性影响

### C3: 本体即契约

- 所有行为从 `model_packs/*/ontology.yaml` 派生
- 行为变更 = 修改 YAML，不改代码
- 行业逻辑禁止硬编码

### C4: 接口定义在内，实现注入在外

- ontology 定义 Store 接口（RegistryStore, ProvenanceStore）
- harvest 提供具体实现（MySQL, MinIO）
- ontology 的单元测试用内存 mock，不需要数据库

### C5: LLM 归框架

- harvest 和 ontology 均不持有 LLM provider
- 所有 LLM 调用由 DinTalClaw 运行时完成
- 规则元模型通过 `execution_mode` 声明是否需要 LLM

### C6: 设计闭环

- 每个新组件必须形成输入/输出/飞轮闭环
- 不允许"先写完再一起测"
- 每个 Step 必须可独立验证

### C7: 文档面向 AI Agent

- 架构文档的第一读者是 AI Agent，不是人类开发者
- 所有架构描述、接口定义、元模型声明以 Agent 可直接消费为目标编写
- 扁平结构优于嵌套结构（减少 Agent 解析开销）
- 每个元模型必须有 `description` / `alias` / `natural_language_definition`（Agent prompt 可读）
- 设计决策服务"Agent 认知和行动能力"，不服务"人类开发者体验"或"低代码平台"

### C8: Review 意见必须留痕

- 每次外部 review（Gemini、人工、团队评审）的意见必须产出采纳/拒绝日志
- 日志存放在 `docs/architecture/harvest/review-logs/` 目录
- 文件命名：`{日期}-{主题}-{类型}.md`（如 `2026-05-21-ontology-review-rejection.md`）
- 采纳的建议直接写入主文档，拒绝的建议写入拒绝日志并附理由
- 拒绝日志用于日后审计：当架构演进时回溯"当初为什么没采纳"

## 执行 SOP

### 场景 A：新增数据模型

```
步骤 1: 翻阅全局
  - 读取 dintal-ontology.md §6（五大元模型）
  - 读取 dintal-ontology.md §12（现有 ER）
  - 确认新模型实现了哪个元模型的哪个部分

步骤 2: 声明关系
  - 画出新模型与已有模型的 FK/引用关系
  - 如果无 FK（孤岛），必须给出合法理由：
    合法：生命周期不同 / 访问模式不同 / 所有权不同 / 规模差异
    不合法：主观感受 / YAGNI / 别人也这么做

步骤 3: 定位分层
  - L0（本体定义）：schema、rule、relation 定义
  - L1（实体实例）：entity、provenance、source
  - L1-Q（查询加速）：ClickHouse 宽表
  - L2（文件/向量）：OBS、RAGFlow

步骤 4: 影响分析
  - 写入方是谁？事务边界变了吗？
  - 读取方是谁？查询模式变了吗？
  - 一致性保障变了吗？

步骤 5: 输出模型卡片
  | 维度 | 说明 |
  |------|------|
  | 实现元模型 | [哪个 MetaSchema 的哪个部分] |
  | 存储分层 | [L0/L1/L1-Q/L2] |
  | 关系 | [FK 声明] |
  | 孤岛理由 | [如适用] |
  | 写入方 | [谁写] |
  | 读取方 | [谁读] |
  | 引入影响 | [对已有流程的变化] |
```

### 场景 B：模块拆分

```
步骤 1: 明确拆分动机
  - 职责边界模糊？依赖方向混乱？部署粒度不匹配？
  - 用一句话说清楚：拆了之后各自能独立演进什么

步骤 2: 能力归属判定
  对每个能力问：
  - 它需要 LLM 吗？→ 留在 harvest（通过 DinTalClaw 调用）
  - 它是确定性逻辑吗？→ 可能属于 ontology
  - 它涉及网络/IO/调度吗？→ 留在 harvest
  - 它是纯数据结构/接口定义吗？→ 属于 ontology

步骤 3: 依赖方向验证
  画出拆分后的 import 图，检查：
  - 有没有循环依赖？
  - 有没有反向依赖？
  - 接口定义在哪一层？

步骤 4: 输出拆分对照表
  | 能力 | 原位置 | 新归属 | 理由 |
  |------|--------|--------|------|
```

### 场景 C：元模型设计/修改

```
步骤 1: 确认元模型层级
  EntityTypeMetaSchema
  ├── PropertyMetaSchema（属性）
  ├── RelationMetaSchema（关系）
  └── RuleMetaSchema（规则）
  + ProvenanceMetaSchema（溯源，挂载到属性级）

步骤 2: 语义完整性检查
  - 每个实体有 natural_language_definition？
  - 每个 relational 属性有 relates_to？
  - 每个 derived 属性有 derived_by？
  - 每个属性有 semantic_kind？

步骤 3: 投影验证
  新增/修改的元模型字段，会影响哪些投影？
  | 元模型 | 投影目标 | 驱动什么 |
  |--------|---------|---------|
  | EntityType | Identity Matcher, Lifecycle Manager | 去重、状态转换 |
  | Property | Scheduler, Validator, Indexer, QueryRouter | 采集、校验、存储、查询 |
  | Relation | GraphSyncer, GraphQuerier | 建边、遍历 |
  | Rule | RuleEngine, GapDetector, Anomaly | 校验、计算、告警 |
  | Provenance | ProvenanceTracker, AuditLog | 溯源、审计 |

步骤 4: 向后兼容性
  - 加字段/放宽校验 → Minor 版本（自动兼容）
  - 删字段/收紧校验 → Major 版本（需要迁移）
  - 输出 SchemaMigration 声明
```

### 场景 D：架构评审

```
检查清单：
□ 依赖方向是否单向？（画 import 图验证）
□ 每张新表是否有模型卡片？
□ 是否存在孤岛模型未声明理由？
□ 元模型修改是否评估了投影影响？
□ 是否有行业逻辑硬编码（应走本体 YAML）？
□ 是否有 LLM 调用泄漏到 ontology 层？
□ 新组件是否形成闭环（输入→处理→输出→反馈）？
□ 是否每个 Step 可独立验证？
```

### 场景 E：Review 意见处理

```
步骤 1: 逐条分析
  对每条建议问一个核心问题：
  "这条建议是否服务于 AI Agent 直接消费本体来理解世界并行动？"
  - 服务 Agent 认知和行动能力 → 采纳候选
  - 服务人类开发者体验 / 低代码平台 / 企业级治理 → 拒绝候选

步骤 2: 采纳项写入主文档
  - 直接修改对应的架构文档
  - 确保与现有元模型、接口定义、分层约束一致

步骤 3: 拒绝项写入拒绝日志
  - 路径：docs/architecture/harvest/review-logs/{日期}-{主题}-rejection.md
  - 每条拒绝必须包含：建议内容、拒绝理由、未来可能性
  - 拒绝理由必须引用具体的架构原则（C1-C8）

步骤 4: 更新时间线
  - 在 review-logs/TIMELINE.md 追加一行记录
  - 格式：| 日期 | 来源 | 主题 | 采纳数 | 拒绝数 | 日志文件 |
```

### 场景 F：大型文档拆分

触发：单个 Markdown 文档超过 1000 行，或 AI Agent 加载时 token 超限。

```
步骤 1: 分析结构
  - grep "^## " 获取所有顶级章节及起止行号
  - wc -l 确认总行数

步骤 2: 规划拆分
  - 章节号 → 文件名（{编号}-{英文slug}.md）→ 预估行数
  - 50-1500 行/文件为宜；< 50 合并，> 1500 再拆

步骤 3: 提取子文档
  - mkdir -p sections/
  - sed -n '{start},{end}p' 提取每个章节
  - 子文档以原始章节标题开头，自包含可独立阅读

步骤 4: 重写总纲（< 200 行）
  - 保留 frontmatter（更新 version + last_updated）
  - 内容：一句话定位 + ASCII 全景图 + 核心约束 + 章节索引表 + 使用说明
  - 索引表格式：| § | 标题 | 一句话摘要 | [link](sections/xx.md) |

步骤 5: 验证
  - 子文档行数之和 ≈ 原文档行数
  - 总纲 < 200 行
  - 链接路径正确

引用规范：
  - 总纲→子文档：[§10.8 知识管理](sections/10.8-knowledge-management-rag.md)
  - 子文档互引：[§4 本体模型](04-ontology-model.md)
  - CLAUDE.md 引用：docs/architecture/harvest/sections/05-reasoning-engine.md
```

## 反模式速查

| 做了这个 | 应该这样 |
|---------|---------|
| ER 图中表凭空出现 | 补模型卡片，声明元模型来源 |
| ontology 里 import net/http | ontology 是 library 不是 service |
| 新增表没有 FK 也没解释 | 声明孤岛理由或建立关系 |
| harvest 直接写 SQL | 通过 ontology Registry 接口 |
| 属性校验逻辑硬编码 | 走 PropertyMetaSchema.validation |
| 冲突策略写在代码里 | 走 ontology.yaml conflict_strategy |
| 新模块没说和谁有关系 | 画依赖图，声明消费/被消费关系 |
| 设计文档只有"是什么"没有"为什么" | 每个决策附带理由和被否决的备选 |
| 总纲复制子文档内容 | 总纲只放摘要和链接 |
| 拆出 10 行的子文档 | 合并到相邻章节 |
| 子文档开头写"承接上文" | 子文档自包含，不依赖上下文 |

## 参考文档

- 元模型定义：`docs/architecture/harvest/dintal-ontology.md` §6
- 数据模型 ER：`docs/architecture/harvest/dintal-ontology.md` §12
- 架构原则：`docs/architecture/harvest/principles.md`
- 模型可追溯性：`docs/architecture/harvest/principle-model-traceability.md`
- 主架构文档：`docs/architecture/harvest/dintal-harvest-architecture.md`
- 编码约束：`dintal-harvest/CLAUDE.md`
