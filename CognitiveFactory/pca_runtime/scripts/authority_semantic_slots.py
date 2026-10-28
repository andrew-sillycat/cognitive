#!/usr/bin/env python3
"""Contracts for classifying unresolved authority surfaces into semantic slots."""

from __future__ import annotations

from copy import deepcopy
from typing import Any


SLOT_TYPES = {"业务对象", "作用范围", "职责活动", "交付成果", "无效词面", "待人工"}
FORBIDDEN_FIELDS = {
    "主办", "协办", "可承担角色", "分数", "优先级", "案例ID", "案例标题", "Gold答案"
}


class AuthoritySemanticSlotError(ValueError):
    pass


def semantic_slot_contract(ontology: dict[str, Any]) -> dict[str, Any]:
    contract = (ontology.get("权责单元契约") or {}).get("候选语义槽分类")
    if not isinstance(contract, dict) or not contract:
        raise AuthoritySemanticSlotError("职责与证据本体缺少候选语义槽分类")
    allowed = set((contract.get("允许类型") or {}).keys())
    if allowed != SLOT_TYPES:
        raise AuthoritySemanticSlotError("候选语义槽类型与运行契约不一致")
    return contract


def validate_slot_result(
    raw: dict[str, Any],
    *,
    group: dict[str, Any],
) -> dict[str, Any]:
    forbidden = sorted(FORBIDDEN_FIELDS.intersection(raw))
    if forbidden:
        raise AuthoritySemanticSlotError("语义槽结果含禁止字段: " + ", ".join(forbidden))
    input_id = str(raw.get("输入对象ID") or "").strip()
    if input_id != str(group.get("输入对象ID") or ""):
        raise AuthoritySemanticSlotError("输入对象ID不匹配")
    slot = str(raw.get("语义槽") or "").strip()
    if slot not in SLOT_TYPES:
        raise AuthoritySemanticSlotError(f"语义槽越界: {slot}")
    standard_name = str(raw.get("建议标准名") or "").strip()
    if slot not in {"无效词面", "待人工"} and not standard_name:
        raise AuthoritySemanticSlotError("有效语义槽缺少建议标准名")
    if slot in {"无效词面", "待人工"}:
        standard_name = ""
    return {
        "输入对象ID": input_id,
        "原文词面": deepcopy(group.get("原文词面") or []),
        "语义槽": slot,
        "建议标准名": standard_name or None,
        "理由": str(raw.get("理由") or "").strip(),
        "来源原文ID": deepcopy(group.get("来源原文ID") or []),
        "引用候选ID": deepcopy(group.get("引用候选ID") or []),
    }
