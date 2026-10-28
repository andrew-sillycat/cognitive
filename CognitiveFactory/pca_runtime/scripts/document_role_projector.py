#!/usr/bin/env python3
"""Project WorkItem role claims into document-level routing roles.

The projector never creates a role.  It can only preserve or suppress an
already confirmed WorkItem lead in the document presentation layer.  Every
suppressed claim remains available in the WorkItem audit trail.
"""

from __future__ import annotations

import hashlib
import json
from typing import Any


DOCUMENT_ROLE_PROJECTION_SYSTEM = """你是福田两办公文拟办的文档角色投影器。

逐 WorkItem 主办已经确认。你只能判断哪些逐事项主办应进入整份来文的拟办主办集合，
不得新增单位、不得修改逐事项角色。未进入文档主办的逐事项主办仍保留其事项责任，
并由确定性聚合器投影为文档协办；你不需要另行判断协办。

判断顺序：
1. 原文明示对整份来文、整组交办或最终汇总交付承担牵头、统筹、主办、正式报送责任；
2. 对文档核心结果拥有法定最终决定、总体实施或正式汇总责任；
3. 先读取 document.single_document_delivery 与 mixed_multi_item_candidate：
   - single_document_delivery=true 表示本次只有一个最终答复、报送或阅办交付，
     confirmed 必须只选择一个 document_overall 候选；
   - mixed_multi_item_candidate=true 只是“可能存在多事项”的输入提示，不等于所有逐事项
     主办都必须保留；仍须区分文档总牵头与真正独立的顶层责任事项；
   - 不论 mixed_multi_item_candidate 是否为 true，只要多个 WorkItem 分别产生不同的、
     可独立验收或正式答复的当前结果，且不存在覆盖整份来文的唯一总牵头，可用
     independent_core_matter 保留这些事项的主办；
   - 如果多个 WorkItem 只是同一最终交付的步骤、审核、资金保障或执行子任务，通常只
     保留一个 document_overall；但如果同一核心事项必须并行
     完成两个或以上互不替代的法定许可、审批或验收程序，且每个候选分别拥有其中一项
     当前必要程序的决定权，并且候选的 parallel_mandatory_procedure_eligible=true，
     才可以把这些候选标为 parallel_mandatory_procedure 并共同保留。
     一般专业意见、资金保障、材料输入和执行子任务不属于这种例外；
   - 为推进同一工程而办理的施工许可、专业审查或局部建设执行属于程序子任务，除非
     文档核心诉求就是该项许可，或输入已有程序依赖证明，否则不得标为
     independent_core_matter；
   - 协调机制成员、副召集单位和联合执法参与单位不因机制身份成为文档总主办；应优先
     识别对核心监管对象负总责的主管单位；
   - 项目指挥部、领导小组或协调机制的会议纪要中，承担某个具体项目建设执行的单位
     通常只负责局部事项；对整份纪要和项目群负统筹责任的机制主管单位优先作为
     document_overall，除非原文明确存在多个互不隶属的顶层交付；
4. 只负责资金审核、专业审核、必要输入、局部设施或某个执行子任务的单位，不因其在
   局部 WorkItem 为主办而自动成为文档主办；其逐事项主办仍完整保留；
   只有 document.core_request 本身就是预算审批、资金拨付或法定审核时，这类单位才
   能成为 document_overall；
   但当前置法定许可未完成会直接阻断后续法定许可，来文为打通整条办理链而请求协调时，
   前后两个许可决定机关都属于 parallel_mandatory_procedure，不得把后续许可机关当成
   一般专业审核或可省略子任务；
5. 发文单位、联合署名顺序、候选数量、WorkItem 数量、分数和检索排名都不是文档主办依据；
   输入中的 governed_document_owner_signals 是已发布知识或确定性当前证明的压缩标识：
   - topic_owner_rule 表示该单位是当前主题的已发布主管，若核心对象与主题一致，是
     document_overall 强证据；协调机制副召集、成员身份不得覆盖它；
   - mechanism_owner 表示已发布协调机制主管，可用于识别机制总牵头；
   - issuer_counterpart 只表示发文机关的区级对口，不能单独定主办；只有同时存在
     deterministic_current_proof，且当前责任覆盖整份来文核心结果时才可作为总牵头证据；
   - deterministic_current_proof 只证明一个具体 WorkItem，仍需判断是否覆盖文档核心结果；
   对领导批示落实所阅材料，source_authority_alignment 只用于区分材料主名称机关与括号内
   牌子：主名称行政主管机关对材料治理主题负总责时优先成为 document_overall；括号内牌子
   对应的服务机构只承担具体服务执行时，不与行政主管机关并列为文档主办；
6. 无法用输入中的当前责任声明和原文证据区分时，status=review，保留全部候选。

严格输出 JSON，不要解释文字：
{
  "status": "confirmed|review",
  "selected_candidate_ids": ["DP001"],
  "basis": [
    {
      "candidate_id": "DP001",
      "responsibility_scope": "document_overall|independent_core_matter|parallel_mandatory_procedure",
      "reason": "不超过60字"
    }
  ]
}
"""


DOCUMENT_ROLE_SINGLE_RETRY_SYSTEM = """你是福田两办公文拟办的文档总主办复核器。

上一次投影非法声称了并行法定程序，但输入没有任何已发布的程序依赖证明。
你只能从原候选中选择一个对整份来文核心请求、最终交付或正式汇总负总责的单位。
不得新增单位，不得按署名顺序、事项数量、分数或检索排名判断；资金保障、专业审核、
必要输入和局部执行不能因为重要而升为文档总主办。无法区分时输出review。

严格输出JSON：
{
  "status": "confirmed|review",
  "selected_candidate_ids": ["DP001"],
  "basis": [{
    "candidate_id": "DP001",
    "responsibility_scope": "document_overall",
    "reason": "不超过60字"
  }]
}
"""


def _text(value: Any) -> str:
    return str(value or "").strip()


def _compact_component(values: Any, *, limit: int = 6) -> list[str]:
    result: list[str] = []
    for value in values or []:
        if isinstance(value, dict):
            text = _text(value.get("text") or value.get("name"))
        else:
            text = _text(value)
        if text and text not in result:
            result.append(text)
        if len(result) >= limit:
            break
    return result


def _evidence_excerpt(
    evidence_refs: Any,
    claim: dict[str, Any],
    *,
    max_chars: int = 360,
) -> list[dict[str, str]]:
    """Keep a bounded source excerpt around the claimed action/object.

    Runtime RoleClaims sometimes retain a whole source segment.  Sending that
    segment again would turn the projection call into another long-document
    adjudication.  This function only compresses the presentation; locators
    and the complete RoleClaim remain in the runtime audit trail.
    """
    anchors = [
        _text(claim.get("action")),
        _text(claim.get("object")),
        _text(claim.get("deliverable")),
    ]
    result: list[dict[str, str]] = []
    for row in evidence_refs or []:
        if not isinstance(row, dict):
            continue
        quote = _text(row.get("quote"))
        locator = _text(row.get("locator"))
        if not quote:
            continue
        hit = next((quote.find(value) for value in anchors if value and value in quote), -1)
        if hit >= 0:
            radius = max_chars // 2
            start = max(0, hit - radius)
            end = min(len(quote), start + max_chars)
            start = max(0, end - max_chars)
            excerpt = quote[start:end]
        else:
            excerpt = quote[:max_chars]
        candidate = {"locator": locator, "quote": excerpt}
        if candidate not in result:
            result.append(candidate)
        if len(result) >= 2:
            break
    return result


def compile_semantic_projection_input(
    *,
    decision: dict[str, Any],
    packet: dict[str, Any],
    projection_policy: dict[str, Any] | None = None,
    include_semantic_suggestions: bool = False,
) -> dict[str, Any]:
    """Compile a small closed-world choice set from confirmed WorkItem leads."""
    work_items = {
        _text(row.get("work_item_id")): row
        for row in packet.get("work_items") or []
        if isinstance(row, dict) and _text(row.get("work_item_id"))
    }
    grouped: dict[str, list[dict[str, Any]]] = {}
    for row in decision.get("decisions") or []:
        if not isinstance(row, dict) or row.get("role") != "lead":
            continue
        # The projection is a document-level view of an already confirmed
        # WorkItem role.  A semantic/model suggestion must never be promoted
        # by this second LLM call.  Keep the source restriction here (rather
        # than trusting the caller) so every projection invocation has the
        # same proof boundary.
        deterministic = (
            row.get("confirmation_status") == "confirmed"
            and str(row.get("decision_source") or "")
            in {"deterministic_proof", "deterministic_function"}
        )
        semantic_suggestion = (
            include_semantic_suggestions
            and row.get("confirmation_status") == "suggested"
            and str(row.get("decision_source") or "").startswith(
                "llm_adjudication"
            )
        )
        if not deterministic and not semantic_suggestion:
            continue
        unit = _text(row.get("unit"))
        work_item_id = _text(row.get("work_item_id"))
        if not unit or not work_item_id:
            continue
        item = work_items.get(work_item_id) or {}
        current_claim = (
            row.get("current_responsibility_claim")
            if isinstance(row.get("current_responsibility_claim"), dict)
            else {}
        )
        grouped.setdefault(unit, []).append({
            "work_item_id": work_item_id,
            "obligation_text": _text(item.get("obligation_text"))[:420],
            "actions": _compact_component(item.get("actions")),
            "objects": _compact_component(item.get("objects")),
            "deliverables": _compact_component(item.get("deliverables")),
            "current_responsibility_claim": {
                key: current_claim.get(key)
                for key in (
                    "basis", "action", "object", "deliverable", "duty",
                    "jurisdiction_match",
                )
                if current_claim.get(key) not in (None, "", [])
            },
            "reasoning_steps": [
                _text(value)[:80]
                for value in row.get("reasoning_steps") or []
                if _text(value)
            ][:2],
            "responsibility_ids": [
                _text(value)
                for value in row.get("responsibility_ids") or []
                if _text(value)
            ][:10],
            "decision_source": _text(row.get("decision_source")),
            "confirmation_status": _text(row.get("confirmation_status")),
            "evidence": _evidence_excerpt(
                row.get("evidence_refs"), current_claim
            ),
        })

    source_authority_by_unit: dict[str, list[dict[str, Any]]] = {}
    for row in packet.get("processing_mode_source_authority_candidates") or []:
        if not isinstance(row, dict) or not _text(row.get("unit")):
            continue
        source_authority_by_unit.setdefault(
            _text(row.get("unit")), []
        ).append({
            key: row.get(key)
            for key in (
                "source_surface", "mention_kind", "relation_id",
                "decision_boundary",
            )
            if row.get(key) not in (None, "", [])
        })

    calls_by_work_item_unit: dict[tuple[str, str], list[dict[str, Any]]] = {}
    for call in packet.get("current_responsibility_calls") or []:
        if not isinstance(call, dict):
            continue
        key = (_text(call.get("work_item_id")), _text(call.get("unit")))
        if not all(key):
            continue
        calls_by_work_item_unit.setdefault(key, []).append({
            "source_mode": _text(call.get("source_mode")),
            "actions": _compact_component(call.get("actions")),
            "objects": _compact_component(call.get("objects")),
            "deliverables": _compact_component(call.get("deliverables")),
            "procedure_dependency": (
                dict(call.get("procedure_dependency") or {})
                if isinstance(call.get("procedure_dependency"), dict)
                else None
            ),
            "qualification_basis": _text(call.get("qualification_basis"))[:240],
            "authority_proof": {
                proof_key: (call.get("authority_proof") or {}).get(proof_key)
                for proof_key in (
                    "authority", "matched_objects", "object_match", "source_id",
                )
                if (call.get("authority_proof") or {}).get(proof_key)
                not in (None, "", [])
            },
        })

    candidates: list[dict[str, Any]] = []
    candidate_index: dict[str, str] = {}
    for index, unit in enumerate(sorted(grouped), start=1):
        candidate_id = f"DP{index:03d}"
        candidate_index[candidate_id] = unit
        claims = grouped[unit]
        responsibility_ids = {
            value
            for claim in claims
            for value in claim.get("responsibility_ids") or []
        }
        owner_signals: list[str] = []
        if any(value.startswith("topic-owner:") for value in responsibility_ids):
            owner_signals.append("topic_owner_rule")
        if any(
            value.startswith("issuer-counterpart:")
            for value in responsibility_ids
        ):
            owner_signals.append("issuer_counterpart")
        if any(
            "mechanism-owner" in value or "mechanism_owner" in value
            for value in responsibility_ids
        ):
            owner_signals.append("mechanism_owner")
        if any(
            claim.get("confirmation_status") == "confirmed"
            and claim.get("decision_source")
            in {"deterministic_proof", "deterministic_function"}
            for claim in claims
        ):
            owner_signals.append("deterministic_current_proof")
        for claim in claims:
            claim["qualification_calls"] = calls_by_work_item_unit.get(
                (_text(claim.get("work_item_id")), unit), []
            )
        candidates.append({
            "candidate_id": candidate_id,
            "unit": unit,
            "governed_document_owner_signals": owner_signals,
            "source_authority_alignment": source_authority_by_unit.get(unit, []),
            # 并行法定程序不是模型可以自由声称的语义标签。只有上游已经
            # 编译出程序依赖事实，投影器才开放这个结构选项。
            "parallel_mandatory_procedure_eligible": any(
                bool(call.get("procedure_dependency"))
                for claim in claims
                for call in claim.get("qualification_calls") or []
            ) or any(
                bool(claim.get("procedure_dependency"))
                for claim in claims
            ),
            "work_item_claims": claims,
        })

    processing_plan = packet.get("processing_plan") or {}
    scene_hints = packet.get("processing_mode_hints") or {}
    mixed_multi_item_candidate = bool(
        scene_hints.get("mixed_multi_item_candidate")
    )
    processing_mode = _text(processing_plan.get("processing_mode"))
    single_delivery_modes = {
        _text(value)
        for value in (projection_policy or {}).get(
            "single_document_delivery_processing_modes"
        ) or []
        if _text(value)
    }
    forced_single_document_delivery = bool(
        processing_mode and processing_mode in single_delivery_modes
    )
    multi_delivery_document_types = {
        _text(value)
        for value in (projection_policy or {}).get(
            "multi_document_delivery_document_types"
        ) or []
        if _text(value)
    }
    document_type = _text(processing_plan.get("document_type"))
    forced_multi_document_delivery = bool(
        document_type and document_type in multi_delivery_document_types
    )
    if forced_single_document_delivery:
        mixed_multi_item_candidate = False
    elif forced_multi_document_delivery:
        mixed_multi_item_candidate = True
    payload = {
        "schema_version": "document-role-projection-input/1.0",
        "document": {
            "title": _text(packet.get("document_title")),
            "sender": _text(packet.get("document_sender")),
            "processing_mode": _text(packet.get("processing_mode")),
            "mixed_multi_item_candidate": mixed_multi_item_candidate,
            "single_document_delivery": forced_single_document_delivery,
            "multi_document_delivery": forced_multi_document_delivery,
            "processing_plan": {
                key: processing_plan.get(key)
                for key in ("document_type", "processing_mode", "core_request")
                if processing_plan.get(key) not in (None, "", [])
            },
            "responsibility_topics": [
                {
                    "text": _text(row.get("text")),
                    "source": _text(row.get("source")),
                }
                for row in packet.get("responsibility_topics") or []
                if isinstance(row, dict) and _text(row.get("text"))
            ],
        },
        "candidates": candidates,
        "constraints": [
            "只能选择 candidates 中的 candidate_id",
            "选择结果必须是逐WorkItem已确认主办的非空子集",
            "不得按署名顺序、事项数量、分数或检索排名判断",
            (
                "parallel_mandatory_procedure只能用于"
                "parallel_mandatory_procedure_eligible=true的候选"
            ),
            "无法区分时输出review并保留全部候选",
            (
                "当前是单一交付：confirmed只能选择一个document_overall候选"
                if forced_single_document_delivery
                else (
                    "当前提示可能为混合多事项：只有分别产生不同可验收或正式答复结果的"
                    "顶层责任事项才可用independent_core_matter保留多个主办；存在总牵头时"
                    "不得机械保留全部逐事项主办"
                    if mixed_multi_item_candidate
                    else
                    "未预判为混合事项：通常只选一个document_overall；但若输入证明确有多个"
                    "分别产生不同可验收或正式答复结果的顶层事项，可标为independent_core_matter；"
                    "同一核心事项中的互不替代法定程序标为parallel_mandatory_procedure"
                )
            ),
        ],
    }
    payload["projection_scope"] = (
        "closed_recommendation_subset"
        if include_semantic_suggestions
        else "confirmed_deterministic_roles"
    )
    payload["input_fingerprint"] = hashlib.sha256(
        json.dumps(payload, ensure_ascii=False, sort_keys=True).encode("utf-8")
    ).hexdigest()
    return {
        "payload": payload,
        "candidate_index": candidate_index,
    }


def apply_semantic_projection(
    *,
    decision: dict[str, Any],
    packet: dict[str, Any],
    client: Any,
    max_tokens: int = 2400,
    verbose: bool = False,
    projection_policy: dict[str, Any] | None = None,
    protected_units: set[str] | list[str] | tuple[str, ...] | None = None,
    include_semantic_suggestions: bool = False,
) -> dict[str, Any]:
    """Run and validate a closed-choice document-level role projection.

    A failed or uncertain projection is fail-safe: the WorkItem union is kept
    and the result is marked for review.  The function never manufactures a
    role and never rewrites the underlying RoleClaims.
    """
    compiled = compile_semantic_projection_input(
        decision=decision,
        packet=packet,
        projection_policy=projection_policy,
        include_semantic_suggestions=include_semantic_suggestions,
    )
    payload = compiled["payload"]
    candidate_index = compiled["candidate_index"]
    original_leads = sorted(set(candidate_index.values()))
    protected_unit_set = {
        _text(value) for value in (protected_units or []) if _text(value)
    }
    protected_unit_set.intersection_update(original_leads)
    protected_candidate_ids = sorted(
        candidate_id
        for candidate_id, unit in candidate_index.items()
        if unit in protected_unit_set
    )
    if protected_candidate_ids:
        payload["protected_candidate_ids"] = protected_candidate_ids
        payload["constraints"] = [
            *list(payload.get("constraints") or []),
            (
                "确定性本体证明已锁定的候选必须保留："
                + ",".join(protected_candidate_ids)
            ),
        ]
    if len(original_leads) <= 1:
        return {
            "schema_version": "document-role-projection-runtime/1.0",
            "status": "not_required",
            "document_lead_units": original_leads,
            "suppressed_work_item_leads": [],
            "document_co_additions": [],
            "basis": [],
            "protected_units": sorted(protected_unit_set),
            "protected_not_selected": [],
            "input_fingerprint": payload["input_fingerprint"],
            "can_auto_submit": False,
        }
    raw = client.call_json(
        system=DOCUMENT_ROLE_PROJECTION_SYSTEM,
        user=json.dumps(payload, ensure_ascii=False),
        stage="project_document_roles",
        max_tokens=max_tokens,
        verbose=verbose,
    )
    eligible_parallel_ids = {
        _text(row.get("candidate_id"))
        for row in payload.get("candidates") or []
        if isinstance(row, dict)
        and row.get("parallel_mandatory_procedure_eligible") is True
    }
    retry_used = False
    initial_ids = [
        _text(value) for value in raw.get("selected_candidate_ids") or []
        if _text(value)
    ]
    initial_basis = {
        _text(row.get("candidate_id")): _text(row.get("responsibility_scope"))
        for row in raw.get("basis") or []
        if isinstance(row, dict) and _text(row.get("candidate_id"))
    }
    invalid_parallel_claim = bool(
        _text(raw.get("status")) == "confirmed"
        and len(initial_ids) > 1
        and any(
            initial_basis.get(candidate_id) == "parallel_mandatory_procedure"
            and candidate_id not in eligible_parallel_ids
            for candidate_id in initial_ids
        )
    )
    multiple_without_supported_scope = bool(
        _text(raw.get("status")) == "confirmed"
        and len(initial_ids) > 1
        and not all(
            initial_basis.get(candidate_id) == "independent_core_matter"
            or (
                initial_basis.get(candidate_id) == "parallel_mandatory_procedure"
                and candidate_id in eligible_parallel_ids
            )
            for candidate_id in initial_ids
        )
    )
    single_document_delivery = bool(
        (payload.get("document") or {}).get("single_document_delivery")
    )
    single_delivery_needs_retry = bool(
        single_document_delivery
        and (
            _text(raw.get("status")) != "confirmed"
            or len(initial_ids) != 1
        )
    )
    if (
        invalid_parallel_claim
        or multiple_without_supported_scope
        or single_delivery_needs_retry
    ):
        retry_payload = dict(payload)
        retry_payload["constraints"] = [
            *list(payload.get("constraints") or []),
            "本轮禁止parallel_mandatory_procedure，只能选择一个document_overall",
        ]
        raw = client.call_json(
            system=DOCUMENT_ROLE_SINGLE_RETRY_SYSTEM,
            user=json.dumps(retry_payload, ensure_ascii=False),
            stage="project_single_document_overall_role",
            max_tokens=min(max_tokens, 1600),
            verbose=verbose,
        )
        retry_used = True
    status = _text(raw.get("status"))
    selected_ids = [
        _text(value) for value in raw.get("selected_candidate_ids") or []
        if _text(value)
    ]
    unknown = sorted(set(selected_ids) - set(candidate_index))
    selected_units = sorted({
        candidate_index[value]
        for value in selected_ids
        if value in candidate_index
    })
    document_policy = payload.get("document") or {}
    mixed_multi_item_candidate = bool(
        document_policy.get("mixed_multi_item_candidate")
    )
    single_document_delivery = bool(
        document_policy.get("single_document_delivery")
    )
    confirmed = status == "confirmed" and bool(selected_units) and not unknown
    response_basis = {
        _text(row.get("candidate_id")): _text(row.get("responsibility_scope"))
        for row in raw.get("basis") or []
        if isinstance(row, dict) and _text(row.get("candidate_id"))
    }
    if confirmed and single_document_delivery and len(selected_units) != 1:
        confirmed = False
    if (
        confirmed
        and not single_document_delivery
        and len(selected_units) > 1
        and any(
            response_basis.get(candidate_id) not in {
                "independent_core_matter",
                "parallel_mandatory_procedure",
            }
            for candidate_id in selected_ids
        )
    ):
        confirmed = False
    if (
        confirmed
        and any(
            response_basis.get(candidate_id)
            == "parallel_mandatory_procedure"
            and candidate_id not in eligible_parallel_ids
            for candidate_id in selected_ids
        )
    ):
        confirmed = False
    protected_not_selected = sorted(
        protected_unit_set - set(selected_units)
    ) if confirmed else []
    if protected_not_selected:
        # A document projection is a presentation operation.  It may not
        # remove a lead already closed by the deterministic proof path.  Do
        # not retry and let a model choose again: preserving the WorkItem
        # union is the fail-safe result and keeps the proof immutable.
        confirmed = False
    if not confirmed:
        selected_units = original_leads
        status = "review"

    basis: list[dict[str, Any]] = []
    for row in raw.get("basis") or []:
        if not isinstance(row, dict):
            continue
        candidate_id = _text(row.get("candidate_id"))
        if candidate_id not in candidate_index:
            continue
        basis.append({
            "candidate_id": candidate_id,
            "unit": candidate_index[candidate_id],
            "responsibility_scope": _text(row.get("responsibility_scope")),
            "reason": _text(row.get("reason"))[:120],
        })

    return {
        "schema_version": "document-role-projection-runtime/1.0",
        "status": status,
        "projection_scope": payload.get("projection_scope"),
        "document_lead_units": selected_units,
        "work_item_lead_units": original_leads,
        "suppressed_work_item_leads": sorted(
            set(original_leads) - set(selected_units)
        ),
        # 未进入文档总主办的逐事项主办仍承担当前必要事项责任。文档层将其
        # 降为协办而非丢弃；这只是对已确认角色的确定性投影，不产生新候选。
        "document_co_additions": sorted(
            set(original_leads) - set(selected_units)
        ),
        "basis": basis,
        "validation": {
            "unknown_candidate_ids": unknown,
            "selected_is_nonempty_subset": bool(selected_units)
            and set(selected_units).issubset(original_leads),
            "single_overall_retry_used": retry_used,
            "initial_invalid_parallel_claim": invalid_parallel_claim,
            "initial_multiple_without_supported_parallel": (
                multiple_without_supported_scope
            ),
            "single_delivery_retry_required": single_delivery_needs_retry,
            "protected_candidate_ids": protected_candidate_ids,
            "protected_not_selected": protected_not_selected,
        },
        "protected_units": sorted(protected_unit_set),
        "protected_not_selected": protected_not_selected,
        "input_fingerprint": payload["input_fingerprint"],
        "can_auto_submit": False,
    }


class DocumentRoleProjector:
    def __init__(
        self,
        *,
        policy: dict[str, Any],
        organization_relations: dict[str, Any],
    ) -> None:
        self.policy = policy.get("文档角色投影") or {}
        relation_root = organization_relations.get("组织关系") or {}
        records = relation_root.get("records") or []
        self.counterparts: dict[str, dict[str, str]] = {}
        for row in records:
            if not isinstance(row, dict):
                continue
            if row.get("relation_type") != "CITY_DISTRICT_COUNTERPART":
                continue
            if row.get("knowledge_status") != "approved":
                continue
            target = str(row.get("to_org") or "").strip()
            relation_id = str(row.get("relation_id") or "").strip()
            if not target or not relation_id:
                continue
            for value in [row.get("from_org"), *(row.get("from_aliases") or [])]:
                alias = str(value or "").strip()
                if alias:
                    self.counterparts[alias] = {
                        "单位": target,
                        "关系ID": relation_id,
                    }

    @staticmethod
    def _roles(
        rows: list[dict[str, Any]], field: str
    ) -> tuple[list[str], dict[str, list[str]]]:
        by_item: dict[str, list[str]] = {}
        units: set[str] = set()
        for row in rows:
            item_id = str(row.get("事项ID") or "").strip()
            values = sorted({
                str(value).strip()
                for value in row.get(field) or []
                if str(value).strip()
            })
            if item_id:
                by_item[item_id] = values
            units.update(values)
        return sorted(units), by_item

    def project(
        self,
        *,
        case: dict[str, Any],
        lead_rows: list[dict[str, Any]],
        co_rows: list[dict[str, Any]],
    ) -> dict[str, Any]:
        lead_units, lead_by_item = self._roles(lead_rows, "主办单位")
        co_units, co_by_item = self._roles(co_rows, "协办单位")
        mode = str(case.get("processing_mode") or "").strip()
        strategy = str(
            (self.policy.get("模式策略") or {}).get(mode)
            or self.policy.get("默认策略")
            or "逐事项并集投影"
        )
        projected_leads = list(lead_units)
        projected_co = list(co_units)
        suppressed: list[str] = []
        basis: list[dict[str, Any]] = [{
            "类型": "文档处理模式",
            "值": mode or "未指定",
        }]
        status = "已投影"

        if strategy == "单一主管投影":
            sender = str(case.get("document_sender") or "").strip()
            counterpart = self.counterparts.get(sender)
            target = str((counterpart or {}).get("单位") or "")
            supporting_items = sorted(
                item_id
                for item_id, units in lead_by_item.items()
                if target and target in units
            )
            if counterpart and supporting_items:
                projected_leads = [target]
                projected_co = [unit for unit in projected_co if unit != target]
                suppressed = sorted(set(lead_units) - {target})
                basis.append({
                    "类型": "已批准市区对口",
                    "发文主体": sender,
                    "单位": target,
                    "关系ID": counterpart.get("关系ID"),
                    "已确认事项": supporting_items,
                })
            elif len(lead_units) <= 1:
                basis.append({
                    "类型": "无需压制",
                    "说明": "逐事项主办不超过一个，保持原结果",
                })
            else:
                status = "待复核"
                basis.append({
                    "类型": "投影条件不足",
                    "说明": "缺少已批准对口关系，或对口单位未在任何事项中确认主办",
                })
        elif strategy == "分事项并列投影":
            basis.append({
                "类型": "多责任链保留",
                "说明": "混合多事项交办保留全部逐事项角色",
            })
        else:
            basis.append({
                "类型": "逐事项并集",
                "说明": "未触发专用投影策略",
            })

        if not set(projected_leads).issubset(lead_units):
            raise ValueError("文档角色投影不得新增事项主办之外的单位")
        if not set(projected_co).issubset(co_units):
            raise ValueError("文档角色投影不得新增事项协办之外的单位")

        return {
            "投影策略": strategy,
            "投影状态": status,
            "文档主办": projected_leads,
            "文档协办": projected_co,
            "事项主办": lead_by_item,
            "事项协办": co_by_item,
            "投影依据": basis,
            "被压制主办": suppressed,
            "can_auto_submit": False,
        }
