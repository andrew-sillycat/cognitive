"""事项级责任矩阵。

这个模块只做一件事：把已经产生的 RoleClaim 放回它所属的 WorkItem，形成
``WorkItem × 单位 × 角色 × 证据`` 的可审计矩阵。它不检索知识、不调用模型，
也不根据单位数量投票产生新的主办/协办。

矩阵的意义是把两个容易混淆的范围固定下来：

* WorkItem 范围：一个单位在某个事项上承担什么角色；
* 文档范围：所有事项角色的并集，只能由前一层聚合得到。

默认以 shadow 方式接入，先完整记录校验结果；显式设为 active 时，只执行
安全边界（缺少事项绑定、集合主体主办、同一事项同一单位主协办冲突和
recall-only 确认），不会新增任何业务单位。
"""

from __future__ import annotations

from collections import defaultdict
from copy import deepcopy
from typing import Any, Iterable


_ROLES = {"lead", "co", "review", "excluded"}

# 这些词只用于二次检查的“待复核原因”标注，不直接把单位降级。
# 原因是同一 WorkItem 的共同主办是合法情况，权限性质不足也不能只靠
# 一个静态标签推导出协办；最终降级必须有独立的协办证明或受限裁决。
_SUPPORT_PERMISSION_HINTS = {
    "资金保障", "专业审核", "提供材料", "指导协调", "属地实施",
    "协助执行", "配合执行", "独立输入", "资金审核", "预算审核",
    "资金", "预算", "审核", "提供", "保障",
}
_CORE_PERMISSION_HINTS = {
    "统筹实施", "组织编制", "审批许可", "行业管理", "汇总报送",
    "核心交付", "主要动作", "最终决定", "组织实施",
}


def _text(value: Any) -> str:
    return str(value or "").strip()


def _is_collective_unit(unit: Any) -> bool:
    """识别集合主体的通用形态，不维护业务单位词表。"""
    value = _text(unit)
    if not value:
        return False
    return (
        value.startswith(("各", "所有"))
        or "成员单位" in value
        or "有关单位" in value
        or "相关部门" in value
        or "各街道" in value
    )


def _ledger_index(ledgers: Iterable[dict[str, Any]]) -> dict[tuple[str, str, str], dict[str, Any]]:
    index: dict[tuple[str, str, str], dict[str, Any]] = {}
    for ledger in ledgers or []:
        if not isinstance(ledger, dict):
            continue
        work_item_id = _text(ledger.get("work_item_id"))
        branch = _text(ledger.get("role_branch"))
        for candidate in ledger.get("rows") or []:
            if not isinstance(candidate, dict):
                continue
            unit = _text(candidate.get("unit"))
            if not work_item_id or not unit:
                continue
            key = (work_item_id, unit, branch)
            old = index.get(key)
            if old is None:
                index[key] = candidate
    return index


def build_responsibility_matrix(
    decision: dict[str, Any],
    work_items: Iterable[dict[str, Any]] | None = None,
    ledgers: Iterable[dict[str, Any]] | None = None,
) -> dict[str, Any]:
    """将裁决结果编译为稳定、可序列化的事项责任矩阵。"""
    known_work_items = {
        _text(item.get("work_item_id")): item
        for item in work_items or []
        if isinstance(item, dict) and _text(item.get("work_item_id"))
    }
    candidates = _ledger_index(ledgers or [])
    rows: list[dict[str, Any]] = []
    for claim in decision.get("decisions") or []:
        if not isinstance(claim, dict):
            continue
        role = _text(claim.get("role"))
        if role not in _ROLES:
            continue
        work_item_id = _text(claim.get("work_item_id"))
        unit = _text(claim.get("unit"))
        branch = "lead" if role == "lead" else "co"
        candidate = (
            candidates.get((work_item_id, unit, branch))
            or candidates.get((work_item_id, unit, ""))
            or {}
        )
        current = claim.get("current_responsibility_claim")
        if not isinstance(current, dict):
            current = {}
        relation = (
            _text(candidate.get("responsibility_relation"))
            or _text(candidate.get("职责关系"))
            or _text(current.get("basis"))
        )
        confirmation = _text(claim.get("confirmation_status")) or "unknown"
        source = _text(claim.get("decision_source")) or "unknown"
        if confirmation == "confirmed" and source in {"deterministic_proof", "deterministic_function"}:
            proof_state = "closed"
        elif confirmation == "suggested":
            proof_state = "semantic_suggestion"
        elif role == "review":
            proof_state = "review"
        else:
            proof_state = "unclosed"
        rows.append({
            "matrix_id": f"matrix:{work_item_id}:{unit}:{role}",
            "work_item_id": work_item_id,
            "unit": unit,
            "role": role,
            "role_before_guard": role,
            "confirmation_status": confirmation,
            "decision_source": source,
            "proof_state": proof_state,
            "contribution_type": relation,
            "responsibility_ids": [
                _text(value) for value in claim.get("responsibility_ids") or [] if _text(value)
            ],
            "evidence_refs": deepcopy(claim.get("evidence_refs") or []),
            "current_responsibility_claim": deepcopy(current),
            "candidate_id": _text(claim.get("candidate_id")),
            "candidate_eligible": bool(candidate.get("eligible_for_adjudication")),
            "retrieval_only": bool(candidate.get("retrieval_only") or candidate.get("candidate_only")),
            "forced_review": bool(candidate.get("forced_review") or candidate.get("review_context_only")),
            "is_collective": _is_collective_unit(unit),
            "work_item_known": work_item_id in known_work_items,
        })

    return {
        "schema_version": "responsibility-matrix-runtime/1.0",
        "rows": rows,
        "work_item_count": len(known_work_items),
        "claim_count": len(rows),
        "decision_boundary": "矩阵记录事项级责任，不以文档级单位计数产生业务答案",
    }


def validate_responsibility_matrix(matrix: dict[str, Any]) -> list[dict[str, Any]]:
    """返回可审计违规；不在本函数中修改 RoleClaim。"""
    rows = [row for row in matrix.get("rows") or [] if isinstance(row, dict)]
    violations: list[dict[str, Any]] = []

    def add(row: dict[str, Any], code: str, detail: str, severity: str = "error") -> None:
        violations.append({
            "code": code,
            "severity": severity,
            "work_item_id": row.get("work_item_id"),
            "unit": row.get("unit"),
            "role": row.get("role"),
            "detail": detail,
        })

    for row in rows:
        role = _text(row.get("role"))
        if role not in _ROLES:
            add(row, "matrix_bad_role", "矩阵角色不在受控范围")
        if not _text(row.get("work_item_id")) or not row.get("work_item_known"):
            add(row, "matrix_missing_work_item", "责任结论没有绑定已编译的 WorkItem")
        if not _text(row.get("unit")):
            add(row, "matrix_missing_unit", "责任结论没有绑定具体单位")
        if role == "lead" and row.get("is_collective"):
            add(row, "collective_cannot_lead", "集合主体只能作为事项协办表达，不能作为主办")
        if role in {"lead", "co"} and row.get("confirmation_status") == "confirmed":
            if row.get("retrieval_only") or row.get("forced_review"):
                add(row, "recall_only_cannot_confirm", "仅召回或强制复核候选不得自动确权")

    by_scope: dict[tuple[str, str], dict[str, dict[str, Any]]] = defaultdict(dict)
    for row in rows:
        if row.get("role") in {"lead", "co"}:
            by_scope[(_text(row.get("work_item_id")), _text(row.get("unit")))][row["role"]] = row
    for (work_item_id, unit), scoped in by_scope.items():
        if "lead" in scoped and "co" in scoped:
            lead = scoped["lead"]
            co = scoped["co"]
            add(co, "same_work_item_lead_co_conflict", f"同一 WorkItem 内 {unit} 同时被标为主办和协办")
            # 这不是缺证据时的排序分数，而是范围不变式；主办优先保留，
            # 由 active guard 将协办降为 review。
            if lead.get("confirmation_status") != "confirmed" and co.get("confirmation_status") == "confirmed":
                add(lead, "same_work_item_lead_co_conflict", "同一单位的主办建议不能与已确认协办并存", "warning")
    return violations


def _permission_hint(candidate: dict[str, Any]) -> str:
    """从候选的受控中文/英文关系中取一个仅供诊断的权限提示。"""
    current_call = candidate.get("当前责任调用") or candidate.get("current_responsibility_call") or {}
    current_claim = candidate.get("current_responsibility_claim") or {}
    values = [
        candidate.get("permission_nature"),
        candidate.get("权限性质"),
        candidate.get("responsibility_relation"),
        candidate.get("职责关系"),
        current_claim.get("basis"),
        current_claim.get("duty"),
        current_call.get("contribution_type"),
        current_call.get("qualification_basis"),
        current_call.get("duty"),
    ]
    return " / ".join(str(v).strip() for v in values if str(v or "").strip())


def analyze_same_work_item_leads(
    decision: dict[str, Any],
    ledgers: Iterable[dict[str, Any]] | None = None,
) -> dict[str, Any]:
    """识别同一 WorkItem 的多主办，并生成二次裁决台账。

    这是一个安全的审计步骤：它只回答“哪里需要二次检查”，不按分数、
    覆盖事项数量或字符串词面自动删除主办。只有后续拿到核心交付物归属、
    当前责任证据和独立协办证明，才允许把某个主办降为协办。
    """
    claims_by_item: dict[str, list[dict[str, Any]]] = defaultdict(list)
    for claim in decision.get("decisions") or []:
        if not isinstance(claim, dict) or _text(claim.get("role")) != "lead":
            continue
        work_item_id = _text(claim.get("work_item_id"))
        unit = _text(claim.get("unit"))
        if work_item_id and unit:
            claims_by_item[work_item_id].append(claim)

    candidate_by_key: dict[tuple[str, str], list[dict[str, Any]]] = defaultdict(list)
    for ledger in ledgers or []:
        if not isinstance(ledger, dict):
            continue
        work_item_id = _text(ledger.get("work_item_id"))
        for row in ledger.get("rows") or []:
            if not isinstance(row, dict):
                continue
            unit = _text(row.get("unit"))
            if work_item_id and unit:
                candidate_by_key[(work_item_id, unit)].append({
                    **row,
                    "_ledger_role_branch": _text(ledger.get("role_branch")),
                })

    checks: list[dict[str, Any]] = []
    for work_item_id, claims in sorted(claims_by_item.items()):
        units = sorted({_text(claim.get("unit")) for claim in claims if _text(claim.get("unit"))})
        if len(units) < 2:
            continue
        candidates = []
        for unit in units:
            rows = candidate_by_key.get((work_item_id, unit), [])
            lead_rows = [row for row in rows if _text(row.get("_ledger_role_branch")) == "lead"]
            co_rows = [row for row in rows if _text(row.get("_ledger_role_branch")) == "co"]
            # 诊断只标注已有事实，不把“没有协办行”解释成协办资格。
            support = [
                _permission_hint(row) for row in [*lead_rows, *co_rows]
                if any(h in _permission_hint(row) for h in _SUPPORT_PERMISSION_HINTS)
            ]
            core = [
                _permission_hint(row) for row in lead_rows
                if any(h in _permission_hint(row) for h in _CORE_PERMISSION_HINTS)
            ]
            candidates.append({
                "unit": unit,
                "lead_claim_count": sum(1 for claim in claims if _text(claim.get("unit")) == unit),
                "has_explicit_claim": any(
                    str((claim.get("current_responsibility_claim") or {}).get("basis") or "").startswith("EXPLICIT")
                    for claim in claims if _text(claim.get("unit")) == unit
                ),
                "core_permission_hints": sorted(set(core)),
                "support_permission_hints": sorted(set(support)),
                "co_evidence_present": bool(co_rows),
            })
        has_explicit = any(item["has_explicit_claim"] for item in candidates)
        has_support_signal = any(item["support_permission_hints"] for item in candidates)
        checks.append({
            "work_item_id": work_item_id,
            "lead_units": units,
            "candidate_facts": candidates,
            "trigger": "same_work_item_multiple_leads",
            "decision": "secondary_adjudication_required",
            "safe_auto_demotion": False,
            "reason": (
                "同一事项出现多个主办；必须比较核心交付物形成权、当前责任证据和独立协办证明"
                + ("；存在明示主责，优先保留明示主体" if has_explicit else "")
                + ("；发现协办性质线索，需复核是否仅为输入/审核/资金职责" if has_support_signal else "")
            ),
        })
    return {
        "schema_version": "same-work-item-lead-check/1.0",
        "trigger_count": len(checks),
        "checks": checks,
        "boundary": "只检查同一 WorkItem；跨 WorkItem 多主办属于合法文档级并集，不触发收敛",
    }


def apply_matrix_guard(
    decision: dict[str, Any],
    matrix: dict[str, Any],
    violations: list[dict[str, Any]],
    *,
    mode: str = "shadow",
) -> dict[str, Any]:
    """active 模式执行安全降级；shadow 模式只写审计。"""
    decision["responsibility_matrix"] = matrix
    decision["responsibility_matrix_validation"] = {
        "passed": not any(v.get("severity") == "error" for v in violations),
        "violations": violations,
        "mode": mode,
    }
    if mode != "active" or not violations:
        return decision

    by_key = {
        (_text(v.get("work_item_id")), _text(v.get("unit")), _text(v.get("role"))): v
        for v in violations
        if v.get("severity") == "error"
    }
    # 只降级模型声明的角色，不删除原始 claim；review 记录仍可进入问诊。
    for claim in decision.get("decisions") or []:
        key = (_text(claim.get("work_item_id")), _text(claim.get("unit")), _text(claim.get("role")))
        violation = by_key.get(key)
        if not violation or claim.get("role") not in {"lead", "co"}:
            continue
        previous = claim.get("role")
        claim["role"] = "review"
        claim["confirmation_status"] = "review"
        claim["matrix_guard"] = violation.get("code")
        claim["role_before_matrix_guard"] = previous
    return decision


def aggregate_matrix_roles(
    matrix: dict[str, Any],
    work_items: Iterable[dict[str, Any]] | None = None,
) -> dict[str, Any]:
    """按事项聚合，再形成文档并集；不以覆盖数、分数或投票选总主办。"""
    rows = [row for row in matrix.get("rows") or [] if isinstance(row, dict)]
    item_ids = [_text(item.get("work_item_id")) for item in work_items or [] if isinstance(item, dict) and _text(item.get("work_item_id"))]
    by_item: dict[str, dict[str, set[str]]] = defaultdict(lambda: {"lead": set(), "co": set(), "review": set()})
    for row in rows:
        role = _text(row.get("role"))
        if role not in {"lead", "co", "review"}:
            continue
        wi = _text(row.get("work_item_id"))
        unit = _text(row.get("unit"))
        if wi and unit:
            by_item[wi][role].add(unit)

    assignments: list[dict[str, Any]] = []
    for wi in item_ids or sorted(by_item):
        scoped = by_item.get(wi, {"lead": set(), "co": set(), "review": set()})
        leads = sorted(scoped["lead"])
        cos = sorted(scoped["co"] - set(leads))
        assignments.append({
            "work_item_id": wi,
            "lead_units": leads,
            "co_units": cos,
            "review_units": sorted(scoped["review"]),
        })
    lead_units = sorted({unit for row in assignments for unit in row["lead_units"]})
    co_units = sorted({unit for row in assignments for unit in row["co_units"]} - set(lead_units))
    return {
        "schema_version": "responsibility-matrix-aggregation/1.0",
        "work_item_assignments": assignments,
        "document_union": {"lead_units": lead_units, "co_units": co_units},
        "aggregation_rule": "先按 WorkItem 聚合，再取角色并集；不跨事项投票",
    }
