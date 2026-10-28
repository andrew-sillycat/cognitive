"""Canonical semantic projection for responsibility records.

The authoritative knowledge uses Chinese semantic fields.  A narrow legacy
adapter remains here only for replay fixtures and rule-generated candidates;
it is never written back to ``04-职责知识.json``.
"""

from __future__ import annotations

from typing import Any


_LEGACY_TO_SEMANTIC = {
    "GENERAL_CAPABILITY": ("一般能力", ()),
    "OWNS_CORE_DELIVERABLE": ("责任能力", ("核心交付",)),
    "OWNS_PRIMARY_ACTION": ("责任能力", ("核心动作",)),
    "FORMALLY_RESPONDS_OR_SUBMITS": ("责任能力", ("正式答复报送",)),
    "DIRECT_BUSINESS_RESPONSIBILITY": ("责任能力", ("直接业务职责",)),
    "CO_EXECUTES_REQUIRED_ACTION": ("责任能力", ("独立执行",)),
    "CO_EXECUTE": ("责任能力", ("独立执行",)),
    "PROVIDES_REQUIRED_INPUT": ("责任能力", ("必要输入",)),
    "PROVIDE_INPUT": ("责任能力", ("必要输入",)),
    "PERFORMS_REQUIRED_REVIEW": ("责任能力", ("专业审核",)),
    "PERFORM_REVIEW": ("责任能力", ("专业审核",)),
    "IMPLEMENTS_IN_TERRITORY": ("责任能力", ("属地实施",)),
    "IMPLEMENT_IN_TERRITORY": ("责任能力", ("属地实施",)),
}

_SEMANTIC_PERMISSIONS = {
    "核心交付", "核心动作", "正式答复报送", "直接业务职责",
    "独立执行", "必要输入", "专业审核", "属地实施",
}


def semantic_projection(record: dict[str, Any]) -> dict[str, Any]:
    """Return ``(能力用途, 权限性质)`` without mutating the record."""

    permissions = record.get("权限性质")
    if permissions is None:
        permissions = record.get("permission_natures")
    if isinstance(permissions, str):
        permissions = [permissions] if permissions.strip() else []
    permissions = [str(item).strip() for item in permissions or [] if str(item).strip()]
    usage = str(record.get("能力用途") or record.get("ability_usage") or "").strip()
    if not usage and not permissions:
        legacy = str(
            record.get("职责关系")
            or record.get("responsibility_relation")
            or ""
        ).strip()
        if legacy in _SEMANTIC_PERMISSIONS or legacy == "一般能力":
            usage = "责任能力" if legacy != "一般能力" else "一般能力"
            legacy_permissions = () if legacy == "一般能力" else (legacy,)
        else:
            usage, legacy_permissions = _LEGACY_TO_SEMANTIC.get(
                legacy, ("", ())
            )
        if legacy_permissions:
            permissions = list(legacy_permissions)
    if not usage:
        usage = "责任能力" if permissions else "一般能力"
    return {
        "能力用途": usage,
        "权限性质": permissions,
        "旧关系兼容": str(
            record.get("职责关系")
            or record.get("responsibility_relation")
            or ""
        ).strip(),
    }

def is_recall_only(record: dict[str, Any]) -> bool:
    projection = semantic_projection(record)
    return projection["能力用途"] == "一般能力" or not projection["权限性质"]


def has_permission(record: dict[str, Any], *names: str) -> bool:
    wanted = {str(name).strip() for name in names if str(name).strip()}
    return bool(wanted & set(semantic_projection(record)["权限性质"]))
