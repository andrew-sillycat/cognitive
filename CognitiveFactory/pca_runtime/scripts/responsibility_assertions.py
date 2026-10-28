#!/usr/bin/env python3
"""Compile and validate responsibility assertions without publishing roles.

Responsibility assertions are nested under an existing source clause.  They
describe stable authority semantics and never store lead/co answers.  The
current production responsibility-unit projection remains unchanged; this
module is consumed only by the shadow assertion index and offline governance
tools until an explicit release decision is made.
"""

from __future__ import annotations

import hashlib
import json
from copy import deepcopy
from pathlib import Path
from typing import Any, Iterable


ASSERTIONS_FIELD = "职责断言"
ASSERTION_ID_FIELD = "断言ID"
PENDING_STATUS = "待审核"
PUBLISHED_STATUS = "已发布"
INVALID_STATUS = "无效"
ALLOWED_STATUSES = {PENDING_STATUS, PUBLISHED_STATUS, INVALID_STATUS}


class ResponsibilityAssertionError(ValueError):
    """Raised when assertion knowledge violates its ontology contract."""


def _digest(*values: Any) -> str:
    payload = "|".join(str(value or "").strip() for value in values)
    return hashlib.sha256(payload.encode("utf-8")).hexdigest()[:16]


def deterministic_assertion_id(source_id: str, assertion: dict[str, Any]) -> str:
    return "assertion:" + _digest(
        source_id,
        assertion.get("权责关系"),
        assertion.get("对象类"),
        assertion.get("权限性质"),
        assertion.get("程序阶段"),
        json.dumps(assertion.get("辖域"), ensure_ascii=False, sort_keys=True),
    )


def object_concept_ids(concept_payload: dict[str, Any]) -> set[str]:
    return {
        str(row.get("概念ID") or "").strip()
        for row in concept_payload.get("对象概念") or []
        if str(row.get("概念ID") or "").strip()
    }


def assertion_contract(ontology_payload: dict[str, Any]) -> dict[str, Any]:
    contract = ontology_payload.get("职责断言契约")
    if not isinstance(contract, dict) or not contract:
        raise ResponsibilityAssertionError("职责与证据本体缺少职责断言契约")
    return contract


def validate_assertion(
    assertion: dict[str, Any],
    *,
    source_id: str,
    contract: dict[str, Any],
    valid_object_ids: set[str],
) -> dict[str, Any]:
    """Validate one nested assertion and return a normalized copy."""

    normalized = deepcopy(assertion)
    for forbidden in contract.get("禁止字段") or []:
        if forbidden in normalized:
            raise ResponsibilityAssertionError(
                f"职责断言 {source_id} 含禁止字段: {forbidden}"
            )
    status = str(normalized.get("状态") or PENDING_STATUS).strip()
    if status not in ALLOWED_STATUSES:
        raise ResponsibilityAssertionError(
            f"职责断言 {source_id} 状态无效: {status}"
        )
    normalized["状态"] = status
    normalized.setdefault(ASSERTION_ID_FIELD, "")
    if not str(normalized[ASSERTION_ID_FIELD]).strip():
        normalized[ASSERTION_ID_FIELD] = deterministic_assertion_id(
            source_id, normalized
        )
    for field in contract.get("必需字段") or []:
        value = normalized.get(field)
        if value in (None, ""):
            raise ResponsibilityAssertionError(
                f"职责断言 {normalized[ASSERTION_ID_FIELD]} 缺少字段: {field}"
            )
        if field == "特殊边界" and not isinstance(value, list):
            raise ResponsibilityAssertionError(
                f"职责断言 {normalized[ASSERTION_ID_FIELD]} 的特殊边界必须为数组"
            )
    object_id = str(normalized.get("对象类") or "").strip()
    if object_id not in valid_object_ids:
        raise ResponsibilityAssertionError(
            f"职责断言 {normalized[ASSERTION_ID_FIELD]} 引用未知对象概念: {object_id}"
        )
    allowed_authorities = {
        str(value)
        for values in (contract.get("权限角色策略") or {}).values()
        for value in values or []
    }
    authority = str(normalized.get("权限性质") or "").strip()
    if authority not in allowed_authorities:
        raise ResponsibilityAssertionError(
            f"职责断言 {normalized[ASSERTION_ID_FIELD]} 权限性质越界: {authority}"
        )
    allowed_stages = {
        str(value)
        for value in (
            (contract.get("程序阶段策略") or {}).get("允许值") or []
        )
    }
    process_stage = str(normalized.get("程序阶段") or "").strip()
    if allowed_stages and process_stage not in allowed_stages:
        raise ResponsibilityAssertionError(
            f"职责断言 {normalized[ASSERTION_ID_FIELD]} 程序阶段越界: {process_stage}"
        )
    return normalized


def revalidate_staged_candidates(
    candidates: Iterable[dict[str, Any]],
    *,
    sources_by_id: dict[str, dict[str, Any]],
    concept_payload: dict[str, Any],
    ontology_payload: dict[str, Any],
) -> tuple[list[dict[str, Any]], list[dict[str, Any]]]:
    """Revalidate a checkpoint after ontology or enum contract changes."""

    contract = assertion_contract(ontology_payload)
    valid_object_ids = object_concept_ids(concept_payload)
    valid: list[dict[str, Any]] = []
    invalid: list[dict[str, Any]] = []
    for raw in candidates:
        source_id = str(raw.get("原文ID") or "").strip()
        if source_id not in sources_by_id:
            invalid.append({**deepcopy(raw), "问题": "未知职责原文ID"})
            continue
        assertion = {
            key: deepcopy(value)
            for key, value in raw.items()
            if key not in {"原文ID", "主体"}
        }
        try:
            validate_assertion(
                assertion,
                source_id=source_id,
                contract=contract,
                valid_object_ids=valid_object_ids,
            )
        except ResponsibilityAssertionError as error:
            invalid.append({**deepcopy(raw), "问题": str(error)})
            continue
        valid.append(deepcopy(raw))
    return valid, invalid


def compile_assertion_view(
    responsibility_payload: dict[str, Any],
    concept_payload: dict[str, Any],
    ontology_payload: dict[str, Any],
    *,
    include_statuses: Iterable[str] = (PENDING_STATUS, PUBLISHED_STATUS),
) -> dict[str, Any]:
    """Compile nested assertions into a read-only shadow projection."""

    contract = assertion_contract(ontology_payload)
    valid_object_ids = object_concept_ids(concept_payload)
    statuses = {str(value) for value in include_statuses}
    records: list[dict[str, Any]] = []
    seen: set[str] = set()
    for source in responsibility_payload.get("records") or []:
        if not isinstance(source, dict):
            continue
        source_id = str(source.get("原文ID") or "").strip()
        if not source_id:
            raise ResponsibilityAssertionError("职责断言的父职责原文缺少原文ID")
        for raw_assertion in source.get(ASSERTIONS_FIELD) or []:
            if not isinstance(raw_assertion, dict):
                continue
            assertion = validate_assertion(
                raw_assertion,
                source_id=source_id,
                contract=contract,
                valid_object_ids=valid_object_ids,
            )
            assertion_id = str(assertion[ASSERTION_ID_FIELD])
            if assertion_id in seen:
                raise ResponsibilityAssertionError(f"职责断言ID重复: {assertion_id}")
            seen.add(assertion_id)
            if assertion["状态"] not in statuses:
                continue
            records.append({
                **assertion,
                "原文ID": source_id,
                "主体": str(source.get("单位简称") or ""),
                "证据原文": str(source.get("原文") or ""),
                "证据位置": str(source.get("锚点") or ""),
                "证据来源": deepcopy(
                    source.get("权威来源") or {
                        "来源类型": str(source.get("原文类型") or "")
                    }
                ),
            })
    return {
        "schema_version": "futian-responsibility-assertion-view/1.0",
        "revision": str(responsibility_payload.get("revision") or ""),
        "purpose": "职责断言的只读影子投影，不参与当前主办协办输出",
        "records": records,
    }


def normalize_model_candidates(
    model_payload: dict[str, Any],
    *,
    sources_by_id: dict[str, dict[str, Any]],
    concept_payload: dict[str, Any],
    ontology_payload: dict[str, Any],
    model_name: str,
) -> tuple[list[dict[str, Any]], list[dict[str, Any]]]:
    """Normalize model output into pending candidates and unresolved rows.

    The model cannot publish assertions.  Unknown object classes remain in the
    unresolved collection instead of manufacturing ontology concepts.
    """

    contract = assertion_contract(ontology_payload)
    valid_object_ids = object_concept_ids(concept_payload)
    candidates: list[dict[str, Any]] = []
    unresolved: list[dict[str, Any]] = []
    for raw in model_payload.get("职责断言候选") or []:
        if not isinstance(raw, dict):
            continue
        source_id = str(raw.get("原文ID") or "").strip()
        source = sources_by_id.get(source_id)
        if source is None:
            unresolved.append({**deepcopy(raw), "问题": "未知职责原文ID"})
            continue
        assertion = {
            key: deepcopy(value)
            for key, value in raw.items()
            if key not in {"原文ID", "主体", "证据原文", "证据位置", "证据来源"}
        }
        assertion["状态"] = PENDING_STATUS
        assertion["提炼记录"] = {
            "方式": "LLM候选提炼",
            "模型": model_name,
            "自动发布": False,
        }
        object_id = str(assertion.get("对象类") or "").strip()
        if object_id not in valid_object_ids:
            unresolved.append({
                **deepcopy(raw),
                "问题": "对象类尚未进入对象本体",
                "候选对象名称": str(raw.get("未归一对象") or ""),
            })
            continue
        try:
            candidate = validate_assertion(
                assertion,
                source_id=source_id,
                contract=contract,
                valid_object_ids=valid_object_ids,
            )
        except ResponsibilityAssertionError as error:
            unresolved.append({**deepcopy(raw), "问题": str(error)})
            continue
        candidates.append({
            "原文ID": source_id,
            "主体": str(source.get("单位简称") or ""),
            **candidate,
        })
    return candidates, unresolved


def nest_pending_candidates(
    responsibility_payload: dict[str, Any],
    candidates: Iterable[dict[str, Any]],
) -> dict[str, Any]:
    """Nest reviewed staging rows as pending assertions, never as published."""

    updated = deepcopy(responsibility_payload)
    by_source = {
        str(row.get("原文ID") or ""): row
        for row in updated.get("records") or []
        if isinstance(row, dict)
    }
    for raw in candidates:
        source_id = str(raw.get("原文ID") or "")
        source = by_source.get(source_id)
        if source is None:
            raise ResponsibilityAssertionError(
                f"候选职责断言引用未知原文ID: {source_id}"
            )
        assertion = {
            key: deepcopy(value)
            for key, value in raw.items()
            if key not in {"原文ID", "主体"}
        }
        assertion["状态"] = PENDING_STATUS
        existing = {
            str(row.get(ASSERTION_ID_FIELD) or "")
            for row in source.get(ASSERTIONS_FIELD) or []
            if isinstance(row, dict)
        }
        if str(assertion.get(ASSERTION_ID_FIELD) or "") not in existing:
            source.setdefault(ASSERTIONS_FIELD, []).append(assertion)
    return updated


def read_json(path: Path) -> dict[str, Any]:
    return json.loads(path.read_text(encoding="utf-8"))
