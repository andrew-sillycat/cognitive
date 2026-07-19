# 能力编排 — 声明式构建线性管道,跑 + 调试

> 两条核心动作:**构建编排**(从已声明能力池选能力 → 排线性序列 → 引擎校验相邻 schema 衔接 → 保存产变更提案)与**运行调试**(跑整条/单步 + 临时改着跑)。
> 仿 Palantir AIP block 串接:一个能力 = 配齐 6 部分的原子执行单元(仅 eval_kind=llm 的能力调 LLM,deterministic 零 LLM);编排 = 线性能力链,前能力 output 自动喂后能力 input。
> 核心命题:**结构隔离即防幻觉**——llm 能力调 LLM 时,prompt 只含本能力 input + ②a 数据范围的最小投影,物理上看不到原始文件、别能力中间态、对话历史。这是用户看得见的信任锚,不是口头声明。
> **构建是声明式的,不是画布拖拽**——FDE 从左侧能力池点「+」把能力作为 block 串到管道末尾(前能力 output 自动喂后能力 input),衔接是否成立直接标在两块之间的连线上(绿=output⊇input / 黄=缺 input);不画布拖拽、不分叉汇聚(Phase 2)。FDE 在已建编排上可**临时改着跑**(改 6 部分可调项,本次运行生效不落库),满意→提交回 YAML(走变更提案)。这把"调试"与推理中心"只读观测"拉开差距。
> **编排不是判断主体**:能力编排是**加工时的生产管道**(有向、一次性,把原料加工成知识/产出),不是判断主体——我们的判断主体是声明式事理(Logic 一等规则对象,引擎止于触发)。LLM 在编排里是加工知识的工人,不是持有规则的法官。借 AIP 的工程外壳(块串接/调试/版本),不退回"用 LLM block 拼业务逻辑"的内核。详见 §关系。

**状态：** draft
**负责人：** PLM → Web + Backend
**路由：** `/explore/ai-workbench/capability-orchestration`
**Mock：** `capability-orchestration.html`

---

## 1. Goal

FDE **构建**一个编排:从左侧已声明能力池(ontology-first pack YAML 里定义的 capability)点「+」把能力作为 block 串到管道末尾 → 引擎校验相邻能力 output_schema ⊇ input_schema,衔接是否成立直接标在两块连线上(绿/黄)→ 保存产变更提案。**运行调试**:跑整条 + 单步,临时改着跑(改可调项本次生效不落库,满意提交回 YAML)。每个能力是配齐 6 部分的原子执行单元(仅 llm 类调 LLM,deterministic 零 LLM);前能力 output 自动喂后能力 input。防幻觉靠结构隔离:llm 能力调 LLM 时,上下文只含本能力 input + ②a 数据范围的最小投影,看不到原始文件/别能力中间态/对话历史。

构建是**声明式**的(点「+」串 block 的垂直管道,非画布拖拽),与"编排是 YAML 声明"一致;画布拖拽/DAG 分支汇聚为 Phase 2。FDE 在已建编排上可临时改着跑,这把"调试"与推理中心"只读观测"拉开差距。本页与推理中心差异:推理中心只读观测平台能力,本页是 FDE 构建 + 改着跑 + 调试 + 回写。

**能力的 6 部分定义(本规格核心):**

| # | 部分 | 含义 | 本次运行可临时改? |
|---|------|------|------------------|
| ① | input | 上一个能力的 output(管道自动对接) | 否(由管道决定) |
| ②a | 数据范围 | 选对象/属性/关系,让数据**最小范围**进 context | ✅ 可改(收窄/放宽本体范围) |
| ②b | 提示词 | 本能力的提示词 | ✅ 可改 |
| ③ | 工具 | 本步能调哪些工具(字典/知识库/检索…) | ✅ 可改(勾选) |
| ④ | 语义步骤 | step-by-step 推理语义(提示词工程主体) | ✅ 可改 |
| ⑤ | 执行模型 | 跑哪个模型(下拉,源 = 智能底座在线模型) | ✅ 可改 |
| ⑥ | output | 结构化产出 schema | 否(声明期定,运行期不改) |

- ①⑥ 是 IO,声明期定;②a②b③④⑤ 是运行期可调的"调试面"。
- **deterministic 能力的 ②b 提示词 / ④ 语义步骤 / ⑤ 模型应为空(N/A)**——它零 LLM,这三部分对它无意义;声明期静态校验这三项必空,运行时兜底拒绝注入 LLM。
- 能力有三段式执行定性 **eval_kind**:
  - **deterministic**(零 LLM,②b/④/⑤ 必空;声明期静态校验为主,运行时兜底拒绝 LLM 注入)
  - **llm**(唯一允许 LLM,上下文 = 本能力 input + ②a 数据范围投影)
  - **validate**(校验/写闸,经 ChangeProposal)

**线性管道示例(知识入图编排):**
```
S1 parse(deterministic) → S2 extract_structure(deterministic)
→ S3 identify_entities(llm,唯一 LLM 步) → S4 preview_mapping(deterministic,投影不写库)
→ S5 confirm_ingest(validate,经 ChangeProposal 写闸)
```

**政务报告案例(服务业报告撰写,完整案例见 `80-samples/福田拟办/服务业报告-编排案例.yaml`):**
```
S1 口径锁定(det) → S2 取数(det) → S3 数据校验(det)
→ S4 撰写正文(llm,唯一 LLM 步) → S5 SOP规则校核(det) → S6 定稿入库(validate,写闸)
```
> 把「服务业报告撰写SOP」编译成能力链,以「福田区2025年服务业发展情况报告(v10)」为产出样本。要点:报告 80% 是数据+事实(取数/校验走 det 零 LLM 可复算),20% 机关语体织布(S4 唯一调 LLM)。SOP 的写法编进 S4 的 ②b/④,SOP 硬规则(口径不混搭/判断必带数据/大帽子/"从分项看"→"从细分行业看")做成 S5 的确定性检测——**这是把老法师批注经验固化成护栏,使编排区别于"AI 套模板写报告"**。数据弹药来自采集器 profile 出的 Dataset,整条线闭合(采集→Dataset→编排取数→报告)。防幻觉:S4 只见数据投影,看不到原始文件,LLM 不能编造未提供的数字/项目。

---

## 1.5 能力编排与事理引擎的关系(执行模型分层,不点破 Backend 会蒙)

本规格建在**线性管道**执行模型上(S1→Sn,前 output 喂后 input,按声明顺序跑)。但平台架构内核是另一个模型——**事理引擎止于触发**(读规则+事实→算到了没→发信号,数据驱动、被动响应)。二者是两种执行模型,必须分层定位,否则 Backend 面对两套执行内核不知谁调谁。

| | 线性管道(能力编排,本规格) | 事理引擎(Logic 一等规则,平台核心) |
|---|---|---|
| 驱动 | **流程驱动**:声明的顺序 | **数据驱动**:事实变化触发 |
| 时序 | 主动、有向、一次跑完 | 被动、无序、持续响应 |
| 形态 | 命令式 pipeline | 声明式 reactive |
| 典型 | parse→extract→ingest(ETL 加工) | "状态停留7天→触发提醒" |

**分层定位:**

- **能力编排 = 生产管道(加工时)**:把原料加工成知识/产出的生产线,有向、一次性。知识入图(parse→commit)、来文→拟办意见属此类。
- **事理引擎 = 常驻规则(响应时)**:知识造好后声明在本体里、被事实持续触发(超时→提醒)。属事理,不在本规格。
- **编排可调事理,但不取代事理**:编排某步可调用事理(查一条规则命中状态),但编排本身不是事理——编排跑完即止,事理常驻。

**判断不上连线(守非工作流):** 管道里判断封装在能力内部(尤其 llm 能力),流转本身不含判断逻辑——是数据处理流水线,不是 if-else 工作流。**一旦出现"S3 产出 X 就跳 S5 否则跳 S4"的条件分支,就滑向工作流**——这是 DAG(Phase 2)真正该警惕的,不只是"复杂度"。Phase 2 引入 DAG 必须守住"判断不上连线"。

> 与"别把认知做成工作流"的关系:那条警告的是判断硬编码进流转。本规格的管道不犯(判断在能力内),但前提正是判断不泄漏到连线上。

---

## 2. Scope In / Out

### Scope In
- **编排列表(首屏主轴)**:每个编排一行,显示编排名 + 能力数 + 跑过次数 + 最近状态;顶部统计条(编排数/能力总数/近7天运行/成功率)。点行 → 进入能力链
- **构建编排(声明式构建器)**:`[＋新建编排]` 打开构建视图(非画布)。仿 AIP block 串接:左 = 已声明能力池(按 eval_kind 分组,可搜,每项点「+」把该能力作为 block 串到管道末尾,显示 input/output schema 摘要 + reused_by);右 = 垂直 block 管道(从 INPUT 芯片起,按串入顺序 S1→Sn 堆叠 block 卡片,块间连线 = 数据流 + 衔接校验色标;末块 OUTPUT 芯片)。点「+」即串入管道末尾;块卡片支持 ↑↓ 重排 / × 移除。连线色标:绿 = 前块 output ⊇ 后块 input ✓ / 黄 = 缺 in:{字段}(本轮 duck-typing)。首能力 input 由构建者声明(initial_input_schema);末能力若为 validate 标写闸
- **构建就绪态**:序列至少 2 能力 + 所有相邻衔接校验通过 + 命名唯一 → 允许保存;foot 文案随缺项变化
- **保存编排**:保存产一条变更提案(新增编排声明落 YAML),审批后生效;编排创建即与 YAML 单一来源对齐
- **能力链视图**:选中编排后横向展示 S1→S5 能力链,每节点显示能力名 + eval_kind 色标(deterministic 灰 / llm 蓝 / validate 绿)+ 运行状态(待跑/跑中/完成/失败)
- **整条运行控制**:`[▶ 跑整条]` `[⏸ 中断]` `[↶ 回退到某步]`;失败即 halt,保留已完成能力产出;支持重跑单步,不强制整条重跑
- **能力调试抽屉**:点单能力节点打开。上半 = 6 部分配置(① input / ⑥ output 只读;②a②b③④⑤ 可临时改)+ 隔离上下文显式面板(本步可见: input + 数据范围 / 本步不可见: 原始文件·别能力中间态·对话历史);下半 = 本步产出 + 证据(source/line_range/置信度)
- **临时改着跑**:改 ②a②b③④⑤ 仅本次运行生效,不落 YAML;`[用此配置跑此步]` 用当前临时配置跑本步;`[满意→提交回YAML]` 产 ChangeProposal 落库
- **隔离上下文可见性面板**:把"防幻觉结构闸"变成用户看得见的信任锚——显式列出本步可见 / 不可见的数据边界
- **能力复用提示**:构建时能力池显示每个能力被几个编排引用;提交回 YAML 时,若该能力被多编排引用,提示"改此能力 YAML 影响所有引用编排"
- **相邻能力 schema 契约**:引擎校验相邻能力 output_schema ⊇ input_schema;构建时实时校验,运行时校验,不符标黄警告

### Scope Out
- 能力 6 部分的声明编辑(创建/定义新能力)——属于 pack YAML 声明层,不在本页编辑;本页只从已声明能力池勾选 + 临时改着跑
- 画布拖拽编排(DAG/分支汇聚/条件跳转)——Phase 2;本轮构建器只线性序列(勾选+排序,非自由画布)
- 模型注册表/模型卡片管理——属于「智能底座」(T-011);本页 ⑤ 下拉只读复用其在线模型
- 推理中心的能力观测/执行记录/模型对比——属于推理中心(T-012);本页是 FDE 构建 + 调试 + 回写,不是只读观测
- ChangeProposal 审批流 UI——本页只产提案,审批另走
- 完整 JSON Schema 校验引擎——Phase 2,本轮命名引用 + duck-typing(字段名+类型粗校验)
- 真实 LLM 联调——本轮 mock 产出,标 Phase 2

---

## 3. ASCII UX

### 3.0 视图 · 构建编排(声明式构建器,点「＋新建编排」打开)

```
← 返回编排列表                                              [取消] [保存(产变更提案)]

新建编排              像串 AIP block 一样:点能力池「+」串到管道末尾,前块 output 自动
                      喂后块 input,衔接是否成立直接标在两块之间的连线上(绿/黄)

编排名 [督办月报生成________]   首能力 input(声明) [monthly_data_snapshot________]

┌─ 已声明能力池(点「+」串到管道末尾) ──┐  ┌─ 垂直 block 管道 ─────────────────────┐
│ 🔍 搜索能力…                          │  │ ┌─ INPUT · monthly_data_snapshot ─┐ │
│                                       │  │ └─────────────────────────────────┘ │
│ ▒ deterministic                       │  │           ↓ 首能力·input=声明入口 ✓ │
│  + 取数     det  in:rows out:dataset  │  │ ┌─────────────────────────────────┐ │
│  ✓ 汇总     det  in:dataset out:metrics│ ←│ │ S1 取数  ▒det  ↑ ↓ ×            │ │
│  + 模板套用 det  in:metrics out:doc   │  │ │ in: snapshot · out: dataset    │ │
│                                       │  │ └─────────────────────────────────┘ │
│ ■ llm                                 │  │           ↓ dataset ⊇ dataset ✓  │
│  ✓ 撰写     llm  in:metrics out:草稿  │  │ ┌─────────────────────────────────┐ │
│  + 归因分析 llm  in:metrics out:analysis│ │ │ S2 汇总  ▒det  ↑ ↓ ×            │ │
│                                       │  │ │ in: dataset · out: metrics     │ │
│ ▲ validate                            │  │ └─────────────────────────────────┘ │
│  ✓ 定稿入库 val  in:定稿 out:batch_id │  │           ↓ metrics ⊇ metrics ✓ │
│   写闸                                │  │ ┌─────────────────────────────────┐ │
│                                       │  │ │ S3 撰写  ■llm  ↑ ↓ ×            │ │
│ ⓘ 能力 6 部分在 pack YAML 声明,       │  │ │ in: metrics · out: 草稿         │ │
│   本页只串入不改定义                  │  │ └─────────────────────────────────┘ │
└───────────────────────────────────────┘  │           ↓ 草稿 ⊇ 草稿 ✓       │
  (✓=已串入管道)                            │ ┌─────────────────────────────────┐ │
                                           │ │ S4 校核  ▒det  ↑ ↓ ×            │ │
                                           │ │ in: 草稿 · out: 定稿            │ │
                                           │ └─────────────────────────────────┘ │
                                           │           ↓ 定稿 ⊇ 定稿 ✓       │
                                           │ ┌─────────────────────────────────┐ │
                                           │ │ S5 定稿入库 ▲val 写闸  ↑ ↓ ×    │ │
                                           │ │ in: 定稿 · out: batch_id        │ │
                                           │ └─────────────────────────────────┘ │
                                           │ ┌─ OUTPUT · batch_id(绿) ────────┐ │
                                           │ └─────────────────────────────────┘ │
                                           └──────────────────────────────────────┘

衔接校验(相邻 output_schema ⊇ input_schema,本轮 duck-typing,标在连线上)
  S1→S2 ✓ · S2→S3 ✓ · S3→S4 ✓ · S4→S5 ✓    全部通过

就绪态:序列 5 能力 · 衔接全通过 · 命名唯一           [保存产变更提案 →]
  ⚠ 若串入能力导致衔接断:两块连线标黄"缺 in:metrics",
    保存禁用,foot 提示"衔接断在 S1→S2,补能力或调整序列"
```

**块间串接必须可见(HTML 渲染要求,不是细线 + 文字):**
- 每张 block 卡片**在卡内显式画出 in/out 端口**(`[in] snapshot` / `[out] dataset`),端口带 schema 值;卡内端口即块的数据边界,不是藏在正文里的 `in:x / out:y` 文字。
- 块间连线是**粗管道 + 上下文切换 chip**,不是 2px 细线:chip 形如 `▼ out:dataset ──▶ in:metrics ⊇ 衔接成立 ✓`(绿)或 `▼ out:metrics ──▶ in:草稿 ⊉ 断链 · 缺 in:草稿`(黄);连线竖条颜色随衔接结果(绿/黄)。
- **llm block 卡内底部画隔离上下文条**:虚线蓝框,标 `切上下文 · 防幻觉 | ✓ 仅见: 本步 in(草稿) + ②a 数据范围投影 | ✕ 隔离: 原始文件 · 别能力中间态 · 对话历史`。把"切上下文"做成卡上可见的信任锚,不只是调试抽屉里才有。
- **串接即切上下文**:块间连线 = 上一块的上下文到此为止、下一块开新上下文。逻辑藏在 prompt 链 + block 连线里,这是用 AI 的核心,所以串接必须一眼看出来。

### 3.1 视图 A · 编排列表(首屏)

```
能力编排                                              [交互为草稿 · 以 spec.md 为准]

┌──────────────────────────────────────────────────────────────────────────────┐
│ 🔗 结构隔离即防幻觉。llm 能力调 LLM 时,prompt 只含本能力 input + 数据范围最小 │
│   投影,看不到原始文件/别能力中间态/对话历史。临时改配置仅本次运行生效,满意→   │
│   提交回 YAML(走变更提案)。编排是 YAML 声明的,不画布拖拽。                  │
└──────────────────────────────────────────────────────────────────────────────┘

编排 · 共 4 · 能力总数 22 · 近7天运行 28 · 成功率 88%        [＋新建编排]

┌──────────────────────────────────────────────────────────────────────────────┐
│ 知识入图                                                     5 能力 · 跑过 12 次 │
│ S1 parse → S2 extract_structure → S3 identify_entities → S4 preview → S5 commit │
│ 最近:成功 · 入图 4实体/5边 · 2天前                          [选这个→进入能力链] │
├──────────────────────────────────────────────────────────────────────────────┤
│ 督办OA起草                                                   7 能力 · 跑过 8 次  │
│ S1 取材 → S2 拟纲 → S3 起草(llm) → S4 校核 → S5 套红 → ...       │
│ 最近:跑中 · 第3步                                            [选这个→进入能力链] │
├──────────────────────────────────────────────────────────────────────────────┤
│ 服务业报告撰写                                               6 能力 · 跑过 5 次  │
│ S1 口径锁定 → S2 取数 → S3 数据校验 → S4 撰写(llm) → S5 SOP校核 → S6 定稿入库  │
│ 最近:成功 · 6段成稿/校核0违规 · 1天前                       [选这个→进入能力链] │
├──────────────────────────────────────────────────────────────────────────────┤
│ 指标口径发现                                                 4 能力 · 新         │
│ S1 采集 → S2 归并(llm) → S3 校验 → S4 入库(validate)          │
│ 最近:未跑过                                                  [选这个→进入能力链] │
└──────────────────────────────────────────────────────────────────────────────┘

ⓘ 「＋新建编排」打开声明式构建器(勾选能力池 + 排线性序列 + 衔接校验)。
  画布拖拽 / DAG 分支汇聚为 Phase 2,本轮不出现。
```

### 3.2 视图 B · 能力链(选中「知识入图」后)

```
← 返回编排列表

知识入图编排 · 5 能力                                   最近运行:成功(2天前)
S1 parse → S2 extract_structure → S3 identify_entities → S4 preview_mapping → S5 confirm_ingest

┌────────┐   ┌────────┐   ┌────────┐   ┌────────┐   ┌────────┐
│ S1     │──▶│ S2     │──▶│ S3     │──▶│ S4     │──▶│ S5     │
│ parse  │   │extract │   │identify│   │preview │   │confirm │
│ ▒det   │   │ ▒det   │   │ ■llm   │   │ ▒det   │   │ ▲val   │
│ ✓完成  │   │ ✓完成  │   │ ✓完成  │   │ ✓完成  │   │ ✓完成  │
│resolved│   │resolved│   │resolved│   │resolved│   │resolved│
│ by规则 │   │ by规则 │   │ byGLM-4│   │ by规则 │   │ by人确认│
│ 1.2s   │   │ 0.8s   │   │ 4.6s   │   │ 0.5s   │   │ —      │
└────────┘   └────────┘   └────────┘   └────────┘   └────────┘
   点节点→打开调试抽屉(右侧)         色标:▒det确定性 ■llm ▲validate写闸

         [▶ 跑整条]  [⏸ 中断]  [↶ 回退到某步]  [重跑单步]

运行态:每步实时刷新 resolved_by + 产出摘要 + 证据。失败即 halt,保留已完成产出。
写闸:S5 confirm_ingest(validate)经 ChangeProposal 确认才入库,不裸写。
```

### 3.3 视图 C · 能力调试抽屉(点 S3 identify_entities · llm 步)

```
┌─ S3 identify_entities · llm 能力 ──────────────────────────── [×] ┐
│ 唯一允许 LLM 的步。上下文只含本步 input + ②a 数据范围投影(防幻觉)│
│                                                                   │
│ ▍6 部分配置                                                       │
│ ┌─────────────────────────────────────────────────────────────┐ │
│ │ ① input          [只读·管道决定] S2 extract_structure 产出   │ │
│ │                   {segments[], headings[], meta}             │ │
│ │                                                             │ │
│ │ ②a 数据范围  [可改·本次运行]    来源:本体工作台 active       │ │
│ │   目标对象(让数据最小范围进 context)                         │ │
│ │   ☑ 任务  ☑ 专项  ☑ 反馈  ☑ 复核记录  ☐ 单位(本次取消)     │ │
│ │   目标属性: name·status·owner·deadline                       │ │
│ │   目标关系: 分配给·包含·复核                                  │ │
│ │                                                             │ │
│ │ ②b 提示词   [可改·本次运行]                                  │ │
│ │   ┌─────────────────────────────────────────────────────┐   │ │
│ │   │ 从下面 segments 中识别任务/专项/反馈/复核记录实体,   │   │ │
│ │   │ 只输出 ②a 勾选范围内的对象。每条带 source 行号。    │   │ │
│ │   │ 不在范围内的实体不要输出。                            │   │ │
│ │   └─────────────────────────────────────────────────────┘   │ │
│ │                                                             │ │
│ │ ③ 工具      [可改·勾选]                                     │ │
│ │   ☑ 字典匹配  ☑ NER  ☐ 知识库检索  ☐ 外部API              │ │
│ │                                                             │ │
│ │ ④ 语义步骤  [可改·本次运行]                                  │ │
│ │   1. 逐 segment 扫描候选实体                                │ │
│ │   2. 用 ②a 范围裁剪:不在范围的丢弃                         │ │
│ │   3. 回链 source 行号                                       │ │
│ │   4. 输出结构化 entities[]                                   │ │
│ │                                                             │ │
│ │ ⑤ 执行模型  [可改·下拉]   GLM-4 ▾   (源:智能底座在线模型)  │ │
│ │                                                             │ │
│ │ ⑥ output schema  [只读·声明期定]                            │ │
│ │   {entities[{name,mapped_type,excerpt,confidence,source}]}  │ │
│ └─────────────────────────────────────────────────────────────┘ │
│                                                                   │
│ ▍隔离上下文 · 防幻觉信任锚                                        │
│ ┌─────────────────────────────────────────────────────────────┐ │
│ │ ✅ 本步可见          │ ❌ 本步不可见(物理隔离)              │ │
│ │ ─────────────────── │ ───────────────────────────────────── │ │
│ │ • 本步 input(S2产出)│ • 原始文件(局务会纪要.pdf 全文)      │ │
│ │ • ②a 数据范围投影   │ • 别能力中间态(S1/S4/S5 产出)        │ │
│ │   (任务/专项/反馈/   │ • 对话历史 / FDE 调试指令            │ │
│ │    复核记录的最小投影)│ • 本体全文(只见所选范围投影)        │ │
│ └─────────────────────────────────────────────────────────────┘ │
│ ⓘ 这就是防幻觉的结构闸。llm 步调 LLM 时,引擎只拼装左侧数据进   │
│   prompt,右侧物理上不进 context。改 ②a 即收窄可见范围。        │
│                                                                   │
│ ▍本步产出 + 证据                                                  │
│ ┌─────────────────────────────────────────────────────────────┐ │
│ │ resolved_by: GLM-4 · 耗时 4.6s · 置信度 0.92                │ │
│ │ entities(4):                                                 │ │
│ │   • 专项 水利口   type=Project  L12  conf 0.96               │ │
│ │   • 任务 A项目    type=Task    L19  conf 0.92               │ │
│ │   • 任务 B项目    type=Task    L21  conf 0.91               │ │
│ │   • 反馈 进度滞后  type=Feedback L34 conf 0.78               │ │
│ │ 证据:source=obs://.../局务会纪要-0515.pdf · L12/L19/L21/L34 │ │
│ └─────────────────────────────────────────────────────────────┘ │
│                                                                   │
│ [用此配置跑此步]  [满意→提交回YAML]                               │
│  ↑ 临时配置仅本次跑     ↑ 产 ChangeProposal 落库                │
│                                                                   │
│ ⚠ 此能力被「知识入图」「指标口径发现」2 个编排引用。提交回 YAML   │
│   将影响所有引用编排(提交时再确认)。                            │
└───────────────────────────────────────────────────────────────────┘
```

### 3.4 临时改着跑 → 提交回 YAML

```
[用此配置跑此步] 后:
  · 用当前临时配置(②a 取消了「单位」)重跑 S3
  · 产出实时刷新到「本步产出」区
  · YAML 未动 · 顶部标记「本次运行有未提交的临时改动」

[满意→提交回YAML]:
┌─ 提交回 YAML ───────────────────────────────────── [×] ┐
│ 把本次临时改动落回能力 YAML。此能力被 2 个编排引用。    │
│ 改动:                                                  │
│   ②a 数据范围: 取消勾选「单位」                        │
│   ⑤ 执行模型: GLM-4 → GLM-4-Plus                       │
│ 将产一条变更提案,审批后生效,影响所有引用编排。         │
│                              [取消] [产变更提案→]      │
└────────────────────────────────────────────────────────┘
```

---

## 4. Data Binding

| 区域 | 字段 | 合约来源 | Phase |
|------|------|---------|-------|
| 编排列表 | orchestrations[]（id, name, capability_count, run_count, last_run{status, summary, at}, capabilities_preview[]） | `GET /api/cognitive/orchestrations` | 1 |
| 编排统计条 | stats{orchestration_count, capability_total, runs_7d, success_rate} | `GET /api/cognitive/orchestrations/stats` | 1 |
| 已声明能力池(构建器左栏) | capability_pool[]（id, name, eval_kind, input_schema, output_schema, reused_by[], description） | `GET /api/cognitive/capabilities` | 1 |
| 衔接校验(构建器实时) | {from_step, to_step, valid, gap_fields[]} | `POST /api/cognitive/orchestrations/validate-sequence` {capability_ids[]} | 1 · duck-typing |
| 保存编排(构建器) | {name, initial_input_schema, sequence[{capability_id, step}]} → 产 ChangeProposal | `POST /api/cognitive/orchestrations` | 1 |
| 单编排能力链定义 | orchestration{id, name, capabilities[{step, name, eval_kind, input_schema, output_schema, six_parts{input, data_scope, prompt, tools, semantic_steps, model, output}, reused_by[]}]} | `GET /api/cognitive/orchestrations/{id}` | 1 |
| 跑编排(整条) | RunRequest{initial_input, overrides?} → RunResponse{run_id} | `POST /api/cognitive/orchestrations/{id}/runs` | 1 |
| 跑单步(用临时配置) | {step, six_parts_override{②a②b③④⑤}, input?} | `POST /api/cognitive/orchestrations/{id}/runs/{run_id}/steps/{step}/rerun` | 1 |
| 运行态步进 | run{id, status, steps[{step, state, resolved_by, duration, summary, evidence}]} | `GET /api/cognitive/orchestrations/runs/{run_id}` | 1 |
| 单能力产出/证据 | step{output, evidence{source, line_range, confidence}, context_snapshot{visible[], hidden[]}} | `GET /api/cognitive/orchestrations/runs/{run_id}/steps/{step}` | 1 |
| 隔离上下文投影 | context_snapshot{visible[], hidden[]} | run step 的 context_snapshot(复用 CapabilityRun) | 1 |
| 中断/回退/重跑 | {halt|rewind|rerun, target_step?} | `POST /api/cognitive/orchestrations/runs/{run_id}/{halt|rewind|rerun}` | 1 |
| 提交配置回 YAML | {orchestration_id, capability_step, six_parts_delta} → 产 ChangeProposal | `POST /api/cognitive/orchestrations/{id}/propose-change` | 1 |
| ⑤ 在线模型下拉源 | models[]（id, name, provider, online） | `GET /api/cognitive/ai-foundation/models`(复用智能底座) | 1 |
| ②a 数据范围(对象/属性/关系) | ontology_types[], ontology_relations[] | `GET /api/ontology/model-pack/{id}/types` + `/relations`(复用本体工作台) | 1 |
| 相邻能力 schema 契约校验 | {from_step, to_step, valid, gap_fields[]} | 引擎内联校验(基于 output_schema/input_schema) | 1 · duck-typing |
| DAG/分支汇聚编排 | — | — | **Phase 2** |
| 完整 JSON Schema 校验引擎 | — | — | **Phase 2** |
| 真实 LLM 联调 | — | 本轮 mock 产出 | **Phase 2** |

**未供标注:**
- 真实 LLM 联调本轮 mock(⑤ 执行模型选了 GLM-4 后产出用 mock 数据回放),Phase 2 接真实推理。
- DAG/分支汇聚编排为 Phase 2,本轮只线性管道;新建编排走声明式构建器(勾选+排序+衔接校验+保存产变更提案),非画布拖拽。
- 完整 JSON Schema 校验引擎为 Phase 2,本轮相邻能力 schema 契约用命名引用 + duck-typing(字段名+类型粗校验)。
- ⑤ 模型下拉复用智能底座在线模型(依赖 T-011);若智能底座未就绪,⑤ 下拉降级为"暂无在线模型"占位,不阻断编排页其他功能。
- ②a 数据范围复用本体工作台 active 本体(依赖 T-001/T-004);若本体未就绪,llm 能力调试抽屉②a 区显示"本体未就绪"。

---

## 5. UI Copy Translation

| 系统术语 | UI 文案 |
|---------|--------|
| Capability | 能力 |
| Orchestration | 编排 |
| Block / Pipeline | 能力链 / 管道 |
| eval_kind: deterministic | 确定性(零 LLM) |
| eval_kind: llm | LLM(唯一允许 LLM 的步) |
| eval_kind: validate | 写闸(经确认入库) |
| input (part ①) | 输入(管道决定) |
| data_scope (part ②a) | 数据范围(让数据最小范围进 context) |
| prompt (part ②b) | 提示词 |
| tools (part ③) | 工具 |
| semantic_steps (part ④) | 语义步骤 |
| model (part ⑤) | 执行模型 |
| output schema (part ⑥) | 产出 schema |
| context_snapshot.visible | 本步可见 |
| context_snapshot.hidden | 本步不可见(物理隔离) |
| on_block_fail: halt | 失败即停(保留已完成产出) |
| write_gate: change_proposal | 写闸(经变更提案确认) |
| resolved_by | 由…解析 |
| run overrides | 临时改动(本次运行生效) |
| propose-change | 提交回 YAML(产变更提案) |
| reused_by | 被…编排引用 |
| rewind | 回退到某步 |
| rerun | 重跑单步 |

---

## 6. State Matrix

| 区域 | 默认 | Loading | Empty | Error |
|------|------|---------|-------|-------|
| 编排列表 | 3 行编排(含能力数/跑过次数/最近状态) | 骨架 | 无编排·提示先在 pack YAML 声明 | 加载失败+重试 |
| 编排统计条 | 编排数/能力总数/近7天/成功率 | — | — | — |
| 能力链 | S1–S5 节点+eval_kind 色标+运行状态 | 运行中每步刷新 | — | 链定义加载失败 |
| 能力节点·待跑 | 灰色节点"待跑" | — | — | — |
| 能力节点·跑中 | 蓝色脉动"跑中"+resolved_by | — | — | — |
| 能力节点·完成 | 绿色"完成"+产出摘要+耗时 | — | — | — |
| 能力节点·失败 | 红色"失败"+卡点原因 | — | — | — |
| 相邻 schema 不符 | 节点间标黄警告"output 不含下一步 input 字段" | — | — | — |
| 调试抽屉·6部分 | ①⑥只读/②a②b③④⑤可改 | — | — | — |
| ②a 数据范围 | 本体对象/属性/关系勾选 | — | 本体未就绪 | 本体加载失败 |
| ⑤ 执行模型下拉 | 智能底座在线模型列表 | 加载中 | 暂无在线模型(降级占位) | 加载失败 |
| 隔离上下文面板 | 可见/不可见两栏清单 | — | — | — |
| 本步产出 | entities[]+证据+置信度 | 跑中(骨架) | 未跑过·提示先跑 | 跑失败+重跑 |
| 临时改动标记 | 顶部"本次运行有未提交改动" | — | 无改动·不显示 | — |
| 提交回YAML | 确认框+被引用编排数 | 提交中 | — | 提交失败+重试 |
| 跑整条 | 按钮可用 | 跑中→禁用+显示当前步 | — | — |
| 中断/回退/重跑 | 按钮可用 | 操作中 | 未在跑·禁用 | — |
| 构建器·能力池 | 按 eval_kind 分组可搜,每项点「+」串入管道(显 in/out schema + reused_by);已串入标✓灰置 | 加载中 | 能力池空·提示先在 pack YAML 声明 | 加载失败+重试 |
| 构建器·垂直管道 | INPUT 芯片 → S1→Sn block 卡片(↑↓重排/×移除) → OUTPUT 芯片,块间连线 = 数据流 + 衔接色标 | 衔接校验计算中 | 管道空·提示从左池点「+」串入 | — |
| 构建器·衔接校验 | 块间连线绿=output⊇input ✓ / 黄=缺 in:{字段}(duck-typing) | 校验中 | 衔接断连线标黄+缺字段 | — |
| 构建器·就绪态 | 管道≥2 block + 衔接全过 + 命名唯一 → 可保存 | — | 缺项·保存禁用+foot 提示 | — |
| 构建器·保存 | 保存按钮可点 | 提交中 | — | 保存失败+重试 |

---

## 7. Red Lines

1. **编排是 YAML 声明,FDE 不画布拖拽**——新建编排走声明式构建器(从能力池勾选 + 排线性序列 + 引擎衔接校验 + 保存产变更提案),构建器是 Phase 1;只有画布拖拽 / DAG / 分支汇聚 / 条件跳转为 Phase 2,本轮不出现。
2. **结构隔离即防幻觉**——llm 能力调 LLM 时,prompt 只含本能力 input + ②a 数据范围的最小投影;原始文件、别能力中间态、对话历史物理上不进 context。调试抽屉必须显式展示"本步可见 / 本步不可见"。
3. **deterministic 能力引擎拒绝注入 LLM**——只有 eval_kind=llm 的能力才允许调 LLM;deterministic 步若配置触达 LLM,引擎拒绝执行并报错。
4. **临时改配置仅本次运行生效不落库**——改 ②a②b③④⑤ 只影响本次 run;落库必须"提交回 YAML",走架构变更/ChangeProposal。
4a. **临时放宽 ②a = 临时破防幻觉闸**——调试中常需放宽 ②a 数据范围试跑。放宽时隔离上下文可见性面板必须高亮"⚠ 已超出声明的最小投影(本次临时,未落库)",与默认最小投影态视觉区分。**放宽过的 run 不可直接「提交回 YAML」**——提交前必须显式确认放宽范围是"有意固化"还是"仅调试用",防止把调试期的放宽范围固化成正式 YAML(等于悄悄拆掉防幻觉闸)。仅收窄 ②a 不触发此提示(收窄是更严,不是破闸)。
5. **写闸经 ChangeProposal**——validate 能力不直接写正式库,经确认才入库(与对象/入图写闸一致)。
6. **失败即 halt,保留已完成能力产出**——支持回退到某步 / 重跑单步,不强制整条重跑;中断可保留已完成步。
7. **能力可复用,改 YAML 提示影响面**——一个能力可被多编排引用;提交回 YAML 时必须提示被引用编排数,再次确认。
8. **不把 Phase 2 字段设计成 Phase 1 必需 UI**——DAG/分支汇聚、完整 JSON Schema 校验引擎、真实 LLM 联调均标 Phase 2;⑤ 模型源/②a 本体源未就绪时降级占位,不阻断页面其他功能。

---

## 8. Web Tasks

- 编排列表(首屏主轴):每行编排名 + 能力数 + 跑过次数 + 最近状态 + 能力链预览;顶部统计条;点行进入能力链
- 新建编排:`[＋新建编排]` 打开构建视图(声明式构建器,非画布)。仿 AIP block 串接:左 = 已声明能力池(按 eval_kind 分组,可搜,每项点「+」把能力串到管道末尾,显 in/out schema 摘要 + reused_by 计数;已串入标✓灰置);右 = 垂直 block 管道(INPUT 芯片 → S1→Sn block 卡片堆叠 → OUTPUT 芯片),块卡片支持 ↑↓ 重排 / × 移除
- 构建器块间连线 = 数据流 + 衔接校验色标:绿 = 前块 output_schema ⊇ 后块 input_schema ✓ / 黄 = 缺 in:{字段}(duck-typing);首块连线标"首能力·input=声明入口 ✓",末块 OUTPUT 芯片显末块 outS
- 构建器块间串接可见性(渲染要求):每张 block 卡片**卡内画 in/out 端口**(带 schema 值);块间连线为**粗管道 + chip** 显式 `out:X ──▶ in:Y ⊇/⊉`,竖条颜色随衔接结果;llm block 卡内底部画**隔离上下文条**(仅见 input+②a 投影 / 物理隔离 原始文件·别能力中间态·对话历史)。串接即切上下文,必须一眼可见。
- 构建器首能力 input:管道顶部 INPUT 芯片处输入框声明 initial_input_schema(序列起点 input 不由管道决定)
- 构建器就绪态联动:管道≥2 block + 所有相邻衔接校验通过 + 命名唯一 → 允许保存;foot 文案随缺项变化(缺能力/衔接断/重名)
- 构建器保存:`[保存(产变更提案)]` → 弹确认 → 产 ChangeProposal(新编排声明落 YAML),审批后生效;不直接改正式 YAML
- 构建器能力池空态:能力池无能力时提示"先在 pack YAML 声明能力",构建器降级但不阻断页面其他功能
- 能力链视图:横向 S1→Sn 节点,每节点显示能力名 + eval_kind 色标(灰 det / 蓝 llm / 绿 val)+ 运行状态(待跑/跑中/完成/失败)+ resolved_by + 耗时 + 产出摘要
- 相邻能力 schema 契约校验:output_schema ⊇ input_schema 不符时节点间标黄警告(duck-typing)
- 整条运行控制:`[▶ 跑整条]` `[⏸ 中断]` `[↶ 回退到某步]` `[重跑单步]`;运行态每步实时刷新;失败即 halt 保留已完成步
- 能力调试抽屉:点单能力节点打开。上半 6 部分配置(① input 只读 / ②a 数据范围可改 / ②b 提示词可改 / ③ 工具勾选 / ④ 语义步骤可改 / ⑤ 模型下拉 / ⑥ output schema 只读)
- ②a 数据范围区:复用本体工作台 active 本体,对象/属性/关系勾选(与知识入图 S0 一致);本体未就绪降级占位
- ⑤ 执行模型下拉:源 = 智能底座在线模型;未就绪降级"暂无在线模型"占位
- 隔离上下文显式面板:两栏"本步可见 / 本步不可见(物理隔离)";改 ②a 实时收窄可见范围
- 本步产出 + 证据:entities[] + source/line_range/置信度 + resolved_by + 耗时
- 临时改着跑:改 ②a②b③④⑤ 后顶部标记"本次运行有未提交改动";`[用此配置跑此步]` 用临时配置跑;`[满意→提交回YAML]` 弹确认框
- 提交回 YAML 确认框:列出本次改动 + 被引用编排数 + "将产变更提案,影响所有引用编排";产 ChangeProposal
- 能力复用提示:被多编排引用的能力在调试抽屉底部标黄"被 N 个编排引用,提交影响所有引用"
- 写闸提示:validate 能力节点显示"经变更提案确认才入库"

---

## 9. Backend Tasks

- `GET /api/cognitive/orchestrations` — 编排列表(id/name/capability_count/run_count/last_run/capabilities_preview)
- `GET /api/cognitive/orchestrations/stats` — 统计条(orchestration_count/capability_total/runs_7d/success_rate)
- `GET /api/cognitive/capabilities` — 已声明能力池(id/name/eval_kind/input_schema/output_schema/reused_by[]/description),构建器左栏源
- `POST /api/cognitive/orchestrations/validate-sequence` — 衔接校验入参 {capability_ids[]} 返回 [{from_step,to_step,valid,gap_fields[]}],duck-typing
- `POST /api/cognitive/orchestrations` — 保存编排入参 {name, initial_input_schema, sequence[{capability_id,step}]} → 产 ChangeProposal(新编排声明落 YAML)
- `GET /api/cognitive/orchestrations/{id}` — 单编排能力链定义(含每能力 6 部分 + reused_by[])
- `POST /api/cognitive/orchestrations/{id}/runs` — 跑整条(initial_input + overrides? → run_id)
- `POST /api/cognitive/orchestrations/{id}/runs/{run_id}/steps/{step}/rerun` — 用临时配置重跑单步(six_parts_override)
- `GET /api/cognitive/orchestrations/runs/{run_id}` — 运行态步进(steps[] state/resolved_by/duration/summary/evidence)
- `GET /api/cognitive/orchestrations/runs/{run_id}/steps/{step}` — 单能力产出 + 证据 + context_snapshot{visible[],hidden[]}
- `POST /api/cognitive/orchestrations/runs/{run_id}/{halt|rewind|rerun}` — 中断/回退/重跑(target_step?)
- `POST /api/cognitive/orchestrations/{id}/propose-change` — 提交回 YAML(six_parts_delta → 产 ChangeProposal)
- `GET /api/cognitive/ai-foundation/models` — 复用智能底座在线模型(⑤ 下拉源)
- 引擎内联:相邻能力 output_schema ⊇ input_schema 契约校验(本轮 duck-typing,Phase 2 升级 JSON Schema)
- 引擎内联:deterministic 能力拒绝注入 LLM;llm 能力 prompt 拼装只取 input + ②a 投影(结构隔离)
- 引擎内联:on_block_fail:halt 失败即停保留已完成步;write_gate:change_proposal validate 经确认入库
- context_snapshot 必须真实反映本步可见/不可见边界(供调试抽屉信任锚展示),不可伪造可见范围

---

## 10. Acceptance

> **Phase 1 验收口径**:本轮 LLM 能力产出为 **mock 回放**(真实 LLM 联调 Phase 2)。以下场景验的全是 **UI / 契约 / 状态机**(构建器交互、相邻 schema 衔接校验、隔离上下文面板渲染、临时改配置不落库、写闸经变更提案),**不验 LLM 产出正确性**——本轮"跑整条/单步"返回的是预置 mock 产出,不证明编排能力已可生产可用。

### 场景 1：首屏编排列表 → 进入能力链
**Given** FDE 打开能力编排页
**When** 首屏加载
**Then** 显示 3 个编排(知识入图/督办OA起草/指标口径发现),每行含能力数 + 跑过次数 + 最近状态
**And** 顶部统计条显示编排数/能力总数/近7天运行/成功率
**And** 「＋新建编排」按钮可点(打开声明式构建器,非灰置)
**When** 点「知识入图」行
**Then** 进入能力链视图,展示 S1→S5 五个能力节点 + eval_kind 色标

### 场景 2：能力链 eval_kind 色标 + 运行状态
**Given** 知识入图能力链 S1–S5
**When** 查看各节点色标
**Then** S1/S2/S4 灰色(deterministic)、S3 蓝色(llm)、S5 绿色(validate)
**And** 每节点显示运行状态(待跑/跑中/完成/失败)+ resolved_by + 耗时 + 产出摘要

### 场景 3：llm 能力隔离上下文(防幻觉信任锚)
**Given** FDE 点 S3 identify_entities(llm)节点,打开调试抽屉
**When** 查看隔离上下文面板
**Then** 「本步可见」= S2 产出 input + ②a 数据范围投影(任务/专项/反馈/复核记录)
**And** 「本步不可见」= 原始文件全文 / 别能力中间态(S1/S4/S5)/ 对话历史 / 本体全文
**And** 面板提示"这就是防幻觉的结构闸,改 ②a 即收窄可见范围"

### 场景 4：临时改着跑(②a 收窄)不落 YAML
**Given** S3 调试抽屉,②a 默认勾选 任务/专项/反馈/复核记录/单位
**When** FDE 取消勾选「单位」,点「[用此配置跑此步]」
**Then** 用临时配置重跑 S3,产出刷新
**And** 顶部标记"本次运行有未提交的临时改动"
**And** 能力 YAML 未变(知识入图编排定义不变)

### 场景 5：满意→提交回 YAML 产变更提案 + 复用提示
**Given** S3 有未提交的临时改动(②a 取消单位 + ⑤ 改 GLM-4-Plus),且 S3 被「知识入图」「指标口径发现」2 个编排引用
**When** FDE 点「[满意→提交回YAML]」
**Then** 弹确认框,列出本次改动 + "此能力被 2 个编排引用,提交将影响所有引用编排"
**When** 确认提交
**Then** 产一条 ChangeProposal,审批后落 YAML 影响所有引用编排

### 场景 6：deterministic 能力拒绝注入 LLM
**Given** S1 parse(deterministic)能力
**When** 其配置中误触达 LLM(如 ②b 提示词要求调模型)
**Then** 引擎拒绝执行,报错"deterministic 能力不可调 LLM"
**And** 该步标失败,不产出

### 场景 7：失败即 halt,保留已完成产出 + 重跑单步
**Given** 督办OA起草编排跑到第3步(起草 llm)失败
**When** 失败发生
**Then** 编排 halt,第1/2步已完成产出保留
**And** 第3步标红显示卡点原因
**When** FDE 点「重跑单步」(可先临时改配置)
**Then** 只重跑第3步,不强制整条重跑;前两步产出复用

### 场景 8：相邻能力 schema 契约不符告警
**Given** S2 output_schema 不含 S3 input_schema 所需字段(segments[])
**When** 查看能力链
**Then** S2→S3 节点间标黄警告"output 不含下一步 input 字段:segments"
**And** 跑整条时引擎在 S2→S3 衔接处 halt(本轮 duck-typing 校验)

### 场景 9：写闸经 ChangeProposal
**Given** S5 confirm_ingest(validate)能力
**When** 跑到 S5
**Then** S5 不直接写正式库,标"经变更提案确认才入库"
**When** FDE 确认
**Then** 经 ChangeProposal 写闸入库(与对象/入图写闸一致)

### 场景 10：⑤ 模型源降级不阻断页面
**Given** 智能底座未就绪(在线模型接口无返回)
**When** FDE 打开 S3 调试抽屉
**Then** ⑤ 执行模型下拉显示"暂无在线模型"占位
**And** 编排列表/能力链/其他能力调试功能不受影响,不整页阻断

### 场景 11：Phase 2 字段不进 Phase 1 必需 UI
**Given** FDE 在能力编排页
**When** 查看新建编排入口
**Then** 「＋新建编排」可点,打开声明式构建器(勾选 + 排序 + 衔接校验),**非灰置**
**And** 无画布拖拽 / DAG / 分支汇聚 / 条件跳转(为 Phase 2,本轮不出现)
**And** 无完整 JSON Schema 校验引擎(本轮 duck-typing)
**And** 无真实 LLM 联调(本轮 mock 产出回放)

### 场景 12：声明式构建器构建编排(全链路)
**Given** FDE 点「＋新建编排」,打开构建器,管道为空(空态占位提示从左池点「+」串入)
**When** 依次点左池「取数(det)」「汇总(det)」「撰写(llm)」「校核(det)」「定稿入库(val)」的「+」
**Then** 5 个能力按点击顺序串入垂直管道为 S1→S5,每点一次串到管道末尾
**And** 左池已串入项标✓灰置(不可重复串入)
**And** 声明首能力 input = monthly_data_snapshot(管道顶部 INPUT 芯片)
**And** 块间连线实时校验:S1→S2/S2→S3/S3→S4/S4→S5 全绿(dataset⊇dataset / metrics⊇metrics / 草稿⊇草稿 / 定稿⊇定稿)
**And** 末块 OUTPUT 芯片显 batch_id(绿)
**And** 就绪态显示「序列 5 能力 · 衔接全通过 · 命名唯一」,保存按钮可点
**When** 点「保存(产变更提案)」并确认
**Then** 产一条 ChangeProposal(新编排声明落 YAML),审批后生效
**And** 编排列表新增「督办月报生成」一行

### 场景 13：构建器衔接断阻断保存 + 重排修复
**Given** 构建器管道 S1 取数(out: dataset)→ S2 校核(in: 草稿)
**When** 引擎校验 S1→S2 连线
**Then** S1→S2 连线标黄 + 缺字段提示"缺 in:草稿"(dataset⊉草稿)
**And** 就绪态显示「衔接断在 S1→S2」,保存按钮禁用
**And** foot 提示"补能力或调整序列"
**When** FDE 用 ↑↓ 在 S1 与 S2 之间串入「撰写(llm, out:草稿)」
**Then** 连线转绿(dataset⊇metrics ✓ / metrics⊇草稿 ✓),保存按钮解禁

### 场景 14：块间串接可见(端口 + 粗管道 + llm 切上下文条)
**Given** 构建器管道 S1 取数 → S2 撰写(llm) → S3 定稿入库
**When** 查看垂直管道渲染
**Then** 每张 block 卡片卡内显式画出 in/out 端口(带 schema 值),不是藏在正文里的 in/out 文字
**And** 块间连线为粗管道 chip:`out:dataset ──▶ in:metrics ⊇ 衔接成立 ✓`(绿),连线竖条颜色随衔接结果
**And** S2 撰写(llm)卡片底部画隔离上下文条:虚线蓝框,显「切上下文 · 防幻觉 | ✓ 仅见: 本步 in(草稿) + ②a 数据范围投影 | ✕ 隔离: 原始文件 · 别能力中间态 · 对话历史」
**And** det/val 块不画隔离上下文条(只有 llm 块切上下文)
**And** 块间串接一眼可读:上一块 out 流入下一块 in,衔接色标在连线本身
