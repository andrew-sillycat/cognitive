"""已发布协办推荐策略。

该模块只消费当前 WorkItem、协办候选台账和已发布策略。它不检索新单位、
不读取评测答案、不修改主办，也不把策略结果提升为自动确认。
"""

from __future__ import annotations

from copy import deepcopy
from typing import Any, Iterable


_BASIS_BY_CONTRIBUTION = {
    "独立执行": "INDEPENDENT_CURRENT_ACTION",
    "专业审核": "PERFORMS_CURRENT_REVIEW",
    "必要输入": "PROVIDES_CURRENT_REQUIRED_INPUT",
    "属地实施": "IMPLEMENTS_CURRENT_TERRITORY_TASK",
}
_FORBIDDEN_SOURCE_PREFIXES = ("拟办数据/", "业务编排/")


def _text(value: Any) -> str:
    return str(value or "").strip()


def _texts(value: Any) -> list[str]:
    if isinstance(value, str):
        return [_text(value)] if _text(value) else []
    values: list[str] = []
    for item in value or []:
        if isinstance(item, dict):
            token = _text(item.get("text") or item.get("value"))
        else:
            token = _text(item)
        if token and token not in values:
            values.append(token)
    return values


def _evidence_refs(row: dict[str, Any]) -> list[dict[str, Any]]:
    refs: list[dict[str, Any]] = []
    seen: set[tuple[str, str]] = set()
    call = row.get("current_responsibility_call") or row.get("当前责任调用") or {}
    candidates = [*(row.get("evidence_refs") or [])]
    if isinstance(call, dict) and isinstance(call.get("evidence"), dict):
        candidates.append(call["evidence"])
    for ref in candidates:
        if not isinstance(ref, dict):
            continue
        quote = _text(ref.get("quote"))
        locator = _text(ref.get("locator"))
        if not quote or (locator, quote) in seen:
            continue
        seen.add((locator, quote))
        refs.append({
            "locator": locator,
            "quote": quote,
            **({"source_ref": ref.get("source_ref")} if ref.get("source_ref") else {}),
        })
    return refs


def _current_call_proof(row: dict[str, Any]) -> dict[str, Any] | None:
    call = row.get("current_responsibility_call") or row.get("当前责任调用") or {}
    if not isinstance(call, dict):
        return None
    if _text(call.get("responsibility_contract")) != "ContributionCall":
        return None
    if call.get("current") is not True or call.get("local_relation_verified") is not True:
        return None
    evidence = call.get("evidence") or {}
    if not isinstance(evidence, dict) or not _text(evidence.get("quote")):
        return None
    return {
        "proof_type": "current_explicit_contribution",
        "proof_id": _text(call.get("call_id")),
        "source": _text(call.get("source_mode")),
    }


def _governed_rule_proof(row: dict[str, Any]) -> dict[str, Any] | None:
    if "governed_rule" not in {_text(value) for value in row.get("recall_paths") or []}:
        return None
    evidence = row.get("governed_rule_evidence") or {}
    if not isinstance(evidence, dict):
        return None
    rule_id = _text(evidence.get("规则ID") or evidence.get("rule_id"))
    duty = _text(evidence.get("独立义务") or evidence.get("independent_obligation"))
    source = _text(evidence.get("知识依据") or evidence.get("knowledge_basis"))
    if not rule_id or not duty or not source:
        return None
    if source.startswith(_FORBIDDEN_SOURCE_PREFIXES):
        return None
    return {
        "proof_type": "governed_current_contribution",
        "proof_id": rule_id,
        "source": source,
        "independent_duty": duty,
    }


def _authority_function_proof(row: dict[str, Any]) -> dict[str, Any] | None:
    paths = {_text(value) for value in row.get("recall_paths") or []}
    if "authority_function_contribution" not in paths:
        return None
    current_call = row.get("current_responsibility_call") or row.get("当前责任调用") or {}
    if not isinstance(current_call, dict):
        return None
    if _text(current_call.get("responsibility_contract")) != "ContributionCall":
        return None
    if _text(current_call.get("source_mode")) != "authority_function_contribution":
        return None
    proofs = [
        proof for proof in row.get("authority_function_proofs") or []
        if isinstance(proof, dict)
        and _text(proof.get("知识用途")) == "法定独立贡献"
        and proof.get("当前义务成立") is True
        and (proof.get("对象闭合") is True or proof.get("交付成果闭合") is True)
        and proof.get("程序阶段闭合") is True
        and proof.get("辖域闭合") is True
        and proof.get("排除检查通过") is True
    ]
    if not proofs:
        return None
    proof = sorted(proofs, key=lambda item: _text(item.get("函数ID")))[0]
    source = (proof.get("职责依据") or [{}])[0]
    source_ref = _text(source.get("来源原文ID")) if isinstance(source, dict) else ""
    function_id = _text(proof.get("函数ID"))
    if not function_id or not source_ref:
        return None
    return {
        "proof_type": "authority_function_contribution",
        "proof_id": function_id,
        "source": source_ref,
        "independent_duty": (
            f"{_text(proof.get('单位'))}依据已发布权责函数承担当前事项的"
            f"{_text(row.get('responsibility_relation'))}"
        ),
    }


def _eligible_addition(
    row: dict[str, Any],
    *,
    work_item_id: str,
    lead_by_item: dict[str, set[str]],
    policy: dict[str, Any],
) -> dict[str, Any] | None:
    co_path = ((row.get("role_evidence") or {}).get("协办") or {})
    effective_row = {**row, **co_path}
    effective_row["authority_function_proofs"] = [
        *(row.get("authority_function_proofs") or []),
        *(co_path.get("authority_function_proofs") or []),
    ]
    unit = _text(effective_row.get("unit"))
    if not unit or unit in lead_by_item.get(work_item_id, set()):
        return None
    eligibility = ((row.get("eligibility") or {}).get("co") or {})
    if row.get("eligible_for_co_adjudication") is not True:
        return None
    if eligibility and eligibility.get("eligible") is not True:
        return None
    if _text(effective_row.get("evidence_grade")) not in set(
        _texts(policy.get("允许证据等级")) or ["E1", "E2"]
    ):
        return None
    if any(bool(row.get(key)) for key in (
        "retrieval_only", "candidate_only", "external_org", "forced_review",
        "review_context_only", "suppressed_by",
    )):
        return None
    contribution = _text(effective_row.get("responsibility_relation"))
    if contribution not in set(
        _texts(policy.get("允许独立贡献类型")) or _BASIS_BY_CONTRIBUTION
    ):
        return None
    refs = _evidence_refs(effective_row)
    if not refs:
        return None
    allowed_proofs = set(
        _texts(policy.get("允许发布证明类型"))
        or ["governed_current_contribution"]
    )
    proof = None
    if "governed_current_contribution" in allowed_proofs:
        proof = _governed_rule_proof(effective_row)
    if proof is None and "authority_function_contribution" in allowed_proofs:
        proof = _authority_function_proof(effective_row)
    if proof is None and "current_explicit_contribution" in allowed_proofs:
        proof = _current_call_proof(effective_row)
    if proof is None:
        return None
    return {
        "unit": unit,
        "work_item_id": work_item_id,
        "contribution_type": contribution,
        "evidence_refs": refs,
        "proof": proof,
    }


def _work_item_index(packet: dict[str, Any]) -> dict[str, dict[str, Any]]:
    return {
        _text(item.get("work_item_id")): item
        for item in packet.get("work_items") or []
        if isinstance(item, dict) and _text(item.get("work_item_id"))
    }


def _claim_from_candidate(
    row: dict[str, Any],
    proof: dict[str, Any],
    work_item: dict[str, Any],
    previous: dict[str, Any] | None,
    revision: str,
) -> dict[str, Any]:
    claim = deepcopy(previous) if isinstance(previous, dict) else {}
    contribution = _text(proof.get("contribution_type"))
    actions = _texts(work_item.get("actions"))
    objects = _texts(work_item.get("objects"))
    deliverables = _texts(work_item.get("deliverables"))
    obligation = _text(work_item.get("obligation_text"))
    call = row.get("current_responsibility_call") or row.get("当前责任调用") or {}
    if isinstance(call, dict):
        actions = _texts(call.get("actions")) or actions
        objects = _texts(call.get("objects")) or objects
        deliverables = _texts(call.get("deliverables")) or deliverables
    action = (actions or [obligation or "承担当前独立贡献"])[0]
    object_value = (objects or [obligation or action])[0]
    role_path = ((row.get("role_evidence") or {}).get("协办") or row)
    claim.update({
        "candidate_id": _text(row.get("candidate_id")) or claim.get("candidate_id"),
        "unit": proof["unit"],
        "role": "co",
        "work_item_id": proof["work_item_id"],
        "event_ids": list(row.get("event_ids") or claim.get("event_ids") or []),
        "gate_deviation": None,
        "current_responsibility_claim": {
            "basis": _BASIS_BY_CONTRIBUTION[contribution],
            "action": action,
            "object": object_value,
            "deliverable": deliverables[0] if deliverables else None,
            "duty": (
                _text(proof["proof"].get("independent_duty"))
                or f"{proof['unit']}承担当前事项的{contribution}"
            ),
            "jurisdiction_match": True,
            "policy_revision": revision,
            "proof_id": proof["proof"].get("proof_id"),
        },
        "evidence_refs": deepcopy(proof["evidence_refs"]),
        "responsibility_ids": list(role_path.get("responsibility_ids") or []),
        "matched_concept_ids": list(row.get("matched_concept_ids") or []),
        "reasoning_steps": [
            "候选已通过协办布尔资格门",
            "当前独立贡献与可定位证据闭合",
            "正式策略只形成协办建议，不自动确权",
        ],
        "decision_source": "policy_release_recommendation",
        "confirmation_status": "suggested",
        "co_policy_proof": deepcopy(proof["proof"]),
    })
    claim.pop("exclusion_reason", None)
    return claim


def _sync_views(decision: dict[str, Any]) -> None:
    claims = [row for row in decision.get("decisions") or [] if isinstance(row, dict)]
    co_phase = decision.get("co_confirmation") or {}
    co_decisions = [
        row for row in co_phase.get("decisions") or [] if isinstance(row, dict)
    ]
    co_units = sorted({_text(row.get("unit")) for row in claims if row.get("role") == "co"})
    confirmed = sorted({
        _text(row.get("unit")) for row in claims
        if row.get("role") == "co" and row.get("confirmation_status") == "confirmed"
    })
    suggested = sorted({
        _text(row.get("unit")) for row in claims
        if row.get("role") == "co" and row.get("confirmation_status") == "suggested"
    })
    decision["co_units"] = co_units
    decision["confirmed_co_units"] = confirmed
    decision["suggested_co_units"] = suggested
    co_phase["co_units"] = co_units
    co_phase["confirmed_co_units"] = confirmed
    co_phase["suggested_co_units"] = suggested
    co_phase["decisions"] = co_decisions
    decision["co_confirmation"] = co_phase
    decision["requires_human_review"] = bool(
        suggested or decision.get("unresolved") or co_phase.get("unresolved")
    )
    if decision["requires_human_review"]:
        decision["status"] = "pending"


def apply_co_release_policy(
    decision: dict[str, Any],
    packet: dict[str, Any],
    ledgers: Iterable[dict[str, Any]],
    solver_policy: dict[str, Any],
    runtime_policy: dict[str, Any] | None = None,
) -> dict[str, Any]:
    """应用协办正式推荐策略，并保证主办 RoleClaim 逐字节不变。"""
    config = runtime_policy or {}
    policy = solver_policy.get("协办发布策略") or {}
    mode = _text(config.get("mode") or policy.get("mode") or "disabled")
    enabled = config.get("enabled", True) is not False
    if mode not in {"disabled", "shadow", "active_recommendation"}:
        mode = "disabled"
    revision = _text(solver_policy.get("revision"))
    lead_before = deepcopy([
        row for row in decision.get("decisions") or []
        if isinstance(row, dict) and row.get("role") == "lead"
    ])
    work_items = _work_item_index(packet)
    lead_by_item: dict[str, set[str]] = {}
    for claim in lead_before:
        lead_by_item.setdefault(_text(claim.get("work_item_id")), set()).add(
            _text(claim.get("unit"))
        )
    proposals: list[dict[str, Any]] = []
    row_by_key: dict[tuple[str, str], dict[str, Any]] = {}
    for ledger in ledgers or []:
        if not isinstance(ledger, dict) or _text(ledger.get("role_branch")) != "co":
            continue
        work_item_id = _text(ledger.get("work_item_id"))
        for row in ledger.get("rows") or []:
            if not isinstance(row, dict):
                continue
            proof = _eligible_addition(
                row,
                work_item_id=work_item_id,
                lead_by_item=lead_by_item,
                policy=policy,
            )
            if proof is None:
                continue
            key = (work_item_id, proof["unit"])
            if key not in row_by_key:
                row_by_key[key] = row
                proposals.append(proof)

    existing_co = {
        (_text(row.get("work_item_id")), _text(row.get("unit")))
        for row in decision.get("decisions") or []
        if isinstance(row, dict) and row.get("role") == "co"
    }
    additions = [
        row for row in proposals
        if (row["work_item_id"], row["unit"]) not in existing_co
    ]
    protections = [
        row for row in proposals
        if (row["work_item_id"], row["unit"]) in existing_co
    ]
    applied: list[dict[str, Any]] = []
    if enabled and mode == "active_recommendation":
        co_phase = decision.setdefault("co_confirmation", {})
        co_decisions = co_phase.setdefault("decisions", [])
        top_decisions = decision.setdefault("decisions", [])
        for proof in additions:
            key = (proof["work_item_id"], proof["unit"])
            previous = next((
                row for row in co_decisions
                if isinstance(row, dict)
                and (_text(row.get("work_item_id")), _text(row.get("unit"))) == key
            ), None)
            claim = _claim_from_candidate(
                row_by_key[key], proof, work_items.get(key[0], {}), previous, revision
            )
            if previous is None:
                co_decisions.append(claim)
            else:
                previous.clear()
                previous.update(claim)
            top_decisions[:] = [
                row for row in top_decisions
                if not (
                    isinstance(row, dict)
                    and row.get("role") != "lead"
                    and (_text(row.get("work_item_id")), _text(row.get("unit"))) == key
                )
            ]
            top_decisions.append(claim)
            applied.append({
                "unit": proof["unit"],
                "work_item_id": proof["work_item_id"],
                "contribution_type": proof["contribution_type"],
                **proof["proof"],
            })
        _sync_views(decision)

    lead_after = [
        row for row in decision.get("decisions") or []
        if isinstance(row, dict) and row.get("role") == "lead"
    ]
    if lead_after != lead_before:
        raise AssertionError("协办发布策略不得修改主办 RoleClaim")
    decision["co_policy_release"] = {
        "schema_version": "co-policy-release-runtime/1.0",
        "revision": revision,
        "mode": mode if enabled else "disabled",
        "status": (
            "applied" if applied or protections
            else "observed" if additions
            else "no_change"
        ),
        "proposed_additions": [
            {
                "unit": row["unit"],
                "work_item_id": row["work_item_id"],
                "contribution_type": row["contribution_type"],
                **row["proof"],
            }
            for row in additions
        ],
        "applied_additions": applied,
        "document_co_protections": [
            {
                "unit": row["unit"],
                "work_item_id": row["work_item_id"],
                "contribution_type": row["contribution_type"],
                **row["proof"],
            }
            for row in protections
        ] if enabled and mode == "active_recommendation" else [],
        "applied_removals": [],
        "lead_zero_drift": True,
        "can_auto_submit": False,
        "decision_boundary": (
            "只把当前独立贡献闭合的已有候选加入协办推荐；"
            "不新增候选、不删除已有协办、不修改主办、不自动确权"
        ),
    }
    return decision


def apply_co_release_document_view(decision: dict[str, Any]) -> dict[str, Any]:
    """在文档投影后恢复被正式证明保护的协办，不恢复其他局部角色。"""
    trace = decision.get("co_policy_release") or {}
    if _text(trace.get("mode")) != "active_recommendation":
        return decision
    protected = {
        _text(row.get("unit"))
        for row in [
            *(trace.get("document_co_protections") or []),
            *(trace.get("applied_additions") or []),
        ]
        if isinstance(row, dict) and _text(row.get("unit"))
    }
    if not protected:
        trace["document_view_protections_applied"] = []
        return decision
    lead_units = {_text(unit) for unit in decision.get("lead_units") or []}
    allowed_claim_units = {
        _text(row.get("unit"))
        for row in decision.get("decisions") or []
        if isinstance(row, dict) and row.get("role") == "co"
    }
    restored = sorted((protected & allowed_claim_units) - lead_units)
    decision["co_units"] = sorted({
        *(_text(unit) for unit in decision.get("co_units") or [] if _text(unit)),
        *restored,
    } - lead_units)
    co_phase = decision.get("co_confirmation") or {}
    co_phase["co_units"] = list(decision["co_units"])
    decision["co_confirmation"] = co_phase
    trace["document_view_protections_applied"] = restored
    trace["document_view_boundary"] = (
        "只恢复已有协办RoleClaim且已通过正式治理规则证明的单位；"
        "不得恢复一般WorkItem局部参与者"
    )
    return decision
