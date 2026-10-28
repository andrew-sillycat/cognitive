# ContextEngine 复用 EventRouting 通用能力设计

## 1. 目标

ContextEngine 面向零售大师的客户、导购、竞品和销售 Journey，统一接收 CDC、业务主动拉取、对话分析和导购手工跟踪卡数据，形成可追溯的 TBOX 本体与 ABOX 事实图谱，为 Journey 状态识别、画像群分析、竞品分析和行动建议提供上下文。

本设计只复用 EventRouting 中已经验证的工程能力，不迁移政务拟办领域的业务实体、数据、规则和结论。

## 2. 复用原则

1. 复用“能力”和接口契约，不复制运行目录和领域数据。
2. TBOX 与 ABOX 分离：TBOX 定义对象、属性、关系、术语和约束；ABOX 保存具体客户、对话、事件、任务和状态事实。
3. 所有 ABOX 事实和关系必须带来源、时间、版本和证据状态；无法核验的内容进入待审核区。
4. LLM 只负责从原始对话或业务记录投影到受控概念，不直接创造新的关系或改变正式口径。
5. Journey 阶段和步骤采用预设计模板，具体客户旅程根据事实动态生成、跳转、重复或回退。

## 3. 复用能力与适配范围

### 3.1 可直接借鉴的通用能力

- `routing_arch/contracts.py` 的类型化契约、证据引用、对象 ID、输出契约和依赖描述方式。
- `graph/build_source_graph.py` 的节点/边投影、来源封装、唯一 ID、版本和泄漏检查思路。
- `graph/query_routing_subgraph.py` 的限定跳数子图查询、允许关系白名单和查询告警机制。
- `routing_arch/registry.py` 的版本化注册表、受控词表和兼容性校验方式。
- `routing_arch/compiler.py` 的确定性校验和流程编译思路，改造为 Journey 状态、步骤依赖和动作约束校验。
- `graph/candidate_gate.py` 的证据门禁思路，改造为事实、关系和行动建议的可信度分层。
- `render_graph_html.py` 的图谱展示交互，可作为调试和方案验证工具，不作为核心运行时依赖。

### 3.2 必须重建的零售语义

零售 TBOX 以 `Customer`、`Guide`、`Store`、`Product`、`Competitor`、`Conversation`、`Event`、`Journey`、`Stage`、`Step`、`Intent`、`Action`、`Outcome`、`FollowUpTask`、`Insight` 等为核心类，并定义客户需求、竞品比较、销售动作、Journey 状态和结果关系。

8 类 Context Type（Journey、Tool、Rule/Policy、Workflow、Knowledge、Memory、Glossary、Response）作为围绕 Journey 组织上下文的语义角色，不与 Customer、Product 等业务对象并列为另一套本体。Context Assembler 根据 Journey 当前状态和子图关系，按需装配这 8 类上下文。

## 4. 目标目录

```text
ContextEngine/
├── core/                  # ID、时间、契约、来源证据
├── ontology/              # TBOX、ABOX、注册表、术语
├── ingestion/             # CDC、业务拉取、对话、手工跟踪卡
├── graph/                 # 投影、存储、子图、路径追踪
├── journey/               # 模板、状态、阶段步骤、转移规则
├── context/               # 8类Context装配器
├── validation/            # 证据、关系、状态和数据质量校验
├── adapters/eventrouting/ # 与EventRouting通用模块的隔离适配层
└── tests/                 # 契约、回放和隔离测试
```

## 5. 数据流

```text
CDC / 业务拉取 / 对话分析 / 手工跟踪卡
        ↓
统一事实契约 + Provenance
        ↓
ABOX事实投影（客户、事件、意图、动作、状态）
        ↓
Journey状态机与关系校验
        ↓
按当前Journey生成1—2跳业务子图
        ↓
Context Assembler装配8类上下文
        ↓
LLM诊断、结果分析与行动建议
```

## 6. 分阶段迁移

1. **契约阶段**：先定义零售对象 ID、事件信封、时间字段、来源证据和 TBOX/ABOX 边界。
2. **图谱阶段**：迁移来源封装、节点/边投影和限定子图查询；保留 EventRouting 的防泄漏、来源完整性和幂等检查。
3. **Journey 阶段**：建立 Journey、Stage、Step、Event、Intent、Action、Outcome、Status 的模板和状态转移规则。
4. **上下文阶段**：实现 Context Assembler，根据当前 Journey 状态装配 8 类 Context Type。
5. **验证阶段**：用零售大师历史对话、业务记录和跟踪卡做 Shadow Test，验证事实准确性、关系可解释性、状态连续性和上下文体量。
6. **收敛阶段**：确认通用能力稳定后，再决定是否将适配层整理为独立包；不直接替换现有业务应用。

## 7. 明确不迁移

- 政务组织、部门、街道、领导、主办/协办等实体和规则；
- 政务 L1/L2/E01—E20 意图动作编码；
- 79 个政务案例、运行数据库和原始知识库；
- 政务特定的 BM25、关键词加分和路由裁决逻辑；
- 含有结论或答案的历史评测数据。

## 8. 第一阶段验收标准

- ContextEngine 能独立定义并校验 TBOX/ABOX，不依赖政务数据文件。
- 同一条事实能够回溯到 CDC、业务记录、对话片段或跟踪卡来源。
- 可按客户或 Journey 查询限定子图，不加载无关全图。
- Journey 的阶段、步骤和状态转移可被规则校验，非法跳转能给出原因。
- 8 类 Context Type 能从 Journey 子图中按需装配。
- 通过一组零售样例回放，输出事实、关系、路径和证据，而不是只有不可解释的分数。

## 9. 当前状态

本文件是移植设计说明。ContextEngine 当前为空目录，尚未复制 EventRouting 代码；完成评审后再进入实现计划和第一批适配代码。
