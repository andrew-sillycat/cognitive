"""Compile processing-mode-specific current-responsibility qualification inputs.

The compiler sits between source fact normalization and responsibility recall.
It never emits a lead/co verdict.  Its only outputs are:

* a ``CurrentResponsibilityCall`` when a current actor/action binding is
  deterministically supported by a local source clause; or
* a closed qualification request which a bounded semantic selector may answer
  later using only candidates already recalled for the same WorkItem.

Business-mode activation and strategy choices live in governed runtime
knowledge.  This module deliberately contains no unit mappings, case IDs,
benchmark answers, or domain vocabularies.
"""

from __future__ import annotations

import hashlib
import re
from typing import Any

from current_responsibility_call import (
    _local_relation_supported,
    responsibility_call_contract,
)


def _texts(rows: Any, *, key: str = "text") -> list[str]:
    values: list[str] = []
    for row in rows or []:
        value = str(row.get(key) if isinstance(row, dict) else row or "").strip()
        if value and value not in values:
            values.append(value)
    return values


def _clauses(text: str) -> list[tuple[int, int, str]]:
    return [
        (match.start(), match.end(), match.group(0).strip())
        for match in re.finditer(
            r"[^。！？；;\n]+?(?:参加会议|出席会议|列席会议|参会)[，,]|"
            r"[^。！？；;\n]+[。！？；;]?",
            text or "",
        )
        if match.group(0).strip()
    ]


def _document_type(packet: dict[str, Any]) -> str:
    return str(
        (packet.get("processing_plan") or {}).get("document_type") or ""
    ).strip()


def _processing_mode(packet: dict[str, Any]) -> str:
    return str(
        packet.get("processing_mode")
        or (packet.get("processing_plan") or {}).get("processing_mode")
        or ""
    ).strip()


def _compiler_config(space: Any) -> dict[str, Any]:
    value = space.processing_rules.get("当前责任编译器") or {}
    return value if isinstance(value, dict) else {}


def _matches_compiler(
    compiler: dict[str, Any],
    packet: dict[str, Any],
) -> bool:
    activation = compiler.get("激活条件") or {}
    processing_mode = _processing_mode(packet)
    document_type = _document_type(packet)
    title = str(packet.get("document_title") or "")
    title_hit = any(
        str(term) and str(term) in title
        for term in activation.get("标题词") or []
    )
    title_pattern_hit = any(
        re.search(str(pattern), title)
        for pattern in activation.get("标题模式") or []
        if str(pattern).strip()
    )
    if activation.get("需要标题词") and not title_hit:
        return False
    checks = [
        bool(
            processing_mode
            and processing_mode
            in {str(x) for x in activation.get("办理模式") or []}
        ),
        bool(
            document_type
            and document_type in {str(x) for x in activation.get("文种") or []}
        ),
        title_hit,
        title_pattern_hit,
    ]
    return any(checks)


def select_processing_mode_responsibility_compiler(
    packet: dict[str, Any], space: Any
) -> dict[str, Any] | None:
    """Return the compiler matching the receiving office's outer intent."""
    compilers = [
        row for row in (_compiler_config(space).get("编译器") or [])
        if isinstance(row, dict)
    ]
    # Explicit outer-envelope intents (征求、报送、商请、批示) outrank nouns
    # that merely occur inside an attachment name.
    for compiler in compilers:
        if compiler.get("外层意图优先") and _matches_compiler(compiler, packet):
            return compiler
    # The processing mode describes what must be handled now, so it outranks
    # words appearing inside an attachment title.  For example, ``征求《会议
    # 纪要》意见`` is consultation, not execution of every item in the draft.
    mode = _processing_mode(packet)
    if mode:
        for compiler in compilers:
            allowed = {
                str(value) for value in
                (compiler.get("激活条件") or {}).get("办理模式") or []
            }
            if mode in allowed and _matches_compiler(compiler, packet):
                return compiler
    for compiler in compilers:
        if isinstance(compiler, dict) and _matches_compiler(compiler, packet):
            return compiler
    return None


def _work_item_source(item: dict[str, Any]) -> str:
    parts: list[str] = []
    obligation = str(item.get("obligation_text") or "").strip()
    if obligation:
        parts.append(obligation)
    for ref in item.get("evidence_refs") or []:
        quote = str(ref.get("quote") if isinstance(ref, dict) else "").strip()
        if quote and quote not in parts:
            parts.append(quote)
    return "\n".join(parts)


def _work_item_evidence(item: dict[str, Any]) -> dict[str, str]:
    for ref in item.get("evidence_refs") or []:
        if isinstance(ref, dict) and str(ref.get("quote") or "").strip():
            return {
                "locator": str(ref.get("locator") or ""),
                "quote": str(ref.get("quote") or "").strip(),
            }
    return {
        "locator": "",
        "quote": str(item.get("obligation_text") or "").strip(),
    }


def _known_unit_surfaces(space: Any) -> list[tuple[str, str]]:
    rows: list[tuple[str, str]] = []
    seen: set[tuple[str, str]] = set()
    for surface, canonical in (space.unit_aliases or {}).items():
        surface_text = str(surface or "").strip()
        unit = str(canonical or "").strip()
        if len(surface_text) < 4 or not unit:
            continue
        marker = (surface_text, unit)
        if marker not in seen:
            seen.add(marker)
            rows.append(marker)
    for surface, relations in (
        getattr(space, "counterpart_relations_by_surface", {}) or {}
    ).items():
        surface_text = str(surface or "").strip()
        if len(surface_text) < 4:
            continue
        for relation in relations or []:
            target = str((relation or {}).get("to_org") or "").strip()
            unit = space.canonical_unit(target) or target
            marker = (surface_text, unit)
            if unit and marker not in seen:
                seen.add(marker)
                rows.append(marker)
    # Longest surface wins so ``深圳市水务局`` is not shadowed by a shorter
    # suffix.  This is entity resolution only; it does not confer a role.
    return sorted(rows, key=lambda row: (-len(row[0]), row[0]))


def _normalized_unit(
    space: Any,
    *,
    surface: str,
    work_item_text: str,
) -> tuple[str, dict[str, Any]]:
    counterpart, relation = space.resolve_counterpart(
        surface, work_item_text=work_item_text
    )
    if counterpart:
        return counterpart, {
            "kind": "governed_counterpart",
            "source_surface": surface,
            "target_unit": counterpart,
            "relation_id": str((relation or {}).get("relation_id") or ""),
        }
    canonical = space.canonical_unit(surface)
    return (canonical or ""), {
        "kind": "governed_entity_alias" if canonical else "unresolved",
        "source_surface": surface,
        "target_unit": canonical or "",
    }


def _local_relation(
    space: Any,
    *,
    clause: str,
    surface: str,
) -> str:
    strong_predicates = {
        str(value).strip()
        for value in _compiler_config(space).get("局部责任强谓词") or []
        if str(value).strip()
    }
    predicates = (
        (space.rules.get("E1责任关系证据") or {}).get("角色谓词") or {}
    )
    # Explicit co predicates are evaluated before the generic joint/lead set:
    # in ``A牵头，B配合`` the local B relation must remain co even though the
    # same clause also contains a lead word for A.
    actor_at = clause.find(surface)
    if actor_at < 0:
        return ""
    local = clause[max(0, actor_at - 18): actor_at + len(surface) + 24]
    if strong_predicates and not any(term in local for term in strong_predicates):
        return ""

    # ``负责同志/负责人员/负责单位`` is a noun phrase identifying an
    # attending official or an organizational contact, not a responsibility
    # predicate attached to the preceding unit.  The processing-mode compiler used to
    # treat the word ``负责`` in meeting-attendance sentences as a lead signal
    # because it only looked for nearby vocabulary.  Keep this guard here as
    # well as in the source-call compiler so both governed paths share the
    # same local-language boundary.
    for match in re.finditer(r"负责", local):
        suffix = local[match.end(): match.end() + 3]
        if re.match(r"(?:同志|人|人员|单位|领导)", suffix):
            local = local[:match.start()] + local[match.end():]
    for relation in ("co", "lead", "joint"):
        if any(
            str(predicate).strip() in local
            for predicate in predicates.get(relation) or []
            if str(predicate).strip()
        ):
            return relation
    return ""


def _role_candidates(relation: str) -> list[str]:
    return {
        "lead": ["主办"],
        "joint": ["主办"],
        "co": ["协办"],
        "execute": [],
    }[relation]


def _validated_actor_relation(
    work_item: dict[str, Any],
    *,
    space: Any,
    unit: str,
    surface: str,
    clause: str,
) -> str:
    """Reuse the source relation already validated by actor enrichment.

    ``_enrich_actor_relations`` runs before the processing-mode compiler and applies the
    governed connector boundary for sentences such as ``A、B会同C、D``.  The
    processing-mode compiler must not re-read the same sentence with its co-first lexical
    fallback and turn the validated A/B joint relation into co.  Only a
    clause-local relation carrying a deterministic syntax receipt is reused;
    an unverified model ``relation_hint`` is deliberately ignored.
    """

    for actor in work_item.get("actors") or []:
        if not isinstance(actor, dict):
            continue
        normalized = str(actor.get("normalized_unit") or "").strip()
        if normalized != unit:
            continue
        relation = str(actor.get("source_relation") or "").strip()
        if relation not in {"lead", "joint", "co"}:
            continue
        receipt = actor.get("source_relation_evidence") or {}
        if not isinstance(receipt, dict) or not str(receipt.get("rule_id") or ""):
            continue
        actor_surface = str(
            actor.get("original_surface") or actor.get("text") or ""
        ).strip()
        if actor_surface and actor_surface not in clause and surface not in clause:
            continue
        evidence_quotes = [
            str(row.get("quote") or "").strip()
            for row in actor.get("evidence_refs") or []
            if isinstance(row, dict) and str(row.get("quote") or "").strip()
        ]
        if evidence_quotes and not any(
            quote == clause or quote in clause or clause in quote
            for quote in evidence_quotes
        ):
            continue
        # A source-relation receipt is not enough by itself: the scene
        # compiler still has to verify that the same local clause contains a
        # predicate attached to this actor.  This prevents a broad quote such
        # as ``各单位负责同志参加会议`` from upgrading every participant to a
        # lead merely because ``负责`` appears nearby.
        if _local_relation_supported(
            space,
            relation=relation,
            actor_surface=surface,
            clause=clause,
        ):
            return relation
        # In ``A会同B`` the source-side syntax compiler records A as the
        # lead/joint actor even though the lexical predicate is ``会同`` (the
        # generic local checker naturally classifies that connector as a co
        # signal).  Preserve that governed connector receipt, but only when
        # the connector is present in this exact clause; a later sentence in a
        # broad evidence quote must not validate a meeting attendee.
        predicates = {
            str(value).strip()
            for value in receipt.get("predicates") or []
            if str(value).strip()
        }
        if (
            relation in {"lead", "joint"}
            and "会同" in predicates
            and "会同" in clause
        ):
            return relation
        return ""
    return ""


def build_current_responsibility_call(
    *,
    work_item: dict[str, Any],
    surface: str,
    unit: str,
    relation: str,
    evidence: dict[str, str],
    normalization: dict[str, Any],
    compiler_id: str,
    source_mode: str,
    evidence_grade: str,
    role_candidates: list[str] | None = None,
    call_kind: str | None = None,
    contribution_type: str = "",
) -> dict[str, Any]:
    if not call_kind:
        call_kind = (
            "source_explicit_role"
            if relation in {"lead", "joint", "co"}
            else "source_neutral_execution"
        )
    call_contract, allowed_roles, normalized_contribution_type = (
        responsibility_call_contract(
            relation,
            call_kind=call_kind,
            role_candidates=(
                role_candidates
                if role_candidates is not None
                else _role_candidates(relation)
            ),
            contribution_type=contribution_type,
        )
    )
    marker = "|".join((
        str(work_item.get("work_item_id") or ""), unit, relation,
        str(evidence.get("locator") or ""), str(evidence.get("quote") or ""),
        compiler_id, source_mode,
    ))
    digest = hashlib.sha256(marker.encode("utf-8")).hexdigest()[:16]
    return {
        "call_id": f"current-call:{digest}",
        "work_item_id": str(work_item.get("work_item_id") or ""),
        "actor_surface": surface,
        "unit": unit,
        "relation_signal": relation,
        "call_kind": call_kind,
        "responsibility_contract": call_contract,
        "contribution_type": normalized_contribution_type,
        "role_candidates": allowed_roles,
        "actions": _texts(work_item.get("actions")),
        "objects": _texts(work_item.get("objects")),
        "deliverables": _texts(work_item.get("deliverables")),
        "current": True,
        # This compiler only emits a source-local role call after the actor
        # and role predicate have been bound in the same governed clause.
        # Keep the verification bit on the call itself; downstream proof
        # evaluation must not infer it from the compiler name or path.
        "local_relation_verified": bool(
            source_mode == "source_explicit_local_clause"
            and relation in {"lead", "joint", "co"}
        ),
        "evidence_grade": evidence_grade,
        "source_mode": source_mode,
        "compiler_id": compiler_id,
        "evidence": evidence,
        "normalization": normalization,
        "decision_boundary": (
            "主办核心责任与协办独立贡献使用不同调用契约；"
            "中性参与事实不取得角色资格"
        ),
    }


def attach_current_responsibility_call(
    packet: dict[str, Any],
    work_item: dict[str, Any],
    call: dict[str, Any],
) -> bool:
    """Attach one call and its actor projection, deduplicating by call id."""
    calls = packet.setdefault("current_responsibility_calls", [])
    call_id = str(call.get("call_id") or "")
    if not call_id or any(str(row.get("call_id") or "") == call_id for row in calls):
        return False
    unit = str(call.get("unit") or "")
    relation = str(call.get("relation_signal") or "execute")
    evidence = dict(call.get("evidence") or {})
    actor = next(
        (
            row for row in work_item.setdefault("actors", [])
            if isinstance(row, dict)
            and str(row.get("normalized_unit") or "") == unit
            and not row.get("current_responsibility_call")
        ),
        None,
    )
    if actor is None:
        actor = {
            "text": str(call.get("actor_surface") or unit),
            "normalized_unit": unit,
            "relation_hint": relation,
            "identity_only": False,
            "evidence_refs": [evidence],
        }
        work_item.setdefault("actors", []).append(actor)
    actor.update({
        "normalized_unit": unit,
        "relation_hint": relation,
        "source_relation": relation,
        "governed_syntax_binding": True,
        "governed_syntax_evidence": {
            "rule_id": str(call.get("compiler_id") or ""),
            "source_mode": str(call.get("source_mode") or ""),
            "boundary": str(call.get("decision_boundary") or ""),
        },
        "normalization_provenance": dict(call.get("normalization") or {}),
        "current_responsibility_call": call,
    })
    if evidence and evidence not in (actor.get("evidence_refs") or []):
        actor.setdefault("evidence_refs", []).append(evidence)
    calls.append(call)
    return True


def _compile_local_explicit_calls(
    packet: dict[str, Any],
    space: Any,
    *,
    compiler_id: str,
) -> list[dict[str, Any]]:
    emitted: list[dict[str, Any]] = []
    surfaces = _known_unit_surfaces(space)
    for item in packet.get("work_items") or []:
        if not isinstance(item, dict):
            continue
        source = _work_item_source(item)
        if not source:
            continue
        for clause_start, _, clause in _clauses(source):
            used_spans: list[tuple[int, int]] = []
            for surface, _ in surfaces:
                actor_at = clause.find(surface)
                if actor_at < 0:
                    continue
                span = (actor_at, actor_at + len(surface))
                if any(start <= span[0] and span[1] <= end for start, end in used_spans):
                    continue
                unit, normalization = _normalized_unit(
                    space,
                    surface=surface,
                    work_item_text=str(item.get("obligation_text") or clause),
                )
                if not unit:
                    continue
                relation = _validated_actor_relation(
                    item,
                    space=space,
                    unit=unit,
                    surface=surface,
                    clause=clause,
                ) or _local_relation(
                    space, clause=clause, surface=surface
                )
                if not relation:
                    continue
                base_evidence = _work_item_evidence(item)
                locator = str(base_evidence.get("locator") or "")
                if locator and clause_start:
                    locator = f"{locator}#processing-mode-local+{clause_start}"
                call = build_current_responsibility_call(
                    work_item=item,
                    surface=surface,
                    unit=unit,
                    relation=relation,
                    evidence={"locator": locator, "quote": clause},
                    normalization=normalization,
                    compiler_id=compiler_id,
                    source_mode="source_explicit_local_clause",
                    evidence_grade="E1",
                )
                if attach_current_responsibility_call(packet, item, call):
                    emitted.append(call)
                    used_spans.append(span)
    return emitted


def _current_delivery(item: dict[str, Any]) -> bool:
    if str(item.get("applicability_status") or "current") not in {
        "", "current", "current_required", "current_conditional"
    }:
        return False
    return bool(
        _texts(item.get("actions"))
        or _texts(item.get("deliverables"))
        or str(item.get("obligation_text") or "").strip()
    )


def _territorial_action_semantics(space: Any) -> list[str]:
    """Read territorial execution semantics from the governed decision card."""
    for card in (space.cards.get("cards") or []):
        if not isinstance(card, dict):
            continue
        if str(card.get("knowledge_card_id") or "") != "CARD-CO-TERRITORY-001":
            continue
        return [
            str(value).strip()
            for value in card.get("supported_action_semantics") or []
            if str(value).strip()
        ]
    return []


def _territorial_evidence(
    item: dict[str, Any],
    *,
    point_surfaces: list[str],
    action_semantics: list[str],
) -> tuple[dict[str, str], str] | None:
    """Bind one governed point and a current territorial action to evidence."""
    candidates = [
        {
            "locator": str(row.get("locator") or ""),
            "quote": str(row.get("quote") or "").strip(),
        }
        for row in item.get("evidence_refs") or []
        if isinstance(row, dict) and str(row.get("quote") or "").strip()
    ]
    obligation = str(item.get("obligation_text") or "").strip()
    if obligation:
        candidates.append({"locator": "", "quote": obligation})
    # Prefer the shortest verbatim evidence range that contains both the
    # governed location and a current territorial action.  This avoids using
    # a point from one attachment to qualify an unrelated WorkItem.
    candidates.sort(key=lambda row: len(row["quote"]))
    for evidence in candidates:
        quote = evidence["quote"]
        if not any(surface and surface in quote for surface in point_surfaces):
            continue
        action = next(
            (term for term in action_semantics if term and term in quote), ""
        )
        if action:
            return evidence, action
    return None


def _compile_territorial_point_calls(
    packet: dict[str, Any],
    space: Any,
    *,
    compiler_id: str,
) -> list[dict[str, Any]]:
    """Compile governed point-to-street qualification calls.

    A point mapping proves which street may be considered; the decision card
    proves that the current WorkItem contains a territorial execution action.
    Their conjunction creates an E2 qualification call only.  It does not
    assign lead/co and it must not suppress other lead qualification paths.
    """
    action_semantics = _territorial_action_semantics(space)
    if not action_semantics:
        return []
    emitted: list[dict[str, Any]] = []
    for item in packet.get("work_items") or []:
        if not isinstance(item, dict) or not _current_delivery(item):
            continue
        source = _work_item_source(item)
        point_matches = space.resolve_territorial_points(source)
        if not point_matches:
            continue
        point_surfaces = [
            str(row.get("surface") or row.get("point_name") or "")
            for row in point_matches
        ]
        evidence_match = _territorial_evidence(
            item,
            point_surfaces=point_surfaces,
            action_semantics=action_semantics,
        )
        if evidence_match is None:
            continue
        evidence, action_semantic = evidence_match
        for point in point_matches:
            unit = str(point.get("unit") or "").strip()
            if not unit:
                continue
            call = build_current_responsibility_call(
                work_item=item,
                surface=str(point.get("surface") or point.get("point_name") or unit),
                unit=unit,
                relation="execute",
                evidence=evidence,
                normalization={
                    "kind": "governed_territorial_point",
                    "source_surface": str(point.get("surface") or ""),
                    "point_id": str(point.get("point_id") or ""),
                    "point_name": str(point.get("point_name") or ""),
                    "target_unit": unit,
                    "relation_id": str(point.get("relation_id") or ""),
                    "evidence_ref": str(point.get("evidence_ref") or ""),
                    "evidence_quote": str(point.get("evidence_quote") or ""),
                    "territorial_action": action_semantic,
                    "role_effect": "candidate_only",
                },
                compiler_id=compiler_id,
                source_mode="governed_territorial_point",
                evidence_grade="E2",
                role_candidates=["协办"],
                call_kind="territorial_point_qualification",
                contribution_type="属地实施",
            )
            if attach_current_responsibility_call(packet, item, call):
                emitted.append(call)
    return emitted


def _official_signatory_surfaces(
    document_text: str,
    space: Any,
    *,
    compiler: dict[str, Any],
) -> tuple[str, list[str]]:
    """Find governed organizations in a locally bound signature block.

    Intake metadata may name a temporary mechanism office while the legal
    issuing organization is printed at the end of the document.  A footer
    organization is accepted only when its surface is followed locally by the
    configured official-date pattern.  This prevents an organization merely
    mentioned near the end of an attachment from becoming source authority.
    The match is still only a qualification signal, never a final role.
    """

    window_size = int(compiler.get("落款扫描字符数") or 520)
    footer = str(document_text or "")[-max(120, window_size):]
    date_pattern = str(
        compiler.get("落款日期模式")
        or r"20\d{2}年\d{1,2}月\d{1,2}日"
    )
    max_gap = int(compiler.get("落款机关日期最大间隔") or 48)
    surfaces: list[str] = []
    for surface, _ in _known_unit_surfaces(space):
        start = footer.find(surface)
        while start >= 0:
            after = footer[start + len(surface): start + len(surface) + max_gap]
            if re.search(date_pattern, after) and surface not in surfaces:
                surfaces.append(surface)
                break
            start = footer.find(surface, start + 1)
    return footer, surfaces


def _compile_counterpart_current_delivery(
    packet: dict[str, Any],
    space: Any,
    *,
    compiler: dict[str, Any],
    document_text: str,
) -> list[dict[str, Any]]:
    strategies = {str(x) for x in compiler.get("确定性策略") or []}
    mode = _processing_mode(packet)
    title = str(packet.get("document_title") or "")
    activation = compiler.get("激活条件") or {}
    title_delivery_hit = bool(
        compiler.get("允许标题交付触发发文对口")
        and (
            any(
                str(term) and str(term) in title
                for term in activation.get("标题词") or []
            )
            or any(
                re.search(str(pattern), title)
                for pattern in activation.get("标题模式") or []
                if str(pattern).strip()
            )
        )
    )
    allow_sender = (
        "当前交付的发文对口" in strategies
        and (
            mode in {
                str(x) for x in compiler.get("允许发文对口办理模式") or []
            }
            or title_delivery_hit
        )
    )
    allow_header = bool(compiler.get("允许文首来源机关对口"))
    allow_signatory = bool(compiler.get("允许落款来源机关对口"))
    if not allow_sender and not allow_header and not allow_signatory:
        return []

    surfaces: list[str] = []
    sender = str(packet.get("document_sender") or "").strip()
    if allow_sender and sender:
        surfaces.append(sender)
    header = ""
    if allow_header:
        header = f"{packet.get('document_title') or ''}\n{document_text[:360]}"
        for surface, _ in _known_unit_surfaces(space):
            if len(surface) >= 6 and surface in header and surface not in surfaces:
                surfaces.append(surface)
    signatory_surfaces: list[str] = []
    if allow_signatory:
        _, signatory_surfaces = _official_signatory_surfaces(
            document_text,
            space,
            compiler=compiler,
        )
        for surface in signatory_surfaces:
            if surface not in surfaces:
                surfaces.append(surface)

    emitted: list[dict[str, Any]] = []
    for item in packet.get("work_items") or []:
        if not isinstance(item, dict) or not _current_delivery(item):
            continue
        resolved: dict[str, tuple[str, dict[str, Any], str]] = {}
        for surface in surfaces:
            unit, normalization = _normalized_unit(
                space,
                surface=surface,
                work_item_text=str(item.get("obligation_text") or ""),
            )
            if normalization.get("kind") != "governed_counterpart" or not unit:
                continue
            mention_kind = "sender"
            if surface in signatory_surfaces:
                mention_kind = "official_signatory"
            elif allow_header and surface in header:
                parenthetical = any(
                    surface in match.group(1)
                    for match in re.finditer(r"[（(]([^）)]*)[）)]", header)
                )
                mention_kind = (
                    "parenthetical_brand"
                    if parenthetical else "primary_source_agency"
                )
            existing = resolved.get(unit)
            rank = {
                "official_signatory": 4,
                "sender": 3,
                "primary_source_agency": 2,
                "parenthetical_brand": 1,
            }
            if (
                existing is None
                or rank.get(mention_kind, 0) > rank.get(existing[2], 0)
                or (
                    rank.get(mention_kind, 0) == rank.get(existing[2], 0)
                    and len(surface) > len(existing[0])
                )
            ):
                resolved[unit] = (surface, normalization, mention_kind)
        official_signers = {
            unit: value
            for unit, value in resolved.items()
            if value[2] == "official_signatory"
        }
        # The legal signature is stronger source identity than an intake label
        # naming a mechanism office.  It replaces rather than accumulates with
        # metadata source projections.
        if official_signers:
            resolved = official_signers
        # A header containing several independent authorities is not a closed
        # identity proof.  Preserve the closed counterpart set and source-name
        # prominence for the bounded selector instead of silently discarding
        # the ambiguity (for example, one upper agency carrying two brands
        # whose district functions are split across two organizations).
        if (
            (allow_header and not allow_sender) or official_signers
        ) and len(resolved) != 1:
            packet["processing_mode_source_authority_candidates"] = [
                {
                    "unit": unit,
                    "source_surface": surface,
                    "mention_kind": mention_kind,
                    "relation_id": str(normalization.get("relation_id") or ""),
                    "decision_boundary": (
                        "来源机关对口只提供当前责任资格线索，不直接产生主办协办"
                    ),
                }
                for unit, (surface, normalization, mention_kind)
                in sorted(resolved.items())
            ]
            continue
        for unit, (surface, normalization, _mention_kind) in resolved.items():
            evidence = _work_item_evidence(item)
            if not evidence.get("quote"):
                continue
            call = build_current_responsibility_call(
                work_item=item,
                surface=surface,
                unit=unit,
                relation="execute",
                evidence=evidence,
                normalization=normalization,
                compiler_id=str(compiler.get("id") or ""),
                source_mode="processing_mode_counterpart_current_delivery",
                evidence_grade="E2",
                role_candidates=["主办"],
                call_kind="lead_qualification",
            )
            if attach_current_responsibility_call(packet, item, call):
                emitted.append(call)
    return emitted


def _qualification_request(
    item: dict[str, Any], compiler: dict[str, Any], packet: dict[str, Any]
) -> dict[str, Any]:
    evidence = _work_item_evidence(item)
    marker = "|".join((
        str(compiler.get("id") or ""),
        str(item.get("work_item_id") or ""),
        str(evidence.get("locator") or ""),
        str(evidence.get("quote") or ""),
    ))
    digest = hashlib.sha256(marker.encode("utf-8")).hexdigest()[:16]
    return {
        "request_id": f"qualification-request:{digest}",
        "compiler_id": str(compiler.get("id") or ""),
        "work_item_id": str(item.get("work_item_id") or ""),
        "obligation_text": str(item.get("obligation_text") or ""),
        "actions": _texts(item.get("actions")),
        "objects": _texts(item.get("objects")),
        "deliverables": _texts(item.get("deliverables")),
        "document_context": {
            "title": str(packet.get("document_title") or ""),
            "document_type": _document_type(packet),
            "processing_mode": _processing_mode(packet),
            "core_request": str(
                (packet.get("processing_plan") or {}).get("core_request")
                or ""
            ),
            "responsibility_topics": [
                str(row.get("text") or "")
                for row in packet.get("responsibility_topics") or []
                if isinstance(row, dict) and str(row.get("text") or "")
            ][:6],
            "source_authority_candidates": list(
                packet.get("processing_mode_source_authority_candidates") or []
            ),
        },
        "qualification_guidance": str(
            compiler.get("资格补全提示") or ""
        ),
        "source_authority_qualification_policy": dict(
            compiler.get("来源机关牌子资格边界") or {}
        ),
        "evidence": evidence,
        "candidate_policy": "closed_existing_lead_candidates",
        "allowed_output": ["selected_units", "abstain", "evidence_id"],
        "forbidden_output": ["lead", "co", "主办", "协办", "new_unit"],
        "status": "pending_candidate_ledger",
        "decision_boundary": str(compiler.get("边界") or ""),
    }


def compile_processing_mode_responsibility_inputs(
    packet: dict[str, Any],
    space: Any,
    *,
    document_text: str,
) -> dict[str, Any]:
    """Compile calls and bounded-qualification requests for one document."""
    compiler = select_processing_mode_responsibility_compiler(packet, space)
    if not compiler:
        trace = {
            "schema_version": "processing-mode-responsibility-compilation/1.0",
            "status": "not_activated",
            "calls": [],
            "qualification_requests": [],
        }
        packet["processing_mode_responsibility_compilation"] = trace
        return trace

    compiler_id = str(compiler.get("id") or "")
    strategies = {str(x) for x in compiler.get("确定性策略") or []}
    emitted: list[dict[str, Any]] = []
    if "局部责任句" in strategies:
        emitted.extend(_compile_local_explicit_calls(
            packet, space, compiler_id=compiler_id
        ))
    emitted.extend(_compile_territorial_point_calls(
        packet, space, compiler_id=compiler_id
    ))
    emitted.extend(_compile_counterpart_current_delivery(
        packet,
        space,
        compiler=compiler,
        document_text=document_text,
    ))

    # A co-only call such as ``有关单位配合`` cannot answer who may undertake
    # the core current obligation, so it must not suppress lead qualification.
    placeholders = (
        ((space.rules.get("占位符集合") or {}).get("集合") or {})
        if getattr(space, "rules", None) else {}
    )
    lead_capable_called_items = {
        str(call.get("work_item_id") or "")
        for call in packet.get("current_responsibility_calls") or []
        if call.get("current")
        and str(call.get("call_kind") or "") != "territorial_point_qualification"
        # 集合主体在系统契约中不具备主办资格，不能用它压制
        # 当前 WorkItem 上具体单位的闭集资格补全。
        and str(call.get("unit") or "") not in placeholders
        and "主办" in {str(role) for role in call.get("role_candidates") or []}
    }
    requests = []
    if compiler.get("允许受限模型补资格"):
        requests = [
            _qualification_request(item, compiler, packet)
            for item in packet.get("work_items") or []
            if isinstance(item, dict)
            and str(item.get("work_item_id") or "")
            not in lead_capable_called_items
            and _work_item_evidence(item).get("quote")
        ]
    packet["current_responsibility_qualification_requests"] = requests
    trace = {
        "schema_version": "processing-mode-responsibility-compilation/1.0",
        "status": "compiled",
        "compiler_id": compiler_id,
        "compiler_name": str(compiler.get("名称") or ""),
        "deterministic_call_count": len(emitted),
        "qualification_request_count": len(requests),
        "calls": emitted,
        "qualification_requests": requests,
        "decision_boundary": (
            "场景编译只形成当前责任资格输入，不产生主办协办答案"
        ),
    }
    packet["processing_mode_responsibility_compilation"] = trace
    return trace
