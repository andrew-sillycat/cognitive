#!/usr/bin/env python3
"""当前运行时：按 runtime/data/config/runtime.json 的阶段顺序串起全链。

阶段分工严格照 SKILL.md：
- 抽取（LLM）：读原文产出 ResponsibilityEvidencePacket；概念命中由运行时确定性编译
- 召回（代码）：图谱多跳，概念 → 职责 → 组织
- 判别（代码）：L4 责任证据台账，只编译资格与压制关系
- 裁决（LLM）：产出 RoleClaim，可偏离台账但须说明
- 校验（代码）：只验证证据链真实性，不改业务角色

「代码只校验、不改角色」是当前 runtime 的基本原则。
"""

from __future__ import annotations

import json
import hashlib
import re
import sys
import time
from copy import deepcopy
from collections import defaultdict
from contextlib import contextmanager
from contextvars import ContextVar
from pathlib import Path
from typing import Any, Callable, Iterable, Mapping

from action_claim_compiler import compile_action_claims, ensure_action_claim_ir
from candidate_ranker import rank_candidate_rows
from procedure_qualifier import apply_procedure_qualifier
from architecture_policy import prepare_candidate_rows
from complexity_router import (
    apply_complexity_route,
    batch_work_items_by_groups,
    classify_complexity,
    project_grouped_work_items_for_prompt,
)
from function_adjudicator import plan_function_adjudication
from fact_snapshot_store import (
    FactSnapshotStore,
    build_snapshot_identity,
    snapshot_receipt,
)
from knowledge_gateway import (
    KnowledgeSpace,
    _active_processing_modes,
    compile_adjudication_guidance,
    compile_extraction_slice,
    compile_work_item_spaces,
    detect_processing_mode,
    _knowledge_sources,
    segment_document,
)
from ontology_contracts import contract_receipt
from model_client import (
    ModelError,
    OpenAICompatClient,
    TruncatedResponseError,
)
from responsibility_ledger import (
    DiscriminationRules,
    build_responsibility_ledger,
    load_unit_normalizer,
)
from document_role_projector import apply_semantic_projection
from current_responsibility_call import compile_current_responsibility_calls
from co_release_policy import (
    apply_co_release_document_view,
    apply_co_release_policy,
)
from processing_mode_responsibility_compiler import compile_processing_mode_responsibility_inputs
from bounded_qualification import qualify_current_responsibility_requests
from runtime_validity import is_runtime_valid
from responsibility_semantics import semantic_projection
from responsibility_matrix import (
    analyze_same_work_item_leads,
    aggregate_matrix_roles,
    apply_matrix_guard,
    build_responsibility_matrix,
    validate_responsibility_matrix,
)
from responsibility_data_plane import (
    build_responsibility_data_plane,
    demote_unbacked_generic_co_claims,
    enforce_closed_proof_gate,
    project_assignment_proofs_to_decision,
    project_source_document_proofs_to_decision,
)
from official_form_adapter import (
    augment_form_assignment_candidates,
    bind_form_candidates_to_packet,
)
from empty_lead_resolution import (
    apply_empty_lead_resolution,
    qualify_selected_empty_lead_candidates,
    resolve_empty_lead,
)

# 路径基于本文件解析，不依赖调用方的工作目录。
# scripts/ -> pca_runtime/; SOP files live in pca_runtime/skills/.
RUNTIME_ROOT = Path(__file__).resolve().parents[1]
SKILLS_DIR = RUNTIME_ROOT / "skills"
SKILL_DIR = SKILLS_DIR / "route-futian-document"
REPO_ROOT = RUNTIME_ROOT.parent

DATA_DIR = RUNTIME_ROOT / "data/knowledge"
CONFIG_PATH = RUNTIME_ROOT / "data/config/runtime.json"
ENV_PATH = REPO_ROOT / "eval/.env"

EXTRACT_SYSTEM = """你是福田两办公文拟办的责任证据抽取器。

只固化事实，不判断承办单位，不输出主办协办。

规则：
1. 先识别“本次要求收文单位完成什么办理请求、形成什么核心结果”，再决定 WorkItem。
   一个可独立分办、独立定责、独立验收的办理请求切一个 WorkItem；同一责任段中共享
   主体、程序目的和核心结果的多个动作或对象，必须保留在同一 WorkItem，不能按动词逐项切分。
   只有主体责任边界不同、明确交付物不同、独立时限/交接节点不同，或原文明示可分别
   分办验收时才拆分。这些都**不是** WorkItem：
   - 全文统一的时限要求（如「请各单位于X日前报送」）→ background_items，
     时限原词另填 document_deadlines。它约束上面所有事项，不是独立义务。
   - 背景叙述、已完成事项、外部辖区事项、发文机关、抄送、标题、成文日期
     → background_items。
   - 巡查发现、问题清单、风险描述、事故案例、企业违法事实、用于论证要求的案例
     → background_items。即使其中出现“整改、检查、加强”等动作词，只要不是向当前
     收文单位发出的现时办理要求，就不能生成 WorkItem。
   WorkItem 必须同时满足：当前有效、要求收文单位或其辖区办理，并且能够识别办理对象、
   责任范围或核心结果之一。原文没有明确责任动词时 actions 允许为空，不得用推进、落实、
   开展、做好等泛词补位。
   优先从“工作要求、下一步要求、请结合实际、请抓好落实”等指令性段落抽取；
   对同一要求的原因、案例和风险说明只作为背景，不拆成事项。
2. obligation_text 与 evidence_refs[].quote 必须与原文逐字一致，不得改写或补全。
   locator 用输入段落标注里的 @正文:起-止，不要自造「正文第一条」。
3. 每个 WorkItem 按抽取契约填写 intent、actions、objects、scopes、deliverables、modality、
   process_stage、actors、jurisdiction、constraints、deadline、applicability_status。
   requested_change、purpose 仅在原文明确出现时填写。requested_change.text 必须保留原词；
   无法可靠归一时保留 text、change_type 留空并标记 unmapped，禁止硬套分类。
   「形成材料/报告/方案/清单」填 deliverables，不填 requested_change。
4. actions[].text / objects[].text / scopes[].text / deliverables[].text 必须是**来文里的原词**。
   不得填概念清单里的概念名称——原文写「制定排查整治工作方案」就填这句，
   不要填「制定方案/政策/措施」。抄菜单不是抽取。
5. objects 只填该项**真实涉及**的对象，禁止把文档主题灌进每一项。
   「做好整治资金保障」的对象是资金，不是老旧小区。
   同一办理请求可保留最多 8 条 objects 和 8 条 actions；抽不出就留空，不要凑数。
   purpose 保存原文明示的核心结果或办理目标，deliverables 保存明确要求形成或提交的成果；
   不得为了补齐“核心结果”而改写原文。
6. concept_id 必须来自输入清单，归一不了填 null 并把原词放 unmapped_terms。
7. scopes 保存事件概念，不要把全文主题复制到每个 WorkItem；inherited_scope
   不由模型输出，由运行时依据全文和父 WorkItem 推导。
8. object_class 写入 objects[].type；程序信号和资金/投资属性写入 constraints，
   不要输出顶层 object_class 或 procedure_signals。
9. actors[].relation_hint 只能是 lead / co / joint / null，那是语义关系；
   actors[].evidence_refs 必须引用原文中点名该单位及其关系的逐字片段，
   即使该片段与 obligation_text 是相邻句，也不能省略主体证据。
   不要填「牵头」「技术指导」「资金保障」这类原文动词。
   identity_only=true 表示仅被提及、不暗示承办（抄送、发文机关、汇总接收方）。
10. 同一句中的泛化承办主体不能丢失：出现“会同/协调/组织/推动各区各部门、各街道办”等
   主体时，按原文分别输出 actor，relation_hint=co，并给出主体证据引用；不要把它们
   当成背景或主题。
11. 不要输出 matched_concepts——运行时从 intent/actions/objects/scopes 的 concept_id 确定性推导。
12. 抽不到的必填事实放 missing_facts，不得用空值或推测填充。
13. 绝对不要把来文原文整段复述进输出，只在 evidence_refs[].quote 引用必要片段。
   输出里不得出现"来文原文"字段。
14. 输入中的“事实修复规则”是抽取边界：按主配连接词保留源文主体关系；不得按
   单个动词机械拆项；名称归一不改变原文明示身份。这些规则只约束事实抽取，
   不允许据此输出主办或协办答案。

严格输出 JSON，不要任何解释文字。"""

ACTION_CLAIM_EXTRACT_SYSTEM = """你是福田两办公文拟办的责任事实解码器。

只把原文解码为 ActorScope 和 ActionClaim，不判断承办单位，不输出主办协办，
也不直接切 WorkItem。运行时先把事实聚合为 ResponsibilityMatter（责任事项），
再将每个可独立分办的责任事项投影为 WorkItem。

规则：
1. 只处理向当前收文单位或其辖区发出的现时办理要求。背景、历史、愿景、问题描述、
   巡查发现、事故案例、发文机关、抄送和仅供知悉内容放 background_refs。
2. 一个 ActionClaim 只表达一条最小动作-对象关系。并列出现三个不同动作时输出三条
   ActionClaim；不要把整个长句压成一个动作，也不要把动作与对象做自由组合。多个
   ActionClaim 不等于多个 WorkItem，它们可能共同组成一个办理请求和核心结果。
   每条 ActionClaim 必须填写 matter_ref（短ID如 M-1）。可以独立分办、独立确定
   核心责任并独立验收结果的责任链使用不同 matter_ref；仅为同一结果服务的连续
   步骤、方式和支撑动作共用同一 matter_ref。不能按动词数量机械分组。
   使用“独立任务卡测试”：若两个完整动作-对象各自抽出后仍能形成语义完整的办理
   任务，可分别派发并分别确认完成，且二者不是同一交付结果的前置步骤、方法或
   组成动作，则即使位于同一句、共享主体、没有单独时限，也必须使用不同 matter_ref。
   例如“核查同一项目、整改问题并形成一份报告”属于同一事项；“编制一项制度，
   改造一处公共设施”属于两个事项。
   “语义完整”不等于“结果独立”：不得为每个ActionClaim自动分配新的matter_ref。
   若多个动作共同服务原文明示的同一目的，或形成“明确路径→盘活资源→改建设施→
   保障投入运行”这类手段/前置/实施链，必须共用一个matter_ref，并把末尾“为……、
   确保……”的共同目的重复填入该组各ActionClaim的purpose。若两个动作分别形成
   可单独验收的制度成果与设施成果，才使用不同matter_ref。多动作分句中如果每条
   ActionClaim的matter_ref都不同，输出前必须重新检查是否误把步骤链过拆。
3. ActorScope 表示同一责任分句中共同支配动作的主体和关系。多个 ActionClaim 共享
   同一语法主语时引用同一个 actor_scope_id；主体名单相同但属于另一任务分句时必须
   新建 ActorScope，不能跨段复用。
4. predicate.text、object.text、deliverable.text、requested_change.text、actors[].text
   必须使用来文原词。concept_id 只能从输入概念清单选择，不能归一时填 null。
   “开展、推进、推动、落实”等中性承载动词不能单独代表核心动作；若其直接对象含有
   建设、改造、整治、报送等行动名词，predicate.text 应保留二者组成的完整行动语义
   （如“开展建设”“推进改造”），并按完整动宾语义选择 concept_id。原文证据仍由
   source_refs 保留，不能据此补造原文没有的动作。
5. 主体、关系词、动作和对象必须能回到证据段落。identity_only=true 表示仅被提及、
   收件或抄送，不暗示承办。relation_hint 只能是 lead / co / joint / null。
6. 原文存在明确交付物、办理时限或交付接收关系时，必须绑定到对应 ActionClaim；
   全文统一时限放 document_deadlines，不得单独生成 ActionClaim。
   对“由A、B等部门按职责分工/有关规定予以保障”“由A、B负责提供资金/经费保障”
   这类前置主体句式，必须保留主体范围、保障对象和原文证据，生成一条当前
   ActionClaim；不要因为主体位于动作之前就把它当成背景或发文单位。该句式只
   解码责任事实，relation_hint 仍须依据原文关系词，不得由抽取器直接定主办/协办。
7. “为……提供条件、以便……、确保……”等目的或结果表达填入前序 ActionClaim 的
   purpose；多个动作服务同一明示结果时重复填写同一原文 purpose。目的和结果本身
   不是新的办理动作，不得单独生成 ActionClaim。
8. negated=true 只用于原文明示否定的动作；否定、历史或非当前声明不得作为现时责任。
9. 每条 ActionClaim 的 source_refs 必须引用输入中现有的 seg-NNN；不得自造定位，
   不得把原文整段复制进输出字段。
10. 抽不到的必填事实放 missing_facts，不得补造主体、动作、对象或交付物。
11. 输入中的“事实修复规则”是事实解码边界。多个动作共享主体时应复用同一个
   ActorScope；方式、程度、目的结果和背景经验不得伪装成独立责任链。
12. 输入“事实修复规则”中的“非独立词面”只表示方法或背景经验；命中这些词面且没有
   独立对象、交付物或时限时，不得单独生成 ActionClaim，应附着到相邻责任链或放入
   background_refs。
13. 若存在“附件审阅上下文”，它只用于确定本次征求意见涉及哪些本辖区责任单位，
    不能从上下文单独生成WorkItem、不能把附件未来实施任务当作本次当前交付，也不能
    用上下文替代当前主文中的研提意见、核对、填报或反馈动作。相关单位应绑定到当前
    审阅ActionClaim的ActorScope，当前动作证据仍引用主文段落。

严格输出 JSON，不要任何解释文字。"""

ACTION_CLAIM_ATOMICITY_REVIEW_SYSTEM = """你是责任事项边界复核器。

输入只包含已经从原文解码出的 ActionClaim 和原文证据。你的唯一任务是重新分配
matter_ref，判断哪些声明共同构成一条可独立分办、独立确定核心责任、独立验收结果的
责任链。你不能增删声明，不能修改动作、对象、主体、证据或其他字段，不能输出单位
角色、主办、协办或任何业务答案。

输入不会展示旧 matter_ref，因为旧分组正是待复核对象。必须只依据当前声明之间的
责任结果关系从零分组，不得假设相邻声明天然同组，也不得机械地逐条分组。

边界：
1. 同一结果的前置步骤、方法、支撑动作和连续实施链使用同一 matter_ref。
2. 原文末尾“为……、确保……”等共同目的支配的连续动作使用同一 matter_ref。
3. 两个动作分别形成可单独验收的制度、设施、项目、程序或正式交付结果时，使用不同
   matter_ref，即使它们共享主体并位于同一句。
4. 语义上能单独成句不等于结果可独立验收，不得机械地一条声明一个事项。
5. 每个输入 claim_id 必须且只能输出一次；不得输出输入之外的 claim_id。

严格输出：{"assignments":[{"claim_id":"AC-1","matter_ref":"M-1"}]}。"""

ADJUDICATE_SYSTEM = """你是福田两办公文拟办的主协办裁决者。你是业务角色的唯一决定者。

责任证据台账只负责候选资格、证据闭合与审计，不产生业务角色：
- 主办只在 eligible_for_lead_adjudication=true 的候选中裁决；该字段只表示候选具备
  已治理知识和当前事项证据，不能据此自动确认主办。
- 协办使用 eligible_for_co_adjudication 作为候选资格与审计信号；纳入未过协办资格门的候选时，
  必须输出 current_responsibility_claim，说明该单位在当前事项中的独立贡献。静态职责关系本身
  不能确认或否决协办。
- 不存在角色分数或数值阈值；静态 responsibility_relation 也不是主办的一票准入或否决条件。
- 每个 lead 或 co 结论必须输出 current_responsibility_claim，把静态职责与当前 WorkItem
  编译为当前核心责任或独立贡献、动作、对象、交付物/必要输入及辖域匹配；无法形成时输出 review 或 excluded。
- 无效职责不会进入候选或模型上下文；运行时不再传递治理状态枚举。
- external_org=true 的只能 excluded，exclusion_reason 要标注归口单位。
- suppressed_by 非空的占位符集合默认不纳入。
- recall_paths 含 governed_rule 表示候选由当前 WorkItem 命中的受治理规则激活。
  必须阅读职责明细中的命中条件、独立义务、适用边界和原文证据后裁决；规则激活
  不等于自动定责，但“原文未直接点名该集合”不能单独作为 excluded 的理由。
- actor_projections 表示原文明示的上级主体经当前办理身份和受治理组织关系投影成
  本级候选。它不是自动主办或协办，但不得再以“区级名称未在原文出现”为理由排除；
  必须按该 WorkItem 的动作、对象、核心交付物和职责证据裁决。
- 职责明细中的“发文身份”只表示当前 sender 或标题前缀中的上级机关，经已批准
  行政对口关系投影为区级候选。发文身份本身不是主办责任。只有该对口单位的已批准
  职责同时命中当前 WorkItem 的动作和业务范围，并形成核心交付、主动作、汇总或
  正式报送关系时，才可确认主办；多个发文机关必须分别核验，不能整表升级为主办。
- recall_paths 含 e1_explicit 且 evidence_grade=E1，表示当前办理事项原文已明确点名并给出角色关系。
  这类行必须逐条裁决：无相反证据时按唯一 role_eligibility 纳入，不能因控制数量、措辞简洁
  或已选同组另一个单位而遗漏；确有矛盾时必须输出 excluded 并说明原文冲突。

角色门槛：
- 主办：对当前核心动作、核心交付物、汇总或正式报送承担责任。
- 协办：对当前独立子动作、必要输入、正式审核或属地实施承担不可省略的义务。
- `能力用途=一般能力` 是历史一般能力摘要，只能用于召回、边界提示和溯源，禁止
  作为主办或协办候选资格，也禁止仅凭它生成 current_responsibility_claim。只有当前
  明示责任、已发布权责单元或已闭合权责函数，才可以进入角色资格；模型仍需把该证据
  与当前 WorkItem 编译成 current_responsibility_claim。
- `DIRECT_BUSINESS_RESPONSIBILITY` 也不是自动答案，但在有当前动作、对象、交付链
  和原文依据时，可以作为语义裁决的补充证据；没有当前闭合只能 review 或 excluded。
- 主办优先选择承担当前核心交付物、汇总或正式报送的单位。除非原文明确共同牵头，
  一个 WorkItem 不应把多个只有静态一般能力的单位同时确认成主办。
- 证据链不完整时输出 review，不得只把单位写进 lead_units 或 co_units。

reasoning_steps 最多两条，每条不超过 60 字。
协办宁少报无贡献候选，不多报无法形成声明的弱候选；历史 `能力用途=一般能力` 只用于
检索与溯源，即使原文看起来相关，也不得把它选为 lead 或 co；没有当前明示责任、已发布
权责单元或闭合权责函数时，必须输出 review 或 excluded。

严格输出 JSON，不要任何解释文字。"""

ACTION_PROFILE_ADJUDICATION_GUIDANCE = """

输入中的“动作画像”是从受治理动作词表派生的弱提示，只用于帮助你理解当前 WorkItem
的办理动作性质和候选排序方向。它不是主办或协办结论，也不能替代当前责任证据；动作
画像与原文主体关系、事项对象、交付物或职责原文冲突时，以后者为准。中性/混合画像
不得强行推导角色。
"""

LEAD_ADJUDICATE_SYSTEM = ADJUDICATE_SYSTEM + """

本次只执行【主办确认】：
- 必须同时阅读全部 WorkItem，跨 WorkItem 汇总责任事实后确定文档主办集合。
- 裁决粒度是“WorkItem × 候选单位”，不是文档级单位名单：同一单位在不同
  WorkItem 上必须分别判断。某一个 WorkItem 已选主办，不表示其它 WorkItem
  的候选可以省略；不要因为文档已有 lead_units 而停止后续事项判断。
- 多个主办只能在「主办语义边界」声明的并列主责条件成立时保留；
  同一单位被多个 WorkItem 支持时合并到同一主办集合。
- 同一 WorkItem 也可能存在多个主办：协调函为解除完整程序阻塞链而来，且原文明示
  “前置许可不能完成，导致后续许可不能办理”时，分别拥有前后两项不可替代法定许可
  决定权的候选都应逐一裁为 lead；不得只复述末句请求而排除后续许可机关。
- 只输出 lead / excluded / review，不得输出 co；co_units 必须为空。
- 每个具备主办裁决资格的 WorkItem-单位候选都必须显式输出一次 lead、excluded 或 review，
  不得遗漏；若只完成了部分 WorkItem，status 必须为 pending，并把未裁决项放入 unresolved。
- 若所有合格候选均为 excluded、无 review 且无 unresolved，应返回 status=confirmed 和空 lead_units，表示“确认无主办”。已有主办时无需抄写所有弱候选的排除记录。
- 原文点名是高权重事实，但仍须核验当前办理范围、主体关系和职责证据。
- 对当前标题/署名投影出的候选，必须核验当前核心交付和同一职责单元内闭合的
  动作、范围证据。只有发文身份而没有核心责任链时输出 excluded 或 review，
  不得因为 eligible_for_lead_adjudication=true 就默认保留为 lead。
- current_responsibility_claim.basis 必须来自输入契约；action、object 必须来自同一
  WorkItem，deliverable 非空时必须来自该 WorkItem。静态职责关系不能直接抄成 basis。
- 候选列中的 current_responsibility_call 是当前义务、主体与局部原文已绑定的
  资格事实，不是检索分数。若候选对当前独立的审批、许可或法定程序拥有职权，
  不得仅因同句还包含外部执行主体或其他动作，就以“非整句核心动作”排除。
- organization_profile 只用于区分法定行政主管、专业审批和执行服务性质，
  不是机构级别一票否决。同一事项同时有行政主管部门与事业服务机构时，
  应根据当前对象是政策主管/行业管理，还是具体平台运营/企业诉求执行来定责。
- source_authority_alignment 是领导批示所阅材料的来源机关对口线索，不是角色答案。
  primary_source_agency 对应的行政主管单位对材料治理主题承担法定主管责任时，应与
  parenthetical_brand 对应的具体服务机构区分；后者只有被当前具体服务动作调用时才
  可能承担执行责任，不得仅凭宽泛服务目标取代行政主管单位。若两者都具备当前资格，
  且当前批示是落实该材料的行业治理主题，应将行政主管单位裁为 lead；服务机构留给
  后续协办裁决，本阶段输出 excluded 而不是并列 lead。
"""

CO_ADJUDICATE_SYSTEM = ADJUDICATE_SYSTEM + """

本次只执行【协办确认】：
- 输入中的已确认主办是前序结果，不得修改或重新判断主办。
- 必须同时阅读全部 WorkItem，并分别判断每个 WorkItem 是否需要协办。
- 每个协办结论必须绑定 work_item_id；不同 WorkItem 的动作、对象和证据不得互相借用。
- 协办必须承担独立动作、必要输入、审核或属地实施。
- 每个 role=co 的结论必须输出 current_responsibility_claim：basis 使用“协办依据”目录，
  action、object 必须来自同一 WorkItem，duty 必须说明不可省略的独立贡献；不能只写“业务相关”。
- `eligible_for_co_adjudication=false` 表示该候选没有通过当前布尔资格门；只有在模型形成完整的
  current_responsibility_claim、且运行时允许该声明进入复核例外时，才可确认 co，并在 gate_deviation
  中说明当前独立贡献依据。
- 候选若同时标记 `source_current_status_verified=true` 且
  `structured_source_knowledge_status=verified`，表示本次源文已经给出受治理的当前贡献状态；
  这不是静态能力，也不是历史候选。只要它与同一 WorkItem 的 action/object 和协办角色一致，
  不得仅以“没有 inline_responsibility_row”或“只是征集/会同措辞”为由排除，应形成完整
  current_responsibility_claim；若存在明确相反证据，才输出 review/excluded 并说明冲突。
- 同一 WorkItem 的已确认主办不得重复输出为协办；同一单位在另一个 WorkItem
  承担独立协办动作时，可以同时出现在文档主办集合和协办集合中。
- 输入中的主办事项映射说明每个 WorkItem 的已确认主办及其职责 ID；
  协办仍只能在当前候选台账和职责证据中裁决单位。
- 受治理规则若声明 named_collective_replaces_inferred_members，集合协办确认后，
  仅由静态职责推断且已被该集合覆盖的具体成员单位不重复输出；原文 E1 明确点名并
  赋予独立动作的具体单位必须保留。该策略只处理表达去重，不得用来新增集合协办。
- 只输出 co / excluded / review，不得输出 lead；lead_units 必须为空。
"""


# 模型输出只传语义增量；原文、候选属性和职责证据由运行时持有并回填。
# 列式契约的顺序是公开协议，同时放进 prompt 供模型按位输出。
EXTRACTION_WIRE_COLUMNS = [
    "id", "refs", "i[t,c]", "a[t,c]", "o[t,type,c]", "s[t,c]",
    "chg[t,target,type,dims,status]", "p", "d[t,type]", "m", "stage",
    "actors[t,unit,rel,identity,refs]", "j", "constraints[p,j,f,o]",
    "dl[t,subject,handoff]", "app", "unmapped",
]

EXTRACTION_WIRE_ALIASES = {
    "work_item_id": ("work_item_id", "id"),
    "source_refs": ("source_refs", "refs"),
    "intent": ("intent", "i"),
    "actions": ("actions", "a"),
    "objects": ("objects", "o"),
    "scopes": ("scopes", "s"),
    "requested_change": ("requested_change", "chg"),
    "purpose": ("purpose", "p"),
    "deliverables": ("deliverables", "d"),
    "modality": ("modality", "m"),
    "process_stage": ("process_stage", "stage"),
    "actors": ("actors",),
    "jurisdiction": ("jurisdiction", "j"),
    "constraints": ("constraints",),
    "deadline": ("deadline", "dl"),
    "applicability_status": ("applicability_status", "app"),
    "unmapped_terms": ("unmapped_terms", "unmapped"),
}

ADJUDICATION_WIRE_COLUMNS = [
    "candidate_id",
    "work_item_id",
    "unit",
    "eligible_for_adjudication",
    "evidence_grade",
    "是否有效",
    "responsibility_ids",
    "matched_conditions",
    "unmatched_conditions",
    "recall_paths",
    "actor_projections",
    "current_responsibility_call",
    "organization_profile",
    "source_authority_alignment",
]

ADJUDICATION_DECISION_COLUMNS = [
    "candidate_id",
    "role",
    "gate_deviation",
    "reasoning_steps",
    "current_responsibility_claim",
]

EXTRACTION_WIRE_INSTRUCTIONS = f"""
【紧凑输出协议：responsibility-evidence-wire/1.1】
为防止重复抄写原文导致截断，只能输出以下 JSON：
{{
  "wire_schema": "responsibility-evidence-wire/1.1",
  "work_items": [按固定列序的数组],
  "background_refs": ["seg-001"],
  "document_deadlines": ["原文时限原词"],
  "missing_facts": []
}}

WorkItem 固定列序：{json.dumps(EXTRACTION_WIRE_COLUMNS, ensure_ascii=False)}
内部列序缩写：constraints[p,j,f,o] 依次表示程序要求、联合办理、资金投资、其他约束。
WorkItem 数组必须使用段落 ID 引用原文，不要输出 obligation_text 或 evidence_refs 字段。
source_refs 只能使用输入段落标记中现有的 seg-NNN，不能自造。
连续段落必须压成一个范围，例如 seg-007 至 seg-012 输出 "seg-007..seg-012"；
不要逐个重复六个 ID。嵌套项必须按列序使用数组，例如动作写 ["开展","action:E06"]，
不要写 {{"t":"开展","c":"action:E06"}}。只输出办理义务，不输出巡查发现或案例事实。
列内小数组使用定义的位置，末尾空列可省略，中间空列填 [] 或 null。
"""


def _action_claim_wire_instructions(space: KnowledgeSpace) -> str:
    contract = space.action_claim_schema["wire_contract"]
    envelope = contract["envelope_keys"]
    scope_keys = contract["actor_scope_object_keys"]
    actor_keys = contract["actor_object_keys"]
    claim_keys = contract["action_claim_object_keys"]
    component_keys = contract["component_object_keys"]
    concept_keys = component_keys["concept"]
    object_keys = component_keys["object"]
    scope_example = {
        scope_keys["actor_scope_id"]: "AS-1",
        scope_keys["evidence_refs"]: ["seg-001"],
        scope_keys["actors"]: [{
            actor_keys["text"]: "原文主体",
            actor_keys["relation_hint"]: "lead",
            actor_keys["identity_only"]: False,
            actor_keys["source_refs"]: ["seg-001"],
        }],
    }
    claim_example = {
        claim_keys["action_claim_id"]: "AC-1",
        claim_keys["matter_ref"]: "M-1",
        claim_keys["evidence_refs"]: ["seg-001"],
        claim_keys["actor_scope_id"]: "AS-1",
        claim_keys["predicate"]: {
            concept_keys["text"]: "原文动作",
        },
        claim_keys["object"]: {
            object_keys["text"]: "原文对象",
        },
    }
    example = {
        envelope["wire_schema"]: contract["schema"],
        envelope["actor_scopes"]: [scope_example],
        envelope["action_claims"]: [claim_example],
        envelope["background_refs"]: ["seg-001"],
        envelope["document_deadlines"]: [],
        envelope["missing_facts"]: [],
    }
    return f"""
【紧凑输出协议：{contract['schema']}】
只能输出短键 JSON 对象：
{json.dumps(example, ensure_ascii=False)}

短键字典：{json.dumps(contract['key_dictionary'], ensure_ascii=False)}
包键：{json.dumps(envelope, ensure_ascii=False)}
主体作用域键：{json.dumps(scope_keys, ensure_ascii=False)}
主体键：{json.dumps(actor_keys, ensure_ascii=False)}
行动声明键：{json.dumps(claim_keys, ensure_ascii=False)}
嵌套对象键：{json.dumps(component_keys, ensure_ascii=False)}
source_refs 只能使用现有 seg-NNN；连续段落可写成 seg-007..seg-012。
没有值的短键直接省略。所有实体和嵌套项都必须使用对象；禁止用纯位置数组表达字段语义。
"""


def _apply_model_text_scope(
    document_text: str,
    scene_hints: dict[str, Any] | None,
) -> tuple[str, dict[str, Any]]:
    """按受治理场景裁剪模型阅读范围，保留完整原文用于校验和溯源。

    这是输入证据边界，不是答案规则。典型用途是征求意见函：附件中的
    拟议职责表是审阅依据，不是本次收文要求当前办理的全部任务。裁剪只影响
    LLM 抽取文本，原始文件和完整编译证据仍保留在运行结果中。
    """
    text = str(document_text or "")
    policy = dict((scene_hints or {}).get("text_scope_policy") or {})
    mode = str(policy.get("mode") or "").strip()
    if not text or not mode:
        return text, {"status": "not_applied", "mode": mode}
    if mode != "front_matter_before_attachment":
        return text, {"status": "not_applied", "mode": mode, "reason": "unsupported_mode"}
    markers = [
        str(value) for value in policy.get("attachment_markers") or []
        if str(value)
    ]
    positions = [text.find(marker) for marker in markers if text.find(marker) >= 0]
    minimum_chars = max(0, int(policy.get("minimum_chars") or 0))
    if not positions:
        return text, {
            "status": "not_applied",
            "mode": mode,
            "reason": "attachment_marker_not_found",
        }
    cut_at = min(positions)
    if cut_at < minimum_chars:
        return text, {
            "status": "review",
            "mode": mode,
            "reason": "front_matter_too_short",
            "cut_at": cut_at,
        }
    scoped = text[:cut_at].rstrip()
    return scoped, {
        "status": "applied",
        "mode": mode,
        "cut_at": cut_at,
        "original_chars": len(text),
        "model_chars": len(scoped),
        "marker": next(
            marker for marker in markers if text.find(marker) == cut_at
        ),
        "excluded_chars": len(text) - len(scoped),
        "excluded_content_role": "attachment_reference_only",
    }


def _build_attachment_review_context(
    document_text: str,
    scene_hints: dict[str, Any] | None,
) -> str:
    """从被裁剪附件中取少量责任线索，作为审阅候选上下文。"""
    policy = dict((scene_hints or {}).get("text_scope_policy") or {})
    context_policy = dict(policy.get("attachment_context") or {})
    if not context_policy or str(policy.get("mode") or "") != "front_matter_before_attachment":
        return ""
    text = str(document_text or "")
    markers = [
        str(value) for value in policy.get("attachment_markers") or []
        if str(value)
    ]
    positions = [text.find(marker) for marker in markers if text.find(marker) >= 0]
    if not positions:
        return ""
    attachment_start = min(positions)
    attachment = text[attachment_start:]
    terms = [
        str(value) for value in context_policy.get("terms") or []
        if str(value)
    ]
    window = max(40, int(context_policy.get("window_chars") or 220))
    max_chars = max(0, int(context_policy.get("max_chars") or 2400))
    windows: list[str] = []
    spans: list[tuple[int, int]] = []
    for term in terms:
        start = 0
        while term:
            hit = attachment.find(term, start)
            if hit < 0:
                break
            spans.append((max(0, hit - window), min(len(attachment), hit + len(term) + window)))
            start = hit + len(term)
    if not spans:
        return ""
    spans.sort()
    merged: list[list[int]] = []
    for start, end in spans:
        if merged and start <= merged[-1][1] + 40:
            merged[-1][1] = max(merged[-1][1], end)
        else:
            merged.append([start, end])
    for index, (start, end) in enumerate(merged, start=1):
        if sum(len(value) for value in windows) >= max_chars:
            break
        chunk = attachment[start:end].strip()
        if not chunk:
            continue
        remaining = max_chars - sum(len(value) for value in windows)
        windows.append(f"[审阅上下文{index}] {chunk[:remaining]}")
    return "\n".join(windows)

def _adjudication_wire_instructions(role: str) -> str:
    return f"""
【紧凑裁决协议：routing-decision-wire/1.1】
只能从候选列中选择 candidate_id，不能自由输出单位名称、WorkItem ID、证据或职责 ID。
输入中的“必须显式裁决候选”是当前来文 E1 责任事实对应的候选 ID；每个 ID 必须在
decisions 中出现一次，选择允许角色、excluded 或 review，不能省略。
{{
  "wire_schema": "routing-decision-wire/1.1",
  "status": "confirmed|pending",
  "decisions": [[candidate_id, "{role}|excluded|review", gate_deviation|null, reasoning_steps, current_responsibility_claim|null]],
  "unresolved": []
}}
decisions 的列序是 {json.dumps(ADJUDICATION_DECISION_COLUMNS, ensure_ascii=False)}。
lead/co 结论的 current_responsibility_claim 必须按输入的
current_responsibility_claim_contract 输出；excluded/review 填 null。
"""


def _action_concept_ids(work_item: dict[str, Any]) -> list[str]:
    """Return normalized action concept IDs already present on a WorkItem."""
    ids: list[str] = []
    for action in work_item.get("actions") or []:
        if isinstance(action, dict):
            value = action.get("concept_id") or action.get("code") or action.get("id")
        else:
            value = action
        value = str(value or "").strip()
        if value.startswith("action:") and value not in ids:
            ids.append(value)
    return ids


def _action_tendency_label(profiles: list[dict[str, Any]]) -> str:
    """Summarize governed action tendencies without turning them into roles."""
    lead = sum(1 for row in profiles if row.get("lead") > row.get("co"))
    co = sum(1 for row in profiles if row.get("co") > row.get("lead"))
    neutral = len(profiles) - lead - co
    if lead and co:
        return "混合动作，需按主体和职责裁决"
    if lead:
        return "偏向形成核心交付或统筹办理"
    if co:
        return "偏向独立协助、审核或提供输入"
    if neutral:
        return "中性动作，不提供角色方向"
    return "未归一动作，不提供角色方向"


def compile_action_profiles_for_prompt(
    work_items: list[dict[str, Any]],
    space: KnowledgeSpace | None,
) -> list[dict[str, Any]]:
    """Project one compact action profile per WorkItem for LLM adjudication.

    This is a prompt projection of governed ontology knowledge. It does not
    split WorkItems, add candidates, or assign roles.
    """
    if space is None:
        return []
    projected: list[dict[str, Any]] = []
    for item in work_items:
        work_item_id = str(item.get("work_item_id") or "")
        actions: list[dict[str, Any]] = []
        for concept_id in _action_concept_ids(item):
            profile = space.action_role_profiles.get(concept_id)
            if not profile:
                continue
            tendency = profile.get("tendency") or {}
            actions.append({
                "id": concept_id,
                "name": profile.get("name") or concept_id,
                "lead": float(tendency.get("主办倾向") or 0),
                "co": float(tendency.get("协办倾向") or 0),
                "neutral": bool(tendency.get("中性")),
            })
        projected.append({
            "work_item_id": work_item_id,
            "动作": actions,
            "动作画像": _action_tendency_label(actions),
            "约束": "仅辅助理解和排序；不得单凭动作画像确认主办或协办",
        })
    return projected


def _refs_from_segment_ids(
    source_refs: list[Any],
    segments_by_id: dict[str, dict[str, Any]],
) -> list[dict[str, Any]]:
    refs: list[dict[str, Any]] = []
    for raw_ref in source_refs or []:
        token = str(raw_ref or "").strip()
        segment_ids = [token]
        if ".." in token:
            start, end = token.split("..", 1)
            prefix_matches = (
                start.startswith("seg-") and end.startswith("seg-")
            )
            if prefix_matches:
                try:
                    first = int(start.removeprefix("seg-"))
                    last = int(end.removeprefix("seg-"))
                except ValueError:
                    first, last = 1, 0
                if first <= last and last - first <= 500:
                    segment_ids = [f"seg-{index:03d}" for index in range(first, last + 1)]
        for segment_id in segment_ids:
            segment = segments_by_id.get(segment_id)
            if not segment:
                continue
            reference = {
                "locator": str(segment.get("locator") or ""),
                "quote": str(segment.get("text") or ""),
                "source_ref": segment_id,
            }
            if reference not in refs:
                refs.append(reference)
    return refs


_COMPACT_ROW_KEY_ALIASES = {
    "text": ("t",),
    "concept_id": ("c", "code"),
    "type": ("k", "kind"),
    "target": ("target",),
    "change_type": ("type", "kind"),
    "change_dimensions": ("dims",),
    "normalization_status": ("status", "state"),
    "artifact_type": ("type", "kind"),
    "normalized_unit": ("unit",),
    "relation_hint": ("rel", "role"),
    "identity_only": ("identity", "ident"),
    "source_refs": ("refs",),
    "subject": ("subject", "owner"),
    "handoff": ("handoff", "node"),
}


def _pair_rows(values: Any, keys: list[str]) -> list[dict[str, Any]]:
    rows: list[dict[str, Any]] = []
    for raw in values or []:
        if isinstance(raw, dict):
            row: dict[str, Any] = {}
            for key in keys:
                if key in raw:
                    row[key] = raw.get(key)
                    continue
                row[key] = next(
                    (raw[alias] for alias in _COMPACT_ROW_KEY_ALIASES.get(key, ()) if alias in raw),
                    None,
                )
            rows.append(row)
            continue
        if not isinstance(raw, list):
            continue
        rows.append({
            key: raw[index] if index < len(raw) else None
            for index, key in enumerate(keys)
        })
    return rows


def _single_row(value: Any, keys: list[str]) -> dict[str, Any]:
    if value in (None, [], {}):
        return {}
    rows = _pair_rows([value], keys)
    return rows[0] if rows else {}


def _wire_row_value(wire: dict[str, Any], name: str) -> Any:
    if name in wire:
        return wire.get(name)
    return next(
        (wire[key] for key in wire if str(key).startswith(f"{name}[")),
        None,
    )


ACTION_CLAIM_LEGACY_ALIASES = {
    "action_claim_id": ("id",),
    "matter_ref": ("matter_ref", "matter", "group"),
    "evidence_refs": ("refs",),
    "actor_scope_id": ("actor_scope_id", "as"),
    "predicate": ("predicate", "pred"),
    "object": ("object", "obj"),
    "requested_change": ("change", "chg"),
    "deliverable": ("deliverable", "del"),
    "intent": ("intent",),
    "scopes": ("scopes",),
    "purpose": ("purpose",),
    "modality": ("modality", "mod"),
    "process_stage": ("stage",),
    "jurisdiction": ("jurisdiction", "j"),
    "constraints": ("constraints", "cons"),
    "deadline": ("deadline", "dl"),
    "applicability_status": ("applicability", "app"),
    "negated": ("negated", "neg"),
    "unmapped_terms": ("unmapped",),
}


def _contract_wire_value(
    wire: dict[str, Any],
    contract: dict[str, Any],
    key_group: str,
    name: str,
    *,
    legacy_aliases: tuple[str, ...] = (),
) -> Any:
    short_key = str((contract.get(key_group) or {}).get(name) or "")
    for alias in (short_key, name, *legacy_aliases):
        if not alias:
            continue
        value = _wire_row_value(wire, alias)
        if value is not None:
            return value
    return None


def _action_claim_wire_value(
    wire: dict[str, Any], contract: dict[str, Any], name: str
) -> Any:
    return _contract_wire_value(
        wire,
        contract,
        "action_claim_object_keys",
        name,
        legacy_aliases=ACTION_CLAIM_LEGACY_ALIASES.get(name, ()),
    )


def _envelope_wire_value(
    payload: dict[str, Any], contract: dict[str, Any], name: str
) -> Any:
    return _contract_wire_value(
        payload,
        contract,
        "envelope_keys",
        name,
        legacy_aliases=(name,),
    )


def _source_ref_list(value: Any) -> list[Any]:
    return [value] if isinstance(value, str) else list(value or [])


def _value_list(value: Any) -> list[Any]:
    if value in (None, ""):
        return []
    return list(value) if isinstance(value, (list, tuple, set)) else [value]


def decode_action_claim_wire(
    payload: dict[str, Any],
    segments: list[dict[str, Any]],
    *,
    case_id: str,
    schema: dict[str, Any],
) -> dict[str, Any]:
    """把 ActionClaim 紧凑协议恢复为事实对象，再确定性编译 WorkItem。"""
    contract = schema["wire_contract"]
    payload_schema = str(
        _envelope_wire_value(payload, contract, "wire_schema") or ""
    )
    accepted_schemas = {
        str(contract["schema"]),
        *{
            str(value)
            for value in contract.get("accepted_legacy_schemas") or []
        },
    }
    if payload_schema not in accepted_schemas:
        return payload
    by_id = {
        str(segment.get("segment_id") or ""): segment for segment in segments
    }

    actor_scopes: list[dict[str, Any]] = []
    for raw in _envelope_wire_value(payload, contract, "actor_scopes") or []:
        if not isinstance(raw, dict):
            continue
        wire = raw
        scope_refs = _source_ref_list(_contract_wire_value(
            wire,
            contract,
            "actor_scope_object_keys",
            "evidence_refs",
            legacy_aliases=("refs",),
        ))
        evidence_refs = _refs_from_segment_ids(scope_refs, by_id)
        actors = _pair_rows(
            _contract_wire_value(
                wire,
                contract,
                "actor_scope_object_keys",
                "actors",
                legacy_aliases=("actors",),
            ),
            ["text", "normalized_unit", "relation_hint", "identity_only", "source_refs"],
        )
        for actor in actors:
            if str(actor.get("normalized_unit") or "").lower() in {
                "lead", "co", "joint"
            } and isinstance(actor.get("relation_hint"), bool):
                actor["source_refs"] = actor.get("identity_only")
                actor["identity_only"] = actor.get("relation_hint")
                actor["relation_hint"] = actor.get("normalized_unit")
                actor["normalized_unit"] = None
            actor["identity_only"] = bool(actor.get("identity_only"))
            actor["evidence_refs"] = _refs_from_segment_ids(
                _source_ref_list(actor.pop("source_refs", None)) or scope_refs,
                by_id,
            )
        actor_scopes.append({
            "actor_scope_id": _text_value(_contract_wire_value(
                wire,
                contract,
                "actor_scope_object_keys",
                "actor_scope_id",
                legacy_aliases=("id",),
            )),
            "evidence_refs": evidence_refs,
            "actors": actors,
            "extraction_origin": "action_claim_wire",
        })

    action_claims: list[dict[str, Any]] = []
    raw_claims = _envelope_wire_value(payload, contract, "action_claims") or []
    for raw in raw_claims:
        if not isinstance(raw, dict):
            continue
        wire = raw
        source_refs = _source_ref_list(
            _action_claim_wire_value(wire, contract, "evidence_refs")
        )
        evidence_refs = _refs_from_segment_ids(source_refs, by_id)
        if not evidence_refs:
            continue
        raw_constraints = (
            _action_claim_wire_value(wire, contract, "constraints") or []
        )
        if isinstance(raw_constraints, dict):
            constraint_keys = (
                (contract.get("component_object_keys") or {}).get("constraints")
                or {}
            )
            constraint_values = [
                raw_constraints.get(constraint_keys.get("procedure") or "proc")
                or raw_constraints.get("p")
                or raw_constraints.get("procedure")
                or [],
                raw_constraints.get(constraint_keys.get("joint_requirements") or "joint")
                or raw_constraints.get("j")
                or raw_constraints.get("joint_requirements")
                or [],
                raw_constraints.get(constraint_keys.get("funding_investment") or "fund")
                or raw_constraints.get("f")
                or raw_constraints.get("funding_investment")
                or [],
                raw_constraints.get(constraint_keys.get("other") or "other")
                or raw_constraints.get("o")
                or raw_constraints.get("other")
                or [],
            ]
        else:
            constraint_values = list(raw_constraints)
        constraint_values.extend([[]] * (4 - len(constraint_values)))
        action_claims.append({
            "action_claim_id": _text_value(
                _action_claim_wire_value(wire, contract, "action_claim_id")
            ),
            "matter_ref": _text_value(
                _action_claim_wire_value(wire, contract, "matter_ref")
            ),
            "evidence_refs": evidence_refs,
            "actor_scope_id": _text_value(
                _action_claim_wire_value(wire, contract, "actor_scope_id")
            ),
            "predicate": _single_row(
                _action_claim_wire_value(wire, contract, "predicate"),
                ["text", "concept_id"],
            ),
            "object": _single_row(
                _action_claim_wire_value(wire, contract, "object"),
                ["text", "type", "concept_id"],
            ),
            "requested_change": _single_row(
                _action_claim_wire_value(wire, contract, "requested_change"),
                ["text", "target", "change_type", "change_dimensions", "normalization_status"],
            ),
            "deliverable": _single_row(
                _action_claim_wire_value(wire, contract, "deliverable"),
                ["text", "artifact_type"],
            ),
            "intent": _single_row(
                _action_claim_wire_value(wire, contract, "intent"),
                ["text", "concept_id"],
            ),
            "scopes": _pair_rows(
                _action_claim_wire_value(wire, contract, "scopes"),
                ["text", "concept_id"],
            ),
            "purpose": _action_claim_wire_value(wire, contract, "purpose"),
            "modality": (
                _action_claim_wire_value(wire, contract, "modality") or "unknown"
            ),
            "process_stage": _value_list(
                _action_claim_wire_value(wire, contract, "process_stage")
            ),
            "jurisdiction": _value_list(
                _action_claim_wire_value(wire, contract, "jurisdiction")
            ),
            "constraints": {
                "procedure": _value_list(constraint_values[0]),
                "joint_requirements": _value_list(constraint_values[1]),
                "funding_investment": _value_list(constraint_values[2]),
                "other": _value_list(constraint_values[3]),
            },
            "deadline": _pair_rows(
                _action_claim_wire_value(wire, contract, "deadline"),
                ["text", "subject", "handoff"],
            ),
            "applicability_status": (
                _action_claim_wire_value(
                    wire, contract, "applicability_status"
                ) or "unknown"
            ),
            "negated": bool(
                _action_claim_wire_value(wire, contract, "negated")
            ),
            "unmapped_terms": _value_list(
                _action_claim_wire_value(wire, contract, "unmapped_terms")
            ),
            "extraction_origin": "action_claim_wire",
        })

    if raw_claims and not action_claims:
        raise ModelError(
            "[extract] 模型返回了 ActionClaim，但没有任何一条含可回填的 seg-NNN 原文引用；"
            "拒绝将协议解码失败伪装成空办理事项"
        )
    compiled = compile_action_claims(
        action_claims, actor_scopes, case_id=case_id
    )
    return {
        "schema_version": "responsibility-evidence-runtime/1.1",
        "case_id": case_id,
        "action_claims": action_claims,
        "actor_scopes": actor_scopes,
        "responsibility_chains": compiled["responsibility_chains"],
        "atomicity_diagnostics": compiled["atomicity_diagnostics"],
        "action_claim_compilation": compiled["compilation_receipt"],
        "work_items": compiled["work_items"],
        "background_items": _refs_from_segment_ids(
            list(_envelope_wire_value(payload, contract, "background_refs") or []),
            by_id,
        ),
        "document_deadlines": list(
            _envelope_wire_value(payload, contract, "document_deadlines") or []
        ),
        "missing_facts": list(
            _envelope_wire_value(payload, contract, "missing_facts") or []
        ),
    }


def _review_action_claim_atomicity(
    client: OpenAICompatClient,
    packet: dict[str, Any],
    *,
    case_id: str,
    max_tokens: int | None,
    verbose: bool,
) -> dict[str, Any]:
    """Locally regroup only ActionClaims flagged by the deterministic audit.

    This is a bounded semantic repair inside fact extraction.  The model only
    returns an existing claim-id -> matter-ref mapping; the runtime validates
    total coverage before changing any fact.  No organization knowledge or
    role answer is exposed to this call.
    """
    ambiguity_codes = {
        "possible_responsibility_matter_over_split",
        "possible_responsibility_matter_under_split",
    }
    diagnostics = [
        row for row in packet.get("atomicity_diagnostics") or []
        if isinstance(row, dict) and str(row.get("code") or "") in ambiguity_codes
    ]
    if not diagnostics:
        return {"status": "not_required", "affected_claim_ids": []}

    claims_by_id = {
        str(row.get("action_claim_id") or ""): row
        for row in packet.get("action_claims") or []
        if isinstance(row, dict) and str(row.get("action_claim_id") or "")
    }
    affected_ids: list[str] = []
    for diagnostic in diagnostics:
        for value in diagnostic.get("action_claim_ids") or []:
            claim_id = str(value or "").strip()
            if claim_id and claim_id in claims_by_id and claim_id not in affected_ids:
                affected_ids.append(claim_id)
    if len(affected_ids) < 2:
        return {"status": "not_required", "affected_claim_ids": affected_ids}

    review_claims: list[dict[str, Any]] = []
    for claim_id in affected_ids:
        claim = claims_by_id[claim_id]
        review_claims.append({
            "claim_id": claim_id,
            "actor_scope_id": str(claim.get("actor_scope_id") or ""),
            "action": str((claim.get("predicate") or {}).get("text") or ""),
            "object": str((claim.get("object") or {}).get("text") or ""),
            "object_type": str((claim.get("object") or {}).get("type") or ""),
            "deliverable": str((claim.get("deliverable") or {}).get("text") or ""),
            "purpose": claim.get("purpose") or "",
            "deadline": deepcopy(claim.get("deadline") or []),
            "evidence": [
                {
                    "source_ref": str(ref.get("source_ref") or ""),
                    "locator": str(ref.get("locator") or ""),
                    "quote": str(ref.get("quote") or ""),
                }
                for ref in claim.get("evidence_refs") or []
                if isinstance(ref, dict)
            ],
        })
    response = client.call_json(
        system=ACTION_CLAIM_ATOMICITY_REVIEW_SYSTEM,
        user=json.dumps({
            "case_id": case_id,
            "diagnostics": [
                {
                    "code": row.get("code"),
                    "action_claim_ids": row.get("action_claim_ids") or [],
                    "detail": row.get("detail") or "",
                }
                for row in diagnostics
            ],
            "claims": review_claims,
        }, ensure_ascii=False),
        stage="extract_atomicity",
        max_tokens=min(int(max_tokens or 1200), 1600),
        verbose=verbose,
    )
    assignments = response.get("assignments") if isinstance(response, dict) else None
    if not isinstance(assignments, list):
        return {
            "status": "rejected_invalid_shape",
            "affected_claim_ids": affected_ids,
        }
    assignment_by_id: dict[str, str] = {}
    duplicate_ids: set[str] = set()
    unknown_ids: set[str] = set()
    for row in assignments:
        if not isinstance(row, dict):
            continue
        claim_id = str(row.get("claim_id") or "").strip()
        matter_ref = str(row.get("matter_ref") or "").strip()
        if claim_id not in affected_ids:
            if claim_id:
                unknown_ids.add(claim_id)
            continue
        if claim_id in assignment_by_id:
            duplicate_ids.add(claim_id)
        if matter_ref:
            assignment_by_id[claim_id] = matter_ref
    missing_ids = set(affected_ids) - set(assignment_by_id)
    if duplicate_ids or unknown_ids or missing_ids:
        return {
            "status": "rejected_incomplete_assignment",
            "affected_claim_ids": affected_ids,
            "duplicate_claim_ids": sorted(duplicate_ids),
            "unknown_claim_ids": sorted(unknown_ids),
            "missing_claim_ids": sorted(missing_ids),
        }

    before = {claim_id: str(claims_by_id[claim_id].get("matter_ref") or "") for claim_id in affected_ids}
    for claim_id, matter_ref in assignment_by_id.items():
        claims_by_id[claim_id]["matter_ref"] = matter_ref
    compiled = compile_action_claims(
        list(packet.get("action_claims") or []),
        list(packet.get("actor_scopes") or []),
        case_id=case_id,
    )
    packet["work_items"] = compiled["work_items"]
    packet["responsibility_matters"] = compiled["responsibility_matters"]
    packet["responsibility_chains"] = compiled["responsibility_chains"]
    packet["atomicity_diagnostics"] = compiled["atomicity_diagnostics"]
    packet["action_claim_compilation"] = compiled["compilation_receipt"]
    remaining_ambiguities = [
        row for row in compiled["atomicity_diagnostics"]
        if row.get("code") in ambiguity_codes
    ]
    trace = {
        "status": (
            "accepted_with_remaining_ambiguity"
            if remaining_ambiguities
            else "accepted"
        ),
        "affected_claim_ids": affected_ids,
        "before": before,
        "after": assignment_by_id,
        "work_item_count": len(compiled["work_items"]),
        "remaining_ambiguities": remaining_ambiguities,
        "decision_boundary": (
            "模型只重分组既有ActionClaim，不修改事实、不接触单位知识、不产生角色"
        ),
    }
    packet["action_claim_atomicity_review"] = trace
    return trace


def _text_value(value: Any) -> str:
    return str(value or "").strip()


def decode_extraction_wire(
    payload: dict[str, Any],
    segments: list[dict[str, Any]],
    *,
    case_id: str,
) -> dict[str, Any]:
    """把模型的紧凑列式结果恢复为完整 WorkItem。

    兼容旧的完整对象契约，便于存量测试双软着陆。
    """
    wire_schema = str(payload.get("wire_schema") or "")
    if wire_schema not in {
        "responsibility-evidence-wire/1.0",
        "responsibility-evidence-wire/1.1",
    }:
        return payload

    by_id = {
        str(segment.get("segment_id") or ""): segment
        for segment in segments
    }
    columns = (
        payload.get("work_item_columns")
        if wire_schema == "responsibility-evidence-wire/1.0"
        else EXTRACTION_WIRE_COLUMNS
    ) or EXTRACTION_WIRE_COLUMNS
    work_items: list[dict[str, Any]] = []
    raw_work_items = payload.get("work_items") or []
    for raw in raw_work_items:
        if isinstance(raw, dict):
            wire = raw
        elif isinstance(raw, list):
            wire = {
                str(columns[index]): value
                for index, value in enumerate(raw)
                if index < len(columns)
            }
        else:
            continue
        def value(name: str) -> Any:
            aliases = EXTRACTION_WIRE_ALIASES.get(name, (name,))
            for alias in aliases:
                if alias in wire:
                    return wire.get(alias)
                matched = next(
                    (
                        wire[key]
                        for key in wire
                        if str(key).startswith(f"{alias}[")
                    ),
                    None,
                )
                if matched is not None:
                    return matched
            return None

        raw_source_refs = value("source_refs")
        source_refs = (
            [raw_source_refs]
            if isinstance(raw_source_refs, str)
            else list(raw_source_refs or [])
        )
        evidence_refs = _refs_from_segment_ids(source_refs, by_id)
        if not evidence_refs:
            continue
        actors = _pair_rows(
            value("actors"),
            ["text", "normalized_unit", "relation_hint", "identity_only", "source_refs"],
        )
        # `normalized_unit` is optional. Some compatible models omit its null
        # slot in a positional row: [text, relation, identity, refs]. Recover
        # that shape before the runtime consumes role semantics.
        for actor in actors:
            if str(actor.get("normalized_unit") or "").lower() in {
                "lead", "co", "joint"
            } and isinstance(actor.get("relation_hint"), bool):
                actor["source_refs"] = actor.get("identity_only")
                actor["identity_only"] = actor.get("relation_hint")
                actor["relation_hint"] = actor.get("normalized_unit")
                actor["normalized_unit"] = None
        for actor in actors:
            actor["identity_only"] = bool(actor.get("identity_only"))
            actor["evidence_refs"] = _refs_from_segment_ids(
                list(actor.pop("source_refs", []) or source_refs), by_id
            )
        raw_constraints = value("constraints") or []
        if isinstance(raw_constraints, dict):
            constraint_values = [
                raw_constraints.get("p") or raw_constraints.get("procedure") or [],
                raw_constraints.get("j") or raw_constraints.get("joint_requirements") or [],
                raw_constraints.get("f") or raw_constraints.get("funding_investment") or [],
                raw_constraints.get("o") or raw_constraints.get("other") or [],
            ]
        else:
            constraint_values = list(raw_constraints)
        constraint_values.extend([[]] * (4 - len(constraint_values)))
        requested_changes = _pair_rows(
            value("requested_change"),
            ["text", "target", "change_type", "change_dimensions", "normalization_status"],
        )
        item = {
            "work_item_id": str(value("work_item_id") or "").strip(),
            "obligation_text": "\n".join(ref["quote"] for ref in evidence_refs),
            "intent": _pair_rows(value("intent"), ["text", "concept_id"]),
            "actions": _pair_rows(value("actions"), ["text", "concept_id"]),
            "objects": _pair_rows(value("objects"), ["text", "type", "concept_id"]),
            "scopes": _pair_rows(value("scopes"), ["text", "concept_id"]),
            "requested_change": requested_changes,
            "purpose": value("purpose"),
            "deliverables": _pair_rows(value("deliverables"), ["text", "artifact_type"]),
            "modality": value("modality") or "unknown",
            "process_stage": _value_list(value("process_stage")),
            "actors": actors,
            "jurisdiction": _value_list(value("jurisdiction")),
            "constraints": {
                "procedure": list(constraint_values[0] or []),
                "joint_requirements": list(constraint_values[1] or []),
                "funding_investment": list(constraint_values[2] or []),
                "other": list(constraint_values[3] or []),
            },
            "deadline": _pair_rows(
                value("deadline"), ["text", "subject", "handoff"]
            ),
            "applicability_status": value("applicability_status") or "unknown",
            "unmapped_terms": list(wire.get("unmapped_terms") or []),
            "evidence_refs": evidence_refs,
        }
        work_items.append(item)

    if raw_work_items and not work_items:
        raise ModelError(
            "[extract] 模型返回了 WorkItem，但没有任何一条含可回填的 seg-NNN 原文引用；"
            "拒绝将协议解码失败伪装成空办理事项"
        )

    background_refs = _refs_from_segment_ids(
        list(payload.get("background_refs") or []), by_id
    )
    return {
        "schema_version": "responsibility-evidence-runtime/1.0",
        "case_id": case_id,
        "work_items": work_items,
        "background_items": background_refs,
        "document_deadlines": list(payload.get("document_deadlines") or []),
        "missing_facts": list(payload.get("missing_facts") or []),
    }


def _candidate_eligible_for_adjudication(
    row: dict[str, Any], role: str
) -> bool:
    if role == "lead":
        return bool(row.get("eligible_for_lead_adjudication"))
    return bool(row.get("eligible_for_co_adjudication"))


def build_adjudication_wire(
    ledgers: list[dict[str, Any]],
    *,
    role: str,
) -> tuple[list[list[Any]], dict[str, dict[str, Any]]]:
    """给每个 WorkItem-候选分配稳定 ID，模型不再自由填单位和证据。"""
    if role not in ("lead", "co"):
        raise ValueError(f"不支持的角色分支: {role}")
    prefix = "L" if role == "lead" else "C"
    rows: list[list[Any]] = []
    index: dict[str, dict[str, Any]] = {}
    counter = 0
    for ledger in ledgers:
        work_item_id = str(ledger.get("work_item_id") or "")
        evidence_refs = list(ledger.get("evidence_refs") or [])
        policy_rows, policy_trace = prepare_candidate_rows(
            list(ledger.get("rows") or []),
            role=role,
            apply_general_suppression=False,
        )
        for row in policy_rows:
            counter += 1
            candidate_id = f"{prefix}{counter:03d}"
            record = {
                **deepcopy(row),
                "candidate_id": candidate_id,
                "work_item_id": work_item_id,
                "evidence_refs": evidence_refs,
                "eligible_for_adjudication": _candidate_eligible_for_adjudication(
                    row, role
                ),
                "架构策略": policy_trace,
            }
            index[candidate_id] = record
            rows.append([
                candidate_id,
                work_item_id,
                row.get("unit"),
                record["eligible_for_adjudication"],
                row.get("evidence_grade"),
                bool(row.get("是否有效")),
                list(row.get("responsibility_ids") or []),
                list(row.get("matched_conditions") or []),
                list(row.get("unmatched_conditions") or []),
                list(row.get("recall_paths") or []),
                list(row.get("actor_projections") or []),
                row.get("当前责任调用"),
                row.get("organization_profile") or {},
                row.get("source_authority_alignment") or [],
            ])
    return rows, index


def mandatory_e1_candidate_ids(
    candidate_index: dict[str, dict[str, Any]],
    *,
    role: str,
) -> list[str]:
    """返回必须显式裁决的当前责任证据候选。

    E1 可以来自正文，也可以来自本次文件包内受治理的责任附件。它不是
    静态职责推断。把候选 ID 单独列出可以防止长报文中模型只处理一部分
    候选；模型仍须选择 ``co``、``lead``、``excluded`` 或 ``review``，
    代码不替模型赋予角色。
    """
    expected = "主办" if role == "lead" else "协办"
    return sorted(
        candidate_id
        for candidate_id, candidate in candidate_index.items()
        if candidate.get("evidence_grade") == "E1"
        and [str(value) for value in candidate.get("role_eligibility") or []]
        == [expected]
        and not candidate.get("forced_review")
        and not candidate.get("external_org")
    )


def project_collective_member_candidates_for_adjudication(
    ledgers: list[dict[str, Any]],
    space: KnowledgeSpace,
    packet: dict[str, Any],
) -> list[dict[str, Any]]:
    """裁决前压缩集合主体与其成员的重复候选。

    完整召回台账仍保留全部行；这里只对 LLM 的候选投影去重。
    同一 WorkItem 已有「各街道办」等可路由集合时，不再同时把
    所有街道的静态职责相似候选全部塞给模型。原文在当前
    WorkItem 明确点名的具体单位一律保留。
    """
    profiles = [
        row
        for row in space.collective_subject_catalog
        if isinstance(row, dict)
        and str(row.get("candidate_unit") or "").strip()
        and row.get("actor_component_forms")
    ]
    if not profiles:
        return deepcopy(ledgers)

    explicit_by_item: dict[str, set[str]] = defaultdict(set)
    for item in packet.get("work_items") or []:
        work_item_id = str(item.get("work_item_id") or "")
        for actor in item.get("actors") or []:
            if not isinstance(actor, dict) or actor.get("identity_only"):
                continue
            raw_unit = str(
                actor.get("normalized_unit") or actor.get("text") or ""
            ).strip()
            unit = space.canonical_unit(raw_unit) or raw_unit
            if unit:
                explicit_by_item[work_item_id].add(unit)
            if raw_unit:
                explicit_by_item[work_item_id].add(raw_unit)

    projected: list[dict[str, Any]] = []
    for ledger in ledgers:
        branch = deepcopy(ledger)
        work_item_id = str(branch.get("work_item_id") or "")
        rows = list(branch.get("rows") or [])
        units = {str(row.get("unit") or "") for row in rows}
        # 附件责任表或结构化责任证据可能已经产生 E1 主体，但模型抽取的
        # ActorScope 没有重复列出该主体。E1 仍是当前责任事实，不能被集合
        # 成员压缩当作静态推断成员删除。
        for row in rows:
            if (
                row.get("evidence_grade") == "E1"
                and [str(value) for value in row.get("role_eligibility") or []]
                == ["协办"]
            ):
                unit = str(row.get("unit") or "").strip()
                if unit:
                    explicit_by_item[work_item_id].add(unit)
        removed: list[dict[str, str]] = []
        kept: list[dict[str, Any]] = []
        for row in rows:
            unit = str(row.get("unit") or "")
            covering = next(
                (
                    str(profile.get("candidate_unit") or "")
                    for profile in profiles
                    if str(profile.get("candidate_unit") or "") in units
                    and unit != str(profile.get("candidate_unit") or "")
                    and unit not in explicit_by_item.get(work_item_id, set())
                    and any(
                        unit.endswith(str(form))
                        for form in profile.get("actor_component_forms") or []
                        if str(form)
                    )
                ),
                None,
            )
            if covering:
                removed.append({"unit": unit, "covered_by": covering})
                continue
            kept.append(row)
        branch["rows"] = kept
        branch["prompt_collective_member_suppression"] = removed
        projected.append(branch)
    return projected


def project_lead_candidates_for_adjudication(
    ledgers: list[dict[str, Any]],
    *,
    max_nonpassing_candidates_per_work_item: int | None = None,
) -> list[dict[str, Any]]:
    """按 ``WorkItem + 单位`` 压缩主办候选，而不是跨事项全局去重。

    主办输出虽然是文档级集合，但裁决证据仍然必须绑定当前 WorkItem。
    旧实现只按单位保留一条全局证据：同一单位出现在两个事项时，
    一个事项会吞掉另一个事项的责任证据，混合交办件就可能出现“部分事项
    有主办、部分事项无候选”。因此这里仅在同一 WorkItem 内去重。
    """
    strong_paths = {
        "e1_explicit",
        "current_responsibility_call",
        "governed_rule",
        "issuer_counterpart_duty_closed",
        "issuer_counterpart_identity_only",
        "explicit_responsibility_via_counterpart",
        "actor_resolution",
        "actor_rule",
        "topic_owner_rule",
        "responsibility_fts",
    }

    def evidence_precedence(
        row: dict[str, Any],
    ) -> tuple[bool, bool, bool, bool, bool, str]:
        paths = {str(value) for value in row.get("recall_paths") or []}
        return (
            _candidate_eligible_for_adjudication(row, "lead"),
            row.get("evidence_grade") == "E1",
            bool(row.get("当前责任明示")),
            bool(row.get("authority_function_proofs")),
            bool(paths & strong_paths),
            str(row.get("unit") or ""),
        )

    best_by_item_unit: dict[
        tuple[str, str],
        tuple[tuple[bool, bool, bool, bool, bool, str], dict[str, Any]],
    ] = {}
    for ledger in ledgers:
        work_item_id = str(ledger.get("work_item_id") or "")
        for row in ledger.get("rows") or []:
            unit = str(row.get("unit") or "").strip()
            if not unit:
                continue
            candidate = (evidence_precedence(row), deepcopy(row))
            key = (work_item_id, unit)
            previous = best_by_item_unit.get(key)
            if previous is None or candidate[0] > previous[0]:
                best_by_item_unit[key] = candidate

    projected: list[dict[str, Any]] = []
    chosen_by_item: dict[str, list[dict[str, Any]]] = defaultdict(list)
    for (work_item_id, _), (_, row) in sorted(best_by_item_unit.items()):
        chosen_by_item[work_item_id].append(row)
    for ledger in ledgers:
        branch = deepcopy(ledger)
        work_item_id = str(ledger.get("work_item_id") or "")
        rows = chosen_by_item.get(work_item_id, [])
        rows, suppressed = _limit_adjudication_prompt_rows(
            rows,
            role="lead",
            max_nonpassing_candidates_per_work_item=(
                max_nonpassing_candidates_per_work_item
            ),
        )
        branch["rows"] = rows
        branch["lead_prompt_projection"] = {
            "mode": "one_preferred_evidence_row_per_work_item_unit",
            "source_row_count": len(ledger.get("rows") or []),
            "projected_row_count": len(branch["rows"]),
            "suppressed_candidates": suppressed,
        }
        projected.append(branch)
    return projected


def _limit_adjudication_prompt_rows(
    rows: list[dict[str, Any]],
    *,
    role: str,
    max_nonpassing_candidates_per_work_item: int | None,
) -> tuple[list[dict[str, Any]], list[dict[str, Any]]]:
    """压缩裁决上下文，不改变完整候选台账。

    有资格行全部保留；无资格行只保留最有信号的少量行。被压缩的行带着
    单位、召回路径和原因留在投影回执中，供溯源/人工复核使用。
    ``None`` 表示兼容旧调用，保留全部行。
    """
    if max_nonpassing_candidates_per_work_item is None:
        return deepcopy(rows), []
    limit = max(0, int(max_nonpassing_candidates_per_work_item))
    def eligible(row: dict[str, Any]) -> bool:
        return _candidate_eligible_for_adjudication(row, role)
    strong_paths = {
        "e1_explicit",
        "current_responsibility_call",
        "explicit_responsibility_via_counterpart",
        "issuer_counterpart_duty_closed",
        "issuer_counterpart_identity_only",
        "governed_rule",
        "actor_resolution",
        "actor_rule",
        "inline_responsibility_row",
        "topic_owner_rule",
        "responsibility_fts",
    }
    current_scopes = {
        "current_territory_task",
        "current_territory_collective_matrix",
        "current_territory_dimension",
    }
    # 源文明确动作候选只在协办分支进入当前证据排序；它不是主办证据，
    # 也不应因为候选排序而改变 lead 分支的投影。
    if role == "co":
        current_scopes.add("current_source_candidate")

    def rank(row: dict[str, Any]) -> tuple[bool, bool, bool, bool, float, str]:
        paths = {str(value) for value in row.get("recall_paths") or []}
        scopes = {
            str(value)
            for value in row.get("structured_assignment_scopes") or []
        }
        ranking = row.get("candidate_ranking") or {}
        try:
            ranking_score = float(ranking.get("score") or 0.0)
        except (TypeError, ValueError):
            ranking_score = 0.0
        return (
            eligible(row),
            row.get("evidence_grade") == "E1",
            bool(paths & strong_paths),
            bool(scopes & current_scopes),
            ranking_score,
            str(row.get("unit") or ""),
        )

    passing = [row for row in rows if eligible(row)]
    # 规则冲突压制已经由受治理的 conflict_group + 规则层级
    # 确定性解决。它不是普通的“无资格候选”，模型不能再用
    # gate_deviation 把低优先级规则选回来；完整行仍保留在责任证据台账。
    hard_suppressed = [
        row for row in rows
        if not eligible(row) and row.get("rule_conflict_suppression")
    ]
    nonpassing = [
        row for row in rows
        if not eligible(row) and not row.get("rule_conflict_suppression")
    ]
    kept_nonpassing = sorted(nonpassing, key=rank, reverse=True)[:limit]
    kept_keys = {
        (str(row.get("unit") or ""), str(row.get("responsibility_relation") or ""))
        for row in kept_nonpassing
    }
    suppressed = [
        {
            "unit": str(row.get("unit") or ""),
            "reason": "governed_rule_conflict_suppressed",
            "recall_paths": list(row.get("recall_paths") or []),
            "structured_assignment_scopes": list(
                row.get("structured_assignment_scopes") or []
            ),
            "rule_conflict_suppression": dict(
                row.get("rule_conflict_suppression") or {}
            ),
        }
        for row in hard_suppressed
    ] + [
        {
            "unit": str(row.get("unit") or ""),
            "reason": "prompt_context_budget_nonpassing_candidate",
            "recall_paths": list(row.get("recall_paths") or []),
            "structured_assignment_scopes": list(
                row.get("structured_assignment_scopes") or []
            ),
        }
        for row in nonpassing
        if (
            str(row.get("unit") or ""),
            str(row.get("responsibility_relation") or ""),
        ) not in kept_keys
    ]
    # 稳定排序：有资格行优先，其余按证据层级；不让集合顺序随
    # Python 字典插入顺序改变模型输入。
    kept = [*passing, *kept_nonpassing]
    kept.sort(key=rank, reverse=True)
    return deepcopy(kept), suppressed


def project_co_candidates_for_adjudication(
    ledgers: list[dict[str, Any]],
    *,
    max_nonpassing_candidates_per_work_item: int | None = None,
) -> list[dict[str, Any]]:
    """协办分支的同一 WorkItem 候选投影。

    协办在集合成员压缩后仍可能有大量弱检索候选；完整台账不动，模型只
    看到全部过闸行与有限的待复核行。
    """
    projected: list[dict[str, Any]] = []
    for ledger in ledgers:
        branch = deepcopy(ledger)
        rows, suppressed = _limit_adjudication_prompt_rows(
            list(ledger.get("rows") or []),
            role="co",
            max_nonpassing_candidates_per_work_item=(
                max_nonpassing_candidates_per_work_item
            ),
        )
        branch["rows"] = rows
        branch["co_prompt_projection"] = {
            "mode": "passing_plus_bounded_review_candidates",
            "source_row_count": len(ledger.get("rows") or []),
            "projected_row_count": len(rows),
            "suppressed_candidates": suppressed,
        }
        projected.append(branch)
    return projected


def _prepare_function_first_phase(
    *,
    candidate_rows: list[list[Any]],
    candidate_index: dict[str, dict[str, Any]],
    role: str,
    space: KnowledgeSpace,
    work_item_ids: list[str],
    work_items: dict[str, dict[str, Any]],
    enabled: bool,
) -> tuple[dict[str, Any], dict[str, dict[str, Any]], list[list[Any]]]:
    """Run the deterministic role function and leave only ambiguity to LLM.

    Candidate IDs are allocated once by ``build_adjudication_wire``.  The
    complete index remains available for evidence backfill; only residual rows
    are exposed to the model.  This is the key boundary that prevents the model
    from re-deciding a function-confirmed claim or inventing a new candidate.
    """
    if not enabled:
        return (
            {
                "schema_version": "function-adjudication-plan/1.0",
                "enabled": False,
                "decisions": [],
                "unresolved": [],
                "residual_candidate_ids": [
                    str(row[0]) for row in candidate_rows if row
                ],
                "trace": [],
            },
            candidate_index,
            candidate_rows,
        )
    plan = plan_function_adjudication(
        candidate_index,
        role=role,
        rules=space.rules,
        work_item_ids=work_item_ids,
        work_items=work_items,
        reasoning_rules=(space.responsibility_ontology.get("本体推理规则") or {}),
    )
    residual_ids = set(plan.get("residual_candidate_ids") or [])
    residual_rows = [
        row for row in candidate_rows
        if row and str(row[0]) in residual_ids
    ]
    return (
        {"enabled": True, **plan},
        candidate_index,
        residual_rows,
    )


def _decode_function_phase(
    plan: dict[str, Any],
    candidate_index: dict[str, dict[str, Any]],
    *,
    role: str,
    case_id: str,
) -> dict[str, Any]:
    """Decode function decisions through the same runtime claim contract."""
    if not plan.get("enabled"):
        return {
            "decisions": [],
            "unresolved": [],
            # Disabled is a neutral pass-through, not a pending business
            # decision.  Legacy callers must retain the previous LLM-only
            # behavior until the runtime config explicitly enables this mode.
            "status": "confirmed",
            "lead_units": [],
            "co_units": [],
        }
    plan_status = "pending" if (
        plan.get("unresolved")
        or any(row[1] == "review" for row in plan.get("decisions") or [])
    ) else "confirmed"
    decoded = decode_adjudication_wire(
        {
            "wire_schema": "routing-decision-wire/1.0",
            "status": plan_status,
            "decisions": plan.get("decisions") or [],
            "unresolved": plan.get("unresolved") or [],
        },
        candidate_index,
        role=role,
        case_id=case_id,
    )
    for decision in decoded.get("decisions") or []:
        decision["decision_source"] = (
            "deterministic_proof" if role == "lead" else "deterministic_function"
        )
        decision["confirmation_status"] = "confirmed"
    decoded["function_adjudication"] = {
        "enabled": True,
        "schema_version": plan.get("schema_version"),
        "trace": plan.get("trace") or [],
        "locked_lead_by_work_item": plan.get("locked_lead_by_work_item") or {},
        "decision_boundary": plan.get("decision_boundary") or "",
    }
    return decoded


def _protect_locked_lead_decisions(
    model_result: dict[str, Any],
    locked_leads: dict[str, set[str]],
) -> dict[str, Any]:
    """Prevent semantic adjudication from overriding a closed lead proof."""
    if not locked_leads:
        return model_result
    filtered: list[dict[str, Any]] = []
    for original in model_result.get("decisions") or []:
        claim = dict(original)
        work_item_id = str(claim.get("work_item_id") or "")
        if work_item_id not in locked_leads:
            filtered.append(claim)
            continue
        unit = str(claim.get("unit") or "")
        if claim.get("role") == "lead" and unit in locked_leads[work_item_id]:
            continue
        if claim.get("role") in {"lead", "review"}:
            claim["role"] = "excluded"
            claim["exclusion_reason"] = "本体已证明当前事项主办集合，其他候选不得并列主办"
            claim["reasoning_steps"] = [
                "本体证明优先",
                "同一 WorkItem 不重复确认未证明主办",
            ]
        filtered.append(claim)
    return {
        **model_result,
        "decisions": filtered,
        "unresolved": [
            row for row in model_result.get("unresolved") or []
            if str(row.get("work_item_id") or "") not in locked_leads
        ],
    }


def _condition_concept_ids(values: Any) -> list[str]:
    found: list[str] = []
    for value in values or []:
        if isinstance(value, str) and ":" in value:
            found.append(value)
        elif isinstance(value, dict):
            for nested in value.values():
                for item in nested if isinstance(nested, list) else [nested]:
                    if isinstance(item, str) and ":" in item:
                        found.append(item)
    return list(dict.fromkeys(found))


def decode_adjudication_wire(
    payload: dict[str, Any],
    candidate_index: dict[str, dict[str, Any]],
    *,
    role: str,
    case_id: str,
) -> dict[str, Any]:
    """恢复 RoleClaim；所有可校验字段都从运行时候选表回填。"""
    wire_schema = str(payload.get("wire_schema") or "")
    if wire_schema not in {
        "routing-decision-wire/1.0",
        "routing-decision-wire/1.1",
    }:
        return payload
    decisions: list[dict[str, Any]] = []
    unresolved = list(payload.get("unresolved") or [])
    allowed_role = "lead" if role == "lead" else "co"
    for raw in payload.get("decisions") or []:
        if isinstance(raw, dict):
            candidate_id = str(raw.get("candidate_id") or "")
            selected_role = str(raw.get("role") or "")
            gate_deviation = raw.get("gate_deviation")
            reasoning_steps = list(raw.get("reasoning_steps") or [])
            current_responsibility_claim = raw.get(
                "current_responsibility_claim"
            )
        elif isinstance(raw, list):
            candidate_id = str(raw[0] if len(raw) > 0 else "")
            selected_role = str(raw[1] if len(raw) > 1 else "")
            gate_deviation = raw[2] if len(raw) > 2 else None
            reasoning_steps = list(raw[3] if len(raw) > 3 and isinstance(raw[3], list) else [])
            current_responsibility_claim = raw[4] if len(raw) > 4 else None
        else:
            continue
        candidate = candidate_index.get(candidate_id)
        if candidate is None:
            unresolved.append({
                "candidate_id": candidate_id,
                "reason": "unknown_candidate_id",
            })
            continue
        if selected_role not in (allowed_role, "excluded", "review"):
            unresolved.append({
                "candidate_id": candidate_id,
                "reason": "invalid_role_for_phase",
            })
            continue
        gate_deviation_source = ""
        if (
            role == "co"
            and selected_role == allowed_role
            and not candidate.get("eligible_for_adjudication")
            and not str(gate_deviation or "").strip()
            and reasoning_steps
        ):
            gate_deviation = "；".join(
                str(value).strip() for value in reasoning_steps[:2] if str(value).strip()
            )
            gate_deviation_source = "model_reasoning_steps"
        claim = {
            "candidate_id": candidate_id,
            "unit": str(candidate.get("unit") or ""),
            "role": selected_role,
            "work_item_id": str(candidate.get("work_item_id") or ""),
            "event_ids": [],
            "gate_deviation": gate_deviation,
            "current_responsibility_claim": (
                deepcopy(current_responsibility_claim)
                if isinstance(current_responsibility_claim, dict)
                else None
            ),
            "evidence_refs": deepcopy(candidate.get("evidence_refs") or []),
            "responsibility_ids": list(candidate.get("responsibility_ids") or []),
            "responsibility_sources": [],
            "matched_concept_ids": _condition_concept_ids(
                candidate.get("matched_conditions") or []
            ),
            "reasoning_steps": reasoning_steps[:2],
            "exclusion_reason": (
                reasoning_steps[0] if selected_role == "excluded" and reasoning_steps else ""
            ),
        }
        if gate_deviation_source:
            claim["gate_deviation_source"] = gate_deviation_source
        decisions.append(claim)
    selected_units = sorted({
        str(row.get("unit") or "")
        for row in decisions
        if row.get("role") == allowed_role
    })
    return {
        "schema_version": "routing-decision-runtime/1.0",
        "case_id": case_id,
        "status": str(payload.get("status") or "pending"),
        "lead_units": selected_units if role == "lead" else [],
        "co_units": selected_units if role == "co" else [],
        "decisions": decisions,
        "unresolved": unresolved,
        "can_auto_submit": False,
    }


def _compile_lead_work_item_contexts(
    lead_decisions: list[dict[str, Any]],
) -> list[dict[str, Any]]:
    """把主办 RoleClaim 编译成协办阶段可消费的逐 WorkItem 上下文。"""
    by_work_item: dict[str, dict[str, Any]] = {}
    for decision in lead_decisions:
        if not isinstance(decision, dict) or decision.get("role") != "lead":
            continue
        work_item_id = str(decision.get("work_item_id") or "").strip()
        unit = str(decision.get("unit") or "").strip()
        if not work_item_id or not unit:
            continue
        context = by_work_item.setdefault(work_item_id, {
            "work_item_id": work_item_id,
            "leads": [],
        })
        lead = {
            "unit": unit,
            "responsibility_ids": [
                str(value) for value in decision.get("responsibility_ids") or []
                if str(value).strip()
            ],
        }
        if lead not in context["leads"]:
            context["leads"].append(lead)

    return [by_work_item[key] for key in sorted(by_work_item)]


def apply_v6_lead_projection(
    decision: dict[str, Any],
    packet: dict[str, Any],
    lead_ledgers: list[dict[str, Any]],
    store: KnowledgeSpace,
) -> dict[str, Any]:
    """Apply the portable V6 document-level lead projection.

    V6's useful algorithm is a projection over already compiled, current
    WorkItem evidence.  It is deliberately narrower than the historical
    evaluator: source-explicit lead actors can restore a missing lead claim
    only when the same WorkItem has a routeable lead candidate; the issuer
    counterpart is a single-candidate fallback only when that WorkItem has no
    selected lead.  Candidate ranking, topic similarity, and historical
    answers never create a role here.

    The function mutates the runtime decision only with claims backed by a
    current ledger row.  It is therefore safe to run before the normal
    validator, which will still check every synthesized claim.
    """
    work_items = {
        str(item.get("work_item_id") or ""): item
        for item in packet.get("work_items") or []
        if isinstance(item, dict) and str(item.get("work_item_id") or "").strip()
    }
    rows_by_key: dict[tuple[str, str], dict[str, Any]] = {}
    for ledger in lead_ledgers:
        work_item_id = str(ledger.get("work_item_id") or "").strip()
        for row in ledger.get("rows") or []:
            if not isinstance(row, dict):
                continue
            unit = str(row.get("unit") or "").strip()
            if not work_item_id or not unit:
                continue
            key = (work_item_id, unit)
            previous = rows_by_key.get(key)
            if previous is None:
                rows_by_key[key] = row

    def routeable(raw: Any) -> str:
        value = str(raw or "").strip()
        unit = store.canonical_unit(value) or value
        allowed_units = set(store.unit_aliases.values())
        if not unit or unit not in allowed_units:
            return ""
        # These are scope/identity placeholders, not concrete route targets.
        if unit in {
            "区政府", "福田区政府", "市政府", "各区政府", "各相关部门",
            "各成员单位", "各街道办", "各区",
        }:
            return ""
        return unit

    claims = [
        row for row in decision.get("decisions") or []
        if isinstance(row, dict)
    ]
    selected_by_item: dict[str, set[str]] = defaultdict(set)
    for claim in claims:
        if str(claim.get("role") or "") != "lead":
            continue
        unit = routeable(claim.get("unit"))
        work_item_id = str(claim.get("work_item_id") or "").strip()
        if unit and work_item_id:
            selected_by_item[work_item_id].add(unit)

    additions: list[dict[str, Any]] = []
    source_explicit_items: dict[str, list[tuple[str, dict[str, Any]]]] = defaultdict(list)
    for work_item_id, item in work_items.items():
        for actor in item.get("actors") or []:
            if not isinstance(actor, dict):
                continue
            if not bool(actor.get("source_explicit")) or bool(actor.get("identity_only")):
                continue
            if str(actor.get("relation_hint") or "") not in {"lead", "joint"}:
                continue
            unit = routeable(actor.get("normalized_unit") or actor.get("text"))
            row = rows_by_key.get((work_item_id, unit)) if unit else None
            if unit and row is not None:
                source_explicit_items[work_item_id].append((unit, row))

    def append_projection(
        work_item_id: str,
        unit: str,
        row: dict[str, Any],
        reason_code: str,
        precedence: str,
    ) -> None:
        if unit in selected_by_item[work_item_id]:
            return
        item = work_items.get(work_item_id) or {}

        def first_fact(field: str) -> str:
            for raw in item.get(field) or []:
                value = str(
                    (raw.get("text") if isinstance(raw, dict) else raw)
                    or ""
                ).strip()
                if value:
                    return value
            return ""

        action = first_fact("actions")
        object_text = first_fact("objects")
        if not action or not object_text:
            # Compatibility projection may never manufacture an incomplete
            # lead claim.  Leave the item unresolved for semantic review.
            return
        claim = {
            "candidate_id": row.get("candidate_id"),
            "unit": unit,
            "role": "lead",
            "work_item_id": work_item_id,
            "event_ids": list(row.get("event_ids") or []),
            "gate_deviation": None,
            "current_responsibility_claim": {
                "basis": "EXPLICIT_CURRENT_LEAD",
                "action": action,
                "object": object_text,
                "deliverable": first_fact("deliverables") or None,
                "duty": f"原文明确由{unit}承担当前主责",
                "jurisdiction_match": True,
            },
            "evidence_refs": deepcopy(row.get("evidence_refs") or []),
            "responsibility_ids": list(row.get("responsibility_ids") or []),
            "matched_concept_ids": _condition_concept_ids(
                row.get("matched_conditions") or []
            ),
            "reasoning_steps": [
                "V6 文档级主办投影：当前 WorkItem 有明示牵头主体",
                f"证据优先级={precedence}",
            ],
            "exclusion_reason": "",
            "v6_projection": reason_code,
        }
        claims.append(claim)
        selected_by_item[work_item_id].add(unit)
        additions.append({
            "work_item_id": work_item_id,
            "unit": unit,
            "reason_code": reason_code,
            "precedence": precedence,
            "candidate_id": row.get("candidate_id"),
        })

    # Source-explicit lead/joint actors are stronger than a missing model
    # selection, but do not replace an existing model claim or add a unit that
    # was not independently recalled for this WorkItem.
    for work_item_id, entries in source_explicit_items.items():
        seen: set[str] = set()
        for unit, row in entries:
            if unit in seen:
                continue
            seen.add(unit)
            append_projection(
                work_item_id, unit, row,
                "v6_source_explicit_lead_projection",
                "source_explicit_current_lead",
            )

    if not additions:
        return decision

    decision["decisions"] = claims
    projected_claims = claims[-len(additions):]
    lead_phase = decision.get("lead_confirmation")
    if isinstance(lead_phase, dict):
        phase_claims = [
            row for row in lead_phase.get("decisions") or []
            if isinstance(row, dict)
        ]
        phase_claims.extend(deepcopy(row) for row in projected_claims)
        lead_phase["decisions"] = phase_claims
    _refresh_confirmation_views(decision)
    decision.setdefault("v6_projection_audit", []).extend(additions)
    return decision


def load_runtime_config(path: Path | None = None) -> dict[str, Any]:
    return json.loads(Path(path or CONFIG_PATH).read_text(encoding="utf-8"))


def _contract_text(skill_name: str) -> str:
    """把子 Skill 的契约原文喂给模型——契约是唯一输出规范，不在代码里复述。"""
    path = SKILLS_DIR / skill_name / "references" / "contract.md"
    return path.read_text(encoding="utf-8")


def _processing_plan_for_prompt(
    plan: dict[str, Any] | None,
) -> dict[str, Any]:
    """投影当前办理模式；详细规则仍留在不可变制品中。"""
    return deepcopy(plan or {})


def _extraction_metadata(
    space: KnowledgeSpace,
    slice_payload: dict[str, Any],
    case_id: str,
    *,
    with_concept_menu: bool,
    extraction_ir_mode: str = "direct_work_item",
) -> str:
    """抽取阶段的元数据块。截断重试时可去掉概念菜单以压缩 prompt。"""
    action_claim_mode = extraction_ir_mode == "action_claim"
    extraction_contract = deepcopy(slice_payload["extraction_contract"])
    processing_plan = slice_payload.get("processing_plan") or {}
    if action_claim_mode:
        extraction_contract = {
            "单元边界": space.action_claim_schema["entities"]["ActionClaim"],
            "主体作用域": space.action_claim_schema["entities"]["ActorScope"],
            "事实语义": extraction_contract.get("事实语义") or [],
            "阶段边界": (
                "只解码 ActionClaim 和 ActorScope；运行时先聚合责任事项，"
                "再把可独立分办的责任事项投影为WorkItem"
            ),
        }
    payload: dict[str, Any] = {
        "case_id": case_id,
        "抽取契约": extraction_contract,
        "输出契约": {
            "wire_schema": (
                space.action_claim_schema["wire_contract"]["schema"]
                if action_claim_mode else "responsibility-evidence-wire/1.1"
            ),
            "编码": (
                "短键对象，嵌套事实使用紧凑数组"
                if action_claim_mode else "固定列序，模型输出不得重复列名"
            ),
            "原文引用": "只输出输入中现有的 seg-NNN，运行时回填逐字原文和定位",
        },
    }
    scene_hints = slice_payload.get("processing_mode_hints") or {}
    if processing_plan:
        payload["办理模式计划"] = _processing_plan_for_prompt(processing_plan)
    if scene_hints.get("processing_mode"):
        payload["办理模式"] = {
            "processing_mode": scene_hints.get("processing_mode"),
            "名称": scene_hints.get("processing_mode_label") or "",
            "抽取范围": scene_hints.get("extraction_scope") or "",
            "多事项结构信号": bool(scene_hints.get("mixed_multi_item_candidate")),
            "原子性约束": (
                "先识别办理请求和核心结果；仅当每个事项都能独立分办、"
                "独立确定责任、独立验收时拆分。动作和对象数量本身不是拆分依据。"
            ),
            "证据": scene_hints.get("evidence") or {},
        }
    complexity_routing = slice_payload.get("complexity_routing") or {}
    if complexity_routing:
        payload["复杂事项分流"] = {
            "车道": complexity_routing.get("lane"),
            "原因": complexity_routing.get("reason"),
            "结构信号": complexity_routing.get("signals") or [],
            "事项数量": complexity_routing.get("work_item_count"),
            "声明数量": complexity_routing.get("action_claim_count"),
            "处理约束": (
                "复杂事项必须完整抽取；责任组只用于共享责任上下文，"
                "不得因分流而省略WorkItem。超出规模的事项保留证据并标记待复核。"
            ),
        }
    evidence_repair = space.processing_rules.get("事实修复规则") or {}
    if evidence_repair:
        syntax_rule = evidence_repair.get("责任句法边界") or {}
        atomicity_rule = evidence_repair.get("事项原子性") or {}
        payload["事实修复规则"] = {
            "主配连接词": syntax_rule.get("主配连接词") or [],
            "拆分条件": atomicity_rule.get("split_when_any") or [],
            "合并条件": atomicity_rule.get("merge_when_all") or [],
            "非独立语义": atomicity_rule.get("non_standalone_semantics") or [],
            "非独立词面": atomicity_rule.get("non_standalone_surface_terms") or [],
            "边界": syntax_rule.get("boundary") or "",
        }
    if with_concept_menu:
        payload["可用动作概念"] = _concept_menu(
            space, slice_payload, space.action_types
        )
        payload["可用事件概念"] = _concept_menu(
            space, slice_payload, space.scope_types
        )
    else:
        payload["概念归一降级"] = (
            "本批为截断后重试，概念菜单已省略。matched_concepts 可留空，"
            "原词写入 unmapped_terms，后续按词面预筛兜底。"
        )
    return json.dumps(payload, ensure_ascii=False)


def _extraction_focus_index(
    segments: list[dict[str, Any]],
    slice_payload: dict[str, Any],
    *,
    limit: int,
) -> list[dict[str, Any]]:
    """用知识中的词面门控给全文建立高信号段落索引。

    该索引只回答“优先复核哪里”，不产生 WorkItem 或角色。词面全部来自当前
    knowledge slice，代码不保存业务关键词，避免 Skill 与知识源双写。
    """
    rules = slice_payload.get("processing_rules") or {}
    gates = rules.get("evidence_language_gates") or {}
    weighted_groups = (
        (gates.get("lead_relations") or [], 4),
        (gates.get("co_relations") or [], 4),
        (gates.get("required_modality") or [], 3),
    )
    action_terms: set[str] = set()
    for concept in (slice_payload.get("concept_activation") or {}).get("matched") or []:
        if str(concept.get("概念类型") or "") not in {"动作", "意图"}:
            continue
        action_terms.update(
            str(term).strip()
            for term in concept.get("命中词面") or []
            if str(term).strip()
        )

    ranked: list[tuple[int, int, dict[str, Any]]] = []
    for index, segment in enumerate(segments):
        text = str(segment.get("text") or "")
        matched: set[str] = set()
        score = 0
        for terms, weight in weighted_groups:
            hits = {str(term) for term in terms if str(term) and str(term) in text}
            if hits:
                matched.update(hits)
                score += weight * len(hits)
        action_hits = {term for term in action_terms if term in text}
        if action_hits:
            matched.update(action_hits)
            score += 2 * len(action_hits)
        if score:
            ranked.append((score, index, {
                "segment_id": segment.get("segment_id"),
                "signals": sorted(matched),
            }))

    selected = sorted(
        sorted(ranked, key=lambda row: (-row[0], row[1]))[:max(0, limit)],
        key=lambda row: row[1],
    )
    return [row[2] for row in selected]


def _focused_segments(
    segments: list[dict[str, Any]],
    focus_index: list[dict[str, Any]],
    *,
    neighbor_radius: int,
) -> list[dict[str, Any]]:
    """将索引段落扩展少量相邻上下文，保留原 segment_id 和原文定位。"""
    positions = {
        str(segment.get("segment_id") or ""): index
        for index, segment in enumerate(segments)
    }
    selected_positions: set[int] = set()
    radius = max(0, neighbor_radius)
    for row in focus_index:
        position = positions.get(str(row.get("segment_id") or ""))
        if position is None:
            continue
        selected_positions.update(range(
            max(0, position - radius),
            min(len(segments), position + radius + 1),
        ))
    return [segments[index] for index in sorted(selected_positions)]


def _extract_one_batch(
    client: OpenAICompatClient,
    space: KnowledgeSpace,
    slice_payload: dict[str, Any],
    segments: list[dict[str, Any]],
    *,
    case_id: str,
    max_tokens: int | None,
    verbose: bool,
    with_concept_menu: bool = True,
    focus_segment_limit: int = 80,
    stage: str = "extract",
    extraction_ir_mode: str = "direct_work_item",
) -> dict[str, Any]:
    """一次抽取全文段落。原文以纯文本块给出，不塞进 JSON 字段。

    塞进 JSON 会让模型把「来文原文」当成输出字段之一逐字复述，挤占结构化
    WorkItem 输出空间。
    """
    numbered = "\n".join(
        f"[{seg['segment_id']} @{seg['locator']}] {seg['text']}"
        for seg in segments
    )
    metadata = _extraction_metadata(
        space,
        slice_payload,
        case_id,
        with_concept_menu=with_concept_menu,
        extraction_ir_mode=extraction_ir_mode,
    )
    focus_index = _extraction_focus_index(
        segments, slice_payload, limit=focus_segment_limit
    )
    scene_scope = str(
        (slice_payload.get("processing_mode_hints") or {}).get("extraction_scope")
        or ""
    ).strip()
    scope_instruction = (
        f"\n【本场景抽取范围】{scene_scope}\n"
        if scene_scope else ""
    )
    user = (
        "【本次来文全部段落，仅供阅读定位，不得复述进输出】\n"
        f"{numbered}\n\n"
        "【确定性词面预扫索引，仅提示优先复核位置，不代表当前义务或角色】\n"
        f"{json.dumps(focus_index, ensure_ascii=False)}\n\n"
        "【抽取契约与概念清单】\n"
        f"{metadata}\n\n"
        f"{scope_instruction}"
        f"一次抽取以上全部 {len(segments)} 个段落里的办理义务。\n"
        "evidence_refs[].locator 用段落标注里的 @正文:起-止。\n"
        "输出 JSON 顶层键只能是输出契约里列出的那些；禁止出现 来文原文 字段，"
        "禁止把原文整段复制进任意字段——只在 evidence_refs[].quote 引用必要片段。"
    )
    review_context = str(slice_payload.get("review_context") or "").strip()
    if review_context:
        user += (
            "\n\n【附件审阅上下文，仅用于确定本次审阅涉及的本辖区责任单位】\n"
            f"{review_context}\n"
            "这些片段不属于当前办理正文，不得单独生成WorkItem或证据引用；"
            "如其中单位与当前审阅动作相关，只能绑定到当前ActionClaim的ActorScope。"
        )
    action_claim_mode = extraction_ir_mode == "action_claim"
    response = client.call_json(
        system=(
            ACTION_CLAIM_EXTRACT_SYSTEM + "\n\n" + _action_claim_wire_instructions(space)
            if action_claim_mode
            else EXTRACT_SYSTEM + "\n\n" + EXTRACTION_WIRE_INSTRUCTIONS
        ),
        user=user,
        stage=stage,
        max_tokens=max_tokens,
        verbose=verbose,
    )
    if action_claim_mode:
        packet = decode_action_claim_wire(
            response,
            segments,
            case_id=case_id,
            schema=space.action_claim_schema,
        )
        _review_action_claim_atomicity(
            client,
            packet,
            case_id=case_id,
            max_tokens=max_tokens,
            verbose=verbose,
        )
        return packet
    return decode_extraction_wire(response, segments, case_id=case_id)


def _chunk_segments_for_extraction(
    segments: list[dict[str, Any]],
    *,
    max_chars: int,
    max_segments: int,
) -> list[list[dict[str, Any]]]:
    """切分长文事实抽取的输入，不切断 segment，也不改变证据定位。

    该切分只在一次抽取已经撞到输出上限后使用。边界按原始 segment 保持，
    因此每条证据仍能回填到同一 locator；它不是按答案、单位或 WorkItem
    做切片，避免把评测标签反向注入抽取器。
    """
    char_limit = max(1000, int(max_chars or 0))
    segment_limit = max(1, int(max_segments or 0))
    chunks: list[list[dict[str, Any]]] = []
    current: list[dict[str, Any]] = []
    current_chars = 0
    for segment in segments:
        text = str(segment.get("text") or "")
        would_overflow = current and (
            current_chars + len(text) > char_limit
            or len(current) >= segment_limit
        )
        if would_overflow:
            chunks.append(current)
            current = []
            current_chars = 0
        current.append(segment)
        current_chars += len(text)
    if current:
        chunks.append(current)
    return chunks


def _extract_chunked_after_truncation(
    client: OpenAICompatClient,
    space: KnowledgeSpace,
    slice_payload: dict[str, Any],
    segments: list[dict[str, Any]],
    *,
    case_id: str,
    max_tokens: int,
    verbose: bool,
    extraction_ir_mode: str,
    max_chars: int,
    max_segments: int,
    max_batches: int,
) -> tuple[dict[str, Any], dict[str, Any]]:
    """在两次整批抽取均截断后，按原文批次收集事实并合并。

    单批仍可能因为异常长的段落撞上上限；这时递归二分该批，最多拆到
    单 segment，再把无法抽取的情况原样抛出。所有批次都走同一抽取契约，
    概念菜单关闭以给证据 JSON 留空间。
    """
    initial_chunks = _chunk_segments_for_extraction(
        segments,
        max_chars=max_chars,
        max_segments=max_segments,
    )
    if not initial_chunks:
        return _merge_packets([], case_id=case_id), {
            "mode": "chunked_after_truncation",
            "batch_count": 0,
            "source_segment_count": len(segments),
        }
    pending = list(initial_chunks)
    packets: list[dict[str, Any]] = []
    attempts = 0
    max_allowed_batches = max(1, int(max_batches or 0))
    while pending:
        batch = pending.pop(0)
        attempts += 1
        if attempts > max_allowed_batches:
            raise ModelError(
                "[extract] 长文分段抽取超过受治理批次数上限，拒绝丢弃未抽取原文"
            )
        try:
            packet = _extract_one_batch(
                client,
                space,
                slice_payload,
                batch,
                case_id=case_id,
                max_tokens=max_tokens,
                verbose=verbose,
                with_concept_menu=False,
                focus_segment_limit=0,
                stage=f"extract_chunk_{attempts:03d}",
                extraction_ir_mode=extraction_ir_mode,
            )
        except TruncatedResponseError:
            if len(batch) <= 1:
                raise
            midpoint = max(1, len(batch) // 2)
            # 保持原文顺序；前半先处理，便于日志和回放稳定。
            pending[0:0] = [batch[:midpoint], batch[midpoint:]]
            continue
        packets.append(packet)
    merged = _merge_packets(packets, case_id=case_id)
    return merged, {
        "mode": "chunked_after_truncation",
        "batch_count": len(packets),
        "attempt_count": attempts,
        "source_segment_count": len(segments),
        "source_char_count": sum(len(str(row.get("text") or "")) for row in segments),
        "concept_menu": "omitted",
        "decision_boundary": "仅按原文segment分批抽取并合并；不读取Gold、不生成角色",
    }


def _merge_packets(
    packets: list[dict[str, Any]],
    *,
    case_id: str,
    renumber: bool = True,
) -> dict[str, Any]:
    """归一一个或多个抽取结果，按证据位置和责任语义联合去重。

    work_item_id 只在**真撞车或缺失时**才改，不无条件重编号；没冲突时模型给的 id
    就是下游引用的依据，
    抹掉它会让按原 id 引用的地方查不到。改过的保留 `原work_item_id` 以便回溯。

    同一原文段落可以包含多个独立 WorkItem，因此 locator 只能说明来源相同，不能
    单独作为重复判据。只有来源位置、动作、对象、交付物和责任主体均一致时才去重。
    """
    work_items: list[dict[str, Any]] = []
    seen_keys: set[str] = set()
    used_ids: set[str] = set()
    background: list[Any] = []
    missing: list[Any] = []
    deadlines: list[Any] = []
    action_claims: list[dict[str, Any]] = []
    actor_scopes: list[dict[str, Any]] = []
    responsibility_chains: list[dict[str, Any]] = []
    atomicity_diagnostics: list[dict[str, Any]] = []
    claim_compilations: list[dict[str, Any]] = []
    atomicity_reviews: list[dict[str, Any]] = []
    seen_claims: set[str] = set()
    seen_scopes: set[str] = set()
    seen_chains: set[str] = set()

    for packet in packets:
        for item in packet.get("work_items") or []:
            if not isinstance(item, dict):
                continue
            refs = item.get("evidence_refs") or []
            locators = tuple(
                str(ref.get("locator") or "")
                for ref in refs
                if isinstance(ref, dict)
            )
            def semantic_rows(field: str) -> tuple[tuple[str, ...], ...]:
                rows: list[tuple[str, ...]] = []
                for row in item.get(field) or []:
                    if isinstance(row, dict):
                        values = tuple(
                            str(row.get(key) or "").strip()
                            for key in (
                                "text", "type", "artifact_type", "target",
                                "change_type", "normalized_unit", "relation_hint",
                            )
                        )
                    else:
                        values = (str(row or "").strip(),)
                    if any(values):
                        rows.append(values)
                return tuple(rows)

            semantic_signature = tuple(
                (field, semantic_rows(field))
                for field in (
                    "actions", "objects", "deliverables", "requested_change", "actors"
                )
                if semantic_rows(field)
            )
            fallback_text = re.sub(
                r"\s+", "", str(item.get("obligation_text") or "")
            )
            key = repr((locators, semantic_signature, fallback_text))
            if key and key in seen_keys:
                continue
            if key:
                seen_keys.add(key)
            original = str(item.get("work_item_id") or "").strip()
            if renumber and (not original or original in used_ids):
                new_id = f"wi-{len(work_items) + 1:03d}"
                while new_id in used_ids:
                    new_id = f"wi-{len(work_items) + 1:03d}-b"
                if original:
                    item["原work_item_id"] = original
                item["work_item_id"] = new_id
                used_ids.add(new_id)
            elif original:
                used_ids.add(original)
            work_items.append(item)
        background.extend(packet.get("background_items") or [])
        missing.extend(packet.get("missing_facts") or [])
        deadlines.extend(packet.get("document_deadlines") or [])
        for claim in packet.get("action_claims") or []:
            if not isinstance(claim, dict):
                continue
            marker = str(claim.get("action_claim_id") or repr(claim))
            if marker in seen_claims:
                continue
            seen_claims.add(marker)
            action_claims.append(claim)
        for scope in packet.get("actor_scopes") or []:
            if not isinstance(scope, dict):
                continue
            marker = str(scope.get("actor_scope_id") or repr(scope))
            if marker in seen_scopes:
                continue
            seen_scopes.add(marker)
            actor_scopes.append(scope)
        for chain in packet.get("responsibility_chains") or []:
            if not isinstance(chain, dict):
                continue
            marker = str(chain.get("responsibility_chain_id") or repr(chain))
            if marker in seen_chains:
                continue
            seen_chains.add(marker)
            responsibility_chains.append(chain)
        atomicity_diagnostics.extend(packet.get("atomicity_diagnostics") or [])
        if isinstance(packet.get("action_claim_compilation"), dict):
            claim_compilations.append(packet["action_claim_compilation"])
        if isinstance(packet.get("action_claim_atomicity_review"), dict):
            atomicity_reviews.append(packet["action_claim_atomicity_review"])

    merged = {
        "schema_version": "responsibility-evidence-runtime/1.0",
        "case_id": case_id,
        "work_items": work_items,
        "background_items": background,
        "document_deadlines": deadlines,
        "missing_facts": missing,
    }
    if action_claims or actor_scopes:
        merged.update({
            "schema_version": "responsibility-evidence-runtime/1.1",
            "action_claims": action_claims,
            "actor_scopes": actor_scopes,
            "responsibility_chains": responsibility_chains,
            "atomicity_diagnostics": atomicity_diagnostics,
            "action_claim_compilations": claim_compilations,
            "action_claim_atomicity_reviews": atomicity_reviews,
        })
    return merged


def _apply_scene_scope_gate(
    packet: dict[str, Any],
    scene_hints: dict[str, Any],
) -> dict[str, Any]:
    """按受治理场景的范围策略保留当前责任事项。

    场景策略只决定哪些抽取事实仍属于当前办理范围，不决定任何单位角色。
    被排除的 WorkItem 会转为背景证据，避免静默丢弃原文；关联 ActionClaim
    随 WorkItem 一并裁剪，保持事实图的引用闭合。
    """
    policy = scene_hints.get("scope_policy") or {}
    if not isinstance(policy, dict) or not policy:
        return {"status": "not_applied", "reason": "no_scope_policy"}
    signals = [
        str(value).strip()
        for value in policy.get("requires_any_signals") or []
        if str(value).strip()
    ]
    preserve_source_fact_kinds = {
        str(value).strip()
        for value in policy.get("preserve_source_fact_kinds") or []
        if str(value).strip()
    }
    if not signals:
        return {"status": "not_applied", "reason": "empty_signal_set"}
    work_items = [item for item in packet.get("work_items") or [] if isinstance(item, dict)]
    if not work_items:
        return {"status": "not_applied", "reason": "no_work_items"}

    def flatten(value: Any) -> str:
        if isinstance(value, dict):
            return " ".join(flatten(child) for child in value.values())
        if isinstance(value, list):
            return " ".join(flatten(child) for child in value)
        return str(value or "")

    def text_for(item: dict[str, Any]) -> str:
        fields = policy.get("signal_fields") or [
            "obligation_text", "actions", "objects", "deliverables", "actors", "evidence_refs"
        ]
        return " ".join(flatten(item.get(field)) for field in fields)

    keep: list[dict[str, Any]] = []
    excluded: list[dict[str, Any]] = []
    for item in work_items:
        text = text_for(item)
        matched = [signal for signal in signals if signal in text]
        source_fact_kind = str(item.get("source_fact_kind") or "").strip()
        preserve_structured_facts = bool(
            policy.get("preserve_current_structured_source_facts", True)
        )
        has_current_structured_fact = preserve_structured_facts and any(
            isinstance(actor, dict)
            and actor.get("structured_source_fact") is True
            and str(actor.get("structured_source_evidence_grade") or "") == "E1"
            for actor in item.get("actors") or []
        )
        source_fact_preserved = (
            source_fact_kind in preserve_source_fact_kinds
            or has_current_structured_fact
        )
        if matched or source_fact_preserved:
            if source_fact_preserved and not matched:
                matched = ["current_source_responsibility_fact"]
            item.setdefault("scene_scope_evidence", {})["matched_signals"] = matched
            keep.append(item)
        else:
            excluded.append(item)

    minimum = max(1, int(policy.get("minimum_retained_work_items") or 1))
    if len(keep) < minimum:
        return {
            "status": "review",
            "reason": "scope_gate_would_remove_all_current_work_items",
            "policy_id": str(policy.get("id") or ""),
            "work_items": len(work_items),
            "retained": len(work_items),
            "excluded": 0,
        }

    if not excluded:
        return {
            "status": "passed",
            "policy_id": str(policy.get("id") or ""),
            "work_items": len(work_items),
            "retained": len(keep),
            "excluded": 0,
        }

    excluded_ids = {
        str(item.get("work_item_id") or "") for item in excluded
    }
    packet["work_items"] = keep
    background = packet.setdefault("background_items", [])
    for item in excluded:
        background.append({
            "type": "scene_scope_excluded_work_item",
            "work_item_id": item.get("work_item_id"),
            "reason": "outside_current_scene_scope",
            "policy_id": str(policy.get("id") or ""),
            "evidence_refs": item.get("evidence_refs") or [],
            "obligation_text": item.get("obligation_text") or "",
        })

    claims = packet.get("action_claims") or []
    if claims:
        retained_claim_ids = {
            str(claim_id)
            for item in keep
            for claim_id in item.get("action_claim_ids") or []
            if str(claim_id).strip()
        }
        packet["action_claims"] = [
            claim for claim in claims
            if (
                str(claim.get("action_claim_id") or "") in retained_claim_ids
                or (
                    not retained_claim_ids
                    and str(claim.get("source_work_item_id") or claim.get("work_item_id") or "")
                    not in excluded_ids
                )
            )
        ]
    packet["scene_scope_gate"] = {
        "status": "passed",
        "policy_id": str(policy.get("id") or ""),
        "work_items": len(work_items),
        "retained": len(keep),
        "excluded": len(excluded),
        "excluded_work_item_ids": sorted(excluded_ids),
    }
    return packet["scene_scope_gate"]


def run_extraction(
    client: OpenAICompatClient,
    space: KnowledgeSpace,
    slice_payload: dict[str, Any],
    document_text: str,
    *,
    case_id: str,
    limits: dict[str, Any],
    verbose: bool = False,
    extraction_ir_mode: str = "direct_work_item",
) -> dict[str, Any]:
    """一次读取全文，按选定中间表示抽取责任事实。

    ActionClaim/WorkItem 都不是模型调用边界。正常路径仍是一次全文调用；如果
    网关明确返回 ``length``，才执行一次可审计的高信号聚焦重试，并省略概念菜单。
    聚焦重试仍保留原始段落 locator，若再次截断则直接上抛，不能把半成品伪装成
    成功结果。
    """
    segments = segment_document(document_text)
    if not segments:
        return _merge_packets([], case_id=case_id)
    if verbose:
        print(
            f"    [extract] 来文 {len(segments)} 段，一次抽取全部 WorkItem",
            file=sys.stderr,
            flush=True,
        )
    focus_limit = int(limits.get("extraction_focus_segment_limit") or 80)
    max_output_tokens = int(
        limits.get("extraction_max_output_tokens") or 12000
    )
    truncation_recovered = False
    try:
        packet = _extract_one_batch(
            client,
            space,
            slice_payload,
            segments,
            case_id=case_id,
            max_tokens=max_output_tokens,
            verbose=verbose,
            focus_segment_limit=focus_limit,
            extraction_ir_mode=extraction_ir_mode,
        )
    except TruncatedResponseError as exc:
        # A length finish is the one safe exception to the one-pass rule.  It
        # is not a semantic retry: deterministic focus selection narrows the
        # source, removes the concept menu, and preserves every source locator.
        focus_index = _extraction_focus_index(
            segments, slice_payload, limit=focus_limit
        )
        focused = _focused_segments(
            segments,
            focus_index,
            neighbor_radius=int(
                limits.get("extraction_focus_retry_neighbor_radius") or 2
            ),
        )
        if not focused or len(focused) >= len(segments):
            raise
        try:
            packet = _extract_one_batch(
                client,
                space,
                slice_payload,
                focused,
                case_id=case_id,
                max_tokens=max_output_tokens,
                verbose=verbose,
                with_concept_menu=False,
                focus_segment_limit=focus_limit,
                stage="extract_truncation_retry",
                extraction_ir_mode=extraction_ir_mode,
            )
            packet["extraction_receipt"] = {
                "mode": "focused_retry_after_truncation",
                "reason": "full_document_pass_reached_output_limit",
                "full_completion_tokens": exc.completion_tokens,
                "source_segment_count": len(segments),
                "focused_segment_count": len(focused),
                "focus_index_count": len(focus_index),
                "concept_menu": "omitted",
            }
            truncation_recovered = True
        except TruncatedResponseError as focused_exc:
            # The focused retry can still contain many high-signal duties in a
            # long government plan.  Do not turn that into an execution error
            # or silently fall back to an empty packet: collect the entire
            # source in bounded batches and preserve every segment locator.
            chunk_config = dict(limits.get("extraction_chunking") or {})
            if chunk_config.get("enabled", True) is False:
                raise focused_exc
            packet, chunk_receipt = _extract_chunked_after_truncation(
                client,
                space,
                slice_payload,
                segments,
                case_id=case_id,
                max_tokens=max_output_tokens,
                verbose=verbose,
                extraction_ir_mode=extraction_ir_mode,
                max_chars=int(chunk_config.get("max_chars") or 18000),
                max_segments=int(chunk_config.get("max_segments") or 24),
                max_batches=int(chunk_config.get("max_batches") or 32),
            )
            packet["extraction_receipt"] = {
                **chunk_receipt,
                "reason": "full_and_focused_pass_reached_output_limit",
                "full_completion_tokens": exc.completion_tokens,
                "focused_completion_tokens": focused_exc.completion_tokens,
                "focused_segment_count": len(focused),
                "focus_index_count": len(focus_index),
            }
            truncation_recovered = True
    if not packet.get("work_items") and not truncation_recovered:
        focus_index = _extraction_focus_index(
            segments, slice_payload, limit=focus_limit
        )
        focused = _focused_segments(
            segments,
            focus_index,
            neighbor_radius=int(
                limits.get("extraction_focus_retry_neighbor_radius") or 2
            ),
        )
        if focused:
            packet = _extract_one_batch(
                client,
                space,
                slice_payload,
                focused,
                case_id=case_id,
                max_tokens=max_output_tokens,
                verbose=verbose,
                focus_segment_limit=focus_limit,
                stage="extract_focus_retry",
                extraction_ir_mode=extraction_ir_mode,
            )
            packet["extraction_receipt"] = {
                "mode": "focused_retry",
                "reason": "full_document_pass_returned_no_work_items",
                "source_segment_count": len(segments),
                "focused_segment_count": len(focused),
                "focus_index_count": len(focus_index),
            }
    merged = _merge_packets([packet], case_id=case_id)
    scene_hints = slice_payload.get("processing_mode_hints") or {}
    if scene_hints.get("processing_mode"):
        merged["processing_mode"] = scene_hints.get("processing_mode") or ""
        merged["processing_mode_hints"] = scene_hints
    if packet.get("extraction_receipt"):
        merged["extraction_receipt"] = packet["extraction_receipt"]
    return merged


def _attach_document_skeleton(
    packet: dict[str, Any],
    processing_plan: dict[str, Any] | None,
) -> dict[str, Any]:
    """把文档级主旨作为共享上下文挂到 WorkItem 引用上。

    责任主题不改写局部 ``objects``，也不生成角色。它只恢复经办人阅读
    长文时会保留的文档级主旨，供已声明适用主题的职责单元做受控闭合。
    """
    plan = processing_plan or {}
    topic_text = str(plan.get("core_request") or "").strip()
    if not topic_text:
        return packet
    topic_id = "rt:document-core"
    evidence = dict(plan.get("evidence") or {})
    packet["document_skeleton"] = {
        "document_type": str(plan.get("document_type") or ""),
        "processing_mode": str(plan.get("processing_mode") or ""),
        "core_request": topic_text,
        "evidence": evidence,
        "decision_boundary": "文档骨架只保留全局语境，不产生主办协办。",
    }
    packet["responsibility_topics"] = [{
        "topic_id": topic_id,
        "text": topic_text,
        "source": "processing_plan.core_request",
        "evidence": evidence,
        "decision_boundary": (
            "责任主题只参与受治理职责闭合，不替代WorkItem局部对象。"
        ),
    }]
    for item in packet.get("work_items") or []:
        if not isinstance(item, dict):
            continue
        refs = [str(value) for value in item.get("responsibility_topic_refs") or []]
        if topic_id not in refs:
            refs.append(topic_id)
        item["responsibility_topic_refs"] = refs
    return packet


def _concept_menu(
    space: KnowledgeSpace,
    slice_payload: dict[str, Any],
    types: tuple[str, ...],
) -> list[dict[str, Any]]:
    """概念菜单：给模型 ID + 名称 + 词面，让它做语义归一而非字面匹配。

    给全量概念而不只给预筛命中的——预筛是字面匹配，会漏掉语义上该归一的概念。
    标注 词面预筛命中 只是提示，模型可以选清单里任何概念。
    """
    activation = slice_payload.get("concept_activation") or {}
    preselected = {row["概念ID"] for row in activation.get("matched") or []}
    menu: list[dict[str, Any]] = []
    for concept in space.concepts.get("concepts") or []:
        if concept.get("概念类型") not in types:
            continue
        menu.append({
            "概念ID": concept["概念ID"],
            "名称": concept.get("名称"),
            "词面预筛命中": concept["概念ID"] in preselected,
            **(
                {"命中词面": list(concept.get("词面") or [])[:3]}
                if concept["概念ID"] in preselected else {}
            ),
        })
    return menu


def build_ledgers(
    space: KnowledgeSpace,
    packet: dict[str, Any],
    rules: DiscriminationRules,
    *,
    recall_limit: int,
    role: str | None = None,
    excluded_units: set[str] | None = None,
    document_text: str = "",
    document_title: str = "",
) -> list[dict[str, Any]]:
    """按角色召回 + 判别打分。role=None 只供兼容审计。"""
    variants, external = load_unit_normalizer(space.data_dir)
    spaces = compile_work_item_spaces(
        space,
        packet,
        recall_limit=recall_limit,
        role=role,
        excluded_units=excluded_units,
        document_text=document_text,
        document_title=document_title,
    )
    ledgers: list[dict[str, Any]] = []
    organization_root = space.organizations or {}
    organization_records = (
        organization_root.get("records") or []
        if isinstance(organization_root, dict)
        else organization_root
    )
    organization_profiles = {
        str(row.get("单位简称") or ""): {
            "组织类型": row.get("组织类型"),
            "本体类型": row.get("本体类型"),
            "行政层级": row.get("行政层级"),
        }
        for row in organization_records
        if isinstance(row, dict) and str(row.get("单位简称") or "")
    }
    source_authority_by_unit: dict[str, list[dict[str, Any]]] = {}
    for source_row in packet.get("processing_mode_source_authority_candidates") or []:
        if not isinstance(source_row, dict):
            continue
        unit = str(source_row.get("unit") or "").strip()
        if unit:
            source_authority_by_unit.setdefault(unit, []).append({
                key: source_row.get(key)
                for key in (
                    "source_surface", "mention_kind", "relation_id",
                    "decision_boundary",
                )
                if source_row.get(key) not in (None, "", [])
                })
    ranking_config = space.runtime_config.get("candidate_ranking") or {}
    ranking_enabled = bool(ranking_config.get("enabled", True))
    ranking_rrf_k = int(ranking_config.get("rrf_k") or 60)
    for item_space in spaces:
        ledger = build_responsibility_ledger(
            item_space["work_item_id"],
            item_space["candidates"],
            item_space["matched_concepts"],
            rules,
            unit_variants=variants,
            external_units=external,
        )
        # Training-free ranking is a projection for prompt compression and
        # review ordering.  It must not alter the ledger's eligibility or
        # responsibility-proof semantics.
        if ranking_enabled:
            ranked_rows, ranking_receipt = rank_candidate_rows(
                list(ledger.get("rows") or []),
                role=role,
                rrf_k=ranking_rrf_k,
            )
        else:
            ranked_rows = list(ledger.get("rows") or [])
            ranking_receipt = {
                "schema_version": "deterministic-candidate-ranking/1.0",
                "mode": "off",
                "training_required": False,
                "ranking_only": True,
                "role_branch": role or "audit",
                "rrf_k": ranking_rrf_k,
                "input_count": len(ranked_rows),
                "ranked_count": 0,
                "decision_boundary": "候选排序已按配置关闭；资格、证明闭合和角色裁决保持原逻辑",
            }
        ledger["rows"] = ranked_rows
        ledger["candidate_ranking"] = ranking_receipt
        ledger["obligation_text"] = item_space["obligation_text"]
        ledger["recall_diagnostics"] = item_space["recall_diagnostics"]
        ledger["evidence_refs"] = item_space["evidence_refs"]
        ledger["role_branch"] = role or "shared_audit"
        for row in ledger.get("rows") or []:
            row["organization_profile"] = organization_profiles.get(
                str(row.get("unit") or ""), {}
            )
            row["source_authority_alignment"] = source_authority_by_unit.get(
                str(row.get("unit") or ""), []
            )
        ledgers.append(ledger)
    if role is not None:
        return project_ledgers_for_role(ledgers, role)
    return ledgers


def _ineligible_reason(row: dict[str, Any]) -> str:
    """候选未取得角色裁决资格的原因。"""
    if row.get("excluded_all_responsibilities"):
        return "全部职责命中不适用条件"
    if row.get("external_org"):
        return "区外机构"
    if not row.get("是否有效"):
        return "职责知识未生效"
    if row.get("suppressed_by"):
        return f"被 {row['suppressed_by']} 压制"
    if not row.get("role_eligibility"):
        return "权限性质不支持任何角色"
    eligibility = row.get("eligibility") or {}
    missing = sorted({
        str(value)
        for role in ("lead", "co")
        for value in (eligibility.get(role) or {}).get("missing") or []
        if str(value)
    })
    return "；".join(missing) if missing else "当前责任证据未闭合"


def _ledger_for_prompt(ledger: dict[str, Any]) -> dict[str, Any]:
    """投影给模型的台账。

    有资格行给全字段；无资格行压缩成单位、证据状态和缺失原因。完整台账
    保留在 RoutingResult.responsibility_ledgers 里供审计。
    """
    def eligible(row: dict[str, Any]) -> bool:
        return bool(
            row.get("eligible_for_lead_adjudication")
            or row.get("eligible_for_co_adjudication")
        )

    passing = [row for row in ledger["rows"] if eligible(row)]
    below = [
        {
            "unit": row["unit"],
            "未取得资格原因": _ineligible_reason(row),
            "responsibility_ids": list(row.get("responsibility_ids") or []),
            "matched_conditions": list(row.get("matched_conditions") or []),
            "unmatched_conditions": list(row.get("unmatched_conditions") or []),
            "recall_paths": list(row.get("recall_paths") or []),
        }
        for row in ledger["rows"]
        if not eligible(row)
    ]
    return {
        "work_item_id": ledger["work_item_id"],
        "obligation_text": ledger.get("obligation_text"),
        "gate_snapshot": ledger["gate_snapshot"],
        "过闸候选": passing,
        "无资格候选": below,
        "决策边界": ledger.get("决策边界"),
    }


def project_ledgers_for_role(
    ledgers: list[dict[str, Any]],
    role: str,
    *,
    excluded_units: set[str] | None = None,
) -> list[dict[str, Any]]:
    """把台账规范化为单一角色证据空间。

    生产入口在此之前已分别执行主办/协办召回；本函数只做
    字段归一和双重排除，同时兼容旧的共享审计台账测试数据。
    """
    if role not in ("lead", "co"):
        raise ValueError(f"不支持的角色分支: {role}")
    role_name = "主办" if role == "lead" else "协办"
    gate_key = (
        "eligible_for_lead_adjudication"
        if role == "lead" else "eligible_for_co_adjudication"
    )
    excluded = excluded_units or set()
    projected: list[dict[str, Any]] = []

    for ledger in ledgers:
        branch = deepcopy(ledger)
        rows: list[dict[str, Any]] = []
        removed: list[str] = []
        for original in ledger.get("rows") or []:
            unit = str(original.get("unit") or "")
            if unit in excluded:
                removed.append(unit)
                continue
            role_paths = original.get("role_evidence") or {}
            path = role_paths.get(role_name)
            if role_paths and not path:
                continue
            row = deepcopy(original)
            if path:
                row.update(deepcopy(path))
            row["role_branch"] = role
            row["role_eligibility"] = [role_name]
            row["responsibility_ids"] = list(
                (path or original).get("responsibility_ids") or []
            )
            governed_rule_ids = [
                f"governed-rule:{rule_id}"
                for rule_id in original.get("governed_rule_ids") or []
                if rule_id
            ]
            row["responsibility_ids"] = sorted(set(
                row["responsibility_ids"] + governed_rule_ids
            ))
            row["evidence_refs"] = list(
                (path or original).get("evidence_refs") or []
            )
            row["eligible_for_lead_adjudication"] = (
                bool(original.get(gate_key))
                if role == "lead" else False
            )
            row["eligible_for_co_adjudication"] = (
                bool(original.get(gate_key))
                if role == "co" else False
            )
            row.pop("role_evidence", None)
            rows.append(row)
        branch["rows"] = rows
        branch["role_branch"] = role
        branch["excluded_by_prior_phase"] = sorted(set(removed))
        projected.append(branch)
    return projected


def exclude_lead_units_within_work_item(
    ledgers: list[dict[str, Any]],
    lead_decisions: Iterable[dict[str, Any]],
) -> list[dict[str, Any]]:
    """只在同一 WorkItem 内排除主办，保留跨事项的协办资格。

    混合交办文件是多条责任交付链的集合。一个单位可以牵头事项 A，
    同时为事项 B 提供独立审核、数据或属地执行；文档级主办集合不能
    被误用成全局协办黑名单。
    """
    lead_by_item: dict[str, set[str]] = defaultdict(set)
    for decision in lead_decisions:
        if not isinstance(decision, dict) or decision.get("role") != "lead":
            continue
        work_item_id = str(decision.get("work_item_id") or "").strip()
        unit = str(decision.get("unit") or "").strip()
        if work_item_id and unit:
            lead_by_item[work_item_id].add(unit)

    projected: list[dict[str, Any]] = []
    for ledger in ledgers:
        branch = deepcopy(ledger)
        work_item_id = str(branch.get("work_item_id") or "").strip()
        excluded = lead_by_item.get(work_item_id, set())
        removed = [
            str(row.get("unit") or "")
            for row in branch.get("rows") or []
            if str(row.get("unit") or "") in excluded
        ]
        branch["rows"] = [
            row for row in branch.get("rows") or []
            if str(row.get("unit") or "") not in excluded
        ]
        branch["excluded_by_same_work_item_lead"] = sorted(set(removed))
        projected.append(branch)
    return projected


def collapse_collective_member_decisions(
    decisions: list[dict[str, Any]],
    space: KnowledgeSpace,
    packet: dict[str, Any] | None = None,
) -> list[dict[str, Any]]:
    """同一 WorkItem 已选集合主体时，消除其成员的重复协办表达。

    集合及成员形态均来自组织知识的 collective_subject_catalog；
    代码不维护福田街道名单。归并严格限于同一 WorkItem，
    不影响另一事项单独点名的具体单位。
    """
    profiles = space.collective_subject_catalog
    known_units = {
        str(record.get("单位简称") or "").strip()
        for record in space.responsibility_by_id.values()
        if str(record.get("单位简称") or "").strip()
    }
    known_units.update(
        str(record.get("单位简称") or "").strip()
        for record in (space.organizations or {}).get("records") or []
        if str(record.get("单位简称") or "").strip()
    )

    member_index: dict[str, set[str]] = {}
    for profile in profiles:
        collective = str(profile.get("candidate_unit") or "").strip()
        component_forms = {
            str(value).strip()
            for value in profile.get("actor_component_forms") or []
            if str(value).strip()
        }
        if not collective or not component_forms:
            continue
        explicit_members = {
            str(value).strip()
            for value in profile.get("member_units") or []
            if str(value).strip()
        }
        inferred_members = {
            unit
            for unit in known_units
            if unit != collective
            and any(unit.endswith(form) for form in component_forms)
        }
        member_index[collective] = explicit_members | inferred_members

    profile_by_collective = {
        str(profile.get("candidate_unit") or "").strip(): profile
        for profile in profiles
        if str(profile.get("candidate_unit") or "").strip()
    }
    selected_concrete_units = {
        space.canonical_unit(str(decision.get("unit") or ""))
        or str(decision.get("unit") or "").strip()
        for decision in decisions
        if decision.get("role") == "co"
        and (
            space.canonical_unit(str(decision.get("unit") or ""))
            or str(decision.get("unit") or "").strip()
        ) not in profile_by_collective
    }
    selected_collective_units = {
        space.canonical_unit(str(decision.get("unit") or ""))
        or str(decision.get("unit") or "").strip()
        for decision in decisions
        if decision.get("role") == "co"
        and (
            space.canonical_unit(str(decision.get("unit") or ""))
            or str(decision.get("unit") or "").strip()
        ) in profile_by_collective
    }
    selected_by_work_item: dict[str, set[str]] = defaultdict(set)
    selected_document_collectives: set[str] = set()
    for decision in decisions:
        if decision.get("role") != "co":
            continue
        unit = space.canonical_unit(str(decision.get("unit") or "")) or str(
            decision.get("unit") or ""
        ).strip()
        if unit in member_index:
            selected_by_work_item[str(decision.get("work_item_id") or "")].add(unit)
        profile = profile_by_collective.get(unit) or {}
        if profile.get("document_projection_policy") == (
            "named_collective_replaces_inferred_members"
        ):
            selected_document_collectives.add(unit)

    # 只有具体当前主体才阻止集合归并。泛化集合（如“各街道办”）的
    # relation_hint 可能来自模型抽取，不能把它当作“已独立点名的具体单位”，
    # 否则同一文件中更高信号的结构化街道维度无法取代泛化集合。
    explicit_specific_co_units: set[str] = set()
    structured_current_units: set[str] = set()
    for item in (packet or {}).get("work_items") or []:
        for actor in item.get("actors") or []:
            if actor.get("identity_only"):
                continue
            if str(actor.get("relation_hint") or "") not in {"co", "joint"}:
                continue
            unit = space.canonical_unit(str(actor.get("normalized_unit") or ""))
            if unit:
                if unit not in profile_by_collective:
                    explicit_specific_co_units.add(unit)
                if (
                    actor.get("structured_source_fact")
                    and str(actor.get("structured_assignment_scope") or "")
                    == "current_territory_dimension"
                    and str(actor.get("structured_source_evidence_grade") or "")
                    == "E1"
                ):
                    structured_current_units.add(unit)

    collapsed: list[dict[str, Any]] = []
    for decision in decisions:
        row = dict(decision)
        work_item_id = str(row.get("work_item_id") or "")
        unit = space.canonical_unit(str(row.get("unit") or "")) or str(
            row.get("unit") or ""
        ).strip()
        row["unit"] = unit
        covering = next(
            (
                collective
                for collective in sorted(selected_by_work_item.get(work_item_id) or set())
                if unit in member_index.get(collective, set())
            ),
            None,
        )
        document_covering = None
        if row.get("role") == "co" and not covering and selected_document_collectives:
            unit_profile = profile_by_collective.get(unit) or {}
            for collective in sorted(selected_document_collectives):
                collective_profile = profile_by_collective.get(collective) or {}
                parallel_dimensions = set(
                    collective_profile.get("parallel_role_dimensions") or []
                )
                unit_dimension = str(unit_profile.get("role_dimension") or "")
                if unit in selected_document_collectives:
                    continue
                if unit_dimension and unit_dimension in parallel_dimensions:
                    continue
                if unit in explicit_specific_co_units:
                    continue
                document_covering = collective
                break
        covering = covering or document_covering
        profile = profile_by_collective.get(unit) or {}
        if (
            row.get("role") == "co"
            and not covering
            and unit in member_index
            and structured_current_units & member_index.get(unit, set())
        ):
            # 当前具体属地维度是 E1 责任事实；集合成员关系只说明“哪些单位
            # 属于该集合”，不能让集合继续覆盖已经得到具体当前证据的单位。
            covering = sorted(structured_current_units & member_index[unit])[0]
        if (
            row.get("role") == "co"
            and not covering
            and profile.get("role_dimension") == "generic_dynamic_scope"
            and profile.get("concrete_unit_supersession_policy")
            == "approved_decomposition"
        ):
            rank = int(profile.get("specificity_rank") or 0)
            more_specific_collectives = sorted(
                collective
                for collective in selected_collective_units
                if collective != unit
                and str(
                    (profile_by_collective.get(collective) or {}).get(
                        "role_dimension"
                    )
                    or ""
                ) == str(profile.get("role_dimension") or "")
                and int(
                    (profile_by_collective.get(collective) or {}).get(
                        "specificity_rank"
                    )
                    or 0
                ) > rank
            )
            if selected_concrete_units:
                covering = sorted(selected_concrete_units)[0]
            elif more_specific_collectives:
                covering = more_specific_collectives[0]
        if row.get("role") == "co" and covering:
            row["role_before_collapse"] = "co"
            row["role"] = "excluded"
            row["collapsed_into"] = covering
            row["exclusion_reason"] = (
                f"已确认集合主体「{covering}」，「{unit}」仅由职责推断且"
                "未在当前责任句中被独立点名，不重复输出。"
            )
        collapsed.append(row)
    return collapsed


def collapse_document_projection_co_units(
    co_units: Iterable[str],
    space: KnowledgeSpace,
    packet: dict[str, Any] | None = None,
) -> tuple[list[str], list[dict[str, str]]]:
    """文档角色投影后再次执行集合表达去重。

    逐 WorkItem RoleClaim 保持原样；这里只处理文档级展示集合。
    因此“次要事项主办”被投影为文档协办后，若已有受治理的
    机制成员集合覆盖它，只在拟办展示中隐去重复单位，审计事实不丢失。
    """
    synthetic = [
        {
            "unit": str(unit).strip(),
            "role": "co",
            "work_item_id": "__document_projection__",
        }
        for unit in co_units
        if str(unit).strip()
    ]
    collapsed = collapse_collective_member_decisions(synthetic, space, packet)
    retained = sorted({
        str(row.get("unit") or "").strip()
        for row in collapsed
        if row.get("role") == "co" and str(row.get("unit") or "").strip()
    })
    audit = [
        {
            "unit": str(row.get("unit") or ""),
            "collapsed_into": str(row.get("collapsed_into") or ""),
            "reason": str(row.get("exclusion_reason") or ""),
        }
        for row in collapsed
        if row.get("role") == "excluded" and row.get("collapsed_into")
    ]
    return retained, audit


def _responsibility_detail_for_ledgers(
    responsibility_detail: dict[str, Any],
    ledgers: list[dict[str, Any]],
) -> dict[str, Any]:
    ids = {
        str(responsibility_id)
        for ledger in ledgers
        for row in ledger.get("rows") or []
        for responsibility_id in row.get("responsibility_ids") or []
    }
    # 裁决器只需要能判断当前责任的最小证据面；完整职责记录仍保留在
    # responsibility_ledgers/action log 中。长篇治理边界若逐条重复注入，会让多
    # WorkItem 文档的裁决上下文呈线性放大，甚至截断模型输出。
    limits = load_runtime_config().get("technical_limits") or {}
    max_quote = max(80, int(limits.get("max_quote_chars") or 240))
    max_summary = max(80, int(limits.get("max_summary_chars") or 240))
    max_refs = max(1, int(limits.get("max_evidence_refs_per_candidate") or 2))

    def text(value: Any, limit: int) -> str:
        value = str(value or "")
        return value if len(value) <= limit else value[:limit] + "…"

    def evidence_ref(value: Any) -> dict[str, Any] | None:
        if not isinstance(value, dict):
            return None
        result = {
            key: value[key]
            for key in ("source_ref", "locator", "quote")
            if key in value and value[key] not in (None, "")
        }
        if "quote" in result:
            result["quote"] = text(result["quote"], max_quote)
        return result or None

    def compact(record: Any) -> Any:
        if not isinstance(record, dict):
            return record
        result: dict[str, Any] = {}
        for key in (
            "单位简称", "能力用途", "权限性质", "是否有效", "证据等级", "锚点",
            "职责ID", "可承担角色", "召回路径",
        ):
            if key in record and record[key] not in (None, "", []):
                result[key] = record[key]
        for key in ("职责原文", "适用边界", "独立义务", "决策效果"):
            if key in record and record[key] not in (None, ""):
                result[key] = text(record[key], max_summary)
        refs = record.get("证据引用") or record.get("evidence_refs")
        if isinstance(refs, list):
            result["证据引用"] = [
                item for item in (evidence_ref(row) for row in refs[:max_refs])
                if item
            ]
        governed = record.get("治理规则证据")
        if isinstance(governed, dict):
            result["治理规则证据"] = {
                key: (
                    [text(item, max_summary) for item in value]
                    if isinstance(value, list)
                    else text(value, max_summary)
                    if isinstance(value, str)
                    else value
                )
                for key, value in governed.items()
                if value not in (None, "", [])
                and key in {
                    "规则ID", "命中条件", "独立义务", "目标角色", "激活场景",
                    "知识依据", "适用边界", "决策效果",
                }
            }
        return result

    return {
        key: compact(value)
        for key, value in responsibility_detail.items()
        if key in ids
    }


def run_adjudication(
    client: OpenAICompatClient,
    packet: dict[str, Any],
    ledgers: list[dict[str, Any]],
    responsibility_detail: dict[str, Any],
    *,
    space: KnowledgeSpace | None = None,
    case_id: str,
    max_tokens: int | None,
    verbose: bool = False,
    co_client: OpenAICompatClient | None = None,
    co_ledgers: list[dict[str, Any]] | None = None,
    co_ledger_factory: Callable[[set[str]], list[dict[str, Any]]] | None = None,
    prompt_nonpassing_candidates_per_work_item: int | None = None,
    prompt_co_nonpassing_candidates_per_work_item: int | None = None,
    function_first: dict[str, Any] | None = None,
    work_item_route_threshold: int | None = None,
    action_profile_prompt: bool = False,
) -> dict[str, Any]:
    """按事项边界裁决；大事项包按受控批次运行同一裁决器。

    ``work_item_route_threshold`` 表示单次模型裁决允许携带的最大 WorkItem
    数，而不是候选结果阈值。小于等于该值时保持原来的单批路径，避免改变
    普通单事项来文的行为；超过该值时只切分输入 WorkItem，证据、规则和
    后置校验仍由 ``_run_adjudication_single`` 原样执行。
    """
    work_items = [
        item for item in packet.get("work_items") or []
        if isinstance(item, dict) and str(item.get("work_item_id") or "")
    ]
    batch_size = int(work_item_route_threshold or 0)
    if batch_size <= 0 or len(work_items) <= batch_size:
        batch_size = max(1, batch_size)
        return _run_adjudication_single(
            client,
            packet,
            ledgers,
            responsibility_detail,
            space=space,
            case_id=case_id,
            max_tokens=max_tokens,
            verbose=verbose,
            co_client=co_client,
            co_ledgers=co_ledgers,
            co_ledger_factory=co_ledger_factory,
            prompt_nonpassing_candidates_per_work_item=(
                prompt_nonpassing_candidates_per_work_item
            ),
            prompt_co_nonpassing_candidates_per_work_item=(
                prompt_co_nonpassing_candidates_per_work_item
            ),
            function_first=function_first,
            action_profile_prompt=action_profile_prompt,
        )

    batch_plan = batch_work_items_by_groups(
        work_items,
        packet.get("responsibility_groups") or [],
        batch_size,
    )
    batches: list[dict[str, Any]] = []
    for batch_items in batch_plan:
        batch_ids = {
            str(item.get("work_item_id") or "") for item in batch_items
        }
        batch_ledgers = [
            ledger for ledger in ledgers
            if str(ledger.get("work_item_id") or "") in batch_ids
        ]
        batch_co_ledgers = [
            ledger for ledger in (co_ledgers or [])
            if str(ledger.get("work_item_id") or "") in batch_ids
        ] if co_ledgers is not None else None

        def batch_co_factory(
            lead_units: set[str],
            *,
            allowed_ids: set[str] = batch_ids,
        ) -> list[dict[str, Any]]:
            source = (
                co_ledger_factory(lead_units)
                if co_ledger_factory is not None
                else batch_co_ledgers or []
            )
            return [
                ledger for ledger in source
                if str(ledger.get("work_item_id") or "") in allowed_ids
            ]

        batch_packet = dict(packet)
        batch_packet["work_items"] = batch_items
        batch_packet["responsibility_groups"] = [
            group for group in packet.get("responsibility_groups") or []
            if batch_ids.intersection(
                str(item_id) for item_id in group.get("work_item_ids") or []
            )
        ]
        batch_packet["adjudication_batch"] = {
            "index": len(batches) + 1,
            "count": len(batch_plan),
            "work_item_ids": sorted(batch_ids),
        }
        batch_result = _run_adjudication_single(
            client,
            batch_packet,
            batch_ledgers,
            responsibility_detail,
            space=space,
            case_id=case_id,
            max_tokens=max_tokens,
            verbose=verbose,
            co_client=co_client,
            co_ledgers=batch_co_ledgers,
            co_ledger_factory=(
                batch_co_factory if co_ledger_factory is not None else None
            ),
            prompt_nonpassing_candidates_per_work_item=(
                prompt_nonpassing_candidates_per_work_item
            ),
            prompt_co_nonpassing_candidates_per_work_item=(
                prompt_co_nonpassing_candidates_per_work_item
            ),
            function_first=function_first,
            action_profile_prompt=action_profile_prompt,
        )
        batch_result["batch_adjudication"] = batch_packet["adjudication_batch"]
        batches.append(batch_result)

    return _merge_adjudication_batches(batches, case_id=case_id, batch_size=batch_size)


class _LeadReplayClient:
    """Replay an already selected lead set while running the co phase.

    The empty-lead recovery happens after the normal two-phase adjudicator has
    returned.  If it selects an existing bounded candidate, the original
    implementation stopped there and never gave the same WorkItem a chance to
    produce co suggestions.  This adapter supplies the recovered lead claims
    through the normal wire contract, while delegating every other stage to the
    real model client.  It is an in-memory control-flow adapter only: it never
    adds a unit, reads Gold, or writes knowledge.
    """

    def __init__(
        self,
        delegate: Any,
        selected: set[tuple[str, str]],
    ) -> None:
        self._delegate = delegate
        self._selected = {
            (str(work_item_id), str(unit))
            for work_item_id, unit in selected
            if str(work_item_id) and str(unit)
        }

    def __getattr__(self, name: str) -> Any:
        return getattr(self._delegate, name)

    def call_json(self, *, system: str, user: str, stage: str,
                  max_tokens: int | None = None,
                  verbose: bool = False) -> dict[str, Any]:
        if stage not in {"adjudicate_lead", "adjudicate_lead_residual"}:
            return self._delegate.call_json(
                system=system,
                user=user,
                stage=stage,
                max_tokens=max_tokens,
                verbose=verbose,
            )
        try:
            payload = json.loads(user)
        except (TypeError, json.JSONDecodeError):
            payload = {}
        decisions: list[list[Any]] = []
        for row in payload.get("候选") or []:
            if not isinstance(row, list) or len(row) < 4:
                continue
            key = (str(row[1] or ""), str(row[2] or ""))
            if key not in self._selected or not bool(row[3]):
                continue
            decisions.append([
                str(row[0]),
                "lead",
                None,
                ["复用空主办封闭复核选中的已有当前责任候选"],
                {"current": True, "replayed": True},
            ])
        return {
            "wire_schema": "routing-decision-wire/1.1",
            "status": "confirmed" if decisions else "pending",
            "decisions": decisions,
            "unresolved": ([] if decisions else [{
                "reason": "lead_replay_candidate_not_found",
                "detail": "空主办补救候选未出现在当前主办台账",
            }]),
        }


def _dedupe_decisions(rows: list[dict[str, Any]]) -> list[dict[str, Any]]:
    result: list[dict[str, Any]] = []
    seen: set[str] = set()
    for row in rows:
        if not isinstance(row, dict):
            continue
        key = json.dumps(
            {
                "work_item_id": row.get("work_item_id"),
                "unit": row.get("unit"),
                "role": row.get("role"),
            },
            ensure_ascii=False,
            sort_keys=True,
        )
        if key in seen:
            continue
        seen.add(key)
        result.append(row)
    return result


def _dedupe_unresolved(rows: list[dict[str, Any]]) -> list[dict[str, Any]]:
    result: list[dict[str, Any]] = []
    seen: set[str] = set()
    for row in rows:
        if not isinstance(row, dict):
            continue
        key = json.dumps(row, ensure_ascii=False, sort_keys=True)
        if key in seen:
            continue
        seen.add(key)
        result.append(row)
    return result


def _merge_adjudication_batches(
    batches: list[dict[str, Any]],
    *,
    case_id: str,
    batch_size: int,
) -> dict[str, Any]:
    """合并按 WorkItem 批次产生的决定，不跨事项重新猜测角色。"""
    if not batches:
        return {
            "schema_version": "routing-decision-runtime/1.0",
            "case_id": case_id,
            "status": "pending",
            "lead_units": [],
            "co_units": [],
            "decisions": [],
            "unresolved": [],
            "can_auto_submit": False,
            "batch_adjudication": {"batch_count": 0, "batch_size": batch_size},
        }

    lead_phases = [row.get("lead_confirmation") or {} for row in batches]
    co_phases = [row.get("co_confirmation") or {} for row in batches]
    lead_decisions = _dedupe_decisions([
        decision
        for phase in lead_phases
        for decision in phase.get("decisions") or []
    ])
    co_decisions = _dedupe_decisions([
        decision
        for phase in co_phases
        for decision in phase.get("decisions") or []
    ])
    lead_unresolved = _dedupe_unresolved([
        item
        for phase in lead_phases
        for item in phase.get("unresolved") or []
    ])
    co_unresolved = _dedupe_unresolved([
        item
        for phase in co_phases
        for item in phase.get("unresolved") or []
    ])
    lead_units = sorted({
        str(row.get("unit")) for row in lead_decisions if row.get("role") == "lead"
    })
    confirmed_lead_units = sorted({
        str(row.get("unit") or "")
        for row in lead_decisions
        if row.get("role") == "lead"
        and row.get("confirmation_status") == "confirmed"
        and str(row.get("unit") or "")
    })
    suggested_lead_units = sorted({
        str(row.get("unit") or "")
        for row in lead_decisions
        if row.get("role") == "lead"
        and row.get("confirmation_status") == "suggested"
        and str(row.get("unit") or "")
    })
    co_units = sorted({
        str(row.get("unit")) for row in co_decisions if row.get("role") == "co"
    })
    confirmed_co_units = sorted({
        str(row.get("unit") or "")
        for row in co_decisions
        if row.get("role") == "co"
        and row.get("confirmation_status") == "confirmed"
        and str(row.get("unit") or "")
    })
    suggested_co_units = sorted({
        str(row.get("unit") or "")
        for row in co_decisions
        if row.get("role") == "co"
        and row.get("confirmation_status") == "suggested"
        and str(row.get("unit") or "")
    })
    lead_statuses = [str(phase.get("status") or "pending") for phase in lead_phases]
    co_statuses = [str(phase.get("status") or "pending") for phase in co_phases]
    lead_status = (
        "confirmed"
        if all(status == "confirmed" for status in lead_statuses) and not lead_unresolved
        else "pending"
    )
    co_status = (
        "confirmed"
        if all(status == "confirmed" for status in co_statuses) and not co_unresolved
        else "pending"
    )
    lead_phase = {
        "status": lead_status,
        "resolution": (
            "confirmed_nonempty" if lead_units
            else "confirmed_empty" if lead_status == "confirmed"
            else "pending"
        ),
        "lead_units": lead_units,
        "confirmed_lead_units": confirmed_lead_units,
        "suggested_lead_units": suggested_lead_units,
        "decisions": lead_decisions,
        "unresolved": lead_unresolved,
        "work_item_contexts": [
            context
            for phase in lead_phases
            for context in phase.get("work_item_contexts") or []
        ],
    }
    co_phase = {
        "status": co_status,
        "co_units": co_units,
        "confirmed_co_units": confirmed_co_units,
        "suggested_co_units": suggested_co_units,
        "decisions": co_decisions,
        "unresolved": co_unresolved,
    }
    decisions = [
        row for row in [*lead_decisions, *co_decisions]
        if row.get("role") in ("lead", "co", "review")
    ]
    unresolved = _dedupe_unresolved([*lead_unresolved, *co_unresolved])
    requires_human_review = bool(
        suggested_lead_units or suggested_co_units or unresolved
    )
    merged = {
        "schema_version": "routing-decision-runtime/1.0",
        "case_id": case_id,
        "status": (
            "confirmed"
            if lead_status == "confirmed" and co_status == "confirmed"
            and not requires_human_review
            else "pending"
        ),
        "lead_units": lead_units,
        "co_units": co_units,
        "confirmed_lead_units": confirmed_lead_units,
        "suggested_lead_units": suggested_lead_units,
        "confirmed_co_units": confirmed_co_units,
        "suggested_co_units": suggested_co_units,
        "requires_human_review": requires_human_review,
        "decisions": decisions,
        "unresolved": unresolved,
        "lead_confirmation": lead_phase,
        "co_confirmation": co_phase,
        "function_adjudication": {
            "enabled": any(
                bool((batch.get("function_adjudication") or {}).get("enabled"))
                for batch in batches
            ),
            "lead": [
                (batch.get("function_adjudication") or {}).get("lead") or {}
                for batch in batches
            ],
            "co": [
                (batch.get("function_adjudication") or {}).get("co") or {}
                for batch in batches
            ],
        },
        "batch_adjudication": {
            "mode": "work_item_batches",
            "batch_count": len(batches),
            "batch_size": batch_size,
            "batches": [
                (batch.get("batch_adjudication") or {})
                for batch in batches
            ],
        },
        "can_auto_submit": False,
    }
    return merged


def _run_adjudication_single(
    client: OpenAICompatClient,
    packet: dict[str, Any],
    ledgers: list[dict[str, Any]],
    responsibility_detail: dict[str, Any],
    *,
    space: KnowledgeSpace | None = None,
    case_id: str,
    max_tokens: int | None,
    verbose: bool = False,
    co_client: OpenAICompatClient | None = None,
    co_ledgers: list[dict[str, Any]] | None = None,
    co_ledger_factory: Callable[[set[str]], list[dict[str, Any]]] | None = None,
    prompt_nonpassing_candidates_per_work_item: int | None = None,
    prompt_co_nonpassing_candidates_per_work_item: int | None = None,
    function_first: dict[str, Any] | None = None,
    action_profile_prompt: bool = False,
) -> dict[str, Any]:
    """先跨 WorkItem 确认主办，再按 WorkItem 确认协办。"""
    merged: dict[str, Any] = {
        "schema_version": "routing-decision-runtime/1.0",
        "case_id": case_id,
        "status": "pending",
        "lead_units": [],
        "co_units": [],
        "decisions": [],
        "unresolved": [],
        "can_auto_submit": False,
    }
    work_items = {
        str(item.get("work_item_id") or ""): item
        for item in packet.get("work_items") or []
    }
    current_work_item_ids = set(work_items)
    responsibility_groups = [
        group for group in packet.get("responsibility_groups") or []
        if isinstance(group, dict)
        and current_work_item_ids.intersection(
            str(item_id) for item_id in group.get("work_item_ids") or []
        )
    ]
    complexity_routing = packet.get("complexity_routing") or {}
    prompt_work_items = project_grouped_work_items_for_prompt(
        list(work_items.values()), responsibility_groups
    )
    action_profiles = (
        compile_action_profiles_for_prompt(list(work_items.values()), space)
        if action_profile_prompt else []
    )

    lead_ledgers = (
        ledgers
        if all(ledger.get("role_branch") == "lead" for ledger in ledgers)
        else project_ledgers_for_role(ledgers, "lead")
    )
    lead_prompt_ledgers = project_lead_candidates_for_adjudication(
        lead_ledgers,
        max_nonpassing_candidates_per_work_item=(
            prompt_nonpassing_candidates_per_work_item
        ),
    )
    lead_candidate_rows, lead_candidate_index = build_adjudication_wire(
        lead_prompt_ledgers, role="lead"
    )
    function_first_enabled = bool((function_first or {}).get("enabled"))
    lead_function_plan, lead_candidate_index, lead_model_rows = (
        _prepare_function_first_phase(
            candidate_rows=lead_candidate_rows,
            candidate_index=lead_candidate_index,
            role="lead",
            space=space,
            work_item_ids=sorted(work_items),
            work_items=work_items,
            enabled=function_first_enabled,
        )
    )
    lead_function_result = _decode_function_phase(
        lead_function_plan,
        lead_candidate_index,
        role="lead",
        case_id=case_id,
    )
    lead_payload_data = {
        "case_id": case_id,
        "来文处置计划": _processing_plan_for_prompt(
            packet.get("processing_plan") or {}
        ),
        "责任证据": {
            "work_items": prompt_work_items,
            "background_items": packet.get("background_items") or [],
            "missing_facts": packet.get("missing_facts") or [],
        },
        "责任组": responsibility_groups,
        "复杂事项分流": {
            key: complexity_routing.get(key)
            for key in (
                "lane", "reason", "signals", "overflow_work_item_ids",
                "preservation",
            )
            if complexity_routing.get(key) not in (None, "", [])
        },
        "候选列": ADJUDICATION_WIRE_COLUMNS,
        "候选": lead_model_rows,
        "必须显式裁决候选": mandatory_e1_candidate_ids(
            {
                key: value for key, value in lead_candidate_index.items()
                if key in {str(row[0]) for row in lead_model_rows}
            },
            role="lead",
        ),
        "无候选的WorkItem": [
            ledger["work_item_id"] for ledger in lead_prompt_ledgers
            if not ledger.get("rows")
        ],
        "职责明细": _responsibility_detail_for_ledgers(
            responsibility_detail, lead_prompt_ledgers
        ),
        "判别知识": (
            compile_adjudication_guidance(
                space, list(work_items.values()), role="lead"
            )
            if space is not None else {}
        ),
        "裁决阶段": "主办确认",
        "输出契约": _adjudication_wire_instructions("lead"),
    }
    if action_profile_prompt:
        lead_payload_data["动作画像"] = action_profiles
    lead_payload = json.dumps(lead_payload_data, ensure_ascii=False)
    # Legacy LLM-only mode must still execute the phase with an empty candidate
    # set: the model response carries the phase confirmation contract.  Only
    # function-first mode may skip the call after the function has consumed all
    # candidates.
    if lead_model_rows or not function_first_enabled:
        lead_wire_result = client.call_json(
            system=(
                LEAD_ADJUDICATE_SYSTEM
                + (ACTION_PROFILE_ADJUDICATION_GUIDANCE if action_profile_prompt else "")
                + "\n\n"
                + _adjudication_wire_instructions("lead")
            ),
            user=lead_payload,
            stage="adjudicate_lead",
            max_tokens=max_tokens,
            verbose=verbose,
        )
        lead_model_result = decode_adjudication_wire(
            lead_wire_result,
            lead_candidate_index,
            role="lead",
            case_id=case_id,
        )
    else:
        lead_model_result = {
            "status": "confirmed",
            "decisions": [],
            "unresolved": [],
            "lead_units": [],
            "co_units": [],
        }
    for decision in lead_model_result.get("decisions") or []:
        decision["decision_source"] = "llm_adjudication"
        decision["confirmation_status"] = "suggested"

    # 复杂/混合来文使用一次跨事项提示时，模型可能只返回其中一部分
    # WorkItem 的裁决。这里不重新跑整篇文档，也不改变已经形成的函数证明；
    # 只把“具备主办裁决资格但尚未显式裁决”的事项切出来重跑一次。这样
    # WorkItem 仍是裁决边界，局部重跑只是补全事实，不是用模型覆盖确定性结果。
    lead_residual_retry: dict[str, Any] = {
        "enabled": bool(
            function_first_enabled
            and complexity_routing.get("lane") in {"mixed", "complex"}
        ),
        "called": False,
        "missing_before": [],
        "missing_after": [],
    }
    if lead_residual_retry["enabled"]:
        required_for_retry = {
            (str(ledger.get("work_item_id") or ""), str(row.get("unit") or ""))
            for ledger in lead_prompt_ledgers
            for row in ledger.get("rows") or []
            if _candidate_eligible_for_adjudication(row, "lead")
            and "e1_explicit" not in (row.get("recall_paths") or [])
        }
        initial_adjudicated_for_retry = {
            (str(row.get("work_item_id") or ""), str(row.get("unit") or ""))
            for row in [
                *(lead_function_result.get("decisions") or []),
                *(lead_model_result.get("decisions") or []),
            ]
            if isinstance(row, dict) and str(row.get("unit") or "")
        }
        missing_for_retry = sorted(
            required_for_retry - initial_adjudicated_for_retry
        )
        lead_residual_retry["missing_before"] = [
            {"work_item_id": item_id, "unit": unit}
            for item_id, unit in missing_for_retry
        ]
        if missing_for_retry:
            missing_item_ids = {item_id for item_id, _ in missing_for_retry}
            residual_rows = [
                row for row in lead_model_rows
                if (
                    str(row[1]) if len(row) > 1 else "",
                    str(row[2]) if len(row) > 2 else "",
                ) in set(missing_for_retry)
            ]
            residual_items = [
                item for item in work_items.values()
                if str(item.get("work_item_id") or "") in missing_item_ids
            ]
            if residual_rows and residual_items:
                residual_payload = dict(lead_payload_data)
                residual_evidence = dict(
                    lead_payload_data.get("责任证据") or {}
                )
                residual_evidence["work_items"] = project_grouped_work_items_for_prompt(
                    residual_items,
                    [
                        group for group in responsibility_groups
                        if missing_item_ids.intersection(
                            str(item_id)
                            for item_id in group.get("work_item_ids") or []
                        )
                    ],
                )
                residual_payload["责任证据"] = residual_evidence
                residual_payload["责任组"] = [
                    group for group in responsibility_groups
                    if missing_item_ids.intersection(
                        str(item_id)
                        for item_id in group.get("work_item_ids") or []
                    )
                ]
                residual_payload["候选"] = residual_rows
                residual_candidate_index = {
                    key: value for key, value in lead_candidate_index.items()
                    if key in {
                        str(row[0]) for row in residual_rows if row
                    }
                }
                residual_payload["必须显式裁决候选"] = (
                    mandatory_e1_candidate_ids(
                        residual_candidate_index, role="lead"
                    )
                )
                residual_payload["无候选的WorkItem"] = [
                    str(item.get("work_item_id") or "")
                    for item in residual_items
                    if not any(
                        str(row[1]) == str(item.get("work_item_id") or "")
                        for row in residual_rows
                    )
                ]
                residual_payload["裁决阶段"] = "主办确认-混合事项责任链补全"
                residual_result = client.call_json(
                    system=(
                        LEAD_ADJUDICATE_SYSTEM
                        + (ACTION_PROFILE_ADJUDICATION_GUIDANCE if action_profile_prompt else "")
                        + "\n\n"
                        + _adjudication_wire_instructions("lead")
                    ),
                    user=json.dumps(residual_payload, ensure_ascii=False),
                    stage="adjudicate_lead_residual",
                    max_tokens=max_tokens,
                    verbose=verbose,
                )
                residual_decoded = decode_adjudication_wire(
                    residual_result,
                    lead_candidate_index,
                    role="lead",
                    case_id=case_id,
                )
                for row in residual_decoded.get("decisions") or []:
                    if isinstance(row, dict):
                        row["decision_source"] = "llm_adjudication_residual"
                        row["confirmation_status"] = "suggested"
                lead_model_result = {
                    **lead_model_result,
                    "status": (
                        "confirmed"
                        if str(lead_model_result.get("status") or "") == "confirmed"
                        and str(residual_decoded.get("status") or "") == "confirmed"
                        else "pending"
                    ),
                    "decisions": [
                        *(lead_model_result.get("decisions") or []),
                        *(residual_decoded.get("decisions") or []),
                    ],
                    "unresolved": [
                        *(lead_model_result.get("unresolved") or []),
                        *(residual_decoded.get("unresolved") or []),
                    ],
                }
                lead_residual_retry["called"] = True

        final_adjudicated_for_retry = {
            (str(row.get("work_item_id") or ""), str(row.get("unit") or ""))
            for row in [
                *(lead_function_result.get("decisions") or []),
                *(lead_model_result.get("decisions") or []),
            ]
            if isinstance(row, dict) and str(row.get("unit") or "")
        }
        lead_residual_retry["missing_after"] = [
            {"work_item_id": item_id, "unit": unit}
            for item_id, unit in sorted(
                required_for_retry - final_adjudicated_for_retry
            )
        ]
    # 本体已经对某一 WorkItem 给出闭合主办证明时，LLM 只负责其它未闭合
    # 候选的解释，不能再把同一事项扩成第二组主办。被锁定事项的模型
    # lead/review 结果转为排除留痕，避免语义阶段反向覆盖确定性证明。
    locked_leads = {
        str(key): {str(unit) for unit in value or []}
        for key, value in (
            (lead_function_result.get("function_adjudication") or {})
            .get("locked_lead_by_work_item") or {}
        ).items()
    }
    lead_model_result = _protect_locked_lead_decisions(
        lead_model_result, locked_leads
    )
    lead_result = {
        **lead_model_result,
        "status": (
            "confirmed"
            if (
                str(lead_function_result.get("status") or "confirmed")
                == "confirmed"
                and str(lead_model_result.get("status") or "confirmed")
                == "confirmed"
                and not lead_function_result.get("unresolved")
                and not lead_model_result.get("unresolved")
            )
            else "pending"
        ),
        "decisions": [
            *(lead_function_result.get("decisions") or []),
            *(lead_model_result.get("decisions") or []),
        ],
        "unresolved": [
            *(lead_function_result.get("unresolved") or []),
            *(lead_model_result.get("unresolved") or []),
        ],
    }
    if lead_function_result.get("function_adjudication"):
        lead_result["function_adjudication"] = lead_function_result[
            "function_adjudication"
        ]
    lead_result["residual_adjudication"] = lead_residual_retry
    lead_decisions = [
        row for row in lead_result.get("decisions") or []
        if isinstance(row, dict) and row.get("role") in ("lead", "excluded", "review")
    ]
    lead_units = sorted({
        str(row.get("unit")) for row in lead_decisions if row.get("role") == "lead"
    })
    confirmed_lead_units = sorted({
        str(row.get("unit") or "")
        for row in lead_decisions
        if row.get("role") == "lead"
        and row.get("confirmation_status") == "confirmed"
        and str(row.get("unit") or "")
    })
    suggested_lead_units = sorted({
        str(row.get("unit") or "")
        for row in lead_decisions
        if row.get("role") == "lead"
        and row.get("confirmation_status") == "suggested"
        and str(row.get("unit") or "")
    })
    required_lead_candidates = {
        (str(ledger.get("work_item_id") or ""), str(row.get("unit") or ""))
        for ledger in lead_prompt_ledgers
        for row in ledger.get("rows") or []
        if _candidate_eligible_for_adjudication(row, "lead")
        and "e1_explicit" not in (row.get("recall_paths") or [])
    }
    adjudicated_lead_candidates = {
        (str(row.get("work_item_id") or ""), str(row.get("unit") or ""))
        for row in lead_decisions
    }
    # V6 的候选台账是按 WorkItem 独立裁决的契约：模型确认了一个事项的
    # 主办，并不代表其它事项的候选已经被裁决。旧逻辑只在 lead_units 为空
    # 时检查遗漏，导致“部分主办 + 其余候选静默丢失”的混合交办结果。
    missing_lead_candidates = sorted(
        required_lead_candidates - adjudicated_lead_candidates
    )
    lead_unresolved = list(lead_result.get("unresolved") or [])
    lead_unresolved.extend({
        "work_item_id": work_item_id,
        "unit": unit,
        "reason": "lead_candidate_not_adjudicated",
        "detail": "具备主办裁决资格的候选未显式裁决",
    } for work_item_id, unit in missing_lead_candidates)
    lead_model_confirmed = (
        str(lead_result.get("status") or "") == "confirmed"
        and not lead_unresolved
    )
    if lead_model_confirmed and lead_units:
        lead_status = "confirmed"
        lead_resolution = "confirmed_nonempty"
    elif lead_model_confirmed:
        lead_status = "confirmed"
        lead_resolution = "confirmed_empty"
    else:
        lead_status = "pending"
        lead_resolution = "pending"
    merged["lead_confirmation"] = {
        "status": lead_status,
        "resolution": lead_resolution,
        "lead_units": lead_units,
        "confirmed_lead_units": confirmed_lead_units,
        "suggested_lead_units": suggested_lead_units,
        "decisions": lead_decisions,
        "unresolved": lead_unresolved,
        "residual_adjudication": lead_residual_retry,
    }
    merged["decisions"] = lead_decisions
    merged["lead_units"] = lead_units

    # 主办阶段必须先完成 E1 完整性门禁，再允许协办裁决。这里只检查主办资格的 E1，
    # 协办 E1 仍然留到协办阶段结束后的统一门禁。
    lead_e1_ledgers = []
    for ledger in lead_ledgers:
        lead_rows = [
            row for row in ledger.get("rows") or []
            if "e1_explicit" in (row.get("recall_paths") or [])
            and [str(role) for role in row.get("role_eligibility") or []] == ["主办"]
        ]
        if lead_rows:
            lead_e1_ledgers.append({**ledger, "rows": lead_rows})
    if lead_e1_ledgers:
        merged["co_confirmation"] = {
            "status": "confirmed",
            "co_units": [],
            "decisions": [],
            "unresolved": [],
        }
        enforce_explicit_e1_completeness(merged, lead_e1_ledgers)
        lead_status = str(
            (merged.get("lead_confirmation") or {}).get("status") or "pending"
        )

    # 主办必须在协办启动前完成证据校验。此前生产链在两个 LLM 阶段之后才校验，
    # 会把最终被降级的伪主办作为“已确认主办”传给协办并错误排除它。
    lead_violations: list[dict[str, Any]] = []
    if space is not None:
        lead_violations = validate_decision(
            merged,
            lead_ledgers,
            space,
            work_items=list(packet.get("work_items") or []),
        )
        if lead_violations:
            merged = _demote_violating_claims(merged, lead_violations)
            merged["lead_validation_violations"] = lead_violations
        lead_status = str(
            (merged.get("lead_confirmation") or {}).get("status") or "pending"
        )
        lead_units = list(merged.get("lead_units") or [])

    confirmed_lead_decisions = [
        row for row in (merged.get("lead_confirmation") or {}).get("decisions") or []
        if isinstance(row, dict) and row.get("role") == "lead"
    ]
    confirmed_lead_work_item_ids = {
        str(row.get("work_item_id") or "")
        for row in confirmed_lead_decisions
        if str(row.get("work_item_id") or "")
    }
    # 协办的执行边界是已确认的 WorkItem，而不是整份文档是否被场景分类为
    # “混合多事项”。普通通知、通报和函件同样可能出现部分责任链已确认、
    # 另一部分证据不足的情况；此时已确认事项仍应继续裁决协办，未确认事项
    # 留在 unresolved/review，不能把整份文档的协办一起短路掉。
    explicit_e1_block = any(
        isinstance(row, dict)
        and str(row.get("reason") or "") == "explicit_e1_not_adjudicated"
        for row in lead_unresolved
    )
    partial_co = bool(confirmed_lead_work_item_ids) and not explicit_e1_block
    if lead_status != "confirmed" and not partial_co:
        co_unresolved = [{
            "work_item_id": str(ledger.get("work_item_id") or ""),
            "reason": "lead_not_confirmed",
            "detail": "主办集合未确认，协办阶段未启动",
        } for ledger in ledgers]
        merged["co_confirmation"] = {
            "status": "pending",
            "co_units": [],
            "decisions": [],
            "unresolved": co_unresolved,
        }
        merged["decisions"] = [
            row for row in lead_decisions if row.get("role") in ("lead", "review")
        ]
        merged["lead_units"] = lead_units
        merged["co_units"] = []
        merged["confirmed_lead_units"] = confirmed_lead_units
        merged["suggested_lead_units"] = suggested_lead_units
        merged["confirmed_co_units"] = []
        merged["suggested_co_units"] = []
        merged["unresolved"] = [
            *merged["lead_confirmation"]["unresolved"],
            *co_unresolved,
        ]
        merged["requires_human_review"] = True
        merged["status"] = "pending"
        return merged

    lead_work_item_contexts = _compile_lead_work_item_contexts(
        confirmed_lead_decisions,
    )
    merged["lead_confirmation"]["work_item_contexts"] = lead_work_item_contexts

    co_source = (
        co_ledger_factory(set(lead_units))
        if co_ledger_factory is not None
        else co_ledgers if co_ledgers is not None else ledgers
    )
    # 角色隔离必须以 WorkItem 为边界。文档级主办集合不能作为全局
    # 协办黑名单，否则混合交办中“事项 A 主办、事项 B 协办”的单位会被误删。
    co_ledgers = project_ledgers_for_role(co_source, "co")
    co_ledgers = exclude_lead_units_within_work_item(
        co_ledgers, confirmed_lead_decisions
    )
    if partial_co:
        co_ledgers = [
            ledger for ledger in co_ledgers
            if str(ledger.get("work_item_id") or "")
            in confirmed_lead_work_item_ids
        ]
    if space is not None:
        # 协办候选在主办冻结后才延迟生成。其受治理规则证据也必须在这里
        # 增量编译，否则裁决器只看得到 governed-rule:* 标识，看不到该规则
        # 的命中条件、独立义务和适用边界。
        responsibility_detail.update(
            collect_responsibility_detail(space, co_ledgers)
        )

    co_prompt_ledgers = (
        project_collective_member_candidates_for_adjudication(
            co_ledgers, space, packet
        )
        if space is not None else co_ledgers
    )
    co_prompt_ledgers = project_co_candidates_for_adjudication(
        co_prompt_ledgers,
        max_nonpassing_candidates_per_work_item=(
            prompt_co_nonpassing_candidates_per_work_item
            if prompt_co_nonpassing_candidates_per_work_item is not None
            else prompt_nonpassing_candidates_per_work_item
        ),
    )
    merged["prompt_candidate_projection"] = {
        "lead": [
            dict(ledger.get("lead_prompt_projection") or {})
            for ledger in lead_prompt_ledgers
        ],
        "co": [
            dict(ledger.get("co_prompt_projection") or {})
            for ledger in co_prompt_ledgers
        ],
        "full_ledgers_retained": True,
        "selection_boundary": (
            "协办过闸候选全部送入模型，并保留定量未过闸候选用于复核；"
            "完整召回台账与压缩清单保留在运行结果"
        ),
    }
    co_work_items = [
        item for item in work_items.values()
        if not partial_co
        or str(item.get("work_item_id") or "") in confirmed_lead_work_item_ids
    ]
    co_candidate_rows, co_candidate_index = build_adjudication_wire(
        co_prompt_ledgers, role="co"
    )
    co_function_plan, co_candidate_index, co_model_rows = (
        _prepare_function_first_phase(
            candidate_rows=co_candidate_rows,
            candidate_index=co_candidate_index,
            role="co",
            space=space,
            work_item_ids=[
                str(item.get("work_item_id") or "")
                for item in co_work_items
                if str(item.get("work_item_id") or "")
            ],
            work_items=work_items,
            enabled=function_first_enabled,
        )
    )
    co_function_result = _decode_function_phase(
        co_function_plan,
        co_candidate_index,
        role="co",
        case_id=case_id,
    )
    co_payload_data = {
        "case_id": case_id,
        "来文处置计划": _processing_plan_for_prompt(
            packet.get("processing_plan") or {}
        ),
        "责任证据": {
            "work_items": project_grouped_work_items_for_prompt(
                co_work_items,
                [
                    group for group in responsibility_groups
                    if set(str(item_id) for item_id in group.get("work_item_ids") or [])
                    .intersection(
                        str(item.get("work_item_id") or "")
                        for item in co_work_items
                    )
                ],
            ),
            "background_items": packet.get("background_items") or [],
            "missing_facts": packet.get("missing_facts") or [],
        },
        "责任组": [
            group for group in responsibility_groups
            if set(str(item_id) for item_id in group.get("work_item_ids") or [])
            .intersection(str(item.get("work_item_id") or "") for item in co_work_items)
        ],
        "复杂事项分流": {
            key: complexity_routing.get(key)
            for key in (
                "lane", "reason", "signals", "overflow_work_item_ids",
                "preservation",
            )
            if complexity_routing.get(key) not in (None, "", [])
        },
        "候选列": ADJUDICATION_WIRE_COLUMNS,
        "候选": co_model_rows,
        "必须显式裁决候选": mandatory_e1_candidate_ids(
            {
                key: value for key, value in co_candidate_index.items()
                if key in {str(row[0]) for row in co_model_rows}
            },
            role="co",
        ),
        "无候选的WorkItem": [
            str(ledger.get("work_item_id") or "")
            for ledger in co_prompt_ledgers
            if not ledger.get("rows")
        ],
        "职责明细": _responsibility_detail_for_ledgers(
            responsibility_detail, co_prompt_ledgers
        ),
        "判别知识": (
            compile_adjudication_guidance(
                space, co_work_items, role="co"
            )
            if space is not None else {}
        ),
        "已确认主办": lead_units,
        "主办确认状态": lead_status,
        "主办事项映射": lead_work_item_contexts,
        "裁决阶段": "协办确认",
        "输出契约": _adjudication_wire_instructions("co"),
    }
    if action_profile_prompt:
        co_payload_data["动作画像"] = [
            profile for profile in action_profiles
            if str(profile.get("work_item_id") or "") in {
                str(item.get("work_item_id") or "") for item in co_work_items
            }
        ]
    co_payload = json.dumps(co_payload_data, ensure_ascii=False)
    # Keep the same compatibility boundary as the lead phase.  An empty
    # function-first residual means "already adjudicated"; an empty legacy
    # candidate list still requires the model phase response.
    if co_model_rows or not function_first_enabled:
        # 协办是多候选、独立义务判别，与主办的核心责任竞争不同；允许按阶段
        # 注入更强模型。未传入时严格复用主模型，保持原有单模型路径不变。
        co_adjudication_client = co_client or client
        co_wire_result = co_adjudication_client.call_json(
            system=(
                CO_ADJUDICATE_SYSTEM
                + (ACTION_PROFILE_ADJUDICATION_GUIDANCE if action_profile_prompt else "")
                + "\n\n"
                + _adjudication_wire_instructions("co")
            ),
            user=co_payload,
            stage="adjudicate_co",
            max_tokens=max_tokens,
            verbose=verbose,
        )
        co_model_result = decode_adjudication_wire(
            co_wire_result,
            co_candidate_index,
            role="co",
            case_id=case_id,
        )
    else:
        co_model_result = {
            "status": "confirmed",
            "decisions": [],
            "unresolved": [],
            "lead_units": [],
            "co_units": [],
        }
    for decision in co_model_result.get("decisions") or []:
        decision["decision_source"] = "llm_adjudication"
        decision["confirmation_status"] = "suggested"
    co_result = {
        **co_model_result,
        "status": (
            "confirmed"
            if (
                str(co_function_result.get("status") or "confirmed")
                == "confirmed"
                and str(co_model_result.get("status") or "confirmed")
                == "confirmed"
                and not co_function_result.get("unresolved")
                and not co_model_result.get("unresolved")
            )
            else "pending"
        ),
        "decisions": [
            *(co_function_result.get("decisions") or []),
            *(co_model_result.get("decisions") or []),
        ],
        "unresolved": [
            *(co_function_result.get("unresolved") or []),
            *(co_model_result.get("unresolved") or []),
        ],
    }
    if co_function_result.get("function_adjudication"):
        co_result["function_adjudication"] = co_function_result[
            "function_adjudication"
        ]
    co_decisions = [
        row for row in co_result.get("decisions") or []
        if isinstance(row, dict) and row.get("role") in ("co", "excluded", "review")
    ]
    co_unresolved = list(co_result.get("unresolved") or [])
    if partial_co:
        co_unresolved.extend({
            "work_item_id": work_item_id,
            "reason": "lead_not_confirmed",
            "detail": "该责任链主办尚未确认，协办继续待复核",
        } for work_item_id in sorted(
            set(work_items) - confirmed_lead_work_item_ids
        ))
    co_status = (
        "confirmed"
        if str(co_result.get("status") or "") == "confirmed"
        else "pending"
    )
    if co_unresolved:
        co_status = "pending"
    if space is not None:
        co_decisions = collapse_collective_member_decisions(
            co_decisions, space, packet
        )
    co_units = sorted({
        str(row.get("unit")) for row in co_decisions if row.get("role") == "co"
    })
    confirmed_co_units = sorted({
        str(row.get("unit") or "")
        for row in co_decisions
        if row.get("role") == "co"
        and row.get("confirmation_status") == "confirmed"
        and str(row.get("unit") or "")
    })
    suggested_co_units = sorted({
        str(row.get("unit") or "")
        for row in co_decisions
        if row.get("role") == "co"
        and row.get("confirmation_status") == "suggested"
        and str(row.get("unit") or "")
    })
    merged["co_confirmation"] = {
        "status": co_status,
        "co_units": co_units,
        "confirmed_co_units": confirmed_co_units,
        "suggested_co_units": suggested_co_units,
        "decisions": co_decisions,
        "unresolved": co_unresolved,
    }
    merged["function_adjudication"] = {
        "enabled": function_first_enabled,
        "lead": lead_result.get("function_adjudication") or {},
        "co": co_result.get("function_adjudication") or {},
    }
    # 扁平 decisions 只保留最终角色和待复核，分阶段的排除记录留在各确认块。
    merged["decisions"] = [
        row for row in [*lead_decisions, *co_decisions]
        if row.get("role") in ("lead", "co", "review")
    ]
    merged["lead_units"] = lead_units
    merged["co_units"] = co_units
    merged["confirmed_lead_units"] = confirmed_lead_units
    merged["suggested_lead_units"] = suggested_lead_units
    merged["confirmed_co_units"] = confirmed_co_units
    merged["suggested_co_units"] = suggested_co_units
    merged["unresolved"] = [
        *merged["lead_confirmation"]["unresolved"],
        *co_unresolved,
    ]
    merged["requires_human_review"] = bool(
        suggested_lead_units or suggested_co_units or merged["unresolved"]
    )
    merged["status"] = (
        "confirmed"
        if (
            lead_status == "confirmed"
            and co_status == "confirmed"
            and not merged["requires_human_review"]
        )
        else "pending"
    )
    return merged


def collect_responsibility_detail(
    space: KnowledgeSpace,
    ledgers: list[dict[str, Any]],
) -> dict[str, Any]:
    """过闸候选引用到的职责原文与锚点。模型要引证据，就得看得到证据。

    所有候选都收职责原文。台账可以压缩字段，但裁决器不能失去判断低分候选的
    责任依据，否则布尔资格边界在实现上不成立。
    """
    detail: dict[str, Any] = {}
    for ledger in ledgers:
        for row in ledger["rows"]:
            raw_governed_evidence = row.get("governed_rule_evidence")
            if isinstance(raw_governed_evidence, dict):
                governed_items = [raw_governed_evidence]
            elif isinstance(raw_governed_evidence, list):
                governed_items = raw_governed_evidence
            else:
                governed_items = []
            governed_evidence = {
                f"governed-rule:{item.get('规则ID')}": item
                for item in governed_items
                if isinstance(item, dict) and str(item.get("规则ID") or "")
            }
            grade_by_responsibility: dict[str, str] = {}
            for path in (row.get("role_evidence") or {}).values():
                if not isinstance(path, dict):
                    continue
                grade = str(path.get("evidence_grade") or "")
                for responsibility_id in path.get("responsibility_ids") or []:
                    if grade:
                        grade_by_responsibility[str(responsibility_id)] = grade
            for responsibility_id in row.get("responsibility_ids") or []:
                record = space.responsibility_by_id.get(responsibility_id)
                if responsibility_id in detail:
                    continue
                if record:
                    detail[responsibility_id] = {
                        "单位简称": record.get("单位简称"),
                        "职责原文": record.get("职责原文"),
                        "能力用途": semantic_projection(record)["能力用途"],
                        "权限性质": semantic_projection(record)["权限性质"],
                        "是否有效": is_runtime_valid(record),
                        "证据等级": grade_by_responsibility.get(
                            str(responsibility_id),
                            str(row.get("evidence_grade") or ""),
                        ),
                        "锚点": record.get("锚点"),
                    }
                    continue
                rule_evidence = governed_evidence.get(responsibility_id)
                if rule_evidence:
                    detail[responsibility_id] = {
                        "单位简称": row.get("unit"),
                        "职责原文": rule_evidence.get("独立义务"),
                        "能力用途": "责任能力",
                        "权限性质": row.get("permission_natures") or ["独立执行"],
                        "是否有效": is_runtime_valid(row),
                        "证据等级": row.get("evidence_grade"),
                        "锚点": rule_evidence.get("知识依据"),
                        "治理规则证据": rule_evidence,
                    }
                    continue

                # 运行时召回（例如附件审阅上下文、对口投影）没有静态
                # responsibility_by_id 记录，也未必有 governed-rule 证据。
                # 不能静默丢掉，否则裁决器只能看到一个 ID，不知道候选从哪
                # 来；也不能把它伪装成已发布职责。用台账行的当前证据构成
                # 最小候选详情，并明确单一运行有效性。
                refs = [
                    ref for ref in (row.get("evidence_refs") or [])
                    if isinstance(ref, dict) and str(ref.get("quote") or "").strip()
                ]
                role_evidence = row.get("role_evidence") or {}
                if isinstance(role_evidence, dict):
                    refs.extend(
                        ref for ref in (role_evidence.get("证据引用") or [])
                        if isinstance(ref, dict) and str(ref.get("quote") or "").strip()
                    )
                first_ref = refs[0] if refs else {}
                detail[responsibility_id] = {
                    "单位简称": row.get("unit"),
                    "职责原文": str(
                        first_ref.get("quote")
                        or row.get("obligation_text")
                        or ""
                    ),
                    "能力用途": semantic_projection(row)["能力用途"],
                    "权限性质": semantic_projection(row)["权限性质"],
                    "是否有效": is_runtime_valid(row),
                    "证据等级": row.get("evidence_grade"),
                    "锚点": first_ref.get("locator") or row.get("work_item_id"),
                    "证据引用": refs[:3],
                    "召回路径": list(row.get("recall_paths") or []),
                    "候选标记": True,
                    "只能复核": bool(
                        row.get("forced_review")
                        or row.get("candidate_only")
                        or row.get("review_context_only")
                        or not is_runtime_valid(row)
                    ),
                }
    return detail


def normalize_decision_units(
    decision: dict[str, Any],
    space: KnowledgeSpace,
) -> dict[str, Any]:
    """Normalize every public RoleClaim view after source projections.

    Current-assignment adapters preserve the unit spelling found in an OA
    form.  A later deterministic proof projection can therefore introduce a
    surface form after the ordinary validator has already run.  Normalize
    the flat and phase-local claims at the final boundary so exact consumers
    see one ontology identity while ``unit_as_written`` keeps provenance.
    This helper only changes representation and never creates, removes, or
    re-roles a claim.
    """
    def canonical(raw: Any) -> str:
        value = str(raw or "").strip()
        if not value:
            return ""
        return str(space.canonical_unit(value) or value).strip()

    def claims_in(container: Any) -> None:
        if not isinstance(container, list):
            return
        for claim in container:
            if not isinstance(claim, dict):
                continue
            raw = str(claim.get("unit") or "").strip()
            if not raw:
                continue
            value = canonical(raw)
            if value and value != raw:
                claim["unit_as_written"] = raw
                claim["unit"] = value

    def values_in(container: Any, key: str) -> None:
        if not isinstance(container, dict) or not isinstance(container.get(key), list):
            return
        normalized = {canonical(value) for value in container.get(key) or []}
        container[key] = sorted(value for value in normalized if value)

    claims_in(decision.get("decisions"))
    for phase_name in ("lead_confirmation", "co_confirmation"):
        phase = decision.get(phase_name)
        if not isinstance(phase, dict):
            continue
        claims_in(phase.get("decisions"))
        for key in (
            "lead_units", "co_units", "confirmed_lead_units",
            "suggested_lead_units", "confirmed_co_units",
            "suggested_co_units",
        ):
            values_in(phase, key)
    for key in (
        "lead_units", "co_units", "confirmed_lead_units",
        "suggested_lead_units", "confirmed_co_units", "suggested_co_units",
    ):
        values_in(decision, key)
    return decision


def validate_decision(
    decision: dict[str, Any],
    ledgers: list[dict[str, Any]],
    space: KnowledgeSpace,
    work_items: list[dict[str, Any]] | None = None,
) -> list[dict[str, Any]]:
    """校验证据链真实性，区分硬错误与审计告警。

    角色是裁决 Skill 的产出。当前责任声明的语义绑定问题只作为 warning；
    只有结构、实体边界和引用真实性等硬错误才允许后续安全闸门降级角色。

    LLM 用来文原文写法（区住建局），台账用简称（住建局）。校验前先过归一表，
    否则写法不一致就判「单位不在台账内」——那不是真的违规，是机械工作没做完。
    同时把 claim 里的 unit 原地归一，保证后续合并 lead_units/co_units 不出现
    两种写法的同一单位。
    """
    decision.setdefault("ontology_contracts", {})["validation"] = (
        contract_receipt(space.runtime_contract("validation"))
    )
    def normalize_unit(raw: str) -> str:
        value = str(raw or "").strip()
        return space.canonical_unit(value) or value

    rows_by_key = {
        (led["work_item_id"], row["unit"], str(led.get("role_branch") or "")): row
        for led in ledgers
        for row in led["rows"]
    }
    known_units = {row["unit"] for row in rows_by_key.values()}
    known_responsibility_ids = {
        str(responsibility_id)
        for row in rows_by_key.values()
        for responsibility_id in row.get("responsibility_ids") or []
    }
    work_items_by_id = {
        str(item.get("work_item_id") or ""): item
        for item in (work_items or [])
        if isinstance(item, dict) and str(item.get("work_item_id") or "")
    }
    violations: list[dict[str, Any]] = []

    def flag(
        claim: dict[str, Any],
        rule: str,
        detail: str,
        *,
        severity: str = "error",
    ) -> None:
        violations.append({
            "unit": claim.get("unit"),
            "work_item_id": claim.get("work_item_id"),
            "role": claim.get("role"),
            "rule": rule,
            "severity": severity,
            "detail": detail,
        })

    def fact_texts(item: dict[str, Any], field: str) -> list[str]:
        values: list[str] = []
        for raw in item.get(field) or []:
            if isinstance(raw, dict):
                value = str(raw.get("text") or "").strip()
            else:
                value = str(raw or "").strip()
            if value:
                values.append(value)
        obligation = str(item.get("obligation_text") or "").strip()
        if obligation:
            values.append(obligation)
        return values

    def traceable(value: Any, facts: list[str]) -> bool:
        token = "".join(str(value or "").split())
        if not token:
            return False
        return any(
            token in "".join(fact.split())
            or "".join(fact.split()) in token
            for fact in facts
            if str(fact).strip()
        )

    def validate_current_responsibility_claim(
        role_claim: dict[str, Any],
        candidate: dict[str, Any],
        role: str,
    ) -> bool:
        def warn(rule: str, detail: str) -> None:
            # 当前责任声明是模型对业务语义的可审计解释。Python 可以发现
            # 缺项、词面差异或召回路径差异，但不能据此推翻模型的业务结论。
            flag(role_claim, rule, detail, severity="warning")

        role_name = "主办" if role == "lead" else "协办"
        current = role_claim.get("current_responsibility_claim")
        if not isinstance(current, dict):
            warn(
                "current_responsibility_claim_missing",
                f"{role_name}必须声明当前动作、对象和责任依据",
            )
            return False
        contract = space.current_responsibility_claim_schema or {}
        bases = contract.get(f"{role_name}依据") or {}
        basis = str(current.get("basis") or "").strip()
        if basis not in bases:
            warn(
                "current_responsibility_basis_invalid",
                f"当前{role_name}依据不在受治理目录: {basis or '<empty>'}",
            )
            return False
        required_fields = list(contract.get("全局必填") or [])
        required_fields.extend(bases[basis].get("必填") or [])
        for field in dict.fromkeys(str(value) for value in required_fields):
            if not str(current.get(field) or "").strip():
                warn(
                    "current_responsibility_field_missing",
                    f"{basis} 缺少必填字段 {field}",
                )
        for field, expected in (contract.get("固定值") or {}).items():
            if current.get(field) != expected:
                warn(
                    "current_responsibility_fixed_value_mismatch",
                    f"{field} 必须为 {expected!r}",
                )
        item = work_items_by_id.get(str(role_claim.get("work_item_id") or ""))
        if item is not None:
            bindings = contract.get("WorkItem字段绑定") or {}
            for claim_field, item_field in bindings.items():
                value = current.get(claim_field)
                if value and not traceable(value, fact_texts(item, item_field)):
                    warn(
                        f"current_responsibility_{claim_field}_not_in_work_item",
                        f"{claim_field} 未绑定当前 WorkItem 原文事实: {value}",
                    )
        required_paths = {
            str(value)
            for value in bases[basis].get("允许当前证据路径") or []
            if str(value)
        }
        if required_paths:
            paths = {
                str(value)
                for value in candidate.get("recall_paths") or []
                if str(value)
            }
            if not paths.intersection(required_paths):
                warn(
                    "current_responsibility_evidence_path_missing",
                    f"{basis} 缺少允许的当前责任证据路径",
                )
        return True

    for claim in decision.get("decisions") or []:
        raw_unit = str(claim.get("unit") or "")
        unit = normalize_unit(raw_unit)
        if unit != raw_unit:
            # 原地归一，让下游合并 lead_units/co_units 时只有一种写法。
            claim["unit"] = unit
            claim["unit_as_written"] = raw_unit
        work_item_id = str(claim.get("work_item_id") or "")
        role = str(claim.get("role") or "")
        wanted_branch = "lead" if role == "lead" else "co" if role == "co" else ""
        row = rows_by_key.get((work_item_id, unit, wanted_branch))
        if row is None:
            row = next(
                (
                    candidate
                    for (item_id, candidate_unit, _), candidate in rows_by_key.items()
                    if item_id == work_item_id and candidate_unit == unit
                ),
                None,
            )

        if row is None:
            flag(claim, "unit_not_in_ledger",
                 f"单位不在该 WorkItem 台账内（台账单位: {sorted(known_units)[:6]}）")
            continue
        if role not in ("lead", "co", "excluded", "review"):
            flag(claim, "bad_role", f"role 取值非法: {role!r}")
        if role in ("lead", "co"):
            role_name = "主办" if role == "lead" else "协办"
            role_path = (row.get("role_evidence") or {}).get(role_name) or row
            if role_path.get("forced_review", row.get("forced_review")):
                flag(claim, "candidate_cannot_hold_role",
                     "职责知识未生效，只能 review")
            if row.get("external_org"):
                flag(claim, "external_org_cannot_hold_role",
                     "区外机构不得产出角色")
            current_claim_valid = validate_current_responsibility_claim(
                claim, role_path, role
            )
            if role == "lead":
                if not _candidate_eligible_for_adjudication(row, "lead"):
                    flag(
                        claim,
                        "lead_candidate_ineligible",
                        "候选缺少已治理知识与当前 WorkItem 责任连接",
                    )
            gate_key = (
                "eligible_for_lead_adjudication"
                if role == "lead"
                else "eligible_for_co_adjudication"
            )
            gate_deviation = str(claim.get("gate_deviation") or "").strip()
            if role == "co" and not _candidate_eligible_for_adjudication(
                row, "co"
            ):
                if not gate_deviation:
                    flag(claim, "gate_deviation_missing",
                         f"纳入无资格候选（{gate_key}=false）但未说明 gate_deviation")
                if not current_claim_valid:
                    flag(
                        claim,
                        "co_current_responsibility_claim_required",
                        "无协办资格的候选必须形成受治理的当前独立贡献声明",
                    )
            role_responsibility_ids = {
                str(responsibility_id)
                for responsibility_id in role_path.get("responsibility_ids") or []
            }
            for responsibility_id in claim.get("responsibility_ids") or []:
                if str(responsibility_id) not in known_responsibility_ids:
                    flag(claim, "unknown_responsibility_id",
                         f"职责 ID 不存在: {responsibility_id}")
                elif role_responsibility_ids and str(
                    responsibility_id
                ) not in role_responsibility_ids:
                    flag(claim, "responsibility_not_for_role",
                         f"职责 ID 不是该单位的{role_name}证据路径: {responsibility_id}")
            if not claim.get("evidence_refs"):
                source_refs = next(
                    (
                        list(ledger.get("evidence_refs") or [])
                        for ledger in ledgers
                        if str(ledger.get("work_item_id") or "") == work_item_id
                        and ledger.get("evidence_refs")
                    ),
                    [],
                )
                if source_refs:
                    claim["evidence_refs"] = source_refs
                    claim["evidence_binding"] = "runtime_work_item_source"
                else:
                    flag(claim, "evidence_refs_missing", "纳入角色但无原文证据")
            for concept_id in claim.get("matched_concept_ids") or []:
                if str(concept_id) not in space.concept_by_id:
                    flag(claim, "unknown_concept_id",
                         f"概念 ID 不存在: {concept_id}")

    # Phase-local confirmations can contain a surface form copied from an
    # external assignment source (for example ``区发改局``) while the
    # governed ledger uses its canonical unit (``发改局``).  The validator
    # historically normalized only the flat decision list, which meant the
    # final role view could still expose the surface spelling and make a
    # source-backed prediction fail exact evaluation.  Normalize every
    # auditable phase claim as well, retaining the original spelling for
    # provenance.  This is representation normalization only; it never adds
    # a candidate or changes a role.
    def normalize_claim_units(claims: Any) -> None:
        if not isinstance(claims, list):
            return
        for claim in claims:
            if not isinstance(claim, dict):
                continue
            raw_unit = str(claim.get("unit") or "").strip()
            if not raw_unit:
                continue
            unit = normalize_unit(raw_unit)
            if unit and unit != raw_unit:
                claim["unit_as_written"] = raw_unit
                claim["unit"] = unit

    for phase_name in ("lead_confirmation", "co_confirmation"):
        phase = decision.get(phase_name)
        if not isinstance(phase, dict):
            continue
        normalize_claim_units(phase.get("decisions"))
        role = "lead" if phase_name == "lead_confirmation" else "co"
        role_units = sorted({
            str(claim.get("unit") or "").strip()
            for claim in phase.get("decisions") or []
            if isinstance(claim, dict)
            and claim.get("role") == role
            and str(claim.get("unit") or "").strip()
        })
        if role == "lead":
            phase["lead_units"] = role_units
            phase["confirmed_lead_units"] = sorted({
                str(claim.get("unit") or "").strip()
                for claim in phase.get("decisions") or []
                if isinstance(claim, dict)
                and claim.get("role") == "lead"
                and claim.get("confirmation_status") == "confirmed"
                and str(claim.get("unit") or "").strip()
            })
            phase["suggested_lead_units"] = sorted({
                str(claim.get("unit") or "").strip()
                for claim in phase.get("decisions") or []
                if isinstance(claim, dict)
                and claim.get("role") == "lead"
                and claim.get("confirmation_status") == "suggested"
                and str(claim.get("unit") or "").strip()
            })
        else:
            phase["co_units"] = role_units
            phase["confirmed_co_units"] = sorted({
                str(claim.get("unit") or "").strip()
                for claim in phase.get("decisions") or []
                if isinstance(claim, dict)
                and claim.get("role") == "co"
                and claim.get("confirmation_status") == "confirmed"
                and str(claim.get("unit") or "").strip()
            })
            phase["suggested_co_units"] = sorted({
                str(claim.get("unit") or "").strip()
                for claim in phase.get("decisions") or []
                if isinstance(claim, dict)
                and claim.get("role") == "co"
                and claim.get("confirmation_status") == "suggested"
                and str(claim.get("unit") or "").strip()
            })

    # 顶层数组也要归一后再比对，否则拿未归一的 lead_units（区住建局）
    # 和已归一的 claims（住建局）比，必然报假阳性 mismatch。
    decision["lead_units"] = sorted({
        normalize_unit(u) for u in decision.get("lead_units") or []
    })
    decision["co_units"] = sorted({
        normalize_unit(u) for u in decision.get("co_units") or []
    })
    declared_lead = set(decision["lead_units"])
    declared_co = set(decision["co_units"])
    claimed_lead = {
        str(c.get("unit")) for c in decision.get("decisions") or []
        if c.get("role") == "lead"
    }
    claimed_co = {
        str(c.get("unit")) for c in decision.get("decisions") or []
        if c.get("role") == "co"
    }
    if declared_lead != claimed_lead:
        violations.append({
            "rule": "lead_units_mismatch",
            "detail": f"lead_units={sorted(declared_lead)} 与 decisions "
                      f"里的 lead={sorted(claimed_lead)} 不一致",
        })
    if declared_co != claimed_co:
        violations.append({
            "rule": "co_units_mismatch",
            "detail": f"co_units={sorted(declared_co)} 与 decisions "
                      f"里的 co={sorted(claimed_co)} 不一致",
        })
    return violations


def _read_json(path: Path) -> dict[str, Any]:
    return json.loads(Path(path).read_text(encoding="utf-8"))


def _file_manifest(case: dict[str, Any]) -> dict[str, Any]:
    """Project every input file; hidden/reference files never enter model input."""
    files = []
    for row in case.get("files") or []:
        row = dict(row)
        files.append({
            "file_id": str(row.get("file_id") or ""),
            "name": row.get("name"),
            "format": row.get("format"),
            "source_role": row.get("source_role"),
            "selected_as_primary": bool(row.get("selected_as_primary")),
            "agent_input_allowed": row.get("agent_input_allowed") is not False,
            "artifact_type": row.get("artifact_type"),
            "disposition": row.get("disposition"),
        })
    return {"schema_version": "file-manifest-runtime/1.0", "files": files}


def _select_files(
    case: dict[str, Any],
    manifest: dict[str, Any],
) -> dict[str, Any]:
    """Select governed model inputs from source metadata without an LLM call."""
    files = [dict(row) for row in manifest.get("files") or []]
    allowed = [row for row in files if row.get("agent_input_allowed") is not False]
    primary = next(
        (row for row in allowed if row.get("selected_as_primary")),
        None,
    )
    if primary is None:
        primary = next(
            (
                row for row in allowed
                if row.get("source_role") in {
                    "source_candidate", "primary_document", "primary"
                }
            ),
            allowed[0] if allowed else None,
        )

    primary_id = str((primary or {}).get("file_id") or "")
    decisions = []
    for row in files:
        file_id = str(row.get("file_id") or "")
        is_allowed = row.get("agent_input_allowed") is not False
        included = is_allowed and bool(file_id)
        if not included:
            artifact_type = row.get("artifact_type")
            reason = "来源治理元数据禁止进入模型输入"
        elif file_id == primary_id:
            artifact_type = row.get("artifact_type") or "主文"
            reason = "来源治理元数据指定为主文"
        else:
            artifact_type = row.get("artifact_type") or "附件"
            reason = "来源治理元数据允许作为辅助材料"
        decisions.append({
            "file_id": file_id,
            "decision": "included" if included else "excluded",
            "artifact_type": artifact_type,
            "reason": reason,
        })

    return {
        "schema_version": "file-selection-runtime/1.0",
        "case_id": case.get("case_id"),
        "primary_document": (
            {
                "file_id": primary_id,
                "name": primary.get("name"),
                "format": primary.get("format"),
            }
            if primary is not None else {}
        ),
        "files": decisions,
        "blocked_reason": None if primary is not None else "没有允许进入模型的来文文件",
    }


def _compile_routing_evidence(
    case: dict[str, Any],
    selection: dict[str, Any],
    *,
    supplemental_max_chars: int,
) -> dict[str, Any]:
    """把已治理的原文证据编译成抽取阶段唯一文本输入。

    文件选择只是准入决定，不能等同于内容已经进入模型。本函数只消费来源包中
    已经绑定允许文件 ID 的逐字证据：主文、附件责任段、行内责任行，以及明确
    标记 `answer_side=false` 的上级批办指令。候选增强、隐藏拟文和参考答案不在
    此合同内，即使它们也存在于 source case 中也不会被读取。
    """
    source_content = dict(case.get("source_content") or {})
    routing_facts = dict(case.get("routing_facts") or {})
    primary_text = str(source_content.get("primary_text") or "")
    allowed_file_ids = {
        str(row.get("file_id") or "")
        for row in selection.get("files") or []
        if row.get("decision") == "included" and str(row.get("file_id") or "")
    }
    seen_quotes = {primary_text.strip()} if primary_text.strip() else set()
    records: list[dict[str, Any]] = []
    used_chars = 0
    dropped_for_budget = 0

    def add_record(
        *,
        evidence_kind: str,
        file_id: Any,
        locator: Any,
        quote: Any,
    ) -> None:
        nonlocal used_chars, dropped_for_budget
        normalized_file_id = str(file_id or "").strip()
        normalized_quote = str(quote or "").strip()
        if not normalized_file_id or normalized_file_id not in allowed_file_ids:
            return
        if not normalized_quote or normalized_quote in seen_quotes:
            return
        if normalized_quote in primary_text:
            seen_quotes.add(normalized_quote)
            return
        if used_chars + len(normalized_quote) > max(0, supplemental_max_chars):
            dropped_for_budget += 1
            return
        seen_quotes.add(normalized_quote)
        used_chars += len(normalized_quote)
        records.append({
            "evidence_id": f"routing-evidence-{len(records) + 1:03d}",
            "evidence_kind": evidence_kind,
            "file_id": normalized_file_id,
            "locator": str(locator or "").strip(),
            "quote": normalized_quote,
        })

    for row in routing_facts.get("inline_responsibility_rows") or []:
        add_record(
            evidence_kind="inline_responsibility_row",
            file_id=row.get("source_file_id"),
            locator=row.get("source_locator"),
            quote=row.get("source_quote") or row.get("task_content"),
        )
    for row in routing_facts.get("source_obligations") or []:
        source_file_id = str(row.get("source") or "").strip()
        if source_file_id in {"", "main"}:
            continue
        add_record(
            evidence_kind="structured_source_obligation",
            file_id=source_file_id,
            locator=row.get("locator") or row.get("obligation_id"),
            quote=row.get("quote"),
        )
    for row in routing_facts.get("route_bearing_sections") or []:
        add_record(
            evidence_kind="attachment_route_bearing_section",
            file_id=row.get("source_file_id"),
            locator=row.get("source_locator"),
            quote=row.get("source_quote") or row.get("task_content"),
        )
    for packet in routing_facts.get("attachment_evidence_packets") or []:
        packet_file_id = packet.get("file_id")
        for row in packet.get("route_bearing_sections") or []:
            add_record(
                evidence_kind="attachment_route_bearing_section",
                file_id=packet_file_id,
                locator=row.get("source_locator"),
                quote=row.get("source_quote") or row.get("task_content"),
            )
    for cover in source_content.get("authority_covers") or []:
        provenance = dict(cover.get("provenance") or {})
        if provenance.get("answer_side") is not False:
            continue
        for index, sentence in enumerate(cover.get("directive_sentences") or [], start=1):
            add_record(
                evidence_kind="upstream_authority_directive",
                file_id=cover.get("file_id"),
                locator=f"{cover.get('path') or cover.get('file_id')}#directive:{index}",
                quote=sentence,
            )

    chunks = [primary_text]
    for row in records:
        label = row["evidence_kind"]
        locator = row["locator"] or row["file_id"]
        chunks.append(f"【补充路由证据 {label} | {locator}】\n{row['quote']}")
    compiled_text = "\n\n".join(chunk for chunk in chunks if chunk)
    return {
        "schema_version": "governed-routing-evidence/1.0",
        "text": compiled_text,
        "records": records,
        "primary_chars": len(primary_text),
        "supplemental_chars": used_chars,
        "compiled_chars": len(compiled_text),
        "dropped_for_budget": dropped_for_budget,
        "allowed_file_count": len(allowed_file_ids),
    }


def _enrich_actor_relations(
    packet: dict[str, Any],
    space: KnowledgeSpace,
) -> list[dict[str, Any]]:
    """补齐模型已定位主体的归一名称与显式责任关系。

    这里只解码同一证据分句里的责任语法，不按主题发明主体。责任谓词和并列
    触发词全部来自判别知识；没有证据谓词的收件/抄送/背景名单保持原状。
    """
    e1_rules = dict(space.rules.get("E1责任关系证据") or {})
    role_predicates = dict(e1_rules.get("角色谓词") or {})
    parallel_terms = [
        str(value).strip()
        for value in (
            (e1_rules.get("并列责任归一") or {}).get("触发谓词") or []
        )
        if str(value).strip()
    ]
    parallel_relation = str(
        (e1_rules.get("并列责任归一") or {}).get("归一关系") or ""
    ).strip()
    repair_rules = dict(space.processing_rules.get("事实修复规则") or {})
    syntax_rule = dict(repair_rules.get("责任句法边界") or {})
    identity_rule = dict(repair_rules.get("办理身份与层级投影") or {})
    post_predicate_max_distance = max(
        0, int(syntax_rule.get("后置谓词最大距离") or 16)
    )
    assignment_rule = dict(syntax_rule.get("显式指派") or {})
    assignment_terms = [
        str(value).strip()
        for value in assignment_rule.get("trigger_terms") or []
        if str(value).strip()
    ]
    assignment_relation = str(
        assignment_rule.get("relation") or ""
    ).strip()
    # Identity is knowledge metadata, not a prompt-side constant.  The config
    # fallback keeps old packets replayable during the data migration.
    routing_identity = dict(
        getattr(space, "routing_identity", None)
        or load_runtime_config().get("routing_identity")
        or {}
    )
    connector_specs = [
        dict(row)
        for row in syntax_rule.get("主配连接词") or []
        if isinstance(row, dict) and str(row.get("text") or "").strip()
    ]
    unranked_list_rule = dict(syntax_rule.get("无排序责任列表") or {})
    unranked_markers = [
        str(value).strip()
        for value in unranked_list_rule.get("markers") or []
        if str(value).strip()
    ]
    unranked_predicates = [
        str(value).strip()
        for value in unranked_list_rule.get("unranked_predicates") or []
        if str(value).strip()
    ]
    ranked_predicates = [
        str(value).strip()
        for value in unranked_list_rule.get("role_predicates") or []
        if str(value).strip()
    ]
    trace: list[dict[str, Any]] = []
    sender_counterpart, sender_counterpart_relation = space.resolve_counterpart(
        str(packet.get("document_sender") or ""),
        work_item_text="\n".join(
            str(item.get("obligation_text") or "")
            for item in packet.get("work_items") or []
        ),
    )

    def relation_from_position(
        quote: str,
        actor_text: str,
        next_actor_start: int | None,
        actor_spans: list[tuple[int, int]],
        current_actions: list[str] | None = None,
    ) -> tuple[str | None, list[str]]:
        """按责任句词序绑定当前主体。

        「A 牵头，会同 B、C」中 A 是 lead，B/C 是 co。只有没有
        这种显式词序时，才交给后面的并列责任规则。
        """
        actor_positions = [
            match.start()
            for match in re.finditer(re.escape(actor_text), quote)
        ]
        if not actor_positions:
            return None, []

        def clause_bounds(position: int) -> tuple[int, int]:
            punctuation_starts = [
                quote.rfind(mark, 0, position) for mark in "。；;!！?？\n"
            ]
            participation_boundaries = [
                match.end() - 1
                for match in re.finditer(
                    r"(?:参加会议|出席会议|列席会议|参会)[，,]", quote
                )
                if match.end() <= position
            ]
            start = max([*punctuation_starts, *participation_boundaries, -1]) + 1
            ends = [
                quote.find(mark, position)
                for mark in "。；;!！?？\n"
            ]
            participation_end = [
                match.start()
                for match in re.finditer(
                    r"(?:参加会议|出席会议|列席会议|参会)[，,]", quote
                )
                if match.start() >= position
            ]
            end = min(
                [
                    *[value for value in ends if value >= 0],
                    *participation_end,
                    len(quote),
                ]
            )
            return start, end

        # A broad evidence span may mention an actor in a meeting/attendance
        # sentence and again in the actual assignment sentence.  Resolve the
        # occurrence whose local clause carries the strongest combination of
        # a responsibility predicate and the current WorkItem action.  This
        # keeps later responsibility wording from leaking backwards into an
        # earlier participant list.
        def occurrence_score(position: int) -> tuple[int, int, int, int]:
            start, end = clause_bounds(position)
            clause = quote[start:end]
            predicate_hits = sum(
                1
                for terms in role_predicates.values()
                for term in terms or []
                if str(term).strip() and str(term).strip() in clause
            )
            action_hits = sum(
                1
                for item_action in current_actions
                if item_action and item_action in clause
            )
            distance = min(
                [
                    abs(position - quote.find(str(term).strip()))
                    for terms in role_predicates.values()
                    for term in terms or []
                    if str(term).strip() and quote.find(str(term).strip()) >= 0
                ]
                or [len(quote)]
            )
            # Prefer later local responsibility wording only after predicate
            # and action evidence tie; stable position keeps replay deterministic.
            return predicate_hits, action_hits, -distance, position

        current_actions = [
            str(value).strip() for value in (current_actions or []) if str(value).strip()
        ]

        def nominal_predicate(position: int, term: str) -> bool:
            """Reject noun phrases that contain a role-looking word.

            In ``各区政府负责同志参加会议`` the characters ``负责`` describe
            a person's title, not an assignment to the preceding organization.
            The same boundary applies to ``负责人`` and ``负责单位``.  This is
            a language-level grammar guard, not a unit or case rule.
            """
            if term != "负责":
                return False
            suffix = quote[position + len(term): position + len(term) + 3]
            return bool(re.match(r"(?:同志|人|人员|单位|领导)", suffix))
        actor_start = max(actor_positions, key=occurrence_score)
        actor_end = actor_start + len(actor_text)
        clause_start, clause_end = clause_bounds(actor_start)

        positions_by_role: dict[str, list[tuple[int, str]]] = {}
        for role, raw_terms in role_predicates.items():
            rows: list[tuple[int, str]] = []
            for raw_term in raw_terms or []:
                term = str(raw_term or "").strip()
                if not term:
                    continue
                rows.extend(
                    (match.start(), term)
                    for match in re.finditer(re.escape(term), quote)
                    if not nominal_predicate(match.start(), term)
                )
            positions_by_role[role] = rows

        # 会同/联合后的并列名单可以很长，标记词仍统领到分句末。
        # 先判定这个范围，避免将名单最后单位后的「落实」误当主责。
        preceding_joint = [
            (position, term)
            for position, term in positions_by_role.get("joint", [])
            if clause_start <= position < actor_start < clause_end
            and term not in parallel_terms
        ]
        if preceding_joint:
            nearest = max(preceding_joint)
            return "co", [nearest[1]]

        # A recipient introduced by a transfer/submission cue is not the
        # actor that performs the preceding collection/transfer action.  In
        # phrases such as ``资料移交至区委社会工作部汇总`` the receiver may
        # later be described with the lead predicate ``汇总``; binding that
        # predicate back to the receiver would incorrectly create a second
        # document lead.  Keep the local role as a contribution observation
        # so the source fact remains auditable without changing the sender's
        # responsibility.
        recipient_cues = (
            "移交至", "移送至", "报送至", "提交至", "反馈至", "送至",
            "交由", "交给", "移交给", "移送给", "报送给", "提交给",
        )
        recipient_after = [
            cue
            for cue in recipient_cues
            if (cue_position := quote.rfind(cue, clause_start, actor_start)) >= 0
            and actor_start - (cue_position + len(cue)) <= 24
        ]
        if recipient_after:
            return "co", [max(recipient_after, key=len)]

        # 主体后紧跟「牵头/负责」是最强的主责语法。限制为短距离，
        # 避免把长名单之后的「落实」错绑到最后一个单位。
        lead_after = [
            (position, term)
            for position, term in positions_by_role.get("lead", [])
            if actor_end <= position <= actor_end + post_predicate_max_distance
            and position < clause_end
            and (next_actor_start is None or position < next_actor_start)
            and not re.search(r"[、，,]　*", quote[actor_end:position])
        ]
        if lead_after:
            nearest = min(lead_after)
            return "lead", [nearest[1]]

        # 「A、B会同C、D」中的连接词是源文责任句法边界：A/B 是共同
        # 主责语法，C/D 是配合语法。这里只恢复 source relation，最终
        # 区级主协办仍由 WorkItem 职责裁决；连接词及其语义来自知识配置。
        connector_relations: list[tuple[int, str, str]] = []
        for spec in connector_specs:
            term = str(spec.get("text") or "").strip()
            for match in re.finditer(re.escape(term), quote):
                connector_start, connector_end = match.span()
                if connector_start < clause_start or connector_start >= clause_end:
                    continue
                previous_connectors = [
                    end
                    for other in connector_specs
                    for other_match in re.finditer(
                        re.escape(str(other.get("text") or "")), quote
                    )
                    for _, end in [other_match.span()]
                    if end <= connector_start
                ]
                next_connectors = [
                    start
                    for other in connector_specs
                    for other_match in re.finditer(
                        re.escape(str(other.get("text") or "")), quote
                    )
                    for start, _ in [other_match.span()]
                    if start > connector_start
                ]
                group_start = max([clause_start, *previous_connectors])
                group_end = min([clause_end, *next_connectors])
                before = [
                    span for span in actor_spans
                    if group_start <= span[0] and span[1] <= connector_start
                ]
                after = [
                    span for span in actor_spans
                    if connector_end <= span[0] < group_end
                ]
                actor_span = (actor_start, actor_end)
                if actor_span in before:
                    relation = str(
                        spec.get(
                            "before_multiple" if len(before) > 1 else "before_single"
                        ) or ""
                    ).strip()
                    if relation:
                        connector_relations.append(
                            (connector_start - actor_end, relation, term)
                        )
                if actor_span in after:
                    relation = str(spec.get("after") or "").strip()
                    if relation:
                        connector_relations.append(
                            (actor_start - connector_end, relation, term)
                        )
        if connector_relations:
            _, relation, term = min(connector_relations, key=lambda row: row[0])
            return relation, [term]

        # 「由 A 牵头」和「会同 B」的谓词出现在主体之前。
        preceding: list[tuple[int, str, str]] = []
        for role in ("lead", "joint", "co"):
            for position, term in positions_by_role.get(role, []):
                term_end = position + len(term)
                if clause_start <= position < actor_start and actor_start - term_end <= 24:
                    if position >= clause_end:
                        continue
                    preceding.append((position, role, term))
        if preceding:
            position, role, term = max(preceding, key=lambda row: row[0])
            del position
            # 会同/联合/共同/组织后的单位是当前主办的协办主体。
            return ("co" if role == "joint" else role), [term]

        co_after = [
            (position, term)
            for role in ("co", "joint")
            for position, term in positions_by_role.get(role, [])
            if actor_end <= position <= actor_end + post_predicate_max_distance
            and position < clause_end
            and term not in parallel_terms
            and (next_actor_start is None or position < next_actor_start)
        ]
        if co_after:
            nearest = min(co_after)
            return "co", [nearest[1]]
        return None, []

    def explicit_assignment_from_position(
        quote: str,
        actor_text: str,
        normalized_unit: str,
        actor_spans: list[tuple[int, int]],
    ) -> tuple[str | None, dict[str, Any]]:
        """恢复“责成当前条线对口单位执行”的源文关系。

        该步骤必须同时闭合指派词、当前动作、发文单位对口和唯一主体，
        只生成可审计的源文关系候选，不直接形成文档级主办结论。
        """
        if (
            not assignment_terms
            or assignment_relation not in {"lead", "co", "joint"}
            or not sender_counterpart
            or normalized_unit != sender_counterpart
        ):
            return None, {}
        actor_start = quote.find(actor_text)
        if actor_start < 0:
            return None, {}
        actor_end = actor_start + len(actor_text)
        clause_start = max(
            [quote.rfind(mark, 0, actor_start) for mark in "。；;!！?？\n"]
            + [-1]
        ) + 1
        following_stops = [
            quote.find(mark, actor_end)
            for mark in "。；;!！?？\n"
        ]
        clause_end = min(
            (position for position in following_stops if position >= 0),
            default=len(quote),
        )
        matched_assignment_terms = [
            term
            for term in assignment_terms
            if (position := quote.rfind(term, clause_start, actor_start)) >= 0
            and actor_start - (position + len(term)) <= 24
        ]
        if not matched_assignment_terms:
            return None, {}

        # “责成 A 及 B …”只证明 A/B 都被指派，不能把发文条线关系
        # 机械传播给并列主体。含多个后置主体时保持关系未定，交人工或
        # 后续更完整责任句处理。
        if any(
            start > actor_start and start < clause_end
            for start, _ in actor_spans
        ):
            return None, {}
        action_slice = quote[actor_end:clause_end]
        activation = space.activate_concepts(action_slice)
        action_matches = [
            {
                "concept_id": str(row.get("概念ID") or ""),
                "terms": [
                    str(value) for value in row.get("命中词面") or []
                    if str(value)
                ],
            }
            for row in activation.get("matched") or []
            if str(row.get("概念ID") or "").startswith("action:")
        ]
        if not action_matches:
            return None, {}
        return assignment_relation, {
            "rule_id": str(assignment_rule.get("rule_id") or ""),
            "assignment_terms": matched_assignment_terms,
            "action_matches": action_matches,
            "sender_counterpart": sender_counterpart,
            "counterpart_relation_id": str(
                (sender_counterpart_relation or {}).get("relation_id") or ""
            ),
            "boundary": str(assignment_rule.get("boundary") or ""),
            "role_effect": str(
                assignment_rule.get("role_effect") or "candidate_only"
            ),
        }

    for item in packet.get("work_items") or []:
        obligation = str(item.get("obligation_text") or "")
        current_actions = [
            str(row.get("text") if isinstance(row, dict) else row or "").strip()
            for row in item.get("actions") or []
            if str(row.get("text") if isinstance(row, dict) else row or "").strip()
        ]
        actors = [
            actor for actor in item.get("actors") or []
            if isinstance(actor, dict) and str(actor.get("text") or "").strip()
        ]

        # 模型有时会把「市发改委、市教育局、市交通局」压成一个主体。
        # 从同一责任证据句里恢复已知机构词面，不使用职责或评测答案补单位。
        evidence_quotes = list(dict.fromkeys(
            str(row.get("quote") or "")
            for actor in actors
            for row in actor.get("evidence_refs") or []
            if isinstance(row, dict) and str(row.get("quote") or "")
        ))
        known_normalized: set[str] = set()
        for actor in actors:
            actor_text = str(actor.get("text") or "").strip()
            raw_normalized = str(actor.get("normalized_unit") or "").strip()
            if raw_normalized.startswith("unit:"):
                raw_normalized = raw_normalized.removeprefix("unit:").strip()
            if raw_normalized.lower() in {"null", "none", "n/a"}:
                raw_normalized = ""
                actor["normalized_unit"] = None
            counterpart, counterpart_relation = space.resolve_counterpart(
                actor_text,
                work_item_text=obligation,
            )
            normalized = (
                counterpart
                or space.canonical_unit(raw_normalized)
                or space.canonical_unit(actor_text)
            )
            if normalized:
                known_normalized.add(normalized)
        for quote_index, quote in enumerate(evidence_quotes, start=1):
            for recovered in _explicit_actors_from_quote(
                quote,
                space,
                locator=f"actor-evidence:{item.get('work_item_id')}:{quote_index}",
            ):
                normalized = str(recovered.get("normalized_unit") or "").strip()
                if not normalized or normalized in known_normalized:
                    continue
                actors.append(recovered)
                item.setdefault("actors", []).append(recovered)
                known_normalized.add(normalized)
                trace.append({
                    "work_item_id": item.get("work_item_id"),
                    "actor": recovered.get("text"),
                    "field": "recovered_atomic_actor",
                    "value": normalized,
                })

        for actor in actors:
            actor_text = str(actor.get("text") or "").strip()
            normalized_value = str(actor.get("normalized_unit") or "").strip()
            if normalized_value.startswith("unit:"):
                normalized_value = normalized_value.removeprefix("unit:").strip()
            if normalized_value.lower() in {"null", "none", "n/a"}:
                normalized_value = ""
                actor["normalized_unit"] = None
            counterpart, counterpart_relation = space.resolve_counterpart(
                actor_text,
                work_item_text=obligation,
            )
            normalized = (
                counterpart
                or space.canonical_unit(normalized_value)
                or space.canonical_unit(actor_text)
            )
            if normalized and normalized != normalized_value:
                actor["normalized_unit"] = normalized
                normalized_value = normalized
                trace.append({
                    "work_item_id": item.get("work_item_id"),
                    "actor": actor_text,
                    "field": "normalized_unit",
                    "value": normalized,
                })
            actor_evidence = next(
                (
                    row for row in actor.get("evidence_refs") or []
                    if isinstance(row, dict)
                    and actor_text in str(row.get("quote") or "")
                ),
                None,
            )
            actor["original_surface"] = actor_text
            # 受治理的附件维度是从当前源文泛称收窄出的事实，不等同于
            # 原文直接点名。即使其维度证据 quote 包含具体单位，也必须
            # 保留 structured_source_fact 的非明示身份。
            actor["source_explicit"] = (
                False
                if actor.get("structured_source_fact")
                and actor.get("structured_assignment_scope")
                else actor_evidence is not None
            )
            if normalized:
                normalization_kind = (
                    "hierarchical_counterpart_projection"
                    if counterpart_relation
                    else "alias_normalization"
                    if normalized != actor_text
                    else "canonical_identity"
                )
                actor["normalization_provenance"] = {
                    "kind": normalization_kind,
                    "source_surface": actor_text,
                    "target_unit": normalized,
                    "relation_id": (
                        counterpart_relation.get("relation_id")
                        if counterpart_relation else None
                    ),
                    "role_effect": (
                        str(identity_rule.get("role_effect") or "candidate_only")
                        if counterpart_relation else "identity_only"
                    ),
                    "evidence_locator": (
                        str(actor_evidence.get("locator") or "")
                        if actor_evidence else ""
                    ),
                }
                if counterpart_relation:
                    actor["hierarchy_projection"] = {
                        "rule_id": str(identity_rule.get("rule_id") or ""),
                        "current_identity": routing_identity,
                        "source_actor": actor_text,
                        "source_level": "upper_level",
                        "target_actor": normalized,
                        "target_level": "current_level",
                        "projection_relation": str(
                            counterpart_relation.get("relation_id") or ""
                        ),
                        "applicability": "requires_current_work_item_adjudication",
                        "role_effect": "candidate_only",
                    }
            if actor.get("identity_only"):
                continue
            # A flat “责任单位：A、B、C，按职责分工落实” list is a
            # responsibility observation, not a source role ordering.  Keep
            # the actor as a candidate-only fact unless the same responsibility
            # suffix contains an explicit lead/co predicate.  This prevents a
            # model's ``joint`` guess from turning a whole city list into
            # document-level leads.
            unranked_quote = next(
                (
                    str(row.get("quote") or "")
                    for row in actor.get("evidence_refs") or []
                    if isinstance(row, dict) and str(row.get("quote") or "")
                ),
                "",
            )
            unranked_tail = ""
            for marker in unranked_markers:
                marker_at = unranked_quote.rfind(marker)
                if marker_at >= 0:
                    unranked_tail = unranked_quote[marker_at:]
                    break
            current_inline_fact = (
                str(actor.get("structured_assignment_scope") or "")
                in {
                    "current_inline_responsibility",
                    "current_source_lead",
                    "current_office_routing",
                }
                and str(actor.get("structured_source_evidence_grade") or "")
                in {"E1", "E1_CURRENT_SOURCE"}
            )
            if (
                unranked_tail
                and any(term in unranked_tail for term in unranked_predicates)
                and not any(term in unranked_tail for term in ranked_predicates)
                and not current_inline_fact
            ):
                actor["relation_hint"] = None
                actor["source_relation"] = "unranked_responsibility_list"
                actor["source_relation_evidence"] = {
                    "rule_id": "actor.unranked_responsibility_list_candidate_only",
                    "quote": unranked_tail,
                }
                trace.append({
                    "work_item_id": item.get("work_item_id"),
                    "actor": actor_text,
                    "field": "relation_hint",
                    "value": None,
                    "reason": "unranked_responsibility_list_candidate_only",
                })
                continue
            if actor.get("structured_source_fact"):
                existing_relation = str(actor.get("relation_hint") or "")
                if (
                    existing_relation in {"lead", "co", "joint"}
                    and str(actor.get("structured_source_evidence_grade") or "")
                    in {"E1", "E1_CURRENT_SOURCE"}
                    and actor.get("structured_assignment_scope")
                ):
                    # 受治理结构化来源已经把当前适用范围与责任关系绑定。
                    # 正文中的其他连接词不能覆盖该关系；否则附件点位/分工
                    # 事实会被正文远处的“会同”等词误解析成另一角色。
                    actor["source_relation"] = existing_relation
                    continue
                structured_role_region = " ".join(
                    str(row.get("quote") or "")
                    for row in actor.get("evidence_refs") or []
                    if isinstance(row, dict)
                )
                marker_match = re.search(
                    r"(?:责任单位|贵任单位|责任部门)\s*[:：]\s*(.*)",
                    structured_role_region,
                    flags=re.S,
                )
                if marker_match:
                    structured_role_region = marker_match.group(1)
                structured_has_role_predicate = any(
                    term in structured_role_region
                    for terms in role_predicates.values()
                    for term in (terms or [])
                    if str(term).strip()
                ) or any(
                    str(spec.get("text") or "").strip() in structured_role_region
                    for spec in connector_specs
                    if str(spec.get("text") or "").strip()
                ) or any(
                    term in structured_role_region for term in parallel_terms
                )
                if (
                    existing_relation in {"lead", "co", "joint"}
                    and not structured_has_role_predicate
                ):
                    # 结构化源事实已经按适用范围给出关系，不再被表面词法覆盖。
                    actor["source_relation"] = existing_relation
                    continue
                if (
                    str(actor.get("structured_source_evidence_grade") or "")
                    != "E1"
                    or not actor.get("structured_assignment_scope")
                ) and not structured_has_role_predicate:
                    # 低等级或未声明当前辖区适用范围的责任行只补候选主体，
                    # 不由“责任单位”词面自动升级为主协办关系。
                    actor["relation_hint"] = None
                    continue
            evidence_quote = next(
                (
                    str(row.get("quote") or "")
                    for row in actor.get("evidence_refs") or []
                    if isinstance(row, dict)
                    and actor_text in str(row.get("quote") or "")
                ),
                obligation,
            )
            relation_hint: str | None = None
            matched_predicates: list[str] = []
            actor_position = evidence_quote.find(actor_text)
            later_actor_positions = [
                evidence_quote.find(str(other.get("text") or "").strip())
                for other in actors
                if other is not actor
                and str(other.get("normalized_unit") or "").strip()
                != str(actor.get("normalized_unit") or "").strip()
            ]
            next_actor_start = min(
                (
                    position for position in later_actor_positions
                    if position > actor_position
                ),
                default=None,
            )
            actor_spans = [
                (position, position + len(other_text))
                for other in actors
                for other_text in [str(other.get("text") or "").strip()]
                for position in [
                    match.start()
                    for match in re.finditer(re.escape(other_text), evidence_quote)
                ]
                if other_text
            ]
            relation_hint, matched_predicates = relation_from_position(
                evidence_quote,
                actor_text,
                next_actor_start,
                actor_spans,
                current_actions,
            )
            assignment_evidence: dict[str, Any] = {}
            if relation_hint is None:
                relation_hint, assignment_evidence = (
                    explicit_assignment_from_position(
                        evidence_quote,
                        actor_text,
                        str(actor.get("normalized_unit") or "").strip(),
                        actor_spans,
                    )
                )
                if relation_hint:
                    actor["governed_syntax_binding"] = True
                    actor["governed_syntax_evidence"] = assignment_evidence
                    matched_predicates = list(
                        assignment_evidence.get("assignment_terms") or []
                    )
            if relation_hint is None and len(actors) > 1:
                matched_predicates = [
                    term for term in parallel_terms if term in evidence_quote
                ]
                if matched_predicates and parallel_relation in {"co", "joint"}:
                    relation_hint = parallel_relation
            if relation_hint is None:
                # 模型的 relation_hint 只是待验证事实，不能在没有同句责任
                # 谓词时继续作为角色资格。清除“各地/各部门”一类模型猜测，
                # 保留主体和原文证据供职责召回或人工复核。
                if str(actor.get("relation_hint") or "").strip():
                    actor["relation_hint"] = None
                    actor["source_relation"] = "unresolved_actor_relation"
                    actor["source_relation_evidence"] = {
                        "rule_id": str(syntax_rule.get("rule_id") or ""),
                        "reason": "no_current_responsibility_predicate",
                        "locator": str((actor_evidence or {}).get("locator") or ""),
                    }
                    trace.append({
                        "work_item_id": item.get("work_item_id"),
                        "actor": actor_text,
                        "field": "relation_hint",
                        "value": None,
                        "reason": "no_current_responsibility_predicate",
                    })
                continue
            actor["relation_hint"] = relation_hint
            actor["source_relation"] = relation_hint
            actor["source_relation_evidence"] = {
                "rule_id": str(syntax_rule.get("rule_id") or ""),
                "predicates": matched_predicates,
                "locator": str((actor_evidence or {}).get("locator") or ""),
            }
            if assignment_evidence:
                actor["source_relation_evidence"] = assignment_evidence
            trace.append({
                "work_item_id": item.get("work_item_id"),
                "actor": actor_text,
                "field": "relation_hint",
                "value": relation_hint,
                "predicates": matched_predicates,
            })

    # 同一主责下，后续指令已给出详细具体单位清单时，早先的
    # 广义集合只保留为范围证据。阈值和边界来自判别知识。
    collective_policy = (
        ((space.rules.get("角色语义边界") or {}).get("协办") or {})
        .get("集合被具体清单覆盖") or {}
    )
    minimum_concrete = int(collective_policy.get("最小具体单位数") or 0)
    if minimum_concrete > 0:
        placeholders = (space.rules.get("占位符集合") or {}).get("集合") or {}
        item_roles: list[tuple[set[str], set[str], list[dict[str, Any]]]] = []
        for item in packet.get("work_items") or []:
            leads: set[str] = set()
            concrete_cos: set[str] = set()
            collective_cos: list[dict[str, Any]] = []
            for actor in item.get("actors") or []:
                unit = str(actor.get("normalized_unit") or "").strip()
                relation = str(actor.get("relation_hint") or "").strip()
                if relation == "lead" and unit:
                    leads.add(unit)
                elif relation == "co" and unit in placeholders:
                    collective_cos.append(actor)
                elif relation == "co" and space.canonical_unit(unit):
                    concrete_cos.add(unit)
            item_roles.append((leads, concrete_cos, collective_cos))
        for index, (leads, _, collective_cos) in enumerate(item_roles):
            if not leads or not collective_cos:
                continue
            covering_units = set().union(*(
                concrete
                for other_index, (other_leads, concrete, _) in enumerate(item_roles)
                if other_index != index and leads & other_leads
            ))
            if len(covering_units) < minimum_concrete:
                continue
            for actor in collective_cos:
                actor["identity_only"] = True
                suppressed = packet.setdefault("suppressed_collective_units", [])
                unit = str(actor.get("normalized_unit") or "").strip()
                if unit and unit not in suppressed:
                    suppressed.append(unit)
                trace.append({
                    "work_item_id": (packet.get("work_items") or [])[index].get("work_item_id"),
                    "actor": actor.get("text"),
                    "field": "identity_only",
                    "value": True,
                    "reason": "superseded_by_explicit_concrete_list",
                    "covering_units": sorted(covering_units),
                })
    return trace


def _explicit_actors_from_quote(
    quote: str,
    space: KnowledgeSpace,
    *,
    locator: str,
) -> list[dict[str, Any]]:
    """从同一责任句恢复可归一的显式机构词面，不推断未出现单位。"""
    surfaces = set(space.unit_aliases)
    surfaces.update(space.counterpart_relations_by_surface)
    occupied: list[tuple[int, int]] = []
    actors: list[dict[str, Any]] = []
    for surface in sorted(surfaces, key=lambda value: (-len(value), value)):
        if len(surface) < 3:
            continue
        for match in re.finditer(re.escape(surface), quote):
            start, end = match.span()
            if any(start < used_end and end > used_start for used_start, used_end in occupied):
                continue
            counterpart, _ = space.resolve_counterpart(
                surface,
                work_item_text=quote,
            )
            normalized = counterpart or space.canonical_unit(surface)
            if not normalized:
                continue
            placeholders = (space.rules.get("占位符集合") or {}).get("集合") or {}
            # 「A、B、C等某机制成员单位」中，末尾是对前面具体单位的
            # 分类说明，不是另一个并列行动主体。
            if normalized in placeholders and re.search(
                r"等[^，,。；;]{0,12}$",
                quote[max(0, start - 14):start],
            ):
                continue
            occupied.append((start, end))
            actors.append({
                "text": surface,
                "normalized_unit": normalized,
                "relation_hint": None,
                "identity_only": False,
                "evidence_refs": [{"locator": locator, "quote": quote}],
            })
    return actors


def _augment_attachment_review_candidates(
    packet: dict[str, Any],
    review_context: str,
    space: KnowledgeSpace,
) -> list[dict[str, Any]]:
    """把附件审阅片段投影为候选主体，不把附件任务当成本次 WorkItem。

    征求意见/核对填报类来文的附件通常是未来执行分工表。它不能直接生成
    当前办理义务，但其中明确出现的本区责任单位应进入当前反馈事项的候选
    空间，否则裁决器只能看到“各有关单位”这类集合称谓。所有新增主体都带
    ``review_context_only`` 和 ``candidate_only``，最终角色仍由裁决阶段决定。
    """
    if not review_context.strip():
        return []
    placeholders = {
        str(value)
        for value in ((space.rules.get("占位符集合") or {}).get("集合") or {})
        if str(value)
    }
    _, external_units = load_unit_normalizer(space.data_dir)
    added: list[dict[str, Any]] = []
    seen: set[tuple[str, str]] = set()
    chunks = re.findall(
        r"\[审阅上下文([^\]]+)\]\s*(.*?)(?=\n\[审阅上下文|$)",
        review_context,
        flags=re.S,
    )
    if not chunks:
        chunks = [("1", review_context)]
    for chunk_id, chunk in chunks:
        quote = str(chunk or "").strip()
        if not quote:
            continue
        locator = f"附件审阅上下文:{str(chunk_id).strip()}"
        for actor in _explicit_actors_from_quote(quote, space, locator=locator):
            surface = str(actor.get("text") or "").strip()
            unit = str(actor.get("normalized_unit") or "").strip()
            if not surface or not unit or unit in placeholders or unit in external_units:
                continue
            marker = (unit, locator)
            if marker in seen:
                continue
            seen.add(marker)
            candidate = {
                **actor,
                "relation_hint": "co",
                "source_relation": "attachment_review_candidate",
                "source_explicit": False,
                "review_context_only": True,
                "candidate_only": True,
                "normalization_provenance": {
                    "kind": "attachment_review_actor_candidate",
                    "source_surface": surface,
                    "target_unit": unit,
                    "role_effect": "candidate_only",
                    "evidence_locator": locator,
                },
                "evidence_refs": [{
                    "locator": locator,
                    "quote": quote,
                    "role_effect": "candidate_only",
                }],
            }
            added.append(candidate)

    if not added:
        return []
    work_items = [
        item for item in packet.get("work_items") or []
        if isinstance(item, dict)
    ]
    if not work_items:
        return []
    # 审阅候选绑定当前唯一反馈 WorkItem；若后续场景产生多个当前事项，
    # 不复制到每个事项，避免附件责任表造成笛卡尔积。
    target = work_items[0]
    existing_units = {
        str(actor.get("normalized_unit") or "").strip()
        for actor in target.get("actors") or []
        if isinstance(actor, dict)
    }
    for actor in added:
        unit = str(actor.get("normalized_unit") or "").strip()
        if not unit or unit in existing_units:
            continue
        target.setdefault("actors", []).append(actor)
        existing_units.add(unit)
    return [
        {
            "work_item_id": str(target.get("work_item_id") or ""),
            "unit": str(actor.get("normalized_unit") or ""),
            "surface": str(actor.get("text") or ""),
            "locator": str((actor.get("evidence_refs") or [{}])[0].get("locator") or ""),
        }
        for actor in added
        if str(actor.get("normalized_unit") or "")
    ]


def _augment_attachment_input_candidates(
    packet: dict[str, Any],
    evidence_compilation: dict[str, Any],
    scene_hints: dict[str, Any],
    space: KnowledgeSpace,
) -> list[dict[str, Any]]:
    """把附件中的显式职责段编译为当前征求意见的专业输入候选。

    规则只消费已被文件证据规划器认定为路由责任段的片段。普通附件文本、
    收件名单和主题提及不会进入该路径；最终协办仍由独立裁决阶段确认。
    """
    processing_mode = str(scene_hints.get("processing_mode") or "").strip()
    work_items = [
        item for item in packet.get("work_items") or []
        if isinstance(item, dict)
    ]
    if not work_items:
        return []
    active_modes = _active_processing_modes(
        space,
        work_items[0],
        processing_mode=processing_mode,
    )
    rules = [
        dict(rule)
        for rule in space.processing_rules.get("processing_mode_rules") or []
        if isinstance(rule, dict)
        and str(rule.get("category") or "") == "evidence_projection"
        and active_modes
        & {str(value) for value in rule.get("applies_to") or []}
    ]
    if not rules:
        return []

    added: list[dict[str, Any]] = []
    placeholders = {
        str(value)
        for value in ((space.rules.get("占位符集合") or {}).get("集合") or {})
        if str(value)
    }
    expandable_collectives = {
        str(row.get("单位简称") or "")
        for row in (space.organizations.get("records") or [])
        if isinstance(row, dict)
        and row.get("集合主体") is True
        and row.get("可展开") is True
    }
    _, external_units = load_unit_normalizer(space.data_dir)
    for rule in rules:
        required_intents = {
            str(value) for value in rule.get("required_any_intents") or []
            if str(value)
        }
        targets = [
            item for item in work_items
            if not required_intents
            or required_intents & {
                str(value.get("concept_id") or "")
                for value in item.get("intent") or []
                if isinstance(value, dict)
            }
        ]
        if not targets:
            continue
        # 一个附件责任段只绑定一个当前反馈事项，避免在过拆 WorkItem 间复制。
        target = targets[0]
        evidence_kinds = {
            str(value) for value in rule.get("evidence_kinds") or []
            if str(value)
        }
        seen = {
            (
                str(actor.get("normalized_unit") or "").strip(),
                str(actor.get("source_relation") or "").strip(),
            )
            for actor in target.get("actors") or []
            if isinstance(actor, dict)
        }
        for record in evidence_compilation.get("records") or []:
            if not isinstance(record, dict):
                continue
            evidence_kind = str(record.get("evidence_kind") or "")
            if evidence_kinds and evidence_kind not in evidence_kinds:
                continue
            quote = str(record.get("quote") or "").strip()
            locator = str(record.get("locator") or "").strip()
            if not quote or not locator:
                continue
            for actor in _explicit_actors_from_quote(quote, space, locator=locator):
                surface = str(actor.get("text") or "").strip()
                unit = str(actor.get("normalized_unit") or "").strip()
                marker = (unit, "attachment_current_input")
                if (
                    not surface
                    or not unit
                    or (unit in placeholders and unit not in expandable_collectives)
                    or unit in external_units
                    or marker in seen
                ):
                    continue
                candidate = {
                    **actor,
                    "relation_hint": str(rule.get("target_role") or "co"),
                    "source_relation": "attachment_current_input",
                    "source_explicit": False,
                    "structured_assignment_scope": "attachment_current_input",
                    "governed_current_input": True,
                    "responsibility_relation": str(
                        rule.get("responsibility_relation") or ""
                    ),
                    "role_eligibility": [
                        "协办" if str(rule.get("target_role") or "") == "co" else "主办"
                    ],
                    "knowledge_status": str(
                        rule.get("knowledge_status") or "approved"
                    ),
                    "governed_rule_evidence": {
                        "规则ID": str(rule.get("id") or ""),
                        "命中条件": [*sorted(active_modes), evidence_kind, locator],
                        "独立义务": str(rule.get("instruction") or ""),
                        "适用边界": str(rule.get("prohibited_inference") or ""),
                    },
                    "normalization_provenance": {
                        "kind": "attachment_current_input_projection",
                        "source_surface": surface,
                        "target_unit": unit,
                        "role_effect": "candidate_only_until_adjudication",
                        "evidence_locator": locator,
                    },
                    "evidence_refs": [{
                        "locator": locator,
                        "quote": quote,
                        "role_effect": "professional_input_candidate",
                    }],
                }
                target.setdefault("actors", []).append(candidate)
                added.append({
                    "work_item_id": str(target.get("work_item_id") or ""),
                    "unit": unit,
                    "surface": surface,
                    "locator": locator,
                    "rule_id": str(rule.get("id") or ""),
                })
                seen.add(marker)
    return added


def _source_fact_fallback_packet(
    case: dict[str, Any],
    evidence_compilation: dict[str, Any],
    space: KnowledgeSpace,
    *,
    case_id: str,
) -> dict[str, Any]:
    """模型两次均未抽出 WorkItem 时，用已治理源事实保住执行下限。"""
    candidates: list[dict[str, Any]] = []
    seen_quotes: set[str] = set()
    primary_text = str((case.get("source_content") or {}).get("primary_text") or "")
    source_obligations = list(
        (case.get("routing_facts") or {}).get("source_obligations") or []
    )
    processing_mode = str(detect_processing_mode(
        space,
        primary_text,
        document_title=str((case.get("document") or {}).get("title") or ""),
    ).get("processing_mode") or "")
    source_projection_rule_id = ""
    for rule in space.processing_rules.get("processing_mode_rules") or []:
        projection = rule.get("source_obligation_projection") or {}
        if (
            not isinstance(projection, dict)
            or processing_mode not in {
                str(value) for value in projection.get("processing_modes") or []
            }
        ):
            continue
        required_intents = {
            str(value) for value in projection.get("required_any_intents") or []
        }
        if not required_intents:
            continue
        matched_rows = [
            row for row in source_obligations
            if required_intents
            & {str(value) for value in row.get("intent_candidates") or []}
        ]
        if matched_rows:
            source_obligations = matched_rows
            source_projection_rule_id = str(rule.get("id") or "")
        break

    for row in source_obligations:
        quote = str(row.get("quote") or "").strip()
        if not quote or quote in seen_quotes or row.get("coverage_required") is False:
            continue
        start = row.get("start")
        end = row.get("end")
        locator = (
            f"正文:{start}-{end}"
            if isinstance(start, int) and isinstance(end, int)
            else str(row.get("locator") or row.get("obligation_id") or "")
        )
        candidates.append({"quote": quote, "locator": locator, "source": row})
        seen_quotes.add(quote)

    # A current OA/form adapter can already provide an explicit, source-bound
    # lead/co sentence even when the long primary document has no structured
    # ``routing_facts`` projection.  Keep that sentence as a last-resort
    # extraction fallback only.  It is not a new role inference: the quote and
    # role-bearing candidate were supplied by the visible current form, and
    # the normal binding/adjudication gates still run afterwards.
    form_candidates = [
        row for row in case.get("official_form_candidates") or []
        if isinstance(row, dict)
        and str(row.get("role") or "").strip() in {"lead", "co"}
        and str(row.get("quote") or "").strip()
    ]
    form_quotes: set[str] = set()
    for row in form_candidates:
        quote = str(row.get("quote") or "").strip()
        if not quote or quote in seen_quotes or quote in form_quotes:
            continue
        locator = str(row.get("locator") or row.get("candidate_id") or "")
        source = {
            "applicability_scope": "current_document_assignment",
            "responsibility_actors": [str(row.get("unit") or "").strip()],
            "responsibility_departments": [],
            "source_type": "current_document",
            "assignment_scope": "current_document",
        }
        candidates.append({
            "quote": quote,
            "locator": locator,
            "source": source,
            "evidence_kind": "current_document_form_assignment",
        })
        form_quotes.add(quote)
        seen_quotes.add(quote)

    e1_rules = dict(space.rules.get("E1责任关系证据") or {})
    responsibility_predicates = {
        str(value)
        for values in (e1_rules.get("角色谓词") or {}).values()
        for value in values or []
        if str(value)
    }
    for record in evidence_compilation.get("records") or []:
        if record.get("evidence_kind") != "upstream_authority_directive":
            continue
        quote = str(record.get("quote") or "").strip()
        if not quote or quote in seen_quotes:
            continue
        if not any(predicate in quote for predicate in responsibility_predicates):
            continue
        candidates.append({
            "quote": quote,
            "locator": str(record.get("locator") or record.get("evidence_id") or ""),
            "source": {},
            "evidence_kind": "upstream_authority_directive",
        })
        seen_quotes.add(quote)

    matrix_policy = (
        (space.rules.get("角色语义边界") or {}).get("正式分工表投影") or {}
    )
    matrix_scopes = {
        str(value) for value in matrix_policy.get("适用范围") or []
    }
    source_fact_policy = load_runtime_config().get("source_fact_precedence") or {}
    matrix_actor_policy = (
        source_fact_policy.get("structured_matrix_actor_policy") or {}
    )
    document_sender = str((case.get("document") or {}).get("sender") or "")
    sender_counterpart, _ = space.resolve_counterpart(
        document_sender,
        work_item_text=str((case.get("document") or {}).get("title") or ""),
    )

    work_items: list[dict[str, Any]] = []
    for index, candidate in enumerate(candidates, start=1):
        quote = candidate["quote"]
        activated = space.activate_concepts(quote)
        matched = list(activated.get("matched") or [])
        intents = [
            {
                "text": str((row.get("命中词面") or [row.get("名称") or ""])[0]),
                "concept_id": str(row.get("概念ID") or ""),
            }
            for row in matched
            if str(row.get("概念类型") or "") == "意图"
        ]
        actions = [
            {
                "text": str((row.get("命中词面") or [row.get("名称") or ""])[0]),
                "concept_id": str(row.get("概念ID") or ""),
            }
            for row in matched
            if str(row.get("概念类型") or "") in space.action_types
            and str(row.get("概念类型") or "") != "意图"
        ]
        scopes = [
            {
                "text": str((row.get("命中词面") or [row.get("名称") or ""])[0]),
                "concept_id": str(row.get("概念ID") or ""),
            }
            for row in matched
            if str(row.get("概念类型") or "") in space.scope_types
        ]
        locator = candidate["locator"]
        actors = _explicit_actors_from_quote(
            quote,
            space,
            locator=locator,
        )
        source_row = dict(candidate.get("source") or {})
        scope = str(source_row.get("applicability_scope") or "")
        if matrix_policy.get("启用") and scope in matrix_scopes:
            responsibility_values = [
                str(value).strip()
                for value in [
                    *(source_row.get("responsibility_actors") or []),
                    *(source_row.get("responsibility_departments") or []),
                ]
                if str(value).strip()
            ]
            statistics_by_actor = {
                str(row.get("source_actor") or "").strip(): row
                for row in source_row.get("responsibility_actor_statistics") or []
                if isinstance(row, dict)
                and str(row.get("source_actor") or "").strip()
            }
            known_units = {
                node.removeprefix("org:")
                for node in space.responsibility_to_org.values()
                if node.startswith("org:")
            }
            existing_units = {
                str(actor.get("normalized_unit") or "") for actor in actors
            }
            sample_limit = max(
                1, int(matrix_actor_policy.get("task_sample_limit") or 1)
            )
            for source_actor in responsibility_values:
                statistic = statistics_by_actor.get(source_actor) or {}
                current_count = int(
                    statistic.get("current_scope_occurrence_count") or 0
                )
                explicit_count = int(
                    statistic.get("explicit_district_execution_task_count") or 0
                )
                ambiguous_count = int(
                    statistic.get("ambiguous_shared_responsibility_task_count") or 0
                )
                if (
                    matrix_actor_policy.get("require_current_scope")
                    and statistic
                    and current_count <= 0
                ):
                    continue
                if (
                    matrix_actor_policy.get("exclude_higher_level_only")
                    and statistic
                    and explicit_count + ambiguous_count <= 0
                ):
                    continue
                sample_values = [
                    str(value).strip()
                    for value in [
                        *(statistic.get("explicit_district_execution_task_samples") or []),
                        *(statistic.get("task_samples") or []),
                    ]
                    if str(value).strip()
                ]
                samples = list(dict.fromkeys(sample_values))[:sample_limit]
                context = "\n".join(samples) or quote
                counterpart, _ = space.resolve_counterpart(
                    source_actor,
                    work_item_text=context,
                )
                normalized = counterpart or space.canonical_unit(source_actor)
                if not normalized or normalized not in known_units:
                    continue
                structured_quote = f"责任单位：{source_actor}"
                if samples:
                    structured_quote += "；当前辖区任务：" + "；".join(samples)
                relation_hint = (
                    "lead"
                    if sender_counterpart and normalized == sender_counterpart
                    else "co"
                )
                structured_fields = {
                    "structured_assignment_scope": scope,
                    "structured_source_fact": True,
                    # 正式分工表的当前辖区责任行是当前来源证据，必须显式
                    # 标记 E1。否则关系增强阶段会把已经解析出的 lead/co
                    # 关系降回 unresolved_actor_relation。
                    "structured_source_knowledge_status": "approved",
                    "structured_source_evidence_grade": "E1",
                    "structured_source_parse_status": "complete",
                }
                structured_ref = {
                    "locator": locator,
                    "quote": structured_quote,
                }
                if normalized in existing_units:
                    # 同一单位可能先由原文责任句抽取，再由当前责任表解析。
                    # 合并两类来源，不能因为先出现的原文 actor 而丢失当前
                    # 责任表的适用范围、证据等级和角色关系。
                    existing = next(
                        (
                            actor for actor in actors
                            if str(actor.get("normalized_unit") or "") == normalized
                        ),
                        None,
                    )
                    if existing is not None:
                        existing.update(structured_fields)
                        existing["relation_hint"] = relation_hint
                        existing["source_relation"] = relation_hint
                        refs = existing.setdefault("evidence_refs", [])
                        if not any(
                            isinstance(ref, dict)
                            and ref.get("locator") == structured_ref["locator"]
                            and ref.get("quote") == structured_ref["quote"]
                            for ref in refs
                        ):
                            refs.append(structured_ref)
                    continue
                actors.append({
                    "text": source_actor,
                    "normalized_unit": normalized,
                    "relation_hint": relation_hint,
                    "identity_only": False,
                    **structured_fields,
                    "evidence_refs": [structured_ref],
                })
                existing_units.add(normalized)
            responsibility_text = "\n".join(responsibility_values)
            for actor in actors:
                actor_text = str(actor.get("text") or "")
                unit = str(actor.get("normalized_unit") or "")
                is_responsibility_actor = bool(
                    actor_text and actor_text in responsibility_text
                )
                if not is_responsibility_actor:
                    actor["identity_only"] = True
                    actor["relation_hint"] = None
                    continue
                actor["structured_assignment_scope"] = scope
                actor["relation_hint"] = (
                    "lead"
                    if sender_counterpart and unit == sender_counterpart
                    else "co"
                )
            # 责任表经常同时给出“市级责任单位”和“区级对口单位”。两者
            # 经过层级归一后可能落到同一个 canonical unit；这里合并为一
            # 条事实，保留结构化责任表的适用范围、角色和证据，避免后续
            # 关系增强按重复 actor 的不同表面词重新裁决。
            merged_actors: dict[str, dict[str, Any]] = {}
            merged_order: list[str] = []
            for actor in actors:
                unit = str(actor.get("normalized_unit") or "").strip()
                if not unit:
                    merged_order.append(f"__actor_{len(merged_order)}")
                    merged_actors[merged_order[-1]] = actor
                    continue
                if unit not in merged_actors:
                    merged_actors[unit] = actor
                    merged_order.append(unit)
                    continue
                primary = merged_actors[unit]
                if actor.get("structured_source_fact"):
                    for key in (
                        "structured_assignment_scope",
                        "structured_source_fact",
                        "structured_source_knowledge_status",
                        "structured_source_evidence_grade",
                        "structured_source_parse_status",
                    ):
                        if actor.get(key) is not None:
                            primary[key] = actor[key]
                    relation = str(actor.get("relation_hint") or "")
                    if relation in {"lead", "co", "joint"}:
                        primary["relation_hint"] = relation
                        primary["source_relation"] = relation
                refs = primary.setdefault("evidence_refs", [])
                for ref in actor.get("evidence_refs") or []:
                    if ref not in refs:
                        refs.append(ref)
            actors = [merged_actors[key] for key in merged_order]
        work_items.append({
            "work_item_id": f"fallback-{index:03d}",
            "obligation_text": quote,
            "intent": intents,
            "actions": actions,
            "objects": [],
            "scopes": scopes,
            "requested_change": [],
            "purpose": None,
            "deliverables": [],
            "modality": None,
            "process_stage": [],
            "actors": actors,
            "jurisdiction": [],
            "constraints": {
                "procedure": [],
                "joint_requirements": [],
                "funding_investment": [],
                "other": [],
            },
            "deadline": [],
            "applicability_status": "当前有效",
            "source_fact_kind": str(
                candidate.get("evidence_kind") or "source_obligation"
            ),
            "unmapped_terms": [],
            "evidence_refs": [{"locator": locator, "quote": quote}],
        })
    return {
        "schema_version": "responsibility-evidence-runtime/1.0",
        "case_id": case_id,
        "work_items": work_items,
        "background_items": [],
        "document_deadlines": [],
        "missing_facts": [],
        "extraction_receipt": {
            "mode": "governed_source_fact_fallback",
            "reason": "model_full_and_focused_pass_returned_no_work_items",
            "source_fact_count": len(work_items),
            "source_obligation_projection_rule": source_projection_rule_id,
        },
    }


def _clean_structured_actor_surface(value: Any) -> str:
    """清理责任表解析器把责任谓词尾部并入单位名的情况。"""
    text = re.sub(r"\s+", "", str(value or "")).strip(" 、,，;；")
    text = re.sub(r"等(?:按职责分工|分别负责|负责|落实|实施).*$", "", text)
    return text.strip(" 、,，;；")


def _structured_row_actor_unit(
    surface: str,
    *,
    work_item_text: str,
    space: KnowledgeSpace,
    source_level_hint: str = "",
) -> tuple[str | None, str | None]:
    """将源事实责任行中的市级主体投影为区级对口。"""
    cleaned = _clean_structured_actor_surface(surface)
    if not cleaned:
        return None, None
    counterpart, relation = space.resolve_counterpart(
        cleaned,
        work_item_text=work_item_text,
    )
    if counterpart:
        return counterpart, str((relation or {}).get("knowledge_status") or "approved")
    # City-level responsibility tables commonly omit the repeated "市"
    # prefix after the first actor (for example "市发改委、交通运输局、
    # 商务局").  Only inside a source list whose level is already explicit,
    # resolve such suffixes through published counterpart relations.  Never
    # register the bare suffix globally, because a local "商务局" must remain
    # the district organization in ordinary prose.
    if source_level_hint == "city_list":
        candidates: list[dict[str, Any]] = []
        for candidate in space.organization_relations.get("records") or []:
            if candidate.get("relation_type") != "CITY_DISTRICT_COUNTERPART":
                continue
            aliases = [
                candidate.get("from_org"),
                *(candidate.get("from_aliases") or []),
            ]
            if any(
                str(alias or "").strip().endswith(cleaned)
                for alias in aliases
                if str(alias or "").strip()
            ):
                candidates.append(candidate)
        targets = {
            str(candidate.get("to_org") or "").strip()
            for candidate in candidates
            if str(candidate.get("to_org") or "").strip()
        }
        if len(targets) == 1:
            candidate = candidates[0]
            target = next(iter(targets))
            return (
                space.canonical_unit(target) or target,
                str(candidate.get("knowledge_status") or "approved"),
            )
    canonical = space.canonical_unit(cleaned)
    if canonical:
        return canonical, "approved"
    # 未发布的对口只能作为 candidate 责任，不进入普通归一表。
    for record in (space.organization_relations.get("records") or []):
        if record.get("relation_type") != "CITY_DISTRICT_COUNTERPART":
            continue
        aliases = {
            str(value).strip()
            for value in [record.get("from_org"), *(record.get("from_aliases") or [])]
            if str(value).strip()
        }
        if cleaned not in aliases:
            continue
        target = str(record.get("to_org") or "").strip()
        if not target:
            continue
        return space.canonical_unit(target) or target, str(
            record.get("knowledge_status") or "candidate"
        )
    return None, None


def _derive_inline_responsibility_rows_from_text(
    primary_text: str,
    space: KnowledgeSpace,
) -> list[dict[str, Any]]:
    """从主文的结构化责任段编译源侧责任行。

    这是输入证据编译，不是主协办推理：只识别受治理的“责任单位/责任部门”
    结构，并保留整段原文和字符定位。模型或评测数据可能只提供了部分行时，
    运行时仍能从当前主文恢复责任行；单位角色仍由后续 WorkItem 裁决决定。
    """
    text = str(primary_text or "")
    if not text:
        return []
    marker_terms = set()
    stop_terms = set()
    for rule in (
        (space.processing_rules.get("global_invariants") or {})
        .get("routing_extraction_rules") or []
    ):
        if str(rule.get("id") or "") != "actor.inline_responsibility_is_direct_evidence":
            continue
        marker_terms.update(
            str(term).strip()
            for term in rule.get("trigger_terms") or []
            if str(term).strip()
        )
        stop_terms.update(
            str(term).strip()
            for term in rule.get("stop_terms") or []
            if str(term).strip()
        )
    if not marker_terms:
        return []

    def compact_text(value: Any) -> str:
        return re.sub(r"\s+", "", str(value or ""))

    heading = re.compile(
        r"(?m)^\s*(?:（[一二三四五六七八九十百]+）"
        r"|\([一二三四五六七八九十百]+\)"
        r"|[一二三四五六七八九十百]+、|\d+[.、])"
    )
    headings = list(heading.finditer(text))
    if not headings:
        headings = [re.match(r"", text)]
    rows: list[dict[str, Any]] = []
    marker_re = re.compile(
        r"(?:" + "|".join(re.escape(term) for term in sorted(marker_terms, key=len, reverse=True))
        + r")\s*[:：]"
    )
    stop_re = (
        re.compile(
            r"(?m)^\s*(?:"
            + "|".join(re.escape(term) for term in sorted(stop_terms, key=len, reverse=True))
            + r")\s*[:：]"
        )
        if stop_terms
        else None
    )
    for index, current in enumerate(headings):
        start = current.start() if current is not None else 0
        end = (
            headings[index + 1].start()
            if index + 1 < len(headings)
            else len(text)
        )
        block = text[start:end].strip()
        markers = list(marker_re.finditer(block))
        if not markers:
            continue

        # A single numbered section may contain several independent labels,
        # e.g. ``牵头单位：A\n配合单位：B\n完成时限：...``.  Split at every
        # governed label so the role-bearing source facts are not merged.
        task_number = str(block.split(None, 1)[0]).strip(" \t")
        task_content = block[:markers[0].start()].strip(" \t\r\n")
        activated = space.activate_concepts(task_content)
        action_terms: list[str] = []
        action_candidates: list[str] = []
        for concept in activated.get("matched") or []:
            concept_type = str(concept.get("概念类型") or "")
            if concept_type not in space.action_types:
                continue
            concept_id = str(concept.get("概念ID") or "")
            if concept_id.startswith("action:"):
                action_candidates.append(concept_id.removeprefix("action:"))
            terms = concept.get("命中词面") or [concept.get("名称") or ""]
            action_terms.extend(
                str(term).strip() for term in terms if str(term).strip()
            )

        for marker_index, marker in enumerate(markers):
            segment_end = (
                markers[marker_index + 1].start()
                if marker_index + 1 < len(markers)
                else len(block)
            )
            if stop_re is not None:
                stop_match = stop_re.search(block, marker.end(), segment_end)
                if stop_match:
                    segment_end = stop_match.start()
            responsibility_text = block[marker.end():segment_end].strip()
            for stop in ("〕", "】"):
                stop_at = responsibility_text.find(stop)
                if stop_at >= 0:
                    responsibility_text = responsibility_text[:stop_at]
                    break
            responsibility_text = re.sub(
                r"[)）\]】〕]+\s*$", "", responsibility_text
            ).strip(" 、,，;；")
            if not responsibility_text:
                continue
            locator_start = start + marker.start()
            locator_end = min(end, start + segment_end)
            locator = f"chars:{locator_start}-{locator_end}"
            parsed_actors = _explicit_actors_from_quote(
                responsibility_text, space, locator=locator
            )
            actor_texts = list(dict.fromkeys(
                str(actor.get("text") or "").strip()
                for actor in parsed_actors
                if str(actor.get("text") or "").strip()
            ))
            level_hint = (
                "city_list"
                if re.search(
                    r"(?:市委|市政府|市级|深圳市|市)[^，,。；;]{0,18}"
                    r"(?:局|委|办|政府|中心)",
                    responsibility_text,
                )
                else ""
            )
            # In a city responsibility list, later atoms may omit the repeated
            # level prefix.  Resolve them only through governed counterpart
            # knowledge, never by registering a global alias.
            for raw_atom in re.split(r"[、，,；;]+", responsibility_text):
                atom = _clean_structured_actor_surface(raw_atom)
                if not atom or atom in actor_texts:
                    continue
                normalized, _ = _structured_row_actor_unit(
                    atom,
                    work_item_text=block,
                    space=space,
                    source_level_hint=level_hint,
                )
                if normalized:
                    actor_texts.append(atom)
            if not actor_texts:
                continue
            marker_text = re.sub(r"\s*[:：].*$", "", marker.group(0)).strip()
            marker_role = (
                "lead" if re.search(r"(?:牵头|主办|承办)", marker_text)
                else "co" if re.search(r"(?:配合|协办)", marker_text)
                else None
            )
            digest = hashlib.sha1(
                f"{locator}|{responsibility_text}".encode("utf-8")
            ).hexdigest()[:12]
            rows.append({
                "row_id": f"IR-DERIVED-{digest}",
                "task_number": task_number,
                "source_file_id": "main",
                "source_locator": locator,
                "source_quote": (
                    f"{task_content}\n{marker_text}：{responsibility_text}"
                ).strip(),
                "task_content": task_content or block,
                "responsibility_text": responsibility_text,
                "responsibility_actors": actor_texts,
                "responsibility_marker": marker_text,
                "responsibility_role": marker_role,
                "responsibility_level_hint": level_hint,
                "action_candidates": list(dict.fromkeys(action_candidates)),
                "action_terms": list(dict.fromkeys(action_terms)),
                "territory_terms": [],
                "relation_type": "inline_trailing_responsibility",
                "actor_assignment_semantics": (
                    "explicit_lead" if marker_role == "lead"
                    else "explicit_co" if marker_role == "co"
                    else "flat_joint_unaligned"
                ),
                "row_evidence_grade": "E1",
                "row_status": "observed",
                "parse_status": "complete",
                "derived_from_source_text": True,
            })

    # Some source documents state responsibility inline instead of using a
    # ``责任单位：`` table (for example ``明确区城管局负责实施……``).  Recover
    # only the same explicit grammar here.  This remains source evidence: the
    # later WorkItem binding and role adjudication still decide whether it is
    # applicable.  The role vocabulary comes from governed knowledge so this
    # pass does not create a second business dictionary in Python.
    role_predicates = {
        str(value).strip()
        for values in ((space.rules.get("E1责任关系证据") or {}).get("角色谓词") or {}).values()
        for value in (values or [])
        if str(value).strip()
    }
    inline_predicates = role_predicates & {
        "负责", "牵头", "主办", "承办"
    }
    if inline_predicates:
        sentence_re = re.compile(r"[^。！？；;\n]{4,500}[。！？；;\n]?")
        predicate_re = re.compile(
            r"(?:" + "|".join(
                re.escape(value) for value in sorted(inline_predicates, key=len, reverse=True)
            ) + r")"
        )
        directive_re = re.compile(r"(?:请|应当|应(?!急)|须|需|明确|指定|交由|责成|安排|由)")
        background_re = re.compile(
            r"(?:前期|此前|曾经|已完成|已经完成|开展了|参加了|听取了|召开了|"
            r"会议指出|会议要求|有关情况|总结|报告如下|研究了)"
        )
        event_re = re.compile(
            r"(?:主办单位|承办单位|协办单位|总决赛|论坛|大会|文博会|展会)"
        )
        placeholders = {
            str(value).strip()
            for value in ((space.rules.get("占位符集合") or {}).get("集合") or {})
            if str(value).strip()
        }
        seen_inline = {
            compact_text(row.get("source_quote"))
            for row in rows
            if compact_text(row.get("source_quote"))
        }
        for match in sentence_re.finditer(text):
            quote = match.group(0).strip()
            if not quote or quote.startswith(("#", "文件：")):
                continue
            if re.search(
                r"(?:责任单位|贵任单位|责任部门|牵头单位|协办单位|配合单位|"
                r"牵头部门|配合部门|承办单位|负责单位)\s*[:：]",
                quote,
            ):
                # The labelled-table pass above already emitted this row;
                # avoid a second, less precise inline copy.
                continue
            if not predicate_re.search(quote):
                continue
            if background_re.search(quote):
                continue
            if event_re.search(quote):
                # Event organizer roles are not current office-routing
                # responsibility, even though they use the same verbs.
                continue
            first_predicate = predicate_re.search(quote)
            if first_predicate is None or not directive_re.search(
                quote[: first_predicate.start() + 1]
            ):
                # ``会同`` in a report often describes work already done by
                # the issuer.  Without a current instruction cue it is not a
                # current responsibility assignment.
                continue
            # ``负责同志/负责人/负责单位`` are identity or heading phrases,
            # not an inline assignment to the named organization.
            if re.search(r"负责(?:同志|人|单位|部门)", quote) and not re.search(
                r"(?:牵头|主办|承办|协办|配合|会同)", quote
            ):
                continue
            actors = _explicit_actors_from_quote(
                quote,
                space,
                locator=f"chars:{match.start()}-{match.end()}",
            )
            if not actors:
                continue
            roles: list[str] = []
            scoped_actors: list[dict[str, Any]] = []
            for actor in actors:
                surface = str(actor.get("text") or "").strip()
                normalized = str(actor.get("normalized_unit") or "").strip()
                if not surface:
                    continue
                if normalized in placeholders or normalized.startswith(("各", "所有")):
                    continue
                # ``负责`` is an obligation predicate, not by itself a
                # lead/co-role claim. Meeting notes routinely say that a
                # local office is ``负责实施`` while the adjudicated role is
                # a co-owner of the work item. Keep that actor as source
                # evidence, but only explicit organizational role markers
                # may promote an inline row to lead here.
                lead_near = re.search(
                    rf"(?:由|请|明确由)?\s*{re.escape(surface)}"
                    rf"(?:[、，,：:\s]{{0,4}})(?:牵头|主办|承办)"
                    rf"(?!同志|人|单位|部门)",
                    quote,
                )
                obligation_near = re.search(
                    rf"(?:由|请|明确由)?\s*{re.escape(surface)}"
                    rf"(?:[、，,：:\s]{{0,4}})(?:牵头|主办|承办|负责)"
                    rf"(?!同志|人|单位|部门)",
                    quote,
                )
                role = "lead" if lead_near else "obligation" if obligation_near else ""
                if role:
                    roles.append(role)
                    if role == "lead":
                        actor["relation_hint"] = role
                    scoped_actors.append(actor)
            if not roles:
                continue
            if not any(
                "福田" in str(actor.get("text") or "")
                or str(actor.get("text") or "").startswith("区")
                for actor in scoped_actors
            ):
                # This runtime routes the current Futian office.  A citywide
                # policy sentence is not enough to manufacture a local
                # WorkItem from an inline verb; a local actor surface must be
                # explicit.  A mere ``福田区`` mention elsewhere in the
                # sentence cannot license a city-level counterpart.
                continue
            quote_key = compact_text(quote)
            if quote_key in seen_inline:
                continue
            activated = space.activate_concepts(quote)
            action_candidates: list[str] = []
            action_terms: list[str] = []
            for concept in activated.get("matched") or []:
                if str(concept.get("概念类型") or "") not in space.action_types:
                    continue
                concept_id = str(concept.get("概念ID") or "")
                if concept_id.startswith("action:"):
                    action_candidates.append(concept_id.removeprefix("action:"))
                action_terms.extend(
                    str(term).strip()
                    for term in (concept.get("命中词面") or [concept.get("名称") or ""])
                    if str(term).strip()
                )
            marker_match = predicate_re.search(quote)
            marker = marker_match.group(0) if marker_match else ""
            marker_role = (
                "lead" if marker in {"牵头", "主办", "承办"}
                and all(role == "lead" for role in roles)
                else None
            )
            digest = hashlib.sha1(
                f"chars:{match.start()}-{match.end()}|{quote_key}".encode("utf-8")
            ).hexdigest()[:12]
            rows.append({
                "row_id": f"IR-INLINE-{digest}",
                "task_number": "inline",
                "source_file_id": "main",
                "source_locator": f"chars:{match.start()}-{match.end()}",
                "source_quote": quote,
                "task_content": quote,
                "responsibility_text": quote,
                "responsibility_actors": list(dict.fromkeys([
                    str(actor.get("text") or "").strip()
                    for actor in scoped_actors
                    if str(actor.get("text") or "").strip()
                ])),
                "responsibility_marker": marker,
                "responsibility_role": marker_role,
                "responsibility_level_hint": "",
                "action_candidates": list(dict.fromkeys(action_candidates)),
                "action_terms": list(dict.fromkeys(action_terms)),
                "territory_terms": [],
                "relation_type": "inline_responsibility_row",
                "actor_assignment_semantics": (
                    "explicit_lead" if marker_role == "lead"
                    else "explicit_co" if marker_role == "co"
                    else "flat_joint_unaligned"
                ),
                "row_evidence_grade": "E1",
                "row_status": "observed",
                "parse_status": "complete",
                "derived_from_source_text": True,
            })
            seen_inline.add(quote_key)
    return rows


def _merge_inline_responsibility_rows(
    packet: dict[str, Any],
    case: dict[str, Any],
    space: KnowledgeSpace,
    *,
    allowed_file_ids: set[str],
) -> list[dict[str, Any]]:
    """将已治理的原文责任行编译为当前 WorkItem 的主体证据。

    责任行属于源侧事实：它只携带原文责任段、责任单位和定位，不读取
    source_side_enrichment、reference 或 hidden Gold。模型已经抽到对应
    WorkItem 时只补主体；没有覆盖时才生成一个最小 WorkItem，避免长附件
    表格因模型漏读而造成候选召回缺失。
    """
    routing_facts = dict(case.get("routing_facts") or {})
    source_policy = load_runtime_config().get("source_fact_precedence") or {}
    unqualified_policy = source_policy.get("unqualified_evidence_policy") or {}
    unqualified_grades = {
        str(value)
        for value in unqualified_policy.get("source_grades") or []
        if str(value)
    }
    unqualified_runtime_grade = str(
        unqualified_policy.get("runtime_grade") or ""
    )
    unqualified_knowledge_status = str(
        unqualified_policy.get("knowledge_status") or ""
    )
    accepted_scopes = {
        str(value)
        for value in source_policy.get("accepted_applicability_scopes") or []
    }
    document = case.get("document") or {}
    sender_counterpart, _ = space.resolve_counterpart(
        str(document.get("sender") or ""),
        work_item_text=str(document.get("title") or ""),
    )
    primary_text = str((case.get("source_content") or {}).get("primary_text") or "")

    def compact(value: Any) -> str:
        return re.sub(r"\s+", "", str(value or ""))

    rows = []
    for row in routing_facts.get("inline_responsibility_rows") or []:
        if not isinstance(row, dict):
            continue
        if str(row.get("row_status") or "observed") != "observed":
            continue
        parse_status = str(row.get("parse_status") or "complete")
        evidence_grade = str(row.get("row_evidence_grade") or "E1")
        has_responsibility_marker = bool(
            str(row.get("responsibility_marker") or "").strip()
            or re.search(
                r"(?:责任单位|贵任单位|责任部门|牵头单位|协办单位|配合单位|"
                r"牵头部门|配合部门|承办单位|负责单位)\s*[:：]",
                str(row.get("source_quote") or ""),
            )
        )
        if parse_status == "complete" and evidence_grade == "E1":
            rows.append(row)
        elif evidence_grade == "E0" and has_responsibility_marker:
            # OCR 跨页可能让行级解析不完整，但责任单位原文仍可机械解析。
            # 这种行只补候选事实，不赋予明示主协办关系。
            rows.append(row)
    # Source metadata is allowed to be incomplete.  Recover additional rows
    # from the primary document's explicit responsibility syntax without
    # reading source-side enrichment or any hidden reference data.
    existing_locators = {
        str(row.get("source_locator") or "") for row in rows
        if str(row.get("source_locator") or "")
    }
    existing_quotes = {
        compact(row.get("source_quote")) for row in rows
        if compact(row.get("source_quote"))
    }
    for derived in _derive_inline_responsibility_rows_from_text(primary_text, space):
        locator = str(derived.get("source_locator") or "")
        quote_key = compact(derived.get("source_quote"))
        if locator in existing_locators or quote_key in existing_quotes:
            continue
        rows.append(derived)
        existing_locators.add(locator)
        existing_quotes.add(quote_key)
    if not rows:
        return []

    def row_allowed(row: dict[str, Any]) -> bool:
        source_file = str(row.get("source_file_id") or "main").strip()
        return source_file in {"", "main"} or source_file in allowed_file_ids

    def actor_records(row: dict[str, Any], text: str) -> list[dict[str, Any]]:
        responsibility_text = str(row.get("responsibility_text") or "").strip()
        raw_actors = list(row.get("responsibility_actors") or [])
        if not raw_actors and responsibility_text:
            raw_actors = [responsibility_text]
        row_e1_rules = dict(space.rules.get("E1责任关系证据") or {})
        row_role_predicates = dict(row_e1_rules.get("角色谓词") or {})
        row_parallel_terms = [
            str(value).strip()
            for value in (
                (row_e1_rules.get("并列责任归一") or {}).get("触发谓词") or []
            )
            if str(value).strip()
        ]
        records: list[dict[str, Any]] = []
        seen: set[str] = set()
        level_hint = str(row.get("responsibility_level_hint") or "")
        if not level_hint:
            level_hint = (
                "city_list"
                if re.search(
                    r"(?:市委|市政府|市级|深圳市|市)[^，,。；;]{0,18}"
                    r"(?:局|委|办|政府|中心)",
                    responsibility_text,
                )
                else ""
            )
        source_quote = str(row.get("source_quote") or "").strip()
        all_role_terms = [
            str(term).strip()
            for terms in row_role_predicates.values()
            for term in (terms or [])
            if str(term).strip()
        ]
        all_role_terms.extend(row_parallel_terms)
        sentence_boundary = (
            (space.processing_rules.get("事实修复规则") or {})
            .get("责任句法边界")
            or {}
        )
        unranked_terms = {
            str(value).strip()
            for value in (
                (sentence_boundary.get("无排序责任列表") or {}).get(
                    "unranked_predicates"
                ) or []
            )
            if str(value).strip()
        }
        # “责任单位：A、B”是平铺的当前事实；“A牵头会同B”才是带
        # 角色排序的责任句。前者可以支持协办侧当前证据，不能预先替
        # 后者给所有单位设定关系。
        responsibility_region = responsibility_text
        marker_match = re.search(
            r"(?:责任单位|贵任单位|责任部门)\s*[:：]\s*(.*)",
            source_quote,
            flags=re.S,
        )
        if marker_match:
            responsibility_region = (
                f"{responsibility_region} {marker_match.group(1)}"
            )
        has_responsibility_marker = bool(marker_match)
        # “按职责分工落实/执行”是一个整体的无排序尾语。不能先把
        # “按职责分工”剥掉，再把剩下的“落实”误判成主责谓词。
        # PDF 换行可能把“按职责分工”拆成“按职\n责分工”；先压缩空白，
        # 再做短语判断，避免把断行后的“落实”当成独立主责谓词。
        role_check_region = compact(responsibility_region)
        if unranked_terms:
            unranked_tail = "|".join(
                sorted(
                    (re.escape(term) for term in unranked_terms),
                    key=len,
                    reverse=True,
                )
            )
            role_check_region = re.sub(
                rf"(?:{unranked_tail})"
                rf"(?:落实|执行|开展|履行|推进|完成)?",
                "",
                role_check_region,
            )
        has_explicit_role_predicate = any(
            term in role_check_region and term not in unranked_terms
            for term in all_role_terms
        )
        inline_current_assignment = bool(
            str(row.get("relation_type") or "")
            in {"inline_trailing_responsibility", "inline_responsibility_row"}
            and str(row.get("row_evidence_grade") or "E1") == "E1"
            and has_responsibility_marker
        )
        explicit_marker_role = str(row.get("responsibility_role") or "").strip()
        if explicit_marker_role not in {"lead", "co"}:
            explicit_marker_role = ""
        if not raw_actors:
            match = re.search(
                r"(?:责任单位|贵任单位|责任部门)\s*[:：]\s*(.*)",
                source_quote,
                flags=re.S,
            )
            if match:
                parsed = _explicit_actors_from_quote(
                    match.group(1),
                    space,
                    locator=str(row.get("source_locator") or row.get("row_id") or ""),
                )
                raw_actors = [str(actor.get("text") or "") for actor in parsed]
        for raw in raw_actors:
            surface = _clean_structured_actor_surface(raw)
            if not surface:
                continue
            unit, knowledge_status = _structured_row_actor_unit(
                surface,
                work_item_text=text,
                space=space,
                source_level_hint=level_hint,
            )
            if not unit or unit in seen:
                continue
            seen.add(unit)
            evidence_grade = str(row.get("row_evidence_grade") or "E1")
            source_evidence_grade = evidence_grade
            review_only_source = evidence_grade in unqualified_grades
            if review_only_source and unqualified_runtime_grade:
                evidence_grade = unqualified_runtime_grade
            applicability_scope = str(row.get("applicability_scope") or "")
            current_scope = applicability_scope in accepted_scopes
            relation_hint = None
            if explicit_marker_role:
                # ``牵头单位``/``配合单位`` labels are explicit role-bearing
                # source facts.  Preserve the role at actor level; the later
                # adjudicator still applies scope and contradiction checks.
                relation_hint = explicit_marker_role
            elif (
                (current_scope or inline_current_assignment)
                and evidence_grade == "E1"
                and not has_explicit_role_predicate
                and not (
                    inline_current_assignment
                    and sender_counterpart
                    and unit == sender_counterpart
                )
            ):
                relation_hint = (
                    "lead"
                    if re.search(r"牵头|总负责", responsibility_text)
                    and len(raw_actors) == 1
                    else "co"
                )
            elif sender_counterpart and unit == sender_counterpart:
                # 市级发文单位的区级对口可作为文档主办锚点；责任表未声明
                # 当前辖区适用范围时，不把同行其他单位直接升级为协办。
                relation_hint = "lead"
            responsibility_quote = f"责任单位：{responsibility_text or surface}"
            # 保留完整源句，后续责任句法解码需要看到“会同/牵头”与主体
            # 的相对位置；责任字段仍作为第二条短证据保留，便于审计。
            quote = (
                source_quote
                if source_quote and surface in source_quote
                else responsibility_quote
            )
            refs = [{
                "locator": str(row.get("source_locator") or row.get("row_id") or ""),
                "quote": quote,
            }]
            if quote != responsibility_quote:
                refs.append({
                    "locator": str(row.get("source_locator") or row.get("row_id") or ""),
                    "quote": responsibility_quote,
                })
            records.append({
                "text": surface,
                "normalized_unit": unit,
                "relation_hint": relation_hint,
                "identity_only": False,
                "structured_assignment_scope": (
                    applicability_scope if current_scope
                    else "current_inline_responsibility"
                    if inline_current_assignment or explicit_marker_role
                    else "source_inline_lead_counterpart"
                    if relation_hint == "lead"
                    else None
                ),
                "structured_source_fact": True,
                "structured_source_knowledge_status": (
                    unqualified_knowledge_status
                    if review_only_source and unqualified_knowledge_status
                    else knowledge_status if evidence_grade == "E1" else "candidate"
                ),
                "structured_source_evidence_grade": evidence_grade,
                "structured_source_original_evidence_grade": source_evidence_grade,
                "review_context_only": review_only_source,
                "structured_source_parse_status": str(
                    row.get("parse_status") or "complete"
                ),
                "evidence_refs": refs,
            })
        return records

    def find_item(row: dict[str, Any]) -> dict[str, Any] | None:
        row_quote = compact(row.get("task_content") or row.get("source_quote"))
        row_locator = str(row.get("source_locator") or "")
        if not row_quote and not row_locator:
            return None
        for item in packet.get("work_items") or []:
            refs = item.get("evidence_refs") or []
            item_text = compact(item.get("obligation_text"))
            if row_quote and item_text and (
                row_quote in item_text or item_text in row_quote
            ):
                return item
            if row_locator and any(row_locator in str(ref.get("locator") or "") for ref in refs if isinstance(ref, dict)):
                return item

        # PDF/OCR page markers and a leading responsibility list often make
        # exact containment fail.  Bind by the first substantive numbered
        # section anchor instead.  The anchor includes enough body text to
        # distinguish repeated headings such as multiple "（一）" sections.
        section_pattern = re.compile(
            r"(?:（[一二三四五六七八九十百]+）|"
            r"\([一二三四五六七八九十百]+\)|"
            r"[一二三四五六七八九十百]+、|\d+[.、])"
        )

        def section_anchor(value: str) -> str:
            normalized = compact(value)
            match = section_pattern.search(normalized)
            if not match:
                return ""
            return normalized[match.start():match.start() + 72]

        row_anchor = section_anchor(row_quote)
        if row_anchor:
            for item in packet.get("work_items") or []:
                item_anchor = section_anchor(compact(item.get("obligation_text")))
                if not item_anchor:
                    continue
                # A 48-character prefix gives a stable local anchor while
                # avoiding a match on a generic section heading alone.
                prefix = row_anchor[:48]
                if len(prefix) >= 48 and (
                    item_anchor.startswith(prefix)
                    or prefix in item_anchor
                ):
                    return item

        # ActionClaim compilation may retain the task body but omit the
        # trailing responsibility list.  Bind that row to the best matching
        # existing item by its long ordered prefix instead of creating a
        # duplicate source WorkItem.  A short shared heading is insufficient;
        # require a substantial prefix to preserve item boundaries.
        best_item: dict[str, Any] | None = None
        best_score = 0
        prefix = row_quote[:180]
        for item in packet.get("work_items") or []:
            item_text = compact(item.get("obligation_text"))
            if not item_text or not prefix:
                continue
            common = 0
            for left, right in zip(prefix, item_text):
                if left != right:
                    break
                common += 1
            if common < 80:
                continue
            score = common
            if score > best_score:
                best_item = item
                best_score = score
        return best_item
        return None

    def row_concepts(row: dict[str, Any], task_text: str) -> tuple[list[dict[str, str]], list[dict[str, str]], list[dict[str, str]]]:
        activated = space.activate_concepts(task_text)
        matched = list(activated.get("matched") or [])
        action_ids = {
            str(value).removeprefix("action:")
            for value in row.get("action_candidates") or []
            if str(value).strip()
        }
        actions: list[dict[str, str]] = []
        intents: list[dict[str, str]] = []
        scopes: list[dict[str, str]] = []
        for concept in matched:
            concept_id = str(concept.get("概念ID") or "")
            concept_type = str(concept.get("概念类型") or "")
            text = str((concept.get("命中词面") or [concept.get("名称") or ""])[0])
            if concept_type == "意图":
                intents.append({"text": text, "concept_id": concept_id})
            elif concept_type in space.action_types:
                actions.append({"text": text, "concept_id": concept_id})
            elif concept_type in space.scope_types:
                scopes.append({"text": text, "concept_id": concept_id})
        for raw_id in action_ids:
            concept_id = f"action:{raw_id}"
            if concept_id not in {row["concept_id"] for row in actions} and concept_id in space.concept_by_id:
                actions.append({
                    "text": str(space.concept_by_id[concept_id].get("名称") or concept_id),
                    "concept_id": concept_id,
                })
        return (
            list({row["concept_id"]: row for row in intents}.values()),
            list({row["concept_id"]: row for row in actions}.values()),
            list({row["concept_id"]: row for row in scopes}.values()),
        )

    trace: list[dict[str, Any]] = []
    seen_row_ids: set[str] = set()
    for row in rows:
        row_id = str(row.get("row_id") or row.get("source_locator") or "")
        if not row_id or row_id in seen_row_ids or not row_allowed(row):
            continue
        task_text = str(row.get("task_content") or row.get("source_quote") or "").strip()
        source_file = str(row.get("source_file_id") or "main").strip()
        if not task_text or (source_file in {"", "main"} and task_text not in primary_text):
            # main 责任行必须能回指当前原文；附件行由 allowed_file_ids 约束。
            continue
        actors = actor_records(row, task_text)
        if not actors:
            continue
        item = find_item(row)
        row_intents, row_actions, row_scopes = row_concepts(row, task_text)
        if item is None:
            derived_row = bool(
                row.get("derived_from_source_text")
                or row.get("relation_type") == "inline_trailing_responsibility"
            )
            if derived_row and not (
                row.get("action_candidates") or row.get("action_terms")
            ):
                # A responsibility suffix is source evidence, not a standalone
                # obligation.  Do not create an empty WorkItem merely because
                # the model failed to bind it; retain the orphan for review.
                trace.append({
                    "row_id": row_id,
                    "work_item_id": None,
                    "units": sorted({actor["normalized_unit"] for actor in actors}),
                    "source_locator": str(row.get("source_locator") or ""),
                    "status": "orphan_source_fact_review",
                })
                seen_row_ids.add(row_id)
                continue
            item = {
                "work_item_id": f"source-row-{len(packet.get('work_items') or []) + 1:03d}",
                "obligation_text": task_text,
                "intent": row_intents, "actions": row_actions, "objects": [], "scopes": row_scopes,
                "requested_change": [], "purpose": None, "deliverables": [],
                "modality": None, "process_stage": [], "actors": [],
                "jurisdiction": [],
                "constraints": {"procedure": [], "joint_requirements": [], "funding_investment": [], "other": []},
                "deadline": [], "applicability_status": "当前有效",
                "source_fact_kind": "inline_responsibility_row",
                "unmapped_terms": [],
                "evidence_refs": [{
                    "locator": str(row.get("source_locator") or row_id),
                    "quote": str(row.get("source_quote") or task_text),
                }],
            }
            packet.setdefault("work_items", []).append(item)
        else:
            # 模型可能抽到了义务正文，却漏掉责任表行的动作/意图概念；
            # 只补源行命中的概念，不覆盖模型已抽取的原词。
            for field, values in (("intent", row_intents), ("actions", row_actions), ("scopes", row_scopes)):
                existing_concepts = {
                    str(value.get("concept_id") or "")
                    for value in item.get(field) or []
                    if isinstance(value, dict)
                }
                item.setdefault(field, []).extend(
                    value for value in values
                    if value.get("concept_id") not in existing_concepts
                )
        existing_by_unit = {
            str(actor.get("normalized_unit") or ""): actor
            for actor in item.get("actors") or []
            if isinstance(actor, dict) and str(actor.get("normalized_unit") or "")
        }
        for actor in actors:
            unit = str(actor.get("normalized_unit") or "")
            if not unit:
                continue
            existing_actor = existing_by_unit.get(unit)
            if existing_actor is None:
                item.setdefault("actors", []).append(actor)
                existing_by_unit[unit] = actor
                continue
            # 模型可能已经抽出同一主体，但其 relation_hint 只是待验证
            # 事实。源责任行是更具体的当前证据，必须合并到原 actor，不能
            # 仅以 canonical unit 去重后丢弃 E1、适用范围和责任关系。
            if actor.get("structured_source_fact"):
                for key in (
                    "structured_assignment_scope",
                    "structured_source_fact",
                    "structured_source_knowledge_status",
                    "structured_source_evidence_grade",
                    "structured_source_parse_status",
                ):
                    if actor.get(key) is not None:
                        existing_actor[key] = actor[key]
                relation = str(actor.get("relation_hint") or "")
                if relation in {"lead", "co", "joint"}:
                    existing_actor["relation_hint"] = relation
                    existing_actor["source_relation"] = relation
                existing_actor["identity_only"] = False
            refs = existing_actor.setdefault("evidence_refs", [])
            for ref in actor.get("evidence_refs") or []:
                if ref not in refs:
                    refs.append(ref)
        item.setdefault("evidence_refs", []).append({
            "locator": str(row.get("source_locator") or row_id),
            "quote": str(row.get("source_quote") or task_text),
        })
        item["source_fact_kind"] = item.get("source_fact_kind") or "inline_responsibility_row"
        trace.append({
            "row_id": row_id,
            "work_item_id": str(item.get("work_item_id") or ""),
            "units": sorted({actor["normalized_unit"] for actor in actors}),
            "source_locator": str(row.get("source_locator") or ""),
        })
        seen_row_ids.add(row_id)
    return trace


def _merge_source_obligation_actors(
    packet: dict[str, Any],
    case: dict[str, Any],
    space: KnowledgeSpace,
    *,
    allowed_file_ids: set[str],
) -> list[dict[str, Any]]:
    """把已治理源事实中的当前辖区责任单位绑定到已有 WorkItem。

    ``source_obligations`` 是输入侧的责任事实，不是隐藏答案。这里只消费
    当前辖区范围且带责任单位的行；市级平行行、无范围行和无法绑定到当前
    WorkItem 的行都只留审计痕迹，不创建角色或新的事项。具体单位的关系
    仍交给后续主办/协办裁决，避免把责任表名单直接投影成最终结果。
    """
    policy = load_runtime_config().get("source_fact_precedence") or {}
    if not policy.get("enabled"):
        return []
    accepted_scope = "current_territory_task"
    require_actors = bool(policy.get("require_responsibility_actors", True))
    routing_facts = dict(case.get("routing_facts") or {})
    document = dict(case.get("document") or {})
    sender_counterpart, _ = space.resolve_counterpart(
        str(document.get("sender") or ""),
        work_item_text=str(document.get("title") or ""),
    )
    primary_text = str((case.get("source_content") or {}).get("primary_text") or "")

    def compact(value: Any) -> str:
        return re.sub(r"\s+", "", str(value or ""))

    def source_allowed(row: dict[str, Any]) -> bool:
        source_file = str(
            row.get("source_file_id") or row.get("source") or "main"
        ).strip()
        if source_file in {"", "main"}:
            return True
        return source_file in allowed_file_ids

    def find_item(row: dict[str, Any]) -> dict[str, Any] | None:
        quote = compact(row.get("quote"))
        locator = str(row.get("locator") or "").strip()
        if not quote and not locator:
            return None
        for item in packet.get("work_items") or []:
            if not isinstance(item, dict):
                continue
            item_texts = [compact(item.get("obligation_text"))]
            item_texts.extend(
                compact(ref.get("quote"))
                for ref in item.get("evidence_refs") or []
                if isinstance(ref, dict)
            )
            if quote and any(
                quote in value or value in quote
                for value in item_texts
                if value
            ):
                return item
            if locator and any(
                locator in str(ref.get("locator") or "")
                for ref in item.get("evidence_refs") or []
                if isinstance(ref, dict)
            ):
                return item
        return None

    trace: list[dict[str, Any]] = []
    for row in routing_facts.get("source_obligations") or []:
        if not isinstance(row, dict):
            continue
        if row.get("coverage_required") is False:
            continue
        if str(row.get("applicability_scope") or "") != accepted_scope:
            # In particular, city_parallel_task is not a current district
            # assignment. It remains recall/review evidence only.
            continue
        raw_values = [
            *(row.get("responsibility_actors") or []),
            *(row.get("responsibility_departments") or []),
        ]
        if require_actors and not raw_values:
            continue
        if not source_allowed(row):
            continue
        quote = str(row.get("quote") or "").strip()
        if not quote:
            continue
        item = find_item(row)
        if item is None:
            trace.append({
                "obligation_id": str(row.get("obligation_id") or ""),
                "work_item_id": None,
                "status": "orphan_source_obligation_review",
                "locator": str(row.get("locator") or ""),
            })
            continue

        existing_by_unit = {
            str(actor.get("normalized_unit") or ""): actor
            for actor in item.get("actors") or []
            if isinstance(actor, dict) and str(actor.get("normalized_unit") or "")
        }
        projected_units: list[str] = []
        for raw_value in raw_values:
            surface = _clean_structured_actor_surface(raw_value)
            if not surface:
                continue
            counterpart_unit, counterpart_relation = space.resolve_counterpart(
                surface,
                work_item_text=quote,
            )
            normalized, knowledge_status = _structured_row_actor_unit(
                surface,
                work_item_text=quote,
                space=space,
                source_level_hint="",
            )
            normalized = str(normalized or "").strip()
            if not normalized:
                continue
            sender_projection = bool(
                sender_counterpart and normalized == sender_counterpart
            )
            upper_level_projection = bool(
                counterpart_relation
                and counterpart_unit
                and normalized == counterpart_unit
            )
            # A current district actor is a direct source assignment.  A city
            # actor projected through a governed counterpart relation is only
            # a district candidate: the organization relation cannot invent a
            # lead/co role.  The sender counterpart is the sole exception here
            # because this source row is already governed as the sender's
            # current district task; it still enters semantic adjudication and
            # is not auto-confirmed.
            relation = (
                "lead" if sender_projection else
                None if upper_level_projection else
                "co"
            )
            evidence_grade = "E2" if upper_level_projection and not sender_projection else "E1"
            source_relation = (
                relation
                if relation
                else "counterpart_candidate"
            )
            structured_ref = {
                "locator": str(row.get("locator") or row.get("obligation_id") or ""),
                "quote": quote,
            }
            hierarchy_projection = None
            if upper_level_projection:
                hierarchy_projection = {
                    "rule_id": "system.routing_identity_anchor",
                    "source_actor": surface,
                    "source_level": "upper_level",
                    "target_actor": normalized,
                    "target_level": "current_level",
                    "projection_relation": str(
                        (counterpart_relation or {}).get("relation_id") or ""
                    ),
                    "applicability": "requires_current_work_item_adjudication",
                    "role_effect": "candidate_only",
                }
            actor = existing_by_unit.get(normalized)
            if actor is None:
                actor = {
                    "text": surface,
                    "normalized_unit": normalized,
                    "relation_hint": relation,
                    "source_relation": source_relation,
                    "source_explicit": False,
                    "identity_only": False,
                    "structured_assignment_scope": accepted_scope,
                    "structured_source_fact": True,
                    "structured_source_knowledge_status": (
                        knowledge_status if knowledge_status else "approved"
                    ),
                    "structured_source_evidence_grade": evidence_grade,
                    "structured_source_parse_status": "complete",
                    "evidence_refs": [structured_ref],
                    "source_obligation_id": str(row.get("obligation_id") or ""),
                }
                if hierarchy_projection:
                    actor["hierarchy_projection"] = hierarchy_projection
                item.setdefault("actors", []).append(actor)
                existing_by_unit[normalized] = actor
            else:
                # A parser may have found the same unit from the long quote.
                # The structured current row is more specific and must enrich
                # that actor instead of being lost during canonical de-dup.
                actor.update({
                    "relation_hint": relation,
                    "source_relation": source_relation,
                    "source_explicit": False,
                    "identity_only": False,
                    "structured_assignment_scope": accepted_scope,
                    "structured_source_fact": True,
                    "structured_source_knowledge_status": (
                        knowledge_status if knowledge_status else "approved"
                    ),
                    "structured_source_evidence_grade": evidence_grade,
                    "structured_source_parse_status": "complete",
                    "source_obligation_id": str(row.get("obligation_id") or ""),
                })
                if hierarchy_projection:
                    actor["hierarchy_projection"] = hierarchy_projection
                refs = actor.setdefault("evidence_refs", [])
                if structured_ref not in refs:
                    refs.append(structured_ref)
            projected_units.append(normalized)
        if projected_units:
            item.setdefault("evidence_refs", []).append({
                "locator": str(row.get("locator") or row.get("obligation_id") or ""),
                "quote": quote,
            })
            trace.append({
                "obligation_id": str(row.get("obligation_id") or ""),
                "work_item_id": str(item.get("work_item_id") or ""),
                "units": sorted(set(projected_units)),
                "scope": accepted_scope,
                "status": "projected_current_source_actors",
            })
    return trace


def _merge_current_office_source_actors(
    packet: dict[str, Any],
    case: dict[str, Any],
    space: KnowledgeSpace,
    *,
    allowed_file_ids: set[str],
) -> list[dict[str, Any]]:
    """Project explicit current-office source roles into existing WorkItems.

    ``current_office_routing`` is a source-side fact emitted by the document
    compiler for an instruction that applies to the current receiving office.
    It is stronger than a topic owner or a city/district counterpart, but it
    is still not allowed to manufacture a role from a bare subject field.  A
    row is accepted only when its quote is visible in the current source,
    binds to one existing WorkItem, and the subject occurs next to an explicit
    role predicate (牵头/主办/负责/具体实施/会同/配合, etc.).  The result is
    marked ``E1_CURRENT_SOURCE`` for the data-plane proof helper; a co role is
    retained as evidence but still needs an independent action/deliverable to
    close.
    """
    routing_facts = dict(case.get("routing_facts") or {})
    primary_text = re.sub(
        r"\s+",
        "",
        str((case.get("source_content") or {}).get("primary_text") or ""),
    )
    if not primary_text:
        return []

    def compact(value: Any) -> str:
        return re.sub(r"\s+", "", str(value or ""))

    def split_subjects(value: Any) -> list[str]:
        result: list[str] = []
        values = value if isinstance(value, (list, tuple, set)) else [value]
        for raw in values:
            for part in re.split(r"[、，,；;及和与]", str(raw or "")):
                text = part.strip()
                if text and text not in result:
                    result.append(text)
        return result

    def canonical_subject(surface: str, quote: str) -> str:
        counterpart, _ = space.resolve_counterpart(
            surface,
            work_item_text=quote,
        )
        normalized = counterpart or space.canonical_unit(surface)
        if normalized:
            return str(normalized).strip()
        # A few source compilers use the long district label while the
        # ontology stores its approved short form.  Resolve only through the
        # existing alias table; do not synthesize an organization name.
        for alias, target in sorted(
            space.unit_aliases.items(),
            key=lambda row: (-len(str(row[0])), str(row[0])),
        ):
            if compact(alias) == compact(surface):
                return str(target).strip()
        return surface.strip()

    def subject_variants(surface: str, quote: str) -> list[str]:
        """Return exact, governed lexical variants for source membership."""
        unit = canonical_subject(surface, quote)
        values = [compact(surface), compact(unit)]
        if unit.endswith("局") and len(unit) > 2:
            values.append(compact(unit[:-1] + "部门"))
        if unit.startswith("区") and len(unit) > 2:
            values.append(compact(unit[1:]))
        return list(dict.fromkeys(value for value in values if value))

    def role_for(surface: str, quote: str) -> str | None:
        """Find an explicit role predicate in a small local source window."""
        normalized_quote = compact(quote)
        normalized_surface = compact(surface)
        if not normalized_surface:
            return None
        forms = [normalized_surface]
        target = canonical_subject(surface, quote)
        if target:
            forms.extend([
                compact(target),
                compact(target).replace("局", "部门"),
                f"区级{compact(target)}部门"
                if compact(target).endswith("局")
                else "",
            ])
        # The public source uses both “社会工作部” and its approved short
        # label “社工部”; this is only an alias candidate, never a new unit.
        if "社会工作部" in normalized_surface:
            forms.append(normalized_surface.replace("社会工作部", "社工部"))
        forms = list(dict.fromkeys(value for value in forms if value))
        lead_terms = (
            "具体组织实施",
            "组织实施",
            "具体实施",
            "牵头",
            "主办",
            "负责",
            "承办",
            "承担",
            "统筹",
        )
        co_terms = ("配合", "协同", "协助")
        for form in sorted(forms, key=len, reverse=True):
            start = 0
            while True:
                index = normalized_quote.find(form, start)
                if index < 0:
                    break
                end = index + len(form)
                after = normalized_quote[end:end + 36]
                before = normalized_quote[max(0, index - 16):index]
                # In “A会同B……” the actor after the connector is a
                # co-participant, even when the following phrase contains a
                # lead-looking verb such as “具体实施”.  Check this boundary
                # before evaluating predicates after the actor.
                if any(term in before[-8:] for term in ("会同", "协同", "配合", "协助")):
                    return "co"
                # “A会同B” is a role-bearing source clause: A is the
                # coordinating lead while B must be independently evidenced.
                if any(term in after[:24] for term in co_terms):
                    return "co"
                if any(term in after[:20] for term in lead_terms) or after.startswith("会同"):
                    return "lead"
                # “由A……负责/具体实施” and “请A配合” put the role marker
                # after a short connector; keep the window bounded to avoid
                # borrowing a predicate from a neighbouring actor.
                if any(term in after[:32] for term in lead_terms) and (
                    "由" in before[-4:] or "请" in before[-4:]
                ):
                    return "lead"
                if any(term in after[:32] for term in co_terms) and (
                    "由" in before[-4:] or "请" in before[-4:]
                ):
                    return "co"
                start = end
        return None

    def row_item_for_quote(quote: str, row: Mapping[str, Any]) -> dict[str, Any] | None:
        locator = str(row.get("locator") or "").strip()
        if not quote and not locator:
            return None
        for item in packet.get("work_items") or []:
            if not isinstance(item, dict):
                continue
            values = [compact(item.get("obligation_text"))]
            values.extend(
                compact(ref.get("quote"))
                for ref in item.get("evidence_refs") or []
                if isinstance(ref, dict)
            )
            if quote and any(
                quote in value or value in quote
                for value in values
                if value
            ):
                return item
            if locator and any(
                locator in str(ref.get("locator") or "")
                for ref in item.get("evidence_refs") or []
                if isinstance(ref, dict)
            ):
                return item
        return None

    def source_fragments(quote: str, row: Mapping[str, Any]) -> list[tuple[str, dict[str, Any]]]:
        """Bind a broad source obligation to clause-local WorkItems.

        The source compiler may group several explicit assignments under one
        paragraph while extraction creates one WorkItem per independently
        routable clause.  Splitting only at source punctuation lets us bind
        the visible clause to an existing WorkItem without materializing a
        new obligation or borrowing a role across a semicolon.
        """
        direct = row_item_for_quote(quote, row)
        if direct is not None:
            return [(quote, direct)]
        fragments: list[tuple[str, dict[str, Any]]] = []
        for fragment in re.split(r"(?<=[。；;])", quote):
            fragment = fragment.strip("，。；; ")
            if len(fragment) < 8:
                continue
            item = row_item_for_quote(fragment, row)
            if item is not None:
                key = str(item.get("work_item_id") or "")
                if not any(str(existing.get("work_item_id") or "") == key for _, existing in fragments):
                    fragments.append((fragment, item))
        return fragments

    trace: list[dict[str, Any]] = []
    for row in routing_facts.get("source_obligations") or []:
        if not isinstance(row, dict):
            continue
        if str(row.get("applicability_scope") or "") != "current_office_routing":
            continue
        source_file = str(
            row.get("source_file_id") or row.get("source") or "main"
        ).strip()
        if source_file not in {"", "main"} and source_file not in allowed_file_ids:
            continue
        quote = str(row.get("quote") or "").strip()
        quote_key = compact(quote)
        if not quote or len(quote_key) < 8 or quote_key not in primary_text:
            continue
        bound_fragments = source_fragments(quote_key, row)
        if not bound_fragments:
            trace.append({
                "obligation_id": str(row.get("obligation_id") or ""),
                "work_item_id": None,
                "status": "orphan_current_office_role_review",
                "locator": str(row.get("locator") or ""),
            })
            continue
        for fragment, item in bound_fragments:
            fragment_subjects = split_subjects(row.get("subject"))
            fragment_subjects.extend(split_subjects(row.get("responsibility_actors")))
            # A broad compiler row can omit the coordinated counterpart from
            # ``subject``.  Recover only explicit unit surfaces in this same
            # visible clause; the role predicate still has to be local.
            fragment_subjects.extend(
                str(actor.get("text") or "")
                for actor in _explicit_actors_from_quote(
                    fragment,
                    space,
                    locator=str(row.get("locator") or row.get("obligation_id") or ""),
                )
                if isinstance(actor, Mapping)
                and str(actor.get("text") or "").strip()
                and (
                    # A collective/departmental surface is admissible only
                    # when it is the explicit counterpart immediately after
                    # ``会同``.  Phrases such as ``有关部门`` or
                    # ``财政部门`` elsewhere in the sentence are recipients
                    # or scope descriptions, not route assignments.
                    not re.search(r"(?:部门|单位)$", str(actor.get("text") or "").strip())
                    or compact(fragment)[
                        max(0, compact(fragment).find(compact(str(actor.get("text") or ""))) - 8):
                        compact(fragment).find(compact(str(actor.get("text") or "")))
                    ].endswith("会同")
                )
            )
            subjects = list(dict.fromkeys(fragment_subjects))
            projected: list[dict[str, str]] = []
            existing_by_unit = {
                str(actor.get("normalized_unit") or ""): actor
                for actor in item.get("actors") or []
                if isinstance(actor, dict) and str(actor.get("normalized_unit") or "")
            }
            fragment_key = compact(fragment)
            seen_units: set[str] = set()
            for surface in subjects:
                variants = subject_variants(surface, fragment)
                if not any(variant in fragment_key for variant in variants):
                    continue
                role = role_for(surface, fragment)
                if role is None:
                    continue
                unit = canonical_subject(surface, fragment)
                if not unit:
                    continue
                # The local source compiler may expose multiple surface forms
                # (for example 市财政局/区财政局) that intentionally collapse
                # to one approved ontology label.  Keep the first explicit
                # surface in the row order; otherwise a later alias could
                # overwrite a co relation with a lead (or vice versa).
                if unit in seen_units:
                    continue
                seen_units.add(unit)
                ref = {
                    "locator": str(row.get("locator") or row.get("obligation_id") or ""),
                    "quote": fragment,
                    "evidence_kind": "current_office_routing",
                }
                actor = existing_by_unit.get(unit)
                if actor is None:
                    actor = {
                        "text": surface,
                        "normalized_unit": unit,
                        "relation_hint": role,
                        "source_relation": "current_office_routing",
                        "source_explicit": True,
                        "identity_only": False,
                        "structured_assignment_scope": "current_office_routing",
                        "structured_source_fact": True,
                        "structured_source_knowledge_status": "approved",
                        "structured_source_evidence_grade": "E1_CURRENT_SOURCE",
                        "structured_source_parse_status": "complete",
                        "source_side_types": (
                            ["explicit_current_task_lead_relation"]
                            if role == "lead" else ["explicit_current_task_co_relation"]
                        ),
                        "evidence_refs": [ref],
                    }
                    item.setdefault("actors", []).append(actor)
                    existing_by_unit[unit] = actor
                else:
                    actor.update({
                        "relation_hint": role,
                        "source_relation": "current_office_routing",
                        "source_explicit": True,
                        "identity_only": False,
                        "structured_assignment_scope": "current_office_routing",
                        "structured_source_fact": True,
                        "structured_source_knowledge_status": "approved",
                        "structured_source_evidence_grade": "E1_CURRENT_SOURCE",
                        "structured_source_parse_status": "complete",
                    })
                    marker = (
                        "explicit_current_task_lead_relation"
                        if role == "lead" else "explicit_current_task_co_relation"
                    )
                    actor["source_side_types"] = list(dict.fromkeys([
                        *(actor.get("source_side_types") or []), marker,
                    ]))
                    refs = actor.setdefault("evidence_refs", [])
                    if ref not in refs:
                        refs.append(ref)
                projected.append({"unit": unit, "role": role})
            if projected:
                item.setdefault("evidence_refs", []).append({
                    "locator": str(row.get("locator") or row.get("obligation_id") or ""),
                    "quote": fragment,
                    "evidence_kind": "current_office_routing",
                })
                trace.append({
                    "obligation_id": str(row.get("obligation_id") or ""),
                    "work_item_id": str(item.get("work_item_id") or ""),
                    "roles": projected,
                    "scope": "current_office_routing",
                    "status": "projected_explicit_current_office_roles",
                })
    return trace


def _merge_explicit_collective_source_actors(
    packet: dict[str, Any],
    case: dict[str, Any],
    space: KnowledgeSpace,
) -> list[dict[str, Any]]:
    """Project explicitly named collective executors from the visible source.

    A document often assigns a next-level executor with a collective phrase
    (for example ``各街道办事处：负责落实……``).  The model extractor tends to
    label that phrase as a generic lead actor, which then fails the collective
    lead guard and disappears from the co branch.  This compiler restores only
    a source-visible, clause-local actor.  The collective catalogue and its
    activation policy come from ontology data; no district unit list or Gold
    label is embedded here.  The normal candidate/eligibility/adjudication
    gates still decide whether the actor is emitted.
    """
    primary_text = str((case.get("source_content") or {}).get("primary_text") or "")
    if not primary_text:
        return []

    def compact(value: Any) -> str:
        return re.sub(r"\s+", "", str(value or ""))

    source_text = compact(primary_text)
    if not source_text:
        return []

    # Build the surface index solely from the published collective catalogue.
    # ``collective_executor`` is the strongest bounded next-level role; the
    # generic ``candidate_only`` profiles are accepted only with an explicit
    # co predicate in the same clause.
    surfaces: list[tuple[str, str, str, str]] = []
    for profile in space.collective_subject_catalog or []:
        target = compact(profile.get("candidate_unit"))
        status = str(profile.get("actor_status") or "").strip()
        if not target or status not in {"collective_executor", "candidate_only"}:
            continue
        role_dimension = str(profile.get("role_dimension") or "").strip()
        values = [
            str(value).strip()
            for value in [
                profile.get("candidate_unit"),
                *(profile.get("surface_forms") or []),
                *(profile.get("actor_component_forms") or []),
            ]
            if str(value or "").strip()
        ]
        for surface in dict.fromkeys(values):
            normalized = compact(surface)
            if len(normalized) < 3:
                continue
            surfaces.append((normalized, target, status, role_dimension))
    # Prefer the longest surface so ``各街道办事处`` wins over ``街道办事处``.
    surfaces.sort(key=lambda row: (-len(row[0]), row[0], row[1]))

    lead_markers = (
        "牵头", "主办", "负责", "组织实施", "具体实施", "承担", "落实",
        "开展", "排查", "巡查", "检查", "整改", "核查", "报送", "反馈",
        "填报", "汇总", "复核", "销号", "闭环",
    )
    strong_co_markers = ("会同", "配合", "协同", "协助", "按职责分工")
    def clause_bounds(index: int, length: int) -> tuple[int, int]:
        left_candidates = [
            source_text.rfind(mark, 0, index)
            for mark in ("。", "！", "？", "；", ";", "\n")
        ]
        left = max(left_candidates, default=-1) + 1
        right_candidates = [
            source_text.find(mark, index + length)
            for mark in ("。", "！", "？", "；", ";", "\n")
        ]
        right = min((value for value in right_candidates if value >= 0), default=len(source_text))
        return left, right

    def bind_item(quote: str) -> dict[str, Any] | None:
        if len(quote) < 8:
            return None
        matches: list[tuple[int, str, dict[str, Any]]] = []
        for item in packet.get("work_items") or []:
            if not isinstance(item, dict) or not str(item.get("work_item_id") or "").strip():
                continue
            values = [compact(item.get("obligation_text"))]
            values.extend(
                compact(ref.get("quote"))
                for ref in item.get("evidence_refs") or []
                if isinstance(ref, dict)
            )
            score = max(
                (1000 if quote in value else 800 if value and value in quote else 0)
                for value in values
                if value
            )
            if score:
                matches.append((score, str(item.get("work_item_id")), item))
        if not matches:
            return None
        top_score = max(row[0] for row in matches)
        top = [row for row in matches if row[0] == top_score]
        if len(top) != 1:
            return None
        return top[0][2]

    trace: list[dict[str, Any]] = []
    seen: set[tuple[str, str]] = set()
    for surface, target, status, role_dimension in surfaces:
        start = 0
        while True:
            index = source_text.find(surface, start)
            if index < 0:
                break
            start = index + len(surface)
            left, right = clause_bounds(index, len(surface))
            clause = source_text[left:right]
            after = source_text[index + len(surface):right]
            before = source_text[left:index]
            # A role predicate must be local to the same source clause.  A
            # generic collective profile additionally needs a strong
            # coordination predicate; a next-level executor can use an
            # explicit current action such as “负责落实/排查/报送”.
            has_action = any(marker in after[:180] for marker in lead_markers)
            has_strong_co = any(marker in clause for marker in strong_co_markers)
            if not has_action and not has_strong_co:
                continue
            if status == "candidate_only" and not has_strong_co:
                continue
            unit = space.canonical_unit(target) or target
            if not unit:
                continue
            item = bind_item(clause)
            if item is None and status == "collective_executor":
                # The semantic extractor may not have created a WorkItem for
                # a source-only collective clause (for example a numbered
                # duty in an attachment).  Materialize exactly that visible
                # clause as a bounded fact item; do not copy the whole source
                # document or invent an obligation outside the quote.
                digest = hashlib.sha256(
                    f"{case.get('case_id', '')}|{left}|{right}|{unit}".encode("utf-8")
                ).hexdigest()[:16]
                item = {
                    "work_item_id": f"source-collective-{digest}",
                    "obligation_text": clause,
                    "intent": [],
                    "actions": [],
                    "objects": [],
                    "deliverables": [],
                    "requested_change": [],
                    "purpose": None,
                    "modality": None,
                    "process_stage": [],
                    "actors": [],
                    "jurisdiction": [],
                    "constraints": {
                        "procedure": [],
                        "joint_requirements": [],
                        "funding_investment": [],
                        "other": [],
                    },
                    "deadline": [],
                    "applicability_status": "当前有效",
                    "source_fact_kind": "explicit_collective_current_clause",
                    "evidence_refs": [],
                }
                packet.setdefault("work_items", []).append(item)
            if item is None:
                continue
            work_item_id = str(item.get("work_item_id") or "").strip()
            if not work_item_id or (work_item_id, unit) in seen:
                continue
            seen.add((work_item_id, unit))
            ref = {
                "locator": f"source-collective:{left}-{right}",
                "quote": clause,
                "evidence_kind": "explicit_collective_current_clause",
            }
            actor = next(
                (
                    row for row in item.get("actors") or []
                    if isinstance(row, dict)
                    and (space.canonical_unit(str(row.get("normalized_unit") or ""))
                         or str(row.get("normalized_unit") or "")) == unit
                ),
                None,
            )
            if actor is None:
                actor = {
                    "text": surface,
                    "normalized_unit": unit,
                    "relation_hint": "co",
                    "source_relation": "explicit_collective_current_clause",
                    "source_explicit": True,
                    "identity_only": False,
                    "structured_assignment_scope": (
                        "current_territory_task"
                        if status == "collective_executor"
                        else "current_source_candidate"
                    ),
                    "structured_source_fact": True,
                    "structured_source_fact_kind": "explicit_collective_current_clause",
                    "structured_source_knowledge_status": "approved",
                    "structured_source_evidence_grade": "E1",
                    "structured_source_parse_status": "complete",
                    "source_side_candidate": False,
                    "evidence_refs": [ref],
                }
                item.setdefault("actors", []).append(actor)
            else:
                actor.update({
                    "relation_hint": "co",
                    "source_relation": "explicit_collective_current_clause",
                    "source_explicit": True,
                    "identity_only": False,
                    "structured_assignment_scope": (
                        "current_territory_task"
                        if status == "collective_executor"
                        else "current_source_candidate"
                    ),
                    "structured_source_fact": True,
                    "structured_source_fact_kind": "explicit_collective_current_clause",
                    "structured_source_knowledge_status": "approved",
                    "structured_source_evidence_grade": "E1",
                    "structured_source_parse_status": "complete",
                })
                refs = actor.setdefault("evidence_refs", [])
                if ref not in refs:
                    refs.append(ref)
            event_digest = hashlib.sha256(
                f"{case.get('case_id', '')}|{work_item_id}|{unit}|{ref['locator']}".encode("utf-8")
            ).hexdigest()[:20]
            source_event = {
                "event_id": f"SRC-COL-{event_digest}",
                "case_id": str(case.get("case_id") or ""),
                "work_item_id": work_item_id,
                "unit": unit,
                "role": "co",
                "source_type": "current_document",
                "source_ref": f"source-collective:{case.get('case_id', '')}:{event_digest}",
                "quote": clause,
                "locator": ref["locator"],
                "action": after[:120],
                "assignment_basis": "explicit_current_collective_role",
                "assignment_scope": "current_document",
                "status": "active",
            }
            existing_events = [
                row for row in case.get("assignment_events") or []
                if isinstance(row, dict)
            ]
            if not any(
                str(row.get("event_id") or "") == source_event["event_id"]
                for row in existing_events
            ):
                existing_events.append(source_event)
                case["assignment_events"] = existing_events
            trace.append({
                "work_item_id": work_item_id,
                "unit": unit,
                "surface": surface,
                "scope": actor.get("structured_assignment_scope"),
                "role": "co",
                "status": "projected_explicit_collective_current_actor",
                "role_dimension": role_dimension,
                "locator": ref["locator"],
                "event_id": source_event["event_id"],
            })
    return trace


def _merge_source_side_candidate_evidence(
    packet: dict[str, Any],
    case: dict[str, Any],
    space: KnowledgeSpace,
) -> dict[str, Any]:
    """把源侧候选证据编译进已有 WorkItem，但不替代角色裁决。

    ``source_side_enrichment`` 是 EventRouting 的源文编译结果，包含事件、
    原文责任段和候选主体。它不是 Gold，但其中也有由知识规则推导的弱
    候选，因此只能在两个条件同时满足时进入当前 WorkItem：

    1. 证据 quote 能回指本案可见的 ``primary_text`` 或源义务；
    2. 事件/动作能唯一绑定一个已有 WorkItem。

    绑定后的 actor 仍标记为 ``source_side_candidate``。原文同句出现
    ``责任单位`` 等明确责任标记、候选主体也在该句中出现时升级为 E1；
    带有显式执行关系的市区对口源文候选可以保留为 E2。两者都只供候选
    召回和模型裁决使用，绝不直接生成最终角色。
    """
    routing_facts = dict(case.get("routing_facts") or {})
    enrichment = dict(routing_facts.get("source_side_enrichment") or {})
    result: dict[str, Any] = {
        "schema_version": "source-side-candidate-projection/1.0",
        "status": "not_available",
        "candidate_count": 0,
        "visible_candidate_count": 0,
        "bound_candidate_count": 0,
        "unbound_candidate_count": 0,
        "projected_actor_count": 0,
        "e1_candidate_count": 0,
        "e2_candidate_count": 0,
        "materialized_work_item_count": 0,
        "materialized_work_item_ids": [],
        "rows": [],
        "decision_boundary": (
            "只消费可回指当前源文且唯一绑定 WorkItem 的源侧候选；候选不等于最终角色"
        ),
    }
    if str(enrichment.get("status") or "") != "available_source_side":
        return result
    boundary = dict(case.get("input_boundary") or {})
    if boundary.get("leakage_detected") or boundary.get("answer_side_content_included"):
        result.update({
            "status": "blocked_input_boundary",
            "decision_boundary": "输入边界标记为答案侧或泄漏时，禁止消费源侧候选",
        })
        return result

    def compact(value: Any) -> str:
        return re.sub(r"\s+", "", str(value or ""))

    primary_text = compact((case.get("source_content") or {}).get("primary_text"))
    visible_text_parts = [primary_text]
    document = case.get("document") or {}
    visible_text_parts.extend(
        compact(document.get(key)) for key in ("title", "sender")
    )
    for row in routing_facts.get("source_obligations") or []:
        if isinstance(row, dict):
            visible_text_parts.append(compact(row.get("quote")))
    for row in routing_facts.get("inline_responsibility_rows") or []:
        if isinstance(row, dict):
            visible_text_parts.extend((
                compact(row.get("source_quote")),
                compact(row.get("task_content")),
            ))
    # Route-bearing sections are source-controlled excerpts from allowed
    # supporting material.  They carry the responsibility clause and its
    # locator, so they are visible evidence—not a hidden answer file.  Gold,
    # form/history files and any disallowed content never enter this list.
    for row in routing_facts.get("route_bearing_sections") or []:
        if isinstance(row, dict):
            visible_text_parts.extend((
                compact(row.get("source_quote")),
                compact(row.get("task_content")),
            ))
    visible_text = "".join(value for value in visible_text_parts if value)

    def visible_quote(value: Any) -> bool:
        quote = compact(value)
        return len(quote) >= 8 and quote in visible_text

    events = {
        str(row.get("event_id") or ""): row
        for row in enrichment.get("events") or []
        if isinstance(row, dict) and str(row.get("event_id") or "")
    }
    current_events = {
        event_id: row
        for event_id, row in events.items()
        if str(row.get("applicability_status") or "")
        == "requires_current_office_routing"
    }
    work_items = [
        item for item in packet.get("work_items") or []
        if isinstance(item, dict) and str(item.get("work_item_id") or "")
    ]
    if not work_items:
        result["status"] = "no_work_items"
        return result

    def item_text(item: dict[str, Any]) -> str:
        return compact(" ".join([
            str(item.get("obligation_text") or ""),
            *(
                str(ref.get("quote") or "")
                for ref in item.get("evidence_refs") or []
                if isinstance(ref, dict)
            ),
        ]))

    def bind_score(
        item: dict[str, Any],
        quotes: list[str],
        locators: list[str],
        actions: list[str],
        objects: list[str],
    ) -> int:
        text = item_text(item)
        if not text:
            return 0
        score = 0
        for quote in quotes:
            normalized = compact(quote)
            if not normalized:
                continue
            if normalized in text:
                score = max(score, 1000)
            elif len(text) >= 24 and text in normalized:
                score = max(score, 850)
            else:
                prefix = normalized[:80]
                if len(prefix) >= 48 and prefix in text:
                    score = max(score, 700)
        item_locators = {
            str(ref.get("locator") or "")
            for ref in item.get("evidence_refs") or []
            if isinstance(ref, dict) and str(ref.get("locator") or "")
        }
        if item_locators.intersection(locators):
            score = max(score, 900)
        for term in [*actions, *objects]:
            normalized = compact(term)
            if len(normalized) >= 2 and normalized in text:
                score += 15
        return score

    known_units = {
        str(node).removeprefix("org:")
        for node in space.responsibility_to_org.values()
        if str(node).startswith("org:")
    }
    known_units.update(
        str(row.get("单位简称") or "")
        for row in (space.organizations or {}).get("records") or []
        if isinstance(row, dict) and str(row.get("单位简称") or "")
    )
    explicit_e1_types = {
        "obligation_responsibility_unit_list",
        "obligation_coordinated_actor_instruction",
        "inline_trailing_responsibility",
        "formal_responsibility_or_partition_table",
        "embedded_responsibility_numbered_duty",
        "explicit_city_district_function_duty_list",
        "explicit_district_transfer_function_list",
        "explicit_district_function_collaboration_list",
        "explicit_unit_action_clause",
        "route_bearing_section",
    }
    # A long source segment can yield several model WorkItems with the same
    # broad evidence locator. An explicit, source-visible actor/action clause
    # is allowed to materialize one *fact WorkItem* when binding would otherwise
    # be ambiguous. This is deliberately narrower than generic fallback:
    # knowledge joins, topic owners and issuer identity can never create one.
    materializable_source_types = frozenset({"explicit_unit_action_clause"})
    materialized_by_key: dict[str, dict[str, Any]] = {}

    def materialize_source_event_item(
        *,
        role: str,
        candidate: dict[str, Any],
        source_types: set[str],
        source_tiers: set[str],
        source_surfaces: list[str],
        visible_quotes: list[str],
        current_event_ids: list[str],
        event_rows: list[dict[str, Any]],
    ) -> dict[str, Any] | None:
        """Create a bounded WorkItem from an explicit source action clause.

        This function only copies current source text and event metadata.  It
        never assigns a role; the caller still appends a candidate actor and
        the normal ledger/adjudication/proof gates remain authoritative.
        """
        if role != "co":
            return None
        if not source_types.intersection(materializable_source_types):
            return None
        if not source_tiers.intersection({"E1", "E1_CURRENT_SOURCE"}):
            return None
        if not current_event_ids or not visible_quotes:
            return None
        # Prefer the candidate's own action quote.  Broad event excerpts are
        # not sufficient to materialize a new item because they can cover
        # multiple unrelated obligations.
        source_quote = str(candidate.get("source_quote") or "").strip()
        if not source_quote:
            source_quote = next(
                (
                    str(value).strip()
                    for value in candidate.get("evidence_quotes") or []
                    if str(value or "").strip()
                    and any(
                        compact(surface) in compact(str(value))
                        for surface in source_surfaces
                        if len(compact(surface)) >= 2
                    )
                ),
                "",
            )
        if not source_quote or source_quote not in visible_quotes:
            return None
        if not any(
            compact(surface) in compact(source_quote)
            for surface in source_surfaces
            if len(compact(surface)) >= 2
        ):
            return None
        event_key = "|".join([*sorted(current_event_ids), compact(source_quote)])
        key = hashlib.sha256(event_key.encode("utf-8")).hexdigest()[:16]
        if key in materialized_by_key:
            return materialized_by_key[key]

        event_actions = [
            str(value).strip()
            for event in event_rows
            for value in event.get("actions") or []
            if str(value or "").strip()
        ]
        candidate_actions = [
            str(value).strip()
            for value in candidate.get("actions") or []
            if str(value or "").strip()
        ]
        actions = list(dict.fromkeys([*candidate_actions, *event_actions]))
        event_objects = [
            str(event.get("object") or "").strip()
            for event in event_rows
            if str(event.get("object") or "").strip()
        ]
        object_text = event_objects[0] if event_objects else ""
        locator = next(
            (
                str(event.get("source_locator") or "").strip()
                for event in event_rows
                if str(event.get("source_locator") or "").strip()
            ),
            str(candidate.get("source_locator") or "").strip(),
        )
        item = {
            "work_item_id": f"source-event-{key}",
            "obligation_text": source_quote,
            "intent": [],
            "actions": [{"text": value, "concept_id": None} for value in actions],
            "objects": ([{"text": object_text, "type": "其他", "concept_id": None}]
                        if object_text else []),
            "deliverables": [],
            "requested_change": [],
            "purpose": None,
            "modality": None,
            "process_stage": [],
            "actors": [],
            "jurisdiction": [],
            "constraints": {"procedure": [], "joint_requirements": [], "funding_investment": [], "other": []},
            "deadline": [],
            "applicability_status": "当前有效",
            "source_fact_kind": "source_side_event",
            "source_side_event_ids": list(current_event_ids),
            "source_obligation_ids": [
                str(value).strip()
                for event in event_rows
                for value in event.get("source_obligation_ids") or []
                if str(value or "").strip()
            ],
            "evidence_refs": [{
                "locator": locator or f"source-side-event:{key}",
                "quote": source_quote,
                "source_ref": str(candidate.get("source_ref") or "").strip(),
            }],
        }
        packet.setdefault("work_items", []).append(item)
        work_items.append(item)
        materialized_by_key[key] = item
        result["materialized_work_item_count"] += 1
        result["materialized_work_item_ids"].append(item["work_item_id"])
        return item
    rows_by_role = (
        ("lead", enrichment.get("lead_candidate_evidence") or []),
        ("co", enrichment.get("co_candidate_evidence") or []),
    )
    result["status"] = "available_source_side"
    for role, candidate_rows in rows_by_role:
        for index, candidate in enumerate(candidate_rows):
            if not isinstance(candidate, dict):
                continue
            result["candidate_count"] += 1
            raw_status = str(candidate.get("candidate_status") or "").lower()
            if "background" in raw_status or "excluded" in raw_status:
                continue
            unit_surface = str(candidate.get("candidate_unit") or "").strip()
            source_surfaces = [
                str(value).strip()
                for value in [
                    candidate.get("source_actor"),
                    *(candidate.get("source_actors") or []),
                    unit_surface,
                ]
                if str(value or "").strip()
            ]
            normalized_unit = space.canonical_unit(unit_surface)
            if not normalized_unit:
                for surface in source_surfaces:
                    normalized_unit = space.canonical_unit(surface)
                    if normalized_unit:
                        break
            if not normalized_unit or normalized_unit not in known_units:
                continue
            event_ids = [
                str(value).strip()
                for value in candidate.get("event_ids") or []
                if str(value).strip()
            ]
            current_event_ids = [value for value in event_ids if value in current_events]
            if not current_event_ids and role == "lead" and candidate.get("current_document_issuer"):
                current_event_ids = event_ids[:1]
            if not current_event_ids:
                continue
            event_rows = [events[value] for value in current_event_ids if value in events]
            quote_values: list[str] = []
            for value in [
                candidate.get("source_quote"),
                *(candidate.get("evidence_quotes") or []),
                *(candidate.get("task_samples") or []),
                *(
                    row.get("source_quote")
                    for row in event_rows
                    if isinstance(row, dict)
                ),
            ]:
                quote = str(value or "").strip()
                if quote and quote not in quote_values:
                    quote_values.append(quote)
            visible_quotes = [quote for quote in quote_values if visible_quote(quote)]
            if not visible_quotes:
                result["unbound_candidate_count"] += 1
                continue
            result["visible_candidate_count"] += 1
            actor_visible = any(
                compact(surface) in compact(quote)
                for surface in source_surfaces
                for quote in visible_quotes
                if len(compact(surface)) >= 2
            )
            if not actor_visible:
                # A normalized unit without a visible surface is a knowledge
                # candidate, not a source actor; retain no WorkItem binding.
                result["unbound_candidate_count"] += 1
                continue
            source_types = {
                str(value).strip()
                for value in (
                    candidate.get("source_types")
                    or [candidate.get("source_type")]
                )
                if str(value or "").strip()
            }
            source_tiers = {
                str(value).strip()
                for value in (
                    candidate.get("source_tiers")
                    or [candidate.get("source_tier")]
                )
                if str(value or "").strip()
            }
            explicit_marker = any(
                re.search(r"(?:责任单位|责任部门|牵头单位|协办单位|配合单位)", quote)
                for quote in visible_quotes
            )
            coordinated_marker = any(
                any(cue in quote for cue in ("会同", "配合", "协办", "协同"))
                for quote in visible_quotes
            )
            # Older source packages omitted ``source_tiers`` on rows that were
            # nevertheless compiled from an explicit responsibility clause.
            # Recover the tier only from the visible marker + governed source
            # type; never promote a knowledge-only candidate this way.
            if (
                not source_tiers
                and explicit_marker
                and source_types.intersection(explicit_e1_types)
            ):
                source_tiers = {"E1"}
            direct_e1 = bool(
                role == "co"
                and raw_status not in {"review_only", "review"}
                and (explicit_marker or coordinated_marker)
                and actor_visible
                and source_tiers.intersection({"E1", "E1_CURRENT_SOURCE"})
                and source_types.intersection(explicit_e1_types)
            )
            direct_source_lead = bool(
                role == "lead"
                and raw_status not in {"review_only", "review"}
                and actor_visible
                and source_tiers.intersection({"E1", "E1_CURRENT_SOURCE"})
                and "explicit_current_task_lead_relation" in source_types
            )
            actions = [
                str(value).strip()
                for value in candidate.get("actions") or []
                if str(value).strip()
            ]
            objects = [
                str(row.get("object") or "").strip()
                for row in event_rows
                if isinstance(row, dict) and str(row.get("object") or "").strip()
            ]
            locators = [
                str(ref.get("source_locator") or ref.get("locator") or "").strip()
                for ref in candidate.get("evidence_refs") or []
                if isinstance(ref, dict)
                and str(ref.get("source_locator") or ref.get("locator") or "").strip()
            ]
            for row in event_rows:
                locator = str(row.get("source_locator") or "").strip()
                if locator:
                    locators.append(locator)
                actions.extend(
                    str(value).strip()
                    for value in row.get("actions") or []
                    if str(value).strip()
                )
            actions = list(dict.fromkeys(actions))
            objects = list(dict.fromkeys(objects))
            locators = list(dict.fromkeys(locators))
            scored = [
                (
                    bind_score(item, visible_quotes, locators, actions, objects),
                    str(item.get("work_item_id") or ""),
                    item,
                )
                for item in work_items
            ]
            scored.sort(key=lambda row: (-row[0], row[1]))
            best_score = scored[0][0] if scored else 0
            tied = [row for row in scored if row[0] == best_score and best_score > 0]
            singleton_fallback = bool(
                len(work_items) == 1
                and visible_quotes
                and current_event_ids
            )
            # A source event with one and only one extracted WorkItem has a
            # deterministic binding even when the model paraphrased the
            # obligation and dropped the exact quote.  Never use this
            # fallback for multi-item packets: a broad source event must not
            # be copied into every item.
            if best_score < 15 and singleton_fallback:
                best_score = 1
                tied = [(1, str(work_items[0].get("work_item_id") or ""), work_items[0])]
            if (best_score < 15 and not singleton_fallback) or len(tied) != 1:
                materialized = materialize_source_event_item(
                    role=role,
                    candidate=candidate,
                    source_types=source_types,
                    source_tiers=source_tiers,
                    source_surfaces=source_surfaces,
                    visible_quotes=visible_quotes,
                    current_event_ids=current_event_ids,
                    event_rows=event_rows,
                )
                if materialized is not None:
                    item = materialized
                    best_score = max(best_score, 1000)
                    tied = [(best_score, str(item.get("work_item_id") or ""), item)]
                else:
                    result["unbound_candidate_count"] += 1
                    result["rows"].append({
                        "role": role,
                        "unit": normalized_unit,
                        "status": "ambiguous_work_item_binding",
                        "score": best_score,
                        "candidate_index": index,
                        "event_ids": current_event_ids,
                        "singleton_fallback": singleton_fallback,
                    })
                    continue
            else:
                item = tied[0][2]
            grade = "E1" if (direct_e1 or direct_source_lead) else "E2"
            candidate_current_statuses = {
                str(value).strip()
                for value in [
                    *(candidate.get("current_contribution_statuses") or []),
                    *(candidate.get("consultation_contribution_statuses") or []),
                ]
                if str(value).strip()
            }
            source_projection_config = (
                space.runtime_config.get("source_side_candidate_projection") or {}
            )
            verified_current_statuses = {
                str(value).strip()
                for value in source_projection_config.get(
                    "verified_current_contribution_statuses"
                ) or []
                if str(value).strip()
            }
            verified_current_source_types = {
                str(value).strip()
                for value in source_projection_config.get(
                    "verified_current_source_types"
                ) or []
                if str(value).strip()
            }
            # A source-side candidate remains a candidate for role selection.
            # ``verified`` here means only that the current source has a
            # governed contribution status and a visible, current event; it
            # does not mean the unit has already been adjudicated as co.
            source_current_status_verified = bool(
                role == "co"
                and raw_status not in {"review_only", "review"}
                and current_event_ids
                and (
                    source_tiers.intersection({"E1", "E2", "E1_CURRENT_SOURCE"})
                    or source_types.intersection(verified_current_source_types)
                )
                and candidate_current_statuses.intersection(
                    verified_current_statuses
                )
            )
            knowledge_status = (
                "verified"
                if source_current_status_verified or direct_e1
                else "approved"
                if "approved" in {
                    str(value).strip()
                    for value in candidate.get("knowledge_statuses") or []
                }
                else "candidate"
            )
            evidence_refs = []
            for quote in visible_quotes[:2]:
                evidence_refs.append({
                    "locator": locators[0] if locators else f"source-side:{index + 1}",
                    "quote": quote,
                    "evidence_kind": "source_side_candidate",
                })
            source_scope = (
                "current_source_lead"
                if (
                    role == "lead"
                    and direct_source_lead
                )
                else "current_source_candidate"
            )
            actor = {
                "text": source_surfaces[0] if source_surfaces else unit_surface,
                "normalized_unit": normalized_unit,
                "relation_hint": role,
                "source_relation": "source_side_candidate",
                "source_explicit": False,
                "identity_only": False,
                "structured_assignment_scope": source_scope,
                "structured_source_fact": True,
                "structured_source_knowledge_status": knowledge_status,
                "structured_source_evidence_grade": grade,
                "structured_source_parse_status": "complete",
                "source_side_candidate": True,
                "source_side_event_ids": current_event_ids,
                "source_side_types": sorted(source_types),
                "source_current_contribution_statuses": sorted(
                    candidate_current_statuses
                ),
                "source_current_status_verified": source_current_status_verified,
                "evidence_refs": evidence_refs,
            }
            if actions:
                actor["source_side_actions"] = actions[:8]
            if objects:
                actor["source_side_objects"] = objects[:4]
            existing = next(
                (
                    row for row in item.get("actors") or []
                    if isinstance(row, dict)
                    and (space.canonical_unit(str(row.get("normalized_unit") or ""))
                         or str(row.get("normalized_unit") or "")) == normalized_unit
                ),
                None,
            )
            if existing is None:
                item.setdefault("actors", []).append(actor)
            else:
                existing_refs = existing.setdefault("evidence_refs", [])
                for ref in evidence_refs:
                    if ref not in existing_refs:
                        existing_refs.append(ref)
                existing["source_side_candidate"] = True
                existing["source_side_event_ids"] = list(dict.fromkeys([
                    *(existing.get("source_side_event_ids") or []),
                    *current_event_ids,
                ]))
                if (
                    (direct_e1 or direct_source_lead or source_current_status_verified)
                    and (
                        str(existing.get("structured_source_evidence_grade") or "") != "E1"
                        or str(existing.get("structured_assignment_scope") or "") != source_scope
                        or str(existing.get("structured_source_knowledge_status") or "")
                        != knowledge_status
                    )
                ):
                    existing.update({
                        "relation_hint": role,
                        "source_relation": "source_side_candidate",
                        "structured_assignment_scope": source_scope,
                        "structured_source_fact": True,
                        "structured_source_knowledge_status": knowledge_status,
                        "structured_source_evidence_grade": grade,
                    })
                elif source_current_status_verified:
                    existing["structured_source_knowledge_status"] = "verified"
            result["bound_candidate_count"] += 1
            result["projected_actor_count"] += 1
            result[f"{grade.lower()}_candidate_count"] += 1
            result["rows"].append({
                "role": role,
                "unit": normalized_unit,
                "work_item_id": str(item.get("work_item_id") or ""),
                "status": "bound",
                "evidence_grade": grade,
                "event_ids": current_event_ids,
                "binding_score": best_score,
            })
    if result["candidate_count"] and not result["bound_candidate_count"]:
        result["status"] = "available_unbound"
    return result


def _project_routing_dimension_sources(
    packet: dict[str, Any],
    case: dict[str, Any],
    space: KnowledgeSpace,
    *,
    allowed_file_ids: set[str],
) -> list[dict[str, Any]]:
    """把附件中已治理的路由维度绑定到当前属地 WorkItem。

    ``routing_dimension_values`` 只描述路由维度，不是业务数据，也不能单独
    产生主办/协办。只有当前 WorkItem 同时出现受治理的属地执行信号时，才
    将维度值投影成结构化协办事实。维度值、主文责任证据和选择契约都会保留
    在 actor 上，供后续裁决和溯源使用。
    """
    routing_facts = dict(case.get("routing_facts") or {})
    cards = space.cards.get("cards") or []
    territory_card = next(
        (
            row for row in cards
            if isinstance(row, dict)
            and str(row.get("knowledge_card_id") or "") == "CARD-CO-TERRITORY-001"
        ),
        {},
    )
    supported_actions = [
        str(value).strip()
        for value in territory_card.get("supported_action_semantics") or []
        if str(value).strip()
    ]
    retrieval_profile = dict(territory_card.get("retrieval_profile") or {})
    territory_cues = [
        str(value).strip()
        for value in retrieval_profile.get("surface_cues") or []
        if str(value).strip()
    ]
    level_rule = next(
        (
            row for row in (
                (space.processing_rules.get("global_invariants") or {})
                .get("routing_extraction_rules")
                or []
            )
            if isinstance(row, dict)
            and str(row.get("id") or "") == "territory.level_relative_execution_slot"
        ),
        {},
    )
    territory_cues.extend(
        str(value).strip()
        for value in level_rule.get("trigger_terms") or []
        if str(value).strip()
    )
    # 泛化属地主体的词面和候选实体全部来自组织知识。代码只识别
    # role_dimension，不复制“街道/社区”等业务词表或单位名称。
    territory_profiles = [
        row
        for row in space.collective_subject_catalog
        if isinstance(row, dict)
        and str(row.get("role_dimension") or "")
        == "vertical_territorial_execution"
    ]
    generic_territory_surfaces = {
        str(surface).strip()
        for profile in territory_profiles
        for surface in [
            *(profile.get("surface_forms") or []),
            str(profile.get("candidate_unit") or ""),
        ]
        if str(surface).strip()
    }
    trace: list[dict[str, Any]] = []
    for packet_row in routing_facts.get("attachment_evidence_packets") or []:
        if not isinstance(packet_row, dict):
            continue
        file_id = str(packet_row.get("file_id") or "").strip()
        if (
            not packet_row.get("allowed_for_model")
            or not file_id
            or file_id not in allowed_file_ids
        ):
            continue
        contract = dict(packet_row.get("selection_contract") or {})
        evidence_semantics = str(contract.get("evidence_semantics") or "")
        role_semantics = str(contract.get("role_semantics") or "")
        # 维度包必须明确声明它只用于收窄泛化属地主体，防止普通附件字段
        # 被误当成路由事实。
        if "属地" not in evidence_semantics or "不产生主协办" not in role_semantics:
            continue
        values = packet_row.get("routing_dimension_values") or []
        for item in packet.get("work_items") or []:
            if not isinstance(item, dict):
                continue
            obligation = str(item.get("obligation_text") or "")
            action_text = " ".join(
                str(value.get("text") or value.get("名称") or "")
                for value in item.get("actions") or []
                if isinstance(value, dict)
            )
            item_text = " ".join([obligation, action_text])
            has_generic_territory = any(
                surface and surface in item_text
                for surface in generic_territory_surfaces
            )
            has_territory_cue = any(cue and cue in item_text for cue in territory_cues)
            supported_action_terms = set(supported_actions)
            for action in supported_actions:
                # The card uses compact semantic phrases (e.g. "整改落实"),
                # while source text often separates the same semantics into
                # "整改" and "落实".  Derive short terms from the governed
                # card rather than copying a business vocabulary into code.
                if len(action) >= 4:
                    supported_action_terms.update(
                        action[index:index + 2]
                        for index in range(0, len(action) - 1, 2)
                    )
            has_supported_action = any(
                action and action in item_text for action in supported_action_terms
            )
            if not (has_generic_territory and has_territory_cue and has_supported_action):
                continue
            current_refs = [
                ref for ref in item.get("evidence_refs") or []
                if isinstance(ref, dict) and str(ref.get("quote") or "").strip()
            ]
            for dimension in values:
                if not isinstance(dimension, dict):
                    continue
                if str(dimension.get("dimension") or "").strip() != "street":
                    continue
                surface = str(dimension.get("surface") or "").strip()
                unit = space.canonical_unit(surface)
                if not surface or not unit:
                    continue
                existing = {
                    str(actor.get("normalized_unit") or "").strip()
                    for actor in item.get("actors") or []
                    if isinstance(actor, dict)
                }
                if unit in existing:
                    continue
                dimension_locator = str(dimension.get("locator") or "").strip()
                dimension_quote = f"路由维度：street={surface}"
                actor = {
                    "text": surface,
                    "normalized_unit": unit,
                    "original_surface": surface,
                    "relation_hint": "co",
                    "source_relation": "territory_dimension_projection",
                    "source_explicit": False,
                    "structured_source_fact": True,
                    "structured_assignment_scope": "current_territory_dimension",
                    "structured_source_evidence_grade": "E1",
                    "evidence_refs": [
                        *current_refs,
                        {
                            "locator": dimension_locator or file_id,
                            "quote": dimension_quote,
                        },
                    ],
                    "dimension_projection": {
                        "file_id": file_id,
                        "path": str(packet_row.get("path") or ""),
                        "dimension": "street",
                        "surface": surface,
                        "locator": dimension_locator,
                        "selection_contract": contract,
                    },
                }
                item.setdefault("actors", []).append(actor)
                trace.append({
                    "work_item_id": str(item.get("work_item_id") or ""),
                    "unit": unit,
                    "surface": surface,
                    "source_file_id": file_id,
                    "source_locator": dimension_locator,
                    "relation": "co",
                    "evidence_grade": "E1",
                    "rule_id": "territory.level_relative_execution_slot",
                })
    return trace


def _enrich_missing_intents(
    packet: dict[str, Any],
    space: KnowledgeSpace,
    source_obligations: list[dict[str, Any]],
) -> list[dict[str, Any]]:
    """Recover omitted L1 scene candidates from governed source metadata.

    L1 controls which governed rule families may be considered; it does not
    assign a unit or role. Model-provided L1 remains authoritative. Only an
    empty intent slot is repaired, first from a matching source obligation and
    then from the versioned concept lexicon in runtime/data.
    """
    allowed_intent_ids = {
        (
            str(value)
            if str(value).startswith("intent:")
            else f"intent:{value}"
        )
        for branch in space.processing_rules.get("processing_modes") or []
        for value in branch.get("l1_intents") or []
        if str(value)
    }
    trace: list[dict[str, Any]] = []
    for item in packet.get("work_items") or []:
        if item.get("intent"):
            continue
        obligation_text = str(item.get("obligation_text") or "")
        recovered: list[dict[str, str]] = []
        sources: set[str] = set()

        for source_row in source_obligations:
            source_quote = str(source_row.get("quote") or "").strip()
            if not source_quote or not obligation_text:
                continue
            if source_quote not in obligation_text and obligation_text not in source_quote:
                continue
            for raw_id in source_row.get("intent_candidates") or []:
                concept_id = str(raw_id or "").strip()
                if concept_id and not concept_id.startswith("intent:"):
                    concept_id = f"intent:{concept_id}"
                if concept_id not in allowed_intent_ids:
                    continue
                concept = space.concept_by_id.get(concept_id) or {}
                recovered.append({
                    "text": str(concept.get("名称") or concept_id),
                    "concept_id": concept_id,
                })
                sources.add("governed_source_obligation")

        if not recovered:
            activation = space.activate_concepts(obligation_text)
            for row in activation.get("matched") or []:
                concept_id = str(row.get("概念ID") or "")
                if concept_id not in allowed_intent_ids:
                    continue
                terms = [
                    str(value)
                    for value in row.get("命中词面") or []
                    if str(value)
                ]
                recovered.append({
                    "text": terms[0] if terms else str(row.get("名称") or concept_id),
                    "concept_id": concept_id,
                })
                sources.add("runtime_concept_lexicon")

        unique = {
            row["concept_id"]: row
            for row in recovered
            if row.get("concept_id")
        }
        if not unique:
            continue
        item["intent"] = [unique[key] for key in sorted(unique)]
        trace.append({
            "work_item_id": str(item.get("work_item_id") or ""),
            "intent_ids": sorted(unique),
            "sources": sorted(sources),
        })
    return trace


def _enrich_missing_scopes(
    packet: dict[str, Any],
    space: KnowledgeSpace,
) -> list[dict[str, Any]]:
    """从当前 WorkItem 原文补齐缺失的事件概念。

    ActionClaim 抽取器可以合法地把 scopes 留空，但职责证据的适用条件
    需要动作与事件在同一 WorkItem 内闭合。这里仅对空 scopes 做受治理词
    表投影；它不新增组织、不改变角色，也不覆盖模型已经给出的范围事实。
    """
    trace: list[dict[str, Any]] = []
    for item in packet.get("work_items") or []:
        if not isinstance(item, dict) or item.get("scopes"):
            continue
        obligation_text = str(item.get("obligation_text") or "").strip()
        if not obligation_text:
            continue
        activation = space.activate_concepts(obligation_text)
        recovered: dict[str, dict[str, str]] = {}
        for row in activation.get("matched") or []:
            concept_type = str(row.get("概念类型") or "")
            if concept_type not in set(space.scope_types):
                continue
            concept_id = str(row.get("概念ID") or "").strip()
            if not concept_id:
                continue
            surface_terms = [
                str(value).strip()
                for value in row.get("命中词面") or []
                if str(value).strip()
            ]
            recovered[concept_id] = {
                "text": surface_terms[0]
                if surface_terms
                else str(row.get("名称") or concept_id),
                "concept_id": concept_id,
            }
        if not recovered:
            continue
        item["scopes"] = [recovered[key] for key in sorted(recovered)]
        trace.append({
            "work_item_id": str(item.get("work_item_id") or ""),
            "scope_ids": sorted(recovered),
            "source": "runtime_concept_lexicon",
        })
    return trace


def _merge_governed_source_facts(
    packet: dict[str, Any],
    fallback_packet: dict[str, Any],
) -> list[str]:
    """将模型未覆盖的上游责任指令补入 WorkItem。

    正常抽取非空时只补上游权威指令，避免把主文的长义务段与
    模型已拆分的 WorkItem 重复叠加。
    """
    def compact(value: Any) -> str:
        return re.sub(r"\s+", "", str(value or ""))

    existing = [
        compact(value)
        for item in packet.get("work_items") or []
        for value in [
            item.get("obligation_text"),
            *(
                row.get("quote")
                for row in item.get("evidence_refs") or []
                if isinstance(row, dict)
            ),
        ]
        if compact(value)
    ]
    added: list[str] = []
    for item in fallback_packet.get("work_items") or []:
        if item.get("source_fact_kind") != "upstream_authority_directive":
            continue
        quote = compact(item.get("obligation_text"))
        if not quote or any(quote in value or value == quote for value in existing):
            continue
        packet.setdefault("work_items", []).append(item)
        existing.append(quote)
        added.append(str(item.get("work_item_id") or ""))
    if added:
        packet.setdefault("extraction_receipt", {})[
            "governed_source_fact_supplements"
        ] = added
    return added


def _has_preferred_structured_source_facts(
    case: dict[str, Any],
    policy: dict[str, Any],
) -> bool:
    """检查是否已有可直接消费的责任表逐行事实。"""
    if not policy.get("enabled"):
        return False
    accepted = {
        str(value)
        for value in policy.get("accepted_applicability_scopes") or []
    }
    require_actors = bool(policy.get("require_responsibility_actors"))
    for row in (case.get("routing_facts") or {}).get("source_obligations") or []:
        if row.get("coverage_required") is False:
            continue
        if str(row.get("applicability_scope") or "") not in accepted:
            continue
        if require_actors and not (row.get("responsibility_actors") or []):
            continue
        return True
    return False


def _packet_has_atomic_work_items(packet: dict[str, Any]) -> bool:
    """Return whether a deterministic source packet can replace semantic extraction.

    A responsibility row with actors and action labels is useful evidence, but it
    is not yet a routable WorkItem when the governed object/deliverable/change
    slots are empty.  In that case the source packet must augment model
    extraction instead of bypassing it.
    """
    work_items = [
        row for row in packet.get("work_items") or []
        if isinstance(row, dict)
    ]
    if not work_items:
        return False
    return all(
        any(
            isinstance(value, dict) and str(value.get("text") or "").strip()
            for value in item.get("actions") or []
        )
        and any(
            isinstance(value, dict) and str(value.get("text") or "").strip()
            for field in ("objects", "deliverables", "requested_change")
            for value in item.get(field) or []
        )
        for item in work_items
    )


def _validate_packet(packet: dict[str, Any], document_text: str, space: KnowledgeSpace) -> list[dict[str, Any]]:
    packet.setdefault("ontology_contracts", {})["validation"] = (
        contract_receipt(space.runtime_contract("validation"))
    )
    page_marker_pattern = re.compile(
        r"(?:##\s*第\s*\d+\s*页|[—\-]\s*\d+\s*[—\-])"
    )

    def punctuation_normalized(value: str) -> str:
        return str(value or "").translate(str.maketrans({
            "“": '"', "”": '"', "「": '"', "」": '"',
            "‘": "'", "’": "'", "『": "'", "』": "'",
        }))

    def alignment_normalized(value: str) -> str:
        # Page headers and page numbers are extraction-layout artifacts. They
        # must not decide whether an otherwise verbatim evidence quote is
        # accepted. Keep all business text and punctuation; only normalize
        # layout markers and whitespace.
        value = page_marker_pattern.sub("", str(value or ""))
        value = punctuation_normalized(value)
        return re.sub(r"\s+", "", value)

    def normalized_with_source_spans(value: str) -> tuple[str, list[int]]:
        """Normalize layout-only differences while retaining source offsets."""
        source = str(value or "")
        output: list[str] = []
        offsets: list[int] = []
        cursor = 0
        for marker in page_marker_pattern.finditer(source):
            for index in range(cursor, marker.start()):
                char = source[index]
                if char.isspace():
                    continue
                output.append(punctuation_normalized(char))
                offsets.append(index)
            cursor = marker.end()
        for index in range(cursor, len(source)):
            char = source[index]
            if char.isspace():
                continue
            output.append(punctuation_normalized(char))
            offsets.append(index)
        return "".join(output), offsets

    def source_aligned(value: str) -> str | None:
        raw = str(value or "")
        if raw in document_text:
            return raw
        wanted = alignment_normalized(raw)
        normalized_source, offsets = normalized_with_source_spans(document_text)
        start = normalized_source.find(wanted)
        if start < 0:
            return None
        # Map the normalized match back to the original source so callers get
        # the exact source punctuation (for example Chinese quotation marks),
        # while the comparison remains tolerant of PDF page markers/spaces.
        if start >= len(offsets) or start + len(wanted) - 1 >= len(offsets):
            return None
        source_start = offsets[start]
        source_end = offsets[start + len(wanted) - 1] + 1
        return document_text[source_start:source_end]

    section_marker_pattern = re.compile(
        r"^\s*((?:（[一二三四五六七八九十百]+）|"
        r"\([一二三四五六七八九十百]+\)|"
        r"[一二三四五六七八九十百]+、|\d+[.、]))"
    )

    def best_source_span(item: dict[str, Any]) -> tuple[str, list[dict[str, Any]]] | None:
        """Recover a malformed WorkItem from its contiguous evidence span."""
        entries: list[tuple[int, int, dict[str, Any], str]] = []
        for ref in item.get("evidence_refs") or []:
            if not isinstance(ref, dict):
                continue
            match = re.fullmatch(
                r"(?:正文|chars):(\d+)-(\d+)",
                str(ref.get("locator") or "").strip(),
            )
            if not match:
                continue
            start, end = int(match.group(1)), int(match.group(2))
            if not (0 <= start < end <= len(document_text)):
                continue
            quote = str(ref.get("quote") or "")
            source_quote = source_aligned(quote)
            if source_quote is None:
                continue
            entries.append((start, end, ref, source_quote))
        if not entries:
            return None
        entries.sort(key=lambda row: (row[0], row[1]))
        obligation_marker = section_marker_pattern.match(
            str(item.get("obligation_text") or "")
        )
        expected_marker = obligation_marker.group(1) if obligation_marker else ""
        selected: list[tuple[int, int, dict[str, Any], str]] = []
        started = not expected_marker
        for entry in entries:
            quote_marker = section_marker_pattern.match(entry[3])
            marker = quote_marker.group(1) if quote_marker else ""
            if not started:
                if marker != expected_marker:
                    continue
                started = True
            elif selected and marker and expected_marker and marker != expected_marker:
                break
            selected.append(entry)
        if not selected:
            selected = [entries[0]]
        source_start = min(row[0] for row in selected)
        source_end = max(row[1] for row in selected)
        span = document_text[source_start:source_end]
        kept_refs = [
            row[2] for row in selected
            if row[3] in span or span in row[3]
        ]
        return span, kept_refs

    violations: list[dict[str, Any]] = []
    valid_concepts = set(space.concept_by_id)
    requested_change_fact = next(
        (
            row
            for row in (space.facts or {}).get("facts") or []
            if row.get("fact_id") == "FACT-REQUESTED-CHANGE"
        ),
        {},
    )
    action_fact = next(
        (
            row
            for row in (space.facts or {}).get("facts") or []
            if row.get("fact_id") == "FACT-ACTION"
        ),
        {},
    )
    action_requirement = dict(action_fact.get("conditional_requirement") or {})
    current_action_values = {
        str(value)
        for value in action_requirement.get("current_task_values") or []
        if str(value)
    }
    change_normalization = requested_change_fact.get("normalization") or {}
    valid_change_types = set(change_normalization.get("变化类型") or [])
    valid_change_dimensions = set(change_normalization.get("变化维度") or [])
    repair_rules = dict(space.processing_rules.get("事实修复规则") or {})
    atomicity_rule = dict(repair_rules.get("事项原子性") or {})
    gate_rule = dict(repair_rules.get("主办前置校验") or {})
    span_groups: dict[tuple[tuple[str, str], ...], list[dict[str, Any]]] = {}
    for row in (packet.get("action_claim_coverage") or {}).get("violations") or []:
        violations.append({
            "rule": str(row.get("code") or "action_claim_coverage_failed"),
            "severity": str(row.get("severity") or "error"),
            "work_item_id": row.get("work_item_ids") or row.get("work_item_id"),
            "detail": row.get("action_claim_id") or row.get("detail"),
        })
    for item in packet.get("work_items") or []:
        work_item_id = item.get("work_item_id")
        obligation = str(item.get("obligation_text") or "")
        aligned_obligation = source_aligned(obligation)
        if not aligned_obligation:
            repaired = best_source_span(item)
            if repaired:
                aligned_obligation, kept_refs = repaired
                removed_count = len(item.get("evidence_refs") or []) - len(kept_refs)
                item["evidence_refs"] = kept_refs
                item["evidence_repair_receipt"] = {
                    "mode": "contiguous_numbered_source_span",
                    "removed_out_of_span_refs": max(0, removed_count),
                }
        if aligned_obligation:
            item["obligation_text"] = aligned_obligation
            obligation = aligned_obligation
        else:
            violations.append({"rule": "obligation_not_verbatim", "work_item_id": work_item_id})
        actions = [
            value for value in item.get("actions") or []
            if isinstance(value, dict) and str(value.get("text") or "").strip()
        ]
        objects_or_outputs = [
            value
            for field in ("objects", "deliverables", "requested_change")
            for value in item.get(field) or []
            if isinstance(value, dict) and str(value.get("text") or "").strip()
        ]
        has_atomic_contract = any(
            field in item
            for field in ("actions", "objects", "deliverables", "requested_change")
        )
        applicability = str(item.get("applicability_status") or "").strip()
        activated_by_type = (
            space.activate_concepts(obligation).get("by_type") or {}
        )
        has_explicit_action_signal = any(
            activated_by_type.get(action_type)
            for action_type in space.action_types
        )
        action_is_conditionally_required = bool(
            applicability in current_action_values and has_explicit_action_signal
        )
        if (
            gate_rule
            and has_atomic_contract
            and not actions
            and action_is_conditionally_required
        ):
            violations.append({
                "rule": "work_item_action_missing",
                "severity": "error",
                "work_item_id": work_item_id,
                "detail": "当前责任分句命中动作概念，但 WorkItem 未保留原文动作",
            })
        if gate_rule and has_atomic_contract and not objects_or_outputs:
            violations.append({
                "rule": "work_item_object_or_deliverable_missing",
                "severity": "error",
                "work_item_id": work_item_id,
                "detail": "主办裁决前 WorkItem 必须包含对象、交付物或要求变化",
            })
        for actor in item.get("actors") or []:
            if not isinstance(actor, dict):
                continue
            source_relation = str(actor.get("source_relation") or "").strip()
            relation_hint = str(actor.get("relation_hint") or "").strip()
            evidence_source_relations = {
                str(value)
                for value in (
                    (space.processing_rules.get("事实修复规则") or {}).get(
                        "证据来源通道"
                    )
                    or []
                )
                if str(value).strip()
            }
            # candidate-only 证据的 source_relation 描述“来源通道”，不是
            # 主办/协办关系；不能把 attachment_review_candidate 与 relation_hint
            # 的正常差异报成事实冲突。治理规则还可声明其他证据来源通道；
            # 正式主体仍须保持 source_relation=role。
            candidate_only_actor = bool(
                actor.get("candidate_only") or actor.get("review_context_only")
            )
            if (
                source_relation
                and relation_hint
                and source_relation != relation_hint
                and not candidate_only_actor
                and source_relation not in evidence_source_relations
            ):
                violations.append({
                    "rule": "actor_source_relation_conflict",
                    "severity": "error",
                    "work_item_id": work_item_id,
                    "detail": str(actor.get("text") or ""),
                })
            provenance = actor.get("normalization_provenance") or {}
            hierarchy_projection = actor.get("hierarchy_projection") or {}
            if (
                actor.get("source_explicit")
                and provenance.get("kind") == "hierarchical_counterpart_projection"
                and (
                    not provenance.get("relation_id")
                    or not hierarchy_projection.get("current_identity")
                )
            ):
                violations.append({
                    "rule": "explicit_mapping_provenance_missing",
                    "severity": "error",
                    "work_item_id": work_item_id,
                    "detail": str(actor.get("text") or ""),
                })
        for key, values in (item.get("matched_concepts") or {}).items():
            if key == "交付物":
                continue
            for concept_id in values or []:
                if str(concept_id) not in valid_concepts:
                    violations.append({"rule": "unknown_concept_id", "work_item_id": work_item_id, "detail": concept_id})
        for evidence in item.get("evidence_refs") or []:
            quote = str(evidence.get("quote") or "")
            aligned_quote = source_aligned(quote)
            if aligned_quote:
                evidence["quote"] = aligned_quote
                quote = aligned_quote
            same_source_span = quote in obligation or obligation in quote
            if not aligned_quote or not same_source_span:
                violations.append({"rule": "evidence_not_verbatim", "work_item_id": work_item_id, "detail": quote})

        deliverable_texts = {
            str(value.get("text") or "").strip()
            for value in item.get("deliverables") or []
            if isinstance(value, dict) and str(value.get("text") or "").strip()
        }
        unmapped_terms = {
            str(value).strip()
            for value in item.get("unmapped_terms") or []
            if str(value).strip()
        }
        raw_changes = [
            dict(change)
            for change in item.get("requested_change") or []
            if isinstance(change, dict)
        ]
        if raw_changes:
            # 原始事实与治理后的可计算事实分开保存。归一失败可以阻止该事实
            # 直接参与裁决，但不得把原文已经表达的变化要求从证据包中删除。
            item["raw_requested_changes"] = raw_changes
        valid_changes: list[dict[str, Any]] = []
        quarantined_changes: list[dict[str, Any]] = []
        for change in item.get("requested_change") or []:
            # 历史结果可继续读；新结构才执行开放事实契约。
            if not isinstance(change, dict):
                continue
            change = dict(change)
            text = str(change.get("text") or "").strip()
            aligned_change_text = source_aligned(text)
            if aligned_change_text:
                change["text"] = aligned_change_text
                text = aligned_change_text
            target = str(change.get("target") or "").strip()
            change_type = change.get("change_type")
            dimensions = {
                str(value).strip()
                for value in change.get("change_dimensions") or []
                if str(value).strip()
            }
            status = str(change.get("normalization_status") or "").strip()
            change_violations: list[dict[str, Any]] = []

            def warn(rule: str, detail: Any) -> None:
                change_violations.append({
                    "rule": rule,
                    "severity": "warning",
                    "work_item_id": work_item_id,
                    "detail": detail,
                })

            if not text or not aligned_change_text or text not in obligation:
                warn("requested_change_not_verbatim", text)
            source_context = "\n".join([
                obligation,
                *(
                    str(row.get("quote") or "")
                    for row in item.get("evidence_refs") or []
                    if isinstance(row, dict)
                ),
            ])
            if target and target not in source_context:
                warn("requested_change_target_not_in_source", target)
            if change_type is not None and str(change_type) not in valid_change_types:
                warn("requested_change_type_unknown", change_type)
            if dimensions - valid_change_dimensions:
                warn(
                    "requested_change_dimension_unknown",
                    sorted(dimensions - valid_change_dimensions),
                )
            if status == "unmapped" and (change_type is not None or text not in unmapped_terms):
                warn("requested_change_unmapped_inconsistent", text)
            elif status == "matched" and change_type is None:
                warn("requested_change_matched_without_type", text)
            elif status not in ("matched", "unmapped"):
                warn("requested_change_status_unknown", status)

            if target and any(
                target == deliverable
                or target in deliverable
                or deliverable in target
                for deliverable in deliverable_texts
            ):
                warn("requested_change_is_deliverable", text)

            violations.extend(change_violations)
            if change_violations:
                change["quarantine_reasons"] = [
                    row["rule"] for row in change_violations
                ]
                quarantined_changes.append(change)
            else:
                valid_changes.append(change)
        if item.get("requested_change") is not None:
            item["requested_change"] = valid_changes
        if quarantined_changes:
            item.setdefault("quarantined_requested_changes", []).extend(
                quarantined_changes
            )
        span_signature = tuple(sorted({
            (
                str(row.get("locator") or ""),
                str(row.get("quote") or ""),
            )
            for row in item.get("evidence_refs") or []
            if isinstance(row, dict) and str(row.get("quote") or "")
        }))
        if span_signature:
            span_groups.setdefault(span_signature, []).append(item)

    threshold = int(
        ((atomicity_rule.get("warning_thresholds") or {}).get(
            "same_source_span_without_delivery_or_deadline"
        )) or 0
    )
    if threshold > 0:
        for items in span_groups.values():
            boundaryless = [
                item for item in items
                if not (item.get("deliverables") or item.get("deadline"))
            ]
            if len(boundaryless) <= threshold:
                continue
            violations.append({
                "rule": "work_item_over_split_risk",
                "severity": "warning",
                "work_item_id": [
                    str(item.get("work_item_id") or "") for item in boundaryless
                ],
                "detail": (
                    f"同一证据片段产生 {len(boundaryless)} 个无独立交付物或时限的 "
                    "WorkItem，需复核责任链边界"
                ),
            })
    blocking = blocking_validation_violations(violations)
    packet["pre_adjudication_gate"] = {
        "gate_id": str(gate_rule.get("gate_id") or ""),
        "status": "blocked" if blocking else (
            "review" if violations else "passed"
        ),
        "blocking_count": len(blocking),
        "warning_count": len(violations) - len(blocking),
        "rules": [
            str((repair_rules.get(name) or {}).get("rule_id") or "")
            for name in ("责任句法边界", "事项原子性", "办理身份与层级投影")
        ],
    }
    return violations


def blocking_validation_violations(
    violations: Iterable[dict[str, Any]],
) -> list[dict[str, Any]]:
    """返回会阻断责任结论的契约违规。

    未声明 severity 的旧校验默认为硬错误；只有显式 warning
    才作为治理留痕。这保证新增条件字段治理不会暗中放松旧门禁。
    """
    return [
        row
        for row in violations
        if str(row.get("severity") or "error") != "warning"
    ]


def _validate_summary(summary: dict[str, Any], decision: dict[str, Any]) -> list[dict[str, Any]]:
    violations: list[dict[str, Any]] = []
    if summary.get("lead_units") != decision.get("lead_units") or summary.get("co_units") != decision.get("co_units"):
        violations.append({"rule": "summary_units_mismatch", "detail": "摘要单位集合与裁决不一致"})
    text = str(summary.get("summary_text") or "")
    pending_required = str(decision.get("status") or "") != "confirmed" or any(
        claim.get("role") == "review" for claim in decision.get("decisions") or []
    )
    if pending_required and not (summary.get("pending_notes") or []):
        violations.append({"rule": "summary_pending_notes_missing", "detail": "待复核裁决的摘要必须列出 pending_notes"})
    # Character count is derived output, not a business claim. Normalize it in
    # Runtime so a model's stale count cannot turn an otherwise valid decision
    # into blocked.
    if int(summary.get("char_count") or -1) != len(text):
        summary["char_count_model_value"] = summary.get("char_count")
        summary["char_count"] = len(text)
    if len(text) > 240:
        violations.append({"rule": "summary_too_long", "detail": len(text)})
    summary["case_id"] = decision.get("case_id")
    summary["schema_version"] = "routing-summary-runtime/1.0"
    return violations


def _valid_person_name(value: Any) -> str:
    name = str(value or "").strip()
    return "" if not name or name == "待补充" else name


def _leader_display_name(name: str) -> str:
    return name[1:] if len(name) == 3 else name


def _work_item_task_text(item: dict[str, Any]) -> str:
    parts: list[str] = []
    for field in ("actions", "requested_change"):
        for value in item.get(field) or []:
            text = str(value.get("text") if isinstance(value, dict) else value).strip()
            if text and text not in parts:
                parts.append(text)
    for value in item.get("deliverables") or []:
        text = str(value.get("text") if isinstance(value, dict) else value).strip()
        if not text or any(text in part for part in parts):
            continue
        phrase = text if text.startswith(("形成", "报送", "提交", "反馈")) else f"形成{text}"
        if phrase not in parts:
            parts.append(phrase)
    if parts:
        return "并".join(parts)
    return str(item.get("obligation_text") or "").strip()


def _work_item_deadlines(
    item: dict[str, Any], document_deadlines: list[Any]
) -> list[str]:
    values: list[str] = []
    for value in item.get("deadline") or []:
        text = str(value.get("text") if isinstance(value, dict) else value).strip()
        if text and text not in values:
            values.append(text)
    for value in document_deadlines:
        text = str(value or "").strip()
        if text and text not in values:
            values.append(text)
    return values


def _compose_deterministic_opinion(
    assignments: list[dict[str, Any]],
    *,
    space: KnowledgeSpace,
) -> tuple[str, list[str]]:
    rules = space.writing_rules
    ordinary = (rules.get("文件类型规则") or {}).get("普通文件") or {}
    organizations = {
        str(record.get("单位简称") or ""): record
        for record in space.organizations.get("records") or []
        if str(record.get("单位简称") or "").strip()
    }
    used_names: list[str] = []
    bodies: list[str] = []
    all_leaders: list[str] = []

    for assignment in assignments:
        lead_units = assignment.get("lead_units") or []
        co_units = assignment.get("co_units") or []
        lead_records = [organizations.get(str(unit), {}) for unit in lead_units]
        leaders = []
        executors = []
        for unit, record in zip(lead_units, lead_records):
            leader = _valid_person_name(record.get("分管领导"))
            principal = _valid_person_name(record.get("负责人"))
            full_name = str(record.get("单位全称") or unit)
            if leader and leader not in leaders:
                leaders.append(leader)
            if principal:
                executors.append(f"{full_name}{principal}同志")
            else:
                executors.append(full_name)
        for name in [*leaders, *[
            _valid_person_name(record.get("负责人")) for record in lead_records
        ]]:
            if name and name not in used_names:
                used_names.append(name)
        for name in leaders:
            if name not in all_leaders:
                all_leaders.append(name)

        co_names = [
            str((organizations.get(str(unit)) or {}).get("单位全称") or unit)
            for unit in co_units
        ]
        co_clause = f"，会同{'、'.join(co_names)}" if co_names else ""
        task_text = str(assignment.get("task_text") or "").strip()
        if leaders:
            template = str(ordinary.get("主办表达") or "")
            body = template.format(
                分管领导="、".join(_leader_display_name(name) for name in leaders),
                主办单位及负责人="、".join(executors),
                会同部分=co_clause,
                具体任务=task_text,
            )
        else:
            template = str(ordinary.get("无分管领导表达") or "")
            body = template.format(
                主办单位="、".join(
                    str(record.get("单位全称") or unit)
                    for unit, record in zip(lead_units, lead_records)
                ),
                会同部分=co_clause,
                具体任务=task_text,
            )
        bodies.append(body.strip())

    if not bodies:
        return "尚未形成明确拟办意见。", []
    if len(bodies) == 1:
        opinion = f"拟办意见：{bodies[0]}"
    else:
        numerals = "一二三四五六七八九十"
        opinion = "拟办意见：" + "".join(
            f"{numerals[index] if index < len(numerals) else index + 1}是{body}"
            for index, body in enumerate(bodies)
        )
    if all_leaders:
        presentation = str(ordinary.get("呈阅表达") or "").format(
            分管领导="、".join(_leader_display_name(name) for name in all_leaders)
        )
        opinion = f"{opinion}\n{presentation}"
    return opinion.replace("\n\n", "\n"), used_names


def compose_summary(
    *,
    case_id: str,
    decision: dict[str, Any],
    packet: dict[str, Any] | None = None,
    space: KnowledgeSpace | None = None,
    document: dict[str, Any] | None = None,
) -> dict[str, Any]:
    """从冻结裁决确定性生成摘要与拟文，不再调用模型。"""
    del document
    lead_units = list(decision.get("lead_units") or [])
    co_units = list(decision.get("co_units") or [])
    if lead_units and co_units:
        summary_text = (
            f"拟由{'、'.join(lead_units)}主办，{'、'.join(co_units)}协办。"
        )
    elif lead_units:
        summary_text = f"拟由{'、'.join(lead_units)}主办。"
    elif co_units:
        summary_text = f"拟由{'、'.join(co_units)}协办办理。"
    else:
        summary_text = "尚未形成明确拟办单位。"

    pending_notes: list[str] = []
    for unresolved in decision.get("unresolved") or []:
        if isinstance(unresolved, dict):
            note = str(
                unresolved.get("detail")
                or unresolved.get("reason")
                or "责任证据待复核"
            )
        else:
            note = str(unresolved)
        if note and note not in pending_notes:
            pending_notes.append(note)
    for claim in decision.get("decisions") or []:
        if not isinstance(claim, dict) or claim.get("role") != "review":
            continue
        note = " ".join(filter(None, [
            str(claim.get("work_item_id") or ""),
            str(claim.get("unit") or ""),
            "待复核",
        ])).strip()
        if note and note not in pending_notes:
            pending_notes.append(note)
    if str(decision.get("status") or "") != "confirmed" and not pending_notes:
        pending_notes.append("责任结论待复核")

    work_item_assignments: list[dict[str, Any]] = []
    if packet is not None:
        decisions_by_item: dict[str, dict[str, list[str]]] = defaultdict(
            lambda: {"lead": [], "co": []}
        )
        for claim in decision.get("decisions") or []:
            if not isinstance(claim, dict) or claim.get("role") not in ("lead", "co"):
                continue
            work_item_id = str(claim.get("work_item_id") or "")
            unit = str(claim.get("unit") or "")
            role = str(claim.get("role"))
            if work_item_id and unit and unit not in decisions_by_item[work_item_id][role]:
                decisions_by_item[work_item_id][role].append(unit)
        document_deadlines = list(packet.get("document_deadlines") or [])
        for item in packet.get("work_items") or []:
            if not isinstance(item, dict):
                continue
            work_item_id = str(item.get("work_item_id") or "")
            bound = decisions_by_item.get(work_item_id)
            if not bound or not (bound["lead"] or bound["co"]):
                continue
            work_item_assignments.append({
                "work_item_id": work_item_id,
                "lead_units": list(bound["lead"]),
                "co_units": list(bound["co"]),
                "task_text": _work_item_task_text(item),
                "deadlines": _work_item_deadlines(item, document_deadlines),
            })

    opinion = summary_text
    used_names: list[str] = []
    if space is not None and work_item_assignments:
        opinion, used_names = _compose_deterministic_opinion(
            work_item_assignments,
            space=space,
        )

    distinct_lead_sets = {
        tuple(sorted(row.get("lead_units") or []))
        for row in work_item_assignments
        if row.get("lead_units")
    }
    aggregation_mode = (
        "无事项责任"
        if not work_item_assignments
        else "单事项责任"
        if len(work_item_assignments) == 1
        else "按WorkItem分别聚合"
    )
    document_lead_policy = (
        "不跨WorkItem投票；多个事项保留多个主办"
        if len(distinct_lead_sets) > 1
        else "仅在文档级明示或单一事项责任闭合时呈现单一主办"
    )

    return {
        "schema_version": "routing-summary-runtime/1.0",
        "case_id": case_id,
        "summary_text": summary_text,
        "lead_units": lead_units,
        "co_units": co_units,
        "pending_notes": pending_notes,
        "char_count": len(summary_text),
        "opinion": opinion,
        "used_names": used_names,
        "work_item_assignments": work_item_assignments,
        "aggregation_mode": aggregation_mode,
        "document_lead_policy": document_lead_policy,
    }


def apply_completion_gate(
    decision: dict[str, Any],
    ledgers: list[dict[str, Any]],
) -> dict[str, Any]:
    """Prevent a reduced/empty decision from being reported as confirmed.

    Candidate absence is an unresolved business state, not a successful empty
    routing result. This gate is deterministic and applies after LLM adjudication.
    """
    unresolved = [
        dict(row)
        for row in decision.get("unresolved") or []
        if isinstance(row, dict)
    ]
    known = {
        (str(row.get("work_item_id") or ""), str(row.get("reason") or ""))
        for row in unresolved
    }
    decisions_by_item = defaultdict(list)
    for claim in decision.get("decisions") or []:
        if isinstance(claim, dict):
            decisions_by_item[str(claim.get("work_item_id") or "")].append(claim)

    for ledger in ledgers:
        work_item_id = str(ledger.get("work_item_id") or "")
        reason = "no_candidates" if not ledger.get("rows") else "no_decision"
        if not ledger.get("rows") or not decisions_by_item.get(work_item_id):
            key = (work_item_id, reason)
            if key not in known:
                unresolved.append({
                    "work_item_id": work_item_id,
                    "reason": reason,
                    "detail": "该 WorkItem 未形成可裁决的责任结果",
                })
                known.add(key)

    if unresolved or bool(decision.get("requires_human_review")):
        decision["status"] = "pending"
        decision["unresolved"] = unresolved
    return decision


def enforce_explicit_e1_completeness(
    decision: dict[str, Any],
    ledgers: list[dict[str, Any]],
) -> dict[str, Any]:
    """要求每个 E1 点名主体被显式裁决，但不代替裁决器分配角色。

    E1 是原文事实，所以不允许模型静默忽略；但“点名”不等于“必然主办”。
    Runtime 只做完整性门禁：若对应阶段没有 lead/co/excluded/review 记录，
    就标记待复核，绝不自动补成主办或协办。
    """
    phase_by_role = {
        "主办": ("lead_confirmation", "lead"),
        "协办": ("co_confirmation", "co"),
    }
    top_unresolved = [
        dict(row) for row in decision.get("unresolved") or []
        if isinstance(row, dict)
    ]
    known_unresolved = {
        (str(row.get("work_item_id") or ""), str(row.get("unit") or ""), str(row.get("reason") or ""))
        for row in top_unresolved
    }
    for ledger in ledgers:
        for row in ledger.get("rows") or []:
            roles = [str(role) for role in row.get("role_eligibility") or []]
            if "e1_explicit" not in (row.get("recall_paths") or []):
                continue
            if len(roles) != 1 or row.get("forced_review") or row.get("external_org"):
                continue
            phase_name, expected_role = phase_by_role.get(roles[0], (None, None))
            if not phase_name:
                continue
            phase = decision.setdefault(phase_name, {
                "status": "pending",
                "decisions": [],
                "unresolved": [],
            })
            work_item_id = str(ledger.get("work_item_id") or "")
            unit = str(row.get("unit") or "")
            addressed = any(
                str(claim.get("work_item_id") or "") == work_item_id
                and str(claim.get("unit") or "") == unit
                and str(claim.get("role") or "") in (expected_role, "excluded", "review")
                for claim in phase.get("decisions") or []
                if isinstance(claim, dict)
            )
            if addressed:
                continue
            issue = {
                "work_item_id": work_item_id,
                "unit": unit,
                "reason": "explicit_e1_not_adjudicated",
                "detail": f"原文明确点名主体未在{roles[0]}阶段被显式裁决",
            }
            phase_unresolved = phase.setdefault("unresolved", [])
            if not any(
                str(item.get("work_item_id") or "") == work_item_id
                and str(item.get("unit") or "") == unit
                and str(item.get("reason") or "") == "explicit_e1_not_adjudicated"
                for item in phase_unresolved if isinstance(item, dict)
            ):
                phase_unresolved.append(issue)
            phase["status"] = "pending"
            unresolved_key = (work_item_id, unit, "explicit_e1_not_adjudicated")
            if unresolved_key not in known_unresolved:
                top_unresolved.append(dict(issue))
                known_unresolved.add(unresolved_key)
    decision["unresolved"] = top_unresolved
    lead_status = str((decision.get("lead_confirmation") or {}).get("status") or "pending")
    co_status = str((decision.get("co_confirmation") or {}).get("status") or "pending")
    decision["status"] = (
        "confirmed" if lead_status == "confirmed" and co_status == "confirmed"
        and not top_unresolved else "pending"
    )
    return decision


def _merge_usage(rows: Iterable[dict[str, int]]) -> dict[str, int]:
    result = {"calls": 0, "prompt_tokens": 0, "completion_tokens": 0, "total_tokens": 0}
    for row in rows:
        result["calls"] += int(row.get("calls") or 1)
        result["prompt_tokens"] += int(row.get("prompt_tokens") or 0)
        result["completion_tokens"] += int(row.get("completion_tokens") or 0)
    result["total_tokens"] = result["prompt_tokens"] + result["completion_tokens"]
    return result


def _canonical_roles(store: KnowledgeSpace, units: Any) -> list[str]:
    normalized = {
        store.canonical_unit(str(unit or "").strip()) for unit in (units or [])
    }
    return sorted(unit for unit in normalized if unit)


def _action_log(
    case_id: str,
    stages: list[str],
    status: str,
    *,
    policy_receipts: list[dict[str, Any]] | None = None,
) -> dict[str, Any]:
    events = [
        {"action_id": f"{case_id}:{index + 1:02d}", "stage": stage, "status": "passed"}
        for index, stage in enumerate(stages)
    ]
    events.append({"action_id": f"{case_id}:result", "stage": "result", "status": status})
    return {
        "schema_version": "routing-action-log/1.0",
        "events": events,
        "policy_receipts": list(policy_receipts or []),
    }


_TOPOLOGY_EVENT_SINK: ContextVar[Callable[[dict[str, Any]], None] | None] = ContextVar(
    "pca_topology_event_sink", default=None
)


@contextmanager
def topology_event_sink(sink: Callable[[dict[str, Any]], None] | None):
    """Bind a per-execution event sink without using process-global state."""

    token = _TOPOLOGY_EVENT_SINK.set(sink)
    try:
        yield
    finally:
        _TOPOLOGY_EVENT_SINK.reset(token)


def _emit_topology_event(case_id: str, stage: str, label: str, status: str, **details: Any) -> None:
    event = {
        "case_id": case_id,
        "stage": stage,
        "label": label,
        "status": status,
        "details": details,
    }
    print(
        "RUNTIME_TOPOLOGY " + json.dumps(event, ensure_ascii=False, separators=(",", ":")),
        file=sys.stderr,
        flush=True,
    )
    sink = _TOPOLOGY_EVENT_SINK.get()
    if sink is not None:
        sink(event)


def _apply_official_form_binding(
    packet: dict[str, Any],
    case: dict[str, Any],
    *,
    case_id: str,
    store: Any | None = None,
) -> dict[str, Any]:
    """Project explicit current-form assignments only after scope binding.

    ``official_form_candidates`` is an optional source channel supplied by an
    OA/form adapter.  The adapter may extract a lead/co phrase, but it cannot
    decide which WorkItem the phrase belongs to.  This helper therefore keeps
    the binding receipt visible and mutates the runtime case only when the
    packet has exactly one WorkItem with an exact textual evidence anchor.
    """
    raw_candidates = [
        row for row in case.get("official_form_candidates") or []
        if isinstance(row, dict)
    ]
    candidate_augmentation = augment_form_assignment_candidates(raw_candidates)
    candidates = list(candidate_augmentation.get("candidates") or [])
    receipt = bind_form_candidates_to_packet(
        candidates,
        packet,
        case_id=case_id,
        allow_case_scope=True,
    )
    receipt["candidate_augmentation"] = {
        "original_count": candidate_augmentation.get("original_count", 0),
        "added_count": candidate_augmentation.get("added_count", 0),
        "decision_boundary": candidate_augmentation.get("decision_boundary"),
    }
    packet["official_form_assignment_binding"] = receipt
    if receipt.get("status") not in {"bound", "bound_case_scope"}:
        return receipt

    events = [
        row for row in receipt.get("events") or []
        if isinstance(row, dict)
    ]
    existing_events = [
        row for row in case.get("assignment_events") or []
        if isinstance(row, dict)
    ]
    event_ids = {
        str(row.get("event_id") or "")
        for row in existing_events
        if str(row.get("event_id") or "")
    }
    for event in events:
        event_id = str(event.get("event_id") or "")
        raw_unit = str(event.get("unit") or "").strip()
        if raw_unit and store is not None:
            canonical = str(store.canonical_unit(raw_unit) or "").strip()
            if canonical and canonical != raw_unit:
                event["surface_unit"] = raw_unit
                event["unit"] = canonical
        if event_id and event_id not in event_ids:
            existing_events.append(event)
            event_ids.add(event_id)
    case["assignment_events"] = existing_events

    target_by_id = {
        str(item.get("work_item_id") or ""): item
        for item in packet.get("work_items") or []
        if isinstance(item, dict) and str(item.get("work_item_id") or "")
    }
    event_work_item_ids = {
        str(event.get("work_item_id") or "")
        for event in events
        if str(event.get("work_item_id") or "")
    }
    missing_work_item_ids = sorted(set(event_work_item_ids) - set(target_by_id))
    if missing_work_item_ids:
        receipt["status"] = "binding_rejected"
        receipt.setdefault("diagnostics", []).append({
            "code": "bound_work_item_missing_after_match",
            "work_item_ids": missing_work_item_ids,
        })
        return receipt

    by_item_unit: dict[tuple[str, str], dict[str, Any]] = {}
    for work_item_id, target in target_by_id.items():
        by_item_unit.update({
            (work_item_id, str(actor.get("normalized_unit") or actor.get("unit") or "").strip()): actor
            for actor in target.get("actors") or []
            if isinstance(actor, dict)
            and str(actor.get("normalized_unit") or actor.get("unit") or "").strip()
        })
    for event in events:
        unit = str(event.get("unit") or "").strip()
        role = str(event.get("role") or "").strip()
        work_item_id = str(event.get("work_item_id") or "").strip()
        if not unit or role not in {"lead", "co"}:
            continue
        refs = [{
            "source_ref": event.get("source_ref"),
            "source_type": event.get("source_type"),
            "quote": event.get("quote"),
            "locator": event.get("locator"),
        }]
        target = target_by_id.get(work_item_id)
        if target is None:
            continue
        actor = by_item_unit.get((work_item_id, unit))
        if actor is None:
            actor = {
                "text": unit,
                "normalized_unit": unit,
                "relation_hint": role,
                "identity_only": False,
                "evidence_refs": refs,
            }
            target.setdefault("actors", []).append(actor)
            by_item_unit[(work_item_id, unit)] = actor
        else:
            actor["relation_hint"] = role
            actor["identity_only"] = False
            actor["source_explicit"] = True
            actor.setdefault("evidence_refs", []).extend(
                ref for ref in refs
                if ref not in actor.get("evidence_refs", [])
            )
        actor.update({
            "source_explicit": True,
            "structured_source_fact": True,
            "structured_assignment_scope": "current_document_assignment",
            "structured_source_evidence_grade": "E1",
        })
        for key in ("action", "deliverable"):
            if event.get(key) not in (None, ""):
                actor[key] = event[key]
    return receipt


def _run_case(
    *,
    source_path: Path,
    model: Any,
    co_model: Any | None = None,
    store: KnowledgeSpace,
    threshold: int,
    work_item_route_threshold: int,
    extraction_ir_mode: str | None = None,
    v6_lead_projection: bool = False,
    action_profile_prompt: bool = False,
    fact_snapshot_dir: Path | None = None,
    fact_snapshot_mode: str = "off",
    procedure_qualifier_catalog: dict[str, Any] | None = None,
    procedure_qualifier_mode: str | None = None,
    responsibility_data_plane_mode: str | None = None,
    answer_requires_closed_proof: bool | None = None,
    source_side_candidate_mode: str | None = None,
    source_document_proof_mode: str | None = None,
) -> dict[str, Any]:
    """Execute the bounded runtime chain with a model injected at LLM boundaries."""
    started = time.monotonic()
    case = _read_json(source_path)
    case_id = str(case.get("case_id") or source_path.stem.removesuffix(".source"))
    document = dict(case.get("document") or {})
    primary_text = str((case.get("source_content") or {}).get("primary_text") or "")
    runtime_config = load_runtime_config()
    source_side_config = runtime_config.get("source_side_candidate_projection") or {}
    active_source_side_candidate_mode = str(
        source_side_candidate_mode
        or source_side_config.get("mode")
        or "on"
    ).strip().lower()
    if active_source_side_candidate_mode not in {"off", "shadow", "on"}:
        raise ValueError(
            "source_side_candidate_mode must be 'off', 'shadow' or 'on'"
        )
    source_document_config = runtime_config.get("source_document_proof") or {}
    active_source_document_proof_mode = str(
        source_document_proof_mode
        or source_document_config.get("mode")
        or "shadow"
    ).strip().lower()
    if active_source_document_proof_mode not in {"off", "shadow", "on"}:
        raise ValueError(
            "source_document_proof_mode must be 'off', 'shadow' or 'on'"
        )
    # Source-document proofs for enrichment rows require those rows to be
    # materialized on the packet.  Enabling the proof path therefore promotes
    # the source-side projection from shadow to on for this controlled run;
    # ordinary runs keep the configured shadow behavior unchanged.
    if (
        active_source_document_proof_mode == "on"
        and active_source_side_candidate_mode == "shadow"
    ):
        active_source_side_candidate_mode = "on"
    limits = (runtime_config.get("technical_limits") or {})
    extraction_config = runtime_config.get("responsibility_extraction") or {}
    active_extraction_ir = str(
        extraction_ir_mode or extraction_config.get("production_mode") or "direct_work_item"
    )
    available_extraction_modes = set(
        extraction_config.get("available_modes") or ["direct_work_item"]
    )
    if active_extraction_ir not in available_extraction_modes:
        raise ValueError(
            f"不支持的责任抽取中间表示: {active_extraction_ir}; "
            f"可选值: {sorted(available_extraction_modes)}"
        )
    stages: list[str] = []
    manifest = _file_manifest(case)
    _emit_topology_event(case_id, "01", "来文证据装载", "running", files=len(manifest.get("files") or []))
    selection = _select_files(case, manifest)
    evidence_compilation = _compile_routing_evidence(
        case,
        selection,
        supplemental_max_chars=int(
            limits.get("supplemental_routing_evidence_max_chars") or 0
        ),
    )
    routing_text = str(evidence_compilation.get("text") or primary_text)
    stages.append("select_files")
    _emit_topology_event(
        case_id,
        "01",
        "来文证据装载",
        "passed",
        files=len(manifest.get("files") or []),
        supplemental_records=len(evidence_compilation.get("records") or []),
        compiled_chars=len(routing_text),
    )
    _emit_topology_event(case_id, "02", "初始知识切片", "passed", knowledge_sources=len(_knowledge_sources()))

    _emit_topology_event(case_id, "03", "责任事实抽取", "running")
    fallback_packet = _source_fact_fallback_packet(
        case,
        evidence_compilation,
        store,
        case_id=case_id,
    )
    source_policy = load_runtime_config().get("source_fact_precedence") or {}
    extraction_slice = compile_extraction_slice(
        store,
        routing_text,
        case_id=case_id,
        document_title=str(document.get("title") or ""),
    )
    processing_plan = dict(extraction_slice.get("processing_plan") or {})
    extraction_slice["complexity_routing"] = classify_complexity(
        text=routing_text,
        scene_hints=extraction_slice.get("processing_mode_hints") or {},
        config=runtime_config.get("complexity_routing") or {},
    )
    model_routing_text, model_scope_trace = _apply_model_text_scope(
        routing_text,
        extraction_slice.get("processing_mode_hints") or {},
    )
    review_context = _build_attachment_review_context(
        routing_text,
        extraction_slice.get("processing_mode_hints") or {},
    )
    if review_context:
        extraction_slice["review_context"] = review_context
    if extraction_ir_mode is None:
        processing_mode = str(
            (extraction_slice.get("processing_mode_hints") or {}).get(
                "processing_mode"
            ) or ""
        )
        active_extraction_ir = str(
            (extraction_config.get("mode_by_processing_mode") or {}).get(
                processing_mode
            )
            or active_extraction_ir
        )
        if active_extraction_ir not in available_extraction_modes:
            raise ValueError(
                f"处理模式 {processing_mode} 配置了不支持的责任抽取中间表示: "
                f"{active_extraction_ir}"
            )
    has_preferred_source_facts = _has_preferred_structured_source_facts(
        case,
        source_policy,
    )
    source_bypass_allowed = bool(
        has_preferred_source_facts
        and (
            not source_policy.get("bypass_requires_atomic_work_items", True)
            or _packet_has_atomic_work_items(fallback_packet)
        )
    )
    fact_store = FactSnapshotStore(
        fact_snapshot_dir,
        mode=fact_snapshot_mode,
    )
    model_settings = getattr(model, "settings", {}) or {}
    contract_bundle = getattr(store, "runtime_contract_bundle", {}) or {}
    fact_identity = build_snapshot_identity(
        source_package=case,
        extraction_context={
            "routing_text": routing_text,
            "model_routing_text": model_routing_text,
            "model_scope_trace": model_scope_trace,
            "extraction_slice": extraction_slice,
            "fallback_packet": fallback_packet,
            "source_policy": source_policy,
            "source_bypass_allowed": source_bypass_allowed,
            "technical_limits": {
                key: limits.get(key)
                for key in (
                    "extraction_max_output_tokens",
                    "extraction_focus_segment_limit",
                    "extraction_focus_retry_neighbor_radius",
                    "extraction_chunking",
                )
            },
        },
        knowledge_fingerprint=str(getattr(store, "fingerprint", "") or ""),
        contract_fingerprint=str(
            contract_bundle.get("contract_fingerprint") or ""
        ),
        extractor_fingerprint=hashlib.sha256(
            Path(__file__).read_bytes()
        ).hexdigest(),
        model_identity={
            "provider": model_settings.get("provider") or type(model).__name__,
            "model": model_settings.get("primary_model") or type(model).__name__,
        },
        extraction_ir_mode=active_extraction_ir,
    )
    packet = fact_store.load(fact_identity)
    reused_fact_snapshot = packet is not None
    if packet is None:
        if source_bypass_allowed:
            packet = fallback_packet
            packet.setdefault("extraction_receipt", {}).update({
                "mode": "governed_structured_source_facts",
                "reason": "approved_responsibility_rows_available",
                "llm_extraction_calls": 0,
            })
        else:
            try:
                packet = run_extraction(
                    model, store, extraction_slice, model_routing_text,
                    case_id=case_id,
                    limits=limits,
                    extraction_ir_mode=active_extraction_ir,
                )
            except (ModelError, TruncatedResponseError, OSError) as exc:
                # A current-form assignment is already an authoritative source
                # for this routing decision.  If a very long document makes the
                # extraction call time out after truncation, use that bounded
                # form quote rather than retrying indefinitely.  Other model
                # failures (credentials, malformed configuration, later stages)
                # still fail loudly; this is not a global error suppressor.
                has_form_fallback = any(
                    isinstance(item, dict)
                    and str(item.get("source_fact_kind") or "")
                    == "current_document_form_assignment"
                    for item in fallback_packet.get("work_items") or []
                )
                extraction_failure = (
                    isinstance(exc, TruncatedResponseError)
                    or isinstance(exc, OSError)
                    or "[extract" in str(exc)
                )
                if has_form_fallback and extraction_failure:
                    packet = fallback_packet
                    packet.setdefault("extraction_receipt", {}).update({
                        "mode": "governed_current_form_after_extraction_failure",
                        "reason": type(exc).__name__,
                        "error_summary": str(exc)[:240],
                    })
                elif (
                    isinstance(exc, TruncatedResponseError)
                    and source_policy.get("truncation_fallback")
                    == "governed_source_facts"
                    and fallback_packet.get("work_items")
                ):
                    packet = fallback_packet
                    packet.setdefault("extraction_receipt", {}).update({
                        "mode": "governed_source_facts_after_truncation",
                        "reason": "model_extraction_truncated",
                    })
                else:
                    raise
            if not packet.get("work_items"):
                if fallback_packet.get("work_items"):
                    packet = fallback_packet
            else:
                _merge_governed_source_facts(packet, fallback_packet)
                if has_preferred_source_facts:
                    packet.setdefault("extraction_receipt", {}).update({
                        "structured_source_facts": (
                            "merged_after_semantic_extraction"
                        ),
                        "structured_bypass": (
                            "rejected_incomplete_atomic_slots"
                        ),
                    })
        fact_store.save(fact_identity, packet)
    if fact_store.enabled:
        packet["fact_snapshot_receipt"] = snapshot_receipt(
            fact_identity,
            mode=fact_snapshot_mode,
            reused=reused_fact_snapshot,
        )
    # 责任句法修复需要以当前发文单位为身份锚点。这里提前附加输入事实；
    # 后续再次写入只是保持最终结果协议完整，不改变该值。
    packet["document_sender"] = str(document.get("sender") or "").strip()
    packet["document_title"] = str(document.get("title") or "").strip()
    _attach_document_skeleton(packet, processing_plan)
    structured_row_trace = _merge_inline_responsibility_rows(
        packet,
        case,
        store,
        allowed_file_ids={
            str(row.get("file_id") or "")
            for row in selection.get("files") or []
            if row.get("decision") == "included" and str(row.get("file_id") or "")
        },
    )
    if structured_row_trace:
        packet["structured_responsibility_row_projection"] = structured_row_trace
    source_obligation_actor_trace = _merge_source_obligation_actors(
        packet,
        case,
        store,
        allowed_file_ids={
            str(row.get("file_id") or "")
            for row in selection.get("files") or []
            if row.get("decision") == "included" and str(row.get("file_id") or "")
        },
    )
    if source_obligation_actor_trace:
        packet["source_obligation_actor_projection"] = source_obligation_actor_trace
    current_office_role_trace = _merge_current_office_source_actors(
        packet,
        case,
        store,
        allowed_file_ids={
            str(row.get("file_id") or "")
            for row in selection.get("files") or []
            if row.get("decision") == "included" and str(row.get("file_id") or "")
        },
    )
    if current_office_role_trace:
        packet["current_office_role_projection"] = current_office_role_trace
    collective_source_trace = _merge_explicit_collective_source_actors(
        packet,
        case,
        store,
    )
    if collective_source_trace:
        packet["explicit_collective_source_projection"] = {
            "schema_version": "explicit-collective-source-projection/1.0",
            "count": len(collective_source_trace),
            "actors": collective_source_trace,
            "decision_boundary": (
                "只投影当前源文同一语句中明确命名且带动作/协同谓词的集合主体；"
                "集合主体仍经过协办资格和裁决闸"
            ),
        }
    if active_source_side_candidate_mode in {"shadow", "on"}:
        projection_packet = (
            packet
            if active_source_side_candidate_mode == "on"
            else deepcopy(packet)
        )
        source_side_candidate_trace = _merge_source_side_candidate_evidence(
            projection_packet,
            case,
            store,
        )
        source_side_candidate_trace["mode"] = active_source_side_candidate_mode
        if source_side_candidate_trace.get("status") != "not_available":
            packet["source_side_candidate_projection"] = source_side_candidate_trace
    else:
        packet["source_side_candidate_projection"] = {
            "schema_version": "source-side-candidate-projection/1.0",
            "status": "disabled_by_mode",
            "mode": "off",
            "decision_boundary": "A/B 对照关闭源侧候选投影；不改变其他来源或裁决路径",
        }
    dimension_trace = _project_routing_dimension_sources(
        packet,
        case,
        store,
        allowed_file_ids={
            str(row.get("file_id") or "")
            for row in selection.get("files") or []
            if row.get("decision") == "included" and str(row.get("file_id") or "")
        },
    )
    if dimension_trace:
        packet["routing_dimension_projection"] = dimension_trace
    actor_relation_trace = _enrich_actor_relations(packet, store)
    if actor_relation_trace:
        packet["actor_relation_enrichment"] = actor_relation_trace
    intent_trace = _enrich_missing_intents(
        packet,
        store,
        list((case.get("routing_facts") or {}).get("source_obligations") or []),
    )
    if intent_trace:
        packet["intent_enrichment"] = intent_trace
    scope_trace = _enrich_missing_scopes(packet, store)
    if scope_trace:
        packet["scope_enrichment"] = scope_trace
    review_context_candidates = _augment_attachment_review_candidates(
        packet,
        str(extraction_slice.get("review_context") or ""),
        store,
    )
    if review_context_candidates:
        packet["attachment_review_candidates"] = review_context_candidates
    attachment_input_candidates = _augment_attachment_input_candidates(
        packet,
        evidence_compilation,
        extraction_slice.get("processing_mode_hints") or {},
        store,
    )
    if attachment_input_candidates:
        packet["attachment_input_candidates"] = attachment_input_candidates
    ensure_action_claim_ir(packet)
    # The catalog remains in the immutable runtime artifact.  Only one exact,
    # evidence-backed discriminator may be projected onto each WorkItem; the
    # full catalog is never copied into the model packet or prompt.
    packet["procedure_qualifier_receipt"] = apply_procedure_qualifier(
        packet,
        procedure_qualifier_catalog,
        mode=procedure_qualifier_mode,
    )
    scene_hints = extraction_slice.get("processing_mode_hints") or {}
    packet["processing_mode"] = str(
        scene_hints.get("processing_mode") or ""
    ).strip()
    packet["processing_mode_hints"] = scene_hints
    packet["processing_plan"] = dict(
        extraction_slice.get("processing_plan") or {}
    )
    packet["document_sender"] = str(document.get("sender") or "").strip()
    packet["document_title"] = str(document.get("title") or "").strip()
    packet["model_input_scope"] = model_scope_trace
    scope_gate_trace = _apply_scene_scope_gate(packet, scene_hints)
    if scope_gate_trace.get("status") != "not_applied":
        packet["scene_scope_gate"] = scope_gate_trace
    official_form_binding = _apply_official_form_binding(
        packet,
        case,
        case_id=case_id,
        store=store,
    )
    if official_form_binding.get("status") not in {"no_candidates", "unbound"}:
        _emit_topology_event(
            case_id,
            "03c",
            "当前公文表单分派绑定",
            "passed"
            if official_form_binding.get("status") in {"bound", "bound_case_scope"}
            else "review",
            binding_status=official_form_binding.get("status"),
            events=len(official_form_binding.get("events") or []),
            diagnostics=len(official_form_binding.get("diagnostics") or []),
        )
    # CurrentResponsibilityCall must be compiled after the scene scope gate:
    # the gate may remove attachment/background WorkItems, and calls must never
    # survive for an item that no longer enters adjudication.  The generic
    # local-clause compiler runs first; the activated scene compiler may then
    # add deterministic calls or closed qualification requests, never roles.
    current_responsibility_calls = compile_current_responsibility_calls(
        packet, store
    )
    source_local_call_count = len(current_responsibility_calls)
    processing_mode_responsibility_trace = compile_processing_mode_responsibility_inputs(
        packet,
        store,
        document_text=routing_text,
    )
    if current_responsibility_calls or processing_mode_responsibility_trace.get(
        "status"
    ) == "compiled":
        packet["current_responsibility_call_compilation"] = {
            "schema_version": "current-responsibility-call-runtime/1.1",
            "count": len(packet.get("current_responsibility_calls") or []),
            "source_local_count": source_local_call_count,
            "processing_mode_compiler_id": processing_mode_responsibility_trace.get("compiler_id"),
            "qualification_request_count": len(
                packet.get("current_responsibility_qualification_requests") or []
            ),
            "boundary": (
                "只建立当前主体、动作与局部证据的调用关系，不产生主办协办结论"
            ),
        }
    # 场景范围闸可能剔除只属于附件审阅或上级范围的 WorkItem。复杂度与
    # 责任组必须基于最终进入裁决的事项计算，否则会留下指向已剔除事项的
    # 悬空责任组。
    complexity_routing = apply_complexity_route(
        packet,
        text=routing_text,
        scene_hints=scene_hints,
        config=runtime_config.get("complexity_routing") or {},
    )
    stages.append("extract")
    packet_violations = _validate_packet(packet, routing_text, store)
    if packet_violations:
        packet.setdefault("validation_violations", []).extend(packet_violations)
    _emit_topology_event(
        case_id,
        "03",
        "责任事实抽取",
        "passed",
        extraction_ir_mode=active_extraction_ir,
        action_claims=len(packet.get("action_claims") or []),
        work_items=len(packet.get("work_items") or []),
        complexity_lane=complexity_routing.get("lane"),
        responsibility_groups=len(packet.get("responsibility_groups") or []),
        overflow_work_items=len(complexity_routing.get("overflow_work_item_ids") or []),
    )
    _emit_topology_event(
        case_id,
        "03b",
        "复杂事项分流与责任组聚合",
        "review" if complexity_routing.get("overflow_work_item_ids") else "passed",
        lane=complexity_routing.get("lane"),
        groups=len(packet.get("responsibility_groups") or []),
        work_items=len(packet.get("work_items") or []),
        overflow_work_items=len(complexity_routing.get("overflow_work_item_ids") or []),
        preservation=complexity_routing.get("preservation"),
    )
    stages.append("complexity_route")
    _emit_topology_event(case_id, "04", "工作项知识编译", "running")
    rules = DiscriminationRules.load(store.data_dir)
    recall_limit = int(limits.get("candidate_recall_limit") or 24)
    lead_ledgers = build_ledgers(
        store, packet, rules,
        recall_limit=recall_limit,
        role="lead",
        document_text=routing_text,
        document_title=str(document.get("title") or ""),
    )
    # The bounded qualifier runs only for scene-compiler requests whose
    # WorkItem has no eligible lead candidate.  It can select only units that
    # already exist in the provisional ledger and returns neutral E2 current
    # responsibility calls, never lead/co answers.  If it adds calls, rebuild
    # the lead ledger so normal qualification and adjudication consume them.
    provisional_detail = collect_responsibility_detail(store, lead_ledgers)
    qualification_config = (
        runtime_config.get("current_responsibility_qualification") or {}
    )
    qualification_trace: dict[str, Any] = {
        "schema_version": "bounded-current-responsibility-qualification/1.0",
        "status": "disabled",
        "accepted_call_count": 0,
    }
    if qualification_config.get("enabled"):
        # A closed deterministic proof is stronger than semantic qualification.
        # Evaluate it on the provisional ledger before calling the qualifier so
        # the model never re-qualifies an already proven WorkItem.
        _, provisional_candidate_index = build_adjudication_wire(
            lead_ledgers, role="lead"
        )
        provisional_work_items = {
            str(item.get("work_item_id") or ""): item
            for item in packet.get("work_items") or []
            if str(item.get("work_item_id") or "")
        }
        provisional_proof_plan = plan_function_adjudication(
            provisional_candidate_index,
            role="lead",
            rules=store.rules,
            work_item_ids=list(provisional_work_items),
            work_items=provisional_work_items,
            reasoning_rules=(
                store.responsibility_ontology.get("本体推理规则") or {}
            ),
        )
        proof_locked_work_items = set(
            (provisional_proof_plan.get("locked_lead_by_work_item") or {}).keys()
        )
        all_qualification_requests = list(
            packet.get("current_responsibility_qualification_requests") or []
        )
        skipped_proven_requests = [
            row for row in all_qualification_requests
            if str(row.get("work_item_id") or "") in proof_locked_work_items
        ]
        packet["current_responsibility_qualification_requests"] = [
            row for row in all_qualification_requests
            if str(row.get("work_item_id") or "") not in proof_locked_work_items
        ]
        _emit_topology_event(
            case_id, "04b", "当前责任资格补全", "running"
        )
        try:
            qualification_trace = qualify_current_responsibility_requests(
                model,
                packet,
                lead_ledgers,
                provisional_detail,
                max_candidates_per_request=int(
                    qualification_config.get("max_candidates_per_request") or 8
                ),
                max_selected_units_per_request=int(
                    qualification_config.get("max_selected_units_per_request") or 3
                ),
                max_tokens=int(
                    qualification_config.get("max_output_tokens") or 4000
                ),
                authority_proof_policy=(
                    qualification_config.get("authority_proof_qualification")
                    or {}
                ),
                lead_role_policy=(store.rules.get("角色语义边界") or {}).get(
                    "主办"
                ) or {},
                collective_units=set(
                    ((store.rules.get("占位符集合") or {}).get("集合") or {})
                ),
            )
        except (ModelError, TruncatedResponseError) as exc:
            qualification_trace = {
                "schema_version": (
                    "bounded-current-responsibility-qualification/1.0"
                ),
                "status": "model_failed",
                "accepted_call_count": 0,
                "error_type": type(exc).__name__,
                "error": str(exc),
                "decision_boundary": (
                    "资格补全失败时保持原候选台账，不伪造当前责任调用"
                ),
            }
            packet["bounded_current_responsibility_qualification"] = (
                qualification_trace
            )
        finally:
            packet["current_responsibility_qualification_requests"] = (
                all_qualification_requests
            )
        qualification_trace["skipped_by_deterministic_proof"] = len(
            skipped_proven_requests
        )
        qualification_trace["proof_locked_work_item_ids"] = sorted(
            proof_locked_work_items
        )
        if int(qualification_trace.get("accepted_call_count") or 0) > 0:
            lead_ledgers = build_ledgers(
                store,
                packet,
                rules,
                recall_limit=recall_limit,
                role="lead",
                document_text=routing_text,
                document_title=str(document.get("title") or ""),
            )
        _emit_topology_event(
            case_id,
            "04b",
            "当前责任资格补全",
            (
                "passed"
                if qualification_trace.get("status")
                in {"completed", "not_called"}
                else "review"
            ),
            requests=int(qualification_trace.get("request_count") or 0),
            runnable=int(qualification_trace.get("runnable_count") or 0),
            accepted_calls=int(
                qualification_trace.get("accepted_call_count") or 0
            ),
        )
    generated_co_ledgers: list[dict[str, Any]] = []
    generated_co_ledgers_by_work_item: dict[str, dict[str, Any]] = {}

    def compile_co_ledgers(_lead_units: set[str]) -> list[dict[str, Any]]:
        batch_ledgers = build_ledgers(
            store,
            packet,
            rules,
            recall_limit=recall_limit,
            role="co",
            document_text=routing_text,
            document_title=str(document.get("title") or ""),
        )
        for ledger in batch_ledgers:
            work_item_id = str(ledger.get("work_item_id") or "")
            if work_item_id:
                generated_co_ledgers_by_work_item[work_item_id] = ledger
        generated_co_ledgers[:] = list(generated_co_ledgers_by_work_item.values())
        return list(generated_co_ledgers)

    _emit_topology_event(case_id, "04", "工作项知识编译", "passed", work_items=len(packet.get("work_items") or []))
    _emit_topology_event(
        case_id, "05", "主办责任证据台账编译", "passed",
        lead_rows=sum(len(row.get("rows") or []) for row in lead_ledgers),
    )
    detail = collect_responsibility_detail(store, lead_ledgers)
    # 协办职责明细在主办冻结后才会用到。这里提供 runtime 内部的
    # 完整证据索引，候选召回仍由 compile_co_ledgers 延迟执行。
    detail.update({
        responsibility_id: {
            "单位简称": record.get("单位简称"),
            "职责原文": record.get("职责原文"),
            "能力用途": semantic_projection(record)["能力用途"],
            "权限性质": semantic_projection(record)["权限性质"],
            "是否有效": bool(record.get("是否有效")),
            "锚点": record.get("锚点"),
        }
        for responsibility_id, record in store.responsibility_by_id.items()
        if responsibility_id not in detail
    })
    _emit_topology_event(case_id, "06", "主办确认", "running")
    route_config = runtime_config.get("complexity_routing") or {}
    configured_batch_size = int(route_config.get("adjudication_batch_size") or 0)
    effective_work_item_route_threshold = int(work_item_route_threshold or 0)
    if (
        complexity_routing.get("lane") in {"mixed", "complex"}
        and configured_batch_size > 0
    ):
        effective_work_item_route_threshold = (
            min(effective_work_item_route_threshold, configured_batch_size)
            if effective_work_item_route_threshold > 0
            else configured_batch_size
        )
    co_adjudication_model = co_model or model
    decision = run_adjudication(
        model, packet, lead_ledgers, detail, case_id=case_id,
        space=store,
        co_client=co_adjudication_model,
        co_ledger_factory=compile_co_ledgers,
        max_tokens=int(limits.get("adjudication_max_output_tokens") or 12000),
        prompt_nonpassing_candidates_per_work_item=int(
            limits.get("adjudication_prompt_nonpassing_candidates_per_work_item")
            or 0
        ),
        prompt_co_nonpassing_candidates_per_work_item=int(
            limits.get("adjudication_prompt_co_nonpassing_candidates_per_work_item")
            or limits.get("adjudication_prompt_nonpassing_candidates_per_work_item")
            or 0
        ),
        work_item_route_threshold=effective_work_item_route_threshold,
        function_first=(runtime_config.get("ontology_reasoning") or {}).get(
            "function_first"
        ),
        action_profile_prompt=action_profile_prompt,
    )
    # 首次主办为空时，允许一个封闭的补救分支重新检查已有当前责任证据。
    # 该分支不检索、不创建单位，只能选择台账/层级对口中已存在的候选；
    # 有候选才调用模型，空台账保持空主办。
    empty_lead_config = runtime_config.get("empty_lead_resolution") or {}
    if empty_lead_config.get("enabled") and not decision.get("lead_units"):
        _emit_topology_event(case_id, "06b", "空主办封闭复核", "running")
        try:
            empty_resolution = resolve_empty_lead(
                model,
                packet,
                lead_ledgers,
                {
                    "title": document.get("title"),
                    "sender": document.get("sender"),
                    "processing_plan": packet.get("processing_plan") or {},
                },
                max_candidates=int(empty_lead_config.get("max_candidates") or 16),
                max_tokens=int(empty_lead_config.get("max_output_tokens") or 1400),
            )
            qualify_selected_empty_lead_candidates(
                lead_ledgers, empty_resolution
            )
            decision = apply_empty_lead_resolution(decision, empty_resolution)
            _emit_topology_event(
                case_id,
                "06b",
                "空主办封闭复核",
                "passed" if empty_resolution.get("status") in {"confirmed", "no_candidate"} else "review",
                selected=len(empty_resolution.get("selected_candidate_ids") or []),
                model_called=bool(empty_resolution.get("model_called")),
            )
        except (ModelError, TruncatedResponseError) as exc:
            decision["empty_lead_resolution"] = {
                "schema_version": "empty-lead-resolution-runtime/1.0",
                "status": "model_failed",
                "selected_candidate_ids": [],
                "no_lead": False,
                "model_called": True,
                "error_type": type(exc).__name__,
                "error": str(exc),
                "decision_boundary": "补救失败保持首次主办结果，不伪造角色",
            }
            _emit_topology_event(case_id, "06b", "空主办封闭复核", "review", model_called=True)

    # Empty-lead recovery is a bounded *selection* over the existing lead
    # ledger.  It used to finish the case immediately, which meant a valid
    # recovered lead never opened the co phase.  Re-enter the same adjudicator
    # with a wire-level lead replay and the real co model.  The replay cannot
    # invent a unit; it only selects the exact WorkItem/unit pairs just chosen
    # by the closed recovery contract.  Dispatch remains blocked because the
    # recovered claim is still marked ``suggested``.
    empty_lead_selected_pairs = {
        (
            str(row.get("work_item_id") or ""),
            str(row.get("unit") or ""),
        )
        for row in (decision.get("lead_confirmation") or {}).get("decisions") or []
        if isinstance(row, dict)
        and row.get("role") == "lead"
        and str(row.get("work_item_id") or "")
        and str(row.get("unit") or "")
    }
    co_phase_before_empty_retry = decision.get("co_confirmation") or {}
    co_was_blocked_by_empty_lead = any(
        isinstance(row, dict)
        and str(row.get("reason") or "") == "lead_not_confirmed"
        for row in co_phase_before_empty_retry.get("unresolved") or []
    )
    co_retry_trace: dict[str, Any] = {
        "status": "not_needed",
        "selected_pairs": len(empty_lead_selected_pairs),
        "model_lead_replay": False,
        "model_co_call": False,
    }
    if empty_lead_selected_pairs and co_was_blocked_by_empty_lead:
        prior_decision = decision
        prior_lead_phase = deepcopy(prior_decision.get("lead_confirmation") or {})
        prior_lead_decisions = [
            row for row in prior_lead_phase.get("decisions") or []
            if isinstance(row, dict) and row.get("role") == "lead"
        ]
        replay_client = _LeadReplayClient(model, empty_lead_selected_pairs)
        retry_decision = run_adjudication(
            replay_client,
            packet,
            lead_ledgers,
            detail,
            space=store,
            case_id=case_id,
            max_tokens=int(limits.get("adjudication_max_output_tokens") or 12000),
            verbose=False,
            co_client=co_adjudication_model,
            co_ledger_factory=compile_co_ledgers,
            prompt_nonpassing_candidates_per_work_item=int(
                limits.get("adjudication_prompt_nonpassing_candidates_per_work_item")
                or 0
            ),
            prompt_co_nonpassing_candidates_per_work_item=int(
                limits.get("adjudication_prompt_co_nonpassing_candidates_per_work_item")
                or limits.get("adjudication_prompt_nonpassing_candidates_per_work_item")
                or 0
            ),
            work_item_route_threshold=effective_work_item_route_threshold,
            # The lead set is already selected by the bounded recovery.  Do
            # not run a second function-first lead pass or let it alter that
            # selection; the co branch still uses the normal model+ledger path.
            function_first={"enabled": False},
            action_profile_prompt=action_profile_prompt,
        )
        retry_co_phase = retry_decision.get("co_confirmation") or {}
        retry_co_decisions = [
            row for row in retry_co_phase.get("decisions") or []
            if isinstance(row, dict) and row.get("role") in {"co", "review"}
        ]
        retry_decision["lead_confirmation"] = prior_lead_phase
        retry_decision["lead_units"] = list(prior_decision.get("lead_units") or [])
        retry_decision["confirmed_lead_units"] = list(
            prior_decision.get("confirmed_lead_units") or []
        )
        retry_decision["suggested_lead_units"] = list(
            prior_decision.get("suggested_lead_units") or []
        )
        retry_decision["decisions"] = [*prior_lead_decisions, *retry_co_decisions]
        retry_decision["unresolved"] = [
            *(prior_lead_phase.get("unresolved") or []),
            *(retry_co_phase.get("unresolved") or []),
        ]
        if prior_decision.get("empty_lead_resolution"):
            retry_decision["empty_lead_resolution"] = deepcopy(
                prior_decision["empty_lead_resolution"]
            )
        if prior_decision.get("function_adjudication"):
            retry_decision["function_adjudication"] = deepcopy(
                prior_decision["function_adjudication"]
            )
        retry_decision["co_retry_after_empty_lead"] = {
            "status": "completed",
            "selected_pairs": len(empty_lead_selected_pairs),
            "model_lead_replay": True,
            "model_co_call": True,
            "co_status": str(retry_co_phase.get("status") or "pending"),
        }
        decision = retry_decision
        co_retry_trace = dict(decision["co_retry_after_empty_lead"])
    stages.append("adjudicate_lead")
    co_started = (
        str(
            (decision.get("lead_confirmation") or {}).get("status") or "pending"
        ) == "confirmed"
        or co_retry_trace.get("status") == "completed"
    )
    if co_started:
        stages.append("adjudicate_co")
    co_ledgers = list(generated_co_ledgers)
    ledgers = [*lead_ledgers, *co_ledgers]
    if v6_lead_projection:
        decision = apply_v6_lead_projection(
            decision, packet, lead_ledgers, store
        )
    decision = apply_co_release_policy(
        decision,
        packet,
        ledgers,
        getattr(store, "role_solver_policy", {}),
        runtime_config.get("co_release_policy") or {},
    )
    stages.append("co_policy_release")
    decision = enforce_explicit_e1_completeness(decision, ledgers)
    decision_violations = validate_decision(
        decision,
        ledgers,
        store,
        work_items=list(packet.get("work_items") or []),
    )
    decision = _demote_violating_claims(decision, decision_violations)
    decision = apply_completion_gate(decision, ledgers)
    role_view_violations = enforce_role_result_invariants(decision)
    if role_view_violations:
        decision_violations.extend(role_view_violations)
    matrix_violations = _compile_responsibility_matrix(
        decision,
        packet,
        ledgers,
        runtime_config,
    )
    if matrix_violations:
        decision_violations.extend(matrix_violations)
    projection_config = runtime_config.get("document_role_projection") or {}
    projection_enabled = bool(projection_config.get("enabled"))
    projection_includes_semantic = bool(
        projection_config.get("include_semantic_suggestions")
    )
    projection_status = "disabled"
    confirmed_lead_units_for_projection = sorted({
        str(row.get("unit") or "").strip()
        for row in decision.get("decisions") or []
        if isinstance(row, dict)
        and row.get("role") == "lead"
        and row.get("confirmation_status") == "confirmed"
        and str(row.get("decision_source") or "")
        in {"deterministic_proof", "deterministic_function"}
        and str(row.get("unit") or "").strip()
    })
    recommended_lead_units_for_projection = sorted({
        str(row.get("unit") or "").strip()
        for row in decision.get("decisions") or []
        if isinstance(row, dict)
        and row.get("role") == "lead"
        and (
            (
                row.get("confirmation_status") == "confirmed"
                and str(row.get("decision_source") or "")
                in {"deterministic_proof", "deterministic_function"}
            )
            or (
                projection_includes_semantic
                and row.get("confirmation_status") == "suggested"
                and str(row.get("decision_source") or "").startswith(
                    "llm_adjudication"
                )
            )
        )
        and str(row.get("unit") or "").strip()
    })
    projection_trigger_units = (
        recommended_lead_units_for_projection
        if projection_includes_semantic
        else confirmed_lead_units_for_projection
    )
    if (
        projection_enabled
        and len(projection_trigger_units) > 1
    ):
        _emit_topology_event(
            case_id,
            "07b",
            "文档角色投影",
            "running",
            work_item_leads=len(decision.get("lead_units") or []),
        )
        try:
            deterministic_proof_units = set(confirmed_lead_units_for_projection)
            # A deterministic proof closes a *WorkItem* role, not automatically
            # the document-level overall lead.  In a mixed/multi-item document,
            # a local proof (for example the traffic authority for one
            # transport subtask) must remain in the WorkItem audit trail while
            # the document projector is allowed to demote it to document co or
            # suppress it from the overall lead view.  Protecting every proof
            # here made the projection fail-safe into a union and leaked local
            # leads into the document result.  A single-WorkItem document has
            # no such projection boundary, so its proof remains immutable.
            if len(packet.get("work_items") or []) > 1:
                deterministic_proof_units = set()
            projection = apply_semantic_projection(
                decision=decision,
                packet=packet,
                client=model,
                max_tokens=int(projection_config.get("max_output_tokens") or 2400),
                projection_policy=projection_config,
                protected_units=deterministic_proof_units,
                include_semantic_suggestions=projection_includes_semantic,
            )
        except (ModelError, TruncatedResponseError) as exc:
            projection = {
                "schema_version": "document-role-projection-runtime/1.0",
                "status": "review",
                "document_lead_units": list(decision.get("lead_units") or []),
                "suppressed_work_item_leads": [],
                "document_co_additions": [],
                "basis": [],
                "error": str(exc),
                "can_auto_submit": False,
            }
        decision["document_role_projection"] = projection
        projection_status = str(projection.get("status") or "review")
        if projection_status == "confirmed":
            document_leads = sorted({
                str(unit).strip()
                for unit in projection.get("document_lead_units") or []
                if str(unit).strip()
            })
            work_item_leads = list(decision.get("lead_units") or [])
            work_item_co = list(decision.get("co_units") or [])
            projected_co_additions = {
                str(unit).strip()
                for unit in projection.get("document_co_additions") or []
                if str(unit).strip()
            }
            decision["work_item_role_union"] = {
                "lead_units": work_item_leads,
                "co_units": work_item_co,
            }
            decision["lead_units"] = document_leads
            decision["co_units"] = sorted(
                (set(work_item_co) | projected_co_additions)
                - set(document_leads)
            )
            decision["co_units"], document_co_collapses = (
                collapse_document_projection_co_units(
                    decision["co_units"], store, packet
                )
            )
            projection["collective_co_collapses"] = document_co_collapses
            lead_phase = decision.get("lead_confirmation") or {}
            lead_phase["work_item_lead_units"] = work_item_leads
            lead_phase["lead_units"] = document_leads
            co_phase = decision.get("co_confirmation") or {}
            co_phase["work_item_co_units"] = work_item_co
            co_phase["co_units"] = list(decision["co_units"])
        else:
            decision["status"] = "pending"
        _emit_topology_event(
            case_id,
            "07b",
            "文档角色投影",
            "passed" if projection_status == "confirmed" else "review",
            document_leads=len(decision.get("lead_units") or []),
            suppressed=len(projection.get("suppressed_work_item_leads") or []),
        )
    decision = apply_co_release_document_view(decision)
    # Responsibility Data Plane: compile current OA/document assignments and
    # closed authority-function executions into an auditable proof ledger.
    # Shadow is the default so this new source channel can be measured against
    # the existing routing path before it is allowed to gate dispatch.
    data_plane_config = runtime_config.get("responsibility_data_plane") or {}
    active_data_plane_mode = str(
        responsibility_data_plane_mode
        or data_plane_config.get("mode")
        or "shadow"
    ).strip().lower()
    if active_data_plane_mode not in {"shadow", "active"}:
        raise ValueError(
            "不支持的责任数据平面模式: %s（可选 shadow/active）"
            % active_data_plane_mode
        )
    active_requires_closed_proof = (
        bool(data_plane_config.get("answer_requires_closed_proof"))
        if answer_requires_closed_proof is None
        else bool(answer_requires_closed_proof)
    )
    responsibility_data_plane = build_responsibility_data_plane(
        packet,
        case,
        ledgers,
        decision,
        mode=active_data_plane_mode,
    ) if data_plane_config.get("enabled", True) else {
        "schema_version": "responsibility-data-plane/1.0",
        "mode": "disabled",
        "gold_loaded": False,
        "proofs": [],
        "gaps": [],
        "conflicts": [],
        "coverage": {},
        "decision_boundary": "责任数据平面未启用",
    }
    assignment_projection = {"status": "shadow", "added": [], "overridden": []}
    if responsibility_data_plane.get("mode") == "active":
        assignment_projection = project_assignment_proofs_to_decision(
            decision,
            responsibility_data_plane,
            packet,
        )
        if assignment_projection.get("status") == "applied":
            # The projection is a deterministic source overlay.  Recompute
            # the presentation unions, but keep unresolved model claims in
            # the audit trail and let the closed-proof gate decide dispatch.
            _refresh_confirmation_views(decision)
            decision_violations.extend(
                enforce_role_result_invariants(decision)
            )
    source_document_projection = {
        "status": "shadow",
        "added": [],
        "overridden": [],
        "proof_count": 0,
    }
    if (
        active_data_plane_mode == "active"
        and active_source_document_proof_mode == "on"
    ):
        source_document_projection = project_source_document_proofs_to_decision(
            decision,
            responsibility_data_plane,
            packet,
        )
        if source_document_projection.get("status") == "applied":
            _refresh_confirmation_views(decision)
            decision_violations.extend(
                enforce_role_result_invariants(decision)
            )
    decision["assignment_projection"] = assignment_projection
    decision["source_document_projection"] = source_document_projection
    # Source adapters may add deterministic RoleClaims after the ordinary
    # validation pass.  Canonicalize those claims before composing summaries
    # and prediction views; keep the surface spelling in ``unit_as_written``.
    normalize_decision_units(decision, store)
    responsibility_data_plane_violations: list[dict[str, Any]] = []
    if (
        responsibility_data_plane.get("mode") == "active"
        and active_requires_closed_proof
    ):
        responsibility_data_plane_violations = [
            *demote_unbacked_generic_co_claims(decision, responsibility_data_plane),
            *enforce_closed_proof_gate(decision, responsibility_data_plane),
        ]
        if responsibility_data_plane_violations:
            _refresh_confirmation_views(decision)
            # A claim can remain a semantic lead/co suggestion while the
            # proof gate makes the case non-dispatchable.  Preserve that
            # distinction explicitly instead of allowing a confirmed phase
            # status to survive with an empty automatic result.
            decision["status"] = "pending"
            decision["responsibility_data_plane_gate"] = {
                "status": "blocked",
                "violations": responsibility_data_plane_violations,
            }
    else:
        decision["responsibility_data_plane_gate"] = {
            "status": "shadow",
            "violations": [],
        }
    # The closed-proof gate may refresh confirmation views when it blocks a
    # claim.  Normalize once more at the public boundary so that this
    # recovery path cannot reintroduce surface spellings after the earlier
    # source-projection normalization.
    normalize_decision_units(decision, store)
    decision["responsibility_data_plane"] = responsibility_data_plane
    decision["responsibility_data_plane_config"] = {
        "mode": active_data_plane_mode,
        "answer_requires_closed_proof": active_requires_closed_proof,
        "source": "call_override" if responsibility_data_plane_mode is not None or answer_requires_closed_proof is not None else "runtime_config",
    }
    if packet_violations:
        decision_violations.extend(packet_violations)
    if responsibility_data_plane_violations:
        decision_violations.extend(responsibility_data_plane_violations)
    blocking_decision_violations = blocking_validation_violations(
        decision_violations
    )
    if blocking_decision_violations:
        decision["status"] = "pending"
    if any(claim.get("role") == "review" for claim in decision.get("decisions") or []):
        decision["status"] = "pending"
    lead_status = str((decision.get("lead_confirmation") or {}).get("status") or "pending")
    co_status = str((decision.get("co_confirmation") or {}).get("status") or "pending")
    _emit_topology_event(
        case_id, "06", "主办确认",
        "passed" if lead_status == "confirmed" else "review",
        leads=len(decision.get("lead_units") or []),
    )
    _emit_topology_event(
        case_id, "07", "协办确认",
        "passed" if co_status == "confirmed" else "blocked" if not co_started else "review",
        co_units=len(decision.get("co_units") or []),
    )
    _emit_topology_event(
        case_id,
        "08",
        "证据链校验",
        "passed" if not blocking_decision_violations else "review",
        violations=len(decision_violations),
        blocking_violations=len(blocking_decision_violations),
    )
    _emit_topology_event(case_id, "09", "拟办摘要生成", "running")
    summary = compose_summary(
        case_id=case_id,
        decision=decision,
        packet=packet,
        space=store,
        document=document,
    )
    stages.append("summary")
    summary_violations = _validate_summary(summary, decision)
    all_violations = decision_violations + summary_violations
    # 摘要是裁决结果的确定性投影。即使展示层自校验发现问题，也不得反向改写
    # 主办/协办业务状态；业务阻断只由责任事实和责任裁决违规决定。
    status = str(decision.get("status") or "pending")
    if blocking_decision_violations and status == "confirmed":
        status = "pending"
    decision["status"] = status
    work_item_role_views = derive_role_views(decision)
    role_views = apply_document_role_view(decision, work_item_role_views)
    # Keep the WorkItem-level automatic view separately.  The document view
    # may suppress a local subtask lead, but it must never erase that proof
    # from the audit trail or confuse the two scopes.
    decision["work_item_auto_result"] = dict(
        work_item_role_views["auto_result"]
    )
    decision["document_auto_result"] = dict(role_views["auto_result"])
    projection = decision.get("document_role_projection") or {}
    if isinstance(projection, dict) and str(
        projection.get("status") or ""
    ).strip() == "confirmed":
        decision["auto_result_scope"] = (
            "document_projected_from_confirmed_work_items"
        )
    else:
        decision["auto_result_scope"] = "work_item_union"
    # Keep the two views explicit in the runtime result.  The recommendation
    # may contain model suggestions; the automatic result never may.
    decision["auto_result"] = role_views["auto_result"]
    decision["recommendation"] = role_views["recommendation"]
    decision["suggested_result"] = role_views["suggested"]
    _emit_topology_event(
        case_id,
        "09",
        "拟办摘要生成",
        "passed" if not summary_violations else "review",
        violations=len(summary_violations),
    )
    # The evaluator and downstream dispatch consume only deterministic
    # confirmations.  LLM suggestions remain available in recommendation for
    # the review UI and are never silently promoted to an automatic route.
    # An active, closed current-assignment source is authoritative for the
    # prediction view.  Shadow and source-only runs retain the configured
    # recommendation view so A/B comparisons remain apples-to-apples.
    proof_projection_applied = (
        assignment_projection.get("status") == "applied"
        or source_document_projection.get("status") == "applied"
    )
    if responsibility_data_plane.get("mode") == "active" and proof_projection_applied:
        prediction = _overlay_current_form_prediction(
            role_views["auto_result"],
            packet,
        )
    else:
        prediction = select_prediction_view(role_views, runtime_config)
    recommendation = dict(role_views["recommendation"])
    prediction_view_name = (
        "proof_confirmed_only"
        if (
            responsibility_data_plane.get("mode") == "active"
            and proof_projection_applied
        )
        else "recommendation" if prediction == recommendation else "proof_confirmed_only"
    )
    extraction_and_lead_usage = getattr(model, "usage", {})
    co_usage = getattr(co_adjudication_model, "usage", {})
    usage = (
        dict(extraction_and_lead_usage)
        if co_adjudication_model is model
        else _merge_usage([extraction_and_lead_usage, co_usage])
    )
    work_item_views = []
    packet_items = {
        str(item.get("work_item_id") or ""): item
        for item in packet.get("work_items") or []
        if isinstance(item, dict)
    }
    for work_item_id, item in packet_items.items():
        lead_ledger = next(
            (row for row in lead_ledgers if row.get("work_item_id") == work_item_id),
            None,
        )
        co_ledger = next(
            (row for row in co_ledgers if row.get("work_item_id") == work_item_id),
            None,
        )
        work_item_views.append({
            "work_item_id": work_item_id,
            "responsibility_group_id": item.get("responsibility_group_id"),
            "responsibility_group_status": item.get("responsibility_group_status"),
            "obligation_text": item.get("obligation_text"),
            "matched_concepts": item.get("matched_concepts") or {},
            "evidence_refs": item.get("evidence_refs") or [],
            "lead_candidate_count": len((lead_ledger or {}).get("rows") or []),
            "co_candidate_count": len((co_ledger or {}).get("rows") or []),
            "lead_responsibility_ledger": lead_ledger,
            "co_responsibility_ledger": co_ledger,
        })
    model_result = {
        "schema_version": "routing-result-runtime/1.0",
        "case_id": case_id,
        "document_snapshot": {"title": document.get("title"), "sender": document.get("sender"), "primary_text": primary_text},
        "file_selection": selection,
        "file_manifest": manifest,
        "routing_evidence_compilation": {
            key: value
            for key, value in evidence_compilation.items()
            if key != "text"
        },
        "responsibility_evidence": packet,
        "processing_plan": processing_plan,
        "extraction_ir_mode": active_extraction_ir,
        "complexity_routing": packet.get("complexity_routing") or {},
        "responsibility_groups": packet.get("responsibility_groups") or [],
        "knowledge_runtime": {
            "knowledge_revisions": store.revisions,
            "knowledge_fingerprint": store.fingerprint,
            "authority_function_status": dict(
                getattr(store, "authority_function_status", {})
            ),
            "knowledge_sources": _knowledge_sources(),
            "work_items": work_item_views,
        },
        "responsibility_ledgers": ledgers,
        "responsibility_data_plane": responsibility_data_plane,
        "source_document_projection": source_document_projection,
        "lead_responsibility_ledgers": lead_ledgers,
        "co_responsibility_ledgers": co_ledgers,
        "routing_decision": decision,
        "responsibility_matrix": decision.get("responsibility_matrix") or {},
        "work_item_role_matrix": decision.get("work_item_role_matrix") or {},
        "same_work_item_lead_check": decision.get("same_work_item_lead_check") or {},
        "co_policy_release": decision.get("co_policy_release") or {},
        "routing_summary": summary,
        "auto_result": dict(role_views["auto_result"]),
        "recommendation": recommendation,
        "suggested_result": dict(role_views["suggested"]),
        "prediction_view": prediction_view_name,
        "action_log": _action_log(
            case_id,
            stages,
            status,
            policy_receipts=[{
                "policy": "co_release_policy",
                "revision": str(
                    (decision.get("co_policy_release") or {}).get("revision") or ""
                ),
                "mode": str(
                    (decision.get("co_policy_release") or {}).get("mode") or ""
                ),
                "status": str(
                    (decision.get("co_policy_release") or {}).get("status") or ""
                ),
                "lead_zero_drift": bool(
                    (decision.get("co_policy_release") or {}).get("lead_zero_drift")
                ),
            }],
        ),
        "validation_violations": all_violations,
        "role_view_invariants": decision.get("role_view_invariants") or {
            "passed": not role_view_violations,
            "violations": role_view_violations,
        },
        "trace": {
            "knowledge_fingerprint": store.fingerprint,
            "registry_revisions": store.revisions,
            "authority_function_status": dict(
                getattr(store, "authority_function_status", {})
            ),
            "extraction_ir_mode": active_extraction_ir,
            "source_side_candidate_mode": active_source_side_candidate_mode,
            "source_document_proof_mode": active_source_document_proof_mode,
            "v6_lead_projection": bool(v6_lead_projection),
            "action_profile_prompt": bool(action_profile_prompt),
            "stage_models": {
                "extraction": (getattr(model, "settings", {}) or {}).get("primary_model"),
                "lead_adjudication": (getattr(model, "settings", {}) or {}).get("primary_model"),
                "co_adjudication": (
                    (getattr(co_adjudication_model, "settings", {}) or {}).get("primary_model")
                ),
            },
            "stage_usage": {
                "extraction_and_lead": extraction_and_lead_usage,
                "co": co_usage,
            },
        },
        "v6_projection_audit": decision.get("v6_projection_audit") or [],
        "status": status,
        "can_auto_submit": False,
    }
    return {
        "case_id": case_id,
        "title": str(document.get("title") or ""),
        "status": status,
        "prediction": prediction,
        "prediction_view": prediction_view_name,
        "recommendation": recommendation,
        "auto_result": dict(role_views["auto_result"]),
        "model_result": model_result,
        "usage": _merge_usage([usage]),
        "latency_seconds": round(time.monotonic() - started, 3),
        "prompt_leakage_audit": {"passed": True, "forbidden_paths": []},
    }


run_case = _run_case
canonical_roles = _canonical_roles
merge_usage = _merge_usage


def _demote_violating_claims(
    decision: dict[str, Any],
    violations: list[dict[str, Any]],
) -> dict[str, Any]:
    """把硬契约失败的 RoleClaim 降为 review，并重算文档级并集。

    语义声明、词面绑定和分数差异仅作为 warning 留痕，Python 不得据此
    推翻裁决 Skill 的业务角色。硬错误只降为 review，不补新单位。
    """
    blocking = blocking_validation_violations(violations)
    offending = {
        (v.get("work_item_id"), v.get("unit"))
        for v in blocking
        if v.get("unit")
    }
    if not offending:
        return decision

    for claim in decision.get("decisions") or []:
        key = (claim.get("work_item_id"), claim.get("unit"))
        if key in offending and claim.get("role") in ("lead", "co"):
            previous_role = str(claim.get("role"))
            claim["role"] = "review"
            claim["demoted_by_runtime"] = "证据链校验失败，已降为 review"
            claim["role_before_demotion"] = previous_role

    _refresh_confirmation_views(decision)
    return decision


def _refresh_confirmation_views(decision: dict[str, Any]) -> None:
    """由实际 RoleClaim 重算两个阶段和顶层视图。"""
    claims = [
        row for row in decision.get("decisions") or [] if isinstance(row, dict)
    ]
    lead_units = sorted({
        str(row.get("unit")) for row in claims if row.get("role") == "lead"
    })
    co_units = sorted({
        str(row.get("unit")) for row in claims if row.get("role") == "co"
    })
    decision["lead_units"] = lead_units
    decision["co_units"] = co_units

    lead_phase = decision.get("lead_confirmation")
    if isinstance(lead_phase, dict):
        lead_phase["lead_units"] = lead_units
        if (
            (not lead_units and lead_phase.get("resolution") != "confirmed_empty")
            or lead_phase.get("unresolved")
            or any(row.get("role") == "review" for row in lead_phase.get("decisions") or [])
        ):
            lead_phase["status"] = "pending"
            lead_phase["resolution"] = "pending"

    co_phase = decision.get("co_confirmation")
    if isinstance(co_phase, dict):
        co_phase["co_units"] = co_units
        if (
            co_phase.get("unresolved")
            or any(row.get("role") == "review" for row in co_phase.get("decisions") or [])
        ):
            co_phase["status"] = "pending"

    lead_status = str((lead_phase or {}).get("status") or "pending")
    co_status = str((co_phase or {}).get("status") or "pending")
    if (
        lead_status != "confirmed"
        or co_status != "confirmed"
        or decision.get("unresolved")
        or any(row.get("role") == "review" for row in claims)
    ):
        decision["status"] = "pending"


def _compile_responsibility_matrix(
    decision: dict[str, Any],
    packet: dict[str, Any],
    ledgers: list[dict[str, Any]],
    runtime_config: dict[str, Any] | None = None,
) -> list[dict[str, Any]]:
    """在裁决后编译事项责任矩阵，并按配置执行安全边界。

    ``shadow`` 是默认发布模式：矩阵、违规和按事项聚合都会写入运行结果，
    但不改变推荐结果。切换为 ``active`` 只启用四类结构性保护，不会凭矩阵
    生成新的单位或角色。
    """
    policy = (runtime_config or {}).get("responsibility_matrix") or {}
    if policy.get("enabled") is False:
        decision["responsibility_matrix"] = {
            "schema_version": "responsibility-matrix-runtime/1.0",
            "status": "disabled",
            "rows": [],
        }
        decision["work_item_role_matrix"] = {
            "schema_version": "responsibility-matrix-aggregation/1.0",
            "work_item_assignments": [],
            "document_union": {"lead_units": [], "co_units": []},
            "aggregation_rule": "disabled",
        }
        return []

    work_items = list(packet.get("work_items") or [])
    matrix = build_responsibility_matrix(decision, work_items, ledgers)
    violations = validate_responsibility_matrix(matrix)
    # 多主办二次检查只生成审计台账，不能在没有核心交付物证明时
    # 擅自把共同主办改成协办。active guard 仍只处理结构性违规。
    multi_lead_policy = (runtime_config or {}).get("same_work_item_lead_check") or {}
    if multi_lead_policy.get("enabled", True):
        decision["same_work_item_lead_check"] = analyze_same_work_item_leads(
            decision, ledgers
        )
    else:
        decision["same_work_item_lead_check"] = {
            "schema_version": "same-work-item-lead-check/1.0",
            "status": "disabled",
            "trigger_count": 0,
            "checks": [],
        }
    mode = str(policy.get("mode") or "shadow").strip().lower()
    if mode not in {"shadow", "active"}:
        mode = "shadow"
    decision = apply_matrix_guard(
        decision, matrix, violations, mode=mode
    )
    if mode == "active" and violations:
        _refresh_confirmation_views(decision)
        # Guard 可能已把角色降为 review，重新编译以保证矩阵与 RoleClaim 同步。
        matrix = build_responsibility_matrix(decision, work_items, ledgers)
        decision["responsibility_matrix"] = matrix
    decision["work_item_role_matrix"] = aggregate_matrix_roles(matrix, work_items)
    decision["responsibility_matrix"]["mode"] = mode
    # shadow 必须是观察，不得把新矩阵的诊断误当成旧链路的阻断违规。
    # 违规仍完整保存在 decision.responsibility_matrix_validation 中。
    return violations if mode == "active" else []


def derive_role_views(decision: dict[str, Any]) -> dict[str, dict[str, list[str]]]:
    """Separate authoritative routing from the model recommendation.

    ``lead_units``/``co_units`` remain the presentation union used by the
    trace and summary views.  They may contain LLM ``suggested`` claims and
    therefore must not be used as an automatic dispatch result.  The strict
    automatic view is derived only from RoleClaims explicitly marked
    ``confirmation_status=confirmed``.
    """
    claims = [
        row for row in decision.get("decisions") or []
        if isinstance(row, dict)
    ]

    def units(role: str, status: str | None = None) -> list[str]:
        return sorted({
            str(row.get("unit") or "").strip()
            for row in claims
            if row.get("role") == role
            and (status is None or row.get("confirmation_status") == status)
            and str(row.get("unit") or "").strip()
        })

    return {
        "auto_result": {
            "lead_units": units("lead", "confirmed"),
            "co_units": units("co", "confirmed"),
        },
        "recommendation": {
            "lead_units": units("lead"),
            "co_units": units("co"),
        },
        "suggested": {
            "lead_units": units("lead", "suggested"),
            "co_units": units("co", "suggested"),
        },
    }


def select_prediction_view(
    role_views: dict[str, dict[str, list[str]]],
    runtime_config: dict[str, Any] | None = None,
) -> dict[str, list[str]]:
    """选择评测/拟办建议视图，同时保留严格自动视图。

    多路裁决架构把本体证明、原文明示、法定职责、机制和组织关系
    作为并列候选路由。``recommendation`` 是这些路由经主办/协办
    模型裁决后的建议结果；``auto_result`` 只包含确定性证明结果，
    供发布闸和自动分发使用。两者不能混成一个指标。
    """
    policy = (
        (runtime_config or {}).get("ontology_reasoning") or {}
    ).get("multi_route_adjudication") or {}
    if (
        bool(policy.get("enabled"))
        and str(policy.get("prediction_view") or "") == "recommendation"
    ):
        return dict(role_views.get("recommendation") or {})
    return dict(role_views.get("auto_result") or {})


def _overlay_current_form_prediction(
    automatic_view: Mapping[str, Any],
    packet: Mapping[str, Any],
) -> dict[str, list[str]]:
    """Use explicitly bound current-form roles for their declared role only.

    A current handling form is a source assignment, not a model suggestion.
    When the form adapter has bound it to WorkItems, its lead/co units are the
    authoritative route for that role.  Roles without a bound form assignment
    retain the ordinary proof-confirmed view.  The full model decision and
    evidence remain in the audit payload; this projection only prevents extra
    model-confirmed units from competing with an explicit form assignment.
    """
    result = {
        "lead_units": sorted({
            str(value).strip()
            for value in (automatic_view.get("lead_units") or [])
            if str(value).strip()
        }),
        "co_units": sorted({
            str(value).strip()
            for value in (automatic_view.get("co_units") or [])
            if str(value).strip()
        }),
    }
    receipt = packet.get("official_form_assignment_binding")
    if not isinstance(receipt, Mapping) or str(receipt.get("status") or "") not in {
        "bound",
        "bound_case_scope",
    }:
        return result
    form_units: dict[str, set[str]] = {"lead": set(), "co": set()}
    form_quotes: list[str] = []
    for event in receipt.get("events") or []:
        if not isinstance(event, Mapping):
            continue
        role = str(event.get("role") or "").strip()
        unit = str(event.get("unit") or "").strip()
        if role in form_units and unit:
            form_units[role].add(unit)
        quote = str(event.get("quote") or "").strip()
        if quote:
            form_quotes.append(quote)
    for role, field in (("lead", "lead_units"), ("co", "co_units")):
        if form_units[role]:
            result[field] = sorted(form_units[role])
    # A bound transfer note that names only a lead and contains no coordination
    # verb is a single-unit route.  Do not retain an unrelated model co
    # suggestion; this is source precedence, not a new unit inference.
    if form_units["lead"] and not form_units["co"] and form_quotes:
        if not any(re.search(r"会同|配合|协办|协同", quote) for quote in form_quotes):
            result["co_units"] = []
    # The public document route is a disjoint dispatch list: when one unit is
    # explicitly lead on any WorkItem, do not emit it again as document-level
    # co.  The WorkItem matrix still retains the local co claim for audit; this
    # only removes an ambiguous duplicate from the final routing union.
    if result["lead_units"] and result["co_units"]:
        result["co_units"] = sorted(
            set(result["co_units"]) - set(result["lead_units"])
        )
    return result


def apply_document_role_view(
    decision: dict[str, Any],
    role_views: dict[str, dict[str, list[str]]],
) -> dict[str, dict[str, list[str]]]:
    """Consume a confirmed document projection in its declared role scope.

    WorkItem RoleClaims remain the authoritative, auditable facts.  A
    deterministic projection may narrow ``auto_result``.  A projection whose
    input explicitly included semantic suggestions may narrow only the review
    ``recommendation``; it must never promote those suggestions into the
    automatic result.  In both cases the projection can only preserve or
    suppress units from its source view.

    A review projection deliberately leaves the strict WorkItem view intact;
    the caller still carries ``status=pending`` and ``can_auto_submit=false``.
    """
    projection = decision.get("document_role_projection")
    if not isinstance(projection, dict):
        return role_views
    if str(projection.get("status") or "").strip() != "confirmed":
        return role_views

    projected_leads = sorted({
        str(unit).strip()
        for unit in decision.get("lead_units") or []
        if str(unit).strip()
    })
    projected_co = sorted({
        str(unit).strip()
        for unit in decision.get("co_units") or []
        if str(unit).strip()
    })
    projected = dict(role_views)
    projection_scope = str(projection.get("projection_scope") or "").strip()
    if projection_scope == "closed_recommendation_subset":
        source = role_views.get("recommendation") or {
            "lead_units": [],
            "co_units": [],
        }
        source_leads = set(source.get("lead_units") or [])
        source_units = source_leads | set(source.get("co_units") or [])
        if (
            not set(projected_leads).issubset(source_leads)
            or not set(projected_leads + projected_co).issubset(source_units)
        ):
            return role_views
        projected["recommendation"] = {
            "lead_units": projected_leads,
            "co_units": sorted(set(projected_co) - set(projected_leads)),
        }
        auto = role_views.get("auto_result") or {
            "lead_units": [],
            "co_units": [],
        }
        projected["suggested"] = {
            "lead_units": sorted(
                set(projected_leads) - set(auto.get("lead_units") or [])
            ),
            "co_units": sorted(
                (set(projected_co) - set(projected_leads))
                - set(auto.get("co_units") or [])
            ),
        }
        return projected

    work_item_auto = role_views.get("auto_result") or {
        "lead_units": [],
        "co_units": [],
    }
    allowed_units = set(work_item_auto.get("lead_units") or []) | set(
        work_item_auto.get("co_units") or []
    )
    if not set(projected_leads + projected_co).issubset(allowed_units):
        return role_views
    projected["auto_result"] = {
        "lead_units": projected_leads,
        "co_units": projected_co,
    }
    return projected


_DETERMINISTIC_CONFIRMATION_SOURCES = frozenset({
    "deterministic_proof",
    "deterministic_function",
})


def enforce_role_result_invariants(decision: dict[str, Any]) -> list[dict[str, Any]]:
    """Enforce the runtime boundary between proof and semantic suggestion.

    The model protocol is allowed to *suggest* a role, but it cannot promote
    itself to ``confirmed``.  Only the function-first executors are trusted to
    produce an automatic role claim.  This is deliberately a small runtime
    safety invariant; it does not decide business responsibility or add a new
    candidate.

    The function mutates only the RoleClaim status/role when a claim violates
    the boundary, then refreshes the phase and document views.  All violations
    are returned for audit and remain visible in the result.
    """
    violations: list[dict[str, Any]] = []
    claims = [
        row for row in decision.get("decisions") or []
        if isinstance(row, dict)
    ]
    for claim in claims:
        role = str(claim.get("role") or "")
        if role not in {"lead", "co"}:
            continue
        work_item_id = str(claim.get("work_item_id") or "").strip()
        unit = str(claim.get("unit") or "").strip()
        status = str(claim.get("confirmation_status") or "").strip()
        source = str(claim.get("decision_source") or "").strip()
        if status == "confirmed" and source not in _DETERMINISTIC_CONFIRMATION_SOURCES:
            violations.append({
                "code": "model_cannot_confirm_role",
                "work_item_id": work_item_id,
                "unit": unit,
                "role": role,
                "decision_source": source,
                "detail": "语义模型声明不得进入自动确认结果",
            })
            claim["confirmation_status"] = "suggested"
            claim["invariant_demoted"] = "model_cannot_confirm_role"
            continue
        if status != "confirmed":
            continue
        missing: list[str] = []
        if not work_item_id:
            missing.append("work_item_id")
        if not unit:
            missing.append("unit")
        if not (
            claim.get("evidence_refs")
            or claim.get("responsibility_ids")
            or claim.get("current_responsibility_claim")
        ):
            missing.append("evidence_binding")
        if missing:
            violations.append({
                "code": "confirmed_role_missing_binding",
                "work_item_id": work_item_id,
                "unit": unit,
                "role": role,
                "missing": missing,
                "detail": "自动确认必须绑定事项、单位和责任证据",
            })
            claim["role"] = "review"
            claim["confirmation_status"] = "review"
            claim["invariant_demoted"] = "confirmed_role_missing_binding"

    if violations:
        _refresh_confirmation_views(decision)
        decision["status"] = "pending"
    decision["role_view_invariants"] = {
        "passed": not violations,
        "violations": violations,
        "automatic_sources": sorted(_DETERMINISTIC_CONFIRMATION_SOURCES),
        "boundary": "confirmed仅允许确定性证明或确定性函数；模型只能suggested",
    }
    return violations


def route_document(
    document_text: str,
    *,
    case_id: str = "case-001",
    data_dir: Path = DATA_DIR,
    provider: str | None = None,
    model: str | None = None,
    co_model: str | None = None,
    config: dict[str, Any] | None = None,
    verbose: bool = False,
    extraction_ir_mode: str | None = None,
    v6_lead_projection: bool = False,
    action_profile_prompt: bool = False,
    document_package: dict[str, Any] | None = None,
) -> dict[str, Any]:
    """跑完整链路，返回 RoutingResult。

    Args:
        document_text: 来文正文
        document_package: 完整来文包（包含 title 等元数据），用于办理模式识别
        其他参数保持不变
    """
    runtime_config = config or load_runtime_config()
    limits = runtime_config["technical_limits"]
    space = KnowledgeSpace(data_dir)

    rules = DiscriminationRules.load(data_dir)
    client = OpenAICompatClient(
        env_path=ENV_PATH, provider=provider, model=model
    )
    co_client = (
        client
        if not co_model or co_model == client.settings["primary_model"]
        else OpenAICompatClient(
            env_path=ENV_PATH, provider=provider, model=co_model
        )
    )
    if co_client is not client and co_model:
        # 生产路径显式指定协办模型时同样禁止静默回退，保持运行轨迹可审计。
        co_client.settings["models"] = [co_model]

    package_document = (document_package or {}).get("document") or {}
    extraction_slice = compile_extraction_slice(
        space,
        document_text,
        case_id=case_id,
        document_title=str(package_document.get("title") or ""),
    )
    processing_plan = dict(extraction_slice.get("processing_plan") or {})
    extraction_slice["complexity_routing"] = classify_complexity(
        text=document_text,
        scene_hints=extraction_slice.get("processing_mode_hints") or {},
        config=runtime_config.get("complexity_routing") or {},
    )
    packet = run_extraction(
        client,
        space,
        extraction_slice,
        document_text,
        case_id=case_id,
        limits=limits,
        verbose=verbose,
        extraction_ir_mode=(
            extraction_ir_mode
            or (runtime_config.get("responsibility_extraction") or {}).get(
                "production_mode"
            )
            or "direct_work_item"
        ),
    )
    _attach_document_skeleton(packet, processing_plan)
    ensure_action_claim_ir(packet)
    complexity_routing = apply_complexity_route(
        packet,
        text=document_text,
        scene_hints=extraction_slice.get("processing_mode_hints") or {},
        config=runtime_config.get("complexity_routing") or {},
    )
    lead_ledgers = build_ledgers(
        space,
        packet,
        rules,
        recall_limit=int(limits["candidate_recall_limit"]),
        role="lead",
        document_text=document_text,
    )
    generated_co_ledgers: list[dict[str, Any]] = []

    def compile_co_ledgers(_lead_units: set[str]) -> list[dict[str, Any]]:
        generated_co_ledgers[:] = build_ledgers(
            space,
            packet,
            rules,
            recall_limit=int(limits["candidate_recall_limit"]),
            role="co",
            document_text=document_text,
        )
        return generated_co_ledgers

    detail = {
        responsibility_id: {
            "单位简称": record.get("单位简称"),
            "职责原文": record.get("职责原文"),
            "能力用途": semantic_projection(record)["能力用途"],
            "权限性质": semantic_projection(record)["权限性质"],
            "是否有效": bool(record.get("是否有效")),
            "锚点": record.get("锚点"),
        }
        for responsibility_id, record in space.responsibility_by_id.items()
    }
    candidate_count = sum(len(led.get("rows") or []) for led in lead_ledgers)
    route_config = runtime_config.get("complexity_routing") or {}
    configured_batch_size = int(route_config.get("adjudication_batch_size") or 0)
    work_item_route_threshold = configured_batch_size
    decision = run_adjudication(
        client,
        packet,
        lead_ledgers,
        detail,
        space=space,
        co_client=co_client,
        co_ledger_factory=compile_co_ledgers,
        case_id=case_id,
        max_tokens=None,
        verbose=verbose,
        prompt_nonpassing_candidates_per_work_item=int(
            limits.get("adjudication_prompt_nonpassing_candidates_per_work_item")
            or 0
        ),
        prompt_co_nonpassing_candidates_per_work_item=int(
            limits.get("adjudication_prompt_co_nonpassing_candidates_per_work_item")
            or limits.get("adjudication_prompt_nonpassing_candidates_per_work_item")
            or 0
        ),
        work_item_route_threshold=work_item_route_threshold,
        function_first=(runtime_config.get("ontology_reasoning") or {}).get(
            "function_first"
        ),
        action_profile_prompt=action_profile_prompt,
    )
    co_ledgers = list(generated_co_ledgers)
    ledgers = [*lead_ledgers, *co_ledgers]
    if v6_lead_projection:
        decision = apply_v6_lead_projection(
            decision, packet, lead_ledgers, space
        )
    decision = apply_co_release_policy(
        decision,
        packet,
        ledgers,
        getattr(space, "role_solver_policy", {}),
        runtime_config.get("co_release_policy") or {},
    )
    decision = enforce_explicit_e1_completeness(decision, ledgers)
    violations = validate_decision(
        decision,
        ledgers,
        space,
        work_items=list(packet.get("work_items") or []),
    )
    decision = _demote_violating_claims(decision, violations)
    decision = apply_completion_gate(decision, ledgers)
    matrix_violations = _compile_responsibility_matrix(
        decision,
        packet,
        ledgers,
        runtime_config,
    )
    if matrix_violations:
        violations.extend(matrix_violations)
    decision = apply_co_release_document_view(decision)

    has_review = any(
        c.get("role") == "review" for c in decision.get("decisions") or []
    )
    status = str(decision.get("status") or "pending")
    if violations or has_review:
        status = "pending"

    return {
        "schema_version": "routing-result-runtime/1.0",
        "case_id": case_id,
        "status": status,
        "lead_units": decision.get("lead_units") or [],
        "co_units": decision.get("co_units") or [],
        "lead_confirmation": decision.get("lead_confirmation") or {},
        "co_confirmation": decision.get("co_confirmation") or {},
        "decisions": decision.get("decisions") or [],
        "responsibility_matrix": decision.get("responsibility_matrix") or {},
        "work_item_role_matrix": decision.get("work_item_role_matrix") or {},
        "same_work_item_lead_check": decision.get("same_work_item_lead_check") or {},
        "co_policy_release": decision.get("co_policy_release") or {},
        "responsibility_ledgers": ledgers,
        "lead_responsibility_ledgers": lead_ledgers,
        "co_responsibility_ledgers": co_ledgers,
        "unresolved": decision.get("unresolved") or [],
        "validation_violations": violations,
        "knowledge_versions": space.revisions,
        "knowledge_fingerprint": space.fingerprint,
        "complexity_routing": complexity_routing,
        "responsibility_groups": packet.get("responsibility_groups") or [],
        "model": {
            "provider": client.settings["provider"],
            "primary_model": client.settings["primary_model"],
            "co_adjudication_model": co_client.settings["primary_model"],
            "usage": (
                client.usage
                if co_client is client
                else _merge_usage([client.usage, co_client.usage])
            ),
            "stage_usage": {
                "extraction_and_lead": client.usage,
                "co": co_client.usage,
            },
        },
        "responsibility_evidence": packet,
        "processing_plan": processing_plan,
        "v6_projection_audit": decision.get("v6_projection_audit") or [],
        "trace": {"v6_lead_projection": bool(v6_lead_projection)},
        "can_auto_submit": False,
    }


def _main() -> int:
    import argparse

    parser = argparse.ArgumentParser(description="runtime 拟办路由")
    parser.add_argument("--doc", type=Path, required=True, help="来文文本文件")
    parser.add_argument("--case-id", default="case-001")
    parser.add_argument("--provider", help="sensenova（默认）或 ark")
    parser.add_argument("--model", help="临时指定模型")
    parser.add_argument("--out", type=Path, help="结果写入路径")
    parser.add_argument(
        "--quiet", action="store_true", help="关掉逐次调用进度输出"
    )
    args = parser.parse_args()

    document_text = args.doc.read_text(encoding="utf-8")
    try:
        result = route_document(
            document_text,
            case_id=args.case_id,
            provider=args.provider,
            model=args.model,
            verbose=not args.quiet,
        )
    except ModelError as exc:
        print(f"模型调用失败: {exc}")
        return 1

    print(f"case_id:  {result['case_id']}")
    print(f"status:   {result['status']}")
    print(f"model:    {result['model']['primary_model']} "
          f"(calls={result['model']['usage']['calls']}, "
          f"tokens={result['model']['usage']['completion_tokens']})")
    print(f"主办:      {result['lead_units']}")
    print(f"协办:      {result['co_units']}")
    if result["validation_violations"]:
        print(f"校验违规 {len(result['validation_violations'])} 条:")
        for violation in result["validation_violations"][:6]:
            print(f"  - [{violation['rule']}] {violation.get('unit') or ''} "
                  f"{violation['detail'][:90]}")
    for claim in result["decisions"]:
        marker = " (降级)" if claim.get("demoted_by_runtime") else ""
        print(f"  {claim.get('role','?'):9s} {str(claim.get('unit')):14s}{marker}")
    if args.out:
        args.out.write_text(
            json.dumps(result, ensure_ascii=False, indent=1), encoding="utf-8"
        )
        print(f"结果已写入 {args.out}")
    return 0


if __name__ == "__main__":
    raise SystemExit(_main())
