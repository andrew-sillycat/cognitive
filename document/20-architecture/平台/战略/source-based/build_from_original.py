from __future__ import annotations

import re
from pathlib import Path

from pptx import Presentation
from pptx.enum.text import MSO_AUTO_SIZE


SOURCE = Path("/Users/andredw/workspace/洞察/AIP战略解码规划-完整版-v0.1.pptx")
OUTPUT = Path(
    "/Users/andredw/workspace/cognitive/cognitive-document/20-architecture/strategy/"
    "source-based/AIP战略解码规划-Cognitive融合版-v0.2.pptx"
)


def set_text(shape, value: str) -> None:
    """Replace text while retaining the original shape's first-run typography."""
    if not getattr(shape, "has_text_frame", False):
        return
    tf = shape.text_frame
    target = None
    for paragraph in tf.paragraphs:
        for run in paragraph.runs:
            if target is None:
                target = run
            run.text = ""
    if target is None:
        target = tf.paragraphs[0].add_run()
    target.text = value
    tf.word_wrap = True
    tf.auto_size = MSO_AUTO_SIZE.TEXT_TO_FIT_SHAPE


def patch_slide(prs: Presentation, slide_no: int, replacements: dict[int, str]) -> None:
    slide = prs.slides[slide_no - 1]
    for shape_idx, value in replacements.items():
        set_text(slide.shapes[shape_idx], value)


def replace_in_runs(prs: Presentation, old: str, new: str) -> None:
    for slide in prs.slides:
        for shape in slide.shapes:
            if not getattr(shape, "has_text_frame", False):
                continue
            for paragraph in shape.text_frame.paragraphs:
                for run in paragraph.runs:
                    if old in run.text:
                        run.text = run.text.replace(old, new)


prs = Presentation(SOURCE)

# Cover and framing. The original visual system remains the visual source of truth.
patch_slide(
    prs,
    1,
    {
        1: "Ontology + AIP 战略解码规划\n建什么 · 怎么落地 · 如何形成知识飞轮",
        2: "C O G N I T I V E  ·  企 业 知 识 操 作 系 统",
    },
)

patch_slide(
    prs,
    2,
    {
        0: "AIP 总体架构：以本体连接数据、知识、判断与行动——一个平台支撑 N 个业务场景",
        12: "Cognitive Workbench\nAI 入口 · 对象视图 · 追溯复盘",
        15: "政务：来文对象化 · 责任研判 · 拟办建议 · 人审签发",
        16: "银行：客户与政策归一 · 风险判断 · 例外审批 · 合规追溯",
        17: "企业：经营事实融合 · 异常归因 · 行动建议 · 结果复盘",
        32: "本体建模 ③（Entity / Relation / Logic / Action 四原语）",
        33: "实体建模",
        34: "关系建模",
        35: "Logic 建模",
        36: "Action 建模",
        47: "事件驱动 ④（事实变化触发判断与建议）",
        48: "事件接收",
        49: "Action 治理",
        50: "Logic 求值",
        51: "状态与关系联动",
        52: "高风险 Action 只生成待批建议——最后一票留给人",
        57: "数据连接管理 ①（来源登记 · SourceBinding · 权限 · 质量 · 证据）",
        58: "事件 / IoT 接入",
        59: "消息 · 时序 · Webhook\n断链缓存与可回放",
        64: "知识接入 / 解析",
        65: "制度 · SOP · 合同\n报告 · 台账",
        66: "多模态认知 ②",
        67: "文本 · 图像 · 语音 · 时序\n→ 本体 Candidate",
        68: "可移植执行底座 ⑩：版本锁定 · Skill 发布 · 多 Claw 适配 · ActionLog 回传",
        70: "业务来源（不要求全部搬迁）",
        71: "主数据｜交易与事件｜API｜文档知识｜媒体｜外部数据｜人工判断｜ActionLog",
        73: "AI Infra（协作，不重复建设）",
        74: "算力（训/推/评）· 基座与行业模型 ←场景数据｜模型服务→",
        75: "10 个关键能力：①来源连接 ②多模态认知 ③本体构建与实例化 ④事件驱动 ⑤事实融合 ⑥时域/组织域分析 ⑦知识增强 ⑧Logic ⑨OAG+Action ⑩可移植发布",
    },
)

patch_slide(
    prs,
    3,
    {
        0: "本材料结构：5 章，每章 = 战略页（What）+ 实现页（How）——共 45 页",
        150: "Cognitive 能力映射",
        154: "AI 知识工作台",
        170: "双场景业务闭环",
        177: "阅读建议：只看 W 页可完成战略汇报；被追问任何能力，紧随的 H 页就是实现与验收口径。",
    },
)

patch_slide(
    prs,
    4,
    {
        2: "一个企业场景的数据分散在核心系统、业务库、文档平台与外部接口——如果每个项目都搬数、抄表、重写脚本，接入会吞掉大部分交付周期",
        6: "消息/时序/事件流；延迟与保留期按业务 SLA 配置",
        13: "怎么做：契约接入 + 智能盘点双通道，先建立 SourceBinding，再决定引用、同步或联邦查询",
        23: "接入即纳管\n来源/版本/权限/质量\n证据五件套",
        24: "触发统一收口：指令 > 事件 > 定时兜底，全链幂等可重跑；来源登记必达，识别失败也先入账再补。数据可留在业务系统，Cognitive 保存 SourceBinding、引用和必要快照。",
        25: "场景示例：政务 / 银行 / 企业运营",
        26: "公文与附件、客户与交易、制度与合同分别留在权威系统；平台通过绑定、证据锚点和版本引用把它们组织成可判断的业务事实。",
        27: "实施边界：先做关键来源",
        28: "首期不建设企业级统一快照。每个场景先接 2–3 个权威来源，形成最小对象链、证据链与可重放样例集。",
        30: "连接器覆盖不是目标；可追溯的最小业务闭环才是首期验收对象。",
    },
)

patch_slide(
    prs,
    5,
    {
        0: "事件与 IoT 接入：实时数据先可靠落地再上行——断链不丢、按需回放",
        2: "交易事件、设备时序与业务消息来自不同系统——进入知识链路前必须有统一事件信封、来源身份和顺序语义",
        4: "业务事件、时序数据与媒体引用进入统一总线；延迟、保留期和断链策略由场景 SLA 决定，不预设全企业统一快照。",
        17: "标准化事件",
        19: "① 来源侧缓冲：协议适配后先写本地 WAL 或源端队列，恢复后按序补传",
        20: "② 统一封装：事件写入 source_ref、event_time、schema_revision、content_hash 与 evidence_ref",
        21: "③ 总线分发：日志型消息系统提供短期回放；长期证据按保留策略进入对象存储",
        22: "④ 流式加工：事件时间、乱序纠正、幂等与质量检查；不把业务判断写进接入管线",
        23: "⑤ 时序落库：按『来源—业务对象—指标/事件』建模，支持降采样和归档",
        42: "协议适配",
        43: "MQTT / OPC-UA / Webhook",
        44: "按客户协议注册适配器；转换为统一事件信封，不在连接器中硬编码行业逻辑",
        47: "验证口径（试点回填）",
        48: "用断链、乱序、重复投递、schema 变更四组故障样例验收：零静默丢失、可定位来源、可重复回放。",
        53: "实时数据只走一条受控路径：来源缓冲 → 统一信封 → 可回放日志 → 事实候选 → 证据与追溯。",
    },
)

patch_slide(
    prs,
    6,
    {
        21: "③ 入库即抽元数据：文件类型、时间、作者、页码/段落、媒体时间轴等写元数据表，并与业务对象和 evidence anchor 关联",
        48: "场景先验证『引用不复制』：对象只存 URI、内容哈希、版本与证据锚点；访问仍受源系统权限控制。",
    },
)

patch_slide(
    prs,
    10,
    {
        0: "多模态认知：文本、图像、语音与时序转为本体候选——模型不直接写正式事实",
        2: "接入的是字节，不是业务含义：制度条款、附件内容、影像异常和交易模式都需要被结构化，但模型输出必须可核验",
        3: "文本与文档",
        4: "条款、实体、关系、责任与约束抽取；输出带原文锚点",
        5: "图像 / 语音 / 时序",
        6: "OCR/VLM、ASR 与异常检测把非结构化内容转为 schema 对齐候选",
        9: "能力分工",
        10: "Cognitive 管 schema、候选、证据与门禁；模型由 AI Infra 或客户模型服务提供",
        11: "怎么做：固定任务、固定 schema、固定样例集，先评测再接入事实链",
        12: "定义缺口\nEval 暴露短板\n判断缺数据/知识/Logic/模型",
        15: "候选生成\n抽取+找数\n保留 raw evidence",
        18: "逐条评测\n事实一致性 / 证据充分性\n失败进入 Gap",
        21: "通过门禁\n成为 Candidate\n仍需 TrustGate",
        22: "验收不沿用原项目数字：按场景建立 Gold 与失败分类，至少报告准确率、证据命中率、拒答率、方差和版本指纹。",
        23: "场景示例：公文拟办 / 授信合规 / 经营分析",
        24: "从来文抽取 WorkItem 与责任证据；从授信材料抽取客户、政策与风险候选；从经营报告抽取指标、事件与归因线索。",
        25: "实施边界：先做窄任务",
        26: "首期每个场景只选一个可人工复核的抽取任务；模型能力按统一 Evaluation Kit 验收，不把 Demo 通过当成生产准确率。",
        27: "验收口径：场景 Gold",
        28: "模型只是候选生成器；能否成为企业知识，由证据、TrustGate、Review 与版本共同决定。",
        29: "认知输出必须带 schema、置信度、evidence anchor 与 model revision，才能进入本体实例化。",
    },
)

patch_slide(
    prs,
    11,
    {
        0: "数据认知：从『识别内容』到『它属于谁、意味着什么、触发何种判断』",
        2: "识别回答『看到了什么』；业务还需要对象身份、关系、状态与判断上下文。这一层必须由本体契约约束",
        3: "对象属性",
        4: "输出对齐 Entity / Property，而不是自由标签",
        5: "状态与事件",
        6: "把时序记录组织为可追溯状态变化与业务事件",
        7: "关系候选",
        8: "抽取对象之间的责任、隶属、交易、引用与因果候选",
        10: "制度/SOP/合同按条款和适用范围结构化，并保留原文锚点",
        11: "业务语义",
        12: "模型解释上下文，但结论进入 Candidate，不直接覆盖正式事实",
        14: "模型服务\n+ 场景 Evaluation Kit\n+ 本体 Schema",
        17: "结构化输出\nEntity / Relation / State\n+ evidence anchor",
        20: "TrustGate 分级\n高置信也须满足 schema 与证据\n争议项进入人工复核",
        24: "AI 产出必须带置信度和证据锚点；拒答是合格输出。正式事实由 Candidate Ledger、TrustGate 与 ReviewDecision 统一裁决。",
        25: "场景示例：政策条款与来文",
        26: "一段来文内容→事项 WorkItem、责任依据、时限、附件证据与候选承办单位；审核者可回到原文逐条确认。",
        27: "验收口径：可核验",
        28: "使用业务专家确认的 Gold，按 WorkItem 粒度评估对象、关系和证据，不用文档级关键词命中替代业务准确率。",
    },
)

patch_slide(
    prs,
    12,
    {
        0: "认知引擎：任务化模型槽 + Guided Schema——输出直接对齐本体 Candidate",
        4: "按任务选择 OCR/VLM/ASR/时序模型；输出对齐 Entity/Relation/Property 候选，并携带置信度、证据与模型版本。",
        6: "任务定义",
        8: "输入与 Gold",
        9: "模型执行",
        11: "结构候选",
        12: "证据绑定",
        14: "evidence anchor",
        15: "Schema 校验",
        17: "合规 Candidate",
        18: "TrustGate 分流",
        19: "① 任务定义：明确输入、输出 schema、拒答条件、Gold 与版本指纹",
        20: "② 模型执行：按任务路由 OCR/VLM/ASR/时序模型；模型可替换，不把模型名写进本体",
        21: "③ 证据绑定：每个字段指回文档页段、媒体时间轴或源记录主键",
        22: "④ Schema 校验：Guided JSON + 类型校验，只保证结构合法，不替代事实判断",
        23: "⑤ TrustGate：schema、身份解析、冲突检测与人工复核共同决定候选状态",
        30: "结构化生成",
        31: "Guided JSON + Validator",
        32: "模型输出满足 schema；业务正确性仍由 Evaluation Kit 与 TrustGate 验证",
        34: "证据定位",
        35: "Document anchor / record key / time range",
        36: "所有候选可从字段回钻到原始证据；来源权限随引用继承",
        38: "模型路由",
        39: "Capability registry",
        40: "按任务能力、部署环境和评测结果选择模型，不锁定单一供应商",
        42: "版本治理",
        43: "model + prompt + schema + dataset",
        44: "四类 revision 同时进入 CaseRun，避免『同名模型』造成不可复现",
        47: "验证口径（试点回填）",
        48: "以场景 Gold 做准确率、证据命中率、拒答率和方差评测；结果按版本入 EvaluationReport。",
        50: "· 结构正确但事实错误 → 证据一致性与人工 Gold 单独评分，不把 JSON 合规率当准确率",
        51: "· 模型漂移 → 固定输入指纹与四类 revision，升级必须通过回归门禁",
        52: "模型负责生成候选，本体契约负责约束表达，事实入库负责决定什么能成为知识。",
    },
)

patch_slide(
    prs,
    13,
    {
        0: "AI 辅助本体构建：Agent 起草、校验、提案——正式发布权始终在人",
        9: "怎么做：DesignTask → ChangeProposal → Validation → Working Copy → Review → Release",
        10: "AI 读取业务资源\n文档/数据集/API/现有本体\n起草对象、关系与 Logic",
        13: "契约校验\n命名/引用/不变式\n证据与影响范围",
        16: "ChangeProposal\ndiff + evidence\n+ impact analysis",
        19: "Review + Release\n人签字发布\n生成不可变 revision",
        20: "AI 只有起草与提案权，没有正式合并权；GUI 与 AI 对话最终都走同一条 ChangeProposal 治理链。",
        22: "场景示例：从 SOP 建模",
        23: "上传制度、SOP 与少量样例→AI 提议 Entity/Relation/Logic/Action→业务专家在卡片上修正并确认→进入 Working Copy 与发布评审。",
        24: "首期目标：缩短起草",
        25: "验收『建议是否有证据、diff 是否可读、变更是否可回退』，不承诺无人参与的自动建模。",
        28: "AI 让本体更容易设计；ChangeProposal 让 AI 的设计仍然可治理。",
    },
)

patch_slide(
    prs,
    14,
    {
        0: "本体建模：四原语 + SourceBinding——用声明描述业务，不把行业知识写进引擎",
        4: "不写业务代码定义 Entity、Relation、Logic、Action；属性通过 supply 声明值从何而来，变更版本化可回退。",
        6: "四原语 + 来源",
        8: "定义草稿",
        9: "注册期校验",
        11: "合规定义",
        12: "Domain Release",
        14: "领域语义",
        15: "Proposal 与版本",
        16: "① 四原语：Entity 业务对象 / Relation 连接 / Logic 判断 / Action 受治理行动；Property 随 Entity 声明",
        17: "② SourceBinding：supply 声明值的来历、翻译和变更权威；引擎按契约派生校验、冲突和存储行为",
        18: "③ 分层发布：L0 DSL / L1 Domain Release / L2 Tenant Overlay / L3 Instance Data，行业变化不改引擎",
        19: "④ 版本化：ChangeProposal（diff+证据+影响）→ Review → Release；旧 revision 保留并可回退",
        26: "本体 DSL",
        27: "自研契约与解释器",
        28: "平台拥有语义契约、校验与编译；底层存储和执行端可替换",
        30: "权威存储",
        31: "Definition Registry + Fact Registry",
        32: "定义与事实分开；Graph/Search/Vector 是可重建读模型，不是权威写入口",
        34: "约束设计",
        35: "不变式平台化",
        36: "schema validation、identity、conflict、状态机、审计不能交给 Skill 或模型",
        37: "验证口径（契约测试）",
        38: "四原语引用闭合、SourceBinding 可解析、破坏性变更有 migration plan、Release 可确定性重建。",
        40: "· 定义过于复杂没人用 → AI 对话是主入口，GUI 只保留平铺的定义查看、修正、发布与回退",
        41: "· 对象引用漂移 → 引用必须 pin schema_revision；跨域通过 SemanticContract，不复制对象",
        42: "真正不可让渡的是语义契约、变更治理和可重建性，不是某一种数据库或 Agent Runtime。",
    },
)

patch_slide(
    prs,
    15,
    {
        0: "AI 本体设计：对话生成可执行卡片——确认后进入 ChangeProposal，不直接写正式定义",
        4: "选择模型与业务资源；AI 从文档、数据集、API、现有本体和少量样例中提出 Entity/Relation/Logic/Action 候选。",
        6: "资源与目标",
        8: "DesignTask",
        9: "AI 卡片流",
        11: "可修正候选",
        12: "确认提案",
        14: "ChangeProposal",
        15: "Review / Release",
        16: "① 选择资源：文档、数据集、API、现有本体、少量样例；每项记录来源与访问范围",
        17: "② 描述能力意图：AI 生成 entity/relation/logic/action 卡片；用户可在对话中修正，而非先找菜单",
        18: "③ Confirm 生成 ChangeProposal：携带 diff、evidence、置信度与影响分析，不直接写 Registry",
        19: "④ Validation → Working Copy → Review → Release；GUI 与 AI 入口共用同一治理链",
        41: "实施基础：先从卡片协议开始",
        42: "首期只支持少数高频卡片：entity_candidate、relation_candidate、logic_candidate、change_proposal、dry_run。",
        44: "· AI 幻觉关系 → 结构校验挡非法引用，evidence 与人审挡语义错误",
        45: "· 术语不一致 → 保留原词作 alias，确认后再归入领域术语，不由模型静默归一",
        46: "简单体验不等于放松治理：用户只看到对话与卡片，平台仍保存完整提案、证据和版本。",
    },
)

patch_slide(
    prs,
    16,
    {
        4: "AI 提议『document_no → IncomingDocument.identity』，数据负责人确认一个 Mapping revision",
        17: "映射、Candidate、Review 与正式事实共用一套 provenance；批/增量/事件只是时效不同。",
        18: "场景示例：来文与授信材料",
        19: "来文、附件和登记信息自动形成 IncomingDocument→WorkItem→Evidence 对象链；客户、合同和政策材料形成可核验的风险判断上下文。",
        20: "首期目标：一条对象链",
        21: "先选 1 个主对象、2–3 个来源和 1 组人工 Gold，验证 identity、幂等、证据回钻和冲突处理。",
    },
)

patch_slide(prs, 17, {19: "① AI 映射+签字门：AI 提议『document_no → IncomingDocument.identity』，人确认并发布一个不可变 Mapping revision", 44: "验证内容哈希、identity resolution、schema_revision pin 与 provenance 完整性；不沿用原项目样本数字。"})

patch_slide(
    prs,
    19,
    {
        2: "企业世界持续变化：来文到达、交易发生、状态更新、政策生效。事实变化后应重新判断，但高风险行动仍需治理",
        5: "判断与建议",
        6: "事件触发 Logic 求值；输出判断、理由与 Action 建议，不由本体层直接执行外部流程",
        7: "目标驱动任务",
        8: "人或 Claw 设定目标并调用已发布 Logic Skill；Cognitive 保持版本、证据与回执",
        16: "事件→Logic→建议\nAction 是否执行\n由 Claw/业务系统承接",
        17: "所有外部行动必须经过 Action 契约、鉴权、审批、幂等与审计；本体变化不是绕过治理的自动化开关。",
        18: "统一记录 input refs、Logic revision、Action proposal、批准者、执行端与结果，形成 ActionLog。",
        19: "场景示例：政策变化影响授信",
        20: "Policy 新版本生效→重算适用客户的风险 Logic→生成例外审查建议→业务人员确认→银行系统执行；每一步可追到政策条款与对象版本。",
        21: "平台责任：设计与追溯",
        22: "Cognitive 发布 Logic Skill 和 Action 契约；Claw 或业务系统执行，并回传标准 ActionLog。",
        25: "事实及时、判断可重放、行动有人负责——三者缺一不可。",
    },
)

patch_slide(
    prs,
    20,
    {
        0: "事件驱动：事实变化触发 Logic——生成 Action 建议，不自动取得执行权",
        2: "企业事实持续变化；系统要能重放『什么变化触发了哪次判断』，而不是把所有变化都变成自动执行",
        4: "对象变化形成标准事件，触发 Logic 求值并生成 Action proposal；高风险只推进到待批建议。",
        6: "事件接收",
        9: "Logic 求值",
        12: "Action 建议",
        15: "执行与回执",
        18: "ActionLog\n形成可重放链路",
        19: "① 事件接收：对象变化、阈值越界与状态迁移统一进入事件流",
        20: "② Logic 求值：读取固定事实与 revision，输出判断、理由和 evidence refs",
        21: "③ Action 建议：只生成受治理 proposal，不直接调用外部业务系统",
        22: "④ 执行回执：Claw/业务系统执行后回传 ActionLog，记录批准、工具、状态与结果",
        23: "⑤ 高风险暂存：系统可自动推进到『建议已生成』，最后一步由人确认",
        41: "验证边界（试点回填）",
        42: "检查事件、Logic revision、证据、Action proposal、批准人与 ActionLog 是否闭合；不以『自动执行成功』替代可治理性。",
        46: "事实及时、判断可重放、行动有人负责——三者共同构成可信的事件驱动。",
    },
)

patch_slide(
    prs,
    21,
    {
        0: "OAG 对象数据服务：让应用与 Claw 读取有权限、有时间、有证据的业务对象图",
        4: "通过 OAG Query 读取对象、关系与聚合；返回 quality_state、as_of、schema_revision 与 evidence refs。",
        6: "对象查询",
        7: "证据回钻",
        8: "订阅变化",
        9: "服务端过滤",
        10: "① 对象查询：限定类型、关系深度、as_of、权限范围与 quality_state",
        11: "② 证据回钻：字段返回 evidence summary，可按权限回到原始文档、记录或媒体锚点",
        12: "③ 订阅变化：按 ViewSpec 订阅对象变化；推送事件仍携带 revision 与 source refs",
        13: "④ 服务端过滤：权限和质量条件在服务端执行，客户端拿不到不该看的事实",
        16: "环节",
        19: "",
        20: "对象查询",
        21: "OAG Query / GraphQL",
        22: "类型化查询、关系遍历、RBAC、as_of 与质量过滤",
        24: "证据回钻",
        25: "Evidence refs",
        26: "字段级 provenance 指向 RawEvidence、Candidate 与 ReviewDecision",
        28: "订阅协议",
        29: "SSE / WebSocket / webhook",
        30: "用户通知用 SSE；双向交互用 WebSocket；系统回调用签名 webhook",
        32: "轻量起步",
        33: "PG + API service",
        34: "首期先保证查询、权限、证据和可复现，不必先建设全套流式物化视图",
        35: "验证边界（契约测试）",
        36: "同一 OAG Query 在固定 revision 与 as_of 下可复现；越权、低质量、证据不可访问三类情况默认 fail-closed。",
        38: "· 图太大 → 查询必须声明关系深度、数量上限与超时，不允许无界遍历",
        39: "· 事实有答案但证据不可见 → 明确返回受限状态，不由模型补写解释",
        40: "本体不是画出来就完了——能被有边界地查询、核验和订阅，它才是业务运行载体。",
        42: "",
    },
)

patch_slide(
    prs,
    22,
    {
        0: "事实融合：同一业务对象的多源记录、文档和事件挂到一起——结论可回溯、可推翻",
        2: "同一客户、企业或来文可能同时存在于主数据、交易记录、合同、制度与附件中——来源彼此不认识，业务却要求一次取全",
        4: "身份、属性、关系、文档、事件与历史都挂到同一 Entity；每个值保留 SourceBinding",
        6: "文档引用、时序、地理与向量是属性承载方式，不是脱离对象的外挂资产",
        8: "不同来源指向同一对象时生成 match candidate；合并保留来源、置信度与可撤销决策",
        10: "身份信号\n主键/统一代码/业务编号",
        13: "语义匹配\n名称/地址/文本向量\n只作候选证据",
        16: "关系佐证\n共同合同/组织/事项\n补强身份判断",
        19: "归一/降级\n确定证据→合并\n争议→人工确认",
        20: "合并不是删除来源：每条属性保留 provenance；ReviewDecision 可撤销错误归一，并重建 Graph/Search/Vector 投影。",
        21: "场景示例：客户 / 企业 / 公文",
        22: "一个对象视图同时展示权威字段、相关合同、交易事件、政策条款与附件证据；操作者不再跨系统拼接上下文。",
        23: "首期目标：可解释归一",
        24: "先用确定身份键和人工确认建立 Gold；文本向量只做候选召回，不直接决定对象合并。",
        25: "验收：可逆、可回钻",
        26: "对象融合的价值不是一张漂亮的图，而是任何结论都能回答『引用了哪些来源、谁确认、能否撤销』。",
    },
)

patch_slide(
    prs,
    23,
    {
        0: "事实融合：身份、语义、关系三类证据定归一——保留来源，不强行合并",
        2: "同一客户、企业或事项在多个系统中有不同编号和名称；融合的第一责任是避免误合并，而不是追求连边数量",
        4: "一个 Entity 关联全量来源记录与证据；跨源匹配形成候选，ReviewDecision 后才更新正式 identity。",
        6: "SourceBinding",
        8: "来源记录",
        9: "候选召回",
        11: "candidate pairs",
        12: "三类证据",
        14: "match evidence",
        15: "事件链融合",
        17: "统一对象历史",
        19: "① 对象为锚：主数据、交易、文档、事件与历史通过 SourceBinding 挂到同一 Entity",
        20: "② 候选召回：确定键优先；名称、地址、文本向量只缩小人工或规则判断范围",
        21: "③ 三类证据：身份键 + 属性一致 + 关系佐证；规则阈值与人工 Gold 按场景校准",
        22: "④ 事件链融合：同一对象的状态变化按 event_time 与 source revision 组织，可按 as_of 回放",
        30: "候选召回",
        31: "规则索引 + 向量检索",
        32: "向量用于召回，不承担最终 identity 决策；确定键和人工决策优先",
        34: "Identity Resolution",
        35: "可解释评分 + Review Queue",
        36: "每个 match decision 保存特征、阈值、版本和审核人，支持撤销与重算",
        38: "读模型",
        39: "Graph / Search / Vector projection",
        40: "投影从 Fact Registry 重建；不允许绕过正式写入口在图中直接修事实",
        42: "验证误合并率、漏合并率、证据完整率和撤销后投影一致性。",
        44: "· 多源口径冲突 → 不用『最新值赢』；按 supply authority、时间与 ReviewDecision 裁决",
        45: "· 误合并代价高 → 保留每条来源，争议项降级待审，任何融合结论可回溯可推翻",
    },
)

patch_slide(
    prs,
    24,
    {
        0: "时间、地域与组织域分析：分析维度来自本体——视图是问题切片，不是第二套事实",
        2: "企业分析常问：某政策何时生效、哪个辖区负责、哪次状态变化导致结果、同一指标在不同组织为何不同？",
        3: "维度一等公民",
        4: "对象原生声明时间、地域、组织、责任与生命周期属性，并保留有效期",
        5: "可重放查询",
        6: "按 as_of、辖区、组织、责任链和事件时间查询，不依赖人为拼表",
        7: "分析视图",
        8: "围绕问题选择对象、关系、Logic 与指标，形成只读 Context Graph",
        9: "怎么做：先定义问题与边界，再生成视图；图不是事实写入口",
        10: "选择问题\n目标/时间/组织/对象\n形成 ViewSpec",
        13: "OAG Query\n按权限与 as_of\n获取事实子图",
        16: "Logic / 指标\n在子图上判断\n输出可解释结果",
        17: "ViewSpec 固定查询边界、引用 revision 与指标口径；重新运行生成新 ViewRun，不覆盖历史结论。",
        18: "场景示例：责任链 / 风险链 / 归因链",
        19: "政务看事项在层级与辖区中的责任归属；银行看客户—政策—交易—风险链；经营分析看指标变化与驱动关系。",
        22: "验收：同一问题可复现",
        23: "给定相同 ViewSpec、事实 as_of 和 Logic revision，结果可重放；差异必须定位到数据或版本变化。",
    },
)

patch_slide(prs, 25, {0: "分析视图：ViewSpec + OAG Query + Logic——在事实图之上生成可重放的问题切片", 2: "分析不是把所有对象画成一张大图，而是围绕问题选择目标、事实范围、可变参数与观察指标", 4: "用户定义目标、对象范围、时间点、组织域和所需关系深度，形成 ViewSpec。", 19: "① ViewSpec：target、scope、as_of、object types、relation depth、metrics 与 policy refs", 22: "④ 输出：报告、表格与局部图共同引用 ViewRun；评论与结论作为治理反馈，不直接改正式事实", 43: "验证固定 ViewSpec 的可重放性、证据覆盖率和权限一致性。"})

patch_slide(prs, 26, {0: "What-if 推演：冻结事实分支 + 参数变更——比较方案，不改正式事实图", 2: "企业通常没有完整快照，也不需要先建一座数字世界。首期只冻结与问题相关的事实子图和版本引用", 4: "基于 ViewSpec 取得最小事实分支，修改事件/参数/Logic revision，比较输出差异与敏感性。", 19: "① 基线：固定 OAG 查询结果、as_of、schema/Logic/model revision 与证据清单", 20: "② 冲击：用户改写允许变化的事件对象或参数；每个改动记录来源、范围和假设", 21: "③ 求值：确定性 Logic 直接计算；模型判断槽由选定 Claw 执行并返回 receipt", 22: "④ 对比：观察指标、关系路径、风险与 Action proposal；正式事实不被覆盖", 23: "⑤ 保存：形成 ScenarioRun，可重放、可评论、可在真实结果到来后复盘", 42: "没有企业级快照也能开始：冻结的是问题所需事实子图，不是全域数据副本。"})

patch_slide(prs, 27, {0: "知识增强：Eval 从失败案例定位缺口——生成候选，不自动改知识", 4: "缺口分类：Data / Ontology / Logic / Model / Tool / Policy，避免把所有失败都归因于『模型不够好』", 22: "场景示例：拟办失败案例", 23: "错误拟办→报告逐条展示 WorkItem、责任判断、引用证据与 ActionLog→专家评论『缺责任规则/附件证据/对象关系』→生成 ChangeProposal。", 24: "实施边界：失败先可读", 25: "图谱用于定位，报告用于协作；评论必须绑定 CaseRun、证据和版本，才能沉淀为可审核知识。", 28: "失败不是直接喂给模型，而是先判断缺的是数据、本体、Logic、工具还是评测口径。"})

patch_slide(prs, 28, {0: "知识缺口工作台：失败归因 → 候选提案 → 回归验证——生成与评判分离", 6: "缺口分类", 19: "① 缺口分类：按 CaseRun 对 Data/Ontology/Logic/Model/Tool/Policy 归因，保留人工判断与证据", 20: "② 生成候选：AI 可建议补 SourceBinding、Relation、Logic 或评测用例，但无正式写权", 21: "③ ChangeProposal：diff、evidence、impact 与 rollback plan 进入 Review", 22: "④ 回归验证：在 sealed holdout 上验证改动；通过后发布新 revision，不覆盖旧结果", 46: "验收看闭环完整率：失败是否有 ActionLog、是否能定位证据、是否形成可审核提案、是否通过新回归集。"})

patch_slide(prs, 29, {0: "Logic：把企业判断变成可治理资产——不是流程，也不是 Prompt 散文", 2: "企业最值钱的不只是数据，而是『基于什么事实做什么判断、为什么、在何种条件下失效』", 4: "LogicDef 声明 intent、reads、writes、resolution、supply 与 evidence requirements；判断与行动分开。", 24: "场景示例：责任研判 / 授信判断", 25: "同一 Logic revision 对固定事实子图给出判断、理由和 evidence refs；需要外部执行时只生成 Action proposal。", 28: "Logic 是可复用的判断契约；可视化流程不是它的前提，Claw 也不能静默改变它的语义。"})

patch_slide(prs, 30, {0: "Logic 体系：推理、确定性、混合、模型四类 resolution——稳定知识逐步结晶", 4: "把专家经验、制度条款、评测纠偏与确定性规则变成可版本化 LogicDef，供不同 Claw 一致调用。", 6: "① reasoning", 7: "② deterministic", 8: "③ hybrid / model", 9: "④ orchestrated", 10: "治理字段", 11: "① reasoning：智能推理是基线，但必须受 intent、reads、evidence requirements 与输出 schema 约束", 12: "② deterministic：成熟判断结晶为表达式/决策表，可作为 logic-as-tool 的 MCP 服务跨 Claw 求值", 13: "③ hybrid/model：模型只负责窄判断槽，确定性部分固定；模型、prompt、dataset revision 进入回执", 14: "④ orchestrated：多步判断以声明式 DAG 组织；流程负责顺序，Logic 负责每一步业务判断", 15: "⑤ 治理字段：supply、version、tests、owner、effective period、evidence、failure policy", 30: "人工暂停", 31: "由执行端承接", 32: "Cognitive 发布 Action policy 与审批要求；Claw/业务系统实现等待，回传批准人与结果", 34: "术语纪律", 35: "Logic ≠ 流程", 36: "Logic 回答『如何判断』；编排回答『按什么顺序调用』；Action 回答『允许做什么』", 38: "首期用 EventRouting 把散文判断形式化为 LogicDef + 测试；确定性子集暴露为 MCP 工具。", 40: "· 多 Claw 漂移 → 把规则、门控和 I/O 声明化；模型只留窄槽，并用同一 Gold 做一致性门禁", 41: "· 规则膨胀 → 以 intent 与 owner 分组，统计命中与失败；长期无用的 revision 可退役但不可抹除", 42: "Logic 可以被任何 Claw 调用，但业务语义、版本和评测由 Cognitive 统一治理。"})

patch_slide(prs, 31, {0: "OAG + Action：Claw 的眼是对象图查询，手是受治理行动——权限与回执统一", 2: "Claw 直连数据库或业务 API 会绕过对象语义、权限和证据；越能执行，越需要统一的读写契约", 3: "眼 = OAG Query", 4: "读取类型化对象、关系、as_of、quality_state 与 evidence refs，不暴露裸表", 7: "工具 = MCP / SDK", 8: "从 OAG Query、Logic 与 ActionDef 生成强类型工具契约；执行端可替换", 9: "按身份治理", 10: "用户、Agent、规则、管线四类 actor 统一注入；批准记人、执行记体", 22: "Claw 先做能力协商：需要的 OAG、Logic/MCP、Action 与模型槽不满足时快速失败，不自行降级语义。", 23: "场景示例：EventRouting", 24: "Codex 或其他 Claw 读取 IncomingDocument/WorkItem/Evidence→调用责任 Logic→生成拟办 Action proposal→人审→业务系统执行→回传 ActionLog。", 25: "平台能力：可移植契约", 26: "Cognitive 不托管唯一 Agent Loop；它发布 Logic Skill、MCP schema、本体引用、I/O 契约和评测套件。", 29: "Cognitive 管住知识、眼、手和回执；Claw 负责完成一次具体任务。"})

patch_slide(prs, 32, {0: "Logic Skill 发布：设计→评测→发布→跨 Claw 一致性——兼容是测出来的", 2: "把 Prompt 或流程跑通一次不等于可交付；同一 Skill 在不同模型和 Claw 上必须满足同一业务契约", 4: "从 LogicDef、ActionDef、Ontology refs 与 DAG 编译可移植 Logic Skill；用固定 Gold 评测后发布。", 6: "设计与编译", 8: "Skill draft", 9: "一致性评测", 11: "EvaluationReport", 12: "签名发布", 14: "immutable release", 15: "ActionLog 回传", 17: "CaseRun / Trace", 18: "Claw 适配", 19: "① 设计与编译：manifest / DAG / Logic data / MCP schemas / ontology refs / I/O contract / capability requirements", 20: "② 一致性评测：同一 Gold 在每个 Claw adapter 上运行，比较业务结果、证据、拒绝行为与方差", 21: "③ 发布：锁定 Logic、Ontology、Tool、Model capability 与 Evaluation Kit revision，签名可回退", 22: "④ 运行回执：Claw 生成标准 ActionLog / CaseRun；平台接收摘要和受治理证据引用", 23: "⑤ 反馈：失败进入报告与缺口工作台，不直接修改已发布 Skill", 30: "Claw adapter", 31: "Codex / 私有 Agent / 信创执行栈", 32: "Adapter 实现 Skill 加载、MCP 调用、DAG 门控、I/O 契约和 ActionLog 回传", 34: "工具协议", 35: "MCP + capability negotiation", 36: "执行前声明所需能力；不满足即快速失败，避免静默换工具或模型", 38: "Trace 接收", 39: "OpenTelemetry + ActionLog envelope", 40: "平台保存治理所需字段；大体量原始日志可留在执行域并按引用回钻", 42: "评测门禁", 43: "Gold + sealed holdout + per-Claw regression", 44: "准确率、证据命中、拒答、方差、Action 契约与 Trace 完整率共同验收", 49: "首期以 EventRouting 为垂直样板：先支持 Codex 这一种 Claw，再用同一 Evaluation Kit 验证第二种执行端。", 52: "· 日志爆炸 → 平台只收标准 ActionLog 与必要 trace；原始 debug log 留执行域，按保留策略清理", 53: "· 结果漂移 → 声明式 DAG/Logic + 版本 pin + per-Claw 一致性回归", 54: "可移植性与声明式程度成正比；兼容多 Claw 必须以评测结果证明。"})

patch_slide(prs, 33, {0: "ActionLog：一次任务的标准运行对象——审批记人、执行记体、结果可回到知识闭环", 2: "Claw 部署在不同环境，原始日志格式各异；平台需要的不是收走所有日志，而是一份标准、可关联、可保留的运行记录", 4: "每次 Skill 运行生成 CaseRun 与 ActionLog；记录输入引用、版本、Logic 判断、工具调用、批准、执行结果和证据。", 6: "运行身份", 8: "actor / tenant / app", 9: "版本指纹", 11: "skill / ontology / model / tool", 12: "判断与行动", 14: "Logic result / Action proposal", 15: "批准与执行", 17: "status / receipt", 18: "结果与保留", 19: "① 运行身份：app_id、case_id、claw_id、actor、tenant、root_trace_id，支持跨环境关联", 20: "② 版本指纹：Logic Skill、Ontology、Model capability、Tool 与 adapter revision 全部 pin", 21: "③ 判断与行动：输入 refs、Logic result、evidence refs、Action proposal 与失败原因结构化", 22: "④ 批准与执行：批准者是自然人；执行记录 claw/tool/业务系统、幂等键、状态与 receipt", 23: "⑤ 分层保存：ActionLog 与关键 Trace 回 Cognitive；原始 debug log 留执行域，按策略清理或对象存储归档", 30: "回传协议", 31: "ActionLog envelope + OTLP", 32: "小而稳定的业务回执进入平台；大日志只保留 URI、hash、retention 与访问策略", 34: "身份与权限", 35: "服务端注入 actor", 36: "请求体里的 actor 不可信；执行域与平台都按身份签名并验证", 38: "存储", 39: "append-only ledger + object storage refs", 40: "热数据支持复盘检索，冷证据按法规归档；到期销毁可审计", 42: "评测关联", 43: "EvaluationReport / CaseRun", 44: "ActionLog 是评测的事实输入，不由评测脚本自行拼接匿名日志", 46: "先定义 ActionLog 最小契约，再接 Codex；不要求第一天汇聚所有 token、stdout 和调试文件。", 48: "· 跨环境数据回传受限 → 支持摘要回传、脱敏字段、离线签名包与按需证据回钻", 49: "· 日志清理失控 → retention class、legal hold、归档/销毁 receipt 成为 ActionLog 治理字段", 50: "Cognitive 保存的是可复盘的业务运行事实，不是所有执行端的日志垃圾场。"})

patch_slide(prs, 34, {0: "可移植交付底座：Cognitive 负责设计、编译、版本与发布——执行交给多种 Claw", 2: "边界先行：Cognitive 不是唯一 Runtime。政务、银行与企业可能使用信创模型、私有 Agent、Codex 或自研执行栈", 3: "Skill 发布", 4: "把 Ontology/Logic/Action/DAG 编译为签名、版本化、可移植 Logic Skill", 5: "执行端适配", 6: "Claw adapter 加载 Skill、调用 MCP、执行 DAG 门控并回传 ActionLog", 7: "环境协同", 8: "模型与工具按 capability 协商；不满足要求则快速失败，不静默改变语义", 9: "怎么做：同一契约，多执行端；版本锁定，结果可比较", 10: "同源编译\n声明式定义→IR\n→ Logic Skill", 13: "能力协商\n模型/MCP/工具\n执行前校验", 16: "评测放行\n每 Claw 回归\n失败自动阻断", 17: "Cognitive 的 LogicEngine 可作为确定性 MCP 工具服务，而不是顶层 Agent Runtime；模型判断槽由执行端提供。", 18: "场景示例：EventRouting", 19: "先由 Codex 加载同一 Logic Skill 完成拟办；后续接私有 Claw 时必须通过相同 Gold 与 ActionLog 契约。", 20: "首期策略：一端跑通", 21: "先支持 Codex adapter，把契约、版本、评测、ActionLog 打实；第二执行端用于证明可移植性。", 22: "验收：一致性而非部署数", 23: "同一 case 在不同 Claw 的受治理业务结果一致，差异能定位到 model/tool/adapter revision。", 24: "Cognitive 管的是『知识和 Skill 如何被可信交付』，不是替客户选择唯一执行栈。"})

patch_slide(prs, 35, {0: "发布协同：声明式依赖 + 签名制品——同一 Logic Skill 适配不同客户环境", 2: "客户环境各异：模型、工具、网络与合规边界不同。平台不能为每个执行端复制一份业务知识", 4: "发布可移植 Logic Skill；Claw 在本地解析 capability requirements、工具绑定与模型槽，失败可回退。", 6: "解析依赖", 8: "Resolved Skill", 9: "签名制品", 11: "immutable package", 12: "环境激活", 14: "activation receipt", 15: "失败回退", 16: "① 解析依赖：锁定 DomainRelease、Ontology、Logic、Action、MCP、Tool 与 Evaluation Kit revision", 17: "② 签名制品：manifest、DAG、规则数据、I/O schema、capability requirements 组成可验证包", 18: "③ 环境激活：Claw adapter 绑定本地模型与工具；不满足能力要求则不激活", 19: "④ 回退：新版本回归或健康检查失败，active 指针退回上一不可变 release", 26: "制品格式", 27: "Logic Skill manifest + lock", 28: "声明式内容与引用；不携带密钥、客户事实或绑定单一 Agent API 的代码", 30: "分发", 31: "Git/OCI/离线签名包", 32: "在线、私有网和跨网闸场景共用同一内容摘要与签名验证", 34: "环境适配", 35: "Claw adapter contract", 36: "Skill 加载、MCP 调用、DAG 门控、I/O 与 ActionLog 是最低能力", 37: "验证口径（按环境）", 38: "安装前做依赖解析、完整性校验、smoke test 与 per-Claw regression，不用部署成功替代业务正确。", 40: "· 环境差异 → capability negotiation 明确差异；不允许 adapter 偷换 Logic 或输出 schema", 41: "· 离线升级 → 增量包、签名、断点续传；ActivationReceipt 回传后才计为生效", 42: "一次设计、多端执行的前提，是契约和评测相同，而不是容器镜像相同。"})

patch_slide(prs, 36, {0: "跨环境协同：执行域保留自治，Cognitive 接收受治理回执——断链后仍可复盘", 2: "执行端可能在客户内网、分支机构或离线区。平台不能假设实时联通，也不能要求原始日志全部回传", 4: "Claw 使用本地已激活 Skill 运行；断链缓存 ActionLog，恢复后按序回传摘要与必要证据引用。", 6: "本地执行", 7: "离线 Skill", 8: "ActionLog 队列", 9: "分级回传", 10: "① 本地执行：只运行已签名、已激活的 Skill；离线不能创建新的正式 Ontology/Logic release", 11: "② 离线自治：本地模型、MCP 与工具按 capability contract 工作；超出授权边界只生成建议", 12: "③ 回执缓存：ActionLog 写 append-only 本地队列，恢复后按 root_trace_id 与 sequence 补传", 13: "④ 分级回传：默认传业务摘要和版本指纹；大证据保留原地，平台保存 URI/hash/retention", 20: "离线执行", 21: "签名 Skill + local adapter", 22: "不依赖平台在线；但权限、有效期与 Action policy 必须在制品中可验证", 24: "同步协议", 25: "ActionLog envelope", 26: "按 sequence 与 idempotency key 合并；重复回传只落一份", 28: "证据保留", 29: "local store + governed refs", 30: "客户数据不必出域；评测需要的证据采用脱敏摘要或受控回钻", 32: "关键指标", 33: "回执完整率 / 重放成功率", 34: "另看断链运行时长、补传收敛时间、重复率、不可回钻证据率", 35: "验证口径（故障演练）", 36: "模拟断链、重复补传、版本过期和证据不可访问，验证 fail-closed 与复盘可用性。", 38: "· 离线 Action 权限 → 仅执行预授权、低风险动作；超范围只产 proposal，恢复后请示", 39: "· 回传冲突 → append-only + sequence + hash 幂等，不用『最后写入赢』覆盖历史", 40: "断链不断执行，恢复不丢回执；正式知识仍然只能通过 Cognitive 的发布治理产生。"})

patch_slide(prs, 37, {0: "模型协同：能力槽与版本回执——模型可替换，业务契约不漂移", 2: "不同客户使用不同模型和算力；如果 Logic Skill 依赖某个模型名，可移植性就只是一句口号", 4: "Skill 声明模型能力槽、输入输出 schema、质量阈值与拒答行为；Claw 绑定本地模型并通过回归后激活。", 6: "Capability Slot", 8: "task contract", 9: "本地绑定", 11: "model binding", 12: "一致性评测", 14: "EvaluationReport", 15: "灰度激活", 17: "model receipt", 18: "失败回退", 19: "① 能力槽：例如 evidence_extraction、responsibility_judgement；不写具体供应商模型名", 20: "② 本地绑定：Claw 根据部署环境选择模型、prompt 与解码策略，记录完整 revision", 21: "③ 一致性评测：同一 Gold/holdout 比较准确率、证据、拒答与方差，不只看平均分", 22: "④ 灰度激活：新绑定影子运行，通过门禁再切换；失败回退上一 binding", 23: "⑤ 运行回执：每次 CaseRun 写 model capability、provider/model revision、prompt、latency 与 usage 摘要", 30: "能力路由", 31: "Model capability registry", 32: "Cognitive 管任务契约与评测；模型网关或 Claw 负责实际调用", 34: "交换契约", 35: "JSON Schema + evidence refs", 36: "模型输出必须符合 schema，并能指回输入证据；自由散文不能直接进入后续 Action", 38: "部署格式", 39: "由执行域决定", 40: "云 API、私有模型、信创推理栈均可，只要通过同一 capability contract", 42: "灰度与回退", 43: "binding revision + activation receipt", 44: "发布与回退围绕模型绑定，不强迫所有客户升级同一模型", 45: "验证口径（per-Claw）", 46: "同一 Logic Skill 在目标模型栈上通过 sealed holdout；结果与 ActionLog 完整回传。", 48: "· 换模型掉点 → 不达门禁不激活；需要改变语义时发布新 Logic revision", 49: "· 成本与效果冲突 → 确定性 Logic 下沉，模型只处理剩余窄判断槽", 50: "模型是可替换能力，知识契约与评测才是跨环境稳定性的来源。"})

patch_slide(prs, 38, {0: "回放沙箱：历史回放 → 系统联调 → 受控试点——Evaluation Kit 是发布前门禁", 2: "企业没有完整数字孪生也能评测：冻结与问题相关的输入、事实引用和版本，在不触碰生产事实的环境重放", 4: "用固定 CaseSet 在 adapter/工具测试环境运行；多次执行统计业务结果、证据、拒绝、方差与 Trace 完整率。", 6: "历史回放", 8: "契约通过", 9: "系统联调", 11: "工具与权限", 12: "受控试点", 14: "真实反馈", 15: "门禁与复盘", 16: "① 历史回放：使用脱敏、指纹锁定的 CaseSet，固定输入、Ontology/Logic/model/tool revision", 17: "② 系统联调：接测试 MCP、业务沙箱和权限策略，验证 Action proposal 与失败路径", 18: "③ 受控试点：先影子建议、再人工确认；真实结果回流后与预测比较", 19: "④ 门禁与复盘：EvaluationReport 达阈值才能发布；失败 Case 自动进入报告和知识缺口工作台", 26: "评测主选", 27: "Evaluation Kit + per-Claw runner", 28: "数据集、Gold、评分器、阈值、重复次数和版本指纹一起发布；执行端只实现 adapter", 30: "联调环境", 31: "MCP mock / 业务系统 sandbox", 32: "先验证工具 schema、权限、幂等与失败恢复，再进入真实业务", 34: "关键指标", 35: "业务准确率 + 证据 + 方差", 36: "另看拒答率、Action 契约、Trace 完整率、回放成功率与跨 Claw 一致性", 37: "首期资产：EventRouting", 38: "把现有拟办数据、Gold、运行脚本和 ActionLog 转成一个可版本化 Evaluation Kit，先验证 Codex adapter。", 40: "· 历史集泄漏 → 输入与 Gold 指纹绑定，新增 sealed holdout；试跑不能改考卷", 41: "· 回放与生产差异 → 把差异本身记录为 gap；受控试点结果用于校准，不反向覆盖历史 Gold", 42: "代码有测试，Action 有审批，Logic Skill 还必须有可重放的业务评测。"})

patch_slide(
    prs,
    39,
    {
        0: "技术落到产品：Cognitive 五类平台能力，纵向用 EventRouting 证明闭环",
        2: "平台不替代 Codex/Claw 开发；它把开发中产生的本体、Logic、Skill、运行回执和评测变成企业可治理资产",
        3: "AI 知识设计\n· 极简入口 ·\n对话+执行卡片+ChangeProposal",
        4: "本体与事实\n· 语义底座 ·\nDefinition/Fact Registry+OAG",
        5: "Logic 与 Action\n· 判断契约 ·\nLogicDef+ActionDef+MCP",
        6: "Skill 发布\n· 可移植交付 ·\n编译+版本+签名+Claw 适配",
        7: "Trace 与 Eval\n· 知识飞轮 ·\nActionLog+CaseRun+Gap",
        8: "解决方案目录\n· 规模复用 ·\nDomainRelease+SolutionRelease",
        9: "分析视图\n· 人机协作 ·\n报告+局部图+评论+提案",
        11: "Cognitive 产品承载（平台能力）",
        15: "SourceBinding、契约/智能盘点、引用或同步、RawEvidence 与来源权限",
        16: "政务来文/附件 · 银行客户/交易 · 企业制度/经营数据",
        19: "模型槽把文本/图像/语音/时序转为带 evidence 的 Candidate；模型服务可替换",
        20: "WorkItem/责任证据 · 风险要素 · 指标与事件抽取",
        23: "Candidate Ledger + TrustGate + Review，把模型输出变为可核验业务事实",
        24: "拒答与争议进入待审，不静默写入正式事实",
        27: "Entity/Relation/Logic/Action 四原语；SourceBinding 与 ChangeProposal 统一治理",
        28: "政务/银行/企业运营共享平台 DSL，领域语义独立发布",
        31: "Mapping revision + identity resolution + provenance；Graph/Search/Vector 可重建",
        32: "来文/客户/经营对象链自动更新，事实可回钻",
        35: "事件触发 Logic 求值并生成 Action proposal；执行交给 Claw/业务系统",
        36: "政策生效重算 · 事项到件研判 · 异常指标建议",
        39: "OAG 对象图 + evidence refs；事实融合保留来源、支持撤销与 as_of 回放",
        40: "同一客户/企业/事项的多源上下文一次取全",
        43: "ViewSpec 在事实图上切出问题子图；What-if 只改冻结分支，不改正式事实",
        44: "责任链、风险链、归因链与方案对比",
        47: "失败报告 + ActionLog + Gap 分类 + ChangeProposal + sealed holdout 回归",
        48: "把一次失败变成可审知识，而不是匿名日志",
        51: "Logic Skill：manifest/DAG/Logic data/MCP/I-O/本体引用/能力要求",
        52: "同一判断在 Codex、私有 Claw 与信创模型栈上可验证",
        55: "Claw adapter + OAG/MCP + Action policy + ActionLog envelope",
        56: "Cognitive 管契约与发布，不托管唯一 Agent Loop",
        59: "DomainRelease/SolutionRelease + overlay + lock + Evaluation Kit",
        60: "政务拟办 · 银行合规 · 企业经营分析按包组合",
        61: "首个纵向样板用 EventRouting 打通：对象与事实 → Logic Skill → Codex 执行 → ActionLog → Eval → 知识提案。",
    },
)

patch_slide(prs, 40, {0: "AI 知识工作台：五类输入统一成能力意图——对话生成可执行卡片", 2: "用户不应该先学会复杂的本体菜单。主入口是『我想定义什么、分析什么、修正什么』，GUI 负责查看与精确修正", 4: "文本、文档、数据/API、现有本体、样例记录五类输入统一形成 DesignTask；AI 输出可确认的执行卡片。", 6: "五类业务资源", 7: "意图到卡片", 8: "对象/报告视图", 9: "事件与反馈", 10: "跨任务延续", 11: "① 业务资源：选择文档、数据集、API、引用现有本体或粘贴少量样例；同时选择模型", 12: "② 意图到卡片：理解目标→缺什么问什么→生成 entity/relation/logic/action/dry_run 卡片", 13: "③ 视图：卡片确认后进入 ChangeProposal；已发布对象在平铺 GUI、对象图或分析报告中查看", 14: "④ 反馈：失败报告与评论生成 gap / proposal 卡片，形成知识闭环", 15: "⑤ 连续任务：DesignTask 保留来源、上下文与历史卡片，但正式资产只认 Release revision", 22: "输入处理", 23: "模型可选 + ResourceBinding", 24: "模型只读授权资源；每项输入保存 source_ref、scope 与版本", 26: "意图解析", 27: "卡片 schema + capability registry", 28: "输出结构化 card type/action；不命中能力时明确拒绝，不自由生成不可执行 UI", 30: "平铺 GUI", 31: "定义库 / 对象浏览 / 事实图谱", 32: "GUI 只做列表、详情、关系、版本、发布与回退；复杂生成留在 AI 对话", 34: "实时反馈", 35: "SSE / WebSocket", 36: "卡片状态、校验、评测与发布进度主动更新", 38: "任务状态", 39: "DesignTask + ChangeProposal", 40: "对话可继续，提案可追踪；AI 会话不是正式定义的事实源", 41: "首期体验目标", 42: "用户从一个问题出发，在同一页完成选模型、选资源、生成卡片、修正、确认提案；无需两步选择场景。", 44: "· 意图过宽 → next_step 卡只询问一个最关键缺口，不把用户送回多层菜单", 45: "· AI 生成过多 → 默认只展示高价值候选，其他折叠；确认前不执行写入", 46: "最简单的 GUI + 最强的 AI 入口，背后仍是一条严格的变更治理链。"})

patch_slide(prs, 41, {0: "解决方案目录：做一个场景沉淀一组可引用资产——不是复制安装包", 2: "不是做三个孤立项目：领域语义独立发布，解决方案引用多个不可变版本并绑定数据、Skill、视图和评测", 3: "三类企业方案可共用平台原语，但不共享未经契约授权的客户事实", 4: "政务\n来文拟办", 5: "银行\n授信与合规", 6: "企业运营\n经营分析", 7: "Cognitive 平台（Ontology · OAG · Logic · Action · Trace · Eval）", 8: "每个 SolutionRelease 至少引用六类受治理资产：", 9: "Domain refs\n对象/关系/Logic/Action", 10: "Logic Skill\nmanifest/DAG/MCP", 11: "Bindings\nPipeline/Mapping/Policy", 12: "Evaluation Kit\nGold/评分/门禁", 13: "Views\n对象/报告/分析视图", 14: "Activation inputs\n连接/存储/密钥引用", 15: "复用飞轮：项目为领域与方案贡献候选，评审通过后才进入新 Release", 16: "项目 1 交付\n沉淀候选\nSolution v1", 19: "项目 2 激活\n引用已有版本\n追加 tenant overlay", 22: "评审回填\n通用语义回领域\n场景组合回方案", 25: "越做越快\n前提是复用被逐项测量\n不是预设 70%", 27: "解决方案不复制定义：发现 → 校验 → 解析依赖 → 锁定版本 → 激活引用；数据库只保存 activation、参数引用、报告和 snapshot index。", 28: "平台复制能力来自版本化引用", 29: "DomainRelease 管语义所有权；SolutionRelease 管场景组合；Tenant Overlay 管客户差异。", 31: "商业指标按资产计算：复用的 Domain/Logic/Skill/View/Test 各是多少，交付周期与回归成本是否下降。", 32: "每个项目都可以为下一个项目贡献资产，但只有经过评审、测试和发布的内容才算平台复用。"})

patch_slide(prs, 42, {0: "领域与解决方案：DomainRelease 管语义，SolutionRelease 管组合——激活引用，不复制安装", 2: "如果每个方案复制一套对象和 Logic，平台会退化成多个项目；语义所有权与交付组合必须分开", 4: "领域发布 Entity/Relation/Logic/Action 与 SemanticContract；解决方案只引用版本并组合 Pipeline/Skill/View/Test。", 6: "DomainRelease", 7: "SolutionRelease", 8: "SemanticContract", 9: "Tenant Overlay", 10: "① DomainRelease：拥有领域对象、关系、Logic、Policy、Action 与事实 schema", 11: "② SolutionRelease：引用 Domain revisions，组合 Pipeline/Mapping/Skill/MCP/View/Test/Docs，不取得语义所有权", 12: "③ SemanticContract：跨域显式交换，不因装载方案复制对象；同版本内容摘要必须一致", 13: "④ Tenant Overlay：客户差异只增量覆盖；通用语义评审后回流 Domain 新版本", 20: "内容源", 21: "cognitive-solutions", 22: "声明式目录，不承载服务进程；solution.yaml 是唯一发现入口", 24: "激活机制", 25: "resolve → plan → validate → activate", 26: "锁定依赖、影响分析、smoke/regression、生成不可变 Snapshot，再原子切换 active 指针", 28: "分发", 29: "引用 + lock + content hash", 30: "不上传 zip、不复制源码、不携带密钥和客户事实；失败保留旧 activation", 31: "验证口径（目录与激活）", 32: "同一 solution_id+version 内容摘要一致；依赖闭合；回退恢复前一 revision；客户 overlay 不污染领域基线。", 34: "· 定制与通用打架 → overlay 只增量；是否升为通用必须走 Domain ChangeProposal", 35: "· 跨域重复 → 用 SemanticContract 与 CrossDomainLink，不通过包合并消除边界", 36: "一个平台支撑 N 个场景，靠的是语义边界清晰、引用可锁定、激活可回退。"})

patch_slide(prs, 43, {0: "解决方案发布：Logic Skill + Bindings + Evaluation Kit 同版本交付", 2: "领域包、Agent Prompt、工具配置和评测各自散落，换环境时就无法知道『同一个方案』到底是什么", 4: "政务、银行与企业运营方案都以 SolutionRelease 交付；复用比例由实际资产引用计算，不预设 70%。", 6: "六类资产", 7: "发布四步", 8: "版本锁定", 9: "执行端适配", 10: "① 六类资产：Domain refs · Logic Skill · Bindings/Policy · Evaluation Kit · Views · Activation inputs", 11: "② 发布四步：resolve dependencies → compile/validate → per-Claw regression → sign & release", 12: "③ 版本锁定：domains.lock、skill/model/tool capability、schema 与 dataset fingerprint 同时进入 Release", 13: "④ 执行端适配：SolutionRelease 不携带 Agent Loop；由目标 Claw adapter 加载并回传 ActionLog", 20: "发布单元", 21: "SolutionRelease + Logic Skill + Evaluation Kit", 22: "语义、执行契约与验收尺子一起交付，避免只交 Prompt 或配置文件", 24: "首个样板", 25: "EventRouting", 26: "用同一拟办 CaseSet 验证 Codex adapter；平台展示对象、证据、ActionLog、报告与知识提案", 28: "商业含义", 29: "复用率必须可计算", 30: "分别统计 Domain、Logic、Skill、Binding、View、Test 的复用；交付周期和回归成本下降才算平台价值", 31: "当前基础与缺口", 32: "EventRouting 已有纵向对象、数据、执行与评测资产；需要转成平台契约、ActionLog 与 Evaluation Kit，不宣称已经产品化。", 34: "· 客户差异 → Tenant Overlay 与本地 Tool Binding，不 fork Solution 核心", 35: "· 模板质量 → Evaluation Kit 与方案同版本；没有回归集的方案不能发布", 36: "方案不是一组页面，而是一套可解析、可执行、可评测、可回退的知识交付契约。"})

patch_slide(
    prs,
    44,
    {
        0: "双场景闭环：同一平台原语支撑政务拟办与银行合规——只换领域知识与数据绑定",
        2: "平台是否成立，不看画了多少图，而看同一套 Ontology / Logic / Action / Trace / Eval 能否在不同业务闭环复用",
        3: "同一组",
        4: "平台原语\nEntity / Relation / Logic / Action",
        5: "两类",
        6: "业务场景\n政务 / 银行",
        7: "一条",
        8: "知识飞轮\n失败→报告→提案→回归",
        9: "可替换",
        10: "执行端\nCodex / 私有 Claw / 信创模型",
        12: "政务拟办闭环：六步，每一步都产生可治理对象",
        13: "① 来源绑定\n来文/附件/目录\nSourceBinding + RawEvidence",
        15: "② 对象化\nIncomingDocument / WorkItem\nEvidence / Organization",
        17: "③ 责任判断\nLogic Skill 读取证据\n输出责任链与理由",
        19: "④ 拟办建议\nAction proposal 待批\n人审修正并签发",
        21: "⑤ 执行回执\n业务系统执行\nClaw 回传 ActionLog",
        23: "⑥ 失败复盘\n报告+评论→Gap\n→ChangeProposal+回归",
        25: "银行合规使用同一闭环：客户/政策/交易对象化 → 风险 Logic → 例外 Action proposal → 人审 → 回执 → 复盘",
        26: "两个场景只替换 DomainRelease、SourceBinding、Logic 与 Evaluation Kit；OAG、Action policy、ActionLog、ChangeProposal 和发布机制不变。",
        27: "平台验收看什么",
        28: "不是『比谁多一个自有 Runtime』，而是同一知识资产能被不同 Claw 读取、执行、评测和追溯。",
        29: "合规内建：来源权限、证据锚点、规则有效期、审批分离和保留策略进入契约；高风险结论必须有人确认。",
        30: "效能指标由试点回填：业务准确率、证据覆盖、人工修正率、处理时长、失败复发率与跨 Claw 一致性。",
    },
)

patch_slide(
    prs,
    45,
    {
        0: "与 AI Infra、Claw、业务系统的边界：知识归 Cognitive，执行归运行域，事实权威留在源系统",
        2: "Cognitive 聚焦本体、Logic、Skill、追溯和评测；AI Infra 提供模型与算力；Claw 执行任务；业务系统拥有交易与最终业务状态",
        3: "Cognitive\n\n知识契约\n+\n发布与评测",
        4: "AI Infra / Claw\n\n模型算力\n+\n任务执行",
        5: "算力与模型：完全协作，不重复建设",
        6: "训练、推理与评测算力由 AI Infra 或客户模型平台提供；Cognitive 只声明 capability、版本要求与验收门禁，不管理 GPU。",
        8: "能力申报、模型绑定与运行回执",
        9: "模型可替换，业务契约不漂移；Claw 可替换，ActionLog 不漂移",
        10: "Cognitive：任务 schema、Ontology refs、Logic、Action、Evaluation Kit。\nAI Infra：基座/行业模型、部署与推理服务。\nClaw：Agent Loop、DAG 门控、MCP 调用与本地工具执行。",
        12: "场景数据→受控评测/调优",
        14: "←模型能力与运行回执",
        15: "Cognitive 不绑定单一模型或 Claw；任何执行端都必须通过同一 Skill contract 与 per-Claw regression。",
        16: "数据：权威事实不必搬迁；Cognitive 管绑定、候选、语义、证据与可重放引用",
        17: "源系统侧（事实权威）：\n业务主数据、交易状态、文档原件、执行结果。\nCognitive 侧（知识治理）：SourceBinding、Candidate、Ontology Fact、Provenance、OAG 与 ViewRun。",
        18: "执行域侧（运行事实）：\nClaw 产生 CaseRun / ActionLog / Tool receipt；原始 debug log 可留本地。\n平台只接收受治理摘要、版本指纹、证据引用和保留策略。",
        19: "最终闭环：源事实→本体与 Logic→可移植 Skill→Claw 执行→ActionLog/Eval→失败报告→ChangeProposal→新 Release。",
    },
)

# Final evidence-boundary pass. These overrides remove source-project proof claims
# and finish the analysis/simulation pages as Cognitive contracts.
patch_slide(prs, 3, {2: "战略页讲建什么与为什么；紧随的实现页讲流程链、技术选择、验证口径与难点对策。"})
patch_slide(prs, 7, {37: "验证口径（试点回填）", 38: "用只读连接器验证 schema fingerprint、增量水位、失联标记和 Mapping revision；不得修改客户源库。"})
patch_slide(prs, 8, {45: "验证口径（试点回填）", 46: "选一组制度/SOP 与问答 Gold，验证条款切片、evidence anchor、检索召回、重排和原文引用完整率。"})
patch_slide(prs, 9, {4: "有契约走契约通道，无描述走智能盘点；L0 来源登记必达，L3 可信事实可后补，不预设无人干预率。", 45: "验证口径（试点回填）", 46: "用来源发现、入账、待确认、失败与失联五类状态做守恒检查；质量门、权限、血缘与证据必须能回放。", 48: "· 质量门误杀合法难例 → 软门用分布与人工复核校准；硬门只判 schema、身份、权限等系统不变式"})
patch_slide(prs, 18, {45: "验证口径（契约测试）", 46: "权威 Definition/Fact Registry 写入可重放；Graph/Search/Vector 投影可删除并从 changelog 重建；跨索引延迟可观测。", 50: "权威事实只有一条受控写路径；图、搜索与向量是可重建读模型，不是第二套事实源。"})
patch_slide(prs, 24, {20: "首期基础：问题驱动", 21: "不预置固定业务骨架；从用户问题生成 ViewSpec，再从已发布本体选择所需对象、关系与 Logic。"})

patch_slide(
    prs,
    25,
    {
        6: "定义 ViewSpec", 8: "目标与范围", 9: "OAG Query", 11: "事实子图",
        12: "Logic 求值", 14: "指标与解释", 15: "报告 + 局部图", 17: "ViewRun", 18: "评论与提案",
        20: "② OAG Query：按权限与 quality_state 获取最小事实子图；任何节点可回钻 evidence",
        21: "③ Logic 求值：确定性 Logic 直接运行；模型判断槽由选定 Claw 执行并返回 receipt",
        23: "⑤ 反馈：评论绑定对象、关系、证据与版本，需要修正时生成 ChangeProposal",
        30: "查询层", 31: "OAG Query + Registry", 32: "限定关系深度、数量、as_of、权限和质量状态；读模型可替换",
        34: "运行快照", 35: "ViewRun manifest", 36: "保存 ViewSpec、事实引用、Logic/model/tool revision 与结果摘要，不复制全域数据",
        38: "求值层", 39: "Logic/MCP + Claw receipt", 40: "确定性与模型判断分开记录；差异能定位到事实或执行版本",
        42: "输出载体", 43: "报告 / 表格 / 局部图", 44: "三种载体引用同一 ViewRun；图用于定位，报告用于协作，表格用于核对",
        45: "验证口径（可重放）", 46: "验证固定 ViewSpec 的可重放性、证据覆盖率、权限一致性与评论到提案的闭环。",
        48: "· 图过密没人看 → 默认报告+关键路径，局部图只展示与当前结论有关的对象与关系",
        49: "· 评论变成口头意见 → 评论必须锚定对象/证据/版本，才能转为 ChangeProposal",
        50: "分析视图是问题的运行结果，不是另一套本体，也不是新的事实写入口。",
    },
)

patch_slide(
    prs,
    26,
    {
        6: "冻结基线", 8: "BaselineRun", 9: "改写参数/事件", 11: "ScenarioRun",
        12: "Logic 求值", 14: "指标差异", 15: "比较与复盘",
        16: "① 冻结最小事实分支，不要求企业全域快照",
        17: "② 每个冲击显式记录假设、范围、操作者与 revision",
        18: "③ 运行 Logic/模型判断槽，输出差异、证据与不确定性",
        19: "④ 保存 ScenarioRun，对比结果可评论，真实结果到来后再校准",
        20: "用什么技术（主选 / 备选 · 理由）",
        21: "",
        22: "环节",
        23: "主选",
        26: "求值方式", 27: "Logic/MCP + selected Claw", 28: "规则、模型槽与工具分开记录；同一 ScenarioRun 可在不同 Claw 上比较",
        30: "事实分支", 31: "ViewRun snapshot refs", 32: "只冻结问题所需事实引用、content hash 和版本；大数据仍留权威系统",
        34: "呈现", 35: "报告 + 表格 + 局部图", 36: "突出基线/冲击差异、敏感参数、证据缺口和 Action proposal",
        38: "校准", 39: "ActualOutcome", 40: "真实结果到来后比较预测与实际，修正参数或 Logic 提案，不覆盖历史 Run",
        41: "验证边界（最小快照）",
        44: "· 输入事实不足 → 显示缺口与不确定性，不用模型补齐不存在的快照",
        45: "· 把推演当预测真相 → 先用于方案对比；实际结果用于校准，不倒推修改历史",
        46: "What-if 不承诺算准未来；它让假设、版本、差异和结果都能被复盘。",
    },
)

patch_slide(prs, 29, {26: "首期纵向基础：EventRouting", 27: "把拟办责任判断拆成 LogicDef、证据要求和 Gold；先证明同一判断可重放、可评测，再扩展其他领域。"})
patch_slide(prs, 30, {37: "首期实施基础"})
patch_slide(prs, 32, {50: "纵向样板验收：EventRouting 的对象、证据、Logic Skill、Codex adapter、ActionLog 与 Evaluation Kit 串成可重放链路。"})
patch_slide(prs, 33, {45: "首期实施基础"})

# Preserve the original deck's typography while updating the brand and footer.
for old, new in {
    "道通智能 · AI Center · AIP": "Cognitive · Ontology + AIP",
    "道通 · AIP": "Cognitive · AIP",
    "AIP 战略解码规划（含实现方案）· 2026-07-28": "AIP 战略解码规划（Cognitive 融合版）· 2026-08-05",
    "AI Infra 垂域大模型": "AI Infra 行业模型",
    "依托现有件（已实测在跑）": "验证口径（试点回填）",
}.items():
    replace_in_runs(prs, old, new)

# Remove the source company's logo while preserving the original layout system.
for layout in prs.slide_masters[0].slide_layouts:
    for shape in list(layout.shapes):
        if shape.shape_type == 13 and shape.left / 914400 > 11.5 and shape.top / 914400 < 1.0:
            shape._element.getparent().remove(shape._element)
cover = prs.slides[0]
for shape in list(cover.shapes):
    if shape.shape_type == 13 and shape.left / 914400 > 5.5 and shape.top / 914400 > 6.0:
        shape._element.getparent().remove(shape._element)

# Correct the page footer against the real 45-slide file.
for slide_no, slide in enumerate(prs.slides, 1):
    for shape in slide.shapes:
        text = getattr(shape, "text", "")
        if re.fullmatch(r".*\d{2}/46", text.strip(), flags=re.DOTALL):
            prefix = text[: text.rfind(" ") + 1]
            set_text(shape, f"{prefix}{slide_no:02d}/45")

OUTPUT.parent.mkdir(parents=True, exist_ok=True)
prs.save(OUTPUT)
print(OUTPUT)
