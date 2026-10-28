"""Project EventRouting output into the PCA RoutingCase contract."""

from __future__ import annotations

from collections.abc import Mapping
import hashlib
from typing import Any

from ...core.business import (
    EntityMention,
    HandlingObject,
    JourneyDefinition,
    JourneyInstance,
    OrganizationUnit,
    PCAProposal,
    ResponsibilityMatter,
    RoleAssignment,
    RouteDefinition,
    RoutingCase,
    RoutingCaseEvent,
    WorkItem,
)
from ...routing.store import CASE_TYPE_ID


MODEL_REVISION = "2026-09-03.13"
PCA_JOURNEY_REVISION = "2026-09-03.13"

PROCESSING_MODE_NAMES = {
    "circulation": "阅知传阅",
    "consultation": "征求意见与会签",
    "deployment": "部署实施",
    "collect_report": "数据材料报送",
    "review_decision": "审核审批",
    "coordinate_response": "协调转办处置",
    "inspect_rectify": "督查检查整改",
    "formal_response": "建议诉求答复",
}

ROUTING_PROFILE_NAMES = {
    "read_circulate": "阅处",
    "reply_consultation": "征求意见回复",
    "assign_execution": "分办落实",
    "implement_resolution": "议定事项落实",
    "submit_material": "商请报送",
    "escalate_upward": "转报上级",
}

# Eight context scenes are extraction hints.  PCA emits one of the six
# disposition profiles below; downstream execution and feedback are outside
# this package.
ROUTING_PROFILE_BY_CONTEXT = {
    "circulation": "read_circulate",
    "consultation": "reply_consultation",
    "deployment": "assign_execution",
    "collect_report": "submit_material",
    "review_decision": "assign_execution",
    "coordinate_response": "implement_resolution",
    "inspect_rectify": "implement_resolution",
    "formal_response": "reply_consultation",
}

# PCA uses a bounded RoutingCase lifecycle only until the routing decision is
# dispatched.  It does not model the assignee's execution or feedback.
PCA_JOURNEY_DEFINITION = JourneyDefinition(
    journey_id="journey:pca-routing",
    name="公文收文拟办路由",
    goal="将一件来文转换为可审计的主办/协办分派建议并完成发布",
    subject_types=("RoutingCase",),
    aggregate_types=("ResponsibilityMatter", "WorkItem"),
    route_ids=(
        "route:read-circulate", "route:reply-consultation", "route:assign-execution",
        "route:implement-resolution", "route:submit-material", "route:escalate-upward",
        "route:review-required",
    ),
    completion_states=("released", "cancelled"),
    revision=PCA_JOURNEY_REVISION,
    journey_type="pca_routing",
    subject_type="RoutingCase",
    identity_rule="case_id + source_document_ids",
    tracked_object_type="ResponsibilityMatter",
    terminal_object_type=None,
    object_lifecycle={
        "subject_required_for_matter": False,
        "target_object_required_for_matter": True,
        "states": (
            "received", "ai_reasoning", "proposed", "office_correction",
            "office_corrected", "approved", "released", "review_required", "blocked",
        ),
        "state_source": {
            "received": "document.received",
            "ai_reasoning": "case.proof_checked",
            "proposed": "proposal.created",
            "office_corrected": "proposal.corrected",
            "approved": "proposal.approved",
            "released": "proposal.released",
            "review_required": "review.required",
            "blocked": "case.failed",
        },
        "transitions": (
            {"from": "received", "to": "ai_reasoning", "event": "case.proof_checked"},
            {"from": "ai_reasoning", "to": "proposed", "event": "proposal.created"},
            {"from": "proposed", "to": "office_correction", "event": "review.required"},
            {"from": "office_correction", "to": "office_corrected", "event": "proposal.corrected"},
            {"from": "office_corrected", "to": "approved", "event": "proposal.approved"},
            {"from": "proposed", "to": "approved", "event": "proposal.approved"},
            {"from": "approved", "to": "released", "event": "proposal.released"},
        ),
        "parallel_state": "none; execution and feedback are owned by the downstream system",
    },
    trigger={"event_type": "document.received", "identity": "case_id"},
    outcome_def={
        "terminal_object_type": "PCAProposal",
        "terminal_states": ("released",),
        "requires_evidence": True,
    },
    allowed_actions=(
        "proposal.create", "proposal.correct", "proposal.approve", "proposal.release",
    ),
    context_blocks=("journey", "workflow", "rule_policy", "knowledge", "memory", "response"),
)

_PCA_JOURNEY_STATE_BY_CASE_STATE = {
    "received": "received",
    "evidence_ready": "ai_reasoning",
    "matter_compiled": "ai_reasoning",
    "reasoning": "ai_reasoning",
    "adjudicating": "ai_reasoning",
    "proof_checked": "ai_reasoning",
    "proposed": "proposed",
    "review_required": "review_required",
    "released": "released",
    "failed": "blocked",
}


def _journey_event_type(event: RoutingCaseEvent) -> str:
    payload = event.payload if isinstance(event.payload, Mapping) else {}
    return _text(payload.get("journey_event") or payload.get("event_type") or event.event_type).lower()


def _pca_journey_stage(case: RoutingCase) -> str:
    """Derive Journey state from the case state and explicit lifecycle events."""

    event_stage = {
        "proposal.released": "released",
        "proposal.approved": "approved",
        "proposal.corrected": "office_corrected",
        "review.required": "office_correction",
        "proposal.created": "proposed",
    }
    for event in reversed(case.event_history):
        stage = event_stage.get(_journey_event_type(event))
        if stage:
            return stage
    return _PCA_JOURNEY_STATE_BY_CASE_STATE.get(case.current_state, "blocked")


def _pca_journey_status(stage: str) -> str:
    if stage == "released":
        return "completed"
    if stage in {"blocked", "review_required", "office_correction"}:
        return "blocked" if stage in {"blocked", "review_required"} else "review"
    if stage == "cancelled":
        return "cancelled"
    return "active"


def _pca_journey_instance(
    case: RoutingCase,
    *,
    matter_ids: tuple[str, ...],
    work_item_ids: tuple[str, ...],
    route_id: str | None,
    evidence_refs: tuple[dict[str, Any], ...],
    revision: str,
) -> JourneyInstance:
    stage = _pca_journey_stage(case)
    subject_ref = "routing_case:%s" % case.case_id
    tracked_ref = "responsibility_matter:%s" % matter_ids[0] if matter_ids else None
    object_ids = tuple(dict.fromkeys(
        list(case.source_document_ids) + list(matter_ids) + list(work_item_ids)
    ))
    return JourneyInstance(
        journey_instance_id="journey-instance:%s" % case.case_id,
        definition_id=PCA_JOURNEY_DEFINITION.journey_id,
        business_object_ids=object_ids,
        work_item_ids=work_item_ids,
        route_id=route_id,
        current_state=stage,
        status=_pca_journey_status(stage),
        event_history=tuple(event.event_id for event in case.event_history),
        evidence_refs=evidence_refs,
        revision=revision,
        subject_ref=subject_ref,
        tracked_object_ref=tracked_ref,
        current_stage=stage,
    )

def _text(value: Any) -> str:
    return str(value or "").strip()


def _values(values: Any, *keys: str) -> list[Any]:
    if isinstance(values, Mapping):
        for key in keys:
            if values.get(key) is not None:
                value = values.get(key)
                return list(value) if isinstance(value, (list, tuple)) else [value]
        return []
    if isinstance(values, (list, tuple)):
        return list(values)
    return [values] if values is not None else []


def _stable_id(prefix: str, *parts: Any) -> str:
    raw = "|".join(_text(part) for part in parts)
    return f"{prefix}:{hashlib.sha256(raw.encode('utf-8')).hexdigest()[:16]}"


def _route_definition(route_id: str, *, revision: str = MODEL_REVISION) -> RouteDefinition:
    profile = route_id.removeprefix("route:").replace("-", "_")
    name = ROUTING_PROFILE_NAMES.get(profile, "复核/补证")
    return RouteDefinition(
        route_id=route_id,
        name=name,
        case_type_id=CASE_TYPE_ID,
        route_kind="control" if route_id == "route:review-required" else "handling",
        trigger_modes=(profile,),
        terminal=route_id != "route:review-required",
        requires_human_review=route_id == "route:review-required",
        evidence_policy={"source": "pca-runtime"},
        revision=revision,
    )


def _selected_route(result: Mapping[str, Any]) -> tuple[str, str]:
    model_result = result.get("model_result") or {}
    packet = model_result.get("responsibility_evidence") or {}
    plan = model_result.get("processing_plan") or packet.get("processing_plan") or {}
    mode = _text(plan.get("processing_mode") or packet.get("processing_mode"))
    profile = _text(
        plan.get("routing_profile")
        or packet.get("routing_profile")
        or ROUTING_PROFILE_BY_CONTEXT.get(mode)
    )
    if profile not in ROUTING_PROFILE_NAMES:
        return "route:review-required", "复核/补证"
    return f"route:{profile.replace('_', '-')}", mode


def _requires_review(result: Mapping[str, Any], route_id: str) -> bool:
    if route_id == "route:review-required":
        return True
    if _text(result.get("status")).lower() in {"review", "pending", "failed", "error"}:
        return True
    packet = ((result.get("model_result") or {}).get("responsibility_evidence") or {})
    if not any(isinstance(row, Mapping) for row in packet.get("work_items") or []):
        return True
    decision = ((result.get("model_result") or {}).get("routing_decision") or {})
    return any(
        isinstance(row, Mapping) and _text(row.get("role")).lower() == "review"
        for row in decision.get("decisions") or []
    )


def _concept_codes(value: Any) -> tuple[str, ...]:
    codes: list[str] = []
    for row in _values(value):
        if isinstance(row, Mapping):
            code = _text(row.get("concept_id") or row.get("id") or row.get("code") or row.get("text"))
        else:
            code = _text(row)
        if code:
            codes.append(code)
    return tuple(dict.fromkeys(codes))


def _proof_refs(model_result: Mapping[str, Any]) -> tuple[str, ...]:
    refs: list[str] = []
    for ledger in model_result.get("responsibility_ledgers") or []:
        if not isinstance(ledger, Mapping):
            continue
        for row in ledger.get("rows") or []:
            if not isinstance(row, Mapping):
                continue
            ref = _text(row.get("proof_id") or row.get("responsibility_id"))
            if ref:
                refs.append(ref)
    return tuple(dict.fromkeys(refs))


def _assignment_status(row: Mapping[str, Any]) -> str:
    raw = _text(row.get("confirmation_status") or row.get("status")).lower()
    role = _text(row.get("role")).lower()
    if role == "review" or raw in {"review", "pending", "unresolved"}:
        return "review"
    if raw in {"confirmed", "accepted"}:
        return "confirmed"
    if raw in {"suggested", "recommended"}:
        return "suggested"
    if raw == "rejected":
        return "rejected"
    return "candidate"


def _fallback_case(
    case_id: str,
    *,
    final_state: str,
    matter_ids: tuple[str, ...],
    work_item_ids: tuple[str, ...],
    proposal_id: str,
    revision: str,
) -> RoutingCase:
    status = "review_required" if final_state == "review_required" else "proposed"
    return RoutingCase(
        case_id=case_id,
        case_type_id=CASE_TYPE_ID,
        current_state=final_state,
        status=status,
        source_document_ids=(f"document:{case_id}",),
        responsibility_matter_ids=matter_ids,
        work_item_ids=work_item_ids,
        proposal_id=proposal_id,
        event_history=(
            RoutingCaseEvent(
                event_id=f"event:{case_id}:0001",
                case_id=case_id,
                event_type="document.received",
                occurred_at="1970-01-01T00:00:00+00:00",
                to_state="received",
            ),
            RoutingCaseEvent(
                event_id=f"event:{case_id}:0002",
                case_id=case_id,
                event_type="proposal.created" if final_state == "proposed" else "review.required",
                occurred_at="1970-01-01T00:00:00+00:00",
                from_state="proof_checked",
                to_state=final_state,
            ),
        ),
        runtime_revision=revision,
    )


def project_pca_result(
    result: Mapping[str, Any],
    *,
    routing_case: RoutingCase | None = None,
    revision: str = MODEL_REVISION,
) -> dict[str, Any]:
    """Return a deterministic case/matter/actor/proposal view."""

    case_id = _text(result.get("case_id")) or "pca-case"
    model_result = result.get("model_result") or {}
    packet = model_result.get("responsibility_evidence") or {}
    packet_items = [row for row in packet.get("work_items") or [] if isinstance(row, Mapping)]
    packet_matters = [row for row in packet.get("responsibility_matters") or [] if isinstance(row, Mapping)]
    route_id, route_mode = _selected_route(result)
    decision = model_result.get("routing_decision") or {}
    decisions = [row for row in decision.get("decisions") or [] if isinstance(row, Mapping)]

    organization_units: dict[str, OrganizationUnit] = {}
    role_assignments: list[RoleAssignment] = []
    assignments_by_work_item: dict[str, list[RoleAssignment]] = {}
    for index, row in enumerate(decisions, start=1):
        work_item_id = _text(row.get("work_item_id"))
        role = _text(row.get("role")).lower()
        unit_name = _text(row.get("unit"))
        if not work_item_id or role not in {"lead", "co", "review"} or not unit_name:
            continue
        unit_id = _stable_id("org", unit_name)
        organization_units.setdefault(unit_id, OrganizationUnit(unit_id=unit_id, name=unit_name))
        proof_ref = _text(row.get("proof_id") or row.get("responsibility_id"))
        assignment = RoleAssignment(
            assignment_id=_stable_id("role", case_id, work_item_id, unit_id, role, index),
            work_item_id=work_item_id,
            organization_unit_id=unit_id,
            role=role,
            status=_assignment_status(row),
            proof_refs=(proof_ref,) if proof_ref else (),
            evidence_refs=tuple(row.get("evidence_refs") or ()),
            decision_source=_text(row.get("decision_source")),
        )
        role_assignments.append(assignment)
        assignments_by_work_item.setdefault(work_item_id, []).append(assignment)

    entity_mentions: list[EntityMention] = []
    handling_specs: dict[str, dict[str, Any]] = {}
    item_object_ids: dict[str, tuple[str, ...]] = {}
    for item_index, item in enumerate(packet_items, start=1):
        work_item_id = _text(item.get("work_item_id")) or f"wi:{case_id}:{item_index:03d}"
        evidence_refs = tuple(dict(row) for row in item.get("evidence_refs") or [] if isinstance(row, Mapping))
        action_bound = bool(item.get("actions")) and bool(evidence_refs)
        object_ids: list[str] = []
        for object_index, raw in enumerate(_values(item, "objects", "object"), start=1):
            if isinstance(raw, Mapping):
                name = _text(raw.get("name") or raw.get("text") or raw.get("surface") or raw.get("object_text"))
                object_type = _text(raw.get("object_type") or raw.get("type") or raw.get("class_id")) or "unknown"
                concept_id = _text(raw.get("concept_id") or raw.get("id")) or None
                refs = tuple(raw.get("evidence_refs") or evidence_refs)
            else:
                name, object_type, concept_id, refs = _text(raw), "unknown", None, evidence_refs
            if not name:
                continue
            mention_id = _stable_id("mention", case_id, work_item_id, object_index, name)
            object_id = _stable_id("handling-object", case_id, object_type, name) if action_bound else None
            entity_mentions.append(EntityMention(
                mention_id=mention_id,
                text=name,
                entity_type=object_type,
                work_item_id=work_item_id,
                concept_id=concept_id,
                evidence_refs=refs,
                promoted_object_id=object_id,
            ))
            if object_id:
                object_ids.append(object_id)
                spec = handling_specs.setdefault(object_id, {
                    "object_type": object_type, "name": name, "mention_ids": [], "evidence_refs": [],
                })
                spec["mention_ids"].append(mention_id)
                spec["evidence_refs"].extend(refs)
        item_object_ids[work_item_id] = tuple(dict.fromkeys(object_ids))

    handling_objects = [
        HandlingObject(
            object_id=object_id,
            object_type=spec["object_type"],
            name=spec["name"],
            mention_ids=tuple(spec["mention_ids"]),
            evidence_refs=tuple(spec["evidence_refs"]),
        )
        for object_id, spec in handling_specs.items()
    ]

    matter_by_work_item: dict[str, str] = {}
    matter_rows: list[dict[str, Any]] = []
    for index, row in enumerate(packet_matters, start=1):
        work_item_id = _text(row.get("work_item_id"))
        matter_id = _text(row.get("responsibility_matter_id")) or f"matter:{case_id}:{index:03d}"
        if work_item_id:
            matter_by_work_item[work_item_id] = matter_id
        matter_rows.append({"row": row, "matter_id": matter_id, "work_item_id": work_item_id})
    for index, item in enumerate(packet_items, start=1):
        work_item_id = _text(item.get("work_item_id")) or f"wi:{case_id}:{index:03d}"
        if work_item_id not in matter_by_work_item:
            matter_id = _text(item.get("responsibility_matter_id")) or f"matter:{case_id}:{index:03d}"
            matter_by_work_item[work_item_id] = matter_id
            matter_rows.append({"row": item, "matter_id": matter_id, "work_item_id": work_item_id})

    work_items: list[WorkItem] = []
    for index, item in enumerate(packet_items, start=1):
        work_item_id = _text(item.get("work_item_id")) or f"wi:{case_id}:{index:03d}"
        item_assignments = assignments_by_work_item.get(work_item_id, [])
        lead_ids = tuple(row.organization_unit_id for row in item_assignments if row.role == "lead")
        co_ids = tuple(row.organization_unit_id for row in item_assignments if row.role == "co")
        if any(row.status == "review" for row in item_assignments) or _text(result.get("status")).lower() in {"review", "pending"}:
            item_status = "review"
        else:
            item_status = "confirmed" if any(row.status == "confirmed" for row in item_assignments) else "candidate"
        work_items.append(WorkItem(
            work_item_id=work_item_id,
            obligation_text=_text(item.get("obligation_text")) or "未提供事项义务文本",
            responsibility_matter_id=matter_by_work_item.get(work_item_id),
            handling_object_ids=item_object_ids.get(work_item_id, ()),
            intent_codes=_concept_codes(item.get("intent")),
            action_codes=_concept_codes(item.get("actions")),
            deliverables=tuple(
                _text(row.get("text") if isinstance(row, Mapping) else row)
                for row in item.get("deliverables") or []
                if _text(row.get("text") if isinstance(row, Mapping) else row)
            ),
            evidence_refs=tuple(item.get("evidence_refs") or ()),
            procedure_ref=_text(item.get("procedure_ref")) or None,
            procedure_stage=_text(item.get("procedure_stage")) or None,
            procedure_evidence_ref=_text(item.get("procedure_evidence_ref")) or None,
            route_id=route_id,
            status=item_status,
            lead_unit_ids=lead_ids,
            co_unit_ids=co_ids,
            attributes={
                "source_fact_kind": _text(item.get("source_fact_kind")),
                "procedure_group_ref": _text(item.get("procedure_group_ref")),
                "procedure_authority_stage": _text(item.get("procedure_authority_stage")),
                "procedure_qualifier_effect": _text(item.get("procedure_qualifier_effect")),
            },
        ))

    work_items_by_id = {item.work_item_id: item for item in work_items}
    matters: list[ResponsibilityMatter] = []
    seen_matters: set[str] = set()
    for spec in matter_rows:
        matter_id = spec["matter_id"]
        if matter_id in seen_matters:
            continue
        seen_matters.add(matter_id)
        row = spec["row"]
        member_ids = tuple(
            item.work_item_id for item in work_items if item.responsibility_matter_id == matter_id
        )
        object_ids = tuple(dict.fromkeys(
            object_id for item_id in member_ids for object_id in work_items_by_id[item_id].handling_object_ids
        ))
        statuses = {work_items_by_id[item_id].status for item_id in member_ids}
        matter_status = "review" if "review" in statuses else "confirmed" if "confirmed" in statuses else "candidate"
        matters.append(ResponsibilityMatter(
            matter_id=matter_id,
            handling_request=_text(row.get("handling_request") or row.get("obligation_text")) or "未提供责任事项文本",
            work_item_ids=member_ids,
            handling_object_ids=object_ids,
            action_claim_ids=tuple(row.get("action_claim_ids") or ()),
            evidence_refs=tuple(row.get("evidence_refs") or ()),
            boundary_basis=tuple(row.get("independent_boundary_basis") or ()),
            status=matter_status,
        ))

    work_item_ids = tuple(item.work_item_id for item in work_items)
    matter_ids = tuple(item.matter_id for item in matters)
    evidence_refs = tuple(dict(row) for item in work_items for row in item.evidence_refs)
    final_state = "review_required" if _requires_review(result, route_id) else "proposed"
    proposal_id = f"proposal:{case_id}"
    case = routing_case or _fallback_case(
        case_id,
        final_state=final_state,
        matter_ids=matter_ids,
        work_item_ids=work_item_ids,
        proposal_id=proposal_id,
        revision=revision,
    )
    proposal_status = (
        "accepted"
        if case.current_state == "released"
        else "review"
        if final_state == "review_required"
        else "proposed"
    )
    proposal = PCAProposal(
        proposal_id=proposal_id,
        routing_case_id=case.case_id,
        route_id=route_id,
        work_item_ids=work_item_ids,
        role_assignment_ids=tuple(item.assignment_id for item in role_assignments),
        lead_unit_ids=tuple(dict.fromkeys(
            item.organization_unit_id for item in role_assignments if item.role == "lead"
        )),
        co_unit_ids=tuple(dict.fromkeys(
            item.organization_unit_id for item in role_assignments if item.role == "co"
        )),
        proof_refs=_proof_refs(model_result),
        evidence_refs=evidence_refs,
        review_reasons=("no_responsibility_work_items",) if not work_item_ids else (),
        status=proposal_status,
    )
    journey = _pca_journey_instance(
        case,
        matter_ids=matter_ids,
        work_item_ids=work_item_ids,
        route_id=route_id,
        evidence_refs=evidence_refs,
        revision=revision,
    )
    return {
        "schema_version": "pca-context-model/2.0",
        "routing_case": case.to_dict(),
        "journey_definition": PCA_JOURNEY_DEFINITION.to_dict(),
        "journey_instance": journey.to_dict(),
        "route_definition": _route_definition(route_id, revision=revision).to_dict(),
        "route_mode": route_mode,
        "routing_profile": route_id.removeprefix("route:") if route_id else "",
        "entity_mentions": [item.to_dict() for item in entity_mentions],
        "handling_objects": [item.to_dict() for item in handling_objects],
        "responsibility_matters": [item.to_dict() for item in matters],
        "work_items": [item.to_dict() for item in work_items],
        "organization_units": [item.to_dict() for item in organization_units.values()],
        "role_assignments": [item.to_dict() for item in role_assignments],
        "pca_proposal": proposal.to_dict(),
        "semantics": {
            "pca_boundary": "released（完成主办/协办拟办结果发布；不等待承办反馈）",
            "journey_subject": "RoutingCase（本次来文拟办路由载体；不是事项语义主体）",
            "matter_subject_required": False,
            "journey_tracked_object": "ResponsibilityMatter（必需的责任客体，下面拆成 WorkItem）",
            "work_item_target_rule": "HandlingObject 按原文明确出现才挂接；没有命名客体时由 obligation_text + deliverable/procedure + evidence 构成可审计目标",
            "journey_actors": {
                "proposer": "office_clerk（拟办人，辅助建议）",
                "approver": "leader（批办人，决定办理方案）",
                "assignees": "lead/co OrganizationUnit（主办/协办分派对象）",
            },
            "department_is_organization_actor": True,
            "mentions_require_action_and_evidence_for_promotion": True,
            "handling_object_count": len(handling_objects),
            "evidence_bound": bool(evidence_refs),
            "procedure_qualifier": {
                "catalog_injected_into_prompt": False,
                "qualified_work_item_count": sum(
                    bool(item.procedure_ref) for item in work_items
                ),
                "active_work_item_count": sum(
                    item.attributes.get("procedure_qualifier_effect") == "active"
                    for item in work_items
                ),
            },
        },
    }


__all__ = [
    "CASE_TYPE_ID", "MODEL_REVISION", "PCA_JOURNEY_DEFINITION", "PCA_JOURNEY_REVISION",
    "PROCESSING_MODE_NAMES", "project_pca_result",
]
