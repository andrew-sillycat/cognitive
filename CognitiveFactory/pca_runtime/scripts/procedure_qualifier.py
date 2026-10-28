"""Bounded WorkItem procedure qualifier for PCA responsibility reasoning.

The qualifier is deliberately smaller than a procedure ontology or Workflow
engine.  It recognizes an exact, source-backed procedure surface already
inside a current WorkItem and projects one optional discriminator:

    procedure_ref + stage + evidence_ref

It never creates WorkItems, retrieves organizations, or assigns roles.  The
full catalog stays in the immutable artifact; only the matched row is attached
to a WorkItem, so downstream model context does not grow with catalog size.
"""

from __future__ import annotations

import hashlib
import re
import unicodedata
from typing import Any, Mapping


VALID_MODES = frozenset({"off", "shadow", "active"})


def _text(value: Any) -> str:
    return str(value or "").strip()


def _normalize(value: Any) -> str:
    text = unicodedata.normalize("NFKC", _text(value)).lower()
    return re.sub(r"[\s\u3000，。；、：:（）()《》〈〉\[\]【】]", "", text)


def _semantic_text(value: Any) -> str:
    if isinstance(value, Mapping):
        return _text(
            value.get("text")
            or value.get("name")
            or value.get("surface")
            or value.get("原文词面")
        )
    return _text(value)


def _work_item_surfaces(work_item: Mapping[str, Any]) -> list[tuple[str, str]]:
    rows: list[tuple[str, str]] = []
    obligation = _text(work_item.get("obligation_text"))
    if obligation:
        rows.append(("obligation_text", obligation))
    for key in ("actions", "deliverables"):
        for value in work_item.get(key) or []:
            text = _semantic_text(value)
            if text:
                rows.append((key, text))
    constraints = work_item.get("constraints") or {}
    if isinstance(constraints, Mapping):
        for value in constraints.get("procedure") or []:
            text = _semantic_text(value)
            if text:
                rows.append(("constraints.procedure", text))
    return rows


def _evidence_id(reference: Mapping[str, Any]) -> str:
    explicit = _text(reference.get("evidence_id") or reference.get("id"))
    if explicit:
        return explicit
    source = _text(reference.get("source_ref") or reference.get("source_id"))
    locator = _text(reference.get("locator"))
    if source or locator:
        return "%s#%s" % (source or "source", locator or "evidence")
    quote = _text(reference.get("quote"))
    if not quote:
        return ""
    return "evidence:sha256:%s" % hashlib.sha256(quote.encode("utf-8")).hexdigest()[:16]


def _bound_evidence(
    work_item: Mapping[str, Any],
    trigger: str,
) -> str:
    normalized_trigger = _normalize(trigger)
    for reference in work_item.get("evidence_refs") or []:
        if not isinstance(reference, Mapping):
            continue
        if normalized_trigger and normalized_trigger in _normalize(reference.get("quote")):
            return _evidence_id(reference)
    return ""


def qualify_work_item(
    work_item: dict[str, Any],
    catalog: Mapping[str, Any],
    *,
    mode: str,
) -> dict[str, Any]:
    """Project at most one source-backed procedure onto ``work_item``."""

    if mode not in VALID_MODES:
        raise ValueError("procedure qualifier mode must be off, shadow or active")
    work_item_id = _text(work_item.get("work_item_id"))
    if mode == "off":
        return {"work_item_id": work_item_id, "status": "disabled"}
    surfaces = _work_item_surfaces(work_item)
    matches: list[dict[str, Any]] = []
    for procedure in catalog.get("procedures") or []:
        if not isinstance(procedure, Mapping):
            continue
        for trigger_value in procedure.get("triggers") or []:
            trigger = _text(trigger_value)
            normalized_trigger = _normalize(trigger)
            if not normalized_trigger:
                continue
            for field, source_text in surfaces:
                if normalized_trigger not in _normalize(source_text):
                    continue
                evidence_ref = _bound_evidence(work_item, trigger)
                matches.append({
                    "procedure": procedure,
                    "trigger": trigger,
                    "field": field,
                    "evidence_ref": evidence_ref,
                    "specificity": len(normalized_trigger),
                })
    if not matches:
        return {"work_item_id": work_item_id, "status": "unmatched"}

    by_procedure: dict[str, dict[str, Any]] = {}
    for match in matches:
        procedure_id = _text(match["procedure"].get("procedure_id"))
        current = by_procedure.get(procedure_id)
        if current is None or match["specificity"] > current["specificity"]:
            by_procedure[procedure_id] = match
    ranked = sorted(
        by_procedure.values(),
        key=lambda row: (-int(row["specificity"]), _text(row["procedure"].get("procedure_id"))),
    )
    best = ranked[0]
    # A more specific trigger may safely dominate a generic trigger only when
    # it textually contains it. Otherwise one WorkItem is expressing multiple
    # procedures and the qualifier must stay non-authoritative.
    competing = [
        row for row in ranked[1:]
        if _normalize(row["trigger"]) not in _normalize(best["trigger"])
    ]
    if competing:
        return {
            "work_item_id": work_item_id,
            "status": "ambiguous",
            "candidate_procedure_refs": [
                _text(row["procedure"].get("procedure_id")) for row in ranked
            ],
        }
    if not best["evidence_ref"]:
        return {
            "work_item_id": work_item_id,
            "status": "evidence_missing",
            "candidate_procedure_ref": _text(best["procedure"].get("procedure_id")),
        }

    procedure = best["procedure"]
    work_item["procedure_ref"] = _text(procedure.get("procedure_id"))
    work_item["procedure_group_ref"] = _text(procedure.get("group_id"))
    work_item["procedure_stage"] = _text(procedure.get("process_stage"))
    work_item["procedure_authority_stage"] = _text(procedure.get("authority_stage"))
    work_item["procedure_evidence_ref"] = best["evidence_ref"]
    work_item["procedure_qualifier_effect"] = mode
    stage_injected = False
    if mode == "active" and not [
        value for value in work_item.get("process_stage") or [] if _text(value)
    ]:
        work_item["process_stage"] = [work_item["procedure_stage"]]
        stage_injected = True
    return {
        "work_item_id": work_item_id,
        "status": "matched",
        "effect": mode,
        "procedure_ref": work_item["procedure_ref"],
        "procedure_group_ref": work_item["procedure_group_ref"],
        "procedure_stage": work_item["procedure_stage"],
        "procedure_authority_stage": work_item["procedure_authority_stage"],
        "procedure_evidence_ref": work_item["procedure_evidence_ref"],
        "matched_trigger": best["trigger"],
        "matched_field": best["field"],
        "stage_injected": stage_injected,
    }


def apply_procedure_qualifier(
    packet: dict[str, Any],
    catalog: Mapping[str, Any] | None,
    *,
    mode: str | None = None,
) -> dict[str, Any]:
    """Apply the catalog to all current WorkItems and return an audit receipt."""

    catalog = dict(catalog or {})
    active_mode = _text(mode or catalog.get("default_mode") or "off").lower()
    if active_mode not in VALID_MODES:
        raise ValueError("procedure qualifier mode must be off, shadow or active")
    items = [row for row in packet.get("work_items") or [] if isinstance(row, dict)]
    rows = [
        qualify_work_item(item, catalog, mode=active_mode)
        for item in items
    ]
    return {
        "schema_version": "pca-procedure-qualifier-receipt/1.0",
        "catalog_revision": _text(catalog.get("revision")),
        "mode": active_mode,
        "work_item_count": len(items),
        "matched_count": sum(row.get("status") == "matched" for row in rows),
        "active_count": sum(row.get("effect") == "active" for row in rows),
        "shadow_count": sum(row.get("effect") == "shadow" for row in rows),
        "ambiguous_count": sum(row.get("status") == "ambiguous" for row in rows),
        "evidence_missing_count": sum(row.get("status") == "evidence_missing" for row in rows),
        "stage_injected_count": sum(bool(row.get("stage_injected")) for row in rows),
        "catalog_injected_into_prompt": False,
        "items": rows,
    }


__all__ = ["VALID_MODES", "apply_procedure_qualifier", "qualify_work_item"]
