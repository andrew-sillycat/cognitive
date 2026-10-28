"""Stable business contracts shared by ContextEngine adapters.

``Journey`` is optional and models a long-lived business goal. A bounded
responsibility-routing decision instead owns a ``RoutingCase``. PCA therefore
keeps source mentions, handling objects, responsibility matters, organization
actors, role assignments and the final proposal explicit rather than wrapping
one routing call in a synthetic Journey.
"""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any, Mapping


MODEL_SCHEMA_VERSION = "cognitive-business-model/2.0"
OBJECT_STATUSES = frozenset({"asserted", "candidate", "quarantined", "unknown"})
WORK_ITEM_STATUSES = frozenset({"candidate", "confirmed", "review", "completed", "cancelled"})
JOURNEY_STATUSES = frozenset({"active", "completed", "review", "blocked", "cancelled"})
PROPOSAL_STATUSES = frozenset({"candidate", "proposed", "review", "accepted", "rejected"})
CASE_STATUSES = frozenset({"open", "in_progress", "proposed", "review_required", "released", "failed"})
CASE_STATES = frozenset({
    "received", "evidence_ready", "matter_compiled", "reasoning",
    "adjudicating", "proof_checked", "proposed", "review_required",
    "released", "failed",
})
ROLE_TYPES = frozenset({"lead", "co", "review"})
ROLE_STATUSES = frozenset({"candidate", "suggested", "confirmed", "review", "rejected"})


def _required(value: Any, name: str) -> str:
    text = str(value or "").strip()
    if not text:
        raise ValueError(f"{name} must not be blank")
    return text


def _texts(values: Any) -> tuple[str, ...]:
    return tuple(dict.fromkeys(str(value).strip() for value in (values or ()) if str(value).strip()))


def _refs(values: Any) -> tuple[dict[str, Any], ...]:
    rows: list[dict[str, Any]] = []
    for value in values or ():
        if isinstance(value, Mapping):
            rows.append(dict(value))
        elif str(value or "").strip():
            rows.append({"ref": str(value).strip()})
    return tuple(rows)


def _optional(value: Any) -> str | None:
    text = str(value or "").strip()
    return text or None


def _status(value: Any, name: str, allowed: frozenset[str]) -> str:
    normalized = _required(value, name).lower()
    if normalized not in allowed:
        raise ValueError(f"unsupported {name}: {normalized}")
    return normalized


@dataclass(frozen=True)
class BusinessObject:
    """A stable enterprise object, not merely a phrase extracted by an LLM."""

    object_id: str
    object_type: str
    name: str
    attributes: Mapping[str, Any] = field(default_factory=dict)
    source_refs: tuple[str, ...] = ()
    evidence_refs: tuple[dict[str, Any], ...] = ()
    status: str = "candidate"

    def __post_init__(self) -> None:
        object.__setattr__(self, "object_id", _required(self.object_id, "object_id"))
        object.__setattr__(self, "object_type", _required(self.object_type, "object_type"))
        object.__setattr__(self, "name", _required(self.name, "name"))
        object.__setattr__(self, "status", _status(self.status, "business object status", OBJECT_STATUSES))
        object.__setattr__(self, "attributes", dict(self.attributes or {}))
        object.__setattr__(self, "source_refs", _texts(self.source_refs))
        object.__setattr__(self, "evidence_refs", _refs(self.evidence_refs))

    def to_dict(self) -> dict[str, Any]:
        return {
            "schema_version": MODEL_SCHEMA_VERSION, "kind": "business_object",
            "id": self.object_id, "object_type": self.object_type, "name": self.name,
            "attributes": dict(self.attributes), "source_refs": list(self.source_refs),
            "evidence_refs": [dict(row) for row in self.evidence_refs], "status": self.status,
        }


@dataclass(frozen=True)
class EntityMention:
    """A source-grounded phrase; it is not automatically a business object."""

    mention_id: str
    text: str
    entity_type: str = "unknown"
    work_item_id: str | None = None
    concept_id: str | None = None
    evidence_refs: tuple[dict[str, Any], ...] = ()
    promoted_object_id: str | None = None

    def __post_init__(self) -> None:
        object.__setattr__(self, "mention_id", _required(self.mention_id, "mention_id"))
        object.__setattr__(self, "text", _required(self.text, "text"))
        object.__setattr__(self, "entity_type", _required(self.entity_type, "entity_type"))
        for name in ("work_item_id", "concept_id", "promoted_object_id"):
            object.__setattr__(self, name, _optional(getattr(self, name)))
        object.__setattr__(self, "evidence_refs", _refs(self.evidence_refs))

    def to_dict(self) -> dict[str, Any]:
        return {
            "schema_version": MODEL_SCHEMA_VERSION, "kind": "entity_mention",
            "id": self.mention_id, "text": self.text, "entity_type": self.entity_type,
            "work_item_id": self.work_item_id, "concept_id": self.concept_id,
            "evidence_refs": [dict(row) for row in self.evidence_refs],
            "promoted_object_id": self.promoted_object_id,
        }


@dataclass(frozen=True)
class HandlingObject:
    """An action-bound target promoted from a source mention for this case."""

    object_id: str
    object_type: str
    name: str
    mention_ids: tuple[str, ...] = ()
    evidence_refs: tuple[dict[str, Any], ...] = ()
    scope: str = "case_local"
    status: str = "candidate"

    def __post_init__(self) -> None:
        for name in ("object_id", "object_type", "name", "scope"):
            object.__setattr__(self, name, _required(getattr(self, name), name))
        object.__setattr__(self, "mention_ids", _texts(self.mention_ids))
        object.__setattr__(self, "evidence_refs", _refs(self.evidence_refs))
        object.__setattr__(self, "status", _status(self.status, "handling object status", OBJECT_STATUSES))

    def to_dict(self) -> dict[str, Any]:
        return {
            "schema_version": MODEL_SCHEMA_VERSION, "kind": "handling_object",
            "id": self.object_id, "object_type": self.object_type, "name": self.name,
            "mention_ids": list(self.mention_ids),
            "evidence_refs": [dict(row) for row in self.evidence_refs],
            "scope": self.scope, "status": self.status,
        }


@dataclass(frozen=True)
class WorkItem:
    """One independently accountable obligation inside a responsibility matter.

    A WorkItem does not require a grammatical subject: the accountable actor
    is adjudicated later through ``RoleAssignment``.  A named handling object
    is attached when the source identifies one; procedure, deliverable and
    evidence can be sufficient for an object-less obligation such as “研提
    意见” or “正式报送”.
    """

    work_item_id: str
    obligation_text: str
    responsibility_matter_id: str | None = None
    handling_object_ids: tuple[str, ...] = ()
    intent_codes: tuple[str, ...] = ()
    action_codes: tuple[str, ...] = ()
    deliverables: tuple[str, ...] = ()
    evidence_refs: tuple[dict[str, Any], ...] = ()
    procedure_ref: str | None = None
    procedure_stage: str | None = None
    procedure_evidence_ref: str | None = None
    route_id: str | None = None
    status: str = "candidate"
    lead_unit_ids: tuple[str, ...] = ()
    co_unit_ids: tuple[str, ...] = ()
    attributes: Mapping[str, Any] = field(default_factory=dict)

    def __post_init__(self) -> None:
        object.__setattr__(self, "work_item_id", _required(self.work_item_id, "work_item_id"))
        object.__setattr__(self, "obligation_text", _required(self.obligation_text, "obligation_text"))
        object.__setattr__(self, "responsibility_matter_id", _optional(self.responsibility_matter_id))
        for name in (
            "handling_object_ids", "intent_codes", "action_codes", "deliverables",
            "lead_unit_ids", "co_unit_ids",
        ):
            object.__setattr__(self, name, _texts(getattr(self, name)))
        object.__setattr__(self, "evidence_refs", _refs(self.evidence_refs))
        object.__setattr__(self, "procedure_ref", _optional(self.procedure_ref))
        object.__setattr__(self, "procedure_stage", _optional(self.procedure_stage))
        object.__setattr__(self, "procedure_evidence_ref", _optional(self.procedure_evidence_ref))
        object.__setattr__(self, "route_id", _optional(self.route_id))
        object.__setattr__(self, "status", _status(self.status, "WorkItem status", WORK_ITEM_STATUSES))
        object.__setattr__(self, "attributes", dict(self.attributes or {}))

    def to_dict(self) -> dict[str, Any]:
        return {
            "schema_version": MODEL_SCHEMA_VERSION, "kind": "work_item",
            "id": self.work_item_id, "obligation_text": self.obligation_text,
            "responsibility_matter_id": self.responsibility_matter_id,
            "handling_object_ids": list(self.handling_object_ids),
            "intent_codes": list(self.intent_codes), "action_codes": list(self.action_codes),
            "deliverables": list(self.deliverables),
            "evidence_refs": [dict(row) for row in self.evidence_refs],
            "procedure_ref": self.procedure_ref,
            "procedure_stage": self.procedure_stage,
            "procedure_evidence_ref": self.procedure_evidence_ref,
            "route_id": self.route_id, "status": self.status,
            "lead_unit_ids": list(self.lead_unit_ids), "co_unit_ids": list(self.co_unit_ids),
            "attributes": dict(self.attributes),
        }


@dataclass(frozen=True)
class ResponsibilityMatter:
    """The target object on which a routing decision is made.

    The matter is the required routing object.  It intentionally has no
    required semantic subject field because the source may omit the actor;
    lead/co actors are derived as role assignments over its WorkItems.
    """

    matter_id: str
    handling_request: str
    work_item_ids: tuple[str, ...] = ()
    handling_object_ids: tuple[str, ...] = ()
    action_claim_ids: tuple[str, ...] = ()
    evidence_refs: tuple[dict[str, Any], ...] = ()
    boundary_basis: tuple[str, ...] = ()
    status: str = "candidate"

    def __post_init__(self) -> None:
        object.__setattr__(self, "matter_id", _required(self.matter_id, "matter_id"))
        object.__setattr__(self, "handling_request", _required(self.handling_request, "handling_request"))
        for name in ("work_item_ids", "handling_object_ids", "action_claim_ids", "boundary_basis"):
            object.__setattr__(self, name, _texts(getattr(self, name)))
        object.__setattr__(self, "evidence_refs", _refs(self.evidence_refs))
        object.__setattr__(self, "status", _status(self.status, "responsibility matter status", WORK_ITEM_STATUSES))

    def to_dict(self) -> dict[str, Any]:
        return {
            "schema_version": MODEL_SCHEMA_VERSION, "kind": "responsibility_matter",
            "id": self.matter_id, "handling_request": self.handling_request,
            "work_item_ids": list(self.work_item_ids),
            "handling_object_ids": list(self.handling_object_ids),
            "action_claim_ids": list(self.action_claim_ids),
            "evidence_refs": [dict(row) for row in self.evidence_refs],
            "boundary_basis": list(self.boundary_basis), "status": self.status,
        }


@dataclass(frozen=True)
class OrganizationUnit:
    """A department or institution that can hold a routing role."""

    unit_id: str
    name: str
    org_code: str | None = None
    status: str = "asserted"
    source_refs: tuple[str, ...] = ()

    def __post_init__(self) -> None:
        object.__setattr__(self, "unit_id", _required(self.unit_id, "unit_id"))
        object.__setattr__(self, "name", _required(self.name, "name"))
        object.__setattr__(self, "org_code", _optional(self.org_code))
        object.__setattr__(self, "status", _status(self.status, "organization unit status", OBJECT_STATUSES))
        object.__setattr__(self, "source_refs", _texts(self.source_refs))

    def to_dict(self) -> dict[str, Any]:
        return {
            "schema_version": MODEL_SCHEMA_VERSION, "kind": "organization_unit",
            "id": self.unit_id, "name": self.name, "org_code": self.org_code,
            "status": self.status, "source_refs": list(self.source_refs),
        }


@dataclass(frozen=True)
class RoleAssignment:
    """A role decision binding one WorkItem to one OrganizationUnit."""

    assignment_id: str
    work_item_id: str
    organization_unit_id: str
    role: str
    status: str
    proof_refs: tuple[str, ...] = ()
    evidence_refs: tuple[dict[str, Any], ...] = ()
    decision_source: str = ""

    def __post_init__(self) -> None:
        for name in ("assignment_id", "work_item_id", "organization_unit_id"):
            object.__setattr__(self, name, _required(getattr(self, name), name))
        object.__setattr__(self, "role", _status(self.role, "role", ROLE_TYPES))
        object.__setattr__(self, "status", _status(self.status, "role assignment status", ROLE_STATUSES))
        object.__setattr__(self, "proof_refs", _texts(self.proof_refs))
        object.__setattr__(self, "evidence_refs", _refs(self.evidence_refs))
        object.__setattr__(self, "decision_source", str(self.decision_source or "").strip())

    def to_dict(self) -> dict[str, Any]:
        return {
            "schema_version": MODEL_SCHEMA_VERSION, "kind": "role_assignment",
            "id": self.assignment_id, "work_item_id": self.work_item_id,
            "organization_unit_id": self.organization_unit_id, "role": self.role,
            "status": self.status, "proof_refs": list(self.proof_refs),
            "evidence_refs": [dict(row) for row in self.evidence_refs],
            "decision_source": self.decision_source,
        }


@dataclass(frozen=True)
class RouteDefinition:
    """A governed handling path selected for a bounded case type."""

    route_id: str
    name: str
    case_type_id: str
    route_kind: str = "handling"
    trigger_modes: tuple[str, ...] = ()
    workflow_profile: tuple[str, ...] = ()
    terminal: bool = False
    requires_human_review: bool = False
    evidence_policy: Mapping[str, Any] = field(default_factory=dict)
    revision: str = ""

    def __post_init__(self) -> None:
        for name in ("route_id", "name", "case_type_id"):
            object.__setattr__(self, name, _required(getattr(self, name), name))
        object.__setattr__(self, "route_kind", _required(self.route_kind, "route_kind"))
        object.__setattr__(self, "trigger_modes", _texts(self.trigger_modes))
        object.__setattr__(self, "workflow_profile", _texts(self.workflow_profile))
        object.__setattr__(self, "evidence_policy", dict(self.evidence_policy or {}))
        object.__setattr__(self, "revision", str(self.revision or "").strip())

    def to_dict(self) -> dict[str, Any]:
        return {
            "schema_version": MODEL_SCHEMA_VERSION, "kind": "route_definition",
            "id": self.route_id, "name": self.name, "case_type_id": self.case_type_id,
            "route_kind": self.route_kind, "trigger_modes": list(self.trigger_modes),
            "workflow_profile": list(self.workflow_profile), "terminal": self.terminal,
            "requires_human_review": self.requires_human_review,
            "evidence_policy": dict(self.evidence_policy), "revision": self.revision,
        }


@dataclass(frozen=True)
class RoutingCaseEvent:
    """One persisted input, transition or runtime-stage event for a case."""

    event_id: str
    case_id: str
    event_type: str
    occurred_at: str
    from_state: str | None = None
    to_state: str | None = None
    payload: Mapping[str, Any] = field(default_factory=dict)

    def __post_init__(self) -> None:
        for name in ("event_id", "case_id", "event_type", "occurred_at"):
            object.__setattr__(self, name, _required(getattr(self, name), name))
        for name in ("from_state", "to_state"):
            value = _optional(getattr(self, name))
            normalized = value.lower() if value else None
            if normalized and normalized not in CASE_STATES:
                raise ValueError(f"unsupported routing case state: {normalized}")
            object.__setattr__(self, name, normalized)
        object.__setattr__(self, "payload", dict(self.payload or {}))

    def to_dict(self) -> dict[str, Any]:
        return {
            "schema_version": MODEL_SCHEMA_VERSION, "kind": "routing_case_event",
            "id": self.event_id, "case_id": self.case_id, "event_type": self.event_type,
            "occurred_at": self.occurred_at, "from_state": self.from_state,
            "to_state": self.to_state, "payload": dict(self.payload),
        }


@dataclass(frozen=True)
class RoutingCase:
    """The state-owning aggregate for one bounded PCA decision episode."""

    case_id: str
    case_type_id: str
    current_state: str
    status: str
    source_document_ids: tuple[str, ...] = ()
    responsibility_matter_ids: tuple[str, ...] = ()
    work_item_ids: tuple[str, ...] = ()
    proposal_id: str | None = None
    event_history: tuple[RoutingCaseEvent, ...] = ()
    knowledge_revision: str = ""
    runtime_revision: str = ""

    def __post_init__(self) -> None:
        object.__setattr__(self, "case_id", _required(self.case_id, "case_id"))
        object.__setattr__(self, "case_type_id", _required(self.case_type_id, "case_type_id"))
        object.__setattr__(self, "current_state", _status(self.current_state, "routing case state", CASE_STATES))
        object.__setattr__(self, "status", _status(self.status, "routing case status", CASE_STATUSES))
        for name in ("source_document_ids", "responsibility_matter_ids", "work_item_ids"):
            object.__setattr__(self, name, _texts(getattr(self, name)))
        object.__setattr__(self, "proposal_id", _optional(self.proposal_id))
        events = tuple(
            event if isinstance(event, RoutingCaseEvent) else RoutingCaseEvent(**dict(event))
            for event in (self.event_history or ())
        )
        object.__setattr__(self, "event_history", events)
        object.__setattr__(self, "knowledge_revision", str(self.knowledge_revision or "").strip())
        object.__setattr__(self, "runtime_revision", str(self.runtime_revision or "").strip())

    def to_dict(self) -> dict[str, Any]:
        return {
            "schema_version": MODEL_SCHEMA_VERSION, "kind": "routing_case",
            "id": self.case_id, "case_type_id": self.case_type_id,
            "current_state": self.current_state, "status": self.status,
            "source_document_ids": list(self.source_document_ids),
            "responsibility_matter_ids": list(self.responsibility_matter_ids),
            "work_item_ids": list(self.work_item_ids), "proposal_id": self.proposal_id,
            "event_history": [event.to_dict() for event in self.event_history],
            "knowledge_revision": self.knowledge_revision, "runtime_revision": self.runtime_revision,
        }


@dataclass(frozen=True)
class PCAProposal:
    """Auditable proposed course of action produced for a RoutingCase."""

    proposal_id: str
    routing_case_id: str
    route_id: str
    work_item_ids: tuple[str, ...] = ()
    role_assignment_ids: tuple[str, ...] = ()
    lead_unit_ids: tuple[str, ...] = ()
    co_unit_ids: tuple[str, ...] = ()
    proof_refs: tuple[str, ...] = ()
    evidence_refs: tuple[dict[str, Any], ...] = ()
    review_reasons: tuple[str, ...] = ()
    status: str = "candidate"

    def __post_init__(self) -> None:
        for name in ("proposal_id", "routing_case_id", "route_id"):
            object.__setattr__(self, name, _required(getattr(self, name), name))
        for name in (
            "work_item_ids", "role_assignment_ids", "lead_unit_ids", "co_unit_ids",
            "proof_refs", "review_reasons",
        ):
            object.__setattr__(self, name, _texts(getattr(self, name)))
        object.__setattr__(self, "evidence_refs", _refs(self.evidence_refs))
        object.__setattr__(self, "status", _status(self.status, "proposal status", PROPOSAL_STATUSES))

    def to_dict(self) -> dict[str, Any]:
        return {
            "schema_version": MODEL_SCHEMA_VERSION, "kind": "pca_proposal",
            "id": self.proposal_id, "routing_case_id": self.routing_case_id,
            "route_id": self.route_id, "work_item_ids": list(self.work_item_ids),
            "role_assignment_ids": list(self.role_assignment_ids),
            "lead_unit_ids": list(self.lead_unit_ids), "co_unit_ids": list(self.co_unit_ids),
            "proof_refs": list(self.proof_refs),
            "evidence_refs": [dict(row) for row in self.evidence_refs],
            "review_reasons": list(self.review_reasons), "status": self.status,
        }


# Generic Journey contracts remain available to non-PCA engines.
@dataclass(frozen=True)
class JourneyDefinition:
    journey_id: str
    name: str
    goal: str
    subject_types: tuple[str, ...] = ()
    aggregate_types: tuple[str, ...] = ()
    route_ids: tuple[str, ...] = ()
    completion_states: tuple[str, ...] = ()
    revision: str = ""
    # Domain-specific Journey contracts may declare the object whose lifecycle
    # is being tracked.  These fields are optional for the generic retail
    # templates, but a governed PCA definition fills them explicitly.
    journey_type: str = ""
    subject_type: str = ""
    identity_rule: str = ""
    tracked_object_type: str = ""
    terminal_object_type: str | None = None
    object_lifecycle: Mapping[str, Any] = field(default_factory=dict)
    trigger: Mapping[str, Any] | str = ""
    outcome_def: Mapping[str, Any] | str = ""
    allowed_actions: tuple[str, ...] = ()
    context_blocks: tuple[str, ...] = ()

    def __post_init__(self) -> None:
        for name in ("journey_id", "name", "goal"):
            object.__setattr__(self, name, _required(getattr(self, name), name))
        for name in ("subject_types", "aggregate_types", "route_ids", "completion_states"):
            object.__setattr__(self, name, _texts(getattr(self, name)))
        object.__setattr__(self, "revision", str(self.revision or "").strip())
        for name in ("journey_type", "subject_type", "identity_rule", "tracked_object_type"):
            object.__setattr__(self, name, str(getattr(self, name) or "").strip())
        object.__setattr__(self, "terminal_object_type", _optional(self.terminal_object_type))
        object.__setattr__(self, "object_lifecycle", dict(self.object_lifecycle or {}))
        for name in ("trigger", "outcome_def"):
            value = getattr(self, name)
            object.__setattr__(self, name, dict(value) if isinstance(value, Mapping) else str(value or "").strip())
        object.__setattr__(self, "allowed_actions", _texts(self.allowed_actions))
        object.__setattr__(self, "context_blocks", _texts(self.context_blocks))

    def to_dict(self) -> dict[str, Any]:
        return {
            "schema_version": MODEL_SCHEMA_VERSION, "kind": "journey_definition",
            "id": self.journey_id, "name": self.name, "goal": self.goal,
            "subject_types": list(self.subject_types), "aggregate_types": list(self.aggregate_types),
            "route_ids": list(self.route_ids), "completion_states": list(self.completion_states),
            "revision": self.revision, "journey_type": self.journey_type,
            "subject_type": self.subject_type, "identity_rule": self.identity_rule,
            "tracked_object_type": self.tracked_object_type,
            "terminal_object_type": self.terminal_object_type,
            "object_lifecycle": dict(self.object_lifecycle),
            "trigger": dict(self.trigger) if isinstance(self.trigger, Mapping) else self.trigger,
            "outcome_def": dict(self.outcome_def) if isinstance(self.outcome_def, Mapping) else self.outcome_def,
            "allowed_actions": list(self.allowed_actions), "context_blocks": list(self.context_blocks),
        }


@dataclass(frozen=True)
class JourneyInstance:
    journey_instance_id: str
    definition_id: str
    business_object_ids: tuple[str, ...] = ()
    work_item_ids: tuple[str, ...] = ()
    route_id: str | None = None
    current_state: str = "active"
    status: str = "active"
    event_history: tuple[str, ...] = ()
    evidence_refs: tuple[dict[str, Any], ...] = ()
    revision: str = ""
    subject_ref: str | None = None
    tracked_object_ref: str | None = None
    terminal_object_ref: str | None = None
    current_stage: str | None = None

    def __post_init__(self) -> None:
        object.__setattr__(self, "journey_instance_id", _required(self.journey_instance_id, "journey_instance_id"))
        object.__setattr__(self, "definition_id", _required(self.definition_id, "definition_id"))
        object.__setattr__(self, "business_object_ids", _texts(self.business_object_ids))
        object.__setattr__(self, "work_item_ids", _texts(self.work_item_ids))
        object.__setattr__(self, "route_id", _optional(self.route_id))
        object.__setattr__(self, "current_state", _required(self.current_state, "current_state"))
        object.__setattr__(self, "status", _status(self.status, "Journey status", JOURNEY_STATUSES))
        object.__setattr__(self, "event_history", _texts(self.event_history))
        object.__setattr__(self, "evidence_refs", _refs(self.evidence_refs))
        object.__setattr__(self, "revision", str(self.revision or "").strip())
        for name in ("subject_ref", "tracked_object_ref", "terminal_object_ref", "current_stage"):
            object.__setattr__(self, name, _optional(getattr(self, name)))

    def to_dict(self) -> dict[str, Any]:
        return {
            "schema_version": MODEL_SCHEMA_VERSION, "kind": "journey_instance",
            "id": self.journey_instance_id, "definition_id": self.definition_id,
            "business_object_ids": list(self.business_object_ids),
            "work_item_ids": list(self.work_item_ids), "route_id": self.route_id,
            "current_state": self.current_state, "status": self.status,
            "event_history": list(self.event_history),
            "evidence_refs": [dict(row) for row in self.evidence_refs], "revision": self.revision,
            "subject_ref": self.subject_ref, "tracked_object_ref": self.tracked_object_ref,
            "terminal_object_ref": self.terminal_object_ref, "current_stage": self.current_stage,
        }


__all__ = [
    "BusinessObject", "EntityMention", "HandlingObject", "JourneyDefinition",
    "JourneyInstance", "MODEL_SCHEMA_VERSION", "OrganizationUnit", "PCAProposal",
    "ResponsibilityMatter", "RoleAssignment", "RouteDefinition", "RoutingCase",
    "RoutingCaseEvent", "WorkItem",
]
