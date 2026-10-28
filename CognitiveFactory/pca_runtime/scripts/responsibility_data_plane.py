#!/usr/bin/env python3
"""Compile authoritative responsibility facts into replayable proof records.

This module is deliberately small and source-first.  It does not read Gold,
rank retrieval results, call an LLM, or infer a role from a unit mention.  A
proof is closed only when a governed current assignment or an already closed
authority-function execution supplies the required edges.

The input schema is intentionally additive.  Existing EventRouting source
packages may omit ``assignment_events``; in that case the data plane reports
the missing current-task channel instead of manufacturing an answer.
"""

from __future__ import annotations

import hashlib
from collections import defaultdict
from datetime import datetime, timezone
from typing import Any, Iterable, Mapping


SCHEMA_VERSION = "responsibility-data-plane/1.0"
LEAD_ROLES = frozenset({"lead", "主办", "主办单位", "牵头", "牵头单位"})
CO_ROLES = frozenset({"co", "协办", "协办单位", "配合", "会同"})
ACTIVE_STATUSES = frozenset({"active", "approved", "confirmed", "有效", "生效"})
INACTIVE_STATUSES = frozenset({"withdrawn", "revoked", "superseded", "expired", "撤回", "失效"})
TRUSTED_SOURCE_TYPES = frozenset({
    "current_assignment", "current_document", "oa_dispatch", "oa_receipt",
    "supervision", "supervision_assignment", "meeting_minutes", "signed_instruction",
})

# A current source document can contain an explicit, role-bearing lead clause
# even when the OA assignment channel is unavailable.  This is deliberately a
# much smaller contract than ``TRUSTED_SOURCE_TYPES``: only the source-side
# compiler may mark these facts, and only E1 lead clauses are eligible.  Co
# mentions are intentionally excluded because a source responsibility list
# does not by itself prove an independent contribution.
SOURCE_DOCUMENT_LEAD_SCOPES = frozenset({
    "current_inline_responsibility",
    "current_source_lead",
    "current_office_routing",
})

# A current source document may also name a concrete co-actor in the same
# action clause (``区政府会同区住建局开展...``).  Generic duty lists and E2
# route-bearing excerpts stay candidates; only this explicit E1 source shape
# can close a co proof.
SOURCE_DOCUMENT_CO_SCOPE = "current_source_candidate"
SOURCE_DOCUMENT_CO_SCOPES = frozenset({
    SOURCE_DOCUMENT_CO_SCOPE,
    "current_office_routing",
})
SOURCE_DOCUMENT_CO_TYPES = frozenset({
    "explicit_unit_action_clause",
    "obligation_coordinated_actor_instruction",
    "explicit_current_task_co_relation",
})


def _text(value: Any) -> str:
    return str(value or "").strip()


def _first(row: Mapping[str, Any], *keys: str) -> str:
    for key in keys:
        value = _text(row.get(key))
        if value:
            return value
    return ""


def _list(value: Any) -> list[Any]:
    if value is None:
        return []
    if isinstance(value, list):
        return value
    return [value]


def _bool(value: Any) -> bool:
    """Parse transport booleans without treating ``"false"`` as truthy.

    Assignment events may arrive from CSV/SQLite/JSON and therefore carry
    booleans as strings.  A permissive ``bool(value)`` would let
    ``independent_contribution=false`` become true and close a co-proof.
    Unknown values stay false and remain an auditable gap.  Source trust is
    intentionally *not* accepted from this parser; it is derived from the
    governed source-type allow-list below.
    """
    if isinstance(value, bool):
        return value
    if isinstance(value, (int, float)):
        return value == 1
    return _text(value).lower() in {"1", "true", "yes", "y", "是", "真"}


def _role(value: Any) -> str | None:
    normalized = _text(value).lower()
    if normalized in LEAD_ROLES:
        return "lead"
    if normalized in CO_ROLES:
        return "co"
    return None


def _parse_time(value: Any) -> datetime | None:
    raw = _text(value)
    if not raw:
        return None
    try:
        parsed = datetime.fromisoformat(raw.replace("Z", "+00:00"))
    except ValueError:
        return None
    if parsed.tzinfo is None:
        parsed = parsed.replace(tzinfo=timezone.utc)
    return parsed.astimezone(timezone.utc)


def _event_sources(case: Mapping[str, Any]) -> list[Any]:
    """Read only the governed assignment-event slots, never Gold/reference."""
    values: list[Any] = []
    for key in ("assignment_events", "responsibility_assignment_events"):
        values.extend(_list(case.get(key)))
    routing_facts = case.get("routing_facts")
    if isinstance(routing_facts, Mapping):
        for key in ("assignment_events", "current_assignments"):
            values.extend(_list(routing_facts.get(key)))
    governance = case.get("governance")
    if isinstance(governance, Mapping):
        values.extend(_list(governance.get("assignment_events")))
    return values


def _compact(value: Any) -> str:
    """Normalize text for exact, whitespace-insensitive source binding."""
    text = _text(value).casefold()
    return "".join(char for char in text if char.isalnum() or "\u4e00" <= char <= "\u9fff")


def _fact_texts(value: Any) -> list[str]:
    """Collect display text from scalar/fact/list values without inference."""
    if value is None:
        return []
    if isinstance(value, Mapping):
        values = []
        for key in ("text", "value", "name", "label", "quote", "locator", "source_ref"):
            text = _text(value.get(key))
            if text:
                values.append(text)
        return values
    if isinstance(value, (list, tuple, set)):
        values: list[str] = []
        for item in value:
            values.extend(_fact_texts(item))
        return values
    text = _text(value)
    return [text] if text else []


def _item_binding_fields(item: Mapping[str, Any]) -> dict[str, list[str]]:
    """Expose only source-visible fields usable for deterministic binding."""
    evidence = item.get("evidence_refs") or item.get("evidence") or []
    return {
        "source_refs": [
            value for ref in _list(evidence)
            for value in _fact_texts(ref.get("source_ref") if isinstance(ref, Mapping) else None)
        ] + _fact_texts(item.get("source_ref")),
        "locators": [
            value for ref in _list(evidence)
            for value in _fact_texts(ref.get("locator") if isinstance(ref, Mapping) else None)
        ] + _fact_texts(item.get("source_locator")),
        "quotes": [
            value for ref in _list(evidence)
            for value in _fact_texts(ref.get("quote") if isinstance(ref, Mapping) else None)
        ] + _fact_texts(item.get("source_quote")),
        "actions": _fact_texts(item.get("actions")),
        "deliverables": _fact_texts(item.get("deliverables")),
        "all": (
            _fact_texts(item.get("obligation_text"))
            + _fact_texts(item.get("objects"))
            + _fact_texts(item.get("actions"))
            + _fact_texts(item.get("deliverables"))
            + [value for ref in _list(evidence) for value in _fact_texts(ref)]
        ),
    }


def _bind_event_to_work_items(
    events: list[dict[str, Any]],
    work_items: Iterable[Mapping[str, Any]],
    diagnostics: list[dict[str, Any]],
) -> None:
    """Bind ID-less events only on a unique exact source match.

    This is intentionally not a fuzzy ranker.  A locator/quote/action must
    match one packet WorkItem exactly after whitespace/punctuation folding;
    ties and weak generic hints stay unbound and therefore cannot close a
    responsibility proof.
    """
    indexed = [
        (item, _text(item.get("work_item_id")), _item_binding_fields(item))
        for item in work_items
        if isinstance(item, Mapping) and _text(item.get("work_item_id"))
    ]
    for event in events:
        if _text(event.get("work_item_id")):
            continue
        event_id = _text(event.get("event_id"))
        quote = _compact(event.get("quote"))
        locator = _compact(event.get("locator"))
        source_ref = _compact(event.get("source_ref"))
        action = _compact(event.get("action"))
        deliverable = _compact(event.get("deliverable"))
        scored: list[tuple[int, str, str]] = []
        for _, work_item_id, fields in indexed:
            score = 0
            method = ""
            locators = {_compact(value) for value in fields["locators"] if _compact(value)}
            source_refs = {_compact(value) for value in fields["source_refs"] if _compact(value)}
            quotes = {_compact(value) for value in fields["quotes"] if _compact(value)}
            actions = {_compact(value) for value in fields["actions"] if _compact(value)}
            deliverables = {_compact(value) for value in fields["deliverables"] if _compact(value)}
            all_text = {_compact(value) for value in fields["all"] if _compact(value)}
            if source_ref and source_ref in source_refs:
                score, method = 1020, "exact_source_ref"
            elif locator and locator in locators:
                score, method = 1000, "exact_locator"
            elif quote and len(quote) >= 6 and quote in quotes:
                score, method = 980, "exact_evidence_quote"
            elif action and len(action) >= 4 and action in actions:
                score, method = 900, "exact_action"
            elif deliverable and len(deliverable) >= 4 and deliverable in deliverables:
                score, method = 880, "exact_deliverable"
            elif quote and len(quote) >= 6 and any(
                len(text) >= 6 and text in quote for text in all_text
            ):
                score, method = 820, "quote_contains_item_fact"
            if score:
                scored.append((score, work_item_id, method))
        if not scored:
            diagnostics.append({
                "code": "assignment_event_unbound_work_item",
                "event_id": event_id,
                "detail": "事件没有与当前 WorkItem 唯一匹配的原文定位/引用/动作",
            })
            continue
        top_score = max(score for score, _, _ in scored)
        top = [(work_item_id, method) for score, work_item_id, method in scored if score == top_score]
        if len(top) != 1:
            diagnostics.append({
                "code": "assignment_event_ambiguous_binding",
                "event_id": event_id,
                "score": top_score,
                "work_item_ids": sorted(work_item_id for work_item_id, _ in top),
            })
            continue
        work_item_id, method = top[0]
        event["work_item_id"] = work_item_id
        event["binding_method"] = method
        event["binding_score"] = top_score
        diagnostics.append({
            "code": "assignment_event_bound_by_source",
            "event_id": event_id,
            "work_item_id": work_item_id,
            "method": method,
            "score": top_score,
        })


def extract_assignment_events(
    case: Mapping[str, Any],
    *,
    as_of: datetime | None = None,
    work_items: Iterable[Mapping[str, Any]] | None = None,
) -> dict[str, Any]:
    """Normalize and select current OA/dispatch assignment events.

    Required source identity is ``event_id``, ``unit`` and ``role``.  A
    ``work_item_id`` may be omitted only when a source_ref/quote/locator/action/
    deliverable can bind it uniquely to the current packet.  ``source_ref``
    is required for closure, so an event without a source locator remains an
    auditable gap rather than becoming a proof.
    """
    now = as_of or datetime.now(timezone.utc)
    if now.tzinfo is None:
        now = now.replace(tzinfo=timezone.utc)
    diagnostics: list[dict[str, Any]] = []
    events: list[dict[str, Any]] = []
    seen_ids: set[str] = set()
    case_id = _text(case.get("case_id"))
    for index, raw in enumerate(_event_sources(case)):
        if not isinstance(raw, Mapping):
            diagnostics.append({"code": "assignment_event_not_object", "index": index})
            continue
        event_id = _first(raw, "event_id", "assignment_id", "id")
        event_case_id = _first(raw, "case_id")
        if case_id and event_case_id and event_case_id != case_id:
            diagnostics.append({
                "code": "assignment_event_case_mismatch",
                "index": index,
                "event_id": event_id,
                "event_case_id": event_case_id,
                "case_id": case_id,
            })
            continue
        work_item_id = _first(raw, "work_item_id", "事项ID", "routing_work_item_id")
        unit = _first(raw, "unit", "unit_id", "department", "单位")
        role = _role(_first(raw, "role", "relation", "责任角色"))
        source_ref = _first(raw, "source_ref", "source_id", "evidence_ref", "依据")
        quote = _first(raw, "quote", "evidence_quote", "原文")
        locator = _first(raw, "locator", "source_locator", "位置")
        action = _first(raw, "action", "action_text", "办理动作", "动作")
        deliverable = _first(raw, "deliverable", "deliverable_text", "交付物", "成果")
        has_binding_hint = bool(source_ref or quote or locator or action or deliverable)
        if not event_id or not unit or role is None or (not work_item_id and not has_binding_hint):
            diagnostics.append({
                "code": "assignment_event_missing_required_field",
                "index": index,
                "event_id": event_id,
                "missing": [
                    key for key, value in (
                        ("event_id", event_id),
                        ("work_item_id", work_item_id),
                        ("unit", unit),
                        ("role", role),
                    ) if not value
                ],
            })
            continue
        if event_id in seen_ids:
            diagnostics.append({"code": "duplicate_assignment_event_id", "event_id": event_id})
            continue
        seen_ids.add(event_id)
        status = _first(raw, "status", "knowledge_status", "状态").lower() or "active"
        # Source type is deliberately not defaulted.  A caller must identify
        # the authoritative channel (OA dispatch, current document, etc.);
        # an untyped import may be inspected but cannot close proof.
        source_type = _first(raw, "source_type", "source_kind", "来源类型")
        # Trust is derived from the governed source-type allow-list.  The
        # transport flag is retained only as input metadata; accepting a
        # caller-supplied ``source_trusted=true`` would let arbitrary imports
        # manufacture authoritative proofs.
        source_trusted = source_type in TRUSTED_SOURCE_TYPES
        effective_from = _parse_time(raw.get("effective_from") or raw.get("生效时间"))
        effective_to = _parse_time(raw.get("effective_to") or raw.get("失效时间"))
        observed_at = _parse_time(raw.get("observed_at") or raw.get("observed_time"))
        if effective_from and effective_from > now:
            status = "future"
        if effective_to and effective_to <= now and status not in INACTIVE_STATUSES:
            status = "expired"
        if status not in ACTIVE_STATUSES:
            diagnostics.append({"code": "assignment_event_not_active", "event_id": event_id, "status": status})
        events.append({
            "event_id": event_id,
            "case_id": event_case_id or case_id,
            "work_item_id": work_item_id,
            "unit": unit,
            "role": role,
            "action": action,
            "deliverable": deliverable,
            "source_type": source_type,
            "source_trusted": source_trusted,
            "source_ref": source_ref,
            "quote": quote,
            "locator": locator,
            "assignment_basis": _first(raw, "assignment_basis", "分派依据"),
            "assignment_scope": _first(raw, "assignment_scope", "分派作用域"),
            "effective_from": effective_from.isoformat() if effective_from else None,
            "effective_to": effective_to.isoformat() if effective_to else None,
            "observed_at": observed_at.isoformat() if observed_at else None,
            "supersedes_event_id": _first(raw, "supersedes_event_id", "supersedes"),
            "status": status,
            "independent_contribution": _bool(raw.get("independent_contribution")),
        })

    if work_items is not None:
        _bind_event_to_work_items(events, work_items, diagnostics)

    superseded = {
        event["supersedes_event_id"]
        for event in events
        if event.get("status") in ACTIVE_STATUSES and event.get("supersedes_event_id")
    }
    active = [
        event for event in events
        if event.get("status") in ACTIVE_STATUSES and event["event_id"] not in superseded
    ]
    conflicts: list[dict[str, Any]] = []
    grouped: dict[tuple[str, str], list[dict[str, Any]]] = defaultdict(list)
    for event in active:
        if not _text(event.get("work_item_id")):
            continue
        grouped[(event["work_item_id"], event["role"])].append(event)
    for (work_item_id, role), rows in sorted(grouped.items()):
        units = sorted({row["unit"] for row in rows})
        if role == "lead" and len(units) > 1:
            conflicts.append({
                "code": "conflicting_current_lead_assignments",
                "work_item_id": work_item_id,
                "role": role,
                "units": units,
                "event_ids": [row["event_id"] for row in rows],
            })
    return {
        "schema_version": "current-assignment-events/1.1",
        "events": events,
        "active_events": active,
        "diagnostics": diagnostics,
        "conflicts": conflicts,
        "source_present": bool(events),
        "as_of": now.isoformat(),
    }


def _proof_id(work_item_id: str, role: str, unit: str, edges: Iterable[str]) -> str:
    payload = "|".join([work_item_id, role, unit, *sorted(set(edges))])
    return "RDP-" + hashlib.sha256(payload.encode("utf-8")).hexdigest()[:16]


def _evidence_refs(event: Mapping[str, Any]) -> list[dict[str, Any]]:
    if not event.get("source_ref"):
        return []
    return [{
        "source_ref": event.get("source_ref"),
        "source_type": event.get("source_type"),
        "quote": event.get("quote"),
        "locator": event.get("locator"),
    }]


def _authority_proofs(ledgers: Iterable[Mapping[str, Any]]) -> Iterable[tuple[str, str, str, Mapping[str, Any], Mapping[str, Any]]]:
    for ledger in ledgers:
        work_item_id = _text(ledger.get("work_item_id"))
        for row in ledger.get("rows") or []:
            if not isinstance(row, Mapping):
                continue
            unit = _text(row.get("unit"))
            if not unit:
                continue
            role_paths = row.get("role_evidence") or {}
            emitted: set[tuple[str, str]] = set()
            if isinstance(role_paths, Mapping):
                for role_name, role in (("主办", "lead"), ("协办", "co")):
                    path = role_paths.get(role_name)
                    if not isinstance(path, Mapping):
                        continue
                    for proof in path.get("authority_function_proofs") or []:
                        if not isinstance(proof, Mapping) or not bool(proof.get("证明闭合") or proof.get("proof_closed")):
                            continue
                        key = (role, _text(proof.get("函数ID") or proof.get("proof_id")))
                        emitted.add(key)
                        yield work_item_id, role, unit, row, proof
            # Rows produced by older ledger revisions may only carry a flat
            # authority_function_proofs list.  Infer its single role from the
            # row's eligibility; if absent, the proof's declared purpose is
            # the only allowed discriminator (never the model decision).
            eligible = {
                "lead" if str(value) == "主办" else "co" if str(value) == "协办" else ""
                for value in row.get("role_eligibility") or []
            } - {""}
            for proof in row.get("authority_function_proofs") or []:
                if not isinstance(proof, Mapping) or not bool(proof.get("证明闭合") or proof.get("proof_closed")):
                    continue
                proof_key = _text(proof.get("函数ID") or proof.get("proof_id"))
                if eligible:
                    roles = sorted(eligible)
                else:
                    purpose = " ".join(_text(proof.get(key)) for key in ("函数用途", "权责性质", "proof_type"))
                    roles = ["co" if "独立贡献" in purpose or "协办" in purpose else "lead"]
                for role in roles:
                    if (role, proof_key) in emitted:
                        continue
                    emitted.add((role, proof_key))
                    yield work_item_id, role, unit, row, proof


def _source_document_lead_proofs(
    items: Mapping[str, Mapping[str, Any]],
) -> Iterable[tuple[str, str, str, Mapping[str, Any], list[dict[str, Any]]]]:
    """Yield source-visible E1 lead facts as bounded proof candidates.

    This path consumes only actors compiled from the current source document.
    It does not infer a role from a unit name, a retrieval path, or an LLM
    claim.  ``current_source_lead`` is emitted by the source-side enrichment
    compiler for an explicit current-task lead relation; the inline scope is
    emitted by the parser for a labelled current responsibility row.  A row
    must still carry a visible evidence reference and a canonical unit.
    """
    for work_item_id, item in items.items():
        for actor in item.get("actors") or []:
            if not isinstance(actor, Mapping) or actor.get("identity_only"):
                continue
            if not bool(actor.get("structured_source_fact")):
                continue
            if _text(actor.get("structured_source_evidence_grade")) not in {
                "E1", "E1_CURRENT_SOURCE",
            }:
                continue
            if _text(actor.get("structured_assignment_scope")) not in SOURCE_DOCUMENT_LEAD_SCOPES:
                continue
            if _text(actor.get("relation_hint")) != "lead":
                continue
            unit = _first(actor, "normalized_unit", "unit", "text", "original_surface")
            refs = [
                dict(ref) for ref in actor.get("evidence_refs") or []
                if isinstance(ref, Mapping)
                and (_text(ref.get("quote")) or _text(ref.get("locator")))
            ]
            if not unit or not refs:
                continue
            # A source-side enrichment row is only eligible for this proof
            # channel when it explicitly identifies a lead relation.  Inline
            # responsibility rows carry their role in ``relation_hint``; the
            # source-side candidate compiler carries the governed source type.
            source_types = {
                _text(value)
                for value in actor.get("source_side_types") or []
                if _text(value)
            }
            scope = _text(actor.get("structured_assignment_scope"))
            if scope in {"current_source_lead", "current_office_routing"} and "explicit_current_task_lead_relation" not in source_types:
                continue
            yield work_item_id, "lead", unit, actor, refs


def _source_document_co_proofs(
    items: Mapping[str, Mapping[str, Any]],
) -> Iterable[tuple[str, str, str, Mapping[str, Any], list[dict[str, Any]]]]:
    """Yield only explicit current-source co-actor proofs.

    The source compiler marks a concrete co-actor when the same current
    instruction contains a coordinated action clause.  This helper
    deliberately requires all of the following: E1 source evidence, a
    visible quote, one of the bounded current-source scopes, and an explicit
    ``会同/配合/协办/协同`` cue in that quote.  A catalogue hit, a generic
    ``各有关单位`` phrase, or an E2 attachment excerpt cannot close a proof.
    """
    for work_item_id, item in items.items():
        for actor in item.get("actors") or []:
            if not isinstance(actor, Mapping) or actor.get("identity_only"):
                continue
            if not bool(actor.get("structured_source_fact")):
                continue
            if _text(actor.get("structured_source_evidence_grade")) not in {
                "E1", "E1_CURRENT_SOURCE",
            }:
                continue
            if _text(actor.get("structured_assignment_scope")) not in SOURCE_DOCUMENT_CO_SCOPES:
                continue
            if _text(actor.get("relation_hint")) != "co":
                continue
            scope = _text(actor.get("structured_assignment_scope"))
            # Enrichment candidates are explicitly marked as source-side
            # candidates; current-office rows are already source-authorized
            # facts and carry their own role marker.  Keep the two channels
            # separate so a bare actor mention cannot enter either proof path.
            if scope == SOURCE_DOCUMENT_CO_SCOPE and not bool(actor.get("source_side_candidate")):
                continue
            if scope == "current_office_routing" and bool(actor.get("source_side_candidate")):
                continue
            source_types = {
                _text(value) for value in actor.get("source_side_types") or []
                if _text(value)
            }
            if not source_types.intersection(SOURCE_DOCUMENT_CO_TYPES):
                continue
            refs = [
                dict(ref) for ref in actor.get("evidence_refs") or []
                if isinstance(ref, Mapping)
                and _text(ref.get("quote"))
                and any(
                    cue in _text(ref.get("quote"))
                    for cue in ("会同", "配合", "协办", "协同")
                )
            ]
            if not refs:
                continue
            unit = _first(actor, "normalized_unit", "unit", "text", "original_surface")
            if not unit:
                continue
            yield work_item_id, "co", unit, actor, refs


def build_responsibility_data_plane(
    packet: Mapping[str, Any],
    case: Mapping[str, Any],
    ledgers: Iterable[Mapping[str, Any]],
    decision: Mapping[str, Any] | None = None,
    *,
    as_of: datetime | None = None,
    mode: str = "shadow",
) -> dict[str, Any]:
    """Produce proof/gap records without changing the routing decision."""
    assignment = extract_assignment_events(
        case,
        as_of=as_of,
        work_items=packet.get("work_items") or [],
    )
    conflicts_by_key = {
        (row["work_item_id"], row["role"]): row
        for row in assignment["conflicts"]
    }
    items = {
        _text(item.get("work_item_id")): item
        for item in packet.get("work_items") or []
        if isinstance(item, Mapping) and _text(item.get("work_item_id"))
    }
    proofs: list[dict[str, Any]] = []
    gaps: list[dict[str, Any]] = []

    def add_proof(work_item_id: str, role: str, unit: str, status: str,
                  edges: list[str], refs: list[dict[str, Any]], reason: str,
                  source_types: list[str] | None = None) -> None:
        proofs.append({
            "proof_id": _proof_id(work_item_id, role, unit, edges),
            "status": status,
            "verdict": role,
            "work_item_id": work_item_id,
            "unit": unit,
            "proof_edges": edges,
            "evidence_refs": refs,
            "source_types": sorted(set(source_types or [])),
            "reason": reason,
        })

    for work_item_id, item in items.items():
        active_for_item = [row for row in assignment["active_events"] if row["work_item_id"] == work_item_id]
        for event in active_for_item:
            role, unit = event["role"], event["unit"]
            conflict = conflicts_by_key.get((work_item_id, role))
            refs = _evidence_refs(event)
            edges = ["current_assignment", "source_ref"] if refs else ["current_assignment"]
            if conflict:
                add_proof(work_item_id, role, unit, "conflict", edges, refs, "当前主办分派存在多个有效单位", [event["source_type"]])
                continue
            if not refs:
                add_proof(work_item_id, role, unit, "open", edges, refs, "当前分派缺少可定位的权威来源", [event["source_type"]])
                continue
            if not event.get("source_trusted"):
                add_proof(work_item_id, role, unit, "open", edges, refs, "当前分派来源系统未登记为受信来源", [event["source_type"]])
                continue
            explicit_form_role_assignment = (
                role == "co"
                and event.get("source_type") == "current_document"
                and _text(event.get("assignment_basis"))
                == "explicit_current_form_role"
            )
            explicit_collective_source_assignment = (
                role == "co"
                and event.get("source_type") == "current_document"
                and _text(event.get("assignment_basis"))
                == "explicit_current_collective_role"
            )
            if role == "co" and not (
                event.get("action") and event.get("deliverable")
            ) and not event.get("independent_contribution") \
                    and not explicit_form_role_assignment \
                    and not explicit_collective_source_assignment:
                add_proof(work_item_id, role, unit, "open", edges, refs, "协办分派缺少独立动作与交付物闭合", [event["source_type"]])
                continue
            required = ["current_assignment", "source_ref"]
            if role == "co" and not (
                explicit_form_role_assignment
                or explicit_collective_source_assignment
            ):
                required.extend(["independent_action", "independent_deliverable"])
            add_proof(
                work_item_id,
                role,
                unit,
                "closed",
                required,
                refs,
                (
                    "当前公文表单明确分派了协办角色"
                    if explicit_form_role_assignment
                    else "当前源文明确集合主体承担独立协办动作"
                    if explicit_collective_source_assignment
                    else "当前任务分派与责任角色已由来源闭合"
                ),
                [event["source_type"]],
            )

        for actor in item.get("actors") or []:
            if not isinstance(actor, Mapping) or actor.get("identity_only"):
                continue
            unit = _first(actor, "normalized_unit", "unit", "text", "original_surface")
            relation = _role(actor.get("relation_hint"))
            # Do not treat an LLM actor mention plus an evidence quote as a
            # current assignment.  Only the official-form/event binder emits
            # ``current_document_assignment``; inline/source-side lead facts
            # are handled by the narrower proof helper below.
            explicit_document_assignment = (
                bool(actor.get("structured_source_fact"))
                and _text(actor.get("structured_source_evidence_grade"))
                in {"E1", "E1_CURRENT_SOURCE"}
                and _text(actor.get("structured_assignment_scope"))
                == "current_document_assignment"
            )
            if not unit or relation is None or not explicit_document_assignment:
                continue
            refs = [dict(ref) for ref in actor.get("evidence_refs") or [] if isinstance(ref, Mapping)]
            edges = ["current_document_assignment", "source_evidence"]
            conflict = conflicts_by_key.get((work_item_id, relation))
            if conflict:
                add_proof(work_item_id, relation, unit, "conflict", edges, refs, "动态分派与当前主办/协办存在冲突", ["current_document"])
            elif relation == "lead":
                add_proof(work_item_id, relation, unit, "closed", edges, refs, "来文明确主体及责任关系", ["current_document"])
            else:
                add_proof(work_item_id, relation, unit, "open", edges, refs, "来文主体不足以证明协办的独立贡献", ["current_document"])

        # Source-document lead proofs are opt-in at the caller.  The data
        # plane always records them in shadow so coverage can be measured
        # without changing a decision; the runtime's ``source_document_proof``
        # mode controls whether they are projected into the result.
        for (
            source_work_item_id,
            source_role,
            source_unit,
            actor,
            refs,
        ) in _source_document_lead_proofs({work_item_id: item}):
            active_assignment_units = {
                _text(event.get("unit"))
                for event in active_for_item
                if _text(event.get("role")) == source_role
            }
            if (
                (source_work_item_id, source_role) in conflicts_by_key
                or (
                    active_assignment_units
                    and source_unit not in active_assignment_units
                )
            ):
                add_proof(
                    source_work_item_id,
                    source_role,
                    source_unit,
                    "conflict",
                    ["current_document_assignment", "source_evidence", "explicit_source_role"],
                    refs,
                    "当前文档牵头事实与动态分派存在冲突",
                    ["current_document"],
                )
                continue
            add_proof(
                source_work_item_id,
                source_role,
                source_unit,
                "closed",
                ["current_document_assignment", "source_evidence", "explicit_source_role"],
                refs,
                "当前源文明确写出牵头/主办关系",
                ["current_document"],
            )

        # A concrete co-actor written in the same current source instruction
        # is a closed source proof when the E1 clause is explicit and bound to
        # this WorkItem.  OA/dispatch events remain stronger: an active event
        # for the same role either confirms the same unit or marks a conflict,
        # so this path cannot silently override a live assignment.
        for (
            source_work_item_id,
            source_role,
            source_unit,
            actor,
            refs,
        ) in _source_document_co_proofs({work_item_id: item}):
            active_assignment_units = {
                _text(event.get("unit"))
                for event in active_for_item
                if _text(event.get("role")) == source_role
            }
            # Multiple co units are a valid joint assignment. A source
            # co-actor must not be treated as a conflict merely because an
            # already-recorded co event names another collaborator; only an
            # explicit conflict record invalidates the source proof.
            if (source_work_item_id, source_role) in conflicts_by_key:
                add_proof(
                    source_work_item_id,
                    source_role,
                    source_unit,
                    "conflict",
                    [
                        "current_document_assignment",
                        "source_evidence",
                        "explicit_source_role",
                        "coordinated_current_action",
                    ],
                    refs,
                    "当前源文协办事实与动态分派存在冲突",
                    ["current_document"],
                )
                continue
            add_proof(
                source_work_item_id,
                source_role,
                source_unit,
                "closed",
                [
                    "current_document_assignment",
                    "source_evidence",
                    "explicit_source_role",
                    "coordinated_current_action",
                ],
                refs,
                "当前源文同句明确写出会同/配合主体及办理动作",
                ["current_document"],
            )

    for work_item_id, role, unit, row, authority in _authority_proofs(ledgers):
        if (work_item_id, role) in conflicts_by_key:
            continue
        refs = [dict(ref) for ref in row.get("evidence_refs") or [] if isinstance(ref, Mapping)]
        source_ref = _first(authority, "来源原文ID", "原文来源", "source_ref")
        if source_ref:
            refs.append({"source_ref": source_ref, "source_type": _first(authority, "来源类型", "source_type"), "quote": authority.get("证据片段"), "locator": authority.get("原文位置")})
        add_proof(work_item_id, role, unit, "closed", ["authority_function", "current_obligation", "object_or_deliverable", "procedure_stage", "jurisdiction", "exclusion_clear"], refs, "已闭合的权责函数证明", ["authority_function"])

    # Existing deterministic rule executors may already have closed a
    # governed current-responsibility call before this data plane runs.  Reuse
    # only the machine proof receipt (rule id + proof paths + bound evidence),
    # never the unit name by itself and never an LLM claim.
    for claim in (decision or {}).get("decisions") or []:
        if not isinstance(claim, Mapping):
            continue
        if claim.get("confirmation_status") != "confirmed":
            continue
        if _text(claim.get("decision_source")) not in {"deterministic_proof", "deterministic_function"}:
            continue
        role = _text(claim.get("role"))
        work_item_id = _text(claim.get("work_item_id"))
        unit = _text(claim.get("unit"))
        receipt = claim.get("current_responsibility_claim")
        if role not in {"lead", "co"} or not work_item_id or not unit or not isinstance(receipt, Mapping):
            continue
        rule_id = _text(receipt.get("proof_rule_id"))
        paths = [_text(value) for value in receipt.get("proof_paths") or [] if _text(value)]
        refs = [dict(ref) for ref in claim.get("evidence_refs") or [] if isinstance(ref, Mapping)]
        if not rule_id or not paths or not refs:
            continue
        add_proof(work_item_id, role, unit, "closed", ["governed_rule", rule_id, *paths], refs, "既有确定性责任规则已提供闭合回执", ["governed_rule"])

    closed = [row for row in proofs if row["status"] == "closed"]
    closed_by_item: dict[str, dict[str, list[str]]] = defaultdict(lambda: {"lead_units": [], "co_units": []})
    for row in closed:
        key = "lead_units" if row["verdict"] == "lead" else "co_units"
        if row["unit"] not in closed_by_item[row["work_item_id"]][key]:
            closed_by_item[row["work_item_id"]][key].append(row["unit"])
    for work_item_id in items:
        if not any(row["work_item_id"] == work_item_id for row in proofs):
            gaps.append({"work_item_id": work_item_id, "code": "no_authoritative_responsibility_source", "detail": "没有当前分派、当前文档明确责任或闭合权责函数"})
    claims = [row for row in (decision or {}).get("decisions") or [] if isinstance(row, Mapping)]
    proof_keys = {(row["work_item_id"], row["verdict"], row["unit"]) for row in closed}
    unbacked_claims = [
        {"work_item_id": _text(row.get("work_item_id")), "role": _text(row.get("role")), "unit": _text(row.get("unit"))}
        for row in claims
        if row.get("confirmation_status") == "confirmed"
        and (_text(row.get("work_item_id")), _text(row.get("role")), _text(row.get("unit"))) not in proof_keys
    ]
    return {
        "schema_version": SCHEMA_VERSION,
        "mode": mode if mode in {"shadow", "active"} else "shadow",
        "gold_loaded": False,
        "assignment_events": assignment,
        "proofs": proofs,
        "closed_units_by_work_item": {
            key: {field: sorted(values) for field, values in value.items()}
            for key, value in sorted(closed_by_item.items())
        },
        "gaps": gaps,
        "conflicts": assignment["conflicts"],
        "unbacked_confirmed_claims": unbacked_claims,
        "coverage": {
            "work_item_count": len(items),
            "assignment_event_count": len(assignment["events"]),
            "active_assignment_count": len(assignment["active_events"]),
            "proof_count": len(proofs),
            "closed_proof_count": len(closed),
            "open_proof_count": sum(row["status"] == "open" for row in proofs),
            "conflict_count": len(assignment["conflicts"]),
            "gap_count": len(gaps),
            "unbacked_confirmed_claim_count": len(unbacked_claims),
        },
        "decision_boundary": "仅闭合权威来源证明；不读取 Gold，不从检索或模型建议生成责任",
    }


def project_closed_assignments(data_plane: Mapping[str, Any]) -> dict[str, dict[str, list[str]]]:
    """Return only proof-closed units for an optional active dispatch gate."""
    return {
        _text(work_item_id): {
            "lead_units": sorted(_list(values.get("lead_units"))),
            "co_units": sorted(_list(values.get("co_units"))),
        }
        for work_item_id, values in (data_plane.get("closed_units_by_work_item") or {}).items()
        if isinstance(values, Mapping)
    }


def project_assignment_proofs_to_decision(
    decision: dict[str, Any],
    data_plane: Mapping[str, Any],
    packet: Mapping[str, Any],
) -> dict[str, Any]:
    """Project closed current assignment events into deterministic claims.

    The data plane must not remain observation-only: once an OA/督办 event is
    closed, the event itself is the authoritative claim.  This function only
    copies such claims into the decision; it never invents a unit from a model
    candidate or a retrieval result.  The runtime calls it only in active mode.
    """
    items = {
        _text(item.get("work_item_id")): item
        for item in packet.get("work_items") or []
        if isinstance(item, Mapping) and _text(item.get("work_item_id"))
    }
    assignment = data_plane.get("assignment_events") or {}
    active_events = [
        event for event in assignment.get("active_events") or []
        if isinstance(event, Mapping)
    ]
    event_by_key = {
        (_text(event.get("work_item_id")), _text(event.get("role")), _text(event.get("unit"))): event
        for event in active_events
        if _text(event.get("source_type")) in TRUSTED_SOURCE_TYPES
    }
    closed = [
        proof for proof in data_plane.get("proofs") or []
        if isinstance(proof, Mapping)
        and _text(proof.get("status")) == "closed"
        and _text(proof.get("verdict")) in {"lead", "co"}
        and (_text(proof.get("work_item_id")), _text(proof.get("verdict")), _text(proof.get("unit"))) in event_by_key
    ]
    if not closed:
        return {"status": "no_closed_assignment", "added": [], "overridden": []}

    # A closed current assignment is authoritative for that WorkItem/role.
    # Demote a different model or authority-function claim instead of leaving
    # two simultaneous leads in the automatic union.  Conflicting current
    # assignment events never enter ``closed`` (they are marked conflict), so
    # this does not hide an unresolved OA contradiction.
    authoritative_units: dict[tuple[str, str], set[str]] = defaultdict(set)
    for proof in closed:
        authoritative_units[
            (_text(proof.get("work_item_id")), _text(proof.get("verdict")))
        ].add(_text(proof.get("unit")))

    claims = [claim for claim in decision.get("decisions") or [] if isinstance(claim, dict)]
    by_key = {
        (_text(claim.get("work_item_id")), _text(claim.get("role")), _text(claim.get("unit"))): claim
        for claim in claims
    }
    added: list[dict[str, str]] = []
    overridden: list[dict[str, str]] = []

    for claim in claims:
        if claim.get("confirmation_status") != "confirmed":
            continue
        claim_key = (_text(claim.get("work_item_id")), _text(claim.get("role")))
        units = authoritative_units.get(claim_key)
        if not units or _text(claim.get("unit")) in units:
            continue
        claim["confirmation_status"] = "suggested"
        claim["authoritative_assignment_superseded"] = True
        claim["exclusion_reason"] = "同一事项存在已闭合的当前责任分派"
        overridden.append({
            "work_item_id": claim_key[0],
            "role": claim_key[1],
            "unit": _text(claim.get("unit")),
        })

    def item_fact(item: Mapping[str, Any], field: str) -> str:
        for raw in item.get(field) or []:
            value = _text(raw.get("text") if isinstance(raw, Mapping) else raw)
            if value:
                return value
        return _text(item.get("obligation_text"))

    for proof in closed:
        work_item_id = _text(proof.get("work_item_id"))
        role = _text(proof.get("verdict"))
        unit = _text(proof.get("unit"))
        event = event_by_key[(work_item_id, role, unit)]
        item = items.get(work_item_id) or {}
        key = (work_item_id, role, unit)
        claim = by_key.get(key)
        if claim is None:
            claim = {
                "candidate_id": None,
                "unit": unit,
                "role": role,
                "work_item_id": work_item_id,
                "event_ids": [],
                "gate_deviation": None,
                "current_responsibility_claim": None,
                "evidence_refs": [],
                "responsibility_ids": [],
                "matched_concept_ids": [],
                "reasoning_steps": [],
                "exclusion_reason": "",
            }
            claims.append(claim)
            by_key[key] = claim
            added.append({"work_item_id": work_item_id, "role": role, "unit": unit})
        elif claim.get("confirmation_status") != "confirmed" or claim.get("decision_source") != "deterministic_proof":
            overridden.append({"work_item_id": work_item_id, "role": role, "unit": unit})

        action = _first(event, "action", "action_text", "办理动作", "动作") or item_fact(item, "actions")
        object_text = item_fact(item, "objects")
        deliverable = _first(event, "deliverable", "deliverable_text", "交付物", "成果") or item_fact(item, "deliverables")
        role_name = "主办" if role == "lead" else "协办"
        claim.update({
            "role": role,
            "confirmation_status": "confirmed",
            "decision_source": "deterministic_proof",
            "event_ids": sorted(set(claim.get("event_ids") or []) | {_text(event.get("event_id"))}),
            "evidence_refs": _evidence_refs(event),
            "current_responsibility_claim": {
                "basis": "EXTERNAL_CURRENT_LEAD" if role == "lead" else "EXTERNAL_CURRENT_CO",
                "action": action or "当前分派事项",
                "object": object_text or "当前工作事项",
                "deliverable": deliverable or None,
                "duty": f"受信当前责任事件明确由{unit}承担{role_name}",
                "jurisdiction_match": True,
            },
            "reasoning_steps": [
                "当前责任事件已由受信来源闭合",
                f"source_ref={_text(event.get('source_ref'))}",
            ],
            "authoritative_assignment_projection": True,
        })

    decision["decisions"] = claims
    projection = {
        "status": "applied",
        "added": added,
        "overridden": overridden,
        "proof_count": len(closed),
        "decision_boundary": "只投影已闭合的当前责任事件，不从模型候选或Gold生成单位",
    }
    decision["assignment_projection"] = projection
    return projection


def project_source_document_proofs_to_decision(
    decision: dict[str, Any],
    data_plane: Mapping[str, Any],
    packet: Mapping[str, Any],
) -> dict[str, Any]:
    """Project only closed E1 source-document role proofs.

    This is intentionally separate from the OA assignment projection.  A
    source document can provide a deterministic lead or explicitly coordinated
    co relation, but it must never silently override a different closed OA
    assignment.  The caller enables this path explicitly for an A/B run;
    shadow remains observation-only and the model recommendation is untouched.
    """
    items = {
        _text(item.get("work_item_id")): item
        for item in packet.get("work_items") or []
        if isinstance(item, Mapping) and _text(item.get("work_item_id"))
    }
    closed = [
        proof for proof in data_plane.get("proofs") or []
        if isinstance(proof, Mapping)
        and _text(proof.get("status")) == "closed"
        and _text(proof.get("verdict")) in {"lead", "co"}
        and "explicit_source_role" in {
            _text(edge) for edge in proof.get("proof_edges") or []
        }
        and "current_document" in {
            _text(value) for value in proof.get("source_types") or []
        }
        and _text(proof.get("work_item_id")) in items
        and _text(proof.get("unit"))
    ]
    if not closed:
        return {
            "status": "no_closed_source_document_proof",
            "added": [],
            "overridden": [],
            "proof_count": 0,
        }

    authoritative_units: dict[tuple[str, str], set[str]] = defaultdict(set)
    for proof in closed:
        authoritative_units[
            (_text(proof.get("work_item_id")), _text(proof.get("verdict")))
        ].add(_text(proof.get("unit")))

    claims = [
        claim for claim in decision.get("decisions") or []
        if isinstance(claim, dict)
    ]
    by_key = {
        (
            _text(claim.get("work_item_id")),
            _text(claim.get("role")),
            _text(claim.get("unit")),
        ): claim
        for claim in claims
    }
    added: list[dict[str, str]] = []
    overridden: list[dict[str, str]] = []
    for claim in claims:
        if claim.get("confirmation_status") != "confirmed":
            continue
        key = (_text(claim.get("work_item_id")), _text(claim.get("role")))
        units = authoritative_units.get(key)
        if not units or _text(claim.get("unit")) in units:
            continue
        # A previously applied OA proof is stronger than source text.  The
        # source proof would have been marked conflict in the data plane, but
        # keep this guard local so callers cannot accidentally reverse the
        # precedence by invoking projections in another order.
        if _text(claim.get("decision_source")) == "deterministic_proof":
            continue
        claim["confirmation_status"] = "suggested"
        claim["source_document_proof_superseded"] = True
        claim["exclusion_reason"] = "同一事项存在更具体的源文责任证明"
        overridden.append({
            "work_item_id": key[0],
            "role": key[1],
            "unit": _text(claim.get("unit")),
        })

    def item_fact(item: Mapping[str, Any], field: str) -> str:
        for raw in item.get(field) or []:
            value = _text(raw.get("text") if isinstance(raw, Mapping) else raw)
            if value:
                return value
        return _text(item.get("obligation_text"))

    for proof in closed:
        work_item_id = _text(proof.get("work_item_id"))
        role = _text(proof.get("verdict"))
        unit = _text(proof.get("unit"))
        key = (work_item_id, role, unit)
        claim = by_key.get(key)
        if claim is None:
            claim = {
                "candidate_id": None,
                "unit": unit,
                "role": role,
                "work_item_id": work_item_id,
                "event_ids": [],
                "gate_deviation": None,
                "current_responsibility_claim": None,
                "evidence_refs": [],
                "responsibility_ids": [],
                "matched_concept_ids": [],
                "reasoning_steps": [],
                "exclusion_reason": "",
            }
            claims.append(claim)
            by_key[key] = claim
            added.append({"work_item_id": work_item_id, "role": role, "unit": unit})
        item = items[work_item_id]
        refs = [
            dict(ref) for ref in proof.get("evidence_refs") or []
            if isinstance(ref, Mapping)
        ]
        role_name = "主办/牵头" if role == "lead" else "协办/配合"
        claim.update({
            "role": role,
            "confirmation_status": "confirmed",
            "decision_source": "deterministic_proof",
            "evidence_refs": refs,
            "current_responsibility_claim": {
                "basis": (
                    "CURRENT_SOURCE_EXPLICIT_LEAD"
                    if role == "lead"
                    else "CURRENT_SOURCE_EXPLICIT_CO"
                ),
                "action": item_fact(item, "actions") or "当前源文办理事项",
                "object": item_fact(item, "objects") or "当前工作事项",
                "deliverable": item_fact(item, "deliverables") or None,
                "duty": f"当前源文明确由{unit}承担{role_name}",
                "jurisdiction_match": True,
            },
            "reasoning_steps": [
                (
                    "当前源文 E1 责任句明确写出牵头/主办关系"
                    if role == "lead"
                    else "当前源文 E1 同句明确写出会同/配合主体及办理动作"
                ),
                "原文证据已绑定到同一 WorkItem",
            ],
            "authoritative_source_document_projection": True,
        })

    decision["decisions"] = claims
    projection = {
        "status": "applied",
        "added": added,
        "overridden": overridden,
        "proof_count": len(closed),
        "decision_boundary": (
            "只投影当前源文 E1 明确 lead/co 证明；OA 受信分派优先，"
            "不从模型候选或 Gold 生成单位"
        ),
    }
    decision["source_document_projection"] = projection
    return projection


def enforce_closed_proof_gate(
    decision: dict[str, Any],
    data_plane: Mapping[str, Any],
) -> list[dict[str, Any]]:
    """Demote confirmed claims that have no closed source proof.

    The caller must refresh its phase/document projections after this pure
    claim mutation.  Keeping the gate separate makes shadow/active A/B runs
    explicit and reversible.
    """
    proof_keys = {
        (_text(row.get("work_item_id")), _text(row.get("verdict")), _text(row.get("unit")))
        for row in data_plane.get("proofs") or []
        if isinstance(row, Mapping) and _text(row.get("status")) == "closed"
    }
    violations: list[dict[str, Any]] = []
    for claim in decision.get("decisions") or []:
        if not isinstance(claim, dict) or claim.get("confirmation_status") != "confirmed":
            continue
        role = _text(claim.get("role"))
        if role not in {"lead", "co"}:
            continue
        key = (_text(claim.get("work_item_id")), role, _text(claim.get("unit")))
        if key in proof_keys:
            continue
        violations.append({
            "code": "confirmed_role_without_closed_source_proof",
            "work_item_id": key[0],
            "role": role,
            "unit": key[2],
            "detail": "active proof gate requires a current authoritative proof",
        })
        claim["confirmation_status"] = "suggested"
        claim["invariant_demoted"] = "confirmed_role_without_closed_source_proof"
    return violations


def demote_unbacked_generic_co_claims(
    decision: dict[str, Any],
    data_plane: Mapping[str, Any],
) -> list[dict[str, Any]]:
    """Remove generic model co claims when a concrete source role exists.

    A model may turn a broad phrase such as ``各相关部门`` into a confirmed
    co route even though the current source names concrete collaborators.  In
    that situation the broad claim is not an alternative proof; it is an
    unsupported expansion.  Demote it only when the data plane contains at
    least one closed, current-document concrete co proof.  Explicit generic
    form assignments remain protected because they have their own closed
    proof key.
    """
    def text(value: Any) -> str:
        return str(value or "").strip()

    def generic(unit: str) -> bool:
        return unit.startswith("各") or "相关部门" in unit or "相关单位" in unit

    closed_source = {
        (text(row.get("work_item_id")), text(row.get("verdict")), text(row.get("unit")))
        for row in data_plane.get("proofs") or []
        if isinstance(row, Mapping)
        and text(row.get("status")) == "closed"
        and text(row.get("verdict")) == "co"
        and "current_document" in {text(value) for value in row.get("source_types") or []}
        and "explicit_source_role" in {text(value) for value in row.get("proof_edges") or []}
        and text(row.get("unit"))
    }
    concrete_source = {
        key for key in closed_source if not generic(key[2])
    }
    if not concrete_source:
        return []
    violations: list[dict[str, Any]] = []
    for claim in decision.get("decisions") or []:
        if not isinstance(claim, dict) or claim.get("confirmation_status") != "confirmed":
            continue
        if text(claim.get("role")) != "co":
            continue
        unit = text(claim.get("unit"))
        key = (text(claim.get("work_item_id")), "co", unit)
        if not generic(unit) or key in closed_source:
            continue
        claim["confirmation_status"] = "suggested"
        claim["invariant_demoted"] = "generic_co_without_current_source_proof"
        violations.append({
            "code": "generic_co_without_current_source_proof",
            "work_item_id": key[0],
            "role": "co",
            "unit": unit,
            "detail": "当前源文已证明具体协办单位，泛化模型协办未获得独立当前源文证明",
        })
    return violations
