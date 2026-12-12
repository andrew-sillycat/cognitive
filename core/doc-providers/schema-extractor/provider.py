#!/usr/bin/env python3
"""Evidence-first schema candidate extractor for the local Cognitive runtime.

The provider is deliberately deterministic and non-authoritative. It receives
the exact published target schema plus bounded evidence chunks, emits candidate
properties only, and never writes platform state.
"""

from __future__ import annotations

import hashlib
import json
import re
import sys
from dataclasses import dataclass
from typing import Any


PROVIDER = "cognitive-local-schema-extractor"
VERSION = "1.1.0"


@dataclass(frozen=True)
class DocumentContext:
    tenant_id: str
    region_code: str
    region_id: str
    region_name: str
    period_code: str
    period_id: str
    year: int
    end_month: int
    title: str
    captured_at: str
    secrecy_level: str
    series_id: str
    year_edition_id: str
    indicator_set_id: str
    methodology_revision_id: str
    release_id: str
    artifact_code: str
    artifact_id: str
    parser: str
    parser_version: str


INDUSTRIES: tuple[tuple[str, str, tuple[str, ...]], ...] = (
    ("financial", "金融业", ("金融业",)),
    ("profitable-services", "营利性服务业", ("营利性服务业",)),
    ("non-profitable-services", "非营利性服务业", ("非营利性服务业",)),
    ("wholesale-retail", "批发和零售业", ("批发和零售业", "批零业")),
    ("real-estate", "房地产业", ("房地产业",)),
    ("industry", "工业", ("工业",)),
    ("transport", "交通运输业", ("交通运输业", "交通运输、仓储和邮政业")),
    ("construction", "建筑业", ("建筑业",)),
    ("accommodation-catering", "住宿和餐饮业", ("住宿和餐饮业", "住餐业")),
    ("agriculture", "农林牧渔业", ("农林牧渔业", "农业")),
)


def _digest(value: str, length: int = 24) -> str:
    return hashlib.sha256(value.encode("utf-8")).hexdigest()[:length]


def _entity_id(entity_type: str, identity: dict[str, Any]) -> str:
    identity_json = json.dumps(identity, ensure_ascii=False, sort_keys=True, separators=(",", ":"))
    return hashlib.sha256(f"{entity_type}:{identity_json}".encode("utf-8")).hexdigest()[:16]


def _clean_number(value: Any) -> float | None:
    text = str(value or "").strip().replace("−", "-").replace("–", "-").replace("—", "-")
    text = text.replace("约", "").replace("%", "").replace(",", "")
    match = re.search(r"-?\d+(?:\.\d+)?", text)
    return float(match.group()) if match else None


def _chunk_id(chunk: dict[str, Any]) -> str:
    return str(chunk.get("_chunk_id") or "").strip()


def _evidence_id(chunk: dict[str, Any]) -> str:
    seed = "|".join(
        str(chunk.get(key) or "")
        for key in ("_document_digest", "_source_path", "_source_page", "_source_block_start", "_source_block_end", "_chunk_id")
    )
    return "evidence:" + _digest(seed)


def _industry(value: str) -> tuple[str, str] | None:
    matched: list[tuple[int, str, str]] = []
    for code, name, aliases in INDUSTRIES:
        matched.extend((len(alias), code, name) for alias in aliases if alias in value)
    if not matched:
        return None
    _length, code, name = max(matched, key=lambda item: item[0])
    return code, name


def _document_context(payload: dict[str, Any]) -> DocumentContext:
    raw = payload.get("document_context") or {}
    source_path = str(raw.get("source_path") or "")
    text = str(raw.get("text") or "")
    title_evidence = source_path + "\n" + text[:1800]

    issue_years = [int(value) for value in re.findall(r"(20\d{2})\s*年第", text)]
    dated_years = [int(value) for value in re.findall(r"(20\d{2})\s*年(?:\d{1,2}\s*月|1\s*[-—–至到]\s*\d{1,2}\s*月)", text)]
    all_years = [int(value) for value in re.findall(r"20\d{2}", title_evidence)]
    year = (issue_years or dated_years or all_years or [1970])[0]
    if issue_years:
        year = max(issue_years)
    elif dated_years:
        year = max(dated_years)
    elif all_years:
        year = max(all_years)

    month_matches = re.findall(r"1\s*[-—–至到]\s*(1[0-2]|[1-9])\s*月", source_path + "\n" + text[:1000])
    end_month = int(month_matches[0]) if month_matches else 12
    period_code = f"{year}-M{end_month:02d}-YTD" if end_month < 12 else f"{year}-Y"
    period_id = _entity_id("period", {"period_code": period_code})

    region_name = "未解析地区"
    region_code = "UNRESOLVED"
    region_profiles = (("福田区", "CN-440304"), ("深圳市", "CN-440300"), ("全市", "CN-440300"))
    for name, code in region_profiles:
        if name in title_evidence:
            region_name, region_code = name, code
            break
    region_id = _entity_id("region", {"region_id": region_code})

    document_digest = str(raw.get("document_digest") or "")
    if not document_digest:
        document_digest = "sha256:" + _digest(source_path + text, 64)
    artifact_code = "source-artifact:" + document_digest.removeprefix("sha256:")[:24]
    artifact_id = _entity_id("source-artifact", {"artifact_id": artifact_code})
    parser = str(raw.get("document_provider") or "document-parser")
    parser_version = str(raw.get("document_provider_version") or "unknown")
    tenant_id = str(raw.get("tenant_id") or "").strip()
    source_name = source_path.rsplit("/", 1)[-1]
    title = re.sub(r"\.(pdf|docx?|pptx?)$", "", source_name, flags=re.IGNORECASE).strip() or f"{year} 年经济运行报告"
    date_matches = re.findall(r"(20\d{2})\s*年\s*(1[0-2]|[1-9])\s*月\s*([12]\d|3[01]|0?[1-9])\s*日", text)
    captured_at = f"{year}-{end_month:02d}-01T00:00:00+08:00"
    if date_matches:
        date_year, date_month, date_day = date_matches[-1]
        captured_at = f"{int(date_year):04d}-{int(date_month):02d}-{int(date_day):02d}T00:00:00+08:00"
    secrecy_level = "secret" if any(marker in text for marker in ("严禁外传", "涉密", "秘密")) else "internal"
    series_identity = {"region_id": region_id, "series_code": "monthly-economic-analysis", "tenant_id": tenant_id}
    series_id = _entity_id("economic-monitoring-series", series_identity)
    indicator_set_id = _entity_id("indicator-set-edition", {"set_code": f"industry-headline-{year}", "version": "1.0.0"})
    year_edition_id = _entity_id("economic-analysis-year-edition", {"analysis_year": year, "edition_version": "1.0.0", "series_id": series_id})
    methodology_revision_id = _entity_id("methodology-revision", {"revision": f"{year}.1", "year_edition_id": year_edition_id})
    release_id = _entity_id("monitoring-release", {"period_id": period_id, "release_kind": "monitoring", "revision": 1, "series_id": series_id})
    return DocumentContext(
        tenant_id=tenant_id,
        region_code=region_code,
        region_id=region_id,
        region_name=region_name,
        period_code=period_code,
        period_id=period_id,
        year=year,
        end_month=end_month,
        title=title,
        captured_at=captured_at,
        secrecy_level=secrecy_level,
        series_id=series_id,
        year_edition_id=year_edition_id,
        indicator_set_id=indicator_set_id,
        methodology_revision_id=methodology_revision_id,
        release_id=release_id,
        artifact_code=artifact_code,
        artifact_id=artifact_id,
        parser=parser,
        parser_version=parser_version,
    )


def _declared_properties(payload: dict[str, Any]) -> set[str]:
    schema = payload.get("schema") or {}
    properties = schema.get("properties") or {}
    return {str(name) for name in properties}


def _candidate(chunk: dict[str, Any], confidence: float, properties: dict[str, Any], declared: set[str]) -> dict[str, Any]:
    return {
        "chunk_id": _chunk_id(chunk),
        "confidence": confidence,
        "properties": {key: value for key, value in properties.items() if key in declared},
    }


def _anchor_chunk(payload: dict[str, Any]) -> dict[str, Any] | None:
    chunks = payload.get("chunks") or []
    first_chunk_id = str((payload.get("document_context") or {}).get("first_chunk_id") or "")
    for chunk in chunks:
        if not first_chunk_id or _chunk_id(chunk) == first_chunk_id:
            return chunk
    return None


def _single_candidate(payload: dict[str, Any], declared: set[str], properties: dict[str, Any], confidence: float = 0.99) -> list[dict[str, Any]]:
    chunk = _anchor_chunk(payload)
    return [_candidate(chunk, confidence, properties, declared)] if chunk else []


def _all_industry_rows(payload: dict[str, Any]) -> list[tuple[dict[str, Any], dict[str, Any]]]:
    rows: list[tuple[dict[str, Any], dict[str, Any]]] = []
    for chunk in payload.get("chunks") or []:
        rows.extend((chunk, row) for row in _table_industry_rows(chunk))
    return rows


def _indicator_specs(row: dict[str, Any]) -> tuple[tuple[str, str, str, str], ...]:
    code, name = row["code"], row["name"]
    return (
        (f"{code}-value-added-total", f"{name}增加值总量", "亿元", "sum"),
        (f"{code}-value-added-growth", f"{name}增加值增速", "%", "formula"),
        (f"{code}-gdp-share", f"{name}增加值占 GDP 比重", "%", "ratio"),
        (f"{code}-gdp-pull", f"{name}对 GDP 增长拉动力", "百分点", "formula"),
        (f"{code}-value-added-growth-delta", f"{name}增加值增速环比变化", "百分点", "formula"),
    )


def _industry_id(row: dict[str, Any]) -> str:
    return _entity_id("industry-definition", {"industry_code": row["code"], "version": "1.0.0"})


def _subject_id(subject_id: str) -> str:
    return _entity_id("any-business-subject", {"subject_id": subject_id})


def _region_subject_code(context: DocumentContext) -> str:
    return "subject:region:" + context.region_code


def _industry_subject_code(row: dict[str, Any]) -> str:
    return "subject:industry:" + row["code"]


def _indicator_concept_id(code: str) -> str:
    return _entity_id("indicator-concept", {"concept_code": code})


def _indicator_version_id(code: str) -> str:
    return _entity_id("indicator-definition-version", {"indicator_code": code, "version": "1.0.0"})


def _evidence_object_id(chunk: dict[str, Any]) -> str:
    return _entity_id("evidence", {"evidence_id": _evidence_id(chunk)})


def _table_industry_rows(chunk: dict[str, Any]) -> list[dict[str, Any]]:
    text = str(chunk.get("text") or "")
    if "行业" not in text or "拉动力" not in text or "比1-9月" not in text.replace(" ", ""):
        return []
    result: list[dict[str, Any]] = []
    for line in text.splitlines():
        cells = [cell.strip() for cell in line.split("\t")]
        if len(cells) < 8 or "占" not in cells[0]:
            continue
        match = _industry(cells[0])
        if match is None:
            continue
        code, name = match
        share_match = re.search(r"占\s*(-?\d+(?:\.\d+)?)\s*%", cells[0])
        values = [_clean_number(cell) for cell in cells[1:8]]
        if sum(value is not None for value in values) < 4:
            continue
        result.append(
            {
                "code": code,
                "name": name,
                "share": float(share_match.group(1)) if share_match else None,
                "total": values[0],
                "growth": values[1],
                "pull": values[2],
                "previous_growth": values[3],
                "previous_pull": values[4],
                "growth_delta": values[5],
                "pull_delta": values[6],
            }
        )
    return result


def _extract_evidence(payload: dict[str, Any], context: DocumentContext, declared: set[str]) -> list[dict[str, Any]]:
    result: list[dict[str, Any]] = []
    for chunk in payload.get("chunks") or []:
        text = str(chunk.get("text") or "")
        if not text.strip():
            continue
        content_digest = "sha256:" + hashlib.sha256(text.encode("utf-8")).hexdigest()
        properties = {
            "evidence_id": _evidence_id(chunk),
            "artifact_id": context.artifact_id,
            "page_start": chunk.get("_source_page"),
            "page_end": chunk.get("_source_page_end") or chunk.get("_source_page"),
            "block_start": chunk.get("_source_block_start"),
            "block_end": chunk.get("_source_block_end"),
            "content_digest": content_digest,
            "content_ref": str(chunk.get("_evidence_ref") or f"{chunk.get('_source_path', '')}#chunk={_chunk_id(chunk)}"),
            "parser": context.parser,
            "parser_version": context.parser_version,
        }
        result.append(_candidate(chunk, 0.99, properties, declared))
    return result


def _extract_source_artifact(payload: dict[str, Any], context: DocumentContext, declared: set[str]) -> list[dict[str, Any]]:
    source_path = str((payload.get("document_context") or {}).get("source_path") or "")
    media_type = source_path.rsplit(".", 1)[-1].lower() if "." in source_path else "document"
    properties = {
        "artifact_id": context.artifact_code,
        "title": context.title,
        "source_path": source_path,
        "media_type": media_type,
        "content_digest": str((payload.get("document_context") or {}).get("document_digest") or ""),
        "captured_at": context.captured_at,
        "secrecy_level": context.secrecy_level,
        "content_ref": f"resource://document/{context.artifact_code}",
        "parser_profile": f"{context.parser}@{context.parser_version}",
    }
    return _single_candidate(payload, declared, properties)


def _extract_region(payload: dict[str, Any], context: DocumentContext, declared: set[str]) -> list[dict[str, Any]]:
    properties = {
        "region_id": context.region_code,
        "name": context.region_name,
        "level": "district" if context.region_name.endswith("区") else "city",
        "valid_from": "1990-01-01",
    }
    return _single_candidate(payload, declared, properties)


def _extract_period(payload: dict[str, Any], context: DocumentContext, declared: set[str]) -> list[dict[str, Any]]:
    properties = {
        "period_code": context.period_code,
        "year": context.year,
        "start_month": 1,
        "end_month": context.end_month,
        "period_type": "year" if context.end_month == 12 else "cumulative_month",
    }
    return _single_candidate(payload, declared, properties)


def _extract_industry_definitions(payload: dict[str, Any], context: DocumentContext, declared: set[str]) -> list[dict[str, Any]]:
    result: list[dict[str, Any]] = []
    for chunk, row in _all_industry_rows(payload):
        properties = {
            "industry_code": row["code"],
            "version": "1.0.0",
            "name": row["name"],
            "valid_from": f"{context.year}-01-01",
        }
        result.append(_candidate(chunk, 0.99, properties, declared))
    return result


def _extract_business_subjects(payload: dict[str, Any], context: DocumentContext, declared: set[str]) -> list[dict[str, Any]]:
    result: list[dict[str, Any]] = []
    anchor = _anchor_chunk(payload)
    if anchor:
        result.append(_candidate(anchor, 0.99, {
            "subject_id": _region_subject_code(context),
            "subject_type": "region",
            "subject_ref": context.region_id,
            "name": context.region_name,
            "region_id": context.region_id,
        }, declared))
    for chunk, row in _all_industry_rows(payload):
        result.append(_candidate(chunk, 0.99, {
            "subject_id": _industry_subject_code(row),
            "subject_type": "industry",
            "subject_ref": _industry_id(row),
            "name": row["name"],
            "region_id": context.region_id,
        }, declared))
    return result


def _extract_indicator_concepts(payload: dict[str, Any], context: DocumentContext, declared: set[str]) -> list[dict[str, Any]]:
    result: list[dict[str, Any]] = []
    for chunk, row in _all_industry_rows(payload):
        for code, name, unit, _aggregation in _indicator_specs(row):
            result.append(_candidate(chunk, 0.98, {
                "concept_code": code,
                "canonical_name": name,
                "business_meaning": f"观察{row['name']}在统计期间内的{name}，原始默认单位为{unit}。",
                "preferred_direction": "descriptive",
            }, declared))
    return result


def _extract_indicator_definitions(payload: dict[str, Any], context: DocumentContext, declared: set[str]) -> list[dict[str, Any]]:
    result: list[dict[str, Any]] = []
    for chunk, row in _all_industry_rows(payload):
        for code, name, unit, aggregation in _indicator_specs(row):
            result.append(_candidate(chunk, 0.98, {
                "indicator_code": code,
                "version": "1.0.0",
                "concept_id": _indicator_concept_id(code),
                "name": name,
                "industry_id": _industry_id(row),
                "statistical_scope": f"{context.region_name} · {row['name']} · {context.period_code}",
                "default_unit": unit,
                "aggregation_type": aggregation,
                "valid_from": f"{context.year}-01-01",
            }, declared))
    return result


def _extract_indicator_set(payload: dict[str, Any], context: DocumentContext, declared: set[str]) -> list[dict[str, Any]]:
    rows = _all_industry_rows(payload)
    if not rows:
        return []
    chunk = rows[0][0]
    indicator_refs = [
        _indicator_version_id(code)
        for _source, row in rows
        for code, _name, _unit, _aggregation in _indicator_specs(row)
    ]
    properties = {
        "set_code": f"industry-headline-{context.year}",
        "version": "1.0.0",
        "indicator_version_ids": indicator_refs,
        "expected_indicator_count": len(indicator_refs),
        "effective_from": f"{context.year}-01-01",
    }
    return [_candidate(chunk, 0.98, properties, declared)]


def _extract_monitoring_series(payload: dict[str, Any], context: DocumentContext, declared: set[str]) -> list[dict[str, Any]]:
    properties = {
        "tenant_id": context.tenant_id,
        "region_id": context.region_id,
        "series_code": "monthly-economic-analysis",
        "name": f"{context.region_name}经济运行分析序列",
        "valid_from": f"{context.year}-01-01",
    }
    return _single_candidate(payload, declared, properties)


def _extract_year_edition(payload: dict[str, Any], context: DocumentContext, declared: set[str]) -> list[dict[str, Any]]:
    properties = {
        "series_id": context.series_id,
        "analysis_year": context.year,
        "edition_version": "1.0.0",
        "default_indicator_set_id": context.indicator_set_id,
        "default_methodology_revision_id": context.methodology_revision_id,
        "status": "draft",
        "change_reason": "从本年度受控报告结构中形成的候选年度版本，待 FDE 审核。",
    }
    return _single_candidate(payload, declared, properties, 0.97)


def _extract_methodology_revision(payload: dict[str, Any], context: DocumentContext, declared: set[str]) -> list[dict[str, Any]]:
    properties = {
        "year_edition_id": context.year_edition_id,
        "revision": f"{context.year}.1",
        "effective_from": f"{context.year}-01-01",
        "indicator_set_id": context.indicator_set_id,
        "formula_set_version": "economic-analysis-formulas@1.0.0",
        "comparison_policy_version": "cross-edition-comparability@1.0.0",
        "assessment_policy_version": "analysis-evidence-required@1.0.0",
        "procedure_version": "monthly-economic-analysis@1.0.0",
        "change_reason": "由本期报告表头、期间和分析章节形成的方法候选，待 FDE 确认。",
    }
    return _single_candidate(payload, declared, properties, 0.97)


def _extract_monitoring_release(payload: dict[str, Any], context: DocumentContext, declared: set[str]) -> list[dict[str, Any]]:
    document_digest = str((payload.get("document_context") or {}).get("document_digest") or "")
    properties = {
        "series_id": context.series_id,
        "year_edition_id": context.year_edition_id,
        "methodology_revision_id": context.methodology_revision_id,
        "period_id": context.period_id,
        "release_kind": "monitoring",
        "statistic_state": "estimate",
        "revision": 1,
        "published_at": context.captured_at,
        "source_artifact_refs": [context.artifact_id],
        "fact_snapshot_hash": document_digest,
        "status": "draft",
    }
    return _single_candidate(payload, declared, properties, 0.97)


def _extract_industry_performance(payload: dict[str, Any], context: DocumentContext, declared: set[str]) -> list[dict[str, Any]]:
    result: list[dict[str, Any]] = []
    for chunk in payload.get("chunks") or []:
        evidence_ref = _evidence_object_id(chunk)
        for row in _table_industry_rows(chunk):
            properties = {
                "industry_id": _industry_id(row),
                "region_id": context.region_id,
                "period_id": context.period_id,
                "release_id": context.release_id,
                "total_value": row["total"],
                "growth_rate": row["growth"],
                "gdp_share": row["share"],
                "gdp_pull_pp": row["pull"],
                "evidence_refs": [evidence_ref],
            }
            result.append(_candidate(chunk, 0.96, {key: value for key, value in properties.items() if value is not None}, declared))
    return result


def _fact_properties(
    context: DocumentContext,
    row: dict[str, Any],
    evidence_ref: str,
    indicator: str,
    measure_type: str,
    value: float,
    unit: str,
) -> dict[str, Any]:
    return {
        "tenant_id": context.tenant_id,
        "indicator_version_id": _indicator_version_id(indicator),
        "region_id": context.region_id,
        "subject_id": _subject_id(_industry_subject_code(row)),
        "period_id": context.period_id,
        "measure_type": measure_type,
        "value": value,
        "value_qualifier": "approximate",
        "unit": unit,
        "statistic_state": "estimate",
        "quality_state": "candidate",
        "revision": 1,
        "evidence_refs": [evidence_ref],
    }


def _extract_indicator_facts(payload: dict[str, Any], context: DocumentContext, declared: set[str]) -> list[dict[str, Any]]:
    result: list[dict[str, Any]] = []
    measures = (
        ("total", "value-added-total", "total", "亿元"),
        ("growth", "value-added-growth", "growth_rate", "%"),
        ("share", "gdp-share", "share", "%"),
        ("pull", "gdp-pull", "pulling_coefficient", "百分点"),
        ("growth_delta", "value-added-growth-delta", "growth_delta_pp", "百分点"),
    )
    for chunk in payload.get("chunks") or []:
        evidence_ref = _evidence_object_id(chunk)
        for row in _table_industry_rows(chunk):
            for source_key, indicator, measure_type, unit in measures:
                value = row.get(source_key)
                if value is None:
                    continue
                properties = _fact_properties(context, row, evidence_ref, f"{row['code']}-{indicator}", measure_type, float(value), unit)
                result.append(_candidate(chunk, 0.95, properties, declared))
    return result


def _claim_type(statement: str) -> str:
    if "建议" in statement:
        return "recommendation_basis"
    if any(term in statement for term in ("风险", "压力", "不确定", "低于预期")):
        return "risk"
    if any(term in statement for term in ("原因", "主要是", "受", "导致", "由于", "影响")):
        return "contributing_factor"
    if any(term in statement for term in ("快于", "低于", "高于", "相比", "比全市")):
        return "benchmark"
    return "observation"


def _claim_subject(statement: str, context: DocumentContext) -> str:
    match = _industry(statement)
    if match:
        return _subject_id("subject:industry:" + match[0])
    return _subject_id(_region_subject_code(context))


def _extract_claims(payload: dict[str, Any], context: DocumentContext, declared: set[str]) -> list[dict[str, Any]]:
    result: list[dict[str, Any]] = []
    signals = ("原因", "主要是", "受", "导致", "由于", "影响", "风险", "压力", "建议", "快于", "低于", "高于")
    for chunk in payload.get("chunks") or []:
        text = str(chunk.get("text") or "").strip()
        if not text or "\t" in text or not any(signal in text for signal in signals):
            continue
        sentences = [part.strip() for part in re.split(r"(?<=[。！？；])", text) if part.strip()]
        statement = next((part for part in sentences if any(signal in part for signal in signals)), sentences[0] if sentences else text)
        statement = statement[:900]
        evidence_ref = _evidence_object_id(chunk)
        claim_id = "claim:" + _digest(context.period_id + "|" + statement)
        properties = {
            "claim_id": claim_id,
            "claim_type": _claim_type(statement),
            "subject_ref": _claim_subject(statement, context),
            "period_id": context.period_id,
            "statement": statement,
            "assertion_level": "document_asserted",
            "supporting_fact_ids": [],
            "evidence_refs": [evidence_ref],
            "review_state": "candidate",
        }
        result.append(_candidate(chunk, 0.84, properties, declared))
    return result


def extract(payload: dict[str, Any]) -> dict[str, Any]:
    target = payload.get("target") or {}
    target_ref = str(target.get("ref") or "").removeprefix("entity://")
    context = _document_context(payload)
    declared = _declared_properties(payload)
    extractors = {
        "source-artifact": _extract_source_artifact,
        "region": _extract_region,
        "period": _extract_period,
        "industry-definition": _extract_industry_definitions,
        "any-business-subject": _extract_business_subjects,
        "indicator-concept": _extract_indicator_concepts,
        "indicator-definition-version": _extract_indicator_definitions,
        "indicator-set-edition": _extract_indicator_set,
        "economic-monitoring-series": _extract_monitoring_series,
        "economic-analysis-year-edition": _extract_year_edition,
        "methodology-revision": _extract_methodology_revision,
        "monitoring-release": _extract_monitoring_release,
        "evidence": _extract_evidence,
        "industry-performance": _extract_industry_performance,
        "indicator-fact": _extract_indicator_facts,
        "analysis-claim": _extract_claims,
    }
    extractor = extractors.get(target_ref)
    if extractor is None:
        candidates: list[dict[str, Any]] = []
        diagnostics = [{"level": "info", "code": "profile_not_found", "target_ref": target_ref}]
    else:
        candidates = extractor(payload, context, declared)
        diagnostics = [{
            "level": "info",
            "code": "deterministic_evidence_profile",
            "target_ref": target_ref,
            "period_id": context.period_id,
            "candidate_count": len(candidates),
        }]
    return {
        "provider": PROVIDER,
        "provider_version": VERSION,
        "candidates": candidates,
        "diagnostics": diagnostics,
    }


def main() -> int:
    command = sys.argv[1] if len(sys.argv) > 1 else ""
    if command == "health":
        print(json.dumps({"provider": PROVIDER, "provider_version": VERSION, "status": "ready"}, ensure_ascii=False))
        return 0
    if command != "extract":
        print("usage: provider.py health|extract", file=sys.stderr)
        return 2
    try:
        payload = json.load(sys.stdin)
        print(json.dumps(extract(payload), ensure_ascii=False, separators=(",", ":")))
        return 0
    except Exception as exc:  # provider boundary must return a single concise failure
        print(f"schema extractor failed: {exc}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
