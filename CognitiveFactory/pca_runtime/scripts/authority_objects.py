#!/usr/bin/env python3
"""Deterministic contracts for authority-object governance candidates."""

from __future__ import annotations

import hashlib
from collections import defaultdict
from copy import deepcopy
from typing import Any


CONCLUSIONS = {"新建概念", "映射已发布", "不是对象", "待人工"}
FORBIDDEN_FIELDS = {
    "主办",
    "协办",
    "可承担角色",
    "分数",
    "优先级",
    "案例ID",
    "案例标题",
    "Gold答案",
}
QUOTE_PAIRS = (("“", "”"), ("‘", "’"), ('"', '"'), ("'", "'"))


class AuthorityObjectError(ValueError):
    """Raised when an object-governance result violates the contract."""


def _digest(*values: Any) -> str:
    payload = "\x1f".join(str(value or "").strip() for value in values)
    return hashlib.sha256(payload.encode("utf-8")).hexdigest()[:16]


def normalize_surface(value: Any) -> str:
    """Remove non-semantic outer quotation marks without rewriting content."""

    result = "".join(str(value or "").strip().split())
    changed = True
    while changed and len(result) >= 2:
        changed = False
        for opening, closing in QUOTE_PAIRS:
            if result.startswith(opening) and result.endswith(closing):
                result = result[len(opening):len(result) - len(closing)].strip()
                changed = True
                break
    return result


def surface_group_id(normalized_surface: str) -> str:
    return f"object-surface:{_digest(normalized_surface)}"


def object_candidate_id(parent_id: str, standard_name: str) -> str:
    return f"object-candidate:{_digest(parent_id, standard_name)}"


def object_governance_contract(ontology: dict[str, Any]) -> dict[str, Any]:
    contract = (
        (ontology.get("权责单元契约") or {}).get("对象治理契约")
    )
    if not isinstance(contract, dict) or not contract:
        raise AuthorityObjectError("职责与证据本体缺少对象治理契约")
    return contract


def published_object_catalog(concepts: dict[str, Any]) -> dict[str, dict[str, Any]]:
    return {
        str(row.get("概念ID") or ""): row
        for row in concepts.get("对象概念") or []
        if isinstance(row, dict)
        and row.get("状态") == "已发布"
        and str(row.get("概念ID") or "")
    }


def build_surface_groups(workbench: dict[str, Any]) -> list[dict[str, Any]]:
    """Group only mechanically equivalent source surfaces."""

    groups: dict[str, dict[str, Any]] = {}
    for unit in workbench.get("权责单元工作台") or []:
        if not isinstance(unit, dict):
            continue
        for raw_surface in unit.get("对象词面") or []:
            raw_surface = str(raw_surface or "").strip()
            normalized = normalize_surface(raw_surface)
            if not normalized:
                continue
            group_id = surface_group_id(normalized)
            group = groups.setdefault(
                group_id,
                {
                    "输入对象ID": group_id,
                    "归一词面": normalized,
                    "原文词面": [],
                    "来源原文ID": [],
                    "引用候选ID": [],
                    "证据样本": [],
                },
            )
            if raw_surface not in group["原文词面"]:
                group["原文词面"].append(raw_surface)
            source_id = str(unit.get("原文ID") or "")
            candidate_id = str(unit.get("候选ID") or "")
            if source_id and source_id not in group["来源原文ID"]:
                group["来源原文ID"].append(source_id)
            if candidate_id and candidate_id not in group["引用候选ID"]:
                group["引用候选ID"].append(candidate_id)
            sample = {
                "组织": unit.get("组织"),
                "证据片段": unit.get("证据片段"),
                "权责性质": unit.get("权责性质"),
                "程序阶段": unit.get("程序阶段"),
            }
            if sample not in group["证据样本"] and len(group["证据样本"]) < 3:
                group["证据样本"].append(sample)
    return sorted(groups.values(), key=lambda row: row["归一词面"])


def validate_assignment(
    raw: dict[str, Any],
    *,
    group: dict[str, Any],
    published_ids: set[str],
) -> dict[str, Any]:
    for field in FORBIDDEN_FIELDS:
        if field in raw:
            raise AuthorityObjectError(f"对象治理结果含禁止字段: {field}")
    input_id = str(raw.get("输入对象ID") or "").strip()
    if input_id != group["输入对象ID"]:
        raise AuthorityObjectError("输入对象ID不匹配")
    conclusion = str(raw.get("结论") or "").strip()
    if conclusion not in CONCLUSIONS:
        raise AuthorityObjectError(f"对象治理结论越界: {conclusion}")
    standard_name = str(raw.get("标准名称") or "").strip()
    parent_id = str(raw.get("父对象ID") or "").strip()
    published_id = str(raw.get("已发布对象ID") or "").strip()
    if conclusion == "新建概念":
        if not standard_name:
            raise AuthorityObjectError("新建概念缺少标准名称")
        if parent_id not in published_ids:
            raise AuthorityObjectError("新建概念的父对象ID未发布")
        if published_id:
            raise AuthorityObjectError("新建概念不得同时映射已发布对象")
    elif conclusion == "映射已发布":
        if published_id not in published_ids:
            raise AuthorityObjectError("映射目标不是已发布对象")
        parent_id = ""
        standard_name = ""
    else:
        parent_id = ""
        published_id = ""
        if conclusion == "不是对象":
            standard_name = ""
    return {
        "输入对象ID": input_id,
        "结论": conclusion,
        "标准名称": standard_name or None,
        "父对象ID": parent_id or None,
        "已发布对象ID": published_id or None,
        "定义": str(raw.get("定义") or "").strip() or None,
        "理由": str(raw.get("理由") or "").strip(),
    }


def compile_object_candidates(
    assignments: list[dict[str, Any]],
    *,
    groups_by_id: dict[str, dict[str, Any]],
) -> dict[str, Any]:
    """Compile normalized assignments into review-only concept candidates."""

    concepts: dict[tuple[str, str], dict[str, Any]] = {}
    mappings: list[dict[str, Any]] = []
    non_objects: list[dict[str, Any]] = []
    manual: list[dict[str, Any]] = []
    for assignment in assignments:
        group = groups_by_id[assignment["输入对象ID"]]
        conclusion = assignment["结论"]
        if conclusion == "新建概念":
            key = (str(assignment["父对象ID"]), str(assignment["标准名称"]))
            row = concepts.setdefault(
                key,
                {
                    "对象候选ID": object_candidate_id(*key),
                    "标准名称": key[1],
                    "父对象ID": key[0],
                    "定义": assignment.get("定义"),
                    "原文词面": [],
                    "来源原文ID": [],
                    "输入对象ID": [],
                    "审核状态": "待复核",
                },
            )
            for field, values in (
                ("原文词面", group["原文词面"]),
                ("来源原文ID", group["来源原文ID"]),
                ("输入对象ID", [group["输入对象ID"]]),
            ):
                row[field] = sorted(set(row[field]) | set(values))
        elif conclusion == "映射已发布":
            mappings.append({
                "输入对象ID": group["输入对象ID"],
                "原文词面": deepcopy(group["原文词面"]),
                "已发布对象ID": assignment["已发布对象ID"],
                "来源原文ID": deepcopy(group["来源原文ID"]),
                "审核状态": "待复核",
            })
        elif conclusion == "不是对象":
            non_objects.append({**deepcopy(group), "治理理由": assignment.get("理由")})
        else:
            manual.append({**deepcopy(group), "治理理由": assignment.get("理由")})
    return {
        "对象概念候选": sorted(concepts.values(), key=lambda row: (row["父对象ID"], row["标准名称"])),
        "已发布对象映射候选": mappings,
        "非对象候选": non_objects,
        "待人工对象": manual,
    }
