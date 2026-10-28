#!/usr/bin/env python3
"""Validate source-grounded authority-unit candidates.

Candidate units live outside production knowledge.  They preserve exact source
spans and unresolved object surfaces so object governance happens after fact
extraction instead of forcing facts into a small, coarse object catalogue.
"""

from __future__ import annotations

import hashlib
from copy import deepcopy
from typing import Any, Iterable


CONTRACT_FIELD = "权责单元契约"
CANDIDATE_STATUS = "待审核"
PUBLISHED_STATUS = True

SEMANTIC_BINDING_FIELDS = (
    ("业务对象", "对象ID"),
    ("交付成果", "概念ID"),
    ("作用范围", "概念ID"),
    ("职责活动", "概念ID"),
)


class AuthorityUnitError(ValueError):
    """Raised when a candidate violates the authority-unit contract."""


def authority_unit_contract(ontology: dict[str, Any]) -> dict[str, Any]:
    contract = ontology.get(CONTRACT_FIELD)
    if not isinstance(contract, dict) or not contract:
        raise AuthorityUnitError(f"职责与证据本体缺少{CONTRACT_FIELD}")
    return contract


def source_is_authoritative(source: dict[str, Any]) -> bool:
    return bool(source.get("权威来源")) or str(source.get("原文类型") or "") in {
        "政府官网主要职能",
        "市级驻区机构职能",
        "法律法规条款",
        "法定职责",
        "三定职责",
        "协调机制文件",
    }


def _stable_id(source_id: str, candidate: dict[str, Any]) -> str:
    payload = "|".join(
        [
            source_id,
            str(candidate.get("开始位置") or 0),
            str(candidate.get("结束位置") or 0),
            str(candidate.get("组织词面") or candidate.get("组织") or ""),
            str(candidate.get("权责性质") or ""),
            "\x1f".join(candidate.get("对象词面") or []),
            "\x1f".join(candidate.get("程序阶段") or []),
        ]
    )
    return "authority-candidate:" + hashlib.sha256(payload.encode("utf-8")).hexdigest()[:16]


def stable_authority_id(
    source_id: str,
    *,
    start: int,
    end: int,
    authority: str,
    object_ids: Iterable[str],
    stages: Iterable[str],
) -> str:
    """Build the immutable production identifier from audited fact fields."""

    payload = "\x1f".join(
        [
            source_id,
            str(start),
            str(end),
            authority,
            "\x1e".join(sorted(set(object_ids))),
            "\x1e".join(sorted(set(stages))),
        ]
    )
    return "authority:" + hashlib.sha256(payload.encode("utf-8")).hexdigest()[:20]


def _allowed_authorities(contract: dict[str, Any]) -> set[str]:
    return {
        str(value)
        for values in (contract.get("权责性质") or {}).values()
        for value in values or []
        if str(value)
    }


def _validate_exact_span(source_text: str, quote: str) -> tuple[int, int]:
    if not quote:
        raise AuthorityUnitError("证据片段不得为空")
    start = source_text.find(quote)
    if start < 0:
        raise AuthorityUnitError("证据片段不是职责原文的子串")
    return start, start + len(quote)


def validate_candidate(
    raw: dict[str, Any],
    *,
    source: dict[str, Any],
    contract: dict[str, Any],
    model_name: str = "",
) -> dict[str, Any]:
    if not source_is_authoritative(source):
        raise AuthorityUnitError("父条款不是允许自动提炼的权威来源")

    forbidden = set(contract.get("禁止字段") or [])
    present_forbidden = sorted(forbidden.intersection(raw))
    if present_forbidden:
        raise AuthorityUnitError(
            "候选包含禁止字段: " + ", ".join(present_forbidden)
        )

    source_id = str(source.get("原文ID") or "").strip()
    source_text = str(source.get("原文") or "")
    if not source_id or not source_text:
        raise AuthorityUnitError("父条款缺少原文ID或原文")

    candidate = deepcopy(raw)
    candidate["原文ID"] = source_id
    quote = str(candidate.get("证据片段") or "").strip()
    start, end = _validate_exact_span(source_text, quote)
    declared_start = candidate.get("开始位置")
    declared_end = candidate.get("结束位置")
    if declared_start not in (None, "") and int(declared_start) != start:
        raise AuthorityUnitError("开始位置与原文子串不一致")
    if declared_end not in (None, "") and int(declared_end) != end:
        raise AuthorityUnitError("结束位置与原文子串不一致")
    candidate["开始位置"] = start
    candidate["结束位置"] = end

    authority = str(candidate.get("权责性质") or "").strip()
    if authority not in _allowed_authorities(contract):
        raise AuthorityUnitError(f"权责性质越界: {authority}")
    candidate["权责性质"] = authority

    object_policy = contract.get("候选对象约束") or {}
    blocked = {str(value) for value in object_policy.get("禁止独立对象词面") or []}
    minimum_length = int(object_policy.get("最少字符数") or 2)
    surfaces: list[str] = []
    for value in candidate.get("对象词面") or []:
        surface = str(value or "").strip()
        if not surface or surface in surfaces:
            continue
        if len(surface) < minimum_length:
            raise AuthorityUnitError(f"对象词面过短: {surface}")
        if surface in blocked:
            raise AuthorityUnitError(f"对象词面过于空泛: {surface}")
        if surface not in quote:
            raise AuthorityUnitError(f"对象词面不在证据片段中: {surface}")
        surfaces.append(surface)
    if not surfaces:
        raise AuthorityUnitError("权责单元至少需要一个可定位的对象词面")
    candidate["对象词面"] = surfaces

    allowed_stages = {str(value) for value in contract.get("程序阶段") or []}
    stages: list[str] = []
    for value in candidate.get("程序阶段") or []:
        stage = str(value or "").strip()
        if stage and stage not in stages:
            if stage not in allowed_stages:
                raise AuthorityUnitError(f"程序阶段越界: {stage}")
            stages.append(stage)
    if not stages:
        raise AuthorityUnitError("权责单元缺少程序阶段")
    candidate["程序阶段"] = stages

    candidate["辖域"] = list(dict.fromkeys(
        str(value).strip()
        for value in candidate.get("辖域") or []
        if str(value).strip()
    ))
    boundaries: list[str] = []
    for value in candidate.get("排除边界") or []:
        boundary = str(value or "").strip()
        if not boundary or boundary in boundaries:
            continue
        if boundary not in source_text:
            raise AuthorityUnitError(f"排除边界不是职责原文子串: {boundary}")
        boundaries.append(boundary)
    candidate["排除边界"] = boundaries

    # Department-function pages have a single organization owner and inherit it
    # from the parent source.  Laws, regulations and coordination documents can
    # assign different duties to several organizations in one clause, so those
    # candidates must preserve the exact actor surface found in the quoted span.
    # Organization normalization happens in a later governed step; the model is
    # not allowed to invent a canonical runtime unit here.
    multi_organization_clause = bool(source.get("条款内多组织"))
    organization_surface = str(candidate.get("组织词面") or "").strip()
    if multi_organization_clause:
        if not organization_surface:
            raise AuthorityUnitError("多组织条款候选缺少组织词面")
        if organization_surface not in quote:
            raise AuthorityUnitError("组织词面不在证据片段中")
        candidate["组织"] = ""
    else:
        organization_surface = organization_surface or str(
            source.get("单位简称") or ""
        ).strip()
        candidate["组织"] = str(source.get("单位简称") or "")
    candidate["组织词面"] = organization_surface

    candidate["审核状态"] = CANDIDATE_STATUS
    candidate["候选ID"] = _stable_id(source_id, candidate)
    candidate["证据位置"] = str(source.get("锚点") or "")
    candidate["来源类型"] = str(source.get("原文类型") or "")
    candidate["提炼记录"] = {
        "方式": "LLM候选提炼" if model_name else "确定性提炼",
        "模型": model_name or None,
        "自动发布": False,
    }
    return candidate


def normalize_model_candidates(
    payload: dict[str, Any],
    *,
    sources_by_id: dict[str, dict[str, Any]],
    ontology: dict[str, Any],
    model_name: str,
) -> tuple[list[dict[str, Any]], list[dict[str, Any]]]:
    contract = authority_unit_contract(ontology)
    valid: list[dict[str, Any]] = []
    invalid: list[dict[str, Any]] = []
    seen: set[str] = set()
    for raw in payload.get("权责单元候选") or []:
        if not isinstance(raw, dict):
            continue
        source_id = str(raw.get("原文ID") or "").strip()
        source = sources_by_id.get(source_id)
        if source is None:
            invalid.append({**deepcopy(raw), "问题": "未知职责原文ID"})
            continue
        try:
            candidate = validate_candidate(
                raw,
                source=source,
                contract=contract,
                model_name=model_name,
            )
        except (AuthorityUnitError, TypeError, ValueError) as error:
            invalid.append({**deepcopy(raw), "问题": str(error)})
            continue
        candidate_id = str(candidate["候选ID"])
        if candidate_id in seen:
            continue
        seen.add(candidate_id)
        valid.append(candidate)
    return valid, invalid


def revalidate_candidates(
    candidates: Iterable[dict[str, Any]],
    *,
    sources_by_id: dict[str, dict[str, Any]],
    ontology: dict[str, Any],
) -> tuple[list[dict[str, Any]], list[dict[str, Any]]]:
    return normalize_model_candidates(
        {"权责单元候选": list(candidates)},
        sources_by_id=sources_by_id,
        ontology=ontology,
        model_name="",
    )


def validate_published_authority_unit(
    raw: dict[str, Any],
    *,
    source: dict[str, Any],
    ontology: dict[str, Any],
    published_object_ids: set[str],
) -> dict[str, Any]:
    """Validate and normalize one production authority unit.

    Production uses ``业务对象`` as the canonical field. ``对象绑定`` is
    accepted only as a migration alias and is removed from the normalized
    output. This keeps the ontology contract and the runtime index aligned.
    """

    contract = authority_unit_contract(ontology)
    forbidden = set(contract.get("禁止字段") or [])
    present_forbidden = sorted(forbidden.intersection(raw))
    if present_forbidden:
        raise AuthorityUnitError(
            "生产权责单元包含禁止字段: " + ", ".join(present_forbidden)
        )

    source_id = str(source.get("原文ID") or "").strip()
    source_text = str(source.get("原文") or "")
    if not source_id or not source_text:
        raise AuthorityUnitError("父职责原文缺少原文ID或原文")
    if not source_is_authoritative(source):
        raise AuthorityUnitError("父条款不是可发布的权威来源")

    unit = deepcopy(raw)
    authority = str(unit.get("权责性质") or "").strip()
    if authority not in _allowed_authorities(contract):
        raise AuthorityUnitError(f"权责性质越界: {authority}")

    evidence = unit.get("证据") or {}
    if not isinstance(evidence, dict):
        raise AuthorityUnitError("证据必须是可定位对象")
    quote = str(evidence.get("原文片段") or "").strip()
    start, end = _validate_exact_span(source_text, quote)
    if evidence.get("开始位置") not in (None, "", start):
        raise AuthorityUnitError("证据开始位置与父原文不一致")
    if evidence.get("结束位置") not in (None, "", end):
        raise AuthorityUnitError("证据结束位置与父原文不一致")

    if unit.get("业务对象") is None and unit.get("对象绑定") is not None:
        unit["业务对象"] = unit.get("对象绑定")
    normalized_semantics: dict[str, list[dict[str, str]]] = {}
    semantic_identities: list[str] = []
    for field, id_field in SEMANTIC_BINDING_FIELDS:
        raw_bindings = unit.get(field) or []
        if not isinstance(raw_bindings, list):
            raise AuthorityUnitError(f"{field}必须是语义绑定数组")
        normalized_bindings: list[dict[str, str]] = []
        seen_bindings: set[tuple[str, str]] = set()
        for raw_binding in raw_bindings:
            if not isinstance(raw_binding, dict):
                raise AuthorityUnitError(f"{field}必须是概念ID与原文词面的结构")
            concept_id = str(
                raw_binding.get(id_field)
                or raw_binding.get("概念ID")
                or raw_binding.get("对象ID")
                or ""
            ).strip()
            surface = str(raw_binding.get("原文词面") or "").strip()
            if field == "业务对象" and concept_id and concept_id not in published_object_ids:
                raise AuthorityUnitError(f"业务对象未发布: {concept_id}")
            if not surface or surface not in quote:
                raise AuthorityUnitError(
                    f"{field}词面不在证据片段中: {surface or '<empty>'}"
                )
            key = (concept_id, surface)
            if key in seen_bindings:
                continue
            seen_bindings.add(key)
            normalized = {id_field: concept_id, "原文词面": surface}
            normalized_bindings.append(normalized)
            # Keep existing IDs stable for already-published object-bound units.
            # Source-surface and non-object anchors are typed to avoid collisions.
            semantic_identities.append(
                concept_id if field == "业务对象" and concept_id
                else f"{field}:{concept_id or surface}"
            )
        if normalized_bindings:
            normalized_semantics[field] = normalized_bindings
    if not semantic_identities:
        raise AuthorityUnitError(
            "生产权责单元至少需要业务对象、交付成果、作用范围或职责活动之一"
        )

    allowed_stages = {str(value) for value in contract.get("程序阶段") or []}
    stages = list(dict.fromkeys(
        str(value).strip()
        for value in unit.get("程序阶段") or []
        if str(value).strip()
    ))
    if not stages or any(stage not in allowed_stages for stage in stages):
        raise AuthorityUnitError("生产权责单元程序阶段为空或越界")

    boundaries = list(dict.fromkeys(
        str(value).strip()
        for value in unit.get("排除边界") or []
        if str(value).strip()
    ))
    for boundary in boundaries:
        if boundary not in source_text:
            raise AuthorityUnitError(f"排除边界不是父职责原文子串: {boundary}")

    jurisdictions = list(dict.fromkeys(
        str(value).strip()
        for value in unit.get("辖域") or []
        if str(value).strip()
    ))
    expected_id = stable_authority_id(
        source_id,
        start=start,
        end=end,
        authority=authority,
        object_ids=semantic_identities,
        stages=stages,
    )
    declared_id = str(unit.get("权责ID") or "").strip()
    if declared_id and declared_id != expected_id:
        raise AuthorityUnitError("权责ID与已审核事实字段不一致")

    unit.pop("对象绑定", None)
    unit["权责ID"] = expected_id
    unit["权责性质"] = authority
    for field, _ in SEMANTIC_BINDING_FIELDS:
        if field in normalized_semantics:
            unit[field] = normalized_semantics[field]
        else:
            unit.pop(field, None)
    unit["程序阶段"] = stages
    unit["辖域"] = jurisdictions
    unit["排除边界"] = boundaries
    unit["证据"] = {
        "原文片段": quote,
        "开始位置": start,
        "结束位置": end,
        "证据位置": str(evidence.get("证据位置") or source.get("锚点") or ""),
    }
    unit["是否有效"] = PUBLISHED_STATUS
    return unit


def validate_published_authority_knowledge(
    payload: dict[str, Any],
    *,
    ontology: dict[str, Any],
    concepts: dict[str, Any],
) -> dict[str, Any]:
    """Validate every nested production authority unit and return a report."""

    published_object_ids = {
        str(row.get("概念ID") or "")
        for row in concepts.get("对象概念") or []
        if isinstance(row, dict) and row.get("状态") == "已发布"
    }
    seen_source_ids: set[str] = set()
    seen_unit_ids: set[str] = set()
    errors: list[dict[str, str]] = []
    unit_count = 0
    for source in payload.get("records") or []:
        if not isinstance(source, dict):
            continue
        source_id = str(source.get("原文ID") or "").strip()
        if not source_id:
            errors.append({"原文ID": "", "问题": "职责原文缺少原文ID"})
            continue
        if source_id in seen_source_ids:
            errors.append({"原文ID": source_id, "问题": "职责原文ID重复"})
        seen_source_ids.add(source_id)
        for raw_unit in source.get("权责单元") or []:
            if not isinstance(raw_unit, dict):
                continue
            unit_count += 1
            try:
                unit = validate_published_authority_unit(
                    raw_unit,
                    source=source,
                    ontology=ontology,
                    published_object_ids=published_object_ids,
                )
                unit_id = unit["权责ID"]
                if unit_id in seen_unit_ids:
                    raise AuthorityUnitError("权责ID重复")
                seen_unit_ids.add(unit_id)
            except (AuthorityUnitError, TypeError, ValueError) as error:
                errors.append({
                    "原文ID": source_id,
                    "权责ID": str(raw_unit.get("权责ID") or ""),
                    "问题": str(error),
                })
    return {
        "valid": not errors,
        "source_count": len(seen_source_ids),
        "authority_unit_count": unit_count,
        "published_object_count": len(published_object_ids),
        "errors": errors,
    }
