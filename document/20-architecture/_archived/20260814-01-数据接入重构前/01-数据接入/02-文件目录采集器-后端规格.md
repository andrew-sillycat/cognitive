# 文件目录采集器 — 后端规格

> 配对 mock：`file-directory-collector.html` · 配对 PLM spec：`file-directory-collector-spec.md`
> 本文给后端：领域模型、API 契约、与术语库/Dataset 的集成、状态机、夜间调度。

---

## 0. 定位与边界

采集器面向**文件目录/桶**（数千文件、多类型、半结构化命名），把文件 profile 后写入 Dataset。**DB 源不经采集器**（元数据声明，读字典即可，属 DataSource.RefreshSchema 既有能力）。

边界：
- 采集器**只管"文件 → Dataset"**，不碰图谱身份（图谱身份归成图链 Load）。
- 采集器**不自建分类**，分类树骨架源自术语库。
- 采集器产出 Dataset，成图链消费 Dataset——单向，采集与成图分离。

依赖：
- **术语库**：分类树（领域/部门/文件类型，已支持父子层级）+ 词典（标准词、同义词归一）。
- **Dataset**（见 `datasource-dataset-model-spec`）：采集产物落此处。
- **LLM**：经框架注入的 chatClient/SkillRunner，**不新引 LLM SDK**（见成图链 spec §2.5）。

---

## 1. 领域模型

```go
package collector

// Collector 采集任务聚合根。一个文件目录/桶一个 Collector。
type Collector struct {
    ID          string
    SourceID    string         // 关联 DataSource（file 目录源）
    Bucket      string         // 桶/目录标识
    Prefix      string         // 前缀，如 chanyeduban/
    Status      CollectorStatus // draft / active / paused
    Config      CollectConfig  // 设计态配置（规则）
    Window      NightWindow    // 夜间调度窗口
    CreatedAt   string
    UpdatedAt   string
}

type CollectorStatus string
const (
    CollectorDraft   CollectorStatus = "draft"   // 设计态，未跑
    CollectorActive  CollectorStatus = "active"  // 已启用，按窗口跑
    CollectorPaused  CollectorStatus = "paused"
)

// CollectConfig 设计态配置（规则）。执行态只读。
type CollectConfig struct {
    TypeRoutes  []TypeRoute     // A 类型路由
    NameRules   []NameRule      // B 文件名提取规则
    ImpRules    []ImpRule       // C 重要性规则
    LlmProfile  LlmProfileConf  // LLM 画像配置（接 LLM 时）
}

// A 类型路由：扩展名 → 处理路径
type TypeRoute struct {
    Extensions []string // pdf, docx, xls, ofd, wps...
    Handler    HandlerKind // structured_parse | llm_extract | ofd_convert | fallback
    UseLLM     bool
}
type HandlerKind string
const (
    HandlerStructured HandlerKind = "structured_parse" // csv/xls，确定性 conf=1.0
    HandlerLLM        HandlerKind = "llm_extract"      // pdf/word/ofd，非确定 conf<1
    HandlerFallback   HandlerKind = "fallback"          // wps/未知，失败→红灯
)

// B 文件名提取规则：正则抽标签，归一到术语库标准词
type NameRule struct {
    ID         string
    Tag        string   // date | docno | dept | domain
    Pattern    string   // 正则
    TaxonomyID string   // 归一目标：术语库分类节点 ID（dept/domain 必填；date/docno 可空）
    // 例：domain 规则 Pattern 匹配文件名，命中后按 TaxonomyID（术语库领域树某节点）归类
}

// C 重要性规则
type ImpRule struct {
    Pattern    string   // 匹配条件（含发文号/年度计划关键词=高；征求意见稿/草稿=低）
    Level      ImpLevel // high | mid | low
}
type ImpLevel string
const (
    ImpHigh ImpLevel = "high"   // 优先跑
    ImpMid  ImpLevel = "mid"
    ImpLow  ImpLevel = "low"    // 靠后/跳过
)

// LLM 画像配置（HandlerLLM 时生效）
type LlmProfileConf struct {
    Enabled        bool
    Prompt         string   // 提示词
    ProcessMeta    bool     // 处理字段元数据（默认 true）
    ProcessContent bool     // 处理文档正文（开销大，长文本才开）
    ExtractFeature bool     // 抽派生特征
    ConfidenceThr  float64  // 低于此值 → 盲区，不落图
    LowConfDest    string   // gap（知识盲区）| adjudicate（冲突中心）
}

// NightWindow 夜间调度窗口
type NightWindow struct {
    Start      string // "22:00"
    End        string // "06:00"
    QuotaKind  string // token | file_count | duration
    QuotaValue int    // 配额上限，超出次日续跑
    MaxRetry   int    // 失败次夜重试次数
}
```

---

## 2. 文件状态机（4 灯）

```go
type FileStatus string
const (
    FileQueued   FileStatus = "queued"    // ⚪ 排队/跳过
    FileRunning  FileStatus = "running"   // 🟡 进行中
    FilePending  FileStatus = "pending"   // 🟡 待确认（LLM 产候选，待人工）
    FileFailed   FileStatus = "failed"    // 🔴 失败，可重试
    FileDone     FileStatus = "done"      // 🟢 已 profile，写入 Dataset
)
// 灯映射：queued/pending→⚪(pending 归黄) running/pending→🟡 failed→🔴 done→🟢
```

转移：
- `queued → running`（窗口内按重要性出队）
- `running → done`（profile 成功，写 Dataset）
- `running → pending`（LLM 产候选，待人工确认）
- `running → failed`（解析失败/超时/低置信）
- `failed → running`（次夜重试，≤MaxRetry）
- `pending → done`（人工确认后）

**聚合红绿灯（最差灯优先）**：分类节点状态 = 子节点最差灯（failed > pending/running > queued > done）。一支有 failed 则整支红。

---

## 3. 与术语库集成（结构性）

**状态树分类骨架 = 术语库分类树的投影。** 采集器不自建分类。

```go
// 采集器启动时拉术语库分类树（只读消费）
// GET /api/glossary/taxonomy?kind=domain|dept|filetype → TaxonomyTree
type TaxonomyNode struct {
    ID       string
    Name     string         // 标准词
    Kind     string         // domain | dept | filetype
    ParentID string         // 父子层级
    Aliases  []string       // 同义词（"金监局/金融局" → "金融工作局"）
    Children []TaxonomyNode
}
```

归类流程：
1. B 区 `NameRule` 用正则从文件名抽到原始词（如"区金融工作局反馈"）。
2. 按规则 `TaxonomyID` 指向的分类树，匹配 `Name`/`Aliases` 归一到标准节点。
3. 文件挂到该分类节点；状态树按分类树骨架渲染，红绿灯挂节点。

术语库改分类树 → 采集器下次拉取 → 状态树骨架变（已归类文件按新树重挂，运行状态保留）。

---

## 4. 与 Dataset 集成

采集产物落 Dataset（复用 `datasource-dataset-model-spec` 的 Dataset/Schema）：
- 每个文件 profile 完成 → 在父 DataSource 下创建/更新 `Dataset{Kind=file, Schema=字段画像, Status=parsed}`。
- 结构化文件（csv/xls）：调既有 `SchemaInferenceService` 推断 Schema。
- LLM 文件（pdf/word）：LLM 产候选 Schema + 语义标签，confidence<阈值 → 不落 Schema，进盲区。
- Dataset 是成图链的输入，采集只负责产 Dataset，不触发成图。

---

## 5. API 契约

### 采集任务配置（设计态）
```
GET  /api/collectors/{id}/config      → CollectConfig
PUT  /api/collectors/{id}/config      ← CollectConfig   // 改规则不影响已 profile 文件
POST /api/collectors                  ← 新建（SourceID + Bucket + Prefix）
```

### 目录文件清单
```
GET /api/collectors/{id}/files?status=&type=&domain=&q=&page=&size=
  → { items: [FileItem], total }
type FileItem struct {
    ID, Name, Ext, Status FileStatus
    Tags    []Tag            // [{kind:domain, value:"海洋金融", taxonomyID:...}, ...]
    Imp     ImpLevel
    ProfiledAt string
    ErrorReason string         // failed 时
}
```

### 状态树 report（执行态）—— 分类骨架源自术语库
```
GET /api/collectors/{id}/status-tree?groupBy=domain|dept|filetype
  → StatusTree
type StatusTree struct {
    Root  StatusNode
}
type StatusNode struct {
    TaxonomyID string         // 术语库分类节点 ID（root 为空）
    Name       string
    Kind       string         // domain | dept | filetype | root
    Light      string         // g | y | r | w（最差灯聚合）
    Counts     map[string]int // {done:1840, running:56, failed:23, queued:2008}
    Total      int
    Children   []StatusNode
    Files      []FileItem     // 叶层或展开时带
}
```

### 触发（执行态）
```
POST /api/collectors/{id}/trigger        // 立即触发（白天也可手动）
POST /api/collectors/{id}/window/start   // 夜间窗口启动（调度器调）
```

### 术语库分类树（采集器只读消费）
```
GET /api/glossary/taxonomy?kind=domain|dept|filetype  → TaxonomyTree
GET /api/glossary/dictionary?kind=domain              // 扁平词典（同义词归一用）
```

---

## 6. 夜间调度语义

- 调度器在 `NightWindow.Start`（22:00）触发 `/window/start`，`End`（06:00）停止。
- 出队顺序：按重要性（high 先）+ 同级按文件名/时间。
- 算力配额：超 `QuotaValue` 则暂停，未跑完的留 `queued`，次夜续跑。
- 失败重试：`failed` 文件次夜自动 `→ running`，重试次数 ≤ `MaxRetry`，超限标红不再重试（需人工）。
- 白天只读：可查 status-tree / files，不跑 profile（除非手动 `/trigger`）。

---

## 7. 后端任务拆分

1. **Collector 聚合根 + Config CRUD**：任务配置存取，设计态/执行态分离（执行态 PUT config 拒绝，或单独审计）。
2. **文件清单扫描**：列桶/目录文件，入库 FileItem（queued）。
3. **类型路由 + Handler**：structured_parse（复用 SchemaInferenceService）/ llm_extract（复用 chatClient）/ fallback。
4. **文件名规则引擎**：正则抽标签 + 术语库归一。
5. **状态机 + 状态树聚合**：4 灯转移 + 最差灯聚合，读术语库分类树建骨架。
6. **夜间调度器**：窗口触发、配额、重要性排队、失败重试。
7. **术语库分类树 API**：若术语库尚未暴露 `GET /glossary/taxonomy`，补此只读接口。
8. **Dataset 写入**：profile 完成写 Dataset（复用既有 Dataset 创建路径）。

---

## 8. Red Lines（后端）

1. Collector 不自建分类，分类树骨架只读消费术语库。
2. 改 Config 不影响已 profile 文件，仅对后续生效（版本化 Config）。
3. 只有 LLM handler 产非确定候选，confidence<阈值进盲区不落图；structured conf=1.0。
4. 夜间窗口批处理，白天不跑（手动 trigger 除外）；算力配额硬上限。
5. 采集只产 Dataset，不触发成图、不碰图谱身份。
6. LLM 经 chatClient 注入，不新引 LLM SDK。
7. DB 源不经 Collector。

## 9. 验收

- [ ] `GET/PUT /collectors/{id}/config` 设计态配置可存取；执行态 PUT 被拒。
- [ ] `GET /collectors/{id}/status-tree` 返回树，骨架 = 术语库分类树，节点带最差灯聚合。
- [ ] 文件名规则抽标签后按术语库归一（"金融局"→"金融工作局"）。
- [ ] 4 灯状态转移正确；failed 次夜重试 ≤ MaxRetry。
- [ ] 夜间窗口 22:00 起、配额满暂停、次日续跑；白天只读。
- [ ] profile 完成写 Dataset；structured 走 SchemaInferenceService，llm 走 chatClient。
- [ ] 术语库 `GET /glossary/taxonomy` 可用（若缺则补）。
