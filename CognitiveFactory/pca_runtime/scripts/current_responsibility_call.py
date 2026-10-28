"""Compile source-side current responsibility calls for one WorkItem.

The call is an observation between source extraction and role qualification:
it records that one governed actor is invoked by one current action in one
local evidence clause.  It deliberately does not decide lead/co.  A neutral
``execute`` is only a participation observation.  It does not enter either
role branch until a governed compiler upgrades it to a role-specific
``LeadResponsibilityCall`` or ``ContributionCall``.

This module consumes governed actor-surface rules from knowledge.  It contains
no unit aliases, case identifiers, Gold answers, or business vocabulary.
"""

from __future__ import annotations

import hashlib
import re
from typing import Any


ROLE_SIGNALS = {"lead", "joint", "co", "execute"}

LEAD_RESPONSIBILITY_CALL = "LeadResponsibilityCall"
CONTRIBUTION_CALL = "ContributionCall"
PARTICIPATION_OBSERVATION = "ParticipationObservation"

CONTRIBUTION_TYPES = {
    "独立执行",
    "必要输入",
    "法定审核",
    "属地实施",
}


def responsibility_call_contract(
    relation: str,
    *,
    call_kind: str = "",
    role_candidates: list[str] | None = None,
    contribution_type: str = "",
) -> tuple[str, list[str], str | None]:
    """Resolve the role-specific call contract without using business terms.

    The discriminator is consumed by the eligibility policy.  ``execute``
    deliberately resolves to a role-neutral observation unless an upstream
    governed compiler explicitly constrains it to one role branch.
    """
    roles = {
        str(role) for role in (role_candidates or [])
        if str(role) in {"主办", "协办"}
    }
    if call_kind == "lead_qualification" or relation in {"lead", "joint"}:
        return LEAD_RESPONSIBILITY_CALL, ["主办"], None
    if (
        call_kind in {"contribution_qualification", "territorial_point_qualification"}
        or relation == "co"
        or roles == {"协办"}
    ):
        normalized_type = contribution_type or (
            "属地实施"
            if call_kind == "territorial_point_qualification"
            else "独立执行"
        )
        if normalized_type not in CONTRIBUTION_TYPES:
            raise ValueError(f"unsupported contribution type: {normalized_type}")
        return CONTRIBUTION_CALL, ["协办"], normalized_type
    return PARTICIPATION_OBSERVATION, [], None


def _terms(rows: Any, key: str = "text") -> list[str]:
    values: list[str] = []
    for row in rows or []:
        if isinstance(row, dict):
            value = str(row.get(key) or "").strip()
        else:
            value = str(row or "").strip()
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


def _best_actor_clause(
    quote: str,
    actor_surface: str,
    *,
    actions: list[str],
    objects: list[str],
    deliverables: list[str],
) -> tuple[str, int]:
    candidates: list[tuple[tuple[int, int, int], int, str]] = []
    semantic_terms = [*actions, *objects, *deliverables]
    for start, _, clause in _clauses(quote):
        if actor_surface not in clause:
            continue
        matches = sum(1 for term in semantic_terms if term and term in clause)
        action_matches = sum(1 for term in actions if term and term in clause)
        candidates.append(((action_matches, matches, -len(clause)), start, clause))
    if not candidates:
        return quote.strip(), 0
    _, start, clause = max(candidates, key=lambda row: row[0])
    return clause, start


def _contextual_actor_unit(
    space: Any,
    *,
    surface: str,
    clause: str,
    actions: list[str],
) -> tuple[str, dict[str, Any]]:
    rules = (
        (space.processing_rules.get("global_invariants") or {}).get(
            "actor_resolution_rules"
        )
        or []
    )
    for rule in rules:
        if not isinstance(rule, dict):
            continue
        rule_id = str(rule.get("id") or "").strip()
        aliases = space.actor_surface_aliases_by_rule.get(rule_id) or []
        match = next(
            (
                row
                for row in aliases
                if str(row.get("surface") or "").strip() == surface
            ),
            None,
        )
        if not match:
            continue
        scope_terms = [
            str(value).strip()
            for value in rule.get("scope_terms") or []
            if str(value).strip()
        ]
        scope_hits = [term for term in scope_terms if term in clause]
        if scope_terms and not scope_hits:
            continue
        action_hits = [term for term in actions if term and term in clause]
        if not action_hits:
            continue
        unit = space.canonical_unit(str(match.get("unit") or ""))
        if not unit:
            continue
        return unit, {
            "rule_id": rule_id,
            "scope_hits": scope_hits,
            "action_hits": action_hits,
            "boundary": str(rule.get("decision_boundary") or ""),
        }
    return "", {}


def _subject_action_signal(
    clause: str,
    actor_surface: str,
    actions: list[str],
) -> tuple[bool, str]:
    actor_at = clause.find(actor_surface)
    if actor_at < 0:
        return False, ""
    actor_end = actor_at + len(actor_surface)
    prefix = clause[max(0, actor_at - 10):actor_at]
    if re.search(r"(?:报|报送|送|提交|呈报|转报|抄送|函告)$", prefix):
        return False, ""
    # The actor must precede the WorkItem action in the same local clause.
    # A target such as "报市机关事务局备案" therefore cannot be mistaken for
    # the executor of "报".
    hits = [
        (clause.find(action, actor_end), action)
        for action in actions
        if action and clause.find(action, actor_end) >= 0
    ]
    if not hits:
        return False, ""
    action_at, action = min(hits, key=lambda row: row[0])
    between = clause[actor_end:action_at]
    # A new punctuation-separated or explicit coordination subject breaks the
    # grammatical binding.  Short aspect/modal particles are allowed.
    if re.search(r"[。！？；;\n]", between):
        return False, ""
    return True, action


def _local_relation_supported(
    space: Any,
    *,
    relation: str,
    actor_surface: str,
    clause: str,
) -> bool:
    predicates = (
        ((space.rules.get("E1责任关系证据") or {}).get("角色谓词") or {})
        .get(relation)
        or []
    )
    actor_at = clause.find(actor_surface)
    if actor_at < 0:
        return False
    actor_end = actor_at + len(actor_surface)

    def nominal_predicate(position: int, predicate: str) -> bool:
        # “负责同志/负责人/负责单位” describes a title or noun phrase,
        # not a responsibility assignment to the preceding organization.
        if predicate != "负责":
            return False
        suffix = clause[position + len(predicate): position + len(predicate) + 3]
        return bool(re.match(r"(?:同志|人|人员|单位|领导)", suffix))

    def same_local_span(start: int, end: int) -> bool:
        between = clause[min(start, end):max(start, end)]
        return not bool(re.search(r"[。！？；;\n]", between))

    for raw_predicate in predicates:
        predicate = str(raw_predicate or "").strip()
        if not predicate:
            continue
        for match in re.finditer(re.escape(predicate), clause):
            position = match.start()
            if nominal_predicate(position, predicate):
                continue
            # lead: “A牵头/负责……”。 The predicate must be attached to
            # the named actor, not merely appear somewhere in a long quote.
            if relation == "lead" and position >= actor_end:
                if position - actor_end <= 64 and same_local_span(actor_end, position):
                    return True
            # “A会同/配合B” also binds the first named actor from the
            # predicate that follows it.  This is the same local sentence
            # relation, not a broad quote-level keyword match.
            if relation in {"joint", "co"} and position >= actor_end:
                if position - actor_end <= 64 and same_local_span(actor_end, position):
                    return True
            # joint/co: “A会同B” or “A配合B” binds the connector before B.
            if relation in {"joint", "co"} and position < actor_at:
                if actor_at - (position + len(predicate)) <= 64 and same_local_span(
                    position + len(predicate), actor_at
                ):
                    return True
    return False


def compile_current_responsibility_calls(
    packet: dict[str, Any],
    space: Any,
) -> list[dict[str, Any]]:
    """Compile and attach auditable current-responsibility calls.

    Existing lead/co/joint relations remain source observations.  When no
    role predicate exists but the actor is the grammatical subject of the
    WorkItem action, the compiler emits neutral ``execute``.  It never turns
    that neutral signal into a role conclusion.
    """
    calls: list[dict[str, Any]] = []
    seen: set[tuple[str, str, str, str]] = set()
    for item in packet.get("work_items") or []:
        if not isinstance(item, dict):
            continue
        work_item_id = str(item.get("work_item_id") or "").strip()
        actions = _terms(item.get("actions"))
        objects = _terms(item.get("objects"))
        deliverables = _terms(item.get("deliverables"))
        if not work_item_id or not actions:
            continue
        for actor in item.get("actors") or []:
            if not isinstance(actor, dict) or actor.get("identity_only"):
                continue
            surface = str(actor.get("text") or "").strip()
            if not surface:
                continue
            evidence = next(
                (
                    row
                    for row in actor.get("evidence_refs") or []
                    if isinstance(row, dict)
                    and surface in str(row.get("quote") or "")
                ),
                None,
            )
            quote = str((evidence or {}).get("quote") or item.get("obligation_text") or "")
            if not quote:
                continue
            clause, clause_offset = _best_actor_clause(
                quote,
                surface,
                actions=actions,
                objects=objects,
                deliverables=deliverables,
            )
            action_hits_in_clause = [
                action for action in actions if action and action in clause
            ]
            if not action_hits_in_clause:
                continue

            # An upper-level actor projected through a city-district identity
            # edge is still the source actor, not a district executor.  Such
            # identity evidence stays in the counterpart recall channel; a
            # CurrentResponsibilityCall requires a current-level actor surface.
            if actor.get("hierarchy_projection"):
                continue

            raw_unit = str(actor.get("normalized_unit") or "").strip()
            if raw_unit.startswith("unit:"):
                raw_unit = raw_unit.removeprefix("unit:").strip()
            unit = space.canonical_unit(raw_unit) or space.canonical_unit(surface)
            contextual_evidence: dict[str, Any] = {}
            if not unit:
                unit, contextual_evidence = _contextual_actor_unit(
                    space,
                    surface=surface,
                    clause=clause,
                    actions=actions,
                )
                if unit:
                    actor["normalized_unit"] = unit
                    actor["normalization_provenance"] = {
                        "kind": "contextual_actor_resolution",
                        "source_surface": surface,
                        "target_unit": unit,
                        "rule_id": contextual_evidence.get("rule_id"),
                        "role_effect": "candidate_only",
                        "evidence_locator": str((evidence or {}).get("locator") or ""),
                    }
            if not unit:
                continue

            relation = str(actor.get("relation_hint") or "").strip().lower()
            if relation not in ROLE_SIGNALS:
                relation = ""
            local_relation_verified = False
            if (
                relation in {"lead", "joint", "co"}
                and not actor.get("structured_assignment_scope")
                and not actor.get("governed_syntax_binding")
            ):
                local_relation_verified = _local_relation_supported(
                    space,
                    relation=relation,
                    actor_surface=surface,
                    clause=clause,
                )
                if not local_relation_verified:
                    # A relation copied from another sentence in a broad
                    # evidence span is not a current call.  Keep the actor,
                    # then attempt a neutral subject-action binding in this
                    # local clause.
                    relation = ""
                    actor["relation_hint"] = None
                    actor["source_relation"] = "unresolved_local_actor_relation"
            elif relation in {"lead", "joint", "co"}:
                # Structured source facts and the governed syntax decoder are
                # already local bindings.  They remain auditable as such;
                # ordinary model-provided relation hints do not.
                local_relation_verified = bool(
                    actor.get("structured_assignment_scope")
                    or actor.get("governed_syntax_binding")
                )
            action_hit = ""
            if not relation:
                subject_action, action_hit = _subject_action_signal(
                    clause, surface, actions
                )
                if not subject_action:
                    continue
                relation = "execute"
                actor["relation_hint"] = relation
                actor["source_relation"] = "current_action_executor"
                actor["governed_syntax_binding"] = True
                actor["governed_syntax_evidence"] = {
                    "rule_id": "actor.current_action_executor",
                    "action": action_hit,
                    "boundary": (
                        "仅证明主体在同一局部责任句执行当前动作；"
                        "不直接确定主办或协办"
                    ),
                }
                local_relation_verified = False

            call_contract, role_candidates, contribution_type = (
                responsibility_call_contract(relation)
            )
            locator = str((evidence or {}).get("locator") or "")
            if locator and clause_offset:
                locator = f"{locator}#local+{clause_offset}"
            marker = (work_item_id, unit, relation, clause)
            if marker in seen:
                continue
            seen.add(marker)
            digest = hashlib.sha256(
                "|".join(marker).encode("utf-8")
            ).hexdigest()[:16]
            call = {
                "call_id": f"current-call:{digest}",
                "work_item_id": work_item_id,
                "actor_surface": surface,
                "unit": unit,
                "relation_signal": relation,
                "responsibility_contract": call_contract,
                "contribution_type": contribution_type,
                "role_candidates": role_candidates,
                "actions": actions,
                "objects": objects,
                "deliverables": deliverables,
                "current": True,
                "local_relation_verified": local_relation_verified,
                "evidence_grade": "E1",
                "source_mode": "source_explicit_local_clause",
                "evidence": {
                    "locator": locator,
                    "quote": clause,
                },
                "normalization": contextual_evidence,
                "decision_boundary": (
                    "中性执行只记录当前参与事实；只有主办核心责任调用或"
                    "协办独立贡献调用可以进入对应角色分支"
                ),
            }
            actor["current_responsibility_call"] = call
            calls.append(call)
    packet["current_responsibility_calls"] = calls
    return calls
