#!/usr/bin/env python3
"""ActionClaim 到 WorkItem 的确定性编译器。

本模块只实现 schema 级结构变换。业务词、部门映射、场景规则和角色阈值均由
runtime/data 提供，不在这里维护。
"""

from __future__ import annotations

from collections import OrderedDict, defaultdict
from copy import deepcopy
import hashlib
import re
from typing import Any


def _text(value: Any) -> str:
    return str(value or "").strip()


def _semantic_text(value: Any) -> str:
    """Decode a compact semantic component without serializing its object shape."""
    if isinstance(value, dict):
        return _text(value.get("text")) or _text(value.get("concept_id"))
    return _text(value)


def _unique(values: list[Any]) -> list[Any]:
    result: list[Any] = []
    seen: set[str] = set()
    for value in values:
        marker = repr(value)
        if marker in seen:
            continue
        seen.add(marker)
        result.append(value)
    return result


def _unique_dicts(values: list[Any]) -> list[dict[str, Any]]:
    return [
        value for value in _unique([
            deepcopy(value) for value in values if isinstance(value, dict)
        ])
        if isinstance(value, dict)
    ]


def _boundary_signature(claim: dict[str, Any]) -> tuple[str, str, str]:
    """Return the independently hand-offable result boundary of a claim.

    Actions and business objects are facts inside a handling request; they are
    not, by themselves, proof that the request can be assigned and accepted
    independently.  Only an explicit deliverable, hand-off/deadline, or stated
    result separates responsibility matters here.
    """
    deliverable = claim.get("deliverable") or {}
    deliverable_signature = "|".join(
        part for part in (
            _text(deliverable.get("text")),
            _text(deliverable.get("artifact_type")),
        ) if part
    )
    deadline_signature = "||".join(
        "|".join(
            part for part in (
                _text(row.get("text")),
                _text(row.get("subject")),
                _text(row.get("handoff")),
            ) if part
        )
        for row in claim.get("deadline") or []
        if isinstance(row, dict)
    )
    purpose = claim.get("purpose")
    if isinstance(purpose, list):
        purpose_signature = "|".join(
            _semantic_text(value) for value in purpose if _semantic_text(value)
        )
    else:
        purpose_signature = _semantic_text(purpose)
    return deliverable_signature, deadline_signature, purpose_signature


def _request_anchor(claim: dict[str, Any]) -> str:
    """Locate the source-level handling request that contains this claim."""
    anchor = _claim_evidence_anchor(claim)
    if anchor:
        clause_index = _claim_source_clause_index(claim)
        return f"source_clause:{anchor}:{clause_index}"
    claim_id = _text(claim.get("action_claim_id"))
    return f"claim:{claim_id}" if claim_id else "claim:unknown"


def _expected_results(item: dict[str, Any]) -> list[dict[str, Any]]:
    """Project explicit outputs and outcomes without inventing business text."""
    results: list[dict[str, Any]] = []
    for deliverable in item.get("deliverables") or []:
        if not isinstance(deliverable, dict) or not _text(deliverable.get("text")):
            continue
        results.append({
            "text": _text(deliverable.get("text")),
            "result_type": "deliverable",
            **(
                {"artifact_type": _text(deliverable.get("artifact_type"))}
                if _text(deliverable.get("artifact_type")) else {}
            ),
        })
    purposes = item.get("purpose")
    if not isinstance(purposes, list):
        purposes = [purposes] if _semantic_text(purposes) else []
    for purpose in purposes:
        text = _semantic_text(purpose)
        if text:
            results.append({"text": text, "result_type": "stated_outcome"})
    for change in item.get("requested_change") or []:
        if not isinstance(change, dict):
            continue
        text = _text(change.get("text"))
        if text:
            results.append({
                "text": text,
                "result_type": "requested_change",
                **({"target": _text(change.get("target"))} if _text(change.get("target")) else {}),
            })
    return _unique_dicts(results)


def build_responsibility_matters(
    work_items: list[dict[str, Any]],
) -> list[dict[str, Any]]:
    """Build the runtime handling-request view consumed by recall/adjudication.

    A ResponsibilityMatter is an intermediate runtime object, not a new source
    fact and not a role answer.  It makes the request/result boundary explicit
    while retaining every ActionClaim and source reference.
    """
    matters: list[dict[str, Any]] = []
    for index, item in enumerate(work_items, start=1):
        if not isinstance(item, dict):
            continue
        matter_id = f"rm-{index:03d}"
        item["responsibility_matter_id"] = matter_id
        boundary_basis: list[str] = []
        if item.get("deliverables"):
            boundary_basis.append("explicit_deliverable")
        if item.get("deadline"):
            boundary_basis.append("independent_deadline_or_handoff")
        if item.get("actor_scope_id") or item.get("actors"):
            boundary_basis.append("responsibility_actor_scope")
        if not boundary_basis:
            boundary_basis.append("current_handling_request")
        matters.append({
            "responsibility_matter_id": matter_id,
            "source_matter_ref": _text(item.get("source_matter_ref")) or None,
            "work_item_id": _text(item.get("work_item_id")),
            "handling_request": _text(item.get("obligation_text")),
            "intent": deepcopy(item.get("intent") or []),
            "core_objects": deepcopy(item.get("objects") or []),
            "expected_results": _expected_results(item),
            "actions": deepcopy(item.get("actions") or []),
            "actors": deepcopy(item.get("actors") or []),
            "action_claim_ids": list(item.get("action_claim_ids") or []),
            "evidence_refs": deepcopy(item.get("evidence_refs") or []),
            "independent_boundary_basis": boundary_basis,
            "decision_boundary": "责任事项只组织当前请求事实，不产生主办或协办结论",
        })
    return matters


def _claim_evidence_anchor(claim: dict[str, Any]) -> str:
    """Return a stable anchor for claims decoded from the same source span.

    The model may emit several ActionClaims for the same numbered responsibility
    section.  Their object text is intentionally different, but the evidence
    span and actor scope are the same.  Using the object as the grouping key
    would turn one responsibility chain into one WorkItem per verb.  The full
    quote remains part of the signature so two claims that merely share a broad
    locator (but have different local evidence) are not silently merged.
    """
    rows = []
    for ref in claim.get("evidence_refs") or []:
        if not isinstance(ref, dict):
            continue
        rows.append((
            _text(ref.get("source_ref")),
            _text(ref.get("locator")),
            _text(ref.get("quote")),
        ))
    rows = sorted(row for row in rows if any(row))
    if not rows:
        return ""
    payload = repr(rows).encode("utf-8")
    return hashlib.sha1(payload).hexdigest()[:16]


def _claim_source_clause_index(claim: dict[str, Any]) -> int | None:
    """Return the source-clause index for a claim when the quote is usable.

    A single evidence span can contain several numbered obligations separated
    by a semicolon or full stop.  Keeping the clause index lets the compiler
    preserve those source boundaries without treating every comma-separated
    action as a new WorkItem.
    """
    refs = [
        ref for ref in claim.get("evidence_refs") or []
        if isinstance(ref, dict) and _text(ref.get("quote"))
    ]
    if not refs:
        return None
    quote = _text(refs[0].get("quote"))
    parts = re.split(r"[；;。！？!?]+", quote)
    if len(parts) <= 1:
        return None
    predicate_text = _text((claim.get("predicate") or {}).get("text"))
    object_text = _text((claim.get("object") or {}).get("text"))
    # Object words often occur in a document heading or a background sentence
    # before the current obligation (for example a plan title).  Prefer the
    # predicate when locating the active source clause; use the object only as
    # a fallback.  This keeps one current responsibility sentence together
    # without letting an earlier title move it to another clause.
    for anchor in (predicate_text, object_text):
        if not anchor:
            continue
        for index, part in enumerate(parts):
            if anchor in part:
                return index
    return None


def _claim_has_coordinating_link(
    claim: dict[str, Any],
    siblings: list[dict[str, Any]],
) -> bool:
    """Whether this claim is explicitly joined to a sibling in the source."""
    refs = [
        ref for ref in claim.get("evidence_refs") or []
        if isinstance(ref, dict) and _text(ref.get("quote"))
    ]
    if not refs:
        return False
    quote = _text(refs[0].get("quote"))
    anchor = _text((claim.get("object") or {}).get("text")) or _text(
        (claim.get("predicate") or {}).get("text")
    )
    if not anchor:
        return False
    start = quote.find(anchor)
    if start < 0:
        return False
    for sibling in siblings:
        if sibling is claim:
            continue
        other = _text((sibling.get("object") or {}).get("text")) or _text(
            (sibling.get("predicate") or {}).get("text")
        )
        if not other:
            continue
        other_start = quote.find(other)
        if other_start < 0 or other_start == start:
            continue
        left, right = sorted((start, other_start))
        middle = quote[left + min(len(anchor), len(other)):right]
        if re.search(r"并|以及|和|及|共同|同时", middle):
            return True
    return False


def _purpose_restates_sibling_claim(
    purpose: Any,
    siblings: list[dict[str, Any]],
) -> bool:
    """Reject an action-object restatement as a shared business result.

    Extraction models sometimes copy the next predicate-object phrase into
    ``purpose`` (for example ``推动X升级改造``).  That phrase remains an atomic
    action fact; it is not a result shared by the surrounding claims and must
    not suppress the under-split audit.
    """
    purpose_text = re.sub(r"[\s，,。；;、（）()]", "", _semantic_text(purpose))
    if not purpose_text:
        return False
    for sibling in siblings:
        action = re.sub(
            r"[\s，,。；;、（）()]", "",
            _text((sibling.get("predicate") or {}).get("text")),
        )
        obj = re.sub(
            r"[\s，,。；;、（）()]", "",
            _text((sibling.get("object") or {}).get("text")),
        )
        if len(obj) < 2 or obj not in purpose_text:
            continue
        action_markers = {
            marker for marker in (action[:2], action[-2:]) if len(marker) == 2
        }
        if (
            not action
            or action in purpose_text
            or any(marker in purpose_text for marker in action_markers)
        ):
            return True
        requested_change = re.sub(
            r"[\s，,。；;、（）()]", "",
            _text((sibling.get("requested_change") or {}).get("text")),
        )
        if requested_change and requested_change in purpose_text:
            return True
    return False


def _actor_scope_signature(scope: dict[str, Any]) -> tuple[Any, ...] | None:
    """Return a strict equivalence signature for duplicate model scopes.

    The model may emit two scope IDs for consecutive predicates governed by the
    same subject clause.  They are equivalent only when the complete actor-role
    set and source anchors are identical.  This does not infer missing actors or
    cross paragraph boundaries.
    """
    actors = tuple(sorted(
        (
            _text(actor.get("normalized_unit")) or _text(actor.get("text")),
            _text(actor.get("relation_hint")),
            bool(actor.get("identity_only")),
        )
        for actor in scope.get("actors") or []
        if isinstance(actor, dict)
        and (_text(actor.get("normalized_unit")) or _text(actor.get("text")))
    ))
    anchors = tuple(sorted(
        (
            _text(ref.get("source_ref")),
            _text(ref.get("locator")),
        )
        for ref in scope.get("evidence_refs") or []
        if isinstance(ref, dict)
        and (_text(ref.get("source_ref")) or _text(ref.get("locator")))
    ))
    if not actors or not anchors:
        return None
    return actors, anchors


def _aggregate_constraints(claims: list[dict[str, Any]]) -> dict[str, list[Any]]:
    result: dict[str, list[Any]] = {
        "procedure": [],
        "joint_requirements": [],
        "funding_investment": [],
        "other": [],
    }
    for claim in claims:
        constraints = claim.get("constraints") or {}
        for key in result:
            value = constraints.get(key)
            if isinstance(value, list):
                result[key].extend(value)
            elif value not in (None, ""):
                result[key].append(value)
    return {key: _unique(values) for key, values in result.items()}


def _aggregate_status(claims: list[dict[str, Any]], field: str) -> str:
    values = _unique([
        _semantic_text(claim.get(field))
        for claim in claims
        if _semantic_text(claim.get(field))
    ])
    return values[0] if len(values) == 1 else "unknown"


def compile_action_claims(
    action_claims: list[dict[str, Any]],
    actor_scopes: list[dict[str, Any]],
    *,
    case_id: str,
) -> dict[str, Any]:
    """按主体作用域与显式交付边界，把 ActionClaim 编译为 WorkItem。"""
    scope_by_id = {
        _text(scope.get("actor_scope_id")): scope
        for scope in actor_scopes
        if isinstance(scope, dict) and _text(scope.get("actor_scope_id"))
    }
    canonical_scope_by_id: dict[str, str] = {}
    scope_ids_by_canonical: dict[str, list[str]] = defaultdict(list)
    canonical_by_signature: dict[tuple[Any, ...], str] = {}
    for scope in actor_scopes:
        if not isinstance(scope, dict):
            continue
        scope_id = _text(scope.get("actor_scope_id"))
        if not scope_id:
            continue
        signature = _actor_scope_signature(scope)
        canonical = (
            canonical_by_signature.setdefault(signature, scope_id)
            if signature is not None else scope_id
        )
        canonical_scope_by_id[scope_id] = canonical
        scope_ids_by_canonical[canonical].append(scope_id)
    # ``matter_ref`` is the model's bounded semantic grouping decision inside
    # the same extraction call.  It says which atomic facts form one
    # independently hand-offable responsibility matter; it is not a role
    # answer.  The actor scope remains part of the key, so a bad model output
    # can never merge facts governed by different subjects.
    scope_groups: OrderedDict[tuple[str, str], list[dict[str, Any]]] = OrderedDict()
    diagnostics: list[dict[str, Any]] = []

    for index, raw_claim in enumerate(action_claims, start=1):
        if not isinstance(raw_claim, dict):
            continue
        claim = deepcopy(raw_claim)
        claim_id = _text(claim.get("action_claim_id")) or f"ac-{index:03d}"
        claim["action_claim_id"] = claim_id
        if not _text((claim.get("predicate") or {}).get("text")):
            diagnostics.append({
                "action_claim_id": claim_id,
                "code": "missing_predicate",
                "detail": "行动声明缺少原文动作，不能视为完整原子责任事实",
            })
        actor_scope_id = _text(claim.get("actor_scope_id"))
        if actor_scope_id and actor_scope_id not in scope_by_id:
            diagnostics.append({
                "action_claim_id": claim_id,
                "code": "unknown_actor_scope",
                "detail": f"行动声明引用了不存在的主体作用域 {actor_scope_id}",
            })
            claim["actor_scope_id"] = ""
        elif not actor_scope_id:
            diagnostics.append({
                "action_claim_id": claim_id,
                "code": "missing_actor_scope",
                "detail": "行动声明没有绑定主体作用域，按单声明责任链隔离",
            })
        scope_key = (
            canonical_scope_by_id.get(actor_scope_id, actor_scope_id)
            if actor_scope_id else f"anonymous:{claim_id}"
        )
        matter_ref = _text(claim.get("matter_ref"))
        if not matter_ref:
            diagnostics.append({
                "action_claim_id": claim_id,
                "code": "missing_responsibility_matter_ref",
                "detail": "行动声明未标注责任事项引用，按旧版来源请求边界编译",
            })
        scope_groups.setdefault((scope_key, matter_ref), []).append(claim)

    claims_by_scope: OrderedDict[str, list[dict[str, Any]]] = OrderedDict()
    for (scope_key, _matter_ref), claims in scope_groups.items():
        claims_by_scope.setdefault(scope_key, []).extend(claims)
    for scope_key, claims in claims_by_scope.items():
        matter_refs = [_text(claim.get("matter_ref")) for claim in claims]
        evidence_anchors = {_claim_evidence_anchor(claim) for claim in claims}
        if (
            len(claims) >= 3
            and all(matter_refs)
            and len(set(matter_refs)) == len(claims)
            and len(evidence_anchors - {""}) == 1
            and not any(
                claim.get("deliverable")
                or claim.get("deadline")
                or _semantic_text(claim.get("purpose"))
                for claim in claims
            )
        ):
            diagnostics.append({
                "actor_scope_id": scope_key,
                "action_claim_ids": [claim.get("action_claim_id") for claim in claims],
                "code": "possible_responsibility_matter_over_split",
                "detail": (
                    "同一主体和证据块中的多条声明被一对一分成责任事项，"
                    "但没有独立交付物、时限或结果，需局部复核是否为连续责任链"
                ),
            })

    for (scope_key, matter_ref), claims in scope_groups.items():
        if not matter_ref or len(claims) < 2:
            continue
        object_types = {
            _text((claim.get("object") or {}).get("type"))
            for claim in claims
            if _text((claim.get("object") or {}).get("type"))
            not in {"", "其他", "未知", "unknown", "other"}
        }
        has_independent_shared_result = any(
            claim.get("deliverable")
            or claim.get("deadline")
            or (
                _semantic_text(claim.get("purpose"))
                and not _purpose_restates_sibling_claim(
                    claim.get("purpose"), claims
                )
            )
            for claim in claims
        )
        if (
            len(object_types) >= 2
            and not has_independent_shared_result
            and not any(
                _claim_has_coordinating_link(claim, claims) for claim in claims
            )
        ):
            diagnostics.append({
                "actor_scope_id": scope_key,
                "matter_ref": matter_ref,
                "action_claim_ids": [claim.get("action_claim_id") for claim in claims],
                "code": "possible_responsibility_matter_under_split",
                "detail": (
                    "同一责任事项包含多个不同实质对象类型，且没有共同结果或连接关系，"
                    "需局部复核是否可独立分办和验收"
                ),
            })

    groups: OrderedDict[
        tuple[str, str, str, str, str], list[dict[str, Any]]
    ] = OrderedDict()
    common_purpose_inheritances = 0
    final_delivery_chain_groups = 0
    for (scope_key, matter_ref), scope_claims in scope_groups.items():
        # 公文常把共同结果只写在最后一个动作之后（“……改建停车场，
        # 为场馆同步开放提供条件”）。同一主体作用域、同一证据锚点内，
        # 只有一个明确目的且其他声明没有独立交付物/时限时，该目的约束
        # 整条责任链。它是结构修复，不是业务单位推断。
        explicit_purposes = [
            (_semantic_text(claim.get("purpose")), position)
            for position, claim in enumerate(scope_claims)
            if _semantic_text(claim.get("purpose"))
        ]
        # 目的通常落在连续责任链的最后一个交付动作之后。前置的
        # “做到相辅相成”等结果描述只约束前面的动作，不能把后续
        # 另一个业务对象（例如第六立面）错误并入同一 WorkItem。
        final_purpose = (
            explicit_purposes[0][0]
            if len(explicit_purposes) == 1
            and explicit_purposes[0][1] == len(scope_claims) - 1
            else ""
        )
        if final_purpose:
            for claim in scope_claims:
                if (
                    not _semantic_text(claim.get("purpose"))
                    and not claim.get("deliverable")
                    and not claim.get("deadline")
                ):
                    claim["purpose"] = final_purpose
                    common_purpose_inheritances += 1
                    diagnostics.append({
                        "action_claim_id": claim.get("action_claim_id"),
                        "code": "common_purpose_inherited",
                        "detail": "同一主体作用域最后一个动作的明确目的约束前置动作链",
                    })
        final_delivery_chain = bool(
            final_purpose
            and scope_claims
            and scope_claims[-1].get("deliverable")
            and all(
                not claim.get("deliverable") and not claim.get("deadline")
                for claim in scope_claims[:-1]
            )
        )
        if final_delivery_chain:
            final_delivery_chain_groups += 1
        explicit_boundaries = _unique([
            boundary for boundary in map(_boundary_signature, scope_claims)
            if boundary[:2] != ("", "")
        ])
        for claim in scope_claims:
            boundary = _boundary_signature(claim)
            if final_delivery_chain:
                # 最后一个动作的交付物是整条连续链的终点，不制造
                # 一个“前置动作 WorkItem”和一个“交付物 WorkItem”。
                boundary = ("", "", final_purpose)
            elif boundary[:2] == ("", "") and len(explicit_boundaries) == 1:
                boundary = explicit_boundaries[0]
            elif boundary[:2] == ("", ""):
                # No independent result boundary: keep all actions/objects in
                # the same source-level handling request.  A requested change
                # is an attribute of that request, not automatic proof of a
                # separate hand-off.  Semicolon/full-stop clauses still remain
                # separate unless the model supplied one shared result.
                stated_result = _semantic_text(claim.get("purpose"))
                boundary = (
                    "", "", stated_result or _request_anchor(claim)
                )
            groups.setdefault((scope_key, matter_ref, *boundary), []).append(claim)

    work_items: list[dict[str, Any]] = []
    chains: list[dict[str, Any]] = []
    for index, (key, claims) in enumerate(groups.items(), start=1):
        actor_scope_id = key[0] if not key[0].startswith("anonymous:") else ""
        source_matter_ref = key[1]
        actor_scope = scope_by_id.get(actor_scope_id) or {}
        actor_scope_ids = list(
            scope_ids_by_canonical.get(actor_scope_id) or ([actor_scope_id] if actor_scope_id else [])
        )
        claim_refs = [
            ref
            for claim in claims
            for ref in claim.get("evidence_refs") or []
        ]
        evidence_refs = _unique_dicts([
            *(actor_scope.get("evidence_refs") or []),
            *claim_refs,
        ])
        chain_id = f"rc-{index:03d}"
        work_item_id = f"wi-{index:03d}"
        predicates = [
            claim.get("predicate") for claim in claims
            if isinstance(claim.get("predicate"), dict)
            and _text((claim.get("predicate") or {}).get("text"))
        ]
        objects = [
            claim.get("object") for claim in claims
            if isinstance(claim.get("object"), dict)
            and _text((claim.get("object") or {}).get("text"))
        ]
        deliverables = [
            claim.get("deliverable") for claim in claims
            if isinstance(claim.get("deliverable"), dict)
            and _text((claim.get("deliverable") or {}).get("text"))
        ]
        intents = [
            claim.get("intent") for claim in claims
            if isinstance(claim.get("intent"), dict)
            and _text((claim.get("intent") or {}).get("text"))
        ]
        scopes = [
            scope for claim in claims for scope in claim.get("scopes") or []
            if isinstance(scope, dict) and _text(scope.get("text"))
        ]
        requested_changes = [
            claim.get("requested_change") for claim in claims
            if isinstance(claim.get("requested_change"), dict)
            and _text((claim.get("requested_change") or {}).get("text"))
        ]
        purposes = _unique([
            _semantic_text(claim.get("purpose")) for claim in claims
            if _semantic_text(claim.get("purpose"))
        ])
        deadlines = _unique_dicts([
            deadline for claim in claims for deadline in claim.get("deadline") or []
        ])
        item = {
            "work_item_id": work_item_id,
            "source_matter_ref": source_matter_ref or None,
            "responsibility_chain_id": chain_id,
            "action_claim_ids": [claim["action_claim_id"] for claim in claims],
            "actor_scope_id": actor_scope_id or None,
            "actor_scope_ids": actor_scope_ids,
            "obligation_text": "\n".join(
                _text(ref.get("quote")) for ref in evidence_refs
                if _text(ref.get("quote"))
            ),
            "intent": _unique_dicts(intents),
            "actions": _unique_dicts(predicates),
            "objects": _unique_dicts(objects),
            "scopes": _unique_dicts(scopes),
            "requested_change": _unique_dicts(requested_changes),
            "purpose": purposes[0] if len(purposes) == 1 else purposes,
            "deliverables": _unique_dicts(deliverables),
            "modality": _aggregate_status(claims, "modality"),
            "process_stage": _unique([
                stage for claim in claims for stage in claim.get("process_stage") or []
            ]),
            "actors": _unique_dicts(list(actor_scope.get("actors") or [])),
            "jurisdiction": _unique([
                value for claim in claims for value in claim.get("jurisdiction") or []
            ]),
            "constraints": _aggregate_constraints(claims),
            "deadline": deadlines,
            "applicability_status": _aggregate_status(
                claims, "applicability_status"
            ),
            "unmapped_terms": _unique([
                value for claim in claims for value in claim.get("unmapped_terms") or []
            ]),
            "evidence_refs": evidence_refs,
        }
        work_items.append(item)
        chains.append({
            "responsibility_chain_id": chain_id,
            "work_item_id": work_item_id,
            "action_claim_ids": item["action_claim_ids"],
            "actor_scope_id": item["actor_scope_id"],
            "actor_scope_ids": item["actor_scope_ids"],
            "source_matter_ref": source_matter_ref or None,
            "boundary_signature": {
                "deliverable": key[2],
                "deadline_or_handoff": key[3],
                "purpose_or_source_request": key[4],
            },
        })

    matters = build_responsibility_matters(work_items)
    return {
        "case_id": case_id,
        "work_items": work_items,
        "responsibility_matters": matters,
        "responsibility_chains": chains,
        "atomicity_diagnostics": diagnostics,
        "compilation_receipt": {
            "compiler": "action-claim-to-responsibility-matter/2.0",
            "action_claim_count": len(action_claims),
            "actor_scope_count": len(actor_scopes),
            "equivalent_actor_scope_collapses": sum(
                max(0, len(scope_ids) - 1)
                for scope_ids in scope_ids_by_canonical.values()
            ),
            "responsibility_chain_count": len(chains),
            "work_item_count": len(work_items),
            "responsibility_matter_count": len(matters),
            "common_purpose_inheritances": common_purpose_inheritances,
            "final_delivery_chain_groups": final_delivery_chain_groups,
            "llm_calls": 0,
        },
    }


def project_work_items_to_action_claims(
    work_items: list[dict[str, Any]],
    *,
    existing_claim_ids: set[str] | None = None,
) -> tuple[list[dict[str, Any]], list[dict[str, Any]]]:
    """把确定性来源或旧契约 WorkItem 有界投影为 ActionClaim。

    动作与对象按位置配对，声明数为两者长度较大值，永不做笛卡尔积。
    """
    used_ids = set(existing_claim_ids or set())
    claims: list[dict[str, Any]] = []
    scopes: list[dict[str, Any]] = []
    for item_index, item in enumerate(work_items, start=1):
        if not isinstance(item, dict) or item.get("action_claim_ids"):
            continue
        work_item_id = _text(item.get("work_item_id")) or f"wi-{item_index:03d}"
        scope_id = f"as-projected-{work_item_id}"
        scopes.append({
            "actor_scope_id": scope_id,
            "evidence_refs": deepcopy(item.get("evidence_refs") or []),
            "actors": deepcopy(item.get("actors") or []),
            "projection_origin": "work_item",
        })
        actions = list(item.get("actions") or [])
        objects = list(item.get("objects") or [])
        count = max(len(actions), len(objects), 1)
        item_claim_ids: list[str] = []
        for pair_index in range(count):
            claim_id = f"ac-projected-{work_item_id}-{pair_index + 1:02d}"
            suffix = 1
            while claim_id in used_ids:
                suffix += 1
                claim_id = (
                    f"ac-projected-{work_item_id}-{pair_index + 1:02d}-{suffix}"
                )
            used_ids.add(claim_id)
            item_claim_ids.append(claim_id)
            action = actions[pair_index] if pair_index < len(actions) else (
                actions[0] if len(actions) == 1 else {}
            )
            obj = objects[pair_index] if pair_index < len(objects) else (
                objects[0] if len(objects) == 1 else {}
            )
            deliverables = list(item.get("deliverables") or [])
            changes = list(item.get("requested_change") or [])
            intents = list(item.get("intent") or [])
            claims.append({
                "action_claim_id": claim_id,
                "matter_ref": (
                    _text(item.get("source_matter_ref"))
                    or _text(item.get("responsibility_matter_id"))
                    or work_item_id
                ),
                "source_work_item_id": work_item_id,
                "actor_scope_id": scope_id,
                "evidence_refs": deepcopy(item.get("evidence_refs") or []),
                "predicate": deepcopy(action) if isinstance(action, dict) else {},
                "object": deepcopy(obj) if isinstance(obj, dict) else {},
                "requested_change": deepcopy(changes[pair_index])
                if pair_index < len(changes) and isinstance(changes[pair_index], dict)
                else {},
                "deliverable": deepcopy(deliverables[pair_index])
                if pair_index < len(deliverables) and isinstance(deliverables[pair_index], dict)
                else {},
                "intent": deepcopy(intents[0])
                if intents and isinstance(intents[0], dict) else {},
                "scopes": deepcopy(item.get("scopes") or []),
                "purpose": deepcopy(item.get("purpose")),
                "modality": item.get("modality") or "unknown",
                "process_stage": deepcopy(item.get("process_stage") or []),
                "jurisdiction": deepcopy(item.get("jurisdiction") or []),
                "constraints": deepcopy(item.get("constraints") or {}),
                "deadline": deepcopy(item.get("deadline") or []),
                "applicability_status": (
                    item.get("applicability_status") or "unknown"
                ),
                "negated": False,
                "unmapped_terms": deepcopy(item.get("unmapped_terms") or []),
                "projection_origin": "work_item",
            })
        item["action_claim_ids"] = item_claim_ids
        item["actor_scope_id"] = scope_id
    return claims, scopes


def _legacy_work_item_anchor(item: dict[str, Any]) -> tuple[Any, ...] | None:
    """Return the exact source/actor anchor used for safe legacy-item merging.

    Direct WorkItem extraction predates the ActionClaim compiler.  It can emit
    several items for the same responsibility paragraph, so the compiler needs
    a structural key before projecting those items into claims.  The key is
    deliberately strict: locator, quote, source reference, actor role and
    normalized actor must all match.  No concept or unit inference happens here.
    """
    refs = tuple(sorted(
        (
            _text(ref.get("source_ref")),
            _text(ref.get("locator")),
            _text(ref.get("quote")),
        )
        for ref in item.get("evidence_refs") or []
        if isinstance(ref, dict)
        and any(_text(ref.get(key)) for key in ("source_ref", "locator", "quote"))
    ))
    actors = tuple(sorted(
        (
            _text(actor.get("normalized_unit")) or _text(actor.get("text")),
            _text(actor.get("relation_hint")),
            bool(actor.get("identity_only")),
        )
        for actor in item.get("actors") or []
        if isinstance(actor, dict)
        and (_text(actor.get("normalized_unit")) or _text(actor.get("text")))
    ))
    if not refs:
        return None
    return refs, actors


def _legacy_result_boundary(item: dict[str, Any]) -> tuple[str, str, str]:
    deliverable = "|".join(sorted(
        _text(value.get("text"))
        for value in item.get("deliverables") or []
        if isinstance(value, dict) and _text(value.get("text"))
    ))
    deadline = "|".join(sorted(
        ":".join(filter(None, (
            _text(value.get("text")), _text(value.get("subject")),
            _text(value.get("handoff")),
        )))
        for value in item.get("deadline") or []
        if isinstance(value, dict)
    ))
    purposes = item.get("purpose")
    if not isinstance(purposes, list):
        purposes = [purposes] if _semantic_text(purposes) else []
    purpose = "|".join(sorted(
        _semantic_text(value) for value in purposes if _semantic_text(value)
    ))
    return deliverable, deadline, purpose


def _merge_legacy_work_items(work_items: list[dict[str, Any]]) -> tuple[list[dict[str, Any]], int]:
    """Merge only structurally identical, boundaryless direct-extraction items.

    This is a compiler repair, not a routing rule.  Items with different source
    anchors, actors, deliverables, deadlines, requested changes, or purposes are
    left untouched.  Merged IDs are retained in ``merged_work_item_ids`` for the
    trace and downstream references are rebuilt by ``ensure_action_claim_ir``.
    """
    groups: OrderedDict[tuple[Any, ...], list[dict[str, Any]]] = OrderedDict()
    passthrough: list[dict[str, Any]] = []
    for item in work_items:
        if not isinstance(item, dict) or item.get("action_claim_ids"):
            passthrough.append(item)
            continue
        anchor = _legacy_work_item_anchor(item)
        if anchor is None:
            passthrough.append(item)
            continue
        groups.setdefault(anchor, []).append(item)

    merged: list[dict[str, Any]] = []
    merge_count = 0
    # Keep original document order by using the first item's position as the
    # group representative, then append non-mergeable groups in that order.
    indexed: list[tuple[int, dict[str, Any]]] = []
    positions = {id(item): index for index, item in enumerate(work_items)}
    for item in passthrough:
        indexed.append((positions.get(id(item), len(work_items)), item))
    for anchored_group in groups.values():
        explicit_purposes = {
            boundary[2] for boundary in map(_legacy_result_boundary, anchored_group)
            if boundary[2]
        }
        buckets: OrderedDict[tuple[str, str, str], list[dict[str, Any]]] = OrderedDict()
        for item in anchored_group:
            boundary = _legacy_result_boundary(item)
            if not boundary[2] and len(explicit_purposes) == 1:
                boundary = (boundary[0], boundary[1], next(iter(explicit_purposes)))
            buckets.setdefault(boundary, []).append(item)

        for group in buckets.values():
            if len(group) == 1:
                item = group[0]
                indexed.append((positions.get(id(item), len(work_items)), item))
                continue
            base = deepcopy(group[0])
            ids = [
                _text(item.get("work_item_id"))
                for item in group
                if _text(item.get("work_item_id"))
            ]
            base["merged_work_item_ids"] = ids
            base["work_item_merge_receipt"] = {
                "mode": "same_source_actor_and_handling_result",
                "merged_count": len(group),
            }
            for field in (
                "actions", "objects", "scopes", "intent", "requested_change",
                "deliverables", "process_stage", "jurisdiction", "deadline",
                "unmapped_terms", "evidence_refs", "actors",
            ):
                values = [value for item in group for value in item.get(field) or []]
                if field in {"intent"}:
                    base[field] = _unique_dicts(values)
                elif field in {"actions", "objects", "scopes", "requested_change", "deliverables", "deadline", "actors"}:
                    base[field] = _unique_dicts(values)
                else:
                    base[field] = _unique(values)
            purpose_values = _unique([
                _semantic_text(value)
                for item in group
                for value in (
                    item.get("purpose") if isinstance(item.get("purpose"), list)
                    else [item.get("purpose")]
                )
                if _semantic_text(value)
            ])
            base["purpose"] = (
                purpose_values[0] if len(purpose_values) == 1 else purpose_values
            )
            base["constraints"] = _aggregate_constraints(group)
            base["action_claim_ids"] = []
            base["responsibility_chain_id"] = ""
            # The source quote is authoritative; retaining the longest form gives
            # the downstream validator the fullest original context.
            base["obligation_text"] = max(
                (_text(item.get("obligation_text")) for item in group),
                key=len,
                default=_text(base.get("obligation_text")),
            )
            indexed.append((min(positions.get(id(item), len(work_items)) for item in group), base))
            merge_count += len(group) - 1
    indexed.sort(key=lambda row: row[0])
    merged = [item for _, item in indexed]
    return merged, merge_count


def ensure_action_claim_ir(packet: dict[str, Any]) -> dict[str, Any]:
    """确保所有运行路径都有 ActionClaim 视图。

    Legacy direct WorkItems receive the same structural merge contract as the
    ActionClaim compiler before projection.  Already compiled ActionClaim items
    are immutable and are not rewritten here.
    """
    existing_claims = [
        row for row in packet.get("action_claims") or [] if isinstance(row, dict)
    ]
    existing_scopes = [
        row for row in packet.get("actor_scopes") or [] if isinstance(row, dict)
    ]
    existing_ids = {
        _text(row.get("action_claim_id")) for row in existing_claims
        if _text(row.get("action_claim_id"))
    }
    normalized_items, merged_count = _merge_legacy_work_items(
        list(packet.get("work_items") or [])
    )
    packet["work_items"] = normalized_items
    projected_claims, projected_scopes = project_work_items_to_action_claims(
        normalized_items, existing_claim_ids=existing_ids
    )
    packet["action_claims"] = [*existing_claims, *projected_claims]

    scope_ids: set[str] = set()
    merged_scopes: list[dict[str, Any]] = []
    for scope in [*existing_scopes, *projected_scopes]:
        scope_id = _text(scope.get("actor_scope_id"))
        if not scope_id or scope_id in scope_ids:
            continue
        scope_ids.add(scope_id)
        merged_scopes.append(scope)
    packet["actor_scopes"] = merged_scopes

    diagnostics = [
        row for row in packet.get("atomicity_diagnostics") or []
        if isinstance(row, dict)
    ]
    diagnosed_work_items = {
        _text(row.get("work_item_id")) for row in diagnostics
        if _text(row.get("work_item_id"))
    }
    for item in packet.get("work_items") or []:
        if not isinstance(item, dict):
            continue
        work_item_id = _text(item.get("work_item_id"))
        if not work_item_id or work_item_id in diagnosed_work_items:
            continue
        action_count = len(item.get("actions") or [])
        object_count = len(item.get("objects") or [])
        if action_count == 0:
            diagnostics.append({
                "work_item_id": work_item_id,
                "code": "missing_predicate",
                "detail": "WorkItem 缺少可回溯的原文动作，需局部复核",
            })
        elif action_count > 1 and object_count > 1 and action_count != object_count:
            diagnostics.append({
                "work_item_id": work_item_id,
                "code": "ambiguous_action_object_pairing",
                "detail": (
                    f"WorkItem 含 {action_count} 个动作和 {object_count} 个对象，"
                    "位置投影不能证明一一对应"
                ),
            })
    packet["atomicity_diagnostics"] = diagnostics

    chains = [
        row for row in packet.get("responsibility_chains") or []
        if isinstance(row, dict)
    ]
    chained_work_items = {
        _text(row.get("work_item_id")) for row in chains
        if _text(row.get("work_item_id"))
    }
    for item in packet.get("work_items") or []:
        if not isinstance(item, dict):
            continue
        work_item_id = _text(item.get("work_item_id"))
        if not work_item_id or work_item_id in chained_work_items:
            continue
        chain_id = _text(item.get("responsibility_chain_id")) or (
            f"rc-projected-{work_item_id}"
        )
        item["responsibility_chain_id"] = chain_id
        chains.append({
            "responsibility_chain_id": chain_id,
            "work_item_id": work_item_id,
            "action_claim_ids": list(item.get("action_claim_ids") or []),
            "actor_scope_id": item.get("actor_scope_id"),
            "boundary_signature": {},
            "projection_origin": "work_item",
        })
        chained_work_items.add(work_item_id)
    packet["responsibility_chains"] = chains
    packet["responsibility_matters"] = build_responsibility_matters(
        list(packet.get("work_items") or [])
    )
    packet["action_claim_coverage"] = audit_action_claim_coverage(packet)
    packet["atomicity_diagnostics"].extend(
        packet["action_claim_coverage"]["violations"]
    )
    packet["action_claim_projection_receipt"] = {
        "action_claim_count": len(packet["action_claims"]),
        "actor_scope_count": len(packet["actor_scopes"]),
        "projected_claim_count": len(projected_claims),
        "legacy_work_item_merges": merged_count,
        "responsibility_matter_count": len(packet["responsibility_matters"]),
        "projection_policy": "bounded_positional_pairing_no_cartesian_product",
        "diagnostic_count": len(diagnostics),
    }
    return packet


def audit_action_claim_coverage(packet: dict[str, Any]) -> dict[str, Any]:
    """Prove that every current ActionClaim is assigned exactly once."""
    claim_ids = [
        _text(row.get("action_claim_id"))
        for row in packet.get("action_claims") or []
        if isinstance(row, dict) and _text(row.get("action_claim_id"))
    ]
    assignments: dict[str, list[str]] = {}
    for item in packet.get("work_items") or []:
        if not isinstance(item, dict):
            continue
        work_item_id = _text(item.get("work_item_id"))
        for claim_id in item.get("action_claim_ids") or []:
            value = _text(claim_id)
            if value:
                assignments.setdefault(value, []).append(work_item_id)
    known = set(claim_ids)
    missing = sorted(known - set(assignments))
    duplicated = {
        claim_id: work_item_ids
        for claim_id, work_item_ids in sorted(assignments.items())
        if len(work_item_ids) != 1
    }
    unknown = sorted(set(assignments) - known)
    duplicate_ids = sorted({
        claim_id for claim_id in claim_ids if claim_ids.count(claim_id) > 1
    })
    violations: list[dict[str, Any]] = []
    for claim_id in missing:
        violations.append({
            "action_claim_id": claim_id,
            "code": "action_claim_unassigned",
            "severity": "error",
            "detail": "当前行动声明未进入任何 WorkItem",
        })
    for claim_id, work_item_ids in duplicated.items():
        violations.append({
            "action_claim_id": claim_id,
            "work_item_ids": work_item_ids,
            "code": "action_claim_assigned_multiple_times",
            "severity": "error",
            "detail": "同一行动声明进入多个 WorkItem",
        })
    for claim_id in unknown:
        violations.append({
            "action_claim_id": claim_id,
            "code": "unknown_action_claim_assignment",
            "severity": "error",
            "detail": "WorkItem 引用了不存在的 ActionClaim",
        })
    for claim_id in duplicate_ids:
        violations.append({
            "action_claim_id": claim_id,
            "code": "duplicate_action_claim_id",
            "severity": "error",
            "detail": "ActionClaim 实例ID不唯一",
        })
    return {
        "claim_count": len(claim_ids),
        "assigned_count": len(set(assignments) & known),
        "coverage_rate": (
            1.0 if not claim_ids else len(set(assignments) & known) / len(set(claim_ids))
        ),
        "assignment_count_by_claim": {
            claim_id: len(assignments.get(claim_id) or [])
            for claim_id in sorted(known)
        },
        "status": "blocked" if violations else "passed",
        "violations": violations,
    }
