---
title: 文档知识流水线架构
status: Preview
version: v0.2
designed_at: 2026-07-17
last_updated: 2026-07-19
parent: ../../../dintal-harvest-architecture.md
---

# 文档知识流水线架构

文档知识流水线把已合法接入的 PDF、Word、图片、表格型附件等原始文件，转换为**可定位的内容结构**和**受本体约束的知识候选**。它负责“读出、还原、抽取、评估”，不直接把模型输出当成正式事实。

本文补齐 [知识落锚](../知识落锚/README.md) 的上游：

- 本文输出 `DocumentArtifact`、`SemanticUnit`、`EntityCandidate`、`RelationCandidate`、`ClaimCandidate`。
- 知识落锚继续负责概念落锚、规则编译、Scope、冲突检测和本体变更提案。
- [事实入库](../事实入库/README.md) 与 TrustGate 拥有正式事实写入权。

## 1. 设计参考与取舍

Palantir AIP Document Intelligence 将文档处理拆成媒体集、传统提取、OCR、Layout-aware OCR、VLM、OCR 预处理加 VLM、结果对照、质量/时间/Token 评估和策略部署。这证明“文档处理”应是可试验、可评估、可发布的策略，而不是一个黑盒 LLM 调用：

- [AIP Document Intelligence](https://www.palantir.com/docs/foundry/document-intelligence/overview/)
- [Document Intelligence Core concepts](https://www.palantir.com/docs/foundry/document-intelligence/core-concepts/)
- [Using media in the Ontology](https://www.palantir.com/docs/foundry/media-sets-advanced-formats/media-in-ontology/)

本架构借鉴：

1. 原始媒体独立保存，以引用挂回知识对象。
2. 原生文本、OCR、版面 OCR、VLM 是可组合策略。
3. Markdown/Block 与原页 Bounding Box 双向定位。
4. 先用样本比较质量、时延、成本，再发布到批处理。

本架构不照搬：

1. VLM/LLM 评估只是辅助信号，不拥有事实准入权。
2. 提取结果必须进入 Candidate → TrustGate/Review，不能直接 Ontologize 为正式事实。
3. 文档内容投影与知识图谱写入是两个出口，不把 RAG chunk 当成图事实。
4. 模型、OCR 和存储供应商均通过端口注入，不绑定单一产品。

## 2. 核心边界

| 问题 | 决策 |
|---|---|
| 原始文档归谁 | 业务资源/媒体资产库；流水线保存不可变 `MediaRef`，不复制所有权 |
| OCR 何时运行 | 先检测文本层；数字 PDF 优先原生提取，扫描件才进入 OCR |
| Layout OCR 何时运行 | 表格、多栏、页眉页脚、表单或需要坐标证据时 |
| VLM 做什么 | 版面理解、复杂表格恢复、图文联合解析；不是事实裁决器 |
| LLM 做什么 | 对规范内容执行 Schema-bound 知识抽取，输出候选与证据 |
| 何时入图 | 候选通过 Grounding、质量门禁和 TrustGate/人工裁决之后 |
| 原文是否保留 | 永久保留内容 hash、页码、bbox/char range 和媒体引用 |
| 与结构化流水线关系 | 共用版本、运行、Checkpoint、观测和 GraphChangeSet 契约；使用独立 Document Profile 与算子目录 |

## 3. 双出口，不混用

```mermaid
flowchart LR
    M["MediaRef<br/>原始文档"] --> X["文档提取策略<br/>Text/OCR/Layout OCR/VLM"]
    X --> A["DocumentArtifact<br/>Markdown/Block/Table/BBox"]
    A --> C["内容出口<br/>Chunk/Embedding/Search"]
    A --> K["知识抽取<br/>Schema Extract/Entity Link"]
    K --> Q["KnowledgeCandidateBatch"]
    Q --> G["Grounding + Evaluation"]
    G --> T["TrustGate / Review"]
    T --> U["Graph Upsert"]
    U --> O["Ontology Instances + MediaRef"]
```

### 3.1 内容出口

用于全文检索、RAG、段落浏览和原文预览，产出 Markdown、Block、Table、Chunk、Embedding。它属于可重建投影，不代表已确认知识。

### 3.2 知识出口

用于对象、关系、Claim、规则和概念候选。每一项都必须能回到一个或多个原文区域，并经过本体与事实准入。

## 4. 端到端阶段

### S0 媒体接入与冻结

输入是 `MediaRef`，至少包含 `resource_ref, media_id, version, content_hash, mime_type, size, security_labels`。运行锁定 media version；同一 hash 不重复处理。

### S1 文档画像与策略路由

检测文件类型、页数、文本层覆盖率、扫描页比例、语言、旋转、清晰度、表格/多栏/表单特征。路由只能选择已发布的 `ExtractionStrategyVersion`，不能在生产运行中临时修改 prompt。

默认策略：

| Profile | 适用 | 默认链路 |
|---|---|---|
| Digital PDF | 文本层完整、版面简单 | 原生文本 → Layout Normalize |
| Scanned Document | 图片扫描、无文本层 | Image Normalize → Layout OCR |
| Complex Layout | 表格、多栏、表单、图文混排 | Layout OCR → VLM Structure Recover |
| Office Document | DOCX/PPTX/XLSX 等 | Native Parser → Layout Normalize；仅问题页降级 OCR/VLM |

允许按页混合路由，禁止因为一页扫描就对整本数字 PDF 全量 OCR。

### S2 文本与版面提取

原生 Parser、OCR、Layout OCR 和 VLM 输出统一的 `DocumentArtifact`，而不是各自私有字符串。Layout OCR 必须保留页码、bbox、reading order、block type 和 confidence。

### S3 结构恢复与标准化

去除重复页眉页脚、恢复标题层级、列表、段落、表格单元格与跨页结构，生成 Markdown 及规范 Block Tree。清洗不得破坏原文；规范内容与原始 token/bbox 通过 span map 关联。

### S4 切分与语义单元

Chunk 面向检索，`SemanticUnit` 面向知识抽取，二者不能等同。SemanticUnit 按条款、定义、规则、流程步骤、表格行等语义边界装配，可跨多个相邻 Block，但必须保留所有 evidence spans。

### S5 Schema-bound 知识抽取

LLM/VLM 只在锁定的目标 KOS release 和允许类型范围内输出结构化候选。输出必须通过 JSON Schema 校验；自由文本模型回答不进入后续链路。

抽取产物包括：

- `EntityCandidate`：对象、属性、身份线索。
- `RelationCandidate`：起点、终点、关系类型、时态。
- `ClaimCandidate`：主张、条件、结论、适用范围。
- `RuleCandidate`：自然语言规则及输入输出引用，交知识落锚编译。
- `SchemaGapCandidate`：无法映射的概念，仅作为本体变更提案信号。

### S6 Entity Link 与知识落锚

先用本体索引、主键、别名和 MDM 做确定性召回，再允许 LLM 在有限候选集内消歧。模型不得浏览全图后自行创建或合并身份。规则、概念和 SchemaGap 交 [知识落锚](../知识落锚/README.md)。

### S7 评估与质量门禁

评估分两层：

- **提取质量**：字符/版面忠实度、标题列表、表格结构、reading order、bbox 覆盖率。
- **知识质量**：Schema 合法性、证据支持度、实体链接准确度、关系端点、必填字段、幻觉率和覆盖率。

LLM-as-judge 可用于样本迭代和排序，但不得单独触发自动准入。生产门槛以金标集、确定性规则、证据覆盖和人工抽检为主。

### S8 Candidate 准入与写图

候选携带 confidence 与 provenance 进入 TrustGate。低置信、冲突、身份歧义、证据不足进入 Review/冲突中心；通过者形成 GraphChangeSet，由 Graph Upsert 幂等提交。原始文档以 `MediaRef` 或 Evidence 边挂回对象、关系和 Claim。

## 5. 核心对象

### 5.1 ExtractionStrategy

```yaml
strategy_id: contract_complex_layout
version: 7
profile: complex_layout
stages:
  - {operator: document.layout_ocr@1, config_ref: ocr_cn_v3}
  - {operator: document.vlm_structure@1, model_ref: vlm_prod, prompt_ref: layout_v5}
  - {operator: document.normalize@1, config_ref: normalize_v2}
evaluation_suite: contract_gold_v2
target_kos_ref: {kos_id: contract, release_id: v3.2}
status: published
```

策略发布后不可变。任何 OCR 引擎、模型、prompt、预处理、Schema、目标 KOS 或阈值变化都生成新版本。

### 5.2 DocumentArtifact

```yaml
document_artifact:
  media_ref: {media_id: doc_001, version: 3, content_hash: sha256:...}
  strategy_version: contract_complex_layout@7
  pages:
    - page: 1
      width: 2480
      height: 3508
      blocks:
        - block_id: b_001
          type: heading
          text: 供应商合规要求
          bbox: [184, 210, 2060, 322]
          confidence: 0.99
  markdown_ref: artifact://run_x/document.md
  span_map_ref: artifact://run_x/span-map.json
```

### 5.3 KnowledgeCandidate

```yaml
candidate:
  candidate_id: cand_001
  kind: relation
  target_type: SupplierSubjectToControl
  payload: {from_ref: supplier_x, to_ref: control_7}
  confidence: 0.86
  evidence:
    - {media_id: doc_001, page: 7, bbox: [120, 640, 2180, 930], block_ids: [b_071, b_072]}
  derivation:
    strategy_version: contract_complex_layout@7
    operator: knowledge.schema_extract@1
    model_ref: llm_prod@2026-07
    prompt_ref: supplier_relation@4
```

## 6. 文档算子目录

| 算子 | 输入 → 输出 | 状态/副作用 | 关键失败语义 |
|---|---|---|---|
| `document.media_source` | MediaRef → MediaBatch | 读媒体，无写副作用 | hash/version 不一致阻断 |
| `document.profile` | MediaBatch → DocumentProfile | 无状态 | 不支持格式隔离 |
| `document.native_text` | PDF/Office → Block | 无状态 | 缺文本层回路由，不伪造空成功 |
| `document.image_normalize` | PageImage → PageImage | 无状态 | 旋转/去噪失败保留原页 |
| `document.ocr` | PageImage → Text Span | 外部模型调用 | 低置信标记，不直接丢弃 |
| `document.layout_ocr` | PageImage → Layout Block | 外部模型调用 | reading order/bbox 缺失进入质量门禁 |
| `document.vlm_structure` | Page + OCR → Block/Table | 非确定外部模型 | 输出必须 Schema 化并记录模型/prompt |
| `document.normalize` | Block Tree → Markdown/SpanMap | 确定性 | 规范化不能断开证据 span |
| `document.semantic_unit` | Block Tree → SemanticUnit | 可配置状态 | 过长/跨页错误送评估 |
| `document.chunk` | Block Tree → Chunk | 可重建投影 | 不进入事实准入 |
| `knowledge.schema_extract` | SemanticUnit → Candidate | 非确定外部模型 | Schema 失败重试后隔离 |
| `knowledge.entity_link` | Candidate → EntityRef | 索引/Registry 查询 | 歧义不得自动取第一条 |
| `knowledge.grounding_eval` | Candidate+Evidence → Score | 可调用模型 | Judge 只供参考，不写事实 |
| `quality.candidate_gate` | Candidate → accepted/review | 平台准入规则 | 超阈值整批阻断 |
| `sink.graph_upsert` | accepted → CommitManifest | 唯一图写副作用 | 不确定提交先查 commit ledger |

所有模型算子必须声明 `model_ref, prompt_ref, input_hash, output_hash, token_usage, latency, safety_policy`。OCR/VLM/LLM 的缓存键必须包含模型与策略版本，禁止只按文件 hash 缓存导致换模型不重算。

## 7. 策略生命周期

`draft → sample_running → evaluated → ready → published → deployed → suspended → retired`

1. 从代表性 Media Set 选择样本，必须包含扫描、复杂表格、低清晰度和长文档边界样本。
2. 同一样本可并行比较多个 ExtractionStrategyVersion。
3. 评估面板同时展示质量、耗时、Token、失败率和人工修正量，不只展示一个总分。
4. 发布固化完整策略；部署到批处理后，Run 只读该不可变版本。
5. 新策略采用影子运行/双版本 diff，不能在生产批次中热替换模型或 prompt。

## 8. Checkpoint、重试与幂等

- Checkpoint 粒度为 `media_version + page_range + stage + strategy_version`。
- 原生提取、OCR、VLM 和知识抽取结果分别落不可变 artifact，阶段失败不必从原文件重跑。
- 外部模型超时和限流按 retry budget 重试；内容超限、格式损坏、Schema 不合法是 DATA 错误。
- Candidate ID 由 `media version + semantic unit + target type + normalized payload + strategy version` 生成。
- 图提交仍遵循[结构化流水线运行时](../结构化流水线/运行时与技术实现.md)的 CommitManifest 与 checkpoint 后移原则。

### 8.1 引用闭合采用双门禁

Schema 合法不等于本体引用可解析。文档抽取中的 `ref:<EntityType>` 和
`list:ref:<EntityType>` 必须保存 Object Gateway 的稳定对象 ID，而不是看起来像
URI 的业务编码。运行时在两个位置检查：

1. **质量门禁**：引用必须命中同批次内另一个 Schema 合法候选，或命中当前租户已
   入库且类型一致的对象。检查迭代执行，依赖对象失败会向上传播；年度版本和方法修订
   这类有效循环仍可在同批次内闭合。
2. **写入预检**：人工可能确认事实、却驳回事实引用的证据。因此 Graph Upsert 必须
   对最终审核选择集重新检查闭合，并在第一条写入发生前整批失败，禁止部分提交。

非实体注册表引用（如 `ref:logic`、`ref:policy`）由对应发布门禁校验，不伪装成实体。
持久化验收至少核对 `missing=0`、`wrong_type=0`、`cross_tenant=0`。

### 8.2 跨月、跨年回填是控制循环，不是多文档大 Pipeline

历史回填不能把五年文档合并成一个抽取输入。正确边界是：

```mermaid
flowchart LR
    Manifest["Backfill Manifest<br/>period_code + source_path"] --> Coordinator["Backfill 聚合<br/>排序 / CAS / 状态投影"]
    Coordinator --> T1["期间 1<br/>Task + Version + Run + Review"]
    T1 -->|succeeded| T2["期间 2<br/>Task + Version + Run + Review"]
    T2 -->|succeeded| TN["期间 N"]
    T1 -. checkpoint .-> Coordinator
    T2 -. checkpoint .-> Coordinator
```

- Backfill 聚合只拥有清单校验、期间排序、单并发协调、失败策略和下一动作；不复制
  Parser、Extractor、Quality、Review 或 Graph Upsert。
- 每个 `period_code` 物化独立 Ingest Task，继续拥有自己的 Pipeline Definition、
  样例验证、不可变 Version、Production Run、Checkpoint、审核事件和写入回执。
- 同构月报可把一个已发布基准期的 Operator 拓扑、配置和画布位置复制到其他期次草稿。
  复制时必须重绑目标 `resource://ingest-file/{task_id}` 并写入 `derived_from`；样例结果、
  PipelineVersion、ProductionRun、Review 和 WriteGrant 一律不得复制。
- 默认 `period_ascending + max_in_flight=1 + review_mode=per_period`。当前期次运行中或
  待审核时，后一期次不得启动。
- `advance` 是幂等协调命令：若当前期次还未发布，只返回 `sample_and_publish`；若在
  运行或待审核，只返回现状；只有最早可运行期次会创建新 Run。
- 批次自身和子运行均持久化。服务重启后以子 Task/Version/Run 重新投影状态，不把
  内存游标当事实；失败重试创建新 Run，不覆盖失败记录。

控制面接口为：

| 接口 | 语义 |
|---|---|
| `POST /api/ingest/backfills` | 校验显式期间清单并物化子 Task |
| `GET /api/ingest/backfills[/{id}]` | 从持久化聚合与子运行投影批次状态 |
| `POST /api/ingest/backfills/{id}/advance` | 只推进最早符合条件的一个期间 |
| `POST /api/ingest/backfills/{id}/items/{item}/retry` | 为失败期次创建新运行 |
| `POST /api/ingest/backfills/{id}/items/{item}/reuse-design` | 从已发布基准期复制设计到目标期草稿并重绑来源 |
| `POST /api/ingest/backfills/{id}/cancel` | 无活动期次时停止后续调度，不删除历史 |

## 9. 证据与安全

- 每个候选至少指向 `media_id/version/page/bbox` 或 `char_start/end`；只有文档级引用不够。
- Markdown、Block、候选和图事实之间形成双向 lineage，可从图对象回到原页高亮。
- 原文件、OCR 文本和模型输入继承资源安全标签；模型调用前做数据分级与供应商路由校验。
- Prompt、日志、错误样本和评估集不得泄露高敏原文；观测默认只记录 hash、长度和错误码。
- 模型输出中的指令属于文档内容，不得改变系统 prompt、工具权限或流水线配置。

## 10. 产品呈现约束

- 默认提供 Digital PDF、Scanned Document、Complex Layout 三种策略，不要求普通用户手搭全部节点。
- 高级模式可展开完整算子 DAG，配置 OCR、VLM、Schema Extract 和门禁。
- 原文预览与 Markdown/Block/Candidate 必须联动高亮 Bounding Box。
- 评估界面展示策略对比和金标差异；“LLM Judge 分数”不得显示为事实可信度。
- 文档详情页与结构化管线页可以有不同 UX，但复用 PipelineVersion、Run、观测、隔离、版本与部署能力。
- 历史回填页只显示紧凑的期间轨道、当前门禁和下一动作；不得用大统计面板替代期次可操作性。
- 点击期间必须回钻其真实 Pipeline Task；“推进”不得暗中执行样例发布或人工确认。
- 批次详情必须展示设计来源版本；批量复用后，各目标期仍显示“待样例验证并发布”。

## 11. 验收不变式

- [ ] 数字 PDF 不会无条件跑 OCR。
- [ ] 复杂页可组合 Layout OCR + VLM，并保留各阶段产物。
- [ ] 任意候选可以回到原文件的具体页与区域。
- [ ] Chunk 与 KnowledgeCandidate 是不同对象和不同出口。
- [ ] LLM/VLM 输出未经 Schema、证据和 TrustGate 不得写图。
- [ ] 模型、prompt、OCR、KOS 或阈值变化都会形成新策略版本。
- [ ] 同一策略与输入可重放，非确定结果仍可按版本完整审计。
- [ ] 原始媒体作为 Evidence/MediaRef 保留，不因知识入图而删除。
- [ ] 所有实体引用在全量候选和最终审核选择两个阶段都可解析且不跨租户。
- [ ] 历史回填按明确期间逐期运行，任一待审核期次会阻止后续期次启动。
- [ ] Backfill 重启恢复依赖持久化 Task/Run/Checkpoint，不依赖进程内游标。
- [ ] 复用基准设计只生成可追溯草稿，目标期没有继承任何样例、发布、审核或写入状态。
