#!/usr/bin/env python3
"""Function-first role adjudication over the governed responsibility ledger.

The module does not own business vocabularies, role relations or
evidence paths.  Those remain in ``runtime/data/knowledge/07-系统路由约束.json``.
It only executes the published gate contract and separates three outcomes:

* deterministic candidate qualification/exclusion/review decisions;
* genuinely ambiguous candidates that still need semantic adjudication;
* WorkItems that have no sufficient lead evidence and must be reviewed.

This keeps retrieval and candidate membership from silently becoming roles.
主办候选默认继续语义裁决；只有本体中登记的证明规则闭合时，函数才生成
带当前责任声明的主办结论。协办仍沿用独立贡献的确定性路径。
"""

from __future__ import annotations

from collections import defaultdict
from typing import Any

from runtime_validity import is_runtime_valid
from responsibility_semantics import semantic_projection


def _role_contract(
    rules: dict[str, Any], role: str
) -> tuple[str, dict[str, Any], str]:
    if role not in {"lead", "co"}:
        raise ValueError(f"unsupported function adjudication role: {role}")
    role_name = "主办" if role == "lead" else "协办"
    gate = ((rules.get("角色闸门") or {}).get(role_name) or {})
    if not gate:
        raise ValueError(f"角色闸门缺少 {role_name}")
    return role_name, gate, (
        "eligible_for_lead_adjudication"
        if role == "lead" else "eligible_for_co_adjudication"
    )


def _current_evidence_paths(gate: dict[str, Any]) -> set[str]:
    override = gate.get("不可由gate_deviation覆盖") or {}
    paths = {
        str(value)
        for value in override.get("必须具备任一当前证据路径") or []
        if str(value)
    }
    static_gate = gate.get("静态职责当前证据闸门") or {}
    paths.update(
        str(value)
        for value in static_gate.get("必须命中任一当前证据路径") or []
        if str(value)
    )
    return paths


def _decision(
    candidate_id: str,
    role: str,
    reason_code: str,
    detail: str,
    claim: dict[str, Any] | None = None,
) -> list[Any]:
    return [candidate_id, role, None, [f"{reason_code}: {detail}"], claim]


def _first_fact(
    work_items: dict[str, dict[str, Any]], work_item_id: str, field: str
) -> str:
    item = work_items.get(work_item_id) or {}
    for raw in item.get(field) or []:
        value = str(
            (raw.get("text") if isinstance(raw, dict) else raw) or ""
        ).strip()
        if value:
            return value
    return ""


def _explicit_lead_proof(
    candidate: dict[str, Any],
    proof_rule: dict[str, Any],
) -> bool:
    """Evaluate the ontology's explicit-current-lead proof, without vocabularies."""
    if not bool(proof_rule.get("启用")):
        return False
    conditions = proof_rule.get("条件") or {}
    if str(candidate.get("evidence_grade") or "") not in {
        str(value) for value in conditions.get("证据等级") or []
    }:
        return False
    if bool(conditions.get("原文明示")) and not bool(
        candidate.get("当前责任明示")
        or (candidate.get("主体溯源") or {}).get("原文明示")
        or "e1_explicit" in {
            str(value) for value in candidate.get("recall_paths") or []
        }
    ):
        return False
    source = candidate.get("主体溯源") or {}
    relation = str(
        source.get("源文关系")
        or source.get("source_relation")
        or candidate.get("source_relation")
        or ""
    ).strip()
    allowed_relations = {
        str(value) for value in conditions.get("源文关系") or []
    }
    if allowed_relations and relation not in allowed_relations:
        return False
    allowed_call_sources = {
        str(value)
        for value in conditions.get("当前责任调用来源") or []
        if str(value)
    }
    if allowed_call_sources:
        current_call = candidate.get("当前责任调用") or {}
        if not bool(current_call.get("current")):
            return False
        if str(current_call.get("source_mode") or "") not in allowed_call_sources:
            return False
    if bool(conditions.get("当前责任调用局部绑定必须验证")):
        current_call = candidate.get("当前责任调用") or {}
        if not bool(current_call.get("local_relation_verified")):
            return False
    if str(conditions.get("职责角色") or "") not in {
        str(value) for value in candidate.get("role_eligibility") or []
    }:
        return False
    return bool(candidate.get("是否有效", True))


def _path_closed_lead_proof(
    candidate: dict[str, Any],
    proof_rule: dict[str, Any],
) -> bool:
    """Evaluate a governed proof path without re-implementing business rules.

    The path itself must have been produced by the knowledge compiler.  This
    executor only verifies the common role boundary: active rule, concrete
    in-jurisdiction unit, current lead eligibility and a runtime-valid record.
    It never promotes a generic retrieval path or an identity-only projection.
    """
    if not bool(proof_rule.get("启用")):
        return False
    conditions = proof_rule.get("条件") or {}
    paths = {
        str(value) for value in candidate.get("recall_paths") or [] if str(value)
    }
    required_paths = {
        str(value)
        for value in conditions.get("必须具备任一召回路径") or []
        if str(value)
    }
    if required_paths and not paths.intersection(required_paths):
        return False
    forbidden_paths = {
        str(value)
        for value in conditions.get("禁止单独作为证明的召回路径") or []
        if str(value)
    }
    if forbidden_paths and paths and paths.issubset(forbidden_paths):
        return False
    allowed_grades = {
        str(value) for value in conditions.get("证据等级") or [] if str(value)
    }
    if allowed_grades and str(candidate.get("evidence_grade") or "") not in allowed_grades:
        return False
    current_call = candidate.get("当前责任调用") or {}
    if bool(conditions.get("当前责任调用必须存在")) and not current_call:
        return False
    if bool(conditions.get("当前责任调用必须是当前")) and not bool(
        current_call.get("current")
    ):
        return False
    allowed_call_sources = {
        str(value)
        for value in conditions.get("当前责任调用来源") or []
        if str(value)
    }
    if allowed_call_sources and str(current_call.get("source_mode") or "") not in allowed_call_sources:
        return False
    allowed_call_signals = {
        str(value)
        for value in conditions.get("当前责任关系信号") or []
        if str(value)
    }
    if allowed_call_signals and str(current_call.get("relation_signal") or "") not in allowed_call_signals:
        return False
    allowed_contracts = {
        str(value)
        for value in conditions.get("当前责任契约") or []
        if str(value)
    }
    if allowed_contracts and str(current_call.get("responsibility_contract") or "") not in allowed_contracts:
        return False
    excluded_evidence_terms = {
        str(value)
        for value in conditions.get("证据排除词面") or []
        if str(value)
    }
    if excluded_evidence_terms and not current_call:
        quotes = [
            str(ref.get("quote") or "")
            for ref in candidate.get("evidence_refs") or []
            if isinstance(ref, dict)
        ]
        if any(term in quote for term in excluded_evidence_terms for quote in quotes):
            return False
    if bool(conditions.get("必须是具体单位")) and bool(
        candidate.get("collective_actor")
    ):
        return False
    if candidate.get("external_org") or candidate.get("forced_review"):
        return False
    if candidate.get("retrieval_only"):
        return False
    if candidate.get("suppressed_by") or candidate.get("rule_conflict_suppression"):
        return False
    if str(conditions.get("职责角色") or "") not in {
        str(value) for value in candidate.get("role_eligibility") or []
    }:
        return False
    return bool(candidate.get("是否有效", True))


def _lead_proof_matches(
    candidate: dict[str, Any],
    proof_rule: dict[str, Any],
) -> bool:
    proof_kind = str(proof_rule.get("证明类型") or "当前原文明示").strip()
    if proof_kind == "当前原文明示":
        return _explicit_lead_proof(candidate, proof_rule)
    if proof_kind == "受治理路径闭合":
        return _path_closed_lead_proof(candidate, proof_rule)
    return False


def _proof_claim(
    candidate_id: str,
    candidate: dict[str, Any],
    work_items: dict[str, dict[str, Any]],
    proof_rule: dict[str, Any],
) -> dict[str, Any] | None:
    work_item_id = str(candidate.get("work_item_id") or "")
    action = _first_fact(work_items, work_item_id, "actions")
    object_text = _first_fact(work_items, work_item_id, "objects")
    if not action or not object_text:
        return None
    unit = str(candidate.get("unit") or "")
    return {
        "basis": str(proof_rule.get("证明依据") or "EXPLICIT_CURRENT_LEAD"),
        "action": action,
        "object": object_text,
        "deliverable": _first_fact(work_items, work_item_id, "deliverables") or None,
        "duty": f"{proof_rule.get('名称') or '责任证明'}：{unit}承担当前主责",
        "jurisdiction_match": True,
        "proof_rule_id": str(proof_rule.get("规则ID") or ""),
        "proof_paths": sorted({
            str(value)
            for value in candidate.get("recall_paths") or []
            if str(value)
        }),
    }


def _base_classification(
    candidate: dict[str, Any],
    *,
    role_name: str,
    gate: dict[str, Any],
    gate_key: str,
) -> tuple[str, str, str]:
    """Return ``(outcome, reason_code, detail)`` for one candidate.

    ``outcome`` is one of ``confirmable``, ``review`` or ``excluded``.
    Lead ambiguity is resolved later at WorkItem scope.
    """
    relation = str(candidate.get("responsibility_relation") or "")
    grade = str(candidate.get("evidence_grade") or "")
    enabled = is_runtime_valid(candidate)
    paths = {
        str(value) for value in candidate.get("recall_paths") or [] if str(value)
    }
    role_eligibility = {
        str(value) for value in candidate.get("role_eligibility") or []
    }
    allowed_permissions = {
        str(value)
        for value in gate.get("允许权限性质")
        or gate.get("允许职责关系")
        or []
        if str(value)
    } if role_name != "主办" else set()
    current_paths = _current_evidence_paths(gate)
    has_current_evidence = bool(paths & current_paths) or grade == "E1"

    if candidate.get("external_org"):
        return "excluded", "FUNC-EXTERNAL", "区外主体不在当前直接分办范围"
    if candidate.get("suppressed_by") or candidate.get("rule_conflict_suppression"):
        return "excluded", "FUNC-SUPPRESSED", "已被受治理的优先级或冲突规则压制"
    if candidate.get("excluded_all_responsibilities"):
        return "excluded", "FUNC-NO-DUTY", "当前事项未命中可用职责证据"
    if role_name not in role_eligibility:
        return "excluded", "FUNC-ROLE-INELIGIBLE", "职责关系不支持当前角色"
    permissions = set(semantic_projection(candidate)["权限性质"])
    if allowed_permissions and not (
        permissions & allowed_permissions or relation in allowed_permissions
    ):
        return "excluded", "FUNC-RELATION-BLOCKED", "职责关系未进入当前角色闸门"
    if candidate.get("retrieval_only"):
        return "excluded", "FUNC-RETRIEVAL-ONLY", "检索命中只能召回候选，不能定责"
    if not enabled or candidate.get("forced_review"):
        if has_current_evidence:
            return "review", "FUNC-KNOWLEDGE-REVIEW", "当前证据存在，但职责知识未生效"
        return "excluded", "FUNC-CANDIDATE-ONLY", "无效职责不得进入角色裁决"
    if grade not in {"E1", "E2"}:
        return "excluded", "FUNC-LOW-EVIDENCE", "E3及以下证据只用于召回"
    # ``eligible_for_co_adjudication`` means the row may enter semantic
    # adjudication; it is deliberately not a deterministic co proof.  A flat
    # current responsibility list can therefore be visible to the model
    # without turning every named unit into a final co decision.
    flat_current_co_fact = (
        role_name == "协办"
        and "inline_responsibility_row" in paths
        and any(
            isinstance(fact, dict)
            and str(fact.get("scope") or "") == "current_inline_responsibility"
            and str(fact.get("grade") or "") == "E1"
            for fact in candidate.get("structured_source_facts") or []
        )
    )
    if role_name == "协办" and flat_current_co_fact:
        return "semantic", "FUNC-SEMANTIC-CANDIDATE", "当前证据交由协办语义裁决"
    # build_adjudication_wire projects the role-specific boolean to the
    # protocol-neutral ``eligible_for_adjudication`` field.  Read it first;
    # direct callers may still provide the role-specific field.
    candidate_is_eligible = bool(
        candidate.get(
            "eligible_for_adjudication",
            candidate.get(gate_key),
        )
    )
    if candidate_is_eligible:
        if role_name == "协办":
            return "semantic", "FUNC-SEMANTIC-CANDIDATE", (
                "布尔资格允许进入协办语义裁决，但不直接等于协办结论"
            )
        detail = (
            "已批准责任链具备主办语义裁决资格"
        )
        return "confirmable", "FUNC-GATE-PASS", detail
    if has_current_evidence:
        return "review", "FUNC-NOT-ELIGIBLE", "存在当前证据但责任闭合不完整"
    return "excluded", "FUNC-NO-CURRENT-EVIDENCE", "只有静态职责或主题相关性"


def plan_function_adjudication(
    candidate_index: dict[str, dict[str, Any]],
    *,
    role: str,
    rules: dict[str, Any],
    work_item_ids: list[str] | None = None,
    work_items: dict[str, dict[str, Any]] | None = None,
    reasoning_rules: dict[str, Any] | None = None,
) -> dict[str, Any]:
    """Compile deterministic decisions and the residual semantic workload.

    本体证明闭合的主办候选直接生成 RoleClaim；其余候选保留给语义裁决。
    协办保留独立贡献的确定性路径。
    """
    role_name, gate, gate_key = _role_contract(rules, role)
    by_item: dict[str, list[tuple[str, dict[str, Any], tuple[str, str, str]]]] = (
        defaultdict(list)
    )
    for candidate_id, candidate in candidate_index.items():
        work_item_id = str(candidate.get("work_item_id") or "")
        by_item[work_item_id].append((
            candidate_id,
            candidate,
            _base_classification(
                candidate,
                role_name=role_name,
                gate=gate,
                gate_key=gate_key,
            ),
        ))

    decisions: list[list[Any]] = []
    residual_ids: list[str] = []
    unresolved: list[dict[str, Any]] = []
    trace: list[dict[str, Any]] = []
    architecture_traces: dict[str, dict[str, Any]] = {}
    resolved_items: set[str] = set()
    locked_lead_by_work_item: dict[str, list[str]] = {}
    proof_rules = [
        row for row in (reasoning_rules or {}).get("主办证明规则") or []
        if isinstance(row, dict) and str(row.get("适用角色") or "") == "主办"
    ]

    def proof_rule_for(
        candidate: dict[str, Any],
    ) -> dict[str, Any] | None:
        for rule in proof_rules:
            if _lead_proof_matches(candidate, rule):
                if _proof_claim(
                    str(candidate.get("candidate_id") or ""),
                    candidate,
                    work_items or {},
                    rule,
                ) is not None:
                    return rule
        return None

    for work_item_id, rows in sorted(by_item.items()):
        for _, candidate, _ in rows:
            policy_trace = candidate.get("架构策略")
            if isinstance(policy_trace, dict):
                architecture_traces[work_item_id] = {
                    "work_item_id": work_item_id,
                    **policy_trace,
                }
        confirmable = [row for row in rows if row[2][0] == "confirmable"]
        confirmed_ids: set[str] = set()
        if role == "co":
            confirmed_ids = {row[0] for row in confirmable}
        elif confirmable:
            proof_rows = [
                row for row in confirmable
                if proof_rule_for(row[1]) is not None
            ]
            if proof_rows:
                confirmed_ids = {row[0] for row in proof_rows}
                locked_lead_by_work_item[work_item_id] = sorted(
                    str(row[1].get("unit") or "") for row in proof_rows
                )
                residual_ids.extend(
                    row[0] for row in confirmable if row[0] not in confirmed_ids
                )
            else:
                residual_ids.extend(row[0] for row in confirmable)

        for candidate_id, candidate, classification in rows:
            outcome, reason_code, detail = classification
            if candidate_id in confirmed_ids:
                proof_rule = proof_rule_for(candidate) if role == "lead" else {}
                decisions.append(
                    _decision(
                        candidate_id,
                        role,
                        "ONTOLOGY-PROOF" if role == "lead" else reason_code,
                        str(proof_rule.get("名称") or detail)
                        if role == "lead" else detail,
                        _proof_claim(
                            candidate_id, candidate, work_items or {}, proof_rule
                        ) if role == "lead" else None,
                    )
                )
                resolved_items.add(work_item_id)
            elif candidate_id in residual_ids:
                continue
            elif outcome == "semantic":
                residual_ids.append(candidate_id)
            elif outcome == "review":
                decisions.append(
                    _decision(candidate_id, "review", reason_code, detail)
                )
            elif outcome == "excluded":
                decisions.append(
                    _decision(candidate_id, "excluded", reason_code, detail)
                )

        trace.append({
            "work_item_id": work_item_id,
            "candidate_count": len(rows),
            "confirmed_candidate_ids": sorted(confirmed_ids),
            "residual_candidate_ids": sorted(
                row[0] for row in confirmable if row[0] not in confirmed_ids
            ),
            "review_candidate_ids": sorted(
                row[0] for row in rows if row[2][0] == "review"
            ),
            "ontology_proof_candidate_ids": sorted(confirmed_ids) if role == "lead" else [],
        })

    if role == "lead":
        expected_items = {
            str(value) for value in (work_item_ids or list(by_item)) if str(value)
        }
        residual_items = {
            str(candidate_index[candidate_id].get("work_item_id") or "")
            for candidate_id in residual_ids
            if candidate_id in candidate_index
        }
        review_items = {
            str(candidate.get("work_item_id") or "")
            for candidate_id, candidate in candidate_index.items()
            if any(
                decision[0] == candidate_id and decision[1] == "review"
                for decision in decisions
            )
        }
        for work_item_id in sorted(
            expected_items - resolved_items - residual_items - review_items
        ):
            unresolved.append({
                "work_item_id": work_item_id,
                "reason": "no_high_confidence_lead_candidate",
                "detail": "当前责任交付没有形成可自动确认的主办责任链",
            })

    return {
        "schema_version": "function-adjudication-plan/1.0",
        "role": role,
        "decisions": decisions,
        "residual_candidate_ids": sorted(set(residual_ids)),
        "unresolved": unresolved,
        "trace": trace,
        "架构策略": {
            "mode": "shadow",
            "function_first": "active",
            "general_suppression": "shadow",
            "work_items": [
                architecture_traces[item_id]
                for item_id in sorted(architecture_traces)
            ],
            "decision_boundary": (
                "主体来源、证明冲突和一般能力压制只记录运行建议；"
                "未通过发布闸前不得改变角色输出"
            ),
        },
        "locked_lead_by_work_item": locked_lead_by_work_item,
        "decision_boundary": (
            "函数只执行本体登记的闭合证明与已发布候选资格；未闭合主办语义交给LLM，"
            "E3/纯检索不得定责，低证据当前责任转人工"
        ),
    }
