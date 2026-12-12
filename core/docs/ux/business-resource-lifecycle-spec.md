# 福田智库业务资源生命周期规格

> 2026-10-17 取舍：项目样例：六阶段门禁可借鉴，客户名称、文件数量和日期不构成全平台默认数据或通用规则。 [当前基线](PRODUCT-UX-MAP-V3.md)。

> 状态：UX/产品约束稿  
> 适用资源：`agent-data/福田项目/OBS测试文件` 作为单一业务资源“福田智库”  
> 核心原则：资源目录、资源加工、业务分类和知识发现是四个不同阶段，不得在一个采集页面中混为一体。

## 1. 资源定义

“福田智库”是一个 `BusinessResource`，目录中的 3,927 个 OBS 对象是它的 `ResourceItem`，不是 3,927 个业务资源。

```text
BusinessResource: 福田智库
└── ResourceItem: OBS Object
    ├── SourceMetadata
    ├── ContentArtifact
    ├── DerivedMetadata
    ├── ResourceRelations
    ├── CategoryAssignments
    └── ProcessingRecords
```

截至 2026-07-15，3,927 个本地对象均为 11 字节 `placeholder`。因此当前只能确认对象清单和文件名，不能声称已获得正文、正式分类或可用于知识发现的材料集合。

## 2. 六阶段生命周期

### 阶段 1：登记与对账 Register

**业务问题**：源端到底有什么，平台登记是否完整？

**输入**

- 连接定义：协议、Bucket、Prefix、只读范围；
- 源端对象清单；
- 源端基础属性：Object Key、ETag、大小、修改时间、权限引用。

**处理**

- 为资源和资源项分配稳定 ID；
- 保存源端路径和基础属性；
- 生成文件扩展名、源目录、登记状态等 L0 目录；
- 完成源端数量与平台登记数量对账。

**产物**

- `BusinessResourceProfile`；
- `ResourceItem` 清单；
- `SourceDirectoryView`；
- `ReconciliationReport`。

**准出条件**

- 资源责任方和连接责任方已指定；
- 对象清单可重复获取；
- 源端数量与登记数量差异有解释；
- 删除对象不会直接物理删除平台记录。

**福田智库状态**：部分完成。已登记 3,927 个本地对象，但未连接真实 OBS 清单，仍需源端对账。

### 阶段 2：原文获取与权限继承 Acquire

**业务问题**：平台是否取得真实内容，并且没有绕过源端权限？

**输入**

- 已登记的 `ResourceItem`；
- OBS 只读连接；
- 源端权限、密级或访问控制映射。

**处理**

- 抽样取回并验证连接；
- 获取真实二进制内容；
- 计算内容指纹；
- 使用文件签名识别真实 MIME，不信任扩展名；
- 继承或映射源端权限；
- 全量/增量同步并记录失败对象。

**产物**

- `ContentArtifact`；
- `ContentFingerprint`；
- `MimeVerification`；
- `AccessBinding`；
- `AcquisitionRun`。

**准出条件**

- 内容不再是 placeholder；
- 对象内容与源端 ETag/指纹一致；
- 权限映射可审计；
- 失败对象有明确清单和重试策略。

**福田智库状态**：阻塞。3,927 个对象内容均为 placeholder。

### 阶段 3：解析与结构化 Parse

**业务问题**：平台能否稳定读懂不同文件格式的原文结构？

**输入**

- 真实 `ContentArtifact`；
- `ParserRoute`；
- OCR、表格和版式解析实现。

**处理**

- PDF/OFD/Office/表格按真实 MIME 路由解析；
- 识别标题、章节、段落、表格、附件和版记；
- OCR 扫描件；
- 记录位置坐标和解析质量；
- 原文与解析结果分开保存。

**产物**

- `ParsedDocument`；
- `DocumentStructure`；
- `TextSegment`；
- `TableArtifact`；
- `ParseQualityReport`。

**准出条件**

- 每种格式有明确解析器和失败语义；
- 解析结果可定位回原文；
- 低质量、加密和无法解析对象进入待处理；
- 不用 LLM 输出覆盖原始解析结果。

### 阶段 4：资源整理与治理 Organize

**业务问题**：资源项如何被找到、去重、关联和治理？

**输入**

- 源端元数据；
- 解析结构；
- 显式的元数据提取规则和目录规则。

**处理**

- 提取文号、发布机关、日期等候选元数据；
- 识别重复、附件、签章件、草稿和版本族；
- 建立 L0/L1 资源目录：源位置、格式、时间线索、内容状态、加工状态、权限状态；
- 用户保存资源查询视图；
- 所有推断字段保留依据、置信度和规则版本。

**产物**

- `DerivedMetadata`；
- `DocumentFamily` / `DocumentVersion`；
- `AttachmentRelation` / `DuplicateRelation`；
- `ResourceDirectoryDef`；
- `GovernanceIssue`。

**准出条件**

- 目录节点都有明确字段或谓词依据；
- 未知、冲突和未设置有独立节点；
- 被忽略对象仍保留在资源清单和审计中；
- 文件名推断不得冒充正文确认事实。

**边界**：本阶段不依赖业务本体，也不生成正式业务分类。

### 阶段 5：分类绑定与验证 Classify

**业务问题**：在明确分类知识下，资源项在业务上属于什么？

**输入**

- 已发布的 `ClassificationScheme/KOS Release`；
- 分类对象和粒度；
- `ClassificationLogic`；
- 可定位的原文证据。

**处理**

- 选择分类对象：DocumentVersion、Section、Table 等；
- 选择分类维度：材料类型、业务主题、组织、知识用途等；
- 绑定 KOS 版本、分类范围和 Logic 版本；
- 抽样预演；
- 检查准确性、UNKNOWN、冲突和证据完整性；
- 通过后执行全量分类；
- 生成业务分类关系目录。

**产物**

- `ClassificationBinding`；
- `CategoryAssignment`；
- `ClassificationEvidence`；
- `BusinessDirectoryView`；
- `ClassificationValidationRun`。

**准出条件**

- 只能绑定已发布的 KOS；
- UNKNOWN 合法存在；
- 每项分类可解释到分类体系、Logic 和原文证据；
- 新类别只能作为候选进入知识底座演进，不能在执行时偷偷创建。

### 阶段 6：发布供给与持续运营 Supply

**业务问题**：哪些经过治理的内容可以在什么目的下供给知识发现、验证和运行？

**输入**

- 可用资源项；
- 资源目录和业务分类目录；
- 明确的 `DiscoveryIntent` 或消费契约；
- 权限和有效性约束。

**处理**

- 围绕知识发现目标执行材料选择 Logic；
- 组织权威依据、过程材料、案例、反例和边界证据；
- 用户确认纳入/排除理由；
- 冻结 `MaterialSetSnapshot`；
- 发布供给契约；
- 记录下游使用、运行反馈和源端增量影响；
- 资源或规则变化时计算重处理和重验证范围。

**产物**

- `CandidateMaterialSet`；
- `MaterialSetSnapshot`；
- `ResourceSupplyContract`；
- `UsageLineage`；
- `ImpactReport`。

**准出条件**

- 候选材料集合必须绑定具体发现目标；
- 纳入、排除、覆盖和证据角色可解释；
- 下游引用固定资源与规则版本；
- 新增、修改、删除和规则升级有增量处理策略。

## 3. 四类对象不得混用

| 对象 | 回答的问题 | 产生阶段 |
|---|---|---|
| `ResourceDirectoryView` | 资源怎样浏览和治理？ | 阶段 1/4 |
| `BusinessDirectoryView` | 在已发布分类知识下属于什么？ | 阶段 5 |
| `CandidateMaterialSet` | 为某个知识目标为什么选择这些材料？ | 阶段 6 |
| `MaterialSetSnapshot` | 某次发现实际固定使用了哪些版本？ | 阶段 6 |

## 4. 资源准备计划

“资源准备任务”必须是由具体阶段门禁失败触发的计划实例，不允许使用无目标的泛化名称。

```text
Readiness Check 失败
        ↓
匹配阶段任务模板
        ↓
展示问题、证据、目标、步骤、责任人与验收条件
        ↓ 用户确认
创建 ResourcePreparationPlan
        ↓
产生一次或多次 PreparationRun
```

福田智库当前只应建议第一张计划：

```text
名称：取回福田智库 OBS 原始对象
所属阶段：2 原文获取与权限继承
触发证据：3,927 个对象均为 11 B placeholder
责任角色：数据连接管理员
阻塞影响：正文解析、业务分类、知识发现均不可开始
```

计划不得同时包含分类和知识发现。完成阶段 2 后，系统根据新的检查结果再建议阶段 3 的解析计划。

## 5. UX 约束

福田智库资源工作台保留：

```text
总览｜资源目录｜全部对象｜待处理｜采集与加工｜加工记录｜使用关系
```

- “资源目录”只呈现有明确规则依据的 L0/L1 目录；
- 未绑定 KOS 时不得展示正式业务分类关系目录；
- “采集与加工”按六阶段呈现计划和阶段门禁；
- “加工记录”展示计划运行，不混入业务主题树；
- “使用关系”只展示真实下游引用；
- 业务用户看目标、状态和待处理；连接参数、解析器、预算、重试放高级配置。

