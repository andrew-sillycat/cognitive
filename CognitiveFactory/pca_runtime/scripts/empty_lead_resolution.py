"""受控的空主办补救。

主办首次裁决为空时，常见原因不是“没有职责”，而是已存在的当前责任
调用或市区对口候选没有进入主办模型的有效上下文。本模块只把这些已有事实
编译成一个封闭候选表，再让模型做选择；它不检索、不创建单位、不写入知识，
也不把检索相似度直接转换成角色。
"""

from __future__ import annotations

from collections import defaultdict
from typing import Any


_CURRENT_PATHS = {
    "current_responsibility_call",
    "e1_explicit",
    "authority_function_proof",
    "issuer_counterpart_duty_closed",
    "issuer_counterpart_identity_only",
    "explicit_responsibility_via_counterpart",
}
_COUNTERPART_KINDS = {
    "hierarchical_counterpart_projection",
    "governed_counterpart",
}


def _text(value: Any) -> str:
    return str(value or "").strip()


def _short_rows(values: Any, limit: int = 8) -> list[Any]:
    return list(values or [])[:limit]


def _current_call(row: dict[str, Any]) -> dict[str, Any]:
    value = row.get("当前责任调用") or row.get("current_responsibility_call")
    return value if isinstance(value, dict) else {}


def compile_empty_lead_candidates(
    packet: dict[str, Any],
    lead_ledgers: list[dict[str, Any]],
    *,
    max_candidates: int = 16,
) -> list[dict[str, Any]]:
    """编译空主办复核的封闭候选。

    候选来源只有两类：已进入主办台账的当前责任证据，以及原文主体经过
    受治理的层级对口投影。普通 graph/FTS/vector 命中永远不会进入本表。
    """
    work_items = {
        _text(item.get("work_item_id")): item
        for item in packet.get("work_items") or []
        if isinstance(item, dict) and _text(item.get("work_item_id"))
    }
    by_unit: dict[str, dict[str, Any]] = {}

    def ensure(unit: str) -> dict[str, Any]:
        return by_unit.setdefault(
            unit,
            {
                "unit": unit,
                "rows": [],
                "current_calls": [],
                "actor_projections": [],
                "source_candidate_ids": [],
            },
        )

    for ledger in lead_ledgers or []:
        if not isinstance(ledger, dict):
            continue
        work_item_id = _text(ledger.get("work_item_id"))
        work_item = work_items.get(work_item_id) or {}
        for row in ledger.get("rows") or []:
            if not isinstance(row, dict):
                continue
            unit = _text(row.get("unit"))
            if not unit:
                continue
            paths = {_text(value) for value in row.get("recall_paths") or []}
            call = _current_call(row)
            call_contract = _text(call.get("responsibility_contract"))
            # ``current_responsibility_call`` is a family of observations.
            # Only the lead contract is a valid input to an empty-lead
            # recovery; ParticipationObservation and ContributionCall are
            # deliberately excluded so a rejected qualification cannot be
            # re-promoted by this later fallback.
            current_call_is_lead = call_contract == "LeadResponsibilityCall"
            eligible = bool(row.get("eligible_for_lead_adjudication"))
            eligible = eligible or current_call_is_lead
            eligible = eligible or bool(
                (paths & (_CURRENT_PATHS - {"current_responsibility_call"}))
            )
            if not eligible:
                continue
            candidate = ensure(unit)
            source_id = _text(row.get("candidate_id"))
            if source_id and source_id not in candidate["source_candidate_ids"]:
                candidate["source_candidate_ids"].append(source_id)
            evidence = _short_rows(row.get("evidence_refs"), 2)
            item_row = {
                "work_item_id": work_item_id,
                "obligation_text": _text(work_item.get("obligation_text"))[:800],
                "actions": _short_rows(work_item.get("actions")),
                "objects": _short_rows(work_item.get("objects")),
                "deliverables": _short_rows(work_item.get("deliverables")),
                "eligible_for_lead_adjudication": bool(
                    row.get("eligible_for_lead_adjudication")
                ),
                "recall_paths": sorted(paths),
                "permission_natures": _short_rows(row.get("permission_natures")),
                "responsibility_ids": _short_rows(row.get("responsibility_ids")),
                "evidence_refs": evidence,
            }
            candidate["rows"].append(item_row)
            if current_call_is_lead:
                candidate["current_calls"].append({
                    "work_item_id": _text(call.get("work_item_id")) or work_item_id,
                    "call_kind": _text(call.get("call_kind")),
                    "actions": _short_rows(call.get("actions")),
                    "objects": _short_rows(call.get("objects")),
                    "deliverables": _short_rows(call.get("deliverables")),
                    "basis": _text(call.get("qualification_basis")),
                    "evidence": call.get("evidence") or {},
                    "source_mode": _text(call.get("source_mode")),
                })

    for item in work_items.values():
        work_item_id = _text(item.get("work_item_id"))
        for actor in item.get("actors") or []:
            if not isinstance(actor, dict):
                continue
            provenance = actor.get("normalization_provenance") or {}
            kind = _text(provenance.get("kind"))
            if kind not in _COUNTERPART_KINDS:
                continue
            if _text(provenance.get("role_effect")) == "identity_only":
                continue
            unit = _text(actor.get("normalized_unit"))
            if not unit:
                continue
            candidate = ensure(unit)
            candidate["actor_projections"].append({
                "work_item_id": work_item_id,
                "source_surface": _text(actor.get("original_surface") or actor.get("text")),
                "relation_hint": _text(actor.get("relation_hint")),
                "relation_id": _text(provenance.get("relation_id")),
                "role_effect": _text(provenance.get("role_effect")),
                "evidence_refs": _short_rows(actor.get("evidence_refs"), 2),
            })

    candidates = []
    for index, unit in enumerate(sorted(by_unit), start=1):
        row = by_unit[unit]
        row["candidate_id"] = f"EL{index:03d}"
        row["rows"] = row["rows"][:6]
        row["current_calls"] = row["current_calls"][:6]
        row["actor_projections"] = row["actor_projections"][:4]
        row["source_candidate_ids"] = row["source_candidate_ids"][:4]
        candidates.append(row)
    return candidates[: max(0, int(max_candidates or 0))]


def _system_prompt() -> str:
    return """你是福田两办公文拟办的空主办复核器。

首次主办裁决没有形成结果。你只能从输入的封闭候选中选择本次福田区办理的主办，
或确认 no_lead；禁止新增单位、使用候选之外的名称、按相似度创造答案。

判定边界：
1. 只认当前 WorkItem 的独立办理义务。参会、被征求意见、抄送、一般能力、材料背景
   和仅有检索命中不能成为主办。
2. 已有 LeadResponsibilityCall 表示当前责任编译器已把该候选绑定到具体 WorkItem；
   只有当它对应当前核心交付或独立责任链时才可选择。不同 WorkItem 的独立调用可以
   产生多个主办，不能为了文档级唯一性强行合并。
3. 已治理的市区对口候选可以承接上级业务机关向各区下达的当前制度、指引或业务任务，
   但仅有身份投影、无当前义务时必须 no_lead。
4. consultation、circulation、review_decision 没有本区独立当前义务时 no_lead；如果候选有明确
   的本区正式答复、汇总报送或独立实施义务，才可选择。
5. 候选都只覆盖局部输入、施工许可、资金或属地配合而没有整体承接者时，输出 review。

严格只输出 JSON：
{"status":"confirmed|review","selected_candidate_ids":["EL001"],"no_lead":false,"reason":"不超过100字，引用当前义务和证据"}
"""


def resolve_empty_lead(
    model: Any,
    packet: dict[str, Any],
    lead_ledgers: list[dict[str, Any]],
    document: dict[str, Any],
    *,
    max_candidates: int = 16,
    max_tokens: int = 1400,
    verbose: bool = False,
) -> dict[str, Any]:
    candidates = compile_empty_lead_candidates(
        packet, lead_ledgers, max_candidates=max_candidates
    )
    if not candidates:
        return {
            "schema_version": "empty-lead-resolution-runtime/1.0",
            "status": "no_candidate",
            "selected_candidate_ids": [],
            "no_lead": True,
            "candidates": [],
            "reason": "主办候选台账为空，保持空主办并转后续人工诊断",
            "model_called": False,
        }
    processing_mode = _text(
        (document.get("processing_plan") or {}).get("processing_mode")
    )
    forwarding_actions = {"收并转", "转送", "转交", "转发"}
    document_actions = {
        _text(action.get("text") if isinstance(action, dict) else action)
        for item in packet.get("work_items") or []
        if isinstance(item, dict)
        for action in item.get("actions") or []
        if _text(action.get("text") if isinstance(action, dict) else action)
    }
    # If the consultation document only has forwarding/list-response
    # observations left after the qualification boundary, do not ask the
    # fallback model to reinterpret every addressee as a lead.  This is a
    # document-mode invariant; it does not mention a unit or a benchmark case.
    has_current_lead_call = any(
        bool(row.get("current_calls")) for row in candidates
        if isinstance(row, dict)
    )
    if (
        processing_mode == "consultation"
        and document_actions & forwarding_actions
        and not has_current_lead_call
    ):
        return {
            "schema_version": "empty-lead-resolution-runtime/1.0",
            "status": "no_lead",
            "selected_candidate_ids": [],
            "unknown_candidate_ids": [],
            "no_lead": True,
            "reason": "征求意见文件的剩余候选仅对应收并转等意见流转动作，未形成区级独立正式回复或汇总交付",
            "candidates": candidates,
            "model_called": False,
        }
    request = {
        "schema_version": "empty-lead-resolution-input/1.0",
        "document": {
            "title": _text(document.get("title")),
            "sender": _text(document.get("sender")),
            "processing_plan": document.get("processing_plan") or {},
        },
        "work_items": [
            {
                "work_item_id": _text(item.get("work_item_id")),
                "obligation_text": _text(item.get("obligation_text"))[:800],
                "actions": _short_rows(item.get("actions")),
                "objects": _short_rows(item.get("objects")),
                "deliverables": _short_rows(item.get("deliverables")),
            }
            for item in packet.get("work_items") or []
            if isinstance(item, dict)
        ],
        "candidates": candidates,
        "constraints": [
            "只能选择 candidates 中的 candidate_id，或 no_lead",
            "不得新增单位，不得使用 hidden gold 或标题答案",
            "selected_candidate_ids 为空时 no_lead 必须为 true",
        ],
    }
    raw = model.call_json(
        system=_system_prompt(),
        user=__import__("json").dumps(request, ensure_ascii=False),
        stage="resolve_empty_lead",
        max_tokens=max_tokens,
        verbose=verbose,
    )
    candidate_ids = {str(row.get("candidate_id")) for row in candidates}
    selected = [
        _text(value) for value in raw.get("selected_candidate_ids") or []
        if _text(value) in candidate_ids
    ]
    unknown = [
        _text(value) for value in raw.get("selected_candidate_ids") or []
        if _text(value) and _text(value) not in candidate_ids
    ]
    no_lead = bool(raw.get("no_lead")) and not selected
    status = _text(raw.get("status")) or "review"
    if unknown or (not selected and not no_lead):
        status = "review"
    return {
        "schema_version": "empty-lead-resolution-runtime/1.0",
        "status": status,
        "selected_candidate_ids": selected,
        "unknown_candidate_ids": unknown,
        "no_lead": no_lead,
        "reason": _text(raw.get("reason"))[:300],
        "candidates": candidates,
        "model_called": True,
    }


def qualify_selected_empty_lead_candidates(
    lead_ledgers: list[dict[str, Any]],
    resolution: dict[str, Any],
) -> None:
    """把模型选择编译为本次运行内的 E2 当前责任资格。

    这一步只修改本次内存台账，使正常证据校验能够看到补救依据；不会修改
    权威职责知识。未被模型选择的候选保持原状态。
    """
    candidates = {
        _text(row.get("candidate_id")): row
        for row in resolution.get("candidates") or []
        if isinstance(row, dict) and _text(row.get("candidate_id"))
    }
    selected = [
        candidates[_text(value)]
        for value in resolution.get("selected_candidate_ids") or []
        if _text(value) in candidates
    ]
    ledgers_by_item = {
        _text(ledger.get("work_item_id")): ledger
        for ledger in lead_ledgers or []
        if isinstance(ledger, dict) and _text(ledger.get("work_item_id"))
    }
    for candidate in selected:
        unit = _text(candidate.get("unit"))
        scoped_rows = candidate.get("rows") or []
        actor_rows = candidate.get("actor_projections") or []
        target_item_ids = {
            _text(row.get("work_item_id"))
            for row in [*scoped_rows, *actor_rows]
            if isinstance(row, dict) and _text(row.get("work_item_id"))
        }
        for work_item_id in target_item_ids:
            ledger = ledgers_by_item.get(work_item_id)
            if ledger is None:
                continue
            row = next(
                (
                    value for value in ledger.get("rows") or []
                    if isinstance(value, dict) and _text(value.get("unit")) == unit
                ),
                None,
            )
            source = next(
                (
                    value for value in scoped_rows
                    if isinstance(value, dict) and _text(value.get("work_item_id")) == work_item_id
                ),
                {},
            )
            source_existed = bool(source)
            actor = next(
                (
                    value for value in actor_rows
                    if isinstance(value, dict) and _text(value.get("work_item_id")) == work_item_id
                ),
                {},
            )
            if row is None:
                row = {
                    "unit": unit,
                    "collective_actor": False,
                    "evidence_grade": "E2",
                    "是否有效": True,
                    "responsibility_relation": "核心动作",
                    "permission_natures": ["核心动作"],
                    "ability_usage": "责任能力",
                    "responsibility_ids": [],
                    "evidence_refs": list(actor.get("evidence_refs") or []),
                    "matched_conditions": ["空主办封闭复核形成当前责任资格"],
                    "unmatched_conditions": [],
                    "role_eligibility": ["主办"],
                    "recall_paths": [],
                    "governed_rule_ids": [],
                    "actor_projections": [actor] if actor else [],
                    "retrieval_only": False,
                    "forced_review": False,
                    "external_org": False,
                    "role_branch": "lead",
                }
                ledger.setdefault("rows", []).append(row)
            paths = [_text(value) for value in row.get("recall_paths") or [] if _text(value)]
            if "empty_lead_current_qualification" not in paths:
                paths.append("empty_lead_current_qualification")
            row["recall_paths"] = paths
            row["evidence_grade"] = "E2"
            row["eligible_for_lead_adjudication"] = True
            row["lead_gate_basis"] = "bounded_empty_lead_current_qualification"
            row["role_eligibility"] = ["主办"]
            row["retrieval_only"] = False
            row["candidate_only"] = False
            row["forced_review"] = False
            row["evidence_grade_basis"] = "空主办封闭复核将已有对口或当前调用绑定为E2当前责任资格"
            call = next(
                (
                    value for value in candidate.get("current_calls") or []
                    if isinstance(value, dict) and _text(value.get("work_item_id")) == work_item_id
                ),
                {},
            )
            row["当前责任调用"] = {
                "work_item_id": work_item_id,
                "unit": unit,
                "responsibility_contract": "LeadResponsibilityCall",
                "call_kind": "empty_lead_qualification",
                "actions": call.get("actions") or source.get("actions") or [],
                "objects": call.get("objects") or source.get("objects") or [],
                "deliverables": call.get("deliverables") or source.get("deliverables") or [],
                "current": True,
                "evidence_grade": "E2",
                "source_mode": "bounded_empty_lead_resolution",
                "qualification_basis": call.get("basis") or resolution.get("reason") or "封闭候选当前责任资格",
                "evidence": call.get("evidence") or next(iter(row.get("evidence_refs") or []), {}),
            }
            if not source_existed:
                candidate.setdefault("rows", []).append({
                    "work_item_id": work_item_id,
                    "actions": row["当前责任调用"].get("actions") or [],
                    "objects": row["当前责任调用"].get("objects") or [],
                    "deliverables": row["当前责任调用"].get("deliverables") or [],
                    "responsibility_ids": row.get("responsibility_ids") or [],
                    "evidence_refs": row.get("evidence_refs") or [],
                })


def _first_fact_text(values: Any) -> str:
    for value in values or []:
        if isinstance(value, dict):
            text = _text(value.get("text"))
        else:
            text = _text(value)
        if text:
            return text
    return ""


def apply_empty_lead_resolution(
    decision: dict[str, Any],
    resolution: dict[str, Any],
) -> dict[str, Any]:
    """将封闭选择编译为建议 RoleClaim，并刷新主办阶段视图。"""
    decision["empty_lead_resolution"] = {
        key: value for key, value in resolution.items() if key != "candidates"
    }
    candidates = {
        _text(row.get("candidate_id")): row
        for row in resolution.get("candidates") or []
        if isinstance(row, dict) and _text(row.get("candidate_id"))
    }
    selected = [
        _text(value) for value in resolution.get("selected_candidate_ids") or []
        if _text(value) in candidates
    ]
    lead_phase = decision.get("lead_confirmation")
    if not isinstance(lead_phase, dict):
        lead_phase = {"decisions": [], "unresolved": []}
        decision["lead_confirmation"] = lead_phase
    existing = list(decision.get("decisions") or [])
    existing_keys = {
        (_text(row.get("work_item_id")), _text(row.get("unit")))
        for row in existing if isinstance(row, dict) and _text(row.get("unit"))
    }
    for candidate_id in selected:
        candidate = candidates[candidate_id]
        source_row = next(iter(candidate.get("rows") or []), {})
        call = next(iter(candidate.get("current_calls") or []), {})
        work_item_id = _text(call.get("work_item_id") or source_row.get("work_item_id"))
        unit = _text(candidate.get("unit"))
        if not work_item_id or not unit or (work_item_id, unit) in existing_keys:
            continue
        evidence = call.get("evidence") or {}
        evidence_refs = [evidence] if isinstance(evidence, dict) and evidence else list(source_row.get("evidence_refs") or [])
        actions = call.get("actions") or source_row.get("actions") or []
        objects = call.get("objects") or source_row.get("objects") or []
        deliverables = call.get("deliverables") or source_row.get("deliverables") or []
        current_claim = {
            "current": True,
            "basis": "OWNS_CURRENT_CORE_ACTION",
            "action": _first_fact_text(actions),
            "object": _first_fact_text(objects),
            "deliverable": _first_fact_text(deliverables),
            "duty": call.get("basis") or resolution.get("reason") or "封闭候选中的当前责任证据",
        }
        existing.append({
            "candidate_id": (candidate.get("source_candidate_ids") or [candidate_id])[0],
            "unit": unit,
            "role": "lead",
            "work_item_id": work_item_id,
            "event_ids": [],
            "gate_deviation": None,
            "current_responsibility_claim": current_claim,
            "evidence_refs": evidence_refs,
            "responsibility_ids": source_row.get("responsibility_ids") or [],
            "responsibility_sources": [],
            "reasoning_steps": ["封闭候选空主办补救：仅选择已有当前责任证据"],
            "decision_source": "llm_empty_lead_resolution",
            "confirmation_status": "suggested",
        })
        existing_keys.add((work_item_id, unit))
    decision["decisions"] = existing
    lead_decisions = [row for row in existing if isinstance(row, dict) and row.get("role") == "lead"]
    lead_units = sorted({_text(row.get("unit")) for row in lead_decisions if _text(row.get("unit"))})
    unresolved = [
        row for row in lead_phase.get("unresolved") or []
        if _text(row.get("work_item_id")) not in {
            _text(claim.get("work_item_id")) for claim in lead_decisions
        }
    ]
    lead_phase["decisions"] = lead_decisions
    lead_phase["lead_units"] = lead_units
    lead_phase["suggested_lead_units"] = lead_units
    lead_phase["confirmed_lead_units"] = []
    lead_phase["unresolved"] = unresolved
    if selected:
        lead_phase["status"] = "confirmed"
        lead_phase["resolution"] = "confirmed_nonempty"
    elif resolution.get("no_lead") and not resolution.get("unknown_candidate_ids"):
        lead_phase["status"] = "confirmed"
        lead_phase["resolution"] = "confirmed_empty"
        lead_phase["lead_units"] = []
    decision["lead_units"] = lead_units
    decision["confirmed_lead_units"] = []
    decision["suggested_lead_units"] = lead_units
    return decision
