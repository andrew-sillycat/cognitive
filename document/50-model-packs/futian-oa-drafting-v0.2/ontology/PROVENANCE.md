# v0.2 Logic / Action 来源台账（Provenance）

> **结构化数据见 `provenance.yaml`**（由 loader 加载、`GET /api/cognitive/logic/{id}` 接口返回）。
> 本文件是**人读分析摘要**——除 per-rule 来源矩阵外，还含单位特有规则候选、模板代际差异、姓名规则冲突等不进接口的分析结论。两者机器事实源以 provenance.yaml 为准。
>
> 本文件记录 futian-oa-drafting-v0.2 本体库中每条 logic（事理）和 action（行动）由哪些原始提示词文件支撑。
> logic.yaml 中每条规则的 `supply.descriptor.provenance_ref` 指向本台账对应条目（`PROV-<rule_id>`）。

## 分析范围

- 原始材料目录：`architecture/80-samples/福田拟办/提示词/`
- 文件总数：39 个，其中 `福保街道.txt` 为空文件（0 字节），**实际分析 38 份**。
- 分析方式：3 个子代理并行分析，每批约 13 份，对照现有 19 条通用 logic 做印证 + 缺口提取。
- 结论：39 份是同一套"福田拟办"提示词模板的单位化派生，**骨架高度同构**（Role/Background → 核心规则 → 业务范围识别表 → 部门人员配置 → 处理流程五步 → 格式 A-G → 输出 JSON → 检查清单）。差异是"填空式"的实例参数（部门表/人员名单/分管领导/汇总单位/姓名简称规则），少数单位有结构性变体。

## 来源标签说明

logic 的 `supply.descriptor.source_ref` 用粗粒度标签，本台账给出细粒度文件清单：

| source_ref 标签 | 含义 |
|---|---|
| prompt_all_units | 几乎所有单位提示词共有的通用规则 |
| responsibility_sheet | 主要由职责清单 / 业务范围识别表支撑 |
| prompt_and_feedback | 提示词 + 反馈案例共同支撑 |
| feedback_case | 主要由反馈案例（纠错）支撑 |

## Logic 来源矩阵（29 条 = 19 现有 + 10 新增）

### validation 类

| rule_id | 印证文件（代表） | 通用性 | 变体说明 |
|---|---|---|---|
| rule_sender_must_from_original_document | 残联、财政局办公室、福田公安分局 | 通用 | 残联给出"区府办转来→仍以市残联为准"反例清单，最强 |
| rule_leader_display_name_format | 全部 38 份 | 通用 | **重大变体**：多数"阅处全名/呈阅简称"；机关事务/区委党校要求呈阅也全名；文联=简称+职务；统战部/文广旅体=全员全名 |
| rule_department_order_fixed | 财政局办公室、梅林街道、物业中心 | 通用 | 梅林升级为 19 位领导严格序号排序、禁逆序；科工局一把手置末位 |
| rule_output_json_format | 全部 38 份 | 通用 | 新版强制双大括号`{{}}`；**信访用单大括号`{ }`+【】标签**，与其余冲突 |
| rule_deadline_not_before_doc_date 🆕 | 区生态环境局、物业中心、武装部退役军人、住建局、企服中心、市规局、社保局、深圳市医疗保障局福田分局、市交通运输局福田管理局 | 通用 | 时限提前后的下界保护 |
| rule_persons_fullname_only 🆕 | 企服中心、区卫健局、审计局、市交通运输局福田管理局、深圳市医疗保障局福田分局 | 通用 | persons 用全名、不含科室名 |
| rule_consistency_recheck 🆕 | 区生态环境局、政协办、物业中心、文广旅体、武装部、华富街道、梅林街道、建筑工务署 | 通用 | 输出后三项闭环回查（时限/全局范围/普发误判） |

### calculation 类

| rule_id | 印证文件（代表） | 通用性 | 变体说明 |
|---|---|---|---|
| rule_feedback_deadline_calendar_date | 财政局、福田公安分局、发展研究中心 | 通用 | 配套术语归一化前置 |
| rule_deadline_advance_half_day | 财政局、残联、莲花街道 | 通用 | 含糊版（提前半天或一天）；被 rule_deadline_calc_halfday_vs_fullday 确定化 |
| rule_deadline_calc_halfday_vs_fullday 🆕 | 区投资促进局（最显式）、发展研究中心、建筑工务署 | 通用 | "下班前"提前半天；"X日前"提前一天。把含糊提前量结晶成计算分支 |

### inference 类

| rule_id | 印证文件（代表） | 通用性 | 变体说明 |
|---|---|---|---|
| rule_document_type_classification | 全部 38 份 | 通用 | 两办为六分类变体；住建为五类呈批表 |
| rule_responsibility_matching | 区卫健局、市规局、区应急局 | 通用 | 住建/水务科室最多，匹配表最细 |
| rule_keyword_to_department | 全部带业务范围表的文件 | 通用 | — |
| rule_global_work_route_all_departments | 财政局、福田公安分局、统战部办公室 | 通用 | 莲花/残联早期版无此机制 |
| rule_specific_business_to_department | 全部 38 份 | 通用 | 住建/水务支持多科室 + 牵头角色 |
| rule_consultation_no_task_split | 全部 38 份 | 通用 | — |
| rule_term_normalization 🆕 | 财政局、福田公安分局、发展研究中心、区生态环境局、政协办（几乎全部新版） | 通用 | 报送/提交/填报→反馈；日历日期识别 |
| rule_super_strong_relevance 🆕 | 区卫健局、财政局、福田公安分局、发展研究中心、统战部、团区委 | 通用 | 无显式关键词时的召回放宽（沙头街道缺此条） |
| rule_global_priority_over_specific 🆕 | 区机关事务管理局、企服中心、区卫健局、政协办、物业中心 | 通用 | 全局判定优先于特定业务 |
| rule_global_fallback_each_unit 🆕 | 政协办、团区委、物业中心、华富街道、梅林街道 | 通用 | "各单位+通用报送类"兜底转全局 |

### constraint 类

| rule_id | 印证文件（代表） | 通用性 | 变体说明 |
|---|---|---|---|
| rule_no_deadline_without_calendar_date | 财政局、福田公安分局、政协办 | 通用 | "收到后X日内"无日历日期→不生成 deadline |
| rule_evidence_source_span_required | 全部 38 份 | 通用 | **信访最强**（逐页扫描+多页整合+页码）；发研/工务署加"1.2.3.重编号" |
| rule_no_invented_task_content | 残联（✅❌清单，最强）、财政局、政数局办公室 | 通用 | — |
| rule_exclude_vague_relevance | 财政局、福田公安分局、区生态环境局 | 通用 | 三项排除原则 |
| rule_leader_dedup_keep_order 🆕 | 区卫健局、审计局、市交通运输局福田管理局、区机关事务管理局、物业中心 | 通用 | 多科室分管领导去重且保持固定序 |
| rule_report_time_not_as_task 🆕 | 发展研究中心、建筑工务署、区投资促进局（附✅❌） | 通用 | 报送时间并入时限、不作独立任务 |

### trigger 类

| rule_id | 印证文件（代表） | 通用性 | 变体说明 |
|---|---|---|---|
| rule_route_sequence | 全部（处理流程五步） | 通用 | — |
| rule_person_status_logic | 团区委、政数局办公室、区委党校、社保局 | 通用 | 仅以"考核/休假签办公室"路由形式出现，无在职/调离判断 |
| rule_content_truthfulness | 残联（母版）、财政局、福田公安分局、政数局办公室 | 通用 | — |

## Action 来源矩阵

> action YAML 结构（loader 的 rawAction）只取 id/name/alias/description/owner_module，挂不住来源字段，故来源仅在此台账记录。

| action_id | 印证文件（代表） | 备注 |
|---|---|---|
| action_understand_document | 全部 38 份 | 来文理解，所有模板处理流程第一步 |
| action_classify_document_type | 全部 38 份 | 四分类（两办六分类变体） |
| action_match_responsibility | 区卫健局、市规局业务范围识别表 | 关键词召回 |
| action_plan_route | 全部（处理流程） | PRECEDES + route_sequence |
| action_calculate_deadline | 财政局、发展研究中心核心规则2 | — |
| action_generate_opinion | 全部（格式 A-G） | — |
| action_validate_output | 全部（检查清单） | 仅校 JSON/格式 |
| action_route_to_all_departments | 财政局、统战部全局配置 | 全员路由 |
| action_format_leader_names | 全部（姓名格式规则） | — |
| action_generate_evidence_spans | 信访、区生态环境局摘录规则 | — |
| action_normalize_terms 🆕 | 几乎全部核心规则2（术语归一化） | 支撑 classify + calculate_deadline |
| action_recheck_consistency 🆕 | 各文件检查清单末段三项校验 | 区别于仅校 JSON 的 validate_output |

## 单位特有规则候选（未进通用 logic — backend gap，仅记录不实现）

> 这些是单 1-2 个单位特有的判断逻辑，进通用 logic 会污染"通用事理"定位。正确归宿是单位子类型参数或实例级规则，属更大的建模决策，留待后续。

| 候选 id | 单位 | 说明 | 为何不进通用 |
|---|---|---|---|
| rule_street_route_verb_luoshi | 沙头街道 | 投递动词用"落实"而非"阅处"，只呈一位领导，科室署全部人员 | 街道子类型参数 |
| rule_dispatched_agency_identity | 交通/医保/规自/社保分局 | 上级为市级局、自身为区分局，来文需识别市级全称+多区级简称 | 派驻机构子类型 |
| rule_upstream_opinion_mapping | 政数局中心（方育泓） | 二级分发处理器：输入是局办公室已产出的拟办意见，靠"解析上游意见→查映射表"工作 | 下游路由层，非建模主线 |
| rule_flow_page_deadline_suppress | 政数局中心（方育泓） | 判定"流转人员页面"则 deadline 强制 null | 该中心特有输入形态 |
| rule_doc_six_classification | 两办 | 来文细分六类（党组会/常务会/专题纪要、交办、征意、报送、普通） | 两办区级枢纽特有（精化四分类） |
| rule_city_to_district_unit_map | 两办 | 征意/报送类按市级发文单位反查对应区级牵头单位投递 | 两办特有路由表 |
| rule_exclude_reroute_hetao | 两办 | 河套署非区直单位不得拟办，改派区发改局/投资促进局 | 实体级硬排除改派 |
| rule_reviewer_not_unit_head | 两办 | 呈阅对象必须是分管区领导，严禁把局长/科长写入呈阅 | 两办层级校验 |
| rule_leader_strict_ordinal_order | 梅林街道、政数局办公室、市交通运输局福田管理局 | 呈阅领导按固定序号严格排序、禁逆序（含正误示例） | 强化 leader 顺序，单位序号表特有 |
| rule_one_top_leader_last | 科工局办公室 | 一把手恒置呈阅末位且必出现 | 单局领导班子特有 |
| rule_persons_dynamic_by_route | 华强北街道 | persons 按路由三档动态生成（普发/单科室/全员），非固定名单 | 华强北特有 |
| rule_persons_field_empty_strategy | 文联 | persons 固定留空（界面自选） | 文联特有 |
| rule_completed_status_format | 文联 | 已办结→"已按要求完成"；纯知会→"已阅"结案态 | 文联特有 |
| rule_task_renumber_arabic | 发展研究中心、建筑工务署、区投资促进局 | 摘录任务去序号后用"1.2.3."重编号 | 新版模板加强，可后续提升为通用 |
| rule_office_mandatory_cc | 残联、财政局、发研、文广旅体、建筑工务署等 | persons 强制注入固定收发/办公室人员（人名各异） | 通用模式但取值单位特有，宜建模为实例参数 |
| rule_office_review_signoff | 残联、华强北街道、两办 | 分配办公室阅处时追加"妥否，请X核示/核报/审签" | 部分单位特有结尾措辞 |
| rule_lead_department_designation | 住建局、水务局 | 多科室协同区分"牵头/配合"，输出"建议请X牵头" | 住建/水务特有 |
| rule_full_document_page_scan | 信访 | 逐页全文扫描+多页整合+标注页码 | 信访特有（证据完整性最强，可后续通用化） |
| rule_special_doc_fixed_template | 信访、政数局办公室 | 特殊标题（民情日报）套硬编码固定模板 | 特定文种特有 |
| rule_subunit_disambiguation | 华强北街道 | 同名部门按括号子类拆分（综合事务中心(民意速办/网格管理)），分管领导各异 | 华强北部门结构特有 |
| rule_venue_routing | 公共文体中心办公室 | 涉及场馆业务路由到对应场馆负责人 | 文体中心多场馆层特有 |
| rule_redhead_seal_external_report | 莲花街道 | 对外报送报告时套红头+盖章+党政办核稿 | 莲花特有 |

## 模板代际差异（建模注意）

- **早期简化版**（无全局性工作机制、无术语归一化、无三项自检）：莲花街道、残联。
- **新版全功能**：财政局、福田公安分局、发展研究中心、华富街道、梅林街道、建筑工务署、区生态环境局等。
- **区级复杂模板**：两办（绝大多数单位特有新规则的来源）。
- **二级分发下游**：政数局中心（方育泓）——全批结构差异最大，非处理上级原文。
- **未填充母版**：社保局（通篇 `[主任姓名]/[局长姓名]` 占位符，不可直接运行，是派驻机构模板母版）。
- **空文件**：福保街道.txt（0 字节）。

## 姓名显示规则冲突（必须建模为单位级参数，不可全局化）

38 份在"领导姓名显示"上存在直接矛盾，故 `rule_leader_display_name_format` 只能定义"存在格式规则"这一通用事理，具体格式必须是单位级参数：

- **阅处全名 + 呈阅简称（三字显后两字）**：多数局/中心（卫健、交通、医保、审计、社保、规自、企服）。
- **全员全名**：统战部、文化广电旅游体育局、机关事务、区委党校。
- **简称 + 职务**：文联（如"建锋主席"）。
- **副职在前、正职在后**：文联（唯一，其余正职在前）。
