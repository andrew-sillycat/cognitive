#!/usr/bin/env python3
"""复杂事项分流与责任组聚合。

这里的“聚合”是裁决上下文的聚合，不是把多个 WorkItem 合并成一个业务
事项。WorkItem 仍然是证据和责任裁决的最小粒度；责任组只提供共享的主体、
责任片段和交付边界，避免复杂交办件把相同上下文重复注入模型。

本模块只使用结构字段和 runtime.json 中的工程阈值，不维护业务词表、部门
名称或评测答案。
"""

from __future__ import annotations

from collections import defaultdict
from copy import deepcopy
import hashlib
from typing import Any


DEFAULT_POLICY: dict[str, Any] = {
    "enabled": True,
    "simple_max_work_items": 3,
    "mixed_max_work_items": 8,
    "complex_trigger_work_items": 9,
    "complex_trigger_action_claims": 18,
    "complex_trigger_chars": 12000,
    "complex_trigger_evidence_refs": 18,
    "responsibility_group_max_auto_items": 8,
    "adjudication_batch_size": 4,
    "overflow_policy": "preserve_and_review",
}


def _text(value: Any) -> str:
    return str(value or "").strip()


def _items(value: Any) -> list[dict[str, Any]]:
    return [row for row in value or [] if isinstance(row, dict)]


def _unique_text(values: list[Any], limit: int = 8) -> list[str]:
    result: list[str] = []
    seen: set[str] = set()
    for value in values:
        text = _text(value)
        if not text or text in seen:
            continue
        seen.add(text)
        result.append(text)
        if len(result) >= limit:
            break
    return result


def _actor_signature(item: dict[str, Any]) -> str:
    scope_id = _text(item.get("actor_scope_id"))
    if scope_id:
        return f"scope:{scope_id}"
    actors: list[str] = []
    for actor in _items(item.get("actors")):
        actors.append(
            _text(actor.get("normalized_unit"))
            or _text(actor.get("text"))
        )
    actors = sorted(set(value for value in actors if value))
    return "actors:" + "|".join(actors) if actors else "actors:unknown"


def _evidence_anchor(item: dict[str, Any]) -> str:
    """Use source location as a strict grouping key, never semantic similarity."""
    refs: list[tuple[str, str, str]] = []
    for ref in _items(item.get("evidence_refs")):
        source_ref = _text(ref.get("source_ref"))
        locator = _text(ref.get("locator"))
        quote = _text(ref.get("quote"))
        if source_ref or locator or quote:
            refs.append((source_ref, locator, quote))
    if not refs:
        return "anchor:unknown"
    payload = repr(sorted(refs)).encode("utf-8")
    return "anchor:" + hashlib.sha1(payload).hexdigest()[:16]


def _boundary_types(item: dict[str, Any]) -> list[str]:
    boundaries: list[str] = []
    if _items(item.get("deliverables")):
        boundaries.append("deliverable")
    if _items(item.get("deadline")):
        boundaries.append("deadline")
    if _items(item.get("requested_change")):
        boundaries.append("requested_change")
    if _text(item.get("purpose")) or isinstance(item.get("purpose"), list):
        boundaries.append("purpose")
    return boundaries


def _compact_refs(items: list[dict[str, Any]], limit: int = 3) -> list[dict[str, str]]:
    result: list[dict[str, str]] = []
    seen: set[tuple[str, str, str]] = set()
    for item in items:
        for ref in _items(item.get("evidence_refs")):
            row = {
                key: _text(ref.get(key))
                for key in ("source_ref", "locator", "quote")
                if _text(ref.get(key))
            }
            marker = (
                row.get("source_ref", ""),
                row.get("locator", ""),
                row.get("quote", ""),
            )
            if not marker in seen and row:
                seen.add(marker)
                result.append(row)
            if len(result) >= limit:
                return result
    return result


def _compact_actors(items: list[dict[str, Any]]) -> list[dict[str, Any]]:
    result: list[dict[str, Any]] = []
    seen: set[tuple[str, str, bool]] = set()
    for item in items:
        for actor in _items(item.get("actors")):
            name = _text(actor.get("normalized_unit")) or _text(actor.get("text"))
            relation = _text(actor.get("relation_hint"))
            identity_only = bool(actor.get("identity_only"))
            marker = (name, relation, identity_only)
            if not name or marker in seen:
                continue
            seen.add(marker)
            result.append({
                "unit": name,
                "relation_hint": relation or None,
                "identity_only": identity_only,
            })
    return result


def _merged_config(config: dict[str, Any] | None) -> dict[str, Any]:
    value = dict(DEFAULT_POLICY)
    if isinstance(config, dict):
        value.update({key: item for key, item in config.items() if item is not None})
    return value


def classify_complexity(
    *,
    text: str = "",
    work_items: list[dict[str, Any]] | None = None,
    action_claims: list[dict[str, Any]] | None = None,
    evidence_refs: int | None = None,
    scene_hints: dict[str, Any] | None = None,
    config: dict[str, Any] | None = None,
) -> dict[str, Any]:
    """Return a deterministic simple/mixed/complex lane decision."""
    policy = _merged_config(config)
    items = _items(work_items)
    claims = _items(action_claims)
    hints = scene_hints if isinstance(scene_hints, dict) else {}
    wi_count = len(items)
    claim_count = len(claims)
    ref_count = int(evidence_refs or sum(len(_items(row.get("evidence_refs"))) for row in items))
    chars = len(_text(text))
    processing_mode = _text(hints.get("processing_mode"))
    mixed_signal = bool(hints.get("mixed_multi_item_candidate"))
    signals: list[str] = []
    if mixed_signal:
        signals.append("mixed_processing_mode_input")
    if wi_count >= int(policy["complex_trigger_work_items"]):
        signals.append("work_item_count")
    elif wi_count > int(policy["mixed_max_work_items"]):
        signals.append("mixed_size")
    if claim_count >= int(policy["complex_trigger_action_claims"]):
        signals.append("action_claim_count")
    if chars >= int(policy["complex_trigger_chars"]):
        signals.append("text_size")
    if ref_count >= int(policy["complex_trigger_evidence_refs"]):
        signals.append("evidence_ref_count")

    if not policy.get("enabled", True):
        lane = "simple"
        reason = "disabled"
    elif any(signal in signals for signal in (
        "work_item_count", "mixed_size", "action_claim_count",
        "text_size", "evidence_ref_count"
    )):
        lane = "complex"
        reason = ";".join(signals)
    elif mixed_signal or wi_count > int(policy["simple_max_work_items"]):
        lane = "mixed"
        reason = ";".join(signals) or "multiple_work_items"
    else:
        lane = "simple"
        reason = ";".join(signals) or "bounded_single_chain"

    return {
        "schema_version": "complexity-routing/1.0",
        "lane": lane,
        "reason": reason,
        "signals": signals,
        "work_item_count": wi_count,
        "action_claim_count": claim_count,
        "evidence_ref_count": ref_count,
        "text_chars": chars,
        "processing_mode": processing_mode,
        "policy": {
            "batch_size": int(policy["adjudication_batch_size"]),
            "max_auto_items": int(policy["responsibility_group_max_auto_items"]),
            "overflow_policy": _text(policy["overflow_policy"]),
        },
    }


def build_responsibility_groups(
    work_items: list[dict[str, Any]] | None,
    *,
    lane: str = "simple",
    config: dict[str, Any] | None = None,
) -> list[dict[str, Any]]:
    """Group WorkItems sharing an exact actor scope and source evidence anchor.

    A group is intentionally a context object.  It never replaces a WorkItem,
    even when members have different deliverables, deadlines, or objects.
    """
    policy = _merged_config(config)
    items = _items(work_items)
    buckets: dict[tuple[str, str], list[dict[str, Any]]] = defaultdict(list)
    order: list[tuple[str, str]] = []
    for item in items:
        key = (_actor_signature(item), _evidence_anchor(item))
        if key not in buckets:
            order.append(key)
        buckets[key].append(item)

    groups: list[dict[str, Any]] = []
    max_auto = max(1, int(policy["responsibility_group_max_auto_items"]))
    for index, key in enumerate(order, start=1):
        members = buckets[key]
        member_ids = [
            _text(item.get("work_item_id"))
            for item in members
            if _text(item.get("work_item_id"))
        ]
        boundary_types = sorted({
            boundary
            for item in members
            for boundary in _boundary_types(item)
        })
        actions = _unique_text([
            (action or {}).get("text")
            for item in members
            for action in _items(item.get("actions"))
        ])
        objects = _unique_text([
            (obj or {}).get("text")
            for item in members
            for obj in _items(item.get("objects"))
        ])
        deliverables = _unique_text([
            (deliverable or {}).get("text")
            for item in members
            for deliverable in _items(item.get("deliverables"))
        ])
        group_id = f"rg-{index:03d}"
        status = (
            "overflow_review"
            if lane == "complex" and index > max_auto
            else "auto_batch"
        )
        for item in members:
            item["responsibility_group_id"] = group_id
            item["responsibility_group_status"] = status
        groups.append({
            "responsibility_group_id": group_id,
            "status": status,
            "aggregation_mode": "context_only",
            "actor_scope_key": key[0],
            "evidence_anchor": key[1],
            "work_item_ids": member_ids,
            "work_item_count": len(member_ids),
            "boundary_types": boundary_types,
            "actions": actions,
            "objects": objects,
            "deliverables": deliverables,
            "actors": _compact_actors(members),
            "evidence_refs": _compact_refs(members),
            "decision_boundary": (
                "组内仍按每个WorkItem独立裁决；责任组只共享主体、证据和边界上下文。"
            ),
        })
    return groups


def apply_complexity_route(
    packet: dict[str, Any],
    *,
    text: str = "",
    scene_hints: dict[str, Any] | None = None,
    config: dict[str, Any] | None = None,
) -> dict[str, Any]:
    """Annotate packet with lane and groups while preserving every WorkItem."""
    policy = _merged_config(config)
    complexity = classify_complexity(
        text=text,
        work_items=_items(packet.get("work_items")),
        action_claims=_items(packet.get("action_claims")),
        scene_hints=scene_hints,
        config=policy,
    )
    groups = build_responsibility_groups(
        _items(packet.get("work_items")),
        lane=str(complexity.get("lane") or "simple"),
        config=policy,
    )
    overflow_ids = [
        work_item_id
        for group in groups
        if group.get("status") == "overflow_review"
        for work_item_id in group.get("work_item_ids") or []
    ]
    complexity["group_count"] = len(groups)
    complexity["overflow_work_item_ids"] = overflow_ids
    complexity["preservation"] = "all_work_items_preserved"
    packet["complexity_routing"] = complexity
    packet["responsibility_groups"] = groups
    return complexity


def project_grouped_work_items_for_prompt(
    work_items: list[dict[str, Any]],
    groups: list[dict[str, Any]] | None,
) -> list[dict[str, Any]]:
    """Remove group-shared actor/evidence copies from adjudication input only."""
    group_by_item = {
        str(item_id): group
        for group in groups or []
        if isinstance(group, dict)
        for item_id in group.get("work_item_ids") or []
    }
    projected: list[dict[str, Any]] = []
    for item in work_items:
        row = deepcopy(item)
        item_id = _text(row.get("work_item_id"))
        group = group_by_item.get(item_id) or {}
        if int(group.get("work_item_count") or 0) > 1:
            row.pop("actors", None)
            group_quotes = {
                _text(ref.get("quote"))
                for ref in _items(group.get("evidence_refs"))
                if _text(ref.get("quote"))
            }
            item_refs = _items(row.get("evidence_refs"))
            item_quotes = {
                _text(ref.get("quote"))
                for ref in item_refs
                if _text(ref.get("quote"))
            }
            if item_quotes and item_quotes.issubset(group_quotes):
                row.pop("evidence_refs", None)
            if _text(row.get("obligation_text")) in group_quotes:
                row.pop("obligation_text", None)
            row["shared_context_ref"] = _text(
                group.get("responsibility_group_id")
            )
        projected.append(row)
    return projected


def batch_work_items_by_groups(
    work_items: list[dict[str, Any]],
    groups: list[dict[str, Any]] | None,
    batch_size: int,
) -> list[list[dict[str, Any]]]:
    """Create batches without splitting a responsibility group when possible."""
    by_id = {
        _text(item.get("work_item_id")): item
        for item in work_items
        if _text(item.get("work_item_id"))
    }
    if batch_size <= 0:
        return [list(work_items)]
    plans: list[list[dict[str, Any]]] = []
    current: list[dict[str, Any]] = []
    covered: set[str] = set()
    for group in groups or []:
        members = [
            by_id[item_id]
            for item_id in group.get("work_item_ids") or []
            if item_id in by_id
        ]
        if not members:
            continue
        if current and len(current) + len(members) > batch_size:
            plans.append(current)
            current = []
        if len(members) > batch_size:
            if current:
                plans.append(current)
                current = []
            for start in range(0, len(members), batch_size):
                plans.append(members[start:start + batch_size])
        else:
            current.extend(members)
        covered.update(_text(item.get("work_item_id")) for item in members)
    if current:
        plans.append(current)
    remainder = [item for item in work_items if _text(item.get("work_item_id")) not in covered]
    for start in range(0, len(remainder), batch_size):
        plans.append(remainder[start:start + batch_size])
    return plans or [list(work_items)]
