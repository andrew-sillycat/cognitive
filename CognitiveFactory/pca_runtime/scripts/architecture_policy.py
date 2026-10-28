"""快速落地架构策略的确定性投影。

本模块只解释候选证据的来源和关系，不从候选直接生成业务角色。当前以
shadow 模式运行：它为运行轨迹提供主体来源、证明路径、路径冲突和一般
能力压制建议，是否切换候选集合由发布闸控制。
"""

from __future__ import annotations

from collections import defaultdict
from copy import deepcopy
from typing import Any

from responsibility_semantics import semantic_projection

_CURRENT_EXPLICIT_RELATIONS = {
    "lead",
    "co",
    "joint",
    "current_inline_responsibility",
    "explicit_current_responsibility",
    "inline_responsibility_row",
    "source_explicit_current_lead",
    "attachment_current_input",
    "current_action_executor",
}
_ISSUER_ONLY_RELATIONS = {
    "issuer_counterpart",
    "issuer_counterpart_duty_closed",
    "issuer_counterpart_identity_only",
    "counterpart_candidate",
}
_WEAK_RECALL_PATHS = {
    "domain_authority",
    "event_match",
    "vector",
    "source_vector",
    "source_rag",
    "responsibility_fts",
    "city_district_counterpart",
    "mechanism_member",
}
_CLOSED_PATHS = {
    "action_object",
    "action_deliverable",
    "action_responsibility_topic",
    "graph_exact",
    "governed_rule",
    "responsibility_fts",
    "topic_owner_rule",
    "issuer_counterpart_duty_closed",
    "current_responsibility_call",
}


def _source_relation(candidate: dict[str, Any]) -> str:
    source = candidate.get("主体溯源") or {}
    if not isinstance(source, dict):
        source = {}
    return str(
        source.get("源文关系")
        or source.get("source_relation")
        or candidate.get("source_relation")
        or ""
    ).strip()


def actor_origin(candidate: dict[str, Any]) -> str:
    """返回主体在当前文件中的语义来源，不把发文单位当承办主体。"""
    explicit = str(candidate.get("主体来源") or "").strip()
    if explicit:
        return explicit
    if candidate.get("identity_only"):
        return "身份提及"
    relation = _source_relation(candidate)
    paths = {str(value) for value in candidate.get("recall_paths") or []}
    if relation in _ISSUER_ONLY_RELATIONS or paths & _ISSUER_ONLY_RELATIONS:
        return "市区对口映射主体"
    if bool(candidate.get("当前责任明示")) or bool(
        (candidate.get("主体溯源") or {}).get("原文明示")
    ) or relation in _CURRENT_EXPLICIT_RELATIONS or "e1_explicit" in paths:
        return "明示责任主体"
    if paths & _WEAK_RECALL_PATHS:
        return "弱相关召回主体"
    return "职责知识主体"


def proof_basis(candidate: dict[str, Any]) -> str:
    """返回当前候选的证明路径，供资格层和审计层消费。"""
    origin = actor_origin(candidate)
    if origin == "明示责任主体":
        return "当前明示"
    paths = {str(value) for value in candidate.get("recall_paths") or []}
    if any(
        bool(candidate.get(field))
        for field in ("当前对象闭合", "当前交付物闭合", "当前责任主题闭合")
    ) or paths & _CLOSED_PATHS:
        return "权责闭合"
    if origin == "市区对口映射主体":
        return "发文对口身份"
    if candidate.get("retrieval_only"):
        return "弱相关召回"
    return "弱相关召回"


def annotate_candidate(candidate: dict[str, Any]) -> dict[str, Any]:
    """给候选增加中文架构语义，不改变其资格字段和角色字段。"""
    row = deepcopy(candidate)
    row["主体来源"] = actor_origin(row)
    row["证明路径"] = proof_basis(row)
    row["架构策略版本"] = "fast-landing-shadow/1.0"
    return row


def prepare_candidate_rows(
    rows: list[dict[str, Any]],
    *,
    role: str,
    apply_general_suppression: bool = False,
) -> tuple[list[dict[str, Any]], dict[str, Any]]:
    """投影主体来源、路径冲突和一般能力压制建议。

    一般能力压制默认只记录建议，不删除候选。只有发布配置明确启用时，
    才从同一 WorkItem、同一单位的候选中移除一般能力行。
    """
    annotated = [annotate_candidate(row) for row in rows]
    by_item: dict[str, list[dict[str, Any]]] = defaultdict(list)
    for row in annotated:
        by_item[str(row.get("work_item_id") or "")].append(row)

    conflicts: list[dict[str, Any]] = []
    suppressed: list[dict[str, Any]] = []
    for work_item_id, item_rows in by_item.items():
        explicit_units = {
            str(row.get("unit") or "")
            for row in item_rows
            if row.get("证明路径") == "当前明示"
            and str(row.get("unit") or "")
        }
        closed_units = {
            str(row.get("unit") or "")
            for row in item_rows
            if row.get("证明路径") == "权责闭合"
            and str(row.get("unit") or "")
        }
        if role == "lead" and explicit_units and closed_units - explicit_units:
            conflict = {
                "work_item_id": work_item_id,
                "type": "当前明示与静态权责并存",
                "explicit_units": sorted(explicit_units),
                "closed_units": sorted(closed_units),
                "resolution": "当前明示优先，静态权责保留待复核",
            }
            conflicts.append(conflict)
            for row in item_rows:
                if (
                    row.get("证明路径") == "权责闭合"
                    and str(row.get("unit") or "") not in explicit_units
                ):
                    row["证明冲突"] = deepcopy(conflict)

        exact_units = {
            str(row.get("unit") or "")
            for row in item_rows
            if semantic_projection(row)["能力用途"] != "一般能力"
            and row.get("证明路径") == "权责闭合"
            and str(row.get("unit") or "")
        }
        for row in item_rows:
            if semantic_projection(row)["能力用途"] != "一般能力":
                continue
            unit = str(row.get("unit") or "")
            if unit not in exact_units:
                continue
            suppression = {
                "reason": "同一事项同一单位已有权责闭合证据",
                "covered_by_unit": unit,
                "mode": "shadow" if not apply_general_suppression else "active",
            }
            row["一般能力压制建议"] = suppression
            suppressed.append({
                "work_item_id": work_item_id,
                "unit": unit,
                **suppression,
            })

    if apply_general_suppression:
        annotated = [
            row for row in annotated if not row.get("一般能力压制建议")
        ]
    return annotated, {
        "mode": "active" if apply_general_suppression else "shadow",
        "conflicts": conflicts,
        "general_capability_suppression": suppressed,
        "source_row_count": len(rows),
        "projected_row_count": len(annotated),
    }
