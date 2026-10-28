#!/usr/bin/env python3
"""职责知识的单一运行有效性契约。

来源、语义和角色审核属于治理域，不得进入模型运行载荷。运行时只读取
``是否有效``；旧字段仅用于迁移期间兼容，不能作为新的持久化契约。
"""

from __future__ import annotations

from typing import Any


RUNTIME_VALIDITY_FIELD = "是否有效"
LEGACY_MANAGEMENT_FIELDS = (
    "知识状态",
    "source_status",
    "semantic_status",
    "role_status",
    "runtime_effect",
)


def is_runtime_valid(record: dict[str, Any], *, default: bool = False) -> bool:
    """返回职责或运行时候选是否允许进入生产裁决。"""
    if RUNTIME_VALIDITY_FIELD in record:
        return record.get(RUNTIME_VALIDITY_FIELD) is True

    # 迁移兼容：旧知识的 candidate 仍是可检索运行资产；它不是最终角色
    # 结论。只有明确隔离/废弃的资产才被视为无效。新写入数据不得再依赖
    # 这些旧字段。
    runtime_effect = str(record.get("runtime_effect") or "").strip()
    if runtime_effect:
        return runtime_effect not in {"quarantine", "disabled", "deprecated"}
    status = str(
        record.get("知识状态") or record.get("knowledge_status") or ""
    ).strip()
    if status:
        return status not in {"quarantined", "quarantine", "disabled", "deprecated"}
    return default


def runtime_projection(
    record: dict[str, Any],
    *,
    default: bool = False,
) -> dict[str, Any]:
    """生成不含治理状态的运行时职责投影。"""
    projected = dict(record)
    projected[RUNTIME_VALIDITY_FIELD] = is_runtime_valid(
        record, default=default
    )
    for field in LEGACY_MANAGEMENT_FIELDS:
        projected.pop(field, None)
    return projected
