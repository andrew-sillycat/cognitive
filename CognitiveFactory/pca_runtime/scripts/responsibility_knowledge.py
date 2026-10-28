#!/usr/bin/env python3
"""Load the nested responsibility knowledge source and compile runtime views.

``04-职责知识.json`` is the sole authoritative responsibility asset.  Source
evidence owns its compiled responsibility units; unresolved legacy units stay
in a separate review collection.  Runtime consumers use the flat projections
returned here and never maintain a second JSON copy.
"""

from __future__ import annotations

import json
from copy import deepcopy
from pathlib import Path
from typing import Any


RESPONSIBILITY_KNOWLEDGE_FILE = "04-职责知识.json"
NESTED_UNITS_FIELD = "职责单元"
AUTHORITY_UNITS_FIELD = "权责单元"
UNRESOLVED_UNITS_FIELD = "待核实知识"

_INHERITED_FIELDS = {
    "单位简称": "单位简称",
    "单位全称": "单位全称",
    "科室": "科室",
    "职责原文": "原文",
    "锚点": "锚点",
}


def read_responsibility_knowledge(path: Path) -> dict[str, Any]:
    return json.loads(Path(path).read_text(encoding="utf-8"))


def compile_responsibility_views(
    payload: dict[str, Any],
) -> tuple[dict[str, Any], dict[str, Any]]:
    """Compile source and flat-unit views without changing business meaning."""

    source_records: list[dict[str, Any]] = []
    compiled_units: list[tuple[int | None, dict[str, Any]]] = []
    seen_source_ids: set[str] = set()
    seen_unit_ids: set[str] = set()

    for raw_source in payload.get("records") or []:
        if not isinstance(raw_source, dict):
            continue
        source = deepcopy(raw_source)
        nested_units = source.pop(NESTED_UNITS_FIELD, []) or []
        source_id = str(source.get("原文ID") or "").strip()
        if not source_id:
            raise ValueError("职责原文缺少原文ID")
        if source_id in seen_source_ids:
            raise ValueError(f"职责原文ID重复: {source_id}")
        seen_source_ids.add(source_id)
        source_records.append(source)

        for raw_unit in nested_units:
            if not isinstance(raw_unit, dict):
                continue
            unit = deepcopy(raw_unit)
            compile_order = unit.pop("编译序号", None)
            unit["原文ID"] = source_id
            for target_field, source_field in _INHERITED_FIELDS.items():
                if target_field not in unit and source_field in source:
                    unit[target_field] = deepcopy(source[source_field])
            unit_id = str(unit.get("职责ID") or "").strip()
            if not unit_id:
                raise ValueError(f"原文 {source_id} 下的职责单元缺少职责ID")
            if unit_id in seen_unit_ids:
                raise ValueError(f"职责ID重复: {unit_id}")
            seen_unit_ids.add(unit_id)
            compiled_units.append((compile_order, unit))

    for raw_unit in payload.get(UNRESOLVED_UNITS_FIELD) or []:
        if not isinstance(raw_unit, dict):
            continue
        unit = deepcopy(raw_unit)
        compile_order = unit.pop("编译序号", None)
        unit_id = str(unit.get("职责ID") or "").strip()
        if not unit_id:
            raise ValueError("待核实职责知识缺少职责ID")
        if unit_id in seen_unit_ids:
            raise ValueError(f"职责ID重复: {unit_id}")
        seen_unit_ids.add(unit_id)
        compiled_units.append((compile_order, unit))

    compiled_units.sort(
        key=lambda item: (
            item[0] is None,
            item[0] if item[0] is not None else 0,
        )
    )
    unit_records = [unit for _, unit in compiled_units]

    revision = str(payload.get("revision") or "runtime")
    source_payload = {
        "schema_version": "futian-responsibility-source-view/1.0",
        "revision": revision,
        "status": payload.get("status", "active"),
        "purpose": "由嵌套职责知识编译的职责原文只读视图",
        "records": source_records,
    }
    unit_payload = {
        "schema_version": "futian-responsibility-unit-view/1.0",
        "revision": revision,
        "status": payload.get("status", "active"),
        "purpose": "由嵌套职责知识编译的扁平职责单元只读视图",
        "runtime_status_contract": deepcopy(
            payload.get("职责单元契约") or {}
        ),
        "records": unit_records,
    }
    return source_payload, unit_payload


def load_responsibility_views(
    path: Path,
) -> tuple[dict[str, Any], dict[str, Any], dict[str, Any]]:
    payload = read_responsibility_knowledge(path)
    source_payload, unit_payload = compile_responsibility_views(payload)
    return payload, source_payload, unit_payload


def compile_authority_unit_views(
    payload: dict[str, Any],
) -> dict[str, Any]:
    """Compile only published ``权责单元`` into a read-only shadow view.

    The authority-unit contract is deliberately separate from the legacy
    ``职责单元`` view.  A unit is indexed only when it carries an explicit
    production validity marker; candidate/review records remain outside the
    runtime index.  Parent source fields are inherited for traceability.
    """

    records: list[dict[str, Any]] = []
    seen: set[str] = set()
    for source in payload.get("records") or []:
        if not isinstance(source, dict):
            continue
        source_id = str(source.get("原文ID") or "").strip()
        for raw_unit in source.get(AUTHORITY_UNITS_FIELD) or []:
            if not isinstance(raw_unit, dict):
                continue
            unit = deepcopy(raw_unit)
            unit_id = str(unit.get("权责ID") or "").strip()
            if not unit_id:
                continue
            valid = unit.get("是否有效") in (True, "true", "有效", "已发布")
            if not valid or unit_id in seen:
                continue
            seen.add(unit_id)
            unit["原文ID"] = source_id
            for target_field, source_field in _INHERITED_FIELDS.items():
                if target_field not in unit and source_field in source:
                    unit[target_field] = deepcopy(source[source_field])
            unit["组织"] = str(unit.get("组织") or source.get("单位简称") or "")
            records.append(unit)

    return {
        "schema_version": "futian-authority-unit-view/1.0",
        "revision": str(payload.get("revision") or "runtime"),
        "status": payload.get("status", "active"),
        "purpose": "由已发布权责单元编译的影子查询视图，不保存角色结论",
        "records": records,
    }


def load_authority_unit_views(path: Path) -> tuple[dict[str, Any], dict[str, Any]]:
    """Load the source payload and its published authority-unit shadow view."""

    payload = read_responsibility_knowledge(path)
    return payload, compile_authority_unit_views(payload)


def replace_responsibility_views(
    payload: dict[str, Any],
    source_records: list[dict[str, Any]],
    unit_records: list[dict[str, Any]],
) -> dict[str, Any]:
    """Replace compiled views while preserving the nested authority contract."""

    updated = deepcopy(payload)
    nested_sources = [deepcopy(row) for row in source_records]
    source_by_id: dict[str, dict[str, Any]] = {}
    for source in nested_sources:
        source_id = str(source.get("原文ID") or "").strip()
        if not source_id:
            raise ValueError("职责原文缺少原文ID")
        source[NESTED_UNITS_FIELD] = []
        source_by_id[source_id] = source

    unresolved: list[dict[str, Any]] = []
    for compile_order, raw_unit in enumerate(unit_records):
        unit = deepcopy(raw_unit)
        source_id = str(unit.pop("原文ID", None) or "").strip()
        source = source_by_id.get(source_id)
        unit["编译序号"] = compile_order
        if source is None:
            if source_id:
                unit["原文ID"] = source_id
            unresolved.append(unit)
            continue
        for unit_field, source_field in _INHERITED_FIELDS.items():
            if unit.get(unit_field) == source.get(source_field):
                unit.pop(unit_field, None)
        source[NESTED_UNITS_FIELD].append(unit)

    updated["records"] = nested_sources
    updated[UNRESOLVED_UNITS_FIELD] = unresolved
    return updated
