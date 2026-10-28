#!/usr/bin/env python3
"""Boolean role constraint solver over closed responsibility proofs."""

from __future__ import annotations

from collections import defaultdict
from typing import Any


def _collective(unit: str) -> bool:
    return unit.startswith("各") or "成员单位" in unit or "有关单位" in unit or "相关部门" in unit


class RoleConstraintSolver:
    def __init__(self, policy: dict[str, Any]) -> None:
        self.lead_order = [str(value) for value in policy.get("主办证明顺序") or []]

    def solve_item(self, fact: dict[str, Any], proofs: list[dict[str, Any]]) -> dict[str, Any]:
        closed = [row for row in proofs if row.get("证明状态") == "闭合"]
        lead_by_type: dict[str, set[str]] = defaultdict(set)
        proof_ids_by_unit: dict[str, list[str]] = defaultdict(list)
        for proof in closed:
            unit = str(proof.get("单位") or "")
            if not unit:
                continue
            proof_ids_by_unit[unit].append(str(proof.get("证明ID") or ""))
            if proof.get("拟议角色") == "主办" and not _collective(unit):
                lead_by_type[str(proof.get("证明类型") or "")].add(unit)

        selected_leads: list[str] = []
        status = "review"
        reason = "没有闭合的主办证明"
        selected_type = None
        for proof_type in self.lead_order:
            units = sorted(lead_by_type.get(proof_type, set()))
            if not units:
                continue
            selected_type = proof_type
            if len(units) == 1 or proof_type == "当前明示牵头":
                selected_leads = units
                status = "resolved"
                reason = f"按{proof_type}确定"
            else:
                status = "review"
                reason = f"{proof_type}存在多个不同单位且无共同主责明示"
            break

        co_units = sorted({
            str(proof.get("单位") or "")
            for proof in closed
            if proof.get("拟议角色") == "协办"
            and str(proof.get("单位") or "")
            and str(proof.get("单位") or "") not in selected_leads
        })
        return {
            "事项ID": fact.get("事项ID"),
            "状态": status,
            "主办单位": selected_leads,
            "协办单位": co_units,
            "主办证明类型": selected_type,
            "理由": reason,
            "证明ID": {
                unit: sorted(set(proof_ids_by_unit[unit]))
                for unit in [*selected_leads, *co_units]
            },
        }

    def solve_case(self, case_id: str, facts: list[dict[str, Any]], proofs: list[dict[str, Any]]) -> dict[str, Any]:
        by_item: dict[str, list[dict[str, Any]]] = defaultdict(list)
        for proof in proofs:
            by_item[str(proof.get("事项ID") or "")].append(proof)
        assignments = [self.solve_item(fact, by_item.get(str(fact.get("事项ID") or ""), [])) for fact in facts]
        lead_units = sorted({unit for row in assignments for unit in row["主办单位"]})
        co_units = sorted({unit for row in assignments for unit in row["协办单位"] if unit not in lead_units})
        return {
            "schema_version": "proof-v2-shadow-result/1.0",
            "case_id": case_id,
            "status": "resolved" if assignments and all(row["状态"] == "resolved" for row in assignments) else "review",
            "lead_units": lead_units,
            "co_units": co_units,
            "work_item_assignments": assignments,
            "can_auto_submit": False,
            "decision_boundary": "影子结果，不改变runtime正式输出",
        }
